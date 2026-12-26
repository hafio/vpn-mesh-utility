package ui

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"flag"
	"html"
	"image/png"
	"io/fs"
	"log/slog"
	"maps"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/pquerna/otp"
	"github.com/pquerna/otp/totp"

	"github.com/hafio/vpn-mesh-utility/deploy"
	"github.com/hafio/vpn-mesh-utility/internal/proto"
	"github.com/hafio/vpn-mesh-utility/internal/server/api"
	"github.com/hafio/vpn-mesh-utility/internal/server/auth"
	"github.com/hafio/vpn-mesh-utility/internal/server/store"
	"github.com/hafio/vpn-mesh-utility/internal/server/versions"
	"github.com/hafio/vpn-mesh-utility/internal/testfix"
)

var update = flag.Bool("update", false, "rewrite testdata goldens")

const (
	origin   = "https://mesh.example.com"
	password = "correct horse battery"
)

type rig struct {
	t     *testing.T
	h     http.Handler
	st    *store.Store
	svc   *auth.Service
	rec   *api.Reconciler
	hub   *api.Hub
	clock *testfix.Clock
	// secret is the admin's authenticator secret once signIn has enrolled it.
	secret string
	// broken fails every mesh transaction but the next pass ones (a mesh
	// page's lookup of its mesh); sign-in keeps the real store.
	broken atomic.Bool
	pass   atomic.Int32
	logs   bytes.Buffer
}

// errDisk is what a broken store returns; it must reach the log, never a page.
var errDisk = errors.New("disk I/O error: /data/mesh.db")

// faultyDB is the store as the UI and api.Nodes see it.
type faultyDB struct {
	st     *store.Store
	broken *atomic.Bool
	pass   *atomic.Int32
}

func (f faultyDB) Tx(ctx context.Context, fn func(*store.Tx) error) error {
	if f.broken.Load() && f.pass.Add(-1) < 0 {
		return errDisk
	}
	return f.st.Tx(ctx, fn)
}

func newRig(t *testing.T) *rig {
	t.Helper()
	r := newEmptyRig(t)
	if _, err := r.svc.AddUser(context.Background(), "cli", "admin", password, auth.Access{Admin: true}); err != nil {
		t.Fatal(err)
	}
	return r
}

// newEmptyRig is a control plane without any user.
func newEmptyRig(t *testing.T) *rig {
	t.Helper()
	clock := testfix.NewClock(testfix.Epoch)
	st, err := store.Open(context.Background(), filepath.Join(t.TempDir(), "mesh.db"), store.Options{Now: clock.Now})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	sealer, err := auth.NewSealer(bytes.Repeat([]byte{7}, 32))
	if err != nil {
		t.Fatal(err)
	}
	svc := auth.New(auth.Config{DB: st, Sealer: sealer, Now: clock.Now, Params: auth.Params{Time: 1, MemoryKiB: 64, Threads: 1}})
	r := &rig{t: t, st: st, svc: svc, clock: clock}
	db := faultyDB{st: st, broken: &r.broken, pass: &r.pass}
	r.hub = api.NewHub()
	r.rec = api.NewReconciler(db, r.hub, nil)
	d := api.Deps{DB: db, Hub: r.hub, Reconciler: r.rec, Now: clock.Now, ServerURL: origin, Version: "v1.0.0"}
	r.h, err = New(Deps{DB: db, Nodes: api.NewNodes(d), Auth: svc, ServerURL: origin, Version: "v1.0.0", Now: clock.Now,
		Log: slog.New(slog.NewTextHandler(&r.logs, nil))})
	if err != nil {
		t.Fatal(err)
	}
	return r
}

// do sends a request with an optional session cookie; a non-nil form makes
// it a same-origin form POST.
func (r *rig) do(method, path, cookie string, form url.Values) *httptest.ResponseRecorder {
	r.t.Helper()
	var req *http.Request
	if form != nil {
		req = httptest.NewRequest(method, path, strings.NewReader(form.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		req.Header.Set("Origin", origin)
	} else {
		req = httptest.NewRequest(method, path, nil)
	}
	if cookie != "" {
		req.AddCookie(&http.Cookie{Name: auth.CookieName, Value: cookie})
	}
	w := httptest.NewRecorder()
	r.h.ServeHTTP(w, req)
	return w
}

func cookieOf(t *testing.T, w *httptest.ResponseRecorder) string {
	t.Helper()
	for _, c := range w.Result().Cookies() {
		if c.Name == auth.CookieName && c.MaxAge >= 0 {
			return c.Value
		}
	}
	t.Fatalf("no session cookie in %v", w.Header())
	return ""
}

func code(t *testing.T, secret string, at time.Time) string {
	t.Helper()
	c, err := totp.GenerateCodeCustom(secret, at, totp.ValidateOpts{Period: 30, Digits: otp.DigitsSix, Algorithm: otp.AlgorithmSHA1})
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// signIn walks the admin's first sign-in (password, then enrolment) through
// the UI and returns the full session's cookie and CSRF token.
func (r *rig) signIn() (string, string) {
	r.t.Helper()
	return r.signInAs("admin")
}

// signInAs is signIn for any user with the rig's password.
func (r *rig) signInAs(name string) (string, string) {
	r.t.Helper()
	w := r.do(http.MethodPost, "/login", "", url.Values{"username": {name}, "password": {password}})
	if w.Code != http.StatusSeeOther || w.Header().Get("Location") != "/login/enroll" {
		r.t.Fatalf("POST /login = %d %s\n%s", w.Code, w.Header().Get("Location"), w.Body)
	}
	cookie := cookieOf(r.t, w)
	if w := r.do(http.MethodGet, "/login/enroll", cookie, nil); w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "/login/enroll.png") {
		r.t.Fatalf("GET /login/enroll = %d\n%s", w.Code, w.Body)
	}
	key, err := r.svc.BeginEnrollment(context.Background(), cookie)
	if err != nil {
		r.t.Fatal(err)
	}
	s, err := r.svc.Current(context.Background(), cookie)
	if err != nil {
		r.t.Fatal(err)
	}
	w = r.do(http.MethodPost, "/login/enroll", cookie, url.Values{"csrf": {s.CSRF}, "code": {code(r.t, key.Secret(), r.clock.Now())}})
	if w.Code != http.StatusSeeOther || w.Header().Get("Location") != "/" {
		r.t.Fatalf("POST /login/enroll = %d %s\n%s", w.Code, w.Header().Get("Location"), w.Body)
	}
	if name == "admin" {
		r.secret = key.Secret()
	}
	return cookie, s.CSRF
}

func TestEveryResponseCarriesTheSecurityHeaders(t *testing.T) {
	r := newRig(t)
	cookie, _ := r.signIn()
	for _, p := range []string{"/login", "/", "/m/default/nodes", "/m/default/versions", "/m/default/audit", "/m/default/settings", "/users", "/account", "/static/app.css", "/static/forms.js", "/static/copy.js", "/static/download.js", "/static/mobile.js", "/static/favicon.svg", "/nope"} {
		w := r.do(http.MethodGet, p, cookie, nil)
		h := w.Header()
		// same-origin keeps the browser's Origin on the UI's own posts
		// (no-referrer would make it "null", and sign-in impossible).
		if h.Get("Content-Security-Policy") != CSP || h.Get("X-Frame-Options") != "DENY" || h.Get("X-Content-Type-Options") != "nosniff" ||
			h.Get("Referrer-Policy") != "same-origin" {
			t.Errorf("%s: headers %v", p, h)
		}
	}
}

func TestSignInFlow(t *testing.T) {
	r := newRig(t)
	if w := r.do(http.MethodGet, "/login", "", nil); w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `action="/login"`) {
		t.Fatalf("the sign-in page = %d", w.Code)
	}
	cookie, csrf := r.signIn()
	if w := r.do(http.MethodGet, "/m/default/", cookie, nil); w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "Sign out") {
		t.Fatalf("dashboard = %d", w.Code)
	}
	for _, p := range []string{"/login", "/login/totp"} {
		if w := r.do(http.MethodGet, p, cookie, nil); w.Code != http.StatusSeeOther || w.Header().Get("Location") != "/" {
			t.Fatalf("%s for a signed-in user = %d %s", p, w.Code, w.Header().Get("Location"))
		}
	}
	if w := r.do(http.MethodPost, "/logout", cookie, url.Values{"csrf": {csrf}}); w.Code != http.StatusSeeOther {
		t.Fatalf("logout = %d", w.Code)
	}
	if w := r.do(http.MethodGet, "/", cookie, nil); w.Code != http.StatusSeeOther || w.Header().Get("Location") != "/login" {
		t.Fatalf("after logout = %d", w.Code)
	}

	// The second sign-in asks for a code.
	r.clock.Advance(time.Minute)
	w := r.do(http.MethodPost, "/login", "", url.Values{"username": {"admin"}, "password": {password}})
	if w.Header().Get("Location") != "/login/totp" {
		t.Fatalf("second sign-in goes to %q", w.Header().Get("Location"))
	}
	pending := cookieOf(t, w)
	s, _ := r.svc.Current(context.Background(), pending)
	if w := r.do(http.MethodGet, "/login/totp", pending, nil); w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `name="code"`) {
		t.Fatalf("the code page = %d", w.Code)
	}
	// An enrolled account cannot enrol again, and gets no QR code.
	if w := r.do(http.MethodGet, "/login/enroll", pending, nil); w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), "already has an authenticator") {
		t.Fatalf("enrolment for an enrolled account = %d\n%s", w.Code, w.Body)
	}
	if w := r.do(http.MethodGet, "/login/enroll.png", pending, nil); w.Code != http.StatusNotFound {
		t.Fatalf("a QR code for an enrolled account = %d", w.Code)
	}
	if w := r.do(http.MethodPost, "/login/totp", pending, url.Values{"csrf": {s.CSRF}, "code": {"000000"}}); w.Code != http.StatusBadRequest ||
		!strings.Contains(w.Body.String(), "the code is wrong") {
		t.Fatalf("wrong code = %d\n%s", w.Code, w.Body)
	}
	if w := r.do(http.MethodPost, "/login/totp", pending, url.Values{"code": {"000000"}}); w.Code != http.StatusForbidden {
		t.Fatalf("a code without the CSRF token = %d", w.Code)
	}
	if w := r.do(http.MethodGet, "/", pending, nil); w.Code != http.StatusSeeOther {
		t.Fatalf("a pending session reached the dashboard: %d", w.Code)
	}
	w = r.do(http.MethodPost, "/login/totp", pending, url.Values{"csrf": {s.CSRF}, "code": {code(t, r.secret, r.clock.Now())}})
	if w.Code != http.StatusSeeOther || w.Header().Get("Location") != "/" {
		t.Fatalf("the right code = %d %s\n%s", w.Code, w.Header().Get("Location"), w.Body)
	}
	if w := r.do(http.MethodGet, "/m/default/", pending, nil); w.Code != http.StatusOK {
		t.Fatalf("the dashboard after the code = %d", w.Code)
	}
}

// The first admin from the web UI (amendment A52): the sign-in page links
// the setup page while there is no admin; the setup page wants the logged
// code, and refuses another origin, mismatched passwords and a wrong code
// without storing anyone; then it goes on to the authenticator's enrolment
// and closes.
func TestFirstAdminFromTheWeb(t *testing.T) {
	r := newEmptyRig(t)
	ctx := context.Background()
	if w := r.do(http.MethodGet, "/login", "", nil); !strings.Contains(w.Body.String(), `href="/setup"`) {
		t.Fatalf("the sign-in page without an admin:\n%s", w.Body)
	}
	if w := r.do(http.MethodGet, "/setup", "", nil); w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `name="code"`) {
		t.Fatalf("GET /setup = %d", w.Code)
	}
	code, err := r.svc.SetupCode(ctx)
	if err != nil {
		t.Fatal(err)
	}
	form := func(c, again string) url.Values {
		return url.Values{"code": {c}, "username": {"boss"}, "password": {password}, "password2": {again}}
	}
	req := httptest.NewRequest(http.MethodPost, "/setup", strings.NewReader(form(code, password).Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Origin", "https://evil.example")
	w := httptest.NewRecorder()
	r.h.ServeHTTP(w, req)
	if w.Code != http.StatusForbidden {
		t.Fatalf("POST /setup from another origin = %d", w.Code)
	}
	for _, c := range []struct {
		code, again string
		status      int
		text        string
	}{
		{code, "another password", http.StatusBadRequest, "the two passwords differ"},
		{"aaaa-bbbb-cccc-dddd-eeee-ffff-gggg-hhhh", password, http.StatusForbidden, "the setup code is wrong"},
		{"nope", password, http.StatusBadRequest, "the setup code from the control plane"},
	} {
		w := r.do(http.MethodPost, "/setup", "", form(c.code, c.again))
		if w.Code != c.status || !strings.Contains(w.Body.String(), c.text) || !strings.Contains(w.Body.String(), `value="boss"`) {
			t.Errorf("POST /setup with %q, %q = %d:\n%s", c.code, c.again, w.Code, w.Body)
		}
	}
	if open, err := r.svc.SetupOpen(ctx); err != nil || !open {
		t.Fatalf("a refused setup stored an admin: %v, %v", open, err)
	}

	w = r.do(http.MethodPost, "/setup", "", form(code, password))
	if w.Code != http.StatusSeeOther || w.Header().Get("Location") != "/login/enroll" {
		t.Fatalf("POST /setup = %d %v", w.Code, w.Header())
	}
	if w := r.do(http.MethodGet, "/login/enroll", cookieOf(t, w), nil); w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "boss") {
		t.Fatalf("the enrolment after setup = %d", w.Code)
	}
	if !strings.Contains(r.logs.String(), "first admin created on the setup page") {
		t.Errorf("log:\n%s", r.logs.String())
	}
	for _, w := range []*httptest.ResponseRecorder{r.do(http.MethodGet, "/setup", "", nil), r.do(http.MethodPost, "/setup", "", form(code, password))} {
		if w.Code != http.StatusSeeOther || w.Header().Get("Location") != "/login" {
			t.Errorf("the setup page with an admin = %d %v", w.Code, w.Header())
		}
	}
	if w := r.do(http.MethodGet, "/login", "", nil); strings.Contains(w.Body.String(), `href="/setup"`) {
		t.Error("the sign-in page still links the setup page")
	}
}

