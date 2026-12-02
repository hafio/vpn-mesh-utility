package main

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/hafio/vpn-mesh-utility/internal/proto"
	"github.com/hafio/vpn-mesh-utility/internal/server/api"
	"github.com/hafio/vpn-mesh-utility/internal/server/store"
	"github.com/hafio/vpn-mesh-utility/internal/testfix"
)

// node retry-udp asks the control plane, says which agents it asked and
// which it could not reach, and passes a refusal on (amendment A60).
func TestNodeRetryUDP(t *testing.T) {
	data, st := startAdmin(t)
	err := st.MeshTx(context.Background(), store.FirstMesh, func(tx *store.MeshTx) error {
		ids := map[string]int64{}
		for _, f := range []testfix.Node{testfix.VPS1, testfix.NAS} {
			n := store.Node{Name: f.Name, Role: string(f.Role), MeshIP: f.MeshIP, Endpoint: f.Endpoint, ListenPort: 51820,
				MTU: 1420, Enrolled: true, WGPubKey: testfix.WGKey(f.Key), IdentityPubKey: testfix.IdentityKeyB64(f.Key)}
			if err := tx.InsertNode(&n); err != nil {
				return err
			}
			ids[f.Name] = n.ID
		}
		return tx.RecordStatus(ids["nas"], store.StatusUpdate{AgentVersion: "v1.0.0", WGBackend: "kernel", StatusJSON: "{}",
			Peers: []store.PeerStat{{PeerID: ids["vps-1"], Transport: proto.TransportTCP}}})
	})
	if err != nil {
		t.Fatal(err)
	}
	code, out, errOut := runArgs("node", "retry-udp", "nas", "--data", data)
	if code != exitOK || out != "nas is not connected to the control plane, so it was not asked; it tries UDP again by itself (meshctl mesh set --udp-retry)\n" {
		t.Fatalf("retry-udp nas: %d\n%s%s", code, out, errOut)
	}
	code, out, _ = runArgs("node", "retry-udp", "vps-1", "--json", "--data", data)
	if code != exitOK || !strings.Contains(out, `"node": "nas"`) || !strings.Contains(out, `"reached": false`) {
		t.Fatalf("retry-udp vps-1 --json: %d\n%s", code, out)
	}
	for _, c := range []struct {
		args []string
		want string
	}{
		{[]string{"node", "retry-udp", "ghost", "--data", data}, "does not exist"},
		{[]string{"node", "retry-udp", "--data", data}, "expects <name>"},
	} {
		if code, _, errOut := runArgs(c.args...); code == exitOK || !strings.Contains(errOut, c.want) {
			t.Errorf("%q: %d %s", c.args, code, errOut)
		}
	}
}

func TestPrintRetry(t *testing.T) {
	var b bytes.Buffer
	printRetry(&b, api.UDPRetryResult{Asked: []api.UDPRetryAsk{{Node: "nas", Hubs: []string{"vps-1", "vps-2"}, Reached: true}}})
	if b.String() != "asked nas to try UDP again with vps-1, vps-2\n" {
		t.Fatalf("%q", b.String())
	}
}
