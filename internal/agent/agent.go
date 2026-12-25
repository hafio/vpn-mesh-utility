// Package agent is `meshctl agent`: join (spec S6.1) and run (S6.3).
//
// Run applies the cached config at boot without asking the server, and again
// every few seconds while that fails (startLoop), then follows the server: an
// SSE stream pushes new versions, a 60 s poll covers a proxy that drops the
// stream (amendment A16), and a heartbeat every 20 s and after each apply
// looks after the ways to the hubs, whether or not the server can be
// reached, and reports status. Applies are serialised by the engine; the
// sync worker coalesces triggers, so a burst of events costs one fetch. A
// config that fails to apply is followed at once by the one before it
// (notApplied); on a server node every pushed change that applied goes
// through safe apply (safeapply.go).
// Every 5 minutes the drift check applies the config on the interface again,
// after the steps that remember the host look again, so a change made
// underneath the agent (a firewall rule removed, wg0 moved to another zone,
// a route deleted) is put back. The mesh view for the local UI is fetched
// at start, every 5 minutes, when the server says it changed, after every
// new config and when asked for, and cached in mesh.json so it stays
// readable while the server is down; the containers' names in it are what
// the resolver answers (amendment A38). Where the containers are on the
// mesh, the agent reports what the container runtime calls them
// (names.go). On a server whose mesh firewall has schedules, the config is
// applied again whenever one starts or ends (scheduleLoop).
package agent

import (
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"math/rand/v2"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/hafio/vpn-mesh-utility/internal/agent/apply"
	"github.com/hafio/vpn-mesh-utility/internal/agent/client"
	"github.com/hafio/vpn-mesh-utility/internal/agent/containers"
	"github.com/hafio/vpn-mesh-utility/internal/agent/ctrldial"
	"github.com/hafio/vpn-mesh-utility/internal/agent/dns"
	"github.com/hafio/vpn-mesh-utility/internal/agent/execrun"
	"github.com/hafio/vpn-mesh-utility/internal/agent/exitmode"
	"github.com/hafio/vpn-mesh-utility/internal/agent/firewall"
	"github.com/hafio/vpn-mesh-utility/internal/agent/hostid"
	"github.com/hafio/vpn-mesh-utility/internal/agent/localapi"
	"github.com/hafio/vpn-mesh-utility/internal/agent/localui"
	"github.com/hafio/vpn-mesh-utility/internal/agent/names"
	"github.com/hafio/vpn-mesh-utility/internal/agent/policy"
	"github.com/hafio/vpn-mesh-utility/internal/agent/probe"
	"github.com/hafio/vpn-mesh-utility/internal/agent/relay"
	"github.com/hafio/vpn-mesh-utility/internal/agent/routes"
	"github.com/hafio/vpn-mesh-utility/internal/agent/state"
	"github.com/hafio/vpn-mesh-utility/internal/agent/sysctl"
	"github.com/hafio/vpn-mesh-utility/internal/agent/wg"
	"github.com/hafio/vpn-mesh-utility/internal/proto"
)

// Interface is the first mesh's interface (spec S7.1); the agent of a
// mesh in another slot uses its slot's (proto.Slot.Interface).
const Interface = "wg0"

// UIAuto is the local UI's default address (`agent run --ui-listen
// auto`): 127.0.0.1 on the mesh's slot's port (proto.Slot.UIPort), so the
// agents of several meshes on one host each have one (amendment A49).
const UIAuto = "auto"

// Timing defaults (spec S6.3, amendment A16).
const (
	defaultPoll       = 60 * time.Second
	defaultStatus     = 20 * time.Second
	defaultBackoffMin = time.Second
	defaultBackoffMax = 60 * time.Second
	// retryFailed is how long a config the server sent that failed to apply
	// is left alone before the same version is tried again (a newer one is
	// tried at once).
	retryFailed = 5 * time.Minute
	// startRetryMax is the longest wait between two tries of the cached
	// config that failed to apply at start (startLoop).
	startRetryMax = 15 * time.Second
	// controlDialTimeout bounds one plain dial of the control plane, as
	// http.DefaultTransport does.
	controlDialTimeout = 30 * time.Second
	// defaultSafeTick is how often safe apply's window is checked.
	defaultSafeTick = time.Second
	// defaultReassert is how often the drift check runs.
	defaultReassert = 5 * time.Minute
	// defaultMeshEvery is how often the cached mesh view is refreshed.
	defaultMeshEvery = 5 * time.Minute
	// defaultNamesSettle is how long the containers' names wait after a
	// change, so a stack coming up is one report, not one per container.
	defaultNamesSettle = time.Second
	// meshFresh is how long a mesh view is shown before the server is
	// asked again; meshTimeout bounds asking, so a server that is down
	// costs the local UI a few seconds, not the client's 30.
	meshFresh   = 10 * time.Second
	meshTimeout = 5 * time.Second
)

// Deps configure Run. The host seams (Host, Routes, Exit, Sysctl, Firewall,
// DNS, Containers, Transport, TCPServer, TCPClient) default to the real
// thing; tests replace them.
type Deps struct {
	DataDir string
	// Socket is the local API socket.
	Socket string
	// UIListen is the local UI's loopback address (localui.ParseAddr), or
	// UIAuto; empty runs no UI.
	UIListen string
	Version  string
	// Image says the agent runs from `meshctl start`, the image's command
	// (amendment A47), so the node updates with its image (amendment A61).
	Image bool
	// NoFirewall leaves the host firewall alone (the operator manages it).
	NoFirewall bool
	// Backend is the WireGuard backend: auto (the default), kernel or
	// userspace. With Host set it only names what Host stands for in the
	// status report; empty means kernel.
	Backend string
	Log     *slog.Logger
	// Logs is the agent's recent log (a logbuf.Ring that Log also writes
	// to), served to `meshctl logs`; nil serves none.
	Logs localapi.Logs
	Now  func() time.Time
	// RuntimeSocket is the container runtime's API socket, read for the
	// containers' names (amendment A38): RuntimeAuto (or empty) looks in
	// the usual places, RuntimeOff reads none.
	RuntimeSocket string

	Host   wg.Host
	Routes routes.Table
	Exit   exitmode.Policy
	Sysctl apply.Sysctls
	// MeshFirewall enforces a server's policy; nil on a server means the
	// netlink one (amendment A43).
	MeshFirewall apply.MeshFirewall
	Firewall     apply.Firewall
	DNS          apply.DNS
	Containers   containers.Net
	Transport    http.RoundTripper
	// Runtime replaces the container runtime RuntimeSocket names.
	Runtime names.Source
	// TCPServer and TCPClient are a hub's and a spoke's ends of the TCP
	// fallback (amendment A57); the node's role picks the one it runs.
	TCPServer apply.TCPServer
	TCPClient apply.TCPClient
	// Probe sends each address a datagram that has a quiet hub answer
	// (amendment A63): internal/agent/probe on the real host, nothing with
	// Host set.
	Probe func([]netip.Addr)
	// ControlDial dials the control plane (amendment A62): by b's way past
	// the tunnel, or plainly when b is the zero Bypass; nil is a net.Dialer
	// (controlNetDialer).
	ControlDial func(ctx context.Context, b relay.Bypass, network, addr string) (net.Conn, error)
	// ControlLookup resolves the control plane's name before a cached exit
	// takes the host's DNS; nil asks the host's resolver.
	ControlLookup func(ctx context.Context, host string) ([]netip.Addr, error)

	PollEvery   time.Duration
	StatusEvery time.Duration
	BackoffMin  time.Duration
	BackoffMax  time.Duration
	// ConfirmWindow is safe apply's window, SafeTick how often it is
	// checked; zero means 60 s and 1 s.
	ConfirmWindow time.Duration
	SafeTick      time.Duration
	// ReassertEvery is the drift check's period; zero means 5 minutes.
	ReassertEvery time.Duration
	// MeshEvery is how often the mesh view is refreshed; zero means 5
	// minutes.
	MeshEvery time.Duration
	// NamesSettle is how long the names wait for the runtime to settle
	// after a change; zero means 1 s.
	NamesSettle time.Duration
	// MachineIDFile holds the host's machine id (amendment A50); empty
	// reads the platform's (hostid.Read). MachineID replaces the read
	// (tests).
	MachineIDFile string
	MachineID     func() (string, error)
	// HelloRetry is how long a hello answered "wait" waits before it asks
	// again; zero means proto.WaitRetry seconds.
	HelloRetry time.Duration
}

