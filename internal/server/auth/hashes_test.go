package auth

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/hafio/vpn-mesh-utility/internal/server/store"
)

// onHash runs fn at the start of every hash svc makes or checks from now on.
func onHash(svc *Service, fn func()) {
	hash, verify := svc.hashes.hashFn, svc.hashes.verifyFn
	svc.hashes.hashFn = func(password string, p Params) string {
		fn()
		return hash(password, p)
	}
	svc.hashes.verifyFn = func(encoded, password string, want Params) (bool, bool, error) {
		fn()
		return verify(encoded, password, want)
	}
}

// watchHashes counts svc's hashes from now on and runs a transaction during
// each: the store has one connection, so it fails when the hash is made
// inside a transaction.
func watchHashes(t *testing.T, svc *Service, st *store.Store) *atomic.Int64 {
	t.Helper()
	n := &atomic.Int64{}
	onHash(svc, func() {
		n.Add(1)
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := st.Tx(ctx, func(*store.Tx) error { return nil }); err != nil {
			t.Errorf("a transaction during a hash = %v", err)
		}
	})
	return n
}

// setHash stores a password hash behind the service's back.
func (r *rig) setHash(t *testing.T, name, hash string) {
	t.Helper()
	// Read the id first: the store has one connection.
	id := r.user(t, name).ID
	if err := r.st.Tx(context.Background(), func(tx *store.Tx) error { return tx.SetPassword(id, hash) }); err != nil {
		t.Fatal(err)
	}
}

// No password is hashed inside a store transaction, whoever asks, and an
// unknown user costs the one hash a wrong password costs (amendment A65).
func TestHashesDoNotHoldTheStore(t *testing.T) {
	r := newRig(t)
	ctx := context.Background()
	r.setHash(t, "admin", HashPassword(password, Params{Time: 2, MemoryKiB: 32, Threads: 1}))
	hashes := watchHashes(t, r.svc, r.st)
	badLogin := func(name string) error {
		if _, err := r.svc.Login(ctx, ip, name, "wrong horse battery"); !errors.Is(err, ErrBadLogin) {
			return fmt.Errorf("sign-in as %s: %v, want ErrBadLogin", name, err)
		}
		return nil
	}
	const next = "another horse battery"
	var sess Session
	for _, c := range []struct {
		name   string
		hashes int64
		run    func() error
	}{
		{"a wrong password", 1, func() error { return badLogin("admin") }},
		{"an unknown user", 1, func() error { return badLogin("nobody") }},
		{"a sign-in that renews the hash", 2, func() error {
			p, err := r.svc.Login(ctx, ip, "admin", password)
			sess = p.Session
			return err
		}},
		{"a password change", 2, func() error { return r.svc.ChangePassword(ctx, ip, sess, password, next) }},
		{"a password reset", 1, func() error { return r.svc.SetPassword(ctx, "cli", "admin", password) }},
		{"a new user", 1, func() error {
			_, err := r.svc.AddUser(ctx, "cli", "ops", password, Access{})
			return err
		}},
	} {
		hashes.Store(0)
		if err := c.run(); err != nil {
			t.Errorf("%s: %v", c.name, err)
		}
		if n := hashes.Load(); n != c.hashes {
			t.Errorf("%s: %d hashes, want %d", c.name, n, c.hashes)
		}
	}
}

// A burst of wrong sign-ins from one address gets the five guesses a lockout
// allows and no more, however many arrive together: an attempt counts before
// its password is checked.
func TestABurstGetsNoMoreGuesses(t *testing.T) {
	r := newRig(t)
	hashes := watchHashes(t, r.svc, r.st)
	var guesses atomic.Int64
	var wg sync.WaitGroup
	for range 30 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				_, err := r.svc.Login(context.Background(), ip, "admin", "wrong horse battery")
				var le *LockoutError
				switch {
				case errors.As(err, &le):
					return
				case errors.Is(err, ErrBadLogin):
					guesses.Add(1)
				case !errors.Is(err, ErrBusy):
					t.Errorf("a wrong sign-in = %v", err)
					return
				}
			}
		}()
	}
	wg.Wait()
	if h, g := hashes.Load(), guesses.Load(); h != ipFailures || g != ipFailures {
		t.Fatalf("the burst got %d hashes and %d answers, want %d of each", h, g, ipFailures)
	}
}

