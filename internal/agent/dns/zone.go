package dns

import (
	"fmt"
	"net"
	"net/netip"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"

	mdns "github.com/miekg/dns"

	"github.com/hafio/vpn-mesh-utility/internal/proto"
	"github.com/hafio/vpn-mesh-utility/internal/validate"
)

// ttl is short so a name follows its node's mesh IP within a minute; a
// container's name (amendment A38) follows its containers within seconds.
const (
	ttl     = 60
	nameTTL = 10
)

// zone answers queries from one config's DNS section. It never changes once
// built; Apply swaps in a new one.
type zone struct {
	// apex is the zone's own name, fully qualified ("mesh.").
	apex string
	// names holds every name in the zone, lower case and fully qualified,
	// with its IPv4 and IPv6 addresses (M8: A and AAAA records). An empty
	// non-terminal (office.mesh. above printer.office.mesh.) has neither:
	// it exists, but has no record.
	names      map[string]hostAddrs
	upstream   []string
	split      bool
	forwardFor []netip.Prefix
	// domains are the extra domains (amendment A39), fully qualified, and
	// the full names (below): the host's resolver may send the names under
	// one of those here too, where they are forwarded like an extra
	// domain's.
	domains []string
	// full holds the full names (amendment A71), lower case and fully
	// qualified, with their node's addresses.
	full map[string]hostAddrs
}

// hostAddrs are a name's addresses, the zero Addr for a family it has none
// of.
type hostAddrs struct{ v4, v6 netip.Addr }

func (h hostAddrs) list() []netip.Addr {
	var out []netip.Addr
	for _, a := range []netip.Addr{h.v4, h.v6} {
		if a.IsValid() {
			out = append(out, a)
		}
	}
	return out
}

func newZone(d *proto.DNS, upstreamPort int) (*zone, error) {
	if _, err := validate.Zone("dns: zone", d.Zone); err != nil {
		return nil, err
	}
	apex := d.Zone + "."
	z := &zone{apex: apex, names: map[string]hostAddrs{apex: {}}, split: d.Split, full: map[string]hostAddrs{}}
	for _, r := range d.Records {
		h, err := addrsOf(r)
		if err != nil {
			return nil, err
		}
		name := strings.ToLower(r.Name) + "." + apex
		z.names[name] = h
		for p := parent(name); p != apex; p = parent(p) {
			if _, ok := z.names[p]; !ok {
				z.names[p] = hostAddrs{}
			}
		}
	}
	for _, u := range d.Upstream {
		ip, err := netip.ParseAddr(u)
		if err != nil {
			return nil, fmt.Errorf("dns: upstream %q is not an IP address", u)
		}
		z.upstream = append(z.upstream, net.JoinHostPort(ip.String(), strconv.Itoa(upstreamPort)))
	}
	for _, f := range d.ForwardFor {
		p, err := netip.ParsePrefix(f)
		if err != nil {
			return nil, fmt.Errorf("dns: forward_for %q is not a network", f)
		}
		z.forwardFor = append(z.forwardFor, p)
	}
	for _, dom := range d.Domains {
		z.domains = append(z.domains, strings.ToLower(dom)+".")
	}
	for _, r := range d.FQDNs {
		h, err := addrsOf(r)
		if err != nil {
			return nil, err
		}
		name := strings.ToLower(r.Name) + "."
		z.full[name] = h
		z.domains = append(z.domains, name)
	}
	return z, nil
}

// addrsOf parses a record's addresses: an IPv4 one, an IPv6 one (M8) or
// both.
func addrsOf(r proto.Record) (hostAddrs, error) {
	var h hostAddrs
	var err error
	if r.IP != "" {
		if h.v4, err = netip.ParseAddr(r.IP); err != nil || !h.v4.Is4() {
			return hostAddrs{}, fmt.Errorf("dns: record %q: %q is not an IPv4 address", r.Name, r.IP)
		}
	}
	if r.IP6 != "" {
		if h.v6, err = netip.ParseAddr(r.IP6); err != nil || !h.v6.Is6() || h.v6.Is4In6() {
			return hostAddrs{}, fmt.Errorf("dns: record %q: %q is not an IPv6 address", r.Name, r.IP6)
		}
	}
	return h, nil
}