func (d *Deps) defaults() {
	if d.Log == nil {
		d.Log = slog.New(slog.DiscardHandler)
	}
	if d.Backend == "" && d.Host == nil {
		d.Backend = wg.BackendAuto
	}
	if d.Now == nil {
		d.Now = time.Now
	}
	if d.PollEvery <= 0 {
		d.PollEvery = defaultPoll
	}
	if d.StatusEvery <= 0 {
		d.StatusEvery = defaultStatus
	}
	if d.BackoffMin <= 0 {
		d.BackoffMin = defaultBackoffMin
	}
	if d.BackoffMax <= 0 {
		d.BackoffMax = defaultBackoffMax
	}
	if d.ConfirmWindow <= 0 {
		d.ConfirmWindow = defaultConfirmWindow
	}
	if d.SafeTick <= 0 {
		d.SafeTick = defaultSafeTick
	}
	if d.ReassertEvery <= 0 {
		d.ReassertEvery = defaultReassert
	}
	if d.MeshEvery <= 0 {
		d.MeshEvery = defaultMeshEvery
	}
	if d.NamesSettle <= 0 {
		d.NamesSettle = defaultNamesSettle
	}
	if d.MachineID == nil {
		file := d.MachineIDFile
		d.MachineID = func() (string, error) { return hostid.Read(file) }
	}
	if d.HelloRetry <= 0 {
		d.HelloRetry = proto.WaitRetry * time.Second
	}
}

// runner is one running agent.
type runner struct {
	d      Deps
	dir    *state.Dir
	enr    state.Enrollment
	pinned proto.Pinned
	engine *apply.Engine
	cl     *client.Client
	log    *slog.Logger
	// stop ends the run with ErrRefused (serverError).
	stop context.CancelCauseFunc
	// control dials the control plane (amendment A62).
	control *ctrldial.Dialer
	// backend is the WireGuard backend in use, as reported.
	backend string
	// machine and hostname are what a hello says of this host (amendment
	// A50): hostid.Presented of its machine id, and its name; hostLocal is
	// what host.json keeps of the id.
	machine, hostname, hostLocal string

	syncKick   chan struct{}
	statusKick chan struct{}
	// meshKick asks for the mesh view, namesKick for the containers' names.
	meshKick  chan struct{}
	namesKick chan struct{}
	// scheduleKick says policyNext changed; proxyKick that the mesh's
	// containers' IPv6 addresses did (M8).
	scheduleKick chan struct{}
	proxyKick    chan struct{}
	// addrKick says the control plane's addresses changed (amendment A62).
	addrKick chan struct{}
	// reportKick has reportLoop send a status report.
	reportKick chan struct{}

	// cfgMu orders the config transitions -- apply, confirm, rollback -- and
	// the files that record them.
	cfgMu sync.Mutex
	// safe is safe apply's state, on server nodes only.
	safe *safeApply

	mu          sync.Mutex
	applied     *proto.NodeConfig
	appliedHash string
	appliedAt   time.Time
	lastContact time.Time
	degraded    []string
	errs        []string
	dnsState    string
	families    []string
	failedHash  string
	failedAt    time.Time
	// unapplied is the cached config that failed to apply at start, until
	// one applies, and unappliedErr why it last did (startLoop).
	unapplied    *proto.NodeConfig
	unappliedErr string
	// controlVersion is the control plane's build, as its last answer to a
	// heartbeat gave it (amendment A61).
	controlVersion string
	// rejectedHash is a config safe apply rolled back; it is not applied
	// again until the server's config differs.
	rejectedHash string
	// rollback is reported until a newer config is confirmed.
	rollback *proto.Rollback
	// policyNext is when a schedule of the applied config's policy starts
	// or ends; zero without one.
	policyNext time.Time

	// meshMu guards the mesh view and serialises asking for it;
	// meshStale is set by a new config, which means the mesh changed, and
	// cleared by every fetch that starts after it.
	meshMu    sync.Mutex
	mesh      proto.LocalMesh
	meshErr   string
	meshTried time.Time
	meshStale atomic.Bool
}

// ErrRefused is the end of a run the control plane refused, definitively
// and signed (amendment A50): the agent stops and is not to be restarted
// until an operator acts (`meshctl agent run` exits 3).
var ErrRefused = errors.New("the control plane refused this node")

// Refusal is the ErrRefused that ended a run: the code (proto.CodeReplaced,
// CodeDuplicate or CodeForeign) and what the control plane said.
type Refusal struct {
	Code    string
	Message string
}

func (e *Refusal) Error() string { return ErrRefused.Error() + ": " + e.Message }

// Is makes a Refusal an ErrRefused.
func (e *Refusal) Is(target error) bool { return target == ErrRefused }

