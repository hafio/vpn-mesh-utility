// Package apply is the agent's apply engine: it turns a NodeConfig into host
// state in fixed steps (docs/agent-protocol.md "Apply"). Every step compares
// desired with observed state and changes only the difference, so applying
// the same config twice changes nothing (TestApplyIsIdempotent).
//
// Steps 1-8 are fatal: if one fails the config is not recorded as applied,
// and the agent reports the error and applies the previous config again.
// Step 4 is a server's mesh firewall (amendment A43), installed before step 5
// gives the interface the peers it filters and step 9 lets the mesh through
// firewalld's mesh zone; when it fails with no table in place, the node is
// left without peers (enforce, amendment A66).
// Steps 9-12 (firewall, the container network, DNS, a hub's TCP fallback)
// are optional: a failure is reported as degraded and the tunnel stays up.
//
// Reassert is the drift check: it applies a config again after the steps
// that remember what they found on the host (Rechecker) forget it, so a
// change made underneath the agent is put back.
//
// Teardown takes off the host what the steps made (amendment A50), as a
// refused agent and `meshctl agent reset` do.
//
// A policy with schedules is compiled for the time of the apply; the
// Result says when a schedule next starts or ends, the time to apply again.
//
// A host that cannot use IPv6 (M8) applies a dual-stack config without its
// IPv6 side (forHost) and says so in Result.Families, which the agent
// reports; the server then plans the node without IPv6.
package apply

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/netip"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/hafio/vpn-mesh-utility/internal/agent/containers"
	"github.com/hafio/vpn-mesh-utility/internal/agent/dns"
	"github.com/hafio/vpn-mesh-utility/internal/agent/exitmode"
	"github.com/hafio/vpn-mesh-utility/internal/agent/policy"
	"github.com/hafio/vpn-mesh-utility/internal/agent/relay"
	"github.com/hafio/vpn-mesh-utility/internal/agent/routes"
	"github.com/hafio/vpn-mesh-utility/internal/agent/wg"
	"github.com/hafio/vpn-mesh-utility/internal/proto"
)

// Step names, as reported in errors and status.
const (
	StepValidate   = "validate"
	StepInterface  = "interface"
	StepAddress    = "address"
	StepPeers      = "peers"
	StepRoutes     = "routes"
	StepExit       = "exit"
	StepSysctl     = "sysctl"
	StepPolicy     = "policy"
	StepFirewall   = "firewall"
	StepContainers = "containers"
	StepDNS        = "dns"
	StepTCP        = "tcp"
)

// Sysctls applies kernel parameters (internal/agent/sysctl).
type Sysctls interface {
	Apply(params []proto.Sysctl) (int, error)
}

// IPv6Host is a Sysctls that knows whether the host can use IPv6 (M8);
// without one, the host is taken to.
type IPv6Host interface {
	IPv6() bool
}

// MeshFirewall enforces a server's policy (internal/agent/policy): Sync
// makes the kernel hold the ruleset, or no table for nil.
type MeshFirewall interface {
	Sync(rs *policy.Ruleset) (int, error)
}

// Firewall applies a firewall section (internal/agent/firewall); Remove
// takes off firewalld everything it made.
type Firewall interface {
	Apply(ctx context.Context, fw *proto.Firewall) (int, error)
	Remove(ctx context.Context) (int, error)
}

// DNS serves the mesh zone and registers it with the host
// (internal/agent/dns). Apply returns the state (proto.DNSStates); Close
// stops it when the agent stops; Revert stops it and takes back the
// host's registration, also one an earlier process made.
type DNS interface {
	Apply(ctx context.Context, w dns.Want) (string, int, error)
	Close(ctx context.Context, iface string)
	Revert(ctx context.Context, iface string) (int, error)
}

// TCPServer is a hub's end of the TCP fallback (amendment A57,
// internal/agent/relay): Apply makes it take TLS as w says (port 0: not
// at all); Spokes is where each spoke it carries is, by the endpoint
// WireGuard has for the spoke.
type TCPServer interface {
	Apply(w relay.ServerWant) (int, error)
	Spokes() map[netip.AddrPort]netip.AddrPort
	Close()
}

// TCPClient is a spoke's end of the TCP fallback (internal/agent/relay):
// Apply opens a tunnel for each route, closes the others and returns each
// tunnel's socket by peer, the peer's endpoint while it is on the
// fallback; Tunnels is their state.
type TCPClient interface {
	Apply(routes []relay.Route) (map[string]netip.AddrPort, int, error)
	Tunnels() []relay.Tunnel
	Close()
}

// Rechecker is a step that remembers what it found on the host; Recheck
// makes its next Apply look again.
type Rechecker interface {
	Recheck()
}

// Deps are the engine's view of the host.
type Deps struct {
	Host   wg.Host
	Routes routes.Table
	// Exit is the host's policy routing; nil refuses a config that turns
	// exit mode on.
	Exit   exitmode.Policy
	Sysctl Sysctls
	// MeshFirewall is nil on a node that is not a server; a config with a
	// policy is then refused.
	MeshFirewall MeshFirewall
	// Firewall is nil when firewall management is off (--no-firewall, or a
	// node that is not a server).
	Firewall Firewall
	// DNS is nil when the agent runs no resolver.
	DNS DNS
	// Containers is the host of the node's container network (amendment
	// A37); nil refuses a config that has one, as degraded.
	Containers containers.Net
	// TCPServer is a hub's end of the TCP fallback (amendment A57); nil
	// refuses a config that opens one, as degraded. TCPClient is a
	// spoke's; nil keeps every hub on UDP.
	TCPServer TCPServer
	TCPClient TCPClient
	// Server is where the agent last reached the control plane; a host that
	// does exit mode itself keeps those addresses out of the tunnel, like
	// the hubs' endpoints (amendment A62). nil is none.
	Server func() []netip.Addr
	// Probe sends each address a datagram (internal/agent/probe, amendment
	// A63); nil sends none.
	Probe func([]netip.Addr)
	// Slot is the agent's mesh's slot (amendment A49): a config for
	// another is refused, and the host's rules, tables and names are the
	// slot's.
	Slot proto.Slot
	// Iface is the mesh interface, the slot's ("wg0" for slot 0).
	Iface string
	// Key is the node's WireGuard private key.
	Key wg.Key
	Log *slog.Logger
	// Now is the clock a policy's schedules and the peers' received bytes
	// are read on; nil is time.Now.
	Now func() time.Time
}

