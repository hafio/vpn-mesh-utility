package auth

import (
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"
)

// Login throttling (spec S8.4, amendment A65): 5 failures from one address
// within 15 minutes lock that address out for 15 minutes; 20 failures for one
// username within an hour lock the username until the oldest of them is an
// hour old, whichever addresses they came from. A wrong password (the current
// one of a password change too), a wrong authenticator code and a wrong setup
// code are each a failure, and only a complete sign-in clears the counts.
const (
	ipFailures   = 5
	ipWindow     = 15 * time.Minute
	ipLockout    = 15 * time.Minute
	userFailures = 20
	userWindow   = time.Hour
	// maxTracked bounds the lockout's memory; quiet entries are dropped
	// first.
	maxTracked = 10000
)

// LockoutError says how long a login is refused.
type LockoutError struct {
	Until time.Time
}

func (e *LockoutError) Error() string {
	return fmt.Sprintf("too many failed sign-ins; try again after %s", e.Until.Format(time.RFC3339))
}

// Attempt is one password or code that Begin let in to be checked. It counts
// as a failure from then on, so a burst cannot pass the limit together. It
// ends in Fail, TakeBack or Succeed.
type Attempt struct {
	ip, user string
	at       time.Time
	// failed is false while the attempt is open, still being checked.
	failed bool
}

// failures are the attempts that count against one address or username, the
// oldest first, and the end of the lockout they started.
type failures struct {
	tries []*Attempt
	until time.Time
}

// open reports whether one of the attempts is still being checked.
func (f *failures) open() bool {
	return slices.ContainsFunc(f.tries, func(a *Attempt) bool { return !a.failed })
}

// Lockout counts failed sign-ins per address and per username.
type Lockout struct {
	mu    sync.Mutex
	ips   map[string]*failures
	users map[string]*failures
}

// NewLockout returns an empty lockout.
func NewLockout() *Lockout {
	return &Lockout{ips: map[string]*failures{}, users: map[string]*failures{}}
}

// Begin counts an attempt from ip to sign in as user and lets it in, both
// under one lock. It refuses with a *LockoutError when either is locked out at
// now, and with ErrBusy when attempts that are still open fill the count:
// whether they lock it out is not known yet.
func (l *Lockout) Begin(ip, user string, now time.Time) (*Attempt, error) {
	a := &Attempt{ip: ip, user: strings.ToLower(clip(user)), at: now}
	l.mu.Lock()
	defer l.mu.Unlock()
	until, open := time.Time{}, false
	for _, f := range []*failures{l.ips[a.ip], l.users[a.user]} {
		switch {
		case f == nil || !now.Before(f.until):
			// not locked out
		case f.open():
			open = true
		case f.until.After(until):
			until = f.until
		}
	}
	if !until.IsZero() {
		return nil, &LockoutError{Until: until}
	}
	if open {
		return nil, ErrBusy
	}
	if f := record(l.ips, a.ip, a, ipWindow); len(f.tries) >= ipFailures {
		f.until = now.Add(ipLockout)
	}
	if f := record(l.users, a.user, a, userWindow); len(f.tries) >= userFailures {
		f.until = f.tries[0].at.Add(userWindow)
	}
	return a, nil
}

// Fail ends an attempt that failed; it goes on counting. byIP and byUser are
// when the lockouts end that this failure started, zero for none. The memory
// is swept here, not in Begin, which every attempt of a flood passes and which
// SecondFactor calls inside a store transaction.
func (l *Lockout) Fail(a *Attempt) (byIP, byUser time.Time) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if len(l.ips)+len(l.users) >= maxTracked {
		l.sweep(a.at)
	}
	a.failed = true
	return l.ips[a.ip].started(a, ipFailures), l.users[a.user].started(a, userFailures)
}

// started is the end of the lockout that a, the last of the attempts to fail,
// completed; zero for none.
func (f *failures) started(a *Attempt, limit int) time.Time {
	if f == nil || len(f.tries) < limit || f.open() || !slices.Contains(f.tries, a) {
		return time.Time{}
	}
	return f.until
}

// TakeBack ends an attempt that was no failure: the password was right, or
// nothing was checked. Only this attempt stops counting. The failures before
// it stay: whoever has the password could otherwise guess codes without end.
func (l *Lockout) TakeBack(a *Attempt) {
	l.mu.Lock()
	defer l.mu.Unlock()
	remove(l.ips, a.ip, a)
	remove(l.users, a.user, a)
}

// Succeed ends the attempt that completed a sign-in, second factor included,
// and clears its address's and its username's counts.
func (l *Lockout) Succeed(a *Attempt) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.ips, a.ip)
	delete(l.users, a.user)
}

func record(m map[string]*failures, key string, a *Attempt, window time.Duration) *failures {
	f := m[key]
	if f == nil {
		f = &failures{}
		m[key] = f
	}
	f.tries = append(slices.DeleteFunc(f.tries, func(t *Attempt) bool { return a.at.Sub(t.at) >= window }), a)
	return f
}

func remove(m map[string]*failures, key string, a *Attempt) {
	f := m[key]
	if f == nil {
		return
	}
	i := slices.Index(f.tries, a)
	if i < 0 {
		return // cleared by a complete sign-in, or too old to count
	}
	f.tries = slices.Delete(f.tries, i, i+1)
	f.until = time.Time{} // under the limit again
	if len(f.tries) == 0 {
		delete(m, key)
	}
}

// sweep drops entries with no recent attempt and no live lockout.
func (l *Lockout) sweep(now time.Time) {
	for _, m := range []map[string]*failures{l.ips, l.users} {
		for k, f := range m {
			if now.After(f.until) && (len(f.tries) == 0 || now.Sub(f.tries[len(f.tries)-1].at) >= userWindow) {
				delete(m, k)
			}
		}
	}
}

// clip bounds a username as a client sent it, for the counts. A real one has
// 32 characters at most.
func clip(name string) string { return fmt.Sprintf("%.64s", name) }
