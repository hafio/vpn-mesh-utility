package relay

import (
	"bytes"
	"crypto/tls"
	"encoding/binary"
	"errors"
	"log/slog"
	"net"
	"net/netip"
	"strings"
	"testing"
	"time"
)

// The hub hands each spoke's datagrams to WireGuard from a socket of the
// connection's own, and WireGuard's answers to that socket back to the
// spoke; an answer no WireGuard sends is dropped.
func TestServerCarriesDatagrams(t *testing.T) {
	wg := udpPeer(t)
	s, addr := hub(t, wg, nil)
	a, b := spokeConn(t, addr, []byte(hello)), spokeConn(t, addr, []byte(hello))
	sendFrame(t, a, datagram(148, 'a'))
	got, fromA, ok := recv(t, wg, 2*time.Second)
	if !ok || !bytes.Equal(got, datagram(148, 'a')) || !fromA.Addr().IsLoopback() {
		t.Fatalf("a's datagram: %v %q from %s", ok, got, fromA)
	}
	if spoke := s.Spokes()[fromA]; spoke.String() != a.LocalAddr().String() {
		t.Fatalf("Spokes()[%s] = %s, want a at %s", fromA, spoke, a.LocalAddr())
	}
	sendFrame(t, b, datagram(92, 'b'))
	got, fromB, ok := recv(t, wg, 2*time.Second)
	if !ok || !bytes.Equal(got, datagram(92, 'b')) || fromB == fromA {
		t.Fatalf("b's datagram: %v %q from %s (a's from %s)", ok, got, fromB, fromA)
	}
	in := make([]byte, maxDatagram)
	send(t, wg, datagram(64, 'r'), fromA)
	_ = a.SetReadDeadline(time.Now().Add(2 * time.Second))
	if p, err := readFrame(a, in); err != nil || !bytes.Equal(p, datagram(64, 'r')) {
		t.Fatalf("the answer to a: %q %v", p, err)
	}
	send(t, wg, datagram(minDatagram-1, 'x'), fromB)
	send(t, wg, datagram(minDatagram, 'y'), fromB)
	_ = b.SetReadDeadline(time.Now().Add(2 * time.Second))
	if p, err := readFrame(b, in); err != nil || !bytes.Equal(p, datagram(minDatagram, 'y')) {
		t.Fatalf("the answer to b after a short one: %q %v", p, err)
	}
	// A spoke gone is no longer where WireGuard sees it.
	a.Close()
	deadline := time.Now().Add(2 * time.Second)
	for _, ok := s.Spokes()[fromA]; ok; _, ok = s.Spokes()[fromA] {
		if time.Now().After(deadline) {
			t.Fatalf("a is still in Spokes() after it closed: %v", s.Spokes())
		}
		time.Sleep(10 * time.Millisecond)
	}
	if len(s.Spokes()) != 1 {
		t.Fatalf("Spokes() = %v, want b alone", s.Spokes())
	}
}

// A connection that does not speak the framing is closed before anything
// reaches WireGuard.
func TestServerClosesWhatIsNotTheFraming(t *testing.T) {
	wg := udpPeer(t)
	_, addr := hub(t, wg, func(s *Server) { s.Handshake = 500 * time.Millisecond })
	hdr := func(n int) []byte { return binary.BigEndian.AppendUint16(nil, uint16(n)) }
	short, tooLong := minDatagram-1, maxDatagram+1
	for _, c := range []struct {
		name  string
		hello []byte
		then  []byte
		// cut closes the connection after then; the hub has nothing to
		// close.
		cut bool
	}{
		{name: "a bad hello", hello: []byte("mwg\x02"), then: append(hdr(64), datagram(64, 1)...)},
		{name: "no hello in time"},
		{name: "a frame shorter than a keepalive", hello: []byte(hello), then: append(hdr(short), datagram(short, 1)...)},
		{name: "a frame longer than the largest packet", hello: []byte(hello), then: append(hdr(tooLong), datagram(tooLong, 1)...)},
		{name: "an empty frame", hello: []byte(hello), then: hdr(0)},
		{name: "a frame cut short", hello: []byte(hello), then: append(hdr(100), datagram(50, 1)...), cut: true},
	} {
		t.Run(c.name, func(t *testing.T) {
			conn := spokeConn(t, addr, c.hello)
			if _, err := conn.Write(c.then); err != nil {
				t.Fatal(err)
			}
			if c.cut {
				conn.Close()
			} else if !closedByPeer(conn, 2*time.Second) {
				t.Fatal("the hub kept the connection")
			}
			if p, _, ok := recv(t, wg, 200*time.Millisecond); ok {
				t.Fatalf("WireGuard got %q", p)
			}
		})
	}
	t.Run("no TLS", func(t *testing.T) {
		conn, err := net.Dial("tcp", addr.String())
		if err != nil {
			t.Fatal(err)
		}
		defer conn.Close()
		if _, err := conn.Write([]byte("GET / HTTP/1.1\r\nHost: x\r\n\r\n")); err != nil {
			t.Fatal(err)
		}
		if !closedByPeer(conn, 2*time.Second) {
			t.Fatal("the hub kept a connection without TLS")
		}
		if p, _, ok := recv(t, wg, 200*time.Millisecond); ok {
			t.Fatalf("WireGuard got %q", p)
		}
	})
}