// Run runs the agent until ctx ends, or until the control plane refuses
// the node definitively (ErrRefused).
func Run(ctx context.Context, d Deps) error {
	d.defaults()
	dir, err := state.Open(d.DataDir)
	if err != nil {
		return err
	}
	// One process per data dir, before anything is read or touched.
	unlock, err := dir.Lock()
	if err != nil {
		return err
	}
	defer unlock()
	enr, err := dir.Enrollment()
	if errors.Is(err, state.ErrNotJoined) {
		if rec, ok, _ := dir.Refused(); ok { // best effort: the advice below stands either way
			return fmt.Errorf("%w: the control plane refused this node here (%s: %s); it needs a new join token -- "+
				"`meshctl node token <name>`, then `meshctl agent join` (data dir %s)", err, rec.Code, rec.Message, d.DataDir)
		}
		return fmt.Errorf("%w: run `meshctl agent join --server <url> --token <token>` first (data dir %s)", err, d.DataDir)
	}
	if err != nil {
		return err
	}
	keys, err := dir.LoadKeys()
	if err != nil {
		return err
	}
	// One agent of the mesh per network namespace (amendment A50): a copy
	// of this data dir in another directory is refused here too.
	unlockMesh, err := state.LockMesh(meshKey(enr))
	if err != nil {
		return err
	}
	defer unlockMesh()
	machine, err := d.MachineID()
	if err != nil {
		return err
	}
	slot := enr.Slot
	d.UIListen = uiListen(d.UIListen, slot)
	host, backend, closeHost, err := d.onHost(dir, enr)
	if err != nil {
		return err
	}
	defer closeHost()
	local, err := dir.Local()
	if err != nil {
		d.Log.Warn("ignoring the node's own settings; DNS stays on", "err", err)
	}
	pinned := enr.Pinned()
	// The session to carry on with, and whether the cache may be applied:
	// only where the data dir last ran (amendment A50). A copy on another
	// machine applies nothing before the control plane has had its say.
	saved, hasSession, err := dir.Session()
	if err != nil {
		d.Log.Warn("ignoring the saved session; the agent says hello", "err", err)
		hasSession = false
	}
	ran, hasHost, err := dir.Host()
	if err != nil {
		d.Log.Warn("ignoring host.json; the cached config waits for the control plane", "err", err)
	}
	here := hasHost && ran.Machine == hostid.Local(machine)
	var carry *client.Session
	if hasSession {
		carry = &client.Session{ID: saved.Session, Ticket: saved.Ticket, Heartbeat: saved.Heartbeat, Released: saved.Released || !here}
	}
	keep := func(s client.Session) {
		if err := dir.SaveSession(state.Session{Session: s.ID, Ticket: s.Ticket, Heartbeat: s.Heartbeat, Released: s.Released}); err != nil {
			d.Log.Error("the session could not be saved; a restart says hello and may wait for the control plane", "err", err)
		}
	}
	addrKick := make(chan struct{}, 1)
	control, err := d.controlDialer(dir, enr, func() { kick(addrKick) })
	if err != nil {
		return err
	}
	if d.Transport == nil {
		d.Transport = through(control)
	}
	cl, err := client.New(client.Options{Server: enr.Server, NodeID: enr.NodeID, Key: keys.Identity, ConfigKey: pinned.Key, Slot: slot,
		Version: d.Version, Now: d.Now, Transport: d.Transport, Wrap: control.Watch, Session: carry, Keep: keep})
	if err != nil {
		return err
	}
	ctx, stop := context.WithCancelCause(ctx)
	defer stop(nil)
	r := &runner{
		d: d, dir: dir, enr: enr, pinned: pinned, cl: cl, backend: backend, stop: stop, control: control,
		machine: hostid.Presented(machine), hostname: hostname(), hostLocal: hostid.Local(machine),
		log:      d.Log.With("node", enr.Name),
		syncKick: make(chan struct{}, 1), statusKick: make(chan struct{}, 1), proxyKick: make(chan struct{}, 1),
		meshKick: make(chan struct{}, 1), namesKick: make(chan struct{}, 1), scheduleKick: make(chan struct{}, 1), reportKick: make(chan struct{}, 1),
		addrKick: addrKick,
		engine:   d.engine(host, slot, wg.Key(keys.WG), control.Addrs),
	}
	r.engine.SetDNSOff(local.DNSOff)
	if r.mesh, err = dir.Mesh(pinned); err != nil {
		r.log.Warn("ignoring the cached mesh view", "err", err)
	}
	r.setNames(r.mesh.View.Names) // the containers' names resolve with the server down
	r.openRuntime()
	// The resolver stops with the agent, after every loop has.
	defer func() {
		cctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		r.engine.Close(cctx)
	}()
	if enr.Role == proto.RoleHub {
		r.safe = &safeApply{window: d.ConfirmWindow}
	}

	// The socket first: it is the one listener the agent cannot run
	// without, and when it fails -- another agent answers on it, or the
	// path is unusable -- neither the host nor the pending config has been
	// touched yet. It is served once the cache boot below is done.
	var api net.Listener
	if d.Socket != "" {
		if api, err = localapi.Listen(d.Socket); err != nil {
			return err
		}
	}

	// Boot from cache: the mesh comes up even when the server is down. A
	// config safe apply was still waiting on was never confirmed, so the
	// confirmed one is what comes back.
	cfg, err := dir.Config(pinned)
	if err != nil {
		r.log.Warn("ignoring the cached config", "err", err)
	}
	r.recoverPending(cfg)
	switch {
	case cfg != nil && here && hasSession:
		r.applyCached(ctx, *cfg)
	case cfg != nil:
		r.log.Warn("not applying the cached config: this data dir did not last run on this machine; it waits for the control plane")
	}
	if rec, ok, _ := dir.Refused(); ok { // best effort: it only explains
		r.log.Warn("the control plane refused this node here before; it says hello again", "code", rec.Code, "at", time.Unix(rec.At, 0).UTC())
	}

	var loops sync.WaitGroup
	uiToken, err := r.startUI(ctx, &loops)
	if err != nil {
		if api != nil {
			_ = api.Close() // failing anyway
		}
		return err
	}
	if api != nil {
		loops.Add(1)
		go func() {
			defer loops.Done()
			f := localapi.Funcs{Status: r.localStatus, Prefs: r.prefs, DNS: r.setDNS, Mesh: r.meshView, Logs: d.Logs, UIToken: uiToken}
			if err := localapi.Serve(ctx, api, localapi.Handler(f)); err != nil {
				r.log.Error("local API stopped", "err", err)
			}
		}()
	}
	r.log.Info("meshctl agent running", "server", enr.Server, "node_id", enr.NodeID, "version", d.Version, "wg_backend", backend)

	for _, loop := range []func(context.Context){r.sessionLoop, r.syncLoop, r.eventsLoop, r.pollLoop, r.statusLoop, r.safeLoop, r.reassertLoop,
		r.meshLoop, r.namesLoop, r.scheduleLoop, r.proxyLoop, r.addrLoop, r.reportLoop, r.startLoop} {
		loops.Add(1)
		go func() {
			defer loops.Done()
			loop(ctx)
		}()
	}
	r.trigger()
	<-ctx.Done()
	loops.Wait()
	if err := context.Cause(ctx); errors.Is(err, ErrRefused) {
		r.teardown()
		r.refused(err)
		return err
	}
	// A clean stop says goodbye, so the next start is let in at once; one
	// the control plane did not hear carries on with the session.
	bctx, cancel := context.WithTimeout(context.Background(), byeWait)
	defer cancel()
	if err := r.cl.Bye(bctx); err != nil {
		r.log.Warn("could not say goodbye to the control plane; the next start carries on with this session", "err", err)
	}
	return nil
}

// byeWait bounds the goodbye at a clean stop.
const byeWait = 5 * time.Second

// sessionLoop keeps the node's session (amendment A50): whenever the client
// has none -- at start without one, after the control plane forgot it, or
// when another copy took it over -- it says hello until the node is let in,
// waiting while another copy is asked whether it runs. A definitive refusal
// ends the run (serverError).
func (r *runner) sessionLoop(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case <-r.cl.Lost():
		}
		r.hello(ctx)
	}
}

// hello says hello until the node is let in, refused or ctx ends.
func (r *runner) hello(ctx context.Context) {
	backoff, waiting := r.d.BackoffMin, false
	for ctx.Err() == nil {
		resp, err := r.cl.Hello(ctx, proto.HelloRequest{MachineID: r.machine, Hostname: r.hostname})
		var ce *client.Error
		switch {
		case err == nil:
			r.log.Info("the control plane let this node in", "heartbeat", resp.Heartbeat)
			r.contact()
			if err := r.dir.SaveHost(state.Host{Machine: r.hostLocal}); err != nil {
				r.log.Warn("host.json not written; the next boot waits for the control plane before it applies the cache", "err", err)
			}
			_ = r.dir.ClearRefused() // explained a refusal that is over; best effort
			kick(r.statusKick)
			r.trigger()
			return
		case errors.As(err, &ce) && ce.Code == proto.CodeWait:
			if !waiting {
				r.log.Warn("another copy of this node holds its session; waiting while the control plane asks it whether it still runs",
					"err", err)
				waiting = true
			}
			select {
			case <-ctx.Done():
			case <-time.After(r.d.HelloRetry):
			}
			continue
		}
		r.serverError("hello", err)
		wait := backoff/2 + rand.N(backoff/2+1)
		select {
		case <-ctx.Done():
		case <-time.After(wait):
		}
		backoff = min(2*backoff, r.d.BackoffMax)
	}
}

// refused records why the control plane refused this copy (amendment A50),
// once it is torn down: a duplicate or a replaced copy forgets its session
// and keeps its enrollment, so a later start says hello again; a copy on
// another machine removes everything a node could run with.
func (r *runner) refused(err error) {
	var ref *Refusal
	if !errors.As(err, &ref) {
		return
	}
	rec := state.Refused{Code: ref.Code, At: r.d.Now().Unix(), Message: ref.Message}
	if jr, err := r.dir.JoinRecord(); err == nil {
		rec.Token = jr.Token
	}
	if err := r.dir.SaveRefused(rec); err != nil {
		r.log.Error("refused.json not written", "err", err)
	}
	if ref.Code == proto.CodeForeign {
		if err := r.dir.Wipe(append([]string{state.RefusedFile}, logFiles...)...); err != nil {
			r.log.Error("the data dir was not wiped; remove it before this host joins again", "err", err)
			return
		}
		r.log.Warn("this node runs on another machine: its data dir here is wiped, and it needs a new join token to run here")
		return
	}
	if err := r.dir.ClearSession(); err != nil {
		r.log.Error("session.json not removed", "err", err)
	}
}

// logFiles are the Windows service's log in the data dir (cmd/meshctl),
// open while the agent runs: a wipe leaves them.
var logFiles = []string{"agent.log", "agent.log.1"}

// meshKey names the mesh's lock: a hash of its uuid, or for an enrollment
// without one of its server and slot.
func meshKey(e state.Enrollment) string {
	key := e.MeshUUID
	if key == "" {
		key = e.Server + "\x00" + strconv.Itoa(int(e.Slot))
	}
	sum := sha256.Sum256([]byte(key))
	return hex.EncodeToString(sum[:16])
}

// hostname is this host's name as a hello and a join report it.
func hostname() string {
	h, _ := os.Hostname() // none is reported as "unknown"
	return cleanHostname(h)
}

