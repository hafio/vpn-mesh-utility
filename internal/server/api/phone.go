package api

import (
	"cmp"
	"context"
	"crypto/rand"
	"fmt"
	"net/http"
	"net/netip"
	"slices"
	"strings"

	"github.com/hafio/vpn-mesh-utility/internal/proto"
	"github.com/hafio/vpn-mesh-utility/internal/server/phone"
	"github.com/hafio/vpn-mesh-utility/internal/server/planner"
	"github.com/hafio/vpn-mesh-utility/internal/server/store"
	"github.com/hafio/vpn-mesh-utility/internal/validate"
)

// Phones have no agent (spec S3). The server makes a phone's key pair when
// it shows the phone's profile and keeps only the public key (amendment A6),
// so each profile replaces the one before it. What the server knows of a
// phone afterwards is what its servers report: the handshakes they see.

func (a *api) adminPhone(s *Nodes, w http.ResponseWriter, r *http.Request) {
	var req PhoneRequest
	if err := a.readJSON(w, r, &req); err != nil {
		a.fail(w, r, err)
		return
	}
	out, err := s.Phone(r.Context(), cli(), r.PathValue("name"), req)
	a.reply(w, r, out, err)
}

// reachable is a server the planner puts in other nodes' peer lists: joined,
// enabled, with an endpoint (amendment A17) of either family (A46). Whether
// a phone can dial it is checkProfile's to say.
func reachable(n store.Node) bool {
	return n.Role == string(proto.RoleHub) && n.Enrolled && !n.Disabled && n.WGPubKey != "" && (n.Endpoint != "" || n.Endpoint6 != "")
}

// checkProfile refuses the profile phone n would get, before its new key
// takes the old one's place, when the phone could not use it (amendment
// A68). The planner judges each hub against the phone: its config lists the
// hubs with an endpoint its ip_family dials and a mesh address family it
// shares, and the relay hub the planner picks carries the mesh only when it
// is one of them. So must the exit be, or the profile would name an exit
// and send nothing through it. n is the phone as it would be stored.
func checkProfile(tx *store.MeshTx, n store.Node, exit string) error {
	in, _, err := LoadInput(tx)
	if err != nil {
		return err
	}
	for i := range in.Nodes {
		if in.Nodes[i].ID == n.ID {
			in.Nodes[i] = plannerNode(n)
		}
	}
	configs, _, err := planner.Compute(in)
	if err != nil {
		return nil // the reconciler plans the same mesh next and says what is wrong with it
	}
	cfg := configs[n.ID]
	hubs := make([]string, len(cfg.Peers))
	for i, p := range cfg.Peers {
		hubs[i] = p.Name
	}
	family := cmp.Or(n.Family, proto.FamilyDual)
	_, relayed := phone.Hub(cfg)
	switch {
	case len(hubs) == 0:
		return errorf(http.StatusConflict, proto.CodeConflict,
			"phone %q can dial none of the hubs: none has an endpoint its ip_family (%s) lets it dial, or none shares a mesh address family with it; "+
				"give a hub an endpoint of that family (`meshctl node set <hub> --endpoint IP:PORT`, or --endpoint6), or the phone both families "+
				"(`meshctl node set %s --family dual`)", n.Name, family, n.Name)
	case !relayed:
		return errorf(http.StatusConflict, proto.CodeConflict,
			"phone %q cannot dial its relay hub, which has no endpoint its ip_family (%s) lets it dial, or shares no mesh address family with it; "+
				"it can dial %s: make one of them its relay hub (`meshctl node set %s --hub %s`)", n.Name, family, strings.Join(hubs, ", "), n.Name, hubs[0])
	case exit != "" && !slices.Contains(hubs, exit):
		return errorf(http.StatusConflict, proto.CodeConflict,
			"%s cannot be this phone's exit: it has no endpoint the phone's ip_family (%s) lets it dial, or shares no mesh address family with it; "+
				"pick another exit, give %s an endpoint of that family, or the phone both families (`meshctl node set %s --family dual`)",
			exit, family, exit, n.Name)
	}
	return nil
}