// Past MaxConns the hub closes a connection at once; a slot freed is
// taken again.
func TestServerLimitsConnections(t *testing.T) {
	wg := udpPeer(t)
	_, addr := hub(t, wg, func(s *Server) { s.MaxConns = 1 })
	first := spokeConn(t, addr, []byte(hello))
	for range 2 {
		raw, err := net.Dial("tcp", addr.String())
		if err != nil {
			t.Fatal(err)
		}
		if !closedByPeer(raw, 2*time.Second) {
			t.Fatal("a second connection was kept past the limit of 1")
		}
		raw.Close()
	}
	first.Close()
	waitFor(t, "a free slot", func() bool {
		c, err := tls.Dial("tcp", addr.String(), clientTLS())
		if err != nil {
			return false
		}
		defer c.Close()
		_, err = c.Write([]byte(hello))
		return err == nil && !closedByPeer(c, 100*time.Millisecond)
	})
}

// A spoke that sends no frame for Idle is closed.
func TestServerDropsAnIdleSpoke(t *testing.T) {
	wg := udpPeer(t)
	_, addr := hub(t, wg, func(s *Server) { s.Idle = 200 * time.Millisecond })
	c := spokeConn(t, addr, []byte(hello))
	start := time.Now()
	if !closedByPeer(c, 3*time.Second) {
		t.Fatal("the hub kept an idle spoke")
	}
	if took := time.Since(start); took < 150*time.Millisecond {
		t.Fatalf("closed after %s, before the idle limit", took)
	}
}

// Apply starts, keeps, moves and stops the listener, starts again one
// that stopped by itself, and refuses a port that is taken or a want
// without WireGuard's port.
func TestServerApply(t *testing.T) {
	wg := udpPeer(t)
	s := NewServer(nil)
	s.Host = "127.0.0.1"
	defer s.Close()
	if n, err := s.Apply(ServerWant{}); n != 0 || err != nil || s.Addr().IsValid() {
		t.Fatalf("off while off: %d %v %s", n, err, s.Addr())
	}
	w := ServerWant{Port: freePort(t), Target: addrOf(wg)}
	if n, err := s.Apply(w); n != 1 || err != nil || s.Addr().Port() != w.Port {
		t.Fatalf("start: %d %v %s", n, err, s.Addr())
	}
	if n, err := s.Apply(w); n != 0 || err != nil {
		t.Fatalf("again: %d %v", n, err)
	}
	c := spokeConn(t, s.Addr(), []byte(hello))
	w.Port = freePort(t)
	if n, err := s.Apply(w); n != 2 || err != nil || s.Addr().Port() != w.Port {
		t.Fatalf("move: %d %v %s", n, err, s.Addr())
	}
	if !closedByPeer(c, 2*time.Second) {
		t.Fatal("a connection outlived the move")
	}
	s.mu.Lock()
	l := s.l
	s.mu.Unlock()
	l.ln.Close()
	waitFor(t, "the listener to stop", l.dead)
	if n, err := s.Apply(w); n != 2 || err != nil || !s.Addr().IsValid() {
		t.Fatalf("after the listener stopped: %d %v %s", n, err, s.Addr())
	}
	taken, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer taken.Close()
	busy := ServerWant{Port: uint16(taken.Addr().(*net.TCPAddr).Port), Target: w.Target}
	if n, err := s.Apply(busy); n != 1 || err == nil || !strings.Contains(err.Error(), "another program") || s.Addr().IsValid() {
		t.Fatalf("a taken port: %d %v %s", n, err, s.Addr())
	}
	if n, err := s.Apply(ServerWant{Port: w.Port}); n != 0 || err == nil || !strings.Contains(err.Error(), "no WireGuard port") || s.Addr().IsValid() {
		t.Fatalf("no target: %d %v %s", n, err, s.Addr())
	}
	if n, err := s.Apply(w); n != 1 || err != nil {
		t.Fatalf("start again: %d %v", n, err)
	}
	if n, err := s.Apply(ServerWant{}); n != 1 || err != nil || s.Addr().IsValid() {
		t.Fatalf("off: %d %v %s", n, err, s.Addr())
	}
}

