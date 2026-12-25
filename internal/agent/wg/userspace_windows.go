//go:build windows

package wg

import (
	"errors"
	"fmt"
	"log/slog"
	"math"
	"net/netip"
	"slices"

	"golang.org/x/sys/windows"
	"golang.zx2c4.com/wireguard/conn"
	"golang.zx2c4.com/wireguard/device"
	"golang.zx2c4.com/wireguard/tun"
	"golang.zx2c4.com/wireguard/windows/tunnel/winipcfg"

	"github.com/hafio/vpn-mesh-utility/internal/agent/exitmode"
	"github.com/hafio/vpn-mesh-utility/internal/agent/routes"
	"github.com/hafio/vpn-mesh-utility/internal/agent/wintun"
	"github.com/hafio/vpn-mesh-utility/internal/proto"
)

// adapterGUID is the wintun adapter's GUID for the interface name. It is
// fixed for each mesh slot (adapter.go), so Windows sees the same network
// after every restart of the agent instead of a new one each time
// (amendment A34).
func adapterGUID(name string) (windows.GUID, error) {
	d3, err := adapterPart(name)
	return windows.GUID{Data1: adapterData1, Data2: adapterData2, Data3: d3, Data4: adapterData4}, err
}

// userspace is the Host on Windows: wireguard-go (wgdev) on a wintun
// adapter whose MTU and addresses go through the IP helper API (winipcfg).
// As with a Linux tun, the adapter lives as long as the agent.
type userspace struct {
	wgdev
	tun  *tun.NativeTun
	luid winipcfg.LUID
	bind conn.Bind
	// watch follows the host's default routes while exit mode is on;
	// exitIf4 and exitIf6 are the interfaces the tunnel's own packets are
	// bound to (0: none; exitIf4 is 0 while watch is set only when the
	// IPv4 packets are being dropped, the host having no default route).
	watch            *winipcfg.RouteChangeCallback
	exitIf4, exitIf6 uint32
	// direct are the addresses exit mode keeps direct routes to (amendment
	// A62), and slot the mesh slot whose metric marks them.
	direct []netip.Addr
	slot   proto.Slot
}

// NewUserspace opens the Windows backend: wintun.dll goes beside
// meshctl.exe first, checked against its pin, so the first apply can load
// it.
func NewUserspace(log *slog.Logger) (Host, error) {
	path, wrote, err := wintun.Ensure()
	if err != nil {
		return nil, err
	}
	if wrote {
		log.Info("wintun.dll written beside meshctl", "path", path, "version", wintun.Version)
	}
	return &userspace{wgdev: wgdev{log: log}}, nil
}

// Link reports the adapter this agent opened. Another program's adapter is
// never this agent's: it is not looked for, and the adapter this agent
// creates takes the name.
func (u *userspace) Link(name string) (Link, error) {
	u.mu.Lock()
	defer u.mu.Unlock()
	if u.dev == nil || u.name != name {
		return Link{}, nil
	}
	ipif, err := u.luid.IPInterface(windows.AF_INET)
	if err != nil {
		return Link{}, fmt.Errorf("read adapter %s: %w", name, err)
	}
	rows, err := winipcfg.GetUnicastIPAddressTable(windows.AF_UNSPEC)
	if err != nil {
		return Link{}, fmt.Errorf("read the addresses of adapter %s: %w", name, err)
	}
	// A wintun adapter is up while its session is open, that is, always.
	l := Link{Exists: true, Ours: true, Up: true, MTU: int(ipif.NLMTU)}
	for i := range rows {
		// Windows gives the adapter an IPv6 link-local address of its own.
		if a := rows[i].Address.Addr(); rows[i].InterfaceLUID == u.luid && !a.IsLinkLocalUnicast() {
			l.Addrs = append(l.Addrs, netip.PrefixFrom(a, int(rows[i].OnLinkPrefixLength)))
		}
	}
	return l, nil
}

