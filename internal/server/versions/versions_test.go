package versions

import (
	"reflect"
	"slices"
	"testing"

	"github.com/hafio/vpn-mesh-utility/internal/proto"
	"github.com/hafio/vpn-mesh-utility/internal/server/store"
	"github.com/hafio/vpn-mesh-utility/internal/testfix"
)

func snap(nodes ...store.SnapNode) store.Snapshot {
	return store.Snapshot{Format: store.SnapshotFormat, Settings: map[string]string{store.SettingDefaultMTU: "1420"}, Nodes: nodes}
}

func server(f testfix.Node) store.SnapNode {
	return store.SnapNode{ID: f.ID, Name: f.Name, Role: "hub", MeshIP: f.MeshIP, Endpoint: f.Endpoint, ListenPort: 51820,
		MTU: 1420, Enrolled: true, WGPubKey: testfix.WGKey(f.Key)}
}

func TestCompareEqualSnapshotsIsEmpty(t *testing.T) {
	a := snap(server(testfix.VPS1), server(testfix.VPS2))
	if d := Compare(a, a); !d.Empty() || d.ChangesMembership() {
		t.Fatalf("Compare(a, a) = %+v", d)
	}
}

// A snapshot from before the mesh firewall compares by what its custom
// rules became: unchanged rules are no change.
func TestCompareSeesThroughTheMigration(t *testing.T) {
	old := snap(server(testfix.VPS1))
	old.Segmentation = nil
	old.Firewall = []store.FirewallRule{{ID: 3, NodeID: testfix.VPS1.ID, Proto: "tcp", Port: 22, SourceCIDR: "10.77.2.0/24"}}
	now := snap(server(testfix.VPS1))
	migrated := old.EffectiveSegmentation()
	now.Segmentation = &migrated
	if d := Compare(old, now); !d.Empty() {
		t.Fatalf("the migration reads as a change: %+v", d)
	}
	now.Segmentation.Policies[0].Disabled = true
	if d := Compare(old, now); len(d.Firewall) != 2 || d.Firewall[0] != "+ policy 1 firewall-3: allow 10.77.2.0/24 -> node:vps-1 tcp/22 (disabled)" {
		t.Fatalf("a disabled policy = %q", d.Firewall)
	}
}

func TestCompareListsEveryKindOfChange(t *testing.T) {
	from := snap(server(testfix.VPS1), server(testfix.VPS2), server(testfix.VPS3))
	from.DNS = []store.DNSRecord{{Name: "files", NodeID: testfix.VPS2.ID}, {Name: "old", IP: "10.77.0.9"}}
	from.Segmentation = &store.Segmentation{Policies: []store.SegPolicy{{Name: "backup", From: []string{"10.77.1.0/24"},
		To: []string{"role:hub"}, Services: []string{"tcp/9000"}, Action: store.SegAllow}, store.DefaultPolicy()}}

	moved := server(testfix.VPS2)
	moved.Endpoint, moved.MTU, moved.WGPubKey = "198.51.100.4:51820", 1380, testfix.WGKey(9)
	nas := store.SnapNode{ID: testfix.NAS.ID, Name: "nas", Role: "spoke", MeshIP: testfix.NAS.MeshIP, PrimaryHubID: testfix.VPS1.ID, MTU: 1420}
	to := snap(server(testfix.VPS1), moved, nas)
	to.Settings[store.SettingDefaultMTU] = "1400"
	to.DNS = []store.DNSRecord{{Name: "files", NodeID: testfix.VPS2.ID}}
	to.Segmentation = &store.Segmentation{Groups: []store.SegGroup{{Name: "storage", Nodes: []string{"nas"}}},
		Policies: []store.SegPolicy{{Name: "backup", From: []string{"group:storage"}, To: []string{"node:vps-1"}, Services: []string{"tcp/9000"},
			Action: store.SegAllow, Schedule: &store.SegSchedule{Days: []string{"sat"}}}, store.DefaultPolicy()}, TimeZone: "UTC"}

	d := Compare(from, to)
	want := Diff{
		AddedNodes:   []string{"nas"},
		RemovedNodes: []string{"vps-3"},
		ChangedNodes: []NodeDiff{{Name: "vps-2", Fields: []FieldChange{
			{Field: "endpoint", From: "203.0.113.11:51820", To: "198.51.100.4:51820"},
			{Field: "mtu", From: "1420", To: "1380"},
			{Field: "wg_public_key", From: testfix.WGKey(2)[:8] + "...", To: testfix.WGKey(9)[:8] + "..."},
		}}},
		Settings: []FieldChange{{Field: store.SettingDefaultMTU, From: "1420", To: "1400"}},
		DNS:      []string{"- old -> 10.77.0.9"},
		Firewall: []string{"+ group storage: nas", "+ policy 1 backup: allow group:storage -> node:vps-1 tcp/9000 sat", "+ schedules in UTC",
			"- policy 1 backup: allow 10.77.1.0/24 -> role:hub tcp/9000"},
	}
	if !reflect.DeepEqual(d, want) {
		t.Fatalf("Compare =\n%+v\nwant\n%+v", d, want)
	}
	if !d.ChangesMembership() || d.Empty() {
		t.Fatal("membership change not reported")
	}
}

