package wg

import (
	"bytes"
	"errors"
	"fmt"
	"log/slog"
	"net/netip"
	"slices"
	"strings"
	"testing"

	"github.com/hafio/vpn-mesh-utility/internal/agent/exitmode"
	"github.com/hafio/vpn-mesh-utility/internal/proto"
)

// The interfaces (LUIDs) of the fake host: its two networks and slot 0's
// adapter; slot s's is s above it. An interface's index is its LUID + 10.
const (
	wifi     = uint64(7)
	hotspot  = uint64(8)
	tunnelIf = uint64(90)
)

// exitHubs are the addresses the tests keep direct routes to.
var exitHubs = []netip.Addr{netip.MustParseAddr("203.0.113.7"), netip.MustParseAddr("2001:db8::7")}

// turnOn is what turning exit mode on does on newSplitExit's host, in
// order.
var turnOn = []string{
	"add 203.0.113.7/32 if 7 via 192.168.1.1 metric 20100",
	"add 2001:db8::7/128 if 7 via fe80::1 metric 20100",
	"bind4 17 drop false",
	"bind6 17 drop false",
	"watch",
	"add 0.0.0.0/1 if 90 via 0.0.0.0 metric 0",
	"add 128.0.0.0/1 if 90 via 0.0.0.0 metric 0",
	"add ::/1 if 90 via :: metric 0",
	"add 8000::/1 if 90 via :: metric 0",
}

// turnOff is what turning it off again does.
var turnOff = []string{
	"del 0.0.0.0/1 if 90 via 0.0.0.0 metric 0",
	"del 128.0.0.0/1 if 90 via 0.0.0.0 metric 0",
	"del ::/1 if 90 via :: metric 0",
	"del 8000::/1 if 90 via :: metric 0",
	"unwatch",
	"bind4 0 drop false",
	"bind6 0 drop false",
	"del 203.0.113.7/32 if 7 via 192.168.1.1 metric 20100",
	"del 2001:db8::7/128 if 7 via fe80::1 metric 20100",
}

// exitChanges is how many changes turning exit mode on, or off, counts: the
// two direct routes, the sockets and the four split default routes.
const exitChanges = 7

var errHost = errors.New("the host refused")

// fakeNet is a Windows host as splitExit sees it, exitHost and exitSocket
// in one: its route table, and every change made to it in order.
type fakeNet struct {
	rows  []tableRoute
	calls []string
	// fail makes the calls that start with a key return its error, and
	// "list IPv4" or "list IPv6" the reading of that family.
	fail map[string]error
	// notify is the watch's callback, nil while nothing watches.
	notify func()
}

// call notes a change, or fails it and notes nothing.
func (f *fakeNet) call(format string, args ...any) error {
	c := fmt.Sprintf(format, args...)
	for prefix, err := range f.fail {
		if strings.HasPrefix(c, prefix) {
			return err
		}
	}
	f.calls = append(f.calls, c)
	return nil
}

func (f *fakeNet) Routes(family exitmode.Family) ([]tableRoute, error) {
	if err := f.fail["list "+family.String()]; err != nil {
		return nil, err
	}
	var out []tableRoute
	for _, r := range f.rows {
		if r.Prefix.Addr().Is4() == (family == exitmode.IPv4) {
			out = append(out, r)
		}
	}
	return out, nil
}

func (f *fakeNet) AddRoute(r exitmode.HostRoute) error {
	if err := f.call("add %s if %d via %s metric %d", r.Prefix, r.Iface, r.NextHop, r.Metric); err != nil {
		return err
	}
	row := tableRoute{HostRoute: r}
	for _, o := range f.rows {
		if o.Iface == r.Iface {
			row.Index, row.Slot, row.IfMetric, row.Tunnel = o.Index, o.Slot, o.IfMetric, o.Tunnel
			break
		}
	}
	f.rows = append(f.rows, row)
	return nil
}