func TestBadSignInsAreRefusedAndThrottled(t *testing.T) {
	r := newRig(t)
	for i := 0; i < 5; i++ {
		w := r.do(http.MethodPost, "/login", "", url.Values{"username": {"admin"}, "password": {"wrong horse battery"}})
		if w.Code != http.StatusUnauthorized || !strings.Contains(w.Body.String(), "wrong username or password") ||
			!strings.Contains(w.Body.String(), `value="admin"`) {
			t.Fatalf("attempt %d = %d", i+1, w.Code)
		}
	}
	if w := r.do(http.MethodPost, "/login", "", url.Values{"username": {"admin"}, "password": {password}}); w.Code != http.StatusTooManyRequests {
		t.Fatalf("after five failures = %d", w.Code)
	}
}

// heldDB holds its first transactions until gate closes.
type heldDB struct {
	auth.DB
	hold    atomic.Int32 // how many more it holds
	entered chan struct{}
	gate    chan struct{}
}

func (h *heldDB) Tx(ctx context.Context, fn func(*store.Tx) error) error {
	if h.hold.Add(-1) >= 0 {
		h.entered <- struct{}{}
		<-h.gate
	}
	return h.DB.Tx(ctx, fn)
}

// A sign-in that finds as many others from its address still being checked as
// a lockout takes is told to try again, not that it failed (amendment A65):
// 503 with Retry-After, the username kept, nothing in the log. A failure of
// the control plane's own is logged and not shown.
func TestABusySignInIsToldToTryAgain(t *testing.T) {
	r := newRig(t)
	db := &heldDB{DB: r.st, entered: make(chan struct{}), gate: make(chan struct{})}
	log := slog.New(slog.NewTextHandler(&r.logs, nil))
	h, err := New(Deps{DB: r.st, ServerURL: origin, Version: "v1.0.0", Now: r.clock.Now, Log: log,
		Auth: auth.New(auth.Config{DB: db, Now: r.clock.Now, Params: auth.Params{Time: 1, MemoryKiB: 64, Threads: 1}})})
	if err != nil {
		t.Fatal(err)
	}
	r.h = h
	form := url.Values{"username": {"admin"}, "password": {password}}
	const others = 5
	db.hold.Store(others)
	done := make(chan struct{}, others)
	for range others {
		go func() {
			r.do(http.MethodPost, "/login", "", form)
			done <- struct{}{}
		}()
	}
	for range others {
		select {
		case <-db.entered:
		case <-time.After(10 * time.Second):
			t.Fatal("a sign-in did not reach the store")
		}
	}
	w := r.do(http.MethodPost, "/login", "", form)
	close(db.gate)
	for range others {
		<-done
	}
	if w.Code != http.StatusServiceUnavailable || w.Header().Get("Retry-After") == "" || !strings.Contains(w.Body.String(), "try again in a few seconds") ||
		!strings.Contains(w.Body.String(), `value="admin"`) {
		t.Errorf("a sign-in beside %d others = %d %v\n%s", others, w.Code, w.Header(), w.Body)
	}
	if r.logs.Len() != 0 {
		t.Errorf("log:\n%s", r.logs.String())
	}

	u := &ui{Deps: Deps{Log: log}}
	if status, msg := u.signInRefusal(httptest.NewRecorder(), "sign-in failed", errDisk); status != http.StatusInternalServerError ||
		strings.Contains(msg, "mesh.db") || !strings.Contains(r.logs.String(), "mesh.db") {
		t.Errorf("a failing store = %d %q, log %q", status, msg, r.logs.String())
	}
}

func TestPagesNeedAFullSession(t *testing.T) {
	r := newRig(t)
	if w := r.do(http.MethodGet, "/m/default/nodes", "", nil); w.Code != http.StatusSeeOther || w.Header().Get("Location") != "/login" {
		t.Fatalf("GET without a session = %d", w.Code)
	}
	if w := r.do(http.MethodPost, "/m/default/nodes", "", url.Values{"name": {"x"}}); w.Code != http.StatusUnauthorized {
		t.Fatalf("POST without a session = %d", w.Code)
	}
	req := httptest.NewRequest(http.MethodGet, "/m/default/fragments/nodes", nil)
	req.Header.Set("HX-Request", "true")
	w := httptest.NewRecorder()
	r.h.ServeHTTP(w, req)
	if w.Code != http.StatusUnauthorized || w.Header().Get("HX-Redirect") != "/login" {
		t.Fatalf("an htmx refresh without a session = %d %v", w.Code, w.Header())
	}
	for _, p := range []string{"/login/totp", "/login/enroll", "/login/enroll.png"} {
		if w := r.do(http.MethodGet, p, "", nil); w.Code != http.StatusSeeOther {
			t.Errorf("%s without a session = %d", p, w.Code)
		}
	}
}

// A change needs the same origin and the session's CSRF token; a refused
// change writes nothing.
func TestChangesNeedOriginAndCSRF(t *testing.T) {
	r := newRig(t)
	cookie, csrf := r.signIn()
	add := url.Values{"name": {"vps-1"}, "role": {"hub"}}
	if w := r.do(http.MethodPost, "/m/default/nodes", cookie, add); w.Code != http.StatusForbidden {
		t.Fatalf("without the CSRF token = %d", w.Code)
	}
	add.Set("csrf", "wrong")
	if w := r.do(http.MethodPost, "/m/default/nodes", cookie, add); w.Code != http.StatusForbidden {
		t.Fatalf("with a wrong CSRF token = %d", w.Code)
	}
	add.Set("csrf", csrf)
	req := httptest.NewRequest(http.MethodPost, "/m/default/nodes", strings.NewReader(add.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Origin", "https://evil.example")
	req.AddCookie(&http.Cookie{Name: auth.CookieName, Value: cookie})
	w := httptest.NewRecorder()
	r.h.ServeHTTP(w, req)
	if w.Code != http.StatusForbidden {
		t.Fatalf("from another origin = %d", w.Code)
	}
	if w := r.do(http.MethodPost, "/login", "", nil); w.Code != http.StatusForbidden {
		t.Fatalf("a sign-in POST without Origin = %d", w.Code)
	}
	if list := r.nodes(); len(list) != 0 {
		t.Fatalf("refused requests added %d nodes", len(list))
	}
}

func (r *rig) nodes() []store.Node {
	r.t.Helper()
	var out []store.Node
	if err := r.st.MeshTx(context.Background(), store.FirstMesh, func(tx *store.MeshTx) error {
		var err error
		out, err = tx.Nodes()
		return err
	}); err != nil {
		r.t.Fatal(err)
	}
	return out
}

// A token for a node seen within five minutes asks first, since it cuts
// the running node off (amendment A50); confirmed, it does, and says so.
func TestTokenForARunningNode(t *testing.T) {
	r := newRig(t)
	cookie, csrf := r.signIn()
	post := func(path string, form url.Values) *httptest.ResponseRecorder {
		t.Helper()
		form.Set("csrf", csrf)
		return r.do(http.MethodPost, path, cookie, form)
	}
	if w := post("/m/default/nodes", url.Values{"name": {"vps-1"}, "role": {"hub"}, "endpoint": {"203.0.113.10:51820"}}); w.Code != http.StatusOK {
		t.Fatalf("add = %d", w.Code)
	}
	if err := r.st.MeshTx(context.Background(), store.FirstMesh, func(tx *store.MeshTx) error {
		n, err := tx.NodeByName("vps-1")
		if err != nil {
			return err
		}
		n.Enrolled, n.WGPubKey, n.IdentityPubKey = true, testfix.WGKey(1), testfix.IdentityKeyB64(1)
		if err := tx.UpdateNode(n); err != nil {
			return err
		}
		return tx.RecordStatus(n.ID, store.StatusUpdate{AgentVersion: "v1.0.0", WGBackend: "kernel", StatusJSON: "{}"})
	}); err != nil {
		t.Fatal(err)
	}
	if w := post("/m/default/nodes/vps-1/token", url.Values{}); w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "Cut vps-1 off and issue a token") ||
		!r.nodes()[0].Enrolled {
		t.Fatalf("token for a running node = %d\n%s", w.Code, w.Body)
	}
	if w := post("/m/default/nodes/vps-1/token", url.Values{"confirm": {"yes"}}); w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "is cut off now") ||
		r.nodes()[0].Enrolled {
		t.Fatalf("token confirmed = %d\n%s", w.Code, w.Body)
	}
	if w := post("/m/default/nodes/ghost/token", url.Values{}); w.Code != http.StatusNotFound {
		t.Fatalf("token for an unknown node = %d", w.Code)
	}
}

// An agent on an older release than the control plane's (v1.0.0 here) is
// tagged on the dashboard, and its page says how to update it: on the host
// and in a container; one on the same release is neither (amendment A61).
func TestAnOutdatedAgentIsMarked(t *testing.T) {
	r := newRig(t)
	cookie, csrf := r.signIn()
	for _, form := range []url.Values{
		{"name": {"vps-1"}, "role": {"hub"}, "endpoint": {"203.0.113.10:51820"}},
		{"name": {"nas"}, "role": {"spoke"}},
	} {
		form.Set("csrf", csrf)
		if w := r.do(http.MethodPost, "/m/default/nodes", cookie, form); w.Code != http.StatusOK {
			t.Fatalf("add %s = %d", form.Get("name"), w.Code)
		}
	}
	if err := r.st.MeshTx(context.Background(), store.FirstMesh, func(tx *store.MeshTx) error {
		ns, err := tx.Nodes()
		if err != nil {
			return err
		}
		for _, n := range ns {
			v := map[string]string{"vps-1": "v1.0.0", "nas": "v1.0.0-rc10"}[n.Name]
			if err := tx.RecordStatus(n.ID, store.StatusUpdate{AgentVersion: v, WGBackend: "kernel", StatusJSON: "{}"}); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}

	dash := r.do(http.MethodGet, "/m/default/fragments/nodes", cookie, nil).Body.String()
	if !strings.Contains(dash, `<td>v1.0.0-rc10 <span class="tag"`) || strings.Count(dash, `class="tag"`) != 1 {
		t.Errorf("the dashboard does not tag the nas alone:\n%s", dash)
	}
	nas := r.do(http.MethodGet, "/m/default/nodes/nas", cookie, nil).Body.String()
	for _, want := range []string{`v1.0.0-rc10, kernel WireGuard <span class="tag">update</span>`,
		`<tr><th>Update</th><td><span class="copy">curl -fsSL ` + origin + `/update.sh | sudo sh</span></td></tr>`,
		`set its image to <span class="copy">ghcr.io/hafio/vpn-mesh-utility:1.0.0</span>`} {
		if !strings.Contains(nas, want) {
			t.Errorf("the nas's page lacks %s", want)
		}
	}
	if vps1 := r.do(http.MethodGet, "/m/default/nodes/vps-1", cookie, nil).Body.String(); strings.Contains(vps1, "<th>Update") ||
		strings.Contains(vps1, `class="tag"`) {
		t.Errorf("vps-1 is current, but its page offers an update:\n%s", vps1)
	}
}

// A link the TCP fallback carries (amendment A57) shows as a TCP tag on the
// dashboard's peer chips at both ends and in the node page's Via column,
// with the endpoint as reported; the Connection row says which hubs the
// spoke reaches that way and which spokes come in through the hub's; State
// says nothing of it. Both pages offer to try UDP again (amendment A60): the
// spoke is asked while its event stream is open, and said not to be asked
// while it is not.
func TestTCPFallbackShowsOnThePeers(t *testing.T) {
	r := newRig(t)
	cookie, csrf := r.signIn()
	ids := map[string]int64{}
	for _, form := range []url.Values{
		{"name": {"vps-1"}, "role": {"hub"}, "endpoint": {"203.0.113.10:51820"}},
		{"name": {"nas"}, "role": {"spoke"}},
	} {
		form.Set("csrf", csrf)
		if w := r.do(http.MethodPost, "/m/default/nodes", cookie, form); w.Code != http.StatusOK {
			t.Fatalf("add %s = %d", form.Get("name"), w.Code)
		}
	}
	if err := r.st.MeshTx(context.Background(), store.FirstMesh, func(tx *store.MeshTx) error {
		ns, err := tx.Nodes()
		if err != nil {
			return err
		}
		for i, n := range ns {
			k := byte(i + 1)
			n.Enrolled, n.WGPubKey, n.IdentityPubKey = true, testfix.WGKey(k), testfix.IdentityKeyB64(k)
			if err := tx.UpdateNode(n); err != nil {
				return err
			}
			ids[n.Name] = n.ID
		}
		at := testfix.Epoch.Unix()
		if err := tx.RecordStatus(ids["vps-1"], store.StatusUpdate{AgentVersion: "v1.0.0", WGBackend: "kernel", StatusJSON: "{}",
			Peers: []store.PeerStat{{PeerID: ids["nas"], LastRx: at, Endpoint: "198.51.100.7:40312", Transport: proto.TransportTCP}}}); err != nil {
			return err
		}
		return tx.RecordStatus(ids["nas"], store.StatusUpdate{AgentVersion: "v1.0.0", WGBackend: "kernel", StatusJSON: "{}",
			Peers: []store.PeerStat{{PeerID: ids["vps-1"], LastRx: at, Endpoint: "203.0.113.10:18443", Transport: proto.TransportTCP}}})
	}); err != nil {
		t.Fatal(err)
	}

	dash := r.do(http.MethodGet, "/m/default/fragments/nodes", cookie, nil).Body.String()
	for _, peer := range []string{"nas", "vps-1"} {
		if !regexp.MustCompile(`<span class="peer">` + peer + ` [^<]*<span class="via"[^>]*>TCP</span></span>`).MatchString(dash) {
			t.Errorf("no TCP tag on the chip of %s:\n%s", peer, dash)
		}
	}
	if strings.Contains(dash, "over TCP") {
		t.Errorf("State speaks of the TCP fallback:\n%s", dash)
	}
	for name, want := range map[string][]string{
		"nas": {"<tr><th>Connection</th><td>TCP fallback to vps-1: WireGuard over UDP is blocked on its network</td></tr>",
			`<td>vps-1</td><td><span class="via">TCP</span> fallback</td><td>203.0.113.10:18443</td>`},
		"vps-1": {"<tr><th>Connection</th><td>UDP; over its TCP fallback: nas</td></tr>",
			`<td>nas</td><td><span class="via">TCP</span> fallback</td><td>198.51.100.7:40312</td>`},
	} {
		body := r.do(http.MethodGet, "/m/default/nodes/"+name, cookie, nil).Body.String()
		for _, w := range want {
			if !strings.Contains(body, w) {
				t.Errorf("the page of %s lacks %s", name, w)
			}
		}
		if strings.Contains(body, "/tcp") || strings.Contains(body, "over TCP") {
			t.Errorf("the page of %s still marks the endpoint or the state:\n%s", name, body)
		}
		if !strings.Contains(body, `action="/m/default/nodes/`+name+`/udp-retry"`) || !strings.Contains(body, ">Try UDP again</button>") {
			t.Errorf("the page of %s offers no UDP retry", name)
		}
	}

	retry := func(name string) *httptest.ResponseRecorder {
		t.Helper()
		return r.do(http.MethodPost, "/m/default/nodes/"+name+"/udp-retry", cookie, url.Values{"csrf": {csrf}})
	}
	st, cancel := r.hub.Subscribe(ids["nas"], store.FirstMesh)
	if w := retry("vps-1"); w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "Asked nas to try UDP again with vps-1") {
		t.Fatalf("retry through vps-1 = %d\n%s", w.Code, w.Body)
	}
	if ev := <-st.UDPRetry; !slices.Equal(ev.Hubs, []string{"vps-1"}) {
		t.Fatalf("the nas's event %+v", ev)
	}
	cancel()
	if w := retry("nas"); w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "nas is not connected to the control plane, so it was not asked") {
		t.Fatalf("retry of an unconnected nas = %d\n%s", w.Code, w.Body)
	}
	if w := retry("ghost"); w.Code != http.StatusNotFound {
		t.Fatalf("retry of an unknown node = %d", w.Code)
	}
}

