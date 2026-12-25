package wg

import (
	"errors"
	"fmt"
	"log/slog"
	"math"
	"net/netip"
	"slices"
	"sync"

	"github.com/hafio/vpn-mesh-utility/internal/agent/exitmode"
	"github.com/hafio/vpn-mesh-utility/internal/agent/routes"
	"github.com/hafio/vpn-mesh-utility/internal/proto"
)

// splitExit is exit mode on a host without policy routing (Windows): the
// split default routes on the adapter, and two things that keep the
// tunnel's own packets from looping into the tunnel: direct routes through
// the host's own gateway (amendment A62), and the tunnel's sockets bound to
// the physical interface (amendment A11). The binding alone did not hold on
// a real laptop, so it is only the second line of defence. On, the split
// default routes come last, and off, they go first, so there is never a
// moment when the tunnel's packets can loop. That order is what this file
// is about, so it is kept apart from the Windows calls, which sit behind
// exitHost and exitSocket (userspace_windows.go): every platform's tests
// drive it with a fake host.
type splitExit struct {
	log  *slog.Logger
	host exitHost

	mu sync.Mutex
	// name, tunnel (its LUID) and sock are the agent's adapter: name is ""
	// while there is none, and sock is nil when it cannot be bound.
	name   string
	tunnel uint64
	sock   exitSocket
	// stop ends the watch on the host's default routes, which is there
	// while exit mode is on; if4 and if6 are the interfaces the tunnel's
	// own packets are bound to (0: none; if4 is 0 while stop is set only
	// when the IPv4 packets are being dropped, the host having no default
	// route).
	stop     func()
	if4, if6 uint32
	// held4 and held6 say which sockets are not back to routing yet: bound,
	// or dropping. A socket that could not be released stays so, for the
	// next try.
	held4, held6 bool
	// direct are the addresses exit mode keeps direct routes to (amendment
	// A62), and slot the mesh slot whose metric marks them.
	direct []netip.Addr
	slot   proto.Slot
}

// exitHost is the host's route table as exit mode uses it.
type exitHost interface {
	// Routes are the host's routes of one family.
	Routes(f exitmode.Family) ([]tableRoute, error)
	// AddRoute adds r until the next reboot; the error wraps errRouteExists
	// when it is there already.
	AddRoute(r exitmode.HostRoute) error
	// DelRoute removes r; the error wraps errRouteGone when there is none.
	DelRoute(r exitmode.HostRoute) error
	// Watch has moved called whenever a default route of the host changes,
	// until stop is called. moved takes the lock stop's caller holds, so it
	// runs on a goroutine of its own, which stop does not wait for.
	Watch(moved func()) (stop func(), err error)
}

// exitSocket is the tunnel's sockets (conn.BindSocketToInterface): each is
// bound to an interface by its index (0 goes back to routing), or drops
// what is sent on it (blackhole).
type exitSocket interface {
	BindSocketToInterface4(interfaceIndex uint32, blackhole bool) error
	BindSocketToInterface6(interfaceIndex uint32, blackhole bool) error
}

// tableRoute is one route of the host's table. Tunnel says its interface is
// a meshctl adapter, whose slot is Slot; Index is the interface's index. An
// interface that cannot be read counts as down.
type tableRoute struct {
	exitmode.HostRoute
	Index uint32
	Slot  proto.Slot
}

var (
	errRouteExists = errors.New("the route is there already")
	errRouteGone   = errors.New("there is no such route")
)

// open takes the adapter the agent created, tunnel being its LUID and sock
// its device's sockets (nil: they cannot be bound).
func (x *splitExit) open(name string, tunnel uint64, sock exitSocket) {
	x.mu.Lock()
	defer x.mu.Unlock()
	x.name, x.tunnel, x.sock = name, tunnel, sock
}