func (f *fakeNet) DelRoute(r exitmode.HostRoute) error {
	if err := f.call("del %s if %d via %s metric %d", r.Prefix, r.Iface, r.NextHop, r.Metric); err != nil {
		return err
	}
	i := slices.IndexFunc(f.rows, func(o tableRoute) bool {
		return o.Prefix == r.Prefix && o.Iface == r.Iface && o.NextHop == r.NextHop
	})
	if i < 0 {
		return errRouteGone
	}
	f.rows = slices.Delete(f.rows, i, i+1)
	return nil
}

func (f *fakeNet) Watch(moved func()) (func(), error) {
	if err := f.call("watch"); err != nil {
		return nil, err
	}
	f.notify = moved
	return func() {
		_ = f.call("unwatch")
		f.notify = nil
	}, nil
}

func (f *fakeNet) BindSocketToInterface4(index uint32, blackhole bool) error {
	return f.call("bind4 %d drop %t", index, blackhole)
}

func (f *fakeNet) BindSocketToInterface6(index uint32, blackhole bool) error {
	return f.call("bind6 %d drop %t", index, blackhole)
}

// setDefaults replaces the host's default routes: it moved to another
// network, or to none.
func (f *fakeNet) setDefaults(rows ...tableRoute) {
	f.rows = slices.DeleteFunc(f.rows, func(r tableRoute) bool { return r.Prefix.Bits() == 0 })
	f.rows = append(f.rows, rows...)
}

// closeAdapter is slot 0's adapter closing, which takes its routes along.
func (f *fakeNet) closeAdapter() {
	_ = f.call("close adapter")
	f.rows = slices.DeleteFunc(f.rows, func(r tableRoute) bool { return r.Iface == tunnelIf })
}

// wantCalls checks the changes made since it was last asked.
func (f *fakeNet) wantCalls(t *testing.T, when string, want ...string) {
	t.Helper()
	got := f.calls
	f.calls = nil
	if !slices.Equal(got, want) {
		t.Fatalf("%s: calls\n  %s\nwant\n  %s", when, strings.Join(got, "\n  "), strings.Join(want, "\n  "))
	}
}

// hostRow is a route on a connected physical interface.
func hostRow(prefix string, iface uint64, hop string) tableRoute {
	var r tableRoute
	r.Prefix, r.Iface, r.NextHop = netip.MustParsePrefix(prefix), iface, netip.MustParseAddr(hop)
	r.Index, r.IfMetric = uint32(iface)+10, 25
	return r
}

// meshRow is an on-link route on slot s's adapter.
func meshRow(prefix string, s proto.Slot) tableRoute {
	r := hostRow(prefix, tunnelIf+uint64(s), unspecified(netip.MustParsePrefix(prefix)).String())
	r.IfMetric, r.Tunnel, r.Slot = 5, true, s
	return r
}

func down(r tableRoute) tableRoute {
	r.Down = true
	return r
}

// newSplitExit is exit mode, off, on a laptop on its Wi-Fi with both
// families, whose wg0 is open.
func newSplitExit() (*splitExit, *fakeNet, *bytes.Buffer) {
	f := &fakeNet{rows: []tableRoute{
		hostRow("0.0.0.0/0", wifi, "192.168.1.1"),
		hostRow("::/0", wifi, "fe80::1"),
		meshRow("10.77.1.1/32", 0),
	}}
	var logs bytes.Buffer
	x := &splitExit{log: slog.New(slog.NewTextHandler(&logs, nil)), host: f}
	x.open("wg0", tunnelIf, f)
	return x, f, &logs
}

// onSplitExit is newSplitExit with exit mode on.
func onSplitExit(t *testing.T) (*splitExit, *fakeNet, *bytes.Buffer) {
	t.Helper()
	x, f, logs := newSplitExit()
	wantSet(t, x, true, exitChanges)
	f.calls = nil
	return x, f, logs
}

// wantSet turns wg0's exit mode on or off, which must make n changes.
func wantSet(t *testing.T, x *splitExit, on bool, n int) {
	t.Helper()
	if got, err := x.set("wg0", on, exitHubs); err != nil || got != n {
		t.Fatalf("set(on %t) = %d, %v; want %d", on, got, err, n)
	}
}

