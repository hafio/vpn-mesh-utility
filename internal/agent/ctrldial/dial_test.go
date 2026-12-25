package ctrldial

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"net"
	"net/netip"
	"os"
	"slices"
	"strings"
	"syscall"
	"testing"
)

const name = "mesh.example.com"

var (
	errDown = errors.New("connection refused")
	errDNS  = &net.DNSError{Err: "temporary error", Name: name}
)

// fakeConn is a connection that only knows where it goes.
type fakeConn struct {
	net.Conn
	remote netip.AddrPort
}

func (c fakeConn) RemoteAddr() net.Addr { return net.TCPAddrFromAddrPort(c.remote) }

// fakeNet answers dials: an address in up connects to the ip:port it maps
// to, one in fail gets that error, and any other is down.
type fakeNet struct {
	up      map[string]string
	fail    map[string]error
	calls   []string
	limited []bool // whether each call had a deadline
}

func (f *fakeNet) dial(ctx context.Context, _, addr string) (net.Conn, error) {
	_, limited := ctx.Deadline()
	f.calls, f.limited = append(f.calls, addr), append(f.limited, limited)
	if remote, ok := f.up[addr]; ok {
		return fakeConn{remote: netip.MustParseAddrPort(remote)}, nil
	}
	if err := f.fail[addr]; err != nil {
		return nil, err
	}
	return nil, errDown
}

func addrs(s ...string) []netip.Addr {
	var out []netip.Addr
	for _, a := range s {
		out = append(out, netip.MustParseAddr(a))
	}
	return out
}

// The name is dialled as it is; where it led is remembered, and Keep hears
// of it only when the list or its order changes.
func TestNameDialIsRememberedAndKeptOnChange(t *testing.T) {
	f := &fakeNet{up: map[string]string{}}
	var kept [][]netip.Addr
	d := New(Options{Host: name, Dial: f.dial, Plain: f.dial, Keep: func(a []netip.Addr) { kept = append(kept, a) }})
	const addr = "Mesh.Example.com.:443"
	for i, c := range []struct {
		remote string
		want   []netip.Addr
		keeps  int
	}{
		{"192.0.2.1:443", addrs("192.0.2.1"), 1},
		{"192.0.2.1:443", addrs("192.0.2.1"), 1},
		{"[::ffff:192.0.2.2]:443", addrs("192.0.2.2", "192.0.2.1"), 2},
		{"192.0.2.1:443", addrs("192.0.2.1", "192.0.2.2"), 3},
	} {
		f.up[addr] = c.remote
		if _, err := d.DialContext(context.Background(), "tcp", addr); err != nil {
			t.Fatalf("dial %d: %v", i, err)
		}
		if got := d.Addrs(); !slices.Equal(got, c.want) || len(kept) != c.keeps || !slices.Equal(kept[len(kept)-1], c.want) {
			t.Fatalf("dial %d: addrs %v, kept %v", i, got, kept)
		}
	}
	// The name has all the time there is until an address is remembered.
	if !slices.Equal(f.limited, []bool{false, true, true, true}) {
		t.Fatalf("deadlines %v", f.limited)
	}
}

// With DNS dead the remembered addresses are tried in turn, on the port
// that was asked for, and the one that answers moves to the front.
func TestRememberedAddressWhenTheNameFails(t *testing.T) {
	f := &fakeNet{
		up:   map[string]string{"[2001:db8::2]:8443": "[2001:db8::2]:8443"},
		fail: map[string]error{name + ":8443": errDNS},
	}
	d := New(Options{Host: name, Dial: f.dial, Plain: f.dial, Known: addrs("192.0.2.1", "2001:db8::2")})
	conn, err := d.DialContext(context.Background(), "tcp", name+":8443")
	if err != nil || conn.RemoteAddr().String() != "[2001:db8::2]:8443" {
		t.Fatalf("dial = %v, %v", conn, err)
	}
	if want := []string{name + ":8443", "192.0.2.1:8443", "[2001:db8::2]:8443"}; !slices.Equal(f.calls, want) {
		t.Fatalf("calls %v", f.calls)
	}
	if got := d.Addrs(); !slices.Equal(got, addrs("2001:db8::2", "192.0.2.1")) {
		t.Fatalf("addrs %v", got)
	}
}

// When nothing answers the error names the host and carries why the name
// failed, after every remembered address was tried.
func TestNothingAnswers(t *testing.T) {
	for _, known := range [][]netip.Addr{nil, addrs("192.0.2.1", "192.0.2.2")} {
		f := &fakeNet{fail: map[string]error{name + ":443": errDNS}}
		d := New(Options{Host: name, Dial: f.dial, Plain: f.dial, Known: known})
		_, err := d.DialContext(context.Background(), "tcp", name+":443")
		var dns *net.DNSError
		if !errors.As(err, &dns) || !strings.Contains(err.Error(), "reach the control plane "+name) {
			t.Fatalf("known %v: %v", known, err)
		}
		if len(f.calls) != 1+len(known) {
			t.Fatalf("known %v: calls %v", known, f.calls)
		}
		if got := d.Addrs(); !slices.Equal(got, known) {
			t.Fatalf("known %v: addrs %v", known, got)
		}
	}
}