// close ends exit mode with the adapter: closeAdapter closes it, which
// takes its routes along, and only then do the direct routes go, which are
// on other interfaces.
func (x *splitExit) close(closeAdapter func()) {
	x.mu.Lock()
	defer x.mu.Unlock()
	if x.stop != nil {
		x.stop()
		x.stop = nil
	}
	closeAdapter()
	if x.direct != nil {
		if _, err := x.syncDirect(0, x.slot, nil); err != nil {
			x.log.Warn("exit mode: direct routes are left behind; they go with the next start or a reboot", "err", err)
		}
	}
	x.name, x.tunnel, x.sock, x.if4, x.if6 = "", 0, nil, 0, 0
	x.held4, x.held6 = false, false
	x.direct, x.slot = nil, 0
}

// set turns exit mode on or off (ExitRouter). While another mesh's adapter
// holds the split default routes (amendment A49), exit mode stays off and
// the error wraps exitmode.ErrExitTaken; of two that hold them at once, the
// lower slot keeps them.
//
// Exit mode is off once the split default routes are gone. A socket or a
// direct route that cannot be cleaned up then is logged, not returned, and
// the next apply tries again: nothing loops, and as an error it would have
// the agent put the config before this one back, exit and all (amendment
// A66), so that a dead exit could not be turned off.
func (x *splitExit) set(name string, on bool, direct []netip.Addr) (int, error) {
	x.mu.Lock()
	defer x.mu.Unlock()
	own, isSlot := proto.InterfaceSlot(name)
	if x.name == "" || x.name != name {
		switch {
		case on:
			return 0, fmt.Errorf("%s is not a WireGuard interface of this agent", name)
		case !isSlot:
			return 0, nil
		}
		return x.syncDirect(0, own, nil) // what a killed agent left behind
	}
	have, others, err := x.splitRoutes()
	if err != nil {
		return 0, err
	}
	var taken error
	if on {
		if holder, ok := exitmode.Holder(own, len(have) > 0, others); ok {
			on, taken = false, exitmode.Taken(holder)
		}
	}
	n := 0
	if on {
		// Kept before the sync, so that closing removes a partial one.
		x.direct, x.slot = append([]netip.Addr{}, direct...), own
		if n, err = x.syncDirect(x.tunnel, own, x.direct); err != nil {
			return n, err
		}
		c, err := x.hold()
		n += c
		if err != nil {
			return n, err
		}
	}
	for _, p := range routes.ExitPrefixes {
		r := exitmode.HostRoute{Prefix: p, Iface: x.tunnel, NextHop: unspecified(p)}
		switch {
		case on && !have[p]:
			if err := x.host.AddRoute(r); err != nil {
				return n, fmt.Errorf("exit mode: add route %s via %s: %w", p, name, err)
			}
			n++
		case !on && have[p]:
			if err := x.host.DelRoute(r); err != nil {
				return n, fmt.Errorf("exit mode: remove route %s via %s: %w", p, name, err)
			}
			n++
		}
	}
	if on {
		return n, nil
	}
	c, err := x.release()
	n += c
	if err == nil {
		c, err = x.syncDirect(x.tunnel, own, nil)
		n += c
	}
	if err != nil {
		x.log.Error("exit mode: off, but not all of it could be cleaned up; the drift check tries again", "err", err)
		return n, taken
	}
	x.direct = nil
	return n, taken
}

// syncDirect makes slot s's direct routes what exitmode.Direct asks for to
// reach want past the tunnel, adding before it removes, and says how many
// changes it made. tunnel is this agent's adapter (0: none). The caller
// holds mu.
func (x *splitExit) syncDirect(tunnel uint64, s proto.Slot, want []netip.Addr) (int, error) {
	var have []exitmode.HostRoute
	for _, f := range []exitmode.Family{exitmode.IPv4, exitmode.IPv6} {
		rows, err := x.host.Routes(f)
		if err != nil {
			return 0, fmt.Errorf("exit mode: list %s routes: %w", f, err)
		}
		for _, r := range rows {
			r.Tunnel = r.Tunnel || r.Iface == tunnel
			have = append(have, r.HostRoute)
		}
	}
	add, del := exitmode.Direct(s, want, have)
	n := 0
	for _, r := range add {
		switch err := x.host.AddRoute(r); {
		case errors.Is(err, errRouteExists):
		case err != nil:
			return n, fmt.Errorf("exit mode: add the direct route %s via %s: %w", r.Prefix, r.NextHop, err)
		default:
			n++
		}
	}
	for _, r := range del {
		switch err := x.host.DelRoute(r); {
		case errors.Is(err, errRouteGone):
		case err != nil:
			return n, fmt.Errorf("exit mode: remove the direct route %s via %s: %w", r.Prefix, r.NextHop, err)
		default:
			n++
		}
	}
	return n, nil
}