// connection and andList word the node page's Connection row (amendment
// A57): nothing without a report, UDP, the hubs a spoke reaches through
// their TCP fallback, the spokes that come in through a hub's.
func TestConnection(t *testing.T) {
	tcp := func(name string) peerRow { return peerRow{Name: name, TCP: true} }
	for _, c := range []struct {
		spoke bool
		peers []peerRow
		want  string
	}{
		{false, nil, ""},
		{true, []peerRow{{Name: "vps-1"}}, "UDP"},
		{true, []peerRow{tcp("vps-1"), {Name: "vps-2"}}, "TCP fallback to vps-1: WireGuard over UDP is blocked on its network"},
		{false, []peerRow{{Name: "vps-2"}, tcp("a"), tcp("b"), tcp("c")}, "UDP; over its TCP fallback: a, b and c"},
	} {
		if got := connection(c.spoke, c.peers); got != c.want {
			t.Errorf("connection(%v, %v) = %q, want %q", c.spoke, c.peers, got, c.want)
		}
	}
	if got := andList([]string{"a", "b"}); got != "a and b" {
		t.Errorf("two = %q", got)
	}
}

// The page after a node is added, or given a new token, shows the ways to
// run it in a container, filled with its values and its token (amendment
// A53): compose and Swarm on the host network for a client node, the mesh
// network, compose and Swarm for a container-mode node, a note for a
// server node on its host's network, nothing for a phone.
func TestEnrollmentShowsSamples(t *testing.T) {
	r := newRig(t)
	cookie, csrf := r.signIn()
	post := func(path string, form url.Values) string {
		t.Helper()
		form.Set("csrf", csrf)
		w := r.do(http.MethodPost, path, cookie, form)
		if w.Code != http.StatusOK {
			t.Fatalf("POST %s = %d\n%s", path, w.Code, w.Body)
		}
		return w.Body.String()
	}
	token := func(body string) string {
		m := regexp.MustCompile(`<code class="secret">([A-Za-z0-9_-]{43})</code>`).FindStringSubmatch(body)
		if m == nil {
			t.Fatalf("no token on the page:\n%s", body)
		}
		return m[1]
	}
	for _, c := range []struct {
		form    url.Values
		want    []string
		notWant []string
	}{
		{url.Values{"name": {"vps-1"}, "role": {"hub"}, "endpoint": {"203.0.113.10:51820"}},
			[]string{"Or in a container", "runs from install.sh", "add it again in container mode", "add <code>--data &lt;dir&gt;</code>"},
			[]string{"<details", "docker compose"}},
		{url.Values{"name": {"nas"}, "role": {"spoke"}},
			[]string{"Or in a container", "network_mode: host", "image: ghcr.io/hafio/vpn-mesh-utility:1.0.0", "MESHCTL_NAME: nas",
				"node.labels.meshctl.default.nas == true", "docker stack deploy -c meshctl-default-nas.yml meshctl-default-nas",
				"updates with its image: set it to <code>ghcr.io/hafio/vpn-mesh-utility:1.0.0</code>"},
			[]string{"runs from install.sh", "docker network create"}},
		{url.Values{"name": {"box"}, "role": {"spoke"}, "mode": {"container"}},
			[]string{"docker network create --internal --subnet 10.77.0.0/16", "--config-from meshctl-mesh-config meshctl-mesh",
				"networks: [egress, meshctl-mesh]", "meshctl-default-box", "Docker Desktop on Windows", "- ./machine-id:/etc/machine-id:ro"},
			[]string{"network_mode: host"}},
		{url.Values{"name": {"phone"}, "role": {"phone"}}, nil, []string{"Or in a container", "runs from install.sh"}},
	} {
		body := post("/m/default/nodes", c.form)
		want := c.want
		if len(want) > 0 && c.form.Get("role") != "hub" {
			want = append(want, "MESHCTL_TOKEN="+token(body)+" docker")
		}
		for _, w := range want {
			if !strings.Contains(body, w) {
				t.Errorf("%s: no %q on the page", c.form.Get("name"), w)
			}
		}
		for _, w := range c.notWant {
			if strings.Contains(body, w) {
				t.Errorf("%s: %q on the page", c.form.Get("name"), w)
			}
		}
	}
	if body := post("/m/default/nodes/nas/token", url.Values{}); !strings.Contains(body, "network_mode: host") ||
		!strings.Contains(body, "MESHCTL_TOKEN="+token(body)+" docker compose up -d") {
		t.Errorf("a new token's page has no samples:\n%s", body)
	}
}

func TestNodeLifecycle(t *testing.T) {
	r := newRig(t)
	cookie, csrf := r.signIn()
	post := func(path string, form url.Values) *httptest.ResponseRecorder {
		t.Helper()
		form.Set("csrf", csrf)
		return r.do(http.MethodPost, path, cookie, form)
	}

	w := post("/m/default/nodes", url.Values{"name": {"vps-1"}, "role": {"hub"}, "endpoint": {"203.0.113.10:51820"}, "can_exit": {"on"}})
	body := w.Body.String()
	if w.Code != http.StatusOK || !strings.Contains(body, "shown once") || !strings.Contains(body, "install.sh | sudo sh -s -- --mesh default --token ") ||
		!strings.Contains(body, "elevated PowerShell") || !strings.Contains(body, "reinstall.sh | sudo sh -s -- --mesh default --action rejoin --token ") ||
		!strings.Contains(body, "/reinstall.ps1 | iex") || !strings.Contains(body, "reinstall.sh | sudo sh -s -- --mesh default --action reinstall</pre>") ||
		!strings.Contains(body, "uninstall.sh | sudo sh -s -- --mesh default</pre>") || !strings.Contains(body, "/uninstall.ps1 | iex</pre>") ||
		!strings.Contains(body, "reinstall.sh | sudo sh -s -- --mesh default --action fresh --token ") ||
		!strings.Contains(body, "/update.sh | sudo sh</pre>") || !strings.Contains(body, "/update.ps1 | iex</pre>") {
		t.Fatalf("add = %d\n%s", w.Code, body)
	}
	if w := post("/m/default/nodes", url.Values{"name": {"Bad Name"}, "role": {"hub"}}); w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), `value="Bad Name"`) {
		t.Fatalf("a bad name = %d (and the form must keep what was typed)", w.Code)
	}
	if w := post("/m/default/nodes", url.Values{"name": {"x"}, "role": {"hub"}, "mtu": {"lots"}}); w.Code != http.StatusBadRequest {
		t.Fatalf("a non-numeric MTU = %d", w.Code)
	}
	if w := r.do(http.MethodGet, "/m/default/nodes/vps-1", cookie, nil); w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "203.0.113.10:51820") {
		t.Fatalf("node page = %d", w.Code)
	}
	// A second copy the control plane refused (amendment A50) is named.
	if err := r.st.Tx(context.Background(), func(tx *store.Tx) error {
		n, err := tx.In(store.FirstMesh).NodeByName("vps-1")
		if err != nil {
			return err
		}
		return tx.RecordRefusal(n.ID, store.Refusal{Code: proto.CodeDuplicate, Hostname: "copy.example.com", SameMachine: true, At: r.clock.Now().Unix()})
	}); err != nil {
		t.Fatal(err)
	}
	if w := r.do(http.MethodGet, "/m/default/nodes/vps-1", cookie, nil); !strings.Contains(w.Body.String(), "a second copy on copy.example.com, the same machine, was refused") {
		t.Fatalf("node page without the refused copy:\n%s", w.Body.String())
	}
	if w := post("/m/default/nodes/vps-1", url.Values{"endpoint": {"203.0.113.10:51820"}, "listen_port": {"51820"}, "mtu": {"1380"}}); w.Code != http.StatusOK ||
		!strings.Contains(w.Body.String(), "Saved") {
		t.Fatalf("edit = %d\n%s", w.Code, w.Body)
	}
	n := r.nodes()[0]
	if n.MTU != 1380 || n.CanExit {
		t.Fatalf("after edit %+v (an unticked box clears can_exit)", n)
	}
	// A server's TCP fallback port (amendment A57): a number turns it on,
	// an empty field off, anything else is refused and changes nothing.
	edit := url.Values{"endpoint": {"203.0.113.10:51820"}, "listen_port": {"51820"}, "mtu": {"1380"}, "tcp_port": {"8443"}}
	if w := post("/m/default/nodes/vps-1", edit); w.Code != http.StatusOK || r.nodes()[0].TCPPort != 8443 {
		t.Fatalf("tcp fallback on = %d, port %d", w.Code, r.nodes()[0].TCPPort)
	}
	edit.Set("tcp_port", "8443x")
	if w := post("/m/default/nodes/vps-1", edit); !strings.Contains(w.Body.String(), "must be a number") || r.nodes()[0].TCPPort != 8443 {
		t.Fatalf("a bad tcp port = %d, port %d\n%s", w.Code, r.nodes()[0].TCPPort, w.Body)
	}
	edit.Set("tcp_port", "")
	if w := post("/m/default/nodes/vps-1", edit); w.Code != http.StatusOK || r.nodes()[0].TCPPort != 0 {
		t.Fatalf("tcp fallback off = %d, port %d", w.Code, r.nodes()[0].TCPPort)
	}
	for _, step := range []string{"disable", "enable"} {
		if w := post("/m/default/nodes/vps-1/"+step, url.Values{}); w.Code != http.StatusOK {
			t.Fatalf("%s = %d", step, w.Code)
		}
	}
	if w := post("/m/default/nodes/vps-1/token", url.Values{}); w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "New join token") {
		t.Fatalf("token = %d", w.Code)
	}
	if w := r.do(http.MethodGet, "/m/default/nodes/vps-1/remove", cookie, nil); w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "Remove vps-1") {
		t.Fatalf("remove page = %d", w.Code)
	}
	if w := post("/m/default/nodes/vps-1/remove", url.Values{}); w.Code != http.StatusSeeOther || len(r.nodes()) != 0 {
		t.Fatalf("remove = %d, %d nodes left", w.Code, len(r.nodes()))
	}
	if w := r.do(http.MethodGet, "/m/default/nodes/vps-1", cookie, nil); w.Code != http.StatusNotFound {
		t.Fatalf("a removed node's page = %d", w.Code)
	}
	var audit []store.AuditEntry
	if err := r.st.MeshTx(context.Background(), store.FirstMesh, func(tx *store.MeshTx) error {
		var err error
		audit, err = tx.AuditLog(1, 0)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if len(audit) != 1 || audit[0].Action != "node.rm" || audit[0].Actor != "user:admin" || audit[0].UserID == 0 {
		t.Fatalf("audit %+v", audit)
	}
	if w := r.do(http.MethodGet, "/m/default/audit", cookie, nil); w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "node.rm") {
		t.Fatalf("audit page = %d", w.Code)
	}
}

// A spoke's page says how it runs in a container -- from a compose file of
// the operator's own (amendment A48); a server's does not, and there is no
// compose file to download.
func TestSpokeRunsInAContainer(t *testing.T) {
	r := newRig(t)
	r.seedServers()
	cookie, csrf := r.signIn()
	form := url.Values{"name": {"nas"}, "role": {"spoke"}, "csrf": {csrf}}
	if w := r.do(http.MethodPost, "/m/default/nodes", cookie, form); w.Code != http.StatusOK {
		t.Fatalf("add spoke = %d\n%s", w.Code, w.Body)
	}
	body := r.do(http.MethodGet, "/m/default/nodes/nas", cookie, nil).Body.String()
	if !strings.Contains(body, "Run in a container") || !strings.Contains(body, "docs/containers.md") || strings.Contains(body, "/compose") {
		t.Fatalf("the spoke page must point at the samples:\n%s", body)
	}
	if body := r.do(http.MethodGet, "/m/default/nodes/vps-1", cookie, nil).Body.String(); strings.Contains(body, "Run in a container") {
		t.Fatalf("a server's page offers to run it in a container:\n%s", body)
	}
	if w := r.do(http.MethodGet, "/m/default/nodes/nas/compose", cookie, nil); w.Code == http.StatusOK {
		t.Fatalf("a compose file downloaded:\n%s", w.Body)
	}
}