func (u *userspace) CreateLink(name string) error {
	u.mu.Lock()
	defer u.mu.Unlock()
	u.closeLocked()
	guid, err := adapterGUID(name)
	if err != nil {
		return err
	}
	tdev, err := tun.CreateTUNWithRequestedGUID(name, &guid, device.DefaultMTU)
	if err != nil {
		return fmt.Errorf("create the WireGuard adapter %s: %w (it takes the service, or an elevated prompt)", name, err)
	}
	nt, ok := tdev.(*tun.NativeTun)
	if !ok {
		_ = tdev.Close() // not the wintun device this host drives
		return fmt.Errorf("create the WireGuard adapter %s: not a wintun device", name)
	}
	u.name, u.tun, u.luid, u.bind = name, nt, winipcfg.LUID(nt.LUID()), conn.NewDefaultBind()
	u.dev = device.NewDevice(tdev, u.bind, u.logger(name))
	// wintun never reports the adapter up, so nothing brings the device up
	// for us (wireguard-go's own Windows main calls Up itself); a device
	// left down sends nothing, not even a handshake.
	if err := u.dev.Up(); err != nil {
		u.closeLocked()
		return fmt.Errorf("bring up the WireGuard device on adapter %s: %w", name, err)
	}
	return nil
}

// adapter is the LUID of this agent's adapter called name.
func (u *userspace) adapter(name string) (winipcfg.LUID, *tun.NativeTun, error) {
	u.mu.Lock()
	defer u.mu.Unlock()
	if u.dev == nil || u.name != name {
		return 0, nil, fmt.Errorf("%s is not a WireGuard interface of this agent", name)
	}
	return u.luid, u.tun, nil
}

// SetMTU sets the adapter's MTU, IPv4 and IPv6 (where the host has IPv6),
// and the size wireguard-go packs to.
func (u *userspace) SetMTU(name string, mtu int) error {
	luid, nt, err := u.adapter(name)
	if err != nil {
		return err
	}
	ipif, err := luid.IPInterface(windows.AF_INET)
	if err == nil {
		ipif.NLMTU = uint32(mtu)
		err = ipif.Set()
	}
	if err != nil {
		return fmt.Errorf("set the MTU of adapter %s to %d: %w", name, mtu, err)
	}
	if ipif6, err := luid.IPInterface(windows.AF_INET6); err == nil {
		ipif6.NLMTU = uint32(mtu)
		if err := ipif6.Set(); err != nil {
			return fmt.Errorf("set the IPv6 MTU of adapter %s to %d: %w", name, mtu, err)
		}
	}
	nt.ForceMTU(mtu)
	return nil
}

// SetUp has nothing to do: Link reports the adapter up while it exists.
func (u *userspace) SetUp(string) error { return nil }

func (u *userspace) AddAddr(name string, p netip.Prefix) error {
	luid, _, err := u.adapter(name)
	if err == nil {
		err = luid.AddIPAddress(p)
	}
	if err != nil {
		return fmt.Errorf("add %s to adapter %s: %w", p, name, err)
	}
	return nil
}

func (u *userspace) DelAddr(name string, p netip.Prefix) error {
	luid, _, err := u.adapter(name)
	if err == nil {
		err = luid.DeleteIPAddress(p)
	}
	if err != nil {
		return fmt.Errorf("remove %s from adapter %s: %w", p, name, err)
	}
	return nil
}

// DeleteLink closes the adapter this process opened; an adapter exists
// only while its process holds it.
func (u *userspace) DeleteLink(name string) error {
	u.mu.Lock()
	defer u.mu.Unlock()
	if u.dev != nil && u.name == name {
		u.closeLocked()
	}
	return nil
}

func (u *userspace) Close() error {
	u.mu.Lock()
	defer u.mu.Unlock()
	u.closeLocked()
	return nil
}

// closeLocked closes the device, which closes the adapter and its routes,
// and removes exit mode's direct routes, which are on other interfaces.
// The caller holds mu.
func (u *userspace) closeLocked() {
	if u.watch != nil {
		_ = u.watch.Unregister() // the adapter it guarded is going
		u.watch = nil
	}
	if u.dev != nil {
		u.dev.Close()
		u.dev = nil
	}
	if u.direct != nil {
		if _, err := syncDirect(0, u.slot, nil); err != nil {
			u.log.Warn("exit mode: direct routes are left behind; they go with the next start or a reboot", "err", err)
		}
	}
	u.name, u.tun, u.luid, u.bind, u.exitIf4, u.exitIf6 = "", nil, 0, nil, 0, 0
	u.direct, u.slot = nil, 0
}

