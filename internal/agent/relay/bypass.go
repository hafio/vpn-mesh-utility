package relay

import "net"

// Bypass makes the Client's connections leave the host past the tunnel,
// so a spoke in exit mode (everything else routed into the tunnel) still
// reaches its hub: on Linux the socket carries Mark, the fwmark exit
// mode's rules let past the tunnel (proto.FwMark); on Windows it is bound
// to the interface IfIndex names, the default route's. The zero value,
// and other systems, dial plainly.
type Bypass struct {
	Mark int
	// IfIndex is the interface of the host's default route of the family
	// (v6 for IPv6), leaving out the tunnel's own adapter.
	IfIndex func(v6 bool) (uint32, error)
}

// Dialer is the dialer whose connections take b's way out.
func (b Bypass) Dialer() *net.Dialer {
	return &net.Dialer{Timeout: dialTimeout, Control: b.control}
}
