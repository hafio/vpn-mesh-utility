package exitmode

// Direct routes are what keeps the tunnel's own traffic out of the tunnel
// where exit mode is split default routes (Windows, amendment A62): a host
// route to each hub's public address and to the control plane through the
// gateway the host would use without the tunnel. Binding the tunnel's
// sockets to the physical interface did not hold on its own on a real
// laptop, and it never covered the agent's connections to the control
// plane. Choosing the routes is pure and kept apart from the Windows types,
// so every platform's tests pin it.

import (
	"cmp"
	"net/netip"
	"slices"

	"github.com/hafio/vpn-mesh-utility/internal/proto"
)

// directMetric is slot 0's DirectMetric.
const directMetric = 20100

// DirectMetric is the route metric that marks slot s's direct routes: 20100
// + slot.
func DirectMetric(s proto.Slot) uint32 { return directMetric + uint32(s) }

// HostRoute is one route of the host, as far as direct routes care.
type HostRoute struct {
	Prefix   netip.Prefix
	Iface    uint64     // the interface's LUID
	NextHop  netip.Addr // unspecified for on-link
	Metric   uint32     // the route's own
	IfMetric uint32     // the interface's
	Tunnel   bool       // on a meshctl adapter, this mesh's or another's
	Down     bool       // its interface is not connected
}

// directOfAny says r is some slot's direct route.
func (r HostRoute) directOfAny() bool {
	return !r.Tunnel && r.Prefix.IsSingleIP() && r.Metric >= DirectMetric(0) && r.Metric <= DirectMetric(proto.MaxSlot)
}

// Direct returns which direct routes to add and which to remove so that
// every address of want leaves the host past the tunnel. Only slot s's own
// routes are ever removed. An address the host has a route to that is more
// specific than the split default routes (a LAN, a human's own /32, the
// mesh) needs none; one the host has no way to now keeps the route it has.
func Direct(s proto.Slot, want []netip.Addr, have []HostRoute) (add, del []HostRoute) {
	wanted := directTargets(want)
	own := map[netip.Addr][]HostRoute{}
	for _, r := range have {
		if !r.directOfAny() || r.Metric != DirectMetric(s) {
			continue
		}
		if a := r.Prefix.Addr(); slices.Contains(wanted, a) {
			own[a] = append(own[a], r)
		} else {
			del = append(del, r)
		}
	}
	for _, a := range wanted {
		way, ok := wayTo(a, have)
		if !ok {
			continue
		}
		if way.Prefix.Bits() > 1 {
			del = append(del, own[a]...)
			continue
		}
		r := HostRoute{Prefix: netip.PrefixFrom(a, a.BitLen()), Iface: way.Iface, NextHop: way.NextHop, Metric: DirectMetric(s)}
		there := false
		for _, o := range own[a] {
			// The zone of a link-local gateway is its interface's index, which
			// Windows may leave out of either route.
			if o.Iface == r.Iface && o.NextHop.WithZone("") == r.NextHop.WithZone("") {
				there = true
			} else {
				del = append(del, o)
			}
		}
		if !there {
			add = append(add, r)
		}
	}
	slices.SortFunc(add, compareHostRoutes)
	slices.SortFunc(del, compareHostRoutes)
	return add, del
}

// directTargets are the addresses of want a route can be made for, sorted,
// each once.
func directTargets(want []netip.Addr) []netip.Addr {
	var out []netip.Addr
	for _, a := range want {
		a = a.Unmap().WithZone("")
		if !a.IsValid() || a.IsUnspecified() || a.IsLoopback() || a.IsMulticast() || a.IsLinkLocalUnicast() {
			continue
		}
		out = append(out, a)
	}
	slices.SortFunc(out, netip.Addr.Compare)
	return slices.Compact(out)
}

// wayTo is the route that would carry a without the tunnel's split default
// routes and without any direct route: the longest prefix, then the lowest
// route plus interface metric, as Windows picks it.
func wayTo(a netip.Addr, have []HostRoute) (HostRoute, bool) {
	var best HostRoute
	found := false
	for _, r := range have {
		if r.Down || r.directOfAny() || (r.Tunnel && r.Prefix.Bits() <= 1) || !r.Prefix.Contains(a) {
			continue
		}
		if !found || cmp.Or(
			cmp.Compare(best.Prefix.Bits(), r.Prefix.Bits()),
			cmp.Compare(uint64(r.Metric)+uint64(r.IfMetric), uint64(best.Metric)+uint64(best.IfMetric)),
			compareHostRoutes(r, best),
		) < 0 {
			best, found = r, true
		}
	}
	return best, found
}

// compareHostRoutes orders routes by prefix address, interface and next
// hop.
func compareHostRoutes(a, b HostRoute) int {
	return cmp.Or(a.Prefix.Addr().Compare(b.Prefix.Addr()), cmp.Compare(a.Iface, b.Iface), a.NextHop.Compare(b.NextHop))
}
