package relay

import (
	"bytes"
	"context"
	"errors"
	"maps"
	"net"
	"net/netip"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// dropAll closes every connection the hub has, as a hub restart would.
func dropAll(s *Server) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.l.mu.Lock()
	defer s.l.mu.Unlock()
	for c := range s.l.conns {
		c.Close()
	}
}

// A datagram WireGuard sends to the tunnel's socket reaches the hub's
// WireGuard, and the answer comes back from that socket, the endpoint
// WireGuard was given; another sender, or a datagram no WireGuard sends,
// is dropped.
func TestClientCarriesDatagrams(t *testing.T) {
	hubWG, spokeWG := udpPeer(t), udpPeer(t)
	_, addr := hub(t, hubWG, nil)
	c := NewClient(Bypass{}, nil)
	defer c.Close()
	eps, n, err := c.Apply([]Route{{Peer: "hub-key", Name: "vps-1", Remote: addr, WGPort: portOf(spokeWG)}})
	local := eps["hub-key"]
	if n != 1 || err != nil || !local.Addr().IsLoopback() || local.Port() == 0 {
		t.Fatalf("apply: %v %d %v", eps, n, err)
	}
	send(t, spokeWG, datagram(148, 'i'), local)
	got, via, ok := recv(t, hubWG, 2*time.Second)
	if !ok || !bytes.Equal(got, datagram(148, 'i')) {
		t.Fatalf("at the hub: %v %q", ok, got)
	}
	send(t, hubWG, datagram(92, 'r'), via)
	got, from, ok := recv(t, spokeWG, 2*time.Second)
	if !ok || !bytes.Equal(got, datagram(92, 'r')) || from != local {
		t.Fatalf("at the spoke: %v %q from %s, want from %s", ok, got, from, local)
	}
	other := udpPeer(t)
	send(t, other, datagram(148, 'o'), local)
	send(t, spokeWG, datagram(minDatagram-1, 's'), local)
	if p, _, ok := recv(t, hubWG, 300*time.Millisecond); ok {
		t.Fatalf("the hub got %q", p)
	}
	if got := c.Tunnels(); len(got) != 1 || got[0] != (Tunnel{Peer: "hub-key", Local: local, Remote: addr, Up: true}) {
		t.Fatalf("tunnels: %+v", got)
	}
}

// A connection the hub ends counts as lost; the next datagram dials again
// from the same socket, so WireGuard's endpoint stays.
func TestClientDialsAgainAfterALoss(t *testing.T) {
	hubWG, spokeWG := udpPeer(t), udpPeer(t)
	s, addr := hub(t, hubWG, nil)
	c := NewClient(Bypass{}, nil)
	defer c.Close()
	routes := []Route{{Peer: "k", Name: "vps-1", Remote: addr, WGPort: portOf(spokeWG)}}
	eps, _, err := c.Apply(routes)
	if err != nil {
		t.Fatal(err)
	}
	through := func(b byte) {
		t.Helper()
		send(t, spokeWG, datagram(148, b), eps["k"])
		if got, _, ok := recv(t, hubWG, 2*time.Second); !ok || got[0] != b {
			t.Fatalf("datagram %c: %v %q", b, ok, got)
		}
	}
	through('1')
	dropAll(s)
	waitFor(t, "the loss", func() bool {
		tun := c.Tunnels()
		return len(tun) == 1 && !tun[0].Up && tun[0].Lost == 1
	})
	through('2')
	again, n, err := c.Apply(routes)
	if n != 0 || err != nil || !maps.Equal(again, eps) {
		t.Fatalf("apply after the loss: %v %d %v, want %v", again, n, err, eps)
	}
	if tun := c.Tunnels(); !tun[0].Up || tun[0].Lost != 1 {
		t.Fatalf("tunnels: %+v", tun)
	}
}

