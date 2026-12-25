# Critical review - vpn-mesh-utility (meshctl)

Date: 2026-12-25
Commit: 73af389 on main, working tree dirty
Previous report: none
Scope: all areas, the working tree with its uncommitted changes (amendments A62, A63, A64)
Stacks: Go, bash and PowerShell scripts, GitHub Actions, containers; checklists core, go, bash, github-actions, containers, node (for the web UI's scripts)
Graph: reused; 4444 nodes, 22161 links, 151 communities (built at 02de387; refreshing it is the owner's task)
Dynamic checks: `./scripts/dev.sh all scan`, run by the owner (build and vet passed; test stopped on a file added during the run)

## Summary

| Severity | New | Still open | Fixed since last | Total open |
|---|---|---|---|---|
| Blocker | 1 | 0 | 0 | 1 |
| Major | 4 | 0 | 0 | 4 |
| Minor | 23 | 0 | 0 | 23 |
| Nit | 7 | 0 | 0 | 7 |
| Suspected (uncounted) | 3 | 0 | 0 | 3 |

The project is in good order for its size: clear module boundaries that a test enforces, one place
for input checks, a pure planner, and errors that say what to do. The findings sit at the edges of
the design, where one part counts on another that does not hold. What matters most: the
second factor can be guessed without limit by whoever has the password; sign-in requests can hold
up the whole control plane; a hub whose policy step fails at start relays unfiltered; and a laptop
that starts before its network has no exit and no mesh DNS for minutes. This is the first run, so
there is no trend.

Second look, same day: every finding was read again by an independent reader told to refute it
(Opus for the blocker and the majors, a tie-breaker where the two disagreed). Of 40 findings, 35
hold, 3 stay unproven until a live check, and 2 were withdrawn (CR-0007, CR-0029; see Accepted).
Four majors were lowered to minor (CR-0004, CR-0005, CR-0012, CR-0027) and three minors to nit.
Two suggested patches were wrong and are corrected here (CR-0004, CR-0005). Each finding carries
a "Second look" line.

## Top risks

1. CR-0002 [blocker] A correct password clears the count of wrong authenticator codes, so the second factor has no limit - internal/server/auth/auth.go:138-142. Wrong codes are counted in the same two maps that Login empties after the password alone.
2. CR-0003 [major] A version that only turns containers on or off is shown as no change and cannot be rolled back in the web UI - internal/server/versions/versions.go:69-92. `fields` leaves out container_subnet (and mode).
3. CR-0006 [major] A failing mesh firewall step leaves the new peers, routes and forwarding live without their policy - internal/agent/apply/apply.go:412-433. The comment counts on safe apply to put the previous config back, but safe apply is armed only after Apply succeeded, and nothing else undoes steps 2 to 7.
4. CR-0011 [major] Password hashing runs inside the only database transaction, so sign-in requests can stall the control plane - internal/server/auth/auth.go:105-141. Each POST /login holds the single connection for one argon2id hash (64 MiB, t=3), for unknown users too; heartbeats, config fetches and the UI wait behind it.
5. CR-0013 [major] A cached config that fails to apply at start is not tried again while the control plane is away - internal/agent/agent.go:449-456. Every retry path starts from r.applied, which a failed apply never sets.

## Findings by area

### design

#### CR-0001 [minor] [new] The node edit page writes back every field, so a stale form undoes concurrent changes

Location: internal/server/ui/pages.go:465-525
Confidence: verified
Evidence:

    internal/server/ui/pages.go:
      469      if ip := strings.TrimSpace(r.PostFormValue("mesh_ip")); ip != "" && ip != cur.Node.MeshIP {
      470          req.MeshIP = &ip
      471      }
    internal/server/ui/pages.go:
      502      } else {
      503          hub := r.PostFormValue("hub")
      504          req.Hub = &hub
      505          // A phone's exit is its profile's, not a setting.
      506          if cur.Node.Role != string(proto.RolePhone) {
      507              exit := r.PostFormValue("exit")
      508              req.Exit = &exit
      509          }

Why it matters: The form is compared with the node as it is at the POST, not with what the page showed. An operator who opens a spoke's page, during which its user runs `meshctl exit off`, and then saves only an MTU, turns the dead exit back on, audited as the operator's change. A concurrent `node set --mesh-ip` is reverted the same way.

Second look: Confirmed.

Change: Carry the node's config version (or the shown values) in the form; set only the fields that differ from what was shown, or refuse a save from an older version and show the current one.

### correctness

#### CR-0002 [blocker] [new] A correct password clears the count of wrong authenticator codes, so the second factor has no limit

Location: internal/server/auth/auth.go:138-142, internal/server/auth/auth.go:194-243, internal/server/auth/lockout.go:84-90
Confidence: verified
Evidence:

    internal/server/auth/auth.go:
      138      if !found || !ok || u.Disabled {
      139          s.lock.Fail(ip, username, now)
      140          return Pending{}, ErrBadLogin
      141      }
      142      s.lock.Succeed(ip, username)
    internal/server/auth/lockout.go:
       84  // Succeed clears the counters of a successful sign-in.
       85  func (l *Lockout) Succeed(ip, user string) {
       86      l.mu.Lock()
       87      defer l.mu.Unlock()
       88      delete(l.ips, ip)
       89      delete(l.users, strings.ToLower(user))
       90  }

Why it matters: Wrong codes are counted in the same two maps that Login empties after the password alone. Whoever has the password sends 4 wrong codes, signs in again (both counters are gone), sends 4 more, and so on: neither the 5-per-address nor the 20-per-username lockout ever starts, nothing else limits POST /login/totp, and three codes in a million are valid at a time. The second factor exists for exactly this case.

Second look: Confirmed as blocker. Nothing else limits POST /login/totp (the rate limiter is for joins only), and docs/security.md promises the two limits. The patch reads right and no existing test breaks by reading; add the new test's row to docs/test.md.

Suggested patch (not applied):

```diff
--- a/internal/server/auth/auth.go
+++ b/internal/server/auth/auth.go
@@ -139,7 +139,8 @@
 		s.lock.Fail(ip, username, now)
 		return Pending{}, ErrBadLogin
 	}
-	s.lock.Succeed(ip, username)
+	// The failure counts stay until the second factor passes: cleared here,
+	// they would let whoever has the password guess codes without end.
 	cookie, sess, err := s.create(ctx, u, now)
 	if err != nil {
 		return Pending{}, err
@@ -335,6 +336,7 @@
 	if err != nil {
 		return Session{}, err
 	}
+	s.lock.Succeed(ip, out.Username)
 	return out, nil
 }
 
--- a/internal/server/auth/auth_test.go
+++ b/internal/server/auth/auth_test.go
@@ -165,6 +165,28 @@
 	}
 }
 
+// The right password does not forgive wrong codes: signing in again between
+// guesses would otherwise leave the second factor without a limit.
+func TestAPasswordDoesNotForgiveWrongCodes(t *testing.T) {
+	r := newRig(t)
+	ctx := context.Background()
+	r.enroll(t)
+	r.clock.Advance(time.Minute)
+	for i := 0; i < ipFailures; i++ {
+		p, err := r.svc.Login(ctx, ip, "admin", password)
+		if err != nil {
+			t.Fatalf("sign-in %d = %v", i+1, err)
+		}
+		if _, err := r.svc.SecondFactor(ctx, ip, p.Cookie, "000000"); !errors.Is(err, ErrBadCode) {
+			t.Fatalf("wrong code %d = %v", i+1, err)
+		}
+	}
+	var le *LockoutError
+	if _, err := r.svc.Login(ctx, ip, "admin", password); !errors.As(err, &le) {
+		t.Fatalf("a sign-in after %d wrong codes = %v, want a lockout", ipFailures, err)
+	}
+}
+
 func TestLoginUpgradesAnOldHash(t *testing.T) {
 	r := newRig(t)
 	old := HashPassword(password, Params{Time: 2, MemoryKiB: 32, Threads: 1})
```

#### CR-0003 [major] [new] A version that only turns containers on or off is shown as no change and cannot be rolled back in the web UI

Location: internal/server/versions/versions.go:69-92, internal/server/ui/pages.go:726-727
Confidence: verified
Evidence:

    internal/server/versions/versions.go:
       85          {"mtu", strconv.Itoa(n.MTU)},
       86          {"enrolled", strconv.FormatBool(n.Enrolled)},
       87          {"disabled", strconv.FormatBool(n.Disabled)},
       88          {"wg_public_key", fingerprint(n.WGPubKey)},
       89          {"identity_public_key", fingerprint(n.IdentityPubKey)},
       90          {"container_subnet6", n.ContainerSubnet6},
       91      }
       92  }
    internal/server/ui/pages.go:
      726          d.Change, d.Rollback = versions.Compare(prev, snap), versions.Compare(cur, snap)
      727          d.Current = d.Rollback.Empty()

