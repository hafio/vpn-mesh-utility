// Package ctrldial dials the agent's control plane (amendment A62). In exit
// mode every packet of the host, DNS lookups included, goes through the
// tunnel to the exit hub, so a dead exit would cut the agent off from the
// only thing that can turn the exit off. The connection therefore goes past
// the tunnel, and when the name does not lead there the addresses the
// control plane was last reached at are tried. TLS is done above this
// package by http.Transport with the URL's name, so a stale remembered
// address cannot pass for the control plane.
package ctrldial

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"net"
	"net/netip"
	"os"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// How many addresses are remembered, and how long each step may take, so
// that a dead DNS leaves a request time to try the remembered addresses.
const (
	maxKept       = 4
	nameTimeout   = 5 * time.Second
	addrTimeout   = 3 * time.Second
	lookupTimeout = 3 * time.Second
)

// Options of a Dialer.
type Options struct {
	// Host is the control plane's host name or address, without a port.
	Host string
	// Dial dials past the tunnel. Plain is used instead, from then on,
	// when the host refuses Dial's socket option (no CAP_NET_ADMIN). Both
	// have the signature of net.Dialer.DialContext.
	Dial, Plain func(ctx context.Context, network, addr string) (net.Conn, error)
	// Lookup resolves Host; nil asks net.DefaultResolver.
	Lookup func(ctx context.Context, host string) ([]netip.Addr, error)
	// Known are the addresses remembered from an earlier run.
	Known []netip.Addr
	// Keep is told when the remembered addresses change, to write them to
	// the data dir; nil keeps them in memory only.
	Keep func([]netip.Addr)
	// Log may be nil, which discards.
	Log *slog.Logger
}

// Dialer dials the control plane. It is safe for concurrent use.
type Dialer struct {
	host    string
	literal netip.Addr
	dial    func(ctx context.Context, network, addr string) (net.Conn, error)
	plain   func(ctx context.Context, network, addr string) (net.Conn, error)
	lookup  func(ctx context.Context, host string) ([]netip.Addr, error)
	keep    func([]netip.Addr)
	log     *slog.Logger

	plainOnly atomic.Bool

	// saving is held from a change until Keep has it, so that of two
	// changes the older list is never written last. mu guards addrs alone
	// and is never held across a dial or Keep.
	saving sync.Mutex
	mu     sync.Mutex
	addrs  []netip.Addr
}

// New returns a Dialer for o.Host.
func New(o Options) *Dialer {
	d := &Dialer{host: o.Host, dial: o.Dial, plain: o.Plain, lookup: o.Lookup, keep: o.Keep, log: o.Log}
	if d.lookup == nil {
		d.lookup = func(ctx context.Context, host string) ([]netip.Addr, error) {
			return net.DefaultResolver.LookupNetIP(ctx, "ip", host)
		}
	}
	if d.log == nil {
		d.log = slog.New(slog.DiscardHandler)
	}
	if a, err := netip.ParseAddr(o.Host); err == nil {
		d.literal = a.Unmap()
	} else {
		d.addrs = usable(o.Known)
	}
	return d
}

// DialContext dials addr (host:port, as http.Transport passes it). Another
// host than the control plane's (a proxy, say) is dialled plainly and not
// remembered.
func (d *Dialer) DialContext(ctx context.Context, network, addr string) (net.Conn, error) {
	host, port, err := net.SplitHostPort(addr)
	if err != nil || !sameHost(host, d.host) {
		return d.plain(ctx, network, addr)
	}
	known := d.remembered()
	// The name goes first, so that Go's happy eyeballs still work. The
	// time limit ends with this call, which leaves a connection made within
	// it open: net.Dialer minds its context only while it dials.
	first := ctx
	if len(known) > 0 {
		var cancel context.CancelFunc
		first, cancel = context.WithTimeout(ctx, nameTimeout)
		defer cancel()
	}
	conn, err := d.try(first, network, addr)
	if err == nil {
		d.reached(conn)
		return conn, nil
	}
	for _, a := range known {
		if ctx.Err() != nil {
			break
		}
		each, cancel := context.WithTimeout(ctx, addrTimeout)
		conn, aerr := d.try(each, network, net.JoinHostPort(a.String(), port))
		cancel()
		if aerr == nil {
			d.log.Debug("reached the control plane at a remembered address", "addr", a, "err", err)
			d.reached(conn)
			return conn, nil
		}
		d.log.Debug("a remembered address of the control plane did not answer", "addr", a, "err", aerr)
	}
	if len(known) == 0 {
		return nil, fmt.Errorf("reach the control plane %s: %w (no earlier address of it to try; check DNS and this host's network)", d.host, err)
	}
	return nil, fmt.Errorf("reach the control plane %s: %w; its remembered addresses were tried too and none answered (check the control plane and this host's network)", d.host, err)
}