// flakyListener fails its first fails Accepts, as a host out of file
// descriptors does, and notes every Accept in asked.
type flakyListener struct {
	net.Listener
	fails int
	asked chan struct{}
}

func (f *flakyListener) Accept() (net.Conn, error) {
	f.asked <- struct{}{}
	if f.fails > 0 {
		f.fails--
		return nil, errors.New("accept: too many open files")
	}
	return f.Listener.Accept()
}

// flakyHub is a hub's end whose listener fails its first fails Accepts, and
// what gets a value at every Accept.
func flakyHub(t *testing.T, wg *net.UDPConn, log *slog.Logger, fails int) (*Server, <-chan struct{}) {
	t.Helper()
	cert, err := certificate(time.Now())
	if err != nil {
		t.Fatal(err)
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	asked := make(chan struct{}, 64)
	s := NewServer(log)
	s.l = &listener{ln: &flakyListener{Listener: ln, fails: fails, asked: asked}, want: ServerWant{Target: addrOf(wg)},
		tls: &tls.Config{Certificates: []tls.Certificate{cert}, MinVersion: tls.VersionTLS13},
		max: s.MaxConns, handshake: s.Handshake, idle: s.Idle, log: s.Log,
		stop:   make(chan struct{}),
		done:   make(chan struct{}),
		conns:  map[net.Conn]bool{},
		spokes: map[netip.AddrPort]netip.AddrPort{}}
	go s.l.accept()
	t.Cleanup(s.Close)
	return s, asked
}

// An Accept that fails does not end the listener: it tries again and takes
// the spokes that follow, and a run of failures is logged once.
func TestServerAcceptsAgainAfterAFailure(t *testing.T) {
	wg := udpPeer(t)
	var logs bytes.Buffer
	s, _ := flakyHub(t, wg, slog.New(slog.NewTextHandler(&logs, nil)), 3)
	l := s.l
	c := spokeConn(t, s.Addr(), []byte(hello))
	sendFrame(t, c, datagram(148, 'a'))
	if got, _, ok := recv(t, wg, 2*time.Second); !ok || !bytes.Equal(got, datagram(148, 'a')) {
		t.Fatalf("after failed Accepts: %v %q", ok, got)
	}
	if l.dead() {
		t.Fatal("the listener gave up")
	}
	s.Close()
	if n := strings.Count(logs.String(), "cannot take a connection"); n != 1 {
		t.Fatalf("logged %d times:\n%s", n, logs.String())
	}
}

// A listener that is stopped while it waits after a failed Accept ends there:
// it does not wait the rest out, nor ask again.
func TestServerStopsDuringTheWaitToAccept(t *testing.T) {
	const fails = 8 // the wait after the eighth is 640 ms
	s, asked := flakyHub(t, udpPeer(t), slog.New(slog.DiscardHandler), fails)
	for range fails {
		<-asked
	}
	s.Close()
	if n := len(asked); n != 0 {
		t.Fatalf("%d more Accepts after the stop", n)
	}
}
