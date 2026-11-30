package relay

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"net"
	"net/netip"
	"slices"
	"strings"
	"sync"
	"time"
)

// loopback is where both ends meet WireGuard.
var loopback = netip.AddrFrom4([4]byte{127, 0, 0, 1})

// Client is a spoke's end of the fallback: for each hub peer on it, a UDP
// socket on 127.0.0.1 that WireGuard sends the peer's datagrams to, and a
// TLS connection to the hub that carries them. The connection is dialled
// for the first datagram, and again for the next one after it ended.
type Client struct {
	// Dial makes the TCP connection to a hub; NewClient's leaves the host
	// past the tunnel (Bypass).
	Dial func(ctx context.Context, network, addr string) (net.Conn, error)
	// Redial is how long a tunnel waits after a failed dial before a
	// datagram dials again; NewClient sets 5 s.
	Redial time.Duration
	Log    *slog.Logger

	mu      sync.Mutex
	tunnels map[string]*tunnel
}

// Route is one hub peer on the fallback.
type Route struct {
	// Peer is the hub peer's public key, and Name its name for the log.
	Peer, Name string
	// Remote is the hub's address and TCP port.
	Remote netip.AddrPort
	// WGPort is the local WireGuard's listen port: the tunnel's socket takes
	// datagrams from 127.0.0.1 on that port only, and answers there.
	WGPort uint16
}

// Tunnel is one route's state.
type Tunnel struct {
	Peer          string
	Local, Remote netip.AddrPort
	// Up is whether it has a connection to the hub now; Lost counts the
	// connections that ended without the tunnel closing them.
	Up   bool
	Lost int
}

// NewClient returns a spoke's end whose connections leave the host past
// the tunnel as b says.
func NewClient(b Bypass, log *slog.Logger) *Client {
	return &Client{Dial: b.Dialer().DialContext, Redial: 5 * time.Second, Log: log}
}

// Apply opens a tunnel for each route it has none for, and closes those of
// routes no longer asked for, whose hub or listen port changed, or whose
// socket failed. It returns each route's local endpoint by peer -- the
// peer's WireGuard endpoint while it is on the fallback -- and how many
// tunnels it opened or closed. A route it cannot open is left out and
// named in the error; the others open.
func (c *Client) Apply(routes []Route) (map[string]netip.AddrPort, int, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	want := map[string]Route{}
	var errs []error
	for _, r := range routes {
		if err := r.check(); err != nil {
			errs = append(errs, err)
			continue
		}
		want[r.Peer] = r
	}
	n := 0
	for peer, t := range c.tunnels {
		if r, ok := want[peer]; !ok || r != t.route || t.dead() {
			t.close()
			delete(c.tunnels, peer)
			n++
		}
	}
	if c.tunnels == nil {
		c.tunnels = map[string]*tunnel{}
	}
	out := map[string]netip.AddrPort{}
	for _, peer := range slices.Sorted(maps.Keys(want)) {
		t := c.tunnels[peer]
		if t == nil {
			var err error
			if t, err = c.open(want[peer]); err != nil {
				errs = append(errs, err)
				continue
			}
			c.tunnels[peer] = t
			n++
		}
		out[peer] = t.local
	}
	return out, n, errors.Join(errs...)
}

// Close closes every tunnel.
func (c *Client) Close() {
	c.mu.Lock()
	defer c.mu.Unlock()
	for peer, t := range c.tunnels {
		t.close()
		delete(c.tunnels, peer)
	}
}

// Tunnels is each tunnel's state, by peer.
func (c *Client) Tunnels() []Tunnel {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := make([]Tunnel, 0, len(c.tunnels))
	for _, t := range c.tunnels {
		t.mu.Lock()
		out = append(out, Tunnel{Peer: t.route.Peer, Local: t.local, Remote: t.route.Remote, Up: t.conn != nil, Lost: t.lost})
		t.mu.Unlock()
	}
	slices.SortFunc(out, func(a, b Tunnel) int { return strings.Compare(a.Peer, b.Peer) })
	return out
}

func (r Route) check() error {
	switch {
	case r.Peer == "":
		return fmt.Errorf("relay: route to %q names no peer key", r.Name)
	case !r.Remote.IsValid() || r.Remote.Port() == 0:
		return fmt.Errorf("relay: route to %s: no hub address and TCP port", r.Name)
	case r.WGPort == 0:
		return fmt.Errorf("relay: route to %s: no WireGuard listen port to carry datagrams for", r.Name)
	}
	return nil
}

// tunnel is one route's socket and connection.
type tunnel struct {
	route  Route
	wg     netip.AddrPort
	local  netip.AddrPort
	sock   *net.UDPConn
	dial   func(ctx context.Context, network, addr string) (net.Conn, error)
	redial time.Duration
	log    *slog.Logger
	ctx    context.Context
	cancel context.CancelFunc
	// done is closed when run ends; pumps are the fromHub goroutines.
	done  chan struct{}
	pumps sync.WaitGroup

	mu     sync.Mutex
	conn   net.Conn
	failed time.Time
	lost   int
	closed bool
}

