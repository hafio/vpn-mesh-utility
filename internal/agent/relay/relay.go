// Package relay is the TCP fallback (amendment A57): WireGuard's datagrams
// carried over TLS on a TCP port a server offers, for spokes on networks
// that drop WireGuard over UDP.
//
// The hub's Server takes TLS on the port and hands each connection's
// datagrams to its own WireGuard on 127.0.0.1, from a UDP socket of the
// connection's own, so WireGuard roams the spoke to that socket and
// answers there. The spoke's Client gives each hub peer on the fallback a
// UDP socket on 127.0.0.1, which is the peer's endpoint while it is there,
// and carries what WireGuard sends to it over TLS to the hub.
//
// On the stream a connection starts with the spoke's 4-byte hello ("mwg"
// and the framing's version); then each datagram is a frame: its length as
// 2 bytes big-endian, then the datagram. A bad hello, or a frame shorter
// than WireGuard's smallest message or longer than its largest, closes the
// connection before anything reaches WireGuard.
//
// TLS is camouflage, not security: the certificate is self-signed, made
// when the Server first listens, and the Client does not check it.
// WireGuard authenticates and encrypts both ends inside, so whoever
// intercepts the TLS sees what a UDP observer sees without it.
package relay

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"time"

	"github.com/hafio/vpn-mesh-utility/internal/proto"
)

// hello is the first thing a spoke sends on a connection.
const hello = "mwg\x01"

const (
	// minDatagram is WireGuard's smallest message (a keepalive: its 16-byte
	// header and 16-byte tag) and maxDatagram its largest (a packet of the
	// largest MTU a node may have, plus the same 32 bytes).
	minDatagram = 32
	maxDatagram = proto.MaxMTU + 32
	// readBuf holds any UDP datagram, so an oversized one is seen whole
	// and dropped rather than cut short.
	readBuf = 1 << 16
	// dialTimeout bounds a spoke's dial and TLS handshake.
	dialTimeout = 10 * time.Second
)

// errProtocol is a stream that does not speak the fallback's framing.
var errProtocol = errors.New("not the TCP fallback's framing")

// fits reports whether n bytes can be a WireGuard datagram.
func fits(n int) bool { return n >= minDatagram && n <= maxDatagram }

// writeFrame sends the n-byte datagram at buf[2:] as one frame, in one
// write so it is one TLS record.
func writeFrame(w io.Writer, buf []byte, n int) error {
	binary.BigEndian.PutUint16(buf, uint16(n))
	_, err := w.Write(buf[:2+n])
	return err
}

// readFrame reads one frame into buf (at least maxDatagram long) and
// returns its datagram.
func readFrame(r io.Reader, buf []byte) ([]byte, error) {
	var hdr [2]byte
	if _, err := io.ReadFull(r, hdr[:]); err != nil {
		return nil, err
	}
	n := int(binary.BigEndian.Uint16(hdr[:]))
	if !fits(n) {
		return nil, fmt.Errorf("a %d-byte frame: %w", n, errProtocol)
	}
	if _, err := io.ReadFull(r, buf[:n]); err != nil {
		return nil, err
	}
	return buf[:n], nil
}

// readHello reads the spoke's hello.
func readHello(r io.Reader) error {
	var h [4]byte
	if _, err := io.ReadFull(r, h[:]); err != nil {
		return err
	}
	if string(h[:]) != hello {
		return fmt.Errorf("hello %x: %w", h[:], errProtocol)
	}
	return nil
}

// certificate makes the Server's self-signed certificate: a P-256 key that
// lives as long as the process, and nothing in it that names the mesh.
func certificate(now time.Time) (tls.Certificate, error) {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return tls.Certificate{}, fmt.Errorf("relay: make the TLS key: %w", err)
	}
	tmpl := &x509.Certificate{
		Subject:     pkix.Name{CommonName: "localhost"},
		NotBefore:   now.Add(-time.Hour),
		NotAfter:    now.AddDate(1, 0, 0),
		KeyUsage:    x509.KeyUsageDigitalSignature,
		ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		return tls.Certificate{}, fmt.Errorf("relay: make the TLS certificate: %w", err)
	}
	return tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key}, nil
}

// clientTLS checks nothing of the hub's certificate (see the package
// comment): WireGuard inside authenticates the hub.
func clientTLS() *tls.Config {
	return &tls.Config{MinVersion: tls.VersionTLS13, InsecureSkipVerify: true}
}

func logger(l *slog.Logger) *slog.Logger {
	if l == nil {
		return slog.New(slog.DiscardHandler)
	}
	return l
}
