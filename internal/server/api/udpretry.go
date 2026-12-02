package api

import (
	"context"
	"net/http"
	"slices"
	"strings"

	"github.com/hafio/vpn-mesh-utility/internal/proto"
	"github.com/hafio/vpn-mesh-utility/internal/server/store"
)

// UDPRetryResult is POST /admin/v1/nodes/{name}/udp-retry (amendment A60):
// each agent asked to try UDP again, by name, with the hubs it tries.
type UDPRetryResult struct {
	Asked []UDPRetryAsk `json:"asked"`
}

// UDPRetryAsk is one agent asked; Reached is false when its event stream
// was not open, so it never heard of it.
type UDPRetryAsk struct {
	Node    string   `json:"node"`
	Hubs    []string `json:"hubs"`
	Reached bool     `json:"reached"`
}

// RetryUDP asks the agents that reach a hub over its TCP fallback, as their
// last reports say, to dial it on its endpoint again (amendment A60): a
// spoke tries each hub it reaches so, a hub has each spoke that reaches it
// so try it. The request goes over the event stream, best effort, and is
// audited `node.udp_retry`.
func (s *Nodes) RetryUDP(ctx context.Context, by Actor, name string) (UDPRetryResult, error) {
	name, err := checkName(name)
	if err != nil {
		return UDPRetryResult{}, err
	}
	var out UDPRetryResult
	ids := map[string]int64{}
	err = s.tx(ctx, func(tx *store.MeshTx) error {
		n, err := nodeByName(tx, name, "node")
		if err != nil {
			return err
		}
		nodes, err := tx.Nodes()
		if err != nil {
			return err
		}
		hubs := map[int64]string{}
		for _, o := range nodes {
			if o.Role == string(proto.RoleHub) {
				hubs[o.ID] = o.Name
			}
		}
		// overTCP is the hubs a spoke's last report reaches over TCP.
		overTCP := func(spoke store.Node) ([]string, error) {
			stats, err := tx.PeerStats(spoke.ID)
			if err != nil {
				return nil, err
			}
			var names []string
			for _, p := range stats {
				if h, ok := hubs[p.PeerID]; ok && p.Transport == proto.TransportTCP {
					names = append(names, h)
				}
			}
			slices.Sort(names)
			return names, nil
		}
		switch {
		case n.Role == string(proto.RolePhone):
			return errorf(http.StatusBadRequest, proto.CodeBadRequest, "node %q is a phone; a phone has no TCP fallback to leave", n.Name)
		case n.Disabled:
			return errorf(http.StatusConflict, proto.CodeConflict, "node %q is disabled; enable it first", n.Name)
		case n.Role == string(proto.RoleSpoke):
			on, err := overTCP(n)
			if err != nil {
				return err
			}
			if len(on) == 0 {
				return errorf(http.StatusConflict, proto.CodeConflict, "%s reaches no hub over the TCP fallback, as its last report says: it is on UDP already", n.Name)
			}
			out.Asked, ids[n.Name] = []UDPRetryAsk{{Node: n.Name, Hubs: on}}, n.ID
		default:
			for _, o := range nodes {
				if o.Role != string(proto.RoleSpoke) || o.Disabled {
					continue
				}
				on, err := overTCP(o)
				if err != nil {
					return err
				}
				if slices.Contains(on, n.Name) {
					out.Asked, ids[o.Name] = append(out.Asked, UDPRetryAsk{Node: o.Name, Hubs: []string{n.Name}}), o.ID
				}
			}
			if len(out.Asked) == 0 {
				return errorf(http.StatusConflict, proto.CodeConflict, "no spoke reaches %s over its TCP fallback, as their last reports say: they are on UDP already", n.Name)
			}
		}
		slices.SortFunc(out.Asked, func(a, b UDPRetryAsk) int { return strings.Compare(a.Node, b.Node) })
		asked := make([]string, len(out.Asked))
		for i, a := range out.Asked {
			asked[i] = a.Node
		}
		return tx.Audit(by.Name, by.UserID, "node.udp_retry", n.Name, map[string]any{"asked": asked})
	})
	if err != nil {
		return UDPRetryResult{}, err
	}
	for i, a := range out.Asked {
		out.Asked[i].Reached = s.hub.UDPRetry(ids[a.Node], proto.UDPRetryEvent{Hubs: a.Hubs})
	}
	return out, nil
}

func (a *api) adminUDPRetry(s *Nodes, w http.ResponseWriter, r *http.Request) {
	out, err := s.RetryUDP(r.Context(), cli(), r.PathValue("name"))
	a.reply(w, r, out, err)
}

// RetryUDP asks the agents that reach a hub over its TCP fallback to try
// UDP again (amendment A60).
func (c *AdminClient) RetryUDP(ctx context.Context, name string) (UDPRetryResult, error) {
	var out UDPRetryResult
	err := c.do(ctx, http.MethodPost, nodePath(name, "/udp-retry"), nil, &out)
	return out, err
}