func (c *Client) open(r Route) (*tunnel, error) {
	sock, err := net.ListenUDP("udp4", net.UDPAddrFromAddrPort(netip.AddrPortFrom(loopback, 0)))
	if err != nil {
		return nil, fmt.Errorf("relay: open a local socket for %s: %w", r.Name, err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	t := &tunnel{
		route:  r,
		wg:     netip.AddrPortFrom(loopback, r.WGPort),
		local:  netip.AddrPortFrom(loopback, uint16(sock.LocalAddr().(*net.UDPAddr).Port)),
		sock:   sock,
		dial:   c.Dial,
		redial: c.Redial,
		log:    logger(c.Log).With("peer", r.Name, "hub", r.Remote.String()),
		ctx:    ctx,
		cancel: cancel,
		done:   make(chan struct{}),
	}
	go t.run()
	t.log.Info("TCP fallback: WireGuard reaches the hub over TLS", "via", t.local.String())
	return t, nil
}

func (t *tunnel) dead() bool {
	select {
	case <-t.done:
		return true
	default:
		return false
	}
}

// close ends the tunnel and waits for its goroutines.
func (t *tunnel) close() {
	t.mu.Lock()
	t.closed = true
	conn := t.conn
	t.conn = nil
	t.mu.Unlock()
	t.cancel()
	t.sock.Close()
	if conn != nil {
		conn.Close()
	}
	<-t.done
	t.pumps.Wait()
	t.log.Info("TCP fallback: tunnel closed")
}

// run carries each datagram WireGuard sends to the socket to the hub;
// anything from another sender, or no WireGuard datagram, is dropped.
func (t *tunnel) run() {
	defer close(t.done)
	buf := make([]byte, 2+readBuf)
	for {
		n, from, err := t.sock.ReadFromUDPAddrPort(buf[2:])
		if err != nil {
			return
		}
		if !fits(n) || netip.AddrPortFrom(from.Addr().Unmap(), from.Port()) != t.wg {
			continue
		}
		conn := t.connect()
		if conn == nil {
			continue
		}
		if err := writeFrame(conn, buf, n); err != nil {
			t.drop(conn, err)
		}
	}
}

// connect returns the connection to the hub, dialling one when there is
// none; nil while the last dial failed less than redial ago, or this one
// failed. Only run calls it, so dials never overlap.
func (t *tunnel) connect() net.Conn {
	t.mu.Lock()
	if t.conn != nil || t.closed || (!t.failed.IsZero() && time.Since(t.failed) < t.redial) {
		defer t.mu.Unlock()
		return t.conn
	}
	t.mu.Unlock()
	conn, err := t.handshake()
	t.mu.Lock()
	defer t.mu.Unlock()
	switch {
	case err != nil:
		t.failed = time.Now()
		if !t.closed {
			t.log.Warn("TCP fallback: cannot reach the hub; dropping datagrams until it answers", "err", err)
		}
		return nil
	case t.closed:
		conn.Close()
		return nil
	}
	t.conn, t.failed = conn, time.Time{}
	t.pumps.Add(1)
	go t.fromHub(conn)
	t.log.Debug("TCP fallback: connected to the hub")
	return conn
}

// handshake dials the hub, speaks TLS and sends the hello.
func (t *tunnel) handshake() (net.Conn, error) {
	ctx, cancel := context.WithTimeout(t.ctx, dialTimeout)
	defer cancel()
	raw, err := t.dial(ctx, "tcp", t.route.Remote.String())
	if err != nil {
		return nil, err
	}
	c := tls.Client(raw, clientTLS())
	if err := c.HandshakeContext(ctx); err != nil {
		raw.Close()
		return nil, fmt.Errorf("TLS with %s: %w", t.route.Remote, err)
	}
	if _, err := c.Write([]byte(hello)); err != nil {
		raw.Close()
		return nil, fmt.Errorf("hello to %s: %w", t.route.Remote, err)
	}
	return c, nil
}

// fromHub hands each datagram the hub sends to WireGuard until the
// connection ends.
func (t *tunnel) fromHub(conn net.Conn) {
	defer t.pumps.Done()
	buf := make([]byte, maxDatagram)
	for {
		p, err := readFrame(conn, buf)
		if err != nil {
			t.drop(conn, err)
			return
		}
		_, _ = t.sock.WriteToUDPAddrPort(p, t.wg)
	}
}

// drop ends conn after err; an end the tunnel did not ask for counts as
// lost, and the next datagram dials again.
func (t *tunnel) drop(conn net.Conn, err error) {
	conn.Close()
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.conn != conn {
		return
	}
	t.conn = nil
	t.lost++
	t.log.Info("TCP fallback: connection to the hub ended", "err", err)
}
