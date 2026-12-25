package exitmode_test

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/hafio/vpn-mesh-utility/internal/agent/agentfake"
	"github.com/hafio/vpn-mesh-utility/internal/agent/exitmode"
	"github.com/hafio/vpn-mesh-utility/internal/proto"
)

// Every slot's mark table has a name of its own, and none is a slot's mesh
// firewall (amendment A67).
func TestMarkTableNames(t *testing.T) {
	if a, b := exitmode.MarkTable(0), exitmode.MarkTable(12); a != "meshctl-exit" || b != "meshctl12-exit" {
		t.Fatalf("MarkTable = %s, %s", a, b)
	}
	seen := map[string]bool{}
	for s := proto.Slot(0); s <= proto.MaxSlot; s++ {
		for _, name := range []string{s.Table(), exitmode.MarkTable(s)} {
			if seen[name] {
				t.Errorf("slot %d's table %s is another's too", s, name)
			}
			seen[name] = true
		}
	}
}

// tableCalls are the calls that changed a mark table.
func tableCalls(p *agentfake.Policy) []string {
	return slices.DeleteFunc(slices.Clone(p.Calls), func(c string) bool { return !strings.Contains(c, " table inet ") })
}

// Whatever a killed agent, another version or a hand left of the slot's mark
// table is put right with exit mode on and taken away with it off, with or
// without its rules beside it; one that is as it should be is left alone, and
// so is another slot's (amendment A67).
func TestSyncPutsTheMarkTableRight(t *testing.T) {
	add, del := []string{"add table inet meshctl-exit"}, []string{"del table inet meshctl-exit"}
	for _, c := range []struct {
		name string
		have exitmode.MarkState
		on   bool
		want []string
	}{
		{"on without one", exitmode.MarksNone, true, add},
		{"on with a changed one", exitmode.MarksOther, true, add},
		{"on with a good one", exitmode.MarksReady, true, nil},
		{"off without one", exitmode.MarksNone, false, nil},
		{"off with a changed one", exitmode.MarksOther, false, del},
		{"off with a good one", exitmode.MarksReady, false, del},
	} {
		for _, killed := range []bool{false, true} {
			p := &agentfake.Policy{}
			p.InstallMarks(0, c.have)
			p.InstallMarks(3, exitmode.MarksReady)
			if killed {
				rules, routes := exitmode.Desired(0, "wg0", true, true, false)
				for _, r := range rules {
					p.Install(r)
				}
				for _, r := range routes {
					p.InstallRoute(r)
				}
			}
			if _, err := exitmode.Sync(p, 0, "wg0", c.on, false); err != nil {
				t.Fatalf("%s: %v", c.name, err)
			}
			if got := tableCalls(p); !slices.Equal(got, c.want) {
				t.Errorf("%s (rules left %v): %q, want %q", c.name, killed, got, c.want)
			}
			own, _ := p.Marks(0)
			if other, _ := p.Marks(3); (own == exitmode.MarksReady) != c.on || other != exitmode.MarksReady {
				t.Errorf("%s: left %d, slot 3's %d", c.name, own, other)
			}
			if rules, _ := p.Rules(); (len(rules) == 4) != c.on {
				t.Errorf("%s: rules %v", c.name, rules)
			}
		}
	}

	// While slot 1 has the host's exit, slot 0 has no rules, so its mark
	// table goes, and slot 1's stays.
	p := &agentfake.Policy{NoIPv6: true}
	if _, err := exitmode.Sync(p, 1, "wg1", true, false); err != nil {
		t.Fatal(err)
	}
	p.InstallMarks(0, exitmode.MarksReady)
	if n, err := exitmode.Sync(p, 0, "wg0", true, false); !errors.Is(err, exitmode.ErrExitTaken) || n != 1 {
		t.Fatalf("slot 0 while slot 1 has the exit = %d, %v", n, err)
	}
	own, _ := p.Marks(0)
	if other, _ := p.Marks(1); own != exitmode.MarksNone || other != exitmode.MarksReady {
		t.Fatalf("slot 0's mark table %d, slot 1's %d", own, other)
	}
}

