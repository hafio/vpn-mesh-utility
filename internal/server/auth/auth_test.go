package auth

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/hafio/vpn-mesh-utility/internal/server/store"
	"github.com/hafio/vpn-mesh-utility/internal/testfix"
)

const (
	ip       = "192.0.2.1"
	password = "correct horse battery"
)

type rig struct {
	svc   *Service
	st    *store.Store
	clock *testfix.Clock
	logs  bytes.Buffer
}

func newRig(t *testing.T) *rig {
	t.Helper()
	clock := testfix.NewClock(testfix.Epoch)
	st, err := store.Open(context.Background(), filepath.Join(t.TempDir(), "mesh.db"), store.Options{Now: clock.Now})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	sealer, err := NewSealer(bytes.Repeat([]byte{7}, 32))
	if err != nil {
		t.Fatal(err)
	}
	r := &rig{st: st, clock: clock}
	r.svc = New(Config{DB: st, Sealer: sealer, Now: clock.Now, Params: cheap, Log: slog.New(slog.NewTextHandler(&r.logs, nil))})
	if _, err := r.svc.AddUser(context.Background(), "cli", "admin", password, Access{Admin: true}); err != nil {
		t.Fatal(err)
	}
	return r
}

func (r *rig) user(t *testing.T, name string) store.User {
	t.Helper()
	var u store.User
	if err := r.st.Tx(context.Background(), func(tx *store.Tx) error {
		var err error
		u, err = tx.UserByName(name)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	return u
}

// enroll signs admin in and completes TOTP enrolment; it returns the
// session cookie and the authenticator secret.
func (r *rig) enroll(t *testing.T) (string, string) {
	t.Helper()
	ctx := context.Background()
	p, err := r.svc.Login(ctx, ip, "admin", password)
	if err != nil || !p.NeedsEnrollment || p.Session.TOTPOK {
		t.Fatalf("Login = %+v, %v", p, err)
	}
	key, err := r.svc.BeginEnrollment(ctx, p.Cookie)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(key.URL(), "otpauth://totp/meshctl:admin?") {
		t.Fatalf("otpauth URL %q", key.URL())
	}
	s, err := r.svc.ConfirmEnrollment(ctx, ip, p.Cookie, code(t, key.Secret(), r.clock.Now()))
	if err != nil || !s.TOTPOK || s.Username != "admin" || s.CSRF == "" {
		t.Fatalf("ConfirmEnrollment = %+v, %v", s, err)
	}
	return p.Cookie, key.Secret()
}

func TestSignInWithEnrolment(t *testing.T) {
	r := newRig(t)
	cookie, _ := r.enroll(t)
	s, err := r.svc.Authorize(context.Background(), cookie)
	if err != nil || s.Username != "admin" {
		t.Fatalf("Authorize = %+v, %v", s, err)
	}
	if u := r.user(t, "admin"); !u.TOTPEnrolled || bytes.Contains(u.TOTPSecret, []byte("otpauth")) {
		t.Fatalf("user after enrolment %+v", u)
	}
	if _, err := r.svc.BeginEnrollment(context.Background(), cookie); !errors.Is(err, ErrHasTOTP) {
		t.Fatalf("a second enrolment = %v", err)
	}
}

func TestSecondFactorAndReplay(t *testing.T) {
	r := newRig(t)
	ctx := context.Background()
	_, secret := r.enroll(t)
	r.clock.Advance(time.Minute)
	p, err := r.svc.Login(ctx, ip, "admin", password)
	if err != nil || p.NeedsEnrollment {
		t.Fatalf("Login = %+v, %v", p, err)
	}
	if _, err := r.svc.Authorize(ctx, p.Cookie); !errors.Is(err, ErrNoSession) {
		t.Fatalf("a pending session must not authorize: %v", err)
	}
	if _, err := r.svc.SecondFactor(ctx, ip, p.Cookie, "000000"); !errors.Is(err, ErrBadCode) {
		t.Fatalf("wrong code = %v", err)
	}
	c := code(t, secret, r.clock.Now())
	if _, err := r.svc.SecondFactor(ctx, ip, p.Cookie, c); err != nil {
		t.Fatal(err)
	}
	// The same code on another login is a replay.
	p2, err := r.svc.Login(ctx, ip, "admin", password)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := r.svc.SecondFactor(ctx, ip, p2.Cookie, c); !errors.Is(err, store.ErrTOTPReplay) {
		t.Fatalf("a reused code = %v, want ErrTOTPReplay", err)
	}
}

func TestLoginRefusals(t *testing.T) {
	r := newRig(t)
	ctx := context.Background()
	if _, err := r.svc.AddUser(ctx, "cli", "boss", password, Access{Admin: true}); err != nil {
		t.Fatal(err)
	}
	if err := r.svc.SetDisabled(ctx, "cli", "admin", true); err != nil {
		t.Fatal(err)
	}
	for name, attempt := range map[string][2]string{
		"unknown user":   {"nobody", password},
		"wrong password": {"admin", "wrong horse battery"},
		"disabled user":  {"admin", password},
	} {
		if _, err := r.svc.Login(ctx, ip, attempt[0], attempt[1]); !errors.Is(err, ErrBadLogin) {
			t.Errorf("%s: Login = %v, want the one ErrBadLogin", name, err)
		}
	}
}

func TestLoginLocksOutAfterFiveFailures(t *testing.T) {
	r := newRig(t)
	ctx := context.Background()
	for i := 0; i < ipFailures; i++ {
		if _, err := r.svc.Login(ctx, ip, "admin", "wrong horse battery"); !errors.Is(err, ErrBadLogin) {
			t.Fatalf("attempt %d = %v", i+1, err)
		}
	}
	var le *LockoutError
	if _, err := r.svc.Login(ctx, ip, "admin", password); !errors.As(err, &le) {
		t.Fatalf("the right password while locked out = %v", err)
	}
	r.clock.Advance(ipLockout)
	if _, err := r.svc.Login(ctx, ip, "admin", password); err != nil {
		t.Fatalf("after the lockout: %v", err)
	}
}

// The right password does not forgive wrong codes: signing in again between
// guesses would leave the second factor without a limit. Both counts reach
// their lockout, which refuses the right code too; only a complete sign-in
// clears them (amendment A65).
func TestAPasswordDoesNotForgiveWrongCodes(t *testing.T) {
	ctx := context.Background()
	for _, c := range []struct {
		name  string
		limit int
		from  func(i int) string // the address of guess i
		later string             // the address of what the lockout refuses
	}{
		{"one address", ipFailures, func(int) string { return ip }, ip},
		{"one username from many addresses", userFailures, func(i int) string { return fmt.Sprintf("198.51.100.%d", i) }, "203.0.113.1"},
	} {
		t.Run(c.name, func(t *testing.T) {
			r := newRig(t)
			_, secret := r.enroll(t)
			r.clock.Advance(time.Minute)
			// guess signs in and sends a wrong code, n times over; it returns
			// the last session, which still waits for its code.
			guess := func(n int) string {
				t.Helper()
				cookie := ""
				for i := range n {
					p, err := r.svc.Login(ctx, c.from(i), "admin", password)
					if err != nil {
						t.Fatalf("sign-in %d = %v", i+1, err)
					}
					if _, err := r.svc.SecondFactor(ctx, c.from(i), p.Cookie, "000000"); !errors.Is(err, ErrBadCode) {
						t.Fatalf("wrong code %d = %v", i+1, err)
					}
					cookie = p.Cookie
				}
				return cookie
			}

			// One short of the limit, then a complete sign-in: all forgiven.
			cookie := guess(c.limit - 1)
			if _, err := r.svc.SecondFactor(ctx, c.from(0), cookie, code(t, secret, r.clock.Now())); err != nil {
				t.Fatalf("the right code after %d wrong ones = %v", c.limit-1, err)
			}
			r.clock.Advance(time.Minute) // a fresh TOTP step

			cookie = guess(c.limit)
			var le *LockoutError
			if _, err := r.svc.Login(ctx, c.later, "admin", password); !errors.As(err, &le) {
				t.Fatalf("a sign-in after %d wrong codes = %v, want a lockout", c.limit, err)
			}
			if _, err := r.svc.SecondFactor(ctx, c.later, cookie, code(t, secret, r.clock.Now())); !errors.As(err, &le) {
				t.Fatalf("the right code after %d wrong ones = %v, want a lockout", c.limit, err)
			}
		})
	}
}

// A confirmed enrolment completes the first sign-in, so it clears the counts
// as a code does.
func TestAConfirmedEnrolmentClearsTheCounts(t *testing.T) {
	r := newRig(t)
	ctx := context.Background()
	wrong := func() {
		t.Helper()
		for i := range ipFailures - 1 {
			if _, err := r.svc.Login(ctx, ip, "admin", "wrong horse battery"); !errors.Is(err, ErrBadLogin) {
				t.Fatalf("wrong password %d = %v", i+1, err)
			}
		}
	}
	wrong()
	r.enroll(t)
	wrong()
	if _, err := r.svc.Login(ctx, ip, "admin", password); err != nil {
		t.Fatalf("a sign-in after %d failures = %v", ipFailures-1, err)
	}
}

// Every failed password and code, and the start of a lockout, is logged with
// the address and, when a user of that name exists, the username. Nothing that
// was typed is: people type passwords into the username field. A sign-in that
// works, or is refused by the lockout, is not logged.
func TestFailedSignInsLeaveATrace(t *testing.T) {
	r := newRig(t)
	ctx := context.Background()
	const wrong, wrongCode, typed = "wrong horse battery", "135790", "typed-in-the-wrong-field"
	_, secret := r.enroll(t)
	r.clock.Advance(time.Minute)
	if r.logs.Len() != 0 {
		t.Fatalf("a sign-in without a failure logged %q", r.logs.String())
	}

	for _, name := range []string{"admin", typed} {
		if _, err := r.svc.Login(ctx, ip, name, wrong); !errors.Is(err, ErrBadLogin) {
			t.Fatalf("a wrong password = %v", err)
		}
	}
	p, err := r.svc.Login(ctx, ip, "admin", password)
	if err != nil {
		t.Fatal(err)
	}
	for range ipFailures - 2 {
		if _, err := r.svc.SecondFactor(ctx, ip, p.Cookie, wrongCode); !errors.Is(err, ErrBadCode) {
			t.Fatalf("a wrong code = %v", err)
		}
	}
	var le *LockoutError
	if _, err := r.svc.Login(ctx, ip, "admin", password); !errors.As(err, &le) {
		t.Fatalf("after %d failures = %v", ipFailures, err)
	}

	secrets := map[string]string{"password": password, "wrong password": wrong, "wrong code": wrongCode, "unknown username": typed,
		"session cookie": p.Cookie, "authenticator secret": secret}
	check := func(what string, want ...string) {
		t.Helper()
		got := strings.Split(strings.TrimSuffix(r.logs.String(), "\n"), "\n")
		if len(got) != len(want) {
			t.Fatalf("%s: %d log lines, want %d:\n%s", what, len(got), len(want), r.logs.String())
		}
		for i := range want {
			if !strings.HasSuffix(got[i], want[i]) {
				t.Errorf("%s: log line %d = %q, want it to end in %q", what, i+1, got[i], want[i])
			}
		}
		for name, s := range secrets {
			if strings.Contains(r.logs.String(), s) {
				t.Errorf("%s: the %s reached the log", what, name)
			}
		}
	}
	const wrongPassword = `level=WARN msg="failed sign-in" step=password `
	const badCode = `level=WARN msg="failed sign-in" step=code user=admin ip=192.0.2.1`
	check("one address",
		wrongPassword+`user=admin ip=192.0.2.1`,
		wrongPassword+`user=(unknown) ip=192.0.2.1`,
		badCode, badCode, badCode,
		`level=WARN msg="sign-in lockout: too many failures from one address" user=admin ip=192.0.2.1 until=2026-10-12T08:16:00.000Z`)

	r.clock.Advance(userWindow) // the failures above no longer count
	for name, logged := range map[string]string{"admin": "admin", typed: "(unknown)"} {
		r.logs.Reset()
		var want []string
		for i := range userFailures {
			from := fmt.Sprintf("198.51.100.%d", i)
			if _, err := r.svc.Login(ctx, from, name, wrong); !errors.Is(err, ErrBadLogin) {
				t.Fatalf("failure %d for one username = %v", i+1, err)
			}
			want = append(want, wrongPassword+"user="+logged+" ip="+from)
		}
		check("one username", append(want,
			`level=WARN msg="sign-in lockout: too many failures for one username" user=`+logged+` ip=198.51.100.19 until=2026-10-12T10:01:00.000Z`)...)
	}
}

// cancelDB cancels a request once its transaction has begun, so the first
// statement in it fails.
type cancelDB struct {
	DB
	cancel context.CancelFunc
}

func (c cancelDB) Tx(ctx context.Context, fn func(*store.Tx) error) error {
	return c.DB.Tx(ctx, func(tx *store.Tx) error {
		c.cancel()
		return fn(tx)
	})
}

// The web UI logs what fails in the store during a sign-in or the setup, so
// the error carries the cause and not the username that was typed. It is no
// failed sign-in.
func TestAStoreFailureDoesNotNameTheUser(t *testing.T) {
	r := newRig(t)
	const typed = "typed-in-the-wrong-field"
	during := func(run func(ctx context.Context, db DB) error) error {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		return run(ctx, cancelDB{r.st, cancel})
	}
	for what, err := range map[string]error{
		"a sign-in": during(func(ctx context.Context, db DB) error {
			r.svc.db = db
			_, err := r.svc.Login(ctx, ip, typed, password)
			return err
		}),
		"a new user": during(func(ctx context.Context, db DB) error {
			return db.Tx(ctx, func(tx *store.Tx) error { return insertUser(tx, ActorSetup, &store.User{Username: typed}) })
		}),
	} {
		if !errors.Is(err, context.Canceled) || strings.Contains(err.Error(), typed) {
			t.Errorf("%s that fails in the store = %v, want the cause without the username", what, err)
		}
	}
	if n := len(r.svc.lock.ips) + len(r.svc.lock.users); n != 0 || r.logs.Len() != 0 {
		t.Errorf("a store failure counted as a failed sign-in: %d entries, log %q", n, r.logs.String())
	}
}

func TestLoginUpgradesAnOldHash(t *testing.T) {
	r := newRig(t)
	old := HashPassword(password, Params{Time: 2, MemoryKiB: 32, Threads: 1})
	// Read the id first: the store has one connection, so a lookup inside
	// the transaction below would wait for it forever.
	id := r.user(t, "admin").ID
	if err := r.st.Tx(context.Background(), func(tx *store.Tx) error { return tx.SetPassword(id, old) }); err != nil {
		t.Fatal(err)
	}
	if _, err := r.svc.Login(context.Background(), ip, "admin", password); err != nil {
		t.Fatal(err)
	}
	h := r.user(t, "admin").PasswordHash
	if h == old || !strings.Contains(h, "m=64,t=1,p=1") {
		t.Fatalf("hash after login %q, want it re-made with the service's parameters", h)
	}
}

func TestSessionExpiry(t *testing.T) {
	r := newRig(t)
	ctx := context.Background()
	cookie, _ := r.enroll(t)

	// Idle: each use slides the expiry, 12 h of silence ends it.
	r.clock.Advance(IdleTimeout - time.Minute)
	if _, err := r.svc.Authorize(ctx, cookie); err != nil {
		t.Fatalf("within the idle window: %v", err)
	}
	r.clock.Advance(IdleTimeout)
	if _, err := r.svc.Authorize(ctx, cookie); !errors.Is(err, ErrNoSession) {
		t.Fatalf("after 12 h idle: %v", err)
	}

	// Absolute: even a session used every hour ends after 7 days.
	cookie, _ = r.secondLogin(t)
	start := r.clock.Now()
	for r.clock.Now().Sub(start) < AbsoluteTimeout-time.Hour {
		r.clock.Advance(time.Hour)
		if _, err := r.svc.Authorize(ctx, cookie); err != nil {
			t.Fatalf("active session ended early at %s: %v", r.clock.Now().Sub(start), err)
		}
	}
	r.clock.Advance(time.Hour)
	if _, err := r.svc.Authorize(ctx, cookie); !errors.Is(err, ErrNoSession) {
		t.Fatalf("after 7 days: %v", err)
	}
}

// secondLogin signs admin in again with the enrolled authenticator.
func (r *rig) secondLogin(t *testing.T) (string, Session) {
	t.Helper()
	ctx := context.Background()
	u := r.user(t, "admin")
	secret, err := r.svc.sealer.Open(u.ID, u.TOTPSecret)
	if err != nil {
		t.Fatal(err)
	}
	r.clock.Advance(time.Minute) // a fresh TOTP step
	p, err := r.svc.Login(ctx, ip, "admin", password)
	if err != nil {
		t.Fatal(err)
	}
	s, err := r.svc.SecondFactor(ctx, ip, p.Cookie, code(t, secret, r.clock.Now()))
	if err != nil {
		t.Fatal(err)
	}
	return p.Cookie, s
}

func TestTheSecondFactorWindowIsFiveMinutes(t *testing.T) {
	r := newRig(t)
	p, err := r.svc.Login(context.Background(), ip, "admin", password)
	if err != nil {
		t.Fatal(err)
	}
	r.clock.Advance(TOTPWindow)
	if _, err := r.svc.BeginEnrollment(context.Background(), p.Cookie); !errors.Is(err, ErrNoSession) {
		t.Fatalf("after the window: %v", err)
	}
}

func TestAccountChangesEndSessions(t *testing.T) {
	r := newRig(t)
	ctx := context.Background()
	cookie, _ := r.enrollOrLogin(t)
	if err := r.svc.ResetTOTP(ctx, "cli", "admin"); err != nil {
		t.Fatal(err)
	}
	if _, err := r.svc.Authorize(ctx, cookie); !errors.Is(err, ErrNoSession) {
		t.Fatalf("a session survived a TOTP reset: %v", err)
	}
	if u := r.user(t, "admin"); u.TOTPEnrolled || u.TOTPSecret != nil {
		t.Fatalf("ResetTOTP left %+v", u)
	}
	cookie, _ = r.enrollOrLogin(t)
	if err := r.svc.SetPassword(ctx, "cli", "admin", "another horse battery"); err != nil {
		t.Fatal(err)
	}
	if _, err := r.svc.Authorize(ctx, cookie); !errors.Is(err, ErrNoSession) {
		t.Fatalf("a session survived a password change: %v", err)
	}
	var audit []store.AuditEntry
	if err := r.st.Tx(ctx, func(tx *store.Tx) error {
		var err error
		audit, err = tx.AuditLog(10, 0)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if len(audit) != 5 || audit[0].Action != "user.passwd" || audit[2].Action != "user.reset_totp" {
		t.Fatalf("audit %+v", audit)
	}
	for _, a := range audit {
		if strings.Contains(a.Detail, "horse") {
			t.Fatalf("a password reached the audit log: %+v", a)
		}
	}
}

// enrollOrLogin returns a full session whatever the account's state.
func (r *rig) enrollOrLogin(t *testing.T) (string, Session) {
	t.Helper()
	if !r.user(t, "admin").TOTPEnrolled {
		cookie, _ := r.enroll(t)
		s, err := r.svc.Authorize(context.Background(), cookie)
		if err != nil {
			t.Fatal(err)
		}
		return cookie, s
	}
	return r.secondLogin(t)
}

func TestAccountManagementValidates(t *testing.T) {
	r := newRig(t)
	ctx := context.Background()
	if _, err := r.svc.AddUser(ctx, "cli", "admin", password, Access{}); !errors.Is(err, ErrUserExists) {
		t.Fatalf("duplicate user = %v", err)
	}
	for _, name := range []string{"Admin", "a b", "x;rm", ""} {
		if _, err := r.svc.AddUser(ctx, "cli", name, password, Access{}); err == nil {
			t.Errorf("AddUser(%q) accepted", name)
		}
	}
	if _, err := r.svc.AddUser(ctx, "cli", "ops", "short", Access{}); err == nil {
		t.Fatal("a short password was accepted")
	}
	if err := r.svc.ResetTOTP(ctx, "cli", "ghost"); err == nil || !strings.Contains(err.Error(), "does not exist") {
		t.Fatalf("ResetTOTP of an unknown user = %v", err)
	}
	cli := New(Config{DB: r.st, Now: r.clock.Now, Params: cheap})
	if _, err := cli.SecondFactor(ctx, ip, "x", "123456"); !errors.Is(err, ErrNoSealer) {
		t.Fatalf("a service without a sealer = %v", err)
	}
}

func TestCookieAndCSRF(t *testing.T) {
	w := httptest.NewRecorder()
	SetCookie(w, strings.Repeat("a", 43))
	c := w.Result().Cookies()[0]
	if c.Name != "__Host-meshctl" || !c.HttpOnly || !c.Secure || c.SameSite != http.SameSiteStrictMode || c.Path != "/" || c.Domain != "" {
		t.Fatalf("cookie %+v", c)
	}
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.AddCookie(c)
	if CookieValue(r) != c.Value {
		t.Fatal("CookieValue did not read the cookie")
	}
	r.Header.Set("Cookie", CookieName+"=bad;value")
	if CookieValue(r) != "" {
		t.Fatal("a malformed cookie was accepted")
	}
	w = httptest.NewRecorder()
	ClearCookie(w)
	if w.Result().Cookies()[0].MaxAge >= 0 {
		t.Fatal("ClearCookie must expire the cookie")
	}

	s := Session{CSRF: "token-123"}
	form := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(url.Values{CSRFField: {"token-123"}}.Encode()))
	form.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	header := httptest.NewRequest(http.MethodPost, "/", nil)
	header.Header.Set(CSRFHeader, "token-123")
	wrong := httptest.NewRequest(http.MethodPost, "/", nil)
	wrong.Header.Set(CSRFHeader, "token-124")
	missing := httptest.NewRequest(http.MethodPost, "/", nil)
	for name, c := range map[string]struct {
		r    *http.Request
		want bool
	}{"form": {form, true}, "header": {header, true}, "wrong": {wrong, false}, "missing": {missing, false}} {
		if got := s.CheckCSRF(c.r); got != c.want {
			t.Errorf("%s: CheckCSRF = %v", name, got)
		}
	}
}

func TestLogout(t *testing.T) {
	r := newRig(t)
	cookie, _ := r.enroll(t)
	if err := r.svc.Logout(context.Background(), cookie); err != nil {
		t.Fatal(err)
	}
	if _, err := r.svc.Authorize(context.Background(), cookie); !errors.Is(err, ErrNoSession) {
		t.Fatalf("after logout: %v", err)
	}
	if err := r.svc.Logout(context.Background(), "not a cookie"); err != nil {
		t.Fatalf("logout of garbage = %v", err)
	}
}

func TestEnrolmentReusesItsSecretAndPeekDoesNotSlide(t *testing.T) {
	r := newRig(t)
	ctx := context.Background()
	p, err := r.svc.Login(ctx, ip, "admin", password)
	if err != nil {
		t.Fatal(err)
	}
	if cur, err := r.svc.Current(ctx, p.Cookie); err != nil || cur.TOTPOK || cur.Username != "admin" {
		t.Fatalf("Current of a pending session = %+v, %v", cur, err)
	}
	if _, err := r.svc.Peek(ctx, p.Cookie); !errors.Is(err, ErrNoSession) {
		t.Fatalf("Peek of a pending session = %v", err)
	}
	k1, err := r.svc.BeginEnrollment(ctx, p.Cookie)
	if err != nil {
		t.Fatal(err)
	}
	k2, err := r.svc.BeginEnrollment(ctx, p.Cookie)
	if err != nil || k2.Secret() != k1.Secret() {
		t.Fatal("a reloaded enrolment page must show the same secret")
	}
	if _, err := r.svc.ConfirmEnrollment(ctx, ip, p.Cookie, code(t, k1.Secret(), r.clock.Now())); err != nil {
		t.Fatal(err)
	}
	before, _ := r.svc.Current(ctx, p.Cookie)
	r.clock.Advance(time.Hour)
	if _, err := r.svc.Peek(ctx, p.Cookie); err != nil {
		t.Fatal(err)
	}
	if after, _ := r.svc.Current(ctx, p.Cookie); !after.ExpiresAt.Equal(before.ExpiresAt) {
		t.Fatal("Peek extended the session")
	}
	if _, err := r.svc.Authorize(ctx, p.Cookie); err != nil {
		t.Fatal(err)
	}
	if after, _ := r.svc.Current(ctx, p.Cookie); !after.ExpiresAt.After(before.ExpiresAt) {
		t.Fatal("Authorize did not extend the session")
	}
}

func TestChangePassword(t *testing.T) {
	r := newRig(t)
	ctx := context.Background()
	cookie, s := r.enrollOrLogin(t)
	if err := r.svc.ChangePassword(ctx, ip, s, "wrong horse battery", "another horse battery"); err == nil {
		t.Fatal("a wrong current password was accepted")
	}
	if err := r.svc.ChangePassword(ctx, ip, s, password, "short"); err == nil {
		t.Fatal("a short new password was accepted")
	}
	if err := r.svc.ChangePassword(ctx, ip, s, password, "another horse battery"); err != nil {
		t.Fatal(err)
	}
	if _, err := r.svc.Authorize(ctx, cookie); !errors.Is(err, ErrNoSession) {
		t.Fatal("the changing session must end too")
	}
	if _, err := r.svc.Login(ctx, ip, "admin", "another horse battery"); err != nil {
		t.Fatalf("sign-in with the new password: %v", err)
	}
	if users, err := r.svc.Users(ctx); err != nil || len(users) != 1 {
		t.Fatalf("Users = %v, %v", users, err)
	}
}

// A wrong current password counts as a failed sign-in (amendment A65): after
// five, the right one is refused too until the lockout ends. The session goes
// on.
func TestPasswordChangesAreThrottled(t *testing.T) {
	r := newRig(t)
	ctx := context.Background()
	cookie, s := r.enrollOrLogin(t)
	change := func(current string) error {
		return r.svc.ChangePassword(ctx, ip, s, current, "another horse battery")
	}
	for i := range ipFailures {
		if err := change("wrong horse battery"); !errors.Is(err, ErrWrongPassword) {
			t.Fatalf("wrong current password %d = %v", i+1, err)
		}
	}
	before := r.user(t, "admin").PasswordHash
	var le *LockoutError
	if err := change(password); !errors.As(err, &le) || r.user(t, "admin").PasswordHash != before {
		t.Fatalf("the right one after %d wrong ones = %v, want a lockout and no change", ipFailures, err)
	}
	if _, err := r.svc.Authorize(ctx, cookie); err != nil {
		t.Fatalf("the lockout ended the session: %v", err)
	}
	logs := r.logs.String()
	if n := strings.Count(logs, `step="current password" user=admin ip=`+ip); n != ipFailures || !strings.Contains(logs, "sign-in lockout") {
		t.Fatalf("%d of %d failures are in the log:\n%s", n, ipFailures, logs)
	}
	r.clock.Advance(ipLockout)
	if err := change(password); err != nil {
		t.Fatalf("the right one after the lockout = %v", err)
	}
}

// Who manages what (amendment A49): the first user is an admin (one asked
// for a single mesh is refused), a later one gets what is asked; a session
// carries its user's role and grants, read afresh each time; the last admin
// is neither demoted nor disabled; grants name real users and meshes, are
// audited in their mesh, and a revoke of none is no change.
func TestAdminsAndGrants(t *testing.T) {
	r := newRig(t)
	ctx := context.Background()
	cookie, s := r.enrollOrLogin(t)
	if !s.Admin || len(s.Meshes) != 0 || !s.CanManage(store.FirstMesh) || !s.CanManage(99) {
		t.Fatalf("the admin's session = %+v", s)
	}
	ops, err := r.svc.AddUser(ctx, "cli", "ops", password, Access{})
	if err != nil || ops.Admin {
		t.Fatalf("a second user = %+v, %v", ops, err)
	}
	if boss, err := r.svc.AddUser(ctx, "cli", "boss", password, Access{Admin: true}); err != nil || !boss.Admin {
		t.Fatalf("an admin = %+v, %v", boss, err)
	}
	if err := r.svc.Grant(ctx, "cli", "ops", "default"); err != nil {
		t.Fatal(err)
	}
	if g, err := r.svc.Grants(ctx); err != nil || strings.Join(g[ops.ID], ",") != "default" {
		t.Fatalf("Grants = %v, %v", g, err)
	}

	// The admin is demoted and granted the first mesh: the session follows.
	if err := r.svc.SetAdmin(ctx, "cli", "admin", false); err != nil {
		t.Fatal(err)
	}
	if err := r.svc.Grant(ctx, "cli", "admin", "default"); err != nil {
		t.Fatal(err)
	}
	if s, err := r.svc.Authorize(ctx, cookie); err != nil || s.Admin || len(s.Meshes) != 1 || !s.CanManage(store.FirstMesh) || s.CanManage(99) {
		t.Fatalf("the demoted session = %+v, %v", s, err)
	}
	if s, err := r.svc.Current(ctx, cookie); err != nil || s.Admin || len(s.Meshes) != 1 {
		t.Fatalf("Current = %+v, %v", s, err)
	}
	if err := r.svc.SetAdmin(ctx, "cli", "boss", false); !errors.Is(err, ErrLastAdmin) {
		t.Fatalf("demoting the last admin = %v", err)
	}
	if err := r.svc.SetDisabled(ctx, "cli", "boss", true); !errors.Is(err, ErrLastAdmin) {
		t.Fatalf("disabling the last admin = %v", err)
	}
	if err := r.svc.SetAdmin(ctx, "cli", "admin", true); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		user, mesh string
		want       error
	}{{"ops", "lab", ErrNoMesh}, {"ghost", "default", ErrNoUser}} {
		if err := r.svc.Grant(ctx, "cli", c.user, c.mesh); !errors.Is(err, c.want) {
			t.Errorf("Grant(%s, %s) = %v, want %v", c.user, c.mesh, err, c.want)
		}
	}
	if err := r.svc.Grant(ctx, "cli", "ops", "Lab!"); err == nil {
		t.Error("a bad mesh name was granted")
	}
	if err := r.svc.SetAdmin(ctx, "cli", "Bad Name", true); err == nil {
		t.Error("a bad user name was made an admin")
	}
	for range 2 {
		if err := r.svc.Revoke(ctx, "cli", "ops", "default"); err != nil {
			t.Fatal(err)
		}
	}
	if g, err := r.svc.Grants(ctx); err != nil || len(g[ops.ID]) != 0 {
		t.Fatalf("Grants after the revoke = %v, %v", g, err)
	}
	var own, all []store.AuditEntry
	if err := r.st.MeshTx(ctx, store.FirstMesh, func(tx *store.MeshTx) error {
		if own, err = tx.OwnAuditLog(20, 0); err != nil {
			return err
		}
		all, err = tx.AuditLog(20, 0)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if len(own) != 3 || own[0].Action != "user.revoke" || own[1].Action != "user.grant" || own[2].Action != "user.grant" {
		t.Errorf("the mesh's own audit = %+v", own)
	}
	if !slices.ContainsFunc(all, func(e store.AuditEntry) bool { return e.Action == "user.unadmin" && e.Target == "admin" }) {
		t.Errorf("no user.unadmin among %+v", all)
	}

	// The first user is an admin: one asked for a mesh is not added.
	for _, c := range []struct {
		a     Access
		admin bool
		mesh  string
		err   error
	}{
		{Access{}, true, "", nil},
		{Access{Admin: true}, true, "", nil},
		{Access{Mesh: "default"}, false, "", ErrFirstAdmin},
	} {
		st, err := store.Open(ctx, filepath.Join(t.TempDir(), "mesh.db"), store.Options{Now: r.clock.Now})
		if err != nil {
			t.Fatal(err)
		}
		svc := New(Config{DB: st, Now: r.clock.Now, Params: cheap})
		u, err := svc.AddUser(ctx, "cli", "first", password, c.a)
		g, gerr := svc.Grants(ctx)
		users, uerr := svc.Users(ctx)
		_ = st.Close()
		if !errors.Is(err, c.err) || gerr != nil || uerr != nil || u.Admin != c.admin || strings.Join(g[u.ID], ",") != c.mesh ||
			(c.err != nil) != (len(users) == 0) {
			t.Errorf("AddUser(%+v) on an empty control plane = %+v, %v; grants %v, users %d", c.a, u, err, g, len(users))
		}
	}
	if _, err := r.svc.AddUser(ctx, "cli", "both", password, Access{Admin: true, Mesh: "default"}); err == nil || !strings.Contains(err.Error(), "not both") {
		t.Fatalf("an admin for one mesh = %v", err)
	}
	if _, err := r.svc.AddUser(ctx, "cli", "bad", password, Access{Mesh: "Lab!"}); err == nil {
		t.Fatal("a bad mesh name was granted")
	}

	// A later user added for a mesh manages it alone.
	if _, err := r.svc.AddUser(ctx, "cli", "lost", password, Access{Mesh: "none"}); !errors.Is(err, ErrNoMesh) {
		t.Fatalf("a user for no such mesh = %v", err)
	}
	carol, err := r.svc.AddUser(ctx, "cli", "carol", password, Access{Mesh: "default"})
	if g, gerr := r.svc.Grants(ctx); err != nil || gerr != nil || carol.Admin || strings.Join(g[carol.ID], ",") != "default" {
		t.Fatalf("a user for one mesh = %+v, %v; grants %v, %v", carol, err, g, gerr)
	}
}