// splitRoutes are the split default routes on the adapter now, and the
// slots of the other meshctl adapters that hold some (another program's
// adapter is not counted). The caller holds mu.
func (x *splitExit) splitRoutes() (map[netip.Prefix]bool, []proto.Slot, error) {
	have := map[netip.Prefix]bool{}
	var others []proto.Slot
	for _, f := range []exitmode.Family{exitmode.IPv4, exitmode.IPv6} {
		rows, err := x.host.Routes(f)
		if err != nil {
			return nil, nil, fmt.Errorf("exit mode: list %s routes: %w", f, err)
		}
		for _, r := range rows {
			switch {
			case !slices.Contains(routes.ExitPrefixes, r.Prefix):
			case r.Iface == x.tunnel:
				have[r.Prefix] = true
			case r.Tunnel:
				others = append(others, r.Slot)
			}
		}
	}
	return have, others, nil
}

func unspecified(p netip.Prefix) netip.Addr {
	if p.Addr().Is4() {
		return netip.IPv4Unspecified()
	}
	return netip.IPv6Unspecified()
}

// hold binds the tunnel's sockets to the interfaces of the host's default
// routes, and has them follow (moved) whenever those routes move (another
// Wi-Fi network). When they are held already it looks again all the same:
// the last notice may come before a new network's interface counts as
// connected, so the drift check puts back what the notices missed. An error
// means the sockets are not held; held ones that cannot follow are logged
// (follow). The caller holds mu.
func (x *splitExit) hold() (int, error) {
	switch {
	case x.sock == nil:
		return 0, errors.New("exit mode: this WireGuard socket cannot be bound to an interface")
	case x.stop != nil:
		return x.follow(), nil
	}
	if err := x.bind(); err != nil {
		return 0, err
	}
	stop, err := x.host.Watch(x.moved)
	if err != nil {
		_ = x.unbind() // back to routing; exit mode is not on
		return 0, fmt.Errorf("exit mode: watch the default route: %w", err)
	}
	x.stop = stop
	return 1, nil
}

// release ends the watch and lets the tunnel's sockets go back to routing,
// also those an earlier release could not. The caller holds mu.
func (x *splitExit) release() (int, error) {
	if !x.held4 && !x.held6 {
		return 0, nil
	}
	if x.stop != nil {
		x.stop()
		x.stop = nil
	}
	if err := x.unbind(); err != nil {
		return 0, fmt.Errorf("exit mode: release the tunnel's socket: %w", err)
	}
	return 1, nil
}

// unbind has the sockets that are held go back to routing. The caller holds
// mu.
func (x *splitExit) unbind() error {
	x.if4, x.if6 = 0, 0
	var err4, err6 error
	if x.held4 {
		err4 = x.sock.BindSocketToInterface4(0, false)
		x.held4 = err4 != nil
	}
	if x.held6 {
		err6 = x.sock.BindSocketToInterface6(0, false)
		x.held6 = err6 != nil
	}
	return errors.Join(err4, err6)
}

// bind binds the tunnel's sockets to the interfaces of the host's default
// routes: the IPv4 one, which exit mode needs, and the IPv6 one (M8), whose
// tunnel packets are dropped while the host has no IPv6 default route
// rather than sent into the tunnel itself. A host whose IPv6 socket cannot
// be bound (IPv6 off) keeps exit mode on IPv4. The caller holds mu.
func (x *splitExit) bind() error {
	idx4, err := defaultInterface(x.host, x.tunnel, exitmode.IPv4)
	if err != nil {
		return err
	}
	if err := x.sock.BindSocketToInterface4(idx4, false); err != nil {
		return fmt.Errorf("exit mode: bind the tunnel's socket to interface %d: %w", idx4, err)
	}
	x.held4 = true
	idx6, _ := defaultInterface(x.host, x.tunnel, exitmode.IPv6) // none: 0, dropped
	if err := x.sock.BindSocketToInterface6(idx6, idx6 == 0); err != nil {
		x.log.Warn("exit mode: the tunnel's IPv6 socket stays unbound; IPv6 endpoints may not work in exit mode", "interface", idx6, "err", err)
		idx6 = 0
	} else {
		x.held6 = true
	}
	x.if4, x.if6 = idx4, idx6
	return nil
}