// Without its mark table exit mode goes on where replies come in all the
// same, or where that is not known, and says so; where strict reverse path
// filtering would drop them it stays off, and one that was on is taken off,
// so the tunnel and the way to the control plane live (amendment A67).
func TestSyncWithoutTheMarkTable(t *testing.T) {
	refused := errors.New("operation not supported")
	for _, c := range []struct {
		name   string
		uplink string
		filter int
		on     bool
		say    string
	}{
		{"no filtering", "eth0", 0, true, "on eth0 is not strict"},
		{"loose filtering", "eth0", 2, true, "on eth0 is not strict"},
		{"no default route", "", 0, true, "no default route"},
		{"strict filtering", "eth0", 1, false, "sysctl -w net.ipv4.conf.all.rp_filter=2"},
	} {
		for _, was := range []bool{false, true} {
			p := &agentfake.Policy{Uplink: c.uplink, RPFilter: c.filter}
			if was {
				if _, err := exitmode.Sync(p, 0, "wg0", true, false); err != nil {
					t.Fatal(err)
				}
				p.InstallMarks(0, exitmode.MarksNone) // `nft flush ruleset`
			}
			p.Calls, p.Fail, p.FailOn = nil, refused, "AddMarks"
			n, err := exitmode.Sync(p, 0, "wg0", true, false)
			if !errors.Is(err, refused) || errors.Is(err, exitmode.ErrMarkTable) != c.on || !strings.Contains(err.Error(), c.say) ||
				!strings.Contains(err.Error(), "modprobe") {
				t.Errorf("%s: Sync = %v", c.name, err)
			}
			want := 0
			if c.on != was {
				want = 6 // the rules and routes of both families, added or removed
			}
			if n != want || len(p.Calls) != want {
				t.Errorf("%s (on before %v): %d changes, calls %q; want %d", c.name, was, n, p.Calls, want)
			}
			rules, _ := p.Rules()
			routes, _ := p.Routes(proto.RouteTable)
			if (len(rules) == 4 && len(routes) == 2) != c.on || !c.on && len(rules)+len(routes) != 0 {
				t.Errorf("%s (on before %v): rules %v, routes %v", c.name, was, rules, routes)
			}
		}
	}
}

// deaf is a host that refuses the mark table and does not say how it filters.
type deaf struct {
	*agentfake.Policy
	refused, unread error
}

func (d deaf) AddMarks(proto.Slot) error         { return d.refused }
func (d deaf) ReversePath() (string, int, error) { return "", 0, d.unread }

// What cannot be read or removed never stops exit mode from doing what was
// asked (amendment A67): with the filtering unread it goes on, beside a
// kernel without IPv6 policy routing too; a mark table that cannot be read is
// made anew with exit mode on and no matter with it off, as on a kernel
// without nf_tables; one that cannot be removed is reported, the rules gone.
func TestSyncMarkTableFailures(t *testing.T) {
	refused, boom := errors.New("operation not supported"), errors.New("no such file or directory")
	d := deaf{Policy: &agentfake.Policy{V6Unrouted: true}, refused: refused, unread: boom}
	n, err := exitmode.Sync(d, 0, "wg0", true, false)
	for _, want := range []error{exitmode.ErrIPv6Unguarded, exitmode.ErrMarkTable, refused} {
		if !errors.Is(err, want) {
			t.Errorf("Sync = %v, want it to wrap %q", err, want)
		}
	}
	if n != 3 || err == nil || !strings.Contains(err.Error(), boom.Error()) {
		t.Errorf("Sync = %d, %v", n, err)
	}

	p := &agentfake.Policy{Fail: boom, FailOn: "Marks"}
	if n, err := exitmode.Sync(p, 0, "wg0", false, false); n != 0 || err != nil {
		t.Errorf("off with an unreadable table = %d, %v", n, err)
	}
	if n, err := exitmode.Sync(p, 0, "wg0", true, false); n != 7 || err != nil {
		t.Errorf("on with an unreadable table = %d, %v", n, err)
	}

	p.FailOn = "DelMarks"
	n, err = exitmode.Sync(p, 0, "wg0", false, false)
	if !errors.Is(err, exitmode.ErrMarkTable) || !errors.Is(err, boom) || n != 6 {
		t.Errorf("off with a table that stays = %d, %v", n, err)
	}
	if rules, _ := p.Rules(); len(rules) != 0 {
		t.Errorf("rules left: %v", rules)
	}
	p.Fail = nil
	if n, err := exitmode.Sync(p, 0, "wg0", false, false); n != 1 || err != nil {
		t.Errorf("the next one = %d, %v", n, err)
	}
}
