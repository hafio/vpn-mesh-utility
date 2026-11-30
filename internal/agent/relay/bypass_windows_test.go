//go:build windows

package relay

import (
	"context"
	"errors"
	"net"
	"strings"
	"testing"
)

// The connections are bound to the interface IfIndex names, asked for
// the socket's family; an interface it cannot name stops the dial with
// the reason. Without IfIndex the socket is left alone.
func TestBypassBindsTheSocket(t *testing.T) {
	ctx := context.Background()
	for _, c := range []struct{ network, addr string }{{"udp4", "127.0.0.1:0"}, {"udp6", "[::1]:0"}} {
		var asked []bool
		b := Bypass{IfIndex: func(v6 bool) (uint32, error) {
			asked = append(asked, v6)
			return 1, nil
		}}
		lc := net.ListenConfig{Control: b.control}
		pc, err := lc.ListenPacket(ctx, c.network, c.addr)
		if err != nil {
			t.Fatalf("%s: %v", c.network, err)
		}
		pc.Close()
		if len(asked) != 1 || asked[0] != (c.network == "udp6") {
			t.Fatalf("%s: asked for %v", c.network, asked)
		}
	}
	none := Bypass{IfIndex: func(bool) (uint32, error) { return 0, errors.New("no IPv4 default route") }}
	lc := net.ListenConfig{Control: none.control}
	if _, err := lc.ListenPacket(ctx, "udp4", "127.0.0.1:0"); err == nil || !strings.Contains(err.Error(), "no IPv4 default route") {
		t.Fatalf("no interface: %v", err)
	}
	plain := net.ListenConfig{Control: Bypass{}.control}
	pc, err := plain.ListenPacket(ctx, "udp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	pc.Close()
}