// Result is one successful apply.
type Result struct {
	Version int64
	Hash    string
	// Changes counts what the steps changed; 0 means the host already
	// matched the config.
	Changes int
	// Degraded names the optional steps that failed; Errors says why.
	Degraded []string
	Errors   []string
	// DNS is the DNS step's state (proto.DNSStates); empty without one.
	DNS string
	// PolicyNext is when a schedule of the policy starts or ends, so the
	// config must be applied again; zero without one.
	PolicyNext time.Time
	// Families are the address families the host can use (M8), as the
	// status reports them.
	Families []string
}

// StepError is a fatal step's failure.
type StepError struct {
	Step string
	Err  error
}

func (e *StepError) Error() string { return fmt.Sprintf("apply step %s: %v", e.Step, e.Err) }
func (e *StepError) Unwrap() error { return e.Err }

// Endpoint failover (M8, amendments A57, A59). A dialled hub is dead when
// the node has received nothing from it for two keepalives -- the config's
// HubKeepalive, or the node's own toward the hub when that is longer, since
// the node's first packet on a new endpoint may wait for it -- counted from
// the packet the samples last saw, or from when the endpoint was set.
// Samples are taken at the heartbeats, so a second of their timing is
// forgiven. A config without HubKeepalive comes from a control plane whose
// hubs send no keepalive and answer only at their handshakes, every two
// minutes: a hub is then dead after legacyDeadAfter. A hub's keepalive may
// be silenced by the node's own, so Probe has it answer (amendment A63).
//
// A dead hub is dialled on its next way: its endpoint, its fallback (the
// other address family), then its TCP fallback (WireGuard over TLS to its
// endpoint's address on its tcp_port), then its endpoint again. A hub on
// the TCP fallback whose connection ends (the network changed, or the
// hub's agent restarted) is dialled on its endpoint at once, so UDP is
// tried first again. One the node has reached over TCP for the config's
// UDPRetry, or that an operator asks it to try UDP again with (RetryUDP),
// is dialled on its endpoint too (amendment A60), and, once dead there, on
// its TCP fallback again, not on its fallback.
//
// A hub with one way stays on it: the log says when it falls silent and when
// it is heard again (hearing).
const (
	heartbeatSlack  = time.Second
	legacyDeadAfter = 3 * time.Minute
)

// loopback is where the TCP fallback meets WireGuard.
var loopback = netip.AddrFrom4([4]byte{127, 0, 0, 1})

// Engine applies configs one at a time.
type Engine struct {
	d  Deps
	mu sync.Mutex
	// dnsOff is the node's own `meshctl dns off`.
	dnsOff bool
	// dial is each peer the node dials and keeps alive (M8, amendment A57),
	// by key.
	dial map[wg.Key]*dialing
	// hubKeepalive is the applied config's HubKeepalive (amendment A59).
	hubKeepalive int
	// udpRetry is the applied config's UDPRetry (amendment A60); 0 never.
	udpRetry time.Duration
	// rx is each peer's received bytes at the last sample, by key.
	rx map[wg.Key]rxSeen
	// left is each peer that left the TCP fallback and has not yet shown
	// that UDP carries it (tcpLeft), by key.
	left map[wg.Key]*tcpLeft
	// asks are the hubs Probe has answer (amendment A63), and asked when it
	// last asked each, by key.
	asks  []asking
	asked map[wg.Key]time.Time
	// names6 are the mesh's containers' IPv6 addresses (the mesh view's
	// names, M8), sorted, which the containers' side answers for too.
	names6 []netip.Addr
	// unmarked is whether the last apply found exit mode's mark table not as
	// it should be (markTable).
	unmarked bool
}

// dialing is how a peer the node keeps alive is reached (the constants
// above): ways are its endpoint, then its fallback and its TCP fallback's
// address as it has them; at is the one it is on.
type dialing struct {
	name string
	ways []netip.AddrPort
	at   int
	// since is when the device took the endpoint it has for the peer.
	since time.Time
	// tcp is whether the last way is the TCP fallback, and local the
	// tunnel's socket: the peer's endpoint while it is on it.
	tcp   bool
	local netip.AddrPort
	// keepalive is the node's own toward the peer, in seconds.
	keepalive int
	// retry is whether it left the TCP fallback for its endpoint to try
	// UDP again (amendment A60): dead there, it goes back to TCP. retryNow
	// asks Failover to do so at its next call (RetryUDP).
	retry, retryNow bool
	// exit is whether the peer is the config's exit, silent whether hearing
	// last logged it as silent.
	exit, silent bool
}

// isTCP reports whether way at is the TCP fallback.
func (d *dialing) isTCP(at int) bool { return d.tcp && at == len(d.ways)-1 }

// endpoint is the device's endpoint for the peer.
func (d *dialing) endpoint() netip.AddrPort {
	if d.isTCP(d.at) {
		return d.local
	}
	return d.ways[d.at]
}

// way names way at, as Failover reports a move.
func (d *dialing) way(at int) string {
	if d.isTCP(at) {
		return d.ways[at].String() + "/tcp"
	}
	return d.ways[at].String()
}

// rxSeen is a peer's received bytes at the last sample and when a sample
// last saw them change: its last packet, give or take a heartbeat. at is
// zero until a sample sees a change.
type rxSeen struct {
	bytes int64
	at    time.Time
}

// tcpLeft is a peer that left the TCP fallback, at either end (amendment
// A57): remote is the far end's TCP address, since the last moment the peer
// was on the fallback or took the way it is on, and heard the first sample
// after that which saw it send. The node's status has the peer on TCP until
// UDP shows it carries it: something received at two samples at least half
// a hub keepalive apart, since a network that cuts WireGuard after one
// exchange lets that exchange through.
type tcpLeft struct {
	remote netip.AddrPort
	since  time.Time
	heard  time.Time
}

// New returns an engine.
func New(d Deps) *Engine {
	if d.Log == nil {
		d.Log = slog.New(slog.DiscardHandler)
	}
	if d.Now == nil {
		d.Now = time.Now
	}
	return &Engine{d: d, dial: map[wg.Key]*dialing{}, rx: map[wg.Key]rxSeen{}, left: map[wg.Key]*tcpLeft{}, asked: map[wg.Key]time.Time{}}
}

