package api

import (
	"strings"
	"testing"
	"time"

	"github.com/hafio/vpn-mesh-utility/internal/proto"
	"github.com/hafio/vpn-mesh-utility/internal/testfix"
)

func TestDashboardHealth(t *testing.T) {
	now := testfix.Epoch
	seen := func(d time.Duration) int64 { return now.Add(-d).Unix() }
	for _, c := range []struct {
		n    NodeInfo
		want string
	}{
		{NodeInfo{Disabled: true}, proto.HealthOff},
		{NodeInfo{}, proto.HealthOff},
		{NodeInfo{Enrolled: true}, proto.HealthBad},
		// Dead: no heartbeat for two (amendment A59).
		{NodeInfo{Enrolled: true, LastSeen: seen(time.Minute), InSync: true}, proto.HealthBad},
		{NodeInfo{Enrolled: true, Alive: true, LastSeen: seen(time.Second), Degraded: []string{"firewall"}}, proto.HealthWarn},
		{NodeInfo{Enrolled: true, Alive: true, LastSeen: seen(time.Second), InSync: true, Rollback: &proto.Rollback{From: 5, To: 4}}, proto.HealthBad},
		{NodeInfo{Enrolled: true, Alive: true, LastSeen: seen(time.Second)}, proto.HealthWarn},
		{NodeInfo{Enrolled: true, Alive: true, LastSeen: seen(time.Second), InSync: true}, proto.HealthOK},
		{NodeInfo{Role: "phone"}, proto.HealthOff},
		{NodeInfo{Role: "phone", Enrolled: true}, proto.HealthWarn},
		{NodeInfo{Role: "phone", Enrolled: true, InSync: true}, proto.HealthOff},
		{NodeInfo{Role: "phone", Enrolled: true, InSync: true, LastHeard: seen(10 * time.Minute)}, proto.HealthOff},
		{NodeInfo{Role: "phone", Enrolled: true, InSync: true, Alive: true, LastHeard: seen(time.Second)}, proto.HealthOK},
		{NodeInfo{Role: "phone", Disabled: true, Enrolled: true, InSync: true, Alive: true, LastHeard: seen(time.Second)}, proto.HealthOff},
	} {
		if got, label := Health(c.n, now); got != c.want || label == "" {
			t.Errorf("Health(%+v) = %s %q, want %s", c.n, got, label, c.want)
		}
	}
	if _, label := Health(NodeInfo{Enrolled: true, LastSeen: seen(time.Minute)}, now); label != "dead" {
		t.Errorf("a dead node = %q", label)
	}
	// Two hubs that do not hear each other (amendment A59) warn, after
	// what is wrong with the node itself.
	pair := NodeInfo{Role: "hub", Enrolled: true, Alive: true, LastSeen: seen(time.Second), InSync: true,
		Reach: []string{"vps-1 and vps-2 do not reach each other", "vps-3 hears nothing from vps-1"}}
	if got, label := Health(pair, now); got != proto.HealthWarn || label != "vps-1 and vps-2 do not reach each other; vps-3 hears nothing from vps-1" {
		t.Errorf("a hub its peers do not hear = %s %q", got, label)
	}
	pair.InSync = false
	if _, label := Health(pair, now); !strings.HasPrefix(label, "applying") {
		t.Errorf("a hub applying a config = %q", label)
	}
	// A spoke that reaches hubs through the TCP fallback (amendment A57)
	// warns: UDP is blocked where it is.
	tcp := NodeInfo{Role: "spoke", Enrolled: true, Alive: true, LastSeen: seen(time.Second), InSync: true, OverTCP: []string{"vps-1", "vps-2"}}
	if got, label := Health(tcp, now); got != proto.HealthWarn || label != "reaches vps-1, vps-2 over TCP: WireGuard over UDP is blocked where it is" {
		t.Errorf("a spoke over TCP = %s %q", got, label)
	}
	// A hub relay failover judged down (amendment A40) says so, and since
	// when, even while its heartbeat is back.
	down := NodeInfo{Role: "hub", Enrolled: true, Alive: true, LastSeen: seen(time.Second), InSync: true, DownSince: seen(time.Hour)}
	if got, label := Health(down, now); got != proto.HealthBad || label != "down since 2026-10-12 07:00 UTC; its pairs relay through other hubs" {
		t.Errorf("a down hub = %s %q", got, label)
	}
	if _, label := Health(down, now.In(time.FixedZone("SGT", 8*3600))); label != "down since 2026-10-12 15:00 SGT; its pairs relay through other hubs" {
		t.Errorf("a down hub, the server in SGT = %q", label)
	}
	// Two nodes of one mesh on one machine (amendment A53) are a warning,
	// named.
	shared := NodeInfo{Enrolled: true, Alive: true, LastSeen: seen(time.Second), InSync: true, SharesMachine: []string{"box", "hub4"}}
	if got, label := Health(shared, now); got != proto.HealthWarn || !strings.Contains(label, "on one machine with box, hub4 of this mesh") {
		t.Errorf("a node sharing its machine = %s %q", got, label)
	}
	// A phone is heard of through its hubs, anything else by its
	// heartbeat.
	if (NodeInfo{Role: "phone", LastSeen: 1, LastHeard: 2}).Seen() != 2 || (NodeInfo{Role: "spoke", LastSeen: 1, LastHeard: 2}).Seen() != 1 {
		t.Fatal("Seen")
	}
	// The pages show "alive", else when it was last seen; a clock that ran
	// ahead of the report shows 0s, never a negative age.
	for _, c := range []struct {
		alive bool
		at    int64
		want  string
	}{
		{true, seen(time.Hour), "alive"},
		{false, 0, "never"},
		{false, seen(90 * time.Second), "last seen 1m30s ago"},
		{false, now.Add(time.Minute).Unix(), "last seen 0s ago"},
	} {
		if got := SeenLabel(c.alive, c.at, now); got != c.want {
			t.Errorf("SeenLabel(%v, %d) = %q, want %q", c.alive, c.at, got, c.want)
		}
	}
}
