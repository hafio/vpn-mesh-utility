// Package probe sends the datagrams that have a quiet WireGuard peer answer
// (amendment A63).
//
// WireGuard's persistent keepalive is one timer per end, and any packet,
// sent or received, starts it again: of two ends that keep each other
// alive, the one that comes first silences the other, which then seems to
// be gone. A packet that carries data is another matter: WireGuard on the
// other end answers it with a keepalive within 10 seconds, when nothing
// else goes back, whatever becomes of the data. So the agent sends one data
// packet a keepalive to each hub it dials, and both ends have heard from
// each other.
package probe

import (
	"net"
	"net/netip"
)

// port is the hubs' resolver's: the mesh firewall lets DNS to a hub through
// always (its system rules), also out of the hub that sends the probe. The
// resolver drops a datagram too short to be a query without an answer.
const port = 53

// Send sends each address one datagram of one byte. It is best effort: one
// that cannot be sent now is not worth more than the next one.
func Send(addrs []netip.Addr) { sendTo(addrs, port) }

func sendTo(addrs []netip.Addr, port uint16) {
	for _, a := range addrs {
		c, err := net.DialUDP("udp", nil, net.UDPAddrFromAddrPort(netip.AddrPortFrom(a, port)))
		if err != nil {
			continue // no route to it now
		}
		_, _ = c.Write([]byte{0}) // best effort (above)
		_ = c.Close()             // nothing is read from it
	}
}