// Apply runs the steps for cfg.
func (e *Engine) Apply(ctx context.Context, cfg proto.NodeConfig) (Result, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	res := Result{Version: cfg.Version}
	fail := func(step string, err error) (Result, error) {
		return Result{}, &StepError{Step: step, Err: err}
	}

	// 1. Nothing on the host is touched until the whole config validates.
	if err := cfg.Validate(); err != nil {
		return fail(StepValidate, err)
	}
	if cfg.Node.Slot != e.d.Slot {
		return fail(StepValidate, fmt.Errorf("the config is for a mesh in slot %d, but this agent joined one in slot %d; "+
			"join the node again (`meshctl agent join`)", cfg.Node.Slot, e.d.Slot))
	}
	hash, err := cfg.Hash()
	if err != nil {
		return fail(StepValidate, err)
	}
	res.Hash = hash
	ipv6 := true
	if h, ok := e.d.Sysctl.(IPv6Host); ok {
		ipv6 = h.IPv6()
	}
	res.Families = []string{proto.FamilyIPv4}
	if ipv6 {
		res.Families = append(res.Families, proto.FamilyIPv6)
	}
	// What the server sent is what the hash and the report are of; the
	// steps apply what this host can carry.
	if cfg, err = forHost(cfg, ipv6); err != nil {
		return fail(StepValidate, err)
	}
	var addrs []netip.Prefix
	for _, s := range []string{cfg.Interface.Address, cfg.Interface.Address6} {
		if s == "" {
			continue // a node has one or both (validated)
		}
		p, err := netip.ParsePrefix(s)
		if err != nil {
			return fail(StepValidate, err)
		}
		addrs = append(addrs, p)
	}
	if len(addrs) == 0 {
		return fail(StepValidate, errors.New("the config gives the interface no address"))
	}
	// The node's own address for the resolver and the mesh firewall: its
	// IPv4 one, the IPv6 one on an IPv6-only node; self6 is the IPv6 one
	// beside an IPv4 one, where the resolver listens too.
	self, self6 := addrs[0].Addr(), netip.Addr{}
	if len(addrs) > 1 {
		self6 = addrs[1].Addr()
	}
	dev, err := wg.Desired(cfg, e.d.Key)
	if err != nil {
		return fail(StepValidate, err)
	}
	want, err := routes.Desired(cfg)
	if err != nil {
		return fail(StepValidate, err)
	}
	var rules *policy.Ruleset
	if cfg.Policy != nil {
		var local policy.Local // the node's own addresses, of both families (M8)
		for _, a := range addrs {
			if a.Addr().Is4() {
				local.Self = a.Addr()
			} else {
				local.Self6 = a.Addr()
			}
		}
		if cfg.Containers != nil {
			local.Containers, _ = netip.ParsePrefix(cfg.Containers.Subnet) // validated above
			local.Containers6, _ = netip.ParsePrefix(cfg.Containers.Subnet6)
		}
		if rules, err = policy.Compile(*cfg.Policy, local, e.d.Now()); err != nil {
			return fail(StepValidate, err)
		}
		res.PolicyNext = rules.Next
	}

	// 2-6. Interface, address, the mesh firewall, WireGuard, routes. The mesh
	// firewall's table matches addresses, not the interface, so it can be in
	// the kernel before the first peer it filters; it waits for the interface
	// step, which stops the apply where the interface is not the agent's.
	steps := []struct {
		name string
		run  func() (int, error)
	}{
		{StepInterface, func() (int, error) { return wg.SyncLink(e.d.Host, e.d.Iface, cfg.Interface.MTU) }},
		{StepAddress, func() (int, error) { return wg.SyncAddrs(e.d.Host, e.d.Iface, addrs) }},
		{StepPolicy, func() (int, error) { return e.enforce(rules) }},
		{StepPeers, func() (int, error) {
			e.keepEndpoints(cfg, &dev)
			e.asks = askings(cfg)
			return wg.SyncDevice(e.d.Host, e.d.Iface, dev)
		}},
		{StepRoutes, func() (int, error) { return routes.Sync(e.d.Routes, e.d.Iface, want) }},
	}
	for _, s := range steps {
		n, err := s.run()
		res.Changes += n
		if err != nil {
			return fail(s.name, err)
		}
	}

	// 7. Exit mode: the policy rules and the mark table follow the config, so
	// exit off (every server's case) removes what a previous config left.
	// Where the platform has no policy routing (Windows), the host does it.
	// The exit carries IPv6 when its peer has ::/0 (M8; never on a host
	// without IPv6, forHost took it away).
	exitOn := cfg.Exit != nil && cfg.Exit.Via != ""
	via6 := exitOn && slices.ContainsFunc(cfg.Peers, func(p proto.Peer) bool {
		return p.Name == cfg.Exit.Via && slices.Contains(p.AllowedIPs, "::/0")
	})
	// Another mesh's agent carrying the host's internet (amendment A49)
	// leaves the tunnel up and this exit off.
	taken := func(err error) {
		exitOn = false
		res.Degraded = append(res.Degraded, StepExit)
		res.Errors = append(res.Errors, err.Error())
		e.d.Log.Warn("exit mode is off", "err", err)
	}
	switch router, ok := e.d.Host.(wg.ExitRouter); {
	case e.d.Exit != nil:
		n, err := exitmode.Sync(e.d.Exit, e.d.Slot, e.d.Iface, exitOn, via6)
		res.Changes += n
		e.markTable(err)
		switch {
		case errors.Is(err, exitmode.ErrIPv6Unguarded):
			// IPv4 is in place; only the host's IPv6 is not (amendment A45).
			res.Degraded = append(res.Degraded, StepExit)
			res.Errors = append(res.Errors, err.Error())
			e.d.Log.Warn("exit mode carries IPv4 only", "err", err)
		case errors.Is(err, exitmode.ErrExitTaken):
			taken(err)
		case errors.Is(err, exitmode.ErrMarkTable):
			// Exit mode is as the config has it; markTable logged the rest.
		case err != nil:
			return fail(StepExit, err)
		}
	case ok:
		n, err := router.SetExit(e.d.Iface, exitOn, e.direct(cfg))
		res.Changes += n
		switch {
		case errors.Is(err, exitmode.ErrExitTaken):
			taken(err)
		case err != nil:
			return fail(StepExit, err)
		}
	case exitOn:
		return fail(StepExit, fmt.Errorf("exit via %q was requested, but this agent has no policy routing; turn it off with `meshctl exit off`", cfg.Exit.Via))
	}

	// 8. The planner asks for sysctls only when the node relays or exits,
	// so a failure here would break the mesh: fatal.
	if len(cfg.Sysctl) > 0 {
		n, err := e.d.Sysctl.Apply(cfg.Sysctl)
		res.Changes += n
		if err != nil {
			return fail(StepSysctl, err)
		}
	}

	// 9. Firewall: optional.
	firewallFailed := false
	if e.d.Firewall != nil {
		n, err := e.d.Firewall.Apply(ctx, cfg.Firewall)
		res.Changes += n
		if err != nil {
			firewallFailed = true
			res.Degraded = append(res.Degraded, StepFirewall)
			res.Errors = append(res.Errors, err.Error())
			e.d.Log.Warn("firewall step failed; the tunnel stays up", "err", err)
		}
	}
	// A config without a policy takes the table away -- after firewalld has
	// closed the mesh zone again, and not when it could not (the firewall is
	// degraded already): a stale table filtering is safer than an open zone
	// with none, and the next apply tries again.
	if rules == nil && e.d.MeshFirewall != nil && !firewallFailed {
		n, err := e.d.MeshFirewall.Sync(nil)
		res.Changes += n
		if err != nil {
			res.Degraded = append(res.Degraded, StepPolicy)
			res.Errors = append(res.Errors, err.Error())
			e.d.Log.Warn("mesh firewall not removed", "err", err)
		}
	}
	// 10. The container network: optional, and before DNS, whose resolver
	// answers the containers on their gateway address. Without IPv6 policy
	// routing its IPv4 side is up all the same.
	var also netip.Addr
	switch {
	case e.d.Containers != nil:
		n, err := containers.Sync(e.d.Containers, e.d.Sysctl, cfg.Containers, e.d.Slot, e.d.Iface, proxied(cfg, addrs, e.names6))
		res.Changes += n
		if err != nil {
			res.Degraded = append(res.Degraded, StepContainers)
			res.Errors = append(res.Errors, err.Error())
			e.d.Log.Warn("containers step failed; the tunnel stays up", "err", err)
		}
		if cfg.Containers != nil && (err == nil || errors.Is(err, containers.ErrIPv6Unrouted)) {
			also, _ = netip.ParseAddr(cfg.Containers.Gateway) // validated in step 1
		}
	case cfg.Containers != nil:
		res.Degraded = append(res.Degraded, StepContainers)
		res.Errors = append(res.Errors, "containers: this agent manages no container network; the mesh reaches the node, not its containers")
	}
	// 11. DNS: optional. The resolver binds the address step 3 put on the
	// interface, and the containers' gateway.
	if e.d.DNS != nil {
		state, n, err := e.d.DNS.Apply(ctx, dns.Want{Iface: e.d.Iface, IP: self, IP6: self6, Also: also, Config: cfg.DNS, Exit: exitOn,
			Off: e.dnsOff})
		res.Changes += n
		res.DNS = state
		if err != nil {
			res.Degraded = append(res.Degraded, StepDNS)
			res.Errors = append(res.Errors, err.Error())
			e.d.Log.Warn("dns step failed; the tunnel stays up", "err", err)
		}
	}
	// 12. A hub's TCP fallback (amendment A57): optional, as its spokes
	// still reach it over UDP where UDP passes. It hands what comes in to
	// WireGuard on 127.0.0.1 (validated: a tcp_port comes with a
	// listen_port).
	switch {
	case e.d.TCPServer != nil:
		var w relay.ServerWant
		if cfg.Interface.TCPPort != 0 {
			w = relay.ServerWant{Port: uint16(cfg.Interface.TCPPort), Target: netip.AddrPortFrom(loopback, uint16(*cfg.Interface.ListenPort))}
		}
		n, err := e.d.TCPServer.Apply(w)
		res.Changes += n
		if err != nil {
			res.Degraded = append(res.Degraded, StepTCP)
			res.Errors = append(res.Errors, err.Error())
			e.d.Log.Warn("tcp fallback step failed; spokes reach the hub over UDP only", "err", err)
		}
	case cfg.Interface.TCPPort != 0:
		res.Degraded = append(res.Degraded, StepTCP)
		res.Errors = append(res.Errors, "tcp: this agent runs no TCP fallback; spokes reach the hub over UDP only")
	}
	return res, nil
}

