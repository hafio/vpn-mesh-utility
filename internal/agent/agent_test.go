package agent

import (
	"context"
	"crypto/ed25519"
	cryptorand "crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/netip"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/hafio/vpn-mesh-utility/internal/agent/agentfake"
	"github.com/hafio/vpn-mesh-utility/internal/agent/apply"
	"github.com/hafio/vpn-mesh-utility/internal/agent/exitmode"
	"github.com/hafio/vpn-mesh-utility/internal/agent/hostid"
	"github.com/hafio/vpn-mesh-utility/internal/agent/localapi"
	"github.com/hafio/vpn-mesh-utility/internal/agent/logbuf"
	"github.com/hafio/vpn-mesh-utility/internal/agent/names"
	"github.com/hafio/vpn-mesh-utility/internal/agent/policy"
	"github.com/hafio/vpn-mesh-utility/internal/agent/relay"
	"github.com/hafio/vpn-mesh-utility/internal/agent/state"
	"github.com/hafio/vpn-mesh-utility/internal/agent/wg"
	"github.com/hafio/vpn-mesh-utility/internal/proto"
	"github.com/hafio/vpn-mesh-utility/internal/testfix"
	"github.com/hafio/vpn-mesh-utility/internal/validate"
)

// vps1 is what the agent of vps-1 checks its control plane's answers with.
var vps1 = testfix.Pinned(testfix.VPS1.ID)

// fakeServer speaks the agent API for one node and checks every signature
// against that node's identity key. The agent tests cannot import the real
// server (TestModuleBoundaries), so this is the contract seen from the agent.
type fakeServer struct {
	t   *testing.T
	pub ed25519.PublicKey
	// refuse, when set, is the error every signed call is answered with;
	// a definitive one is signed (amendment A50) unless unsigned is set, as
	// a proxy forging it would send it.
	refuse   *proto.ErrorBody
	unsigned bool

	mu      sync.Mutex
	cfg     proto.NodeConfig
	reports []proto.StatusReport
	push    chan proto.ConfigEvent
	// statusDown makes status answer 503, as a server the new config cut
	// off would look to safe apply.
	statusDown bool
	// prefs answers POST prefs; nil answers 404.
	prefs func(proto.PrefsRequest) (proto.PrefsResponse, *proto.ErrorBody)
	// mesh answers GET mesh, nil 503; meshAsked counts the calls.
	mesh      *proto.MeshView
	meshAsked int
	// nudge sends a mesh event; names records every PUT names, and
	// namesRefuse answers the next one with an error.
	nudge       chan struct{}
	names       []proto.NamesRequest
	namesRefuse *proto.ErrorBody
	// hello answers a hello (amendment A50); nil grants the node its
	// fixture session. hellos counts them, alive keeps every nonce answered
	// and byes counts goodbyes.
	hello  func() (*proto.HelloResponse, *proto.ErrorBody)
	hellos int
	alive  []string
	byes   int
	// lose answers the next status 409 session; challenge goes out on
	// every status answer.
	lose      bool
	challenge string
}

func newFakeServer(t *testing.T, pub ed25519.PublicKey, cfg proto.NodeConfig, refuse *proto.ErrorBody) (*fakeServer, *httptest.Server) {
	f := &fakeServer{t: t, pub: pub, cfg: cfg, refuse: refuse, push: make(chan proto.ConfigEvent, 4), nudge: make(chan struct{}, 1)}
	mux := http.NewServeMux()
	mux.HandleFunc("GET "+proto.PathConfig, f.config)
	mux.HandleFunc("GET "+proto.PathEvents, f.events)
	mux.HandleFunc("POST "+proto.PathStatus, f.status)
	mux.HandleFunc("POST "+proto.PathPrefs, f.prefsHandler)
	mux.HandleFunc("GET "+proto.PathMesh, f.meshHandler)
	mux.HandleFunc("PUT "+proto.PathNames, f.namesHandler)
	mux.HandleFunc("POST "+proto.PathHello, f.helloHandler)
	mux.HandleFunc("POST "+proto.PathAlive, f.aliveHandler)
	mux.HandleFunc("POST "+proto.PathBye, f.byeHandler)
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return f, srv
}

func (f *fakeServer) verify(w http.ResponseWriter, r *http.Request) ([]byte, bool) {
	body, _ := io.ReadAll(r.Body)
	s, err := proto.ParseSigned(r.Header)
	if err == nil {
		err = s.Verify(f.pub, r.Method, r.URL.RequestURI(), body, time.Now())
	}
	if err != nil {
		f.t.Errorf("%s %s: %v", r.Method, r.URL.Path, err)
		w.WriteHeader(http.StatusUnauthorized)
		return nil, false
	}
	if f.refuse != nil {
		status, eb := http.StatusUnauthorized, *f.refuse
		switch {
		case eb.Code == proto.CodeNodeDisabled:
			status = http.StatusForbidden
		case proto.Definitive(eb.Code):
			status, eb.ServerTime = http.StatusForbidden, time.Now().Unix()
			if !f.unsigned {
				w.Header().Set(proto.HeaderRefusalSignature, proto.SignRefusal(testfix.ConfigKey(), s.NodeID, eb.Code, s.Nonce, eb.ServerTime))
			}
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_ = json.NewEncoder(w).Encode(eb)
		return nil, false
	}
	return body, true
}

// signed answers 200 with v as the control plane signs it (amendment A50):
// for the node that asked, in slot, bound to the request's nonce.
func signed(w http.ResponseWriter, r *http.Request, kind string, slot proto.Slot, v any) {
	b, _ := json.Marshal(v)
	b = append(b, '\n')
	node, _ := strconv.ParseInt(r.Header.Get(proto.HeaderNode), 10, 64)
	w.Header().Set(proto.HeaderConfigSignature, proto.SignBody(testfix.ConfigKey(), kind, node, slot, r.Header.Get(proto.HeaderNonce), b))
	_, _ = w.Write(b)
}

func (f *fakeServer) helloHandler(w http.ResponseWriter, r *http.Request) {
	body, ok := f.verify(w, r)
	if !ok {
		return
	}
	var req proto.HelloRequest
	if err := json.Unmarshal(body, &req); err != nil || req.Validate() != nil {
		f.t.Errorf("hello %s: %v", body, err)
	}
	node, _ := strconv.ParseInt(r.Header.Get(proto.HeaderNode), 10, 64)
	resp := &proto.HelloResponse{Session: testfix.Session(node), Ticket: testfix.Ticket(node), Heartbeat: proto.Heartbeat}
	var eb *proto.ErrorBody
	f.mu.Lock()
	f.hellos++
	if f.hello != nil {
		resp, eb = f.hello()
	}
	f.mu.Unlock()
	if eb != nil {
		status := http.StatusConflict
		if proto.Definitive(eb.Code) {
			status, eb.ServerTime = http.StatusForbidden, time.Now().Unix()
			w.Header().Set(proto.HeaderRefusalSignature, proto.SignRefusal(testfix.ConfigKey(), node, eb.Code, r.Header.Get(proto.HeaderNonce), eb.ServerTime))
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_ = json.NewEncoder(w).Encode(eb)
		return
	}
	_ = json.NewEncoder(w).Encode(resp)
}

func (f *fakeServer) aliveHandler(w http.ResponseWriter, r *http.Request) {
	body, ok := f.verify(w, r)
	if !ok {
		return
	}
	var req proto.AliveRequest
	_ = json.Unmarshal(body, &req) // a malformed one is recorded as empty
	f.mu.Lock()
	f.alive = append(f.alive, req.Nonce)
	f.mu.Unlock()
	w.WriteHeader(http.StatusNoContent)
}

func (f *fakeServer) byeHandler(w http.ResponseWriter, r *http.Request) {
	if _, ok := f.verify(w, r); !ok {
		return
	}
	f.mu.Lock()
	f.byes++
	f.mu.Unlock()
	w.WriteHeader(http.StatusNoContent)
}

// sessions is how many hellos and goodbyes the server saw, and the
// challenges answered.
func (f *fakeServer) sessions() (hellos, byes int, alive []string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.hellos, f.byes, slices.Clone(f.alive)
}

func (f *fakeServer) set(cfg proto.NodeConfig) proto.ConfigEvent {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.cfg = cfg
	h, _ := cfg.Hash()
	return proto.ConfigEvent{Version: cfg.Version, Hash: h}
}

func (f *fakeServer) config(w http.ResponseWriter, r *http.Request) {
	if _, ok := f.verify(w, r); !ok {
		return
	}
	f.mu.Lock()
	cfg := f.cfg
	f.mu.Unlock()
	h, _ := cfg.Hash()
	w.Header().Set("ETag", proto.ETag(h))
	if r.Header.Get("If-None-Match") == proto.ETag(h) {
		w.WriteHeader(http.StatusNotModified)
		return
	}
	signed(w, r, proto.SignedConfig, cfg.Node.Slot, cfg)
}

func (f *fakeServer) events(w http.ResponseWriter, r *http.Request) {
	if _, ok := f.verify(w, r); !ok {
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	rc := http.NewResponseController(w)
	_ = proto.WriteRetry(w, time.Second)
	_ = rc.Flush()
	for {
		select {
		case <-r.Context().Done():
			return
		case ev := <-f.push:
			b, _ := json.Marshal(ev)
			if proto.WriteEvent(w, proto.Event{Name: proto.EventConfig, Data: b}) != nil || rc.Flush() != nil {
				return
			}
		case <-f.nudge:
			if proto.WriteEvent(w, proto.Event{Name: proto.EventMesh, Data: []byte("{}")}) != nil || rc.Flush() != nil {
				return
			}
		}
	}
}

func (f *fakeServer) namesHandler(w http.ResponseWriter, r *http.Request) {
	body, ok := f.verify(w, r)
	if !ok {
		return
	}
	var req proto.NamesRequest
	if err := json.Unmarshal(body, &req); err != nil || req.Validate() != nil {
		f.t.Errorf("names %s: %v", body, err)
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if eb := f.namesRefuse; eb != nil {
		f.namesRefuse = nil
		w.WriteHeader(http.StatusConflict)
		_ = json.NewEncoder(w).Encode(eb)
		return
	}
	f.names = append(f.names, req)
	resp := proto.NamesResponse{Stored: len(req.Names)}
	for _, n := range req.Names {
		if n.Name == "vps-1" {
			resp.Dropped = append(resp.Dropped, proto.DroppedName{Name: n.Name, IP: n.IP, Reason: "node vps-1 has this name"})
		}
	}
	_ = json.NewEncoder(w).Encode(resp)
}

func (f *fakeServer) namesPut() []proto.NamesRequest {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Clone(f.names)
}

func (f *fakeServer) status(w http.ResponseWriter, r *http.Request) {
	body, ok := f.verify(w, r)
	if !ok {
		return
	}
	var rep proto.StatusReport
	if err := json.Unmarshal(body, &rep); err != nil || rep.Validate() != nil {
		f.t.Errorf("status report %s: %v", body, err)
	}
	f.mu.Lock()
	if f.lose {
		f.lose = false
		f.mu.Unlock()
		w.WriteHeader(http.StatusConflict)
		_ = json.NewEncoder(w).Encode(proto.ErrorBody{Code: proto.CodeSession, Message: "say hello"})
		return
	}
	if f.challenge != "" {
		w.Header().Set(proto.HeaderChallenge, f.challenge)
	}
	if f.statusDown {
		f.mu.Unlock()
		w.WriteHeader(http.StatusServiceUnavailable)
		_ = json.NewEncoder(w).Encode(proto.ErrorBody{Code: proto.CodeInternal, Message: "down"})
		return
	}
	f.reports = append(f.reports, rep)
	h, _ := f.cfg.Hash()
	resp := proto.StatusResponse{ConfigVersion: f.cfg.Version, ConfigHash: h, ControlVersion: "v1.0.1"}
	f.mu.Unlock()
	_ = json.NewEncoder(w).Encode(resp)
}

func (f *fakeServer) prefsHandler(w http.ResponseWriter, r *http.Request) {
	body, ok := f.verify(w, r)
	if !ok {
		return
	}
	var req proto.PrefsRequest
	if err := json.Unmarshal(body, &req); err != nil || f.prefs == nil {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	resp, refuse := f.prefs(req)
	if refuse != nil {
		w.WriteHeader(http.StatusConflict)
		_ = json.NewEncoder(w).Encode(refuse)
		return
	}
	_ = json.NewEncoder(w).Encode(resp)
}

func (f *fakeServer) meshHandler(w http.ResponseWriter, r *http.Request) {
	if _, ok := f.verify(w, r); !ok {
		return
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	f.meshAsked++
	if f.mesh == nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		_ = json.NewEncoder(w).Encode(proto.ErrorBody{Code: proto.CodeInternal, Message: "the server is down"})
		return
	}
	signed(w, r, proto.SignedMesh, f.cfg.Node.Slot, f.mesh)
}

func (f *fakeServer) setMesh(v *proto.MeshView) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.mesh = v
}

func (f *fakeServer) meshCalls() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.meshAsked
}

func (f *fakeServer) setStatusDown(down bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.statusDown = down
}

func (f *fakeServer) lastReport() (proto.StatusReport, bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if len(f.reports) == 0 {
		return proto.StatusReport{}, false
	}
	return f.reports[len(f.reports)-1], true
}

// newDir is a data dir with keys, as `agent join` creates them.
func newDir(t *testing.T) (*state.Dir, ed25519.PublicKey) {
	t.Helper()
	dir, err := state.Open(filepath.Join(shortTemp(t), "data"))
	if err != nil {
		t.Fatal(err)
	}
	keys := state.NewKeys()
	if err := dir.SaveKeys(keys); err != nil {
		t.Fatal(err)
	}
	return dir, keys.Identity.Public().(ed25519.PublicKey)
}

// enroll records the enrollment `agent join` would have written for vps-1.
func enroll(t *testing.T, dir *state.Dir, server string) { enrollAs(t, dir, server, testfix.VPS1) }

// It also leaves what a run on this machine leaves (amendment A50): the
// session, and the machine the data dir ran on, so the cache is applied at
// boot; each dir is a mesh of its own, so agents of several tests never
// share a mesh lock.
func enrollAs(t *testing.T, dir *state.Dir, server string, n testfix.Node) {
	t.Helper()
	uuid := make([]byte, 16)
	_, _ = cryptorand.Read(uuid) // never fails
	if err := dir.SaveEnrollment(state.Enrollment{Server: server, NodeID: n.ID, Name: n.Name, Role: n.Role, MeshIP: n.MeshIP,
		ConfigKey: testfix.ConfigKeyB64(), MeshUUID: hex.EncodeToString(uuid)}); err != nil {
		t.Fatal(err)
	}
	ranHere(t, dir, n.ID)
}

// testMachine is the machine id of the tests' host.
const testMachine = "4c4c4544004d3110804ac2c04f4a3332"

func testMachineID() (string, error) { return testMachine, nil }

// ranHere writes what a run of node on this machine leaves in its data
// dir: host.json and session.json.
func ranHere(t *testing.T, dir *state.Dir, node int64) {
	t.Helper()
	if err := dir.SaveHost(state.Host{Machine: hostid.Local(testMachine)}); err != nil {
		t.Fatal(err)
	}
	if err := dir.SaveSession(state.Session{Session: testfix.Session(node), Ticket: testfix.Ticket(node), Heartbeat: proto.Heartbeat}); err != nil {
		t.Fatal(err)
	}
}

// joinedTo is a data dir enrolled with a fake server serving cfg.
func joinedTo(t *testing.T, cfg proto.NodeConfig) (*state.Dir, *fakeServer) {
	t.Helper()
	dir, pub := newDir(t)
	f, srv := newFakeServer(t, pub, cfg, nil)
	enroll(t, dir, srv.URL)
	return dir, f
}

// syncBuffer is a log sink the agent's goroutines may share.
type syncBuffer struct {
	mu sync.Mutex
	b  strings.Builder
}

func (s *syncBuffer) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.Write(p)
}

func (s *syncBuffer) String() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.String()
}

func shortTemp(t *testing.T) string {
	t.Helper()
	d, err := os.MkdirTemp("", "mag")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(d) })
	return d
}