// teardown takes off the host what this agent made, once the control plane
// has refused the node (amendment A50): a copy that must not run leaves no
// tunnel, routes or rules behind.
func (r *runner) teardown() {
	ctx, cancel := context.WithTimeout(context.Background(), teardownWait)
	defer cancel()
	r.mu.Lock()
	cfg := cmp.Or(r.applied, r.unapplied) // an earlier run may have applied the cached one
	r.mu.Unlock()
	n, err := r.engine.Teardown(ctx, cfg)
	if err != nil {
		r.log.Error("the agent could not take everything it made off this host; `meshctl agent reset` tries again", "changes", n, "err", err)
		return
	}
	r.log.Info("the agent took what it made off this host", "changes", n)
}

// teardownWait bounds a teardown: firewall-cmd and D-Bus calls that hang
// must not keep a refused agent running.
const teardownWait = time.Minute

// onHost fills in the seams to the host d leaves nil, for the agent of a
// mesh in enr's slot -- everything the agent makes on the host is named
// after it (amendment A49) -- and returns the WireGuard host, its backend
// and what closes it.
func (d *Deps) onHost(dir *state.Dir, enr state.Enrollment) (wg.Host, string, func(), error) {
	slot, iface := enr.Slot, enr.Slot.Interface()
	host, backend, closeHost := d.Host, d.Backend, func() {}
	if host == nil {
		if d.Probe == nil {
			d.Probe = probe.Send
		}
		var err error
		if host, backend, err = wg.Open(d.Backend, d.Log); err != nil {
			return nil, "", nil, err
		}
		closeHost = func() { _ = host.Close() } // the agent is stopping
	} else if backend != wg.BackendUserspace {
		backend = wg.BackendKernel
	}
	if d.Routes == nil {
		d.Routes = routes.NewTable()
	}
	if d.Exit == nil {
		d.Exit = exitmode.NewPolicy()
	}
	if d.Sysctl == nil {
		w := sysctl.New()
		w.Slot = slot
		d.Sysctl = w
	}
	if d.MeshFirewall == nil && enr.Role == proto.RoleHub {
		d.MeshFirewall = &policy.Enforcer{K: policy.NewKernel(slot), Log: d.Log, Table: slot.Table()}
	}
	if d.Firewall == nil && !d.NoFirewall && enr.Role == proto.RoleHub {
		d.Firewall = &firewall.Firewall{Run: execrun.Exec{}, Dir: dir.Path, Iface: iface, Slot: slot}
	}
	if d.DNS == nil {
		d.DNS = dns.New(dns.NewRegistrar(slot), d.Log)
	}
	if d.Containers == nil {
		d.Containers = containers.NewNet()
	}
	switch {
	case d.TCPServer == nil && enr.Role == proto.RoleHub:
		d.TCPServer = relay.NewServer(d.Log)
	case d.TCPClient == nil && enr.Role == proto.RoleSpoke:
		d.TCPClient = relay.NewClient(bypass(host), d.Log)
	}
	return host, backend, closeHost, nil
}

// bypass is how the TCP fallback's connections pass the tunnel (amendment
// A57): marked as the agent's own WireGuard is, so exit mode's rules let
// them past on Linux, and bound to the default route's interface where
// the host knows it (Windows).
func bypass(host wg.Host) relay.Bypass {
	b := relay.Bypass{Mark: proto.FwMark}
	if r, ok := host.(wg.DefaultRouter); ok {
		b.IfIndex = r.DefaultIfIndex
	}
	return b
}

// engine is the apply engine on host, with d's seams (onHost); server is
// where the control plane was last reached, nil on a host the agent is
// leaving.
func (d *Deps) engine(host wg.Host, slot proto.Slot, key wg.Key, server func() []netip.Addr) *apply.Engine {
	return apply.New(apply.Deps{Host: host, Routes: d.Routes, Exit: d.Exit, Sysctl: d.Sysctl, MeshFirewall: d.MeshFirewall,
		Firewall: d.Firewall, DNS: d.DNS, Containers: d.Containers, TCPServer: d.TCPServer, TCPClient: d.TCPClient, Server: server,
		Probe: d.Probe, Slot: slot, Iface: slot.Interface(), Key: key, Log: d.Log, Now: d.Now})
}

// controlDialer dials the control plane of enr past the tunnel (amendment
// A62), so a node whose exit is dead still hears `meshctl exit off`: a
// spoke's connections carry the fwmark that exit mode's rules let by on
// Linux; on Windows the engine routes its addresses past the tunnel. It
// finds the control plane without DNS, which exit mode sends through the
// tunnel too, at the addresses the data dir remembers; changed is called
// when those change, from within a request, so it must not wait for one.
// Only an address that TLS has proved the control plane's is remembered,
// which the transport's requests tell it (ctrldial.Dialer.Watch).
func (d *Deps) controlDialer(dir *state.Dir, enr state.Enrollment, changed func()) (*ctrldial.Dialer, error) {
	u, err := url.Parse(enr.Server)
	if err != nil {
		return nil, fmt.Errorf("the control plane's URL in %s: %w", state.EnrollmentFile, err)
	}
	known, err := dir.ServerAddrs(u.Hostname())
	if err != nil {
		d.Log.Warn("ignoring the control plane's remembered addresses", "err", err)
	}
	seam := d.ControlDial
	if seam == nil {
		seam = func(ctx context.Context, b relay.Bypass, network, addr string) (net.Conn, error) {
			return controlNetDialer(b).DialContext(ctx, network, addr)
		}
	}
	by := func(b relay.Bypass) func(ctx context.Context, network, addr string) (net.Conn, error) {
		return func(ctx context.Context, network, addr string) (net.Conn, error) {
			return seam(ctx, b, network, addr)
		}
	}
	return ctrldial.New(ctrldial.Options{Host: u.Hostname(), Dial: by(controlBypass(enr.Role)), Plain: by(relay.Bypass{}),
		Lookup: d.ControlLookup, Known: known, Log: d.Log,
		Keep: func(addrs []netip.Addr) {
			if err := dir.SaveServerAddrs(u.Hostname(), addrs); err != nil {
				d.Log.Warn("the control plane's addresses were not saved; a restart needs DNS to find it", "err", err)
			}
			changed()
		}}), nil
}

// controlBypass is how a node of role dials the control plane (amendment
// A62): a spoke's connections are marked as the agent's own WireGuard is, so
// exit mode's rules let them past; a hub has no exit and dials plainly.
func controlBypass(role proto.Role) relay.Bypass {
	if role != proto.RoleSpoke {
		return relay.Bypass{}
	}
	return relay.Bypass{Mark: proto.FwMark}
}

// controlNetDialer is the host's dialer of the control plane by b's way, or
// plainly when b is the zero Bypass.
func controlNetDialer(b relay.Bypass) *net.Dialer {
	if b.Mark == 0 {
		return &net.Dialer{Timeout: controlDialTimeout}
	}
	return b.Dialer()
}

// addrLoop applies the config again when the control plane's addresses
// change while exit mode is on, so a host that does exit mode itself keeps
// the new ones out of the tunnel too (amendment A62).
func (r *runner) addrLoop(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case <-r.addrKick:
		}
		if !r.exitOn() {
			continue
		}
		if _, err := r.reapply(ctx, r.engine.Apply); err != nil && ctx.Err() == nil {
			r.log.Warn("exit mode does not follow the control plane's new address yet; the drift check tries again", "err", err)
		}
	}
}

// exitOn is whether the config on the interface has an exit, once an apply
// that is running is done.
func (r *runner) exitOn() bool {
	r.cfgMu.Lock()
	defer r.cfgMu.Unlock()
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.applied != nil && r.applied.Exit != nil && r.applied.Exit.Via != ""
}

// through is the HTTP transport whose connections dial makes.
func through(dial *ctrldial.Dialer) http.RoundTripper {
	t, ok := http.DefaultTransport.(*http.Transport)
	if !ok {
		return http.DefaultTransport
	}
	t = t.Clone()
	t.DialContext = dial.DialContext
	return t
}

