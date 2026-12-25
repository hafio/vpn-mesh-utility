package apply_test

import (
	"context"
	"errors"
	"net/netip"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/hafio/vpn-mesh-utility/internal/agent/agentfake"
	"github.com/hafio/vpn-mesh-utility/internal/agent/apply"
	"github.com/hafio/vpn-mesh-utility/internal/agent/exitmode"
	"github.com/hafio/vpn-mesh-utility/internal/agent/policy"
	"github.com/hafio/vpn-mesh-utility/internal/agent/wg"
	"github.com/hafio/vpn-mesh-utility/internal/proto"
	"github.com/hafio/vpn-mesh-utility/internal/testfix"
)

type rig struct {
	e   *apply.Engine
	h   *agentfake.Host
	r   *agentfake.Routes
	p   *agentfake.Policy
	s   *agentfake.Sysctl
	fw  *agentfake.Firewall
	dns *agentfake.DNS
	k   *agentfake.Kernel
	key wg.Key
}

func newRig(t *testing.T) *rig {
	t.Helper()
	k, err := wg.ParseKey(testfix.WGKey(1))
	if err != nil {
		t.Fatal(err)
	}
	r := &rig{h: agentfake.NewHost(), r: agentfake.NewRoutes(), p: &agentfake.Policy{}, s: &agentfake.Sysctl{}, fw: &agentfake.Firewall{},
		dns: &agentfake.DNS{}, k: &agentfake.Kernel{}, key: k}
	r.e = apply.New(apply.Deps{Host: r.h, Routes: r.r, Exit: r.p, Sysctl: r.s, MeshFirewall: &policy.Enforcer{K: r.k}, Firewall: r.fw,
		DNS: r.dns, Iface: "wg0", Key: k})
	return r
}

func (r *rig) mutations() int {
	return r.h.Mutations() + r.r.Mutations() + len(r.p.Calls) + r.s.Writes + r.k.Replaces
}

// meshDNS is a DNS section for the reference servers.
func meshDNS() *proto.DNS {
	return &proto.DNS{Zone: proto.DefaultZone, Split: true, Upstream: []string{"1.1.1.1"},
		Records: []proto.Record{{Name: "vps-1", IP: testfix.VPS1.MeshIP}, {Name: "vps-2", IP: testfix.VPS2.MeshIP}}}
}