func eventually(t *testing.T, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for %s", what)
}

type rig struct {
	host   *agentfake.Host
	policy *agentfake.Policy
	dns    *agentfake.DNS
	fw     *agentfake.Firewall
	kernel *agentfake.Kernel
	deps   Deps
	done   chan error
	cancel context.CancelFunc
}

// stop ends the run and waits for it, as a service manager does before it
// starts the agent again: until then the data dir is the old run's.
func (r *rig) stop(t *testing.T) {
	t.Helper()
	r.cancel()
	select {
	case err := <-r.done:
		r.done <- err // for the cleanup
	case <-time.After(10 * time.Second):
		t.Fatal("Run did not stop")
	}
}

func start(t *testing.T, dir *state.Dir, socket string) *rig {
	t.Helper()
	return startWith(t, dir, socket, nil)
}

func startLogged(t *testing.T, dir *state.Dir, socket string, log *slog.Logger) *rig {
	t.Helper()
	return startWith(t, dir, socket, func(d *Deps) { d.Log = log })
}

// A hub runs the TCP fallback's listening end, a spoke its dialling one,
// whose connections pass the tunnel (amendment A57): marked as the agent's
// WireGuard is, and bound to the default route's interface on a host that
// knows it.
func TestTCPFallbackEnds(t *testing.T) {
	for _, role := range []proto.Role{proto.RoleHub, proto.RoleSpoke} {
		d := Deps{Host: agentfake.NewHost(), Routes: agentfake.NewRoutes(), Exit: &agentfake.Policy{}, Sysctl: &agentfake.Sysctl{},
			MeshFirewall: &policy.Enforcer{K: &agentfake.Kernel{}}, NoFirewall: true, DNS: &agentfake.DNS{}, Containers: agentfake.NewNet()}
		if _, _, _, err := d.onHost(nil, state.Enrollment{Role: role}); err != nil {
			t.Fatal(err)
		}
		_, server := d.TCPServer.(*relay.Server)
		_, client := d.TCPClient.(*relay.Client)
		if server != (role == proto.RoleHub) || client != (role == proto.RoleSpoke) {
			t.Errorf("%s: TCPServer %T, TCPClient %T", role, d.TCPServer, d.TCPClient)
		}
	}
	if b := bypass(agentfake.NewHost()); b.Mark != proto.FwMark || b.IfIndex != nil {
		t.Errorf("bypass on Linux = %+v", b)
	}
	if idx, err := bypass(routedHost{agentfake.NewHost()}).IfIndex(false); err != nil || idx != 7 {
		t.Errorf("bypass on a host that knows its default route = %d, %v", idx, err)
	}
}

// routedHost knows the interface of its default route, as Windows' does.
type routedHost struct{ *agentfake.Host }

func (routedHost) DefaultIfIndex(bool) (uint32, error) { return 7, nil }

// startWith runs the agent on fakes; edit adjusts its Deps first.
func startWith(t *testing.T, dir *state.Dir, socket string, edit func(*Deps)) *rig {
	t.Helper()
	r := &rig{host: agentfake.NewHost(), policy: &agentfake.Policy{}, dns: &agentfake.DNS{}, fw: &agentfake.Firewall{}, kernel: &agentfake.Kernel{},
		done: make(chan error, 1)}
	r.deps = Deps{DataDir: dir.Path, Socket: socket, Version: "v1.0.0", Host: r.host, Routes: agentfake.NewRoutes(),
		Exit: r.policy, Sysctl: &agentfake.Sysctl{}, MeshFirewall: &policy.Enforcer{K: r.kernel}, Firewall: r.fw, DNS: r.dns,
		Containers: agentfake.NewNet(), PollEvery: 50 * time.Millisecond, StatusEvery: 50 * time.Millisecond,
		BackoffMin: 10 * time.Millisecond, BackoffMax: 50 * time.Millisecond, MachineID: testMachineID, HelloRetry: 10 * time.Millisecond,
		RuntimeSocket: RuntimeOff} // never the host's container runtime
	if edit != nil {
		edit(&r.deps)
	}
	ctx, cancel := context.WithCancel(context.Background())
	r.cancel = cancel
	go func() { r.done <- Run(ctx, r.deps) }()
	t.Cleanup(func() {
		cancel()
		select {
		case <-r.done:
		case <-time.After(10 * time.Second):
			t.Error("Run did not stop")
		}
	})
	return r
}

func (r *rig) peers() int {
	d, ok := r.host.DeviceOf(Interface)
	if !ok {
		return -1
	}
	return len(d.Peers)
}

func TestRunFollowsTheServer(t *testing.T) {
	cfg := testfix.ServerConfig()
	dir, f := joinedTo(t, cfg)
	sock := filepath.Join(dir.Path, "agent.sock")
	r := start(t, dir, sock)

	want, _ := cfg.Hash()
	eventually(t, "the first config and its report", func() bool {
		rep, ok := f.lastReport()
		return r.peers() == 2 && ok && rep.AppliedHash == want && rep.AppliedVersion == 3
	})

	next := testfix.ServerConfig()
	next.Version = 4
	next.Peers = next.Peers[:1]
	f.push <- f.set(next)
	eventually(t, "the pushed change", func() bool { return r.peers() == 1 })
	eventually(t, "the cache to hold v4", func() bool {
		c, err := dir.Config(vps1)
		return err == nil && c != nil && c.Version == 4
	})

	st, err := localapi.NewClient(sock).Status(context.Background())
	if err != nil || st.Node.Name != "vps-1" || st.AppliedVersion != 4 || st.LastContact == 0 {
		t.Fatalf("local status %+v, %v", st, err)
	}
	// The agent (v1.0.0) is older than the control plane (v1.0.1): its
	// status says how to update (amendment A61).
	eventually(t, "the control plane's version and the update", func() bool {
		st, err := localapi.NewClient(sock).Status(context.Background())
		return err == nil && st.ControlVersion == "v1.0.1" && strings.Contains(st.Update, st.Server+"/update.")
	})
}

// A node on an older release than the control plane's is told how to
// update: from its image, on Windows with update.ps1, else update.sh; one
// on the same or a newer release, a dev build, or one that has not heard
// the control plane's version is told nothing (amendment A61).
func TestUpdateHint(t *testing.T) {
	const server = "https://mesh.example.com"
	for _, c := range []struct {
		goos     string
		image    bool
		own, ctl string
		want     string
	}{
		{"linux", false, "v1.0.0", "v1.0.1", "curl -fsSL https://mesh.example.com/update.sh | sudo sh"},
		{"windows", false, "v1.0.0", "v1.0.1", "in an elevated PowerShell, irm https://mesh.example.com/update.ps1 | iex"},
		{"linux", true, "v1.0.0-rc10", "v1.0.0-rc11",
			"set the container's image to ghcr.io/hafio/vpn-mesh-utility:1.0.0-rc11, then start it again (docker compose up -d)"},
		{"linux", false, "v1.0.1", "v1.0.1", ""},
		{"linux", false, "v1.0.2", "v1.0.1", ""},
		{"linux", false, "dev", "v1.0.1", ""},
		{"linux", false, "v1.0.0", "", ""},
	} {
		if got := updateHint(c.goos, c.image, server, c.own, c.ctl); got != c.want {
			t.Errorf("updateHint(%s, %v, %s, %s) = %q, want %q", c.goos, c.image, c.own, c.ctl, got, c.want)
		}
	}
}

// The agent of a mesh in slot 2 (amendment A49) applies its mesh's config
// on the slot's interface, wg2, and its local UI's default is the slot's
// port.
func TestRunNamesItsSlot(t *testing.T) {
	cfg := testfix.ServerConfig()
	cfg.Node.Slot = 2
	dir, pub := newDir(t)
	_, srv := newFakeServer(t, pub, cfg, nil)
	n := testfix.VPS1
	if err := dir.SaveEnrollment(state.Enrollment{Server: srv.URL, NodeID: n.ID, Name: n.Name, Role: n.Role, MeshIP: n.MeshIP,
		Mesh: "lab", Slot: 2, ConfigKey: testfix.ConfigKeyB64()}); err != nil {
		t.Fatal(err)
	}
	r := start(t, dir, "")
	eventually(t, "the config on wg2", func() bool {
		d, ok := r.host.DeviceOf("wg2")
		return ok && len(d.Peers) == len(cfg.Peers)
	})
	if _, ok := r.host.DeviceOf(Interface); ok {
		t.Fatal("slot 2's agent made wg0")
	}
	if got := uiListen(UIAuto, 2); got != "127.0.0.1:7445" {
		t.Errorf("slot 2's UI = %s", got)
	}
	if got := uiListen("127.0.0.1:9000", 2); got != "127.0.0.1:9000" {
		t.Errorf("a UI address given = %s", got)
	}
}

// The poll covers a proxy that swallows the stream (amendment A16).
func TestRunPollsWhenTheStreamIsSilent(t *testing.T) {
	dir, f := joinedTo(t, testfix.ServerConfig())
	r := start(t, dir, "")
	eventually(t, "the first config", func() bool { return r.peers() == 2 })
	next := testfix.ServerConfig()
	next.Version = 5
	next.Peers = next.Peers[1:]
	f.set(next) // no event
	eventually(t, "the polled change", func() bool { return r.peers() == 1 })
}

func TestRunBootsFromTheCacheWithoutTheServer(t *testing.T) {
	dir, _ := newDir(t)
	enroll(t, dir, "http://127.0.0.1:1") // nothing listens there
	if err := dir.SaveConfig(testfix.SignedConfig(testfix.ServerConfig())); err != nil {
		t.Fatal(err)
	}
	r := start(t, dir, "")
	eventually(t, "the cached config on the interface", func() bool { return r.peers() == 2 })
}

func TestRunKeepsTheOldConfigWhenANewOneFails(t *testing.T) {
	dir, f := joinedTo(t, testfix.ServerConfig())
	r := start(t, dir, "")
	eventually(t, "the first config", func() bool { return r.peers() == 2 })

	bad := testfix.ServerConfig()
	bad.Version = 6
	bad.Interface.MTU = 9000 // refused by validation, before the host is touched
	f.push <- f.set(bad)
	eventually(t, "the failure in a report", func() bool {
		rep, ok := f.lastReport()
		return ok && len(rep.Errors) > 0 && strings.Contains(rep.Errors[0], "validate") && rep.AppliedVersion == 3
	})
	if r.peers() != 2 {
		t.Fatal("a refused config changed the interface")
	}
	if c, _ := dir.Config(vps1); c == nil || c.Version != 3 {
		t.Fatal("a refused config replaced the cache")
	}
}