// SetExit turns exit mode on or off (wg.ExitRouter): the split default
// routes on the adapter, and two things that keep the tunnel's own packets
// from looping into the tunnel: direct routes to the addresses of direct
// through the host's own gateway (amendment A62), and the tunnel's sockets
// bound to the physical interface (amendment A11). The binding alone did
// not hold on a real laptop, so it is only the second line of defence. On,
// the split default routes come last, and off, they go first, so there is
// never a moment when the tunnel's packets can loop.
// While another mesh's adapter holds the split default routes (amendment
// A49), exit mode stays off and the error wraps exitmode.ErrExitTaken; of
// two that hold them at once, the lower slot keeps them.
func (u *userspace) SetExit(name string, on bool, direct []netip.Addr) (int, error) {
	u.mu.Lock()
	defer u.mu.Unlock()
	own, isSlot := proto.InterfaceSlot(name)
	if u.dev == nil || u.name != name {
		switch {
		case on:
			return 0, fmt.Errorf("%s is not a WireGuard interface of this agent", name)
		case !isSlot:
			return 0, nil
		}
		return syncDirect(0, own, nil) // what a killed agent left behind
	}
	have, others, err := exitRoutes(u.luid)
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
		u.direct, u.slot = append([]netip.Addr{}, direct...), own
		if n, err = syncDirect(u.luid, own, u.direct); err != nil {
			return n, err
		}
		c, err := u.bindExit(true)
		n += c
		if err != nil {
			return n, err
		}
	}
	for _, p := range routes.ExitPrefixes {
		switch {
		case on && !have[p]:
			if err := u.luid.AddRoute(p, unspecified(p), 0); err != nil {
				return n, fmt.Errorf("exit mode: add route %s via %s: %w", p, name, err)
			}
			n++
		case !on && have[p]:
			if err := u.luid.DeleteRoute(p, unspecified(p)); err != nil {
				return n, fmt.Errorf("exit mode: remove route %s via %s: %w", p, name, err)
			}
			n++
		}
	}
	if on {
		return n, nil
	}
	c, err := u.bindExit(false)
	n += c
	if err != nil {
		return n, err
	}
	c, err = syncDirect(u.luid, own, nil)
	n += c
	if err != nil {
		return n, err
	}
	u.direct = nil
	return n, taken
}

// syncDirect makes slot s's direct routes what exitmode.Direct asks for to
// reach want past the tunnel, adding before it removes, and says how many
// changes it made. tunnel is this agent's adapter (0: none). The routes are
// in the active store only, so they end with a reboot.
func syncDirect(tunnel winipcfg.LUID, s proto.Slot, want []netip.Addr) (int, error) {
	have, err := hostRoutes(tunnel)
	if err != nil {
		return 0, err
	}
	add, del := exitmode.Direct(s, want, have)
	n := 0
	for _, r := range add {
		switch err := winipcfg.LUID(r.Iface).AddRoute(r.Prefix, r.NextHop, r.Metric); {
		case errors.Is(err, windows.ERROR_OBJECT_ALREADY_EXISTS):
		case err != nil:
			return n, fmt.Errorf("exit mode: add the direct route %s via %s: %w", r.Prefix, r.NextHop, err)
		default:
			n++
		}
	}
	for _, r := range del {
		switch err := winipcfg.LUID(r.Iface).DeleteRoute(r.Prefix, r.NextHop); {
		case errors.Is(err, windows.ERROR_NOT_FOUND):
		case err != nil:
			return n, fmt.Errorf("exit mode: remove the direct route %s via %s: %w", r.Prefix, r.NextHop, err)
		default:
			n++
		}
	}
	return n, nil
}

