package auth

import (
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/hafio/vpn-mesh-utility/internal/testfix"
)

// fail makes one failed attempt and returns the ends of the lockouts it
// started.
func fail(t *testing.T, l *Lockout, ip, user string, now time.Time) (byIP, byUser time.Time) {
	t.Helper()
	a, err := l.Begin(ip, user, now)
	if err != nil {
		t.Fatalf("an attempt from %s refused: %v", ip, err)
	}
	return l.Fail(a)
}

// probe asks whether an attempt would be let in, without leaving one.
func probe(l *Lockout, ip, user string, now time.Time) error {
	a, err := l.Begin(ip, user, now)
	if err == nil {
		l.TakeBack(a)
	}
	return err
}

func TestLockoutPerAddress(t *testing.T) {
	l := NewLockout()
	now := testfix.Epoch
	for i := range ipFailures {
		byIP, byUser := fail(t, l, "192.0.2.1", "admin", now)
		if started := byIP.Equal(now.Add(ipLockout)); started != (i == ipFailures-1) || !byUser.IsZero() {
			t.Fatalf("failure %d started a lockout until %s, for the username until %s", i+1, byIP, byUser)
		}
	}
	var le *LockoutError
	if err := probe(l, "192.0.2.1", "someone-else", now); !errors.As(err, &le) || !le.Until.Equal(now.Add(ipLockout)) {
		t.Fatalf("after %d failures = %v", ipFailures, err)
	}
	if err := probe(l, "192.0.2.2", "admin", now); err != nil {
		t.Fatalf("another address must not be locked out: %v", err)
	}
	if err := probe(l, "192.0.2.1", "admin", now.Add(ipLockout)); err != nil {
		t.Fatalf("the lockout must end: %v", err)
	}
}

func TestFailuresOutsideTheWindowAreForgotten(t *testing.T) {
	l := NewLockout()
	now := testfix.Epoch
	for range ipFailures - 1 {
		fail(t, l, "192.0.2.1", "admin", now)
	}
	fail(t, l, "192.0.2.1", "admin", now.Add(ipWindow))
	if err := probe(l, "192.0.2.1", "admin", now.Add(ipWindow)); err != nil {
		t.Fatalf("old failures were counted: %v", err)
	}
}

func TestLockoutPerUsernameAcrossAddresses(t *testing.T) {
	l := NewLockout()
	now := testfix.Epoch
	for i := range userFailures {
		_, byUser := fail(t, l, fmt.Sprintf("198.51.100.%d", i), "Admin", now.Add(time.Duration(i)*time.Second))
		if started := byUser.Equal(now.Add(userWindow)); started != (i == userFailures-1) {
			t.Fatalf("failure %d started a lockout until %s", i+1, byUser)
		}
	}
	if err := probe(l, "203.0.113.1", "admin", now.Add(time.Minute)); err == nil {
		t.Fatal("20 failures for one username from many addresses must lock it")
	}
	last, err := l.Begin("203.0.113.1", "ADMIN", now.Add(userWindow))
	if err != nil {
		t.Fatalf("the username lockout must end an hour after the oldest failure: %v", err)
	}
	l.Succeed(last)
	if len(l.users) != 0 || len(l.ips) != userFailures {
		t.Fatalf("a complete sign-in clears its own username and address: %d usernames, %d addresses left", len(l.users), len(l.ips))
	}
}

// An attempt counts while it is open, so the ones that fill the count
// together hold up the next, which is told to try again: no lockout has
// started. Taking one back forgets that one alone, not the failures before it
// (amendment A65).
func TestAnOpenAttemptCounts(t *testing.T) {
	l := NewLockout()
	now := testfix.Epoch
	for range ipFailures - 1 {
		fail(t, l, "192.0.2.1", "admin", now)
	}
	open, err := l.Begin("192.0.2.1", "admin", now)
	if err != nil {
		t.Fatal(err)
	}
	if err := probe(l, "192.0.2.1", "ops", now); !errors.Is(err, ErrBusy) {
		t.Fatalf("an attempt beside the open fifth = %v, want ErrBusy", err)
	}
	l.TakeBack(open)
	if byIP, _ := fail(t, l, "192.0.2.1", "admin", now); !byIP.Equal(now.Add(ipLockout)) {
		t.Fatal("taking back one attempt forgot the failures before it")
	}
	var le *LockoutError
	if err := probe(l, "192.0.2.1", "ops", now); !errors.As(err, &le) {
		t.Fatalf("after %d failures = %v", ipFailures, err)
	}

	l = NewLockout()
	if err := probe(l, "192.0.2.1", "admin", now); err != nil || len(l.ips)+len(l.users) != 0 {
		t.Fatalf("an attempt taken back = %v, and left %d entries", err, len(l.ips)+len(l.users))
	}
}

func TestLockoutStaysBounded(t *testing.T) {
	l := NewLockout()
	now := testfix.Epoch
	for i := range maxTracked/2 + 10 {
		fail(t, l, fmt.Sprintf("10.%d.%d.%d", i>>16&255, i>>8&255, i&255), fmt.Sprintf("u%d", i), now.Add(-2*userWindow))
	}
	// Only a failure pays for the sweep, not every attempt of a flood.
	if err := probe(l, "192.0.2.1", "admin", now); err != nil || len(l.ips)+len(l.users) < maxTracked {
		t.Fatalf("an attempt that is no failure = %v, and left %d entries", err, len(l.ips)+len(l.users))
	}
	fail(t, l, "192.0.2.1", strings.Repeat("x", 1<<20), now)
	if n := len(l.ips) + len(l.users); n != 2 {
		t.Fatalf("lockout tracks %d entries, want the last attempt's 2", n)
	}
	for name := range l.users {
		if len(name) > 64 {
			t.Fatalf("lockout keeps a username of %d bytes", len(name))
		}
	}
}
