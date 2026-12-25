package ctrldial

import (
	"context"
	"crypto/x509"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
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

// dialProved dials and has the connection prove to be the control plane's,
// as a request over it does (Watch).
func dialProved(ctx context.Context, d *Dialer, addr string) (net.Conn, error) {
	conn, err := d.DialContext(ctx, "tcp", addr)
	if err == nil {
		d.proved(conn)
	}
	return conn, err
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
		if _, err := dialProved(context.Background(), d, addr); err != nil {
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
	conn, err := dialProved(context.Background(), d, name+":8443")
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
	if _, err := dialProved(context.Background(), d, "proxy.example.com:3128"); err != nil {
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
		if _, err := dialProved(context.Background(), d, name+":443"); err != nil {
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
	if _, err := dialProved(context.Background(), d, "[2001:db8::1]:443"); err != nil {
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

// elsewhereConn is a connection to a test server that says it goes where it
// was asked to.
type elsewhereConn struct {
	net.Conn
	remote netip.AddrPort
}

func (c elsewhereConn) RemoteAddr() net.Addr { return net.TCPAddrFromAddrPort(c.remote) }

// routes answers dials with real connections: an address it holds leads to
// the listener at the value, any other is down, and a name is not found.
type routes map[string]string

func (r routes) dial(ctx context.Context, network, addr string) (net.Conn, error) {
	ap, perr := netip.ParseAddrPort(addr)
	to, ok := r[addr]
	switch {
	case !ok && perr != nil:
		return nil, errDNS
	case !ok:
		return nil, errDown
	case perr != nil: // the name, which leads where the listener is
		ap = netip.MustParseAddrPort("203.0.113.9:443")
	}
	conn, err := (&net.Dialer{}).DialContext(ctx, network, to)
	if err != nil {
		return nil, err
	}
	return elsewhereConn{Conn: conn, remote: ap}, nil
}

// portal is a listener that takes every TCP connection and speaks no TLS, as
// a captive portal does.
func portal(t *testing.T) string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			_, _ = c.Write([]byte("HTTP/1.1 302 Found\r\n\r\n"))
			c.Close()
		}
	}()
	return ln.Addr().String()
}

// controlPlane is a TLS server whose certificate carries *.example.com,
// which counts the requests it gets, and a client of it that d dials for and
// watches.
func controlPlane(t *testing.T, http2 bool, served *int) (string, func(d *Dialer) *http.Client) {
	t.Helper()
	srv := httptest.NewUnstartedServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { *served++ }))
	srv.EnableHTTP2 = http2
	srv.StartTLS()
	t.Cleanup(srv.Close)
	return srv.Listener.Addr().String(), func(d *Dialer) *http.Client {
		tr := srv.Client().Transport.(*http.Transport).Clone()
		tr.DialContext = d.DialContext
		t.Cleanup(tr.CloseIdleConnections)
		return &http.Client{Transport: d.Watch(tr)}
	}
}

func get(c *http.Client, url string) error {
	resp, err := c.Get(url)
	if err != nil {
		return err
	}
	return resp.Body.Close()
}

// An address is remembered only once TLS has proved it the control plane's:
// one that takes the connection and fails the handshake is not, and one
// already remembered goes behind the others, so the next dial reaches the
// control plane.
func TestOnlyWhatPassesTLSIsRemembered(t *testing.T) {
	for _, http2 := range []bool{false, true} {
		t.Run(fmt.Sprintf("http2 %v", http2), func(t *testing.T) {
			served := 0
			good, client := controlPlane(t, http2, &served)
			bad := portal(t)

			f := routes{"192.0.2.1:443": bad, "192.0.2.2:443": good}
			var logs strings.Builder
			d := New(Options{Host: name, Dial: f.dial, Plain: f.dial, Known: addrs("192.0.2.1", "192.0.2.2"),
				Log: slog.New(slog.NewTextHandler(&logs, nil))})
			c := client(d)
			if err := get(c, "https://"+name+"/"); err == nil {
				t.Fatal("a request went through without TLS")
			}
			if got := d.Addrs(); !slices.Equal(got, addrs("192.0.2.2", "192.0.2.1")) || served != 0 || logs.Len() != 0 {
				t.Fatalf("after the failed handshake: %v, %d served, log %q", got, served, logs.String())
			}
			if err := get(c, "https://"+name+"/"); err != nil {
				t.Fatal(err)
			}
			if got := d.Addrs(); !slices.Equal(got, addrs("192.0.2.2", "192.0.2.1")) || served != 1 {
				t.Fatalf("after the next request: %v, %d served", got, served)
			}

			// The name leads to a portal: where it led is not remembered.
			f = routes{name + ":443": bad}
			d = New(Options{Host: name, Dial: f.dial, Plain: f.dial, Known: addrs("192.0.2.2"),
				Keep: func(a []netip.Addr) { t.Errorf("kept %v", a) }})
			if err := get(client(d), "https://"+name+"/"); err == nil {
				t.Fatal("a request went through without TLS")
			}
			// Nor is a server whose certificate is for another name.
			const other = "mesh.example.net"
			f = routes{other + ":443": good}
			d = New(Options{Host: other, Dial: f.dial, Plain: f.dial,
				Keep: func(a []netip.Addr) { t.Errorf("kept %v", a) }})
			var wrong x509.HostnameError
			if err := get(client(d), "https://"+other+"/"); !errors.As(err, &wrong) || served != 1 {
				t.Fatalf("a certificate for another name: %v, %d served", err, served)
			}
			// The same server under its own name is.
			f = routes{name + ":443": good}
			d = New(Options{Host: name, Dial: f.dial, Plain: f.dial})
			if err := get(client(d), "https://"+name+"/"); err != nil {
				t.Fatal(err)
			}
			if got := d.Addrs(); !slices.Equal(got, addrs("203.0.113.9")) {
				t.Fatalf("after a verified connection: %v", got)
			}
		})
	}
}

// Using a remembered address because the name does not lead to the control
// plane is logged once, when it starts, and once when the name works again.
func TestFallingBackIsLoggedOnce(t *testing.T) {
	served := 0
	good, client := controlPlane(t, false, &served)
	f := routes{"192.0.2.2:443": good}
	var logs strings.Builder
	d := New(Options{Host: name, Dial: f.dial, Plain: f.dial, Known: addrs("192.0.2.2"),
		Log: slog.New(slog.NewTextHandler(&logs, nil))})
	c := client(d)
	c.Transport.(watched).next.(*http.Transport).DisableKeepAlives = true // a dial for every request
	for i, step := range []struct {
		nameUp        bool
		without, back int
	}{
		{false, 1, 0},
		{false, 1, 0},
		{true, 1, 1},
		{true, 1, 1},
		{false, 2, 1},
	} {
		delete(f, name+":443")
		if step.nameUp {
			f[name+":443"] = good
		}
		if err := get(c, "https://"+name+"/"); err != nil {
			t.Fatalf("request %d: %v", i, err)
		}
		without := strings.Count(logs.String(), "does not lead to it")
		back := strings.Count(logs.String(), "leads to it again")
		if without != step.without || back != step.back {
			t.Fatalf("request %d: %d and %d lines:\n%s", i, without, back, logs.String())
		}
	}
}