// A config whose mesh firewall the kernel refuses is followed at once by the
// one before it, long before the drift check: its MTU, its peers under its
// table, reported with why, and nothing for safe apply to confirm. With the
// table gone too, that one cannot be put back and no peer is left; the next
// config that applies brings them back (amendment A66).
func TestRefusedTablePutsThePreviousConfigBack(t *testing.T) {
	hub := func(version int64, mtu, peers int) proto.NodeConfig {
		c := testfix.ServerConfig()
		c.Version, c.Interface.MTU, c.Peers = version, mtu, c.Peers[:peers]
		c.Policy = testfix.Policy()
		c.Policy.Rules = c.Policy.Rules[:2+peers]
		return c
	}
	dir, f := joinedTo(t, hub(3, 1400, 1))
	var logs syncBuffer
	r := startLogged(t, dir, "", slog.New(slog.NewTextHandler(&logs, nil)))
	eventually(t, "v3", func() bool { return r.peers() == 1 })
	_, table := r.kernel.Holds()

	r.kernel.SetReplaceErr(errors.New("no buffer space available"))
	f.push <- f.set(hub(4, 1390, 2))
	eventually(t, "v3 put back", func() bool { return strings.Contains(logs.String(), "the previous one is back in place") })
	l, _ := r.host.Link(Interface)
	if _, holds := r.kernel.Holds(); l.MTU != 1400 || r.peers() != 1 || holds != table {
		t.Fatalf("after v4 failed: MTU %d, %d peers, table %s; want v3's 1400, 1, %s", l.MTU, r.peers(), holds, table)
	}
	eventually(t, "the failure in a report", func() bool {
		rep, ok := f.lastReport()
		return ok && len(rep.Errors) == 1 && strings.Contains(rep.Errors[0], "apply step policy") && rep.AppliedVersion == 3
	})
	if c, _ := dir.Config(vps1); c == nil || c.Version != 3 || pendingExists(dir) {
		t.Fatalf("cached config %+v, pending %v; want v3 and none", c, pendingExists(dir))
	}

	r.kernel.Flush()
	f.push <- f.set(hub(5, 1380, 2))
	eventually(t, "v3 not put back", func() bool { return strings.Contains(logs.String(), "the previous one could not be put back") })
	if r.peers() != 0 {
		t.Fatalf("%d peers without a table", r.peers())
	}
	eventually(t, "both failures in a report", func() bool {
		rep, ok := f.lastReport()
		return ok && len(rep.Errors) == 2 && strings.Contains(rep.Errors[0], "has no peers") && strings.Contains(rep.Errors[1], "putting v3 back failed")
	})

	r.kernel.SetReplaceErr(nil)
	f.push <- f.set(hub(6, 1370, 2))
	eventually(t, "v6 with its peers and its table", func() bool {
		_, holds := r.kernel.Holds()
		return r.peers() == 2 && holds != "" && holds != table
	})
}

// An agent that starts over a hub's interface whose table is gone, and
// cannot install it, takes the peers off: nothing is relayed unfiltered. It
// tries again, and the peers are back with the table (amendment A66).
func TestRefusedTableAtStartLeavesNoPeers(t *testing.T) {
	cfg := testfix.ServerConfig()
	cfg.Policy = testfix.Policy()
	dir, _ := joinedTo(t, cfg)
	r := start(t, dir, "")
	eventually(t, "the config, cached", func() bool {
		c, _ := dir.Config(vps1)
		return r.peers() == 2 && c != nil
	})
	r.stop(t)
	if r.peers() != 2 {
		t.Fatalf("a stopped agent left %d peers", r.peers())
	}
	var logs syncBuffer
	kernel := &agentfake.Kernel{ReplaceErr: errors.New("operation not supported")}
	startWith(t, dir, "", func(d *Deps) {
		d.Host, d.MeshFirewall = r.host, &policy.Enforcer{K: kernel}
		d.Log = slog.New(slog.NewTextHandler(&logs, nil))
	})
	eventually(t, "the failure", func() bool { return strings.Contains(logs.String(), "there is no previous one to put back") })
	if r.peers() != 0 {
		t.Fatalf("%d peers without a table", r.peers())
	}
	kernel.SetReplaceErr(nil)
	eventually(t, "the peers back under a table", func() bool {
		_, mark := kernel.Holds()
		return r.peers() == 2 && mark != ""
	})
}

// exitless runs the laptop's agent on a host that cannot do exit mode yet,
// with the cached config of an exit via vps-2: it fails at start. The log is
// at debug level.
func exitless(t *testing.T, dir *state.Dir, logs *syncBuffer) *rig {
	t.Helper()
	if err := dir.SaveConfig(testfix.SignedConfig(withDNS(testfix.SpokeConfig("vps-2")))); err != nil {
		t.Fatal(err)
	}
	return startWith(t, dir, "", func(d *Deps) {
		d.Exit.(*agentfake.Policy).SetFail(errors.New("this host has no IPv4 default route"))
		d.Log = slog.New(slog.NewTextHandler(logs, &slog.HandlerOptions{Level: slog.LevelDebug}))
	})
}

// A cached config that fails at start, as a laptop's does before its Wi-Fi
// has a default route, is tried again until it applies: with the control
// plane away, and with one that sends the same config, which is left alone
// for five minutes once it failed too. The same failure is logged once
// (amendment A66).
func TestCachedConfigThatFailedAtStartIsTriedAgain(t *testing.T) {
	const failed, again = "cached config not applied", "the cached config still does not apply"
	for _, answers := range []bool{false, true} {
		t.Run(fmt.Sprintf("control plane answers %v", answers), func(t *testing.T) {
			dir, pub := newDir(t)
			server := "http://127.0.0.1:1" // nothing listens there
			if answers {
				_, srv := newFakeServer(t, pub, withDNS(testfix.SpokeConfig("vps-2")), nil)
				server = srv.URL
			}
			enrollAs(t, dir, server, testfix.Laptop)
			var logs syncBuffer
			r := exitless(t, dir, &logs)
			eventually(t, "tries that fail", func() bool {
				out := logs.String()
				return strings.Count(out, again) >= 2 && (!answers || strings.Contains(out, "source=server"))
			})
			if _, asked := r.dns.Last(); asked || r.peers() != 3 {
				t.Fatalf("while exit mode fails: DNS set up %v, %d peers", asked, r.peers())
			}

			r.policy.SetFail(nil)
			eventually(t, "exit mode and DNS", func() bool {
				rules, _ := r.policy.Rules()
				want, _ := r.dns.Last()
				return len(rules) == 4 && want.Exit
			})
			eventually(t, "the apply in the log", func() bool { return strings.Contains(logs.String(), "config applied") })
			time.Sleep(200 * time.Millisecond) // several tries, had they gone on
			r.stop(t)
			if n := strings.Count(logs.String(), failed); n != 1 {
				t.Errorf("the failure is logged %d times:\n%s", n, logs.String())
			}
			// The fake firewall counts the applies that got past exit mode.
			if n := len(r.fw.Applied); !answers && n != 1 {
				t.Errorf("the config was applied %d times", n)
			}
		})
	}
}

// A newer config from the control plane ends the tries of the cached one: it
// is not put back when the host could take it.
func TestNewerConfigReplacesACachedOneThatFailed(t *testing.T) {
	dir, pub := newDir(t)
	next := testfix.SpokeConfig("")
	next.Version = 6
	f, srv := newFakeServer(t, pub, next, nil)
	enrollAs(t, dir, srv.URL, testfix.Laptop)
	var logs syncBuffer
	r := exitless(t, dir, &logs)
	eventually(t, "v6 applied, reported and cached", func() bool {
		rep, ok := f.lastReport()
		c, _ := dir.Config(testfix.Pinned(testfix.Laptop.ID))
		return ok && rep.AppliedVersion == 6 && len(rep.Errors) == 0 && c != nil && c.Version == 6
	})
	if !strings.Contains(logs.String(), "cached config not applied") {
		t.Fatalf("the cached config did not fail first:\n%s", logs.String())
	}
	r.policy.SetFail(nil)
	time.Sleep(200 * time.Millisecond) // several tries, had they gone on
	if rules, _ := r.policy.Rules(); len(rules) != 0 {
		t.Fatalf("the cached config's exit came back: %v", rules)
	}
	if rep, _ := f.lastReport(); rep.AppliedVersion != 6 {
		t.Fatalf("v%d is applied, want v6", rep.AppliedVersion)
	}
}

// The try of a cached config that comes after a newer one applied, or after
// safe apply rolled it back, touches nothing.
func TestCachedConfigIsNotAppliedOver(t *testing.T) {
	cached, newer := version(3), version(4)
	hash, err := cached.Hash()
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		name string
		r    *runner
	}{
		{"a newer one applied", &runner{applied: &newer}},
		{"rolled back", &runner{rejectedHash: hash, unapplied: &cached}},
	} {
		h := agentfake.NewHost()
		c.r.d, c.r.log = Deps{Now: time.Now}, slog.New(slog.DiscardHandler)
		c.r.engine = apply.New(apply.Deps{Host: h, Routes: agentfake.NewRoutes(), Sysctl: &agentfake.Sysctl{}, Iface: Interface})
		before := c.r.applied
		c.r.applyCached(context.Background(), cached)
		if h.Mutations() != 0 || c.r.applied != before {
			t.Errorf("%s: the cached config was applied: %v", c.name, h.Calls)
		}
	}
}

// A spoke started with a cached exit dials the control plane past the tunnel
// every time, and has looked its address up and remembered it before the exit
// took the host's DNS; a hub, which has no exit, dials plainly and looks
// nothing up (amendment A62).
func TestControlPlaneIsDialledPastTheTunnel(t *testing.T) {
	control := netip.MustParseAddr("198.51.100.7")
	for _, c := range []struct {
		node testfix.Node
		cfg  proto.NodeConfig
		mark int
		// rules is how many of exit mode's rules each lookup found.
		rules []int
	}{
		{testfix.Laptop, testfix.SpokeConfig("vps-2"), proto.FwMark, []int{0}},
		{testfix.VPS1, testfix.ServerConfig(), 0, nil},
	} {
		t.Run(c.node.Name, func(t *testing.T) {
			dir, pub := newDir(t)
			f, srv := newFakeServer(t, pub, c.cfg, nil)
			_, port, err := net.SplitHostPort(srv.Listener.Addr().String())
			if err != nil {
				t.Fatal(err)
			}
			enrollAs(t, dir, "http://localhost:"+port, c.node)
			if err := dir.SaveConfig(testfix.SignedConfig(c.cfg)); err != nil {
				t.Fatal(err)
			}
			var (
				mu           sync.Mutex
				marks, rules []int
			)
			r := startWith(t, dir, "", func(d *Deps) {
				exit := d.Exit
				d.ControlLookup = func(context.Context, string) ([]netip.Addr, error) {
					have, _ := exit.Rules()
					mu.Lock()
					defer mu.Unlock()
					rules = append(rules, len(have))
					return []netip.Addr{control}, nil
				}
				d.ControlDial = func(ctx context.Context, b relay.Bypass, network, _ string) (net.Conn, error) {
					mu.Lock()
					marks = append(marks, b.Mark)
					mu.Unlock()
					return (&net.Dialer{}).DialContext(ctx, network, srv.Listener.Addr().String())
				}
			})
			eventually(t, "a report", func() bool { _, ok := f.lastReport(); return ok })
			r.stop(t)
			mu.Lock()
			defer mu.Unlock()
			if len(marks) == 0 || slices.ContainsFunc(marks, func(m int) bool { return m != c.mark }) {
				t.Errorf("dialled with the marks %v, want %d every time", marks, c.mark)
			}
			if !slices.Equal(rules, c.rules) {
				t.Errorf("exit mode's rules at each lookup: %v, want %v", rules, c.rules)
			}
			known, err := dir.ServerAddrs("localhost")
			if err != nil || slices.Contains(known, control) != (c.rules != nil) {
				t.Errorf("remembered %v, %v", known, err)
			}
		})
	}
}

// By default a way past the tunnel is a dialer that sets the socket up for
// it, and none is a plain one.
func TestControlNetDialer(t *testing.T) {
	if d := controlNetDialer(controlBypass(proto.RoleSpoke)); d.Control == nil {
		t.Error("a spoke's dialer leaves the socket alone")
	}
	if d := controlNetDialer(controlBypass(proto.RoleHub)); d.Control != nil || d.Timeout != controlDialTimeout {
		t.Errorf("a hub's dialer: %+v", d)
	}
}

