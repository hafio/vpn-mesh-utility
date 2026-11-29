package main

import (
	"strings"
	"testing"

	"github.com/hafio/vpn-mesh-utility/internal/testfix"
)

// `node add|set --tcp-port` sets a server's TCP fallback port (amendment
// A57), `node show` names it while it is on, and 0 turns it off.
func TestNodeTCPPortFlag(t *testing.T) {
	data, _ := startAdmin(t)
	if code, out, errOut := runArgs("node", "add", "vps-1", "--role", "server", "--endpoint", testfix.VPS1.Endpoint, "--tcp-port", "8443", "--data", data); code != exitOK {
		t.Fatalf("add vps-1: %d %s%s", code, out, errOut)
	}
	if code, out, _ := runArgs("node", "show", "vps-1", "--data", data); code != exitOK || !strings.Contains(out, "tcp fallback") || !strings.Contains(out, "8443") {
		t.Fatalf("show vps-1: %d\n%s", code, out)
	}
	if code, out, errOut := runArgs("node", "set", "vps-1", "--tcp-port", "0", "--data", data); code != exitOK || !strings.Contains(out, "updated vps-1") {
		t.Fatalf("turn it off: %d %s%s", code, out, errOut)
	}
	if code, out, _ := runArgs("node", "show", "vps-1", "--data", data); code != exitOK || strings.Contains(out, "tcp fallback") {
		t.Fatalf("show vps-1 after off: %d\n%s", code, out)
	}
	if code, _, errOut := runArgs("node", "set", "vps-1", "--tcp-port", "70000", "--data", data); code != exitFailure || !strings.Contains(errOut, "tcp_port") {
		t.Fatalf("out of range: %d %s", code, errOut)
	}
	if code, _, errOut := runArgs("node", "add", "lap", "--role", "spoke", "--tcp-port", "8443", "--data", data); code != exitFailure || !strings.Contains(errOut, "servers only") {
		t.Fatalf("a spoke with a tcp port: %d %s", code, errOut)
	}
}