func TestApplyIsIdempotent(t *testing.T) {
	r := newRig(t)
	cfg := testfix.ServerConfig()
	cfg.Sysctl = []proto.Sysctl{{Key: proto.SysctlIPForward, Value: "1"}}
	cfg.DNS = meshDNS()
	res, err := r.e.Apply(context.Background(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	want, _ := cfg.Hash()
	if res.Changes == 0 || res.Hash != want || res.Version != cfg.Version || len(res.Degraded) != 0 {
		t.Fatalf("first apply = %+v", res)
	}
	before := r.mutations()
	res, err = r.e.Apply(context.Background(), cfg)
	if err != nil || res.Changes != 0 || r.mutations() != before {
		t.Fatalf("second apply = %+v, %v; host calls %v, route calls %v", res, err, r.h.Calls, r.r.Calls)
	}
	if len(r.fw.Applied) != 2 || r.fw.Applied[1] != cfg.Firewall {
		t.Fatalf("the firewall step must run on every apply: %d", len(r.fw.Applied))
	}
	// The resolver binds the node's mesh IP, after the address step.
	w, ok := r.dns.Last()
	if !ok || res.DNS != proto.DNSOn || w.IP != netip.MustParseAddr(testfix.VPS1.MeshIP) || w.Config != cfg.DNS || w.Iface != "wg0" || w.Exit || w.Off {
		t.Fatalf("dns step = %+v, state %q", w, res.DNS)
	}
}

// Dual stack (M8): both addresses and every route of both families but the
// defaults; on a host that cannot use IPv6, the IPv4 side alone, reported.
func TestDualStack(t *testing.T) {
	r := newRig(t)
	cfg := testfix.DualSpokeConfig(testfix.VPS2.Name)
	cfg.Sysctl = []proto.Sysctl{{Key: proto.SysctlSrcValidMark, Value: "1"}, {Key: proto.SysctlIPv6Forward, Value: "1"}}
	want, _ := cfg.Hash()
	res, err := r.e.Apply(context.Background(), cfg)
	if err != nil || strings.Join(res.Families, ",") != "ipv4,ipv6" || res.Hash != want {
		t.Fatalf("dual apply = %+v, %v", res, err)
	}
	addr4, addr6 := netip.MustParsePrefix(testfix.Laptop.MeshIP+"/32"), netip.MustParsePrefix(testfix.Laptop.MeshIP6+"/128")
	if l, _ := r.h.Link("wg0"); !slices.Equal(l.Addrs, []netip.Prefix{addr4, addr6}) {
		t.Errorf("addresses %v", l.Addrs)
	}
	got, _ := r.r.List("wg0")
	if !slices.Contains(got, netip.MustParsePrefix(testfix.NAS.MeshIP6+"/128")) || slices.Contains(got, netip.MustParsePrefix("::/0")) {
		t.Errorf("routes %v: the nas's IPv6, never ::/0", got)
	}
	if _, ok := r.s.Values[proto.SysctlIPv6Forward]; !ok {
		t.Error("the IPv6 sysctl was not set on a host with IPv6")
	}
	// vps-2 has public IPv6, so the exit carries it.
	six := exitmode.Route{Family: exitmode.IPv6, Table: proto.RouteTable, Link: "wg0"}
	if table, _ := r.p.Routes(proto.RouteTable); !slices.Contains(table, six) {
		t.Errorf("exit table %v: IPv6 goes through vps-2", table)
	}
	before := r.mutations()
	if res, err := r.e.Apply(context.Background(), cfg); err != nil || res.Changes != 0 || r.mutations() != before {
		t.Fatalf("second dual apply = %+v, %v", res, err)
	}

	// The same config on a host that cannot use IPv6; vps-2 is reached on
	// its IPv4 endpoint where its IPv6 one comes first.
	r = newRig(t)
	r.s.NoIPv6 = true
	cfg.Peers[1].Endpoint, cfg.Peers[1].Fallback = testfix.VPS2.Endpoint6, testfix.VPS2.Endpoint
	want, _ = cfg.Hash()
	res, err = r.e.Apply(context.Background(), cfg)
	if err != nil || strings.Join(res.Families, ",") != "ipv4" || res.Hash != want {
		t.Fatalf("apply without IPv6 = %+v, %v", res, err)
	}
	if l, _ := r.h.Link("wg0"); !slices.Equal(l.Addrs, []netip.Prefix{addr4}) {
		t.Errorf("addresses without IPv6: %v", l.Addrs)
	}
	got, _ = r.r.List("wg0")
	dev, _ := r.h.DeviceOf("wg0")
	for _, p := range got {
		if p.Addr().Is6() {
			t.Errorf("an IPv6 route without IPv6: %s", p)
		}
	}
	for _, p := range dev.Peers {
		for _, a := range p.AllowedIPs {
			if a.Addr().Is6() {
				t.Errorf("peer %s carries %s without IPv6", p.PublicKey, a)
			}
		}
		if p.Endpoint.IsValid() && p.Endpoint.Addr().Is6() {
			t.Errorf("peer %s dials %s without IPv6", p.PublicKey, p.Endpoint)
		}
	}
	if k, _ := wg.ParseKey(testfix.WGKey(testfix.VPS2.Key)); !slices.ContainsFunc(dev.Peers, func(p wg.Peer) bool {
		return p.PublicKey == k && p.Endpoint.String() == testfix.VPS2.Endpoint
	}) {
		t.Errorf("vps-2 is not dialled on its IPv4 endpoint: %+v", dev.Peers)
	}
	if _, ok := r.s.Values[proto.SysctlIPv6Forward]; ok || r.s.Values[proto.SysctlSrcValidMark] != "1" {
		t.Errorf("sysctls without IPv6: %v", r.s.Values)
	}
	if table, _ := r.p.Routes(proto.RouteTable); slices.Contains(table, six) {
		t.Errorf("exit table %v: no IPv6 through the exit without IPv6", table)
	}
	if cfg.Interface.Address6 == "" || !slices.Contains(cfg.Peers[0].AllowedIPs, testfix.VPS1.MeshIP6+"/128") || len(cfg.Sysctl) != 2 {
		t.Error("Apply changed the caller's config")
	}

	// An IPv6-only node cannot run there at all; nothing is touched.
	r = newRig(t)
	r.s.NoIPv6 = true
	cfg.Interface.Address = ""
	if _, err := r.e.Apply(context.Background(), cfg); err == nil || !strings.Contains(err.Error(), "IPv6 only") {
		t.Fatalf("an IPv6-only node without IPv6 = %v", err)
	} else if step, _ := apply.IsStepError(err); step != apply.StepValidate || r.mutations() != 0 {
		t.Fatalf("step %q, %d host changes", step, r.mutations())
	}
}

// A spoke's hub that sends nothing on its endpoint for two of the hubs'
// keepalives is dialled on its other one (M8, amendment A59), and back when
// that one goes quiet; a hub that sends stays where it is, and a re-apply
// keeps what failover chose.
func TestEndpointFailover(t *testing.T) {
	r := newRig(t)
	now := testfix.Epoch
	e := apply.New(apply.Deps{Host: r.h, Routes: r.r, Exit: r.p, Sysctl: r.s, Iface: "wg0", Key: r.key, Now: func() time.Time { return now }})
	ctx := context.Background()
	cfg := testfix.DualSpokeConfig("") // only vps-2 has an IPv6 endpoint
	cfg.HubKeepalive = proto.DefaultKeepalive
	if _, err := e.Apply(ctx, cfg); err != nil {
		t.Fatal(err)
	}
	vps2, _ := wg.ParseKey(testfix.WGKey(testfix.VPS2.Key))
	endpoint := func() string {
		t.Helper()
		dev, _ := r.h.DeviceOf("wg0")
		for _, p := range dev.Peers {
			if p.PublicKey == vps2 {
				return p.Endpoint.String()
			}
		}
		return ""
	}
	received := func(n int64) { r.h.Stats = []wg.PeerStats{{PublicKey: vps2, RxBytes: n}} }
	failover := func(after time.Duration, want ...string) {
		t.Helper()
		now = now.Add(after)
		if moved, err := e.Failover(); err != nil || !slices.Equal(moved, want) {
			t.Fatalf("%s later: Failover = %v, %v; want %v", after, moved, err, want)
		}
	}
	failover(0)
	// Two keepalives, less a second for the heartbeats' timing.
	failover(38 * time.Second)
	failover(time.Second, "vps-2 to "+testfix.VPS2.Endpoint6)
	if res, err := e.Apply(ctx, cfg); err != nil || res.Changes != 0 || endpoint() != testfix.VPS2.Endpoint6 {
		t.Fatalf("a re-apply = %+v, %v, endpoint %s", res, err, endpoint())
	}
	// It sends on IPv6: its received bytes change at each heartbeat.
	for i := range 6 {
		received(int64(i+1) * 32)
		failover(20 * time.Second)
	}
	// It stops; a count that fell (a device made again) is a packet too.
	failover(38 * time.Second)
	received(16)
	failover(20 * time.Second)
	failover(38 * time.Second)
	failover(time.Second, "vps-2 to "+testfix.VPS2.Endpoint)
	if endpoint() != testfix.VPS2.Endpoint {
		t.Fatalf("back on IPv4: endpoint %s", endpoint())
	}
	r.h.Fail = "Configure"
	now = now.Add(time.Minute)
	if _, err := e.Failover(); err == nil || !strings.Contains(err.Error(), "dial vps-2") {
		t.Fatalf("a failed move = %v", err)
	}
	r.h.Fail = ""
	// Without a fallback there is nothing to fail over to.
	cfg.Peers[1].Fallback = ""
	if _, err := e.Apply(ctx, cfg); err != nil {
		t.Fatal(err)
	}
	failover(time.Hour)
	if endpoint() != testfix.VPS2.Endpoint {
		t.Fatalf("without a fallback: endpoint %s", endpoint())
	}

	// The node's own keepalive toward the hub, when longer, is what its
	// first packet on a new endpoint may wait for.
	r = newRig(t)
	e = apply.New(apply.Deps{Host: r.h, Routes: r.r, Exit: r.p, Sysctl: r.s, Iface: "wg0", Key: r.key, Now: func() time.Time { return now }})
	cfg = testfix.DualSpokeConfig("")
	cfg.HubKeepalive, cfg.Peers[1].Keepalive = proto.DefaultKeepalive, 60
	if _, err := e.Apply(ctx, cfg); err != nil {
		t.Fatal(err)
	}
	failover(118 * time.Second)
	failover(time.Second, "vps-2 to "+testfix.VPS2.Endpoint6)

	// A config from a control plane before amendment A59 has no hub
	// keepalive: its hubs answer only at their handshakes.
	r = newRig(t)
	e = apply.New(apply.Deps{Host: r.h, Routes: r.r, Exit: r.p, Sysctl: r.s, Iface: "wg0", Key: r.key, Now: func() time.Time { return now }})
	if _, err := e.Apply(ctx, testfix.DualSpokeConfig("")); err != nil {
		t.Fatal(err)
	}
	failover(3*time.Minute - time.Second)
	failover(time.Second, "vps-2 to "+testfix.VPS2.Endpoint6)
}

// A hub silent on its endpoint and its fallback is dialled over the TCP
// fallback, through a tunnel to its endpoint's address on its tcp_port;
// silent there too, on its endpoint again. A connection that ends sends it
// back to its endpoint at once, and a tunnel that does not open leaves it
// there (amendment A57).
func TestTCPFallback(t *testing.T) {
	r := newRig(t)
	now := testfix.Epoch
	tcp := &agentfake.TCPClient{}
	e := apply.New(apply.Deps{Host: r.h, Routes: r.r, Exit: r.p, Sysctl: r.s, TCPClient: tcp, Iface: "wg0", Key: r.key,
		Now: func() time.Time { return now }})
	ctx := context.Background()
	cfg := testfix.DualSpokeConfig("")
	cfg.HubKeepalive, cfg.Peers[1].TCPPort = proto.DefaultKeepalive, 443
	if _, err := e.Apply(ctx, cfg); err != nil {
		t.Fatal(err)
	}
	vps2, _ := wg.ParseKey(testfix.WGKey(testfix.VPS2.Key))
	const tls, onTCP = "203.0.113.11:443", "vps-2 to 203.0.113.11:443/tcp"
	endpoint := func() string {
		t.Helper()
		dev, _ := r.h.DeviceOf("wg0")
		for _, p := range dev.Peers {
			if p.PublicKey == vps2 {
				return p.Endpoint.String()
			}
		}
		return ""
	}
	received := func(n int64) {
		r.h.Stats = []wg.PeerStats{{PublicKey: vps2, Endpoint: netip.MustParseAddrPort(endpoint()), RxBytes: n}}
	}
	failover := func(after time.Duration, want ...string) {
		t.Helper()
		now = now.Add(after)
		if moved, err := e.Failover(); err != nil || !slices.Equal(moved, want) {
			t.Fatalf("%s later: Failover = %v, %v; want %v", after, moved, err, want)
		}
	}
	failover(39*time.Second, "vps-2 to "+testfix.VPS2.Endpoint6)
	failover(39*time.Second, onTCP)
	if got := tcp.Routes()[vps2.String()]; endpoint() != "127.0.0.1:40001" || got.Remote.String() != tls || got.Name != "vps-2" {
		t.Fatalf("on the TCP fallback: endpoint %s, route %+v", endpoint(), got)
	}
	if res, err := e.Apply(ctx, cfg); err != nil || res.Changes != 0 || endpoint() != "127.0.0.1:40001" {
		t.Fatalf("a re-apply = %+v, %v, endpoint %s", res, err, endpoint())
	}
	// It answers over TLS, and its status names the hub's TCP address.
	for i := range 3 {
		received(int64(i+1) * 32)
		failover(20 * time.Second)
	}
	if got, err := e.Stats(cfg); err != nil || !slices.ContainsFunc(got, func(p proto.PeerStatus) bool {
		return p.Name == "vps-2" && p.Endpoint == tls && p.Transport == proto.TransportTCP
	}) {
		t.Fatalf("Stats on the TCP fallback = %+v, %v", got, err)
	}
	// The connection ends: its endpoint at once, and the tunnel closes.
	tcp.Lose(vps2.String())
	failover(0, "vps-2 to "+testfix.VPS2.Endpoint)
	if endpoint() != testfix.VPS2.Endpoint || len(tcp.Tunnels()) != 0 {
		t.Fatalf("after the connection ended: endpoint %s, tunnels %+v", endpoint(), tcp.Tunnels())
	}
	// Silent on every way: round again.
	failover(39*time.Second, "vps-2 to "+testfix.VPS2.Endpoint6)
	failover(39*time.Second, onTCP)
	failover(39*time.Second, "vps-2 to "+testfix.VPS2.Endpoint)
	// A tunnel that does not open leaves it on its endpoint.
	tcp.Fail = "vps-2"
	failover(39*time.Second, "vps-2 to "+testfix.VPS2.Endpoint6)
	now = now.Add(39 * time.Second)
	if moved, err := e.Failover(); err == nil || !strings.Contains(err.Error(), "refused") || !slices.Equal(moved, []string{"vps-2 to " + testfix.VPS2.Endpoint}) {
		t.Fatalf("a tunnel that does not open: Failover = %v, %v", moved, err)
	}
	tcp.Fail = ""
	// A config without hubs to fail over to closes the tunnels.
	failover(39*time.Second, "vps-2 to "+testfix.VPS2.Endpoint6)
	failover(39*time.Second, onTCP)
	if _, err := e.Apply(ctx, testfix.SpokeConfig("")); err != nil {
		t.Fatal(err)
	}
	failover(0)
	if len(tcp.Tunnels()) != 0 {
		t.Fatalf("tunnels without a hub on the TCP fallback: %+v", tcp.Tunnels())
	}
	// Without a TCP fallback in the agent, a hub's tcp_port is no way.
	r = newRig(t)
	e = apply.New(apply.Deps{Host: r.h, Routes: r.r, Exit: r.p, Sysctl: r.s, Iface: "wg0", Key: r.key, Now: func() time.Time { return now }})
	cfg.Peers[1].Fallback = ""
	if _, err := e.Apply(ctx, cfg); err != nil {
		t.Fatal(err)
	}
	failover(time.Hour)
}

// A hub reached over TCP for the config's UDP retry is dialled on its
// endpoint again; silent there for two keepalives, it goes straight back to
// TCP, not to its fallback; one that answers there stays, and goes back to
// TCP once silent; a config without a UDP retry never leaves TCP while it
// hears the hub (amendment A60).
func TestUDPRetry(t *testing.T) {
	r := newRig(t)
	now := testfix.Epoch
	tcp := &agentfake.TCPClient{}
	e := apply.New(apply.Deps{Host: r.h, Routes: r.r, Exit: r.p, Sysctl: r.s, TCPClient: tcp, Iface: "wg0", Key: r.key,
		Now: func() time.Time { return now }})
	ctx := context.Background()
	cfg := testfix.DualSpokeConfig("")
	cfg.HubKeepalive, cfg.UDPRetry, cfg.Peers[1].TCPPort = proto.DefaultKeepalive, 30, 443
	if _, err := e.Apply(ctx, cfg); err != nil {
		t.Fatal(err)
	}
	vps2, _ := wg.ParseKey(testfix.WGKey(testfix.VPS2.Key))
	onTCP, retried := "vps-2 to 203.0.113.11:443/tcp", "vps-2 to "+testfix.VPS2.Endpoint+" (UDP retry)"
	var rx int64
	answer := func() {
		rx += 32
		r.h.Stats = []wg.PeerStats{{PublicKey: vps2, RxBytes: rx}}
	}
	failover := func(after time.Duration, want ...string) {
		t.Helper()
		now = now.Add(after)
		if moved, err := e.Failover(); err != nil || !slices.Equal(moved, want) {
			t.Fatalf("%s later: Failover = %v, %v; want %v", after, moved, err, want)
		}
	}
	// heard has the hub answer at every heartbeat for d.
	heard := func(d time.Duration) {
		t.Helper()
		for range int(d / (20 * time.Second)) {
			answer()
			failover(20 * time.Second)
		}
	}
	failover(39*time.Second, "vps-2 to "+testfix.VPS2.Endpoint6)
	failover(39*time.Second, onTCP)
	heard(29*time.Minute + 40*time.Second)
	answer()
	failover(20*time.Second, retried)
	if dev, _ := r.h.DeviceOf("wg0"); len(tcp.Tunnels()) != 0 || !slices.ContainsFunc(dev.Peers, func(p wg.Peer) bool {
		return p.PublicKey == vps2 && p.Endpoint.String() == testfix.VPS2.Endpoint
	}) {
		t.Fatalf("on the UDP retry: tunnels %+v, peers %+v", tcp.Tunnels(), dev.Peers)
	}
	// Nothing on the endpoint: TCP again at once, not the other family.
	failover(39*time.Second, onTCP)
	// The next retry hears the hub: it stays on UDP, until it goes silent.
	heard(29*time.Minute + 40*time.Second)
	answer()
	failover(20*time.Second, retried)
	heard(10 * time.Minute)
	failover(39*time.Second, onTCP)
	// Without a UDP retry it stays on TCP while it hears the hub.
	cfg.UDPRetry = 0
	if _, err := e.Apply(ctx, cfg); err != nil {
		t.Fatal(err)
	}
	heard(2 * time.Hour)
	// An operator's request moves it at the next call all the same; a hub
	// on UDP, or one it does not dial, is not asked.
	if got := e.RetryUDP([]string{"vps-1", "vps-2", "vps-9"}); !slices.Equal(got, []string{"vps-2"}) {
		t.Fatalf("RetryUDP = %v", got)
	}
	failover(0, retried)
	if got := e.RetryUDP([]string{"vps-2"}); got != nil {
		t.Fatalf("RetryUDP on UDP = %v", got)
	}
	failover(39*time.Second, onTCP)
}

// A peer that leaves the TCP fallback, at either end, stays on it in the
// node's status until UDP shows it carries the peer: something received at
// two samples half a keepalive apart, so the one exchange a network lets
// through before it cuts WireGuard never shows as UDP (amendment A57).
func TestLeavingTCPShowsOnceUDPCarries(t *testing.T) {
	r := newRig(t)
	now := testfix.Epoch
	tcp := &agentfake.TCPClient{}
	e := apply.New(apply.Deps{Host: r.h, Routes: r.r, Exit: r.p, Sysctl: r.s, TCPClient: tcp, Iface: "wg0", Key: r.key,
		Now: func() time.Time { return now }})
	ctx := context.Background()
	cfg := testfix.DualSpokeConfig("")
	cfg.HubKeepalive, cfg.Peers[1].TCPPort = proto.DefaultKeepalive, 443
	if _, err := e.Apply(ctx, cfg); err != nil {
		t.Fatal(err)
	}
	vps2, _ := wg.ParseKey(testfix.WGKey(testfix.VPS2.Key))
	const tls = "203.0.113.11:443"
	endpoint := func() netip.AddrPort {
		t.Helper()
		dev, _ := r.h.DeviceOf("wg0")
		for _, p := range dev.Peers {
			if p.PublicKey == vps2 {
				return p.Endpoint
			}
		}
		return netip.AddrPort{}
	}
	var rx int64
	// heartbeat has the hub send (or not) for d, then runs Failover.
	heartbeat := func(d time.Duration, sends bool, want ...string) {
		t.Helper()
		if sends {
			rx += 32
		}
		r.h.Stats = []wg.PeerStats{{PublicKey: vps2, Endpoint: endpoint(), RxBytes: rx}}
		now = now.Add(d)
		if moved, err := e.Failover(); err != nil || !slices.Equal(moved, want) {
			t.Fatalf("Failover = %v, %v; want %v", moved, err, want)
		}
	}
	shows := func(what, ep, transport string) {
		t.Helper()
		if got, err := e.Stats(cfg); err != nil || len(got) != 1 || got[0].Endpoint != ep || got[0].Transport != transport {
			t.Fatalf("%s: Stats = %+v, %v; want %s %q", what, got, err, ep, transport)
		}
	}
	heartbeat(39*time.Second, false, "vps-2 to "+testfix.VPS2.Endpoint6)
	heartbeat(39*time.Second, false, "vps-2 to "+tls+"/tcp")
	heartbeat(20*time.Second, true)
	shows("on TCP", tls, proto.TransportTCP)
	// The connection ends: on its endpoint, nothing heard there yet.
	tcp.Lose(vps2.String())
	heartbeat(0, false, "vps-2 to "+testfix.VPS2.Endpoint)
	shows("off TCP", tls, proto.TransportTCP)
	// One exchange, then nothing: still TCP, until it is dead there; on its
	// fallback it proves UDP afresh.
	heartbeat(20*time.Second, true)
	shows("heard once", tls, proto.TransportTCP)
	heartbeat(39*time.Second, false, "vps-2 to "+testfix.VPS2.Endpoint6)
	heartbeat(20*time.Second, true)
	shows("heard once on its fallback", tls, proto.TransportTCP)
	// Heard again a heartbeat later: UDP carries it.
	heartbeat(20*time.Second, true)
	shows("heard twice", testfix.VPS2.Endpoint6, "")
	heartbeat(20*time.Second, true)
	shows("on UDP", testfix.VPS2.Endpoint6, "")
	// A config that gives the hub other ways while it is on TCP puts it on
	// its endpoint, still TCP in the status.
	heartbeat(39*time.Second, false, "vps-2 to "+tls+"/tcp")
	cfg.Peers[1].TCPPort = 8443
	if _, err := e.Apply(ctx, cfg); err != nil || endpoint().String() != testfix.VPS2.Endpoint {
		t.Fatalf("a config with another tcp_port = %v, endpoint %s", err, endpoint())
	}
	heartbeat(0, false)
	shows("a new config", tls, proto.TransportTCP)

	// A hub: its spoke's first packet over UDP moves WireGuard off the
	// tunnel's socket, but only a later sample's shows UDP carries it.
	r = newRig(t)
	srv := &agentfake.TCPServer{}
	e = apply.New(apply.Deps{Host: r.h, Routes: r.r, Exit: r.p, Sysctl: r.s, TCPServer: srv, Iface: "wg0", Key: r.key,
		Now: func() time.Time { return now }})
	cfg = testfix.ServerConfig()
	cfg.HubKeepalive, cfg.Interface.TCPPort = proto.DefaultKeepalive, 443
	if _, err := e.Apply(ctx, cfg); err != nil {
		t.Fatal(err)
	}
	k3, _ := wg.ParseKey(testfix.WGKey(testfix.VPS3.Key))
	via, udp, spoke := netip.MustParseAddrPort("127.0.0.1:40000"), netip.MustParseAddrPort("198.51.100.7:41000"), "198.51.100.7:50000"
	srv.At = map[netip.AddrPort]netip.AddrPort{via: netip.MustParseAddrPort(spoke)}
	report := func(d time.Duration, at netip.AddrPort, received int64) {
		now = now.Add(d)
		r.h.Stats = []wg.PeerStats{{PublicKey: k3, Endpoint: at, RxBytes: received}}
	}
	report(0, via, 32)
	shows("a spoke on TCP", spoke, proto.TransportTCP)
	report(20*time.Second, udp, 64)
	shows("its first packet over UDP", spoke, proto.TransportTCP)
	report(5*time.Minute, udp, 64)
	shows("nothing after it", spoke, proto.TransportTCP)
	report(20*time.Second, udp, 96)
	shows("a later sample's", udp.String(), "")
}

// A hub's TCP fallback takes TLS on its tcp_port and hands what comes in to
// WireGuard on 127.0.0.1; the status names a spoke on it at its TCP
// address. A port it cannot take only degrades the apply (amendment A57).
func TestTCPFallbackStep(t *testing.T) {
	r := newRig(t)
	srv, cl := &agentfake.TCPServer{}, &agentfake.TCPClient{}
	e := apply.New(apply.Deps{Host: r.h, Routes: r.r, Exit: r.p, Sysctl: r.s, TCPServer: srv, TCPClient: cl, Iface: "wg0", Key: r.key})
	ctx := context.Background()
	cfg := testfix.ServerConfig()
	cfg.Interface.TCPPort = 443
	res, err := e.Apply(ctx, cfg)
	if w, _ := srv.Want(); err != nil || len(res.Degraded) != 0 || w.Port != 443 || w.Target.String() != "127.0.0.1:51820" {
		t.Fatalf("Apply = %+v, %v; the TCP fallback takes %+v", res, err, w)
	}
	if res, err := e.Apply(ctx, cfg); err != nil || res.Changes != 0 {
		t.Fatalf("a re-apply = %+v, %v", res, err)
	}
	k3, _ := wg.ParseKey(testfix.WGKey(testfix.VPS3.Key))
	via := netip.MustParseAddrPort("127.0.0.1:40000")
	srv.At = map[netip.AddrPort]netip.AddrPort{via: netip.MustParseAddrPort("198.51.100.7:50000")}
	r.h.Stats = []wg.PeerStats{{PublicKey: k3, Endpoint: via}}
	if got, err := e.Stats(cfg); err != nil || len(got) != 1 || got[0].Endpoint != "198.51.100.7:50000" || got[0].Transport != proto.TransportTCP {
		t.Fatalf("Stats of a spoke on the TCP fallback = %+v, %v", got, err)
	}
	srv.Err = errors.New("relay: take TLS on :8443: address already in use")
	cfg.Interface.TCPPort = 8443
	if res, err := e.Apply(ctx, cfg); err != nil || !slices.Equal(res.Degraded, []string{apply.StepTCP}) || !strings.Contains(res.Errors[0], "in use") {
		t.Fatalf("a port taken = %+v, %v", res, err)
	}
	srv.Err = nil
	cfg.Interface.TCPPort = 0
	if _, err := e.Apply(ctx, cfg); err != nil {
		t.Fatal(err)
	}
	if w, _ := srv.Want(); w.Port != 0 {
		t.Fatalf("without a tcp_port the TCP fallback takes %+v", w)
	}
	cfg.Interface.TCPPort = 443
	if _, err := e.Apply(ctx, cfg); err != nil {
		t.Fatal(err)
	}
	e.Close(ctx)
	if _, closed := srv.Want(); !closed {
		t.Fatal("Close left the TCP fallback taking TLS")
	}
	// An agent without one degrades a config that opens it.
	res, err = r.e.Apply(ctx, cfg)
	if err != nil || !slices.Equal(res.Degraded, []string{apply.StepTCP}) || !slices.Contains(proto.DegradableSteps, apply.StepTCP) {
		t.Fatalf("no TCP fallback = %+v, %v", res, err)
	}
}

func TestDNSFailureOnlyDegrades(t *testing.T) {
	r := newRig(t)
	r.dns.Err = errors.New("dns: answer on 10.77.0.1:53: address already in use")
	cfg := testfix.ServerConfig()
	cfg.DNS = meshDNS()
	res, err := r.e.Apply(context.Background(), cfg)
	if err != nil || !slices.Equal(res.Degraded, []string{apply.StepDNS}) || !strings.Contains(res.Errors[0], "already in use") || res.DNS != "" {
		t.Fatalf("Apply = %+v, %v; want the tunnel up and DNS degraded", res, err)
	}
}

// `meshctl dns off` reaches the step on the next apply; exit mode tells it
// to take every lookup.
func TestDNSFollowsDNSOffAndExitMode(t *testing.T) {
	r := newRig(t)
	cfg := testfix.SpokeConfig("vps-2")
	cfg.DNS = meshDNS()
	r.e.SetDNSOff(true)
	res, err := r.e.Apply(context.Background(), cfg)
	w, _ := r.dns.Last()
	if err != nil || res.DNS != proto.DNSOff || !w.Off || !w.Exit {
		t.Fatalf("Apply = %+v, %v; dns step asked %+v", res, err, w)
	}
	r.e.SetDNSOff(false)
	if res, err = r.e.Apply(context.Background(), cfg); err != nil || res.DNS != proto.DNSOn || res.Changes != 1 {
		t.Fatalf("dns on = %+v, %v", res, err)
	}
}

// Several meshes on one host (amendment A49): a config for another slot is
// refused before the host is touched; while another mesh's agent carries
// the host's internet, this exit is degraded -- the tunnel up, the
// resolver not taking every lookup.
func TestOtherMeshesOnTheHost(t *testing.T) {
	r := newRig(t)
	cfg := testfix.SpokeConfig("vps-2")
	cfg.Node.Slot = 1
	if _, err := r.e.Apply(context.Background(), cfg); err == nil || !strings.Contains(err.Error(), "slot 1") || r.mutations() != 0 {
		t.Fatalf("another slot's config = %v, %d mutations", err, r.mutations())
	}
	rules, routes := exitmode.Desired(1, "wg1", true, true, false)
	for _, x := range rules {
		r.p.Install(x)
	}
	for _, x := range routes {
		r.p.InstallRoute(x)
	}
	cfg = testfix.SpokeConfig("vps-2")
	cfg.DNS = meshDNS()
	res, err := r.e.Apply(context.Background(), cfg)
	w, _ := r.dns.Last()
	if err != nil || !slices.Equal(res.Degraded, []string{apply.StepExit}) || !strings.Contains(res.Errors[0], "wg1") || w.Exit {
		t.Fatalf("Apply = %+v, %v; dns step asked %+v", res, err, w)
	}
	if d, ok := r.h.DeviceOf("wg0"); !ok || len(d.Peers) != len(cfg.Peers) {
		t.Fatal("the tunnel is not up")
	}
}

// Reassert makes the steps that remember the host look again, then applies:
// an interface deleted underneath the agent comes back.
func TestReassertPutsBackWhatDrifted(t *testing.T) {
	r := newRig(t)
	cfg := testfix.ServerConfig()
	if _, err := r.e.Apply(context.Background(), cfg); err != nil {
		t.Fatal(err)
	}
	res, err := r.e.Reassert(context.Background(), cfg)
	if err != nil || res.Changes != 0 || r.fw.Rechecks != 1 {
		t.Fatalf("reassert of an unchanged host = %+v, %v, rechecks %d", res, err, r.fw.Rechecks)
	}
	r.h.RemoveLink("wg0")
	if res, err = r.e.Reassert(context.Background(), cfg); err != nil || res.Changes == 0 {
		t.Fatalf("reassert after wg0 went = %+v, %v", res, err)
	}
	if dev, ok := r.h.DeviceOf("wg0"); !ok || len(dev.Peers) != 2 {
		t.Fatal("wg0 did not come back with its peers")
	}
	r.e.Close(context.Background())
	if !r.dns.IsClosed() {
		t.Fatal("Close did not stop the DNS step")
	}
}

// Restart drops every peer and adds it back, so each tunnel handshakes
// anew, without taking the interface or its routes down; a missing wg0 is
// rebuilt, a foreign one refused, a failed drop reported.
func TestRestartRenewsEveryPeer(t *testing.T) {
	r := newRig(t)
	cfg := testfix.ServerConfig()
	if _, err := r.e.Apply(context.Background(), cfg); err != nil {
		t.Fatal(err)
	}
	routes := r.r.Mutations()
	r.h.Calls = nil
	res, err := r.e.Restart(context.Background(), cfg)
	if err != nil || res.Changes != 4 || r.fw.Rechecks != 1 {
		t.Fatalf("Restart = %+v, %v (rechecks %d); want 2 peers dropped and 2 added back", res, err, r.fw.Rechecks)
	}
	if !slices.Equal(r.h.Calls, []string{"Configure wg0 (2 changes)", "Configure wg0 (2 changes)"}) || r.r.Mutations() != routes {
		t.Fatalf("host calls %q, route changes %d -> %d; want the peers dropped and added back, the routes left", r.h.Calls, routes, r.r.Mutations())
	}
	if dev, ok := r.h.DeviceOf("wg0"); !ok || len(dev.Peers) != 2 {
		t.Fatalf("after the restart wg0 has %+v", dev)
	}

	r.h.RemoveLink("wg0")
	if res, err := r.e.Restart(context.Background(), cfg); err != nil || res.Changes == 0 {
		t.Fatalf("Restart without wg0 = %+v, %v", res, err)
	}
	r.h.SetFail("Configure")
	var se *apply.StepError
	if _, err := r.e.Restart(context.Background(), cfg); !errors.As(err, &se) || se.Step != apply.StepPeers || !strings.Contains(err.Error(), "restart the tunnel") {
		t.Fatalf("a failed drop = %v", err)
	}

	f := newRig(t)
	f.h.AddForeignLink("wg0")
	if _, err := f.e.Restart(context.Background(), cfg); !errors.Is(err, wg.ErrNotOurs) || f.h.Mutations() != 0 {
		t.Fatalf("Restart over a foreign wg0 = %v, %d host calls", err, f.h.Mutations())
	}
}

func TestApplyValidatesBeforeTouchingTheHost(t *testing.T) {
	r := newRig(t)
	cfg := testfix.ServerConfig()
	cfg.Interface.Address = "10.77.0.1/24"
	cfg.Sysctl = []proto.Sysctl{{Key: "kernel.core_pattern", Value: "1"}}
	_, err := r.e.Apply(context.Background(), cfg)
	if step, ok := apply.IsStepError(err); !ok || step != apply.StepValidate {
		t.Fatalf("Apply = %v, want a validate failure", err)
	}
	if r.mutations() != 0 || len(r.fw.Applied) != 0 {
		t.Fatalf("an invalid config touched the host: %v %v", r.h.Calls, r.r.Calls)
	}
}

func TestApplyStopsAtTheFailingStep(t *testing.T) {
	r := newRig(t)
	r.h.Fail = "Configure"
	_, err := r.e.Apply(context.Background(), testfix.ServerConfig())
	if step, ok := apply.IsStepError(err); !ok || step != apply.StepPeers || !strings.Contains(err.Error(), "apply step peers") {
		t.Fatalf("Apply = %v", err)
	}
	if r.r.Mutations() != 0 || len(r.fw.Applied) != 0 {
		t.Fatal("steps after the failing one ran")
	}
	var se *apply.StepError
	if !errors.As(err, &se) || errors.Unwrap(se) == nil {
		t.Fatal("the step error must keep its cause")
	}
}

func TestFirewallFailureOnlyDegrades(t *testing.T) {
	r := newRig(t)
	r.fw.Err = errors.New("firewalld is not running")
	res, err := r.e.Apply(context.Background(), testfix.ServerConfig())
	if err != nil || !slices.Equal(res.Degraded, []string{apply.StepFirewall}) || len(res.Errors) != 1 || !strings.Contains(res.Errors[0], "firewalld") {
		t.Fatalf("Apply = %+v, %v; want the tunnel up and the firewall degraded", res, err)
	}
	if dev, ok := r.h.DeviceOf("wg0"); !ok || len(dev.Peers) != 2 {
		t.Fatal("the peers must be in place despite the firewall")
	}
}

// watchingFirewall is a firewall step that notes whether the mesh
// firewall's table was in the kernel when it ran.
type watchingFirewall struct {
	k     *agentfake.Kernel
	saw   []bool
	fails bool
}

func (w *watchingFirewall) Remove(context.Context) (int, error) { return 0, nil }

func (w *watchingFirewall) Apply(context.Context, *proto.Firewall) (int, error) {
	table, _ := w.k.Holds()
	w.saw = append(w.saw, table != nil)
	if w.fails {
		return 0, errors.New("firewalld is not running")
	}
	return 0, nil
}

// The mesh firewall (amendment A43): in the kernel before the firewall step
// lets the mesh through the mesh zone, left alone when unchanged, fatal when
// it fails (what is left then is in enforce_test.go); a config without a
// policy takes the table away once the firewall step closed the zone, and
// keeps it when that failed.
func TestMeshFirewallStep(t *testing.T) {
	r := newRig(t)
	w := &watchingFirewall{k: r.k}
	e := apply.New(apply.Deps{Host: r.h, Routes: r.r, Exit: r.p, Sysctl: r.s, MeshFirewall: &policy.Enforcer{K: r.k}, Firewall: w,
		Iface: "wg0", Key: r.key})
	ctx := context.Background()
	cfg := testfix.ServerConfig()
	cfg.Policy = testfix.Policy()
	if res, err := e.Apply(ctx, cfg); err != nil || res.Changes == 0 || r.k.Replaces != 1 || !slices.Equal(w.saw, []bool{true}) {
		t.Fatalf("first apply = %+v, %v; %d replaces, the firewall saw a table: %v", res, err, r.k.Replaces, w.saw)
	}
	if res, err := e.Apply(ctx, cfg); err != nil || res.Changes != 0 || r.k.Replaces != 1 {
		t.Fatalf("the same config again = %+v, %v; %d replaces", res, err, r.k.Replaces)
	}
	changed := testfix.ServerConfig()
	changed.Policy = testfix.Policy()
	changed.Policy.Rules = changed.Policy.Rules[:3]
	if _, err := e.Apply(ctx, changed); err != nil || r.k.Replaces != 2 || r.k.Forgets != 1 {
		t.Fatalf("a new policy: %v; %d replaces, %d forgets", err, r.k.Replaces, r.k.Forgets)
	}

	// Without a policy: removed after the firewall step, which still saw it.
	res, err := e.Apply(ctx, testfix.ServerConfig())
	if table, _ := r.k.Holds(); err != nil || table != nil || res.Changes == 0 || !w.saw[len(w.saw)-1] {
		t.Fatalf("no policy = %+v, %v; the table %v", res, err, table)
	}
	// ... but kept while the firewall step fails, which degrades alone.
	r.k.Mark, w.fails = "kept", true
	if res, err = e.Apply(ctx, testfix.ServerConfig()); err != nil || !slices.Equal(res.Degraded, []string{apply.StepFirewall}) || r.k.Mark != "kept" {
		t.Fatalf("firewall down = %+v, %v; mark %q", res, err, r.k.Mark)
	}
	w.fails, r.k.RemoveErr = false, errors.New("device busy")
	if res, err = e.Apply(ctx, testfix.ServerConfig()); err != nil || !slices.Equal(res.Degraded, []string{apply.StepPolicy}) ||
		!strings.Contains(res.Errors[0], "remove the table meshctl") {
		t.Fatalf("a failed removal = %+v, %v", res, err)
	}

	// A table the kernel refuses stops the apply before the firewall step.
	runs := len(w.saw)
	r.k.ReplaceErr = errors.New("no buffer space available")
	if _, err := e.Apply(ctx, cfg); !isStep(err, apply.StepPolicy) || !strings.Contains(err.Error(), "install the table meshctl") || len(w.saw) != runs {
		t.Fatalf("a refused table = %v; the firewall ran %d more times", err, len(w.saw)-runs)
	}
	// A node that enforces nothing refuses a policy; one outside its mesh
	// is not a config to apply.
	spoke := apply.New(apply.Deps{Host: agentfake.NewHost(), Routes: agentfake.NewRoutes(), Exit: &agentfake.Policy{}, Sysctl: &agentfake.Sysctl{},
		Iface: "wg0", Key: r.key})
	if _, err := spoke.Apply(ctx, cfg); !isStep(err, apply.StepPolicy) || !strings.Contains(err.Error(), "only hubs") {
		t.Fatalf("a policy without a mesh firewall = %v", err)
	}
	elsewhere := testfix.ServerConfig()
	elsewhere.Policy = &proto.Policy{Mesh: "10.99.0.0/16"}
	if _, err := e.Apply(ctx, elsewhere); !isStep(err, apply.StepValidate) || !strings.Contains(err.Error(), "outside the mesh") {
		t.Fatalf("a policy for another mesh = %v", err)
	}
}

// A scheduled rule is in the table for the time of the apply, and the
// result says when to apply again; applying then installs what applies
// then. A config without a schedule has no next time.
func TestScheduledPolicy(t *testing.T) {
	r := newRig(t)
	now := time.Date(2026, 10, 19, 10, 0, 0, 0, time.UTC) // a Monday
	e := apply.New(apply.Deps{Host: r.h, Routes: r.r, Exit: r.p, Sysctl: r.s, MeshFirewall: &policy.Enforcer{K: r.k}, Iface: "wg0", Key: r.key,
		Now: func() time.Time { return now }})
	ctx := context.Background()
	cfg := testfix.ServerConfig()
	cfg.Policy = testfix.Policy()
	cfg.Policy.TZ = "UTC"
	cfg.Policy.Rules[3].Schedule = &proto.Schedule{Start: "09:00", End: "18:00"}
	res, err := e.Apply(ctx, cfg)
	table, _ := r.k.Holds()
	if err != nil || table == nil || !strings.Contains(table.Text(), "policy: laptop-smb") || !res.PolicyNext.Equal(now.Add(8*time.Hour)) {
		t.Fatalf("in the window = %+v, %v", res, err)
	}
	now = res.PolicyNext
	res, err = e.Apply(ctx, cfg)
	table, _ = r.k.Holds()
	if err != nil || res.Changes == 0 || strings.Contains(table.Text(), "policy: laptop-smb") ||
		!res.PolicyNext.Equal(time.Date(2026, 10, 20, 9, 0, 0, 0, time.UTC)) {
		t.Fatalf("after the window = %+v, %v", res, err)
	}
	if res, err := e.Apply(ctx, testfix.ServerConfig()); err != nil || !res.PolicyNext.IsZero() {
		t.Fatalf("no policy = %+v, %v", res, err)
	}
}

func isStep(err error, step string) bool {
	s, ok := apply.IsStepError(err)
	return ok && s == step
}

// failed reports whether one of a teardown's joined errors is step's.
func failed(err error, step string) bool {
	if j, ok := err.(interface{ Unwrap() []error }); ok {
		return slices.ContainsFunc(j.Unwrap(), func(e error) bool { return isStep(e, step) })
	}
	return isStep(err, step)
}

// Exit on installs the policy rules; switching exits only moves 0.0.0.0/0
// between peers, leaving the rules (and every connection) alone; exit off
// removes them. 0.0.0.0/0 never reaches the main table.
// The container network (amendment A37) is step 10: before DNS, which then
// answers the containers on their gateway too; a failure only degrades,
// and an agent without a container host says so.
func TestContainersStep(t *testing.T) {
	cfg := testfix.ContainerSpokeConfig()
	cfg.DNS = meshDNS()
	r := newRig(t)
	n := agentfake.NewNet()
	n.Attach("eth1", netip.MustParsePrefix("10.77.128.128/16"))
	r.e = apply.New(apply.Deps{Host: r.h, Routes: r.r, Exit: r.p, Sysctl: r.s, DNS: r.dns, Containers: n, Iface: "wg0", Key: r.key})
	res, err := r.e.Apply(context.Background(), cfg)
	if err != nil || len(res.Degraded) != 0 || !n.HasBlackhole() {
		t.Fatalf("Apply = %+v, %v; calls %v", res, err, n.Calls)
	}
	if w, _ := r.dns.Last(); w.Also != netip.MustParseAddr(cfg.Containers.Gateway) {
		t.Fatalf("the resolver must also answer on the gateway: %+v", w)
	}
	if res, err = r.e.Apply(context.Background(), cfg); err != nil || res.Changes != 0 {
		t.Fatalf("second Apply = %+v, %v", res, err)
	}

	// Off the mesh network: degraded, and DNS answers on the mesh IP only.
	off := agentfake.NewNet()
	r.e = apply.New(apply.Deps{Host: r.h, Routes: r.r, Exit: r.p, Sysctl: r.s, DNS: r.dns, Containers: off, Iface: "wg0", Key: r.key})
	res, err = r.e.Apply(context.Background(), cfg)
	if err != nil || !slices.Equal(res.Degraded, []string{apply.StepContainers}) || !strings.Contains(strings.Join(res.Errors, " "), "meshctl-mesh") {
		t.Fatalf("off the mesh network = %+v, %v", res, err)
	}
	if w, _ := r.dns.Last(); w.Also.IsValid() {
		t.Fatalf("the gateway is not up, yet DNS was asked to answer on it: %+v", w)
	}

	// No container host at all.
	r.e = apply.New(apply.Deps{Host: r.h, Routes: r.r, Exit: r.p, Sysctl: r.s, DNS: r.dns, Iface: "wg0", Key: r.key})
	if res, err = r.e.Apply(context.Background(), cfg); err != nil || !slices.Equal(res.Degraded, []string{apply.StepContainers}) {
		t.Fatalf("without a container host = %+v, %v", res, err)
	}
	if !slices.Contains(proto.DegradableSteps, apply.StepContainers) {
		t.Fatal("the server would refuse a status report naming the containers step")
	}
}

// The containers' IPv6 (M8): the gateway answers neighbour discovery for
// the node's own IPv6 address and every one it routes over wg0; a kernel
// without IPv6 policy routing degrades the step, and the resolver answers
// the containers on the IPv4 gateway all the same.
func TestContainersStepWithIPv6(t *testing.T) {
	cfg := testfix.DualSpokeConfig("")
	cfg.Exit, cfg.DNS = nil, meshDNS()
	cfg.Containers = testfix.Containers6(proto.ModeContainer)
	cfg.Sysctl = []proto.Sysctl{{Key: proto.SysctlProxyARP, Value: "1"}, {Key: proto.SysctlIPForward, Value: "1"},
		{Key: proto.SysctlIPv6Forward, Value: "1"}, {Key: proto.SysctlProxyNDP, Value: "1"}}
	r := newRig(t)
	n := agentfake.NewNet()
	n.Attach("eth1", netip.MustParsePrefix("10.77.128.128/16"))
	r.e = apply.New(apply.Deps{Host: r.h, Routes: r.r, Exit: r.p, Sysctl: r.s, DNS: r.dns, Containers: n, Iface: "wg0", Key: r.key})
	if res, err := r.e.Apply(context.Background(), cfg); err != nil || len(res.Degraded) != 0 || !n.HasBlackhole6() {
		t.Fatalf("Apply = %+v, %v; calls %v", res, err, n.Calls)
	}
	var want []netip.Addr
	for _, a := range []string{testfix.VPS1.MeshIP6, testfix.VPS2.MeshIP6, testfix.VPS3.MeshIP6, testfix.NAS.MeshIP6, testfix.Laptop.MeshIP6} {
		want = append(want, netip.MustParseAddr(a))
	}
	if got := n.ProxiesOf("eth1"); !slices.Equal(got, want) {
		t.Fatalf("proxy entries = %v, want %v", got, want)
	}
	// The mesh view's containers' IPv6 addresses join them from the next
	// apply; the node's own containers and IPv4 names do not.
	far := netip.MustParseAddr("fd10:77::8001:8002")
	names := []proto.MeshName{{Name: "db", Node: "nas", IP: far.String()}, {Name: "db", Node: "nas", IP: "10.77.129.130"},
		{Name: "web", Node: "laptop", IP: "fd10:77::8000:8001"}, {Name: "db", Node: "nas", IP: far.String()}}
	if !r.e.SetMeshNames(names) || r.e.SetMeshNames(slices.Clone(names)) {
		t.Fatal("SetMeshNames must report a change once")
	}
	if res, err := r.e.Apply(context.Background(), cfg); err != nil || res.Changes != 1 || !slices.Contains(n.ProxiesOf("eth1"), far) ||
		slices.Contains(n.ProxiesOf("eth1"), netip.MustParseAddr("fd10:77::8000:8001")) {
		t.Fatalf("Apply with the names = %+v, %v; entries %v", res, err, n.ProxiesOf("eth1"))
	}

	unrouted := agentfake.NewNet()
	unrouted.NoIPv6Rules = true
	unrouted.Attach("eth1", netip.MustParsePrefix("10.77.128.128/16"))
	r.e = apply.New(apply.Deps{Host: r.h, Routes: r.r, Exit: r.p, Sysctl: r.s, DNS: r.dns, Containers: unrouted, Iface: "wg0", Key: r.key})
	res, err := r.e.Apply(context.Background(), cfg)
	if err != nil || !slices.Equal(res.Degraded, []string{apply.StepContainers}) || !strings.Contains(strings.Join(res.Errors, " "), "IPv6 policy routing") {
		t.Fatalf("without IPv6 policy routing = %+v, %v", res, err)
	}
	if w, _ := r.dns.Last(); w.Also != netip.MustParseAddr(cfg.Containers.Gateway) {
		t.Fatalf("the IPv4 gateway is up, yet DNS does not answer on it: %+v", w)
	}
}

func TestExitModeOnSwitchOff(t *testing.T) {
	r := newRig(t)
	allowed := func(peer string) []netip.Prefix {
		dev, _ := r.h.DeviceOf("wg0")
		k, _ := wg.ParseKey(testfix.WGKey(map[string]byte{"vps-1": 1, "vps-2": 2, "vps-3": 3}[peer]))
		for _, p := range dev.Peers {
			if p.PublicKey == k {
				return p.AllowedIPs
			}
		}
		return nil
	}
	def := netip.MustParsePrefix("0.0.0.0/0")

	if _, err := r.e.Apply(context.Background(), testfix.SpokeConfig("vps-2")); err != nil {
		t.Fatal(err)
	}
	rules, _ := r.p.Rules()
	if len(rules) != 4 || !slices.Contains(allowed("vps-2"), def) || r.s.Values[proto.SysctlSrcValidMark] != "1" {
		t.Fatalf("exit on: rules %v, vps-2 %v, sysctls %v", rules, allowed("vps-2"), r.s.Values)
	}
	if routes, _ := r.r.List("wg0"); slices.Contains(routes, def) {
		t.Fatal("0.0.0.0/0 was routed in the main table")
	}
	before := len(r.p.Calls)
	if res, err := r.e.Apply(context.Background(), testfix.SpokeConfig("vps-3")); err != nil || res.Changes == 0 {
		t.Fatalf("switch = %+v, %v", res, err)
	}
	if len(r.p.Calls) != before || slices.Contains(allowed("vps-2"), def) || !slices.Contains(allowed("vps-3"), def) {
		t.Fatalf("switch: policy calls %v, vps-2 %v, vps-3 %v", r.p.Calls[before:], allowed("vps-2"), allowed("vps-3"))
	}
	if _, err := r.e.Apply(context.Background(), testfix.SpokeConfig("")); err != nil {
		t.Fatal(err)
	}
	if rules, _ := r.p.Rules(); len(rules) != 0 || slices.Contains(allowed("vps-3"), def) {
		t.Fatalf("exit off: rules %v, vps-3 %v", rules, allowed("vps-3"))
	}
}

func TestExitModeFailureIsFatal(t *testing.T) {
	r := newRig(t)
	r.p.Fail = errors.New("operation not permitted")
	_, err := r.e.Apply(context.Background(), testfix.SpokeConfig("vps-2"))
	if step, ok := apply.IsStepError(err); !ok || step != apply.StepExit || !strings.Contains(err.Error(), "not permitted") {
		t.Fatalf("Apply = %v", err)
	}
	if r.s.Writes != 0 || len(r.fw.Applied) != 0 {
		t.Fatal("steps after exit ran")
	}

	// An engine without policy routing refuses exit on, and applies exit off.
	k, _ := wg.ParseKey(testfix.WGKey(5))
	e := apply.New(apply.Deps{Host: agentfake.NewHost(), Routes: agentfake.NewRoutes(), Sysctl: &agentfake.Sysctl{}, Iface: "wg0", Key: k})
	if _, err := e.Apply(context.Background(), testfix.SpokeConfig("vps-2")); err == nil || !strings.Contains(err.Error(), "meshctl exit off") {
		t.Fatalf("Apply without a policy = %v", err)
	}
	if _, err := e.Apply(context.Background(), testfix.SpokeConfig("")); err != nil {
		t.Fatalf("exit off without a policy = %v", err)
	}
}

// A kernel with IPv6 but no IPv6 policy routing (amendment A45): a spoke
// without an exit applies as usual; with one, exit mode carries IPv4 and the
// apply is degraded, not refused.
func TestExitModeWithoutIPv6PolicyRouting(t *testing.T) {
	r := newRig(t)
	r.p.V6Unrouted = true
	if res, err := r.e.Apply(context.Background(), testfix.SpokeConfig("")); err != nil || len(res.Degraded) != 0 {
		t.Fatalf("no exit = %+v, %v", res, err)
	}
	res, err := r.e.Apply(context.Background(), testfix.SpokeConfig("vps-2"))
	rules, _ := r.p.Rules()
	if err != nil || !slices.Equal(res.Degraded, []string{apply.StepExit}) || !strings.Contains(res.Errors[0], "IPv4 only") || len(rules) != 2 {
		t.Fatalf("exit on = %+v, %v; rules %v", res, err, rules)
	}
}

// exitHost is a host that does exit mode itself, as the Windows one does
// (wg.ExitRouter): it records each call and changes only when asked to
// change.
type exitHost struct {
	*agentfake.Host
	on     bool
	calls  []bool
	direct []netip.Addr // the last call's
	err    error
}

func (h *exitHost) SetExit(_ string, on bool, direct []netip.Addr) (int, error) {
	h.calls, h.direct = append(h.calls, on), direct
	if h.err != nil {
		return 0, h.err
	}
	if h.on == on {
		return 0, nil
	}
	h.on = on
	return 1, nil
}

// Without policy routing, step 7 hands exit mode to the host when it does
// it: on with an exit, off without, nothing on a repeat, and a failure is
// fatal.
func TestExitModeThroughTheHost(t *testing.T) {
	k, err := wg.ParseKey(testfix.WGKey(5))
	if err != nil {
		t.Fatal(err)
	}
	h := &exitHost{Host: agentfake.NewHost()}
	e := apply.New(apply.Deps{Host: h, Routes: agentfake.NewRoutes(), Sysctl: &agentfake.Sysctl{}, Iface: "wg0", Key: k})
	if _, err := e.Apply(context.Background(), testfix.SpokeConfig("vps-2")); err != nil || !h.on {
		t.Fatalf("exit on = %v, host on %v", err, h.on)
	}
	res, err := e.Apply(context.Background(), testfix.SpokeConfig("vps-2"))
	if err != nil || res.Changes != 0 || !slices.Equal(h.calls, []bool{true, true}) {
		t.Fatalf("a repeat = %+v, %v, calls %v", res, err, h.calls)
	}
	if _, err := e.Apply(context.Background(), testfix.SpokeConfig("")); err != nil || h.on {
		t.Fatalf("exit off = %v, host on %v", err, h.on)
	}
	h.err = errors.New("exit mode: this host has no IPv4 default route to carry the tunnel")
	var se *apply.StepError
	if _, err := e.Apply(context.Background(), testfix.SpokeConfig("vps-3")); !errors.As(err, &se) || se.Step != apply.StepExit {
		t.Fatalf("a failing host = %v", err)
	}
	// Another mesh's adapter holds the host's exit (amendment A49): degraded.
	h.err = exitmode.Taken(1)
	res, err = e.Apply(context.Background(), testfix.SpokeConfig("vps-3"))
	if err != nil || !slices.Equal(res.Degraded, []string{apply.StepExit}) || !strings.Contains(res.Errors[0], "wg1") {
		t.Fatalf("an exit another mesh holds = %+v, %v", res, err)
	}
}

func TestRemovedPeerLeavesDeviceAndRoutes(t *testing.T) {
	r := newRig(t)
	cfg := testfix.ServerConfig()
	if _, err := r.e.Apply(context.Background(), cfg); err != nil {
		t.Fatal(err)
	}
	cfg.Peers = cfg.Peers[:1]
	cfg.Firewall.Rules = cfg.Firewall.Rules[1:]
	if _, err := r.e.Apply(context.Background(), cfg); err != nil {
		t.Fatal(err)
	}
	dev, _ := r.h.DeviceOf("wg0")
	routes, _ := r.r.List("wg0")
	if len(dev.Peers) != 1 || !slices.Equal(routes, []netip.Prefix{netip.MustParsePrefix("10.77.0.2/32")}) {
		t.Fatalf("after removing vps-3: peers %+v, routes %v", dev.Peers, routes)
	}
}

func TestStatsNamesKnownPeers(t *testing.T) {
	r := newRig(t)
	cfg := testfix.ServerConfig()
	if _, err := r.e.Apply(context.Background(), cfg); err != nil {
		t.Fatal(err)
	}
	k2, _ := wg.ParseKey(testfix.WGKey(2))
	k9, _ := wg.ParseKey(testfix.WGKey(9))
	r.h.Stats = []wg.PeerStats{
		{PublicKey: k2, Endpoint: netip.MustParseAddrPort(testfix.VPS2.Endpoint), LastHandshake: testfix.Epoch, RxBytes: 5, TxBytes: 6},
		{PublicKey: k9, LastHandshake: time.Time{}},
	}
	got, err := r.e.Stats(cfg)
	if err != nil || len(got) != 1 {
		t.Fatalf("Stats = %+v, %v", got, err)
	}
	// A first sample cannot tell when the bytes came (amendment A59).
	if p := got[0]; p.Name != "vps-2" || p.LastHandshake != testfix.Epoch.Unix() || p.Endpoint != testfix.VPS2.Endpoint || p.RxBytes != 5 ||
		p.RxAge != nil {
		t.Fatalf("Stats = %+v", p)
	}
	r.h.Stats[0].RxBytes = 7
	if got, err := r.e.Stats(cfg); err != nil || len(got) != 1 || got[0].RxAge == nil || *got[0].RxAge != 0 {
		t.Fatalf("Stats after a packet = %+v, %v", got, err)
	}
}

// Teardown (amendment A50) takes off the host what applies made: the DNS
// registration, firewalld's zone and rules, the mesh firewall's table, exit
// mode, the routes and the interface. Sysctls stay, and a second Teardown
// finds nothing to do.
func TestTeardown(t *testing.T) {
	ctx := context.Background()
	r := newRig(t)
	cfg := testfix.ServerConfig()
	cfg.Sysctl = []proto.Sysctl{{Key: proto.SysctlIPForward, Value: "1"}}
	cfg.DNS, cfg.Policy = meshDNS(), testfix.Policy()
	if _, err := r.e.Apply(ctx, cfg); err != nil {
		t.Fatal(err)
	}
	n, err := r.e.Teardown(ctx, &cfg)
	if err != nil || n == 0 {
		t.Fatalf("Teardown = %d, %v", n, err)
	}
	l, _ := r.h.Link("wg0")
	left, _ := r.r.List("wg0")
	table, _ := r.k.Holds()
	if l.Exists || len(left) != 0 || table != nil || r.fw.Removes != 1 || r.dns.Reverted != 1 {
		t.Fatalf("left: interface %v, routes %v, table %v, firewall removes %d, DNS reverts %d", l.Exists, left, table != nil,
			r.fw.Removes, r.dns.Reverted)
	}
	if r.s.Values[proto.SysctlIPForward] != "1" {
		t.Error("a sysctl was changed")
	}
	if n, err := r.e.Teardown(ctx, &cfg); err != nil || n != 0 {
		t.Fatalf("second Teardown = %d, %v", n, err)
	}

	// A spoke's exit mode goes with it.
	spoke := newRig(t)
	if _, err := spoke.e.Apply(ctx, testfix.SpokeConfig("vps-2")); err != nil {
		t.Fatal(err)
	}
	if _, err := spoke.e.Teardown(ctx, nil); err != nil {
		t.Fatal(err)
	}
	if rules, _ := spoke.p.Rules(); len(rules) != 0 {
		t.Fatalf("exit rules left: %v", rules)
	}
}

// An interface of that name the agent did not make is left alone, with its
// DNS and routes; the rest of the slot's is still taken away.
func TestTeardownLeavesAForeignInterface(t *testing.T) {
	r := newRig(t)
	r.h.AddForeignLink("wg0")
	if _, err := r.e.Teardown(context.Background(), nil); err != nil {
		t.Fatal(err)
	}
	if l, _ := r.h.Link("wg0"); !l.Exists || r.dns.Reverted != 0 || r.fw.Removes != 1 {
		t.Fatalf("interface %v, DNS reverts %d, firewall removes %d", l.Exists, r.dns.Reverted, r.fw.Removes)
	}
}

// Every step is tried: a failing one is reported by name and the others
// still run.
func TestTeardownTriesEveryStep(t *testing.T) {
	ctx := context.Background()
	r := newRig(t)
	if _, err := r.e.Apply(ctx, testfix.ServerConfig()); err != nil {
		t.Fatal(err)
	}
	r.fw.RemoveErr, r.dns.RevertErr = errors.New("firewalld is not running"), errors.New("access denied")
	_, err := r.e.Teardown(ctx, nil)
	if !failed(err, apply.StepFirewall) || !failed(err, apply.StepDNS) {
		t.Fatalf("Teardown = %v", err)
	}
	if l, _ := r.h.Link("wg0"); l.Exists {
		t.Fatal("the interface stayed")
	}
	// Without knowing the interface, nothing that depends on it is touched.
	r = newRig(t)
	if _, err := r.e.Apply(ctx, testfix.ServerConfig()); err != nil {
		t.Fatal(err)
	}
	r.h.SetFail("Link")
	if _, err := r.e.Teardown(ctx, nil); !failed(err, apply.StepInterface) || r.dns.Reverted != 0 || r.fw.Removes != 1 {
		t.Fatalf("Teardown = %v; DNS reverts %d, firewall removes %d", err, r.dns.Reverted, r.fw.Removes)
	}
	r.h.SetFail("")
	if l, _ := r.h.Link("wg0"); !l.Exists {
		t.Fatal("the interface went without being looked at")
	}
}

// The host that does exit mode is told what must not go into the tunnel
// (amendment A62): each address a hub may be dialled on, of both families,
// and the control plane's, each once.
func TestExitThroughTheHostKeepsTheHubsDirect(t *testing.T) {
	k, _ := wg.ParseKey(testfix.WGKey(5))
	h := &exitHost{Host: agentfake.NewHost()}
	control := []netip.Addr{netip.MustParseAddr("203.0.113.11"), netip.MustParseAddr("198.51.100.7")} // the first is vps-2's
	d := apply.Deps{Host: h, Routes: agentfake.NewRoutes(), Sysctl: &agentfake.Sysctl{}, Iface: "wg0", Key: k,
		Server: func() []netip.Addr { return control }}
	var got []string
	run := func() {
		t.Helper()
		if _, err := apply.New(d).Apply(context.Background(), testfix.DualSpokeConfig("vps-2")); err != nil || !h.on {
			t.Fatalf("exit on = %v, host on %v", err, h.on)
		}
		got = nil
		for _, a := range h.direct {
			got = append(got, a.String())
		}
	}
	run()
	if want := []string{"198.51.100.7", "203.0.113.10", "203.0.113.11", "203.0.113.12", "2001:db8::11"}; !slices.Equal(got, want) {
		t.Fatalf("direct = %v, want %v", got, want)
	}
	d.Server = nil
	run()
	if want := []string{"203.0.113.10", "203.0.113.11", "203.0.113.12", "2001:db8::11"}; !slices.Equal(got, want) {
		t.Fatalf("without a known control plane: direct = %v, want %v", got, want)
	}
}

// Where the host does exit mode (Windows), exit mode is turned off on the
// interface before it goes, and what a killed agent left of it without an
// interface goes too, but nothing where the interface is another's; the
// container network goes too.
func TestTeardownThroughTheHost(t *testing.T) {
	ctx := context.Background()
	k, _ := wg.ParseKey(testfix.WGKey(5))
	h := &exitHost{Host: agentfake.NewHost()}
	e := apply.New(apply.Deps{Host: h, Routes: agentfake.NewRoutes(), Sysctl: &agentfake.Sysctl{}, Iface: "wg0", Key: k})
	if _, err := e.Apply(ctx, testfix.SpokeConfig("vps-2")); err != nil || !h.on {
		t.Fatalf("exit on = %v", err)
	}
	if _, err := e.Teardown(ctx, nil); err != nil || h.on {
		t.Fatalf("Teardown = %v, exit on %v", err, h.on)
	}
	for _, foreign := range []bool{false, true} {
		h = &exitHost{Host: agentfake.NewHost(), on: true}
		if foreign {
			h.AddForeignLink("wg0")
		}
		e = apply.New(apply.Deps{Host: h, Routes: agentfake.NewRoutes(), Sysctl: &agentfake.Sysctl{}, Iface: "wg0", Key: k})
		if _, err := e.Teardown(ctx, nil); err != nil || h.on != foreign {
			t.Fatalf("Teardown without an interface of ours (another's %v) = %v, exit on %v", foreign, err, h.on)
		}
	}

	cfg := testfix.ContainerSpokeConfig()
	n := agentfake.NewNet()
	n.Attach("eth1", netip.MustParsePrefix("10.77.128.128/16"))
	e = apply.New(apply.Deps{Host: agentfake.NewHost(), Routes: agentfake.NewRoutes(), Sysctl: &agentfake.Sysctl{}, Containers: n,
		Iface: "wg0", Key: k})
	if _, err := e.Apply(ctx, cfg); err != nil || !n.HasBlackhole() {
		t.Fatalf("Apply = %v", err)
	}
	if _, err := e.Teardown(ctx, &cfg); err != nil || n.HasBlackhole() {
		t.Fatalf("Teardown = %v; the containers' blackhole stayed: %v", err, n.HasBlackhole())
	}
}

// blockingHost holds an apply in its first look at the interface until
// released, so the apply is still running.
type blockingHost struct {
	*agentfake.Host
	entered, release chan struct{}
	once             sync.Once
}

func (h *blockingHost) Link(name string) (wg.Link, error) {
	h.once.Do(func() {
		close(h.entered)
		<-h.release
	})
	return h.Host.Link(name)
}

// TryStats answers at once: the peers, or ErrBusy while an apply runs
// (amendment A50: the heartbeat does not wait behind an apply).
func TestTryStats(t *testing.T) {
	h := &blockingHost{Host: agentfake.NewHost(), entered: make(chan struct{}), release: make(chan struct{})}
	k, _ := wg.ParseKey(testfix.WGKey(1))
	e := apply.New(apply.Deps{Host: h, Routes: agentfake.NewRoutes(), Exit: &agentfake.Policy{}, Sysctl: &agentfake.Sysctl{}, Iface: "wg0", Key: k})
	cfg := testfix.ServerConfig()
	done := make(chan error, 1)
	go func() {
		_, err := e.Apply(context.Background(), cfg)
		done <- err
	}()
	<-h.entered
	if _, err := e.TryStats(cfg); !errors.Is(err, apply.ErrBusy) {
		t.Fatalf("TryStats during an apply = %v", err)
	}
	close(h.release)
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if _, err := e.TryStats(cfg); err != nil {
		t.Fatalf("TryStats after the apply = %v", err)
	}
}
