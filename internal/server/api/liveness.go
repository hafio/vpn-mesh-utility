package api

import (
	"cmp"
	"slices"
	"time"

	"github.com/hafio/vpn-mesh-utility/internal/proto"
	"github.com/hafio/vpn-mesh-utility/internal/server/store"
)

// Liveness (amendment A59). A node with an agent is alive while its last
// heartbeat is younger than two heartbeats and five seconds (deadAfter,
// 45 s): after one lost report the next comes just past two heartbeats, by
// its latency and the stored time's whole seconds, and must not show the
// node dead for that moment. A peer is alive in a node's report while that
// report heard from it within two of the peer's keepalives, and the node is
// alive. A phone is alive while an alive hub's report says so of it. The
// pages show "alive", and when a node or peer was last seen only once it is
// not.
const deadAfter = 2*proto.Heartbeat*time.Second + 5*time.Second

// quietLimit is how many seconds a peer may send nothing and stay alive:
// two of its keepalives, a second less for the heartbeats' timing (the
// agent's rule for its hubs, internal/agent/apply); a peer that sends none
// is judged on the heartbeats.
func quietLimit(keepalive int) int64 {
	if keepalive <= 0 {
		keepalive = proto.Heartbeat
	}
	return int64(2*keepalive - 1)
}

// PeerAlive says whether a node's report heard from a peer with this
// keepalive recently enough; the report of a node that is not alive says
// nothing.
func PeerAlive(st store.PeerStat, keepalive int, reporterAlive bool) bool {
	return reporterAlive && st.LastRx != 0 && st.UpdatedAt-st.LastRx < quietLimit(keepalive)
}

// PeerSeen is when a node last heard from a peer, as its report says: the
// last packet, else, from an agent before amendment A59, the last
// handshake; 0 for never.
func PeerSeen(st store.PeerStat) int64 {
	return cmp.Or(st.LastRx, st.LastHandshake)
}

// live is what the last reports say of a mesh's nodes (amendment A59).
type live struct {
	byID  map[int64]store.Node
	alive map[int64]bool
	// stats is each node's last report of its peers.
	stats map[int64][]store.PeerStat
	// heard is a phone's LastHeard, reach a hub's Reach, tcp a spoke's
	// OverTCP.
	heard map[int64]int64
	reach map[int64][]string
	tcp   map[int64][]string
}

// liveness reads the reports of a mesh's nodes and judges them at the
// transaction's time.
func liveness(tx *store.MeshTx, nodes []store.Node) (*live, error) {
	now := tx.Now()
	l := &live{byID: map[int64]store.Node{}, alive: map[int64]bool{}, stats: map[int64][]store.PeerStat{}, heard: map[int64]int64{},
		reach: map[int64][]string{}, tcp: map[int64][]string{}}
	var phones []store.Node
	for _, n := range nodes {
		l.byID[n.ID] = n
		if n.Role == string(proto.RolePhone) {
			phones = append(phones, n)
			continue
		}
		l.alive[n.ID] = n.Enrolled && !n.Disabled && n.LastSeen != 0 && now.Sub(time.Unix(n.LastSeen, 0)) < deadAfter
		st, err := tx.PeerStats(n.ID)
		if err != nil {
			return nil, err
		}
		l.stats[n.ID] = st
	}
	for _, p := range phones {
		at, err := tx.LastHeardFrom(p.ID)
		if err != nil {
			return nil, err
		}
		l.heard[p.ID] = at
		for _, n := range nodes {
			if row, ok := l.row(n.ID, p.ID); ok && !p.Disabled && n.Role == string(proto.RoleHub) && PeerAlive(row, p.Keepalive, l.alive[n.ID]) {
				l.alive[p.ID] = true
			}
		}
	}
	l.hubPairs(nodes)
	l.overTCP(nodes)
	return l, nil
}

// overTCP finds the hubs each alive node's report reaches through the TCP
// fallback (amendment A57): a spoke's, as a hub's spokes on it are the
// same news told from the other end.
func (l *live) overTCP(nodes []store.Node) {
	for _, n := range nodes {
		if !l.alive[n.ID] {
			continue
		}
		for _, st := range l.stats[n.ID] {
			if hub := l.byID[st.PeerID]; st.Transport == proto.TransportTCP && hub.Role == string(proto.RoleHub) {
				l.tcp[n.ID] = append(l.tcp[n.ID], hub.Name)
			}
		}
		slices.Sort(l.tcp[n.ID])
	}
}

// row is what node's last report says of peer.
func (l *live) row(node, peer int64) (store.PeerStat, bool) {
	for _, st := range l.stats[node] {
		if st.PeerID == peer {
			return st, true
		}
	}
	return store.PeerStat{}, false
}

// hears says whether node's last report heard from any peer.
func (l *live) hears(node int64) bool {
	for _, st := range l.stats[node] {
		if PeerAlive(st, l.byID[st.PeerID].Keepalive, l.alive[node]) {
			return true
		}
	}
	return false
}

// hubPairs finds the alive hubs that do not hear each other (amendment
// A59). Only a hub that hears some node judges the hubs it peers with: one
// that hears none says nothing of them (its agent is older than A59, or
// its tunnels are all down, which relay failover sees).
func (l *live) hubPairs(nodes []store.Node) {
	var hubs []store.Node
	for _, n := range nodes {
		if n.Role == string(proto.RoleHub) && l.alive[n.ID] {
			hubs = append(hubs, n)
		}
	}
	deaf := map[[2]int64]bool{} // {x, y}: x hears nothing from y
	for _, x := range hubs {
		if !l.hears(x.ID) {
			continue
		}
		for _, y := range hubs {
			if row, ok := l.row(x.ID, y.ID); ok && !PeerAlive(row, y.Keepalive, true) {
				deaf[[2]int64{x.ID, y.ID}] = true
			}
		}
	}
	for i, a := range hubs {
		for _, b := range hubs[i+1:] {
			var line string
			switch ab, ba := deaf[[2]int64{a.ID, b.ID}], deaf[[2]int64{b.ID, a.ID}]; {
			case ab && ba:
				line = a.Name + " and " + b.Name + " do not reach each other"
			case ab:
				line = a.Name + " hears nothing from " + b.Name
			case ba:
				line = b.Name + " hears nothing from " + a.Name
			default:
				continue
			}
			l.reach[a.ID] = append(l.reach[a.ID], line)
			l.reach[b.ID] = append(l.reach[b.ID], line)
		}
	}
}

// fill gives info what the reports say of its node.
func (l *live) fill(info *NodeInfo) {
	info.Alive, info.LastHeard, info.Reach, info.OverTCP = l.alive[info.ID], l.heard[info.ID], l.reach[info.ID], l.tcp[info.ID]
}

// peers is node's last report of its peers, by peer id, with what the
// control plane makes of it.
func (l *live) peers(node int64, now time.Time) []PeerInfo {
	out := []PeerInfo{}
	for _, st := range l.stats[node] {
		peer := l.byID[st.PeerID]
		p := PeerInfo{PeerStatus: proto.PeerStatus{Name: peer.Name, LastHandshake: st.LastHandshake, RxBytes: st.RxBytes, TxBytes: st.TxBytes,
			Endpoint: st.Endpoint, Transport: st.Transport}, Alive: PeerAlive(st, peer.Keepalive, l.alive[node]), LastSeen: PeerSeen(st)}
		if st.LastRx != 0 {
			age := max(now.Unix()-st.LastRx, 0)
			p.RxAge = &age
		}
		out = append(out, p)
	}
	return out
}
