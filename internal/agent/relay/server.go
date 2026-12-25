package relay

import (
	"crypto/tls"
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"net"
	"net/netip"
	"strconv"
	"sync"
	"time"
)

// Server is a hub's end of the fallback: it takes TLS on the server's TCP
// port and hands each connection's datagrams to WireGuard.
type Server struct {
	// Host is the address it listens on; "" (New) is every address of the
	// host, of either family.
	Host string
	// MaxConns, Handshake and Idle bound the connections: at most MaxConns
	// at once (more are closed at once), the TLS handshake and the hello
	// within Handshake, and no more than Idle without a frame from the
	// spoke. New sets 256, 10 s and 3 min.
	MaxConns  int
	Handshake time.Duration
	Idle      time.Duration
	Log       *slog.Logger

	mu   sync.Mutex
	l    *listener
	cert *tls.Certificate
}

// ServerWant is what one apply asks of the hub's end.
type ServerWant struct {
	// Port is the TCP port it takes TLS on; 0 stops it.
	Port uint16
	// Target is WireGuard's UDP address: 127.0.0.1 and its listen port.
	Target netip.AddrPort
}

// acceptRetryMax is the longest the listener waits after an Accept that
// failed.
const acceptRetryMax = time.Second

// NewServer returns a hub's end with the limits of amendment A57.
func NewServer(log *slog.Logger) *Server {
	return &Server{MaxConns: 256, Handshake: 10 * time.Second, Idle: 3 * time.Minute, Log: log}
}

// listener is one Apply's listener and the connections it took.
type listener struct {
	ln        net.Listener
	want      ServerWant
	tls       *tls.Config
	max       int
	handshake time.Duration
	idle      time.Duration
	log       *slog.Logger
	stop      chan struct{} // closed when the listener is to stop
	done      chan struct{} // closed when the accept loop ends

	mu    sync.Mutex
	conns map[net.Conn]bool
	// spokes is where each spoke is, by its socket's address (Spokes).
	spokes  map[netip.AddrPort]netip.AddrPort
	full    bool
	stopped bool
	wg      sync.WaitGroup
}

// Addr is where the hub takes TLS; zero while it does not.
func (s *Server) Addr() netip.AddrPort {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.l == nil {
		return netip.AddrPort{}
	}
	a, _ := netip.ParseAddrPort(s.l.ln.Addr().String())
	return a
}

// Spokes is where each connected spoke is, its TCP address, by the
// address of the socket that hands its datagrams to WireGuard: the
// endpoint WireGuard has for the spoke.
func (s *Server) Spokes() map[netip.AddrPort]netip.AddrPort {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := map[netip.AddrPort]netip.AddrPort{}
	if s.l != nil {
		s.l.mu.Lock()
		maps.Copy(out, s.l.spokes)
		s.l.mu.Unlock()
	}
	return out
}

// Apply makes the listener match w and returns how many changes it made.
// A change of port or target closes the connections it has (their spokes
// dial again); a listener that stopped by itself is started again. Like
// every apply step it changes only what differs.
func (s *Server) Apply(w ServerWant) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.l != nil && !s.l.dead() && s.l.want == w {
		return 0, nil
	}
	n := s.stopLocked()
	if w.Port == 0 {
		return n, nil
	}
	if !w.Target.IsValid() || w.Target.Port() == 0 {
		return n, fmt.Errorf("relay: TCP port %d has no WireGuard port to hand datagrams to (%s)", w.Port, w.Target)
	}
	if s.cert == nil {
		c, err := certificate(time.Now())
		if err != nil {
			return n, err
		}
		s.cert = &c
	}
	addr := net.JoinHostPort(s.Host, strconv.Itoa(int(w.Port)))
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return n, fmt.Errorf("relay: take TLS on %s: %w (is another program using TCP port %d?)", addr, err, w.Port)
	}
	s.l = &listener{
		ln:        ln,
		want:      w,
		tls:       &tls.Config{Certificates: []tls.Certificate{*s.cert}, MinVersion: tls.VersionTLS13},
		max:       s.MaxConns,
		handshake: s.Handshake,
		idle:      s.Idle,
		log:       logger(s.Log),
		stop:      make(chan struct{}),
		done:      make(chan struct{}),
		conns:     map[net.Conn]bool{},
		spokes:    map[netip.AddrPort]netip.AddrPort{},
	}
	go s.l.accept()
	s.l.log.Info("TCP fallback taking TLS", "addr", ln.Addr().String(), "wireguard", w.Target.String())
	return n + 1, nil
}

// Close stops the listener and closes every connection.
func (s *Server) Close() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.stopLocked()
}