// The order that keeps the tunnel's packets from looping (amendment A62):
// on, the direct routes and the bound sockets come before the split default
// routes; off, the split default routes go first. A repeat does nothing,
// and off leaves the host's table as it was.
func TestSplitExitOnAndOff(t *testing.T) {
	x, f, _ := newSplitExit()
	before := slices.Clone(f.rows)
	wantSet(t, x, true, exitChanges)
	f.wantCalls(t, "on", turnOn...)
	wantSet(t, x, true, 0)
	f.wantCalls(t, "on again")
	wantSet(t, x, false, exitChanges)
	f.wantCalls(t, "off", turnOff...)
	if !slices.Equal(f.rows, before) || f.notify != nil {
		t.Fatalf("off left the table %+v, want %+v, and a watch %t", f.rows, before, f.notify != nil)
	}
	wantSet(t, x, false, 0)
	f.wantCalls(t, "off again")
}

// A step that fails stops turning exit mode on there, so the split default
// routes never go in without what must come before them. The next try
// finishes it, and closing the adapter instead leaves no direct route.
func TestSplitExitOnStopsAtTheFailingStep(t *testing.T) {
	for _, tc := range []struct {
		fail string
		n    int
		done []string
		err  string
	}{
		{"list IPv4", 0, nil, "list IPv4 routes"},
		{"list IPv6", 0, nil, "list IPv6 routes"},
		{"add 203.0.113.7/32", 0, nil, "add the direct route 203.0.113.7/32 via 192.168.1.1"},
		{"add 2001:db8::7/128", 1, turnOn[:1], "add the direct route 2001:db8::7/128 via fe80::1"},
		{"bind4 17", 2, turnOn[:2], "bind the tunnel's socket to interface 17"},
		{"watch", 2, slices.Concat(turnOn[:4], turnOff[5:7]), "watch the default route"},
		{"add 0.0.0.0/1", 3, turnOn[:5], "add route 0.0.0.0/1 via wg0"},
		{"add 8000::/1", 6, turnOn[:8], "add route 8000::/1 via wg0"},
	} {
		t.Run(tc.fail, func(t *testing.T) {
			for _, repair := range []bool{true, false} {
				x, f, _ := newSplitExit()
				before := slices.Clone(f.rows)
				f.fail = map[string]error{tc.fail: errHost}
				n, err := x.set("wg0", true, exitHubs)
				if n != tc.n || !errors.Is(err, errHost) || !strings.Contains(err.Error(), tc.err) {
					t.Fatalf("on = %d, %v; want %d and %q", n, err, tc.n, tc.err)
				}
				f.wantCalls(t, "the failed turn-on", tc.done...)
				f.fail = nil
				if repair {
					wantSet(t, x, true, exitChanges-n)
					wantSet(t, x, false, exitChanges)
				} else {
					x.close(f.closeAdapter)
					before = slices.DeleteFunc(before, func(r tableRoute) bool { return r.Iface == tunnelIf })
				}
				if !slices.Equal(f.rows, before) || f.notify != nil {
					t.Fatalf("repair %t: left the table %+v, want %+v, and a watch %t", repair, f.rows, before, f.notify != nil)
				}
			}
		})
	}
}

// A step that fails while exit mode goes off keeps what comes after it: the
// sockets stay held while a split default route is left, and the direct
// routes while the sockets may be. The next try finishes it. Once the split
// default routes are gone exit mode is off, and the failure is logged, not
// returned: as an error the agent would put the exit back (amendment A66).
func TestSplitExitOffStopsAtTheFailingStep(t *testing.T) {
	for _, tc := range []struct {
		fail string
		n    int
		done []string
		held bool
		err  string
	}{
		{"list IPv6", 0, nil, true, "list IPv6 routes"},
		{"del 128.0.0.0/1", 1, turnOff[:1], true, "remove route 128.0.0.0/1 via wg0"},
		{"bind4 0", 4, slices.Concat(turnOff[:5], turnOff[6:7]), false, "release the tunnel's socket"},
		{"bind6 0", 4, turnOff[:6], false, "release the tunnel's socket"},
		{"del 203.0.113.7/32", 5, turnOff[:7], false, "remove the direct route 203.0.113.7/32 via 192.168.1.1"},
	} {
		t.Run(tc.fail, func(t *testing.T) {
			x, f, logs := newSplitExit()
			before := slices.Clone(f.rows)
			wantSet(t, x, true, exitChanges)
			f.calls = nil
			f.fail = map[string]error{tc.fail: errHost}
			n, err := x.set("wg0", false, nil)
			said := logs.String()
			if tc.held {
				said = fmt.Sprint(err)
			}
			if n != tc.n || errors.Is(err, errHost) != tc.held || !strings.Contains(said, tc.err) {
				t.Fatalf("off = %d, %v; want %d, an error %t and %q; logs:\n%s", n, err, tc.n, tc.held, tc.err, logs)
			}
			f.wantCalls(t, "the failed turn-off", tc.done...)
			if (f.notify != nil) != tc.held {
				t.Fatalf("the sockets are held %t, want %t", f.notify != nil, tc.held)
			}
			f.fail = nil
			wantSet(t, x, false, exitChanges-n)
			if !slices.Equal(f.rows, before) {
				t.Fatalf("left the table %+v, want %+v", f.rows, before)
			}
		})
	}
}