// Where the control plane was reached is remembered in the data dir, so a
// node whose exit is dead finds it without DNS (amendment A62); a damaged
// file is ignored, and the log says so.
func TestControlPlaneAddressIsRemembered(t *testing.T) {
	dir, pub := newDir(t)
	_, srv := newFakeServer(t, pub, testfix.SpokeConfig(""), nil)
	_, port, err := net.SplitHostPort(srv.Listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	enrollAs(t, dir, "http://localhost:"+port, testfix.Laptop)
	r := startWith(t, dir, "", nil)
	want := []netip.Addr{netip.MustParseAddr("127.0.0.1")}
	eventually(t, "the config and the control plane's address", func() bool {
		got, err := dir.ServerAddrs("localhost")
		return r.peers() == 3 && err == nil && slices.Equal(got, want)
	})
	r.stop(t)

	enr, err := dir.Enrollment()
	if err != nil {
		t.Fatal(err)
	}
	var logs strings.Builder
	d := &Deps{Log: slog.New(slog.NewTextHandler(&logs, nil))}
	c, err := d.controlDialer(dir, enr, nil)
	if err != nil || !slices.Equal(c.Addrs(), want) || logs.Len() != 0 {
		t.Fatalf("the next run knows %v, %v; log %q", c.Addrs(), err, logs.String())
	}
	if err := os.WriteFile(filepath.Join(dir.Path, state.ServerFile), []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	c, err = d.controlDialer(dir, enr, nil)
	if err != nil || len(c.Addrs()) != 0 || !strings.Contains(logs.String(), "ignoring the control plane's remembered addresses") {
		t.Fatalf("a damaged %s: %v, %v; log %q", state.ServerFile, c.Addrs(), err, logs.String())
	}
}

// exitHost does exit mode itself, as the Windows host does, and records
// what it is to keep out of the tunnel.
type exitHost struct {
	*agentfake.Host
	mu     sync.Mutex
	direct []netip.Addr
}

func (h *exitHost) SetExit(_ string, _ bool, direct []netip.Addr) (int, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.direct = direct
	return 0, nil
}

// A control plane reached at a new address while exit mode is on is kept
// out of the tunnel there too, without waiting for the drift check
// (amendment A62).
func TestExitFollowsTheControlPlanesAddress(t *testing.T) {
	k, err := wg.ParseKey(testfix.WGKey(5))
	if err != nil {
		t.Fatal(err)
	}
	control := netip.MustParseAddr("198.51.100.7")
	h := &exitHost{Host: agentfake.NewHost()}
	on, off := testfix.SpokeConfig("vps-2"), testfix.SpokeConfig("")
	r := &runner{log: slog.New(slog.DiscardHandler), addrKick: make(chan struct{}, 1), statusKick: make(chan struct{}, 1), applied: &on,
		engine: apply.New(apply.Deps{Host: h, Routes: agentfake.NewRoutes(), Sysctl: &agentfake.Sysctl{}, Iface: Interface, Key: k,
			Server: func() []netip.Addr { return []netip.Addr{control} }})}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		defer close(done)
		r.addrLoop(ctx)
	}()
	kick(r.addrKick)
	eventually(t, "the new address kept out of the tunnel", func() bool {
		h.mu.Lock()
		defer h.mu.Unlock()
		return slices.Contains(h.direct, control)
	})
	cancel()
	<-done
	r.applied = &off
	if r.exitOn() {
		t.Error("a config without an exit counts as exit mode on")
	}
}

// The heartbeat has the hubs answer (amendment A63).
func TestHeartbeatProbesTheHubs(t *testing.T) {
	dir, pub := newDir(t)
	_, srv := newFakeServer(t, pub, testfix.SpokeConfig(""), nil)
	enrollAs(t, dir, srv.URL, testfix.Laptop)
	var (
		mu     sync.Mutex
		probed []string
	)
	startWith(t, dir, "", func(d *Deps) {
		d.Probe = func(addrs []netip.Addr) {
			mu.Lock()
			defer mu.Unlock()
			for _, a := range addrs {
				probed = append(probed, a.String())
			}
		}
	})
	eventually(t, "a probe of each hub", func() bool {
		mu.Lock()
		defer mu.Unlock()
		return slices.Equal(probed, []string{testfix.VPS1.MeshIP, testfix.VPS2.MeshIP, testfix.VPS3.MeshIP})
	})
}

// The heartbeat looks after the ways to the hubs whether or not its report
// can be sent: with no session and nobody to say hello to, and with a control
// plane that takes the connection and never answers, a hub that sends nothing
// is dialled on its next way and back, and the hubs are asked each time
// (amendments A59, A63).
func TestFailoverWithoutTheControlPlane(t *testing.T) {
	cfg := testfix.DualSpokeConfig("")
	cfg.HubKeepalive = proto.DefaultKeepalive
	hub := cfg.Peers[1] // vps-2, the one with a fallback
	key, err := wg.ParseKey(hub.PublicKey)
	if err != nil {
		t.Fatal(err)
	}
	for _, released := range []bool{true, false} {
		t.Run(fmt.Sprintf("session released %v", released), func(t *testing.T) {
			server := "http://127.0.0.1:1" // nothing listens there
			if !released {
				ln, err := net.Listen("tcp", "127.0.0.1:0") // nothing accepts, so every request hangs
				if err != nil {
					t.Fatal(err)
				}
				defer ln.Close() // before the run stops, or its goodbye would hang too
				server = "http://" + ln.Addr().String()
			}
			dir, _ := newDir(t)
			enrollAs(t, dir, server, testfix.Laptop)
			id := testfix.Laptop.ID
			if err := dir.SaveSession(state.Session{Session: testfix.Session(id), Ticket: testfix.Ticket(id), Heartbeat: proto.Heartbeat,
				Released: released}); err != nil {
				t.Fatal(err)
			}
			if err := dir.SaveConfig(testfix.SignedConfig(cfg)); err != nil {
				t.Fatal(err)
			}
			clock := testfix.NewClock(time.Now())
			var probes atomic.Int64
			r := startWith(t, dir, "", func(d *Deps) {
				d.Now, d.Probe = clock.Now, func([]netip.Addr) { probes.Add(1) }
			})
			eventually(t, "the first heartbeat", func() bool { return probes.Load() > 0 })
			for _, way := range []string{hub.Fallback, hub.Endpoint} {
				asked := probes.Load()
				clock.Advance(time.Minute) // longer than a silent hub is waited for
				eventually(t, "vps-2 dialled on "+way+" and the hubs asked again", func() bool {
					dev, _, err := r.host.Device(Interface)
					return err == nil && probes.Load() > asked && slices.ContainsFunc(dev.Peers, func(p wg.Peer) bool {
						return p.PublicKey == key && p.Endpoint.String() == way
					})
				})
			}
		})
	}
}

// `meshctl exit` reaches the server through the agent (amendment A10); the
// agent then fetches the new config at once and turns exit mode on.
func TestExitThroughTheLocalAPI(t *testing.T) {
	dir, pub := newDir(t)
	f, srv := newFakeServer(t, pub, testfix.SpokeConfig(""), nil)
	f.prefs = func(req proto.PrefsRequest) (proto.PrefsResponse, *proto.ErrorBody) {
		if *req.Exit == "vps-3" {
			return proto.PrefsResponse{}, &proto.ErrorBody{Code: proto.CodeConflict, Message: `exit "vps-3" is not exit-capable`}
		}
		cfg := testfix.SpokeConfig(*req.Exit)
		cfg.Version = 9
		ev := f.set(cfg) // no event: the agent must fetch on its own
		return proto.PrefsResponse{Version: 9, ConfigVersion: 9, ConfigHash: ev.Hash}, nil
	}
	enrollAs(t, dir, srv.URL, testfix.Laptop)
	sock := filepath.Join(dir.Path, "agent.sock")
	r := startWith(t, dir, sock, func(d *Deps) { d.PollEvery = time.Hour })
	eventually(t, "the first config", func() bool { return r.peers() == 3 })

	c := localapi.NewClient(sock)
	via := "vps-2"
	resp, err := c.Prefs(context.Background(), proto.PrefsRequest{Exit: &via})
	if err != nil || resp.Version != 9 {
		t.Fatalf("Prefs = %+v, %v", resp, err)
	}
	eventually(t, "exit mode via vps-2", func() bool {
		st, err := c.Status(context.Background())
		rules, _ := r.policy.Rules()
		return err == nil && st.AppliedHash == resp.ConfigHash && st.Exit == "vps-2" && len(st.ExitChoices) == 2 && len(rules) == 4
	})
	via = "vps-3"
	var rf *localapi.Refusal
	if _, err := c.Prefs(context.Background(), proto.PrefsRequest{Exit: &via}); !errors.As(err, &rf) || rf.Status != http.StatusConflict ||
		!strings.Contains(rf.Message, "not exit-capable") {
		t.Fatalf("a refused exit = %v", err)
	}
}

// Run stops at once, saying what to do, when its data dir or its socket is
// unusable; nothing on the host is touched.
func TestRunRefusesAnUnusableDataDir(t *testing.T) {
	run := func(d Deps) error {
		t.Helper()
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		d.MachineID = testMachineID
		return Run(ctx, d)
	}
	if err := run(Deps{DataDir: "data?x=1", Host: agentfake.NewHost()}); err == nil || !strings.Contains(err.Error(), "--data") {
		t.Errorf("a data dir with '?': %v", err)
	}

	damaged, _ := newDir(t)
	if err := os.WriteFile(filepath.Join(damaged.Path, state.EnrollmentFile), []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := run(Deps{DataDir: damaged.Path, Host: agentfake.NewHost()}); err == nil || !strings.Contains(err.Error(), "re-join") {
		t.Errorf("a damaged enrollment: %v", err)
	}

	keyless, err := state.Open(filepath.Join(shortTemp(t), "data"))
	if err != nil {
		t.Fatal(err)
	}
	enroll(t, keyless, "http://127.0.0.1:1")
	if err := run(Deps{DataDir: keyless.Path, Host: agentfake.NewHost()}); !errors.Is(err, state.ErrNotJoined) || !strings.Contains(err.Error(), "agent join") {
		t.Errorf("an enrollment without keys: %v", err)
	}

	// Without a Host the backend flag is checked before anything is opened.
	dir, _ := newDir(t)
	enroll(t, dir, "http://127.0.0.1:1")
	if err := run(Deps{DataDir: dir.Path, Backend: "kernel;reboot"}); err == nil || !strings.Contains(err.Error(), "--wg-backend") {
		t.Errorf("an unknown backend: %v", err)
	}

	// The real routes, policy, sysctl and firewall seams are built, but the
	// socket fails before any of them is used.
	h := agentfake.NewHost()
	if err := run(Deps{DataDir: dir.Path, Host: h, Socket: strings.Repeat("x", 120)}); err == nil || !strings.Contains(err.Error(), "too long") {
		t.Errorf("an over-long socket path: %v", err)
	}
	if h.Mutations() != 0 {
		t.Errorf("a refused start changed the host: %v", h.Calls)
	}

	// With a cached config, and a pending one another agent's safe apply may
	// be waiting on, the socket still fails first: no step is asked anything
	// and the pending config stays. The two hash apart, as safe apply only
	// writes a pending config that does; with equal hashes a cache boot that
	// came first would skip the cached one as rolled back and pass here too.
	// Every seam is a fake, so such a boot would touch nothing real either.
	cfg, pending := withDNS(version(3)), withDNS(version(4))
	if err := dir.SaveConfig(testfix.SignedConfig(cfg)); err != nil {
		t.Fatal(err)
	}
	if err := dir.SavePending(testfix.SignedConfig(pending)); err != nil {
		t.Fatal(err)
	}
	h = agentfake.NewHost()
	rt, fw, resolver := agentfake.NewRoutes(), &agentfake.Firewall{}, &agentfake.DNS{}
	if err := run(Deps{DataDir: dir.Path, Host: h, Routes: rt, Exit: &agentfake.Policy{}, Sysctl: &agentfake.Sysctl{}, Firewall: fw, DNS: resolver, Socket: strings.Repeat("x", 120)}); err == nil || !strings.Contains(err.Error(), "too long") {
		t.Errorf("an over-long socket path with a cached config: %v", err)
	}
	if _, asked := resolver.Last(); h.Mutations() != 0 || rt.Mutations() != 0 || len(fw.Applied) != 0 || asked {
		t.Errorf("a refused start applied the cached config: host %v, routes %v, %d firewall applies, DNS asked %v", h.Calls, rt.Calls, len(fw.Applied), asked)
	}
	if !pendingExists(dir) {
		t.Error("a refused start removed the pending config")
	}
}

// A damaged cached or pending config is ignored, the pending one removed,
// and the node follows the server as if neither were there.
func TestRunIgnoresDamagedConfigFiles(t *testing.T) {
	dir, f := joinedTo(t, testfix.ServerConfig())
	for _, name := range []string{state.ConfigFile, state.PendingConfigFile} {
		if err := os.WriteFile(filepath.Join(dir.Path, name), []byte("{"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	var logs syncBuffer
	r := startLogged(t, dir, "", slog.New(slog.NewTextHandler(&logs, nil)))
	eventually(t, "the server's config, cached", func() bool {
		c, _ := dir.Config(vps1)
		return r.peers() == 2 && c != nil && c.Version == 3 && !pendingExists(dir)
	})
	for _, want := range []string{"ignoring the cached config", "ignoring the pending config"} {
		if !strings.Contains(logs.String(), want) {
			t.Errorf("the log lacks %q", want)
		}
	}
	if rep, ok := f.lastReport(); ok && rep.Rollback != nil {
		t.Fatalf("a damaged pending file was reported as a rollback: %+v", rep.Rollback)
	}
}

func TestRunReportsUnreadablePeerStatus(t *testing.T) {
	dir, f := joinedTo(t, testfix.ServerConfig())
	r := start(t, dir, "")
	eventually(t, "the first config", func() bool { return r.peers() == 2 })
	r.host.SetFail("Device")
	eventually(t, "the failed read in a report", func() bool {
		rep, ok := f.lastReport()
		return ok && len(rep.Errors) > 0 && strings.Contains(rep.Errors[len(rep.Errors)-1], "read peer status")
	})
}

// `meshctl exit` while the server is down says so; the agent does not
// change anything on its own.
func TestPrefsNeedTheServer(t *testing.T) {
	dir, _ := newDir(t)
	enrollAs(t, dir, "http://127.0.0.1:1", testfix.Laptop) // nothing listens there
	if err := dir.SaveConfig(testfix.SignedConfig(testfix.SpokeConfig(""))); err != nil {
		t.Fatal(err)
	}
	sock := filepath.Join(dir.Path, "agent.sock")
	r := start(t, dir, sock)
	eventually(t, "the cached config", func() bool { return r.peers() == 3 })
	via := "vps-2"
	var rf *localapi.Refusal
	_, err := localapi.NewClient(sock).Prefs(context.Background(), proto.PrefsRequest{Exit: &via})
	if !errors.As(err, &rf) || rf.Status != http.StatusBadGateway || !strings.Contains(rf.Message, proto.PathPrefs) {
		t.Fatalf("Prefs without the server = %v", err)
	}
	if rules, _ := r.policy.Rules(); len(rules) != 0 {
		t.Fatalf("exit mode turned on without the server: %v", rules)
	}
}

// A request to try UDP again moves a hub the agent reaches over the TCP
// fallback to its endpoint at once and logs it; one that names no such hub
// changes nothing (amendment A60).
func TestRetryUDPRequest(t *testing.T) {
	now := testfix.Epoch
	key, _ := wg.ParseKey(testfix.WGKey(1))
	e := apply.New(apply.Deps{Host: agentfake.NewHost(), Routes: agentfake.NewRoutes(), Exit: &agentfake.Policy{}, Sysctl: &agentfake.Sysctl{},
		TCPClient: &agentfake.TCPClient{}, Iface: "wg0", Key: key, Now: func() time.Time { return now }})
	cfg := testfix.DualSpokeConfig("")
	cfg.HubKeepalive, cfg.Peers[1].TCPPort = proto.DefaultKeepalive, 443
	if _, err := e.Apply(context.Background(), cfg); err != nil {
		t.Fatal(err)
	}
	for range 2 { // silent on its endpoint, then on its IPv6 one: on TCP
		now = now.Add(39 * time.Second)
		if _, err := e.Failover(); err != nil {
			t.Fatal(err)
		}
	}
	var logs strings.Builder
	r := &runner{d: Deps{Now: func() time.Time { return now }}, engine: e, log: slog.New(slog.NewTextHandler(&logs, nil))}
	r.retryUDP(proto.UDPRetryEvent{Hubs: []string{"vps-1"}})
	if logs.Len() != 0 {
		t.Fatalf("a hub not on TCP was tried:\n%s", logs.String())
	}
	r.retryUDP(proto.UDPRetryEvent{Hubs: []string{"vps-2"}})
	if out := logs.String(); !strings.Contains(out, "asked to try UDP again") || !strings.Contains(out, "(UDP retry)") {
		t.Fatalf("log:\n%s", out)
	}
}

// A report fits the server's limits however many errors piled up.
func TestReportKeepsToTheServersLimits(t *testing.T) {
	r := &runner{d: Deps{Version: "v1.0.0"}, backend: wg.BackendKernel, errs: make([]string, 40)}
	for i := range r.errs {
		r.errs[i] = fmt.Sprintf("error %d", i)
	}
	rep := r.report()
	if len(rep.Errors) != 32 || rep.Errors[31] != "error 31" {
		t.Fatalf("report kept %d errors", len(rep.Errors))
	}
	if err := rep.Validate(); err != nil {
		t.Fatalf("the report must pass the server's validation: %v", err)
	}
}

func TestDefaultSocket(t *testing.T) {
	// A mesh's data dir under the standard root (amendment A51).
	if got := DefaultSocket("linux", "/var/lib/meshctl/lab"); got != "/run/meshctl/lab.sock" {
		t.Fatalf("a mesh's data dir: %s", got)
	}
	if got, want := DefaultSocket("linux", filepath.Join("data", "mesh")), filepath.Join("data", "mesh", "agent.sock"); got != want {
		t.Fatalf("custom data dir: %s, want %s", got, want)
	}
	if got := DefaultSocket("windows", `C:\ProgramData\meshctl`); got != `\\.\pipe\meshctl-agent` {
		t.Fatalf("Windows: %s", got)
	}
	// A node of a mesh in slot 2 (amendment A49) has a pipe of its own,
	// which the CLI finds from the data dir.
	dir, _ := newDir(t)
	if err := dir.SaveEnrollment(state.Enrollment{Server: "https://mesh.example.com", NodeID: 9, Name: "laptop", Role: proto.RoleSpoke,
		Mesh: "lab", Slot: 2, ConfigKey: testfix.ConfigKeyB64()}); err != nil {
		t.Fatal(err)
	}
	if got := DefaultSocket("windows", dir.Path); got != `\\.\pipe\meshctl-agent-2` {
		t.Fatalf("Windows, slot 2: %s", got)
	}
	if _, err := validate.PipePath("pipe", Pipe(proto.MaxSlot)); err != nil || Pipe(0) != PipeName {
		t.Fatalf("Pipe: %v", err)
	}
}

// The report names the backend in use; a fake host stands for the kernel
// unless the test says otherwise.
func TestReportNamesTheBackend(t *testing.T) {
	for b, want := range map[string]string{"": wg.BackendKernel, wg.BackendUserspace: wg.BackendUserspace} {
		dir, f := joinedTo(t, testfix.ServerConfig())
		startWith(t, dir, "", func(d *Deps) { d.Backend = b })
		eventually(t, "a report from the "+want+" backend", func() bool {
			rep, ok := f.lastReport()
			return ok && rep.WGBackend == want
		})
	}
}

func TestRunNeedsAnEnrollment(t *testing.T) {
	err := Run(context.Background(), Deps{DataDir: filepath.Join(t.TempDir(), "data"), Host: agentfake.NewHost()})
	if !errors.Is(err, state.ErrNotJoined) || !strings.Contains(err.Error(), "agent join") {
		t.Fatalf("Run = %v", err)
	}
}

func TestJoin(t *testing.T) {
	var got proto.JoinRequest
	nodeID, mesh, slot, configKey := int64(7), "", 0, testfix.ConfigKeyB64()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != proto.PathJoin || r.Header.Get(proto.HeaderSignature) != "" {
			t.Errorf("join must be an unsigned POST to %s", proto.PathJoin)
		}
		b, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(b, &got)
		_ = json.NewEncoder(w).Encode(proto.JoinResponse{NodeID: nodeID, Name: "vps-1", Role: proto.RoleHub, MeshIP: "10.77.0.1",
			Mesh: mesh, MeshUUID: "8c2b6f3e-0d1a-4c55-9e7a-1f2d3c4b5a69", Slot: slot, ConfigKey: configKey})
	}))
	defer srv.Close()
	data := filepath.Join(t.TempDir(), "data")
	var out strings.Builder
	opts := JoinOptions{DataDir: data, Server: srv.URL, Token: testfix.Token, Version: "v1.0.0", Mesh: "default", Out: &out,
		Hostname: func() (string, error) { return "My_VPS.Example.COM", nil }, Backend: func() string { return "kernel" },
		PublicIPv4: func() (netip.Addr, bool) { return netip.MustParseAddr("198.51.100.7"), true },
		PublicIPv6: func() (netip.Addr, bool) { return netip.MustParseAddr("2001:db8::7"), true }, Endpoint6: "[2001:db8::70]:51820",
		MachineID: testMachineID}
	if _, err := Join(context.Background(), opts); err != nil {
		t.Fatal(err)
	}
	dir, _ := state.Open(data)
	keys, err := dir.LoadKeys()
	if err != nil {
		t.Fatal(err)
	}
	wgPub, _ := keys.WGPublic()
	if got.Token != testfix.Token || got.WGPublicKey != wgPub || got.IdentityPublicKey != keys.IdentityPublic() ||
		got.Hostname != "my-vps.example.com" || got.PublicIP != "198.51.100.7" || got.WGBackend != "kernel" ||
		got.PublicIP6 != "2001:db8::7" || got.Endpoint6 != "[2001:db8::70]:51820" {
		t.Fatalf("join request %+v", got)
	}
	if e, err := dir.Enrollment(); err != nil || e.NodeID != 7 || e.Server != srv.URL {
		t.Fatalf("enrollment %+v, %v", e, err)
	}
	// The node is pinned to this machine (amendment A50): the server gets
	// one hash of its id, host.json keeps another.
	if h, ok, _ := dir.Host(); got.MachineID != hostid.Presented(testMachine) || !ok || h.Machine != hostid.Local(testMachine) {
		t.Fatalf("the join presented machine %q; host.json %+v", got.MachineID, h)
	}
	if _, ok, _ := dir.Session(); ok {
		t.Fatal("a join kept a session")
	}
	if !strings.Contains(out.String(), "start the agent with: meshctl agent run --data "+data) || !strings.Contains(out.String(), "(hub, mesh IP 10.77.0.1, node id 7)") ||
		got.Mesh != "default" {
		t.Fatalf("join output: %s; the request's mesh %q", out.String(), got.Mesh)
	}

	// A host without a machine id cannot join: nothing is sent.
	noID := opts
	noID.MachineID = func() (string, error) { return "", errors.New("this host has no machine id") }
	got = proto.JoinRequest{}
	if _, err := Join(context.Background(), noID); err == nil || !strings.Contains(err.Error(), "machine id") || got.Token != "" {
		t.Fatalf("a join without a machine id = %v, sent %+v", err, got)
	}

	// Re-joining as another node drops the cached config.
	if err := dir.SaveConfig(testfix.SignedConfig(testfix.ServerConfig())); err != nil {
		t.Fatal(err)
	}
	nodeID = 8
	out.Reset()
	if _, err := Join(context.Background(), opts); err != nil {
		t.Fatal(err)
	}
	if c, _ := dir.Config(vps1); c != nil {
		t.Fatal("the old node's cached config survived a re-join as another node")
	}
	// Every join makes fresh keys (amendment A50), the ones it sent.
	again, _ := dir.LoadKeys()
	if again.Identity.Equal(keys.Identity) || again.WG == keys.WG || got.IdentityPublicKey != again.IdentityPublic() {
		t.Fatal("re-join kept the old keys, or wrote others than it sent")
	}

	// A mesh in slot 1 (amendment A49) is recorded, and its names said; a
	// slot this agent does not know is refused and nothing recorded.
	mesh, slot = "lab", 1
	out.Reset()
	if _, err := Join(context.Background(), opts); err != nil {
		t.Fatal(err)
	}
	if e, err := dir.Enrollment(); err != nil || e.Mesh != "lab" || e.Slot != 1 || e.MeshUUID == "" {
		t.Fatalf("enrollment %+v, %v", e, err)
	}
	if !strings.Contains(out.String(), "mesh lab, slot 1: interface wg1, local UI port 7444") {
		t.Fatalf("join output: %s", out.String())
	}
	joined, _ := dir.LoadKeys() // the lab join's
	slot = proto.MaxSlot + 1
	if _, err := Join(context.Background(), opts); err == nil || !strings.Contains(err.Error(), "slot 64") {
		t.Fatalf("join into slot 64 = %v", err)
	}
	if e, err := dir.Enrollment(); err != nil || e.Slot != 1 {
		t.Fatalf("enrollment after the refusal %+v, %v", e, err)
	}
	// A join the agent refuses after the answer, here for want of a config
	// key to pin, writes no key; nor does one under a running agent, which
	// never reaches the server (amendment A50).
	slot, configKey = 1, ""
	if _, err := Join(context.Background(), opts); err == nil || !strings.Contains(err.Error(), "config key") {
		t.Fatalf("a join answer without a config key = %v", err)
	}
	if k, _ := dir.LoadKeys(); !k.Identity.Equal(joined.Identity) || k.WG != joined.WG {
		t.Fatal("a refused join replaced the keys")
	}
	// Keys that cannot be written after the answer: the error says to join
	// again.
	slot, configKey = 0, testfix.ConfigKeyB64()
	broken := opts
	broken.DataDir = filepath.Join(t.TempDir(), "broken")
	bdir, err := state.Open(broken.DataDir)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(bdir.Path, state.IdentityKeyFile, "x"), 0o700); err != nil {
		t.Fatal(err)
	}
	if _, err := Join(context.Background(), broken); err == nil || !strings.Contains(err.Error(), "could not be written") {
		t.Fatalf("a join whose keys cannot be written = %v", err)
	}
	unlock, err := dir.Lock()
	if err != nil {
		t.Fatal(err)
	}
	defer unlock()
	got = proto.JoinRequest{}
	if _, err := Join(context.Background(), opts); !errors.Is(err, state.ErrLocked) || got.Token != "" {
		t.Fatalf("a join under a running agent = %v (request %+v)", err, got)
	}
}

func TestJoinValidatesBeforeCallingTheServer(t *testing.T) {
	called := false
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { called = true }))
	defer srv.Close()
	base := JoinOptions{DataDir: filepath.Join(t.TempDir(), "data"), Server: srv.URL, Token: testfix.Token, Version: "v1",
		Backend: func() string { return "kernel" }, PublicIPv4: func() (netip.Addr, bool) { return netip.Addr{}, false },
		PublicIPv6: func() (netip.Addr, bool) { return netip.Addr{}, false }, MachineID: testMachineID}
	for name, edit := range map[string]func(*JoinOptions){
		"http to a public server": func(o *JoinOptions) { o.Server = "http://mesh.example.com" },
		"short token":             func(o *JoinOptions) { o.Token = "abc" },
		"bad name":                func(o *JoinOptions) { o.Name = "VPS 1" },
		"endpoint with a host":    func(o *JoinOptions) { o.Endpoint = "vps.example:51820" },
		"endpoint6 is IPv4":       func(o *JoinOptions) { o.Endpoint6 = "203.0.113.10:51820" },
	} {
		o := base
		edit(&o)
		if _, err := Join(context.Background(), o); err == nil {
			t.Errorf("%s: Join succeeded", name)
		}
	}
	if called {
		t.Fatal("an invalid join reached the server")
	}
}

