//go:build linux

package exitmode

import (
	"errors"
	"fmt"
	"net"
	"os"
	"reflect"
	"strings"
	"syscall"
	"testing"

	"github.com/google/nftables"
	"github.com/google/nftables/binaryutil"
	"github.com/google/nftables/expr"
	"github.com/google/nftables/userdata"
	"github.com/vishvananda/netlink"

	"github.com/hafio/vpn-mesh-utility/internal/proto"
)

// The mark table (amendment A67): after routing, the agents' fwmark goes from
// a packet to its connection, and before routing from the connection to a
// packet, of either family and any protocol; another mark matches neither.
func TestBuildMarks(t *testing.T) {
	table := marksTable(2)
	if table.Name != "meshctl2-exit" || table.Family != nftables.TableFamilyINet {
		t.Fatalf("slot 2's table %+v", table)
	}
	mark := binaryutil.NativeEndian.PutUint32(proto.FwMark)
	want := []struct {
		name string
		hook nftables.ChainHook
		x    []expr.Any
	}{
		{"mark_save", *nftables.ChainHookPostrouting, []expr.Any{
			&expr.Meta{Key: expr.MetaKeyMARK, Register: 1}, &expr.Cmp{Op: expr.CmpOpEq, Register: 1, Data: mark},
			&expr.Meta{Key: expr.MetaKeyMARK, Register: 1}, &expr.Ct{Key: expr.CtKeyMARK, Register: 1, SourceRegister: true}}},
		{"mark_restore", *nftables.ChainHookPrerouting, []expr.Any{
			&expr.Ct{Key: expr.CtKeyMARK, Register: 1}, &expr.Cmp{Op: expr.CmpOpEq, Register: 1, Data: mark},
			&expr.Ct{Key: expr.CtKeyMARK, Register: 1}, &expr.Meta{Key: expr.MetaKeyMARK, Register: 1, SourceRegister: true}}},
	}
	got := buildMarks(table)
	if len(got) != len(want) {
		t.Fatalf("%d chains, want %d", len(got), len(want))
	}
	for i, w := range want {
		c := got[i].chain
		if c.Name != w.name || c.Table != table || *c.Hooknum != w.hook || c.Type != nftables.ChainTypeFilter ||
			*c.Priority != *nftables.ChainPriorityMangle || *c.Policy != nftables.ChainPolicyAccept {
			t.Errorf("chain %d = %+v", i, c)
		}
		r := got[i].rule
		if r.Table != table || r.Chain != c || !reflect.DeepEqual(r.Exprs, w.x) || !tagged([]*nftables.Rule{r}) {
			t.Errorf("%s's rule = %+v", w.name, r)
		}
	}
	other := &nftables.Rule{UserData: userdata.AppendString(nil, userdata.TypeComment, "meshctl exit marks 0")}
	for name, rs := range map[string][]*nftables.Rule{
		"no rule":          nil,
		"another version":  {other},
		"no comment":       {{}},
		"a rule beside it": {got[0].rule, {}},
	} {
		if tagged(rs) {
			t.Errorf("%s passes for the agent's chain", name)
		}
	}
}

// refuseOnce answers what was sent, one message or a batch, as a kernel
// without nf_tables does: with a single error, which here says how many
// messages it is for. M is a netlink message, of a module this one does not
// import itself.
func refuseOnce[M any](sent []M) ([]M, error) {
	return nil, fmt.Errorf("%d sent: %w", len(sent), syscall.EOPNOTSUPP)
}

// A kernel without nf_tables is asked for its tables, one message, and gets
// no batch, whose answers would be waited for without end (amendment A67).
func TestInstallMarksWithoutNfTables(t *testing.T) {
	c, err := nftables.New(nftables.WithTestDial(refuseOnce))
	if err != nil {
		t.Fatal(err)
	}
	err = installMarks(c, marksTable(0))
	if !errors.Is(err, syscall.EOPNOTSUPP) || !strings.Contains(err.Error(), "install the table inet meshctl-exit") ||
		!strings.Contains(err.Error(), " 1 sent") {
		t.Fatalf("installMarks = %v", err)
	}
}

// The uplink is the default route's interface with the lowest metric, a
// multipath route's first; other routes and a blackhole have none.
func TestUplink(t *testing.T) {
	_, lan, _ := net.ParseCIDR("192.168.1.0/24")
	_, def, _ := net.ParseCIDR("0.0.0.0/0")
	for name, c := range map[string]struct {
		rs   []netlink.Route
		want int
	}{
		"none":        {nil, 0},
		"a LAN only":  {[]netlink.Route{{Dst: lan, LinkIndex: 2}}, 0},
		"a blackhole": {[]netlink.Route{{Dst: def, Priority: 5}, {Dst: def, LinkIndex: 4, Priority: 600}}, 4},
		"lowest metric": {[]netlink.Route{{Dst: def, LinkIndex: 3, Priority: 600}, {LinkIndex: 2, Priority: 100},
			{Dst: def, LinkIndex: 4, Priority: 700}}, 2},
		"multipath": {[]netlink.Route{{Dst: def, MultiPath: []*netlink.NexthopInfo{{LinkIndex: 7}, {LinkIndex: 8}}}}, 7},
	} {
		if got := uplink(c.rs); got != c.want {
			t.Errorf("%s: interface %d, want %d", name, got, c.want)
		}
	}
}

// Without CAP_NET_ADMIN the kernel refuses the mark table, and each error
// says what was attempted; the way the host filters needs no privilege.
// Skipped as root, where the calls would change the host.
func TestMarksWithoutPrivilege(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("as root this would change the host's nftables")
	}
	p := NewPolicy()
	if _, err := p.Rules(); err != nil {
		t.Skipf("no netlink here: %v", err)
	}
	if err := p.AddMarks(0); err == nil || !strings.Contains(err.Error(), "install the table inet meshctl-exit") {
		t.Errorf("AddMarks = %v", err)
	}
	if err := p.DelMarks(0); err == nil || !strings.Contains(err.Error(), "remove the table inet meshctl-exit") {
		t.Errorf("DelMarks = %v", err)
	}
	if _, mode, err := p.ReversePath(); err != nil || mode < 0 || mode > 2 {
		t.Errorf("ReversePath = %d, %v", mode, err)
	}
}
