package apply_test

import (
	"context"
	"net/netip"
	"slices"
	"testing"
	"time"

	"github.com/hafio/vpn-mesh-utility/internal/agent/agentfake"
	"github.com/hafio/vpn-mesh-utility/internal/agent/apply"
	"github.com/hafio/vpn-mesh-utility/internal/agent/policy"
	"github.com/hafio/vpn-mesh-utility/internal/agent/wg"
	"github.com/hafio/vpn-mesh-utility/internal/proto"
	"github.com/hafio/vpn-mesh-utility/internal/testfix"
)

// prober is an engine whose clock the test moves and whose probes it
// collects.
type prober struct {
	*rig
	now  time.Time
	sent []string
}

func newProber(t *testing.T) *prober {
	t.Helper()
	p := &prober{rig: newRig(t), now: testfix.Epoch}
	p.e = apply.New(apply.Deps{Host: p.h, Routes: p.r, Exit: p.p, Sysctl: p.s, MeshFirewall: &policy.Enforcer{K: p.k}, Firewall: p.fw,
		DNS: p.dns, TCPClient: &agentfake.TCPClient{}, Iface: "wg0", Key: p.key,
		Now: func() time.Time { return p.now }, Probe: func(addrs []netip.Addr) {
			for _, a := range addrs {
				p.sent = append(p.sent, a.String())
			}
		}})
	return p
}

func (p *prober) apply(t *testing.T, cfg proto.NodeConfig) {
	t.Helper()
	if _, err := p.e.Apply(context.Background(), cfg); err != nil {
		t.Fatal(err)
	}
}

// probe is a heartbeat after the last one: a look at failover, then Probe.
func (p *prober) probe(t *testing.T, after time.Duration, want ...string) {
	t.Helper()
	p.now, p.sent = p.now.Add(after), nil
	if _, err := p.e.Failover(); err != nil {
		t.Fatal(err)
	}
	p.e.Probe()
	if !slices.Equal(p.sent, want) {
		t.Fatalf("%s later: probed %v, want %v", after, p.sent, want)
	}
}

// Each hub the node dials is asked once a keepalive, at its own mesh
// address and not at one it relays for; one that failover moved is asked at
// once, and one that left the TCP fallback at every heartbeat until UDP
// carries it (amendment A63).
func TestProbe(t *testing.T) {
	p := newProber(t)
	cfg := testfix.DualSpokeConfig("") // only vps-2 has another way
	cfg.HubKeepalive, cfg.Peers[1].TCPPort = proto.DefaultKeepalive, 443
	cfg.DNS = meshDNS()
	slices.Reverse(cfg.Peers[0].AllowedIPs) // the nas it relays for comes first
	p.apply(t, cfg)
	vps1, vps2, vps3 := testfix.VPS1.MeshIP, testfix.VPS2.MeshIP, testfix.VPS3.MeshIP
	p.probe(t, 0, vps1, vps2, vps3)
	p.probe(t, 18*time.Second)
	p.probe(t, time.Second, vps1, vps2, vps3)
	p.probe(t, 19*time.Second, vps1, vps2, vps3)
	p.probe(t, time.Second, vps2) // 39 s of silence: on its IPv6 endpoint
	p.probe(t, 39*time.Second, vps1, vps2, vps3)
	if got := p.e.RetryUDP([]string{"vps-2"}); len(got) != 1 {
		t.Fatalf("vps-2 is not on the TCP fallback: %v", got)
	}
	for range 3 { // on its endpoint again, which has to show it carries it
		p.probe(t, time.Second, vps2)
	}
	if _, err := p.e.Teardown(context.Background(), &cfg); err != nil {
		t.Fatal(err)
	}
	p.probe(t, time.Hour)
}

// Whom the node asks, and how often: a hub toward which it has a longer
// keepalive of its own by that one; a hub it does not keep alive, a peer
// that dials in and one without an address of its own never. An engine
// without a Probe asks nobody.
func TestProbeWhom(t *testing.T) {
	p := newProber(t)
	cfg := testfix.SpokeConfig("")
	cfg.HubKeepalive, cfg.Peers[0].Keepalive, cfg.Peers[2].Keepalive = proto.DefaultKeepalive, 60, 0
	p.apply(t, cfg)
	vps1, vps2 := testfix.VPS1.MeshIP, testfix.VPS2.MeshIP
	p.probe(t, 0, vps1, vps2)
	p.probe(t, 20*time.Second, vps2)
	p.probe(t, 20*time.Second, vps2)
	p.probe(t, 20*time.Second, vps1, vps2)

	p = newProber(t)
	cfg = testfix.ServerConfig()
	cfg.HubKeepalive = 25 // whole heartbeats: every 20 s, not every 40
	for i := range cfg.Peers {
		cfg.Peers[i].Keepalive = 25
	}
	cfg.Peers = append(cfg.Peers, proto.Peer{Name: testfix.NAS.Name, PublicKey: testfix.WGKey(testfix.NAS.Key),
		AllowedIPs: []string{testfix.NAS.MeshIP + "/32"}, Keepalive: proto.DefaultKeepalive})
	p.apply(t, cfg)
	p.probe(t, 0, vps2, testfix.VPS3.MeshIP)
	p.probe(t, 20*time.Second, vps2, testfix.VPS3.MeshIP)

	r := newRig(t)
	if _, err := r.e.Apply(context.Background(), cfg); err != nil {
		t.Fatal(err)
	}
	r.e.Probe()
}

// An idle hub whose keepalives the node's own silence stays where it is,
// since it answers the probes; a hub that does not is dead after two
// keepalives (live finding, amendment A63).
func TestProbedHubDoesNotFailOver(t *testing.T) {
	for _, answers := range []bool{true, false} {
		r := newRig(t)
		now := testfix.Epoch
		vps2, _ := wg.ParseKey(testfix.WGKey(testfix.VPS2.Key))
		var rx int64
		e := apply.New(apply.Deps{Host: r.h, Routes: r.r, Exit: r.p, Sysctl: r.s, Iface: "wg0", Key: r.key,
			Now: func() time.Time { return now }, Probe: func(addrs []netip.Addr) {
				if answers && slices.Contains(addrs, netip.MustParseAddr(testfix.VPS2.MeshIP)) {
					rx += 32
					r.h.Stats = []wg.PeerStats{{PublicKey: vps2, RxBytes: rx}}
				}
			}})
		cfg := testfix.DualSpokeConfig("")
		cfg.HubKeepalive = proto.DefaultKeepalive
		if _, err := e.Apply(context.Background(), cfg); err != nil {
			t.Fatal(err)
		}
		var moved []string
		for range 30 {
			m, err := e.Failover()
			if err != nil {
				t.Fatal(err)
			}
			moved = append(moved, m...)
			e.Probe()
			now = now.Add(proto.Heartbeat * time.Second)
		}
		if answers != (len(moved) == 0) {
			t.Errorf("a hub that answers (%v) moved: %v", answers, moved)
		}
	}
}