// Reset takes off the host everything the agent of the data dir's node made
// there (amendment A50, `meshctl agent reset`), as a refused agent does
// before it stops, from the last config it cached; the data dir stays as it
// is. It needs the data dir to itself, so the agent must be stopped first.
// It returns how many changes it made.
func Reset(ctx context.Context, d Deps) (int, error) {
	d.defaults()
	dir, err := state.Open(d.DataDir)
	if err != nil {
		return 0, err
	}
	unlock, err := dir.Lock()
	if err != nil {
		return 0, fmt.Errorf("%w; stop the agent first (`systemctl stop meshctl-agent@<mesh>`, or `Stop-Service meshctl-agent-<mesh>` on Windows)", err)
	}
	defer unlock()
	enr, err := dir.Enrollment()
	if errors.Is(err, state.ErrNotJoined) {
		return 0, fmt.Errorf("%w: data dir %s holds no node, so there is nothing to reset; an agent with another data dir needs --data", err, d.DataDir)
	}
	if err != nil {
		return 0, err
	}
	host, _, closeHost, err := d.onHost(dir, enr)
	if err != nil {
		return 0, err
	}
	defer closeHost()
	cfg, err := dir.Config(enr.Pinned())
	if err != nil {
		d.Log.Warn("ignoring the cached config; the container network's IPv6 drops stay", "err", err)
	}
	return d.engine(host, enr.Slot, wg.Key{}, nil).Teardown(ctx, cfg)
}

// uiListen is where the local UI listens for listen: UIAuto is 127.0.0.1 on
// the slot's port.
func uiListen(listen string, s proto.Slot) string {
	if listen == UIAuto {
		return fmt.Sprintf("127.0.0.1:%d", s.UIPort())
	}
	return listen
}

// startUI starts the local UI (amendment A7) and returns what mints its
// sign-in links. A UI that cannot listen leaves the agent running without
// it -- the tunnel matters more -- and `meshctl ui` says why.
func (r *runner) startUI(ctx context.Context, loops *sync.WaitGroup) (func(context.Context) (proto.UIToken, error), error) {
	down := "the local UI is off on this node (`meshctl agent run --ui-listen off`)"
	refuse := func(context.Context) (proto.UIToken, error) {
		return proto.UIToken{}, &localapi.Refusal{Status: http.StatusConflict, Code: proto.CodeConflict, Message: down}
	}
	if r.d.UIListen == "" {
		return refuse, nil
	}
	addr, err := localui.ParseAddr(r.d.UIListen)
	if err != nil {
		return nil, err
	}
	ui, err := localui.New(localui.Config{Addr: addr, Now: r.d.Now, Log: r.log, Funcs: localui.Funcs{
		Status: r.localStatus, Prefs: r.prefs, DNS: r.setDNS, Mesh: r.meshView, Logs: r.d.Logs, Restart: r.restart}})
	if err != nil {
		return nil, err
	}
	ln, err := localui.Listen(addr)
	if err != nil {
		r.log.Error("local UI not started; the agent runs without it", "err", err)
		down = "the local UI is not running: " + err.Error()
		return refuse, nil
	}
	loops.Add(1)
	go func() {
		defer loops.Done()
		if err := ui.Serve(ctx, ln); err != nil {
			r.log.Error("local UI stopped", "err", err)
		}
	}()
	r.log.Info("local UI listening; `meshctl ui` prints a sign-in link", "addr", addr.String())
	return ui.Token, nil
}

func kick(ch chan struct{}) {
	select {
	case ch <- struct{}{}:
	default:
	}
}

// trigger asks the sync worker to fetch the config.
func (r *runner) trigger() { kick(r.syncKick) }

func (r *runner) etag() string {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.appliedHash == "" {
		return ""
	}
	return proto.ETag(r.appliedHash)
}

func (r *runner) contact() {
	r.mu.Lock()
	r.lastContact = r.d.Now()
	r.mu.Unlock()
}

// syncLoop fetches and applies the config whenever it is triggered.
func (r *runner) syncLoop(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case <-r.syncKick:
		}
		cfg, signed, err := r.cl.Config(ctx, r.etag())
		if err != nil {
			r.serverError("fetch config", err)
			continue
		}
		r.contact()
		if cfg == nil {
			continue // 304: already applied
		}
		r.apply(ctx, *cfg, signed, "server")
	}
}

// applyCached applies the config the data dir has cached, at start and when
// that failed (startLoop). A config with an exit has the control plane looked
// up first, when no address of it is remembered, before the exit takes the
// host's DNS too (amendment A62).
func (r *runner) applyCached(ctx context.Context, cfg proto.NodeConfig) {
	if cfg.Exit != nil && cfg.Exit.Via != "" {
		r.control.Learn(ctx)
	}
	r.apply(ctx, cfg, proto.SignedBody{}, "cache")
}

// startLoop applies the cached config that failed to apply at start again
// until it, or one from the server, applies (amendment A66): an agent may
// start before its host is ready, as a laptop's service does before the Wi-Fi
// has a default route for exit mode, and the drift check puts back only what
// was applied. The first try comes after BackoffMin, each later one after
// twice as long, up to startRetryMax. The server's copy of the same config,
// which says the network is back, does not wait for the next one.
func (r *runner) startLoop(ctx context.Context) {
	wait := r.d.BackoffMin
	for {
		r.mu.Lock()
		cfg := r.unapplied
		r.mu.Unlock()
		if cfg == nil {
			return
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(wait):
		}
		r.applyCached(ctx, *cfg)
		wait = min(2*wait, r.d.BackoffMax, startRetryMax)
	}
}

// apply runs the engine and records the outcome; signed is cfg as the
// control plane signed it, what the cache keeps. A config the server sent
// that failed is not retried until a newer one arrives or retryFailed passes,
// so a bad config does not loop; the cached one (source "cache") is, by
// startLoop, and only while no config is applied. One safe apply rolled back
// is not retried at all until the server's config differs (amendment A15).
func (r *runner) apply(ctx context.Context, cfg proto.NodeConfig, signed proto.SignedBody, source string) {
	r.cfgMu.Lock()
	defer r.cfgMu.Unlock()
	hash, err := cfg.Hash()
	if err != nil {
		r.log.Error("cannot hash config", "err", err)
		return
	}
	cached := source == "cache"
	r.mu.Lock()
	overtaken := cached && r.applied != nil
	failed := !cached && hash == r.failedHash && r.d.Now().Sub(r.failedAt) < retryFailed
	rejected := hash == r.rejectedHash
	r.mu.Unlock()
	if overtaken {
		return // one from the server applied while startLoop waited
	}
	if failed || rejected {
		r.log.Debug("not applying a config that failed or was rolled back", "version", cfg.Version, "rolled_back", rejected)
		return
	}
	res, err := r.engine.Apply(ctx, cfg)
	if err != nil {
		r.notApplied(ctx, cfg, hash, source, err)
		return
	}
	r.mu.Lock()
	prev, prevHash := r.applied, r.appliedHash
	c := cfg
	r.applied, r.appliedHash, r.appliedAt = &c, res.Hash, r.d.Now()
	r.failedHash, r.degraded, r.errs, r.dnsState, r.families = "", res.Degraded, res.Errors, res.DNS, res.Families
	r.unapplied, r.unappliedErr = nil, ""
	r.setPolicyNext(res.PolicyNext)
	if source == "server" {
		r.rejectedHash = "" // the server moved on from the rejected config
		r.meshStale.Store(true)
		kick(r.meshKick)
	}
	kick(r.namesKick) // the container network may have moved
	pending := false
	if r.safe != nil && source == "server" {
		switch {
		case r.safe.pending != nil && hash == r.safe.confirmedHash():
			r.safe.disarm() // the server went back to the confirmed config
		case prev != nil && hash != prevHash:
			r.safe.arm(cfg, signed, hash, *prev, r.d.Now())
			pending = true
		}
	}
	r.mu.Unlock()
	switch {
	case pending:
		// config.json stays the confirmed config until the server answers.
		if err := r.dir.SavePending(signed); err != nil {
			r.log.Error("config applied but not recorded as pending; a restart before it is confirmed keeps it", "err", err)
		}
	case source != "cache":
		if err := r.dir.SaveConfig(signed); err != nil {
			r.log.Error("config applied but not cached; a reboot without the server would miss it", "err", err)
		}
		if err := r.dir.ClearPending(); err != nil {
			r.log.Warn("could not remove the pending config", "err", err)
		}
	}
	r.log.Info("config applied", "version", cfg.Version, "source", source, "changes", res.Changes, "degraded", res.Degraded,
		"awaiting_confirmation", pending)
	kick(r.statusKick)
}

