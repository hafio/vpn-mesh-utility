package api

import (
	"context"
	"crypto/ecdh"
	"encoding/base64"
	"net/http"
	"strings"
	"testing"

	"github.com/hafio/vpn-mesh-utility/internal/proto"
	"github.com/hafio/vpn-mesh-utility/internal/server/store"
	"github.com/hafio/vpn-mesh-utility/internal/testfix"
)

// publicOf is the public key of the profile's private key, as the WireGuard
// app derives it.
func publicOf(t *testing.T, profile string) (priv, pub string) {
	t.Helper()
	for _, l := range strings.Split(profile, "\n") {
		if k, ok := strings.CutPrefix(l, "PrivateKey = "); ok {
			raw, err := base64.StdEncoding.DecodeString(k)
			if err != nil {
				t.Fatal(err)
			}
			sk, err := ecdh.X25519().NewPrivateKey(raw)
			if err != nil {
				t.Fatal(err)
			}
			return k, base64.StdEncoding.EncodeToString(sk.PublicKey().Bytes())
		}
	}
	t.Fatalf("no private key in the profile:\n%s", profile)
	return "", ""
}

// phoneKeyOn is the key a server's config has for the phone's peer.
func phoneKeyOn(t *testing.T, h *harness, server string) string {
	t.Helper()
	var d NodeDetail
	if code, eb := adminCall(t, h, http.MethodGet, AdminNodes+"/"+server, nil, &d); code != 200 {
		t.Fatalf("show %s: %d %s", server, code, eb.Message)
	}
	for _, p := range d.Config.Peers {
		if p.Name == "phone" {
			return p.PublicKey
		}
	}
	return ""
}