// enforce is the mesh firewall's step: it puts rules' table in the kernel,
// and is fatal, so a server never gets the peers of a config whose policy it
// does not enforce (amendment A66). When it fails, the table that was there
// goes on filtering the peers it was made for; with none known to be there
// (policy.ErrNoTable) nothing would filter what the node relays, so its
// peers are taken off the interface, or the interface goes when they cannot
// be: the node is out of the mesh until an apply succeeds. nil rules leave
// the table to the end of the firewall step. The caller holds mu.
func (e *Engine) enforce(rules *policy.Ruleset) (int, error) {
	switch {
	case rules == nil:
		return 0, nil
	case e.d.MeshFirewall == nil:
		return 0, errors.New("this node enforces no mesh firewall, but its config has a policy (only hubs do)")
	}
	n, err := e.d.MeshFirewall.Sync(rules)
	if !errors.Is(err, policy.ErrNoTable) {
		return n, err
	}
	iface := e.d.Iface
	e.dial, e.left, e.asks = map[wg.Key]*dialing{}, map[wg.Key]*tcpLeft{}, nil // nobody is dialled or asked
	_, peersErr := e.dropPeers()
	if peersErr == nil {
		return n, fmt.Errorf("%w, so %s has no peers until there is one", err, iface)
	}
	if linkErr := e.d.Host.DeleteLink(iface); linkErr != nil {
		return n, fmt.Errorf("%w, and this node may relay mesh traffic unfiltered: its peers could not be taken off %s (%w), nor could %s be removed (%w); "+
			"remove it by hand (`ip link del %s`)", err, iface, peersErr, iface, linkErr, iface)
	}
	return n, fmt.Errorf("%w, so %s was removed, as its peers could not be taken off it (%w)", err, iface, peersErr)
}