// inDomain reports whether name (fully qualified, lower case) is one of the
// extra domains or under one.
func (z *zone) inDomain(name string) bool {
	for _, d := range z.domains {
		if name == d || strings.HasSuffix(name, "."+d) {
			return true
		}
	}
	return false
}

// parent drops the first label of a fully qualified name.
func parent(name string) string { return name[strings.IndexByte(name, '.')+1:] }

func (z *zone) soa() mdns.RR {
	return &mdns.SOA{Hdr: mdns.RR_Header{Name: z.apex, Rrtype: mdns.TypeSOA, Class: mdns.ClassINET, Ttl: ttl},
		Ns: z.apex, Mbox: "hostmaster." + z.apex, Serial: 1, Refresh: 3600, Retry: 600, Expire: 86400, Minttl: ttl}
}

// mayForward reports whether a query from src for another zone is
// forwarded: in exit mode (not split), or from a phone that uses this node
// as its resolver.
func (z *zone) mayForward(src netip.Addr) bool {
	if !z.split {
		return true
	}
	for _, p := range z.forwardFor {
		if p.Contains(src) {
			return true
		}
	}
	return false
}

// answer resolves req, with the containers' names t (nil: none). forward
// means it is for another zone and src may have it forwarded; resp is nil
// then. A name of the config wins over a container's, and a full name over
// an extra domain it lies in.
func (z *zone) answer(req *mdns.Msg, src netip.Addr, t *nameTable) (resp *mdns.Msg, forward bool) {
	resp = new(mdns.Msg).SetReply(req)
	if len(req.Question) != 1 {
		resp.Rcode = mdns.RcodeFormatError
		return resp, false
	}
	q := req.Question[0]
	name := strings.ToLower(q.Name)
	if h, ok := z.full[name]; ok {
		return answerFull(q, resp, h), false
	}
	if z.inDomain(name) {
		return z.answerDomain(req, resp, name, t)
	}
	if name != z.apex && !strings.HasSuffix(name, "."+z.apex) {
		if z.mayForward(src) {
			return nil, true
		}
		resp.Rcode = mdns.RcodeRefused
		return resp, false
	}
	resp.Authoritative = true
	h, ok := z.names[name]
	rrs := records(q, h.list(), ttl)
	if h.list() == nil {
		addrs := t.lookup(strings.TrimSuffix(name, "."+z.apex))
		ok = ok || len(addrs) > 0
		rrs = records(q, addrs, nameTTL)
	}
	switch {
	case q.Qclass != mdns.ClassINET && q.Qclass != mdns.ClassANY:
		resp.Authoritative, resp.Rcode = false, mdns.RcodeRefused
	case !ok:
		resp.Rcode, resp.Ns = mdns.RcodeNameError, []mdns.RR{z.soa()}
	case len(rrs) > 0:
		resp.Answer = rrs
	case name == z.apex && q.Qtype == mdns.TypeSOA:
		resp.Answer = []mdns.RR{z.soa()}
	default:
		// The name exists without a record of this type (AAAA of an IPv4
		// name, say).
		resp.Ns = []mdns.RR{z.soa()}
	}
	return resp, false
}

// records are the A and AAAA records of addrs that q asks for (ANY: both),
// named as asked: resolvers that randomise its case check it.
func records(q mdns.Question, addrs []netip.Addr, ttl uint32) []mdns.RR {
	var out []mdns.RR
	for _, a := range addrs {
		hdr := mdns.RR_Header{Name: q.Name, Class: mdns.ClassINET, Ttl: ttl}
		switch {
		case a.Is4() && (q.Qtype == mdns.TypeA || q.Qtype == mdns.TypeANY):
			hdr.Rrtype = mdns.TypeA
			out = append(out, &mdns.A{Hdr: hdr, A: net.IP(a.AsSlice())})
		case a.Is6() && (q.Qtype == mdns.TypeAAAA || q.Qtype == mdns.TypeANY):
			hdr.Rrtype = mdns.TypeAAAA
			out = append(out, &mdns.AAAA{Hdr: hdr, AAAA: net.IP(a.AsSlice())})
		}
	}
	return out
}

