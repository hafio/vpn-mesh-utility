package apply

import (
	"net/netip"
	"slices"
	"time"

	"github.com/hafio/vpn-mesh-utility/internal/agent/wg"
	"github.com/hafio/vpn-mesh-utility/internal/proto"
)

// heartbeat is how often the agent calls Probe.
const heartbeat = proto.Heartbeat * time.Second

// asking is a hub the node dials and keeps alive, which Probe has answer
// once every so often: the node's keepalive toward it, or the hubs' when
// that is longer, down to whole heartbeats (and never less than one), so
// that a hub is asked twice before failover takes it for dead.
type asking struct {
	key   wg.Key
	addr  netip.Addr
	every time.Duration
}

// askings are cfg's peers Probe asks: those with an endpoint and a
// keepalive. Every link between two agents has an end that dials the other,
// and its asking lets both hear each other, so a peer that dials in is not
// asked (a phone sends its own keepalives, and nothing silences them).
func askings(cfg proto.NodeConfig) []asking {
	var out []asking
	for _, p := range cfg.Peers {
		k, err := wg.ParseKey(p.PublicKey)
		a := meshAddr(cfg, p)
		if err != nil || p.Endpoint == "" || p.Keepalive == 0 || !a.IsValid() {
			continue
		}
		every := time.Duration(max(cfg.HubKeepalive, p.Keepalive)) * time.Second
		out = append(out, asking{key: k, addr: a, every: max(every-every%heartbeat, heartbeat)})
	}
	return out
}

// meshAddr is peer p's own mesh address: the one its name has in the mesh
// zone, among those routed to it, else the first single address that is. A
// hub's peer carries the addresses of the nodes it relays for too, and a
// packet to one of those would travel on.
func meshAddr(cfg proto.NodeConfig, p proto.Peer) netip.Addr {
	var routed []netip.Prefix
	for _, s := range p.AllowedIPs {
		if pf, err := netip.ParsePrefix(s); err == nil && pf.IsSingleIP() {
			routed = append(routed, pf)
		}
	}
	if cfg.DNS != nil {
		for _, r := range cfg.DNS.Records {
			if r.Name != p.Name {
				continue
			}
			for _, s := range []string{r.IP, r.IP6} {
				if a, err := netip.ParseAddr(s); err == nil && slices.Contains(routed, netip.PrefixFrom(a, a.BitLen())) {
					return a
				}
			}
		}
	}
	if len(routed) == 0 {
		return netip.Addr{}
	}
	return routed[0].Addr()
}

// Probe has each hub the node dials answer when it was last asked its
// asking's time ago (amendment A63; internal/agent/probe says why a keepalive
// alone does not do). A hub that failover moved is asked at once, since
// what comes back on the new way is what failover judges it by, and one
// that has yet to show that UDP carries it (tcpLeft) every time. The agent
// calls it at every heartbeat.
func (e *Engine) Probe() {
	if e.d.Probe == nil {
		return
	}
	if addrs := e.due(); len(addrs) > 0 {
		e.d.Probe(addrs)
	}
}

// due is where Probe asks now, and records that it did.
func (e *Engine) due() []netip.Addr {
	e.mu.Lock()
	defer e.mu.Unlock()
	now := e.d.Now()
	var out []netip.Addr
	for _, a := range e.asks {
		last, ok := e.asked[a.key]
		d := e.dial[a.key]
		moved := d != nil && d.since.After(last)
		if ok && !moved && e.left[a.key] == nil && now.Sub(last) < a.every-heartbeatSlack {
			continue
		}
		e.asked[a.key] = now
		out = append(out, a.addr)
	}
	return out
}