// stopLocked stops the listener, closes its connections and waits for
// their goroutines; the caller holds mu.
func (s *Server) stopLocked() int {
	l := s.l
	if l == nil {
		return 0
	}
	s.l = nil
	l.mu.Lock()
	l.stopped = true
	for c := range l.conns {
		c.Close()
	}
	l.mu.Unlock()
	close(l.stop)
	l.ln.Close()
	<-l.done
	l.wg.Wait()
	l.log.Info("TCP fallback stopped", "addr", l.ln.Addr().String())
	return 1
}

// unmapped is a with an IPv4 address in its own form, as WireGuard shows
// it, not mapped into IPv6.
func unmapped(a netip.AddrPort) netip.AddrPort { return netip.AddrPortFrom(a.Addr().Unmap(), a.Port()) }

func (l *listener) dead() bool {
	select {
	case <-l.done:
		return true
	default:
		return false
	}
}

// accept takes connections until the listener is closed. Another error (too
// many open files, say) passes, so it tries again, as net/http does: after 5
// ms, then twice as long each time, acceptRetryMax at most, or not at all
// when the listener is stopped meanwhile. Only the first failure of a run is
// logged.
func (l *listener) accept() {
	defer close(l.done)
	var wait time.Duration
	for {
		c, err := l.ln.Accept()
		if err != nil {
			if errors.Is(err, net.ErrClosed) {
				return
			}
			if wait == 0 {
				l.log.Error("TCP fallback cannot take a connection; trying again until it can", "addr", l.ln.Addr().String(), "err", err)
			}
			wait = min(max(2*wait, 5*time.Millisecond), acceptRetryMax)
			select {
			case <-l.stop:
				return
			case <-time.After(wait):
			}
			continue
		}
		wait = 0
		if l.track(c) {
			go l.serve(c)
		}
	}
}

// track counts c in, or closes it when the listener is full or stopping.
func (l *listener) track(c net.Conn) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.stopped || len(l.conns) >= l.max {
		if !l.stopped && !l.full {
			l.log.Warn("TCP fallback refusing connections: too many open", "max", l.max)
		}
		l.full = !l.stopped
		c.Close()
		return false
	}
	l.full = false
	l.conns[c] = true
	l.wg.Add(1)
	return true
}

func (l *listener) untrack(c net.Conn) {
	c.Close()
	l.mu.Lock()
	delete(l.conns, c)
	l.mu.Unlock()
	l.wg.Done()
}

// serve carries one spoke's connection: the TLS handshake and the hello
// within the handshake limit, then datagrams both ways until either side
// ends or no frame came from the spoke for the idle limit.
func (l *listener) serve(raw net.Conn) {
	defer l.untrack(raw)
	from := raw.RemoteAddr().String()
	_ = raw.SetDeadline(time.Now().Add(l.handshake))
	c := tls.Server(raw, l.tls)
	if err := c.Handshake(); err != nil {
		l.log.Debug("TCP fallback: no TLS handshake", "from", from, "err", err)
		return
	}
	if err := readHello(c); err != nil {
		l.log.Debug("TCP fallback: no hello", "from", from, "err", err)
		return
	}
	u, err := net.DialUDP("udp", nil, net.UDPAddrFromAddrPort(l.want.Target))
	if err != nil {
		l.log.Warn("TCP fallback: cannot reach WireGuard", "wireguard", l.want.Target.String(), "err", err)
		return
	}
	_ = raw.SetDeadline(time.Time{})
	via, spoke := unmapped(u.LocalAddr().(*net.UDPAddr).AddrPort()), unmapped(raw.RemoteAddr().(*net.TCPAddr).AddrPort())
	l.mu.Lock()
	l.spokes[via] = spoke
	l.mu.Unlock()
	defer func() {
		l.mu.Lock()
		delete(l.spokes, via)
		l.mu.Unlock()
	}()
	l.log.Debug("TCP fallback: spoke connected", "from", from, "via", via.String())
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		buf := make([]byte, 2+readBuf)
		for {
			n, err := u.Read(buf[2:])
			if err != nil {
				break
			}
			if fits(n) && writeFrame(c, buf, n) != nil {
				break
			}
		}
		raw.Close()
	}()
	buf := make([]byte, maxDatagram)
	for {
		_ = raw.SetReadDeadline(time.Now().Add(l.idle))
		p, err := readFrame(c, buf)
		if err != nil {
			l.log.Debug("TCP fallback: spoke gone", "from", from, "err", err)
			break
		}
		if _, err := u.Write(p); err != nil {
			break
		}
	}
	u.Close()
	raw.Close() // unblocks a write to a spoke that stopped reading
	wg.Wait()
}