// A container-mode node from the add form (amendment A37): its page names
// the mode and its container network's values (amendment A48) and leaves
// out what container mode cannot do (an exit); a host-mode node's edit
// form puts its containers on the mesh and takes them off.
func TestContainerModePages(t *testing.T) {
	r := newRig(t)
	r.seedServers()
	cookie, csrf := r.signIn()
	form := url.Values{"name": {"box"}, "role": {"spoke"}, "mode": {"container"}, "csrf": {csrf}}
	if w := r.do(http.MethodPost, "/m/default/nodes", cookie, form); w.Code != http.StatusOK {
		t.Fatalf("add a container-mode spoke = %d\n%s", w.Code, w.Body)
	}
	body := r.do(http.MethodGet, "/m/default/nodes/box", cookie, nil).Body.String()
	for _, want := range []string{"container: only its containers are on the mesh", testfix.ContainerSubnet, "Containers on the mesh",
		`<td><span class="copy">meshctl-mesh</span></td>`, `<td><span class="copy">10.77.128.128/25</span></td>`,
		`<tr><th>Agent address</th><td><span class="copy">10.77.128.2</span></td></tr>`, "MESHCTL_TOKEN", "docs/containers.md"} {
		if !strings.Contains(body, want) {
			t.Errorf("the container-mode page lacks %q", want)
		}
	}
	if strings.Contains(body, `name="exit"`) || strings.Contains(body, `name="containers"`) || strings.Contains(body, "/compose") {
		t.Errorf("the container-mode page offers an exit, a containers switch or a compose file:\n%s", body)
	}
	// The DNS page lists what box's runtime reported (amendment A38): how a
	// published name resolves, and why one is not.
	if body := r.do(http.MethodGet, "/m/default/dns", cookie, nil).Body.String(); !strings.Contains(body, "No container has reported a name yet") {
		t.Fatalf("the DNS page without names:\n%s", body)
	}
	if err := r.st.MeshTx(context.Background(), store.FirstMesh, func(tx *store.MeshTx) error {
		box, err := tx.NodeByName("box")
		if err != nil {
			return err
		}
		_, err = tx.SetContainerNames(box.ID, []store.ContainerName{{Name: "web", IP: "10.77.128.129", Kind: proto.NameService},
			{Name: "vps-1", IP: "10.77.128.129", Kind: proto.NameAlias}})
		return err
	}); err != nil {
		t.Fatal(err)
	}
	body = r.do(http.MethodGet, "/m/default/dns", cookie, nil).Body.String()
	for _, want := range []string{"<code>web.mesh</code>, <code>web.box.mesh</code>", "not published: node vps-1 has this name"} {
		if !strings.Contains(body, want) {
			t.Errorf("the DNS page lacks %q:\n%s", want, body)
		}
	}

	form = url.Values{"name": {"pc"}, "role": {"spoke"}, "containers": {"on"}, "csrf": {csrf}}
	if w := r.do(http.MethodPost, "/m/default/nodes", cookie, form); w.Code != http.StatusOK {
		t.Fatalf("add a host-mode spoke with containers = %d\n%s", w.Code, w.Body)
	}
	if body := r.do(http.MethodGet, "/m/default/nodes/pc", cookie, nil).Body.String(); !strings.Contains(body, "10.77.129.0/24") ||
		!strings.Contains(body, `name="containers" checked`) {
		t.Fatalf("the host-mode page must show its containers:\n%s", body)
	}
	// A host-mode node with containers shows its network's values: the
	// agent's bridge, no agent address of its own, the servers for Swarm.
	body = r.do(http.MethodGet, "/m/default/nodes/pc", cookie, nil).Body.String()
	for _, want := range []string{"Containers on the mesh", "on the bridge meshctl0", `<td><span class="copy">10.77.129.128/25</span></td>`, "<td>10.77.129.1, search mesh, ndots:1",
		"a Swarm service: 10.77.0.1, 10.77.0.2"} {
		if !strings.Contains(body, want) {
			t.Errorf("the host-mode page lacks %q", want)
		}
	}
	if strings.Contains(body, "<tr><th>Agent address</th>") {
		t.Errorf("the host-mode page names an agent address:\n%s", body)
	}
	edit := url.Values{"mtu": {"1420"}, "keepalive": {"25"}, "csrf": {csrf}} // containers unticked
	if w := r.do(http.MethodPost, "/m/default/nodes/pc", cookie, edit); w.Code != http.StatusOK || strings.Contains(w.Body.String(), "10.77.129.0/24") {
		t.Fatalf("untick containers = %d\n%s", w.Code, w.Body)
	}
	form = url.Values{"name": {"ph"}, "role": {"phone"}, "mode": {"container"}, "csrf": {csrf}}
	if w := r.do(http.MethodPost, "/m/default/nodes", cookie, form); w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), "no agent") {
		t.Fatalf("a container-mode phone = %d\n%s", w.Code, w.Body)
	}
}

// The DNS page lists the zone and manages the custom records; the firewall
// page shows each server's rules with their source and manages the custom
// rules. A refusal comes back on the page with the form as it was.
func TestDNSPage(t *testing.T) {
	r := newRig(t)
	r.seedServers()
	cookie, csrf := r.signIn()
	post := func(path string, form url.Values) *httptest.ResponseRecorder {
		t.Helper()
		form.Set("csrf", csrf)
		return r.do(http.MethodPost, path, cookie, form)
	}
	body := r.do(http.MethodGet, "/m/default/dns", cookie, nil).Body.String()
	for _, want := range []string{"<td>vps-1.mesh</td><td>10.77.0.1</td>", "automatic", "1.1.1.1, 9.9.9.9", "any other container uses its own resolver"} {
		if !strings.Contains(body, want) {
			t.Fatalf("the DNS page lacks %q:\n%s", want, body)
		}
	}
	if w := post("/m/default/dns", url.Values{"name": {"files"}, "node": {"vps-2"}}); w.Code != http.StatusOK ||
		!strings.Contains(w.Body.String(), "Record files added; config v") || !strings.Contains(w.Body.String(), `action="/m/default/dns/files/remove"`) {
		t.Fatalf("add record = %d\n%s", w.Code, w.Body)
	}
	if w := post("/m/default/dns", url.Values{"name": {"vps-1"}, "ip": {"10.77.1.5"}}); w.Code != http.StatusConflict ||
		!strings.Contains(w.Body.String(), "has the name of a node") || !strings.Contains(w.Body.String(), `value="10.77.1.5"`) {
		t.Fatalf("a record named like a node = %d\n%s", w.Code, w.Body)
	}
	if w := r.do(http.MethodPost, "/m/default/dns", cookie, url.Values{"name": {"x"}, "ip": {"10.77.1.5"}}); w.Code != http.StatusForbidden {
		t.Fatalf("a record without the CSRF token = %d", w.Code)
	}
	if w := post("/m/default/dns/files/remove", url.Values{}); w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "Record files removed") {
		t.Fatalf("remove record = %d\n%s", w.Code, w.Body)
	}
	// A full name (amendment A71) is shown without the zone, follows a node
	// and is removed by its name; without a node the form keeps its values.
	if w := post("/m/default/dns", url.Values{"name": {"app.example.org"}, "node": {"vps-2"}, "fqdn": {"on"}}); w.Code != http.StatusOK ||
		!strings.Contains(w.Body.String(), "<td>app.example.org</td><td>10.77.0.2</td><td>vps-2</td>") ||
		!strings.Contains(w.Body.String(), `action="/m/default/dns/app.example.org/remove"`) {
		t.Fatalf("add a full name = %d\n%s", w.Code, w.Body)
	}
	if w := post("/m/default/dns", url.Values{"name": {"web.example.org"}, "fqdn": {"on"}}); w.Code != http.StatusBadRequest ||
		!strings.Contains(w.Body.String(), "a full name follows a node") || !strings.Contains(w.Body.String(), `name="fqdn" checked`) {
		t.Fatalf("a full name without a node = %d\n%s", w.Code, w.Body)
	}
	if w := post("/m/default/dns/app.example.org/remove", url.Values{}); w.Code != http.StatusOK ||
		!strings.Contains(w.Body.String(), "Record app.example.org removed") {
		t.Fatalf("remove a full name = %d\n%s", w.Code, w.Body)
	}
}

// The IPv6 side (M8): Settings sets the mesh's IPv6 prefix, after which the
// add and edit forms take families and IPv6 addresses, and DNS records an
// IPv6 address.
func TestDualStackPages(t *testing.T) {
	r := newRig(t)
	r.seedServers()
	cookie, csrf := r.signIn()
	post := func(path string, form url.Values) *httptest.ResponseRecorder {
		t.Helper()
		form.Set("csrf", csrf)
		return r.do(http.MethodPost, path, cookie, form)
	}
	byName := func(name string) store.Node {
		t.Helper()
		for _, n := range r.nodes() {
			if n.Name == name {
				return n
			}
		}
		t.Fatalf("no node %s", name)
		return store.Node{}
	}
	if body := r.do(http.MethodGet, "/m/default/nodes", cookie, nil).Body.String(); strings.Contains(body, `name="ip_family"`) {
		t.Fatal("the add form offers families before the mesh has IPv6")
	}
	if body := r.do(http.MethodGet, "/m/default/settings", cookie, nil).Body.String(); !strings.Contains(body, "The mesh runs IPv4 only") ||
		!strings.Contains(body, `action="/m/default/settings/ipv6"`) {
		t.Fatalf("Settings without IPv6:\n%s", body)
	}
	if w := post("/m/default/settings/ipv6", url.Values{"ipv6_prefix": {"fd10::/40"}}); w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), "/48 to /64") {
		t.Fatalf("a /40 = %d\n%s", w.Code, w.Body)
	}
	if w := post("/m/default/settings/ipv6", url.Values{"ipv6_prefix": {testfix.MeshCIDR6}}); w.Code != http.StatusOK ||
		!strings.Contains(w.Body.String(), "IPv6 prefix "+testfix.MeshCIDR6+"; 2 node(s) have an IPv6 mesh address; config v") ||
		!strings.Contains(w.Body.String(), "<code>"+testfix.MeshCIDR6+"</code>") {
		t.Fatalf("set the prefix = %d\n%s", w.Code, w.Body)
	}

	if w := post("/m/default/nodes", url.Values{"name": {"pad"}, "role": {"spoke"}, "ip_family": {"ipv6"}}); w.Code != http.StatusOK {
		t.Fatalf("add an IPv6-only spoke = %d\n%s", w.Code, w.Body)
	}
	if n := byName("pad"); n.MeshIP != "" || n.MeshIP6 != "fd10:77::2:1" || n.Family != proto.FamilyIPv6 {
		t.Fatalf("pad %+v", n)
	}
	if w := post("/m/default/nodes", url.Values{"name": {"x"}, "role": {"spoke"}, "ip6": {"fd20::5"}}); w.Code != http.StatusBadRequest ||
		!strings.Contains(w.Body.String(), "outside the mesh") || !strings.Contains(w.Body.String(), `value="fd20::5"`) {
		t.Fatalf("an IPv6 outside the mesh = %d\n%s", w.Code, w.Body)
	}
	body := r.do(http.MethodGet, "/m/default/nodes", cookie, nil).Body.String()
	if !strings.Contains(body, `name="ip_family"`) || !strings.Contains(body, "<td>fd10:77::2:1</td>") {
		t.Fatalf("the nodes page with IPv6:\n%s", body)
	}
	body = r.do(http.MethodGet, "/m/default/nodes/pad", cookie, nil).Body.String()
	for _, want := range []string{"none (IPv6 only)", `<th>Mesh IPv6</th><td><span class="copy">fd10:77::2:1</span></td>`, "ipv6 only", `name="ipv6_form"`, `<option value="ipv6" selected>`} {
		if !strings.Contains(body, want) {
			t.Errorf("pad's page lacks %q", want)
		}
	}
	spoke := func(kv ...string) url.Values {
		v := url.Values{"ipv6_form": {"1"}, "keepalive": {"25"}, "mtu": {"1420"}}
		for i := 0; i < len(kv); i += 2 {
			v.Set(kv[i], kv[i+1])
		}
		return v
	}
	if w := post("/m/default/nodes/pad", spoke("ip_family", "dual", "mesh_ip6", "fd10:77::2:1")); w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "Saved") {
		t.Fatalf("pad to dual = %d\n%s", w.Code, w.Body)
	}
	if n := byName("pad"); n.MeshIP != "10.77.2.1" || n.MeshIP6 != "fd10:77::2:1" {
		t.Fatalf("pad after dual %+v", n)
	}
	if w := post("/m/default/nodes/pad", spoke("ip_family", "dual", "mesh_ip6", "fd10:77::2:7")); w.Code != http.StatusOK ||
		!strings.Contains(w.Body.String(), "pad moves from fd10:77::2:1 to fd10:77::2:7") {
		t.Fatalf("pad's IPv6 moved = %d\n%s", w.Code, w.Body)
	}
	// Going IPv4 only drops the IPv6 fields the form still carries.
	if w := post("/m/default/nodes/pad", spoke("ip_family", "ipv4", "mesh_ip6", "fd10:77::2:7", "containers6", "on")); w.Code != http.StatusOK {
		t.Fatalf("pad to ipv4 = %d\n%s", w.Code, w.Body)
	}
	if n := byName("pad"); n.MeshIP6 != "" || n.Family != proto.FamilyIPv4 {
		t.Fatalf("pad after ipv4 %+v", n)
	}
	server := url.Values{"ipv6_form": {"1"}, "ip_family": {"dual"}, "endpoint": {testfix.VPS1.Endpoint}, "endpoint6": {"[2001:db8::10]:51820"},
		"listen_port": {"51820"}, "mtu": {"1420"}}
	if w := post("/m/default/nodes/vps-1", server); w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `<th>Endpoint (IPv6)</th><td><span class="copy">[2001:db8::10]:51820</span></td>`) {
		t.Fatalf("vps-1's IPv6 endpoint = %d\n%s", w.Code, w.Body)
	}
	server.Set("endpoint6", "203.0.113.10:51820")
	if w := post("/m/default/nodes/vps-1", server); w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), "[IPv6]:port") {
		t.Fatalf("an IPv4 endpoint6 = %d\n%s", w.Code, w.Body)
	}

	if body := r.do(http.MethodGet, "/m/default/dns", cookie, nil).Body.String(); !strings.Contains(body, `name="ip6"`) || !strings.Contains(body, "10.77.0.1, fd10:77::1") {
		t.Fatalf("the DNS page with IPv6:\n%s", body)
	}
	if w := post("/m/default/dns", url.Values{"name": {"printer6"}, "ip6": {"fd10:77::1:200"}}); w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "<td>fd10:77::1:200</td>") {
		t.Fatalf("an IPv6 record = %d\n%s", w.Code, w.Body)
	}
	settings := url.Values{"default_mtu": {"1420"}, "upstream_dns": {"2606:4700:4700::1111, 9.9.9.9"}}
	if w := post("/m/default/settings", settings); w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "Settings saved") {
		t.Fatalf("an IPv6 upstream = %d\n%s", w.Code, w.Body)
	}
	if w := post("/m/default/settings/ipv6", url.Values{"ipv6_prefix": {"off"}}); w.Code != http.StatusConflict || !strings.Contains(w.Body.String(), "printer6") {
		// The IPv6 record would point outside the mesh.
		t.Fatalf("off with an IPv6 record = %d\n%s", w.Code, w.Body)
	}
	if w := post("/m/default/dns/printer6/remove", url.Values{}); w.Code != http.StatusOK {
		t.Fatalf("remove printer6 = %d", w.Code)
	}
	if w := post("/m/default/settings/ipv6", url.Values{"ipv6_prefix": {"off"}}); w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "IPv6 given up") ||
		!strings.Contains(w.Body.String(), "The mesh runs IPv4 only") {
		t.Fatalf("off = %d\n%s", w.Code, w.Body)
	}
}