// markTable logs that exit mode is as the config has it without its mark
// table as it should be (exitmode.ErrMarkTable, amendment A67): once, until an
// apply finds that over. The caller holds mu.
func (e *Engine) markTable(err error) {
	unmarked := errors.Is(err, exitmode.ErrMarkTable)
	if unmarked && !e.unmarked {
		e.d.Log.Warn("exit mode is as the config has it, but not its mark table", "err", err)
	}
	e.unmarked = unmarked
}

// forHost is cfg as this host can carry it (M8). A host that can use IPv6
// carries all of it; one that cannot gets it without the IPv6 side -- the
// interface's IPv6 address, every IPv6 route and endpoint (a server's IPv4
// fallback endpoint takes the place of its IPv6 one), the IPv6 sysctls,
// the exit's IPv6 masquerade and the containers' IPv6 -- unless the node is
// IPv6 only, which such a host cannot run at all. cfg itself is left as it
// was.
func forHost(cfg proto.NodeConfig, ipv6 bool) (proto.NodeConfig, error) {
	switch {
	case ipv6:
		return cfg, nil
	case cfg.Interface.Address == "":
		return cfg, errors.New("this host cannot use IPv6 (net.ipv6.conf.all or .default.disable_ipv6 is 1, or the kernel has no IPv6), " +
			"and the node is IPv6 only: turn IPv6 on, or give the node IPv4 (`meshctl node set <name> --family dual`)")
	}
	v6 := func(s string) bool {
		ap, err := netip.ParseAddrPort(s)
		return err == nil && ap.Addr().Is6()
	}
	cfg.Interface.Address6 = ""
	peers := make([]proto.Peer, 0, len(cfg.Peers))
	for _, p := range cfg.Peers {
		p.AllowedIPs = slices.DeleteFunc(slices.Clone(p.AllowedIPs), func(s string) bool {
			pf, err := netip.ParsePrefix(s)
			return err == nil && pf.Addr().Is6()
		})
		if v6(p.Endpoint) {
			p.Endpoint = p.Fallback // the IPv4 one, or none
		}
		if p.Endpoint == "" {
			p.TCPPort = 0 // the TCP fallback dials the endpoint's address
		}
		p.Fallback = "" // the other family's: IPv6 now, or taken
		peers = append(peers, p)
	}
	cfg.Peers = peers
	cfg.Sysctl = slices.DeleteFunc(slices.Clone(cfg.Sysctl), func(s proto.Sysctl) bool { return strings.HasPrefix(s.Key, "net.ipv6.") })
	if cfg.Firewall != nil {
		fw := *cfg.Firewall
		fw.Exit6 = ""
		cfg.Firewall = &fw
	}
	if cfg.Containers != nil {
		k := *cfg.Containers
		k.Subnet6, k.Network6, k.Range6, k.Bridge6, k.Gateway6 = "", "", "", "", ""
		cfg.Containers = &k
	}
	return cfg, nil
}

// proxied is what the containers' side of the node answers neighbour
// discovery for (M8): the node's own IPv6 mesh address, every single IPv6
// address it routes over the tunnel and the mesh's containers' (names6),
// sorted.
func proxied(cfg proto.NodeConfig, addrs []netip.Prefix, names6 []netip.Addr) []netip.Addr {
	out := slices.Clone(names6)
	for _, a := range addrs {
		if a.Addr().Is6() {
			out = append(out, a.Addr())
		}
	}
	for _, p := range cfg.Peers {
		for _, s := range p.AllowedIPs {
			if pf, err := netip.ParsePrefix(s); err == nil && pf.Addr().Is6() && pf.IsSingleIP() {
				out = append(out, pf.Addr())
			}
		}
	}
	slices.SortFunc(out, netip.Addr.Compare)
	return slices.Compact(out)
}

// direct are the addresses that must leave the host past the tunnel while
// exit mode is on (amendment A62): every endpoint a peer may be dialled on --
// the TCP fallback has the endpoint's address -- and the control plane's,
// sorted.
func (e *Engine) direct(cfg proto.NodeConfig) []netip.Addr {
	var out []netip.Addr
	for _, p := range cfg.Peers {
		for _, s := range []string{p.Endpoint, p.Fallback} {
			if ap, err := netip.ParseAddrPort(s); err == nil {
				out = append(out, ap.Addr().Unmap())
			}
		}
	}
	if e.d.Server != nil {
		out = append(out, e.d.Server()...)
	}
	slices.SortFunc(out, netip.Addr.Compare)
	return slices.Compact(out)
}

// keepEndpoints keeps each dialling peer on the way Failover chose: the
// device dials a peer's fallback, or its TCP fallback's tunnel, while
// Failover has it there, until a config gives the peer other ways. Only a
// peer the node keeps alive (a spoke's hubs, a hub's other hubs: amendment
// A59) is followed: the hub learns the node's new address from the node's
// own packets. The caller holds mu.
func (e *Engine) keepEndpoints(cfg proto.NodeConfig, dev *wg.Device) {
	now, seen := e.d.Now(), map[wg.Key]bool{}
	e.hubKeepalive, e.udpRetry = cfg.HubKeepalive, time.Duration(cfg.UDPRetry)*time.Minute
	for _, p := range cfg.Peers {
		k, err := wg.ParseKey(p.PublicKey)
		primary, perr := netip.ParseAddrPort(p.Endpoint)
		if err != nil || perr != nil || p.Keepalive == 0 {
			continue
		}
		ways := []netip.AddrPort{primary}
		if fallback, err := netip.ParseAddrPort(p.Fallback); err == nil {
			ways = append(ways, fallback)
		}
		tcp := p.TCPPort != 0 && e.d.TCPClient != nil
		if tcp {
			ways = append(ways, netip.AddrPortFrom(primary.Addr(), uint16(p.TCPPort)))
		}
		seen[k] = true
		d := e.dial[k]
		if d == nil || d.tcp != tcp || !slices.Equal(d.ways, ways) {
			e.moving(k, d, false, now)
			d = &dialing{name: p.Name, ways: ways, tcp: tcp, since: now}
			e.dial[k] = d
		}
		exit := cfg.Exit != nil && cfg.Exit.Via == p.Name
		if exit && !d.exit {
			d.silent = false // its silence costs more now: hearing says it again, as the exit's
		}
		d.keepalive, d.exit = p.Keepalive, exit
		if d.at == 0 {
			continue
		}
		for i := range dev.Peers {
			if dev.Peers[i].PublicKey == k {
				dev.Peers[i].Endpoint = d.endpoint()
			}
		}
	}
	for k, d := range e.dial {
		if !seen[k] {
			e.moving(k, d, false, now)
			delete(e.dial, k)
		}
	}
}