// notApplied records that cfg failed to apply with err, and puts the config
// before it back at once: the steps before the failing one have changed the
// host already, and neither safe apply, which only a config that applied
// arms, nor the drift check, minutes away, undoes them now (amendment A66).
// A config that failed validation touched nothing. The cached config has none
// before it: startLoop tries it again, and the same failure is recorded and
// logged once. The caller holds cfgMu.
func (r *runner) notApplied(ctx context.Context, cfg proto.NodeConfig, hash, source string, err error) {
	log := r.log.With("version", cfg.Version, "source", source, "err", err)
	cached := source == "cache"
	r.mu.Lock()
	prev := r.applied
	if cached {
		again := r.unapplied != nil && r.unappliedErr == err.Error()
		r.unapplied, r.unappliedErr = &cfg, err.Error()
		if again {
			r.mu.Unlock()
			log.Debug("the cached config still does not apply; it is tried again")
			return
		}
	} else {
		r.failedHash, r.failedAt = hash, r.d.Now()
	}
	r.errs = []string{err.Error()}
	r.mu.Unlock()
	defer kick(r.statusKick)
	step, _ := apply.IsStepError(err)
	switch {
	case cached:
		log.Error("cached config not applied, and there is no previous one to put back; it is tried again every few seconds " +
			"until it, or one from the control plane, applies")
		return
	case prev == nil:
		log.Error("config not applied, and there is no previous one to put back")
		return
	case step == apply.StepValidate:
		log.Error("config not applied; the previous one stays in place", "previous", prev.Version)
		return
	}
	res, backErr := r.engine.Apply(ctx, *prev)
	r.mu.Lock()
	if backErr != nil {
		r.errs = append(r.errs, fmt.Sprintf("putting v%d back failed: %v", prev.Version, backErr))
	} else {
		r.degraded, r.dnsState, r.families = res.Degraded, res.DNS, res.Families
		r.errs = append(r.errs, res.Errors...)
		r.setPolicyNext(res.PolicyNext)
	}
	r.mu.Unlock()
	if backErr != nil {
		log.Error("config not applied, and the previous one could not be put back; the drift check tries again", "previous", prev.Version,
			"previous_err", backErr)
		return
	}
	log.Error("config not applied; the previous one is back in place", "previous", prev.Version, "changes", res.Changes)
}

// recoverPending handles a config safe apply was still waiting on when the
// agent stopped: it was never confirmed, so the node boots from the
// confirmed config, rejects the pending one until the server's differs, and
// reports the rollback.
func (r *runner) recoverPending(confirmed *proto.NodeConfig) {
	p, err := r.dir.PendingConfig(r.pinned)
	if err != nil {
		r.log.Warn("ignoring the pending config", "err", err)
	}
	if p == nil {
		if err != nil {
			_ = r.dir.ClearPending() // damaged; nothing to recover from it
		}
		return
	}
	hash, err := p.Hash()
	if err != nil {
		r.log.Warn("ignoring the pending config", "err", err)
		_ = r.dir.ClearPending() // it cannot be compared with anything
		return
	}
	to := int64(0)
	if confirmed != nil {
		to = confirmed.Version
	}
	r.mu.Lock()
	r.rejectedHash = hash
	r.rollback = &proto.Rollback{From: p.Version, To: to,
		Reason: fmt.Sprintf("the agent stopped before the server confirmed v%d, so the node is back on v%d", p.Version, to)}
	r.mu.Unlock()
	if err := r.dir.ClearPending(); err != nil {
		r.log.Warn("could not remove the pending config", "err", err)
	}
	r.log.Warn("safe apply: rolled back a config that was never confirmed", "from", p.Version, "to", to)
}

// confirm finishes safe apply once a report sent after the apply is
// answered: the new config becomes the cached one.
func (r *runner) confirm(sentAt time.Time) {
	if r.safe == nil {
		return
	}
	r.cfgMu.Lock()
	defer r.cfgMu.Unlock()
	r.mu.Lock()
	p, ok := r.safe.confirm(sentAt)
	if ok {
		r.rollback = nil
	}
	r.mu.Unlock()
	if !ok {
		return
	}
	if err := r.dir.SaveConfig(p.signed); err != nil {
		r.log.Error("config confirmed but not cached; a reboot without the server would miss it", "err", err)
	}
	if err := r.dir.ClearPending(); err != nil {
		r.log.Warn("could not remove the pending config", "err", err)
	}
	r.log.Info("safe apply: the server confirmed the config", "version", p.cfg.Version)
}

// safeLoop rolls back a config the server did not confirm in time.
func (r *runner) safeLoop(ctx context.Context) {
	if r.safe == nil {
		return
	}
	t := time.NewTicker(r.d.SafeTick)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
		r.cfgMu.Lock()
		r.mu.Lock()
		p, ok := r.safe.expired(r.d.Now())
		r.mu.Unlock()
		if ok {
			r.rollBack(ctx, p)
		}
		r.cfgMu.Unlock()
	}
}

// rollBack puts the last confirmed config back; when that fails, it is what
// the drift check tries again, not the rejected one. The caller holds cfgMu.
func (r *runner) rollBack(ctx context.Context, p pendingApply) {
	reason := fmt.Sprintf("no answer from the server within %s of applying v%d", r.d.ConfirmWindow, p.cfg.Version)
	prev := p.prev
	prevHash, _ := prev.Hash() // it was applied, so it hashes
	res, err := r.engine.Apply(ctx, prev)
	r.mu.Lock()
	r.applied, r.appliedHash, r.appliedAt = &prev, prevHash, r.d.Now()
	r.rejectedHash = p.hash
	r.rollback = &proto.Rollback{From: p.cfg.Version, To: p.prev.Version, Reason: reason}
	if err != nil {
		r.errs = []string{fmt.Sprintf("safe apply: rolling back to v%d failed: %v", p.prev.Version, err)}
	} else {
		r.degraded, r.errs, r.dnsState, r.families = res.Degraded, res.Errors, res.DNS, res.Families
		r.setPolicyNext(res.PolicyNext)
	}
	r.mu.Unlock()
	if cerr := r.dir.ClearPending(); cerr != nil {
		r.log.Warn("could not remove the pending config", "err", cerr)
	}
	if err != nil {
		r.log.Error("safe apply: the rollback failed too; the drift check tries again", "from", p.cfg.Version, "to", p.prev.Version, "err", err)
	} else {
		r.log.Error("safe apply: rolled back", "from", p.cfg.Version, "to", p.prev.Version, "reason", reason)
	}
	kick(r.statusKick)
}

// reassert applies the config on the interface again after the steps that
// remember the host look again: the drift check, and `meshctl dns on|off`.
func (r *runner) reassert(ctx context.Context) (apply.Result, error) {
	return r.reapply(ctx, r.engine.Reassert)
}

// reapply runs an engine pass over the config on the interface and records
// the outcome; nothing applied yet is nothing to do.
func (r *runner) reapply(ctx context.Context, run func(context.Context, proto.NodeConfig) (apply.Result, error)) (apply.Result, error) {
	r.cfgMu.Lock()
	defer r.cfgMu.Unlock()
	r.mu.Lock()
	cfg := r.applied
	r.mu.Unlock()
	if cfg == nil {
		return apply.Result{}, nil
	}
	res, err := run(ctx, *cfg)
	r.mu.Lock()
	if err != nil {
		r.errs = []string{err.Error()}
	} else {
		r.degraded, r.errs, r.dnsState, r.families = res.Degraded, res.Errors, res.DNS, res.Families
		r.setPolicyNext(res.PolicyNext)
	}
	r.mu.Unlock()
	if err != nil || res.Changes > 0 {
		kick(r.statusKick)
	}
	return res, err
}

// restart is the local UI's "restart tunnel": every peer handshakes anew
// and the drift check's look at the host runs at once.
func (r *runner) restart(ctx context.Context) error {
	r.mu.Lock()
	none := r.applied == nil
	r.mu.Unlock()
	if none {
		return &localapi.Refusal{Status: http.StatusConflict, Code: proto.CodeConflict,
			Message: "no config is applied yet, so there is no tunnel to restart; `meshctl status` shows why"}
	}
	res, err := r.reapply(ctx, r.engine.Restart)
	if err != nil {
		r.log.Error("tunnel restart failed; the drift check tries again", "err", err)
		return err
	}
	r.log.Info("tunnel restarted from the local UI: every peer handshakes anew", "changes", res.Changes)
	return nil
}

