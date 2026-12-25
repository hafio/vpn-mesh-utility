package apply_test

import (
	"context"
	"errors"
	"fmt"
	"net/netip"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/hafio/vpn-mesh-utility/internal/agent/agentfake"
	"github.com/hafio/vpn-mesh-utility/internal/agent/apply"
	"github.com/hafio/vpn-mesh-utility/internal/agent/policy"
	"github.com/hafio/vpn-mesh-utility/internal/agent/wg"
	"github.com/hafio/vpn-mesh-utility/internal/proto"
	"github.com/hafio/vpn-mesh-utility/internal/testfix"
)

// relayConfig is a relaying hub's config with its first peers, which it
// dials and keeps alive, and the first rules of its mesh firewall.
func relayConfig(peers, rules int) proto.NodeConfig {
	cfg := testfix.ServerConfig()
	cfg.HubKeepalive, cfg.Peers = proto.DefaultKeepalive, cfg.Peers[:peers]
	for i := range cfg.Peers {
		cfg.Peers[i].Keepalive = proto.DefaultKeepalive
	}
	cfg.Policy = testfix.Policy()
	cfg.Policy.Rules = cfg.Policy.Rules[:rules]
	cfg.Sysctl = []proto.Sysctl{{Key: proto.SysctlIPForward, Value: "1"}}
	return cfg
}

// left is what the host holds that relays mesh traffic, and whether a table
// filters it.
func (r *rig) left() string {
	table, _ := r.k.Holds()
	dev, ok := r.h.DeviceOf("wg0")
	if !ok {
		return fmt.Sprintf("no wg0, table %v", table != nil)
	}
	routes, _ := r.r.List("wg0")
	return fmt.Sprintf("peers %d, routes %d, forwarding %v, table %v", len(dev.Peers), len(routes), r.s.Values[proto.SysctlIPForward] == "1",
		table != nil)
}

// gate is a mesh firewall that notes what the host held when it was asked
// for a table.
type gate struct {
	apply.MeshFirewall
	r   *rig
	saw []string
}

func (g *gate) Sync(rs *policy.Ruleset) (int, error) {
	g.saw = append(g.saw, g.r.left())
	return g.MeshFirewall.Sync(rs)
}

// stuckHost is a host whose WireGuard device takes no change, and whose
// interface cannot be removed either when kept is set.
type stuckHost struct {
	*agentfake.Host
	kept bool
}

func (stuckHost) Configure(string, wg.Change) error { return errors.New("device busy") }

func (h stuckHost) DeleteLink(name string) error {
	if h.kept {
		return errors.New("operation not permitted")
	}
	return h.Host.DeleteLink(name)
}

// The mesh firewall's table is asked for before the peers it filters, their
// routes and the forwarding are in place, by a first config and by one that
// adds a peer (amendment A66).
func TestMeshFirewallComesBeforeThePeers(t *testing.T) {
	r := newRig(t)
	g := &gate{MeshFirewall: &policy.Enforcer{K: r.k}, r: r}
	e := apply.New(apply.Deps{Host: r.h, Routes: r.r, Exit: r.p, Sysctl: r.s, MeshFirewall: g, Iface: "wg0", Key: r.key})
	for _, cfg := range []proto.NodeConfig{relayConfig(1, 6), relayConfig(2, 3)} {
		if _, err := e.Apply(context.Background(), cfg); err != nil {
			t.Fatal(err)
		}
	}
	want := []string{"peers 0, routes 0, forwarding false, table false", "peers 1, routes 1, forwarding true, table true"}
	if !slices.Equal(g.saw, want) {
		t.Fatalf("on the host at the mesh firewall's step: %q, want %q", g.saw, want)
	}
	if got := r.left(); got != "peers 2, routes 2, forwarding true, table true" {
		t.Fatalf("after both configs: %s", got)
	}
}