// A direct route that turns up, or goes, between reading the table and
// changing it is no failure and no change.
func TestSplitExitDirectRouteRaces(t *testing.T) {
	x, f, _ := newSplitExit()
	f.fail = map[string]error{"add 203.0.113.7/32": fmt.Errorf("%w: %w", errRouteExists, errHost)}
	wantSet(t, x, true, exitChanges-1)
	f.wantCalls(t, "on", turnOn[1:]...)

	x, f, _ = onSplitExit(t)
	f.fail = map[string]error{"del 203.0.113.7/32": fmt.Errorf("%w: %w", errRouteGone, errHost)}
	wantSet(t, x, false, exitChanges-1)
	f.wantCalls(t, "off", slices.Concat(turnOff[:7], turnOff[8:])...)
}

// While exit mode is on, a change of the host's default route moves the
// direct routes and the sockets; with no default route the IPv4 packets
// are dropped, not looped, until there is one again.
func TestSplitExitFollowsTheNetwork(t *testing.T) {
	x, f, logs := onSplitExit(t)

	f.setDefaults(hostRow("0.0.0.0/0", wifi, "10.0.0.1"), hostRow("::/0", wifi, "fe80::1"))
	f.notify()
	f.wantCalls(t, "a new gateway on the same interface",
		"add 203.0.113.7/32 if 7 via 10.0.0.1 metric 20100",
		"del 203.0.113.7/32 if 7 via 192.168.1.1 metric 20100")

	f.setDefaults(hostRow("0.0.0.0/0", hotspot, "172.20.10.1"))
	f.notify()
	f.wantCalls(t, "another interface, without IPv6",
		"add 203.0.113.7/32 if 8 via 172.20.10.1 metric 20100",
		"del 203.0.113.7/32 if 7 via 10.0.0.1 metric 20100",
		"bind4 18 drop false",
		"bind6 0 drop true")

	f.setDefaults()
	f.notify()
	f.wantCalls(t, "no default route", "bind4 0 drop true")
	f.notify()
	f.wantCalls(t, "still none")
	if n := strings.Count(logs.String(), "the tunnel waits for one"); n != 1 {
		t.Fatalf("no default route was logged %d times:\n%s", n, logs)
	}

	f.setDefaults(hostRow("0.0.0.0/0", wifi, "192.168.1.1"), hostRow("::/0", wifi, "fe80::1"))
	f.notify()
	f.wantCalls(t, "back on the Wi-Fi",
		"add 203.0.113.7/32 if 7 via 192.168.1.1 metric 20100",
		"del 203.0.113.7/32 if 8 via 172.20.10.1 metric 20100",
		"bind4 17 drop false",
		"bind6 17 drop false")

	// A notice that was under way when exit mode went off changes nothing.
	late := f.notify
	wantSet(t, x, false, exitChanges)
	f.wantCalls(t, "off", turnOff...)
	f.setDefaults(hostRow("0.0.0.0/0", hotspot, "172.20.10.1"))
	late()
	f.wantCalls(t, "a late notice")
}