// answerFull answers a full name (amendment A71) with its node's mesh
// addresses, whoever asks: the host sends the name here. Any other type has
// no record and none is forwarded, since the public name's AAAA or HTTPS
// record would lead the client past the mesh.
func answerFull(q mdns.Question, resp *mdns.Msg, h hostAddrs) *mdns.Msg {
	if q.Qclass != mdns.ClassINET && q.Qclass != mdns.ClassANY {
		resp.Rcode = mdns.RcodeRefused
		return resp
	}
	resp.Answer = records(q, h.list(), ttl)
	return resp
}

// answerDomain answers a name in an extra domain (amendment A39): a
// container's name there from t, anything else from the upstream resolvers,
// whoever asks -- the host sends the whole domain here, so a miss must still
// resolve, and only these domains are forwarded so for everyone.
func (z *zone) answerDomain(req, resp *mdns.Msg, name string, t *nameTable) (*mdns.Msg, bool) {
	q := req.Question[0]
	addrs := t.lookupFQDN(strings.TrimSuffix(name, "."))
	switch {
	case len(addrs) == 0:
		return nil, true
	case q.Qclass != mdns.ClassINET && q.Qclass != mdns.ClassANY:
		resp.Rcode = mdns.RcodeRefused
	default:
		resp.Answer = records(q, addrs, nameTTL)
	}
	// Another type of a container's name: no record, and no authority over
	// the domain to say more.
	return resp, false
}

// nameTable is the containers' published names (amendment A38). In the
// zone they are relative to it: "web" holds every node's addresses,
// "web.nas" the NAS's. A dotted name is one in an extra domain (amendment
// A39), held as it is. It never changes once built; SetNames swaps in a new
// one.
type nameTable struct {
	addrs map[string][]netip.Addr
	fqdns map[string][]netip.Addr
	// next rotates the answers: round robin across the addresses.
	next atomic.Uint32
}

func newNameTable(names []proto.MeshName) *nameTable {
	t := &nameTable{addrs: map[string][]netip.Addr{}, fqdns: map[string][]netip.Addr{}}
	add := func(m map[string][]netip.Addr, key string, ip netip.Addr) {
		if !slices.Contains(m[key], ip) {
			m[key] = append(m[key], ip)
		}
	}
	for _, n := range names {
		ip, err := netip.ParseAddr(n.IP)
		if err != nil || ip.Is4In6() {
			continue // validated by the client
		}
		name := strings.ToLower(n.Name)
		if strings.Contains(name, ".") {
			add(t.fqdns, name, ip)
			continue
		}
		add(t.addrs, name, ip)
		add(t.addrs, name+"."+strings.ToLower(n.Node), ip)
	}
	for _, m := range []map[string][]netip.Addr{t.addrs, t.fqdns} {
		for _, a := range m {
			slices.SortFunc(a, netip.Addr.Compare)
		}
	}
	return t
}

// lookup returns the addresses of rel, a name relative to the zone,
// rotated by one on every call; nil when the table is nil or has no such
// name.
func (t *nameTable) lookup(rel string) []netip.Addr {
	if t == nil {
		return nil
	}
	return t.rotate(t.addrs[rel])
}

// lookupFQDN is lookup for a name in an extra domain.
func (t *nameTable) lookupFQDN(name string) []netip.Addr {
	if t == nil {
		return nil
	}
	return t.rotate(t.fqdns[name])
}

func (t *nameTable) rotate(a []netip.Addr) []netip.Addr {
	if len(a) < 2 {
		return a
	}
	i := int(t.next.Add(1) % uint32(len(a)))
	return append(slices.Clone(a[i:]), a[:i]...)
}