// What a refused table leaves at an agent's start (amendment A66): nothing
// that relays when no table of the agent's is in place -- no peers, or no
// interface when they cannot be taken off -- and the peers of the table that
// is, without the new config's.
func TestRefusedTableAtStart(t *testing.T) {
	ctx, refused := context.Background(), errors.New("no buffer space available")
	for name, c := range map[string]struct {
		// ran is whether an earlier run of the agent left its config on the
		// host, flushed whether its table is gone since.
		ran, flushed bool
		host         func(*agentfake.Host) wg.Host
		left, want   string
	}{
		"after a reboot": {left: "peers 0, routes 0, forwarding false, table false", want: "wg0 has no peers until there is one"},
		"without the table": {ran: true, flushed: true,
			left: "peers 0, routes 1, forwarding true, table false", want: "wg0 has no peers until there is one"},
		"with the older table": {ran: true,
			left: "peers 1, routes 1, forwarding true, table true", want: "install the table meshctl"},
		"peers that stay": {ran: true, flushed: true, host: func(h *agentfake.Host) wg.Host { return stuckHost{Host: h} },
			left: "no wg0, table false", want: "wg0 was removed"},
		"an interface that stays": {ran: true, flushed: true, host: func(h *agentfake.Host) wg.Host { return stuckHost{Host: h, kept: true} },
			left: "peers 1, routes 1, forwarding true, table false", want: "ip link del wg0"},
	} {
		r := newRig(t)
		if c.ran {
			if _, err := r.e.Apply(ctx, relayConfig(1, 6)); err != nil {
				t.Fatal(err)
			}
		}
		if c.flushed {
			r.k.Flush()
		}
		r.k.SetReplaceErr(refused)
		var host wg.Host = r.h
		if c.host != nil {
			host = c.host(r.h)
		}
		ran := len(r.fw.Applied)
		e := apply.New(apply.Deps{Host: host, Routes: r.r, Exit: r.p, Sysctl: r.s, MeshFirewall: &policy.Enforcer{K: r.k}, Firewall: r.fw,
			Iface: "wg0", Key: r.key})
		_, err := e.Apply(ctx, relayConfig(2, 3))
		if !isStep(err, apply.StepPolicy) || !errors.Is(err, refused) || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: Apply = %v, want %q", name, err, c.want)
		}
		if got := r.left(); got != c.left {
			t.Errorf("%s: left %s, want %s", name, got, c.left)
		}
		if len(r.fw.Applied) != ran {
			t.Errorf("%s: firewalld was asked to let the mesh through", name)
		}
	}
}

// While the agent runs, a refused table leaves the previous config's peers
// under the previous table, which applying that config again finds as it
// was; once the table is gone too, no peer is left, none is dialled or
// asked, and the config is whole again when the kernel takes the table
// (amendment A66).
func TestRefusedTableWhileRunning(t *testing.T) {
	r := newRig(t)
	now, asked := testfix.Epoch, 0
	e := apply.New(apply.Deps{Host: r.h, Routes: r.r, Exit: r.p, Sysctl: r.s, MeshFirewall: &policy.Enforcer{K: r.k}, Iface: "wg0", Key: r.key,
		Now: func() time.Time { return now }, Probe: func([]netip.Addr) { asked++ }})
	ctx := context.Background()
	cfg := relayConfig(1, 6)
	cfg.Peers[0].Fallback = testfix.VPS2.Endpoint6 // failover has somewhere to go
	if _, err := e.Apply(ctx, cfg); err != nil {
		t.Fatal(err)
	}
	const whole = "peers 1, routes 1, forwarding true, table true"
	_, mark := r.k.Holds()
	r.k.SetReplaceErr(errors.New("no buffer space available"))
	if _, err := e.Apply(ctx, relayConfig(2, 3)); !isStep(err, apply.StepPolicy) || errors.Is(err, policy.ErrNoTable) {
		t.Fatalf("a refused table = %v", err)
	}
	if _, got := r.k.Holds(); r.left() != whole || got != mark {
		t.Fatalf("left %s, table %s; want %s, table %s", r.left(), got, whole, mark)
	}
	if res, err := e.Apply(ctx, cfg); err != nil || res.Changes != 0 {
		t.Fatalf("the previous config again = %+v, %v", res, err)
	}

	r.k.Flush()
	if _, err := e.Reassert(ctx, cfg); !isStep(err, apply.StepPolicy) || !errors.Is(err, policy.ErrNoTable) {
		t.Fatalf("without a table = %v", err)
	}
	if got := r.left(); got != "peers 0, routes 1, forwarding true, table false" {
		t.Fatalf("without a table: left %s", got)
	}
	before := r.h.Mutations()
	now = now.Add(time.Hour)
	if moved, err := e.Failover(); err != nil || moved != nil || r.h.Mutations() != before {
		t.Fatalf("Failover without peers = %v, %v; %d host changes", moved, err, r.h.Mutations()-before)
	}
	if e.Probe(); asked != 0 {
		t.Fatalf("%d probes without peers", asked)
	}
	r.k.SetReplaceErr(nil)
	if _, err := e.Reassert(ctx, cfg); err != nil || r.left() != whole {
		t.Fatalf("with the table again = %v, left %s", err, r.left())
	}
}