// asShown is the node page's edit form as a browser would send it untouched:
// every value it shows, each with its hidden was_ copy.
func (r *rig) asShown(cookie, name string) url.Values {
	r.t.Helper()
	body := r.do(http.MethodGet, "/m/default/nodes/"+name, cookie, nil).Body.String()
	form := url.Values{}
	for _, m := range regexp.MustCompile(` name="was_([a-z0-9_]+)" value="([^"]*)"`).FindAllStringSubmatch(body, -1) {
		v := html.UnescapeString(m[2])
		form.Set("was_"+m[1], v)
		// An unticked box is not sent.
		if v != "" || (m[1] != "can_exit" && m[1] != "containers" && m[1] != "containers6") {
			form.Set(m[1], v)
		}
	}
	if len(form) == 0 {
		r.t.Fatalf("%s's page carries no shown values:\n%s", name, body)
	}
	return form
}

// A save writes only what the operator changed from what the page showed
// (amendment A68): what someone else did meanwhile stays, and changing the
// same field too is refused with its current value.
func TestAStaleEditKeepsOthersChanges(t *testing.T) {
	for name, c := range map[string]struct {
		elsewhere func(*store.Node) // done after the page was opened
		change    map[string]string // what the operator then changes
		code      int
		says      string
		mtu       int
		meshIP    string
		exit      bool
	}{
		"an ordinary save": {change: map[string]string{"mtu": "1380", "mesh_ip": "10.77.2.9", "exit": ""},
			code: http.StatusOK, says: "Saved", mtu: 1380, meshIP: "10.77.2.9"},
		"the exit turned off meanwhile": {elsewhere: func(n *store.Node) { n.ExitVia = 0 }, change: map[string]string{"mtu": "1380"},
			code: http.StatusOK, says: "Saved", mtu: 1380, meshIP: "10.77.2.1"},
		"the mesh IP moved meanwhile": {elsewhere: func(n *store.Node) { n.MeshIP = "10.77.2.7" }, change: map[string]string{"mtu": "1380"},
			code: http.StatusOK, says: "Saved", mtu: 1380, meshIP: "10.77.2.7", exit: true},
		"both moved the mesh IP": {elsewhere: func(n *store.Node) { n.MeshIP = "10.77.2.7" },
			change: map[string]string{"mtu": "1380", "mesh_ip": "10.77.2.9"},
			code:   http.StatusConflict, says: "Mesh IP is now 10.77.2.7", mtu: 1420, meshIP: "10.77.2.7", exit: true},
		"both changed the exit": {elsewhere: func(n *store.Node) { n.ExitVia = 0 }, change: map[string]string{"exit": "vps-1"},
			code: http.StatusConflict, says: "Internet exit is now off", mtu: 1420, meshIP: "10.77.2.1"},
		"both made the same change": {elsewhere: func(n *store.Node) { n.MTU = 1380 }, change: map[string]string{"mtu": "1380"},
			code: http.StatusOK, says: "Saved", mtu: 1380, meshIP: "10.77.2.1", exit: true},
		"a shown value with a control character": {change: map[string]string{"was_mtu": "1420\n", "mtu": "1380"},
			code: http.StatusBadRequest, says: "control characters", mtu: 1420, meshIP: "10.77.2.1", exit: true},
	} {
		t.Run(name, func(t *testing.T) {
			r := newRig(t)
			r.seedServers()
			cookie, csrf := r.signIn()
			post := func(path string, form url.Values) *httptest.ResponseRecorder {
				t.Helper()
				form.Set("csrf", csrf)
				return r.do(http.MethodPost, path, cookie, form)
			}
			exit := r.asShown(cookie, "vps-2")
			exit.Set("can_exit", "on")
			if w := post("/m/default/nodes/vps-2", exit); w.Code != http.StatusOK {
				t.Fatalf("make vps-2 an exit = %d\n%s", w.Code, w.Body)
			}
			if w := post("/m/default/nodes", url.Values{"name": {"laptop"}, "role": {"spoke"}}); w.Code != http.StatusOK {
				t.Fatalf("add spoke = %d\n%s", w.Code, w.Body)
			}
			through := r.asShown(cookie, "laptop")
			through.Set("exit", "vps-2")
			if w := post("/m/default/nodes/laptop", through); w.Code != http.StatusOK || r.nodes()[2].ExitVia == 0 {
				t.Fatalf("exit through vps-2 = %d\n%s", w.Code, w.Body)
			}

			form := r.asShown(cookie, "laptop")
			if c.elsewhere != nil {
				if err := r.st.MeshTx(context.Background(), store.FirstMesh, func(tx *store.MeshTx) error {
					n, err := tx.NodeByName("laptop")
					if err != nil {
						return err
					}
					c.elsewhere(&n)
					return tx.UpdateNode(n)
				}); err != nil {
					t.Fatal(err)
				}
			}
			audited := func() int {
				t.Helper()
				var log []store.AuditEntry
				if err := r.st.MeshTx(context.Background(), store.FirstMesh, func(tx *store.MeshTx) error {
					var err error
					log, err = tx.AuditLog(100, 0)
					return err
				}); err != nil {
					t.Fatal(err)
				}
				return len(log)
			}
			before := audited()
			for k, v := range c.change {
				form.Set(k, v)
			}
			w := post("/m/default/nodes/laptop", form)
			if w.Code != c.code || !strings.Contains(w.Body.String(), c.says) {
				t.Fatalf("save = %d, want %d saying %q\n%s", w.Code, c.code, c.says, w.Body)
			}
			n := r.nodes()[2]
			if n.MTU != c.mtu || n.MeshIP != c.meshIP || (n.ExitVia != 0) != c.exit {
				t.Errorf("after the save: MTU %d, mesh IP %s, exit %d; want %d, %s, an exit %v", n.MTU, n.MeshIP, n.ExitVia, c.mtu, c.meshIP, c.exit)
			}
			if c.code != http.StatusOK && audited() != before {
				t.Error("a refused save was audited: the node was set")
			}
		})
	}
}

// What the form sends and leaves out, field by field.
func TestChangedFields(t *testing.T) {
	spoke := api.NodeInfo{Name: "nas", Role: "spoke", MeshIP: "10.77.1.1", MeshIP6: "fd10:77::1:1", MTU: 1420, ContainerSubnet6: "fd10:77::8100:0/112",
		Groups: []string{"lab", "office"}}
	for name, c := range map[string]struct {
		form  url.Values
		want  map[string]string
		stale []string
	}{
		"fields not sent are left alone, but for the unticked box": {form: url.Values{"mtu": {"1420"}},
			want: map[string]string{"containers6": ""}},
		"groups written another way": {form: url.Values{"mtu": {"1420"}, "containers6": {"on"}, "groups": {"lab office"}},
			want: map[string]string{}},
		"going IPv4 only": {form: url.Values{"mtu": {"1420"}, "ip_family": {"ipv4"}, "mesh_ip6": {"fd10:77::1:9"}, "containers6": {"on"}},
			want: map[string]string{"ip_family": "ipv4", "containers6": ""}},
		"a box someone else unticked, left as shown": {form: url.Values{"mtu": {"1420"}, "containers6": {"on"}, "containers": {"on"}, "was_containers": {"on"}},
			want: map[string]string{}},
		"groups both changed apart": {form: url.Values{"mtu": {"1420"}, "containers6": {"on"}, "groups": {""}, "was_groups": {"lab"}},
			want: map[string]string{}, stale: []string{"Groups is now lab, office"}},
	} {
		edits, stale, err := changedFields(c.form, editFields(spoke, true))
		if err != nil || !maps.Equal(edits, c.want) || !slices.Equal(stale, c.stale) {
			t.Errorf("%s: edits %v, stale %q, err %v; want %v, %q", name, edits, stale, err, c.want, c.stale)
		}
	}

	// The page of an IPv4-only hub hides its IPv6 endpoint, so the browser
	// sends the was_ copy alone: the endpoint stays, also when it changed
	// meanwhile. The save that makes the hub IPv4 only takes it away.
	hub := api.NodeInfo{Name: "vps-1", Role: "hub", Family: "ipv4", ListenPort: 51820, MTU: 1420, Endpoint6: "[2001:db8::10]:51820"}
	form := url.Values{"ip_family": {"ipv4"}, "was_ip_family": {"ipv4"}, "endpoint": {""}, "was_endpoint6": {"[2001:db8::9]:51820"},
		"listen_port": {"51820"}, "mtu": {"1380"}, "was_mtu": {"1420"}}
	edits, stale, err := changedFields(form, editFields(hub, true))
	if err != nil || !maps.Equal(edits, map[string]string{"mtu": "1380"}) || len(stale) != 0 {
		t.Errorf("a hidden endpoint: edits %v, stale %q, err %v; want the MTU alone", edits, stale, err)
	}
	hub.Family = "dual"
	form.Set("was_ip_family", "dual")
	form.Set("was_endpoint6", hub.Endpoint6)
	edits, stale, err = changedFields(form, editFields(hub, true))
	if err != nil || !maps.Equal(edits, map[string]string{"ip_family": "ipv4", "endpoint6": "", "mtu": "1380"}) || len(stale) != 0 {
		t.Errorf("a hub made IPv4 only: edits %v, stale %q, err %v; want its family, IPv6 endpoint and MTU", edits, stale, err)
	}

	// A node in every group a mesh can have still saves.
	groups := make([]string, store.MaxSegGroups)
	for i := range groups {
		groups[i] = strings.Repeat("g", 29) + strconv.Itoa(100+i)
	}
	spoke.Groups = groups
	all := strings.Join(groups, ", ")
	form = url.Values{"mtu": {"1420"}, "containers6": {"on"}, "groups": {all}, "was_groups": {all}}
	if edits, stale, err := changedFields(form, editFields(spoke, true)); err != nil || len(edits)+len(stale) != 0 {
		t.Errorf("a node in %d groups left as shown: edits %v, stale %q, err %v", len(groups), edits, stale, err)
	}
}

// Every field of a node's edit form has its was_ copy, whatever the node's
// role and mode: a field without one is a field editFields does not know, so
// a change of it would never be saved.
func TestEditFormCopiesEveryField(t *testing.T) {
	pages, err := newRenderer()
	if err != nil {
		t.Fatal(err)
	}
	reForm := regexp.MustCompile(`(?s)<form method="post" action="[^"]*/nodes/n" class="grid">.*?</form>`)
	reName := regexp.MustCompile(` name="([^"]+)"`)
	for _, n := range []api.NodeInfo{
		{Name: "n", Role: "hub", Mode: proto.ModeHost},
		{Name: "n", Role: "hub", Mode: proto.ModeContainer},
		{Name: "n", Role: "spoke", Mode: proto.ModeHost},
		{Name: "n", Role: "spoke", Mode: proto.ModeContainer},
		{Name: "n", Role: "phone", Mode: proto.ModeHost},
	} {
		for _, ipv6 := range []bool{false, true} {
			body, err := pages.render("node", page{CSRF: "c", Data: nodeData{Node: n, IPv6: ipv6, IsServer: n.Role == "hub",
				IsSpoke: n.Role == "spoke", IsPhone: n.Role == "phone", InContainer: n.Mode == proto.ModeContainer}})
			if err != nil {
				t.Fatal(err)
			}
			var fields, copies []string
			for _, m := range reName.FindAllStringSubmatch(reForm.FindString(string(body)), -1) {
				if was, ok := strings.CutPrefix(m[1], "was_"); ok {
					copies = append(copies, was)
				} else if m[1] != "csrf" && m[1] != "ipv6_form" {
					fields = append(fields, m[1])
				}
			}
			slices.Sort(fields)
			slices.Sort(copies)
			if len(fields) == 0 || !slices.Equal(fields, copies) {
				t.Errorf("a %s in %s mode, IPv6 %v: the form has %q, its was_ copies %q", n.Role, n.Mode, ipv6, fields, copies)
			}
		}
	}
}