// A hub that does not answer, or answers without TLS: the datagram is
// dropped, the next ones wait out Redial before dialling again, and the
// tunnel stays.
func TestClientWaitsBeforeDiallingAgain(t *testing.T) {
	spokeWG := udpPeer(t)
	plain, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer plain.Close()
	go func() {
		for {
			conn, err := plain.Accept()
			if err != nil {
				return
			}
			conn.Close()
		}
	}()
	var dials atomic.Int32
	c := NewClient(Bypass{}, nil)
	c.Redial = time.Second
	c.Dial = func(ctx context.Context, network, addr string) (net.Conn, error) {
		if dials.Add(1) == 1 {
			return nil, errors.New("connect: no route to host")
		}
		return (&net.Dialer{}).DialContext(ctx, network, plain.Addr().String())
	}
	defer c.Close()
	eps, _, err := c.Apply([]Route{{Peer: "k", Name: "vps-1", Remote: netip.MustParseAddrPort("192.0.2.1:8443"), WGPort: portOf(spokeWG)}})
	if err != nil {
		t.Fatal(err)
	}
	send(t, spokeWG, datagram(148, 1), eps["k"])
	waitFor(t, "the first dial", func() bool { return dials.Load() == 1 })
	send(t, spokeWG, datagram(148, 2), eps["k"])
	time.Sleep(200 * time.Millisecond)
	if got := dials.Load(); got != 1 {
		t.Fatalf("%d dials within Redial, want 1", got)
	}
	time.Sleep(c.Redial)
	send(t, spokeWG, datagram(148, 3), eps["k"])
	waitFor(t, "the second dial", func() bool { return dials.Load() == 2 })
	time.Sleep(100 * time.Millisecond)
	if tun := c.Tunnels(); len(tun) != 1 || tun[0].Up || tun[0].Lost != 0 {
		t.Fatalf("tunnels: %+v", tun)
	}
}

// Apply opens, keeps, replaces and closes tunnels, opens again one whose
// socket failed, and refuses a route it cannot carry without opening it.
func TestClientApply(t *testing.T) {
	c := NewClient(Bypass{}, nil)
	defer c.Close()
	a := Route{Peer: "ka", Name: "vps-1", Remote: netip.MustParseAddrPort("192.0.2.1:8443"), WGPort: 51820}
	b := Route{Peer: "kb", Name: "vps-2", Remote: netip.MustParseAddrPort("[2001:db8::2]:8443"), WGPort: 51820}
	eps, n, err := c.Apply([]Route{b, a})
	if n != 2 || err != nil || len(eps) != 2 || eps["ka"] == eps["kb"] || !eps["ka"].Addr().IsLoopback() {
		t.Fatalf("open: %v %d %v", eps, n, err)
	}
	if again, n, err := c.Apply([]Route{a, b}); n != 0 || err != nil || !maps.Equal(again, eps) {
		t.Fatalf("again: %v %d %v", again, n, err)
	}
	moved := a
	moved.Remote = netip.MustParseAddrPort("192.0.2.1:9443")
	if _, n, err := c.Apply([]Route{moved, b}); n != 2 || err != nil {
		t.Fatalf("hub moved: %d %v", n, err)
	}
	if tun := c.Tunnels(); len(tun) != 2 || tun[0].Remote != moved.Remote || tun[1].Peer != "kb" {
		t.Fatalf("tunnels: %+v", tun)
	}
	bad := []Route{
		moved,
		{Name: "vps-3", Remote: moved.Remote, WGPort: 51820},
		{Peer: "kc", Name: "vps-4", WGPort: 51820},
		{Peer: "kd", Name: "vps-5", Remote: netip.MustParseAddrPort("192.0.2.5:0"), WGPort: 51820},
		{Peer: "ke", Name: "vps-6", Remote: moved.Remote},
	}
	eps, n, err = c.Apply(bad)
	if n != 1 || len(eps) != 1 || eps["ka"] == (netip.AddrPort{}) || err == nil {
		t.Fatalf("bad routes: %v %d %v", eps, n, err)
	}
	for _, want := range []string{`"vps-3" names no peer key`, "vps-4: no hub address", "vps-5: no hub address", "vps-6: no WireGuard listen port"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q does not say %q", err, want)
		}
	}
	tun := c.tunnels["ka"]
	tun.sock.Close()
	waitFor(t, "the socket to fail", tun.dead)
	if _, n, err := c.Apply([]Route{moved}); n != 2 || err != nil {
		t.Fatalf("after the socket failed: %d %v", n, err)
	}
	if eps, n, err := c.Apply(nil); n != 1 || err != nil || len(eps) != 0 || len(c.Tunnels()) != 0 {
		t.Fatalf("none: %v %d %v", eps, n, err)
	}
	if _, _, err := c.Apply([]Route{a}); err != nil {
		t.Fatal(err)
	}
	c.Close()
	if tun := c.Tunnels(); len(tun) != 0 {
		t.Fatalf("after Close: %+v", tun)
	}
}
