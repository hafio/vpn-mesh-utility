package api

import (
	"context"
	"slices"
	"testing"
	"time"

	"github.com/hafio/vpn-mesh-utility/internal/proto"
	"github.com/hafio/vpn-mesh-utility/internal/server/store"
	"github.com/hafio/vpn-mesh-utility/internal/testfix"
)

// A peer is alive in a report that heard from it within two of its
// keepalives, a second less; one that sends none is judged on the
// heartbeats; a dead node's report says nothing (amendment A59).
func TestPeerAlive(t *testing.T) {
	at := testfix.Epoch.Unix()
	for _, c := range []struct {
		age       int64
		keepalive int
		reporter  bool
		want      bool
	}{
		{0, 20, true, true},
		{38, 20, true, true},
		{39, 20, true, false},
		{38, 0, true, true},
		{39, 0, true, false},
		{100, 60, true, true},
		{0, 20, false, false},
	} {
		st := store.PeerStat{UpdatedAt: at, LastRx: at - c.age}
		if got := PeerAlive(st, c.keepalive, c.reporter); got != c.want {
			t.Errorf("PeerAlive(age %d, keepalive %d, reporter alive %v) = %v", c.age, c.keepalive, c.reporter, got)
		}
	}
	if PeerAlive(store.PeerStat{UpdatedAt: at, LastHandshake: at}, 20, true) {
		t.Error("a handshake alone (an agent before A59) made a peer alive")
	}
	if PeerSeen(store.PeerStat{LastRx: 5, LastHandshake: 9}) != 5 || PeerSeen(store.PeerStat{LastHandshake: 9}) != 9 {
		t.Error("PeerSeen")
	}
}

// The node list and node page say what the reports say (amendment A59):
// which nodes are alive, which hubs do not hear each other while each hears
// others, whether a hub hears a phone, and each peer of a node's report.
func TestLiveness(t *testing.T) {
	h := newHarness(t)
	h.seed(t, storeNode(testfix.VPS1, true), storeNode(testfix.VPS2, true), storeNode(testfix.VPS3, true), storeNode(testfix.NAS, true),
		storeNode(testfix.Phone, true))
	id := func(name string) int64 { return h.node(t, name).ID }
	now := h.clock.Now().Unix()
	heard := func(name string, s int64) store.PeerStat { return store.PeerStat{PeerID: id(name), LastRx: now - s} }
	h.heartbeat(t, "vps-1", heard("vps-2", 0), heard("vps-3", 100), heard("phone", 10))
	h.heartbeat(t, "vps-2", heard("vps-1", 0), heard("vps-3", 100))
	h.heartbeat(t, "vps-3", heard("vps-1", 100), heard("vps-2", 0), heard("nas", 0))
	list := func() map[string]NodeInfo {
		t.Helper()
		l, err := h.nodes().List(context.Background())
		if err != nil {
			t.Fatal(err)
		}
		out := map[string]NodeInfo{}
		for _, n := range l.Nodes {
			out[n.Name] = n
		}
		return out
	}
	got := list()
	for name, want := range map[string][]string{
		"vps-1": {"vps-1 and vps-3 do not reach each other"},
		"vps-2": {"vps-2 hears nothing from vps-3"},
		"vps-3": {"vps-1 and vps-3 do not reach each other", "vps-2 hears nothing from vps-3"},
		"nas":   nil,
		"phone": nil,
	} {
		if n := got[name]; !slices.Equal(n.Reach, want) {
			t.Errorf("%s: reach %q, want %q", name, n.Reach, want)
		}
	}
	if !got["vps-1"].Alive || got["nas"].Alive || !got["phone"].Alive || got["phone"].LastHeard != now-10 {
		t.Fatalf("alive: %+v", got)
	}
	d, err := h.nodes().Show(context.Background(), "vps-1")
	if err != nil {
		t.Fatal(err)
	}
	peers := map[string]PeerInfo{}
	for _, p := range d.Peers {
		peers[p.Name] = p
	}
	if p := peers["vps-2"]; !p.Alive || p.LastSeen != now || p.RxAge == nil || *p.RxAge != 0 {
		t.Errorf("vps-2 as vps-1 reports it: %+v", p)
	}
	if p := peers["vps-3"]; p.Alive || p.LastSeen != now-100 || len(d.Node.Reach) != 1 {
		t.Errorf("vps-3 as vps-1 reports it: %+v; %+v", p, d.Node)
	}

	// The NAS reaches vps-3 and vps-1 through the TCP fallback (amendment
	// A57); vps-1's report of a spoke on it is the same news.
	tcp := func(name string) store.PeerStat {
		return store.PeerStat{PeerID: id(name), LastRx: now, Endpoint: "203.0.113.12:443", Transport: proto.TransportTCP}
	}
	h.heartbeat(t, "nas", tcp("vps-3"), tcp("vps-1"), heard("vps-2", 0))
	h.heartbeat(t, "vps-1", heard("vps-2", 0), heard("vps-3", 100), heard("phone", 10), tcp("nas"))
	if got := list(); !slices.Equal(got["nas"].OverTCP, []string{"vps-1", "vps-3"}) || got["vps-1"].OverTCP != nil {
		t.Errorf("over TCP: nas %q, vps-1 %q", got["nas"].OverTCP, got["vps-1"].OverTCP)
	}
	if d, err := h.nodes().Show(context.Background(), "nas"); err != nil || d.Peers[2].Where() != "203.0.113.12:443/tcp" {
		t.Errorf("the NAS's peers: %+v, %v", d.Peers, err)
	}

	// An agent from before A59 reports handshakes alone: hearing no one, it
	// judges no hub.
	h.heartbeat(t, "vps-2", store.PeerStat{PeerID: id("vps-1"), LastHandshake: now}, store.PeerStat{PeerID: id("vps-3"), LastHandshake: now})
	if got := list(); !slices.Equal(got["vps-2"].Reach, nil) || len(got["vps-1"].Reach) != 1 {
		t.Errorf("a hub that hears no one judged: %q %q", got["vps-2"].Reach, got["vps-1"].Reach)
	}

	// One report lost and the next one late: a node is still alive a
	// second short of two heartbeats and five seconds.
	h.clock.Advance(deadAfter - time.Second)
	if got := list(); !got["vps-1"].Alive || !got["vps-2"].Alive {
		t.Errorf("dead %s after a heartbeat: %+v", deadAfter-time.Second, got)
	}

	// After that nothing is alive, and dead hubs are no pair.
	h.clock.Advance(time.Second)
	got = list()
	for name, n := range got {
		if n.Alive || n.Reach != nil {
			t.Errorf("%s after %s: %+v", name, deadAfter, n)
		}
	}
	vps1 := got["vps-1"]
	if state, label := Health(vps1, h.clock.Now()); label != "dead" || SeenLabel(vps1.Alive, vps1.Seen(), h.clock.Now()) != "last seen 45s ago" {
		t.Errorf("vps-1 after %s = %s %q", deadAfter, state, label)
	}
}