// Addrs are the addresses the control plane was last reached at, the most
// recent first; for a Host that is an IP literal, that address.
func (d *Dialer) Addrs() []netip.Addr {
	if d.literal.IsValid() {
		return []netip.Addr{d.literal}
	}
	return d.remembered()
}

// Learn looks the control plane up once when no address of it is remembered
// yet, so that there is one before the tunnel takes DNS away. It is best
// effort: a failure is logged and the next dial that succeeds remembers.
func (d *Dialer) Learn(ctx context.Context) {
	if d.literal.IsValid() || len(d.remembered()) > 0 {
		return
	}
	ctx, cancel := context.WithTimeout(ctx, lookupTimeout)
	defer cancel()
	found, err := d.lookup(ctx, d.host)
	if err != nil {
		d.log.Debug("the control plane's address is not known yet", "host", d.host, "err", err)
		return
	}
	d.update(func(cur []netip.Addr) []netip.Addr {
		if len(cur) > 0 { // a dial got there first
			return cur
		}
		return usable(found)
	})
}

// try dials past the tunnel, or plainly once the host has refused that.
func (d *Dialer) try(ctx context.Context, network, addr string) (net.Conn, error) {
	if !d.plainOnly.Load() {
		conn, err := d.dial(ctx, network, addr)
		if err == nil || !refused(err) {
			return conn, err
		}
		if d.plainOnly.CompareAndSwap(false, true) {
			d.log.Warn("this host refuses to take the control plane's connection past the tunnel, so exit mode may cut the agent off from it; give the agent CAP_NET_ADMIN", "err", err)
		}
	}
	return d.plain(ctx, network, addr)
}

// reached moves the address conn goes to to the front.
func (d *Dialer) reached(conn net.Conn) {
	if d.literal.IsValid() {
		return
	}
	ap, err := netip.ParseAddrPort(conn.RemoteAddr().String())
	if err != nil {
		d.log.Debug("the control plane's address is not remembered", "err", err)
		return
	}
	d.update(func(cur []netip.Addr) []netip.Addr {
		return usable(append([]netip.Addr{ap.Addr()}, cur...))
	})
}

// update replaces the remembered addresses with what change makes of them
// and tells Keep when that differs, in order too.
func (d *Dialer) update(change func([]netip.Addr) []netip.Addr) {
	d.saving.Lock()
	defer d.saving.Unlock()
	d.mu.Lock()
	next := change(d.addrs)
	changed := !slices.Equal(next, d.addrs)
	d.addrs = next
	d.mu.Unlock()
	if changed && d.keep != nil {
		d.keep(slices.Clone(next))
	}
}

func (d *Dialer) remembered() []netip.Addr {
	d.mu.Lock()
	defer d.mu.Unlock()
	return slices.Clone(d.addrs)
}

// usable is addrs unmapped, without invalid, zoned or repeated ones, cut to
// maxKept.
func usable(addrs []netip.Addr) []netip.Addr {
	var out []netip.Addr
	for _, a := range addrs {
		a = a.Unmap()
		if !a.IsValid() || a.Zone() != "" || slices.Contains(out, a) {
			continue
		}
		if out = append(out, a); len(out) == maxKept {
			break
		}
	}
	return out
}

// refused says whether err is the host refusing Dial's socket option. A
// connect that fails with the same errno (a local firewall rule) is not:
// a plain dial would not get past that either.
func refused(err error) bool {
	var call *os.SyscallError
	if errors.As(err, &call) && call.Syscall == "connect" {
		return false
	}
	return errors.Is(err, fs.ErrPermission)
}

func sameHost(a, b string) bool {
	return strings.EqualFold(strings.TrimSuffix(a, "."), strings.TrimSuffix(b, "."))
}