// What fails while following the network is logged, and does not keep the
// sockets from following when only the direct routes could not.
func TestSplitExitLogsWhatCannotFollow(t *testing.T) {
	_, f, logs := onSplitExit(t)
	f.setDefaults(hostRow("0.0.0.0/0", hotspot, "172.20.10.1"))
	f.fail = map[string]error{"add 203.0.113.7/32": errHost}
	f.notify()
	f.wantCalls(t, "a direct route that fails", "bind4 18 drop false", "bind6 0 drop true")
	if !strings.Contains(logs.String(), "could not move the direct routes") {
		t.Fatalf("logs:\n%s", logs)
	}
	f.setDefaults()
	f.fail = map[string]error{"bind4 0 drop true": errHost}
	f.notify()
	f.wantCalls(t, "a socket that cannot be stopped")
	if !strings.Contains(logs.String(), "could not follow the host's default route") {
		t.Fatalf("logs:\n%s", logs)
	}
}

// The drift check and "restart tunnel" set exit mode again while it is on,
// which puts back what the watch's notices missed: a socket that drops its
// packets though there is a default route again (the last notice came before
// the new interface counted as connected), and one bound to an interface
// the host has left.
func TestSplitExitOnAgainRepairsTheSocket(t *testing.T) {
	x, f, _ := onSplitExit(t)

	f.setDefaults(down(hostRow("0.0.0.0/0", hotspot, "172.20.10.1")))
	f.notify()
	f.wantCalls(t, "a route on an interface that is not connected yet", "bind4 0 drop true")
	wantSet(t, x, true, 0)
	f.wantCalls(t, "set again before it is connected")

	f.setDefaults(hostRow("0.0.0.0/0", hotspot, "172.20.10.1"))
	wantSet(t, x, true, 3)
	f.wantCalls(t, "connected, without a notice",
		"add 203.0.113.7/32 if 8 via 172.20.10.1 metric 20100",
		"del 203.0.113.7/32 if 7 via 192.168.1.1 metric 20100",
		"bind4 18 drop false",
		"bind6 0 drop true")
	wantSet(t, x, true, 0)
	f.wantCalls(t, "set again once repaired")

	f.setDefaults(hostRow("0.0.0.0/0", wifi, "192.168.1.1"), hostRow("::/0", wifi, "fe80::1"))
	wantSet(t, x, true, 3)
	f.wantCalls(t, "another interface, without a notice",
		"add 203.0.113.7/32 if 7 via 192.168.1.1 metric 20100",
		"del 203.0.113.7/32 if 8 via 172.20.10.1 metric 20100",
		"bind4 17 drop false",
		"bind6 17 drop false")

	f.setDefaults()
	wantSet(t, x, true, 1)
	f.wantCalls(t, "no default route, without a notice", "bind4 0 drop true")
	wantSet(t, x, true, 0)
	f.wantCalls(t, "still none")
}

// A repair that fails is logged and tried again. It does not fail the apply:
// the sockets stay as they were, and no config can change it.
func TestSplitExitOnAgainLogsAFailedRepair(t *testing.T) {
	x, f, logs := onSplitExit(t)
	steps := []struct {
		defaults []tableRoute
		fail     string
		err      string
		done     []string
	}{
		{nil, "bind4 0 drop true", "stop the tunnel's IPv4 packets", []string{"bind4 0 drop true"}},
		{
			[]tableRoute{hostRow("0.0.0.0/0", wifi, "192.168.1.1"), hostRow("::/0", wifi, "fe80::1")},
			"bind4 17", "bind the tunnel's socket to interface 17", turnOn[2:4],
		},
	}
	for _, s := range steps {
		f.setDefaults(s.defaults...)
		f.fail = map[string]error{s.fail: errHost}
		for range 2 {
			logs.Reset()
			wantSet(t, x, true, 0)
			f.wantCalls(t, "a failed repair")
			if got := logs.String(); !strings.Contains(got, "level=ERROR") || !strings.Contains(got, s.err) {
				t.Fatalf("set with %q failing logged, want an error with %q:\n%s", s.fail, s.err, got)
			}
		}
		f.fail = nil
		wantSet(t, x, true, 1)
		f.wantCalls(t, "the repair", s.done...)
	}
}