// A spoke's edit form sets its hub, exit and keepalive; its page offers the
// servers as hubs and the can_exit ones as exits. Refused edits change nothing.
func TestEditSpoke(t *testing.T) {
	r := newRig(t)
	r.seedServers()
	cookie, csrf := r.signIn()
	post := func(path string, form url.Values) *httptest.ResponseRecorder {
		t.Helper()
		form.Set("csrf", csrf)
		return r.do(http.MethodPost, path, cookie, form)
	}
	if w := r.do(http.MethodGet, "/m/default/nodes/vps-1", cookie, nil); w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "listen_port") {
		t.Fatalf("an enrolled server's page shows its computed config: %d\n%s", w.Code, w.Body)
	}
	if w := post("/m/default/nodes/vps-2", url.Values{"endpoint": {testfix.VPS2.Endpoint}, "listen_port": {"51820"}, "mtu": {"1420"}, "can_exit": {"on"}}); w.Code != http.StatusOK {
		t.Fatalf("make vps-2 an exit = %d\n%s", w.Code, w.Body)
	}
	if w := post("/m/default/nodes", url.Values{"name": {"laptop"}, "role": {"spoke"}}); w.Code != http.StatusOK {
		t.Fatalf("add spoke = %d\n%s", w.Code, w.Body)
	}
	body := r.do(http.MethodGet, "/m/default/nodes/laptop", cookie, nil).Body.String()
	if !strings.Contains(body, `<option value="vps-1"`) || strings.Count(body, `<option value="vps-2"`) != 2 {
		t.Fatalf("the spoke page must offer both servers as hubs and vps-2 as an exit:\n%s", body)
	}
	if w := post("/m/default/nodes/laptop", url.Values{"hub": {"vps-1"}, "exit": {"vps-2"}, "keepalive": {"15"}, "mtu": {"1380"}}); w.Code != http.StatusOK ||
		!strings.Contains(w.Body.String(), "Saved") {
		t.Fatalf("edit spoke = %d\n%s", w.Code, w.Body)
	}
	byName := map[string]store.Node{}
	for _, n := range r.nodes() {
		byName[n.Name] = n
	}
	l := byName["laptop"]
	if l.PrimaryHubID != byName["vps-1"].ID || l.ExitVia != byName["vps-2"].ID || l.Keepalive != 15 || l.MTU != 1380 {
		t.Fatalf("after edit %+v", l)
	}
	for name, c := range map[string]struct {
		form url.Values
		want int
	}{
		"keepalive not a number": {url.Values{"keepalive": {"often"}, "mtu": {"1380"}}, http.StatusBadRequest},
		"keepalive too long":     {url.Values{"keepalive": {"9999"}, "mtu": {"1380"}}, http.StatusBadRequest},
		"hub not a node":         {url.Values{"hub": {"ghost"}, "keepalive": {"15"}, "mtu": {"1380"}}, http.StatusNotFound},
	} {
		if w := post("/m/default/nodes/laptop", c.form); w.Code != c.want || !strings.Contains(w.Body.String(), "<h1>laptop</h1>") {
			t.Errorf("%s = %d, want %d on the node page\n%s", name, w.Code, c.want, w.Body)
		}
	}
	if n := r.nodes(); len(n) != 3 || n[2].Keepalive != 15 || n[2].PrimaryHubID != byName["vps-1"].ID {
		t.Fatalf("a refused edit changed the spoke: %+v", n)
	}
	// An empty keepalive follows the mesh's again (amendment A59).
	if w := post("/m/default/nodes/laptop", url.Values{"hub": {"vps-1"}, "keepalive": {" "}, "mtu": {"1380"}}); w.Code != http.StatusOK {
		t.Fatalf("a keepalive left empty = %d\n%s", w.Code, w.Body)
	}
	if n := r.nodes(); n[2].OwnKeepalive || n[2].Keepalive != proto.DefaultKeepalive {
		t.Fatalf("a spoke following the mesh's keepalive: %+v", n[2])
	}
	// A new mesh IP from the form (amendment A41), and what it does not reach.
	if w := post("/m/default/nodes/laptop", url.Values{"mesh_ip": {"10.77.2.9"}, "hub": {"vps-1"}, "keepalive": {"15"}, "mtu": {"1380"}}); w.Code != http.StatusOK ||
		!strings.Contains(w.Body.String(), "laptop moves from 10.77.2.1 to 10.77.2.9") || !strings.Contains(w.Body.String(), `name="mesh_ip" value="10.77.2.9"`) {
		t.Fatalf("a new mesh IP = %d\n%s", w.Code, w.Body)
	}
	if w := post("/m/default/nodes/laptop", url.Values{"mesh_ip": {"10.77.0.1"}, "hub": {"vps-1"}, "keepalive": {"15"}, "mtu": {"1380"}}); w.Code != http.StatusBadRequest ||
		!strings.Contains(w.Body.String(), "already assigned") {
		t.Fatalf("a taken mesh IP = %d\n%s", w.Code, w.Body)
	}
	if w := post("/m/default/nodes/laptop/disable", url.Values{}); w.Code != http.StatusOK {
		t.Fatalf("disable = %d", w.Code)
	}
	if w := post("/m/default/nodes/laptop/token", url.Values{}); w.Code != http.StatusConflict || !strings.Contains(w.Body.String(), "enable it first") {
		t.Fatalf("a token for a disabled node = %d\n%s", w.Code, w.Body)
	}
	if w := post("/m/default/nodes/ghost/disable", url.Values{}); w.Code != http.StatusNotFound {
		t.Fatalf("disabling an unknown node = %d", w.Code)
	}
}

// A failing store gives a page that names no detail; the cause goes to the log.
func TestStoreFailuresAreLoggedNotShown(t *testing.T) {
	r := newRig(t)
	r.seedServers()
	cookie, csrf := r.signIn()
	r.broken.Store(true)
	for _, c := range []struct{ method, path string }{
		{http.MethodGet, "/"}, {http.MethodGet, "/m/default/fragments/nodes"}, {http.MethodGet, "/m/default/nodes"}, {http.MethodGet, "/m/default/nodes/vps-1"},
		{http.MethodGet, "/m/default/nodes/vps-1/remove"}, {http.MethodGet, "/m/default/versions"}, {http.MethodGet, "/m/default/versions/1"},
		{http.MethodGet, "/m/default/audit"}, {http.MethodGet, "/m/default/settings"}, {http.MethodGet, "/m/default/export"},
		{http.MethodPost, "/m/default/nodes/vps-1"}, {http.MethodPost, "/m/default/nodes/vps-1/remove"}, {http.MethodPost, "/m/default/versions/1/rollback"},
		{http.MethodGet, "/m/default/dns"}, {http.MethodGet, "/m/default/firewall"}, {http.MethodPost, "/m/default/dns/files/remove"},
		{http.MethodGet, "/m/default/firewall/zones"}, {http.MethodGet, "/m/default/firewall/objects"}, {http.MethodGet, "/m/default/firewall/reach"},
		{http.MethodPost, "/m/default/firewall/policies/allow-all/remove"}, {http.MethodPost, "/m/default/firewall/zones"},
		{http.MethodPost, "/m/default/nodes/vps-1/phone"}, {http.MethodPost, "/m/default/firewall/timezone"}, {http.MethodGet, "/meshes"},
		{http.MethodGet, "/m/default/settings?lookup=fails"}, {http.MethodGet, "/users"},
	} {
		var form url.Values
		if c.method == http.MethodPost {
			form = url.Values{"csrf": {csrf}}
		}
		// A mesh page's lookup of its mesh goes through, so the failure
		// reaches the page; the last case fails at the lookup itself.
		r.pass.Store(0)
		if strings.HasPrefix(c.path, "/m/") && !strings.HasSuffix(c.path, "?lookup=fails") {
			r.pass.Store(1)
		}
		r.logs.Reset()
		w := r.do(c.method, c.path, cookie, form)
		if w.Code != http.StatusInternalServerError || !strings.Contains(w.Body.String(), "the server log has the details") ||
			strings.Contains(w.Body.String(), "mesh.db") {
			t.Errorf("%s %s = %d\n%s", c.method, c.path, w.Code, w.Body)
		}
		if !strings.Contains(r.logs.String(), "mesh.db") {
			t.Errorf("%s %s: the cause was not logged: %q", c.method, c.path, r.logs.String())
		}
	}
	r.broken.Store(false)
	if len(r.nodes()) != 2 {
		t.Fatal("a failed remove removed a node")
	}
}

// seedServers inserts two enrolled servers and reconciles: version 1.
func (r *rig) seedServers() {
	r.t.Helper()
	err := r.st.MeshTx(context.Background(), store.FirstMesh, func(tx *store.MeshTx) error {
		for _, f := range []testfix.Node{testfix.VPS1, testfix.VPS2} {
			n := store.Node{Name: f.Name, Role: "hub", MeshIP: f.MeshIP, Endpoint: f.Endpoint, ListenPort: 51820,
				MTU: 1420, Enrolled: true, WGPubKey: testfix.WGKey(f.Key), IdentityPubKey: testfix.IdentityKeyB64(f.Key)}
			if err := tx.InsertNode(&n); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		r.t.Fatal(err)
	}
	if _, err := r.rec.Apply(context.Background(), api.Change{Mesh: store.FirstMesh, Actor: "test"}, nil); err != nil {
		r.t.Fatal(err)
	}
}

func TestRollbackThatAddsNodesNeedsConfirmation(t *testing.T) {
	r := newRig(t)
	r.seedServers()
	cookie, csrf := r.signIn()
	if w := r.do(http.MethodPost, "/m/default/nodes/vps-2/remove", cookie, url.Values{"csrf": {csrf}}); w.Code != http.StatusSeeOther {
		t.Fatalf("remove = %d", w.Code)
	}
	w := r.do(http.MethodGet, "/m/default/versions/1", cookie, nil)
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "node vps-2 added") || !strings.Contains(w.Body.String(), `name="confirm"`) {
		t.Fatalf("version page = %d\n%s", w.Code, w.Body)
	}
	if w := r.do(http.MethodPost, "/m/default/versions/1/rollback", cookie, url.Values{"csrf": {csrf}}); w.Code != http.StatusConflict || len(r.nodes()) != 1 {
		t.Fatalf("an unconfirmed rollback = %d, %d nodes", w.Code, len(r.nodes()))
	}
	w = r.do(http.MethodPost, "/m/default/versions/1/rollback", cookie, url.Values{"csrf": {csrf}, "confirm": {"yes"}})
	if w.Code != http.StatusSeeOther || w.Header().Get("Location") != "/m/default/versions/3" || len(r.nodes()) != 2 {
		t.Fatalf("a confirmed rollback = %d %s, %d nodes", w.Code, w.Header().Get("Location"), len(r.nodes()))
	}
	if w := r.do(http.MethodGet, "/m/default/versions", cookie, nil); w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "restores v1") {
		t.Fatalf("versions page = %d\n%s", w.Code, w.Body)
	}
	if w := r.do(http.MethodGet, "/m/default/versions/abc", cookie, nil); w.Code != http.StatusBadRequest {
		t.Fatalf("a bad version number = %d", w.Code)
	}
	if w := r.do(http.MethodGet, "/m/default/versions/99", cookie, nil); w.Code != http.StatusNotFound {
		t.Fatalf("an unknown version = %d", w.Code)
	}
	w = r.do(http.MethodPost, "/m/default/versions/3/rollback", cookie, url.Values{"csrf": {csrf}})
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "already matches") {
		t.Fatalf("a rollback to the current version = %d\n%s", w.Code, w.Body)
	}
}

// A version that only puts a node's containers on the mesh shows that as
// its change, and the version before it offers the rollback that takes them
// off again.
func TestRollbackOfContainersAlone(t *testing.T) {
	r := newRig(t)
	r.seedServers()
	cookie, csrf := r.signIn()
	edit := url.Values{"endpoint": {testfix.VPS2.Endpoint}, "listen_port": {"51820"}, "mtu": {"1420"}, "containers": {"on"}, "csrf": {csrf}}
	if w := r.do(http.MethodPost, "/m/default/nodes/vps-2", cookie, edit); w.Code != http.StatusOK || r.nodes()[1].ContainerSubnet != testfix.ContainerSubnet {
		t.Fatalf("containers on = %d, subnet %q\n%s", w.Code, r.nodes()[1].ContainerSubnet, w.Body)
	}
	body := r.do(http.MethodGet, "/m/default/versions/2", cookie, nil).Body.String()
	if !strings.Contains(body, "<li>vps-2: container_subnet (none) -&gt; "+testfix.ContainerSubnet+"</li>") || strings.Contains(body, "No changes.") ||
		!strings.Contains(body, "The mesh matches this version now.") {
		t.Fatalf("the version that put the containers on the mesh:\n%s", body)
	}
	body = r.do(http.MethodGet, "/m/default/versions/1", cookie, nil).Body.String()
	if !strings.Contains(body, "<li>vps-2: container_subnet "+testfix.ContainerSubnet+" -&gt; (none)</li>") ||
		!strings.Contains(body, "Roll back to v1</button>") || strings.Contains(body, "The mesh matches this version now.") {
		t.Fatalf("the version before it offers no rollback:\n%s", body)
	}
	w := r.do(http.MethodPost, "/m/default/versions/1/rollback", cookie, url.Values{"csrf": {csrf}})
	if w.Code != http.StatusSeeOther || w.Header().Get("Location") != "/m/default/versions/3" || r.nodes()[1].ContainerSubnet != "" {
		t.Fatalf("the rollback = %d %s, subnet %q", w.Code, w.Header().Get("Location"), r.nodes()[1].ContainerSubnet)
	}
}

