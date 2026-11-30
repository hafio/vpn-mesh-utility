//go:build windows

package relay

import (
	"encoding/binary"
	"fmt"
	"strings"
	"syscall"

	"golang.org/x/sys/windows"
)

// IP_UNICAST_IF and IPV6_UNICAST_IF (ws2ipdef.h), which x/sys/windows does
// not name.
const (
	ipUnicastIf   = 31
	ipv6UnicastIf = 31
)

// control binds the socket to the interface b.IfIndex names: IPv4 takes
// the index in network byte order, IPv6 in host order.
func (b Bypass) control(network, _ string, c syscall.RawConn) error {
	if b.IfIndex == nil {
		return nil
	}
	v6 := strings.HasSuffix(network, "6")
	idx, err := b.IfIndex(v6)
	if err != nil {
		return fmt.Errorf("relay: find the interface that passes the tunnel: %w", err)
	}
	level, opt, val := windows.IPPROTO_IPV6, ipv6UnicastIf, int(idx)
	if !v6 {
		var be [4]byte
		binary.BigEndian.PutUint32(be[:], idx)
		level, opt, val = windows.IPPROTO_IP, ipUnicastIf, int(binary.NativeEndian.Uint32(be[:]))
	}
	var serr error
	if err := c.Control(func(fd uintptr) {
		serr = windows.SetsockoptInt(windows.Handle(fd), level, opt, val)
	}); err != nil {
		return err
	}
	if serr != nil {
		return fmt.Errorf("relay: bind the connection to interface %d to pass the tunnel: %w", idx, serr)
	}
	return nil
}
