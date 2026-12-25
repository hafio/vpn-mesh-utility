package exitmode

// The mark table (amendment A67) is wg-quick's CONNMARK. The agent's own
// packets carry the fwmark past the tunnel, but the replies to them come in
// without one. A host with strict reverse path filtering (rp_filter 1, what
// RHEL and its kin set) then looks up the way back to their source by exit
// mode's rules, finds the tunnel in place of the interface they came in on,
// and drops them: WireGuard's, the TCP fallback's and the control plane's,
// so the tunnel, the internet and the way to turn the exit off go together.
// The table keeps the mark with the connection and puts it on what comes
// back, before the kernel routes it:
//
//	table inet meshctl-exit {
//		chain mark_save {
//			type filter hook postrouting priority mangle; policy accept;
//			meta mark 0xca6c ct mark set meta mark
//		}
//		chain mark_restore {
//			type filter hook prerouting priority mangle; policy accept;
//			ct mark 0xca6c meta mark set ct mark
//		}
//	}
//
// The kernel heeds the mark there with src_valid_mark 1, which every config
// with an exit sets. The rules name no protocol: the tunnel is UDP, the TCP
// fallback and the control plane are TCP, and an ICMP error about any of them
// (a smaller path MTU) belongs to its connection. Every other mark, of a
// packet or a connection, is left as it is.

import (
	"errors"
	"fmt"

	"github.com/hafio/vpn-mesh-utility/internal/proto"
)

// MarkTable is the name of slot s's mark table, in the inet family (both IPv4
// and IPv6): meshctl-exit, meshctl1-exit, ...
func MarkTable(s proto.Slot) string { return s.Table() + "-exit" }

// MarkState is what the host holds of a slot's mark table.
type MarkState int

const (
	// MarksNone is no table.
	MarksNone MarkState = iota
	// MarksOther is a table of that name that is not as AddMarks makes it:
	// changed by hand, or another version's.
	MarksOther
	// MarksReady is the table as AddMarks makes it.
	MarksReady
)

// rpStrict is the rp_filter that takes a packet only on the interface that
// leads back to its source; 0 takes any and 2 one with any way back.
const rpStrict = 1

// ErrMarkTable is exit mode as it was asked for, on or off, without its mark
// table as it should be: the table cannot be installed on a host that takes
// the replies all the same, or cannot be removed, which changes nothing for
// the host's traffic. The apply logs it and goes on.
var ErrMarkTable = errors.New("exit mode's mark table is not as it should be")

// withoutMarks decides about exit mode when the mark table cannot be
// installed, for err. off is why it must stay off: replies to the tunnel
// would be dropped. Otherwise it goes on, as it did before there was a table,
// and loose is the ErrMarkTable that says so; also where the filtering is not
// known, since a host that works must go on working.
func withoutMarks(p Policy, err error) (loose, off error) {
	iface, filter, readErr := p.ReversePath()
	why := "since reverse path filtering on " + iface + " is not strict"
	switch {
	case readErr != nil:
		why = "though how strict reverse path filtering is could not be read: " + readErr.Error()
	case iface == "":
		why = "though there is no default route yet to see how strict reverse path filtering is"
	case filter == rpStrict:
		return nil, fmt.Errorf("exit mode is off: %w; without that table the strict reverse path filtering on %s (rp_filter 1) drops every reply "+
			"to the tunnel and the control plane: load nf_tables with its connection tracking (`modprobe -a nf_tables nft_ct`), "+
			"or filter loosely (`sysctl -w net.ipv4.conf.all.rp_filter=2`)", err, iface)
	}
	return fmt.Errorf("%w: %w; exit mode is on without it, %s; with rp_filter 1 it would cut this node off, so keep it at 0 or 2, "+
		"or load nf_tables with its connection tracking (`modprobe -a nf_tables nft_ct`)", ErrMarkTable, err, why), nil
}