func TestMeshAddresses(t *testing.T) {
	for want, r := range map[string]proto.JoinResponse{
		"IP 10.77.0.1":                {MeshIP: "10.77.0.1"},
		"IP 10.77.0.1 and fd10:77::1": {MeshIP: "10.77.0.1", MeshIP6: "fd10:77::1"},
		"IPv6 fd10:77::2:1":           {MeshIP6: "fd10:77::2:1"},
	} {
		if got := meshAddresses(r); got != want {
			t.Errorf("meshAddresses(%+v) = %q, want %q", r, got, want)
		}
	}
}

func TestCleanHostname(t *testing.T) {
	for in, want := range map[string]string{
		"vps-1":              "vps-1",
		"My_VPS.Example.COM": "my-vps.example.com",
		"nas.":               "nas",
		"":                   "unknown",
		"-.-":                "unknown",
		"bad name\n":         "bad-name",
	} {
		if got := cleanHostname(in); got != want {
			t.Errorf("cleanHostname(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestOneLine(t *testing.T) {
	if got := oneLine("a\nb\x07c\u0085d\xff"); got != "a b c d?" {
		t.Fatalf("oneLine = %q", got)
	}
	// 1024 bytes would end inside a two-byte rune; the rune goes.
	long := oneLine(strings.Repeat("e", 1001) + strings.Repeat("é", 100))
	if len(long) != 1023 || !utf8.ValidString(long) {
		t.Fatalf("oneLine kept %d bytes", len(long))
	}
	rep := proto.StatusReport{AgentVersion: "v1", WGBackend: "kernel", Errors: []string{long, oneLine("x\ty")}}
	if err := rep.Validate(); err != nil {
		t.Fatalf("a sanitised error must pass the server's validation: %v", err)
	}
}

// A refusal the operator must act on is logged with what to do, and the
// cached config stays on the interface.
func TestRunExplainsRefusals(t *testing.T) {
	for _, c := range []struct {
		refuse proto.ErrorBody
		want   string
	}{
		{proto.ErrorBody{Code: proto.CodeNodeDisabled, Message: "node vps-1 is disabled"}, "an operator disabled this node"},
		{proto.ErrorBody{Code: proto.CodeClockSkew, Message: "node clock is 2m0s behind", ServerTime: testfix.Epoch.Unix()}, "sync it with NTP"},
	} {
		t.Run(c.refuse.Code, func(t *testing.T) {
			dir, pub := newDir(t)
			_, srv := newFakeServer(t, pub, testfix.ServerConfig(), &c.refuse)
			enroll(t, dir, srv.URL)
			if err := dir.SaveConfig(testfix.SignedConfig(testfix.ServerConfig())); err != nil {
				t.Fatal(err)
			}
			var logs syncBuffer
			r := startLogged(t, dir, "", slog.New(slog.NewTextHandler(&logs, nil)))
			eventually(t, "the refusal in the log", func() bool { return strings.Contains(logs.String(), c.want) })
			if r.peers() != 2 {
				t.Fatal("the cached config must stay applied")
			}
		})
	}
}

// A definitive refusal the control plane signed for the request ends the
// run with ErrRefused (amendment A50); the same answer unsigned, as a
// proxy would forge it, is logged and retried.
func TestRunStopsOnASignedRefusal(t *testing.T) {
	refuse := proto.ErrorBody{Code: proto.CodeReplaced, Message: "node vps-1 no longer has this agent's key"}
	dir, pub := newDir(t)
	f, srv := newFakeServer(t, pub, testfix.ServerConfig(), &refuse)
	f.unsigned = true
	enroll(t, dir, srv.URL)
	var logs syncBuffer
	r := startLogged(t, dir, "", slog.New(slog.NewTextHandler(&logs, nil)))
	eventually(t, "the unsigned refusal retried", func() bool { return strings.Contains(logs.String(), "will retry") })
	select {
	case err := <-r.done:
		r.done <- err // for the cleanup
		t.Fatalf("an unsigned refusal ended the run: %v", err)
	default:
	}

	// A signed one ends the run, after the agent took off the host what it
	// had brought up from its cache.
	dir2, pub2 := newDir(t)
	_, srv2 := newFakeServer(t, pub2, testfix.ServerConfig(), &refuse)
	enroll(t, dir2, srv2.URL)
	if err := dir2.SaveConfig(testfix.SignedConfig(testfix.ServerConfig())); err != nil {
		t.Fatal(err)
	}
	r2 := start(t, dir2, "")
	select {
	case err := <-r2.done:
		r2.done <- err
		if !errors.Is(err, ErrRefused) || !strings.Contains(err.Error(), "no longer has") {
			t.Fatalf("Run after a signed refusal = %v", err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("a signed refusal did not end the run")
	}
	if l, _ := r2.host.Link(Interface); l.Exists || !slices.Contains(r2.host.Calls, "DeleteLink "+Interface) || r2.fw.Removes != 1 ||
		r2.dns.Reverted != 1 {
		t.Fatalf("after the refusal: interface %v, host calls %v, firewall removes %d, DNS reverts %d", l.Exists, r2.host.Calls, r2.fw.Removes,
			r2.dns.Reverted)
	}
	if _, err := dir2.Enrollment(); err != nil {
		t.Fatalf("the refusal took the enrollment: %v", err)
	}

	// A teardown step that fails is logged with what tries again.
	dir3, pub3 := newDir(t)
	_, srv3 := newFakeServer(t, pub3, testfix.ServerConfig(), &refuse)
	enroll(t, dir3, srv3.URL)
	var logs3 syncBuffer
	r3 := startWith(t, dir3, "", func(d *Deps) {
		d.Log = slog.New(slog.NewTextHandler(&logs3, nil))
		d.Firewall = &agentfake.Firewall{RemoveErr: errors.New("firewalld is not running")}
	})
	select {
	case err := <-r3.done:
		r3.done <- err
	case <-time.After(10 * time.Second):
		t.Fatal("a signed refusal did not end the run")
	}
	if !strings.Contains(logs3.String(), "firewalld is not running") || !strings.Contains(logs3.String(), "meshctl agent reset") {
		t.Fatalf("a failed teardown was not logged:\n%s", logs3.String())
	}
}

// A refused agent whose cached config failed to apply at start still takes
// the container network's IPv6 drops of an earlier run off the host.
func TestRefusalAfterACachedConfigThatFailed(t *testing.T) {
	cfg := testfix.DualSpokeConfig("")
	cfg.Exit = nil
	cfg.Containers = testfix.Containers6(proto.ModeHost)
	cfg.Sysctl = []proto.Sysctl{{Key: proto.SysctlIPForward, Value: "1"}, {Key: proto.SysctlIPv6Forward, Value: "1"}}
	dir, pub := newDir(t)
	_, srv := newFakeServer(t, pub, cfg, &proto.ErrorBody{Code: proto.CodeReplaced, Message: "node laptop no longer has this agent's key"})
	enrollAs(t, dir, srv.URL, testfix.Laptop)
	if err := dir.SaveConfig(testfix.SignedConfig(cfg)); err != nil {
		t.Fatal(err)
	}
	nt := agentfake.NewNet()
	if err := nt.SetDropped(netip.MustParsePrefix(testfix.ContainerSubnet6), true); err != nil {
		t.Fatal(err)
	}
	var logs syncBuffer
	r := startWith(t, dir, "", func(d *Deps) {
		d.Host.(*agentfake.Host).SetFail("Configure")
		d.Containers, d.Log = nt, slog.New(slog.NewTextHandler(&logs, nil))
	})
	select {
	case err := <-r.done:
		r.done <- err // for the cleanup
		if !errors.Is(err, ErrRefused) {
			t.Fatalf("Run after a signed refusal = %v", err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("a signed refusal did not end the run")
	}
	if !strings.Contains(logs.String(), "cached config not applied") {
		t.Fatalf("the cached config applied:\n%s", logs.String())
	}
	if left, err := nt.Dropped(); err != nil || len(left) != 0 {
		t.Fatalf("after the refusal the host still drops %v, %v", left, err)
	}
}

// Reset (amendment A50, `meshctl agent reset`) takes off the host what the
// stopped agent made, from its cached config, and leaves the data dir; it
// needs the data dir to itself and a node in it.
func TestReset(t *testing.T) {
	cfg := testfix.ServerConfig()
	dir, _ := joinedTo(t, cfg)
	r := start(t, dir, "")
	eventually(t, "the config applied", func() bool { return r.peers() == len(cfg.Peers) })
	if _, err := Reset(context.Background(), r.deps); !errors.Is(err, state.ErrLocked) || !strings.Contains(err.Error(), "stop the agent first") {
		t.Fatalf("Reset while the agent runs = %v", err)
	}
	r.stop(t)
	n, err := Reset(context.Background(), r.deps)
	if l, _ := r.host.Link(Interface); err != nil || n == 0 || l.Exists || r.fw.Removes != 1 || r.dns.Reverted != 1 {
		t.Fatalf("Reset = %d, %v; interface %v, firewall removes %d, DNS reverts %d", n, err, l.Exists, r.fw.Removes, r.dns.Reverted)
	}
	if _, err := dir.Enrollment(); err != nil {
		t.Fatalf("Reset took the enrollment: %v", err)
	}
	if n, err := Reset(context.Background(), r.deps); err != nil || n != 0 {
		t.Fatalf("second Reset = %d, %v", n, err)
	}

	empty, _ := newDir(t)
	if _, err := Reset(context.Background(), Deps{DataDir: empty.Path, Host: agentfake.NewHost()}); !errors.Is(err, state.ErrNotJoined) ||
		!strings.Contains(err.Error(), "--data") {
		t.Fatalf("Reset of a data dir without a node = %v", err)
	}
	if _, err := Reset(context.Background(), Deps{DataDir: "/var/lib/meshctl?x"}); err == nil {
		t.Fatal("Reset took a malformed data dir")
	}
	// A damaged cached config is ignored: the rest still goes.
	if err := os.WriteFile(filepath.Join(dir.Path, state.ConfigFile), []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Reset(context.Background(), r.deps); err != nil {
		t.Fatalf("Reset with a damaged cached config = %v", err)
	}
	// An unknown backend, before anything is opened.
	if _, err := Reset(context.Background(), Deps{DataDir: dir.Path, Backend: "bogus"}); err == nil || !strings.Contains(err.Error(), "--wg-backend") {
		t.Fatalf("Reset with an unknown backend = %v", err)
	}
	// A damaged enrollment says what is wrong with it.
	if err := os.WriteFile(filepath.Join(dir.Path, state.EnrollmentFile), []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Reset(context.Background(), r.deps); err == nil || errors.Is(err, state.ErrNotJoined) {
		t.Fatalf("Reset with a damaged enrollment = %v", err)
	}
}

// A spoke that stops with an exit leaves exit mode's rules on the host, and
// with them the mark table that lets the tunnel's replies in; Reset takes both
// (amendment A67).
func TestStopKeepsExitModeAndResetTakesIt(t *testing.T) {
	dir, pub := newDir(t)
	_, srv := newFakeServer(t, pub, testfix.SpokeConfig("vps-2"), nil)
	enrollAs(t, dir, srv.URL, testfix.Laptop)
	r := startWith(t, dir, "", nil)
	exit := func() (int, exitmode.MarkState) {
		rules, _ := r.policy.Rules()
		marks, _ := r.policy.Marks(0)
		return len(rules), marks
	}
	eventually(t, "exit mode", func() bool { n, _ := exit(); return n == 4 })
	r.stop(t)
	if n, m := exit(); n != 4 || m != exitmode.MarksReady {
		t.Fatalf("after a stop: %d rules, mark table %d", n, m)
	}
	if _, err := Reset(context.Background(), r.deps); err != nil {
		t.Fatal(err)
	}
	if n, m := exit(); n != 0 || m != exitmode.MarksNone {
		t.Fatalf("after Reset: %d rules, mark table %d", n, m)
	}
}

// A second agent on a data dir in use is refused before it reads or
// touches anything (amendment A50).
func TestRunNeedsTheDataDirToItself(t *testing.T) {
	dir, _ := joinedTo(t, testfix.ServerConfig())
	unlock, err := dir.Lock()
	if err != nil {
		t.Fatal(err)
	}
	defer unlock()
	h := agentfake.NewHost()
	err = Run(context.Background(), Deps{DataDir: dir.Path, Host: h, Routes: agentfake.NewRoutes(), Exit: &agentfake.Policy{}, Sysctl: &agentfake.Sysctl{},
		RuntimeSocket: RuntimeOff})
	if !errors.Is(err, state.ErrLocked) || h.Mutations() != 0 {
		t.Fatalf("Run on a locked data dir = %v, %d host changes", err, h.Mutations())
	}
}

func TestIsPublic(t *testing.T) {
	for s, want := range map[string]bool{
		"203.0.113.10": true, "198.51.100.7": true, "10.0.0.1": false, "172.16.5.4": false, "192.168.1.1": false,
		"100.64.1.1": false, "127.0.0.1": false, "169.254.1.1": false, "::1": false, "2001:db8::1": false,
	} {
		if got := isPublic(netip.MustParseAddr(s)); got != want {
			t.Errorf("isPublic(%s) = %v", s, got)
		}
	}
	if ip, ok := PublicIPv4(); ok && !isPublic(ip) {
		t.Fatalf("PublicIPv4 returned a non-public address %s", ip)
	}
	for s, want := range map[string]bool{
		"2001:db8::10": true, "2a01:4f8::1": true, "fd10:77::1": false, "fe80::1": false, "::1": false, "::ffff:203.0.113.10": false,
		"ff02::1": false, "203.0.113.10": false,
	} {
		if got := isPublic6(netip.MustParseAddr(s)); got != want {
			t.Errorf("isPublic6(%s) = %v", s, got)
		}
	}
	if ip, ok := PublicIPv6(); ok && !isPublic6(ip) {
		t.Fatalf("PublicIPv6 returned a non-global address %s", ip)
	}
}

// withDNS adds a DNS section to a config.
func withDNS(cfg proto.NodeConfig) proto.NodeConfig {
	cfg.DNS = &proto.DNS{Zone: proto.DefaultZone, Split: true, Records: []proto.Record{{Name: "vps-1", IP: testfix.VPS1.MeshIP}}}
	return cfg
}

// `meshctl dns off` takes effect at once, is reported, survives a restart
// and never reaches the server; `dns on` undoes it. The resolver stops with
// the agent.
func TestDNSOnAndOffStayOnTheNode(t *testing.T) {
	dir, f := joinedTo(t, withDNS(testfix.ServerConfig()))
	sock := filepath.Join(dir.Path, "agent.sock")
	r := start(t, dir, sock)
	eventually(t, "DNS on in a report", func() bool {
		rep, ok := f.lastReport()
		return ok && rep.DNS == proto.DNSOn
	})
	w, _ := r.dns.Last()
	if w.IP.String() != testfix.VPS1.MeshIP || w.Config == nil || w.Off {
		t.Fatalf("the DNS step was asked %+v", w)
	}
	c := localapi.NewClient(sock)
	st, err := c.DNS(context.Background(), false)
	if err != nil || st.DNS != proto.DNSOff {
		t.Fatalf("dns off = %+v, %v", st, err)
	}
	if w, _ := r.dns.Last(); !w.Off {
		t.Fatal("dns off did not reach the DNS step")
	}
	eventually(t, "DNS off in a report", func() bool {
		rep, ok := f.lastReport()
		return ok && rep.DNS == proto.DNSOff
	})
	if l, err := dir.Local(); err != nil || !l.DNSOff {
		t.Fatalf("local.json = %+v, %v", l, err)
	}
	r.stop(t)
	eventually(t, "the resolver to stop with the agent", r.dns.IsClosed)

	again := start(t, dir, filepath.Join(dir.Path, "again.sock"))
	eventually(t, "a restarted agent to keep DNS off", func() bool {
		w, ok := again.dns.Last()
		return ok && w.Off && w.Config != nil
	})
	st, err = localapi.NewClient(filepath.Join(dir.Path, "again.sock")).DNS(context.Background(), true)
	if err != nil || st.DNS != proto.DNSOn {
		t.Fatalf("dns on = %+v, %v", st, err)
	}
}

// A DNS step that fails leaves the tunnel up and the node degraded.
func TestDNSFailureIsReported(t *testing.T) {
	dir, f := joinedTo(t, withDNS(testfix.ServerConfig()))
	r := startWith(t, dir, "", func(d *Deps) {
		d.DNS.(*agentfake.DNS).SetErr(errors.New("dns: answer on 10.77.0.1:53: address already in use"))
	})
	eventually(t, "the degraded report", func() bool {
		rep, ok := f.lastReport()
		return ok && slices.Contains(rep.Degraded, "dns") && rep.AppliedVersion != 0 && strings.Contains(strings.Join(rep.Errors, " "), "already in use")
	})
	if r.peers() != 2 {
		t.Fatal("the tunnel is not up")
	}
}

// The drift check applies the config again, after the firewall looked again:
// an interface deleted underneath the agent comes back without a new config.
func TestDriftCheckPutsBackWhatChanged(t *testing.T) {
	dir, _ := joinedTo(t, testfix.ServerConfig())
	r := startWith(t, dir, "", func(d *Deps) { d.ReassertEvery, d.PollEvery = 20*time.Millisecond, time.Hour })
	eventually(t, "the first config", func() bool { return r.peers() == 2 })
	r.host.RemoveLink(Interface)
	eventually(t, "wg0 back with its peers", func() bool { return r.peers() == 2 })
	eventually(t, "the firewall to look again", func() bool { return r.fw.Rechecked() > 0 })
}

// A scheduled rule of the mesh firewall comes in when its window opens,
// without a new config: the agent applies again at the edge. The agent's
// clock is moved (by under 30 s, inside the signatures' skew) so the
// window opens 3 s after the start.
func TestScheduleAppliesAtTheEdge(t *testing.T) {
	now := time.Now().UTC()
	edge := now.Add(3 * time.Second).Round(time.Minute)
	off := edge.Add(-3 * time.Second).Sub(now)
	cfg := testfix.ServerConfig()
	cfg.Policy = testfix.Policy()
	cfg.Policy.TZ = "UTC"
	cfg.Policy.Rules[3].Schedule = &proto.Schedule{Start: edge.Format("15:04"), End: edge.Add(time.Hour).Format("15:04")}
	dir, _ := joinedTo(t, cfg)
	r := startWith(t, dir, "", func(d *Deps) { d.Now, d.PollEvery = func() time.Time { return time.Now().Add(off) }, time.Hour })
	scheduled := func() (bool, bool) {
		table, _ := r.kernel.Holds()
		return table != nil, table != nil && strings.Contains(table.Text(), "policy: laptop-smb")
	}
	eventually(t, "the first table", func() bool { in, _ := scheduled(); return in })
	if _, has := scheduled(); has {
		t.Fatal("the scheduled rule is in before its window")
	}
	eventually(t, "the scheduled rule when its window opens", func() bool { _, has := scheduled(); return has })
}

// The setting cannot be saved: nothing changes, and the CLI hears why.
func TestDNSSettingThatCannotBeSaved(t *testing.T) {
	dir, _ := joinedTo(t, withDNS(testfix.ServerConfig()))
	sock := filepath.Join(dir.Path, "agent.sock")
	r := start(t, dir, sock)
	eventually(t, "the first config", func() bool { return r.peers() == 2 })
	if err := os.MkdirAll(filepath.Join(dir.Path, state.LocalFile, "x"), 0o700); err != nil {
		t.Fatal(err)
	}
	var rf *localapi.Refusal
	if _, err := localapi.NewClient(sock).DNS(context.Background(), false); !errors.As(err, &rf) || rf.Status != http.StatusInternalServerError ||
		!strings.Contains(rf.Message, state.LocalFile) {
		t.Fatalf("dns off = %v", err)
	}
	if w, _ := r.dns.Last(); w.Off {
		t.Fatal("an unsaved setting was applied")
	}
}

// The mesh view is fetched at start and cached; a view under meshFresh old
// is shown without asking again, unless a new config arrived; a restarted
// agent shows the cached one, and why, while the server does not answer
// (spec S7.6).
func TestMeshViewIsCached(t *testing.T) {
	dir, f := joinedTo(t, testfix.ServerConfig())
	view := testfix.MeshView()
	f.setMesh(&view)
	sock := filepath.Join(dir.Path, "agent.sock")
	r := start(t, dir, sock)
	eventually(t, "the first config, and the mesh view in mesh.json", func() bool {
		st, err := localapi.NewClient(sock).Status(context.Background())
		m, merr := dir.Mesh(vps1)
		return err == nil && st.AppliedVersion == 3 && merr == nil && len(m.View.Nodes) == len(view.Nodes)
	})
	eventually(t, "the view fetched at start and after the first config", func() bool { return f.meshCalls() >= 2 })
	m, err := localapi.NewClient(sock).Mesh(context.Background())
	if err != nil || m.Error != "" || m.FetchedAt == 0 || len(m.View.Nodes) != len(view.Nodes) || m.View.Nodes[4] != view.Nodes[4] {
		t.Fatalf("mesh = %+v, %v", m, err)
	}
	asked := f.meshCalls()
	if _, err := localapi.NewClient(sock).Mesh(context.Background()); err != nil || f.meshCalls() != asked {
		t.Fatalf("a view under %s old: the server was asked again (%d -> %d, %v)", meshFresh, asked, f.meshCalls(), err)
	}
	// A new config means the mesh changed: the view is fetched again at
	// once, and a look right after is answered from that fetch. (The
	// version alone is not part of the hash, so a peer goes.)
	next := testfix.ServerConfig()
	next.Version = 4
	next.Peers = next.Peers[:1]
	f.push <- f.set(next)
	eventually(t, "v4 applied", func() bool {
		st, err := localapi.NewClient(sock).Status(context.Background())
		return err == nil && st.AppliedVersion == 4
	})
	eventually(t, "the view fetched after the new config", func() bool { return f.meshCalls() == asked+1 })
	if _, err := localapi.NewClient(sock).Mesh(context.Background()); err != nil || f.meshCalls() != asked+1 {
		t.Fatalf("after a new config the server was asked %d times in all, want %d (%v)", f.meshCalls(), asked+1, err)
	}

	last, err := dir.Mesh(vps1)
	if err != nil {
		t.Fatal(err)
	}
	r.stop(t)
	f.setMesh(nil)
	again := filepath.Join(dir.Path, "again.sock")
	start(t, dir, again)
	var cached proto.LocalMesh
	eventually(t, "the cached view while the server is down", func() bool {
		cached, err = localapi.NewClient(again).Mesh(context.Background())
		return err == nil && cached.Error != ""
	})
	if cached.FetchedAt != last.FetchedAt || len(cached.View.Nodes) != len(view.Nodes) || !strings.Contains(cached.Error, "the server is down") {
		t.Fatalf("cached mesh = %+v", cached)
	}
}

// A view that cannot be cached is still shown, and the log says the node
// will not have it while the server is down.
func TestMeshViewThatCannotBeCached(t *testing.T) {
	dir, f := joinedTo(t, testfix.ServerConfig())
	view := testfix.MeshView()
	f.setMesh(&view)
	if err := os.MkdirAll(filepath.Join(dir.Path, state.MeshFile, "x"), 0o700); err != nil {
		t.Fatal(err)
	}
	logs := &syncBuffer{}
	sock := filepath.Join(dir.Path, "agent.sock")
	startLogged(t, dir, sock, slog.New(slog.NewTextHandler(logs, nil)))
	eventually(t, "the warning", func() bool { return strings.Contains(logs.String(), "mesh view not cached") })
	if !strings.Contains(logs.String(), "ignoring the cached mesh view") {
		t.Fatalf("an unreadable mesh.json at start is not reported:\n%s", logs.String())
	}
	if m, err := localapi.NewClient(sock).Mesh(context.Background()); err != nil || len(m.View.Nodes) != len(view.Nodes) {
		t.Fatalf("mesh = %+v, %v", m, err)
	}
}

// The view is refreshed every MeshEvery, so mesh.json is recent when the
// server goes down.
func TestMeshViewIsRefreshed(t *testing.T) {
	dir, f := joinedTo(t, testfix.ServerConfig())
	view := testfix.MeshView()
	f.setMesh(&view)
	startWith(t, dir, "", func(d *Deps) { d.MeshEvery = 20 * time.Millisecond })
	eventually(t, "three fetches", func() bool { return f.meshCalls() >= 3 })
}

// `meshctl logs` reads the ring the agent's log also writes to.
func TestLogsAreServed(t *testing.T) {
	dir, _ := joinedTo(t, testfix.ServerConfig())
	ring := logbuf.New(logbuf.DefaultLines)
	sock := filepath.Join(dir.Path, "agent.sock")
	startWith(t, dir, sock, func(d *Deps) { d.Log, d.Logs = slog.New(slog.NewTextHandler(ring, nil)), ring })
	var out strings.Builder
	eventually(t, "the start line in `meshctl logs`", func() bool {
		out.Reset()
		return localapi.NewClient(sock).Logs(context.Background(), false, &out) == nil && strings.Contains(out.String(), "meshctl agent running")
	})
}

// freePort is a loopback address nothing listens on, for the local UI.
func freePort(t *testing.T) string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := ln.Addr().String()
	_ = ln.Close()
	return addr
}

// The local UI through the agent: `meshctl ui`'s link signs a browser in,
// the dashboard shows the node, and "restart the tunnel" drops and re-adds
// every peer (amendment A7).
func TestLocalUIThroughTheAgent(t *testing.T) {
	dir, _ := joinedTo(t, testfix.ServerConfig())
	sock, addr := filepath.Join(dir.Path, "agent.sock"), freePort(t)
	r := startWith(t, dir, sock, func(d *Deps) { d.UIListen = addr })
	// The peers are set before the apply ends; the status shows the config
	// only once it has.
	eventually(t, "the first config", func() bool {
		st, err := localapi.NewClient(sock).Status(context.Background())
		return r.peers() == 2 && err == nil && st.AppliedVersion == 3
	})
	st, err := localapi.NewClient(sock).Status(context.Background())
	if err != nil || st.MTU != proto.DefaultMTU || st.Keepalive != 0 {
		t.Fatalf("status = %+v, %v; want the config's MTU and no keepalive on a server", st, err)
	}
	tok, err := localapi.NewClient(sock).UIToken(context.Background())
	if err != nil || !strings.HasPrefix(tok.URL, "http://"+addr+"/login?t=") {
		t.Fatalf("UIToken = %+v, %v", tok, err)
	}
	jar, _ := cookiejar.New(nil)
	browser := &http.Client{Jar: jar, Timeout: 5 * time.Second}
	resp, err := browser.Get(tok.URL)
	if err != nil {
		t.Fatal(err)
	}
	page, _ := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	m := regexp.MustCompile(`name="csrf" value="([^"]+)"`).FindSubmatch(page)
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(page), "vps-1") || m == nil {
		t.Fatalf("dashboard = %d\n%s", resp.StatusCode, page)
	}

	before := r.host.Mutations()
	req, _ := http.NewRequest(http.MethodPost, "http://"+addr+"/restart", strings.NewReader(url.Values{"csrf": {string(m[1])}}.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Origin", "http://"+addr)
	resp, err = browser.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	page, _ = io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(page), "Tunnel restarted") || r.peers() != 2 || r.host.Mutations() != before+2 {
		t.Fatalf("restart = %d, %d peers, %d host changes (want 2: the peers dropped, then added back)\n%s",
			resp.StatusCode, r.peers(), r.host.Mutations()-before, page)
	}
}

// Without a UI, or with its port taken, the agent runs and `meshctl ui`
// says why there is no link; a UI address off loopback stops Run before
// anything starts.
func TestLocalUIOffOrUnavailable(t *testing.T) {
	dir, _ := joinedTo(t, testfix.ServerConfig())
	sock := filepath.Join(dir.Path, "agent.sock")
	start(t, dir, sock)
	var rf *localapi.Refusal
	eventually(t, "the refusal of a link", func() bool {
		_, err := localapi.NewClient(sock).UIToken(context.Background())
		return errors.As(err, &rf) && rf.Status == http.StatusConflict && strings.Contains(rf.Message, "--ui-listen off")
	})

	taken, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer taken.Close()
	dir2, _ := joinedTo(t, testfix.ServerConfig())
	sock2, logs := filepath.Join(dir2.Path, "agent.sock"), &syncBuffer{}
	startWith(t, dir2, sock2, func(d *Deps) { d.UIListen, d.Log = taken.Addr().String(), slog.New(slog.NewTextHandler(logs, nil)) })
	eventually(t, "a running agent without its UI", func() bool {
		_, err := localapi.NewClient(sock2).UIToken(context.Background())
		return errors.As(err, &rf) && strings.Contains(rf.Message, "the local UI is not running") && strings.Contains(logs.String(), "local UI not started")
	})

	dir3, _ := joinedTo(t, testfix.ServerConfig())
	host := agentfake.NewHost()
	err = Run(context.Background(), Deps{DataDir: dir3.Path, UIListen: "0.0.0.0:7443", Host: host, Routes: agentfake.NewRoutes(), Exit: &agentfake.Policy{},
		Sysctl: &agentfake.Sysctl{}, Firewall: &agentfake.Firewall{}, DNS: &agentfake.DNS{}, MachineID: testMachineID})
	if err == nil || !strings.Contains(err.Error(), "loopback") || host.Mutations() != 0 {
		t.Fatalf("Run with the UI off loopback = %v, %d host calls", err, host.Mutations())
	}
}

// Restarting before any config is applied is refused before the engine is
// asked.
func TestRestartNeedsAConfig(t *testing.T) {
	var rf *localapi.Refusal
	if err := (&runner{}).restart(context.Background()); !errors.As(err, &rf) || rf.Status != http.StatusConflict ||
		!strings.Contains(rf.Message, "no config is applied yet") {
		t.Fatalf("restart before any config = %v", err)
	}
}

// fakeRuntime is a container runtime (names.Source): List answers the
// containers, Watch passes on every change sent to it.
type fakeRuntime struct {
	mu       sync.Mutex
	cs       []names.Container
	err      error
	watchErr error
	lists    int
	changes  chan struct{}
}

func newFakeRuntime(cs ...names.Container) *fakeRuntime {
	return &fakeRuntime{cs: cs, changes: make(chan struct{}, 4)}
}

func (f *fakeRuntime) List(context.Context) ([]names.Container, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.lists++
	return slices.Clone(f.cs), f.err
}

func (f *fakeRuntime) Watch(ctx context.Context, changed func()) error {
	f.mu.Lock()
	err := f.watchErr
	f.mu.Unlock()
	if err != nil {
		return err
	}
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-f.changes:
			changed()
		}
	}
}

func (f *fakeRuntime) set(cs []names.Container, err error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.cs, f.err = cs, err
}

func (f *fakeRuntime) listed() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.lists
}

func webContainer(ip, service string) names.Container {
	return names.Container{ID: strings.Repeat("a", 64), Name: "/shop-" + service, IP: netip.MustParseAddr(ip),
		Labels: map[string]string{names.LabelComposeService: service}}
}

// Container names (amendment A38): the agent reports what the runtime
// calls the containers on its network once the config gives it one, again
// when they change and not when they do not, sends a refused report again,
// and logs what the server does not publish.
func TestContainerNamesAreReported(t *testing.T) {
	dir, pub := newDir(t)
	cfg := testfix.ContainerSpokeConfig()
	f, srv := newFakeServer(t, pub, cfg, nil)
	enrollAs(t, dir, srv.URL, testfix.Laptop)
	rt := newFakeRuntime(webContainer("10.77.128.129", "web"))
	logs := &syncBuffer{}
	startWith(t, dir, "", func(d *Deps) {
		d.Runtime, d.NamesSettle, d.Log = rt, 10*time.Millisecond, slog.New(slog.NewTextHandler(logs, nil))
	})
	web := proto.ContainerName{Name: "web", Kind: proto.NameService, IP: "10.77.128.129"}
	eventually(t, "the first report", func() bool {
		put := f.namesPut()
		return len(put) == 1 && len(put[0].Names) == 2 && slices.Contains(put[0].Names, web)
	})

	// The same containers again: listed, not sent.
	before := rt.listed()
	rt.changes <- struct{}{}
	eventually(t, "a listing after the change", func() bool { return rt.listed() > before })
	if put := f.namesPut(); len(put) != 1 {
		t.Fatalf("an unchanged listing was sent: %v", put)
	}

	// A refused report is sent again with the next change.
	f.mu.Lock()
	f.namesRefuse = &proto.ErrorBody{Code: proto.CodeConflict, Message: "no container network"}
	f.mu.Unlock()
	rt.set([]names.Container{webContainer("10.77.128.129", "web"), webContainer("10.77.128.130", "vps-1")}, nil)
	rt.changes <- struct{}{}
	eventually(t, "the refusal logged", func() bool { return strings.Contains(logs.String(), "report the containers' names failed") })
	rt.changes <- struct{}{}
	eventually(t, "the report sent again", func() bool { return len(f.namesPut()) == 2 })
	if put := f.namesPut(); len(put[1].Names) != 4 {
		t.Fatalf("second report %v", put[1])
	}
	eventually(t, "the dropped name logged", func() bool {
		return strings.Contains(logs.String(), "container name not published") && strings.Contains(logs.String(), "node vps-1 has this name")
	})

	// A runtime that fails is logged once, however often it fails.
	rt.set(nil, errors.New("permission denied"))
	rt.changes <- struct{}{}
	eventually(t, "the failure logged", func() bool { return strings.Contains(logs.String(), "permission denied") })
	n := rt.listed()
	rt.changes <- struct{}{}
	eventually(t, "a second failed listing", func() bool { return rt.listed() > n })
	if c := strings.Count(logs.String(), "containers' names not read"); c != 1 {
		t.Fatalf("the same failure was logged %d times", c)
	}
}

// Without a container network nothing is listed or sent; a runtime whose
// events fail is logged.
func TestContainerNamesNeedAContainerNetwork(t *testing.T) {
	dir, f := joinedTo(t, testfix.ServerConfig())
	rt := newFakeRuntime(webContainer("10.77.128.129", "web"))
	rt.watchErr = errors.New("connection refused")
	logs := &syncBuffer{}
	sock := filepath.Join(dir.Path, "agent.sock")
	startWith(t, dir, sock, func(d *Deps) {
		d.Runtime, d.NamesSettle, d.Log = rt, 10*time.Millisecond, slog.New(slog.NewTextHandler(logs, nil))
	})
	eventually(t, "the config applied, and the events failure logged", func() bool {
		st, err := localapi.NewClient(sock).Status(context.Background())
		return err == nil && st.AppliedVersion == 3 && strings.Contains(logs.String(), "container runtime events stopped")
	})
	time.Sleep(50 * time.Millisecond)
	if rt.listed() != 0 || len(f.namesPut()) != 0 {
		t.Fatalf("a node without a container network listed %d times and sent %v", rt.listed(), f.namesPut())
	}
}

// The mesh view's names reach the resolver: from mesh.json at start, from
// the server, and again as soon as the server says they changed.
func TestMeshNamesReachTheResolver(t *testing.T) {
	dir, f := joinedTo(t, testfix.ServerConfig())
	cached := testfix.MeshView()
	cached.Names = testfix.MeshNames()[:1]
	if err := dir.SaveMesh(testfix.Signed(proto.SignedMesh, testfix.VPS1.ID, cached), 1); err != nil {
		t.Fatal(err)
	}
	r := startWith(t, dir, "", func(d *Deps) { d.MeshEvery = time.Hour })
	eventually(t, "the cached names, or the server's", func() bool { return len(r.dns.Names()) > 0 })
	view := testfix.MeshView()
	view.Names = testfix.MeshNames()
	f.setMesh(&view)
	f.nudge <- struct{}{}
	eventually(t, "the server's names after the nudge", func() bool { return slices.Equal(r.dns.Names(), view.Names) })
}

// The mesh view's containers' IPv6 addresses reach the containers' side
// (M8): when the server says the names changed, the agent applies its
// config again and the bridge answers neighbour discovery for them too.
func TestMeshNamesReachTheNeighbourEntries(t *testing.T) {
	cfg := testfix.DualSpokeConfig("")
	cfg.Exit = nil
	cfg.Containers = testfix.Containers6(proto.ModeHost)
	cfg.Sysctl = []proto.Sysctl{{Key: proto.SysctlIPForward, Value: "1"}, {Key: proto.SysctlIPv6Forward, Value: "1"}}
	dir, pub := newDir(t)
	f, srv := newFakeServer(t, pub, cfg, nil)
	enrollAs(t, dir, srv.URL, testfix.Laptop)
	nt := agentfake.NewNet()
	startWith(t, dir, "", func(d *Deps) { d.Containers, d.MeshEvery = nt, time.Hour })
	answers := func(a string) func() bool {
		return func() bool { return slices.Contains(nt.ProxiesOf(proto.ContainerBridge), netip.MustParseAddr(a)) }
	}
	eventually(t, "the bridge to answer for vps-1", answers(testfix.VPS1.MeshIP6))
	view := testfix.MeshView()
	view.Names = []proto.MeshName{{Name: "db", Node: testfix.NAS.Name, IP: "fd10:77::8001:8002"}}
	f.setMesh(&view)
	f.nudge <- struct{}{}
	eventually(t, "the bridge to answer for the NAS's container", answers("fd10:77::8001:8002"))
}

// proxyLoop applies the config on the interface again at each kick and
// logs what came of it: a pass that changed the host, and one that failed
// (the drift check retries it).
func TestProxyLoopAppliesAgain(t *testing.T) {
	k, err := wg.ParseKey(testfix.WGKey(5))
	if err != nil {
		t.Fatal(err)
	}
	var log syncBuffer
	cfg := testfix.SpokeConfig("")
	r := &runner{log: slog.New(slog.NewTextHandler(&log, nil)), proxyKick: make(chan struct{}, 1), applied: &cfg,
		engine: apply.New(apply.Deps{Host: agentfake.NewHost(), Routes: agentfake.NewRoutes(), Exit: &agentfake.Policy{},
			Sysctl: &agentfake.Sysctl{}, Iface: Interface, Key: k})}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		defer close(done)
		r.proxyLoop(ctx)
	}()
	defer func() {
		cancel()
		<-done
	}()
	kick(r.proxyKick)
	eventually(t, "a pass that changed the host", func() bool { return strings.Contains(log.String(), "follows the mesh's containers") })
	bad := cfg
	bad.Interface.Address = ""
	r.mu.Lock()
	r.applied = &bad
	r.mu.Unlock()
	kick(r.proxyKick)
	eventually(t, "a failed pass", func() bool { return strings.Contains(log.String(), "could not follow the mesh's containers") })
}

// The runtime socket: off reads none, a path is used as given, and auto
// takes one of the usual places or none.
func TestOpenRuntime(t *testing.T) {
	quiet := slog.New(slog.DiscardHandler)
	off := &runner{d: Deps{RuntimeSocket: RuntimeOff}, log: quiet}
	if off.openRuntime(); off.d.Runtime != nil {
		t.Fatal("off opened a runtime")
	}
	given := &runner{d: Deps{RuntimeSocket: "/run/user/1000/podman/podman.sock"}, log: quiet}
	if given.openRuntime(); given.d.Runtime == nil || given.d.Runtime.(*names.Runtime).Socket() != "/run/user/1000/podman/podman.sock" {
		t.Fatalf("a given socket = %v", given.d.Runtime)
	}
	auto := &runner{d: Deps{RuntimeSocket: RuntimeAuto}, log: quiet}
	auto.openRuntime()
	if auto.d.Runtime != nil && !slices.Contains(names.Sockets(), auto.d.Runtime.(*names.Runtime).Socket()) {
		t.Fatalf("auto picked %v", auto.d.Runtime)
	}
}

// The heartbeat says which address families the host can use (M8), from
// the apply; the server plans the node by it.
func TestReportsTheHostFamilies(t *testing.T) {
	for _, c := range []struct {
		noIPv6 bool
		want   string
	}{{false, "ipv4,ipv6"}, {true, "ipv4"}} {
		dir, f := joinedTo(t, testfix.ServerConfig())
		startWith(t, dir, filepath.Join(dir.Path, "agent.sock"), func(d *Deps) { d.Sysctl = &agentfake.Sysctl{NoIPv6: c.noIPv6} })
		eventually(t, "the families "+c.want+" in a report", func() bool {
			rep, ok := f.lastReport()
			return ok && strings.Join(rep.Families, ",") == c.want
		})
	}
}