Why it matters: `fields` leaves out container_subnet (and mode). `node set --containers` writes a version whose only change is container_subnet: its page says nothing changed, and the version before it is shown as what the mesh matches now, without a rollback button.

Second look: Confirmed, at the low end of major. The web UI is the only rollback route, so nothing makes up for it. The mode half matters only for imports. The patch reads right.

Suggested patch (not applied):

```diff
--- a/internal/server/versions/versions.go
+++ b/internal/server/versions/versions.go
@@ -5,12 +5,14 @@
 package versions
 
 import (
+	"cmp"
 	"fmt"
 	"slices"
 	"sort"
 	"strconv"
 	"strings"
 
+	"github.com/hafio/vpn-mesh-utility/internal/proto"
 	"github.com/hafio/vpn-mesh-utility/internal/server/store"
 )
 
@@ -87,6 +89,8 @@
 		{"disabled", strconv.FormatBool(n.Disabled)},
 		{"wg_public_key", fingerprint(n.WGPubKey)},
 		{"identity_public_key", fingerprint(n.IdentityPubKey)},
+		{"mode", cmp.Or(n.Mode, proto.ModeHost)},
+		{"container_subnet", n.ContainerSubnet},
 		{"container_subnet6", n.ContainerSubnet6},
 	}
 }
```

#### CR-0006 [major] [new] A failing mesh firewall step leaves the new peers, routes and forwarding live without their policy

Location: internal/agent/apply/apply.go:412-433, internal/agent/apply/apply.go:485-498, internal/agent/agent.go:928-937
Confidence: verified
Evidence:

    internal/agent/apply/apply.go:
      485      // 8. The mesh firewall: fatal, so a server never runs a config whose
      486      // policy it does not enforce (safe apply puts the previous one back).
      487      if rules != nil {
      488          if e.d.MeshFirewall == nil {
      489              return fail(StepPolicy, errors.New("this node enforces no mesh firewall, but its config has a policy (only hubs do)"))
      490          }
      491          n, err := e.d.MeshFirewall.Sync(rules)
      492          res.Changes += n
      493          if err != nil {
      494              return fail(StepPolicy, err)
      495          }
      496      }
      497      // 9. Firewall: optional.
      498      firewallFailed := false
    internal/agent/agent.go:
      929      r.mu.Lock()
      930      if err != nil {
      931          r.failedHash, r.failedAt = hash, r.d.Now()
      932          r.errs = []string{err.Error()}
      933          r.mu.Unlock()
      934          r.log.Error("config not applied; the previous one stays in place", "version", cfg.Version, "source", source, "err", err)
      935          kick(r.statusKick)
      936          return
      937      }

Why it matters: The comment counts on safe apply to put the previous config back, but safe apply is armed only after Apply succeeded, and nothing else undoes steps 2 to 7. At runtime the old table filters the new peers until the drift check reapplies the previous config (up to 5 minutes) while the log says the previous config stays in place. At boot there is no previous table: a hub whose nft step fails forwards spoke to spoke unfiltered, and nothing retries while the control plane is away.

Second look: Confirmed as major, for the start-up case: nftables tables do not survive a reboot while firewalld's permanent accept rules do, so a hub whose policy step fails at start relays unfiltered. The runtime half alone would be minor (the old table ends in drop). docs/security.md:363-364 repeats the wrong promise. No nft rule names the interface, so moving the policy step before the peers looks feasible.

Change: On an error in step 8 fail closed: with no table of the agent's in place, take the peers (or the link) down; otherwise reapply the previous config at once. Correct the comment and the log line. Moving the policy step before the peers step would close most of the window for a config that only adds.

#### CR-0004 [minor] [new] A rollback or import is refused when an address moved from one node to another

