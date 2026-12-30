# Operations

Running a mesh: bringing up the server, enrolling the VPS nodes, laptops and exits, day-to-day
node changes, phones, DNS and the firewall, the web UI and each node's local UI, backups and the
usual failures. Windows is under way in M5 (spec S15): the service and its local API are in
place, WireGuard there is not yet. Every command and flag is in
[commands.md](commands.md).

## Contents

- [1. Run the control plane (Dokploy)](#1-run-the-control-plane-dokploy)
- [2. Enroll the hub nodes](#2-enroll-the-hub-nodes)
- [3. Swarm over the mesh](#3-swarm-over-the-mesh)
- [4. Spokes and exits](#4-spokes-and-exits)
  - [Networks that block WireGuard](#networks-that-block-wireguard)
  - [Container mode](#container-mode)
- [5. Day to day](#5-day-to-day)
  - [Start, stop and remove an agent](#start-stop-and-remove-an-agent)
- [6. DNS](#6-dns)
- [7. Firewall](#7-firewall)
- [8. The web UI](#8-the-web-ui)
  - [The mesh firewall](#the-mesh-firewall)
  - [Each node's local UI](#each-nodes-local-ui)
- [9. Users and recovery](#9-users-and-recovery)
- [10. Backups](#10-backups)
- [11. When the control plane is down](#11-when-the-control-plane-is-down)
- [12. Troubleshooting](#12-troubleshooting)
- [13. Upgrading](#13-upgrading)

## 1. Run the control plane (Dokploy)

The control plane (the server: database, web UI, agent API) is one container behind Dokploy's
Traefik; it runs no WireGuard of its own. Create a compose app from
[`deploy/compose.control.yml`](../deploy/compose.control.yml) -- or, on Docker Swarm, a stack app
from [`deploy/stack.control.yml`](../deploy/stack.control.yml), after labelling its node
(`docker node update --label-add meshctl.control=true <node>`) -- and set its environment.
[containers.md](containers.md) has samples for the control plane and every kind of node in a
container: compose, `podman run` and Kubernetes. meshctl generates no container deployment
(amendment A48).

The image runs `meshctl start`, which reads what to run from the container's environment
(amendments A47, A48): the compose file sets `MESHCTL_MODE=control` and takes the rest from the
app's environment (Dokploy's, a `.env` file beside the compose file, or the shell's). A node's
container leaves the mode out (it means `node`): whether a node is a hub node or a client node
is its role here, not its container's setting. No file has a command line;
[commands.md](commands.md#meshctl-start) lists every variable `start` reads.

| Variable | Value |
| --- | --- |
| `MESHCTL_VERSION` | the release to run, e.g. `1.0.0` (the image tag, without the `v`) |
| `MESHCTL_URL` | the public origin agents use, e.g. `https://mesh.example.com` (required) |
| `MESHCTL_PORT` | optional: the port the control plane listens on (default `8080`) |
| `MESHCTL_TRUSTED_PROXIES` | optional: the CIDR of `dokploy-network`, so the server sees real client addresses |
| `MESHCTL_HUB_DOWN_AFTER` | optional: relay failover after a hub is silent this long (default `2m`, `0` off) |
| `MESHCTL_LOG_LEVEL` | optional: `debug`, `info` (default), `warn` or `error` |
| `TZ` | optional: the time zone the web UI, the dashboard and the server's log show times in, e.g. `Asia/Singapore` (default `UTC`) |

Point the domain at the server's port (8080, or `MESHCTL_PORT`) in Dokploy. Nothing is published
on the host. The container runs as uid 65532 with no capabilities and a read-only root file
system; the database and the admin socket live in the `meshctl-data` volume at `/data`.

Check it:

```
curl -fsS https://mesh.example.com/healthz          # ok
docker exec <container> /app/meshctl node list      # empty table
```

If a GeoIP allowlist fronts the domain, `/api/v1/agent/*`, `/install.sh`, `/install.ps1`,
`/reinstall.sh`, `/uninstall.sh`, `/reinstall.ps1`, `/uninstall.ps1` and `/dl/*` must stay
reachable from every node's country.

## 2. Enroll the hub nodes

For each VPS, on the Docker host:

```
docker exec <container> /app/meshctl node add vps-1 --role hub
```

It prints a join token (valid for an hour, shown once) and the command to run on the VPS, as
root:

```
curl -fsSL https://mesh.example.com/install.sh | sudo sh -s -- --mesh default --token <token>
```

install.sh downloads meshctl from your server, checks its SHA-256 against the value baked into
the script, installs it to `/usr/local/bin`, installs the systemd unit `meshctl-agent@.service`,
joins, and enables and starts the mesh's instance, `meshctl-agent@default` (amendment A51).
install.sh only installs (amendment A55): where the mesh is installed already, it says what is there
(node, control plane, data dir, meshctl version, service state) and stops before it downloads
anything or uses the token; reinstall.sh and uninstall.sh take it from there ([Start, stop and
remove an agent](#start-stop-and-remove-an-agent)). The agent's data dir is the mesh's,
`/var/lib/meshctl/default`, and its local API socket
`/run/meshctl/default.sock`; `meshctl status`, `exit`, `dns`, `logs`, `ui` and `agent reset`
find it by themselves while the host has one mesh's agent (`--mesh <mesh>` with several). A join
whose token belongs to another mesh's node is refused before the token is used, saying which.
Without systemd (in a container) install.sh joins and says to run `meshctl agent run --mesh
<mesh>`. The agent creates `wg0` with the node's mesh IP, opens udp/51820 in
firewalld's public zone, the Swarm ports from the other hubs and DNS from the mesh in the
`mesh` zone, and answers `.mesh` names on its mesh IP (section 6).

The hub's public endpoint is detected from the VPS's own interfaces. When that is wrong (a
NAT'd VPS), pass it: `sudo sh -s -- --mesh default --token <token> --endpoint 203.0.113.10:51820`, or set it on
the hub with `meshctl node set vps-1 --endpoint 203.0.113.10:51820`.

To keep the agent's data somewhere else, such as a NAS's data volume, add `--data <dir>` (or set
`MESHCTL_DATA`; amendment A54): `sudo sh -s -- --mesh default --token <token> --data
/volume1/meshctl/default`. install.sh makes the directory (mode 0700) and joins in it. After the
join it records the directory in `/etc/meshctl/<mesh>.env` (one line, `MESHCTL_DATA=<dir>`;
amendment A56) and adds the drop-in
`/etc/systemd/system/meshctl-agent@<mesh>.service.d/data.conf`, which waits for the directory's
file system (`RequiresMountsFor`), runs the agent on it (`meshctl agent run --mesh <mesh> --data
<dir> --socket /run/meshctl/<mesh>.sock`) and lets it write there; `systemctl cat
meshctl-agent@<mesh>` shows it. Nothing is made under `/var/lib/meshctl` for that mesh. The socket
stays `/run/meshctl/<mesh>.sock`, and local commands find the data dir the way every command does:
`--data`, else `MESHCTL_DATA`, else the record for `--mesh` in `/etc/meshctl/<mesh>.env`, else
`/var/lib/meshctl/<mesh>`; without `--mesh`, the one mesh on the host, recorded or not. A
`--data` or `MESHCTL_DATA` that holds another mesh's node than `--mesh` is refused, so a variable
left set for one mesh never acts on another. The directory must be:

- an absolute path of letters, digits, `.`, `_`, `@`, `-` and `/` (`@` for Synology's `@`-folders);
- new, empty, or an earlier meshctl data dir;
- used by one mesh only;
- outside `/home`, `/root`, `/run`, `/tmp`, `/var/tmp` and `/var/lib/meshctl`.

reinstall.sh's `reinstall` and `rejoin` keep the directory and write the record and the drop-in
again. To move a mesh's data there, or back to `/var/lib/meshctl/<mesh>`, start afresh with a new
token: `reinstall.sh --mesh <mesh> --action fresh --data <dir>`, or without `--data` to move it
back. uninstall.sh deletes the directory with the record and the drop-in. install.sh's `--data`
is for Linux only: install.ps1 keeps `%ProgramData%\meshctl\<mesh>` (meshctl itself takes
`--data` and `MESHCTL_DATA` on Windows too).

Within a minute `meshctl node list` shows the node `in sync` and `wg show` on the other hubs
lists it. WireGuard handshakes on first traffic: `ping 10.77.0.2` from vps-1 starts one.

The VPS this server runs on joins the same way: its agent is a normal node.

## 3. Swarm over the mesh

meshctl does not run Docker. Bind Swarm to the mesh addresses (spec S14):

```
docker swarm init --advertise-addr 10.77.0.1 --listen-addr 10.77.0.1 --data-path-addr 10.77.0.1
docker network create -d overlay --opt com.docker.network.driver.mtu=1370 <name>
```

The `mesh` firewalld zone allows 2377/tcp, 7946/tcp+udp and 4789/udp only from the other
hubs' /32s.

A Swarm that runs over the mesh never runs the agents: after a reboot it reaches its managers only
through the mesh, so it could not start the agent that brings the mesh up. Its hosts run the agent
from `install.sh` (or compose). Where Swarm runs over the internet or a LAN instead, a node's agent
may be a Swarm service, and one global service can make every labelled Swarm node a client node:
[containers.md](containers.md#choosing-how-to-run-each-node) has the guide and the samples
(amendment A53).

## 4. Spokes and exits

A spoke is a node without a public address: a laptop, the NAS. It dials every hub and keeps
the tunnel open with the mesh's keepalive, 20 s unless `meshctl mesh set <mesh> --keepalive N`
changes it; the hubs keep it alive from their side too. `node set <spoke> --keepalive N` gives
one spoke its own and `--keepalive default` takes it back to the mesh's (amendment A59). Traffic between two spokes goes through one hub, the
same one in both directions (amendment A3): the hub of the spoke that was added first.

**A Linux laptop.** On the server host:

```
docker exec <container> /app/meshctl node add laptop --role spoke --hub vps-1
```

then, on the laptop as root, the install command it prints. The page the web UI shows after
adding a node (or giving it a new token) also lists the ways to run it in a container -- a compose
file, a Swarm service and, for its containers, the network commands; a container-mode node also
Docker Desktop on Windows, in PowerShell -- filled with the node's values and token (amendment
A53); a hub node on its host's network runs from `install.sh` only, and the page says why.
The laptop gets an address from 10.77.2.0/24; `--hub` names the hub that relays for it (the web UI's Relay hub; default: the mesh's default hub, else
the first hub). A host without the WireGuard kernel module runs WireGuard inside the agent
instead (wireguard-go on `/dev/net/tun`): the agent picks that itself (`agent run --wg-backend
auto`), and `meshctl status` names the backend in use.

**The NAS (a container).** On the control plane's host:

```
docker exec <container> /app/meshctl node add nas --role spoke --always-on
```

`--always-on` gives it an address from 10.77.1.0/24. Its agent runs in a container on the NAS's
host network: write the compose file from the sample in [containers.md](containers.md#a-client-node-on-the-host-network)
(the release image, `MESHCTL_URL`, `MESHCTL_NAME=nas`, the posture docs/security.md describes).
Its WireGuard is the NAS's own module when it has one (`ls /sys/module/wireguard`), else
wireguard-go on the mapped `/dev/net/tun`; the host directory at `/data` keeps its keys and cached
config. Start it with the token `node add` printed; the agent joins on its first start:

```
MESHCTL_TOKEN=<token> docker compose up -d
docker compose exec meshctl /app/meshctl status --data /data
```

**Join on start (every node's container, amendment A47).** A node's container sets
`MESHCTL_URL` (the control plane's origin) and the node's name, and takes the join token from
`MESHCTL_TOKEN` -- exported, as above, or in a `.env` file beside the compose file -- or from the
file `MESHCTL_TOKEN_FILE` names (a compose secret: add `secrets: [meshctl_token]` to the service
and `secrets: {meshctl_token: {file: ./meshctl-token}}` at the top, then set
`MESHCTL_TOKEN_FILE=/run/secrets/meshctl_token`). The token is never written into the file.
At every start the agent decides:

| The node | The token | At start |
| --- | --- | --- |
| has not joined | none | stops: set `MESHCTL_TOKEN` (the container restarts and says so again) |
| has not joined | one it has not used | joins, then runs |
| has joined | none, or the one it joined with | runs; no join |
| has joined | a new one (`meshctl node token <name>`) | joins again with fresh keys, then runs |

The data directory keeps a fingerprint of the token (`join.json`), never the token. A token
the server calls spent (used or expired) is remembered too, so restarts do not ask again; any
other failure (no answer, a rate limit, a disabled node) is tried at the next start. A node
that has joined keeps running on its enrollment when a new token fails, with a warning in its
log: a bad token never takes a working node down. To join again, start it the same way with
the new token -- compose recreates the container when `MESHCTL_TOKEN` changes -- or write the
new token to the secret's file and `docker compose restart`. A token sits in the container's
environment, where `docker inspect` shows it; it is single-use and expires, and the file form
keeps it out.

A userspace interface lives as long as the agent, so the NAS is off the mesh while its container
restarts (a kernel interface stays up). The agent changes no firewall on a spoke: allow the NAS's
app ports from 10.77.0.0/16 in its own firewall (spec S7.5).

**A Windows laptop** (M5: everything below works; it has yet to pass the live test on a real
laptop). Add it as a spoke on the server, which prints, beside install.sh, the command for an
elevated PowerShell (Run as administrator) on the laptop:

```
$env:MESHCTL_TOKEN = '<token>'; $env:MESHCTL_MESH = 'default'
irm https://mesh.example.com/install.ps1 | iex
```

install.ps1 (amendment A51) downloads meshctl for Windows from your server, checks its SHA-256
against the value baked into the script, copies it to `C:\Program Files\meshctl\meshctl.exe`,
joins, and installs and starts the mesh's service `meshctl-agent-default` (a failed join starts
again every service it stopped), which Windows starts at boot and restarts when it fails (`MESHCTL_NAME`, when set, must be the token's node). Its data is
in `C:\ProgramData\meshctl\default` (SYSTEM and Administrators only), its log in `agent.log`
there (10 MiB, plus one older file). `meshctl status`, `exit`, `dns`, `logs` and `ui` reach it over
the named pipe `\\.\pipe\meshctl-agent`, from an elevated prompt only. Like install.sh,
install.ps1 only installs (amendment A55): where the mesh is installed already it says what is
there and stops before it downloads anything or uses the token; reinstall.ps1 and uninstall.ps1
take it from there ([Start, stop and remove an agent](#start-stop-and-remove-an-agent)). The
token leaves the PowerShell session's environment once the join has used it. Each script runs in
a script block of its own, so none of its functions or settings stay in the session.

The agent runs WireGuard itself (wireguard-go) on a wintun adapter named `wg0`, which exists while
the service runs. meshctl carries the wintun driver and writes `wintun.dll` beside
`meshctl.exe`, checked against its pinned hash at every start. Windows Defender Firewall treats
`wg0` as a public network: other nodes reach the laptop's services only where you allow them.
`.mesh` names, the extra domains and the records' full names resolve through NRPT rules that send
them to the laptop's own resolver (`Get-DnsClientNrptPolicy` lists them); `meshctl dns off` removes
them. `meshctl exit vps-2` works as
on Linux: the laptop routes everything but the mesh through vps-2, IPv6 is blocked meanwhile, and
the tunnel follows the laptop from one network to the next. The agent keeps a route of its own to
each hub's public address and to the control plane through the network's gateway meanwhile
(amendment A62; `Get-NetRoute | ? RouteMetric -eq 20100` lists slot 0's, 20101 slot 1's). It
never touches a route you added yourself to one of those addresses, and adds none beside it: such
a route does not follow the laptop to another network, so remove it
(`Remove-NetRoute -DestinationPrefix <address>/32`).

A Windows laptop in a second mesh (amendment A49) runs a second agent -- install.ps1 again with
that mesh's token and name -- as the service `meshctl-agent-lab`, with its own data dir
(`C:\ProgramData\meshctl\lab`) on its slot's adapter (`wg1`, a GUID of its own), its local UI
on 7443 plus the slot and its pipe `\\.\pipe\meshctl-agent-<slot>` (the CLI finds it from `--mesh`);
its NRPT rules sit under keys of its own slot. One mesh's exit at a time: a second one stays off
(degraded `exit`), and while an exit is on, the other meshes' tunnels run through it.

**Exits.** Allow a hub to be an exit once: `node set vps-2 --can-exit`. Its agent turns on
forwarding and firewalld's `meshctl-exit` policy, which masquerades mesh traffic to the
internet. Then, on the laptop (root, or a member of group `meshctl`):

| Task | Command |
| --- | --- |
| see the exit and the choices | `meshctl exit` |
| send internet traffic through vps-2 | `meshctl exit vps-2` |
| switch to vps-3; connections over the mesh stay up | `meshctl exit vps-3` |
| internet straight from the laptop again | `meshctl exit off` |

The command goes through the local agent to the server, which owns every peer list, so it needs
the server; it returns once the laptop has applied the new config. The agent reaches the server
past the tunnel (amendment A62), so `meshctl exit off` and a switch work while the exit is dead. An operator does the same with
`node set laptop --exit vps-2` (`--exit off`). In exit mode the LAN and the mesh still go direct,
and IPv6 to the internet is blocked rather than sent around the tunnel -- except on a kernel with
IPv6 but no IPv6 policy routing (some NAS kernels), where the node reports `degraded exit`
("carries IPv4 only"): turn IPv6 off there (`sysctl net.ipv6.conf.all.disable_ipv6=1`) before
using it as an exit client.

**Phones.** A phone runs the WireGuard app, not an agent. Add it, then make its profile:

```
docker exec <container> /app/meshctl node add phone --role phone --hub vps-1
docker exec <container> /app/meshctl node phone phone --exit vps-2 > phone.conf
```

or, on the phone's page in the web UI, **Make a profile**, which shows it as a QR code (in the app:
**+**, **Scan from QR code**) and as text, each with a Download button: `phone.png` for the code,
`phone.conf` to import in the app when the page is open on the phone itself (the name is cut to 15
characters, the longest tunnel name the app takes, and not at a hyphen). The profile holds the
phone's private key, so delete a downloaded file once the phone has it: the server makes the key
pair, keeps the public half and shows the profile once, so making another replaces the key and the
previous profile stops working (amendment A6). Two kinds:

- mesh only (no `--exit`; Internet exit "off" in the web UI): only mesh addresses and the phone's
  DNS lookups go through the tunnel;
- via an exit (`--exit vps-2`, an exit-capable hub): all of the phone's traffic, IPv6
  included, goes through that hub (and out of it when the hub has public IPv6; dropped
  there when not).

On a dual-stack mesh the profile gives the phone both mesh addresses and both of its hub's
resolvers (`Address = 10.77.3.1/32, fd...::3:1/128`); a phone added `--family ipv4` gets the IPv4
side alone. A profile made before the mesh had IPv6 has none: make a new one. A hub whose host
cannot use one of the families is named as resolver in the other alone, since the profile sends it
nothing in the first.

A phone dials a hub at one endpoint, in a family its `--family` allows: IPv4 first, else IPv6. A
hub with only an IPv6 endpoint therefore serves a dual or IPv6-only phone, not one added
`--family ipv4`. When the phone can dial no hub, not its relay hub, or not the exit asked for, the
profile is refused and the phone's present key keeps working (amendment A68).

Either way the phone sends its DNS lookups to its hub's resolver, which answers `.mesh` names and
forwards the rest upstream. The phone gets an address from 10.77.3.0/24 and reaches spokes
through its hub; two phones reach each other only when they share a hub. A profile is static:
when the hubs or the phone's hub change, the phone shows `profile out of date` until you make
a new one. It shows `tunnel on` while a hub hears from it (a packet within two of the phone's
keepalives: 39 s at the default 20 s), `idle` otherwise.

**A laptop's hotspot.** meshctl does not manage the Mobile hotspot of a Windows laptop: a device
on it is not a node, its lookups go to Windows' own relay (the `SharedAccess` service) and not to
the mesh's resolver, and its traffic leaves through the connection the hotspot's settings share,
normally the LAN or Wi-Fi, whatever exit the laptop uses. A phone with its own profile works
through such a hotspot, also while the laptop's exit is on: its tunnel runs to its hub, and its
lookups go to that hub's resolver. That is the way to put a hotspot device on the mesh or behind
an exit. Windows can be made to share `wg0` instead while exit mode is on (its tethering API takes
it; Settings may not list it): the hotspot's devices then reach the mesh and the exit as this
laptop, and the mesh firewall cannot tell them from it. Section 12 has the row for a hotspot whose
devices resolve no names.

**Safe apply.** On a hub node every pushed change has to prove the server is still reachable:
if no heartbeat is answered within 60 s of applying it, the agent puts the previous config back.
The node then shows `rolled back` (red on the dashboard; `node show` says why) and stays on the
old config until the server's config changes again. Fix what cut it off, then make the next
change -- or roll back to a good version in the UI.

### Networks that block WireGuard

Some networks let one WireGuard exchange through and then drop the flow: deep packet inspection
on an office or guest VLAN. A spoke there has no tunnel, whichever UDP port the hub listens
on. A hub can offer the TCP fallback (amendment A57): WireGuard carried over TLS on a TCP port
of its own, which such networks pass like any HTTPS connection.

```
meshctl node set vps-1 --tcp-port 8443
```

(or the TCP fallback port in the hub's section of its page in the web UI; `--tcp-port 0`
turns it off). Pick a port nothing else on the host listens on. A host-mode hub opens it in
firewalld's public zone itself (`firewall-cmd --list-ports` shows `8443/tcp`); a cloud firewall
in front of the VPS must let it in too. A container-mode hub's compose file and Swarm service
publish it beside the UDP port, so recreate its container after setting it. Every spoke's peer
for that hub then carries the port.

Nothing changes for a spoke whose UDP passes. One that receives nothing from the hub for two
keepalives tries the hub's other endpoint, then the TCP fallback, each for two keepalives (about
80 s from the first silence at the default 20 s); `meshctl status` then shows the hub at
`<its address>:8443/tcp` (`meshctl node show` says `over tcp`); on the dashboard the link's peer
chip carries a `TCP` tag on both ends, and each end's node page says so in its Connection row
(`TCP fallback to vps-1: WireGuard over UDP is blocked on its network` on the spoke's) and its
peers' Via column. The node's state stays `in sync`: the fallback works, nothing is wrong with
the node. When the TLS connection ends (the spoke moved to another network, the hub's agent
restarted) the spoke goes back to UDP at once; each end's tag clears only once UDP carries the
link, when that end has received over it at two heartbeats, so a try the network cuts after one
exchange keeps the tag. Both ends clear within about a minute (amendment A63: the spoke asks the
hub for an answer once a keepalive, so each hears the other also while idle). The spoke's
journal says `TCP fallback: dialling the hub over TLS` when it turns to the fallback and
`TCP fallback: connected to the hub` once TLS is up; `cannot reach the hub` instead means the
port is closed on the way (the hub's firewall, or a cloud firewall in front of it). A hub that
cannot accept a fallback connection (too many open files, say) logs `TCP fallback cannot take a
connection; trying again until it can` once per run of failures and retries, at most 1 s apart.

A spoke on the TCP fallback tries UDP again by itself (amendment A60): after 30 minutes on TCP it
dials the hub's endpoint, and if nothing comes back within two keepalives it is on TCP again at
once and waits another 30 minutes; if the hub answers, it stays on UDP. Its journal says
`endpoint failover: dialling hubs on another way` with `vps-1 to <endpoint> (UDP retry)`.
`meshctl mesh set <mesh> --udp-retry N` (minutes, or the Settings page) changes the wait, 0 turns
the retry off; the setting reaches only spokes with a hub that offers the fallback.
To try at once, without waiting, run `meshctl node retry-udp <spoke>` (its hubs on TCP) or
`meshctl node retry-udp <hub>` (each spoke that reaches it over TCP), or press Try UDP again on the
node page, which shows the button while a link is on TCP. It goes to each agent on its event
stream and says which it asked; one that is not connected to the control plane is not asked and
retries on its own schedule. The request is audited `node.udp_retry`.

### Container mode

(Amendment A37.)

A node in container mode runs its WireGuard in the agent's container, in that container's own
network namespace. Only the containers attached to the node's `meshctl-mesh` network are on the
mesh; the host, its addresses and its LAN are not. A hub node in container mode is still a hub
with a public endpoint (the host publishes its WireGuard port); a client node only dials out.

```
docker exec <container> /app/meshctl node add box --role spoke --mode container --hub vps-1
docker exec <container> /app/meshctl node add hub4 --role hub --mode container --endpoint 198.51.100.7:51820
docker exec <container> /app/meshctl node show box
```

The node gets a mesh IP as any node and a /24 for its containers (10.77.128.0/24, then .129, ...;
the mesh needs to be a /21 or larger). A container-mode hub node needs `--endpoint`: inside its
container the agent cannot see the host's public address. `node show` (and the node's page in the
web UI) lists the container network's values -- the subnet on the link, the range the runtime
hands out, the bridge, the agent's address, the resolvers, the port a hub node publishes --
which [containers.md](containers.md#container-mode) puts into the commands that create the mesh
network once (Docker, Podman, or Swarm for Swarm services), the agent's compose file and a
service's attachment. Start the agent with the token; it joins on its first start, as above.

An attached service gets an address from the subnet's upper half and reaches every mesh address
-- other nodes, their containers, phones -- through the agent, with no route of its own; its own
internet stays on its other network. Its `dns` (the agent) and `dns_search` (the zone) make
`<name>.<zone>` and short names resolve through the agent.

The agent claims its address (`.2`) on its mesh-network interface itself (a Swarm-scoped network
ignores a fixed address) and isolates by policy routing in its own namespace: the host reaches no
mesh address and no mesh peer reaches the host. `meshctl status` shows `degraded: containers`
when the agent is not on the mesh network -- create it with the node's values and recreate the
agent's container.

A container-mode node is never an exit and uses none; the mesh firewall reaches its containers
by `containers:<node>` (its host is not on the mesh). A Windows laptop is in host mode only. On a
host with both Docker and rootful Podman, containers.md has the step that lets the mesh bridge
through Docker's FORWARD policy.

**A host-mode node's containers.** `node add ... --containers`, or `node set <name>
--containers` later, gives a host-mode node a container subnet too: the host stays on the mesh
(a Swarm VPS keeps Swarm over it) and its containers get mesh addresses. The agent owns the
bridge `meshctl0`: it makes it when it is missing, gives it the subnet's `.1`, turns on its
forwarding and proxy ARP, and adds four rules so that only the mesh, the bridge and the host
reach the subnet -- never the host's LAN. Create the runtime's network on that bridge once, with
the values `node show` lists ([containers.md](containers.md#a-host-mode-nodes-containers) has the
Docker, Podman and Swarm commands): Docker takes the existing bridge without masquerading or
filtering ports (`inhibit_ipv4`, `nat-unprotected`), Podman attaches to it unmanaged, Swarm uses a
config-only network with the same options. A service then attaches as in container mode, with
the bridge's `.1` as its `dns`; a Swarm service, whose tasks run on several nodes, names the
hub nodes' mesh IPs instead (`node show` lists them), since every node's resolver answers every
node's containers. On a firewalld hub node the agent puts an unzoned `meshctl0` into the mesh
zone (Docker's own bridges stay in its docker zone). `--containers=false` takes the rules away;
the bridge stays until you remove the runtime's network.

**Container names** (amendment A38). Every node resolves the containers on the mesh networks by
name: `web.mesh` answers every node's `web` containers, rotated on each answer (as Swarm does
across tasks), and `web.nas.mesh` only the NAS's. A container's names are its compose service,
its Swarm service (without the stack's prefix), its container name, its aliases on
`meshctl-mesh`, its `hostname:` and, with `domainname:` set to the zone, `hostname.<zone>`;
names in other domains are published only inside an extra domain (DNS, below). A node's name, a custom record and the server's own
address keep theirs: a container called `vps-1` gets no name, and the DNS page in the web UI
lists every reported name with why one is not published. Names follow the containers within a few
seconds (TTL 10 s) and keep resolving from each node's cache while the control plane is down.

The agent reads them from the runtime's API socket, GET requests only. A host-mode agent finds
Docker's or rootful Podman's socket by itself (`meshctl agent run --runtime-socket off`, or a
path, changes that); a container-mode agent reads the socket its container mounts at
`/var/run/docker.sock` ([containers.md](containers.md#container-names) has the paths per
runtime), and with `MESHCTL_RUNTIME_SOCKET=off` and no mount its containers get no names. On a
host whose runtime labels containers for SELinux, the runtime may refuse the agent's container the
socket; turning the socket off is then the way out.

## 5. Day to day

All node commands run against the server's admin socket: `docker exec <container> /app/meshctl
node ...`. Each change is versioned, audited and pushed to the affected agents at once.

| Task | Command |
| --- | --- |
| see the mesh | `node list`, `node show vps-2` |
| a node's public address changed | `node set vps-2 --endpoint 198.51.100.4:51820` |
| take a node out (lost, compromised) | `node disable vps-3` -- every hub drops it within seconds |
| put it back | `node enable vps-3` |
| join a node again (new keys) | `node token vps-3`, then on its host the `reinstall.sh ... --action rejoin` command it prints (below) |
| a phone's new profile (a new key) | `node phone <name>`, `--exit vps-2` for all its traffic |
| try UDP again now, off the TCP fallback | `node retry-udp nas` (a spoke's hubs), `node retry-udp vps-1` (its spokes on TCP) |
| remove a node | `node rm vps-3`, and on its host uninstall.sh (below) |
| move a node to another mesh IP | `node set laptop --mesh-ip 10.77.2.9`, or Mesh IP on its page: peers, its DNS name and its agent follow; the answer lists what does not (a hub's Swarm advertise address, a phone's profile, a firewall zone, object or policy naming the old address) |
| put a node in firewall groups | `node add laptop --role spoke --groups laptops,office`, `node set laptop --groups laptops`, or Groups on its page |

`node rm` asks before it removes, and `node token` asks for a node seen in the last 5 minutes.
Without a terminal (`docker exec` without `-it`, a script) they need `--yes`; use `docker exec -it`
to be asked.

**IPv6** (amendment A46). A mesh carries both families by default: its server's first start
gives it a random unique local /64 (`meshctl ipv6` shows it, and the Settings page), and every
node whose family allows IPv6 an address in its role's block beside its IPv4 one. `meshctl ipv6
fd12:3456:789a::/64` picks one of your own (any /48 to /64) while no node holds an address in
the current one -- right after the first start, say; `meshctl ipv6 auto` draws a new one after
`off`. A node's family is `dual` (default), `ipv4` or `ipv6`: `node add nas
--role spoke --family ipv4` for a host without usable IPv6, `node set nas --family dual` later;
the address a family adds is allocated, the one it drops is freed. `--ip6` and `--mesh-ip6` pick
an IPv6 address as `--ip` and `--mesh-ip` do; `--endpoint6 [2001:db8::10]:51820` publishes a
hub's IPv6 endpoint, which spokes dial when IPv4 does not work (a hub's join finds it
itself, or takes `agent join --endpoint6`); `--containers6` puts a node's
containers' IPv6 on the mesh beside their IPv4: its /112,
the upper half handed out; `node show` then lists the IPv6 values too, the mesh network is
created dual stack (`--ipv6 --subnet <prefix> --ip-range <half> --gateway <::1>` after the IPv4
values), and a container-mode agent's container sets `disable_ipv6=0`, IPv6 forwarding and proxy
NDP in its namespace ([containers.md](containers.md)). Recreate the network and the agent's container after turning it on. The agent isolates
the containers' IPv6 as their IPv4 and answers neighbour discovery for the mesh's nodes; their
IPv6 reaches every node, and the named containers of other nodes (by the mesh view's names: with
the runtime socket off a node's containers are reached over IPv4 only). It needs the kernel's IPv6
policy routing: where `ip -6 rule` fails (some NAS kernels), the agent drops the containers'
IPv6, the containers step reports degraded and they keep IPv4 only -- turn `--containers6` off
there. `meshctl ipv6 off` takes every IPv6 address away
again (make IPv6-only nodes dual first, and remove IPv6-only DNS records), and the mesh stays
IPv4 only across restarts until `meshctl ipv6 auto` or a prefix. A prefix that holds
addresses is changed by going off first. When a node's agent reports that its host cannot use
one of its families, the mesh leaves that family out for it (a warning on its page and in `node
show`, which says what the host can use) until the agent reports it works again.

**Several meshes** (amendment A49). One control plane holds up to 64 meshes; the first is
`default`. Each has its own nodes, settings, DNS zone, firewall, history and nightly exports, and
an agent belongs to one (a host in two meshes runs two agents).

| Task | Command |
| --- | --- |
| see the meshes | `mesh list`, `mesh show lab` |
| add one | `mesh add lab` -- the first free 10.x.0.0/16 from 10.77.0.0/16 up, zone `lab`, a random unique local /64; or `--mesh-cidr 10.90.0.0/20 --dns-zone lab.example --ipv6 off` |
| work in it | `--mesh lab` on every `node`, `firewall` and `ipv6` command, and on `export` and `import`: `node add --mesh lab nas --role spoke` |
| rename it, change its settings | `mesh set lab --name office`, `mesh set lab --dns-zone office --default-mtu 1380 --upstream-dns 9.9.9.9 --keepalive 25 --udp-retry 60` |
| remove it | `node rm --mesh lab <name>` for each node, then `mesh rm lab` |

With more than one mesh, a command without `--mesh` says which there are. Meshes share no network
and no DNS domain: a mesh's IPv4 network and IPv6 prefix may not overlap another's, nor its zone,
extra domains or records' full names equal, sit inside or hold another's, since agents of two
meshes may run on one host. A change that would overlap is refused; the refusal names the other mesh and its network or
domain to an admin and on the host's command line, and says only that it is another mesh's to a
user who manages single meshes. On the web UI each mesh's pages are under `/m/<mesh>/`; its Meshes page lists, adds,
renames and removes them.

A host in two meshes runs one agent per mesh (amendment A51): install.sh with each mesh's token
and `--mesh` installs `meshctl-agent@<mesh>`, with the data dir `/var/lib/meshctl/<mesh>` and the
socket `/run/meshctl/<mesh>.sock`; the host's commands then take `--mesh` (`meshctl status --mesh
lab`). The service is named after the mesh, so a second mesh is a second `--mesh`: install.sh
without `--mesh` on a host where `default` is installed stops and says so. Every name an agent makes on the host comes from its mesh's slot (`mesh show` prints it), so
the agents never meet:

| Slot | 0 (`default`) | s (e.g. 1) |
| --- | --- | --- |
| WireGuard interface | `wg0` | `wg<s>` (`wg1`) |
| a hub's default port | 51820/udp | 51820+s (51821) |
| local UI (`--ui-listen auto`) | 127.0.0.1:7443 | 7443+s (7444) |
| exit mode | rules 32764/32765, table 51820, `table inet meshctl-exit` | 10*s lower (32754/32755), table 51820+2s (51822), `table inet meshctl<s>-exit` |
| container network | rules 1000../5200.., table 51821, bridge `meshctl0`, runtime network `meshctl-mesh` | 10*s higher (1010../5210..), table 51821+2s, `meshctl<s>`, `meshctl-mesh<s>` |
| firewalld | zone `mesh`, policies `meshctl-relay`, `meshctl-exit` | `mesh<s>`, `meshctl<s>-relay`, `meshctl<s>-exit` |
| mesh firewall | `table inet meshctl` | `table inet meshctl<s>` |

The public zone is shared: each hub agent opens its own port there. A node keeps the port it
was added with, so a mesh imported from an export keeps its 51820; on a host already holding it,
`node set --mesh <mesh> <name> --listen-port 51821`. One mesh at a time carries a host's internet:
`meshctl exit` on a second mesh leaves its exit off, reported as degraded `exit` with the interface
that holds it, until the first turns its exit off. Every mesh's tunnel bypasses that exit (they
share the fwmark). A host in two meshes is reachable from both, but its tunnels carry no traffic
from one mesh into the other: the other mesh's peers drop any packet whose source is not the
sender's own (WireGuard's allowed IPs).

**Relay failover** (amendment A40). Two spokes with different hubs talk through one of them (the
lower-id spoke's hub). When that hub goes down, the server moves the pair to the other spoke's hub,
else the default hub, else the lowest-id hub that is up, as a new config version audited
`relay.failover` by `system`; the dashboard shows the hub "down since ...". A hub counts as down
when its agent has not reported for 2 minutes AND no node has heard from it for 3 (a packet from
it, which comes at least every keepalive, or a handshake with it): an
agent that merely stopped, or a hub that cannot reach the hub, moves nothing while its tunnels
work. It comes back (`relay.restore`) once its agent has reported steadily for 5 minutes, so a
flapping hub does not bounce the pairs. Each mesh is judged on its own: when a mesh's plan has
errors its hubs cannot be moved, which the control plane logs at every check as `relay failover:
not every hub was checked or moved; the next check tries again` with the hub, the mesh and the
plan's errors, and the other meshes fail over as usual. `meshctl control --hub-down-after 2m` (`MESHCTL_HUB_DOWN_AFTER`) sets the first
threshold (the others follow it; `0` turns failover off) and must stay above the agents'
heartbeat (`agent run --status-every`, 20 s). The down hub stays every node's peer, so traffic to
the hub itself resumes on its own. Failover needs the server: run it on a host other than the
hubs it protects, or accept that losing that host stops failover too. Phones do not move: their
profile names one hub.

On a node, `meshctl status` (root, or a member of group `meshctl`) shows the applied version, the
DNS state and each peer's endpoint, last handshake and traffic. `meshctl logs` prints the agent's
last 2000 log lines and `meshctl logs -f` follows them: the journal's lines (`docker logs` for the
NAS container), readable by group `meshctl` too.

### Start, stop and remove an agent

Each mesh's agent on a host is a service of its own: the systemd instance `meshctl-agent@<mesh>`
on Linux, the Windows service `meshctl-agent-<mesh>`. For the mesh `default`:

| Task | Linux, as root | Windows, in an elevated PowerShell |
| --- | --- | --- |
| is it running | `systemctl status meshctl-agent@default`, `meshctl status` | `Get-Service meshctl-agent-default`, `meshctl status` |
| stop it | `systemctl stop meshctl-agent@default` | `Stop-Service meshctl-agent-default` |
| start it | `systemctl start meshctl-agent@default` | `Start-Service meshctl-agent-default` |
| restart it | `systemctl restart meshctl-agent@default` | `Restart-Service meshctl-agent-default` |
| restart every mesh's agent | `systemctl restart 'meshctl-agent@*'` | `Restart-Service 'meshctl-agent-*'` |
| not at boot | `systemctl disable meshctl-agent@default` | `Set-Service meshctl-agent-default -StartupType Manual` |
| at boot again, and start it | `systemctl enable --now meshctl-agent@default` | `Set-Service meshctl-agent-default -StartupType Automatic; Start-Service meshctl-agent-default` |
| its log | `journalctl -u meshctl-agent@default`, `meshctl logs -f` | `meshctl logs -f`, or `agent.log` in its data dir |
| what it runs | `systemctl cat meshctl-agent@default` (with the `--data` drop-in) | `sc.exe qc meshctl-agent-default` |

A node in a container stops and starts with its container (`docker compose stop`, `docker
compose start`). An agent the control plane refused (a new token, a copy elsewhere; amendment
A50) stays stopped until an operator acts: its log says why, and joining it again is the usual way
back.

**Reinstall, join again, start afresh** (amendment A55). For a mesh installed on the host:

```
curl -fsSL https://mesh.example.com/reinstall.sh | sudo sh -s -- --mesh default
```

On Windows, in an elevated PowerShell:

```
$env:MESHCTL_MESH = 'default'; irm https://mesh.example.com/reinstall.ps1 | iex
```

reinstall.sh (reinstall.ps1) says what is installed and asks what to do:

- `reinstall`: meshctl and its unit again, from the control plane, then a restart of the mesh's
  agent. The node keeps its keys and needs no token: a repair, or the upgrade of this one mesh
  (update.sh upgrades every mesh on the host at once, section 13). Other
  meshes' agents on a Linux host run the meshctl they started with until restarted; the script
  names them. On Windows every running mesh's service stops while the binary is replaced and
  starts again on the new one. It starts again also when a later step of install.ps1 or
  reinstall.ps1 fails (a warning names one that does not start). The one exception: when
  reinstall.ps1's `fresh` has deleted the mesh's data and installing meshctl or the join then
  fails, that mesh's service stays stopped; the other meshes' services start again.
- `rejoin`: join again with a new token, which gives the node new keys; its data stays where it
  is. `node token <name>` and the token page print this command, with `--action rejoin --token`
  (Linux) or `$env:MESHCTL_ACTION = 'rejoin'` and `$env:MESHCTL_TOKEN` (Windows). A failed join
  (an expired token, the wrong mesh) starts the earlier agent again. On Linux this also covers an
  agent that was waiting for its restart after a failure: the scripts stop it for the join and
  start it again if the join fails.
- `fresh`: `meshctl agent reset`, delete the data, then join with a new token, in
  `/var/lib/meshctl/<mesh>` or `--data <dir>` (Windows: `C:\ProgramData\meshctl\<mesh>`): to
  move the data, or to clear a host whose state went wrong. When that join fails the mesh is left
  uninstalled: install.sh (install.ps1) with a new token.

`--action reinstall|rejoin|fresh` (Windows: `$env:MESHCTL_ACTION`) answers without asking, and is
needed where there is no terminal (automation). The token comes from `--token`, `MESHCTL_TOKEN`,
or the terminal, which does not echo it. On Windows `MESHCTL_ACTION` holds for one run: the
script clears it, so a later run in the same window asks again.

The token page shows each of these commands for its node's mesh: `rejoin` and `fresh` with its
token, `reinstall`, the uninstall below and update.sh (section 13) without one.

**Remove**:

```
curl -fsSL https://mesh.example.com/uninstall.sh | sudo sh -s -- --mesh default
```

On Windows, in an elevated PowerShell:

```
$env:MESHCTL_MESH = 'default'; irm https://mesh.example.com/uninstall.ps1 | iex
```

uninstall.sh says what is installed, asks, then stops and disables `meshctl-agent@default` (it
stops the unit whatever its state, so a crashing agent that is waiting for its restart does not
come back during the removal; when the stop fails, nothing is deleted), has
`meshctl agent reset` take its tunnel, routes, rules, firewalld zone and DNS registration off the
host, and deletes its data dir: `/var/lib/meshctl/default`, or for a `--data` install the
directory `/etc/meshctl/default.env` records, with the record and the drop-in. It deletes only a
directory that holds meshctl's data, and nothing when the reset fails. With the last mesh gone
(nothing under `/var/lib/meshctl`, no record in `/etc/meshctl`) it removes
`/usr/local/bin/meshctl` and the unit template too. `--yes` skips the question (needed without a
terminal); `--data <dir>` names a `--data` install's directory once its record is gone. The node
stays on the control plane: `meshctl node rm <name>` there. uninstall.ps1 does the same on
Windows: it stops `meshctl-agent-default`, runs `meshctl agent reset` (tunnel, routes, NRPT
rules), deletes the service and `C:\ProgramData\meshctl\default` (only when it holds meshctl's
data, and nothing when the reset fails), and with the last mesh gone `C:\Program Files\meshctl`
too. `$env:MESHCTL_YES = 'yes'` skips the question for that run (the script clears it).

## 6. DNS

Every hub and spoke answers the `mesh` zone on its mesh IP, port 53 (and on its IPv6 mesh IP,
with AAAA records beside the A ones, on a dual-stack mesh): one name per node
(`vps-1.mesh`, `nas.mesh`) and the custom records of the web UI's DNS page -- an alias that
follows a node's mesh IP, or a fixed mesh IP. The answers come from the node's cached config, so
`nas.mesh` keeps resolving while the server is down. Names of the other zones are REFUSED, so
the host keeps its usual resolver for them.

The zone is `mesh` until Settings names another (amendment A36): `home.arpa` or a name under a
domain you own, never `local` (mDNS) or a public TLD you do not control. Changing it renames every
node's names at once (`nas.mesh` becomes `nas.home.arpa`) and every node picks it up with its next
config; the examples below use the default. Custom records are given without the zone: `files`,
not `files.mesh`.

The host's own lookups of `.mesh` go there through systemd-resolved, on wg0 only (`resolvectl
status wg0` shows the mesh IP and `~mesh`). Nothing else on the host changes; `/etc/hosts` and
`/etc/resolv.conf` are never written. `meshctl dns` on the node, and its page in the web UI, show
the state:

| State | Meaning |
| --- | --- |
| `on` | the host resolves `.mesh` names |
| `off` | turned off on the node with `meshctl dns off` (kept across restarts; `meshctl dns on` undoes it). The resolver still answers the other nodes |
| `unavailable` | no systemd-resolved on the host. The resolver answers the others; the host itself does not use it |

AlmaLinux does not run systemd-resolved by default. To use mesh names on a VPS:

```
dnf install systemd-resolved && systemctl enable --now systemd-resolved
printf '[main]\ndns=systemd-resolved\n' > /etc/NetworkManager/conf.d/dns.conf
ln -sf ../run/systemd/resolve/stub-resolv.conf /etc/resolv.conf
systemctl reload NetworkManager && systemctl restart 'meshctl-agent@*'
```

In exit mode every lookup goes through the tunnel: resolved sends all of them to the node's
resolver (`~.` on wg0), which forwards the other zones to the upstream resolvers (Settings;
1.1.1.1 and 9.9.9.9 by default), so nothing leaks to the local network's resolver. With `dns off`
in exit mode, lookups go to that resolver, outside the tunnel. Phones use their hub's resolver,
which forwards for them.

Containers have their own resolver: one attached to a node's mesh network uses the agent's (above,
Container mode) and resolves every mesh name and the containers' names; any other container does
not see `.mesh` names, so use mesh IPs there.

**Extra domains** (Settings, amendment A39) are domains the mesh takes over besides the zone,
such as `example.lan`: every node answers the containers' names in them -- a container with
`hostname: web` and `domainname: example.lan`, or an alias `web.example.lan` -- and forwards every
other name in them to the upstream resolvers, and each host-mode node's resolver registration
sends the whole domain to the mesh (`~example.lan` in `resolvectl status wg0`, an NRPT rule on
Windows). So a host stops asking its own resolver for those names: choose domains the mesh owns,
not your LAN's or your company's. At most 8; never the zone, inside it or around it, no `.arpa`
but `home.arpa`, and never the domain of the server's own address. The DNS page lists them with
every container name and how it resolves.

**Full names** (DNS page, amendment A71) are records outside the zone, for a service that has a
public name: tick *A full name* and give the name, such as `app.example.com`, with the node it
follows. Every node then answers that one name with the node's mesh address (A, and AAAA on a
dual-stack mesh) and no other record of it, so nothing leads a browser back to the public address;
a phone gets the same answer through its hub. Each host-mode node's registration sends the name to
the mesh: `~app.example.com` in `resolvectl status wg0`, which sends the names under it too (the
node forwards those to the upstream resolvers), and on Windows an NRPT rule for that name alone.
So a member reaches the service under its public name and certificate but through the mesh, and
the service sees the member's mesh address whether an exit is on or not; everyone else gets the
public answer, and so does a member while the node is not enrolled or is disabled. The service
must listen on the node's mesh address (or on all), and the mesh firewall must let the member in.
At most 32; two labels or more; never the zone, inside it or around it, an extra domain itself,
or the name of the server's own address or a domain that holds it. A full name is removed like
any record, and goes with its node.

Two things to know. A browser that uses its own secure DNS (DNS over HTTPS) asks neither the host
nor the mesh, so the name stays public there until that is turned off for it. And update every
agent before adding the first full name: an agent from before A71 does not know the field, so it
serves the zone without the name, shows as not in sync and fetches its config again at every
heartbeat until it is updated.

## 7. Firewall

On hubs the agent owns firewalld's `mesh` zone on wg0 (target DROP, one rule accepting the mesh
CIDR) and what it opened in the public zone (udp/51820); what crosses the mesh is the mesh
firewall's to decide (section 8, "The mesh firewall"), in a table of the agent's own. Rules you
make yourself elsewhere are never touched; to change what the mesh allows, use the Firewall page
or `meshctl firewall`, not firewall-cmd.
Spokes keep their own firewall: on the NAS, allow your apps' ports from the mesh CIDR in its
firewall settings.

Every 5 minutes the agent applies its config again after asking firewalld what it holds: wg0
moved to another zone at runtime (NetworkManager does this), a rule removed by hand, a route or
wg0 itself deleted are put back and logged as `drift check: put back what changed`.

## 8. The web UI

The UI is served at the server's URL (`https://mesh.example.com/`), beside the agent API. Make
the first admin right after the first start, in the browser or on the host (amendment A52):

- **In the browser.** While there is no admin, the control plane logs a setup code at every start
  (Dokploy: the app's logs; or `docker logs <container>`):
  `no admin yet: open the setup page and enter this setup code ... setup_page=https://mesh.example.com/setup setup_code=abcd-efgh-...`.
  Open that page (the sign-in page links it too), enter the latest code, a username and a password:
  the code works once, and only until an admin exists.
- **On the host:** `docker exec -it <container> /app/meshctl user add admin`.

Either way the first sign-in then shows a QR code for an authenticator app (any TOTP app) and asks
for one code to confirm it.

Each mesh's pages are under `/m/<mesh>/` (amendment A49): the bar names the mesh, and with more
than one a row below it switches between them; `/` opens the first mesh.

| Page | What it does |
| --- | --- |
| Meshes | (admins) every mesh (open it, rename it, remove one without nodes); add one with its name and, optionally, its IPv4 network, DNS zone and IPv6 prefix (`auto`, `off` or a prefix) |
| Dashboard | every node with its state (green in sync, amber applying / degraded / two hubs that do not hear each other, red dead or rolled back, grey disabled or not joined; a phone green while its tunnel is on, amber when its profile is out of date, grey idle), applied and current version, agent, `alive` or when it was last seen (a node with an agent is dead after 45 s without a heartbeat), each peer `alive` or last seen as the node reports it, tagged `TCP` when the TCP fallback carries the link (amendment A57), and exit; refreshes every 10 s |
| Nodes | add a node (the join command is shown once), open one to see its computed config, peers and DNS state, edit it, disable / enable, issue a new token, make a phone's profile (a QR code, shown once), remove it |
| DNS | the mesh zone: one name per node and the custom records (add, remove), full names outside the zone among them; the upstream resolvers |
| Firewall | the mesh firewall (below): policies in order (add, edit, move, remove; each optionally scheduled) and the time zone of the schedules, zones with their inbound and outbound rules, objects (groups, addresses, services), and Reachability: check one flow, now or at a time, see how every zone reaches every other |
| Versions | every config version with what it changed; roll back to one (a new version; a rollback that adds or removes nodes asks for confirmation) |
| Audit | who changed what, newest first |
| Settings | the mesh's default MTU, default relay hub, upstream DNS, DNS zone, extra domains and IPv6 prefix; the mesh CIDR only while the mesh is empty; download its export (`<mesh>-YYYY-MM-DD.yaml`) |
| Users | (admins) add users, an admin or not; grant and revoke their meshes; make or stop making them admins; disable them, reset their authenticator |
| Account | change your password (signs you out everywhere) |

Saving the node page's Edit form writes only the fields changed on that page. What was changed
elsewhere since the page was opened (`meshctl exit off`, `node set --mesh-ip`, another tab) stays.
If the same field was changed in both places, nothing is saved and the page says what the value is
now; make the change again.

Forms are in sections and show only the fields that apply to what is chosen: a hub's endpoint
and port for a hub, the relay hub and keepalive for a spoke or phone, the containers' options for a
node that can have them, the IPv6 fields for a family that has IPv6. A hidden field is not sent.
Without JavaScript every field shows, and the control plane checks the form as always.

The pages fit a phone's screen (760 px and narrower): the links are one row that scrolls sideways,
and each row of a list is a card with the column's name beside each value (without JavaScript the
list scrolls sideways instead).

Commands, compose files, join tokens, profiles, authenticator keys and a node's addresses and
network values have a **Copy** button. Where the browser keeps the clipboard from the page (plain
http other than localhost), the button selects the text instead, for Ctrl+C.

Changes made in the UI go through the same path as `meshctl node`: versioned, audited under
your user, pushed to the agents at once. The dashboard's 10 s refresh does not keep a session
alive; 12 hours without using the UI signs you out, and 7 days always do.

### The mesh firewall

Every hub enforces the mesh firewall (amendment A43) on the mesh traffic it relays, receives and
sends -- and every packet between two nodes crosses a hub, so the policies segment the whole
mesh. A mesh starts with one policy, `allow-all`; narrow it from there:

1. Put nodes in **groups**: `node add ... --groups laptops`, `node set nas --groups storage`, or the
   node's page.
2. Make **zones** (Firewall, Zones): their members are `node:nas`, `containers:nas` (its container
   network), `group:laptops`, `role:hub|spoke|phone`, `addr:<object>` and addresses
   (`10.77.1.5`, `10.77.1.0/24`, `10.77.1.5-10.77.1.20`). Within a zone traffic is allowed unless
   the zone says deny.
3. Write **policies** (Firewall, Policies), first match wins: `allow from zone:laptops to node:nas
   services tcp/445`, then `deny from zone:laptops to zone:servers`, ... Services are `tcp/22`,
   `udp/1000-2000`, `tcp`, `icmp` or `svc:<object>`; empty is any.
4. Change or remove `allow-all` (last) when the policies above it say everything that should pass:
   what no rule allows is dropped.
5. Optionally give a policy a **schedule** (amendment A44): days (none is every day) and a window,
   `09:00`-`18:00`, or `22:00`-`06:00` across midnight (none is the whole day). Outside it the
   policy is not in force and the next one decides. Schedules are read in one time zone, the
   server's unless the Firewall page (or `timezone:` in the YAML) names another, such as
   `Europe/Berlin`. Each hub switches at the edge by its own clock, with the control plane down
   too, and a window that closes cuts the connections it allowed -- so keep the hubs on NTP.

Ping across the mesh, DNS to the hubs and Swarm between them always pass (system rules). Check
before and after: Firewall, Reachability (one flow, or the zone matrix), or

```
docker exec <container> /app/meshctl firewall check laptop nas tcp/445
docker exec <container> /app/meshctl firewall show
docker exec <container> /app/meshctl firewall show --yaml > firewall.yaml   # edit, then
docker exec -i <container> /app/meshctl firewall apply /dev/stdin < firewall.yaml
```

In the YAML a schedule reads:

```
segmentation:
  policies:
    - name: office-smb
      from: [group:laptops]
      to: [node:nas]
      services: [tcp/445]
      action: allow
      schedule:
        days: [mon, tue, wed, thu, fri]
        start: "08:00"
        end: "19:00"
    - name: allow-all
      action: allow
  timezone: Asia/Singapore
```

`firewall check ... --at 2026-10-24T10:00:00+08:00` answers for that time, and names the
scheduled policies not in force then.

A change applies to new connections at once; the servers re-check existing mesh connections too.
On a hub, `nft list table inet meshctl` shows what it enforces (the first rule's comment carries
the policy's fingerprint), and `meshctl status` there reports a policy the kernel refused as the
error of the config it could not apply.

### Each node's local UI

Every agent serves a small UI of its own on `127.0.0.1:7443`: the node's status and peers, the
mesh as the server last showed it (still readable, marked with the server's absence, while the
server is down), the node's own exit, keepalive, MTU and split DNS, a restart of the tunnel
(every peer handshakes anew, nothing else goes down), and the agent's log. It has no accounts: on
the node, as root or a member of group `meshctl`, run `meshctl ui` (on the NAS, `docker exec
<container> /app/meshctl ui`) and open the link it prints within 2 minutes. The link works once
and signs that browser in for up to 12 hours; an idle hour, `Sign out` or an agent restart end it.
From another machine, forward the port first and open the link there:

```
ssh -L 7443:127.0.0.1:7443 vps-1     # then, on vps-1: meshctl ui
```

The agent of a mesh in slot s (amendment A49) listens on 7443+s instead (`--ui-listen auto`, the
default); `meshctl ui` prints the port to forward. `agent run --ui-listen 127.0.0.1:7450` moves
it (loopback addresses only) and `--ui-listen off` turns it off. An exit, keepalive or MTU change asks the server, exactly like `meshctl exit`;
split DNS stays on the node.

## 9. Users and recovery

Accounts are managed on the server host; the commands open the database directly, so they work
while the server is stopped -- the way back in when nobody can sign in. They read passwords from
the terminal only, so use `-it`:

```
docker exec -it <container> /app/meshctl user add admin        # enrolls TOTP at first sign-in
docker exec -it <container> /app/meshctl user passwd admin     # forgotten password
docker exec -it <container> /app/meshctl user reset-totp admin # lost phone: enroll again
```

`passwd` and `reset-totp` end the user's sessions.

The control plane's commands take their data directory from `--data`, else MESHCTL_DATA, else
/data. The `user` commands refuse a directory without mesh.db (the control plane makes it at its
first start), so `user add` cannot run before the control plane has started once.

Who manages what (amendment A49): an admin manages every mesh, the meshes themselves and the
users; anyone else manages only the meshes granted to them, and sees no other. A mesh needs no
user of its own: the control plane's admins (and this host's commands) manage it. The first user
is always an admin (so `user add` refuses `--mesh` for them), and the control plane keeps at least
one enabled admin: the last one can neither lose the role nor be disabled.

| Task | Command (or the Users page) |
| --- | --- |
| add an admin | `user add boss --admin` |
| let a user manage a mesh | `user add ops --mesh lab`; more meshes with `user grant ops --mesh home` |
| take it away | `user revoke ops --mesh lab` |
| make an admin, or stop being one | `user grant ops --admin`, `user revoke ops --admin` (the last admin stays one) |
| see who manages what | `user list` |

Five failed sign-ins from one address lock it
out for 15 minutes; twenty for one username within an hour lock the username. Wrong passwords (a
wrong current one on the Account page too) and wrong authenticator codes count alike, and only a
complete sign-in clears the count. Each failure
and each lockout is a warning in the control plane's log (`failed sign-in`, `sign-in lockout`)
with the address and, when such a user exists, the username (`(unknown)` otherwise).

## 10. Backups

The server writes a nightly export of each mesh at 03:00 (container time) to
`/data/exports/<mesh>/mesh-YYYY-MM-DD.yaml`, skipping nights when nothing changed and keeping the
newest 14 of each mesh. For an export on demand:

```
docker exec <container> /app/meshctl export > mesh.yaml
```

(`--mesh lab` for one of several meshes.)

An export is the desired state as YAML -- nodes with their public keys, settings, custom DNS
records and the mesh firewall; never tokens, private keys or users. An export made before the
mesh firewall imports its custom firewall rules as policies. It reads the database directly
and works while the server runs. Commit it to git: an unchanged mesh exports byte-for-byte the
same file.

To restore an export (a new server, or undoing a bad day), stop the server and import it; node
ids are kept, so the agents keep working without re-joining:

```
docker compose stop meshctl
docker compose run --rm meshctl import /data/exports/default/mesh-2026-10-12.yaml
docker compose start meshctl
```

`import` refuses to run while the server holds the data dir, and checks every value of the file
before it changes anything. `import --mesh lab` replaces that mesh, and creates it first when the
control plane has none of that name (with the file's network and zone; it goes again when the
import fails). Node ids belong to the whole control plane: an export whose node ids another mesh
holds is refused. Users are not in an export: for a full restore, including users and
`secret.key` (which seals their TOTP secrets), keep a copy of the `meshctl-data` volume as well
(`docker run --rm -v meshctl-data:/data -v $PWD:/b alpine tar czf /b/meshctl-data.tgz -C /data .`,
with the server stopped). The volume holds `config.key` too, the key every config is signed with
(amendment A50): agents trust no other, so a control plane restored without it signs with a new
one and every node must join again with a new token. A rollback or an import never changes what a
node brought at its join -- its keys, whether it is enrolled, its platform -- so a node cut off by
a token stays cut off; a node the file re-creates gets the keys the file has, and joins again if
it joined since.

## 11. When the control plane is down

Agents keep their last config (`/var/lib/meshctl/<mesh>/config.json`) and re-apply it at boot without
the server, so the mesh survives a server outage and reboots, and every node keeps answering
`.mesh` names -- on the machine the data dir last ran on (`host.json`), never on another
(amendment A50). When that fails, because the host is not ready yet, the agent tries again every few
seconds (at most 15 s apart) until it applies. Each node also keeps the last view of the mesh it fetched (`mesh.json`, at most
5 minutes old when the server went down), which it shows marked with the server's absence. Changes
simply wait, and so does relay failover: a hub that goes down meanwhile keeps its pairs until the
server is back. When it is, agents reconnect within a minute. An agent that reaches the control
plane at a remembered address logs `the control plane's name does not lead to it; using an address
it was reached at before`, and later `the control plane's name leads to it again` at the next new
connection by name.

## 12. Troubleshooting

`journalctl -u meshctl-agent@<mesh>` or `meshctl logs` on a node, `docker logs <container>` on the control plane.

| Symptom | Cause and fix |
| --- | --- |
| `clock_skew` in the agent log | the node's clock is off by more than 60 s; enable NTP (`timedatectl set-ntp true`) |
| `request refused` in the control plane's log | `code` and `reason` say why; `node_id` is the node the request claims to be and `ip` where it came from |
| `a node's address families were not stored` in the control plane's log | the mesh's plan has errors, which `err` lists; the node's heartbeats are recorded meanwhile. Repair the setting named there |
| `node_disabled` | an operator disabled the node; `node enable` it |
| `token_invalid ... already used` / `expired` | tokens are single-use and live an hour: `node token <name>` |
| `interface wg0 exists but was not created by meshctl` | a wg-quick setup owns wg0: `wg-quick down wg0` and disable it, then restart the agent |
| `the agent could not take everything it made off this host` | a refused agent's teardown failed at the step the error names (firewalld stopped, say): fix that, then `meshctl agent reset` |
| `another meshctl process uses this data dir ... stop the agent first` | `agent reset` and `agent join` need the agent stopped: `systemctl stop meshctl-agent@<mesh>` (Windows: `Stop-Service meshctl-agent-<mesh>`) |
| `no node has joined a mesh on this host` / `this host runs the agents of several meshes` | the host's commands find the agent by its mesh: pass `--mesh <mesh>` (or `--data`) |
| `cannot look into the agent's data dir <dir>: ... permission denied` | the agent keeps its data dir to root: run the command as root (`sudo meshctl status`), or in an elevated PowerShell on Windows |
| `this token belongs to a node of the mesh "lab", not "default"` | the install command names the token's mesh: run the one `node add` or `node token` printed (`--mesh lab`, `MESHCTL_MESH=lab`) |
| `this host has no machine id` | a container without the host's `/etc/machine-id` mounted (`/etc/machine-id:/etc/machine-id:ro`), or a host without one (`systemd-machine-id-setup`); `--machine-id-file` (`MESHCTL_MACHINE_ID_FILE`) names another file |
| `another copy of this node holds its session; waiting` | another agent of this node runs on this machine: stop one of them. Within 90 s this one is refused (`duplicate`) if the other answers, or takes over if it is gone |
| `node ... runs on another machine` (`foreign`) | the data dir came from another machine: this copy wiped itself. Issue a token (`meshctl node token <name>`) and join here |
| `another agent of this mesh already runs here` | a second agent of the mesh in this network namespace: a copy of the data dir in another directory, or another node of the mesh; stop it |
| `firewall` listed as degraded | firewalld is missing or stopped; the tunnel works, but Swarm and udp/51820 may be blocked. Install/start firewalld, or open the ports yourself and run the agent with `--no-firewall` |
| `create WireGuard interface wg0: ... is the wireguard kernel module available?` | `modprobe wireguard`, or run WireGuard in the agent: `agent run --wg-backend userspace` (`auto`, the default, picks it when the module is missing) |
| `exit mode is off: install the table inet meshctl-exit: ... strict reverse path filtering on <interface> (rp_filter 1) drops every reply` | the host filters strictly and its kernel took no nftables table (amendment A67): `modprobe -a nf_tables nft_ct`, or `sysctl -w net.ipv4.conf.all.rp_filter=2` (kept in /etc/sysctl.d), then choose the exit again |
| log line `exit mode is as the config has it, but not its mark table` | the table could not be installed on a host that does not filter strictly, or could not be removed with exit off: exit mode works. Keep rp_filter at 0 or 2 there |
| `MESHCTL_MODE=server is gone` (or `=agent`) | a file from before amendment A48: the control plane sets `MESHCTL_MODE=control`, a node leaves it out |
| `MESHCTL_MODE must be control or node` | the container's environment has another value: `control` for the control plane, nothing for a node |
| `... MESHCTL_MODE is not set, so this container runs a node` | a control plane's container without `MESHCTL_MODE=control`: set it |
| `has not joined a mesh and has no join token` | a node container's first start without a token: `MESHCTL_TOKEN=<token> docker compose up -d` (or `MESHCTL_TOKEN` in `.env`) |
| `... MESHCTL_TOKEN_FILE names ..., which does not exist or is empty` | a node that has not joined yet found no token file: write the token there, or set `MESHCTL_TOKEN` (a joined node runs on without the file) |
| `duplicated machine: box` | this node and `box`, two nodes of one mesh, run on one machine (amendment A53): keep one, and use host mode's `--containers` for the containers (docs/containers.md) |
| `the server refused this join token on an earlier start` | the token was spent (used or expired) before the node joined: issue a new one with `meshctl node token <name>` and start with it |
| `userspace WireGuard needs /dev/net/tun` | the container has no tun device: map it (`devices: ["/dev/net/tun:/dev/net/tun"]`), or set `MESHCTL_WG_BACKEND=kernel` if the host has the module |
| `wg show` does not list a userspace wg0 | the agent could not create `/var/run/wireguard/wg0.sock` (its log says why; a container has no `wg` anyway): use `meshctl status` |
| `another node already uses this WireGuard or identity key` | a data dir was copied between hosts; remove `/var/lib/meshctl/<mesh>` on the copy and join it with its own token |
| `meshctl-agent@<mesh>` fails with `status=226/NAMESPACE` | its install.sh `--data` directory is missing, or its file system is not mounted (`RequiresMountsFor` waits only for mounts systemd knows about); mount it, or start afresh elsewhere with a new token (`reinstall.sh --action fresh`) |
| `mesh <mesh> is installed here already, and install.sh only installs` | use reinstall.sh (reinstall, join again, start afresh) or uninstall.sh, the commands it prints; for a second mesh on the host, pass its `--mesh` |
| `mesh <mesh> is not installed here` (reinstall.sh) | nothing of that mesh has joined on this host: install.sh, or the `--mesh` the message lists |
| `no terminal to ask on` | reinstall.sh or uninstall.sh ran without a terminal: pass `--action` or `--yes` |
| `... holds files but no meshctl data: nothing was removed` | uninstall.sh's `--data`, or the mesh's record, names a directory without meshctl's files: check it, and remove what is meshctl's by hand |
| `... is the data dir of the mesh <a>, not of <b>` | `--data` or `MESHCTL_DATA` names another mesh's data dir than `--mesh`: unset `MESHCTL_DATA` (or pass the mesh's own `--data`) |
| `/etc/meshctl/<mesh>.env records '...' as the data dir`, `... correct or remove that file` | the record of an install.sh `--data` install holds no plain absolute path: put back `MESHCTL_DATA=<dir>` (the directory the drop-in names); to remove the mesh, delete the file, then run uninstall.sh with `--data <dir>` |
| a node stays `applying` | it applied an older version and is failing the new one; `meshctl status` on it shows the error |
| a node shows `dead` | its agent has not reported for 45 s (two heartbeats and five seconds): the host is down, the agent stopped, or it cannot reach the control plane. `systemctl status meshctl-agent@<mesh>` and `meshctl status` on it say which |
| a node flips between `alive` and `dead`, and its agent logs `status report failed` with `Client.Timeout exceeded while awaiting headers` | its connection to the control plane stopped delivering while staying open (a NAT on the way lost track of it). The agent pings that connection and replaces it within 15 s; an agent built before that keeps it until restarted: `systemctl restart meshctl-agent@<mesh>` |
| `vps-1 and vps-2 do not reach each other` (or `vps-1 hears nothing from vps-2`) | both hubs report and hear other nodes, but not each other (amendment A59): something between them drops WireGuard -- a firewall without the other's udp port, a wrong endpoint, a NAT. `meshctl node show vps-1` lists each peer `alive` or when it was last seen |
| a peer shows `last seen ...` on a node's page | the node has received nothing from it for two of its keepalives (39 s at the default): that peer is down, or the path between them is; a spoke with keepalive 0 sends nothing while idle. An agent before amendment A63 also shows it for a healthy hub while the link is idle, and logs `endpoint failover` for it: update the agent |
| no internet, and no `.mesh` name but over the mesh, after `meshctl exit <hub>` | the exit is dead or does not forward: `meshctl exit off`, or another exit, works all the same (amendment A62). An agent before that has to be cut loose first: turn the node's exit off in the web UI, stop its service, delete `config.json` and `config.json.sig` in its data dir, start the service |
| the agent logs `the exit hub is silent and there is no other way to reach it` (or `a hub is silent ...`) | nothing came from that hub for two keepalives (39 s at the default) and it has one endpoint only: the hub is down or the path to it is. For the exit, choose another one or `meshctl exit off`. `a hub that was silent is heard again` follows when it is back. One line each time it changes |
| a Windows laptop in exit mode has no internet after it changed networks | the agent normally follows the new network at once and logs `exit mode: the host's default route moved; the tunnel follows it`; when it missed the change, the drift check repairs it within 5 minutes, and "Restart tunnel" in the local UI does so at once. When the repair fails, the agent logs `exit mode: the tunnel's socket could not follow the host's default route; the drift check tries again` with the reason; `meshctl status` does not show it |
| a peer chip tagged `TCP`, or `Connection: TCP fallback to vps-1` on a node's page | the spoke's network drops WireGuard over UDP, and it reaches the hub through the TCP fallback (amendment A57, "Networks that block WireGuard" above). It works; it clears once the spoke is back on a network that passes UDP. Degraded `tcp` on the hub instead means its agent cannot take TLS on the port: another program listens there |
| `exit "vps-3" is not exit-capable` | allow it first: `node set vps-3 --can-exit` |
| `only spokes choose an exit or a keepalive` | `meshctl exit` ran on a hub; exits are for spokes |
| `apply step exit: ... operation not permitted` | the agent lacks root or CAP_NET_ADMIN; run it as the installed service |
| `cached config not applied, and there is no previous one to put back` in the agent's log | the config the agent keeps did not apply at start; `err` says which step and why (on a laptop, often no default route yet because the Wi-Fi is not up). The agent tries again every few seconds, and `config applied` follows once it works; the same failure is logged once. If it stays, `meshctl status` shows the error |
| a hub shows `rolled back` | safe apply: no heartbeat was answered within 60 s of a change, so the previous config is back. See what the change did (endpoint, MTU, firewall), fix it, and make the next change |
| a hub reaches nobody and `meshctl status` shows `apply step policy: ... no table of the agent's is in place, so wg0 has no peers until there is one` | the kernel refused the mesh firewall's table, and a hub does not relay without it (amendment A66). The error says why (no nf_tables in the kernel, no CAP_NET_ADMIN, no memory). Fix it. After a failure at start the agent tries again by itself, at most 15 s apart; on a hub that was already running the drift check does, within 5 minutes. Restarting the agent tries at once |
| `the server accepted the change, but the agent has not applied it` | `meshctl status` on the node shows the error the apply hit |
| `the data dir is in use: stop the meshctl control plane first` | `import` ran beside a running control plane; stop it, import, start it |
| `... secret.key is readable by other users` | the key that seals TOTP secrets lost its mode: `chmod 600 /data/secret.key` |
| `this request did not come from https://...` in the UI | the UI was opened under another address than `--url`; open it at that URL |
| `too many failed sign-ins` | wait until the time shown (15 minutes for an address, up to an hour for a username); the control plane's log has the address, and the username when such a user exists. The counts are in memory, so restarting the control plane clears them |
| `the control plane is checking other sign-ins` | one password is checked at a time; send the form again in a few seconds. If it stays, someone is flooding the sign-in: look for `failed sign-in` in the control plane's log |
| DNS `unavailable` | the host runs no systemd-resolved (AlmaLinux's default): the node answers the others, the host does not use it. See section 6 |
| a node container stops with `lock the data dir: open /data/agent.lock: permission denied` | its volume was made by an older image and belongs to the control plane's uid 65532; the agent runs as root without `CAP_DAC_OVERRIDE`. Give the volume to root, or remove it if the node never joined (docs/containers.md, "One image, two modes") |
| `dns` listed as degraded, `is another DNS server using port 53 on this address?` | something else listens on port 53 of the mesh IP or of every address (a DNS app on the NAS); bind it to another address |
| `DNS record "nas" has the name of a node` | a custom record cannot take a node's name; that name resolves already |
| `a full name follows a node` | a record with a full name points at a node, never at a fixed IP: choose the node in *Follows a node* |
| a node shows as not in sync once a full name exists | its agent is from before amendment A71: update it (section 6, "Full names") |
| `no hub has joined with an endpoint yet` for a phone | a phone's profile lists the hubs it dials; join a hub first |
| `... cannot be this phone's exit` | the exit must be a joined hub with an endpoint that can be an exit: `node set vps-2 --can-exit`; or it has no endpoint the phone's `--family` lets it dial: pick another exit, or `node set phone --family dual` |
| `phone ... can dial none of the hubs` | no hub has an endpoint in a family the phone's `--family` allows, or none shares a mesh address family with it: give a hub such an endpoint (`node set vps-1 --endpoint IP:PORT` or `--endpoint6`), or `node set phone --family dual` |
| `phone ... cannot dial its relay hub` | the hub it relays through is in the other address family: `node set phone --hub <one of the hubs the message lists>`, or `--family dual` |
| a phone shows `profile out of date` | the hubs or its hub changed under its static profile: make a new profile and import it |
| a phone resolves nothing while its tunnel is on | its profile sends every lookup to its hub's resolver: that hub is down, or the phone's hub changed (make a new profile) |
| devices on a Windows laptop's Mobile hotspot get an address and reach `1.1.1.1`, but resolve no names | Windows' sharing service (`SharedAccess`) did not start its DNS relay when the hotspot was turned on again: the devices are given no DNS server, and `192.168.137.1` does not answer. Turn the hotspot off, run `sc.exe stop SharedAccess` in an elevated PowerShell, wait until `Get-Service SharedAccess` shows `Stopped`, run `Start-Service SharedAccess`, and turn the hotspot on again. The service also serves Hyper-V's Default Switch, so its machines may lose their network for a moment. meshctl does not touch the service (section 4, "A laptop's hotspot"). Test from a device on the hotspot: a lookup from the laptop itself does not tell. Until then a device works with its own profile, or with a DNS server set by hand on it |
| devices on a Windows laptop's Mobile hotspot do not use the exit the laptop uses | the hotspot shares the connection chosen in its settings, whatever `meshctl exit` says: give the device its own profile with that exit (section 4, "Phones" and "A laptop's hotspot") |
| `fetch the mesh view failed; will retry` | the server is unreachable (the node shows its cached view meanwhile), or older than the agent and has no mesh view yet: upgrade the server |
| `this reader fell behind the log and was dropped` | `meshctl logs -f` was read too slowly (a paused terminal); run it again |
| `the local UI is not running: ... address already in use` | another program has port 7443: `agent run --ui-listen 127.0.0.1:<port>` (and forward that port) |
| `the local UI is off on this node` | the agent runs with `--ui-listen off` |
| `This sign-in link does not work` | links work once, within 2 minutes: run `meshctl ui` again |
| `This is meshctl's local UI; open it at http://127.0.0.1:7443/` | the browser used another name for it (a forward to another local port, the host's name): forward to local port 7443 and open the link as printed |
| `This change did not come from the local UI's own page` | something other than the UI's page posted to it (or a browser extension strips Origin); use the page itself |
| `... is this prompt elevated (Run as administrator)?` on Windows | the local API pipe is for Administrators and SYSTEM: open the prompt with "Run as administrator" |
| `install.ps1: run it from an elevated PowerShell` | install.ps1 installs a service and writes to Program Files: run it as administrator (reinstall.ps1 and uninstall.ps1 the same) |
| `install.ps1: mesh default is installed here already` | install.ps1 only installs: reinstall.ps1 joins again or starts afresh, uninstall.ps1 removes it; another mesh on the PC is another `$env:MESHCTL_MESH` |
| `reinstall.ps1: no console to ask on` / `uninstall.ps1: no console to ask on` | run without a console (a scheduled task, `powershell -NonInteractive`): set `$env:MESHCTL_ACTION` or `$env:MESHCTL_YES = 'yes'` |
| `this meshctl was built without wintun.dll` | a binary from `go build` without `-tags wintun`: use the release binary from `/dl/`, or `./scripts/dev.ps1 build` |
| `the wintun.dll in this build is not the pinned 0.14.1` | the binary was built from a DLL that is not the release: rebuild with `./scripts/dev.ps1 build`, which fetches and checks it |
| the Windows service stops and starts again every few seconds | read `C:\ProgramData\meshctl\<mesh>\agent.log`; the agent exits with what failed and the service manager restarts it |
| `drift check: put back what changed` every few minutes | something keeps changing the host's mesh setup, usually NetworkManager managing wg0: `nmcli device set wg0 managed no` |

## 13. Upgrading

Server: bump `MESHCTL_VERSION` and redeploy. At start the server recomputes every node's config;
if the new release computes differently, the agents receive the change like any other.

Agents (amendment A61): on the node, as root,

```
curl -fsSL https://mesh.example.com/update.sh | sudo sh
```

or on Windows, in an elevated PowerShell,

```
irm https://mesh.example.com/update.ps1 | iex
```

It takes no arguments and no token: it fetches the control plane's release, checked against its
SHA-256, puts it and the unit in place, writes each installed mesh's record and drop-in again and
restarts every mesh's agent that runs, each node keeping its keys, data and enrollment. On Linux
this includes an agent that is waiting for its restart after a failure (systemd state
`activating`). An agent
that was stopped stays stopped and runs the new release once started. Running it again does no
harm, so it is also the cure for agents that still run an earlier binary. update.ps1 starts again
every agent service it stopped, however it ends; a mesh whose service cannot be updated does not
stop the others, and the script fails at the end naming those meshes. A service that still does
not start is named in a warning: fix the cause, then run `Start-Service meshctl-agent-<mesh>` (a
second run leaves a stopped service stopped). The token page shows both
commands. A node in a container updates with its image: the samples pin the release, so set the
tag to the control plane's (`ghcr.io/hafio/vpn-mesh-utility:1.0.1` for v1.0.1), then
`docker compose up -d` (Swarm: `docker service update --image <image> <service>`).
`reinstall.sh --mesh <mesh> --action reinstall` still repairs one mesh's install (section 5).

**Which agents need it.** Each heartbeat's answer carries the control plane's version. An agent on
an older release says so, with the command for its kind of node:

- `meshctl status` prints `update    meshctl v1.0.1 is on the control plane: <command>`, and the
  local UI shows the same as an Update row. The command is update.sh on Linux, update.ps1 (in an
  elevated PowerShell) on Windows, and the image of that release for an agent run by
  `meshctl start`, the image's command.
- On the control plane, the dashboard tags its Agent cell `update`, and the node page tags the
  Agent row and adds the commands: update.sh or update.ps1 for the host, and the image for a
  container on Linux. The admin API marks the node `outdated`, and `meshctl node show` says
  "older than the control plane's release, update it".

Only releases are compared (pre-releases in order, so rc9 is older than rc10): a dev build, a
commit or a build between tags is never told to update. An agent from before this check says
nothing until it is updated once.

**A new token cuts the node off** (amendment A50). `meshctl node token <name>` (or the node page)
retires the node's current key at once: its peers drop it, and its running agent is told, signed,
that it was replaced -- it takes its tunnel, routes, rules, firewalld zone and DNS registration off
the host and stops (`agent run` exits 3, which the systemd unit does not restart; on Windows the
service stops). When a step of that teardown fails, the log says so and `meshctl agent reset`
(with the agent stopped; `--data` for another mesh's agent) tries again. The node comes back
when it joins with the new token, with fresh keys: every join makes new ones. The node page and
`node token` ask first when the node was seen in the last 5 minutes; without a terminal
`node token` needs `--yes`. A copy of an old
data dir, from any earlier join, is told the same, tears down and stops.

**One node, one running copy** (amendment A50). A node runs on one machine at a time, once:

- A second agent on the same data dir, or on a copy of it in the same network namespace (or, on
  Windows, the same host), is refused before it touches anything.
- A copy elsewhere on the same machine (a second container with the same volume, a cloned VM)
  waits while the control plane asks the running one whether it is alive, and is refused when it
  answers: the copy takes down what it brought up and stops (exit 3), keeping its data dir. If the
  running one does not answer within 90 seconds -- it is gone -- the copy takes over.
- A copy on another machine (the data dir restored onto a new box, a disk moved) is refused, takes
  down what it brought up, wipes its data dir and stops. To move a node to a new machine, issue a
  token (`meshctl node token <name>`) and join there. A container restarted with the old token is
  told it needs a new one.
- A restart, a crash, a reboot or a control plane restart keeps the node's session: it carries on
  at once. A clean stop ends the session, so the next start is let in at once too.

The dashboard and `node show` say when a second copy waited or was refused, and where it ran; the
audit log has `node.session`, `node.duplicate`, `node.foreign` and `node.replaced`. Every node's
container mounts the host's `/etc/machine-id` (docs/containers.md); a host without one makes it
with `systemd-machine-id-setup`, or names another file with `--machine-id-file`.
