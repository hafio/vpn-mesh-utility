package ui

import (
	"net/http"
	"net/url"
	"strings"
	"testing"
)

// A user of one mesh who moves it onto another's network or zone reads
// that another mesh has it, not which one nor what it uses: they see no
// mesh that is not granted to them (amendment A49). An admin reads the
// name.
func TestOverlapDoesNotNameAnUngrantedMesh(t *testing.T) {
	r := newRig(t)
	adminCookie, adminCSRF := r.signIn()
	if w := r.do(http.MethodPost, "/meshes", adminCookie, url.Values{"csrf": {adminCSRF}, "name": {"lab"}, "ipv6": {"off"}}); w.Code != http.StatusOK {
		t.Fatalf("add the lab = %d\n%s", w.Code, w.Body)
	}
	if w := r.do(http.MethodPost, "/users", adminCookie, url.Values{"csrf": {adminCSRF}, "username": {"ops"}, "password": {password},
		"password2": {password}, "mesh": {"lab"}}); w.Code != http.StatusOK {
		t.Fatalf("add ops for the lab = %d\n%s", w.Code, w.Body)
	}
	opsCookie, opsCSRF := r.signInAs("ops")
	save := func(cookie, csrf, field, value string) string {
		t.Helper()
		w := r.do(http.MethodPost, "/m/lab/settings", cookie, url.Values{"csrf": {csrf}, "default_mtu": {"1420"}, "upstream_dns": {"1.1.1.1"}, field: {value}})
		if w.Code != http.StatusConflict {
			t.Fatalf("%s %s = %d, want 409\n%s", field, value, w.Code, w.Body)
		}
		return w.Body.String()
	}
	for _, c := range []struct{ field, value, theirs string }{
		{"mesh_cidr", "10.77.128.0/17", "10.77.0.0/16"},
		{"dns_zone", "files.mesh", "mesh"},
	} {
		if body := save(opsCookie, opsCSRF, c.field, c.value); !strings.Contains(body, "another mesh&#39;s") || strings.Contains(body, "mesh default") ||
			strings.Contains(body, "10.77.0.0/16") {
			t.Errorf("%s: ops reads\n%s", c.field, body)
		}
		if body := save(adminCookie, adminCSRF, c.field, c.value); !strings.Contains(body, "mesh default&#39;s "+c.theirs) {
			t.Errorf("%s: the admin reads\n%s", c.field, body)
		}
	}
}