func TestSettings(t *testing.T) {
	r := newRig(t)
	cookie, csrf := r.signIn()
	form := func(kv ...string) url.Values {
		v := url.Values{"csrf": {csrf}, "default_mtu": {"1420"}, "upstream_dns": {"1.1.1.1, 9.9.9.9"}}
		for i := 0; i < len(kv); i += 2 {
			v.Set(kv[i], kv[i+1])
		}
		return v
	}
	for name, f := range map[string]url.Values{
		"mtu out of range":  form("default_mtu", "100"),
		"upstream hostname": form("upstream_dns", "dns.example"),
		"hub not a server":  form("default_hub", "ghost"),
		"cidr with host":    form("mesh_cidr", "10.88.0.1/16"),
		"cidr too large":    form("mesh_cidr", "10.0.0.0/8"),
		"no upstream":       form("upstream_dns", " , "),
		"zone":              form("dns_zone", "office.local"),
		"extra domain":      form("dns_extra_domains", "lan, 10.in-addr.arpa"),
		"server's domain":   form("dns_extra_domains", "example.com"),
		"keepalive text":    form("keepalive", "often"),
		"keepalive 0":       form("keepalive", "0"),
		"udp retry text":    form("udp_retry", "soon"),
		"udp retry 1441":    form("udp_retry", "1441"),
	} {
		if w := r.do(http.MethodPost, "/m/default/settings", cookie, f); w.Code != http.StatusBadRequest {
			t.Errorf("%s = %d\n%s", name, w.Code, w.Body)
		}
	}
	// The CIDR may change while the mesh is empty.
	for _, cidr := range []string{"10.88.0.0/16", "10.77.0.0/16"} {
		if w := r.do(http.MethodPost, "/m/default/settings", cookie, form("mesh_cidr", cidr, "default_mtu", "1400")); w.Code != http.StatusOK {
			t.Fatalf("save %s = %d\n%s", cidr, w.Code, w.Body)
		}
	}
	r.seedServers()
	w := r.do(http.MethodGet, "/m/default/settings", cookie, nil)
	if !strings.Contains(w.Body.String(), `value="10.77.0.0/16" readonly`) || !strings.Contains(w.Body.String(), `value="1400"`) {
		t.Fatalf("settings page after save:\n%s", w.Body)
	}
	if w := r.do(http.MethodPost, "/m/default/settings", cookie, form("mesh_cidr", "10.99.0.0/16")); w.Code != http.StatusBadRequest {
		t.Fatalf("changing the CIDR of a populated mesh = %d", w.Code)
	}
	if w := r.do(http.MethodPost, "/m/default/settings", cookie, form("default_hub", "vps-2")); w.Code != http.StatusOK {
		t.Fatalf("default hub = %d", w.Code)
	}
	if w := r.do(http.MethodPost, "/m/default/settings", cookie, form("keepalive", "30")); w.Code != http.StatusOK ||
		!strings.Contains(w.Body.String(), `name="keepalive" value="30"`) {
		t.Fatalf("keepalive = %d\n%s", w.Code, w.Body)
	}
	if !strings.Contains(r.do(http.MethodGet, "/m/default/settings", cookie, nil).Body.String(), `name="udp_retry" value="30"`) {
		t.Fatal("the settings page does not show the default UDP retry")
	}
	if w := r.do(http.MethodPost, "/m/default/settings", cookie, form("udp_retry", "0")); w.Code != http.StatusOK ||
		!strings.Contains(w.Body.String(), `name="udp_retry" value="0"`) {
		t.Fatalf("udp retry = %d\n%s", w.Code, w.Body)
	}
	// The zone renames every node's name; the DNS page shows the new one.
	if !strings.Contains(r.do(http.MethodGet, "/m/default/settings", cookie, nil).Body.String(), `name="dns_zone" value="mesh"`) {
		t.Fatal("the settings page does not show the default zone")
	}
	if w := r.do(http.MethodPost, "/m/default/settings", cookie, form("dns_zone", "home.arpa")); w.Code != http.StatusOK {
		t.Fatalf("dns zone = %d\n%s", w.Code, w.Body)
	}
	if body := r.do(http.MethodGet, "/m/default/dns", cookie, nil).Body.String(); !strings.Contains(body, "vps-1.home.arpa") {
		t.Fatalf("the DNS page after the zone change:\n%s", body)
	}
	// Extra domains (amendment A39): saved sorted, shown on both pages; one
	// around the zone is the plan's to refuse; an empty field clears them,
	// and a form without the field keeps them.
	if w := r.do(http.MethodPost, "/m/default/settings", cookie, form("dns_extra_domains", "home.arpa.lab, Example.Lan")); w.Code != http.StatusOK ||
		!strings.Contains(w.Body.String(), `value="example.lan, home.arpa.lab"`) {
		t.Fatalf("extra domains = %d\n%s", w.Code, w.Body)
	}
	if body := r.do(http.MethodGet, "/m/default/dns", cookie, nil).Body.String(); !strings.Contains(body, "<code>example.lan</code>, <code>home.arpa.lab</code>") {
		t.Fatalf("the DNS page lacks the extra domains:\n%s", body)
	}
	if w := r.do(http.MethodPost, "/m/default/settings", cookie, form("dns_extra_domains", "arpa.home")); w.Code != http.StatusOK {
		t.Fatalf("another set of domains = %d\n%s", w.Code, w.Body)
	}
	if w := r.do(http.MethodPost, "/m/default/settings", cookie, form("dns_zone", "home.arpa", "dns_extra_domains", "lab.home.arpa")); w.Code != http.StatusConflict {
		t.Fatalf("a domain inside the zone = %d\n%s", w.Code, w.Body)
	}
	if w := r.do(http.MethodPost, "/m/default/settings", cookie, form()); w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `value="arpa.home"`) {
		t.Fatalf("a form without the field = %d\n%s", w.Code, w.Body)
	}
	if w := r.do(http.MethodPost, "/m/default/settings", cookie, form("dns_extra_domains", "")); w.Code != http.StatusOK ||
		!strings.Contains(w.Body.String(), `name="dns_extra_domains" value=""`) {
		t.Fatalf("clearing them = %d\n%s", w.Code, w.Body)
	}
}

func TestUsersAndAccount(t *testing.T) {
	r := newRig(t)
	cookie, csrf := r.signIn()
	post := func(path string, form url.Values) *httptest.ResponseRecorder {
		form.Set("csrf", csrf)
		return r.do(http.MethodPost, path, cookie, form)
	}
	if w := post("/users", url.Values{"username": {"ops"}, "password": {"another horse battery"}, "password2": {"another horse batterz"}}); w.Code != http.StatusBadRequest {
		t.Fatalf("mismatched passwords = %d", w.Code)
	}
	if w := post("/users", url.Values{"username": {"ops"}, "password": {"another horse battery"}, "password2": {"another horse battery"}}); w.Code != http.StatusOK ||
		!strings.Contains(w.Body.String(), "Added ops") {
		t.Fatalf("add user = %d", w.Code)
	}
	if w := post("/users", url.Values{"username": {"ops"}, "password": {"another horse battery"}, "password2": {"another horse battery"}}); w.Code != http.StatusConflict {
		t.Fatalf("duplicate user = %d", w.Code)
	}
	if w := post("/users/admin/disable", url.Values{}); w.Code != http.StatusBadRequest {
		t.Fatalf("disabling yourself = %d", w.Code)
	}
	for _, step := range []string{"disable", "enable", "reset-totp"} {
		if w := post("/users/ops/"+step, url.Values{}); w.Code != http.StatusOK {
			t.Fatalf("%s ops = %d", step, w.Code)
		}
	}
	if w := post("/users/ghost/reset-totp", url.Values{}); w.Code != http.StatusNotFound {
		t.Fatalf("an unknown user = %d", w.Code)
	}
	if w := post("/account/password", url.Values{"current": {"wrong horse battery"}, "new": {"a new horse battery"}, "new2": {"a new horse battery"}}); w.Code != http.StatusBadRequest {
		t.Fatalf("wrong current password = %d", w.Code)
	}
	if w := post("/account/password", url.Values{"current": {password}, "new": {"a new horse battery"}, "new2": {"a new horse batterz"}}); w.Code != http.StatusBadRequest ||
		!strings.Contains(w.Body.String(), "differ") {
		t.Fatalf("mismatched new passwords = %d", w.Code)
	}
	if w := post("/account/password", url.Values{"current": {password}, "new": {"a new horse battery"}, "new2": {"a new horse battery"}}); w.Code != http.StatusSeeOther {
		t.Fatalf("change password = %d\n%s", w.Code, w.Body)
	}
	if w := r.do(http.MethodGet, "/m/default/", cookie, nil); w.Code != http.StatusSeeOther {
		t.Fatal("a password change must end the session")
	}
}

func TestDashboardFragmentAndExport(t *testing.T) {
	r := newRig(t)
	r.seedServers()
	cookie, _ := r.signIn()
	w := r.do(http.MethodGet, "/m/default/fragments/nodes", cookie, nil)
	body := w.Body.String()
	if w.Code != http.StatusOK || !strings.HasPrefix(body, "\n<div id=\"nodes\" hx-get=\"/m/default/fragments/nodes\"") || strings.Contains(body, "<html") {
		t.Fatalf("fragment = %d\n%s", w.Code, body)
	}
	if !strings.Contains(body, "no heartbeat yet") {
		t.Fatalf("the dashboard must show nodes without a heartbeat in red:\n%s", body)
	}
	w = r.do(http.MethodGet, "/m/default/export", cookie, nil)
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "name: vps-1") ||
		w.Header().Get("Content-Disposition") != `attachment; filename="default-2026-10-12.yaml"` {
		t.Fatalf("export = %d %v", w.Code, w.Header())
	}
}

func TestEnrolmentQRCodeIsAPNG(t *testing.T) {
	r := newRig(t)
	w := r.do(http.MethodPost, "/login", "", url.Values{"username": {"admin"}, "password": {password}})
	cookie := cookieOf(t, w)
	w = r.do(http.MethodGet, "/login/enroll.png", cookie, nil)
	if w.Code != http.StatusOK || w.Header().Get("Content-Type") != "image/png" {
		t.Fatalf("QR = %d %v", w.Code, w.Header())
	}
	if _, err := png.Decode(w.Body); err != nil {
		t.Fatalf("not a PNG: %v", err)
	}
}

// A wrong enrolment code shows the same secret again, so the app already set
// up keeps working.
func TestWrongEnrolmentCodeKeepsTheSecret(t *testing.T) {
	r := newRig(t)
	cookie := cookieOf(t, r.do(http.MethodPost, "/login", "", url.Values{"username": {"admin"}, "password": {password}}))
	key, err := r.svc.BeginEnrollment(context.Background(), cookie)
	if err != nil {
		t.Fatal(err)
	}
	s, _ := r.svc.Current(context.Background(), cookie)
	w := r.do(http.MethodPost, "/login/enroll", cookie, url.Values{"csrf": {s.CSRF}, "code": {"000000"}})
	if w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), group(key.Secret(), 4)) {
		t.Fatalf("a wrong enrolment code = %d\n%s", w.Code, w.Body)
	}
	if w := r.do(http.MethodGet, "/m/default/", cookie, nil); w.Code != http.StatusSeeOther {
		t.Fatalf("a failed enrolment reached the dashboard: %d", w.Code)
	}
}

func TestHTMXIsPinned(t *testing.T) {
	b, err := fs.ReadFile(staticFS, "static/htmx.min.js")
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(b)
	if got := hex.EncodeToString(sum[:]); got != HTMXSHA256 {
		t.Fatalf("static/htmx.min.js has sha256 %s, want %s; vendor a new release deliberately and update HTMXSHA256", got, HTMXSHA256)
	}
	r := newRig(t)
	if w := r.do(http.MethodGet, "/static/htmx.min.js", "", nil); w.Code != http.StatusOK || !bytes.Equal(w.Body.Bytes(), b) {
		t.Fatalf("GET /static/htmx.min.js = %d", w.Code)
	}
	for _, p := range []string{"/static/", "/static/ui.go", "/static/../ui.go"} {
		if w := r.do(http.MethodGet, p, "", nil); w.Code == http.StatusOK {
			t.Errorf("%s was served", p)
		}
	}
}

// Both web UIs show the same icon: the control plane's static/favicon.svg is
// the local UI's file byte for byte, served as SVG, plain ASCII, with no
// script and no link of its own.
func TestFavicon(t *testing.T) {
	b, err := fs.ReadFile(staticFS, "static/favicon.svg")
	if err != nil {
		t.Fatal(err)
	}
	local, err := os.ReadFile(filepath.Join("..", "..", "agent", "localui", "static", "favicon.svg"))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(b, local) {
		t.Error("internal/agent/localui/static/favicon.svg differs from this one; copy it over")
	}
	for i, c := range b {
		if c > 0x7e || (c < 0x20 && c != '\n' && c != '\r') {
			t.Fatalf("favicon.svg byte %d is %#x, not plain ASCII", i, c)
		}
	}
	if bytes.Contains(bytes.ToLower(b), []byte("<script")) || bytes.Contains(b, []byte("href")) || regexp.MustCompile(`\son[a-z]+=`).Match(b) {
		t.Error("favicon.svg carries a script, an event handler or a link")
	}
	r := newRig(t)
	w := r.do(http.MethodGet, "/static/favicon.svg", "", nil)
	if w.Code != http.StatusOK || !strings.HasPrefix(w.Header().Get("Content-Type"), "image/svg+xml") || !bytes.Equal(w.Body.Bytes(), b) {
		t.Fatalf("GET /static/favicon.svg = %d %v", w.Code, w.Header())
	}
	if body := r.do(http.MethodGet, "/login", "", nil).Body.String(); !strings.Contains(body, `<link rel="icon" href="/static/favicon.svg" type="image/svg+xml">`) {
		t.Error("the sign-in page does not link the icon")
	}
}

// Copy buttons (static/copy.js) go on every <pre>, a join token and each
// element of class "copy": the authenticator's key and a node's addresses
// and network values.
func TestCopyButtonsHaveTargets(t *testing.T) {
	js, err := fs.ReadFile(staticFS, "static/copy.js")
	if err != nil || !bytes.Contains(js, []byte(`const targets = "pre, code.secret, .copy";`)) {
		t.Fatalf("copy.js picks other elements (%v)", err)
	}
	for f, want := range map[string][]string{
		"enrollment.html": {`<code class="secret">{{.Data.Token}}</code>`, `<pre>{{.Data.Install}}</pre>`, `<pre>{{.Text}}</pre>`},
		"enroll.html":     {`<code class="copy">{{.Data.Secret}}</code>`},
		"phone.html":      {`<pre class="secret" data-download="{{.File}}.conf">{{.Profile}}</pre>`},
		"node.html": {`<span class="copy">{{.Node.MeshIP}}</span>`, `<span class="copy">{{.Node.Endpoint}}</span>`,
			`<span class="copy">{{.Network}}</span>`, `<span class="copy">{{.Gateway}}</span>`},
	} {
		b, err := fs.ReadFile(templateFS, "templates/"+f)
		if err != nil {
			t.Fatal(err)
		}
		for _, w := range want {
			if !bytes.Contains(b, []byte(w)) {
				t.Errorf("%s has no %s", f, w)
			}
		}
	}
}