// Phone makes a phone's WireGuard profile with a new key pair. An empty
// req.Exit is the mesh-only profile; a server that can be an exit takes the
// phone's internet (the via-exit profile). The answer is the only place the
// private key ever is: it is not stored, logged or audited.
func (s *Nodes) Phone(ctx context.Context, by Actor, name string, req PhoneRequest) (PhoneProfile, error) {
	name, err := checkName(name)
	if err != nil {
		return PhoneProfile{}, err
	}
	if req.Exit != "" {
		if _, err := validate.Name("exit", req.Exit); err != nil {
			return PhoneProfile{}, invalid(err)
		}
	}
	priv, pub, err := phone.NewKey(rand.Reader)
	if err != nil {
		return PhoneProfile{}, err
	}
	var id int64
	res, err := s.apply(ctx, Change{Actor: by.Name, UserID: by.UserID, Action: "phone.profile", Target: name}, func(tx *store.MeshTx, c *Change) error {
		n, err := nodeByName(tx, name, "node")
		if err != nil {
			return err
		}
		switch {
		case n.Role != string(proto.RolePhone):
			return errorf(http.StatusConflict, proto.CodeConflict, "%s is a %s; only phones get a profile (other nodes join with `meshctl agent join`)", name, n.Role)
		case n.Disabled:
			return errorf(http.StatusConflict, proto.CodeConflict, "phone %q is disabled; enable it first", name)
		}
		nodes, err := tx.Nodes()
		if err != nil {
			return err
		}
		if !slices.ContainsFunc(nodes, reachable) {
			return errorf(http.StatusConflict, proto.CodeConflict,
				"no hub has joined with an endpoint yet; a phone's profile lists the hubs it dials, so join one first")
		}
		if req.Exit != "" {
			ex, err := nodeByName(tx, req.Exit, "exit")
			if err != nil {
				return err
			}
			if !reachable(ex) || !ex.CanExit {
				return errorf(http.StatusConflict, proto.CodeConflict,
					"%s cannot be this phone's exit: it must be a joined, enabled hub with an endpoint that can be an exit (`meshctl node set %s --can-exit`)",
					ex.Name, ex.Name)
			}
		}
		id = n.ID
		c.Detail = map[string]any{"exit": req.Exit, "rekey": n.Enrolled}
		n.WGPubKey, n.Enrolled = pub, true
		if err := checkProfile(tx, n, req.Exit); err != nil {
			return err
		}
		return tx.UpdateNode(n)
	})
	if err != nil {
		return PhoneProfile{}, err
	}

	out := PhoneProfile{Version: res.Version, Exit: req.Exit, Warnings: problemStrings(res.Warnings)}
	err = s.tx(ctx, func(tx *store.MeshTx) error {
		self, cfg, err := configFor(tx, id)
		if err != nil {
			return err
		}
		if cfg == nil {
			return fmt.Errorf("no config was computed for phone %s; the node list shows the plan's warnings", name)
		}
		hubName, ok := phone.Hub(*cfg)
		if !ok {
			return fmt.Errorf("the config of phone %s has no peer that carries the mesh", name)
		}
		hub, err := nodeByName(tx, hubName, "hub")
		if err != nil {
			return err
		}
		// The hub's resolver over the phone's families (M8): IPv4 first.
		dns, dns6, err := phoneDNS(*cfg, hub)
		if err != nil {
			return err
		}
		if out.Profile, err = phone.Render(phone.Profile{Config: *cfg, PrivateKey: priv, DNS: dns, DNS6: dns6, Exit: req.Exit}); err != nil {
			return err
		}
		// The profile the phone holds: when its config changes later, the
		// node shows the profile is out of date.
		hash, err := cfg.Hash()
		if err != nil {
			return err
		}
		if err := tx.SetApplied(id, hash, self.ConfigVersion); err != nil {
			return err
		}
		if self, err = tx.NodeByID(id); err != nil {
			return err
		}
		nodes, err := tx.Nodes()
		if err != nil {
			return err
		}
		out.Node = nodeInfo(self, nodes)
		return withHandshake(tx, &out.Node)
	})
	if err != nil {
		return PhoneProfile{}, fmt.Errorf("make the profile of phone %s (its new key is registered; make another profile): %w", name, err)
	}
	return out, nil
}

// withHandshake fills in, for a phone, the latest handshake its servers
// reported.
func withHandshake(tx *store.MeshTx, info *NodeInfo) error {
	if info.Role != string(proto.RolePhone) {
		return withCopy(tx, info)
	}
	var err error
	info.LastHandshake, err = tx.LastHandshakeWith(info.ID)
	return err
}

// phoneDNS is the hub's resolver as a phone's profile names it: the hub's
// IPv4 mesh IP for a phone with IPv4, else its IPv6 one, and the IPv6 one
// beside it for a phone with both (M8) -- each only when the hub's peer
// carries it: the plan leaves out a family the hub's host cannot use, and
// lookups sent there would go past the tunnel.
func phoneDNS(cfg proto.NodeConfig, hub store.Node) (netip.Addr, netip.Addr, error) {
	carried := func(a netip.Addr) bool {
		for _, p := range cfg.Peers {
			for _, s := range p.AllowedIPs {
				if pf, err := netip.ParsePrefix(s); p.Name == hub.Name && err == nil && pf.Contains(a) {
					return true
				}
			}
		}
		return false
	}
	v4, _ := netip.ParseAddr(hub.MeshIP) // "" is the zero Addr, which no peer carries
	v6, _ := netip.ParseAddr(hub.MeshIP6)
	has4, has6 := cfg.Interface.Address != "" && carried(v4), cfg.Interface.Address6 != "" && carried(v6)
	switch {
	case has4 && has6:
		return v4, v6, nil
	case has4:
		return v4, netip.Addr{}, nil
	case has6:
		return v6, netip.Addr{}, nil
	}
	return netip.Addr{}, netip.Addr{}, fmt.Errorf("hub %s has no mesh IP in a family the phone %s has", hub.Name, cfg.Node.Name)
}
