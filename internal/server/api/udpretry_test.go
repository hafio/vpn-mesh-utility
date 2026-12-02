package api

import (
	"context"
	"net/http"
	"net/http/httptest"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/hafio/vpn-mesh-utility/internal/proto"
	"github.com/hafio/vpn-mesh-utility/internal/server/store"
	"github.com/hafio/vpn-mesh-utility/internal/testfix"
)

// A spoke asked to try UDP again tries each hub its last report reaches
// over TCP; a hub has each spoke that reaches it so try it; an agent whose
// event stream is open gets the request, one without is reported not
// reached; the request is audited. A spoke on UDP, a hub no spoke reaches
// over TCP, a phone, a disabled node, an unknown one and a bad name are
// refused, and nothing is sent (amendment A60).
func TestRetryUDP(t *testing.T) {
	h := meshHarness(t)
	s, ctx := h.nodes(), context.Background()
	if err := h.st.MeshTx(ctx, store.FirstMesh, func(tx *store.MeshTx) error {
		return tx.RecordStatus(testfix.NAS.ID, store.StatusUpdate{AgentVersion: "v1.0.0", WGBackend: "kernel", StatusJSON: "{}",
			Peers: []store.PeerStat{{PeerID: testfix.VPS2.ID, Transport: proto.TransportTCP}, {PeerID: testfix.VPS1.ID, Transport: proto.TransportTCP},
				{PeerID: testfix.VPS3.ID}}})
	}); err != nil {
		t.Fatal(err)
	}
	st, cancel := h.hub.Subscribe(testfix.NAS.ID, store.FirstMesh)
	res, err := s.RetryUDP(ctx, cli(), "nas")
	if err != nil || !reflect.DeepEqual(res.Asked, []UDPRetryAsk{{Node: "nas", Hubs: []string{"vps-1", "vps-2"}, Reached: true}}) {
		t.Fatalf("nas = %+v, %v", res, err)
	}
	if ev := <-st.UDPRetry; !slices.Equal(ev.Hubs, []string{"vps-1", "vps-2"}) {
		t.Fatalf("the nas's event %+v", ev)
	}
	cancel()
	w, eb := serve(h.admin, httptest.NewRequest(http.MethodPost, AdminNodes+"/vps-1/udp-retry", nil))
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `{"asked":[{"node":"nas","hubs":["vps-1"],"reached":false}]}`) {
		t.Fatalf("POST vps-1/udp-retry = %d %+v\n%s", w.Code, eb, w.Body)
	}
	var audit []store.AuditEntry
	if err := h.st.MeshTx(ctx, store.FirstMesh, func(tx *store.MeshTx) error {
		var err error
		audit, err = tx.AuditLog(10, 0)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	for _, target := range []string{"nas", "vps-1"} {
		if !slices.ContainsFunc(audit, func(a store.AuditEntry) bool {
			return a.Action == "node.udp_retry" && a.Target == target && strings.Contains(a.Detail, `"asked":["nas"]`)
		}) {
			t.Errorf("no node.udp_retry audit of %s: %+v", target, audit)
		}
	}

	if _, err := s.Add(ctx, cli(), NodeAddRequest{Name: "ph", Role: "phone"}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.SetDisabled(ctx, cli(), "vps-2", true); err != nil {
		t.Fatal(err)
	}
	st, cancel = h.hub.Subscribe(testfix.NAS.ID, store.FirstMesh)
	defer cancel()
	for _, c := range []struct {
		name   string
		status int
		want   string
	}{
		{"laptop", http.StatusConflict, "on UDP already"},
		{"vps-3", http.StatusConflict, "no spoke reaches vps-3"},
		{"ph", http.StatusBadRequest, "a phone has no TCP fallback"},
		{"vps-2", http.StatusConflict, "disabled"},
		{"ghost", http.StatusNotFound, "does not exist"},
		{"Bad name", http.StatusBadRequest, "node name"},
	} {
		_, err := s.RetryUDP(ctx, cli(), c.name)
		refused(t, err, c.status, c.want)
	}
	select {
	case ev := <-st.UDPRetry:
		t.Fatalf("a refused request sent %+v", ev)
	default:
	}
}
