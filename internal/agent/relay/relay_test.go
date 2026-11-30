package relay

import (
	"bytes"
	"crypto/tls"
	"crypto/x509"
	"encoding/binary"
	"errors"
	"io"
	"net"
	"net/netip"
	"testing"
	"time"
)

// udpPeer is a UDP socket on 127.0.0.1 that stands for a WireGuard.
func udpPeer(t *testing.T) *net.UDPConn {
	t.Helper()
	u, err := net.ListenUDP("udp4", net.UDPAddrFromAddrPort(netip.AddrPortFrom(loopback, 0)))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { u.Close() })
	return u
}

func portOf(u *net.UDPConn) uint16 { return uint16(u.LocalAddr().(*net.UDPAddr).Port) }

func addrOf(u *net.UDPConn) netip.AddrPort { return netip.AddrPortFrom(loopback, portOf(u)) }

// datagram is n bytes of b, as WireGuard's messages are 32 bytes or more.
func datagram(n int, b byte) []byte { return bytes.Repeat([]byte{b}, n) }

// recv reads one datagram from u within d; false when none came.
func recv(t *testing.T, u *net.UDPConn, d time.Duration) ([]byte, netip.AddrPort, bool) {
	t.Helper()
	buf := make([]byte, readBuf)
	_ = u.SetReadDeadline(time.Now().Add(d))
	n, from, err := u.ReadFromUDPAddrPort(buf)
	var ne net.Error
	if errors.As(err, &ne) && ne.Timeout() {
		return nil, netip.AddrPort{}, false
	}
	if err != nil {
		t.Fatal(err)
	}
	return buf[:n], netip.AddrPortFrom(from.Addr().Unmap(), from.Port()), true
}

// send writes d to u's peer at to, failing the test when it cannot.
func send(t *testing.T, u *net.UDPConn, d []byte, to netip.AddrPort) {
	t.Helper()
	if _, err := u.WriteToUDPAddrPort(d, to); err != nil {
		t.Fatal(err)
	}
}

// freePort is a TCP port on 127.0.0.1 nothing listens on just now.
func freePort(t *testing.T) uint16 {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	return uint16(ln.Addr().(*net.TCPAddr).Port)
}

// hub starts a Server on 127.0.0.1 in front of the WireGuard wg.
func hub(t *testing.T, wg *net.UDPConn, tune func(*Server)) (*Server, netip.AddrPort) {
	t.Helper()
	s := NewServer(nil)
	s.Host = "127.0.0.1"
	if tune != nil {
		tune(s)
	}
	if _, err := s.Apply(ServerWant{Port: freePort(t), Target: addrOf(wg)}); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(s.Close)
	return s, s.Addr()
}

// spokeConn is a spoke's connection made by hand: TLS, then h unless it
// is nil.
func spokeConn(t *testing.T, addr netip.AddrPort, h []byte) *tls.Conn {
	t.Helper()
	c, err := tls.Dial("tcp", addr.String(), clientTLS())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { c.Close() })
	if h != nil {
		if _, err := c.Write(h); err != nil {
			t.Fatal(err)
		}
	}
	return c
}

// sendFrame writes d to c as one frame.
func sendFrame(t *testing.T, c net.Conn, d []byte) {
	t.Helper()
	buf := make([]byte, 2+len(d))
	copy(buf[2:], d)
	if err := writeFrame(c, buf, len(d)); err != nil {
		t.Fatal(err)
	}
}

// closedByPeer reports whether the other end closed c within d.
func closedByPeer(c net.Conn, d time.Duration) bool {
	_ = c.SetReadDeadline(time.Now().Add(d))
	_, err := c.Read(make([]byte, 1))
	var ne net.Error
	return err != nil && !(errors.As(err, &ne) && ne.Timeout())
}

// waitFor fails the test when cond is not true within 2 s.
func waitFor(t *testing.T, what string, cond func() bool) {
	t.Helper()
	for deadline := time.Now().Add(2 * time.Second); !cond(); time.Sleep(10 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for %s", what)
		}
	}
}

// Frames carry every size WireGuard sends and nothing else: an empty,
// short, oversized or cut-short frame is an error, never a datagram.
func TestFrames(t *testing.T) {
	sizes := []int{minDatagram, 148, maxDatagram}
	var stream bytes.Buffer
	for _, n := range sizes {
		buf := make([]byte, 2+n)
		copy(buf[2:], datagram(n, byte(n)))
		if err := writeFrame(&stream, buf, n); err != nil {
			t.Fatal(err)
		}
	}
	in := make([]byte, maxDatagram)
	for _, n := range sizes {
		if p, err := readFrame(&stream, in); err != nil || !bytes.Equal(p, datagram(n, byte(n))) {
			t.Fatalf("frame of %d: %d bytes, %v", n, len(p), err)
		}
	}
	hdr := func(n int) []byte { return binary.BigEndian.AppendUint16(nil, uint16(n)) }
	short, tooLong := minDatagram-1, maxDatagram+1
	for _, c := range []struct {
		name string
		in   []byte
		want error
	}{
		{"nothing", nil, io.EOF},
		{"half a length", []byte{0}, io.ErrUnexpectedEOF},
		{"an empty frame", hdr(0), errProtocol},
		{"shorter than a keepalive", append(hdr(short), datagram(short, 1)...), errProtocol},
		{"longer than the largest packet", append(hdr(tooLong), datagram(tooLong, 1)...), errProtocol},
		{"cut short", append(hdr(100), datagram(50, 1)...), io.ErrUnexpectedEOF},
	} {
		if p, err := readFrame(bytes.NewReader(c.in), in); !errors.Is(err, c.want) || p != nil {
			t.Errorf("%s: %d bytes, %v; want %v", c.name, len(p), err, c.want)
		}
	}
}

// The hello is "mwg" and version 1; anything else is refused.
func TestHello(t *testing.T) {
	if err := readHello(bytes.NewReader([]byte("mwg\x01"))); err != nil {
		t.Fatal(err)
	}
	if err := readHello(bytes.NewReader([]byte("mwg\x02"))); !errors.Is(err, errProtocol) {
		t.Fatalf("version 2: %v", err)
	}
	if err := readHello(bytes.NewReader([]byte("mw"))); !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatalf("half a hello: %v", err)
	}
}

// The hub's certificate is self-signed, names nothing of the mesh and
// outlives any process.
func TestCertificate(t *testing.T) {
	now := time.Now()
	c, err := certificate(now)
	if err != nil {
		t.Fatal(err)
	}
	x, err := x509.ParseCertificate(c.Certificate[0])
	if err != nil {
		t.Fatal(err)
	}
	if x.Subject.CommonName != "localhost" || x.Issuer.CommonName != "localhost" || x.SerialNumber.Sign() <= 0 || x.NotAfter.Before(now.AddDate(0, 11, 0)) {
		t.Fatalf("certificate: subject %v, issuer %v, serial %v, until %v", x.Subject, x.Issuer, x.SerialNumber, x.NotAfter)
	}
	if err := x.CheckSignature(x.SignatureAlgorithm, x.RawTBSCertificate, x.Signature); err != nil {
		t.Fatalf("not self-signed: %v", err)
	}
}