// A node's keepalive reads as its own number, or "default" while it follows
// the mesh's (amendment A59).
func TestCompareShowsAKeepalive(t *testing.T) {
	nas := store.SnapNode{ID: testfix.NAS.ID, Name: "nas", Role: "spoke", MeshIP: testfix.NAS.MeshIP, PrimaryHubID: testfix.VPS1.ID, MTU: 1420}
	own := nas
	ka := 30
	own.Keepalive = &ka
	d := Compare(snap(server(testfix.VPS1), nas), snap(server(testfix.VPS1), own))
	want := []NodeDiff{{Name: "nas", Fields: []FieldChange{{Field: "keepalive", From: "default", To: "30"}}}}
	if !reflect.DeepEqual(d.ChangedNodes, want) {
		t.Fatalf("Compare = %+v, want %+v", d.ChangedNodes, want)
	}
}

// Containers turned on or off are a change by themselves, and so is a
// node's mode, which a snapshot leaves empty for host mode (amendment A37).
func TestCompareShowsAContainerNetwork(t *testing.T) {
	off := server(testfix.VPS2)
	on, boxed, host := off, off, off
	on.ContainerSubnet = testfix.ContainerSubnet
	boxed.Mode, boxed.ContainerSubnet = proto.ModeContainer, testfix.ContainerSubnet
	host.Mode = proto.ModeHost
	for _, c := range []struct {
		name     string
		from, to store.SnapNode
		want     []FieldChange
	}{
		{"containers on", off, on, []FieldChange{{Field: "container_subnet", To: testfix.ContainerSubnet}}},
		{"containers off", on, off, []FieldChange{{Field: "container_subnet", From: testfix.ContainerSubnet}}},
		{"another mode", on, boxed, []FieldChange{{Field: "mode", From: "host", To: "container"}}},
		{"host mode by name", off, host, nil},
	} {
		d := Compare(snap(server(testfix.VPS1), c.from), snap(server(testfix.VPS1), c.to))
		var got []FieldChange
		for _, n := range d.ChangedNodes {
			got = append(got, n.Fields...)
		}
		if !reflect.DeepEqual(got, c.want) || d.Empty() != (c.want == nil) {
			t.Errorf("%s: Compare = %+v, want %+v", c.name, d, c.want)
		}
	}
}

// Every desired field of a node is one Compare sees, so a version that
// changes nothing else never reads as no change. What the agent reports of
// its host is no desired state: a rollback leaves it alone (amendment A50).
func TestCompareSeesEveryDesiredField(t *testing.T) {
	reported := []string{"OS", "Arch", "Hostname", "WGBackend"}
	own := 30
	for _, f := range reflect.VisibleFields(reflect.TypeFor[store.SnapNode]()) {
		if f.Name == "ID" || f.Name == "CreatedAt" || slices.Contains(reported, f.Name) {
			continue
		}
		from := store.SnapNode{ID: testfix.NAS.ID, Name: "nas"}
		to := from
		switch v := reflect.ValueOf(&to).Elem().FieldByIndex(f.Index); v.Kind() {
		case reflect.String:
			v.SetString("changed")
		case reflect.Bool:
			v.SetBool(true)
		case reflect.Int, reflect.Int64:
			v.SetInt(testfix.VPS1.ID) // a reference needs the id of a node
		case reflect.Pointer:
			v.Set(reflect.ValueOf(&own))
		default:
			t.Fatalf("SnapNode.%s is a %s; teach this test to change one", f.Name, v.Kind())
		}
		d := Compare(snap(server(testfix.VPS1), from), snap(server(testfix.VPS1), to))
		if len(d.ChangedNodes) != 1 || len(d.ChangedNodes[0].Fields) != 1 {
			t.Errorf("a change of SnapNode.%s alone: Compare = %+v, want one changed field", f.Name, d)
		}
	}
}

func TestARenameIsAChangeNotAReplacement(t *testing.T) {
	a := server(testfix.VPS1)
	b := a
	b.Name = "vps-one"
	d := Compare(snap(a), snap(b))
	if d.ChangesMembership() || len(d.ChangedNodes) != 1 || d.ChangedNodes[0].Fields[0] != (FieldChange{Field: "name", From: "vps-1", To: "vps-one"}) {
		t.Fatalf("Compare = %+v", d)
	}
}
