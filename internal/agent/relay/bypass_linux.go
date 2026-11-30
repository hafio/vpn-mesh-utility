//go:build linux

package relay

import (
	"fmt"
	"syscall"

	"golang.org/x/sys/unix"
)

// control marks the socket with b.Mark, which needs CAP_NET_ADMIN (the
// agent has it).
func (b Bypass) control(_, _ string, c syscall.RawConn) error {
	if b.Mark == 0 {
		return nil
	}
	var serr error
	if err := c.Control(func(fd uintptr) {
		serr = unix.SetsockoptInt(int(fd), unix.SOL_SOCKET, unix.SO_MARK, b.Mark)
	}); err != nil {
		return err
	}
	if serr != nil {
		return fmt.Errorf("relay: mark the connection with fwmark %d to pass the tunnel: %w", b.Mark, serr)
	}
	return nil
}
