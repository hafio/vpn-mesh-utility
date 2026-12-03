package agent

import (
	"github.com/hafio/vpn-mesh-utility/deploy"
	"github.com/hafio/vpn-mesh-utility/internal/proto"
)

// updateHint is what brings this node to the control plane's release
// (amendment A61), or "" while its own release is not older: a node that
// runs from the image takes the image of that release, a host runs
// update.sh, or update.ps1 on Windows.
func updateHint(goos string, image bool, server, own, control string) string {
	switch {
	case !proto.OlderRelease(own, control):
		return ""
	case image:
		return "set the container's image to " + deploy.ImageRef(control) + ", then start it again (docker compose up -d)"
	case goos == "windows":
		return "in an elevated PowerShell, " + proto.UpdateCommand(goos, server)
	default:
		return proto.UpdateCommand(goos, server)
	}
}