// reassertLoop is the drift check.
func (r *runner) reassertLoop(ctx context.Context) {
	t := time.NewTicker(r.d.ReassertEvery)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
		res, err := r.reassert(ctx)
		switch {
		case ctx.Err() != nil:
			return
		case err != nil:
			r.log.Error("drift check: the config could not be put back; the next check tries again", "err", err)
		case res.Changes > 0:
			r.log.Warn("drift check: put back what changed on the host since the last apply", "changes", res.Changes, "degraded", res.Degraded)
		}
	}
}

// setPolicyNext records when the policy's schedules next change and wakes
// scheduleLoop when that moved. The caller holds mu.
func (r *runner) setPolicyNext(next time.Time) {
	if !next.Equal(r.policyNext) {
		r.policyNext = next
		kick(r.scheduleKick)
	}
}

// scheduleLoop applies the config again when a schedule of the mesh
// firewall's policy starts or ends (amendment A43), so a server enforces
// the rules that apply now. A timer fires on the monotonic clock: when the
// wall clock is set, or a daylight-saving gap swallows an edge, the drift
// check catches up within its period. A pass that fails is not retried
// here; the drift check retries it.
func (r *runner) scheduleLoop(ctx context.Context) {
	t := time.NewTimer(time.Hour)
	t.Stop()
	defer t.Stop()
	var tried time.Time
	for {
		r.mu.Lock()
		next := r.policyNext
		r.mu.Unlock()
		var fire <-chan time.Time
		if !next.IsZero() && !next.Equal(tried) {
			t.Reset(max(next.Sub(r.d.Now()), 0))
			fire = t.C
		}
		select {
		case <-ctx.Done():
			return
		case <-r.scheduleKick:
			t.Stop()
			continue
		case <-fire:
		}
		if r.d.Now().Before(next) {
			continue // early on the wall clock: wait the rest
		}
		tried = next
		res, err := r.reapply(ctx, r.engine.Apply)
		switch {
		case ctx.Err() != nil:
			return
		case err != nil:
			r.log.Error("schedule: the mesh firewall could not follow its schedules; the drift check tries again", "err", err)
		case res.Changes > 0:
			r.log.Info("schedule: the mesh firewall now enforces the rules that apply", "changes", res.Changes, "next", res.PolicyNext)
		}
	}
}

// setDNS turns the node's split DNS on or off (`meshctl dns on|off`). The
// choice is the node's own (amendment A10): kept in local.json, applied at
// once to the config on the interface, never sent to the server.
func (r *runner) setDNS(ctx context.Context, on bool) (proto.LocalStatus, error) {
	if err := r.dir.SaveLocal(state.Local{DNSOff: !on}); err != nil {
		return proto.LocalStatus{}, &localapi.Refusal{Status: http.StatusInternalServerError, Code: proto.CodeInternal, Message: err.Error()}
	}
	r.engine.SetDNSOff(!on)
	if _, err := r.reassert(ctx); err != nil {
		return proto.LocalStatus{}, &localapi.Refusal{Status: http.StatusInternalServerError, Code: proto.CodeInternal,
			Message: "the setting is saved, but applying it failed: " + err.Error()}
	}
	st, err := r.localStatus(ctx)
	r.log.Info("split DNS changed on this node", "on", on, "dns", st.DNS)
	return st, err
}

// meshView answers GET /v1/mesh (spec S7.6): the server's mesh view, asked
// for again once the last try is meshFresh old or a new config arrived;
// when the server does not answer, the one held (from mesh.json after a
// restart) and why.
func (r *runner) meshView(ctx context.Context) (proto.LocalMesh, error) {
	r.meshMu.Lock()
	defer r.meshMu.Unlock()
	if r.meshStale.Load() || r.d.Now().Sub(r.meshTried) >= meshFresh {
		r.refreshMesh(ctx)
	}
	m := r.mesh
	m.Error = r.meshErr
	return m, nil
}

// refreshMesh asks the server for the mesh view and caches it. The caller
// holds meshMu.
func (r *runner) refreshMesh(ctx context.Context) {
	r.meshStale.Store(false) // a config after this is asked for again
	r.meshTried = r.d.Now()
	fctx, cancel := context.WithTimeout(ctx, meshTimeout)
	defer cancel()
	v, signed, err := r.cl.Mesh(fctx)
	if err != nil {
		r.serverError("fetch the mesh view", err)
		r.meshErr = "the server did not answer: " + oneLine(err.Error())
		return
	}
	r.contact()
	r.mesh, r.meshErr = proto.LocalMesh{View: v, FetchedAt: r.meshTried.Unix()}, ""
	r.setNames(v.Names)
	if err := r.dir.SaveMesh(signed, r.meshTried.Unix()); err != nil {
		r.log.Warn("mesh view not cached; the local UI cannot show it while the server is down", "err", err)
	}
}

// meshLoop fetches the mesh view at start, every MeshEvery and whenever it
// is kicked (the server said it changed, or a new config arrived), so
// mesh.json is recent when the server goes down and the containers' names
// follow within seconds.
func (r *runner) meshLoop(ctx context.Context) {
	t := time.NewTicker(r.d.MeshEvery)
	defer t.Stop()
	for {
		r.meshMu.Lock()
		r.refreshMesh(ctx)
		r.meshMu.Unlock()
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		case <-r.meshKick:
		}
	}
}

// serverError logs a failed server call at a level that matches its cause.
func (r *runner) serverError(what string, err error) {
	var ce *client.Error
	switch {
	case errors.As(err, &ce) && ce.Definitive:
		// Signed for this very request: this copy of the node stops
		// (amendment A50).
		r.log.Error(what+": the control plane refused this node; the agent stops", "code", ce.Code, "err", err)
		if r.stop != nil {
			r.stop(&Refusal{Code: ce.Code, Message: ce.Message})
		}
	case errors.Is(err, context.Canceled):
	case errors.As(err, &ce) && ce.Code == proto.CodeClockSkew:
		r.log.Error(what+": this node's clock is off; sync it with NTP", "server_time", time.Unix(ce.ServerTime, 0).UTC(), "err", err)
	case errors.As(err, &ce) && ce.Code == proto.CodeNodeDisabled:
		r.log.Error(what+": an operator disabled this node; it keeps its last config and retries", "err", err)
	default:
		r.log.Warn(what+" failed; will retry", "err", err)
	}
}

// failover moves each dialled hub that sends nothing on its way to its
// next one, and each that is to try UDP again to its endpoint (amendments
// A57, A59, A60), and logs what moved; then it has the hubs answer, so the
// next look tells a quiet hub from a dead one (amendment A63). The
// heartbeat calls it, and so does a request to try UDP again.
func (r *runner) failover() {
	moved, err := r.engine.Failover()
	if err != nil {
		r.log.Warn("endpoint failover", "err", err)
	}
	if len(moved) > 0 {
		r.log.Info("endpoint failover: dialling hubs on another way", "peers", moved)
	}
	r.engine.Probe()
}

// retryUDP has the agent try UDP again, at once, with each hub an operator
// named that it reaches over the TCP fallback (amendment A60).
func (r *runner) retryUDP(ev proto.UDPRetryEvent) {
	r.contact()
	if hubs := r.engine.RetryUDP(ev.Hubs); len(hubs) > 0 {
		r.log.Info("asked to try UDP again", "hubs", hubs)
		r.failover()
	}
}

// eventsLoop keeps the SSE stream open, reconnecting with jittered backoff
// from BackoffMin to BackoffMax. A stream that stayed up resets the backoff.
func (r *runner) eventsLoop(ctx context.Context) {
	backoff := r.d.BackoffMin
	for ctx.Err() == nil {
		opened := time.Now()
		err := r.cl.Events(ctx, client.Handlers{Config: func(ev proto.ConfigEvent) {
			r.contact()
			r.mu.Lock()
			stale := ev.Hash != r.appliedHash && ev.Hash != r.rejectedHash
			r.mu.Unlock()
			if stale {
				r.trigger()
			}
		}, Mesh: func() {
			r.contact()
			kick(r.meshKick)
		}, UDPRetry: r.retryUDP})
		if ctx.Err() != nil {
			return
		}
		r.serverError("event stream", err)
		if time.Since(opened) > 2*r.d.BackoffMax {
			backoff = r.d.BackoffMin
		}
		wait := backoff/2 + rand.N(backoff/2+1)
		select {
		case <-ctx.Done():
			return
		case <-time.After(wait):
		}
		backoff = min(2*backoff, r.d.BackoffMax)
		r.trigger() // the stream was down: something may have changed
	}
}

