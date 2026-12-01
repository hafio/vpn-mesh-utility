package api

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/hafio/vpn-mesh-utility/internal/proto"
	"github.com/hafio/vpn-mesh-utility/internal/server/store"
)

// Health is a node's dashboard colour (proto.HealthOK, HealthWarn,
// HealthBad or HealthOff) and label, from its info with what the reports
// say of it filled in (liveness, amendment A59). The web dashboard and the
// mesh view both show it.
func Health(n NodeInfo, now time.Time) (string, string) {
	switch {
	case n.Disabled:
		return proto.HealthOff, "disabled"
	case n.Role == string(proto.RolePhone):
		return phoneHealth(n)
	case !n.Enrolled:
		return proto.HealthOff, "not joined"
	case n.DownSince > 0:
		return proto.HealthBad, "down since " + time.Unix(n.DownSince, 0).In(now.Location()).Format("2006-01-02 15:04 MST") + "; its pairs relay through other hubs"
	case n.LastSeen == 0:
		return proto.HealthBad, "no heartbeat yet"
	case !n.Alive:
		return proto.HealthBad, "dead"
	case n.Rollback != nil:
		return proto.HealthBad, fmt.Sprintf("rolled back v%d to v%d", n.Rollback.From, n.Rollback.To)
	case n.Copy != nil && now.Sub(time.Unix(n.Copy.At, 0)) < recentCopy:
		return proto.HealthWarn, CopyLine(*n.Copy, now.Location())
	case len(n.SharesMachine) > 0:
		return proto.HealthWarn, SharesLine(n.SharesMachine)
	case len(n.Degraded) > 0:
		return proto.HealthWarn, "degraded: " + strings.Join(n.Degraded, ", ")
	case !n.InSync:
		return proto.HealthWarn, fmt.Sprintf("applying v%d", n.ConfigVersion)
	case len(n.Reach) > 0:
		return proto.HealthWarn, strings.Join(n.Reach, "; ")
	case len(n.OverTCP) > 0:
		return proto.HealthWarn, "reaches " + strings.Join(n.OverTCP, ", ") + " over TCP: WireGuard over UDP is blocked where it is"
	}
	return proto.HealthOK, "in sync"
}

// recentCopy is how long the dashboard shows a second copy of a node.
const recentCopy = 24 * time.Hour

// CopyLine says what the control plane saw of a second copy of a node
// (amendment A50), with times in loc.
func CopyLine(c CopyInfo, loc *time.Location) string {
	at := time.Unix(c.At, 0).In(loc).Format("2006-01-02 15:04 MST")
	switch {
	case c.Waiting:
		return fmt.Sprintf("a second copy on %s has waited since %s while this one is asked whether it runs", c.Hostname, at)
	case c.Code == proto.CodeForeign:
		return fmt.Sprintf("a copy on another machine (%s) was refused at %s", c.Hostname, at)
	}
	return fmt.Sprintf("a second copy on %s, the same machine, was refused at %s", c.Hostname, at)
}

// SharesLine says a node runs on one machine with other nodes of its mesh
// (amendment A53).
func SharesLine(names []string) string {
	return "on one machine with " + strings.Join(names, ", ") + " of this mesh: run one node per machine and mesh (docs/containers.md)"
}

// withCopy adds the node's second copy, if the control plane saw one, and
// the other nodes of its mesh on its machine.
func withCopy(tx *store.MeshTx, info *NodeInfo) error {
	mates, err := tx.MachineMates(info.ID)
	if err != nil {
		return err
	}
	info.SharesMachine = mates
	s, err := tx.AgentSession(info.ID)
	switch {
	case err == nil && s.ChallengeAt != 0 && !s.Answered:
		info.Copy = &CopyInfo{Waiting: true, Hostname: s.WaitingHost, At: s.ChallengeAt}
		return nil
	case err != nil && !errors.Is(err, store.ErrNotFound):
		return err
	}
	r, err := tx.Refusal(info.ID)
	switch {
	case errors.Is(err, store.ErrNotFound):
		return nil
	case err != nil:
		return err
	}
	info.Copy = &CopyInfo{Code: r.Code, Hostname: r.Hostname, SameMachine: r.SameMachine, At: r.At}
	return nil
}

// phoneHealth is Health for a phone: what its hubs hear of it. A phone
// sends only while its tunnel is on, so one not heard from is idle, not
// failing.
func phoneHealth(n NodeInfo) (string, string) {
	switch {
	case !n.Enrolled:
		return proto.HealthOff, "no profile yet"
	case !n.InSync:
		return proto.HealthWarn, "profile out of date"
	case n.LastHeard == 0:
		return proto.HealthOff, "not heard from yet"
	case !n.Alive:
		return proto.HealthOff, "idle"
	}
	return proto.HealthOK, "tunnel on"
}

// Seen is when the node was last heard of: its heartbeat, or for a phone
// the latest packet or handshake a hub reported from it.
func (n NodeInfo) Seen() int64 {
	if n.Role == string(proto.RolePhone) {
		return n.LastHeard
	}
	return n.LastSeen
}

// SeenLabel is what the pages show of when a node or peer was last heard
// from (amendment A59): "alive" while it is, else when it was last seen,
// or "never".
func SeenLabel(alive bool, at int64, now time.Time) string {
	switch {
	case alive:
		return "alive"
	case at == 0:
		return "never"
	}
	d := max(now.Sub(time.Unix(at, 0)).Round(time.Second), 0)
	return "last seen " + d.String() + " ago"
}