// Failover moves each dialled hub that is dead on its way (the constants
// above) to its next one (M8, amendment A57): a spoke whose IPv4 path to a
// hub is broken tries the hub's IPv6 endpoint, then WireGuard over TLS,
// and back. It samples the peers' received bytes and keeps the TCP
// fallback's tunnels, so the agent calls it at every heartbeat. It returns
// what it moved, "<peer> to <endpoint>" ("/tcp" after the TCP fallback's,
// " (UDP retry)" after an endpoint tried again), sorted, and with it what
// failed: a tunnel that did not open leaves its peer on its endpoint. A hub
// it has no other way to is only watched (hearing).
func (e *Engine) Failover() ([]string, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if len(e.dial) == 0 {
		_, err := e.carry(nil, 0) // closes the tunnels an earlier config had
		return nil, err
	}
	dev, stats, err := e.d.Host.Device(e.d.Iface)
	if err != nil {
		return nil, err
	}
	now := e.d.Now()
	e.sample(stats, now)
	lost := map[string]bool{}
	if e.d.TCPClient != nil {
		for _, t := range e.d.TCPClient.Tunnels() {
			lost[t.Peer] = t.Lost > 0
		}
	}
	next, retry := make(map[wg.Key]int, len(e.dial)), map[wg.Key]bool{}
	for k, d := range e.dial {
		last := e.rx[k].at
		if last.Before(d.since) {
			last = d.since
		}
		dead := now.Sub(last) >= e.deadAfter(d)
		if len(d.ways) == 1 {
			e.hearing(d, dead)
		}
		switch {
		case d.isTCP(d.at) && lost[k.String()]:
			next[k] = 0
		case d.isTCP(d.at) && d.retryNow:
			next[k], retry[k] = 0, true
		case dead && d.retry && d.at == 0:
			next[k] = len(d.ways) - 1 // UDP is still blocked: TCP again
		case dead:
			next[k] = (d.at + 1) % len(d.ways)
		case d.isTCP(d.at) && e.udpRetry > 0 && now.Sub(d.since) >= e.udpRetry:
			next[k], retry[k] = 0, true
		default:
			next[k] = d.at // it sends on this way, or has not had the time to
		}
	}
	local, err := e.carry(next, uint16(dev.ListenPort))
	type move struct {
		k     wg.Key
		d     *dialing
		at    int
		ep    netip.AddrPort
		retry bool
	}
	var (
		c       wg.Change
		moves   []move
		moved   []string
		changed []string
	)
	for k, d := range e.dial {
		at := next[k]
		ep := d.ways[at]
		if d.isTCP(at) {
			if l, ok := local[k.String()]; ok {
				ep = l
			} else {
				at, ep = 0, d.ways[0] // its tunnel did not open: err says why
			}
		}
		if at == d.at && ep == d.endpoint() {
			continue
		}
		c.Peers = append(c.Peers, wg.PeerChange{PublicKey: k, Endpoint: &ep})
		moves, changed = append(moves, move{k, d, at, ep, retry[k]}), append(changed, d.name+" to "+d.way(at))
		switch {
		case retry[k]:
			moved = append(moved, d.name+" to "+d.way(at)+" (UDP retry)")
		case at != d.at:
			moved = append(moved, d.name+" to "+d.way(at))
		}
	}
	if len(moves) == 0 {
		return nil, err
	}
	slices.Sort(moved)
	slices.Sort(changed)
	if cerr := e.d.Host.Configure(e.d.Iface, c); cerr != nil {
		return nil, errors.Join(err, fmt.Errorf("dial %s: %w", strings.Join(changed, ", "), cerr))
	}
	for _, m := range moves {
		e.moving(m.k, m.d, m.d.isTCP(m.at), now)
		m.d.at, m.d.since, m.d.local, m.d.retry, m.d.retryNow = m.at, now, netip.AddrPort{}, m.retry, false
		if m.d.isTCP(m.at) {
			m.d.local = m.ep
		}
	}
	return moved, err
}

// hearing logs that d, a hub with one way, is dead, and that it is heard
// again: each once, when it changes. There is no move to log for it, and the
// mesh, or with the exit the internet, is gone meanwhile. The caller holds
// mu.
func (e *Engine) hearing(d *dialing, dead bool) {
	if dead == d.silent {
		return
	}
	d.silent = dead
	log := e.d.Log.With("hub", d.name, "endpoint", d.ways[0].String(), "exit", d.exit)
	switch {
	case !dead:
		log.Info("a hub that was silent is heard again")
	case d.exit:
		log.Warn("the exit hub is silent and there is no other way to reach it: this node has no internet until it answers, " +
			"or until another exit or none is chosen (`meshctl exit <hub>`, `meshctl exit off`)")
	default:
		log.Warn("a hub is silent and there is no other way to reach it")
	}
}

// RetryUDP has each named hub that the node reaches over its TCP fallback
// dialled on its endpoint at the next Failover (amendment A60), and returns
// those it names, sorted.
func (e *Engine) RetryUDP(hubs []string) []string {
	e.mu.Lock()
	defer e.mu.Unlock()
	var out []string
	for _, d := range e.dial {
		if d.isTCP(d.at) && slices.Contains(hubs, d.name) {
			d.retryNow = true
			out = append(out, d.name)
		}
	}
	slices.Sort(out)
	return out
}

// moving keeps peer k's tcpLeft as d leaves its way at now: on to the TCP
// fallback (toTCP) the peer has none, off it one, and on to another way it
// proves that one afresh. A nil d is a peer the node did not dial. The
// caller holds mu.
func (e *Engine) moving(k wg.Key, d *dialing, toTCP bool, now time.Time) {
	switch l := e.left[k]; {
	case toTCP:
		delete(e.left, k)
	case d != nil && d.isTCP(d.at):
		e.left[k] = &tcpLeft{remote: d.ways[d.at], since: now}
	case l != nil:
		l.since, l.heard = now, time.Time{}
	}
}