// While every slot is taken a sign-in is refused at once: no hash, no
// session, and no failure counted, for an unknown user too. A password change
// waits for its turn, until its request ends.
func TestAFullSlotRefusesWithoutHashing(t *testing.T) {
	r := newRig(t)
	ctx := context.Background()
	hashes := watchHashes(t, r.svc, r.st)
	before := r.user(t, "admin")
	for range maxHashes {
		r.svc.hashes.slots <- struct{}{}
	}
	for i := range ipFailures + 1 { // would lock the address out, were they counted
		for _, name := range []string{"admin", "nobody"} {
			if p, err := r.svc.Login(ctx, ip, name, password); !errors.Is(err, ErrBusy) || p.Cookie != "" {
				t.Fatalf("sign-in %d as %s = %v, want ErrBusy and no session", i+1, name, err)
			}
		}
	}
	short, cancel := context.WithTimeout(ctx, 50*time.Millisecond)
	defer cancel()
	who := Session{UserID: before.ID, Username: "admin"}
	if err := r.svc.ChangePassword(short, ip, who, password, "another horse battery"); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("a password change without a slot = %v", err)
	}
	if n := hashes.Load(); n != 0 || r.user(t, "admin").PasswordHash != before.PasswordHash {
		t.Fatalf("%d hashes ran without a slot, or the password changed", n)
	}
	if r.logs.Len() != 0 {
		t.Errorf("a refused sign-in was logged as a failed one: %q", r.logs.String())
	}

	for range maxHashes {
		<-r.svc.hashes.slots
	}
	if _, err := r.svc.Login(ctx, ip, "admin", password); err != nil {
		t.Fatalf("a sign-in with the slot free = %v", err)
	}
	if n := hashes.Load(); n != 1 {
		t.Fatalf("the sign-in cost %d hashes, want 1", n)
	}
}

// What happens to an account while its password is being checked wins: the
// check opens no session, and neither its renewed hash nor its new password
// replaces the one an admin set.
func TestAnAccountChangedDuringTheCheckWins(t *testing.T) {
	ctx := context.Background()
	old := HashPassword(password, Params{Time: 2, MemoryKiB: 32, Threads: 1})
	reset := HashPassword("set by an admin", cheap)
	setReset := func(tx *store.Tx, id int64) error { return tx.SetPassword(id, reset) }
	login := func(r *rig, _ store.User) error {
		p, err := r.svc.Login(ctx, ip, "admin", password)
		if p.Cookie != "" {
			return errors.New("a session was opened")
		}
		return err
	}
	change := func(r *rig, u store.User) error {
		return r.svc.ChangePassword(ctx, ip, Session{UserID: u.ID, Username: u.Username}, password, "another horse battery")
	}
	for _, c := range []struct {
		name  string
		event func(tx *store.Tx, id int64) error
		run   func(r *rig, u store.User) error
		want  error
		hash  string // stored afterwards
	}{
		{"password reset during a sign-in", setReset, login, ErrBusy, reset},
		{"user disabled during a sign-in", func(tx *store.Tx, id int64) error { return tx.SetUserDisabled(id, true) }, login, ErrBadLogin, old},
		{"password reset during a password change", setReset, change, ErrWrongPassword, reset},
	} {
		t.Run(c.name, func(t *testing.T) {
			r := newRig(t)
			r.setHash(t, "admin", old)
			u := r.user(t, "admin")
			done := false
			onHash(r.svc, func() {
				if done {
					return
				}
				done = true
				if err := r.st.Tx(ctx, func(tx *store.Tx) error { return c.event(tx, u.ID) }); err != nil {
					t.Error(err)
				}
			})
			if err := c.run(r, u); !errors.Is(err, c.want) {
				t.Errorf("= %v, want %v", err, c.want)
			}
			if r.user(t, "admin").PasswordHash != c.hash {
				t.Error("the stored password hash is not the one expected")
			}
		})
	}
}
