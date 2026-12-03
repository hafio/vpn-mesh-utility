package proto_test

import (
	"testing"

	"github.com/hafio/vpn-mesh-utility/internal/proto"
)

// An agent is told to update only when both it and the control plane run a
// release and the control plane's is newer; pre-releases count their digits
// as numbers, so rc9 is older than rc10.
func TestOlderRelease(t *testing.T) {
	for _, c := range []struct {
		v, than string
		want    bool
	}{
		{"v1.0.0", "v1.0.1", true},
		{"v1.0.1", "v1.0.0", false},
		{"v1.0.0", "v1.0.0", false},
		{"1.0.0", "v1.1.0", true},
		{"v1.9.0", "v1.10.0", true},
		{"v2.0.0", "v10.0.0", true},
		{"v1.2.3", "v2.0.0", true},
		{"v1.0.0-rc9", "v1.0.0-rc10", true},
		{"v1.0.0-rc10", "v1.0.0-rc9", false},
		{"v1.0.0-rc.9", "v1.0.0-rc.10", true},
		{"v1.0.0-rc10", "v1.0.0", true},
		{"v1.0.0", "v1.0.0-rc10", false},
		{"v1.0.0-alpha", "v1.0.0-beta", true},
		{"v1.0.0-rc1", "v1.0.0-rc1.1", true},
		{"v1.0.0-rc1.1", "v1.0.0-rc1", false},
		{"v1.0.0-rc01", "v1.0.0-rc1", false},
		{"v1.0.0-rc1", "v1.0.0-rc01", false},
		{"v1.0.0-1", "v1.0.0-rc", true},
		// No release: never older, never newer.
		{"dev", "v1.0.0", false},
		{"v1.0.0", "dev", false},
		{"", "v1.0.0", false},
		{"abcdef0", "v1.0.0", false},
		{"v1.0.0-3-gabc1234", "v1.0.1", false},
		{"v1.0.0", "v1.0.1-2-gabcdef0-dirty", false},
		{"v1.0.0-dirty", "v1.0.1", false},
		{"v99999999999999999999.0.0", "v1.0.0", false},
		{"v1.0.0", "v99999999999999999999.0.0", false},
	} {
		if got := proto.OlderRelease(c.v, c.than); got != c.want {
			t.Errorf("OlderRelease(%q, %q) = %v, want %v", c.v, c.than, got, c.want)
		}
	}
}

func TestUpdateCommand(t *testing.T) {
	for goos, want := range map[string]string{
		"linux":   "curl -fsSL https://mesh.example.com/update.sh | sudo sh",
		"windows": "irm https://mesh.example.com/update.ps1 | iex",
	} {
		if got := proto.UpdateCommand(goos, "https://mesh.example.com"); got != want {
			t.Errorf("UpdateCommand(%s) = %q, want %q", goos, got, want)
		}
	}
}
