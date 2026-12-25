//go:build windows

package wg

import (
	"errors"
	"fmt"
	"log/slog"
	"net/netip"

	"golang.org/x/sys/windows"
	"golang.zx2c4.com/wireguard/conn"
	"golang.zx2c4.com/wireguard/device"
	"golang.zx2c4.com/wireguard/tun"
	"golang.zx2c4.com/wireguard/windows/tunnel/winipcfg"

	"github.com/hafio/vpn-mesh-utility/internal/agent/exitmode"
	"github.com/hafio/vpn-mesh-utility/internal/agent/wintun"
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
	// exit is exit mode on that adapter, with a lock of its own (taken
	// after mu where both are).
	exit splitExit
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
	return &userspace{wgdev: wgdev{log: log}, exit: splitExit{log: log, host: ipHelper{}}}, nil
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
	bind := conn.NewDefaultBind()
	u.name, u.tun, u.luid = name, nt, winipcfg.LUID(nt.LUID())
	u.dev = device.NewDevice(tdev, bind, u.logger(name))
	sock, _ := bind.(exitSocket) // nil when it cannot be bound; exit mode refuses it
	u.exit.open(name, uint64(u.luid), sock)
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
// and ends exit mode around it. The caller holds mu.
func (u *userspace) closeLocked() {
	u.exit.close(func() {
		if u.dev != nil {
			u.dev.Close()
			u.dev = nil
		}
	})
	u.name, u.tun, u.luid = "", nil, 0
}

// SetExit turns exit mode on or off (ExitRouter), as splitExit does it.
func (u *userspace) SetExit(name string, on bool, direct []netip.Addr) (int, error) {
	return u.exit.set(name, on, direct)
}

// DefaultIfIndex is the interface of the host's default route, leaving out
// the tunnel's adapter (DefaultRouter).
func (u *userspace) DefaultIfIndex(v6 bool) (uint32, error) {
	u.mu.Lock()
	luid := u.luid
	u.mu.Unlock()
	f := exitmode.IPv4
	if v6 {
		f = exitmode.IPv6
	}
	return defaultInterface(ipHelper{}, uint64(luid), f)
}

// ipHelper is splitExit's exitHost: the route table of the IP helper API.
// It holds no logic of its own, since nothing below it is unit-tested.
type ipHelper struct{}

func (ipHelper) Routes(f exitmode.Family) ([]tableRoute, error) {
	family := winipcfg.AddressFamily(windows.AF_INET)
	if f == exitmode.IPv6 {
		family = windows.AF_INET6
	}
	rows, err := winipcfg.GetIPForwardTable2(family)
	if err != nil {
		return nil, err
	}
	out := make([]tableRoute, 0, len(rows))
	ifaces := map[winipcfg.LUID]tableRoute{} // the interface's part of a route
	for i := range rows {
		r := &rows[i]
		t, ok := ifaces[r.InterfaceLUID]
		if !ok {
			t.Iface, t.Index, t.Down = uint64(r.InterfaceLUID), r.InterfaceIndex, true
			if ipif, err := r.InterfaceLUID.IPInterface(family); err == nil {
				t.IfMetric, t.Down = ipif.Metric, !ipif.Connected
			}
			if g, err := r.InterfaceLUID.GUID(); err == nil {
				t.Slot, t.Tunnel = adapterSlot(g.Data1, g.Data2, g.Data3, g.Data4)
			}
			ifaces[r.InterfaceLUID] = t
		}
		t.Prefix, t.NextHop, t.Metric = r.DestinationPrefix.Prefix(), r.NextHop.Addr(), r.Metric
		out = append(out, t)
	}
	return out, nil
}

// AddRoute adds r to the active store only, so it ends with a reboot.
func (ipHelper) AddRoute(r exitmode.HostRoute) error {
	err := winipcfg.LUID(r.Iface).AddRoute(r.Prefix, r.NextHop, r.Metric)
	if errors.Is(err, windows.ERROR_OBJECT_ALREADY_EXISTS) {
		return fmt.Errorf("%w: %w", errRouteExists, err)
	}
	return err
}

func (ipHelper) DelRoute(r exitmode.HostRoute) error {
	err := winipcfg.LUID(r.Iface).DeleteRoute(r.Prefix, r.NextHop)
	if errors.Is(err, windows.ERROR_NOT_FOUND) {
		return fmt.Errorf("%w: %w", errRouteGone, err)
	}
	return err
}

func (ipHelper) Watch(moved func()) (func(), error) {
	w, err := winipcfg.RegisterRouteChangeCallback(func(_ winipcfg.MibNotificationType, r *winipcfg.MibIPforwardRow2) {
		if r != nil && r.DestinationPrefix.PrefixLength == 0 {
			// Not in the callback: Unregister waits for the callbacks under
			// way, and moved for the lock its caller holds.
			go moved()
		}
	})
	if err != nil {
		return nil, err
	}
	return func() { _ = w.Unregister() }, nil // it only guards a socket or an adapter that is going
}