// A host that refuses the socket option is dialled plainly, at once and
// from then on; a connect refused with the same errno is not that.
func TestRefusedSocketOptionSwitchesToPlain(t *testing.T) {
	for _, c := range []struct {
		what          string
		err           error
		marked, plain int
		ok            bool
	}{
		{"the option", fmt.Errorf("mark the connection: %w", fs.ErrPermission), 1, 2, true},
		{"the connect", &net.OpError{Op: "dial", Err: os.NewSyscallError("connect", syscall.EPERM)}, 2, 0, false},
	} {
		marked := &fakeNet{fail: map[string]error{name + ":443": c.err}}
		plain := &fakeNet{up: map[string]string{name + ":443": "192.0.2.1:443"}}
		d := New(Options{Host: name, Dial: marked.dial, Plain: plain.dial})
		for range 2 {
			if _, err := d.DialContext(context.Background(), "tcp", name+":443"); (err == nil) != c.ok {
				t.Fatalf("%s: %v", c.what, err)
			}
		}
		if len(marked.calls) != c.marked || len(plain.calls) != c.plain {
			t.Fatalf("%s: marked %v, plain %v", c.what, marked.calls, plain.calls)
		}
	}
}

// Another host, a proxy say, is dialled plainly and not remembered.
func TestAnotherHostIsDialledPlainly(t *testing.T) {
	marked := &fakeNet{}
	plain := &fakeNet{up: map[string]string{"proxy.example.com:3128": "192.0.2.9:3128"}}
	d := New(Options{Host: name, Dial: marked.dial, Plain: plain.dial, Keep: func(a []netip.Addr) { t.Errorf("kept %v", a) }})
	if _, err := d.DialContext(context.Background(), "tcp", "proxy.example.com:3128"); err != nil {
		t.Fatal(err)
	}
	if len(marked.calls) != 0 || len(plain.calls) != 1 || len(d.Addrs()) != 0 {
		t.Fatalf("marked %v, plain %v, addrs %v", marked.calls, plain.calls, d.Addrs())
	}
}

// Four addresses are remembered, the most recent first.
func TestAtMostFourAreRemembered(t *testing.T) {
	f := &fakeNet{up: map[string]string{}}
	d := New(Options{Host: name, Dial: f.dial, Plain: f.dial})
	for i := 1; i <= 6; i++ {
		f.up[name+":443"] = fmt.Sprintf("192.0.2.%d:443", i)
		if _, err := d.DialContext(context.Background(), "tcp", name+":443"); err != nil {
			t.Fatal(err)
		}
	}
	if got := d.Addrs(); !slices.Equal(got, addrs("192.0.2.6", "192.0.2.5", "192.0.2.4", "192.0.2.3")) {
		t.Fatalf("addrs %v", got)
	}
	got := d.Addrs()
	got[0] = netip.Addr{}
	if !d.Addrs()[0].IsValid() {
		t.Fatal("Addrs gave out its own list")
	}
}

// Learn looks the name up only when nothing is remembered.
func TestLearn(t *testing.T) {
	for _, c := range []struct {
		what        string
		known       []netip.Addr
		found       []netip.Addr
		err         error
		want        []netip.Addr
		asks, keeps int
	}{
		{"nothing remembered", nil, addrs("::ffff:192.0.2.1", "192.0.2.1", "2001:db8::1"), nil, addrs("192.0.2.1", "2001:db8::1"), 1, 1},
		{"already remembered", addrs("192.0.2.7"), addrs("192.0.2.1"), nil, addrs("192.0.2.7"), 0, 0},
		{"the lookup fails", nil, nil, errDNS, nil, 1, 0},
	} {
		asks, keeps := 0, 0
		d := New(Options{Host: name, Known: c.known, Keep: func([]netip.Addr) { keeps++ },
			Lookup: func(ctx context.Context, host string) ([]netip.Addr, error) {
				asks++
				if _, ok := ctx.Deadline(); !ok || host != name {
					t.Errorf("%s: looked up %q, deadline %v", c.what, host, ok)
				}
				return c.found, c.err
			}})
		d.Learn(context.Background())
		if got := d.Addrs(); !slices.Equal(got, c.want) || asks != c.asks || keeps != c.keeps {
			t.Fatalf("%s: addrs %v, %d lookups, %d keeps", c.what, got, asks, keeps)
		}
	}
}

// A control plane named by address is that address: nothing is looked up or
// remembered.
func TestAddressAsHost(t *testing.T) {
	f := &fakeNet{up: map[string]string{"[2001:db8::1]:443": "[2001:db8::1]:443"}}
	d := New(Options{Host: "2001:db8::1", Dial: f.dial, Plain: f.dial, Known: addrs("192.0.2.1"),
		Keep:   func(a []netip.Addr) { t.Errorf("kept %v", a) },
		Lookup: func(context.Context, string) ([]netip.Addr, error) { return nil, errors.New("looked up") }})
	d.Learn(context.Background())
	if got := d.Addrs(); !slices.Equal(got, addrs("2001:db8::1")) {
		t.Fatalf("before a dial: %v", got)
	}
	if _, err := d.DialContext(context.Background(), "tcp", "[2001:db8::1]:443"); err != nil {
		t.Fatal(err)
	}
	if got := d.Addrs(); !slices.Equal(got, addrs("2001:db8::1")) || len(f.calls) != 1 {
		t.Fatalf("after a dial: %v, calls %v", got, f.calls)
	}
}

// A request that is given up tries no further address.
func TestCancelledStopsTrying(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	calls := 0
	dial := func(context.Context, string, string) (net.Conn, error) {
		calls++
		cancel()
		return nil, context.Canceled
	}
	d := New(Options{Host: name, Dial: dial, Plain: dial, Known: addrs("192.0.2.1", "192.0.2.2")})
	if _, err := d.DialContext(ctx, "tcp", name+":443"); !errors.Is(err, context.Canceled) || calls != 1 {
		t.Fatalf("%d calls, %v", calls, err)
	}
}
