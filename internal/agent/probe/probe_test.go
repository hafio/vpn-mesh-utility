package probe

import (
	"net"
	"net/netip"
	"testing"
	"time"
)

// Each address gets one datagram of one byte, too short for a resolver to
// take for a query, and one that cannot be sent to does not keep the next
// from getting its own.
func TestSend(t *testing.T) {
	pc, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}
	defer pc.Close()
	to := pc.LocalAddr().(*net.UDPAddr).AddrPort()
	sendTo([]netip.Addr{netip.MustParseAddr("fe80::1%none"), to.Addr().Unmap()}, to.Port())
	if err := pc.SetReadDeadline(time.Now().Add(5 * time.Second)); err != nil {
		t.Fatal(err)
	}
	buf := make([]byte, 64)
	n, _, err := pc.ReadFromUDPAddrPort(buf)
	if err != nil || n != 1 {
		t.Fatalf("received %d bytes, %v; want 1", n, err)
	}
	if port != 53 {
		t.Errorf("the probes go to port %d; the mesh firewall's system rules let only DNS to the hubs through", port)
	}
}
