package api

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/hafio/vpn-mesh-utility/internal/server/store"
	"github.com/hafio/vpn-mesh-utility/internal/testfix"
)

// An agent on an older release than the control plane's (v1.0.0 here) is
// outdated in the node list, on its own and in the admin API; one on the
// same release, a dev build and a node with no agent yet are not (amendment
// A61).
func TestAnOlderAgentIsOutdated(t *testing.T) {
	h := meshHarness(t)
	s, ctx := h.nodes(), context.Background()
	if err := h.st.MeshTx(ctx, store.FirstMesh, func(tx *store.MeshTx) error {
		for id, v := range map[int64]string{testfix.NAS.ID: "v1.0.0-rc10", testfix.VPS1.ID: "v1.0.0", testfix.VPS2.ID: "dev"} {
			if err := tx.RecordStatus(id, store.StatusUpdate{AgentVersion: v, WGBackend: "kernel", StatusJSON: "{}"}); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	list, err := s.List(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range list.Nodes {
		if want := n.Name == "nas"; n.Outdated != want {
			t.Errorf("%s (agent %q) outdated = %v, want %v", n.Name, n.AgentVersion, n.Outdated, want)
		}
	}
	d, err := s.Show(ctx, "nas")
	if err != nil || !d.Node.Outdated {
		t.Fatalf("nas = %+v, %v", d.Node, err)
	}
	w, _ := serve(h.admin, httptest.NewRequest(http.MethodGet, AdminNodes+"/nas", nil))
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"outdated":true`) {
		t.Fatalf("GET nas = %d\n%s", w.Code, w.Body)
	}
	w, _ = serve(h.admin, httptest.NewRequest(http.MethodGet, AdminNodes+"/vps-1", nil))
	if w.Code != http.StatusOK || strings.Contains(w.Body.String(), `"outdated"`) {
		t.Fatalf("GET vps-1 = %d\n%s", w.Code, w.Body)
	}
}
