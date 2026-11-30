//go:build linux

package relay

import (
	"context"
	"errors"
	"net"
	"strings"
	"testing"

	"golang.org/x/sys/unix"

	"github.com/hafio/vpn-mesh-utility/internal/proto"
)

// The connections carry the fwmark exit mode lets past the tunnel; a host
// that refuses the mark (no CAP_NET_ADMIN) is told so. Without a mark the
// socket is left alone.
func TestBypassMarksTheSocket(t *testing.T) {
	ctx := context.Background()
	plain := net.ListenConfig{Control: Bypass{}.control}
	pc, err := plain.ListenPacket(ctx, "udp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	pc.Close()
	marked := net.ListenConfig{Control: Bypass{Mark: proto.FwMark}.control}
	pc, err = marked.ListenPacket(ctx, "udp4", "127.0.0.1:0")
	switch {
	case err == nil:
		defer pc.Close()
		raw, err := pc.(*net.UDPConn).SyscallConn()
		if err != nil {
			t.Fatal(err)
		}
		var mark int
		var gerr error
		err = raw.Control(func(fd uintptr) {
			mark, gerr = unix.GetsockoptInt(int(fd), unix.SOL_SOCKET, unix.SO_MARK)
		})
		if err != nil || gerr != nil || mark != proto.FwMark {
			t.Fatalf("mark %d, %v %v", mark, err, gerr)
		}
	case errors.Is(err, unix.EPERM) && strings.Contains(err.Error(), "fwmark 51820"):
		// refused without CAP_NET_ADMIN, and said so
	default:
		t.Fatalf("marked: %v", err)
	}
	if d := (Bypass{Mark: proto.FwMark}).Dialer(); d.Timeout != dialTimeout || d.Control == nil {
		t.Fatalf("dialer: %+v", d)
	}
}
