# meshctl — Design Spec

**Status:** Draft v0.2 -- 12 Oct 2026 (v0.1 plus the Amendments in S17) **Scope:** A self-hosted, single-binary WireGuard mesh utility with a web UI. It builds and operates the private network only. It does not publish, proxy or deploy any application.

---

## Contents

- [1. Problem](#1-problem)
- [2. Goals](#2-goals)
- [3. Non-goals](#3-non-goals)
- [4. Roles and topology](#4-roles-and-topology)
- [5. Architecture](#5-architecture)
- [6. Control plane](#6-control-plane)
  - [6.1 Enrollment](#61-enrollment)
  - [6.2 Request authentication](#62-request-authentication)
  - [6.3 Config sync](#63-config-sync)
  - [6.4 Safe apply](#64-safe-apply)
- [7. Agent](#7-agent)
  - [7.1 WireGuard backend](#71-wireguard-backend)
  - [7.2 Routes](#72-routes)
  - [7.3 Exit switching (spokes)](#73-exit-switching-spokes)
  - [7.4 DNS](#74-dns)
  - [7.5 Firewall rendering](#75-firewall-rendering)
  - [7.6 Local UI](#76-local-ui)
  - [7.7 Platform packaging](#77-platform-packaging)
- [8. Server](#8-server)
  - [8.1 Storage](#81-storage)
  - [8.2 Data model](#82-data-model)
  - [8.3 Web UI](#83-web-ui)
  - [8.4 Authentication](#84-authentication)
- [9. Security model](#9-security-model)
- [10. Requirements](#10-requirements)
  - [P0 -- must ship in v1](#p0--must-ship-in-v1)
  - [P1 -- fast follow](#p1--fast-follow)
  - [P2 -- design for, do not build](#p2--design-for-do-not-build)
- [11. CLI reference](#11-cli-reference)
- [12. Deployment](#12-deployment)
- [13. Build](#13-build)
- [14. Swarm notes (informational, not managed by meshctl)](#14-swarm-notes-informational-not-managed-by-meshctl)
- [15. Milestones](#15-milestones)
- [16. Open questions](#16-open-questions)
- [17. Amendments](#17-amendments)

## 1. Problem

Three VPS nodes need a private network for Docker Swarm. A home NAS behind CGNAT, a Windows laptop, a Linux laptop and phones need to join that network, and the laptops need to pick which VPS their internet traffic exits from. Today this means hand-written `wg0.conf` files on every node, manual key exchange, manual firewall rules and no single view of what is connected.

Existing tools either add a control plane you do not own (Tailscale), bring their own reverse proxy that clashes with Dokploy's Traefik (Pangolin, NetBird), or are moving too fast to trust for the Swarm base. The hard part those tools solve, NAT traversal between two NAT'd peers, is not needed here: every hub has a public IP, and every other device dials out.

## 2. Goals

1. **One binary, every role.** The same `meshctl` binary runs the server, every agent and the CLI, on Linux amd64/arm64 and Windows amd64.
2. **Zero hand-edited configs.** Add a node in the UI, run one join command on it, and it is in the mesh within 60 seconds.
3. **Server outage never breaks the mesh.** Agents keep their last applied config on disk. Only changes need the server.
4. **One view of the whole mesh.** Any node's UI shows every node's handshake age, traffic and applied config version.
5. **Exit switching in one click.** A laptop can switch its internet exit between hubs, or turn it off, without reconnecting.

## 3. Non-goals

- **No app publishing or deployment.** meshctl does not configure Traefik, Dokploy, Docker, Swarm or Immich. It only exposes each node's mesh IP and `.mesh` hostname for other tools to use.
- **No NAT traversal between spokes.** Two NAT'd devices talk via a hub. Hole punching and relays are a separate project.
- **No IPv6 inside the mesh in v1.** The schema reserves fields for it.
- **No SSO/OIDC in v1.** Built-in user + TOTP only. The auth layer is an interface so OIDC can be added later.
- **No per-user ACLs.** Access control is per node: AllowedIPs, and the mesh firewall's zones and policies (amendment A43).
- **No mobile agent.** Phones use the official WireGuard app via QR.
- **No automatic key rotation.** A manual "rotate key" action is P1.

## 4. Roles and topology

| Role | Examples | Public IP | Listens | Peers with | Can be exit |
| --- | --- | --- | --- | --- | --- |
| `hub` | VPS nodes | Yes | UDP 51820 | All hubs (full mesh), all spokes | Yes |
| `spoke` | NAS, laptops | No | No fixed port | All hubs | No |
| `phone` | iOS/Android | No | No | All hubs (static profile) | No |

**Rules the server applies when it computes peer lists:**

- Hubs form a full mesh. Each hub's AllowedIPs for another hub is that hub's `/32`.
- Every spoke peers directly with every hub. Hubs have public endpoints, so no relay is needed for spoke-to-hub traffic.
- Spoke-to-spoke traffic relays through the spoke's **primary hub** (a hub chosen per spoke, default: lowest ID). Only the primary hub carries the other spokes' `/32`s in the spoke's AllowedIPs, because WireGuard allows a given IP in only one peer's AllowedIPs.
- A spoke with an **exit** set gets `0.0.0.0/0` added to that hub's AllowedIPs, and the agent installs policy routing (see §7.3).
- The mesh has one keepalive, 20 s by default (`meshctl mesh set --keepalive`): hubs keep each other and their spokes alive with it, and a spoke or phone uses it unless it sets its own. Hubs do not keep phones alive, for their batteries (amendment A59).
- Every node's peer set, AllowedIPs, endpoint and keepalive are derived by the server. Agents never edit peer lists locally.

**Address plan (v1 default, configurable at setup):**

| Range | Use |
| --- | --- |
| `10.77.0.0/16` | Mesh |
| `10.77.0.1–254` | Hubs |
| `10.77.1.0/24` | NAS and other always-on spokes |
| `10.77.2.0/24` | Laptops |
| `10.77.3.0/24` | Phones |

## 5. Architecture

```
                 Internet
                    │
      ┌─────────────┼─────────────────────┐
      │  VPS-1 (Dokploy host)             │
      │  Traefik ──► meshctl control :8080 │   UI (user+TOTP)  ◄── you, browser
      │              SQLite /data/mesh.db  │   Agent API       ◄── all agents, signed HTTPS
      │  meshctl agent ──► wg0 10.77.0.1   │
      └───────────────────────────────────┘
            ▲ SSE + heartbeat (HTTPS, outbound only)
   ┌────────┴────────┬──────────────┬───────────────┐
 VPS-2 agent     VPS-3 agent    NAS agent        Laptop agent
 wg0 10.77.0.2   wg0 10.77.0.3  (container,      (Windows service /
                                 host net)        Linux systemd)
                                 10.77.1.1        10.77.2.1
```

**Components inside the one binary:**

| Subcommand | Runs where | Responsibility |
| --- | --- | --- |
| `meshctl control` (the control plane; `meshctl server` before A48) | One VPS, as a container behind Traefik | Source of truth, UI, agent API, config computation, join tokens, DNS zone, audit log |
| `meshctl agent` | Every node (including the server VPS) | Enroll, pull config, apply WireGuard + routes + firewall + DNS, report status, serve local UI |
| `meshctl exit / status / dns / logs` | Any node | Thin CLI over the local agent's socket |
| `meshctl user / export / import` | Server | Admin tasks |

**Why the server VPS also runs an agent:** the server process only computes config. The agent on the same host applies it, exactly like every other node. This keeps one code path.

## 6. Control plane

### 6.1 Enrollment

1. Admin creates a node in the UI: name, role, optional fixed mesh IP, exit capability, primary hub.
2. UI shows a one-time join token (single use, expires in 1 hour) and the exact join command.
3. On the node: `meshctl agent join --server https://mesh.example.com --token <token>`
4. The agent generates two keys locally and stores them in its data dir:
   - Ed25519 identity key, used to sign every API request.
   - WireGuard private key (Curve25519). Neither private key ever leaves the node.
5. The agent POSTs both public keys, hostname, OS, arch, detected WireGuard support (kernel/userspace) and, for hubs, the public endpoint it detected.
6. The server validates the token, stores the node, assigns the mesh IP, and returns `node_id` and `config_version`.
7. The agent installs itself as a service (`systemd` unit or Windows service) and starts `meshctl agent run`. (A51: install.sh and install.ps1 install the service and run the join; the binary installs none.)

### 6.2 Request authentication

All agent requests carry:

```
X-Mesh-Node:      <node_id>
X-Mesh-Timestamp: <unix seconds>
X-Mesh-Signature: base64(ed25519_sign(method + "\n" + path + "\n" + timestamp + "\n" + sha256(body)))
```

The server rejects timestamps outside ±60 s and caches recent signatures to block replay. Agent endpoints never use cookies, so the browser session and agent auth cannot be confused.

### 6.3 Config sync

- `GET /api/v1/agent/events` — long-lived SSE stream. The server emits `config` events with the new version number whenever this node's computed config changes.
- `GET /api/v1/agent/config` — full desired state for this node:

```json
{
  "version": 42,
  "interface": { "address": "10.77.2.1/32", "listen_port": null, "mtu": 1420, "fwmark": 51820 },
  "peers": [
    { "name": "vps-1", "public_key": "...", "endpoint": "203.0.113.10:51820",
      "allowed_ips": ["10.77.0.1/32", "10.77.1.0/24", "10.77.2.0/24", "0.0.0.0/0"],
      "keepalive": 20 }
  ],
  "exit": { "via": "vps-1" },
  "dns": { "zone": "mesh", "records": [ { "name": "nas", "ip": "10.77.1.1" } ],
           "upstream": ["1.1.1.1", "9.9.9.9"], "split": true },
  "firewall": { "backend": "firewalld", "rules": [ ... ] }
}
```

- Agents apply idempotently and record `applied_version`.
- `POST /api/v1/agent/status` every 20 s (and immediately after apply): applied version, per-peer last handshake, rx/tx bytes, current endpoint seen, errors, agent version.
- On disconnect the agent retries with backoff (1 s → 60 s). The last config is cached at `<data>/config.json` and re-applied on boot without contacting the server.

### 6.4 Safe apply

For `hub` nodes only: after applying a new config, the agent must receive a successful status response within 60 s. If not, it reverts to the previous config and reports `rollback`. This prevents a bad change from locking you out of a VPS.

## 7. Agent

### 7.1 WireGuard backend

- Linux: kernel WireGuard via `wgctrl-go` (netlink). Detected by creating a test interface.
- Fallback (TerraMaster without the module, Windows): userspace `wireguard-go` compiled into the binary. Linux needs `/dev/net/tun`; Windows uses the bundled `wintun.dll`.
- Interface name: `wg0` on Linux, `meshctl` on Windows.
- Config changes go through `wgctrl` `ConfigureDevice` with `ReplacePeers=false` plus explicit removals, so existing handshakes survive.

### 7.2 Routes

- Each peer's AllowedIPs are installed as routes on the interface (what `wg-quick` does), excluding `0.0.0.0/0`.
- MTU default 1420. Per-node override in the UI (TerraMaster on PPPoE may need 1380).

### 7.3 Exit switching (spokes)

- **On:** add `0.0.0.0/0` to the exit hub's AllowedIPs, set interface fwmark 51820, add `ip rule add not fwmark 51820 table 51820`, `ip rule add table main suppress_prefixlength 0`, `ip route add default dev wg0 table 51820`. Windows: add `0.0.0.0/1` and `128.0.0.0/1` via the tunnel and a host route to the endpoint via the physical gateway.
- **Switch:** move `0.0.0.0/0` from one peer's AllowedIPs to another. Routes stay. No reconnect.
- **Off:** remove `0.0.0.0/0` and the policy rules. Normal internet returns. meshctl is not a kill switch.
- In exit mode the agent's DNS resolver forwards upstream queries through the tunnel, so DNS does not leak.
- Exit hubs get `net.ipv4.ip_forward=1` and firewalld masquerade on their public zone, rendered by the server.

### 7.4 DNS

- Each agent runs a resolver (`miekg/dns`) bound to its own mesh IP, UDP+TCP 53, serving the `mesh.` zone from the synced record list.
- Automatic records: one per node (`vps-1.mesh`, `nas.mesh`). Custom records: any name → mesh IP, managed in the server UI.
- Non-mesh queries are forwarded to the configured upstream only when `split` is false (phones, exit mode). Otherwise the resolver answers `REFUSED`.
- Split-DNS registration, so nothing else on the host changes:
  - Linux: `resolvectl dns wg0 <mesh-ip>` and `resolvectl domain wg0 ~mesh` via the systemd-resolved D-Bus API. If resolved is absent, DNS is reported as "unavailable" in the UI; `/etc/hosts` and `/etc/resolv.conf` are never written.
  - Windows: NRPT rule for `.mesh` → agent IP, removed on stop.
  - Containers on the host do not see split DNS. The UI states this on the DNS page.

### 7.5 Firewall rendering

- `hub` nodes (AlmaLinux): firewalld via `firewall-cmd` (D-Bus in a later version). The agent owns a zone named `mesh` bound to `wg0`:
  - Swarm ports 2377/tcp, 7946/tcp+udp, 4789/udp allowed only from hub `/32`s.
  - 53/udp+tcp and the local UI port allowed from the mesh range.
  - Default policy for the zone: drop.
  - Public zone: 51820/udp, plus masquerade if the node is an exit.
- `spoke` nodes: no system firewall changes. The agent binds every listener to the mesh IP or loopback only. The UI shows a reminder for the NAS to allow its app ports from `10.77.0.0/16` in the TOS firewall.
- Rules are rendered from the same data as peers, so removing a node removes its rules on the next apply.
- Amendment A43: the mesh firewall's zones and policies decide mesh traffic on every hub, in a table of the agent's own; the `mesh` zone keeps its DROP target with one accept-all rule from the mesh CIDR, and the Swarm, DNS and ping openings above are the policy's system rules.

### 7.6 Local UI

- Binds `127.0.0.1:7443` only. Optional: also on the mesh IP, protected by the server's session (P1).
- Shows the full mesh dashboard (data fetched from the server and cached, so it works read-only while the server is down).
- Local edits only: exit selection, keepalive, DNS on/off, MTU override request, view logs, restart tunnel.
- The CLI (`meshctl exit vps-2`, `meshctl status`) talks to the same local API over a Unix socket / named pipe.

### 7.7 Platform packaging

| Platform | Runs as | Install |
| --- | --- | --- |
| AlmaLinux VPS | systemd unit `meshctl-agent.service`, root (A51: the template `meshctl-agent@<mesh>`) | `install.sh` downloads the binary, runs `join`, enables the unit |
| TerraMaster NAS | Docker container, `network_mode: host`, `cap_add: NET_ADMIN`, `/dev/net/tun`, volume `/data` | Compose file generated by the server UI |
| Linux laptop | systemd unit | `install.sh` |
| Windows laptop | Windows service via `x/sys/windows/svc`, bundled `wintun.dll` | `meshctl agent install --server … --token …` (elevated prompt) (A51: `install.ps1`, service `meshctl-agent-<mesh>`) |

## 8. Server

### 8.1 Storage

SQLite (`modernc.org/sqlite`, no cgo) at `/data/mesh.db`. WAL mode. Nightly `meshctl export` to YAML into `/data/exports/` for commit to git.

### 8.2 Data model

| Table | Key fields |
| --- | --- |
| `nodes` | id, name, role, os, arch, wg_backend, mesh_ip, wg_pubkey, identity_pubkey, endpoint, listen_port, tcp_port (A57), primary_hub_id, can_exit, exit_via, keepalive, mtu, applied_version, last_seen, created_at, disabled |
| `join_tokens` | token_hash, node_id, expires_at, used_at |
| `dns_records` | id, name, ip, node_id (null for custom), created_at |
| `firewall_rules` | id, node_id (null = all hubs), proto, port, source_cidr, note |
| `peer_status` | node_id, peer_id, last_handshake, rx_bytes, tx_bytes, endpoint, transport (A57), updated_at, last_rx (A59) |
| `config_versions` | version, created_at, user_id, summary, snapshot_json |
| `users` | id, username, password_hash (argon2id), totp_secret (encrypted), created_at |
| `sessions` | id, user_id, expires_at, csrf |
| `audit_log` | id, at, user_id, action, target, detail |
| `settings` | key, value (mesh_cidr, server_url, upstream_dns, default_hub, default_mtu, keepalive (A59)) |

Every write that changes any node's computed config creates a `config_versions` row. The UI can diff and roll back to any version, which simply becomes a new version.

### 8.3 Web UI

Server-rendered Go templates + HTMX, embedded with `go:embed`. No build step, no CDN.

| Page | Contents |
| --- | --- |
| **Dashboard** | All nodes: role, mesh IP, handshake age to each peer, rx/tx, applied vs current version, agent version, exit in use. Red/amber/green per node. |
| **Nodes** | Add (role, name, IP, hub, exit capability), disable, remove, rotate key (P1), show join command, generate NAS compose file (A48: none; the node page shows its container network's values for docs/containers.md), generate phone QR (mesh-only and via-exit profiles). |
| **Node detail** | Everything the server computed for this node, read-only, plus "edit" for keepalive, MTU, hub, exit. |
| **DNS** | Automatic and custom records, upstream servers. |
| **Firewall** | The mesh firewall (amendment A43): policies in order, each optionally scheduled (amendment A44), zones with their inbound and outbound rules, objects (groups, addresses, services), a reachability check and a zone-to-zone matrix. |
| **Versions** | Timeline of config versions, diff, roll back. |
| **Settings** | Mesh CIDR, server URL, users and TOTP enrollment, export/import. |
| **Audit** | Who changed what, when. |

### 8.4 Authentication

- Username + password (argon2id) + TOTP (RFC 6238), enrolled by QR on first login.
- Session cookie: `HttpOnly`, `Secure`, `SameSite=Strict`, 12 h idle expiry. CSRF token on every form.
- Rate limit: 5 failed logins per 15 min per IP, then 15 min lockout.
- Runs behind Dokploy's Traefik for TLS. The existing GeoIP allowlist can sit in front of the UI path; the agent path `/api/v1/agent/*` must stay reachable from every node's country.
- `meshctl user add` / `meshctl user reset-totp` from the server container for recovery.

## 9. Security model

| Asset | Protection |
| --- | --- |
| Node private keys | Generated on the node, stored `0600` in the data dir, never transmitted. |
| Agent identity | Ed25519 signed requests with timestamp and replay cache. |
| Join tokens | 32 random bytes, stored hashed, single use, 1 h expiry. |
| Server compromise | Attacker can add a rogue peer or change routes, but cannot read node keys or decrypt traffic. Mitigations: TOTP, audit log, versions with rollback, safe-apply on hubs, optional restriction of the UI to the mesh after bootstrap. |
| NAS compromise | Its AllowedIPs on every hub are its own `/32`; firewall drops its traffic to Swarm ports. |
| Lost laptop | Disable the node in the UI; every hub drops its peer on the next apply (seconds). |
| Local UI | Loopback only; OS user boundary is the auth boundary. |

## 10. Requirements

### P0 — must ship in v1

- [ ] Single Go binary; builds for `linux/amd64`, `linux/arm64`, `windows/amd64`.
- [ ] `server`: SQLite, UI with user + TOTP, node CRUD, join tokens, config computation per §4, SSE push, heartbeat intake.
- [ ] `agent`: join, run as service, kernel + userspace WireGuard, idempotent apply, cached config on disk, status reporting.
- [ ] Hub full mesh suitable for Swarm: `/32` AllowedIPs, the mesh's keepalive, MTU 1420, firewalld zone with Swarm ports restricted to hubs.
- [ ] Spokes: NAS container and laptops join, reach all hubs, reach each other via primary hub.
- [ ] Exit switching on Linux and Windows: on / switch / off without reconnect, DNS via tunnel in exit mode.
- [ ] DNS: `.mesh` zone, automatic + custom records, split-DNS via systemd-resolved and NRPT, never writes `/etc/hosts`.
- [ ] Phone QR: mesh-only and via-exit profiles.
- [ ] Add/remove/disable nodes from the server UI; removal propagates to every node.
- [ ] Local UI on every node: full read-only mesh view, local-only edits.
- [ ] Config versions with diff and rollback; audit log.
- [ ] Safe-apply rollback on hub nodes.

**Acceptance (sample):**

- Given a new VPS, when I paste the join command, then it appears green on the dashboard within 60 s and `wg show` on an existing hub lists it with a recent handshake.
- Given a laptop with exit off, when I click "Exit via vps-2", then `curl ifconfig.me` returns vps-2's IP within 5 s and no existing SSH session over the mesh drops.
- Given the server container is stopped, when any node reboots, then it rejoins the mesh from its cached config and `nas.mesh` still resolves on the laptop.
- Given a node is disabled in the UI, when 30 s pass, then no hub has it in `wg show` and its mesh IP is unreachable.

### P1 — fast follow

- [ ] Rotate WireGuard key per node from the UI (overlap old and new key for 60 s).
- [ ] Local UI reachable on the mesh IP with server session.
- [ ] firewalld via D-Bus instead of `firewall-cmd` exec.
- [ ] Prometheus `/metrics` on the server.
- [ ] Email/webhook alert when a hub node misses 3 heartbeats.
- [ ] Multiple exit groups ("EU", "Asia") with latency display in the exit picker.

### P2 — design for, do not build

- IPv6 inside the mesh (`mesh_ip6` column reserved).
- OIDC login (auth is behind an interface).
- NAT traversal between spokes (peer status already records observed endpoints).
- Multiple meshes per server (`mesh_id` column reserved, single value in v1).

## 11. CLI reference

```
meshctl control [--data /data] [--listen :8080] [--url https://mesh.example.com]   # `server` before A48
meshctl node add <name> --role hub|spoke|phone [--ip] [--endpoint] [--hub] [--can-exit] [--always-on]
meshctl node list | show <name> | set <name> [flags] | disable <name> | enable <name> | rm <name> | token <name>
meshctl user add <name> | reset-totp <name>
meshctl export [--out mesh.yaml] | import mesh.yaml

meshctl agent join --server <url> --token <token> [--name <name>] [--endpoint IP:PORT] [--no-service]
meshctl agent run | install | uninstall
meshctl status            # peers, handshake age, exit, applied version
meshctl exit <node>|off   # spokes only
meshctl dns on|off
meshctl logs [-f]
meshctl ui                # one-time login URL for the local UI
meshctl healthcheck control|agent|start
meshctl start             # the image's command (A47): MESHCTL_MODE control, or node when unset (A48)
meshctl version
```

`node` commands talk to the running control plane over `<data>/admin.sock`; `user` and `export`
open the database directly so they work with it stopped; `import` requires it to be stopped
(Amendments A9).

## 12. Deployment

**Server (Dokploy compose app):**

```yaml
services:
  meshctl:
    image: <registry>/meshctl:latest
    command: ["server", "--data", "/data"]
    volumes: ["meshctl-data:/data"]
    ports: ["127.0.0.1:8080:8080"]   # Traefik routes mesh.example.com → :8080
    restart: unless-stopped
volumes:
  meshctl-data: {}
```

Dokploy owns the domain, TLS and Traefik routing. meshctl needs nothing else. (A47, A48: `environment: {MESHCTL_MODE: control, MESHCTL_URL: ...}` in place of a command line: deploy/compose.control.yml.)

**NAS (generated by the UI; A48: a sample in docs/containers.md, with `MESHCTL_URL`, `MESHCTL_NAME` and `MESHCTL_TOKEN` in place of a command line):**

```yaml
services:
  meshctl-agent:
    image: <registry>/meshctl:latest
    command: ["agent", "run"]
    network_mode: host
    cap_add: [NET_ADMIN]
    devices: ["/dev/net/tun:/dev/net/tun"]
    volumes: ["/volume1/docker/meshctl:/data"]
    restart: unless-stopped
```

First run: `docker compose run --rm meshctl-agent agent join --server … --token …`. (A47: `MESHCTL_TOKEN=<token> docker compose up -d`; the agent joins on its first start.)

**VPS and Linux laptop:** `curl -fsSL https://mesh.example.com/install.sh | sudo sh -s -- --token <token>` installs the binary to `/usr/local/bin`, writes the systemd unit, joins, starts.

**Windows:** download `meshctl.exe`, run `meshctl agent install --server … --token …` from an elevated prompt. (A51: `irm https://mesh.example.com/install.ps1 | iex` with `MESHCTL_TOKEN` and `MESHCTL_MESH` set, from an elevated PowerShell.)

## 13. Build

- Go 1.27 (`go 1.27`, `toolchain go1.27.5` in go.mod), `CGO_ENABLED=0` for every shipped binary.
- Key modules: `golang.zx2c4.com/wireguard/wgctrl`, `golang.zx2c4.com/wireguard` (userspace;
  its `tun` package brings in `golang.zx2c4.com/wintun` on Windows),
  `golang.zx2c4.com/wireguard/windows/tunnel/winipcfg`, `github.com/vishvananda/netlink`,
  `github.com/miekg/dns`, `modernc.org/sqlite`, `github.com/pquerna/otp`,
  `golang.org/x/crypto/argon2`, `github.com/godbus/dbus/v5`, `golang.org/x/sys/windows/svc`,
  `github.com/Microsoft/go-winio`, `github.com/boombuler/barcode` (A23, A30), `go.yaml.in/yaml/v3` (A20).
- Repo layout:

```
cmd/meshctl/          main, subcommand wiring
internal/proto/       request signing, config schema, SSE (shared by server and agent)
internal/validate/    the input-validation gate (shared)
internal/server/      api, ui (handlers, templates and static assets, go:embed), store, planner, auth
internal/agent/       wg (kernel, userspace), routes, exitmode, dns, firewall, localui, platform/{linux,windows}
internal/testfix/     shared test fixtures
internal/archtest/    module-boundary test
deploy/               the control plane's compose and stack files, systemd unit, install.sh and install.ps1 templates
Dockerfile            multi-stage image build (repo root: the release workflow expects it there)
scripts/              dev.sh / dev.ps1 -- the only place that knows how to build, test and scan
```

- `./scripts/dev.sh build` (or `dev.ps1`) compiles `dist/meshctl-<os>-<arch>[.exe]` with the
  version stamped via `-ldflags "-X main.version=..."`; `dist` cross-compiles all three targets.
- CI is GitHub Actions, triggered by a `v*` tag only (`.github/workflows/tag.yml`): gates on
  ubuntu and windows, a multi-arch image on GHCR (`ghcr.io/hafio/vpn-mesh-utility`), the
  binaries, then the release. Workflows call dev-script task names only. See
  [developer.md](developer.md).

## 14. Swarm notes (informational, not managed by meshctl)

meshctl does not run Docker commands. For reference, Swarm should bind to the mesh:

```
docker swarm init --advertise-addr 10.77.0.1 --listen-addr 10.77.0.1 --data-path-addr 10.77.0.1
docker network create -d overlay --opt com.docker.network.driver.mtu=1370 <name>
```

The rendered firewall rules already restrict Swarm ports to hub peers.

## 15. Milestones

| Milestone | Delivers |
| --- | --- |
| **M1 Core** | server (no UI, CLI only) + agent join/run/apply, kernel WireGuard, hub full mesh, cached config. Swarm can run on it. |
| **M2 UI + auth** | Dashboard, nodes, versions, user + TOTP, audit. |
| **M3 Spokes + exit** | NAS container (userspace fallback), Linux laptop, exit on/switch/off, safe-apply. |
| **M4 DNS + firewall + phones** | Resolver, split-DNS, firewalld zone rendering, QR profiles, local UI. |
| **M5 Windows** | Service, wintun, NRPT, exit routing. Release v1.0. |

## 16. Open questions

| Question | Blocking? | Owner |
| --- | --- | --- |
| Does the TerraMaster kernel ship the WireGuard module? (`ls /sys/module/wireguard`) Decides whether userspace fallback is needed in M3. | No | Owner |
| Keep 2 hubs per spoke or peer spokes to all hubs (current plan: all hubs)? | No | Owner |
| Should the server UI be restricted to the mesh after bootstrap, with the public path serving only `/api/v1/agent/*`? | No | Owner |
| Exit-mode DNS: forward to upstream via tunnel (plan) or to the exit hub's resolver? | No | Owner |

## 17. Amendments

Deliberate deviations from draft v0.1, decided 12 Oct 2026 before implementation. Where a
section above has been edited in place, the row says so; otherwise this table overrides the
text above.

| # | Amendment | Why |
| --- | --- | --- |
| A1 | Build and CI use mirrored `scripts/dev.sh` / `dev.ps1` and tag-triggered GitHub Actions instead of a Makefile; Go 1.27 with an exact toolchain pin; the Dockerfile sits at the repo root. S13 edited. | House conventions; the release workflow expects a root Dockerfile. |
| A2 | Add `vishvananda/netlink` (links, addresses, routes, policy rules), `Microsoft/go-winio` (named pipe) and `wireguard/windows/tunnel/winipcfg`; wintun comes in through wireguard-go's `tun` package. S13 edited. | wgctrl configures devices but cannot create links or routes; the v0.1 wintun import path does not exist. |
| A3 | Spoke-to-spoke traffic uses one relay per pair: relay(A, B) is the primary hub of the phone if either is a phone, else the primary hub of the lower-id node, and both sides route the other's /32 to it. A phone's hub peer carries the whole mesh CIDR. Phone-to-phone works only through the same hub. Replaces the S4 rule "only the primary hub carries the other spokes' /32s". | WireGuard drops a packet whose source is not in the AllowedIPs of the peer it arrived from, so per-spoke hubs drop traffic between spokes with different hubs. |
| A4 | Every relaying server gets `net.ipv4.ip_forward=1` and a firewalld policy for mesh-to-mesh forwarding; exit-capable servers also get the mesh-to-public policy with masquerade. Extends S7.3/S7.5. | The mesh zone's DROP target blocks forwarding, and v0.1 only enabled forwarding on exits. |
| A5 | The minimal firewalld rendering (public 51820/udp; mesh zone with the Swarm ports from server /32s) moves into M1. Extends S15. | On AlmaLinux neither WireGuard nor Swarm works over wg0 without it, so "Swarm can run on it" needs it. |
| A6 | Phone keypairs are generated by the server when the QR is shown; the QR is shown once and only the public key is stored. Exception to S9 "never transmitted". | Phones have no agent. |
| A7 | The CLI reaches the agent over a Unix socket (0660, group `meshctl`) or a named pipe (Administrators + SYSTEM). The browser UI on 127.0.0.1:7443 requires a one-time token from `meshctl ui`, a Host allowlist, an Origin check and CSRF tokens. Replaces S9 "OS user boundary is the auth boundary" for the loopback UI. | Loopback TCP is reachable by every local user and by DNS rebinding. |
| A8 | The signature covers the path with its raw query, a per-request random nonce (`X-Mesh-Nonce`) and hex(sha256(body)); the replay cache is in memory, 120 s, size-capped and refuses rather than evicts when full; a skew error returns the server time. Refines S6.2. | Closes a query-tampering gap. Ed25519 signatures are deterministic, so without the nonce two identical requests in one second would look like a replay. |
| A9 | Admin CLI `meshctl node ...` over `<data>/admin.sock` (0600); `meshctl healthcheck` and `meshctl ui`; `user` and `export` work on the database directly; `import` is offline-only. S11 edited. | M1 has no UI, and one writer must bump versions and push SSE. |
| A10 | Exit, keepalive and MTU edits from a node go to the server (signed `POST /api/v1/agent/prefs`); `dns on/off` stays local. | The server owns AllowedIPs; consistent with goal 3 (only changes need the server). |
| A11 | Windows exit mode binds the outer UDP socket to the default physical interface with a route monitor (fallback: host routes to every server endpoint); exit mode adds an IPv6 blackhole on both OSes. Refines S7.3. | v0.1 routed only one endpoint around the tunnel, and IPv6 would leak. |
| A12 | Exit-mode DNS: systemd-resolved `~.` plus default-route on wg0 (split mode registers only `~mesh`); NRPT `.` on Windows. The resolver forwards non-mesh queries in exit mode or for phone sources (`forward_for`), otherwise answers REFUSED. Refines S7.4. | Prevents leaks; phones use a server's resolver. |
| A13 | Server compose uses `expose` and the external `dokploy-network` instead of a 127.0.0.1 port; both compose files emit their full posture. The NAS agent runs as uid 0 with `cap_drop: [ALL]` and only NET_ADMIN and NET_BIND_SERVICE added; `/dev/net/tun` only in the userspace variant. Replaces the S12 examples. | Traefik's container cannot reach a host loopback port; DNS on :53 needs NET_BIND_SERVICE; capabilities do not survive no-new-privileges for a non-root user. |
| A14 | The image bakes in the binaries for all three targets; the server serves `/install.sh`, `/dl/*` and `SHA256SUMS`, and install.sh verifies the checksum. The token is taken from `MESHCTL_TOKEN` or `--token`. Refines S12. | Self-hosted install with integrity checking. |
| A15 | Safe apply arms only on server-pushed changes, never on boot-from-cache; a rejected version is not retried until a newer one arrives. Refines S6.4. | Avoids rollback loops after a reboot. |
| A16 | A config version row is written only when some node's computed config changes; agents also poll `/config` every 60 s as an SSE fallback. Refines S6.3/S8.2. | No history churn; covers proxies that drop SSE. |
| A17 | A server's endpoint comes from `--endpoint` at join, else the first public IPv4 on its interfaces (sent as `public_ip`) with its listen port, else the endpoint set at `node add`, else the public address the server saw; a server with no endpoint is not planned into other nodes' peers until it has one. Refines S6.1. | v0.1 step 5 is underspecified. |
| A18 | The agent refuses to adopt an existing interface it did not create (link alias `meshctl`), and tags its routes with rtproto 201 so cleanup touches only its own. | Hosts that already run wg-quick. |
| A19 | The NAS compose generator has kernel and userspace variants, defaulting to userspace until S16's first question is answered; the other S16 questions keep v0.1's defaults. | S16. |
| A20 | `go.yaml.in/yaml/v3` (the maintained continuation, same API) replaces `gopkg.in/yaml.v3`, which is archived. Amends S13. | Pinned and patched dependencies. |
| A21 | The agent's single exec site is `internal/agent/execrun`, allowlisting `firewall-cmd` and `systemctl` (service install at join); `agent run --no-firewall` leaves the host firewall to the operator. Sysctls are written to `/proc/sys` and re-asserted at every boot from the cached config; nothing is written to `/etc/sysctl.d`. | One audited place that runs programs; e2e and hand-managed firewalls; the unit stays read-only outside the data dir. |
| A22 | In M1 the relay and exit forwarding policies (A4) are reported as a degraded firewall step rather than applied; they ship with spokes in M3. `meshctl node set` clears a reference with the keywords `--endpoint none`, `--hub default`, `--exit off`. | M1 is servers only; an unimplemented policy must be visible, not silently missing. |
| A23 | TOTP enrolment QR codes come from `pquerna/otp`'s own image support (`boombuler/barcode`); whether the phone QR (M4) reuses it instead of adding `skip2/go-qrcode` is decided in M4. | One QR library where one suffices. |
| A24 | Users are never exported (the `--with-users` idea is dropped); they, and `secret.key`, are restored from the volume backup. `meshctl user passwd` joins `user add` and `user reset-totp` as the recovery commands. | An export is for git; password hashes and sealed TOTP secrets do not belong there. |
| A25 | The server holds an exclusive flock on `<data>/server.lock` while it runs; `meshctl import` takes the same lock, so it runs only with the server stopped, and validates the whole file before restoring it through the reconciler (node ids kept, one audited version). | A restore must never write under a running server, and a hand-edited file must not half-apply. |
| A26 | The web UI lives in `internal/server/ui` with its templates and static files embedded there (no top-level `ui/`), served on the same listener at `/` beside the agent paths; htmx 2.0.11 is vendored and pinned by sha256; the dashboard's background refresh does not extend a session. S13 edited. | One package per surface; an open dashboard must not defeat the idle timeout. |
| A27 | Exit mode installs wg-quick's rules at priorities 32764 (`lookup main suppress_prefixlength 0`) and 32765 (`not fwmark 51820 lookup 51820`) for IPv4 and IPv6, with `default dev wg0` and an IPv6 blackhole default in table 51820; every rule and route carries protocol 201. The A4 forwarding is two firewalld policies, `meshctl-relay` (mesh to mesh) and `meshctl-exit` (mesh to public, masquerade), replacing A22's degraded notice. `meshctl exit` reaches the server through the local agent (`POST /v1/prefs`, relayed as the A10 request), and the server audits a reported rollback once per distinct rollback. | wg-quick's order lets the main table's specific routes win; tagged rules are never confused with a host's own; firewalld policies are the supported way to forward between and out of zones; a rollback repeated in every heartbeat must not flood the audit log. |
| A28 | `agent run --wg-backend auto\|kernel\|userspace` (auto: the kernel when the module is there). Userspace is wireguard-go inside the agent on a tun `wg0` with the `meshctl` alias, configured through WireGuard's cross-platform text protocol; the interface lives with the agent process, and its UAPI socket (`/var/run/wireguard/wg0.sock`, so `wg show` works) is best effort, which the unit allows with `RuntimeDirectory=meshctl wireguard`. The server renders a spoke's compose file (`GET /nodes/{name}/compose` in the UI, `meshctl node compose`) with its own release as the image tag (no file from a development build), `--data /data` on every command and a one-time `docker compose run ... agent join` in its header; `deploy` may import yaml.v3 for it. Refines S7.1, S12. | The plan's userspace fallback needs a selector and an owner for its socket; a compose file must pin an image that exists and must not carry the join token. |
| A29 | Every server and spoke runs the resolver on its mesh IP. The zone is one record per enrolled, enabled node plus custom records: an alias follows its node, a fixed IP must be inside the mesh, and neither may take a node's name. A name without the asked type is NODATA, an unknown one NXDOMAIN, both with an SOA; other zones are REFUSED except in exit mode or from a server's phones (`forward_for`). Nodes report `dns` as on, off or unavailable: there is no systemd-resolved or system bus, or the agent runs in a network namespace other than pid 1's, from which it never registers. resolved is driven per link without auto-starting it, with DNSSEC, LLMNR and mDNS off on wg0; `meshctl dns off` is kept in `<data>/local.json`. Servers open 53 to the mesh CIDR; custom firewall rules open one mesh-zone port on one server or all. Every 5 minutes the agent re-applies its config after asking firewalld again (the interface's zone at runtime, each recorded rule): the drift check. Refines S7.4, S7.5. | An empty non-terminal must not answer NXDOMAIN; a VPS without resolved still serves the others; a namespaced agent would configure a host interface by index; NetworkManager moves interfaces between zones at runtime. |
| A30 | A phone is added with `node add --role phone` and gets no join token. Each profile (`meshctl node phone`, or the phone's page) has a new key pair, the private key in that answer only (A6), shown as text and as a QR code drawn inline as SVG with `boombuler/barcode` (A23: no `skip2/go-qrcode`). The profile's DNS server is the hub's mesh IP; the via-exit profile adds `0.0.0.0/0` and `::/0` to an exit-capable server's peer, so IPv6 cannot leak around it. The server records the config a profile was made from, so a phone shows `profile out of date` when its config changes, and a phone's state is the latest handshake its servers report. Amends S8.3, S13. | A phone has no agent to fetch a new config or report status; the CSP allows no `data:` images, and the key must not outlive the answer. |
| A31 | `GET /api/v1/agent/mesh` (signed) is every node as the server's dashboard shows it -- name, role, mesh IP, hub, exit, colour and label, last seen, versions -- without keys, endpoints, hostnames, observed addresses or error text. The agent validates it and caches it in `mesh.json` (at start, every 5 minutes, and when asked once the last try is 10 s old or a new config arrived), and serves it on the local socket as `GET /v1/mesh`, with the reason when the server does not answer. The agent keeps its last 2000 log lines in memory for `meshctl logs [-f]` (`GET /v1/logs`). Amends S6, S7.6. | The local UI must show the mesh while the server is down without handing every node the others' keys, addresses or failures; a node's log must be readable where the journal is not (the NAS container). |
| A32 | The local UI (A7) listens on `agent run --ui-listen` (default `127.0.0.1:7443`, loopback only; `off` turns it off; a port in use leaves the agent running without it). `meshctl ui` asks the agent socket (`POST /v1/ui-token`) for a link that works once, within 2 minutes; the session cookie is `HttpOnly` and `SameSite=Strict`, ends after an idle hour or 12 hours, and lives in memory. Any other Host is a 421; a change needs the UI's Origin and the session's CSRF token; the pages carry no script. "Restart tunnel" drops and re-adds every peer, then re-applies as the drift check does; it lives in the UI only, with no CLI. The residual risk of cookies shared across loopback ports is documented in security.md. Amends S7.6, S11. | The agent socket's group is the boundary the CLI already has, so the browser borrows it instead of having accounts; a loopback page must hold against other local users and rebinding pages; a restart that keeps the interface up fixes a stuck session without dropping routes. |
| A33 | On Windows the agent is the service `meshctl-agent` (LocalSystem, automatic start, restarted on failure, including an exit with an error), installed by `meshctl agent install` -- which copies meshctl to `%ProgramFiles%\meshctl` and joins -- or by `agent join`, and removed by `agent uninstall [--purge]`; the binary stays. The local API is the pipe `\\.\pipe\meshctl-agent` (go-winio v0.6.4) with A7's DACL; the data dir gets a protected, inherited ACL for SYSTEM and Administrators (plus an unelevated creator); the service logs to `<data>\agent.log` (10 MiB, one rotated copy). On Linux, `agent install`/`uninstall` point to install.sh and systemctl. The unit gains `ProtectKernelLogs=yes` (`systemd-analyze security`: 4.3 "OK" before it). Amends S7.7, S11. | Windows services have no stderr anyone reads and no file modes; the pipe and ACL give the boundary Linux gets from the socket's group and mode 0700. |
| A34 | On Windows the agent runs wireguard-go on a wintun adapter `wg0` with a fixed GUID (Windows keeps one network profile for it), setting its MTU, addresses and routes through the IP helper API (`golang.zx2c4.com/wireguard/windows` v1.1.1, `tunnel/winipcfg`); every static route on the adapter is the agent's, so no protocol tag is needed. `wintun.dll` 0.14.1 is fetched at build time by `internal/tools/fetchwintun` (zip and DLL pinned by SHA-256), embedded with build tag `wintun`, never committed, and written beside `meshctl.exe` at start when the file there does not match the pin. Builds without the tag (vet, test) need no network and refuse to start WireGuard on Windows. Amends S7.7, S13. | A blob in git has no provenance; a pinned fetch does. A fixed GUID avoids "Network 2, 3, ..." on every restart. |
| A35 | Windows split DNS is two NRPT rules under the agent's fixed keys in the local `DnsPolicyConfig` (`.mesh`, and `.` in exit mode, both to the mesh IP), with the DNS Client cache flushed after each change. Windows exit mode is the host's (`wg.ExitRouter`): 0.0.0.0/1, 128.0.0.0/1, ::/1 and 8000::/1 on wg0 (the IPv6 pair blackholes IPv6), the WireGuard socket bound to the default route's interface and rebound when that route changes; `src_valid_mark` is skipped there. This is A11's bind-to-interface approach; the host-route fallback was not needed. Amends S7.3, S7.4. | Windows has no policy routing or systemd-resolved; NRPT and interface binding are what WireGuard for Windows itself relies on. |
| A36 | The DNS zone is the mesh setting `dns_zone` (migration 0002 sets `mesh`, the default, so existing meshes keep it), edited on the Settings page, carried in exports and snapshots (restoring a snapshot from before the setting puts `mesh` back), and sent in every config's DNS section. It is 1-4 lowercase labels and may not end in `local` or `localhost`; the agent validates it and serves, registers (systemd-resolved, NRPT) and answers for that zone. Custom record names are given without the zone, and a name ending in it is refused. Amends S7.4. | One mesh may need to avoid a name already used on its networks; `mesh` is not a reserved TLD. |
| A37 | A node has a mode: `host` (WireGuard on the host, as before) or `container` (WireGuard in the agent container's own network namespace, where the agent is the gateway of the containers attached to the node's `meshctl-mesh` network; only they are on the mesh, never the host). A container-mode node, and a host-mode node on request (`--containers`), has a /24 of the mesh for containers, the lowest free one of the upper half of the mesh's /24 blocks (a /21 or larger mesh; migration 0003, one node per subnet). Every peer routes the subnet wherever it routes the node's /32, the node's resolver forwards for it, and its config carries `containers`: the subnet, the whole mesh as the network on the link, the runtime's range (the upper /25), the bridge (.1) and the gateway (.2, the agent, in container mode; the bridge in host mode). An attached container ARPs for every mesh address and the gateway answers by proxy ARP, so it needs no route, no plugin and no runtime socket; this held on Docker, Podman (rootful and rootless) and Swarm services in the M6 trial (`tmp/m6-trial.sh`). A container-mode server needs an endpoint (the host's address and published port); a container-mode node is never an exit, uses none and takes no custom firewall rule, and has no firewall section: the agent claims .2 itself (a swarm-scoped network ignores a fixed address) and isolates by policy routing in its own namespace (rules 1000-1006 and a blackhole table 51821; nftables would have been a dependency for what four selectors do). In host mode the agent owns the bridge `meshctl0` (Docker takes it with inhibit_ipv4, no masquerade and nat-unprotected; Podman attaches unmanaged), turns on its forwarding and proxy ARP, and guards the subnet with four rules (5200-5203) so only wg0, the bridge and the host reach it; a firewalld server puts an unzoned bridge in the mesh zone. This is apply step 9, degradable. `meshctl node compose` renders a container-mode node's compose file for docker, podman or swarm, and `meshctl node network` prints the network commands for either mode. Adds S4, S12. | Containers on Docker, Podman and Swarm hosts join the mesh without the host joining it; a Swarm VPS can keep Swarm on the mesh and give its containers mesh addresses too. |
| A38 | Container names: an agent whose containers are on the mesh reads its runtime's Docker-compatible API socket (GET only; `agent run --runtime-socket auto\|off\|<path>`; the container-mode compose file mounts it unless `node compose --no-names`) and puts the names of the containers on `meshctl-mesh` -- compose service, Swarm service without the stack prefix, container name, aliases, hostname, hostname.domainname -- to a signed `PUT /api/v1/agent/names` (at most 512, a second after a change, every 2 minutes in case). The server keeps a name only when its address is one of the node's containers', publishes it in the mesh view (`names`, amends A31) unless it is a node's, a custom record's, the zone's or the server URL's host, or not one label in the zone, and sends every stream an SSE `mesh` event when the names changed. Every resolver answers `<name>.<zone>` with every node's addresses, rotated, and `<name>.<node>.<zone>` with one node's (TTL 10 s); a config name wins. Names are operational state: not in NodeConfig, snapshots or exports. Amends S6, S7.4, S7.6. | Containers on the mesh need the names their runtime gives them, mesh-wide and across nodes as Swarm does, without a config version per container restart and without one node shadowing another's names or the server. |
| A39 | Extra DNS domains: the setting `dns_extra_domains` (at most 8, Settings page, in snapshots and exports) lists domains besides the zone that the mesh takes over: never the zone, inside it or around it, none inside another, no `.arpa` but `home.arpa`, never the domain of the server URL's host. They reach every node as `dns.domains` (omitempty, so other configs hash as before); the resolver answers the containers' names inside them (published as they are, amends A38) and forwards every other name in them upstream for any source; host-mode nodes register them with the zone (systemd-resolved `~domain`; an NRPT rule each on Windows, under a key derived from the domain, all of the agent's keys sharing one prefix so stale ones are removed). Amends S7.4, A35, A38. | Containers named with `hostname`/`domainname` in a domain of their own must resolve across the mesh, without letting a container shadow the zone, the server or reverse lookups. |
| A40 | Relay failover: the server judges a hub down when its heartbeat is older than `--hub-down-after` (2 min; 0 off) AND no node reported a handshake with it for 1.5 times that, and up again once its heartbeat has been steady for 2.5 times that (handshakes renew only every two minutes or so). The mark (`nodes.down_since`, `healthy_since`, migration 0005) is operational state, outside snapshots and exports; the planner relays a pair of spokes whose relay hub is down through the other spoke's hub, else the default hub, else the lowest-id server up -- symmetric, from the pair and the mesh alone. Each move is one reconciler write by actor `system`, audited `relay.failover`/`relay.restore`; the hub stays a peer everywhere; phones keep their hub; the dashboard says "down since". `agent run --status-every` (30 s) sets the heartbeat. Amends A3. | With per-pair relays (A3) one hub down cut every pair it relayed, though another hub could carry them; moving only when the hub is silent on both the control and the data plane keeps a control-plane hiccup from moving traffic. |
| A41 | A node's mesh IP can change after it was added (`node set --mesh-ip`, the node page's Mesh IP field): checked as a fixed IP at add is (inside the mesh, not .0 or .255 of its /24, not another node's) and by the plan (not inside a container subnet), written through the reconciler like any `node.set`, so every peer and the node's DNS name follow in one version and the agent moves wg0 to it. The answer's `notes` name what does not follow: a server's Swarm advertise address, a phone's QR profile, a custom firewall rule whose source held the old address. The agent shows the applied config's address, not the one it joined with. Amends S4. | Renumbering a node otherwise meant removing it and joining it again with a new token. |
| A42 | Every server's mesh zone accepts ping from the mesh CIDR: a firewall rule with `proto` `icmp` (port 0, a source always), rendered as the rich rule `rule family="ipv4" source address="<mesh>" icmp-type name="echo-request" accept`. Custom rules stay tcp or udp. Amends A5. | The mesh zone's DROP target drops ICMP as well, so no node could ping a server's mesh IP (found on the first live test; e2e runs without firewalld). |
| A43 | Zones and policies replace the custom firewall rules as the mesh firewall: one document (`store.Segmentation`, migration 0006) of groups (nodes join at `node add --groups` or later), address and service objects, zones (members `node:`, `containers:`, `group:`, `role:`, `addr:` references and literal addresses, clipped to the mesh; each with an allow or deny within it) and one ordered list of policies (from and to also take `zone:`; services `svc:`, `tcp`/`udp` with a port or range, `icmp` for ping; empty is any; first match wins). There is no on/off switch: every server always enforces the compiled `policy` (the last field of its config) -- the system rules (ping across the mesh, DNS to the servers, Swarm between them), the enabled policies in order, an allow within each zone that does not deny, then drop -- since every packet between two nodes crosses a server; spokes enforce nothing and keep their own firewall. A mesh starts with the policy `allow-all` (any to any) last, an ordinary policy to change or remove; migration 0006 turns each custom rule into an allow policy `firewall-<id>` above it and drops the table, and an older snapshot or export converts the same way. A server's firewalld mesh zone keeps its DROP target and holds one rule, accept-all from the mesh CIDR (`proto` `all`), because an accept in one nftables table does not end the walk through another; the policy's own table decides. A reference to something that does not exist refuses the change that would leave it (a node in a zone cannot be removed first); a rename follows into the references. The agent enforces it as apply step 8, fatal (`internal/agent/policy`, github.com/google/nftables v0.3.0): one table `ip meshctl` in its network namespace, chains for forwarded, received and sent mesh traffic, the policy's rules as anonymous interval sets, the node's own traffic and anything with an end outside the mesh left alone; it is installed before firewalld opens the mesh zone, replaced whole in one transaction when its fingerprint (the first rule's comment) differs, and a replaced policy deletes the mesh flows' connection tracking so open connections are judged again. The web UI's Firewall page has the policies, zones (each with its inbound and outbound rules), objects and a reachability check and zone matrix; `meshctl firewall show|apply|check` the same over the admin socket. Rate limits are not part of it. Supersedes the custom rules of A5, A29 and A42; amends S7.5, S8.3. | The operator wants the mesh segmented -- which nodes, groups and containers reach which -- configured at deployment and in the GUI, the way an enterprise firewall's zones and policies are. |
| A44 | A policy may have a schedule: days of the week (none is every day) and a window `HH:MM`-`HH:MM` (none is the whole day; an end before the start ends the next day, and the window belongs to the day it starts), read on the wall clock of one IANA time zone for the whole mesh firewall -- the document's `timezone`, else the server's own, which it records at every start as the setting `server_tz` (TZ, else the zone `/etc/localtime` links to, else UTC). The planner copies each schedule (days in the week's order) into its compiled rule and the zone into `policy.tz`, both absent without schedules so such configs hash as before; migration 0007 adds the columns, and the zone lives in the setting `policy_tz`, part of the segmentation document (snapshots, exports, `firewall apply`). Every server's agent compiles only the rules whose window holds at the time of the apply and applies again at the next edge -- a timer, with the 5-minute drift check as the net for a clock that is set or a daylight-saving gap -- so enforcement follows the schedule with the control plane down; a change of the rules in force replaces the table and re-judges the mesh flows, so a closing window cuts the connections it allowed. The simulator (`firewall check --at`, default now), the zone matrix and the Firewall page judge one time and mark the rules not in force; the page sets the zone. The binary embeds the zone database (`time/tzdata`) for distroless and Windows hosts. The servers' clocks decide, so they belong on NTP. Amends A43. | The operator wants policies in force only at certain times (office hours, nights), in the server's time zone by default and configurable. |
| A46 | Dual stack (M8, in progress): the mesh has an IPv6 prefix (setting `mesh_cidr6`, a /48 to /64): a random unique local /64 the server picks at its start when IPv6 was never chosen, changed or given up (`off`, remembered across restarts) by `meshctl ipv6`, `PUT /admin/v1/ipv6` and the Settings page. Every node has an `ip_family` -- `dual` (the default), `ipv4` or `ipv6` -- which decides both its mesh addresses and the endpoints it dials. IPv6 mesh addresses are allocated separately from the IPv4 ones (a role's block r is `<prefix>::r:0/112`, so a node gets the same block in both families; container /112s from `<prefix>::8000:0`) and edited the same way (`node add --ip6`, `node set --mesh-ip6`); a server may publish an IPv6 endpoint (`--endpoint6`), dialled when IPv4 cannot be; a node's containers' IPv6 is opt-in (`--containers6`) beside their IPv4 network. The mesh firewall filters both families (amends A43): references resolve to a node's, a group's, a role's and a container network's addresses of both, address objects and literals take IPv6 (clipped to the IPv6 prefix), the policy carries the prefix (`mesh6`), every server enforces `table inet meshctl` (one rule per family a policy rule names; an older `table ip meshctl` goes in the same transaction) and lets the mesh's IPv6 into its mesh zone (an IPv6 accept-all beside the IPv4 one), and the reachability check takes ends of either family; so a server may be IPv6 only. Custom DNS records (`ip6`) and the upstream resolvers take IPv6 addresses; exports and version diffs carry all of it. A server's join brings its IPv6 endpoint as A17 its IPv4 one (`agent join --endpoint6`, the first global IPv6 on its interfaces, the operator's, a global source address). Agents report the families their host can use (`families` in the status); a family left out is planned away from that node (operational state, `nodes.host_families`, through the reconciler as `node.families`), with a warning, unless the node cannot do without it -- one node's host never refuses the mesh's plan. Agents carry both families on wg0 (addresses, routes, `accept_ra` 2 before IPv6 forwarding), apply a dual-stack config without its IPv6 side on a host without IPv6, fail a dialling peer over to its other-family endpoint when the one it is on stops handshaking (3 min, or 45 s on a new endpoint: `agent run --endpoint-retry`), and carry IPv6 through an exit that has it (table 51820's IPv6 default via wg0; the exit's `meshctl-exit` policy masquerades the IPv6 prefix by a rich rule; Windows binds the tunnel's IPv6 socket too). Every resolver answers AAAA records and listens on the node's IPv6 mesh address too, registered with the host beside the IPv4 one; a phone's profile has both addresses and both of its hub's resolvers, and the hub is found by the mesh prefix its peer carries (a server's container network no longer passes for one). A node's containers' IPv6 (`--containers6`, opt-in) is a /112 whose upper half the runtime hands out: the mesh network is created dual stack (the 8a trial's flags; a host-mode Docker bridge also `gateway_mode_ipv6=nat-unprotected`), and a container-mode agent's compose file sets `disable_ipv6=0`, IPv6 forwarding and proxy NDP; the agent repeats the gateway's and the guard's rules for IPv6 (needing IPv6 policy routing, else that side is left out, the /112 dropped by a main-table blackhole route and the step degraded), claims ::2 (a host-mode bridge ::1 and proxy NDP), keeps one proxy neighbour entry per mesh IPv6 address it routes and per IPv6 address of the mesh view's container names (which agents report and the server publishes in either family), and refuses at once IPv6 from a host-mode bridge to anything but the mesh (Docker makes the bridge the containers' IPv6 default route). No upgrade path: migration 0001 was changed in place (an IPv6-only node has no `mesh_ip`), so an rc database cannot hold IPv6-only nodes; redeploy. | Owner: IPv4 and IPv6, either or both, per node, both by default; a NAS without IPv6 policy routing (A45) must work on IPv4 alone |
| A45 | A Linux kernel with IPv6 but without IPv6 policy routing (it refuses IPv6 rule dumps with EAFNOSUPPORT, as NAS kernels built without IPV6_MULTIPLE_TABLES do) counts as a host without IPv6 rules: exit mode's step 6 manages IPv4 alone, so a spoke without an exit applies normally, and one with an exit is degraded (`exit`, now a degradable step) rather than refused, since IPv6 can neither go through the exit nor be blackholed there -- the status says to turn IPv6 off on that host. Amends A11. | Live test: the NAS (rc.4) never applied its config, "list IPv6 policy rules: address family not supported by protocol", although exit mode was off. |
| A47 | Containers run from the environment: the image's command is `meshctl start`, which reads `MESHCTL_MODE` (`server` or `agent`, no default) and hands the other `MESHCTL_*` variables on as the flags of `server` or `agent run`, so they meet the same checks (docs/commands.md lists them); the server listens on `:MESHCTL_PORT` (default 8080) and `MESHCTL_URL` stays required. `meshctl healthcheck start` checks what `start` runs from the same variables and is the image's health check. In agent mode `start` joins first (`agent.JoinOnStart`): with a token from `MESHCTL_TOKEN` or the file `MESHCTL_TOKEN_FILE` names that it has not used before, keeping the token's fingerprint in `<data>/join.json`; the same token or none on a node that has joined just runs, a new one (`meshctl node token`) joins again with the same keys. A token the server calls spent is remembered so restarts do not ask again; a node that has joined keeps its enrollment when a new token fails; a node that never joined stops with what to do. Every compose and stack file sets `environment:` instead of `command:` and references the token as `${MESHCTL_TOKEN:-}`, never writing it. Refines S12, A13, A28. | Compose files without a command line, and one start command for a container's first run and every run after it: no separate join step. |
| A48 | The control plane and nodes are told apart in container deployments, and meshctl generates no container deployment. `MESHCTL_MODE` is `control` (the control plane: database, web UI, agent API; no WireGuard) or `node` (an agent), unset meaning `node`, so only the control plane's container sets it; `server` and `agent` are refused with the new names (no aliases before 1.0). A node is a server node or a client node by its role on the control plane, never by its container's settings. `meshctl server` becomes `meshctl control` and `healthcheck server` `healthcheck control`; a node's container names the control plane with `MESHCTL_URL` (was `MESHCTL_SERVER`), the variable and value the control plane's own container has. `node compose`, `node network`, their admin routes, the web UI's compose download and the compose renderers are gone: `node show`, `GET /admin/v1/nodes/{name}` and the node page give a node's container network values (network and bridge names, subnet, range, bridge, agent address, zone, resolvers, published port), and docs/containers.md has samples (compose, `podman run`, Kubernetes) that `TestContainerSamples` holds to the posture docs/security.md states. The control plane's files are deploy/compose.control.yml and deploy/stack.control.yml (Swarm label `meshctl.control=true`). A server node runs on its host (install.sh) or in container mode; on the host network in a container it would lack firewalld. Refines S11, S12, A13, A19, A37, A38, A47. | Container deployments are the operator's own files (compose, Podman, Kubernetes), which no generator covers; and "server" named both the control plane and a hub node. |
| A49 | Several meshes on one control plane (M9, in progress). Each mesh's desired state is its own: its nodes (names and addresses unique within the mesh), settings (`server_url` and `server_tz` stay the control plane's), custom DNS records, config versions (numbered from 1 in each mesh), mesh firewall and audit entries (users' entries belong to no mesh). A mesh has a uuid and a slot 0..63; the first one is `default` in slot 0. A node id is never given out twice, so a rollback that re-creates a removed node cannot collide with a node of another mesh. An agent belongs to its node's mesh: every agent request is answered from that mesh, a mesh nudge reaches only that mesh's streams, and a join finds its mesh through the token's node. The control plane reconciles, gives IPv6 to, watches the hubs of and exports every mesh (nightly exports in `/data/exports/<mesh>/`). An admin adds, renames, changes and removes meshes (`meshctl mesh add\|list\|show\|set\|rm`, `/admin/v1/meshes`): a new mesh takes the lowest free slot, the first free 10.x.0.0/16 from 10.77.0.0/16 up, its name as the DNS zone and a random unique local /64 unless given others; a mesh is removed only without nodes. Meshes share no network and no DNS domain: every write (the reconciler, mesh add) refuses an IPv4 network or IPv6 prefix that overlaps another mesh's, and a zone or extra domain equal to, inside or around another mesh's, since agents of two meshes may share a host. Every admin route and command names its mesh (`?mesh=`, `--mesh`, also `export` and `import`, which creates a mesh it does not find), defaulting to the only one; the join answer names the mesh, its uuid and slot. The web UI serves each mesh's pages under `/m/<mesh>/` (the bar names the mesh, a switcher lists the others, `/` opens the first) and a Meshes page that adds, renames and removes them. Access is one level (migration 0010): an admin manages every mesh, the meshes and the users; any other user the meshes granted to them (`user_meshes`), fully, and sees no other (a mesh not granted is the same 404 as none, its audit entries alone on their audit page); `meshctl user add --admin\|--mesh <mesh>`, `user grant\|revoke <name> --mesh <mesh>\|--admin`, `user list` and the Users page manage it; a mesh needs no user of its own (the admins manage it); the first user is always an admin (one asked for a single mesh is refused), and the control plane keeps an enabled admin (the last one can neither lose the role nor be disabled); the admin socket and the host's commands keep full access. An agent records its mesh and slot at join (`state.json`; a slot outside 0..63 is refused) and every config carries the slot (`node.slot`, omitted for slot 0 so the first mesh's configs hash as before); an agent refuses a config for another slot. Everything an agent names on its host comes from the slot (`proto.Slot`), slot 0 keeping a single mesh's names: interface `wg<s>`, a server's default port 51820+s, local UI 7443+s (`agent run --ui-listen auto`, the default), exit mode's rules 10s lower than 32764/32765 and table 51820+2s, the container network's rules 10s higher than 1000../5200.., table 51821+2s, bridge `meshctl<s>` and runtime network `meshctl-mesh<s>`, firewalld zone `mesh<s>` and policies `meshctl<s>-relay\|exit` (a config's rules name the logical zone `mesh`), nftables `table inet meshctl<s>`, the per-interface sysctl keys; so the agents of several meshes share one host, each touching only its own. The fwmark is every slot's (every mesh's tunnel bypasses an exit), and one mesh at a time carries a host's internet: exit mode stays off while another slot's exit rules are there (degraded `exit`, naming that interface; of two that raced, the lower slot keeps it). A host in two meshes is reachable from both, but its tunnels carry no traffic between them: the other mesh's peers drop a source not their sender's. On Windows the slot names the pipe (`\\.\pipe\meshctl-agent-<s>`, which the CLI finds from the data dir's enrollment), the wintun adapter's GUID (third part 0x6c00+s, slot 0's unchanged) and the NRPT keys (third part 6c00+2s and 6c01+2s); exit mode stays off while another meshctl adapter, known by its GUID, holds the split default routes, and the other meshes' tunnels then run through that exit. | One control plane for several meshes; no name, number or address of one mesh may reach another. |
| A50 | One node identity, one live connection; signed answers (M9 checkpoint 9e, in progress). 9e1: the control plane signs every config, mesh view and definitive refusal with `<data>/config.key` (Ed25519, made at first start), over the node, its slot, the request's nonce and the exact body (`X-Mesh-Config-Signature`, `X-Mesh-Refusal-Signature`); its public key goes out with every join (`config_key`) and the agent pins it, checks every answer and every cache at boot (`config.json.sig`, `mesh.json.sig`), and acts on a definitive refusal only when it is signed for its request. Every join makes fresh WireGuard and identity keys, written after the 200; a key any node ever had is refused at a join; earlier keys stay in `node_keys`. A new token (`node token`, the node page, which asks first when the node was seen within 5 minutes) cuts the node off at once: its key is retired, it is no longer enrolled, its peers drop it, and a request signed with a retired key is answered 403 `replaced`, signed; the agent stops (`agent run` exits 3; the unit has `RestartPreventExitStatus=3`; the Windows service stops cleanly). 9e2a: before it stops, a refused agent takes off the host what it made for its slot, in reverse apply order -- DNS registration, container network (bridge included in host mode), firewalld rules, policies and zone, the nft table, exit mode, routes, interface; sysctls stay, a foreign interface of that name is left alone, every step is tried -- and `meshctl agent reset` does the same on a stopped agent; the data dir stays. 9e2b: one live connection per node. A signed `hello` (machine id hash, hostname) opens the node's session (`agent_sessions`, operational); every other request presents it and a one-time ticket in signed headers and gets the next (`X-Mesh-Next-Ticket`); the previous ticket is taken again after a lost answer, anything else is 409 `session` (say hello). A hello while a live holder (seen < 90 s) has the session challenges it on its stream and in its next answer and gets 409 `wait`; the holder answers `POST /alive`, and the waiting copy's next hello is a signed `duplicate`; no answer within 90 s and the copy takes over. A machine other than the one pinned at join (or the last granted hello) is a signed `foreign`. `POST /bye` at a clean stop. The agent keeps `session.json` (a restart carries on), `host.json` (the cache is applied at boot only where the data dir last ran, and only with a session file), `refused.json`; after `duplicate`/`replaced` it forgets its session, after `foreign` it wipes its data dir; a container restarted with a token spent that way is told so without asking. A per-mesh lock per network namespace (abstract socket; Windows global mutex); `--machine-id-file`; every node sample mounts `/etc/machine-id`; dashboard and `node show` name a waiting or refused copy; audit `node.session`, `node.duplicate`, `node.foreign`, `node.replaced`. A rollback or an import keeps an existing node's keys, enrollment and platform. One process per data dir (`agent.lock`, flock / LockFileEx): a second agent or a join under a running one is refused before it touches anything. Refines S6.1, S6.2, S9, A8, A47. | A copied data dir is the node's credential; a proxy inside TLS must not be able to change, replay or forge what agents apply or act on. |
| A51 | Service installation leaves the binary (M9 checkpoint 9f). install.sh (served at `/install.sh`) installs meshctl, the systemd template unit `meshctl-agent@.service` (baked into the script, unchanged), runs `meshctl agent join --mesh <mesh>` and enables and starts `meshctl-agent@<mesh>` (a failed join starts the instance it stopped again, on its earlier enrollment); without systemd it says to run `meshctl agent run --mesh <mesh>`. install.ps1 (served at `/install.ps1`, from an elevated PowerShell with `MESHCTL_TOKEN` and `MESHCTL_MESH` set) checks the Windows binary against its baked SHA-256, copies it to `%ProgramFiles%\meshctl` (stopping and restarting the other meshes' services while it is replaced), joins (a failed copy or join starts every service it stopped again), and creates or updates the service `meshctl-agent-<mesh>` (automatic, restarted on failure, also an exit with an error). Every mesh is alike on a host: the data dir is `/var/lib/meshctl/<mesh>` (`%ProgramData%\meshctl\<mesh>`), the socket `/run/meshctl/<mesh>.sock`; the host's commands (`status`, `exit`, `dns`, `logs`, `ui`, `healthcheck agent`, `agent run`, `agent reset`) take `--mesh`, defaulting to the one mesh that has joined, and `--data` still wins. `agent join --mesh` (default `default`, unless `--data` is given) names the data dir and sends the mesh's name, and the control plane refuses a token of another mesh's node before using it. `node add` and `node token` print the Linux and the Windows install commands and the join, each naming the mesh. Gone: `agent install`, `agent uninstall`, `agent join --no-service`, the binary's systemd and service-manager installers, and `systemctl` from the agent's exec allowlist (firewall-cmd alone). The Windows service is removed with `sc.exe delete` after `agent reset`. Supersedes the service parts of S6.1 step 7, A21 and A33; refines A14. | Installing a service is the host's business: a script an operator can read, with the integrity check and the per-mesh naming in one place, and a binary that runs, joins and resets but never edits the host's service manager. |
| A52 | The first admin from the web UI. While the control plane has no enabled admin, every start makes a one-time setup code (20 random bytes, base32, eight groups of four) and logs it with the setup page's address (`no admin yet: ...`, attributes `setup_page`, `setup_code`). `/setup` takes the latest code with the first admin's username and password (twice), from the UI's own origin only; the user is an admin, audited `user.add` by `setup`, and goes straight on to the authenticator's enrolment as at a first sign-in. The control plane keeps only the code's sha256, in memory, compared in constant time; wrong codes count as failed sign-ins from the address (5 in 15 min lock it out); the code dies with the first admin, made here or by `meshctl user add`, and at the next start. The sign-in page links `/setup` while it is open; once an admin exists `/setup` redirects to the sign-in. `meshctl user add` stays. Refines S8.4 and A9. | A control plane run from Dokploy has no terminal by default, but its log is one click away: the code makes the first admin a browser task without opening the page to whoever finds the URL first. It is the one secret the control plane logs, single-use and dead once an admin exists; whoever reads that log could already reach the container. |
| A53 | Run each node the right way. The web UI's page after a node is added or given a new token shows the ways to run it in a container, filled with its values and its token: a client node on its host's network gets a compose file and a Swarm service, a container-mode node the commands that create its mesh network (Docker, Podman, Swarm) and a compose file and a Swarm service, and both for Docker Desktop on Windows (PowerShell; the PC's `MachineGuid` in a file beside the compose file stands in for `/etc/machine-id`), a host-mode node with containers its network's commands; a server node on its host's network runs from `install.sh` only (it needs firewalld on the host) and the page says so. The samples are templates in `deploy/samples/` with every value checked against its grammar first; docs/containers.md shows them with example values (`TestContainersDocSamples`, regen) and a guide to choosing: a Swarm that runs over the mesh never runs the agents (after a reboot it could not start them), a Swarm over the internet or a LAN may (kernel WireGuard, pinned by a node label, UDP published in host mode, no `no-new-privileges`, which a stack cannot set), and one global service can make every labelled Swarm node a client node, each with its own host's token file. A token file that does not exist holds no token, so a joined node runs on once its file is gone. Two nodes of one mesh pinned to one machine are a warning (dashboard, node page, `node show`). The image's `/data` is 65532:0, mode 0770, so a volume a sample makes from it is the control plane's and root's group's: a node (root, no `CAP_DAC_OVERRIDE`) writes there without another capability. Refines A48 (samples, still no deployment), A47 and A50. | The operator asked for compose and Swarm files on the page, and for Swarm whether it runs over the mesh or not; filled-in samples cut the copy-and-edit errors, and the guide keeps the one shape that cannot work -- agents scheduled by a Swarm that needs their mesh -- off the menu. |
| A54 | A host's agent keeps its data where the operator says. `install.sh --data <dir>` (or `MESHCTL_DATA`) checks the path: absolute; letters, digits, `.`, `_`, `-` and `/` only; no `.` or `..` parts, `//` or trailing `/`; not where the unit hides or empties files or under `/var/lib/meshctl`; not a non-empty directory without meshctl data; not another mesh's. It makes the directory 0700 and links `/var/lib/meshctl/<mesh>` to it before the join (a failed join puts the earlier link back). After the join it writes the drop-in `meshctl-agent@<mesh>.service.d/data.conf`, which sets `RequiresMountsFor=<dir>`, resets `StateDirectory=` and sets `ReadWritePaths=<dir>`. An install without `--data` keeps an existing link, and removes the drop-in once the link is gone. Local commands find the mesh through the link, and its socket stays `/run/meshctl/<mesh>.sock`. Linux only: install.ps1 keeps `%ProgramData%\meshctl\<mesh>`. Refines A51. | The operator keeps a NAS node's data on a data volume. With the link, the mesh's data dir keeps one name, so the unit, the socket and every local command stay as they are. |
| A55 | install.sh and install.ps1 only install; reinstall.sh and uninstall.sh look after a mesh a Linux host has installed, reinstall.ps1 and uninstall.ps1 one a Windows PC has. install.sh stops, before it downloads anything or uses the token, where the mesh has a joined node (`/var/lib/meshctl/<mesh>/state.json`): it says what is there and prints both scripts' commands, and without `--mesh` says that another mesh is another `--mesh` (its own service). reinstall.sh says what is installed and asks at the terminal, or takes `--action`: `reinstall` (meshctl and the unit again from the control plane, a restart; the node keeps its keys), `rejoin` (a new token, new keys, the data where it is; a failed join starts the earlier agent again) or `fresh` (`meshctl agent reset`, the data deleted, then a join with a new token, in `/var/lib/meshctl/<mesh>` or `--data <dir>`). The token comes from `--token`, `MESHCTL_TOKEN` or the terminal without echo. uninstall.sh asks (or takes `--yes`), stops and disables the instance, runs `meshctl agent reset`, and deletes the data dir, the link and the drop-in; it deletes only a directory with meshctl's files and nothing when the reset fails, and with the last mesh gone also the binary and the unit template. The three share one part (`deploy/lib.sh.tmpl`) the control plane writes into each, and are served at `/reinstall.sh` and `/uninstall.sh` beside `/install.sh`; the token page and `node token` print reinstall.sh's `--action rejoin` command, and the token page also its `fresh` (with the token) and `reinstall` commands and uninstall.sh's, which the admin API's enrollment carries as `fresh`, `reinstall` and `uninstall` with their `_windows` forms. The `--data` drop-in also runs the agent on the directory itself (`ExecStart=` reset, then `agent run --data <dir> --socket /run/meshctl/<mesh>.sock`), so the service names its real data dir. The public listener now routes `/install.ps1` (and the new scripts) to the API; it went to the web UI. Windows, the same way: install.ps1 stops where `%ProgramData%\meshctl\<mesh>\state.json` exists (without `MESHCTL_MESH` it says another mesh is another `MESHCTL_MESH`); reinstall.ps1 asks, or takes `$env:MESHCTL_ACTION`, for the same three actions (`reinstall` stops every running mesh's service while the shared binary is replaced and starts them again; `fresh` keeps the service registered and updates it); uninstall.ps1 asks, or takes `$env:MESHCTL_YES = 'yes'`, stops the service, runs `meshctl agent reset`, deletes the service and the data dir (only meshctl's, nothing when the reset fails), and with the last mesh gone `Program Files\meshctl`. They share `deploy/lib.ps1.tmpl`, are served at `/reinstall.ps1` and `/uninstall.ps1`, and the token page and `node token` print reinstall.ps1's rejoin. Each Windows script is one script block (nothing of it stays in the session) and clears the variables that authorize a change once read (`MESHCTL_ACTION`, `MESHCTL_YES`) and the token once the join used it; the token reaches `meshctl agent join` in its environment, never its command line. Refines A51, A54. | A re-run of install.sh quietly gave an installed node new keys, even with another node's token; the operator wants install to install only, a reinstall that asks, and an uninstall. |
| A56 | No link for `--data`: a mesh installed with `install.sh --data <dir>` (or `reinstall.sh --action fresh --data <dir>`) has its data dir recorded in `/etc/meshctl/<mesh>.env`, one line `MESHCTL_DATA=<dir>` (root's, 0644), written with the drop-in after the join and deleted with it by uninstall.sh; nothing is made under `/var/lib/meshctl` for that mesh. The drop-in's command is the unit's with `--data <dir> --socket /run/meshctl/%i.sock` (`agent run --mesh %i --data <dir> ...`). The drop-in resets `ReadWritePaths=` before it sets `<dir>`: such a host may have no `/var/lib/meshctl`, and systemd does not start a unit whose `ReadWritePaths` is missing (status 226/NAMESPACE, found on the first live run). meshctl finds a data dir the same way in every command that takes one: `--data`, else `MESHCTL_DATA`, else the record for `--mesh` (Linux), else `/var/lib/meshctl/<mesh>` (`%ProgramData%\meshctl\<mesh>`); without `--mesh`, the one mesh that has joined on the host, recorded or under `/var/lib/meshctl` (a record wins over a dir there). A data dir given outright whose enrollment names another mesh than `--mesh` is refused, by local commands and `agent join`. The socket of a mesh installed on a Linux host is `/run/meshctl/<mesh>.sock` wherever its data is (`agent.MeshSocket`); any other data dir keeps `<data>/agent.sock`. A record that is not a path `--data` takes stops meshctl (`validate.DataDir`) and the scripts with what to correct. `--data` also takes `@` (Synology keeps package data in `@`-folders such as `/volume2/@apps`): `@` means nothing to systemd (its specifiers are `%`) or to the shell, so the drop-in still takes the path unquoted. The scripts list, check and remove meshes through the records, and uninstall.sh keeps the binary while any record is left. Hosts installed with `--data` before this have a link instead: uninstall.sh and install.sh again (no conversion). Refines A54, A55. | The operator found the link confusing: `/var/lib/meshctl/<mesh>` looked like the data and was not. FHS puts the data under `/var/lib` (or the operator's dir) and the operator's choice of where under `/etc`; one variable for the whole host would not reach `sudo`, could not hold two meshes' dirs, and is not seen by `curl | sudo sh` or cron. |
| A57 | TCP fallback: WireGuard over TLS on a TCP port a server offers. A server's `tcp_port` (0, the default, offers none; `meshctl node add` or `node set --tcp-port`, the web UI's server section, exports) goes into its own config as `interface.tcp_port` and into every spoke's peer for it as `peers[].tcp_port`; links between servers and phone profiles stay UDP only. A host-mode server's firewalld opens it (`tcp`, public zone); a container-mode server's compose and Swarm samples publish it as is, beside the UDP port. The server's agent takes TLS there (a self-signed certificate made at start) and hands each connection's datagrams to its own WireGuard port on 127.0.0.1, where WireGuard roams the spoke to that socket. A spoke turns to it after its UDP endpoints (and the other family's) each received nothing for two keepalives, the endpoint failover's judgement (A59): its peer's endpoint becomes a local UDP socket that carries the datagrams, length-prefixed, over TLS to the endpoint's address on `tcp_port`, dialled past the tunnel (the fwmark on Linux, the default-route interface on Windows). It stays there while it hears the hub, goes on to its endpoint after two silent keepalives there too, and back to its endpoint at once when that connection drops. Both ends report such a peer with `transport: tcp` and the far end's TCP address (`meshctl status`, `node show` and the local UI show `<address>/tcp`), and keep doing so after it leaves the fallback until UDP shows it carries the peer: something received at two samples at least half a `hub_keepalive` apart (owner, 2026-12-03: a status that turned to UDP at the move showed a UDP try a network then cut as working); the admin API lists the hubs a spoke reaches this way (`over_tcp`), and the web UI tags the link `TCP` at both ends (dashboard peer chips, the node page's Connection row and Via column) while the node's state stays `in sync` (owner, 2026-12-02: a warning there read as a fault); a hub that cannot take TLS on its port is degraded `tcp`. The certificate is not pinned: WireGuard authenticates and encrypts both ends, TLS only stops the traffic looking like WireGuard. An agent older than this release decodes a config with these fields but hashes it without them, so it shows as applying until it is upgraded. | Networks that let one WireGuard exchange through and then drop the flow (deep packet inspection) while TCP passes: a laptop on such a VLAN had no tunnel at all, and changing the UDP port does not help against inspection. A port of its own per server keeps it apart from the control plane's HTTPS. |
| A58 | The node role `server` is called `hub`: the stored, wire and config value (`proto.RoleHub`), the CLI (`node add --role hub`), the admin API, the web UI, exports and the firewall's role selector (`role:hub`). `server`, the old name, is still read wherever a role comes in -- `--role`, the admin API, an import, a snapshot restored by a rollback, `role:server` in a policy, an agent's enrolment and its cached config, a config or mesh view from an older control plane -- and nothing writes it. Migration 0014 replaces `nodes.role` (its CHECK names `hub`) and rewrites `role:server` in zones and policies. Every config's hash changes, so every node gets a new version; an agent older than this refuses role `hub`, so the control plane is upgraded first and every node with it. Names of the control plane stay (`internal/server`, the enrolment's `server` URL). Refines S4, A43, A48. | "Server" still named both the control plane and a node with a public endpoint that the others dial (A48 renamed only the command); that node is the hub of its spokes, as `primary hub` and `--default-hub` already said. |
| A59 | The mesh's keepalive: one mesh setting, `keepalive` (20 s for every mesh and by default; `meshctl mesh set --keepalive`, the admin API's mesh settings, the web UI's Settings page, exports), and the agents report every 20 s, not 30 (`proto.Heartbeat`, `agent run --status-every`). Hubs keep each other and their spokes alive with it, so a hub pair and a hub's spokes handshake while idle, a hub others cannot dial stays reachable, and endpoint failover judges hub-to-hub peers too; phones are not kept alive. A spoke or phone may still set a keepalive of its own (`node add|set --keepalive`, prefs, the local UI); `default` (`keepalive_default` in the admin API and prefs) goes back to the mesh's, and a hub refuses one. `nodes.keepalive` holds only a node's own, NULL to follow the mesh's (migration 0015, where a hub's and the old default 25 became NULL); a snapshot or export from before restores a 25 as following the mesh. Liveness is judged by packets received, not handshakes (which renew only every two minutes): a hub's and a spoke's config carries the mesh's keepalive as `hub_keepalive` (last, omitted by an older control plane); at every heartbeat the agent samples each peer's received bytes and reports `rx_age`, the seconds since it last saw them change, which the server stores as a time on its own clock (`peer_status.last_rx`, migration 0016). Endpoint failover dials a hub's other endpoint once nothing came from it for two keepalives (the larger of `hub_keepalive` and the node's own toward it; a second less for the heartbeats' timing: 39 s by default; 3 min for a config without `hub_keepalive`), which replaces 3 min without a handshake, 45 s without a first one and `agent run --endpoint-retry`; relay failover takes a packet from a hub, as well as a handshake, as hearing from it. The control plane shows liveness: a node with an agent is alive while its heartbeat is younger than two and five seconds (45 s, so one lost report, the next arriving late, does not show it dead for a moment; owner, 2026-12-05), else `dead` (red; the 90 s late warning and the 5 min silent state are gone); a peer is alive in a node's report while that report heard from it within two of the peer's keepalives, a second less, and the node is alive; a phone while an alive hub's report says so (`tunnel on`), else `idle`; two alive hubs that peer warn when either hears nothing from the other while it hears others (`<a> and <b> do not reach each other`, `<a> hears nothing from <b>`; the admin API's `reach`). The dashboard, the node page, `meshctl node list|show` and the mesh view (`alive`) show `alive`, and when a node or peer was last seen only once it is not. Refines S4, S6.3, A10, A31, A40, M8. | Hub pairs without traffic had no handshakes, so they looked silent to each other, a hub behind NAT lost its mapping, and nothing could tell a dead hub link from an idle one; one value for the mesh replaces a per-node 25 that every node carried. A received packet is the freshest evidence a peer is up once every hub sends one each keepalive, and an age keeps a node's wrong clock out of the judgement. |
| A60 | The UDP retry: one mesh setting, `udp_retry` (30 minutes for every mesh and by default, 0 for never, at most 1440; `meshctl mesh set --udp-retry`, the admin API's mesh settings, the web UI's Settings page, exports; migration 0017), carried as the last field of the config of a spoke one of whose hubs has a `tcp_port`, and of no other config, which hashes as before. A spoke that has reached a hub over its TCP fallback (A57) for that long dials the hub's endpoint again; when that hears nothing for two keepalives (A59) the hub is back on TCP at once, not on its fallback, and the next try comes `udp_retry` later; a hub that answers stays on UDP and, should it fall silent there, goes back to TCP at once. The agent logs the move as `<hub> to <endpoint> (UDP retry)`. An admin can ask for the try at once: `POST /admin/v1/nodes/{name}/udp-retry`, `meshctl node retry-udp <name>`, the node page's Try UDP again (shown while a link is on TCP); a spoke tries each hub its last report reaches over TCP, a hub has each spoke that reaches it so try it; the request goes as a `udp_retry` event on each agent's stream, best effort, the answer says which agents it reached, and it is audited `node.udp_retry`. | A spoke that fell back to TCP stayed there until its TLS connection ended, so one whose network stopped blocking UDP, or that moved to one that never did without the connection ending, kept paying TCP's head-of-line blocking for hours. Owner, 2026-12-02: try the endpoint only, then straight back to TCP. |
| A61 | The updater: the control plane serves `/update.sh` (`curl -fsSL https://<server>/update.sh \| sudo sh`) and `/update.ps1` (`irm https://<server>/update.ps1 \| iex`), each on its system's shared part with the binaries' checksums baked in like the other scripts. Without arguments, a token or a question it finds every mesh installed on the host (each name held to the mesh name grammar, others skipped with a note), fetches and checks the control plane's release, puts it and the unit in place, writes each mesh's record and drop-in again and restarts every mesh's agent that runs; a stopped one stays stopped (Windows: `Register-Agent` takes whether to start). The token page shows both commands under "Later: update" (the admin API's enrollment: `update`, `update_windows`), with reinstall as the repair of one mesh. A node in a container updates with its image: the samples pin the release, so its tag changes. Update available: each heartbeat's answer carries `control_version`; an agent on an older release (releases only; a pre-release's digits compared as numbers, so rc9 before rc10) shows the line for its kind in `meshctl status` and the local UI (update.sh, update.ps1, or for `meshctl start` the image of that release), and the control plane marks it `outdated` (admin API, `node show`), tagged on the dashboard and with the commands on its node page. | Updating an agent took `reinstall.sh --mesh <mesh> --action reinstall`, then a restart of every other mesh's agent by hand; the person at a far-end node needs one short line. Owner, 2026-12-02. |
| A62 | A dead exit can be turned off, and Windows exit mode has direct routes. While exit mode is on, a Windows agent keeps a host route (/32, /128) to every address a hub may be dialled on (endpoint, fallback) and to the control plane's through the gateway the host would use without the tunnel (`exitmode.Direct`; metric 20100 + slot marks them, active store only): made before the split default routes, moved when the host's default route does, removed with exit mode, at the agent's stop and by `agent reset`, a killed agent's leftovers at the next apply. An address with a more specific route already (the LAN, an operator's own /32, the mesh) gets none, and only the slot's own are ever removed. The bound socket (A11) stays as the second line, and drops the tunnel's IPv4 packets while the host has no default route. The agent reaches the control plane past the tunnel on both systems (`internal/agent/ctrldial`): a spoke's connections carry the fwmark on Linux (a process that may not set it dials plainly, with a warning) and take the direct route on Windows; and since exit mode sends DNS through the tunnel too, the addresses it was last reached at (4 at most, `server.json` in the data dir) are dialled when its name does not lead there, TLS checking the name as ever. Supersedes A35's "the host-route fallback was not needed"; refines A11, S7.3. | First live test on a Windows laptop, 2026-12-25: the bound socket did not hold, WireGuard's packets looped into the tunnel (940 MiB in 82 s, nothing back), and `meshctl exit off`, which needs the control plane, could not get out through the dead exit. Linux had the second half of that too. Host routes fixed it there by hand. |
| A63 | Hubs are asked, not only listened to. At a heartbeat the agent sends each hub it dials and keeps alive one datagram of one byte to its mesh address's port 53, when it last did so a keepalive ago (the hubs' or its own toward the hub, the longer, down to whole heartbeats), at once after failover moved it, and at every heartbeat while UDP has yet to show it carries a peer that left the TCP fallback (A57). WireGuard answers a data packet with a keepalive within 10 s when nothing else goes back, whatever becomes of the data, so each end hears the other once a keepalive; the port is one the mesh firewall's system rules let through on every hub, whose resolver drops the byte unanswered. No config or wire change: it works with hubs of any release, and what counts as dead (A59) stays. Amends A59's "every hub sends one each keepalive". | WireGuard's persistent keepalive is one timer that any packet, sent or received, starts again: with both ends at 20 s the first to send silences the other, which A59 then took for dead after 39 s. Seen live on 2026-12-25: an idle spoke moved a healthy hub between its endpoints and the TCP fallback, and showed it as last seen minutes ago. |
| A64 | The web UI on a phone. On a screen of 760 px or less the bar's links are one row that scrolls sideways, each row of a list is a card with the column's name beside each value (`static/mobile.js`, `app.css`), and fields and buttons are finger-sized. A phone's profile page has Download buttons for the QR code (PNG) and the profile (`.conf`, named after the phone within a tunnel name's 15 characters), both made in the browser (`static/download.js`), so the private key still leaves the server in one answer only (A6). The pages and the plan's warnings call a spoke's or phone's primary hub its relay hub; the stored, wire, CLI and export names stay. Refines A30, S13. | Owner, 2026-12-25: the control plane is used from a phone too, where its tables and bar did not fit and a QR code on the phone's own screen cannot be scanned; and "Hub" did not say what the choice decides, since every hub is reached directly. |
