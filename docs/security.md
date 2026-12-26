# Security

What protects what, and every place an artifact is wider than the default-deny posture, with
the reason. The threat model is spec S9; the amendments that changed it are in spec S17.

## Contents

- [Keys and tokens](#keys-and-tokens)
- [Web UI sign-in (internal/server/auth)](#web-ui-sign-in-internalserverauth)
- [The web UI's pages (internal/server/ui)](#the-web-uis-pages-internalserverui)
- [Input and commands](#input-and-commands)
- [Control plane container](#control-plane-container)
- [Agent service (systemd)](#agent-service-systemd)
- [A node's container on the host network (the NAS)](#a-nodes-container-on-the-host-network-the-nas)
- [Container-mode agent](#container-mode-agent)
- [A node's agent as a Swarm service](#a-nodes-agent-as-a-swarm-service)
- [The host firewall](#the-host-firewall)
- [The mesh firewall](#the-mesh-firewall)
- [DNS](#dns)
- [TCP fallback (internal/agent/relay)](#tcp-fallback-internalagentrelay)
- [The control plane past the exit (internal/agent/ctrldial)](#the-control-plane-past-the-exit-internalagentctrldial)
- [Changes a node asks for](#changes-a-node-asks-for)
- [What a node sees of the others](#what-a-node-sees-of-the-others)
- [The local UI (internal/agent/localui)](#the-local-ui-internalagentlocalui)
- [Windows (M5, in progress)](#windows-m5-in-progress)
- [Interfaces the agent did not create](#interfaces-the-agent-did-not-create)
- [Several meshes on one host](#several-meshes-on-one-host)

## Keys and tokens

| Asset | Protection |
| --- | --- |
| Node private keys | generated on the node by `agent join` (`identity.key` Ed25519, `wg.key` X25519), mode 0600 in a 0700 data dir; the agent refuses to start if either is readable by others. Only public keys are sent. |
| Phone private keys | the one exception (amendment A6): a phone has no agent, so the server generates its X25519 key pair when an operator asks for its profile, keeps only the public key, and puts the private key in that one answer (the profile page, `meshctl node phone`). It is never stored, logged, audited or exported, and no error carries it (`TestRenderRefuses`, `TestPhonePage`); the page is `Cache-Control: no-store` and draws the QR code inline, so no second request has to fetch it; its Download buttons (static/download.js) make their files in the browser from the page (`TestProfileDownloads`), and whoever saves one deletes it. A new profile is a new key, so a profile seen by someone else is revoked by making another; disabling the phone drops it from every hub. |
| Agent identity | every request after join is signed: method, path with query, timestamp, a per-request nonce and the body hash (docs/agent-protocol.md). +-60 s skew; signatures are remembered for 120 s against replay. |
| Join tokens | 32 random bytes, stored as SHA-256, single use, valid one hour; issuing a new one revokes the node's unused ones. Never logged, audited or exported; masked in every error. |
| Admin API | a Unix socket in the data dir, mode 0600: only the server's own user (in the container, `docker exec`) can reach it. Every write is audited with actor `cli`. |
| Local agent API | a Unix socket, 0660 with group `meshctl` (else 0600); status only. Never a network listener. |

## Web UI sign-in (internal/server/auth)

The web UI (internal/server/ui) and the `meshctl user` commands share these accounts.

| Concern | Protection |
| --- | --- |
| Passwords | argon2id, t=3, m=64 MiB, p=4, 16-byte random salt, stored as a PHC string. A sign-in with a hash made under other parameters re-hashes it. At least 12 characters; read by the CLI from a terminal only, never from a pipe, a file or the command line. Never logged, audited or echoed in an error. |
| Unknown users | verified against a dummy hash, so the answer takes as long as a wrong password; unknown user, wrong password and disabled account all get the same error. |
| Second factor | TOTP (RFC 6238, 30 s, 6 digits, +-1 step), enrolled with an authenticator app at the first sign-in. Each accepted time step is recorded with a conditional update, so a code works once, even for two requests racing with it. |
| TOTP secrets at rest | AES-256-GCM with `<data>/secret.key` (32 random bytes, created at first start, mode 0600, refused when readable by others), bound to the user id. A database copy without the key does not reveal them. Back the key up with the database; losing it means `meshctl user reset-totp` for everyone. |
| What agents apply | amendment A50: the control plane signs every config, mesh view and definitive refusal with an Ed25519 key, `<data>/config.key` (made at first start like `secret.key`), over the node, its mesh's slot, the request's nonce and the exact body. The agent pins the public key at join and checks every answer, and every cache at boot (`config.json.sig`, `mesh.json.sig`): a TLS terminator or proxy in the path can read configs (no secrets in them) but can neither change nor replay one, nor make an agent stop. Losing the key means every node joins again. |
| Node keys | amendment A50: every join makes fresh WireGuard and identity keys, written only once the control plane accepted them; a key any node ever had is refused at a join. A new token retires the node's key at once (its peers drop it), and a request signed with any earlier key of the node is answered, signed, `replaced`, so a copy of an old data dir takes down what it brought up (tunnel, routes, rules, firewalld zone, DNS) and stops instead of retrying. One process uses a data dir at a time (`agent.lock`): a second agent, or a join under a running one, is refused before it touches anything. |
| One running copy | amendment A50: a node holds one session; every request presents it with a one-time ticket, so two copies that share a data dir fall out of step within a heartbeat. The copy sent back to hello waits while the holder is challenged, and is refused (signed `duplicate`) when the holder answers with its valid ticket; a copy on a machine other than the node's (the machine id it presents, a hash, pinned at join) is refused (signed `foreign`) and wipes its data dir. Sessions, tickets, challenge nonces and machine ids are random or hashed, kept as sha256, compared in constant time, and never logged, audited or written to `refused.json`. A second agent of the mesh in the same network namespace is refused before it starts (an abstract socket; a global mutex on Windows). The machine id is self-reported: it stops copies, not someone with root on the node's machine, who has its keys anyway. |
| Sessions | a 256-bit cookie `__Host-meshctl`: HttpOnly, Secure, SameSite=Strict, Path=/, host-only. The server stores only its sha256. 12 h idle, 7 days absolute; a session that passed the password but not the second factor lives 5 min and authorizes nothing else. A password change, a TOTP reset or disabling the user ends every session of that user. |
| CSRF | a per-session token, required (header `X-CSRF-Token` or form field `csrf`) on every request that changes something, compared in constant time. |
| Guessing | 5 failures from one address within 15 min lock it out for 15 min; 20 failures for one username within an hour lock the username, from any address. A wrong password, a wrong or used authenticator code, a wrong setup code and a wrong current password on the Account page are each a failure (amendment A65). A right password takes back only its own attempt: the failures before it go on counting until the sign-in is complete (password and code, or password and a confirmed enrolment), so whoever has the password cannot guess codes without limit. An attempt counts from the moment it is let in, so a burst gets no more guesses than the limit. Addresses come from `X-Forwarded-For` only when the peer is a `--trusted-proxies` network. |
| Password hashing load | amendment A65: one password hash runs at a time (64 MiB each, under the control plane's 256 MiB cap) and never inside a database transaction, so sign-ins cannot hold up heartbeats or pages. A sign-in that arrives while another password is being checked is refused at once with 503, `Retry-After: 5` and `the control plane is checking other sign-ins; try again in a few seconds`; it is not hashed and not counted as a failure. Password changes, new users and the first admin wait for their turn. A password reset, or a user disabled, while a password is being checked wins: no session is opened under the old one. |
| Trace of failed sign-ins | every failed password, authenticator code and setup code is a warning in the control plane's log, `failed sign-in` with `step` (`password`, `code`, `setup code`, `current password` for a password change), `user` and `ip`; the failure that starts a lockout adds `sign-in lockout: too many failures from one address` or `... for one username`, with `until`. `user` is the username only when a user of that name exists, else `(unknown)`: people type passwords into that field, so nothing that was typed is logged, and an error of the store during a sign-in is logged without the name too. A wrong setup code always says `(unknown)`. Never the password, the code or a secret. Attempts refused by a running lockout or because another sign-in is being checked are not logged. |
| Accounts | created and recovered with `meshctl user add / passwd / reset-totp` on the server host (they open the database directly, so they work with the server stopped). Every account change is audited, without secrets. Users are never exported. |
| First admin | amendment A52: while no enabled admin exists, every start logs a one-time setup code (100 random bits) and the setup page `/setup` makes the first admin with it, then enrols their authenticator. The code is the one secret the control plane logs: only while no admin exists, only its sha256 kept, in memory, compared in constant time, never stored or audited; it dies with the first admin (made there or by `meshctl user add`) and at the next start. Wrong codes count as failed sign-ins from their address; the form takes posts from the UI's own origin only; with an admin, `/setup` only redirects to the sign-in. Whoever can read the control plane's log until the first admin exists can claim it: make the admin right after the first start. |
| Who manages what | amendment A49: an admin manages every mesh, the meshes themselves and the users; any other user manages, fully, the meshes granted to them (`meshctl user grant <name> --mesh <mesh>`, or the Users page) and nothing else. A mesh not granted answers the same 404 as one that does not exist, its name is in no switcher, and the user's audit log holds their meshes' entries alone. A change refused because it overlaps another mesh names that mesh, its network or its domain only to an admin and to the host's commands; any other user reads that another mesh of the control plane has it (`TestAnOverlapNamesTheMeshOnlyToAnAdmin`, `TestOverlapDoesNotNameAnUngrantedMesh`). The role and the grants are read with the session on every request, so a change applies at once. A mesh needs no user of its own: the admins, or the control plane's host, manage it. The first user is always an admin (one asked to manage a single mesh is refused); the last enabled admin can neither lose the role nor be disabled; an admin can neither change their own role nor disable themselves. The admin socket and the `meshctl` commands on the host keep full access. |

## The web UI's pages (internal/server/ui)

| Concern | Protection |
| --- | --- |
| Script injection | `html/template` escapes every value by context. A strict CSP (`default-src 'none'; script-src 'self'; style-src 'self'; img-src 'self'; connect-src 'self'; form-action 'self'; frame-ancestors 'none'; base-uri 'none'`) allows no inline script or style; `TestTemplatesHaveNoInlineScriptOrStyle` keeps the templates that way. htmx runs with `allowEval` and `allowScriptTags` off. The only other scripts are `static/forms.js` and `static/copy.js`, from the same origin: the first shows and hides a form's fields by their `data-show` conditions and disables the hidden ones, the second puts an element's text on the clipboard when its Copy button is pressed (it only writes the clipboard, never reads it); neither makes a request or evaluates text. |
| Third-party code | one file, htmx 2.0.11, vendored (checked against the npm registry's sha512 when vendored) and pinned by `HTMXSHA256` / `TestHTMXIsPinned`. No CDN, no fonts, no other assets. |
| Cross-site requests | every request that changes something must carry `Origin: <--url>` and the session's CSRF token; the session cookie is SameSite=Strict as well. Sign-in POSTs need the same origin. |
| Framing, sniffing, referrers | `X-Frame-Options: DENY`, `frame-ancestors 'none'`, `nosniff`, `Referrer-Policy: same-origin` (no referrer to other sites; `no-referrer` would make browsers send `Origin: null` on the UI's own posts, failing the origin check), `Cache-Control: no-store` on pages. |
| Idle sessions | only what the user does extends a session; the dashboard's background refresh does not. |
| Writes | every change goes through the same audited, versioned path as `meshctl node`, with actor `user:<name>`; join tokens and phone profiles are shown once and never stored in the clear. |

## Input and commands

Every value from outside the process passes `internal/validate` before it is stored, rendered
into an artifact or handed to a command; validators accept a positive grammar. The agent runs
programs only through `internal/agent/execrun`: an allowlist (`firewall-cmd` alone; the install
scripts set up the service, amendment A51), no shell, and every argv element re-checked against
`[A-Za-z0-9 ._/:=,"-]`. `TestModuleBoundaries`
fails if any other package imports `os/exec`. firewall-cmd arguments are built only from
validated zone, protocol, port and prefix values; `TestHostileRulesNeverReachFirewallCmd` proves a
hostile rule never runs a command. The Linux scripts, install.sh, reinstall.sh and uninstall.sh
(amendment A55) and update.sh (A61), share one part that holds four markers, each validated
(`TestInstallRefusesHostileValues`) and placed inside single quotes, and the static unit as a
quoted here-document; the Windows scripts, install.ps1, reinstall.ps1, uninstall.ps1 and update.ps1, share
one part with three, the same way. Every script checks the mesh name it is given, or each one update.sh and update.ps1 find
installed, against the name grammar before it names a unit, a service or a directory, hands the join token to meshctl in
`MESHCTL_TOKEN` rather than on its command line, and never prints it
(`TestScriptsNeverPrintTheToken`, `TestPS1ScriptsNeverShowTheToken`); reinstall.sh and
reinstall.ps1 ask for it without echo (`Read-Host -AsSecureString` on Windows). The Linux
scripts' questions read the terminal, never stdin, which is the script itself
(`TestScriptsReadTheTerminal`). A Windows script runs inside the PowerShell session that pipes it
into iex, so each is one script block (`TestPS1ScriptsKeepToTheirBlock`): none of its functions,
variables or preferences stay in the session, nothing in it exits that session, it removes the
token from the session's environment once the join has used it, and it clears `MESHCTL_ACTION`
and `MESHCTL_YES` as soon as it has read them, so a later run in the same window never deletes a
mesh's data without asking.

## Control plane container

`deploy/compose.control.yml`, `deploy/stack.control.yml` (and the dev stack) state their posture
explicitly, pinned by `TestControlComposePosture`, `TestControlStackPosture` and
`TestDevComposePosture`, which also forbid every widening token (`cap_add`, `devices`,
`network_mode`, `privileged: true`, host mounts, ...); the control plane sample in
docs/containers.md is held to the same by `TestContainerSamples`:

| Setting | Value |
| --- | --- |
| user | `65532:65532` (distroless `nonroot`) |
| privileged | `false` |
| capabilities | `cap_drop: [ALL]`, none added |
| privilege escalation | `no-new-privileges=true` |
| root file system | read-only; `/tmp` is a 16 MiB tmpfs |
| network | the external `dokploy-network` bridge, `expose` of the control plane's port only (8080, or `MESHCTL_PORT`); nothing published on the host (the dev stack and the sample publish on `127.0.0.1` only) |
| storage | the named volume `meshctl-data` at `/data`; the image's `/data` is 65532:0, mode 0770, so a node's volume made from it is writable by root's group too (a node has no `CAP_DAC_OVERRIDE`) and by nobody else |
| limits | 256 MiB memory, 256 pids |

The image is distroless static, built `CGO_ENABLED=0` from pinned base-image digests.
The one dependency that is not pinned, on purpose, is the trivy scanner: the dev scripts run
`aquasec/trivy:latest` when no `trivy` is on `PATH`, and the release workflow's SHA-pinned trivy
action fetches the latest trivy. The dev scripts give that container no Docker socket, only the
saved image, read-only. In the release workflow it runs in the job that may push to GHCR.

## Agent service (systemd)

`deploy/meshctl-agent@.service` is installed unchanged by install.sh (amendment A51), one
instance per mesh (`meshctl-agent@<mesh>`, data in `/var/lib/meshctl/<mesh>`); `TestUnitPosture`
pins its `[Service]` section exactly. The agent owns its interface, its routes, two sysctls and
(on hubs) firewalld, so it runs as root -- but bounded:

| Setting | Why |
| --- | --- |
| `CapabilityBoundingSet=` / `AmbientCapabilities=CAP_NET_ADMIN CAP_NET_BIND_SERVICE` | the only capabilities: links, addresses, routes, WireGuard, the resolver on :53, and DNS registration with systemd-resolved (which asks for CAP_NET_ADMIN). Root without `CAP_DAC_OVERRIDE`, `CAP_SYS_ADMIN` and the rest. |
| `NoNewPrivileges=yes`, `RestrictSUIDSGID=yes` | nothing it starts can gain privileges |
| `ProtectSystem=strict`, `ReadWritePaths=/var/lib/meshctl` | the file system is read-only except the data dir and the two runtime dirs below |
| `RuntimeDirectory=meshctl wireguard`, `RuntimeDirectoryPreserve=yes` | `/run/meshctl` holds every mesh's local API socket (`<mesh>.sock`), `/run/wireguard` the userspace backend's UAPI socket that `wg show` reads; both are kept across restarts, so another WireGuard daemon's socket in `/run/wireguard` is never removed with the agent's |
| no `ProtectKernelTunables` | deliberate: relay and exit hubs need `net.ipv4.ip_forward` written to `/proc/sys` |
| `ProtectHome`, `PrivateTmp`, `ProtectKernelModules`, `ProtectKernelLogs`, `ProtectControlGroups`, `ProtectClock`, `ProtectHostname`, `RestrictNamespaces`, `RestrictRealtime`, `LockPersonality`, `MemoryDenyWriteExecute`, `SystemCallArchitectures=native` | standard hardening; none of it is needed by the agent |
| `DevicePolicy=closed`, `DeviceAllow=/dev/net/tun rw` | only the tun device, for the userspace backend |
| `RestrictAddressFamilies=AF_UNIX AF_INET AF_INET6 AF_NETLINK` | sockets, D-Bus to firewalld, and netlink for links and routes |
| `UMask=0077`, `StateDirectory=meshctl/%i`, `StateDirectoryMode=0700` | each mesh's data dir, and everything it writes, is private |
| `RestartPreventExitStatus=3` | an agent the control plane refused (exit 3, amendment A50) stays stopped until an operator acts; every other exit is restarted |

install.sh `--data <dir>` (amendment A54) adds one drop-in to the mesh's instance, which
`TestInstallDataDropIn` pins; reinstall.sh writes it again (amendment A55). It contains exactly:

- `RequiresMountsFor=<dir>`;
- `StateDirectory=`, so the instance makes no state directory under `/var/lib/meshctl`;
- `ReadWritePaths=` then `ReadWritePaths=<dir>`, so the agent can still write only in its data
  dir: the unit's `/var/lib/meshctl` is dropped, which a `--data` host may not have (systemd
  does not start a unit whose `ReadWritePaths` is missing);
- `ExecStart=` and `ExecStart=/usr/local/bin/meshctl agent run --mesh %i --data <dir> --socket
  /run/meshctl/%i.sock`: the unit's own command, run on `<dir>` itself, with the socket local
  commands use for an installed mesh.

Beside it, the record `/etc/meshctl/<mesh>.env` (root's, 0644, amendment A56) holds one line,
`MESHCTL_DATA=<dir>`, which `TestInstallDataRecord` pins: meshctl's local commands read it to
find the data dir. meshctl takes only a path of the same grammar from it (`validate.DataDir`, at
most 4 KiB read) and stops with what to correct otherwise. A data dir given with `--data` or
`MESHCTL_DATA` whose node joined another mesh than `--mesh` is refused before anything is dialled
or written, so a variable left set in a shell (or a machine-wide one on Windows, which services
inherit) never acts on another mesh's agent (`TestDataDirFromTheEnvironment`).

install.sh accepts `<dir>` only as an absolute path of letters, digits, `.`, `_`, `@`, `-` and `/`, so
no quote, unit-file specifier or extra line can reach the unit file. It refuses:

- a path under `/home`, `/root`, `/run`, `/tmp`, `/var/tmp`, `/proc`, `/sys`, `/dev` or
  `/var/lib/meshctl`, checked again after links are followed;
- a non-empty directory with no meshctl data in it;
- another mesh's directory.

It makes the directory 0700 (`TestInstallChecksTheDataDir`).

uninstall.sh and reinstall.sh's `fresh` delete a mesh's data dir only after `meshctl agent reset`
has taken off the host what the agent made, and only a directory that holds meshctl's files
(`state.json` or `agent.lock`) or nothing; a record of a path install.sh would not write stops
them before anything is deleted, and uninstall.sh's `--data` must be the recorded directory.

`systemd-analyze security --offline=true deploy/meshctl-agent.service` (the unit before it became
a template) rated it 4.3, "OK",
on EL10 before `ProtectKernelLogs=yes` was added (2026-10-16). What it still counts is what the
agent is for -- root with network capabilities, netlink and IP sockets, the host's network, the
tun device, writable kernel tunables -- plus `SystemCallFilter`, the one large step left. A
syscall the filter missed would kill the agent and drop the tunnel (and `firewall-cmd`, which the
agent runs, inherits the filter), so it waits for a test on a real AlmaLinux node.

With the userspace backend (`agent run --wg-backend userspace`, or `auto` on a host without the
module) the agent itself is the WireGuard implementation, wireguard-go on a tun interface it
creates and marks like a kernel one (alias `meshctl`). Its UAPI socket,
`/var/run/wireguard/wg0.sock`, is created under umask 077, so only root reaches it, and accepts
what a root `wg set` could change through the kernel; it is best effort, and where it cannot be
created only `wg show` loses sight of the interface. The configuration the agent hands the device
never reaches a log: wireguard-go logs no private key, and errors that read the device back
name the field, never its value (`TestParseUAPIRejectsMalformedValues`).

## A node's container on the host network (the NAS)

meshctl deploys no node's container (amendment A48): docs/containers.md has the samples an
operator copies, rendered from the templates the web UI fills with a node's values
(deploy/samples/, amendment A53; every value is checked against its grammar first,
`TestSamplesRefuseHostileValues`), and `TestContainerSamples` (deploy/samples_test.go) parses each
one -- the compose files, the Swarm stacks, the `podman run` lines, the Kubernetes manifests --
and fails on any key, capability,
device, sysctl, volume or port beyond what is listed here, and on a join token written into the
sample. A client node on the host network (amendments A13, A19, A28) widens exactly what an agent
that owns the host's `wg0` needs:

| Setting | Value | Why |
| --- | --- | --- |
| user | `0:0` | capabilities do not survive `no-new-privileges` for another user; this root holds only the two below |
| privileged | `false` | |
| capabilities | `cap_drop: [ALL]`, `cap_add: [NET_ADMIN, NET_BIND_SERVICE]` | wg0, its addresses and routes; the resolver on :53 |
| privilege escalation | `no-new-privileges=true` | |
| network | `network_mode: host` | wg0 and its routes belong to the NAS, not to a container network |
| devices | `/dev/net/tun`, unless the host's module is used (`MESHCTL_WG_BACKEND=kernel`) | wireguard-go's interface |
| root file system | read-only; `/tmp` is a 16 MiB tmpfs | |
| storage | one bind mount: a host directory at `/data` (Kubernetes: a `hostPath` of `/var/lib/meshctl`) | keys and the cached config |
| machine id | the host's `/etc/machine-id`, read-only (Kubernetes: a `hostPath` of that file) | pins the node to its machine (amendment A50); the agent sends only a hash of it |
| limits | 256 MiB memory, 256 pids | |

Every value `meshctl start` reads from the environment passes `internal/validate` before it is
used, as on the command line. The samples carry no secret (amendment A47): a compose file
references `${MESHCTL_TOKEN:-}`, which compose fills from a `.env` file or the shell, `podman run
-e MESHCTL_TOKEN` takes it from the shell, and the Kubernetes manifest mounts a secret as a file
for `MESHCTL_TOKEN_FILE`. A hub node does not run on the host network in a container: its
firewall step needs firewalld on the host, which the image cannot reach.

**The join token in a container (amendment A47).** `meshctl start` reads the token from
`MESHCTL_TOKEN` or from the file `MESHCTL_TOKEN_FILE` names (absolute path, at most 1 KiB, the
token grammar checked, masked in every error). Taken from the environment, the token is visible
to whoever can `docker inspect` the container; it is single-use, expires, and stops being
useful once the node has joined, and the file form (a compose secret at
`/run/secrets/meshctl_token`) keeps it out of the environment. The data directory keeps only a
fingerprint of the last token used, `join.json` (0600): a sha256 over a fixed prefix and the
token, so it is not the lookup key the server stores. The agent's one exec site runs its
commands with an explicit environment, so the token reaches no child process.

## Container-mode agent

A container-mode node (amendment A37) runs the agent from the container-mode sample in
docs/containers.md. The agent lives in its own network namespace: its capabilities act there
only, and the host, its addresses and its LAN are not on the mesh. `TestContainerSamples` holds
the sample to this list and forbids every other widening token, including the host network:

| Setting | Value | Why |
| --- | --- | --- |
| user | `0:0` | as the NAS: capabilities do not survive `no-new-privileges` for another user |
| privileged | `false` | |
| capabilities | `cap_drop: [ALL]`, `cap_add: [NET_ADMIN, NET_BIND_SERVICE]` | wg0, its routes and the gateway's policy rules, in the agent's namespace; the resolver on :53 |
| privilege escalation | `no-new-privileges=true` | |
| network | its own namespace on two networks: an egress network and the external `meshctl-mesh` | the runtime NATs its WireGuard UDP; containers attach to the mesh network |
| sysctls | `net.ipv4.ip_forward=1`, `net.ipv4.conf.all.proxy_arp=1`; with the containers' IPv6 also `disable_ipv6=0`, IPv6 forwarding and `proxy_ndp` | the gateway forwards and answers ARP (and neighbour discovery) for mesh addresses; all are per-namespace |
| devices | `/dev/net/tun` unless the kernel backend | wireguard-go when the host has no module |
| ports | one UDP port, on a hub node only; with its TCP fallback (amendment A57) also that TCP port, the same on the host | the node's endpoint and its WireGuard over TLS; nothing else is published |
| root file system | read-only; `/tmp` is a 16 MiB tmpfs | |
| storage | a named volume, or a host directory, at `/data` | keys and the cached config; a named volume starts as the image's `/data` (65532:0, 0770), which root writes through its group, with no `CAP_DAC_OVERRIDE` added |
| machine id | the host's `/etc/machine-id`, read-only; on Docker Desktop for Windows a file beside the compose file holding the PC's `MachineGuid` | pins the node to its machine (amendment A50) |
| runtime socket | the host's Docker (or Podman) API socket at `/var/run/docker.sock`, `:ro`; left out with `MESHCTL_RUNTIME_SOCKET=off` | the containers' names (amendment A38, below) |
| limits | 256 MiB memory, 256 pids | |

The mesh network is internal (Podman: without its DNS), with the whole mesh on the link and the
node's upper /25 handed out; the bridge address .1 is the host's. What may cross the gateway is
its policy routing, in its own namespace (`internal/agent/containers`): forwarded traffic from
wg0 reaches only the node's subnet and never the bridge address, from the mesh side only the
subnet reaches the mesh, and everything else forwarded is blackholed -- so the host reaches no
mesh address (the gateway does not even answer its ARP), no mesh peer reaches the host or the
gateway's egress network, and a peer that routes a foreign address to the gateway gets nowhere
(the M6 trial's R0-R7, and `TestContainerNetworks` in e2e). The containers' IPv6 (M8, opt-in)
is held by the same rules for IPv6, which need the kernel's IPv6 policy routing. Without it the
agent fails closed: it leaves the IPv6 side out (no gateway address, no proxy entries) and puts
a blackhole route for the node's /112 in the main table, so although the container's sysctls turn IPv6
forwarding on and the runtime gives the network its IPv6, nothing a peer routes to the /112
(the bridge address included) is forwarded, and with no one answering neighbour discovery for
the mesh the containers and the host send nothing into it; the step reports degraded until the
node's `--containers6` is turned off.

**Host mode with containers.** The host is on the mesh and routes the subnet on the bridge
`meshctl0` the agent owns. A runtime that lets anyone who routes to the host reach its containers
(Docker's `nat-unprotected`, which the mesh needs so its peers reach unpublished ports) must not
open them to the host's LAN: four policy rules let only wg0, the bridge and the host itself reach
the subnet, and blackhole it from every other interface (the trial's G1-G5; e2e's LAN host); the
IPv6 rules do the same for the /112, and IPv6 from the bridge reaches the mesh's prefix only. One
consequence: a port published on the host for a container on the mesh network is not reachable
through that network from outside; publish it on the container's other network.

**The runtime socket** (amendment A38) is the widest token in the sample: whoever can talk to it
controls the runtime, and so the host -- `:ro` on the mount does not limit the API, it only says
what the agent does with it. The agent sends GET requests only (`internal/agent/names`): the
containers on `meshctl-mesh`, each one's details, the event stream. Every answer is size-capped
(8 MiB for the list, 1 MiB per container, 64 KiB per event), a container ID must be 64 hex
characters before it becomes part of a path, and every name passes `validate.Hostname` or is left
out. A compromised agent container could use the socket: leave the mount out and set
`MESHCTL_RUNTIME_SOCKET=off`, or put a socket proxy that allows only GET on `/containers` and
`/events` in front where that matters.
A host-mode agent already runs as root on the host and opens the socket it finds
(`--runtime-socket off` stops it).

What a node reports is checked by the server before anyone resolves it: a name whose address is
not one of the reporting node's containers' (inside its /24, not .0, .1, .2 or .255) is not kept,
so a node cannot point a name at another node, its gateway or the host; a name in the zone must be
one label (any other name must lie inside an extra domain, below), and a node's name, a custom record's and the host of the server's URL are never given
to a container, so a container cannot take over `vps-1.<zone>` or the server's address. Names
are not secrets: the mesh view carries them to every node, as DNS would.

**Extra domains** (amendment A39) are domains the mesh takes over: the hosts send them to the
mesh resolver, which answers the containers' names in them and forwards every other name in them
to the mesh's upstream resolvers, whoever asks -- only those domains, so the resolver is still
not an open forwarder. A container may then claim any name in such a domain, which is why the
operator chooses them: at most 8, never the zone or around it, no .arpa but home.arpa, and never
the domain of the server's own address (`CheckServerDomains`), which every agent must resolve
without the mesh.

**Full names** (amendment A71) let whoever may edit a mesh's DNS records decide where its
members' lookups of one public name go, and only so far: the record follows a node, so the answer
is always a mesh address of that mesh (there is no fixed IP for a full name), only that name is
answered, and only members ask the mesh resolver. The name's other records are neither answered
nor forwarded, so a lookup of it never leaves the node; the names under it are forwarded to the
mesh's upstream resolvers for anyone, as in an extra domain, since a Linux host sends them along.
TLS is untouched: the node must hold the name's certificate to be believed. Refused: one label,
`local`, `localhost` and reverse names, the zone, inside it or around it, an extra domain itself,
the server's own address or a domain that holds it (`holdsServer`), another mesh's domain, and
more than 32. A browser's own DNS over HTTPS bypasses it, as it bypasses the host's resolver.

## A node's agent as a Swarm service

Amendment A53. Where Swarm does not run over the mesh, a node's agent may be a Swarm service
(docs/containers.md has three samples: a client node on the host network, a container-mode agent,
and a global service that makes every labelled Swarm node a client node). A stack cannot state all
a compose file does; `checkStackSample` (deploy/samples_test.go) pins what it does state:

| Setting | Value | Why |
| --- | --- | --- |
| `no-new-privileges` | not set | a stack has no security options; the agent runs as uid 0 holding only `NET_ADMIN` and `NET_BIND_SERVICE`, read-only, in an image with no setuid binary, so there is nothing to gain privileges through |
| `/dev/net/tun` | not mapped | a stack cannot map devices: the agent uses the host's WireGuard module (`MESHCTL_WG_BACKEND: kernel`) |
| host network | the external network `host` | a stack's way to `network_mode: host` |
| published port | UDP, `mode: host` | through Swarm's ingress mesh, peers would show up from the ingress's address, and WireGuard follows a peer's address |
| placement | one node label per agent (`meshctl.<mesh>.<node>`; the global service `meshctl.<mesh>`) | its data volume and its machine id are its host's |
| the global service's token | `/etc/meshctl` mounted read-only, `MESHCTL_TOKEN_FILE` | a token per host, in a file only root reads; it may go once the node joined (a missing file holds no token) |

A Swarm that runs over the mesh never runs the agents: after a reboot it could not start them.

Two nodes of one mesh on one machine -- their agents present the same machine id -- are a warning
(`duplicated machine`, with the other nodes' names) on the dashboard, the node page and in
`node show`: they fail together and clash on the mesh network's and the bridge's names. Nodes of
different meshes share a host freely.

## The host firewall

On hubs the agent creates firewalld's `mesh` zone (target DROP) bound to `wg0`, with one rule
that accepts everything from the mesh CIDR, and udp/51820 in the public zone (and the hub's TCP
fallback port, when it offers one: amendment A57); what crosses the mesh
is the mesh firewall's to decide (below). A rule's note is display-only and never reaches
firewall-cmd. It records what it added in `firewall.applied.json`
and only ever removes its own rules. Every 5 minutes, and at every start, it asks firewalld again
(the zone's interface at runtime too, and each recorded rule) and puts back what was changed
underneath it. `--no-firewall` turns this off for hosts whose firewall is managed elsewhere.

Forwarding is opened only where the plan needs it (amendment A4), as two policies the agent owns by
name: `meshctl-relay` (mesh to mesh) on a hub that relays between spokes, and `meshctl-exit`
(mesh to public, masqueraded) on an exit-capable hub. Nothing else may forward: the mesh zone's
DROP target still applies to every other path, so a spoke reaches another spoke only through its
relay and the internet only through a hub an operator allowed with `--can-exit`. A policy
changed by hand is put back as a whole; one the plan no longer asks for is deleted. Their argv is
built from constants only (`TestForwardingPolicies` pins it).

## The mesh firewall

Zones and policies (amendment A43) decide which mesh addresses reach which. Every packet between
two nodes crosses a hub -- spokes and phones peer only with hubs -- so every hub enforces
the same compiled policy on what it relays, receives and sends, and a spoke needs no firewall of
meshctl's to be segmented; its own still guards its host. The policy starts with system rules no
policy changes (ping across the mesh, DNS to the hubs, Swarm only between hubs), then the
operator's policies in order (first match wins), then an allow within each zone that does not deny,
then drops the rest. A mesh starts with the policy `allow-all` last, so nothing is cut off until an
operator narrows it; deleting it makes the mesh deny by default. An address is an identity because
WireGuard drops a packet whose source is not in the AllowedIPs of the peer it came from: a spoke
cannot send as another, and a container network is its node's /24. Same-node traffic (a node and
its own containers, two of its containers) does not cross a hub and is not filtered.

A hub enforces it in a table of the agent's own (`table inet meshctl`, nftables over netlink, no
binary; IPv6 between mesh addresses is filtered as IPv4 is, M8): installed before the hub gets the peers it filters and before firewalld
lets the mesh through the mesh zone. A config whose table cannot be installed is not applied, and
it fails closed (amendment A66): the previous table goes on filtering the previous peers and the
previous config is put back at once; with no table of the agent's in place (after a reboot, or
after `nft flush ruleset`) every peer is taken off the interface, or the interface is removed, so
the hub is out of the mesh, not open, until an apply succeeds. An accept in one nftables table does not end the walk through another, so the table
only ever takes away what firewalld lets through: a packet arriving on the public interface stays
in the public zone, whatever its source. A changed policy deletes the connection tracking of mesh
flows, so an open connection the new policy denies stops at its next packet. Every apply and the
5-minute drift check compare the table's fingerprint and put back one that was changed or deleted.

Every value of the document passes `internal/validate` on the way in (names, addresses, services,
`kind:name` references); the planner refuses a change that would leave a reference to nothing, and
the agent checks the compiled policy against the same grammar, so no operator string reaches the
kernel: the agent's rules carry addresses, ports and verdicts only. Literal addresses are clipped to
the mesh, since the firewall only sees mesh traffic: traffic to or from outside the mesh (an exit's
internet traffic) is not filtered by it.

A scheduled policy (amendment A44) is in force only inside its window, on the wall clock of one
time zone, and each hub judges the window by its own clock: a hub whose clock is wrong
enforces the wrong window, so hubs belong on NTP (their agents' signatures already need clocks
within a minute of the control plane's). Days, times and the zone name are positive grammars
(`validate.Schedule`, `validate.TimeZone`: an IANA name, never `Local`, never a path) checked on
the way in and again by the agent; the zone database is the host's or the one built into the
binary. Outside a window the next rule decides -- an allow out of hours falls to what follows it,
and a deny out of hours lets it through -- and a window that closes cuts the connections it
allowed, as any policy change does.

## DNS

Each node's resolver (`internal/agent/dns`) listens on its mesh IP (and its containers' gateway)
only, never on a public or LAN address, and answers the mesh zone from the config the server
signed off. It is not an open resolver: other names are REFUSED, except in exit mode (the node's
own lookups, which then go through the tunnel), from the containers of any container network on
the mesh, and, on a hub, from the /32 of a phone whose hub it is (`forward_for`) -- all of
them mesh members.
Hubs open 53 only in the mesh zone. Forwarding goes to the operator's upstream resolvers,
validated as IPv4 addresses outside the mesh.

The host side changes only systemd-resolved's settings for wg0, over the system bus, and is
taken back on `dns off` and when the agent stops; `/etc/hosts` and `/etc/resolv.conf` are never
written. resolved accepts it because the agent holds CAP_NET_ADMIN; calls never start resolved
where it is not running. DNSSEC is off for wg0's lookups only: the mesh zone is not signed, and
in exit mode the upstream resolvers (1.1.1.1 and 9.9.9.9 by default) validate. An agent in a
network namespace other than the host's does not register at all, since resolved would apply its
interface index to one of the host's interfaces.

## TCP fallback (internal/agent/relay)

A hub with a TCP fallback port (amendment A57) takes TLS on that port and hands what arrives
to its own WireGuard on 127.0.0.1; nothing else listens there. TLS is camouflage, not a security
layer: the certificate is self-signed, made when the agent first listens and never written to
disk, and spokes do not check it. WireGuard inside authenticates the hub and encrypts every
packet, so whoever intercepts the TLS sees what a UDP observer sees without it -- sizes and
timing, never content -- and can pose as neither end.

A connection must finish the TLS handshake and send the 4-byte hello within 10 s; after that each
frame must be a size WireGuard sends (32 bytes up to the largest MTU plus 32), or the connection
is closed before anything reaches WireGuard. A spoke that sends no frame for 3 minutes is closed
(its keepalive sends one far more often). At most 256 connections are open at once; more are
closed as they arrive, logged once until a slot frees. A scanner that finds the port gets a TLS
handshake and nothing more: WireGuard answers only datagrams its keys verify.

On a spoke the fallback's socket is on 127.0.0.1 and takes datagrams from the local WireGuard's
port only. Its TLS connection leaves the host past the tunnel: with the fwmark exit mode's rules
let past on Linux (which needs the CAP_NET_ADMIN the agent already holds), bound to the default
route's interface on Windows.

## The control plane past the exit (internal/agent/ctrldial)

A spoke's connections to the control plane leave the host past the tunnel too (amendment A62), so
a dead exit can be turned off: the network the spoke is on sees that it talks to the control
plane, as it sees WireGuard's packets to the hubs. The addresses it was last reached at are kept
in `server.json` (0600) in the data dir and dialled when DNS does not lead to it. An address is kept
only after TLS verified the certificate on it (apart from the look-up before a cached exit), and
one whose handshake fails, a captive portal for instance, moves behind the others. They are hints,
not trust: TLS checks the certificate against the name in the URL whichever address answers, and
the agent's requests and the control plane's answers are signed as always.

## Changes a node asks for

A node can change only its own exit, keepalive and MTU (`POST /api/v1/agent/prefs`, amendment
A10), signed with its identity key like every agent request, through the same reconciler, plan
check and audit as an operator's change (actor `node:<id>`). It cannot name another node, widen
its AllowedIPs or pick a hub that is not exit-capable. On the node, `meshctl exit` reaches the
agent over the local socket (root or group `meshctl`), which validates the request before it
leaves the node. `meshctl dns on|off` stays on the node and changes only its own registration.

## What a node sees of the others

Any joined, enabled node can read the mesh view (`GET /api/v1/agent/mesh`, amendment A31): each
node's name, role, mesh IP, hub, exit, dashboard state, last seen and versions -- most of which
its own config and the DNS zone show already. It carries no key, endpoint, hostname, observed
address or error text, so a compromised laptop learns from it neither another node's public
address nor what failed where. It does carry the containers' published names and mesh addresses
(amendment A38), which every node's resolver answers anyway. The agent validates the view before it caches it in `mesh.json`
(0600) or serves it on the local socket. `meshctl logs` reads the agent's in-memory log over the
same socket (root or group `meshctl`); the log never carries a key or a token, so it shows what
the journal does.

## The local UI (internal/agent/localui)

Each agent serves its UI on a loopback address only (`--ui-listen` refuses any other; amendment
A7, A32). Loopback TCP is open to every local user and, through DNS rebinding, to any web page, so:

- **Sign-in** is a link from `meshctl ui`, which needs the agent socket (root or group
  `meshctl`): whoever can sign in could run `meshctl exit` anyway. The link's token is 32 random
  bytes, kept as its sha256, good for 2 minutes and once; at most 8 are outstanding. Tokens and
  cookies never reach the log.
- **The session** is a cookie of 32 random bytes (sha256 kept), `HttpOnly`, `SameSite=Strict`,
  path `/`, not `Secure` (the UI is plain HTTP on loopback); an idle hour or 12 hours end it, at
  most 8 live in memory, and an agent restart ends them all.
- **Every request** must name the UI's own host (`127.0.0.1:7443` or `localhost:7443`; the
  agent of a mesh in slot s listens on 7443+s), or it gets 421 and reaches nothing -- a rebinding
  page cannot even spend a link.
- **Every change** is a POST whose Origin is the UI's and whose form carries the session's CSRF
  token (compared in constant time), at most 16 KiB; values are validated before they leave the
  page, and exit, keepalive and MTU go to the server through the same signed relay as `meshctl
  exit`, where they are checked again and audited as `node:<id>`.
- **Every answer** carries `default-src 'self'; frame-ancestors 'none'; form-action 'self';
  base-uri 'none'`, `X-Frame-Options: DENY`, `nosniff`, `Referrer-Policy: same-origin` and `no-store`; the pages
  carry no script.

What remains: browsers send a host's cookies to every port of it, so a program another local
user runs on a different loopback port receives this browser's session cookie if the browser
visits it, and could use it until the session ends. The session reaches no more than `meshctl`
on the node does -- exit, keepalive and MTU (checked and audited by the server), split DNS, a
tunnel restart, the mesh view and the log -- for at most 12 hours; sign out when done, and on a
machine other people log in to, run the agent with `--ui-listen off`.

## Windows (M5, in progress)

- **The service** `meshctl-agent-<mesh>` (amendment A51), which install.ps1 creates, runs
  `meshctl agent run --mesh <mesh>` (data in `C:\ProgramData\meshctl\<mesh>`) as LocalSystem,
  started with Windows and restarted on failure. install.ps1 and reinstall.ps1 check the binary
  against the SHA-256 the control plane baked into them before they copy it to Program Files;
  installing, changing or removing the service takes an elevated prompt. uninstall.ps1 (and
  reinstall.ps1's `fresh`) delete a mesh's data dir only when it holds meshctl's files
  (`state.json` or `agent.lock`) or nothing, and nothing when `meshctl agent reset` fails
  (amendment A55).
- **The data dir** gets a protected ACL that every file in it inherits: SYSTEM and Administrators
  only (`D:P(A;OICI;FA;;;SY)(A;OICI;FA;;;BA)`), the Windows form of mode 0700, since file modes
  mean nothing there. An unelevated process that opens a data dir (a test) is
  added too, so it keeps access to what it made. The keys, the cached config and the service's
  `agent.log` live there.
- **The local API** is the named pipe `\\.\pipe\meshctl-agent`, which only Administrators and
  SYSTEM may open (`D:P(A;;GA;;;BA)(A;;GA;;;SY)`, amendment A7): `meshctl status`, `exit` and
  `ui` need an elevated prompt. A second agent cannot take the pipe while one listens. The agent
  of a mesh in slot s (amendment A49) has `\\.\pipe\meshctl-agent-<s>`, with the same DACL.
- **The log file** is capped at 10 MiB plus one older copy and carries what the journal carries
  on Linux: no key, no token.
- **Split DNS** is NRPT rules under the agent's own keys in
  `HKLM\SYSTEM\CurrentControlSet\Services\Dnscache\Parameters\DnsPolicyConfig`: `.mesh`, one per
  extra domain (amendment A39), one per full name (amendment A71: the name without a leading dot,
  so that name alone), and in exit mode `.` (every name), all to the mesh IP. Every key
  is a GUID that starts with the agent's prefix (`{6d657368-6374-`, "meshctl" in hex) and whose
  third part names its mesh's slot (`6c00` and `6c01` for slot 0, `6c00`+2s and `6c01`+2s for
  slot s, amendment A49), a domain's derived from its name; each agent writes, reads and removes
  only its own slot's keys, and takes them back on `meshctl dns off` and when it stops.
- **Exit mode** routes 0.0.0.0/1 and 128.0.0.0/1 into the tunnel, and ::/1 and 8000::/1 too,
  with no IPv6 peer behind them, so IPv6 cannot leak around the exit (amendment A11). The
  tunnel's own packets are kept from looping into the tunnel by a host route to each hub's
  public address, beside one to the control plane's (amendment A62), and are bound to the
  interface of the host's default route; the agent moves both when that route moves. Anything
  else on the laptop that talks to those addresses, such as a browser on the web UI, goes past
  the tunnel as well. While another mesh's
  adapter (known by its GUID) holds those routes, exit mode stays off (degraded `exit`,
  amendment A49); the other meshes' tunnels then run through that exit.
- **Exit mode on a Linux kernel without IPv6 policy routing** (amendment A45) cannot hold IPv6
  back: the node carries IPv4 through the exit and reports `degraded exit` until IPv6 is turned
  off on the host; the leak is reported, never silent.
- **wintun.dll** (amendment A34) is the one binary meshctl ships that it does not build. The
  build fetches the wintun 0.14.1 release, refuses it unless the zip and the DLL match their
  SHA-256 pins (`internal/agent/wintun`), and embeds the DLL; it is never committed. At every
  start the agent writes it beside `meshctl.exe` in Program Files (writable by Administrators and
  SYSTEM only, so nobody else can plant a DLL there) unless the file there already matches the
  pin, and Windows loads it from that directory or System32 only. Its licence is
  `docs/third-party/wintun-LICENSE.txt`; meshctl uses it only through its API (wireguard-go's
  `tun` package), as the licence requires.

## Interfaces the agent did not create

The agent marks `wg0` with the link alias `meshctl` and refuses to configure an interface without
it, so a host's existing wg-quick setup is never taken over. Its routes carry protocol 201; it
lists and removes only those (amendment A18). The exit-mode policy rules and the routes in table
51820 carry protocol 201 too (amendment A27), so a host's own policy routing is never touched.
While a Linux spoke uses an exit, the agent also adds an nftables table of its own,
`table inet meshctl-exit` (slot s: `meshctl<s>-exit`, amendment A67). Its two rules only copy the
fwmark 0xca6c from an outgoing packet to its connection and from the connection to the packets
that come back, so that strict reverse path filtering takes the replies to the tunnel and to the
control plane. Both chains accept everything: the table filters nothing, opens nothing, and
touches no other mark and no other table. It goes with exit off, a refusal by the control plane
and `agent reset`; at a plain stop it stays with exit mode's rules. The agent changes no
rp_filter setting; it only reads it.

## Several meshes on one host

The agents of two meshes on one host (amendment A49) name everything after their mesh's slot --
interface, tables, rule priorities, firewalld zone and policies, nftables tables (the mesh firewall's and exit mode's mark table),
bridge, ports --
and each lists, changes and removes only its own, so neither can undo the other's isolation. The
host is a member of both and reachable from both; its tunnels carry nothing from one mesh into the
other: a packet a node of mesh A routes through the host towards mesh B leaves the host on B's
tunnel with A's source address, which no peer of B accepts (WireGuard's allowed IPs; e2e
`TestTwoMeshes`). The overlap checks keep two meshes' addresses and DNS domains apart, so neither
mesh's routes nor its resolver registration capture the other's. One mesh at a time carries the
host's internet (exit mode). The fwmark is every slot's, so one slot's mark table also carries the
mark for the other meshes' tunnels on that host, which lets their replies in and gives no mesh
access to another.