// hostRoutes are the host's routes of both families, as exitmode.Direct
// reads them. An interface that cannot be read counts as down.
func hostRoutes(tunnel winipcfg.LUID) ([]exitmode.HostRoute, error) {
	var out []exitmode.HostRoute
	for _, family := range []winipcfg.AddressFamily{windows.AF_INET, windows.AF_INET6} {
		rows, err := winipcfg.GetIPForwardTable2(family)
		if err != nil {
			return nil, fmt.Errorf("exit mode: list routes: %w", err)
		}
		ifaces := map[winipcfg.LUID]exitmode.HostRoute{} // the interface's part of a route
		for i := range rows {
			r := &rows[i]
			h, ok := ifaces[r.InterfaceLUID]
			if !ok {
				h = exitmode.HostRoute{Iface: uint64(r.InterfaceLUID), Tunnel: r.InterfaceLUID == tunnel, Down: true}
				if ipif, err := r.InterfaceLUID.IPInterface(family); err == nil {
					h.IfMetric, h.Down = ipif.Metric, !ipif.Connected
				}
				if g, err := r.InterfaceLUID.GUID(); err == nil {
					if _, ours := adapterSlot(g.Data1, g.Data2, g.Data3, g.Data4); ours {
						h.Tunnel = true
					}
				}
				ifaces[r.InterfaceLUID] = h
			}
			h.Prefix, h.NextHop, h.Metric = r.DestinationPrefix.Prefix(), r.NextHop.Addr(), r.Metric
			out = append(out, h)
		}
	}
	return out, nil
}

func unspecified(p netip.Prefix) netip.Addr {
	if p.Addr().Is4() {
		return netip.IPv4Unspecified()
	}
	return netip.IPv6Unspecified()
}

// exitRoutes are the split default routes on the adapter now, and the
// slots of the other meshctl adapters that hold some (by their GUIDs;
// another program's adapter is not counted).
func exitRoutes(luid winipcfg.LUID) (map[netip.Prefix]bool, []proto.Slot, error) {
	have := map[netip.Prefix]bool{}
	var others []proto.Slot
	for _, family := range []winipcfg.AddressFamily{windows.AF_INET, windows.AF_INET6} {
		rows, err := winipcfg.GetIPForwardTable2(family)
		if err != nil {
			return nil, nil, fmt.Errorf("exit mode: list routes: %w", err)
		}
		for i := range rows {
			r := &rows[i]
			if p := r.DestinationPrefix.Prefix(); !slices.Contains(routes.ExitPrefixes, p) {
				continue
			}
			if r.InterfaceLUID == luid {
				have[r.DestinationPrefix.Prefix()] = true
				continue
			}
			if g, err := r.InterfaceLUID.GUID(); err == nil {
				if s, ok := adapterSlot(g.Data1, g.Data2, g.Data3, g.Data4); ok {
					others = append(others, s)
				}
			}
		}
	}
	return have, others, nil
}

// bindExit binds the tunnel's sockets to the interfaces of the host's
// default routes, and binds them again (and syncs the direct routes)
// whenever those routes move (another Wi-Fi network); off, it lets the
// sockets go back to routing. The caller holds mu.
func (u *userspace) bindExit(on bool) (int, error) {
	b, ok := u.bind.(conn.BindSocketToInterface)
	switch {
	case !ok && on:
		return 0, errors.New("exit mode: this WireGuard socket cannot be bound to an interface")
	case !ok, on == (u.watch != nil):
		return 0, nil // nothing to change: the callback keeps an "on" bound
	case !on:
		_ = u.watch.Unregister() // it only rebinds a socket that is being released
		u.watch, u.exitIf4, u.exitIf6 = nil, 0, 0
		if err := errors.Join(b.BindSocketToInterface4(0, false), b.BindSocketToInterface6(0, false)); err != nil {
			return 1, fmt.Errorf("exit mode: release the tunnel's socket: %w", err)
		}
		return 1, nil
	}
	if err := u.bindLocked(b); err != nil {
		return 0, err
	}
	w, err := winipcfg.RegisterRouteChangeCallback(func(_ winipcfg.MibNotificationType, r *winipcfg.MibIPforwardRow2) {
		if r != nil && r.DestinationPrefix.PrefixLength == 0 {
			go u.rebind()
		}
	})
	if err != nil {
		// Back to routing; exit mode is not on.
		_ = errors.Join(b.BindSocketToInterface4(0, false), b.BindSocketToInterface6(0, false))
		return 0, fmt.Errorf("exit mode: watch the default route: %w", err)
	}
	u.watch = w
	return 1, nil
}