// Exit mode needs an IPv4 default route to carry the tunnel; IPv6 is
// optional, as a route and as a socket.
func TestSplitExitWithoutARouteOrIPv6(t *testing.T) {
	x, f, _ := newSplitExit()
	f.setDefaults()
	if n, err := x.set("wg0", true, exitHubs); n != 0 || err == nil || !strings.Contains(err.Error(), "no IPv4 default route") {
		t.Fatalf("on without a default route = %d, %v", n, err)
	}
	f.wantCalls(t, "on without a default route")

	f.setDefaults(hostRow("0.0.0.0/0", wifi, "192.168.1.1"))
	wantSet(t, x, true, exitChanges-1)
	f.wantCalls(t, "on without IPv6", slices.Concat(turnOn[:1], turnOn[2:3], []string{"bind6 0 drop true"}, turnOn[4:])...)

	x, f, logs := newSplitExit()
	f.fail = map[string]error{"bind6 17": errHost}
	wantSet(t, x, true, exitChanges)
	f.wantCalls(t, "on with an IPv6 socket that cannot be bound", slices.Concat(turnOn[:3], turnOn[4:])...)
	if !strings.Contains(logs.String(), "IPv6 socket stays unbound") {
		t.Fatalf("logs:\n%s", logs)
	}
	wantSet(t, x, true, 0) // tried again, but nothing changed
	f.wantCalls(t, "set again", turnOn[2])
	f.fail = nil
	wantSet(t, x, true, 1)
	f.wantCalls(t, "set again once it can be bound", turnOn[2:4]...)
}

// One mesh's exit at a time (amendment A49): while another meshctl adapter
// holds the split default routes this one's stays off, or goes off when the
// other is the lower slot, and the other's routes are left alone.
func TestSplitExitOneMeshAtATime(t *testing.T) {
	split := func(s proto.Slot) []tableRoute {
		return []tableRoute{meshRow("0.0.0.0/1", s), meshRow("128.0.0.0/1", s)}
	}
	x, f, _ := newSplitExit()
	f.rows = append(f.rows, split(1)...)
	if n, err := x.set("wg0", true, exitHubs); n != 0 || !errors.Is(err, exitmode.ErrExitTaken) || !strings.Contains(err.Error(), "wg1") {
		t.Fatalf("on beside wg1's exit = %d, %v", n, err)
	}
	f.wantCalls(t, "on beside wg1's exit")

	x, f, _ = onSplitExit(t)
	f.rows = append(f.rows, split(1)...)
	wantSet(t, x, true, 0)
	f.wantCalls(t, "both on, this one the lower slot")

	f = &fakeNet{rows: []tableRoute{hostRow("0.0.0.0/0", wifi, "192.168.1.1"), hostRow("::/0", wifi, "fe80::1"), meshRow("10.78.1.1/32", 1)}}
	before := slices.Clone(f.rows)
	x = &splitExit{log: slog.New(slog.DiscardHandler), host: f}
	x.open("wg1", tunnelIf+1, f)
	if n, err := x.set("wg1", true, exitHubs); n != exitChanges || err != nil {
		t.Fatalf("wg1 on = %d, %v", n, err)
	}
	f.rows = append(f.rows, split(0)...)
	if n, err := x.set("wg1", true, exitHubs); n != exitChanges || !errors.Is(err, exitmode.ErrExitTaken) || !strings.Contains(err.Error(), "wg0") {
		t.Fatalf("both on, this one the higher slot = %d, %v", n, err)
	}
	if want := append(before, split(0)...); !slices.Equal(f.rows, want) || f.notify != nil {
		t.Fatalf("left the table %+v, want %+v, and a watch %t", f.rows, want, f.notify != nil)
	}
}