// Every table fits a phone: one of facts, the reachability matrix, or a
// list with column heads, which static/mobile.js puts beside the cells so
// that app.css can lay its rows out as cards. A row of a list has a cell
// for each head, or one across them all.
func TestTablesFitAPhone(t *testing.T) {
	js, err := fs.ReadFile(staticFS, "static/mobile.js")
	if err != nil || !bytes.Contains(js, []byte(`const lists = "table:not(.facts):not(.matrix):not(.cards)";`)) {
		t.Fatalf("mobile.js picks other tables (%v)", err)
	}
	css, err := fs.ReadFile(staticFS, "static/app.css")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"table.cards td[data-label]::before { content: attr(data-label);", "table.matrix ", "table.facts "} {
		if !bytes.Contains(css, []byte(want)) {
			t.Errorf("app.css has no %q", want)
		}
	}
	files, err := fs.Glob(templateFS, "templates/*.html")
	if err != nil {
		t.Fatal(err)
	}
	table := regexp.MustCompile(`(?s)<table([^>]*)>\n?(.*?)</table>`)
	across := regexp.MustCompile(`<td colspan="(\d+)"`)
	lists := 0
	for _, f := range files {
		b, err := fs.ReadFile(templateFS, f)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range table.FindAllSubmatch(b, -1) {
			attrs, body := string(m[1]), string(m[2])
			if attrs == ` class="facts"` || attrs == ` class="matrix"` {
				continue
			}
			lists++
			if attrs != "" || !strings.HasPrefix(body, "<thead><tr><th>") {
				t.Errorf("%s: a table%s without column heads", f, attrs)
				continue
			}
			heads := strings.Count(body, "<th>")
			cells := strings.Count(body, "<td>") + strings.Count(body, `<td class="actions">`)
			if cells != heads {
				t.Errorf("%s: a table with %d column heads and rows of %d cells", f, heads, cells)
			}
			if c := across.FindStringSubmatch(body); c != nil && c[1] != strconv.Itoa(heads) {
				t.Errorf("%s: a cell across %s of %d columns", f, c[1], heads)
			}
		}
	}
	if lists < 10 {
		t.Errorf("only %d lists found", lists)
	}
}

// The CSP forbids inline script and style, so no template may carry them.
func TestTemplatesHaveNoInlineScriptOrStyle(t *testing.T) {
	files, err := fs.Glob(templateFS, "templates/*.html")
	if err != nil {
		t.Fatal(err)
	}
	script := regexp.MustCompile(`(?i)<script\b[^>]*>(</script>)?`)
	inline := regexp.MustCompile(`(?i)\sstyle=|<style\b|\son[a-z]+=|javascript:`)
	for _, f := range files {
		b, err := fs.ReadFile(templateFS, f)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range script.FindAll(b, -1) {
			if !bytes.Contains(m, []byte(" src=")) || !bytes.HasSuffix(m, []byte("</script>")) {
				t.Errorf("%s has an inline script: %q", f, m)
			}
		}
		if m := inline.Find(b); m != nil {
			t.Errorf("%s contains %q", f, m)
		}
	}
}

func golden(t *testing.T, name string, got []byte) {
	t.Helper()
	path := filepath.Join("testdata", name+".golden.html")
	if *update {
		if err := os.WriteFile(path, got, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read golden: %v (run ./scripts/dev.sh regen to create it, then review it)", err)
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("%s differs from %s; review the change, then ./scripts/dev.sh regen\ngot:\n%s", name, path, got)
	}
}

// TestPageGoldens pins the rendered HTML of the main pages for fixed data.
func TestPageGoldens(t *testing.T) {
	pages, err := newRenderer()
	if err != nil {
		t.Fatal(err)
	}
	base := page{User: "admin", CSRF: "csrf-token", Version: "v1.0.0", Mesh: "default", Base: "/m/default", Meshes: []string{"default", "lab"},
		Admin: true}
	rows := []nodeRow{
		{Name: "vps-1", Role: "hub", MeshIP: "10.77.0.1", Endpoint: "203.0.113.10:51820", Class: "ok", State: "in sync",
			Versions: "v4 / v4", Agent: "v0.9.0", Seen: "alive", Peers: []peerSeen{{Name: "laptop", Seen: "alive", TCP: true}, {Name: "vps-2", Seen: "alive"}, {Name: "vps-3", Seen: "last seen 2m0s ago"}},
			Outdated: true},
		{Name: "nas", Role: "spoke", MeshIP: "10.77.1.1", Class: "off", State: "not joined", Versions: "v0 / v0", Seen: "never"},
	}
	cases := map[string]page{
		"login": {Title: "Sign in", Version: "v1.0.0", Error: "wrong username or password", Data: loginData{Username: "admin"}},
		"dashboard": func() page {
			p := base
			p.Title, p.Nav = "Dashboard", "dashboard"
			p.Data = dashboardData{Base: "/m/default", Rows: rows, Warnings: []string{`warning: node "vps-3": no endpoint`}}
			return p
		}(),
		"node": func() page {
			p := base
			p.Title, p.Nav, p.Flash = "vps-1", "nodes", "Saved; config v5 is on its way to the agents"
			p.Data = nodeData{
				Node:  api.NodeInfo{Name: "vps-1", Role: "hub", MeshIP: "10.77.0.1", Endpoint: "203.0.113.10:51820", ListenPort: 51820, TCPPort: 18443, MTU: 1420, Enrolled: true, AgentVersion: "v0.9.0", WGBackend: "kernel", Hostname: "vps-1.example.com", OS: "linux", Arch: "amd64", AppliedVersion: 4, ConfigVersion: 5, Outdated: true},
				Class: "warn", State: "applying v5", Seen: "alive", Config: "{\n  \"version\": 5\n}",
				Peers: []peerRow{{Name: "laptop", Endpoint: "198.51.100.7:40312", Seen: "alive", Rx: "512 B", Tx: "640 B", TCP: true},
					{Name: "vps-2", Endpoint: "203.0.113.11:51820", Seen: "alive", Rx: "1.0 KiB", Tx: "2.0 KiB"}}, IsServer: true,
				DNS: dnsState(proto.DNSUnavailable), Connection: "UDP; over its TCP fallback: laptop", OverTCP: true,
				Update: "curl -fsSL https://mesh.example.com/update.sh | sudo sh", Image: "ghcr.io/hafio/vpn-mesh-utility:1.0.0",
			}
			return p
		}(),
		"firewall": func() page {
			p := base
			p.Title, p.Nav, p.Flash = "Firewall", "firewall", "Policy smb saved; config v6 is on its way to the agents"
			rules := []proto.PolicyRule{{Name: "system: ping", Services: []proto.Service{{Proto: "icmp"}}, Action: "allow"},
				{Name: "policy: smb", From: []string{"10.77.2.1"}, To: []string{"10.77.1.1"}, Services: []proto.Service{{Proto: "tcp", Ports: []string{"445"}}},
					Action: "allow", Schedule: &proto.Schedule{Days: []string{"mon", "tue", "wed", "thu", "fri"}, Start: "09:00", End: "17:00"}},
				{Name: "policy: allow-all", Action: "allow"}}
			form := newPolicyForm(2)
			form.Zone = "Asia/Singapore"
			p.Data = fwPage{Tab: "policies", Tabs: tabsIn("/m/default"), Warnings: []string{`warning: zone "lab" has no addresses`}, View: policiesView{
				Policies: []policyRow{
					{Pos: 1, Up: 0, Down: 2, Name: "smb", Action: "allow", From: "group:laptops", To: "node:nas", Services: "tcp/445", First: true,
						Schedule: "mon-fri 09:00-17:00", Inactive: true},
					{Pos: 2, Up: 1, Down: 3, Name: "allow-all", Action: "allow", From: "any", To: "any", Services: "any", Description: "Every mesh address", Last: true},
				},
				Rules: ruleRows(rules, []int{1}),
				Form:  form,
				Zone:  "Asia/Singapore",
				Now:   "Mon 2026-10-12 18:00 +08",
			}}
			return p
		}(),
		"version": func() page {
			p := base
			p.Title, p.Nav = "Config v3", "versions"
			p.Data = versionData{
				Version:  versionRow{Number: 3, When: "2026-10-12 08:00:00 UTC", Actor: "user:admin", Summary: "node.rm vps-2"},
				Change:   versions.Diff{RemovedNodes: []string{"vps-2"}},
				Rollback: versions.Diff{AddedNodes: []string{"vps-2"}, Settings: []versions.FieldChange{{Field: "default_mtu", From: "1400", To: "1420"}}},
			}
			return p
		}(),
	}
	for name, p := range cases {
		t.Run(name, func(t *testing.T) {
			got, err := pages.render(name, p)
			if err != nil {
				t.Fatal(err)
			}
			golden(t, name, got)
		})
	}
}

// Fields show and hide by their data-show conditions (static/forms.js):
// every condition names a field of its own form and values that field can
// take, so a typo cannot hide a field for good.
func TestFormsShowWhatApplies(t *testing.T) {
	pages, err := newRenderer()
	if err != nil {
		t.Fatal(err)
	}
	var (
		reForm  = regexp.MustCompile(`(?s)<form .*?</form>`)
		reName  = regexp.MustCompile(` name="([^"]+)"`)
		reValue = regexp.MustCompile(` value="([^"]*)"`)
		reShow  = regexp.MustCompile(` data-show="([^"]+)"`)
	)
	conditions := 0
	for _, c := range []struct {
		page string
		data any
	}{
		{"nodes", nodesData{IPv6: true, Servers: []string{"vps-1"}}},
		{"node", nodeData{IPv6: true, IsServer: true, Node: api.NodeInfo{Name: "vps-1", Role: "hub"}}},
		{"node", nodeData{IPv6: true, IsSpoke: true, Servers: []string{"vps-1"}, Exits: []string{"vps-2"}, Node: api.NodeInfo{Name: "nas", Role: "spoke"}}},
		{"node", nodeData{IPv6: true, IsSpoke: true, InContainer: true, Node: api.NodeInfo{Name: "box", Role: "spoke"}}},
		{"users", usersData{Meshes: []string{"default"}}},
		{"dns", dnsData{View: api.DNSView{IPv6: true, Nodes: []string{"nas"}}}},
	} {
		body, err := pages.render(c.page, page{CSRF: "c", Data: c.data})
		if err != nil {
			t.Fatalf("render %s: %v", c.page, err)
		}
		for _, form := range reForm.FindAllString(string(body), -1) {
			names, values := map[string]bool{}, map[string]bool{"": true, "on": true}
			for _, m := range reName.FindAllStringSubmatch(form, -1) {
				names[m[1]] = true
			}
			for _, m := range reValue.FindAllStringSubmatch(form, -1) {
				values[m[1]] = true
			}
			for _, m := range reShow.FindAllStringSubmatch(form, -1) {
				for _, alt := range strings.Split(m[1], "|") {
					for _, cond := range strings.Split(alt, ";") {
						conditions++
						name, vals, ok := strings.Cut(cond, "!=")
						if !ok {
							name, vals, ok = strings.Cut(cond, "=")
						}
						if !ok || !names[name] {
							t.Errorf("%s: data-show %q names no field of its form", c.page, m[1])
							continue
						}
						for _, v := range strings.Split(vals, ",") {
							if !values[v] {
								t.Errorf("%s: data-show %q wants %s=%q, which no field of its form offers", c.page, m[1], name, v)
							}
						}
					}
				}
			}
		}
	}
	if conditions < 20 {
		t.Fatalf("only %d data-show conditions found; the forms lost theirs", conditions)
	}
}

func TestEveryPageRenders(t *testing.T) {
	pages, err := newRenderer()
	if err != nil {
		t.Fatal(err)
	}
	data := map[string]any{
		"login": loginData{Setup: true}, "setup": setupData{Username: "boss"}, "totp": nil, "enroll": enrollData{Account: "admin", Secret: "ABCD EFGH"}, "dashboard": dashboardData{},
		"nodes": nodesData{}, "enrollment": enrollmentData{Node: "vps-1", Token: "t", Note: "n", Samples: []deploy.Sample{{Title: "s", Note: "n", Text: "t", Run: "r"}}},
		"node": nodeData{Node: api.NodeInfo{Rollback: &proto.Rollback{From: 5, To: 4, Reason: "no answer from the server"}}}, "remove": api.NodeInfo{Name: "x"}, "token": tokenData{Node: api.NodeInfo{Name: "x"}, Ago: time.Minute},
		"versions": versionsData{}, "version": versionData{Current: true}, "audit": auditData{}, "settings": settingsData{},
		"users": usersData{Rows: []userRow{{Name: "ops"}, {Name: "admin", Self: true}}, Meshes: []string{"default"}}, "account": nil, "error": nil, "meshes": meshesData{Meshes: []api.MeshInfo{{Name: "default"}}},
		"dns": dnsData{}, "firewall": fwPage{Tabs: fwTabs, View: policiesView{Policies: []policyRow{{Pos: 1, Name: "p", First: true}}}},
		"policy": fwPage{View: policyView{}}, "zones": fwPage{View: zonesView{Zones: []zoneRow{{Name: "z"}}}},
		"zone": fwPage{View: zoneView{Inbound: []ruleRow{{N: 1, Text: "x", System: true}}}}, "objects": fwPage{View: objectsView{}},
		"reach": fwPage{View: reachView{Result: &api.ReachResult{Index: -1}, Zones: []string{"z"}, Rows: []matrixRow{{Zone: "z",
			Cells: []matrixCell{{Class: "ok", Verdict: "allow"}}}}}},
		"phone": phoneData{Node: "phone", File: "phone", Exit: "vps-2", QR: qrCode{View: "-4 -4 29 29", Path: "M0 0h7v1h-7z"}, Profile: "[Interface]", Warnings: []string{"w"}},
	}
	for name := range pages.pages {
		d, ok := data[name]
		if !ok {
			t.Errorf("page %q has no render test", name)
			continue
		}
		if _, err := pages.render(name, page{Title: name, User: "admin", CSRF: "c", Data: d}); err != nil {
			t.Errorf("render %s: %v", name, err)
		}
	}
	if _, err := pages.render("missing", page{}); err == nil {
		t.Fatal("rendering an unknown page succeeded")
	}
}

func TestHelpers(t *testing.T) {
	now := testfix.Epoch
	if group("ABCDEFGHIJ", 4) != "ABCD EFGH IJ" || bytesize(1536) != "1.5 KiB" || bytesize(512) != "512 B" || bytesize(3<<20) != "3.0 MiB" {
		t.Fatal("helpers")
	}
	if !sameOrigin("https://MESH.example.com", origin) || sameOrigin("", origin) || sameOrigin("https://mesh.example.com.evil", origin) {
		t.Fatal("sameOrigin")
	}
	// Times are shown in the server's time zone (TZ, the clock's location).
	sgt := time.FixedZone("SGT", 8*3600)
	for zone, want := range map[*time.Location]string{time.UTC: "2026-10-12 08:00:00 UTC", sgt: "2026-10-12 16:00:00 SGT"} {
		u := &ui{Deps: Deps{Now: func() time.Time { return now.In(zone) }}}
		if got := u.stamp(now.Unix()); got != want {
			t.Errorf("stamp in %s = %q, want %q", zone, got, want)
		}
	}
}