// A phone is added without a token; each profile has a new key pair whose
// public half every server peers with, shown once and never stored or
// audited; the node says when the profile it holds is out of date, and when
// a server last saw it.
func TestPhoneProfile(t *testing.T) {
	h := newHarness(t)
	h.seedServers(t)
	if code, eb := adminCall(t, h, http.MethodPatch, AdminNodes+"/vps-2", NodeSetRequest{CanExit: ptr(true)}, nil); code != 200 {
		t.Fatalf("vps-2 --can-exit: %d %s", code, eb.Message)
	}
	var ch NodeChange
	if code, eb := adminCall(t, h, http.MethodPost, AdminNodes, NodeAddRequest{Name: "phone", Role: "phone", Hub: "vps-1"}, &ch); code != 200 {
		t.Fatalf("add: %d %s", code, eb.Message)
	}
	if ch.Enrollment != nil || ch.Node.Enrolled || ch.Node.MeshIP != testfix.Phone.MeshIP {
		t.Fatalf("a phone gets no join token: %+v", ch)
	}
	before := h.latestVersion(t)

	var p PhoneProfile
	if code, eb := adminCall(t, h, http.MethodPost, AdminNodes+"/phone/phone", PhoneRequest{}, &p); code != 200 {
		t.Fatalf("profile: %d %s", code, eb.Message)
	}
	priv, pub := publicOf(t, p.Profile)
	if !strings.Contains(p.Profile, "DNS = "+testfix.VPS1.MeshIP+"\n") || !strings.Contains(p.Profile, "AllowedIPs = "+testfix.MeshCIDR+"\n") ||
		strings.Contains(p.Profile, "0.0.0.0/0") || strings.Count(p.Profile, "[Peer]") != 3 {
		t.Fatalf("mesh-only profile:\n%s", p.Profile)
	}
	if p.Version <= before || !p.Node.Enrolled || !p.Node.InSync {
		t.Fatalf("after the profile: v%d (was %d), %+v", p.Version, before, p.Node)
	}
	for _, s := range []string{"vps-1", "vps-2", "vps-3"} {
		if got := phoneKeyOn(t, h, s); got != pub {
			t.Fatalf("%s peers with the phone as %q, want the profile's key %q", s, got, pub)
		}
	}

	// A via-exit profile replaces the key: the first one stops working.
	if code, eb := adminCall(t, h, http.MethodPost, AdminNodes+"/phone/phone", PhoneRequest{Exit: "vps-2"}, &p); code != 200 {
		t.Fatalf("via-exit profile: %d %s", code, eb.Message)
	}
	priv2, pub2 := publicOf(t, p.Profile)
	if pub2 == pub || phoneKeyOn(t, h, "vps-1") != pub2 || p.Exit != "vps-2" ||
		!strings.Contains(p.Profile, "AllowedIPs = "+testfix.VPS2.MeshIP+"/32, 0.0.0.0/0, ::/0\n") {
		t.Fatalf("via-exit profile (exit %q):\n%s", p.Exit, p.Profile)
	}

	var audit []store.AuditEntry
	if err := h.st.MeshTx(context.Background(), store.FirstMesh, func(tx *store.MeshTx) error {
		var err error
		audit, err = tx.AuditLog(100, 0)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	profiles := 0
	for _, e := range audit {
		if strings.Contains(e.Detail, priv) || strings.Contains(e.Detail, priv2) {
			t.Fatalf("audit row %+v carries a private key", e)
		}
		if e.Action == "phone.profile" {
			profiles++
		}
	}
	if profiles != 2 {
		t.Fatalf("%d phone.profile audit rows, want 2", profiles)
	}

	// Its hub moves: the profile it holds is out of date.
	if code, eb := adminCall(t, h, http.MethodPatch, AdminNodes+"/phone", NodeSetRequest{Hub: ptr("vps-3")}, &ch); code != 200 || ch.Node.InSync {
		t.Fatalf("hub change: %d %s, %+v (want the profile out of date)", code, eb.Message, ch.Node)
	}

	// What the servers see of it.
	if err := h.st.MeshTx(context.Background(), store.FirstMesh, func(tx *store.MeshTx) error {
		return tx.RecordStatus(testfix.VPS1.ID, store.StatusUpdate{Peers: []store.PeerStat{{PeerID: ch.Node.ID, LastHandshake: 1234}}})
	}); err != nil {
		t.Fatal(err)
	}
	var l NodeList
	if code, _ := adminCall(t, h, http.MethodGet, AdminNodes, nil, &l); code != 200 {
		t.Fatal(code)
	}
	for _, n := range l.Nodes {
		if (n.Name == "phone") != (n.LastHandshake == 1234) {
			t.Fatalf("%s: last handshake %d", n.Name, n.LastHandshake)
		}
	}
	var d NodeDetail
	if code, _ := adminCall(t, h, http.MethodGet, AdminNodes+"/phone", nil, &d); code != 200 || d.Node.LastHandshake != 1234 {
		t.Fatalf("show: %d %+v", code, d.Node)
	}
}

// Without a server to dial, a phone gets no profile, and its key stays as it
// was.
func TestPhoneProfileNeedsAServer(t *testing.T) {
	h := newHarness(t)
	h.seed(t, storeNode(testfix.VPS1, false), storeNode(testfix.Phone, false))
	code, eb := adminCall(t, h, http.MethodPost, AdminNodes+"/phone/phone", PhoneRequest{}, nil)
	if code != http.StatusConflict || !strings.Contains(eb.Message, "join one first") {
		t.Fatalf("%d %q", code, eb.Message)
	}
	if n := h.node(t, "phone"); n.Enrolled || n.WGPubKey != "" || h.audits(t, "phone.profile") != 0 {
		t.Fatalf("a refused profile changed the phone: %+v", n)
	}
}

// A hub with only an IPv6 endpoint (amendment A46) serves a phone that
// dials IPv6, as its relay hub and as its exit.
func TestPhoneProfileOverIPv6(t *testing.T) {
	h := newHarness(t)
	h.seedDual(t, func(n *store.Node) {
		if n.Name == "vps-1" {
			n.Endpoint, n.Endpoint6, n.CanExit = "", "[2001:db8::10]:51820", true
		}
	}, testfix.VPS1, testfix.Phone)
	for exit, allowed := range map[string]string{
		"":      testfix.MeshCIDR + ", " + testfix.MeshCIDR6,
		"vps-1": testfix.MeshCIDR + ", " + testfix.MeshCIDR6 + ", 0.0.0.0/0, ::/0",
	} {
		var p PhoneProfile
		code, eb := adminCall(t, h, http.MethodPost, AdminNodes+"/phone/phone", PhoneRequest{Exit: exit}, &p)
		if code != 200 || !strings.Contains(p.Profile, "Endpoint = [2001:db8::10]:51820\nAllowedIPs = "+allowed+"\n") {
			t.Errorf("a dual phone, exit %q: %d %q, want the IPv6 endpoint with %s", exit, code, eb.Message, allowed)
		}
	}

	// The hub's host has no IPv4 at all, as its agent reports: no peer
	// carries the hub's IPv4 resolver, so the profile names the IPv6 one
	// alone.
	if err := h.st.MeshTx(context.Background(), store.FirstMesh, func(tx *store.MeshTx) error {
		return tx.SetHostFamilies(testfix.VPS1.ID, proto.FamilyIPv6)
	}); err != nil {
		t.Fatal(err)
	}
	var p PhoneProfile
	code, eb := adminCall(t, h, http.MethodPost, AdminNodes+"/phone/phone", PhoneRequest{}, &p)
	if code != 200 || !strings.Contains(p.Profile, "\nDNS = "+testfix.VPS1.MeshIP6+"\n") ||
		!strings.Contains(p.Profile, "\nAllowedIPs = "+testfix.MeshCIDR6+"\n") {
		t.Errorf("a hub on an IPv6-only host: %d %q, want its IPv6 resolver and network alone", code, eb.Message)
	}
}

// A phone gets no profile it could not use (amendment A68): not without a
// hub it can dial, not when its relay hub is none of those, and not with an
// exit that is none of them, which would leave its internet outside the
// tunnel. Refused, its key stays.
func TestPhoneProfileNeedsHubsThePhoneDials(t *testing.T) {
	for _, c := range []struct {
		name, exit string
		edit       func(*store.Node)
		want       []string
	}{
		{"only hubs with IPv6 endpoints", "", func(n *store.Node) {
			if n.Role == string(proto.RoleHub) {
				n.Endpoint, n.Endpoint6 = "", "[2001:db8::"+strings.TrimPrefix(n.Name, "vps-")+"]:51820"
			}
		}, []string{"can dial none of the hubs", "ip_family (ipv4)", "--family dual"}},
		{"its relay hub has an IPv6 endpoint alone", "", func(n *store.Node) {
			switch n.Name {
			case "vps-2":
				n.Endpoint = ""
			case "phone":
				n.PrimaryHubID = testfix.VPS2.ID
			}
		}, []string{"cannot dial its relay hub", "it can dial vps-1, vps-3", "--hub vps-1"}},
		{"an exit with an IPv6 endpoint alone", "vps-2", func(n *store.Node) {
			if n.Name == "vps-2" {
				n.Endpoint = ""
			}
		}, []string{"vps-2 cannot be this phone's exit", "ip_family (ipv4)"}},
		{"an exit with an IPv6 mesh address alone", "vps-2", func(n *store.Node) {
			if n.Name == "vps-2" {
				n.Family, n.MeshIP = proto.FamilyIPv6, ""
			}
		}, []string{"vps-2 cannot be this phone's exit", "no mesh address family"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			h := newHarness(t)
			h.seedDual(t, func(n *store.Node) {
				switch n.Name {
				case "phone":
					n.Family, n.MeshIP6 = proto.FamilyIPv4, ""
				case "vps-2":
					n.CanExit = true
				}
				c.edit(n)
			}, testfix.VPS1, testfix.VPS2, testfix.VPS3, testfix.Phone)
			before := h.latestVersion(t)
			code, eb := adminCall(t, h, http.MethodPost, AdminNodes+"/phone/phone", PhoneRequest{Exit: c.exit}, nil)
			if code != http.StatusConflict || eb.Code != proto.CodeConflict {
				t.Fatalf("%d %+v, want 409", code, eb)
			}
			for _, want := range c.want {
				if !strings.Contains(eb.Message, want) {
					t.Errorf("the refusal lacks %q: %s", want, eb.Message)
				}
			}
			if n := h.node(t, "phone"); n.WGPubKey != testfix.WGKey(testfix.Phone.Key) || h.latestVersion(t) != before || h.audits(t, "phone.profile") != 0 {
				t.Errorf("a refused profile changed the phone: %+v, version %d (was %d)", n, h.latestVersion(t), before)
			}
		})
	}
}