// stillTCP is where the node's status has peer k while it proves UDP after
// leaving the TCP fallback (tcpLeft), and whether it does. The caller holds
// mu and has sampled.
func (e *Engine) stillTCP(k wg.Key) (netip.AddrPort, bool) {
	l := e.left[k]
	if l == nil {
		return netip.AddrPort{}, false
	}
	gap := time.Duration(cmp.Or(e.hubKeepalive, proto.DefaultKeepalive)) * time.Second / 2
	if !l.heard.IsZero() && e.rx[k].at.Sub(l.heard) >= gap {
		delete(e.left, k) // UDP carries it
		return netip.AddrPort{}, false
	}
	return l.remote, true
}

// carry keeps the TCP fallback's tunnel of each peer that is on it at
// next, to WireGuard's listen port, and closes the others; it returns each
// tunnel's socket by peer. The caller holds mu.
func (e *Engine) carry(next map[wg.Key]int, port uint16) (map[string]netip.AddrPort, error) {
	if e.d.TCPClient == nil {
		return nil, nil
	}
	var routes []relay.Route
	for k, d := range e.dial {
		if at, ok := next[k]; ok && d.isTCP(at) {
			routes = append(routes, relay.Route{Peer: k.String(), Name: d.name, Remote: d.ways[at], WGPort: port})
		}
	}
	slices.SortFunc(routes, func(a, b relay.Route) int { return strings.Compare(a.Peer, b.Peer) })
	local, _, err := e.d.TCPClient.Apply(routes)
	return local, err
}

// deadAfter is how long d may send nothing before it is dead (the constants
// above). The caller holds mu.
func (e *Engine) deadAfter(d *dialing) time.Duration {
	if e.hubKeepalive <= 0 {
		return legacyDeadAfter
	}
	return 2*time.Duration(max(e.hubKeepalive, d.keepalive))*time.Second - heartbeatSlack
}

// sample reads the peers' received bytes: a count that changed since the
// last sample means a packet came in between (one that fell, as a device
// made again starts from zero, too). The caller holds mu.
func (e *Engine) sample(stats []wg.PeerStats, now time.Time) {
	rx := make(map[wg.Key]rxSeen, len(stats))
	for _, s := range stats {
		seen, ok := e.rx[s.PublicKey]
		if ok && s.RxBytes != seen.bytes && s.RxBytes > 0 {
			seen.at = now
			if l := e.left[s.PublicKey]; l != nil && l.heard.IsZero() && now.After(l.since) {
				l.heard = now
			}
		}
		seen.bytes = s.RxBytes
		rx[s.PublicKey] = seen
	}
	e.rx = rx
}

// SetMeshNames takes the mesh view's container names (M8): the containers'
// side of the node answers neighbour discovery for their IPv6 addresses
// too, from the next apply on. It reports whether those addresses changed.
func (e *Engine) SetMeshNames(ns []proto.MeshName) bool {
	var addrs []netip.Addr
	for _, n := range ns {
		if a, err := netip.ParseAddr(n.IP); err == nil && a.Is6() {
			addrs = append(addrs, a)
		}
	}
	slices.SortFunc(addrs, netip.Addr.Compare)
	addrs = slices.Compact(addrs)
	e.mu.Lock()
	defer e.mu.Unlock()
	if slices.Equal(addrs, e.names6) {
		return false
	}
	e.names6 = addrs
	return true
}

// SetDNSOff records the node's own `meshctl dns on|off`; the next apply
// acts on it.
func (e *Engine) SetDNSOff(off bool) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.dnsOff = off
}

// Reassert applies cfg again after the steps that remember the host forget
// what they saw, so whatever changed underneath the agent since the last
// apply is put back. Changes counts what it put back.
func (e *Engine) Reassert(ctx context.Context, cfg proto.NodeConfig) (Result, error) {
	e.mu.Lock()
	for _, step := range []any{e.d.Firewall, e.d.DNS} {
		if r, ok := step.(Rechecker); ok {
			r.Recheck()
		}
	}
	e.mu.Unlock()
	return e.Apply(ctx, cfg)
}

// Restart drops every peer's session, then applies cfg as Reassert does:
// each peer is added back with no state, so every tunnel handshakes anew,
// and the firewall and DNS steps look at the host again (the local UI's
// "restart tunnel"). The interface, its address and routes stay up.
func (e *Engine) Restart(ctx context.Context, cfg proto.NodeConfig) (Result, error) {
	e.mu.Lock()
	dropped, err := e.dropPeers()
	e.mu.Unlock()
	if err != nil {
		return Result{}, &StepError{Step: StepPeers, Err: fmt.Errorf("drop the peers to restart the tunnel: %w", err)}
	}
	res, err := e.Reassert(ctx, cfg)
	res.Changes += dropped
	return res, err
}

// dropPeers removes every peer of an interface that is ours. The caller
// holds mu.
func (e *Engine) dropPeers() (int, error) {
	l, err := e.d.Host.Link(e.d.Iface)
	if err != nil || !l.Exists || !l.Ours {
		return 0, err // Reassert creates it, or refuses a foreign one
	}
	dev, _, err := e.d.Host.Device(e.d.Iface)
	if err != nil {
		return 0, err
	}
	var c wg.Change
	for _, p := range dev.Peers {
		c.Peers = append(c.Peers, wg.PeerChange{PublicKey: p.PublicKey, Remove: true})
	}
	if len(c.Peers) == 0 {
		return 0, nil
	}
	return len(c.Peers), e.d.Host.Configure(e.d.Iface, c)
}

// Close stops what the steps run beside the interface (the resolver, the
// TCP fallback), when the agent stops. What the steps made on the host stays,
// exit mode's rules and with them its mark table: a kernel tunnel carries on
// without the agent, and the next apply finds both.
func (e *Engine) Close(ctx context.Context) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.d.DNS != nil {
		e.d.DNS.Close(ctx, e.d.Iface)
	}
	e.closeTCP()
}

