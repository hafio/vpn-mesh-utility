package exitmode_test

import (
	"fmt"
	"math"
	"net/netip"
	"slices"
	"strings"
	"testing"

	"github.com/hafio/vpn-mesh-utility/internal/agent/exitmode"
)

// hostRoute is a route on a connected physical interface.
func hostRoute(prefix string, iface uint64, hop string) exitmode.HostRoute {
	return exitmode.HostRoute{Prefix: netip.MustParsePrefix(prefix), Iface: iface, NextHop: netip.MustParseAddr(hop), IfMetric: 25}
}

// ownRoute is a direct route of slot 0.
func ownRoute(prefix string, iface uint64, hop string) exitmode.HostRoute {
	return withMetric(hostRoute(prefix, iface, hop), exitmode.DirectMetric(0))
}

// tunnelRoute is an on-link route on a meshctl adapter.
func tunnelRoute(prefix string) exitmode.HostRoute {
	hop := "::"
	if netip.MustParsePrefix(prefix).Addr().Is4() {
		hop = "0.0.0.0"
	}
	r := hostRoute(prefix, 99, hop)
	r.IfMetric, r.Tunnel = 0, true
	return r
}

func withMetric(r exitmode.HostRoute, metric uint32) exitmode.HostRoute {
	r.Metric = metric
	return r
}

func downRoute(r exitmode.HostRoute) exitmode.HostRoute {
	r.Down = true
	return r
}

func describeRoutes(routes []exitmode.HostRoute) []string {
	var out []string
	for _, r := range routes {
		out = append(out, fmt.Sprintf("%s if %d via %s metric %d", r.Prefix, r.Iface, r.NextHop, r.Metric))
	}
	return out
}

func TestDirect(t *testing.T) {
	var (
		lan4  = hostRoute("0.0.0.0/0", 7, "192.168.1.1")
		lan6  = hostRoute("::/0", 7, "fe80::1")
		low4  = tunnelRoute("0.0.0.0/1")
		high4 = tunnelRoute("128.0.0.0/1")
		low6  = tunnelRoute("::/1")
		mine4 = ownRoute("203.0.113.7/32", 7, "192.168.1.1")
		mine6 = ownRoute("2001:db8::7/128", 7, "fe80::1")
	)
	const (
		add4 = "203.0.113.7/32 if 7 via 192.168.1.1 metric 20100"
		add6 = "2001:db8::7/128 if 7 via fe80::1 metric 20100"
	)
	hubs := []string{"2001:db8::7", "203.0.113.7"}
	one := []string{"203.0.113.7"}
	for _, tc := range []struct {
		name     string
		want     []string // "" is the zero address
		have     []exitmode.HostRoute
		add, del []string
	}{
		{name: "first turn-on, both families", want: hubs, have: []exitmode.HostRoute{lan4, lan6}, add: []string{add4, add6}},
		{name: "a repeat changes nothing", want: hubs, have: []exitmode.HostRoute{lan4, lan6, low4, high4, low6, mine4, mine6}},
		{name: "a link-local gateway's zone makes no other route", want: hubs[:1], have: []exitmode.HostRoute{hostRoute("::/0", 7, "fe80::1%7"), mine6}},
		{
			name: "a new gateway on the same interface",
			want: one,
			have: []exitmode.HostRoute{hostRoute("0.0.0.0/0", 7, "10.0.0.1"), mine4},
			add:  []string{"203.0.113.7/32 if 7 via 10.0.0.1 metric 20100"},
			del:  []string{add4},
		},
		{
			name: "a move to another interface",
			want: one,
			have: []exitmode.HostRoute{hostRoute("0.0.0.0/0", 8, "192.168.1.1"), mine4},
			add:  []string{"203.0.113.7/32 if 8 via 192.168.1.1 metric 20100"},
			del:  []string{add4},
		},
		{
			name: "off removes its own routes and no other",
			have: []exitmode.HostRoute{
				lan4, mine6, mine4,
				withMetric(hostRoute("198.51.100.1/32", 7, "192.168.1.1"), 5),
				withMetric(hostRoute("198.51.100.2/32", 7, "192.168.1.1"), exitmode.DirectMetric(1)),
				withMetric(tunnelRoute("10.14.0.1/32"), exitmode.DirectMetric(0)),
			},
			del: []string{add4, add6},
		},
		{
			name: "a human's own /32 takes the place of ours",
			want: one,
			have: []exitmode.HostRoute{lan4, hostRoute("203.0.113.7/32", 7, "192.168.1.254"), mine4},
			del:  []string{add4},
		},
		{name: "an on-link LAN address needs none", want: []string{"192.168.1.9"}, have: []exitmode.HostRoute{lan4, hostRoute("192.168.1.0/24", 7, "0.0.0.0")}},
		{name: "a mesh address needs none", want: []string{"10.14.0.1"}, have: []exitmode.HostRoute{lan4, low4, tunnelRoute("10.14.0.1/32")}},
		{name: "the tunnel is never the way out", want: hubs, have: []exitmode.HostRoute{low4, high4, low6}},
		{name: "no default route keeps the route there is", want: one, have: []exitmode.HostRoute{low4, high4, mine4}},
		{
			name: "a disconnected interface is ignored",
			want: one,
			have: []exitmode.HostRoute{downRoute(hostRoute("0.0.0.0/0", 6, "10.0.0.1")), withMetric(lan4, 100)},
			add:  []string{add4},
		},
		{
			name: "addresses no route is made for, and duplicates",
			want: []string{"", "0.0.0.0", "127.0.0.1", "224.0.0.1", "169.254.1.1", "::1", "fe80::2", "::ffff:203.0.113.7", "203.0.113.7"},
			have: []exitmode.HostRoute{lan4, lan6},
			add:  []string{add4},
		},
		{
			name: "the lowest route plus interface metric wins",
			want: one,
			have: []exitmode.HostRoute{
				withMetric(hostRoute("0.0.0.0/0", 5, "10.0.0.1"), math.MaxUint32),
				withMetric(hostRoute("0.0.0.0/0", 6, "10.0.0.2"), 20),
				withMetric(lan4, 10),
			},
			add: []string{add4},
		},
		{
			name: "another mesh's direct route is not a way",
			want: one,
			have: []exitmode.HostRoute{lan4, withMetric(hostRoute("203.0.113.7/32", 8, "10.0.0.1"), exitmode.DirectMetric(1))},
			add:  []string{add4},
		},
		{
			name: "another program's split default routes are",
			want: one,
			have: []exitmode.HostRoute{lan4, hostRoute("128.0.0.0/1", 5, "10.8.0.1")},
			add:  []string{"203.0.113.7/32 if 5 via 10.8.0.1 metric 20100"},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var want []netip.Addr
			for _, s := range tc.want {
				var a netip.Addr
				if s != "" {
					a = netip.MustParseAddr(s)
				}
				want = append(want, a)
			}
			add, del := exitmode.Direct(0, want, tc.have)
			if got := describeRoutes(add); !slices.Equal(got, tc.add) {
				t.Errorf("add =\n  %s\nwant\n  %s", strings.Join(got, "\n  "), strings.Join(tc.add, "\n  "))
			}
			if got := describeRoutes(del); !slices.Equal(got, tc.del) {
				t.Errorf("del =\n  %s\nwant\n  %s", strings.Join(got, "\n  "), strings.Join(tc.del, "\n  "))
			}
		})
	}
}
