//go:build linux

package exitmode

import (
	"fmt"
	"slices"

	"github.com/google/nftables"
	"github.com/google/nftables/binaryutil"
	"github.com/google/nftables/expr"
	"github.com/google/nftables/userdata"
	"github.com/vishvananda/netlink"

	"github.com/hafio/vpn-mesh-utility/internal/agent/sysctl"
	"github.com/hafio/vpn-mesh-utility/internal/proto"
)

// marksTag is the comment on each rule of a mark table, by which Marks knows
// the table is as AddMarks makes it: change it with the rules.
const marksTag = "meshctl exit marks 1"

func marksTable(s proto.Slot) *nftables.Table {
	return &nftables.Table{Family: nftables.TableFamilyINet, Name: MarkTable(s)}
}

// markChain is a chain of the mark table and its one rule.
type markChain struct {
	chain *nftables.Chain
	rule  *nftables.Rule
}

// buildMarks is what the mark table t holds (marks.go).
func buildMarks(t *nftables.Table) []markChain {
	accept := nftables.ChainPolicyAccept
	chain := func(name string, hook *nftables.ChainHook, x ...expr.Any) markChain {
		c := &nftables.Chain{Name: name, Table: t, Type: nftables.ChainTypeFilter, Hooknum: hook, Priority: nftables.ChainPriorityMangle,
			Policy: &accept}
		return markChain{c, &nftables.Rule{Table: t, Chain: c, Exprs: x, UserData: userdata.AppendString(nil, userdata.TypeComment, marksTag)}}
	}
	ours := &expr.Cmp{Op: expr.CmpOpEq, Register: 1, Data: binaryutil.NativeEndian.PutUint32(proto.FwMark)}
	return []markChain{
		chain("mark_save", nftables.ChainHookPostrouting,
			&expr.Meta{Key: expr.MetaKeyMARK, Register: 1}, ours,
			&expr.Meta{Key: expr.MetaKeyMARK, Register: 1}, &expr.Ct{Key: expr.CtKeyMARK, Register: 1, SourceRegister: true}),
		chain("mark_restore", nftables.ChainHookPrerouting,
			&expr.Ct{Key: expr.CtKeyMARK, Register: 1}, ours,
			&expr.Ct{Key: expr.CtKeyMARK, Register: 1}, &expr.Meta{Key: expr.MetaKeyMARK, Register: 1, SourceRegister: true}),
	}
}

// tagged reports whether rs is the one rule of a chain AddMarks made.
func tagged(rs []*nftables.Rule) bool {
	if len(rs) != 1 {
		return false
	}
	comment, ok := userdata.GetString(rs[0].UserData, userdata.TypeComment)
	return ok && comment == marksTag
}

func (netlinkPolicy) Marks(s proto.Slot) (MarkState, error) {
	c, err := nftables.New()
	if err != nil {
		return MarksNone, fmt.Errorf("open nftables: %w", err)
	}
	t := marksTable(s)
	tables, err := c.ListTablesOfFamily(t.Family)
	if err != nil {
		return MarksNone, fmt.Errorf("list the nftables tables: %w", err)
	}
	if !slices.ContainsFunc(tables, func(x *nftables.Table) bool { return x.Name == t.Name }) {
		return MarksNone, nil
	}
	for _, m := range buildMarks(t) {
		if rules, err := c.GetRules(t, m.chain); err != nil || !tagged(rules) {
			return MarksOther, nil // a chain or its rule is gone or not ours: replace it all
		}
	}
	return MarksReady, nil
}

func (netlinkPolicy) AddMarks(s proto.Slot) error {
	c, err := nftables.New()
	if err != nil {
		return fmt.Errorf("open nftables: %w", err)
	}
	return installMarks(c, marksTable(s))
}

// installMarks has c put the mark table t in the kernel, in place of one of
// that name. It lists the tables first: a kernel without nf_tables answers a
// whole batch with one error, and Flush waits for an answer to each message
// of it, so it would never return.
func installMarks(c *nftables.Conn, t *nftables.Table) error {
	if _, err := c.ListTablesOfFamily(t.Family); err != nil {
		return fmt.Errorf("install the table inet %s: list the nftables tables: %w", t.Name, err)
	}
	c.AddTable(t) // so there is one to delete, with whatever it held
	c.DelTable(t)
	c.AddTable(t)
	for _, m := range buildMarks(t) {
		c.AddChain(m.chain)
		c.AddRule(m.rule)
	}
	if err := c.Flush(); err != nil {
		return fmt.Errorf("install the table inet %s: %w", t.Name, err)
	}
	return nil
}

func (netlinkPolicy) DelMarks(s proto.Slot) error {
	c, err := nftables.New()
	if err != nil {
		return fmt.Errorf("open nftables: %w", err)
	}
	t := marksTable(s)
	c.DelTable(t)
	if err := c.Flush(); err != nil {
		return fmt.Errorf("remove the table inet %s: %w", t.Name, err)
	}
	return nil
}

// uplink is the index of the interface of the default route among rs that
// the kernel prefers, the one with the lowest metric; 0 without one.
func uplink(rs []netlink.Route) int {
	index, metric := 0, 0
	for _, r := range rs {
		if r.Dst != nil {
			if ones, _ := r.Dst.Mask.Size(); ones != 0 {
				continue
			}
		}
		i := r.LinkIndex
		if len(r.MultiPath) > 0 {
			i = r.MultiPath[0].LinkIndex
		}
		if i != 0 && (index == 0 || r.Priority < metric) {
			index, metric = i, r.Priority
		}
	}
	return index
}

func (netlinkPolicy) ReversePath() (string, int, error) {
	filter := &netlink.Route{Table: MainTable}
	rs, err := dump(func() ([]netlink.Route, error) {
		return netlink.RouteListFiltered(netlink.FAMILY_V4, filter, netlink.RT_FILTER_TABLE)
	})
	if err != nil {
		return "", 0, fmt.Errorf("list the IPv4 routes: %w", err)
	}
	index := uplink(rs)
	if index == 0 {
		return "", 0, nil
	}
	l, err := netlink.LinkByIndex(index)
	if err != nil {
		return "", 0, fmt.Errorf("look up the interface of the default route: %w", err)
	}
	name := l.Attrs().Name
	mode, err := sysctl.New().RPFilter(name)
	return name, mode, err
}