// closeTCP closes the TCP fallback's listener and tunnels. The caller
// holds mu.
func (e *Engine) closeTCP() {
	if e.d.TCPServer != nil {
		e.d.TCPServer.Close()
	}
	if e.d.TCPClient != nil {
		e.d.TCPClient.Close()
	}
}

// Teardown takes off the host what the steps made for the slot (amendment
// A50), in the reverse order of an apply: the TCP fallback, the DNS
// registration, the container network, firewalld's zone, policies and
// rules, the mesh firewall's table, exit mode with its mark table, the
// routes and the interface. Sysctls stay, as a stop leaves them. Every step is
// tried and the failures are joined; a host the agent never applied to is
// left as it is, and so is an interface of that name the agent did not make,
// with its DNS and routes.
// cfg is the last config applied, if one is known: it says whether the
// container network is the agent's own namespace and where its IPv6 drops
// are. It returns how many changes it made.
func (e *Engine) Teardown(ctx context.Context, cfg *proto.NodeConfig) (int, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	n := 0
	var errs []error
	step := func(name string, c int, err error) {
		n += c
		if err != nil {
			errs = append(errs, &StepError{Step: name, Err: err})
		}
	}
	e.closeTCP()
	l, err := e.d.Host.Link(e.d.Iface)
	step(StepInterface, 0, err)
	ours := err == nil && l.Exists && l.Ours
	foreign := err != nil || l.Exists && !l.Ours
	if e.d.DNS != nil && !foreign {
		c, err := e.d.DNS.Revert(ctx, e.d.Iface)
		step(StepDNS, c, err)
	}
	if e.d.Containers != nil {
		var k *proto.Containers
		if cfg != nil {
			k = cfg.Containers
		}
		c, err := containers.Remove(e.d.Containers, e.d.Slot, k)
		step(StepContainers, c, err)
	}
	// firewalld lets go of the mesh before its filter goes, as in an apply.
	if e.d.Firewall != nil {
		c, err := e.d.Firewall.Remove(ctx)
		step(StepFirewall, c, err)
	}
	if e.d.MeshFirewall != nil {
		c, err := e.d.MeshFirewall.Sync(nil)
		step(StepPolicy, c, err)
	}
	switch router, ok := e.d.Host.(wg.ExitRouter); {
	case e.d.Exit != nil:
		c, err := exitmode.Sync(e.d.Exit, e.d.Slot, e.d.Iface, false, false)
		step(StepExit, c, err)
	case ok && !foreign:
		// Also without the interface: an agent that was killed took it along
		// but not its routes past the tunnel (amendment A62).
		c, err := router.SetExit(e.d.Iface, false, nil)
		step(StepExit, c, err)
	}
	if ours {
		c, err := routes.Sync(e.d.Routes, e.d.Iface, nil)
		step(StepRoutes, c, err)
		err = e.d.Host.DeleteLink(e.d.Iface)
		if err == nil {
			n++
		}
		step(StepInterface, 0, err)
	}
	e.dial, e.left, e.names6 = map[wg.Key]*dialing{}, map[wg.Key]*tcpLeft{}, nil
	e.asks, e.asked = nil, map[wg.Key]time.Time{}
	return n, errors.Join(errs...)
}

// Stats returns the runtime state of the peers, named after cfg's peers.
// Peers the config does not know are omitted.
func (e *Engine) Stats(cfg proto.NodeConfig) ([]proto.PeerStatus, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.stats(cfg)
}

// ErrBusy is TryStats while an apply runs.
var ErrBusy = errors.New("an apply is running")

// TryStats is Stats without waiting for an apply that is running.
func (e *Engine) TryStats(cfg proto.NodeConfig) ([]proto.PeerStatus, error) {
	if !e.mu.TryLock() {
		return nil, ErrBusy
	}
	defer e.mu.Unlock()
	return e.stats(cfg)
}

// stats is Stats; the caller holds mu.
func (e *Engine) stats(cfg proto.NodeConfig) ([]proto.PeerStatus, error) {
	_, stats, err := e.d.Host.Device(e.d.Iface)
	if err != nil {
		return nil, err
	}
	now := e.d.Now()
	e.sample(stats, now)
	var spokes map[netip.AddrPort]netip.AddrPort
	if e.d.TCPServer != nil {
		spokes = e.d.TCPServer.Spokes()
	}
	names := map[wg.Key]string{}
	for _, p := range cfg.Peers {
		if k, err := wg.ParseKey(p.PublicKey); err == nil {
			names[k] = p.Name
		}
	}
	out := []proto.PeerStatus{}
	for _, s := range stats {
		name, ok := names[s.PublicKey]
		if !ok {
			continue
		}
		ps := proto.PeerStatus{Name: name, RxBytes: s.RxBytes, TxBytes: s.TxBytes}
		if !s.LastHandshake.IsZero() && s.LastHandshake.After(time.Unix(0, 0)) {
			ps.LastHandshake = s.LastHandshake.Unix()
		}
		if s.Endpoint.IsValid() {
			ps.Endpoint = s.Endpoint.String()
		}
		// On the TCP fallback, the far end's TCP address (amendment A57), and
		// so after it left it until UDP shows it carries the peer (tcpLeft).
		switch d, spoke := e.dial[s.PublicKey], spokes[netip.AddrPortFrom(s.Endpoint.Addr().Unmap(), s.Endpoint.Port())]; {
		case d != nil && d.isTCP(d.at):
			ps.Endpoint, ps.Transport = d.ways[d.at].String(), proto.TransportTCP
		case spoke.IsValid():
			ps.Endpoint, ps.Transport = spoke.String(), proto.TransportTCP
			e.left[s.PublicKey] = &tcpLeft{remote: spoke, since: now}
		default:
			if remote, ok := e.stillTCP(s.PublicKey); ok {
				ps.Endpoint, ps.Transport = remote.String(), proto.TransportTCP
			}
		}
		if at := e.rx[s.PublicKey].at; !at.IsZero() {
			age := max(int64(now.Sub(at)/time.Second), 0)
			ps.RxAge = &age
		}
		out = append(out, ps)
	}
	return out, nil
}

// IsStepError reports whether err is a fatal step failure and which step.
func IsStepError(err error) (string, bool) {
	var se *StepError
	if errors.As(err, &se) {
		return se.Step, true
	}
	return "", false
}