Location: internal/server/store/snapshot.go:209-246, internal/server/store/migrations/0001_init.sql:49-50, internal/server/store/migrations/0003_containers.sql:6
Confidence: verified
Evidence:

    internal/server/store/snapshot.go:
      227              _, err = t.exec(`UPDATE nodes SET name = ?, role = ?, mesh_ip = ?, endpoint = ?, listen_port = ?, can_exit = ?,
      228                      keepalive = ?, mtu = ?, disabled = ?, mode = ?, container_subnet = ?,
      229                      mesh_ip6 = ?, ip_family = ?, endpoint6 = ?, container_subnet6 = ?, tcp_port = ?,
      230                      primary_hub_id = NULL, exit_via = NULL
      231                  WHERE id = ?`, n.Name, role, nullStr(n.MeshIP), n.Endpoint, n.ListenPort, boolInt(n.CanExit),
      232                  ka, n.MTU, boolInt(n.Disabled), mode, n.ContainerSubnet,
      233                  nullStr(n.MeshIP6), family, n.Endpoint6, n.ContainerSubnet6, n.TCPPort, n.ID)
      234          } else {
    internal/server/store/migrations/0003_containers.sql:
        6  CREATE UNIQUE INDEX nodes_container_subnet ON nodes (mesh_id, container_subnet) WHERE container_subnet != '';

Why it matters: Restore updates the nodes one at a time, and the unique indexes on mesh_ip, mesh_ip6 and the two container subnets are checked at every statement. Example: vps-1 gives its containers' /24 up, vps-2 is then given the lowest free one, the same /24. Rolling back sets vps-1's while vps-2 still holds it: the whole rollback fails, although the state it leads to is valid. Swapped mesh addresses and `meshctl import` fail the same way.

Second look: Confirmed, lowered from major to minor: it needs an address to move between two nodes that both exist in the target version, to the higher id (or a true swap); it fails loudly, changes nothing, and has a workaround (free the address on the holding node first). THE FIRST PATCH WAS WRONG and is replaced below: mesh_ip = NULL fails on a database created before M8, where the column is still NOT NULL (0001_init.sql:3-6), so every rollback there would have failed.

Suggested patch (not applied):

```diff
--- a/internal/server/store/snapshot.go
+++ b/internal/server/store/snapshot.go
@@ -206,6 +206,14 @@
 		}
 		exists[n.ID] = true
 	}
+	// An address may have moved from one node to another since s, and the
+	// unique indexes are checked row by row: free them all before any is set.
+	// mesh_ip gets a placeholder of its own, not NULL: a database from before
+	// M8 still has it NOT NULL (0001). Pass 1 writes every row left here.
+	if _, err := t.exec(`UPDATE nodes SET mesh_ip = 'restore-' || id, mesh_ip6 = NULL, container_subnet = '', container_subnet6 = ''
+			WHERE mesh_id = ?`, t.mesh); err != nil {
+		return fmt.Errorf("restore: free the nodes' addresses: %w", err)
+	}
 	// Pass 1: rows without cross-references (a node may point at one that is
 	// restored later in the list).
 	for _, n := range s.Nodes {
```

Change: With it: tests for a container /24 that moved to a higher id and for swapped mesh addresses.

#### CR-0005 [minor] [new] Hubs with only an IPv6 endpoint never fail over and cannot serve phones

Location: internal/server/api/failover.go:135-143, internal/server/api/phone.go:32-36
Confidence: verified
Evidence:

    internal/server/api/failover.go:
      135              if n.Role != string(proto.RoleHub) || !n.Enrolled || n.Disabled || n.Endpoint == "" {
    internal/server/api/phone.go:
       34  func reachable(n store.Node) bool {
       35      return n.Role == string(proto.RoleHub) && n.Enrolled && !n.Disabled && n.WGPubKey != "" && n.Endpoint != ""
       36  }

Why it matters: The planner takes a hub with either endpoint (planner.go:348), and an IPv6-only hub is supported (A46). The failover monitor skips it as no hub, so when it dies the pairs it relays never move (A40), and a phone's profile is refused with it as the only hub or as the exit.

Second look: Confirmed, lowered from major to minor: it needs a hub with no IPv4 endpoint at all (major again if one is planned). Also found: relay() can move pairs ONTO such a dead hub, since it never counts as down. THE PHONE HALF OF THE FIRST PATCH WAS WRONG and is withdrawn: reachable() does not look at the phone's own family, so an IPv4-only phone would get a 'via exit' profile with no full tunnel through an IPv6-only exit, where today it gets a clean refusal. The failover half stands.

Suggested patch (not applied):

```diff
--- a/internal/server/api/failover.go
+++ b/internal/server/api/failover.go
@@ -132,7 +132,7 @@
 		}
 		for _, n := range nodes {
 			cur := hubState{down: n.DownSince, healthy: n.HealthySince}
-			if n.Role != string(proto.RoleHub) || !n.Enrolled || n.Disabled || n.Endpoint == "" {
+			if n.Role != string(proto.RoleHub) || !n.Enrolled || n.Disabled || (n.Endpoint == "" && n.Endpoint6 == "") {
 				if cur != (hubState{}) {
 					// Not a hub any more: it relays nothing, so nothing moves.
 					if err := tx.SetHubState(n.ID, 0, 0); err != nil {
```

Change: For phones (not in the diff): in Nodes.Phone, before the key is stored, judge the hubs against this phone: an endpoint in a family the phone dials and a shared mesh family, for the hub the planner will pick and for the exit; refuse with the 409 otherwise. Tests for an IPv6-only hub in failover and for both phone families.

#### CR-0008 [minor] [new] The overlap check tells a user of one mesh the names, networks and domains of the others

Location: internal/server/api/meshes.go:558-576, internal/server/ui/ui.go:165-168
Confidence: verified
Evidence:

    internal/server/api/meshes.go:
      561      case a.v4.IsValid() && b.v4.IsValid() && a.v4.Overlaps(b.v4):
      562          return fmt.Sprintf("its IPv4 network %s overlaps mesh %s's %s", a.v4, b.name, b.v4)
      563      case a.v6.IsValid() && b.v6.IsValid() && a.v6.Overlaps(b.v6):
      564          return fmt.Sprintf("its IPv6 prefix %s overlaps mesh %s's %s", a.v6, b.name, b.v6)
      565      }
      566      for _, d := range a.domains {
      567          for _, e := range b.domains {
      568              if d == e || strings.HasSuffix(d, "."+e) || strings.HasSuffix(e, "."+d) {
      569                  return fmt.Sprintf("its DNS domain %s is mesh %s's %s, inside it or around it", d, b.name, e)
      570              }
      571          }
      572      }

Why it matters: Access by grant (A49) answers 404 for a mesh a user may not manage, 'so a user learns no mesh they were not granted'. The same user can post a DNS domain or an IPv6 prefix on their own mesh's Settings page and read another mesh's name and network in the refusal.

Second look: Confirmed.

Change: Name the other mesh only to an admin and the CLI; say 'another mesh of this control plane' to anyone else.

#### CR-0009 [minor] [new] The agent remembers a control plane address at the TCP connect, before TLS proves whose it is

Location: internal/agent/ctrldial/dial.go:112-127, internal/agent/ctrldial/dial.go:180-192
Confidence: verified
Evidence:

    internal/agent/ctrldial/dial.go:
      112      conn, err := d.try(first, network, addr)
      113      if err == nil {
      114          d.reached(conn)
      115          return conn, nil
      116      }

Why it matters: Uncommitted (A62). A captive portal or wrong DNS answer that accepts the connection is put first in server.json. TLS then refuses it, so nothing is disclosed, but while DNS is down every dial connects to that address first, fails TLS and never reaches the good ones behind it; four such answers push all good ones out.

Second look: Confirmed, narrower than it reads: the name is dialled first, so any later good connection puts the good address back in front.

Change: Remember the address when the TLS handshake (or the first signed answer) succeeds, and move an address to the end when its handshake fails.

### resilience

#### CR-0011 [major] [new] Password hashing runs inside the only database transaction, so sign-in requests can stall the control plane

Location: internal/server/auth/auth.go:105-141, internal/server/store/store.go:83, internal/server/auth/password.go:27
Confidence: verified
Evidence:

    internal/server/auth/auth.go:
      107      if err := s.lock.Check(ip, username, now); err != nil {
      108          return Pending{}, err
      109      }
      110      var (
      111          u      store.User
      112          found  bool
      113          ok     bool
      114          rehash bool
      115      )
      116      err := s.db.Tx(ctx, func(tx *store.Tx) error {
      117          var err error
      118          u, err = tx.UserByName(username)
      119          switch {
      120          case errors.Is(err, store.ErrNotFound):
      121              _, _, _ = VerifyPassword(s.dummy, password, s.params) // equal time for unknown users
      122              return nil
      123          case err != nil:
      124              return err
    internal/server/store/store.go:
       83      db.SetMaxOpenConns(1)

Why it matters: Each POST /login holds the single connection for one argon2id hash (64 MiB, t=3), for unknown users too; heartbeats, config fetches and the UI wait behind it. The lockout is checked before and counted after, so a burst from one address passes the check as a whole: hundreds of requests queue hundreds of hashes, and nodes show dead after 45 s without a heartbeat. The same gap allows more than 5 guesses per lockout.

Second look: Confirmed, at the low end of major. Not in the first report: POST /login needs the right Origin header, which keeps generic bots out, and tunnels keep running while it stalls. For the fix: the semaphore must be 1 or 2 (the stack caps the control plane at 256M); 'take it back on success' must remove only that attempt, or it reopens CR-0002; ChangePassword and SetPassword hash inside a transaction too.

Change: Read the user in a short transaction, hash outside it behind a small semaphore (refuse when it is full), count the attempt when it is checked and take it back on success; write the rehash in a second transaction.

#### CR-0013 [major] [new] A cached config that fails to apply at start is not tried again while the control plane is away

Location: internal/agent/agent.go:449-456, internal/agent/agent.go:929-937, internal/agent/agent.go:1100-1108
Confidence: verified
Evidence:

    internal/agent/agent.go:
      930      if err != nil {
      931          r.failedHash, r.failedAt = hash, r.d.Now()
      932          r.errs = []string{err.Error()}
      933          r.mu.Unlock()
      934          r.log.Error("config not applied; the previous one stays in place", "version", cfg.Version, "source", source, "err", err)
      935          kick(r.statusKick)
      936          return
    internal/agent/agent.go:
     1104      cfg := r.applied
     1105      r.mu.Unlock()
     1106      if cfg == nil {
     1107          return apply.Result{}, nil
     1108      }

Why it matters: Every retry path starts from r.applied, which a failed apply never sets. A laptop whose agent starts before Wi-Fi has a default route fails the exit step, so the firewall, DNS and fallback steps never run; when the network arrives nothing applies the config again until the control plane answers or the agent restarts.

Second look: Confirmed as major, and wider than reported: with a healthy control plane too, the same config is skipped for five minutes (failedHash, retryFailed), so a laptop that starts before its Wi-Fi has no exit and no mesh DNS for 5 to 6 minutes. Wording: a spoke has no firewall step; what it loses is the exit and DNS, the tunnel itself is up. For the fix: a short backoff for a config that failed at start, or a retry when the default route appears; keep source 'cache' and respect rejectedHash.

Change: Keep the config that failed at start and let the drift check retry it until it applies or a newer one arrives.

#### CR-0012 [minor] [new] The heartbeat loop waits for a session, which stops endpoint failover, the TCP fallback and hub probes

Location: internal/agent/agent.go:1404-1414, internal/agent/client/client.go:351-360, internal/agent/client/client.go:536
Confidence: verified
Evidence:

    internal/agent/agent.go:
     1404          // A hub that sends nothing on one way is tried on its next (M8,
     1405          // amendments A57, A59), at every heartbeat, whether the server
     1406          // answers or not; the same call samples what each peer sent.
     1407          r.failover()
     1408          sentAt := r.d.Now()
     1409          rep := r.report()
     1410          resp, err := r.cl.Status(ctx, rep)
     1411          if err != nil {
     1412              r.serverError("status report", err)
     1413              continue
     1414          }
    internal/agent/client/client.go:
      355      if !wait && !c.HasSession() {
      356          return nil, 0, nil, nil, ErrNoSession
      357      }
      358      if err := c.waitSession(ctx); err != nil {
      359          return nil, 0, nil, nil, err
      360      }

Why it matters: The comment promises failover 'whether the server answers or not', but Status waits without a deadline until a hello succeeds. A cleanly stopped agent has no usable session at its next start. If the control plane cannot be reached then, the cached config is applied, failover runs once (it needs two samples) and the loop hangs: a spoke on a network that blocks UDP never moves to TCP, and hubs are not probed (A63), without a log line.

Second look: Confirmed, lowered from major to minor: it needs a clean stop whose goodbye was heard, then a start with the control plane unreachable, and a hub whose first endpoint does not work. A session that was carried over and not released fails fast, and failover works then.

Change: Run failover and the probes whether or not a report can be sent: skip Status while !r.cl.HasSession(), or give them their own ticker.

#### CR-0014 [minor] [new] One mesh whose plan has errors stops relay failover for the meshes after it

Location: internal/server/api/failover.go:164-175
Confidence: verified
Evidence:

    internal/server/api/failover.go:
      164      for _, m := range moves {
      165          action, detail := "relay.restore", map[string]any{"down_since": m.node.DownSince}
      166          if m.next.down != 0 {
      167              action, detail = "relay.failover", map[string]any{"last_seen": m.lastSeen}
      168          }
      169          res, err := f.Reconciler.Apply(ctx, Change{Mesh: m.node.MeshID, Actor: "system", Action: action, Target: m.node.Name, Detail: detail},
      170              func(tx *store.MeshTx, _ *Change) error {
      171                  return tx.SetHubState(m.node.ID, m.next.down, m.next.healthy)
      172              })
      173          if err != nil {
      174              return err
      175          }

Why it matters: The loop returns at the first failed write. That mesh's hub stays marked as up, so the next check fails at the same place, and a dead hub in a later mesh is never moved off.

Second look: Confirmed; the patch reads right.

Suggested patch (not applied):

```diff
--- a/internal/server/api/failover.go
+++ b/internal/server/api/failover.go
@@ -3,6 +3,7 @@
 import (
 	"context"
 	"errors"
+	"fmt"
 	"log/slog"
 	"time"
 
@@ -161,6 +162,7 @@
 	if err != nil {
 		return err
 	}
+	var failed []error // one mesh's trouble must not keep the others' hubs waiting
 	for _, m := range moves {
 		action, detail := "relay.restore", map[string]any{"down_since": m.node.DownSince}
 		if m.next.down != 0 {
@@ -171,7 +173,8 @@
 				return tx.SetHubState(m.node.ID, m.next.down, m.next.healthy)
 			})
 		if err != nil {
-			return err
+			failed = append(failed, fmt.Errorf("%s of hub %s: %w", action, m.node.Name, err))
+			continue
 		}
 		if m.next.down != 0 {
 			f.Log.Warn("relay failover: a hub is down (no heartbeat, and no node hears from it); the pairs it relays go through other hubs",
@@ -180,5 +183,5 @@
 			f.Log.Info("relay failover: a hub is back; its pairs relay through it again", "hub", m.node.Name, "version", res.Version)
 		}
 	}
-	return nil
+	return errors.Join(failed...)
 }
```

#### CR-0015 [minor] [new] A heartbeat is dropped whole when its address families cannot be written

Location: internal/server/api/agent.go:468-478
Confidence: verified
Evidence:

    internal/server/api/agent.go:
      470      if fams := hostFamilies(rep.Families); fams != node.HostFamilies {
      471          actor := "node:" + strconv.FormatInt(node.ID, 10)
      472          ch := Change{Mesh: node.MeshID, Actor: actor, Action: "node.families", Target: node.Name, Detail: map[string]any{"families": fams}}
      473          set := func(tx *store.MeshTx, _ *Change) error { return tx.SetHostFamilies(node.ID, fams) }
      474          if _, err := a.Reconciler.Apply(r.Context(), ch, set); err != nil {
      475              a.fail(w, r, err)
      476              return
      477          }
      478      }

Why it matters: When the mesh's plan has errors, a node whose families changed gets an error for every heartbeat. Its last_seen is never updated, so a working node shows dead, and relay failover may judge a working hub by it.

Second look: Confirmed.

Change: Log the failed change and record the heartbeat all the same; the difference is seen again at the next one.

#### CR-0016 [minor] [new] The TCP fallback listener stops at the first Accept error

Location: internal/agent/relay/server.go:182-192
Confidence: verified
Evidence:

    internal/agent/relay/server.go:
      184      for {
      185          c, err := l.ln.Accept()
      186          if err != nil {
      187              if !errors.Is(err, net.ErrClosed) {
      188                  l.log.Error("TCP fallback stopped taking connections; the next apply starts it again", "err", err)
      189              }
      190              return
      191          }
      192          if l.track(c) {

Why it matters: One 'too many open files' on this internet-facing port ends the listener until the next apply (up to 5 minutes), which cuts off every spoke that has only TCP.

Second look: Confirmed.

Change: Retry with a short, growing delay unless the error is net.ErrClosed, as net/http does.

### quality

No findings. Read: the uncommitted agent, web UI, script and style changes and the new packages closely; the rest searched for leftovers (TODO, FIXME) and stale wording.

### tests

#### CR-0018 [minor] [new] The Windows exit-mode sequence that fixes the routing loop has no tests

Location: internal/agent/wg/userspace_windows.go:206-330, internal/agent/wg/userspace_windows.go:476-515
Confidence: verified
Evidence:

    internal/agent/wg/userspace_windows.go:
      482      }
      483      // First, and whether or not the interface changed: another Wi-Fi network
      484      // usually keeps the interface but has a new gateway.
      485      switch n, err := syncDirect(u.luid, u.slot, u.direct); {
      486      case err != nil:
      487          u.log.Error("exit mode: could not move the direct routes to the new network", "err", err)
      488      case n > 0:

Why it matters: Uncommitted (A62). Only the pure route choice (exitmode.Direct) is tested. The order direct routes, bind, split defaults, its reverse, the cleanup after a partial failure and the resync on a network change can all regress with every gate green, on the Windows runner too.

Second look: Confirmed.

Change: Put the sequence behind a small interface for the route table and the socket, and drive it with a fake.

#### CR-0019 [minor] [new] No test notices when the control plane connection stops bypassing a dead exit

Location: internal/agent/agent.go:449-456, internal/agent/agent.go:724-731
Confidence: verified
Evidence:

    internal/agent/agent.go:
      726      plain := (&net.Dialer{Timeout: controlDialTimeout}).DialContext
      727      dial := plain
      728      if enr.Role == proto.RoleSpoke {
      729          dial = relay.Bypass{Mark: proto.FwMark}.Dialer().DialContext
      730      }
      731      return ctrldial.New(ctrldial.Options{Host: u.Hostname(), Dial: dial, Plain: plain, Known: known, Log: d.Log,

Why it matters: Uncommitted (A62). Dropping the role test or the Learn call before a cached exit fails no test, yet either brings back the exit that cannot be turned off.

Second look: Confirmed.

Change: Give the marked dial a seam as bypass() has, and add a test that starts from a cached config with an exit.

#### CR-0020 [nit] [new] The tests of the web UI scripts compare source text

Location: internal/server/ui/ui_test.go:1471-1484, internal/server/ui/phone_test.go:37-48
Confidence: verified
Evidence:

    internal/server/ui/ui_test.go:
     1472      js, err := fs.ReadFile(staticFS, "static/mobile.js")
     1473      if err != nil || !bytes.Contains(js, []byte(`const lists = "table:not(.facts):not(.matrix):not(.cards)";`)) {
     1474          t.Fatalf("mobile.js picks other tables (%v)", err)
     1475      }

Why it matters: Uncommitted (A64). They pin that the parts exist, not what they do; renaming a constant fails one, and a key sent off the page by a way not on the list would pass (the CSP's connect-src and img-src still stop it leaving this origin).

Second look: Confirmed.

Change: Accept it, or move the web UI checks to a browser run in e2e; the operator's look at a phone stays the real check.

### cicd

#### CR-0021 [minor] [new] The release binaries take their version from git describe, not from the tag

Location: .github/workflows/tag.yml:196-201, scripts/dev.sh:25-32
Confidence: verified
Evidence:

    .github/workflows/tag.yml:
      196        # same `build` task serves local use and cross-compilation.
      197        - name: Cross-compile
      198          env:
      199            TARGET_OS: ${{ matrix.target.os }}
      200            TARGET_ARCH: ${{ matrix.target.arch }}
      201          run: ./scripts/dev.sh build
    scripts/dev.sh:
       25  # never depends on git describe seeing history through a shallow checkout;
       26  # locally git describe is used, then "dev" when git or a repo is unavailable.
       27  # The value reaches -ldflags and an image tag, so it is held to a strict
       28  # charset here rather than trusted.
       29  if [[ -z "${VERSION:-}" ]]; then
       30    VERSION="$(git -C "${REPO_ROOT}" describe --tags --always --dirty 2>/dev/null || true)"
       31    [[ -z "${VERSION}" ]] && VERSION="dev"

Why it matters: dev.sh says the release workflow exports VERSION; the binaries job does not. With a release candidate and the final tag on one commit, git describe may name the candidate: the binaries then say -rcN, and A61 calls their agents outdated.

Second look: Confirmed, but the example was partly off: with lightweight tags the final tag wins over a release candidate on the same commit. It goes wrong for a second candidate tagged on the first one's commit, or a re-run of a candidate after the final tag exists. The patch reads right; record it as a second divergence from the template in docs/developer.md.

Suggested patch (not applied):

```diff
--- a/.github/workflows/tag.yml
+++ b/.github/workflows/tag.yml
@@ -196,6 +196,7 @@
       # same `build` task serves local use and cross-compilation.
       - name: Cross-compile
         env:
+          VERSION: ${{ github.ref_name }}
           TARGET_OS: ${{ matrix.target.os }}
           TARGET_ARCH: ${{ matrix.target.arch }}
         run: ./scripts/dev.sh build
```

#### CR-0022 [minor] [new] The release image gets its public tags before the scan and the binaries job have passed

Location: .github/workflows/tag.yml:135-176
Confidence: verified
Evidence:

    .github/workflows/tag.yml:
      145            push: true
      146            tags: ${{ steps.meta.outputs.tags }}
      147            labels: ${{ steps.meta.outputs.labels }}
    .github/workflows/tag.yml:
      157  
      158        # A second pass: `scan` in the gates job already failed the run on any
      159        # fixable CVE, but only this one sees the pushed multi-arch digest.
      160        # The image is live at this point, though no release will reference it,
      161        # so a failure here leaves it unreferenced rather than published.
      162        # The action, not `docker run aquasec/trivy:latest` -- a floating image

Why it matters: The version, minor and major tags are pushed with the build; the Trivy gate runs on the result. An image that fails it is already what `:1` gives, contrary to the comment that it is 'unreferenced rather than published'. The arm64 image is scanned nowhere before that.

Second look: Confirmed, and wider: metadata-action's default also pushes `latest` for a release tag.

Change: Push by digest, scan the digest, then add the tags in a last step that needs the scan and the binaries job; at least correct the comment.

#### CR-0023 [minor] [new] Trivy runs as an unpinned latest image with the Docker socket

Location: scripts/dev.sh:144-156, scripts/dev.ps1:244, .github/workflows/tag.yml:170
Confidence: verified
Evidence:

    scripts/dev.sh:
      150      cap docker run --rm --pull=always -e NO_COLOR=1 \
      151        -v /var/run/docker.sock:/var/run/docker.sock \
      152        aquasec/trivy:latest image --quiet --exit-code 1 \
      153        --severity HIGH,CRITICAL --ignore-unfixed "$1"

Why it matters: The house rule is exact pins. Whatever `latest` is that day gets the Docker daemon, which is root on the machine, and a gate can change its verdict without a change here.

Second look: Confirmed as minor after a tie-break, but narrower: the floating tag itself is the recorded convention (the init-devops skill's 'one deliberate float'). What that does not cover is this repository's own addition, the Docker socket handed to it. Owner's choice: record it as accepted in docs/security.md, or pin the image and drop the mount.

Change: Pin the image by digest and the action's trivy version, in all three places together.

#### CR-0024 [minor] [new] A failed cov run forgets the coverage floor

Location: scripts/dev.sh:68-70, scripts/dev.sh:88-95, scripts/dev.sh:221-238, scripts/dev.ps1:84-89
Confidence: verified
Evidence:

    scripts/dev.sh:
       68  # The previous coverage total is the floor (S5). Read it before any task runs,
       69  # because `cov` truncates its own log when it starts.
       70  PREV_COV="$(awk '/^total:/{v=$NF} END{print v}' "${LOG_DIR}/cov.log" 2>/dev/null || true)"
    scripts/dev.sh:
      225    cap go test -covermode=atomic -coverprofile="${prof}" -count=1 -timeout="${TEST_TIMEOUT}" ./... || return 1

Why it matters: The floor is the total in cov.log, which each run replaces first. One failing test leaves the log without a total, and the next run calls itself the baseline, so a drop goes unreported.

Second look: Confirmed.

Change: Write the inherited floor into the new log first and read either line, as the dev-script contract asks.

#### CR-0025 [minor] [new] dev.ps1 accepts task names dev.sh refuses and shows no output until a tool ends

Location: scripts/dev.ps1:147-157, scripts/dev.ps1:456-467
Confidence: verified
Evidence:

    scripts/dev.ps1:
      151    $out  = Use-Utf8 { & $exe @rest 2>&1 | ForEach-Object { Get-Text $_ } | Out-String -Width 4096 }
    scripts/dev.ps1:
      465    if (-not (Get-Command "Task-$task" -ErrorAction SilentlyContinue)) {
      466      Die "unknown task: $task (try: $ScriptName help)"
      467    }

Why it matters: Get-Command ignores case and expands wildcards, so `BUILD` runs in one script and fails in the other. The output of a step reaches the console and the log only when it ends, so a cancelled Windows run leaves an empty log.

Second look: Confirmed.

Change: Compare with a list of known tasks (-cnotcontains) and stream each line to the console and the log.

#### CR-0026 [nit] [new] The Windows leg of CI runs the tests without the race detector

Location: scripts/dev.ps1:64-68, .github/workflows/ci.yml:63-66
Confidence: verified
Evidence:

    scripts/dev.ps1:
       64  # -race needs cgo + a C compiler; OFF by default here, enable with
       65  # MESHCTL_RACE=1 (dev.sh defaults it on). `cov` never races.
       66  $RaceFlag = @()
       67  if ($env:MESHCTL_RACE -eq '1') { $RaceFlag = @('-race') }

Why it matters: The Windows-only code (sockets, routes, service, pipes) is concurrent and never runs under -race. The different default is documented, so this is a choice to look at again after A62.

Second look: Confirmed, lowered from minor to nit: a documented choice. One catch for the suggested change: the Windows leg is the only run without -race, and TestHashUsesTheSpecParameters hashes at full cost only without it.

Change: Set MESHCTL_RACE=1 on the Windows step (it needs gcc on the runner; the script should say so when there is none).

### build

#### CR-0027 [minor] [new] A failed update on Windows leaves the other meshes' agents stopped, and a second run does not start them

Location: deploy/update.ps1.tmpl:36-45, deploy/lib.ps1.tmpl:111-126, deploy/reinstall.ps1.tmpl:66-102, deploy/install.ps1.tmpl:46-55
Confidence: verified
Evidence:

    deploy/update.ps1.tmpl:
       35  
       36  $running = @(Get-Service -Name 'meshctl-agent-*' -ErrorAction SilentlyContinue | Where-Object { $_.Status -eq 'Running' } | ForEach-Object { $_.Name })
       37  $tmp = Get-Download
       38  try {
       39      $stopped = @(Install-Binary $tmp)
       40  } finally {
       41      Remove-Item -Force -ErrorAction SilentlyContinue -LiteralPath $tmp
       42  }
       43  foreach ($mesh in $installed) { Register-Agent $mesh ($running -contains "meshctl-agent-$mesh") }
       44  # What Install-Binary stopped and is no installed mesh's starts again.
       45  $stopped | Where-Object { $installed -notcontains ($_.Name -replace '^meshctl-agent-', '') } | Start-Service

Why it matters: Install-Binary stops every agent on the PC. If Register-Agent then fails for one mesh, the script ends there. A second run finds the new binary in place, stops nothing, reads the stopped services as 'was not running' and leaves them so. The PC stays off those meshes until a restart; reinstall.ps1 and install.ps1 have the same sequence.

Second look: Confirmed, lowered from major to minor: the trigger is a failing service operation, which is rare; the error shows, and Start-Service recovers it. Wider than reported: a PC with one mesh is hit too, and docs/operations.md section 13 ('running it again does no harm') is untrue here. For the fix: take the restart list before Install-Binary, whose own Stop-Service is outside its try.

Change: Start again in a finally block whatever Install-Binary stopped and is not running, and go on to the next mesh after a failure, failing at the end with the list.

#### CR-0028 [minor] [new] uninstall.sh does not stop an agent that is between two restarts

Location: deploy/lib.sh.tmpl:361-369, deploy/lib.sh.tmpl:307-312, deploy/meshctl-agent@.service:22-23
Confidence: verified
Evidence:

    deploy/lib.sh.tmpl:
      361  remove() {
      362    if [ "$systemd" = yes ]; then
      363      if systemctl is-active --quiet "$service"; then
      364        systemctl stop "$service"
      365      fi
      366      if systemctl is-enabled --quiet "$service" 2>/dev/null; then
      367        systemctl disable "$service" >/dev/null
      368      fi
      369    fi

Why it matters: A unit waiting for its restart is 'activating', which is-active does not count, so it is not stopped, and disabling it does not cancel the restart. A crashing agent, a likely reason to uninstall, can come back between the reset and the removal and put its tunnel and routes back.

Second look: Confirmed.

Change: Call `systemctl stop` whenever systemd runs: it cancels the pending restart and does no harm to a stopped unit. The script goldens change with it.

### interfaces

#### CR-0032 [minor] [new] The user commands ignore MESHCTL_DATA and create a new database in the wrong place

Location: cmd/meshctl/user.go:43-60, cmd/meshctl/user.go:66, cmd/meshctl/start.go:122-131
Confidence: verified
Evidence:

    cmd/meshctl/user.go:
       43          data := fs.String("data", "/data", "the server's data directory")
    cmd/meshctl/user.go:
       54          st, err := store.Open(ctx, filepath.Join(*data, server.DBFile), store.Options{Now: e.now})
       55          if err != nil {
       56              return err
       57          }
    cmd/meshctl/start.go:
      122  // startData is MESHCTL_DATA, else /data.
      123  func startData(e *env) (string, error) {
      124      d := e.getenv("MESHCTL_DATA")
      125      if d == "" {
      126          return "/data", nil
      127      }

Why it matters: In a control plane container with MESHCTL_DATA set to another directory, `meshctl user add admin` opens /data/mesh.db, creates it and reports success; the running control plane never sees that user. The other commands fail on a missing socket there.

Second look: Confirmed.

Change: Let --data default to MESHCTL_DATA, then /data, in the control plane's commands, and refuse a directory without mesh.db in `user`.

#### CR-0033 [minor] [new] An agent newer than the control plane can lose its heartbeats to an unknown field

Location: internal/server/api/api.go:298-304
Confidence: verified
Evidence:

    internal/server/api/api.go:
      298  // decodeJSON parses exactly one JSON value with no unknown fields: a field
      299  // this server does not know is a client bug, not something to ignore.
      300  func decodeJSON(body []byte, v any) error {
      301      dec := json.NewDecoder(bytes.NewReader(body))
      302      dec.DisallowUnknownFields()
      303      if err := dec.Decode(v); err != nil {
      304          return errorf(http.StatusBadRequest, proto.CodeBadRequest, "request body is not valid for this endpoint: %v", err)

Why it matters: Agents tolerate new fields from the control plane, but not the reverse. After a control plane rollback, or with a newer node image, the first new field in a status report turns every heartbeat into a 400: the node shows dead, and safe apply on a hub rolls every change back. Nothing uncommitted adds a field, so this is for the next one.

Second look: Confirmed; latent until a release adds a field.

Change: Ignore unknown fields on the signed agent routes (keep them refused on the admin API), or document and check that the control plane is updated first and never rolled back alone.

#### CR-0031 [nit] [new] `meshctl node rm` and `node token` act at once, where the web UI asks

Location: cmd/meshctl/node.go:501-520
Confidence: verified
Evidence:

    cmd/meshctl/node.go:
      510              c := client()
      511              call := map[string]func() (api.NodeChange, error){
      512                  "disable": func() (api.NodeChange, error) { return c.Disable(ctx, name) },
      513                  "enable":  func() (api.NodeChange, error) { return c.Enable(ctx, name) },
      514                  "rm":      func() (api.NodeChange, error) { return c.Remove(ctx, name) },
      515                  "token":   func() (api.NodeChange, error) { return c.Token(ctx, name) },
      516              }[verb]

Why it matters: Both cut a running node off for good. The web UI asks before a removal and before a token for a node seen in the last five minutes (A50); a mistyped name on the command line takes a hub off the mesh.

Second look: Confirmed, lowered from minor to nit: for `token` the difference is documented design, and a required --yes would change scripted use.

Change: Ask on a terminal and need --yes without one; for token only when the node was seen recently.

#### CR-0034 [nit] [new] `agent run --status-every` takes values it then ignores

Location: cmd/meshctl/agent.go:155-167, internal/agent/agent.go:1398-1403
Confidence: verified
Evidence:

    internal/agent/agent.go:
     1398          // The hello's heartbeat is the longest the control plane waits
     1399          // between two (amendment A50); --status-every may only shorten it.
     1400          if hb := time.Duration(r.cl.Session().Heartbeat) * time.Second; hb > 0 && hb < r.d.StatusEvery && hb != every {
     1401              every = hb
     1402              t.Reset(every)
     1403          }

Why it matters: Up to 5m is accepted, but the control plane's 20 s heartbeat always wins.

Second look: Confirmed.

Change: Say so in the flag's help, or cap it at the heartbeat (docs/commands.md follows by regen).

### observability

#### CR-0035 [minor] [new] The agent does not log that a hub or its exit went silent when there is one way to it

Location: internal/agent/apply/apply.go:694-696
Confidence: verified
Evidence:

    internal/agent/apply/apply.go:
      686          ways := []netip.AddrPort{primary}
      687          if fallback, err := netip.ParseAddrPort(p.Fallback); err == nil {
      688              ways = append(ways, fallback)
      689          }
      690          tcp := p.TCPPort != 0 && e.d.TCPClient != nil
      691          if tcp {
      692              ways = append(ways, netip.AddrPortFrom(primary.Addr(), uint16(p.TCPPort)))
      693          }
      694          if len(ways) == 1 {
      695              continue // nothing to fail over to
      696          }

Why it matters: Failover watches only peers with another way to go. When an exit hub with a single endpoint dies, the laptop loses its internet and agent.log says nothing, which made the incident of 2026-12-25 hard to read.

Second look: Confirmed.

Change: Log one warning when an asked hub goes silent and one line when it is back, naming the hub and whether it is the exit.

#### CR-0036 [minor] [new] Failed sign-ins and lockouts leave no trace

Location: internal/server/ui/login.go:30-40, internal/server/auth/auth.go:138-141
Confidence: verified
Evidence:

    internal/server/ui/login.go:
       32      p, err := u.Auth.Login(r.Context(), u.clientIP(r), name, r.PostFormValue("password"))
       33      if err != nil {
       34          status, msg := message(err)
       35          if status >= http.StatusInternalServerError {
       36              u.Log.Error("sign-in failed", "err", err)
       37          }
       38          u.show(w, r, auth.Session{}, status, "login", "", "Sign in", page{Error: msg, Data: loginData{Username: name, Setup: u.setupOpen(r)}})
       39          return
       40      }

Why it matters: The sign-in page is public. Password and code guessing, and an admin locked out by someone else's attempts, show nowhere; with the blocker above, nobody would have noticed.

Second look: Confirmed.

Change: Log a warning with the username and the client address (never the password or code) for a failure and when a lockout starts.

#### CR-0037 [nit] [new] A refused agent request is logged without the node or the address it came from

Location: internal/server/api/api.go:222-238
Confidence: verified
Evidence:

    internal/server/api/api.go:
      231          body.ServerTime = a.Now().Unix()
      232          w.Header().Set(proto.HeaderRefusalSignature, proto.SignRefusal(a.ConfigKey, signed.NodeID, ae.code, signed.Nonce, body.ServerTime))
      233      }
      234      if ae.status >= http.StatusInternalServerError {
      235          a.Log.Error("request failed", "method", r.Method, "path", r.URL.Path, "err", err)
      236      } else {
      237          a.Log.Info("request refused", "method", r.Method, "path", r.URL.Path, "status", ae.status, "code", ae.code, "reason", ae.msg)
      238      }

Why it matters: `clock_skew` and `unauthorized` refusals repeat in the log with only the path, so the operator cannot tell which node's clock is wrong.

Second look: Confirmed, lowered from minor to nit: most 'unauthorized' reasons name the node already; only clock skew and header failures do not.

Change: Add node_id when the headers parse, and the client address.

#### CR-0038 [nit] [new] Falling back to a remembered control plane address is logged only at debug

Location: internal/agent/ctrldial/dial.go:120-128
Confidence: verified
Evidence:

    internal/agent/ctrldial/dial.go:
      123          cancel()
      124          if aerr == nil {
      125              d.log.Debug("reached the control plane at a remembered address", "addr", a, "err", err)
      126              d.reached(conn)
      127              return conn, nil

Why it matters: Uncommitted (A62). It means that the name no longer leads to the control plane, which an operator would want to see once.

Second look: Confirmed.

Change: One info line when the agent starts to use a remembered address, and one when the name works again.

### conventions

#### CR-0039 [minor] [new] screenshot.png in the working tree shows the live hubs' addresses and public keys

Location: screenshot.png
Confidence: verified
Evidence: listed as untracked by `git status`; opened and looked at in this run.

Why it matters: It is untracked and not ignored: `git add -A` with the pending work would publish the hubs' public addresses, ports and public keys in the history. It shows no private key.

Second look: Confirmed.

Change: Move it out of the repository before committing.

#### CR-0040 [nit] [new] docs/test.md names a test that does not exist

Location: docs/test.md:507, internal/fsutil/fsutil_test.go:12
Confidence: verified
Evidence:

    internal/fsutil/fsutil_test.go:
       12  func TestWriteAtomicReplacesAndLeavesNoTempFiles(t *testing.T) {

Why it matters: The `state` row lists TestWriteAtomicLeavesNoTempFiles; the test is TestWriteAtomicReplacesAndLeavesNoTempFiles in fsutil.

Second look: Confirmed.

Change: Drop it from the row.

## Suspected (needs confirmation)

#### CR-0010 [major] [new] Linux exit mode may cut itself off on hosts with strict reverse path filtering

Location: internal/agent/exitmode/exitmode.go:1-15, internal/server/planner/planner.go:770-772
Confidence: suspected
Evidence:

    internal/agent/exitmode/exitmode.go:
        5  //    32764: from all lookup main suppress_prefixlength 0
        6  //    32765: not from all fwmark 0xca6c lookup 51820
        7  //    table 51820: default dev wg0
        8  //
        9  // The first rule keeps every specific route of the main table (the LAN, the
       10  // mesh /32s, the way to the server endpoints) and ignores only its default
       11  // route; the second sends what is left to table 51820, unless it carries the
       12  // interface's fwmark -- WireGuard's own UDP, which must take the normal path.
       13  // IPv6 gets the same two rules and a blackhole default in table 51820, so
       14  // exit mode never leaks IPv6 around the tunnel (amendment A11) -- or, when
       15  // the exit carries IPv6 (M8: ::/0 on its peer), a default dev wg0 there

Why it matters: The rules are wg-quick's, but wg-quick also restores the mark on incoming replies (CONNMARK), and the agent does not. With rp_filter 1 the kernel looks the reply's source up with mark 0, rule 32765 sends the lookup to the tunnel, the uplink does not match, and the packet is dropped: WireGuard's and, since A62, the control plane's. RHEL-family systems ship rp_filter = 1 (/usr/lib/sysctl.d/50-redhat.conf on the machine this review ran on); most others ship 2, which passes.

Second look: Still unproven, judged very likely (about 95%) from how the kernel's reverse path check works: wg-quick has the same problem without its CONNMARK rules, and rp_filter 2 passes. It needs the live check below, with console access, since a broken exit cannot be turned off through the control plane.

Change: Restore the mark on replies in the agent's nftables table, or have the exit step refuse (with the reason) while the uplink's effective rp_filter is 1.

To confirm: on a Linux spoke in exit mode: `sysctl net.ipv4.conf.all.rp_filter=1`, then look for new handshakes in `wg show`; `nstat -az TcpExtIPReversePathFilter` counts the drops.

#### CR-0017 [minor] [new] After a network change on Windows the tunnel socket may stay blocked while the drift check reports success

Location: internal/agent/wg/userspace_windows.go:407-413, internal/agent/wg/userspace_windows.go:489-505
Confidence: suspected
Evidence:

    internal/agent/wg/userspace_windows.go:
      407  func (u *userspace) bindExit(on bool) (int, error) {
      408      b, ok := u.bind.(conn.BindSocketToInterface)
      409      switch {
      410      case !ok && on:
      411          return 0, errors.New("exit mode: this WireGuard socket cannot be bound to an interface")
      412      case !ok, on == (u.watch != nil):
      413          return 0, nil // nothing to change: the callback keeps an "on" bound
    internal/agent/wg/userspace_windows.go:
      496          u.log.Warn("exit mode: the host has no default route now; the tunnel waits for one", "err", err)
      497          // Drop the IPv4 packets meanwhile, so they cannot loop into the
      498          // tunnel; bindLocked lifts this once there is a route again.
      499          if err := b.BindSocketToInterface4(0, true); err != nil {
      500              u.log.Error("exit mode: could not stop the tunnel's IPv4 packets", "err", err)
      501              return
      502          }
      503          u.exitIf4 = 0
      504          return
      505      }

Why it matters: Uncommitted (A62). Without a default route the socket drops its packets, and only another route notification lifts that. If the notification comes before the new interface counts as connected and none follows, the tunnel stays blocked: the drift check's SetExit returns early because the watch is set.

Second look: Still unproven. The code half is confirmed: only a route event lifts the block, and the drift check and 'restart tunnel' do not. Whether Windows can deliver the last route event before the interface counts as connected is open; more plausible with a static address or after sleep than on an ordinary Wi-Fi switch.

Change: When bindExit(true) finds the watch set, compare the default interfaces with the bound ones and bind again when they differ or the socket is blocked.

To confirm: switch between Wi-Fi and the hotspot repeatedly with the exit on; each switch should log 'the host's default route moved' or keep working without it.

#### CR-0030 [minor] [new] dev.ps1 may not build a Linux binary under Windows PowerShell 5.1

Location: scripts/dev.ps1:254-270
Confidence: suspected
Evidence:

    scripts/dev.ps1:
      256    $tags = ''
    scripts/dev.ps1:
      267    return (With-Env @{ CGO_ENABLED = '0'; GOOS = $os; GOARCH = $arch } {
      268      Cap go build -trimpath -tags $tags -ldflags "-s -w -X main.version=$Version" -o $out ./cmd/meshctl
      269    })

Why it matters: PowerShell 5.1 drops an empty argument to a program, so -tags would take -ldflags as its value. CI uses pwsh, where this works.

Second look: Still unproven, judged very likely (about 95%) from PowerShell's documented handling of empty arguments before 7.3.

Change: Add -tags only when there is one.

To confirm: `powershell.exe -File scripts/dev.ps1 dist` on Windows.

## Dynamic checks

`./scripts/dev.sh all scan`, run by the owner on 2026-12-25 at 21:38 (scripts/logs):

- build: exit 0 (linux/amd64).
- vet: exit 0 (go vet for linux and windows, staticcheck, gofmt), on the tree as it was at 21:38.
- test: exit 1. 40 packages passed, the agent's new ones among them (ctrldial, probe, exitmode,
  apply, state). Three did not build: internal/server/ui, internal/server and cmd/meshctl, with
  `internal/server/ui/render.go:23:3: invalid go:embed: build system did not map pattern:
  static/download.js`. That file and its embed line were added at 21:40:36, while the run that
  started at 21:40:08 was under way: the file list was older than the source. Not a defect in the
  tree; the run has to be repeated on a tree that stands still.
- cov, scan: not reached.

The web UI changes made after 21:40 (the profile downloads) have not been built or vetted. The
Windows code was vetted, not run. The suggested patches were checked with `git apply --check` only.

## Fixed since last report

First run.

## Accepted (not re-litigated)

- CR-0007 A key that a new token cut off returns when the node is removed and an older version is rolled back - Withdrawn on the second look: recorded design, not a defect. A50 promises only that a rollback keeps an EXISTING node's keys; a node the version re-creates gets the keys it had then (docs/operations.md, docs/test.md, TestKeyHistory, TestRestoreKeepsWhatTheNodeBrought). The report misquoted the promise. Left as a wording nit: the rollback confirmation could say that a re-created node returns with the keys it had in that version.
- CR-0029 uninstall.sh --data deletes another mesh's data when the mesh name is wrong - Withdrawn on the second look: nothing is deleted. The report stopped at locate(); remove() first runs meshctl agent reset --mesh <typed> --data <dir>, which refuses a data dir whose enrollment names another mesh (amendment A56, pinned by a test), and the script stops with 'nothing was deleted'. Left as a nit: the question could name the directory.
- CR-0020 The tests of the web UI scripts compare source text - Accepted by the owner on 2026-12-26: a browser run would be a new test dependency, and the owner's look at the pages on a phone stays the real check. To be looked at again after 2027-12-31.

## Coverage

- Areas reviewed: all ten; skipped: none
- How: five readers, one per group of areas (the control plane and the agent apart); then a second look at all 40 findings by nine independent readers told to refute them, and a tie-breaker for each of the seven they disputed
- Read closely: the uncommitted changes; internal/server/{api,auth,store,versions,export} (api segment.go, ipv6.go, health.go, downloads.go not); planner.go in part, check.go, alloc.go; internal/agent/{agent.go,apply,ctrldial,probe,exitmode,wg,relay,client,state,firewall}; cmd/meshctl; all of .github, scripts, Dockerfile and the deploy templates
- Sampled: agent dns, routes, names, containers; the web UI's templates; older tests; docs/security.md, docs/commands.md, docs/containers.md, docs/operations.md
- Not read: planner/segment.go, store/segments.go, agent policy compiler and nftables code, local UI pages, vendored htmx, most goldens
- Stacks with core checklist only: PowerShell (no checklist; compared with its bash twin)
- Dynamic checks not run: a complete test run, race on Windows, cov, scan
- Limits: the graph is one commit and the working tree behind; Windows and kernel behaviour was judged from the code and the documentation of both, not seen (CR-0010, CR-0017, CR-0030 wait for a live check); repository rules and variables on GitHub were not visible