// Without the adapter exit mode cannot be turned on, and off takes away the
// direct routes an agent that was killed left behind, its own slot's only
// (amendment A62). A socket that cannot be bound refuses exit mode before
// any split default route.
func TestSplitExitWithoutAnAdapterOrASocket(t *testing.T) {
	left := func(prefix string, s proto.Slot) tableRoute {
		r := hostRow(prefix, wifi, "192.168.1.1")
		r.Metric = exitmode.DirectMetric(s)
		return r
	}
	others := []tableRoute{hostRow("0.0.0.0/0", wifi, "192.168.1.1"), left("203.0.113.8/32", 1)}
	f := &fakeNet{rows: append(slices.Clone(others), left("203.0.113.7/32", 0))}
	x := &splitExit{log: slog.New(slog.DiscardHandler), host: f}
	if n, err := x.set("wg0", true, exitHubs); n != 0 || err == nil || !strings.Contains(err.Error(), "not a WireGuard interface of this agent") {
		t.Fatalf("on without an adapter = %d, %v", n, err)
	}
	if n, err := x.set("mce-test0", false, nil); n != 0 || err != nil {
		t.Fatalf("off for a name no slot has = %d, %v", n, err)
	}
	f.wantCalls(t, "nothing to do")
	wantSet(t, x, false, 1)
	f.wantCalls(t, "off without an adapter", turnOff[7])
	if !slices.Equal(f.rows, others) {
		t.Fatalf("off without an adapter left the table %+v, want %+v", f.rows, others)
	}

	x, f, _ = newSplitExit()
	x.open("wg0", tunnelIf, nil)
	if n, err := x.set("wg0", true, exitHubs); n != 2 || err == nil || !strings.Contains(err.Error(), "cannot be bound") {
		t.Fatalf("on with a socket that cannot be bound = %d, %v", n, err)
	}
	f.wantCalls(t, "on with a socket that cannot be bound", turnOn[:2]...)
	wantSet(t, x, false, 2)
	f.wantCalls(t, "off with a socket that cannot be bound", turnOff[7:]...)
}

// Closing the adapter while exit mode is on: the direct routes go only once
// the adapter, and the split default routes with it, is gone. What cannot
// be removed then is logged, and a late notice does nothing.
func TestSplitExitClose(t *testing.T) {
	x, f, _ := onSplitExit(t)
	late := f.notify
	x.close(f.closeAdapter)
	f.wantCalls(t, "close", "unwatch", "close adapter", turnOff[7], turnOff[8])
	late()
	f.wantCalls(t, "a late notice")
	if _, err := x.set("wg0", true, exitHubs); err == nil {
		t.Fatal("exit mode went on without an adapter")
	}
	x.close(f.closeAdapter)
	f.wantCalls(t, "close again", "close adapter")

	x, f, logs := onSplitExit(t)
	f.fail = map[string]error{"del 203.0.113.7/32": errHost}
	x.close(f.closeAdapter)
	f.wantCalls(t, "a close that cannot remove a direct route", "unwatch", "close adapter")
	if !strings.Contains(logs.String(), "direct routes are left behind") {
		t.Fatalf("logs:\n%s", logs)
	}
}

// The interface the sockets are bound to: the best default route's by route
// plus interface metric, never the tunnel's own or a disconnected one's.
func TestDefaultInterface(t *testing.T) {
	metric := func(r tableRoute, m uint32) tableRoute {
		r.Metric = m
		return r
	}
	f := &fakeNet{rows: []tableRoute{
		meshRow("0.0.0.0/0", 0),
		down(hostRow("0.0.0.0/0", 5, "10.0.0.1")),
		hostRow("0.0.0.0/1", 6, "10.8.0.1"),
		metric(hostRow("0.0.0.0/0", wifi, "192.168.1.1"), 20),
		metric(hostRow("0.0.0.0/0", hotspot, "172.20.10.1"), 10),
	}}
	if got, err := defaultInterface(f, tunnelIf, exitmode.IPv4); err != nil || got != 18 {
		t.Fatalf("IPv4 = %d, %v; want 18", got, err)
	}
	if _, err := defaultInterface(f, tunnelIf, exitmode.IPv6); err == nil || !strings.Contains(err.Error(), "no IPv6 default route") {
		t.Fatalf("IPv6 = %v", err)
	}
	f.fail = map[string]error{"list IPv4": errHost}
	if _, err := defaultInterface(f, tunnelIf, exitmode.IPv4); !errors.Is(err, errHost) {
		t.Fatalf("an unreadable table = %v", err)
	}
}