func (r *runner) pollLoop(ctx context.Context) {
	t := time.NewTicker(r.d.PollEvery)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			r.trigger()
		}
	}
}

// statusLoop is the heartbeat: it looks after the ways to the hubs, then has
// reportLoop report, so that a control plane that cannot be reached, or is
// slow to answer, holds up only the report.
func (r *runner) statusLoop(ctx context.Context) {
	every := r.d.StatusEvery
	t := time.NewTicker(every)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		case <-r.statusKick:
		}
		// The hello's heartbeat is the longest the control plane waits
		// between two (amendment A50); --status-every may only shorten it.
		if hb := time.Duration(r.cl.Session().Heartbeat) * time.Second; hb > 0 && hb < r.d.StatusEvery && hb != every {
			every = hb
			t.Reset(every)
		}
		// A hub that sends nothing on one way is tried on its next (M8,
		// amendments A57, A59), at every heartbeat, whether the server
		// answers or not; the same call samples what each peer sent.
		r.failover()
		kick(r.reportKick)
	}
}

// reportLoop sends the heartbeat's status report. Without a session there is
// nobody to take one, so none is sent: the hello that gets a session kicks
// the heartbeat.
func (r *runner) reportLoop(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case <-r.reportKick:
		}
		if !r.cl.HasSession() {
			continue
		}
		sentAt := r.d.Now()
		rep := r.report()
		resp, err := r.cl.Status(ctx, rep)
		if err != nil {
			r.serverError("status report", err)
			continue
		}
		r.contact()
		r.confirm(sentAt)
		r.mu.Lock()
		r.controlVersion = resp.ControlVersion
		missed := resp.ConfigHash != "" && resp.ConfigHash != r.appliedHash && resp.ConfigHash != r.failedHash &&
			resp.ConfigHash != r.rejectedHash
		r.mu.Unlock()
		if missed {
			r.trigger()
		}
	}
}

// report builds the heartbeat.
func (r *runner) report() proto.StatusReport {
	r.mu.Lock()
	rep := proto.StatusReport{AgentVersion: r.d.Version, WGBackend: r.backend, Peers: []proto.PeerStatus{},
		Errors: slices.Clone(r.errs), Degraded: slices.Clone(r.degraded), DNS: r.dnsState, Families: slices.Clone(r.families)}
	if r.rollback != nil {
		rb := *r.rollback
		rep.Rollback = &rb
	}
	applied := r.applied
	if applied != nil {
		rep.AppliedVersion, rep.AppliedHash = applied.Version, r.appliedHash
	}
	r.mu.Unlock()
	if applied != nil {
		// Not behind an apply: the heartbeat goes without the peers rather
		// than late (amendment A50).
		switch peers, err := r.engine.TryStats(*applied); {
		case errors.Is(err, apply.ErrBusy):
		case err != nil:
			rep.Errors = append(rep.Errors, "read peer status: "+err.Error())
		default:
			rep.Peers = peers
		}
	}
	if len(rep.Errors) > 32 {
		rep.Errors = rep.Errors[:32]
	}
	for i, e := range rep.Errors {
		rep.Errors[i] = oneLine(e)
	}
	return rep
}

// oneLine fits an error into a status report, which the server validates as
// text: valid UTF-8, no control characters, at most 1 KiB.
func oneLine(s string) string {
	s = strings.Map(func(c rune) rune {
		if unicode.IsControl(c) {
			return ' '
		}
		return c
	}, strings.ToValidUTF8(s, "?"))
	if len(s) > 1024 {
		s = s[:1024]
		for !utf8.ValidString(s) {
			s = s[:len(s)-1]
		}
	}
	return s
}

func (r *runner) localStatus(context.Context) (proto.LocalStatus, error) {
	rep := r.report()
	r.mu.Lock()
	defer r.mu.Unlock()
	st := proto.LocalStatus{
		Node:   proto.Self{ID: r.enr.NodeID, Name: r.enr.Name, Role: r.enr.Role},
		MeshIP: r.enr.MeshIP, Server: r.enr.Server, AgentVersion: r.d.Version, WGBackend: rep.WGBackend,
		AppliedVersion: rep.AppliedVersion, AppliedHash: rep.AppliedHash, Peers: rep.Peers,
		Errors: rep.Errors, Degraded: rep.Degraded, Rollback: rep.Rollback, DNS: rep.DNS,
	}
	if !r.appliedAt.IsZero() {
		st.AppliedAt = r.appliedAt.Unix()
	}
	if !r.lastContact.IsZero() {
		st.LastContact = r.lastContact.Unix()
	}
	st.ControlVersion = r.controlVersion
	st.Update = updateHint(runtime.GOOS, r.d.Image, r.enr.Server, r.d.Version, r.controlVersion)
	if r.applied != nil && r.applied.Exit != nil {
		st.Exit, st.ExitChoices = r.applied.Exit.Via, slices.Clone(r.applied.Exit.Choices)
	}
	if r.applied != nil {
		st.MTU = r.applied.Interface.MTU
		// The node's address is the config's: it moves (amendment A41). An
		// IPv6-only node shows its IPv6 one (M8).
		if p, err := netip.ParsePrefix(cmp.Or(r.applied.Interface.Address, r.applied.Interface.Address6)); err == nil {
			st.MeshIP = p.Addr().String()
		}
		if r.applied.DNS != nil {
			st.Zone = r.applied.DNS.Zone
		}
		if r.enr.Role == proto.RoleSpoke && len(r.applied.Peers) > 0 {
			st.Keepalive = r.applied.Peers[0].Keepalive
		}
	}
	return st, nil
}

// prefs relays a local change of this node's settings (`meshctl exit`) to the
// server as a signed request (amendment A10), then fetches the config that
// carries it at once rather than waiting for the event.
func (r *runner) prefs(ctx context.Context, req proto.PrefsRequest) (proto.PrefsResponse, error) {
	resp, err := r.cl.Prefs(ctx, req)
	if err != nil {
		var ce *client.Error
		if errors.Is(err, client.ErrNoSession) {
			return proto.PrefsResponse{}, &localapi.Refusal{Status: http.StatusServiceUnavailable, Code: proto.CodeSession, Message: err.Error()}
		}
		if errors.As(err, &ce) {
			if ce.Definitive {
				r.serverError("change the node's settings", err)
			}
			return proto.PrefsResponse{}, &localapi.Refusal{Status: ce.Status, Code: ce.Code, Message: ce.Message}
		}
		return proto.PrefsResponse{}, err
	}
	r.contact()
	r.trigger()
	return resp, nil
}

// PipeName is the local API on Windows (amendment A7): the first mesh's.
const PipeName = `\\.\pipe\meshctl-agent`

// Pipe is the local API's named pipe of the agent of a mesh in slot s
// (amendment A49): PipeName, PipeName-1, ...
func Pipe(s proto.Slot) string {
	if s == 0 {
		return PipeName
	}
	return fmt.Sprintf("%s-%d", PipeName, s)
}

// DefaultSocket is the local API socket for a data dir on goos: on Windows
// the named pipe of the slot the data dir's node joined (slot 0's before a
// join, or when its enrollment cannot be read); for a mesh's data dir under
// /var/lib/meshctl, /run/meshctl/<mesh>.sock in the runtime dir the unit
// makes (amendment A51); else inside the data dir.
func DefaultSocket(goos, dataDir string) string {
	switch {
	case goos == "windows":
		e, _ := (&state.Dir{Path: dataDir}).Enrollment() // read only; the zero value is slot 0
		return Pipe(e.Slot)
	case path.Dir(dataDir) == "/var/lib/meshctl":
		return MeshSocket(path.Base(dataDir))
	}
	return filepath.Join(dataDir, "agent.sock")
}

// MeshSocket is the local API socket of a mesh's agent installed on a Linux
// host, in the runtime dir its unit makes (amendments A51, A56), wherever
// its data dir is.
func MeshSocket(mesh string) string { return "/run/meshctl/" + mesh + ".sock" }
