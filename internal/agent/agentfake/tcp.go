package agentfake

import (
	"errors"
	"fmt"
	"maps"
	"net/netip"
	"slices"
	"strings"
	"sync"

	"github.com/hafio/vpn-mesh-utility/internal/agent/relay"
)

// TCPServer is a hub's end of the TCP fallback (apply.TCPServer) that
// listens nowhere: it holds what it was last asked.
type TCPServer struct {
	mu   sync.Mutex
	want relay.ServerWant
	// Err fails every Apply; At is where each spoke is, by the endpoint
	// WireGuard has for it (Spokes).
	Err    error
	At     map[netip.AddrPort]netip.AddrPort
	closed bool
}

func (s *TCPServer) Apply(w relay.ServerWant) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.Err != nil {
		return 0, s.Err
	}
	if w == s.want {
		return 0, nil
	}
	s.want, s.closed = w, false
	return 1, nil
}

func (s *TCPServer) Spokes() map[netip.AddrPort]netip.AddrPort {
	s.mu.Lock()
	defer s.mu.Unlock()
	return maps.Clone(s.At)
}

func (s *TCPServer) Close() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.want, s.closed = relay.ServerWant{}, true
}

// Want is what it takes TLS as now, and whether Close stopped it since.
func (s *TCPServer) Want() (relay.ServerWant, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.want, s.closed
}

// TCPClient is a spoke's end of the TCP fallback (apply.TCPClient) that
// dials nowhere: each route's tunnel is a socket on 127.0.0.1 from port
// 40001 on, made up, and Lose ends its connection.
type TCPClient struct {
	mu      sync.Mutex
	tunnels map[string]relay.Tunnel
	routes  map[string]relay.Route
	last    uint16
	// Fail is the name of a route whose tunnel does not open.
	Fail string
}

func (c *TCPClient) Apply(routes []relay.Route) (map[string]netip.AddrPort, int, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	want := map[string]relay.Route{}
	for _, r := range routes {
		want[r.Peer] = r
	}
	n := 0
	for peer := range c.tunnels {
		if r, ok := want[peer]; !ok || r != c.routes[peer] {
			delete(c.tunnels, peer)
			delete(c.routes, peer)
			n++
		}
	}
	if c.tunnels == nil {
		c.tunnels, c.routes = map[string]relay.Tunnel{}, map[string]relay.Route{}
	}
	out := map[string]netip.AddrPort{}
	var errs []error
	for _, peer := range slices.Sorted(maps.Keys(want)) {
		r := want[peer]
		if r.Name == c.Fail {
			errs = append(errs, fmt.Errorf("relay: open a local socket for %s: refused", r.Name))
			continue
		}
		t, ok := c.tunnels[peer]
		if !ok {
			c.last++
			t = relay.Tunnel{Peer: peer, Local: netip.AddrPortFrom(netip.AddrFrom4([4]byte{127, 0, 0, 1}), 40000+c.last), Remote: r.Remote}
			c.tunnels[peer], c.routes[peer] = t, r
			n++
		}
		out[peer] = t.Local
	}
	return out, n, errors.Join(errs...)
}

func (c *TCPClient) Tunnels() []relay.Tunnel {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := slices.Collect(maps.Values(c.tunnels))
	slices.SortFunc(out, func(a, b relay.Tunnel) int { return strings.Compare(a.Peer, b.Peer) })
	return out
}

func (c *TCPClient) Close() {
	c.mu.Lock()
	defer c.mu.Unlock()
	clear(c.tunnels)
	clear(c.routes)
}

// Lose ends the connection of peer's tunnel, as a hub that restarts does.
func (c *TCPClient) Lose(peer string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if t, ok := c.tunnels[peer]; ok {
		t.Lost++
		c.tunnels[peer] = t
	}
}

// Routes are the routes of the open tunnels, by peer.
func (c *TCPClient) Routes() map[string]relay.Route {
	c.mu.Lock()
	defer c.mu.Unlock()
	return maps.Clone(c.routes)
}