// moved is the watch's: it follows the default routes to their new
// interfaces and gateways.
func (x *splitExit) moved() {
	x.mu.Lock()
	defer x.mu.Unlock()
	if x.stop == nil {
		return // a notice that was under way when the watch ended
	}
	// First, and whether or not the interface changed: another Wi-Fi network
	// usually keeps the interface but has a new gateway.
	switch n, err := x.syncDirect(x.tunnel, x.slot, x.direct); {
	case err != nil:
		x.log.Error("exit mode: could not move the direct routes to the new network", "err", err)
	case n > 0:
		x.log.Info("exit mode: the direct routes follow the network", "changes", n)
	}
	x.follow()
}

// follow has sockets that are held already keep up with the host's default
// routes (rebind), and says how many changes it made. What fails is logged,
// not returned: the sockets stay on the interface they were bound to, or
// keep dropping their packets, so nothing loops, and the next apply tries
// again. As an error it would end the apply before its later steps, and
// refuse a new config for what no config can change. The caller holds mu.
func (x *splitExit) follow() int {
	n, err := x.rebind()
	if err != nil {
		x.log.Error("exit mode: the tunnel's socket could not follow the host's default route; the drift check tries again", "err", err)
	}
	return n
}

// rebind binds the tunnel's sockets again when the host's default routes
// are on other interfaces than the ones they are bound to, or when the IPv4
// one is dropping its packets and there is a default route again. It says
// how many changes it made. The caller holds mu.
func (x *splitExit) rebind() (int, error) {
	idx4, err := defaultInterface(x.host, x.tunnel, exitmode.IPv4)
	if err != nil {
		if x.if4 == 0 {
			return 0, nil // already dropping, and said so
		}
		x.log.Warn("exit mode: the host has no default route now; the tunnel waits for one", "err", err)
		// Drop the IPv4 packets meanwhile, so they cannot loop into the
		// tunnel; bind lifts this once there is a route again.
		if err := x.sock.BindSocketToInterface4(0, true); err != nil {
			return 0, fmt.Errorf("exit mode: stop the tunnel's IPv4 packets: %w", err)
		}
		x.if4 = 0
		return 1, nil
	}
	was4, was6 := x.if4, x.if6
	if idx6, _ := defaultInterface(x.host, x.tunnel, exitmode.IPv6); idx4 == was4 && idx6 == was6 {
		return 0, nil
	}
	if err := x.bind(); err != nil {
		return 0, err
	}
	if x.if4 == was4 && x.if6 == was6 {
		return 0, nil // the IPv6 socket still cannot be bound, and bind said so
	}
	x.log.Info("exit mode: the host's default route moved; the tunnel follows it", "interface", x.if4, "interface6", x.if6)
	return 1, nil
}

// defaultInterface is the interface of the host's default route of family
// f, leaving out the tunnel's own adapter: the lowest route plus interface
// metric, as Windows picks it.
func defaultInterface(h exitHost, tunnel uint64, f exitmode.Family) (uint32, error) {
	rows, err := h.Routes(f)
	if err != nil {
		return 0, fmt.Errorf("exit mode: list %s routes: %w", f, err)
	}
	best, bestMetric := uint32(0), uint32(math.MaxUint32)
	for _, r := range rows {
		if r.Iface == tunnel || r.Prefix.Bits() != 0 || r.Down {
			continue
		}
		if m := r.Metric + r.IfMetric; m < bestMetric {
			best, bestMetric = r.Index, m
		}
	}
	if best == 0 {
		return 0, fmt.Errorf("exit mode: this host has no %s default route to carry the tunnel", f)
	}
	return best, nil
}
