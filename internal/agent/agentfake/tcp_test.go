package agentfake

import (
	"errors"
	"net/netip"
	"testing"

	"github.com/hafio/vpn-mesh-utility/internal/agent/relay"
)

// The TCP fallback's fakes change only what differs, as relay's ends do.
func TestTCPFakes(t *testing.T) {
	s := &TCPServer{}
	w := relay.ServerWant{Port: 443, Target: netip.MustParseAddrPort("127.0.0.1:51820")}
	if n, err := s.Apply(w); n != 1 || err != nil {
		t.Fatalf("Apply = %d, %v", n, err)
	}
	if n, err := s.Apply(w); n != 0 || err != nil {
		t.Fatalf("Apply again = %d, %v", n, err)
	}
	s.At = map[netip.AddrPort]netip.AddrPort{netip.MustParseAddrPort("127.0.0.1:40000"): netip.MustParseAddrPort("198.51.100.7:50000")}
	if len(s.Spokes()) != 1 {
		t.Fatalf("Spokes = %v", s.Spokes())
	}
	s.Close()
	if got, closed := s.Want(); got.Port != 0 || !closed {
		t.Fatalf("after Close: %+v, %v", got, closed)
	}
	s.Err = errors.New("address in use")
	if _, err := s.Apply(w); err == nil {
		t.Fatal("Apply with Err set succeeded")
	}

	c := &TCPClient{Fail: "vps-3"}
	r := relay.Route{Peer: "k2", Name: "vps-2", Remote: netip.MustParseAddrPort("203.0.113.11:443"), WGPort: 51000}
	bad := relay.Route{Peer: "k3", Name: "vps-3", Remote: netip.MustParseAddrPort("203.0.113.12:443"), WGPort: 51000}
	local, n, err := c.Apply([]relay.Route{r, bad})
	if n != 1 || err == nil || local["k2"].Port() != 40001 || len(local) != 1 {
		t.Fatalf("Apply = %v, %d, %v", local, n, err)
	}
	if again, n, err := c.Apply([]relay.Route{r}); n != 0 || err != nil || again["k2"] != local["k2"] {
		t.Fatalf("Apply again = %v, %d, %v", again, n, err)
	}
	c.Lose("k2")
	c.Lose("k9")
	if ts := c.Tunnels(); len(ts) != 1 || ts[0].Lost != 1 || c.Routes()["k2"] != r {
		t.Fatalf("Tunnels = %+v", ts)
	}
	r.WGPort = 52000
	if moved, n, _ := c.Apply([]relay.Route{r}); n != 2 || moved["k2"].Port() != 40002 {
		t.Fatalf("another listen port = %v, %d", moved, n)
	}
	c.Close()
	if len(c.Tunnels()) != 0 {
		t.Fatal("Close left tunnels")
	}
}