// bindLocked binds the tunnel's sockets to the interfaces of the host's
// default routes: the IPv4 one, which exit mode needs, and the IPv6 one
// (M8), whose tunnel packets are dropped while the host has no IPv6
// default route rather than sent into the tunnel itself. A host whose
// IPv6 socket cannot be bound (IPv6 off) keeps exit mode on IPv4. The
// caller holds mu.
func (u *userspace) bindLocked(b conn.BindSocketToInterface) error {
	idx4, err := defaultInterface(u.luid, windows.AF_INET)
	if err != nil {
		return err
	}
	if err := b.BindSocketToInterface4(idx4, false); err != nil {
		return fmt.Errorf("exit mode: bind the tunnel's socket to interface %d: %w", idx4, err)
	}
	idx6, _ := defaultInterface(u.luid, windows.AF_INET6) // none: 0, dropped
	if err := b.BindSocketToInterface6(idx6, idx6 == 0); err != nil {
		u.log.Warn("exit mode: the tunnel's IPv6 socket stays unbound; IPv6 endpoints may not work in exit mode", "interface", idx6, "err", err)
		idx6 = 0
	}
	u.exitIf4, u.exitIf6 = idx4, idx6
	return nil
}

// DefaultIfIndex is the interface of the host's default route, leaving out
// the tunnel's adapter (DefaultRouter).
func (u *userspace) DefaultIfIndex(v6 bool) (uint32, error) {
	u.mu.Lock()
	luid := u.luid
	u.mu.Unlock()
	family := winipcfg.AddressFamily(windows.AF_INET)
	if v6 {
		family = windows.AF_INET6
	}
	return defaultInterface(luid, family)
}

// rebind follows the default routes to their new interfaces and gateways.
func (u *userspace) rebind() {
	u.mu.Lock()
	defer u.mu.Unlock()
	b, ok := u.bind.(conn.BindSocketToInterface)
	if u.watch == nil || !ok {
		return
	}
	// First, and whether or not the interface changed: another Wi-Fi network
	// usually keeps the interface but has a new gateway.
	switch n, err := syncDirect(u.luid, u.slot, u.direct); {
	case err != nil:
		u.log.Error("exit mode: could not move the direct routes to the new network", "err", err)
	case n > 0:
		u.log.Info("exit mode: the direct routes follow the network", "changes", n)
	}
	idx4, err := defaultInterface(u.luid, windows.AF_INET)
	if err != nil {
		if u.exitIf4 == 0 {
			return // already dropping, and said so
		}
		u.log.Warn("exit mode: the host has no default route now; the tunnel waits for one", "err", err)
		// Drop the IPv4 packets meanwhile, so they cannot loop into the
		// tunnel; bindLocked lifts this once there is a route again.
		if err := b.BindSocketToInterface4(0, true); err != nil {
			u.log.Error("exit mode: could not stop the tunnel's IPv4 packets", "err", err)
			return
		}
		u.exitIf4 = 0
		return
	}
	if idx6, _ := defaultInterface(u.luid, windows.AF_INET6); idx4 == u.exitIf4 && idx6 == u.exitIf6 {
		return
	}
	if err := u.bindLocked(b); err != nil {
		u.log.Error("exit mode: could not follow the default route to its new interface", "err", err)
		return
	}
	u.log.Info("exit mode: the host's default route moved; the tunnel follows it", "interface", u.exitIf4, "interface6", u.exitIf6)
}

// defaultInterface is the interface of the host's default route of family,
// leaving out the tunnel's own adapter: the lowest route plus interface
// metric, as Windows picks it.
func defaultInterface(tunnel winipcfg.LUID, family winipcfg.AddressFamily) (uint32, error) {
	name := "IPv4"
	if family == windows.AF_INET6 {
		name = "IPv6"
	}
	rows, err := winipcfg.GetIPForwardTable2(family)
	if err != nil {
		return 0, fmt.Errorf("exit mode: list %s routes: %w", name, err)
	}
	best, bestMetric := uint32(0), uint32(math.MaxUint32)
	for i := range rows {
		r := &rows[i]
		if r.InterfaceLUID == tunnel || r.DestinationPrefix.PrefixLength != 0 {
			continue
		}
		ipif, err := r.InterfaceLUID.IPInterface(family)
		if err != nil || !ipif.Connected {
			continue
		}
		if m := r.Metric + ipif.Metric; m < bestMetric {
			best, bestMetric = r.InterfaceIndex, m
		}
	}
	if best == 0 {
		return 0, fmt.Errorf("exit mode: this host has no %s default route to carry the tunnel", name)
	}
	return best, nil
}
