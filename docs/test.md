# Test catalogue

Every test file, what it pins, and the fixtures and seams it uses. Update this file in the same
change as the tests. Tests are stdlib-only and table-driven; security and error boundaries
assert that bad input is rejected **and** that the downstream call is not made.

## Contents

- [Shared fixtures -- `internal/testfix`](#shared-fixtures----internaltestfix)
- [`internal/validate`](#internalvalidate)
- [`internal/proto`](#internalproto)
- [`internal/archtest`](#internalarchtest)
- [`internal/server/store`](#internalserverstore)
- [`internal/server/auth`](#internalserverauth)
- [`internal/server/ui`](#internalserverui)
- [`internal/server/versions`](#internalserverversions)
- [`internal/server/phone`](#internalserverphone)
- [`internal/server/api`](#internalserverapi)
- [`internal/server` and `internal/server/export`](#internalserver-and-internalserverexport)
- [`deploy`](#deploy)
- [Agent (`internal/agent/...`)](#agent-internalagent)
- [`cmd/meshctl`](#cmdmeshctl)
- [End to end -- `test/e2e`](#end-to-end----teste2e)
- [`internal/server/planner`](#internalserverplanner)
- [`internal/fsutil`](#internalfsutil)
- [Coverage](#coverage)
- [`internal/tools/fetchwintun`](#internaltoolsfetchwintun)
- [`internal/tools/vulnjudge`](#internaltoolsvulnjudge)

## Shared fixtures -- `internal/testfix`

| Fixture | Use |
| --- | --- |
| `Epoch` | the fixed "now" of every time-insensitive test |
| `WGKey(n)` | deterministic base64 32-byte public key (`n` repeated) |
| `IdentityKey(n)`, `IdentityKeyB64(n)` | deterministic Ed25519 key pair seeded from `n` |
| `Clock` | manually advanced clock (`Now`, `Advance`), safe for concurrent use |
| `VPS1`..`VPS3`, `NAS`, `Laptop`, `Phone`, `Servers`, `MeshCIDR` | the reference topology of spec S1/S4 |
| `Token` | a well-formed (43-char) join token |
| `ServerConfig()` | a valid `proto.NodeConfig` for vps-1 in the three-server mesh |
| `SpokeConfig(exit)` | a valid config for the laptop (hub vps-1 relaying to the NAS, vps-2/vps-3 exit-capable); a non-empty exit puts 0.0.0.0/0 on that peer and turns exit mode on |
| `PhoneConfig()` | the phone's computed config: hub vps-1's peer carries the mesh CIDR, vps-2/vps-3 exit-capable |
| `MeshView()` | the server's mesh view of the reference topology: hubs in sync, the NAS applying, all four alive, the laptop (exit vps-2) dead, the phone idle |
| `Policy()` | a hub's compiled mesh firewall (amendment A43): the system rules, the laptop allowed SMB to the NAS and denied the hubs, a zone of the spokes allowed within it |
| `Session(n)`, `Ticket(n)`, `MachineID`, `OtherMachine` | amendment A50: a node's session and first ticket, deterministic by id, and two machine ids as an agent presents them; `TestSessionFixtures` keeps them valid and apart |

`testfix` imports only `internal/proto`, so tests on both sides of the server/agent boundary use
it; `TestModuleBoundaries` forbids production code from importing it.

## `internal/validate`

`validate_test.go`

| Test | Pins |
| --- | --- |
| `TestName`, `TestDNSName`, `TestHostnameFoldsCase`, `TestUsername`, `TestEnum` | name grammars; the shared `hostile` payloads (metacharacters, quotes, newlines, NUL, traversal) are refused |
| `TestIPv4`, `TestPrefix4`, `TestPortAndRange`, `TestEndpoint`, `TestKey32` | address, prefix (host bits rejected with a suggestion), port, endpoint and key shapes |
| `TestTokenMasksTheValue`, `TestLocalTokenMasksTheValue` | a malformed join or local UI token never appears in the error; the error is a `*validate.Error` |
| `TestSetupCode` | amendment A52: the setup code in groups or not, any case, spaces around; the canonical form back; a short, long, non-base32 or spaced code refused, never echoed |
| `TestZone` | the DNS zone setting: 1-4 lowercase labels, no leading or trailing dot, not `local` or `localhost`; the hostile payloads refused. `TestDNSName` takes a record name without the zone, which is no longer trimmed |
| `TestDomains` | the extra DNS domains (amendment A39): lower case, trailing dot dropped, sorted; at most 8, none twice or inside another, not the zone, inside it or around it, no .arpa but home.arpa, not local; every hostile payload refused |
| `TestPipePath` | the Windows local API pipe: `\\.\pipe\` and a plain name only; remote pipes, file paths, nested names and the hostile payloads refused |
| `TestVersionAndSemVer`, `TestServerURL`, `TestPOSIXPath`, `TestDataDir`, `TestFilePath`, `TestText` | version strings, https-only origins (http only on loopback), artifact paths, install.sh `--data` dirs as their record holds them (`@` allowed; not `/` alone, no `.` or `..` part, `//`, trailing `/`, space or `%`), DSN-safe paths, control-character-free text |
| `TestArg` | the shell-layer charset accepts firewall-cmd options and rich rules and refuses metacharacters |
| `FuzzArg`, `FuzzName` | nothing accepted contains a byte outside the documented charset |

`segment_test.go` (the mesh firewall's grammar, amendment A43)

| Test | Pins |
| --- | --- |
| `TestAddrEntry`, `TestAddrRangePrefix`, `TestMergeRanges` | an address, a network (host bits refused) or a range first-last (in order, one family) in canonical form, IPv4 or IPv6 (M8): a range that is a network reads as one, a single address bare; lists, references, zones, mapped addresses and newlines refused; merging joins touching ranges, never across families |
| `TestServiceEntry` | tcp or udp with no port, one or a range, and icmp without ports; port 0, 65536, leading zeros or signs, reversed ranges, upper case and lists refused |
| `TestRef` | `kind:name` with a kind the field takes and a Name; a string without a colon is a literal; another kind, an empty or malformed name refused |

`ip6_test.go` (dual stack, M8)

| Test | Pins |
| --- | --- |
| `TestIPv6Grammar` | IPv6 addresses and CIDRs in canonical form (upper case and leading zeros folded), no zone, no IPv4-mapped form, no host bits; either family through `IP` and `Prefix`; `[IPv6]:port` and peer endpoints of both families, the IPv4 `Endpoint` still IPv4 only |

`schedule_test.go` (a policy's schedule, amendment A44)

| Test | Pins |
| --- | --- |
| `TestSchedule` | days (each once, in any order, read back in the week's order and none for every day), a window of two `HH:MM` times or whole days, as people read them (`mon-fri 09:00-18:00`, `sat,sun`, `daily 22:00-06:00`); no days and no times, unknown or repeated days, one time without the other, equal times, malformed times (`9:00`, `24:00`, `+1:00`, a newline) refused |
| `TestWindowHolds` | the edges of a window (start in, end out), one across midnight belonging to the day it starts, whole days; the edges a window can change at |
| `TestTimeZone`, `TestTimestamp` | IANA names (`Etc/GMT+8`, three parts) load from the host or the built-in database; empty, `Local`, paths, empty parts, spaces, newlines and unknown zones refused; RFC 3339 times only |

## `internal/proto`

| File | Test | Pins |
| --- | --- | --- |
| `sign_test.go` | `TestSignVerifyRoundTrip` | headers written by `Apply` parse and verify |
| | `TestVerifyRejectsTampering` | method, path, query, body, timestamp, nonce, session, ticket (also none) and key each break the signature |
| | `TestSessionHeaders` | amendment A50: the session and ticket headers parse back as sent, a malformed one is refused naming it, and a request without a session sends neither |
| `session_test.go` | `TestSessionShapes` | amendment A50: a hello's machine id (64 lowercase hex) and folded hostname; a hello answer's session, ticket and heartbeat (1..300 s, else "upgrade"); an alive nonce; `replaced`, `duplicate` and `foreign` definitive, `wait`, `session` and `node_disabled` not |
| | `TestSignIsUniquePerRequest`, `TestCheckClockNeedsNoKey` | identical requests in one second still differ (the replay cache would refuse the second); the clock check runs before any key lookup |
| | `TestVerifySkewBoundaries` | +-60 s accepted, 61 s refused with `ErrSkew` and an NTP hint |
| | `TestVerifyRejectsMissingKey`, `TestParseSignedRejectsMalformedHeaders` | missing/malformed headers are `ErrUnsigned`; no key is `ErrBadSignature` |
| `config_test.go` | `TestHashIsPinned` | the canonical encoding and its sha256 (changing either re-applies every deployed config) |
| | `TestHashIgnoresVersionOnly` | `Version` is excluded from the hash; desired-state changes are not |
| | `TestConfigSlot` | amendment A49: a config's slot is 0..63; slot 0 hashes as before, another does not |
| | `TestParseRole` | amendment A58: `hub`, `spoke`, `phone` and the old `server` (read as `hub`) are roles, anything else is refused; a hub's config with role `server`, policy and all, still validates (an agent's cache from before the rename) |
| `slot_test.go` | `TestSlotNames` | amendment A49: slot 0 keeps a single mesh's names (interface, ports, tables, bridge, network, zone, policies, nft table, UI port, sysctl keys); slot 5's exactly; no two of the 64 slots share a name, port or table, and none is too long for the kernel or firewalld |
| | `TestInterfaceSlot` | every slot's interface name reads back as its slot; `wg01`, `wg64`, `wg-1`, `wg+1` and other names are no slot's |
| | `TestValidateAcceptsFixtures`, `TestValidateRejects`, `TestValidateReportsEveryProblem` | the agent-side config gate, which every fixture passes (hub, spoke, spoke with an exit, a container-mode spoke, a hub with containers): version, addresses, MTU, fwmark, peer names, duplicate peers/keys/prefixes, endpoints, keepalive, exit and its choices, sysctl allowlist, firewall fields (nftables: mesh-side rules only), DNS records, upstreams, forward_for and extra domains (lower case, sorted, not around the zone), the container network's shape (amendment A37), the accept-all mesh-zone rule (mesh zone, a source, no port) and a policy (hubs only, its grammar; amendment A43); dual stack (M8): the dual-stack and IPv6-only spokes and IPv6 containers accepted, no address at all, a /128 that is not one, mapped addresses, a fallback endpoint in the endpoint's own family, IPv6 host bits, `exit6` off an exit, records without an address, the IPv6 container network's shape refused; the TCP fallback (A57): a hub offering it and a spoke whose peer names it accepted, a port out of range, one without a listen port (hub) or an endpoint (peer) refused; `hub_keepalive` (A59) accepted, one over 3600 refused; `udp_retry` (A60) negative or over 1440 refused |
| `api_test.go` | `TestJoinRequestValidateNormalises`, `TestJoinRequestValidateRejects`, `TestJoinRequestErrorNeverEchoesTheToken` | join payload validation (including `public_ip`, M8's `endpoint6` and `public_ip6`, the machine id, amendment A50, and the mesh, A51) and token masking |
| `trust_test.go` | `TestSignedBodies`, `TestSignedRefusals`, `TestParseConfigKey` | amendment A50: a signed body verifies for exactly its kind, node, slot, nonce and bytes with the pinned key, and not as a mesh view, for another node or slot, with another nonce, changed bytes, another key, no key or no signature; a refusal for its node, code, nonce and time only; only `replaced` is definitive; the join answer's key parsed, a short or malformed one refused |
| | `TestETagQuotesTheHash` | the config entity tag |
| | `TestStatusReportValidate` | heartbeat limits (peers, errors), counters, a peer's `rx_age` (A59: 0 accepted, negative or a century refused), a peer's `transport` (A57: `tcp` accepted, `udp` or a newline refused; `Where` adds `/tcp` to an endpoint, never to none), degraded-step allowlist, the DNS states, the host's families (known, once each) |
| | `TestPrefsRequestValidate` | a prefs request: exit name grammar (metacharacters refused), keepalive and MTU ranges, `keepalive_default` alone and refused beside a keepalive (amendment A59), an empty request refused |
| `mesh_test.go` | `TestMeshViewValidate` | the mesh view the agent caches and shows: names, roles, IPv4 mesh IPs, hub and exit grammar, the health colours, a state without control characters and at most 200 bytes, no negative time or version, at most 65536 nodes; the containers' names (name, node and address grammar -- IPv6 too, M8, but not IPv4 in IPv6 -- at most 65536) |
| `names_test.go` | `TestNamesRequestNormalises`, `TestNamesRequestRejects` | a container names report (amendment A38): names folded to lower case without a trailing dot, an empty list allowed; a newline, an underscore, an empty name, an unknown kind, something not an address, IPv4 in IPv6, an IPv6 address with a zone, a name listed twice for one address and more than 512 entries refused (IPv6 addresses taken, M8) |
| `policy_test.go` | `TestPolicyDecide`, `TestPolicyDecideDualStack` | first match wins and the rest is dropped (`RuleDefault`); traffic with an end outside the mesh is `RuleNotMesh`; IPv6 traffic between two addresses of the mesh's IPv6 prefix judged as IPv4 is, IPv6 entries refused outside the prefix or without one (M8) |
| | `TestPolicyMatcherRefusesBadValues` | the agent-side gate of a policy: mesh, action, name, addresses (inside the mesh), protocols, ports, icmp without ports, at most 512 rules and 1024 entries |
| | `TestPolicySchedules`, `TestPolicyNextAcrossDaylightSaving` | a scheduled rule decides only inside its window, read in the policy's zone whatever the zone of the time asked about; `Active` per rule; `Next` is the next start or end (none without schedules) and moves forward by at most a day across a daylight-saving change; a schedule without a zone, a bad schedule or zone refused (in `TestPolicyMatcherRefusesBadValues`) |
| | `TestPolicyRuleString` | one line per rule, its schedule included, as `meshctl firewall show` and the web UI print it |
| `sse_test.go` | `TestSSERoundTrip` | exact wire format of retry, comment and event frames, and the reader |
| | `TestSSEReaderJoinsDataLinesAndDefaultsName`, `TestSSEReaderReportsTruncatedEvent`, `TestSSEReaderBoundsLineLength` | reader edge cases |
| | `TestSSEWriterRefusesFrameInjection` | names or data with newlines/colons are refused and nothing is written |

## `internal/archtest`

`archtest_test.go`: `TestModuleBoundaries` applies the import rules in CLAUDE.md to every
package for GOOS linux and windows, test files included -- among them the single exec site (no
package under `internal/` or `cmd/` but `internal/agent/execrun` imports `os/exec`) and "fakes
and fixtures are for tests only". `TestCheckerCatchesViolations` runs the same checker over
`testdata/violation/` (a fake module that breaks four rules, has one allowed test-only import and
one sanctioned exec site) so a checker that matched nothing cannot pass.

## `internal/server/store`

`store_test.go` uses a fresh SQLite file under `t.TempDir()` per test and `testfix.Clock`.

| Test | Pins |
| --- | --- |
| `TestOpenAppliesMigrations`, `TestOpenIsIdempotent` | schema v12 and the first mesh's default settings (`dns_zone` = mesh); reopening is a no-op |
| `TestAgentSessions`, `TestAgentSessionErrors` (`sessions_test.go`) | amendment A50: a node's session, machine and last refused copy read back as written and replaced by a later write, `ErrNotFound` without one, gone with the node; every accessor names what failed; the other nodes of the mesh on a node's machine (amendment A53) |
| `TestKeyHistory`, `TestRestoreKeepsWhatTheNodeBrought` (`keys_test.go`) | amendment A50: a node's retired identity keys in order, a key retired twice keeps its first time, an empty key is none, the history goes with the node; a rollback or import keeps an existing node's keys, enrollment and platform (a key a token cut off never comes back) and restores its desired fields; a node the snapshot re-creates gets its keys back |
| `TestOpenRefusesNewerSchema` | a database newer than the binary is refused with an upgrade hint |
| `TestOpenRejectsDSNInjection` | a path carrying `?` cannot rewrite the driver DSN |
| `TestLoadMigrationsValidatesNames` | gaps, zero and malformed migration names fail at startup |
| `TestNodeCRUD`, `TestNodeUniquenessIsAConflict`, `TestNotFound` | node accessors; uniqueness violations map to `ErrConflict` |
| `TestDeleteNodeCascades` | deleting a node removes its tokens, bound records, group memberships, peer status, container names, and clears spokes' hub references |
| `TestContainerNames` | a node's container names are replaced by each report, which says whether anything changed (a new kind counts); listed by name, node and address; an empty report clears one node's only |
| `TestTokenLifecycle` | single use, unknown, expired, reissue revokes the previous token, tokens stored only as hashes |
| `TestTokenConcurrentConsume` | eight concurrent joins with one token: exactly one succeeds |
| `TestVersions`, `TestAudit` | version numbering, listing and lookup; audit rows carry the transaction clock |
| `TestHubState` | relay failover's state (amendment A40) survives an update of the node's desired fields, stays out of the snapshot, and a missing node is `ErrNotFound` |
| `TestRestoreOfAnOlderSnapshot`, `TestSplitDomains` | a snapshot from before a setting existed puts its default back (the zone to mesh, no extra domains); the extra domains read from their comma-separated setting |
| `TestSnapshotRestoreRoundTrip` | restore after drift (node removed, added, edited; setting and mesh firewall changed) reproduces the snapshot exactly, keeping ids |
| `TestNodeContainerColumns` | a node's mode and container subnet (amendment A37): host and none by default, kept by insert and update, one node per subnet (`ErrConflict`), and a snapshot naming only a container-mode node's mode |
| `TestNodeKeepalive` | amendment A59: a node reads its own keepalive or its mesh's, a hub always the mesh's; a snapshot keeps only a node's own, and one from before the mesh keepalive restores 25 as following the mesh and the mesh's as 20, and the mesh's UDP retry as 30 (A60) |
| `TestNodeDualStackColumns` | a node's IPv6 side (M8): dual by default, IPv6 address, endpoint and container /112 kept by update, IPv6-only nodes (no IPv4, several of them) and an IPv4-only one, an IPv6 address or container /112 twice (`ErrConflict`), an IPv6-only record, and a snapshot that names each non-dual family and restores an IPv6-only node; the host's reported families kept by an update and never in a snapshot |
| `TestNodeTCPPort` | a hub's TCP fallback port (amendment A57): 0 by default, kept by insert and update, out of range refused by the schema, absent from a snapshot while 0, restored from one |
| `TestDecodeSnapshotRefusesUnknownShapes` | unknown fields and formats are refused |
| `TestRecordStatus` | a heartbeat updates the node and replaces (not merges) its peer rows |
| `TestPhoneState` | `LastHandshakeWith` is the latest handshake any node reported with a peer (0 for none); `SetApplied` records a phone's profile without counting as a heartbeat |
| `TestLastHeardFrom` | amendment A59: `LastHeardFrom` is the latest packet received from a peer or handshake with it that any node reported (0 for none); `PeerStats` keeps `last_rx` |
| `TestOpenReadOnly` | `export`'s read-only open reads, refuses writes, a missing file (pointing at `--data`) and a schema other than the binary's |
| `TestSegmentationRoundTrip`, `TestSetSegmentationRefusesAStranger` (`segments_test.go`) | the mesh firewall's document (amendment A43): a new mesh holds `allow-all` only; written and read back exactly (groups with their nodes, objects and zones by name, policies in order with their schedules, the time zone; amendment A44); emptied, the zone goes too; a group naming a node that does not exist is `ErrNotFound` and nothing stays |
| `TestSegScheduleString` | a stored schedule as people read it, one that does not parse as stored |
| `TestSetNodeGroups` | a node's groups replaced, a new group made on the way, a group's nodes listed by name; out of every group, the groups stay |
| `TestSegmentationValidate` | every value's grammar and limit: names once per kind, a group's nodes, entries, references by field (no zone in a zone, no svc: in from), actions, schedules, the time zone, descriptions without control characters, at most 32 references and 256 policies |
| `TestMigrationTurnsRulesIntoPolicies` | migration 0006 on a v5 database turns each custom firewall rule into the same policies `LegacySegmentation` makes (to its hub, or `role:hub`), `allow-all` last, and drops the table |
| `TestMigrationGivesTheMeshAKeepalive` | migration 0015 on a v14 database: the mesh's keepalive 20; a hub's keepalive and the old default 25 follow it, any other stays the node's own (amendment A59) |
| `TestMigrationGivesTheMeshAUDPRetry` | migration 0017 on a v16 database: the mesh's UDP retry 30 (amendment A60) |
| `TestMigrationRenamesServerToHub` | migration 0014 on a v13 database: every `server` becomes `hub`, `role:server` in a zone and a policy becomes `role:hub`, a row that references a node survives, and `server` can no longer be stored |
| `TestRestoreOfASnapshotWithTheOldRoleName` | a snapshot from before amendment A58 restores its servers as hubs |
| `TestRestoreOfASnapshotWithFirewallRules` | a snapshot from before the mesh firewall restores its rules as policies |
| `TestUsers`, `TestSessions` | account and session accessors; `UseTOTPStep` refuses a step at or before the last one (replay), and a new secret starts the counter over |
| `TestUserAccess` (`meshes_test.go`) | amendment A49: the admin flag, enabled admins counted (a disabled one not), grants reported as changes only once and revokes likewise, listed by user and by mesh name, gone with their mesh; a mesh's own audit entries without the control plane's |
| `TestMeshes` (`meshes_test.go`) | amendment A49: the first mesh is `default` in slot 0; a new one gets a v4 uuid and the transaction clock; a taken name or slot is `ErrConflict`; lookups by id and name, `ErrNotFound` for none; a rename keeps the uuid and slot, a taken name is `ErrConflict`, no mesh `ErrNotFound` |
| `TestMeshesAreApart` | two meshes with the same node name: each mesh's nodes, settings, records (same name), versions (numbered per mesh), groups, container names and audit entries stay in it, users' entries in every mesh's log; a mesh with a node cannot be removed, one without goes with all its rows |
| `TestNodeIDsAreNeverReused`, `TestTokenMesh`, `TestServerSettings`, `TestRecordsStayInTheirMesh` | a removed node's id is not given to another mesh's node, so restoring a snapshot re-creates it; a token leads to its node's mesh (unknown: `ErrTokenUnknown`); the control plane's own settings are no mesh's; another mesh's record id is not found, and the record stays |
| `TestMigrationMakesMeshOne` | migration 0009 on a v8 database: mesh 1 keeps its settings, records, versions, groups and policies, `server_tz` stays the control plane's, users' audit entries belong to no mesh, and a new node's id follows the old ones |

## `internal/server/auth`

Tests use a fresh store, `testfix.Clock` and cheap argon2 parameters (one test pins the real
ones; `TestHashUsesTheSpecParameters` hashes at the full cost only without `-race`, so `cov` and
the Windows run do it and the race run checks the parameters alone).

| File | Test | Pins |
| --- | --- | --- |
| `password_test.go` | `TestHashUsesTheSpecParameters`, `TestVerifyPassword`, `TestVerifyRefusesMalformedHashes`, `TestCheckPasswordNeverEchoesThePassword` | argon2id t=3 m=64 MiB p=4 PHC strings, the rehash flag, tampered or foreign hashes refused (including a memory bomb), policy errors that never contain the password |
| `totp_test.go` | `TestMatchStepAllowsOneStepOfSkew`, `TestSealerBindsTheSecretToItsUser`, `TestLoadOrCreateKey`, `TestNewTOTPKeyRebuildsAStoredSecret` | +-1 step, nothing else; secrets sealed per user id and refused under another key or tampered; `secret.key` 0600, 32 bytes, refused when loose |
| `lockout_test.go` | `TestLockoutPerAddress`, `TestFailuresOutsideTheWindowAreForgotten`, `TestLockoutPerUsernameAcrossAddresses`, `TestLockoutStaysBounded` | 5 per address per 15 min, 20 per username per hour across addresses, bounded memory |
| `auth_test.go` | `TestSignInWithEnrolment`, `TestSecondFactorAndReplay`, `TestTheSecondFactorWindowIsFiveMinutes` | the two-step sign-in, enrolment, a reused code refused, the 5 min window |
| | `TestLoginRefusals`, `TestLoginLocksOutAfterFiveFailures`, `TestLoginUpgradesAnOldHash` | one error for unknown, wrong and disabled; lockout even with the right password; hash upgrade on sign-in |
| | `TestSessionExpiry`, `TestAccountChangesEndSessions`, `TestLogout` | 12 h idle, 7 days absolute; password change and TOTP reset end sessions; audit without secrets |
| | `TestAccountManagementValidates`, `TestCookieAndCSRF` | usernames and policy; the `__Host-` cookie's attributes; CSRF by header or form field only |
| | `TestEnrolmentReusesItsSecretAndPeekDoesNotSlide`, `TestChangePassword` | a reloaded enrolment shows the same secret; background requests do not extend a session; a password change checks the current one and ends every session |
| | `TestAdminsAndGrants` | amendment A49: a session carries its user's role and grants, read afresh (a demoted admin granted one mesh manages it alone at the next request); a second user is no admin unless asked; the last admin is neither demoted nor disabled; grants of no mesh, no user or a bad name refused; a second revoke changes nothing; grants audited in their mesh, roles as the control plane's; on an empty control plane the first user is an admin, and one asked for a mesh is refused and not added; a later user added for a mesh manages it alone, one for no such mesh is not added; an admin for one mesh and a bad mesh name refused |
| `setup_test.go` | `TestFirstAdmin`, `TestFirstAdminAfterTheCLI` | amendment A52: a code only while no admin exists, a new one per call; an earlier code, a malformed one, a bad username or password store no one; 5 wrong codes lock that address (the right code included), not another; the right code makes an admin audited by `setup` and a session waiting for enrolment; then the code is gone and none is made; an admin made by `meshctl user add` meanwhile turns the logged code away |
| `clientip_test.go` | `TestRateLimiter`, `TestClientIP` | the join limiter; X-Forwarded-For believed only from trusted proxies (right-most untrusted hop) |

## `internal/server/ui`

Tests drive the real handler on a fresh store, a fake clock and cheap argon2 parameters, signing
in through the UI itself (password, then TOTP enrolment).

| Test | Pins |
| --- | --- |
| `TestCopyButtonsHaveTargets` | static/copy.js puts a Copy button on every `<pre>`, the join token and each element of class `copy`; the join page's token, commands and samples, the authenticator's key, a phone's profile and a node's addresses and network values are such elements |
| `TestEveryResponseCarriesTheSecurityHeaders` | CSP, `X-Frame-Options`, `nosniff` on pages, static files (`forms.js`, `copy.js`, `favicon.svg`) and 404s |
| `TestFavicon` | both web UIs show one icon: static/favicon.svg is the local UI's file byte for byte, plain ASCII, with no script, event handler or link; served as SVG and linked from the layout |
| `TestSignInFlow`, `TestBadSignInsAreRefusedAndThrottled`, `TestEnrolmentQRCodeIsAPNG`, `TestWrongEnrolmentCodeKeepsTheSecret` | enrolment at the first sign-in, the code step afterwards (wrong code, missing CSRF, right code), no second enrolment or QR for an enrolled account, lockout after five failures, the QR as a same-origin PNG, a wrong enrolment code showing the same secret |
| `TestFirstAdminFromTheWeb` | amendment A52: the sign-in page links `/setup` while there is no admin; another origin, differing passwords, a wrong or malformed code are refused and store no one; the logged code leads to the enrolment page and the log says so; afterwards `/setup` redirects to the sign-in and the link is gone |
| `TestFormsShowWhatApplies` | every `data-show` condition (static/forms.js) names a field of its own form and values that field offers, on the add-node, node (hub, spoke, container), users and DNS forms |
| `TestPagesNeedAFullSession` | redirects and 401s without a session; htmx refreshes get `HX-Redirect`; a pending session reaches no page |
| `TestChangesNeedOriginAndCSRF` | missing or wrong CSRF token, another origin, no Origin: refused, and nothing written |
| `TestTokenForARunningNode` | amendment A50: a token for a node seen within five minutes asks first and changes nothing; confirmed, it cuts the node off and says so |
| `TestEnrollmentShowsSamples` | amendment A53: the page after adding a node or giving it a token shows, filled with its values and token, compose and Swarm on the host network for a client node, the mesh network, compose and Swarm for a container-mode node, and Docker Desktop's network and compose; the `--data` hint under the install command; under "Or in a container", a note for a hub node on its host's network and no sample; nothing for a phone |
| `TestNodeLifecycle` | add (token shown once with the install commands and reinstall.sh's and reinstall.ps1's rejoin, form kept on errors), edit, disable, enable, new token, remove with confirmation, audited as `user:admin`; a refused second copy named on the node page (amendment A50); a hub's TCP fallback port on, refused when not a number, and off (A57) |
| `TestEditSpoke` | a spoke's hub, exit and keepalive edit; the hub and exit choices offered; refused edits (400/404) change nothing; a new mesh IP from the form with its note, a taken one refused; an empty keepalive following the mesh's again (A59); no token for a disabled node; the computed config on a hub's page |
| `TestDNSPage` | the zone with automatic names and the upstreams; a custom record added and removed; a record named like a node (409) and a refusal without CSRF (403) changing nothing |
| `TestFirewallPages` (`firewall_test.go`) | the mesh firewall built one item at a time (amendment A43): a group, a service and an address object, a zone, a policy at position 1, moved, renamed; the zone's outbound rules and addresses; a reachability check and the zone matrix; refusals that keep the form -- an item still named elsewhere (409), a bad action, position or address (400), a dangling member (409), an unknown kind, a missing policy or zone (404), a service checked without a port -- and a removal without CSRF (403); a schedule (amendment A44): the time zone set on the page, a policy with days and a window across midnight shown as not in force now, ticked on its edit page, a check at a time inside the window and one now naming it, a bad time and a bad zone refused (400), the zone back to the server's; then everything removed in order |
| `TestNodeGroupsOnPages` | a node's groups from the add form and on its page; changed by the edit form; a bad group name refused (400) |
| `TestContainerModePages` | a container-mode node from the add form: its page names the mode and subnet, lists its container network's values (the network, the range, the agent's address; amendment A48), offers no exit and no compose file; a host-mode node's page lists its bridge, its gateway as resolver and the hubs for a Swarm service; a host-mode node's edit form puts its containers on the mesh and takes them off; a container-mode phone is refused; the DNS page lists no names, then box's reported names with how one resolves (`web.mesh`, `web.box.mesh`) and why another is not published |
| `TestDualStackPages` | the IPv6 side (M8): no family field before the mesh has IPv6; the Settings form sets the prefix (a /40 refused, the count of addressed nodes in the flash) and gives it up (refused while an IPv6-only record would fall outside); an IPv6-only spoke from the add form, an IPv6 outside the mesh refused with the form kept; the node page's IPv6 rows and form; dual, a moved IPv6 address with its note, and IPv4 only (dropping the IPv6 fields the form still carries); a hub's IPv6 endpoint (an IPv4 one refused); an IPv6 DNS record and an IPv6 upstream |
| `TestSpokeRunsInAContainer` | a spoke's page says how it runs in a container and points at docs/containers.md (a hub's does not); there is no compose file to download (amendment A48) |
| `TestMeshPages` (`meshes_test.go`) | amendment A49: `/` and `/m/<mesh>` open the mesh's dashboard, a bad mesh name is 400; one mesh: the bar names it, no switcher, its links under `/m/default/`; the Meshes page adds a mesh (its links), refuses one on another mesh's zone keeping the form; two meshes: the switcher marks the current one, each mesh's pages show only its nodes, a node added on the lab's page goes to the lab, the first mesh's node is 404 there, an unknown mesh is 404; rename, a rename onto a taken name, a mesh with a node kept, its node removed (back to its Nodes page), then the mesh |
| `TestHomeWithoutMeshes` | an admin on a control plane with no mesh is sent to the Meshes page |
| `TestAccessByGrant` | amendment A49: a user who is not an admin is sent to ask one while they have no mesh, then manages only the granted mesh: every other mesh page is the same 404, no switcher, no Meshes or Users link, those pages 403, their audit log without the control plane's entries (an admin's has them); the Users page adds users, admins and users for one mesh (not both), grants (no mesh: 404), makes and unmakes admins (not one's own role) and revokes
| `TestStoreFailuresAreLoggedNotShown` | with the mesh store failing (`faultyDB`, which lets a mesh page's lookup of its mesh through so the failure reaches the page), every page and change answers 500 without the cause, the cause reaches the log, and nothing is written; `/`, the Meshes page and a mesh page whose lookup fails too |
| `TestRollbackThatAddsNodesNeedsConfirmation` | the version diff, the confirmation for a membership change, the new version, an unknown version (404), a rollback to the current version changing nothing |
| `TestSettings`, `TestUsersAndAccount`, `TestDashboardFragmentAndExport` | validation of every setting (CIDR only while empty), user management (not on yourself), password change ending the session, the refresh fragment, the export download; the DNS zone shown, refused when it ends in local, and a new one renaming the DNS page's names; extra domains saved sorted and shown on the DNS page, a bad one and the server's own domain refused (400), one inside the zone refused by the plan (409), kept by a form without the field and cleared by an empty one; the mesh's keepalive saved and shown, 0 or text refused (400); the mesh's UDP retry shown (30), 0 saved, text or 1441 refused (A60) |
| `TestHTMXIsPinned`, `TestTemplatesHaveNoInlineScriptOrStyle` | the vendored htmx's sha256; no inline script, style or event handler in any template; no static directory listing or path escape |
| `TestPageGoldens` | `testdata/{login,dashboard,node,version,firewall}.golden.html` for fixed data, the node's DNS state included, nodes and peers `alive` or last seen (A59), a peer on the TCP fallback tagged `TCP` with the hub's Connection row and Via column (A57), the mesh pages' links under `/m/default` and the switcher of two meshes (`./scripts/dev.sh regen` creates and updates them) |
| `TestTCPFallbackShowsOnThePeers`, `TestConnection` | amendment A57: from both ends' reports of a link on the TCP fallback, the dashboard's chips at both ends carry the `TCP` tag and no state speaks of it; the spoke's page says `TCP fallback to vps-1: WireGuard over UDP is blocked on its network`, the hub's `UDP; over its TCP fallback: nas`, each peer row says `TCP fallback` in Via with its endpoint without `/tcp`; the Connection wording: nothing without a report, `UDP`, a list `a, b and c` |
| `TestEveryPageRenders`, `TestHelpers` | every template renders; byte sizes, the origin check, and times in the server's time zone (UTC, SGT) (the dashboard colours are `api`'s `TestDashboardHealth`) |
| `TestPhonePage`, `TestQRCode` (`phone_test.go`) | a phone added from the nodes page (no token, no compose, no peers table, no exit setting); its via-exit profile shown once as an inline SVG QR code and text, `no-store`, the private key never in the log; a hub that is no exit (409) refused on the page; a hub change marks the profile out of date; audited `phone.profile` as `user:admin`. The QR path draws exactly the library's dark modules with a 4-module quiet zone, and a too-long profile's error does not quote it |

## `internal/server/versions`

`TestCompareEqualSnapshotsIsEmpty`, `TestCompareListsEveryKindOfChange`,
`TestARenameIsAChangeNotAReplacement`: added, removed and changed nodes by field (keys as
fingerprints), settings, DNS records and the mesh firewall (each group, object, zone and policy,
a policy with its place and schedule, the schedules' zone); nodes are matched by id. `TestCompareSeesThroughTheMigration`: a
snapshot from before the mesh firewall compares by the policies its rules became. `TestCompareShowsAKeepalive`
(A59): a node's own keepalive reads as its number, one following the mesh's as `default`.

## `internal/server/phone`

| Test | Covers |
| --- | --- |
| `TestNewKey` | a phone's key pair from 32 bytes of randomness, clamped as wg(8) does, the public half its X25519 |
| `TestProfiles` | `testdata/mesh-only.golden.conf` and `via-exit.golden.conf`: the profile in wg-quick's format, the full tunnel only in the exit's peer and never in the computed config |
| `TestDualStackProfile` | M8, `testdata/dual.golden.conf`: both addresses and both of the hub's resolvers; an IPv6-only phone asks its hub over IPv6, never over IPv4 |
| `TestRenderRefuses` | a spoke's config, an injected endpoint, a key that is not one, no resolver, a resolver of a family the phone has no address of, an exit that is no choice; no error carries the private key |
| `TestHub` | the peer carrying the mesh CIDR, not a hub's container /24 listed first, or the IPv6 prefix for an IPv6-only phone; a config with none |

## `internal/server/api`

Tests run the real handlers on a fresh store with `testfix.Clock`. `countingDB` wraps the store
and counts transactions, so a refusal can be shown to happen before any database access; its
`fail` makes one numbered transaction fail as a broken disk would.

| File | Test | Pins |
| --- | --- | --- |
| `api_test.go` | `TestSignedRequestRejections` | unsigned, malformed nonce, 61 s skew (with `server_time`), oversized body: refused with zero transactions; unknown node, wrong key, query tampered after signing, disabled, not joined: refused; no version written, no stream opened |
| | `TestReplayIsRefusedBeforeTheDatabase` | a repeated signed request is `replay` with zero transactions |
| | `TestJoinEnrollsAndConsumesTheToken` | keys and endpoint registered, the other hubs get an event, the token works once |
| | `TestJoinRefusesHostileInputUpFront` | metacharacters, newlines, quotes, bad keys and endpoints, unknown fields: 400, zero transactions, the token never echoed, and the token still works |
| | `TestRefusedJoinKeepsTheToken` | disabled node, name mismatch, a key another node owns: refused and rolled back |
| | `TestJoinIsRateLimitedPerClient`, `TestPickEndpoint` | 10 joins per IP per minute; amendment A17's endpoint order |
| | `TestConfigAnswers304ForTheAppliedHash` | the served config matches the reconciled hash; `If-None-Match` gives 304 |
| `trust_test.go` | `TestAnswersAreSigned`, `TestTokenCutsTheNodeOff` | amendment A50: a config and a mesh view signed for the node and the request, the join answer carrying the key, neither served without one; a token for a running node notes how recently it was seen, un-enrolls it, clears its keys and takes it out of its peers' configs; its old agent's next request is a signed 403 `replaced`; a join with the cut-off key is refused and keeps the token, one with fresh keys enrolls, and the old key stays `replaced`; a node that never joined has nothing to cut off |
| | `TestEventsStreamPushesChanges` | the stream opens with the current version, pushes a change, and a second stream ends the first |
| | `TestStatusRecordsTheHeartbeat`, `TestStatusRefusesAnInvalidReport` | heartbeat storage, unknown peers skipped, a peer's `rx_age` stored as a time on the control plane's clock and shown by `node show` as an age again (A59), its `transport` stored and shown (`/tcp`, A57), a rollback audited once per distinct rollback; invalid reports (a negative `rx_age`, a `transport` of `udp` too) change nothing |
| | `TestMeshViewCarriesNoSecrets` | any joined node reads every node as the dashboard shows it (vps-1 in sync and alive after its heartbeat, the NAS never heard from, the phone seen through vps-1's handshake); no key, endpoint, hostname, observed address or error text in the answer; unsigned: 401 before any transaction |
| | `TestPrefsChangeTheNodesOwnSettings` | a spoke's exit, keepalive and a hub's MTU through the reconciler, audited as `node:<id>`; no version for no change; a hub's exit or keepalive, a non-exit-capable or unknown exit, a metacharacter, an empty or foreign-field request: refused with the right code and nothing changed |
| | `TestHealth`, `TestHealthFailsWithoutTheDatabase` | `/healthz`, security headers, 405 for other methods; a dead database is a 500 that leaks nothing |
| | `TestJoinRefusesAPhone` | phones cannot join with an agent, and the refusal keeps the token |
| | `TestStoreFailuresAreInternalErrors`, `TestEventsEndAtAFailedSend` | a store failure at each step of config, events, status (its host families too), prefs, mesh and join (finding its token's mesh, reading the node back) is a 500 that leaks nothing; an event stream ends at the first send that fails (retry hint, current version, keepalive) |
| `admin_test.go` | `TestAdminAddIssuesAToken` | allocation, token and commands in the answer (install.sh, install.ps1, reinstall.sh's and reinstall.ps1's rejoin for a host that has the mesh, amendment A55, and `agent join`), audited without the token; role `server` adds a hub (amendment A58) |
| | `TestAdminKeepalive` | amendment A59: the mesh's keepalive on a hub's hub and spoke peers and on a spoke's hub peers, a new one reaching all three, a spoke's own and `keepalive_default` back to the mesh's; a hub's own or default, a hub added with one, both fields and a mesh keepalive of 0 refused (400) |
| | `TestAdminUDPRetry` | amendment A60: no `udp_retry` while no hub offers a TCP fallback; once vps-1 does, the nas's config carries the mesh's (30, then 5), vps-2's none, and 0 leaves it out; `mesh show` says each; -1 and 1441 refused (400) |
| | `TestAdminAddRefusesBadInput`, `TestAdminPlanErrorsChangeNothing` | every refusal is a 4xx; a change that breaks the plan writes nothing |
| | `TestAdminSetDisableEnableRemove`, `TestAdminTokenAndShow` | each write; disable closes the node's stream and drops it from peers; a token leaves the node without a config until it joins |
| | `TestAdminClientOverTheSocket` | `AdminClient` against the handler on a real Unix socket, including error codes and the IPv6 prefix |
| | `TestContainerNetworksNeedRoom`, `TestAdminContainerMode` | container networks over the admin API: the lowest free /24 for a container-mode node and for a host-mode one on request, the refusals (no endpoint, an exit, a phone, an unknown mode, turning container mode's off), and the values `node show` gives (amendment A48): container mode with the agent's address, host mode on the agent's bridge, the hubs as a Swarm service's resolvers, a container-mode hub's published port from its endpoint, none without one, nothing for a node without containers |
| | `TestMoveMeshIP` | a new mesh IP (amendment A41): every peer and the DNS name follow in a new version; the notes name a firewall policy holding the old address, a hub's Swarm advertise address, a phone's profile; the same address changes nothing; a taken, outside, broadcast or malformed address is 400, one inside a container subnet 409, and nothing moves |
| `ipv6_test.go` | `TestULAPrefix`, `TestSetIPv6` | the mesh's IPv6 prefix (M8, amendment A46): a random unique local /64 (a broken random source named); bad prefixes refused before the database; a prefix addresses every node its family allows in its role's block (an IPv4-only one not), `auto` keeps it, another is refused while addresses hold it; `off` refused while a node is IPv6 only, then every address freed; `auto` on a mesh without one draws a fresh /64; each change audited `ipv6.set` |
| | `TestDualStackNodes` | node add and set with families (M8): nothing IPv6 before a prefix; bad families, addresses, endpoints and containers6 combinations refused before the database; taken, outside, container-part and prefix-own IPv6 addresses refused; an IPv6-only hub; dual, IPv4-only, IPv6-only and fixed nodes, a hub's IPv6 endpoint, containers with IPv6; family changes allocating and freeing addresses (a container network blocks IPv6 only); IPv6 moves with their note, an IPv4-only node refused; endpoint6 set and cleared; containers6 needing a container network and an IPv6 address, dropped with the containers |
| | `TestIPv6DNSRecords` | IPv6-only and dual fixed records (M8): refused before the database when malformed or beside a node, by the plan outside the prefix; the DNS view carries each name's IPv6 and the records reach every hub's config |
| | `TestContainerNetworksWithIPv6` | M8: a container network's values carry the containers' IPv6 /112 beside the /24 (the agent at ::2 in container mode, the bridge in host mode); a network without it has none |
| | `TestPickEndpoint6`, `TestJoinTakesAnIPv6Endpoint` | a hub's IPv6 endpoint (M8): `--endpoint6`, the detected global IPv6, the operator's, a global source address (unique local, link-local and IPv4 ones refused); the join answer's `mesh_ip6`; an IPv4-only hub keeps none |
| | `TestReportedHostFamilies` | the families a host can use (M8): a change goes through the reconciler as `node.families` (new version, audited once per change), the peers stop routing the family the host cannot use and start again when it can, `node show` names it with a warning; the same report changes nothing; an unknown family is refused |
| | `TestDefaultIPv6` | M8: a mesh whose IPv6 was never chosen gets a random unique local /64 for its nodes at the server's start, audited, as `system`; one with a prefix keeps it; given up, `mesh_cidr6` holds `off` and a start leaves it; a store failure reported |
| | `TestCustomDNSRecords` (`records_test.go`) | an alias and a fixed record reach every config; an alias of a node not on the mesh changes no config but shows as not live; the DNS page's rows; bad names, both or neither target, a bad IP: 400 before any transaction; a duplicate, a node's name, an IP outside the mesh (409) and an unknown node (404) write nothing; removal; audited `dns.add`/`dns.rm`; a name given with the zone is refused (409) |
| `segment_test.go` | `TestSegmentView` | the mesh firewall of a new mesh (`allow-all` and the system rules), then each zone's addresses and its inbound and outbound rules |
| | `TestSetSegment` | the document replaced whole: a new version, audited, every hub's policy (a spoke has none); a bad value refused before the database (400), a dangling reference refused by the plan (409), a group of strangers (400), none written; the same document again changes no config |
| | `TestEditSegment` | the web UI's edits: groups, objects, a zone and a policy at position 1; renames that follow into every reference; moves and bad positions; a zone still named refused (409), then everything removed in order; unknown kinds (400) and missing items (404); audited |
| | `TestReach`, `TestMatrix` | one flow's verdict by node or address, with the deciding rule (system, policy, none, not mesh traffic); a service without one port and an unknown node refused before the database; the zone matrix's allow and partial cells |
| | `TestReachDualStack` | M8: two dual nodes meet over IPv4, an IPv6-only one over IPv6, an IPv6 literal is an end; an IPv4-only and an IPv6-only node have no family in common and are refused |
| | `TestScheduledPolicies` | a schedule and its zone reach every hub's policy, days in the week's order; the check judges now or the time asked (and names the scheduled rules not in force), the view and the matrix the clock's time; a bad time refused before the database, a bad zone written nowhere; without a zone in the document the server's, then UTC; audited `segmentation.timezone` (amendment A44) |
| | `TestNodeGroups`, `TestMoveMeshIPNotesTheFirewall` | groups at add and set, sorted, in the node list; bad names and duplicates refused before the database; a node a zone names cannot be removed until it is out of the zone; a mesh IP move names the zone that held the old address |
| | `TestSegmentAdminRoutes` | `GET`, `PUT` and `/check` (with `at`) of `/admin/v1/segmentation` over the admin handler; a bad document is 400 `bad_request` |
| | `TestAdminErrorCodes`, `TestAdminSetClearsReferences` | every refusal of every admin write (404, 400, 409) leaves state untouched, a phone's profile included (a hub, a bad, unknown or non-exit exit, an unknown field); clearing an endpoint warns |
| | `TestAdminTCPFallbackPort` | amendment A57: a hub's `tcp_port` set and added reaches its config (`interface.tcp_port`) and firewall (a public `tcp` rule), and 0 takes both away; a spoke's or an out-of-range port is among `TestAdminErrorCodes`' refusals |
| `phone_test.go` | `TestPhoneProfile` | a phone added without a token; a mesh-only profile whose private key matches the public key all three hubs peer with, the hub's resolver as DNS; a via-exit profile replaces the key and adds `0.0.0.0/0, ::/0` to the exit's peer; no audit row carries a private key; a hub change marks the profile out of date; the hubs' reported handshake in `node list` and `node show` |
| | `TestPhoneProfileNeedsAServer` | without a joined hub with an endpoint: 409, the phone keeps no key and nothing is audited |
| `health_test.go` | `TestDashboardHealth` | the dashboard colour and label the web UI and the mesh view share: disabled, not joined, no heartbeat yet, `dead` (amendment A59: not alive), a rollback, degraded, applying, two hubs that do not hear each other (after applying), a spoke over the TCP fallback in sync (A57: State says nothing of it); a phone by its profile and whether a hub hears it (`not heard from yet`, `idle`, `tunnel on`); a phone is seen through its hubs; a hub relay failover judged down says since when, in the server's time zone; two nodes of one mesh on one machine a named warning (amendment A53); `SeenLabel`: `alive`, `never`, `last seen 1m30s ago`, a clock ahead of the report 0s |
| `liveness_test.go` | `TestPeerAlive`, `TestLiveness` | amendment A59: a peer alive within two of its keepalives less a second (38 s yes, 39 s no; a peer without one on the heartbeats; a dead node's report and a handshake alone say nothing); the node list and page: hubs alive by their heartbeat, a phone alive while an alive hub hears it, `vps-1 and vps-3 do not reach each other` and `vps-2 hears nothing from vps-3` on the hubs concerned, each peer of vps-1's report alive or last seen; a hub whose report has handshakes alone judges no one; the NAS's report of two hubs on the TCP fallback is its `over_tcp`, sorted, and its detail's peer shows `/tcp` (`Where`), while a hub's report of a spoke on it names no hub (A57); 40 s later everything is dead and no pair warns |
| `reconcile_test.go` | `TestReconcilerVersionsOnlyRealChanges` | a no-op writes no version; a change notifies exactly the nodes whose config changed; the snapshot is stored (amendment A16) |
| | `TestReconcilerRollsBackAFailedMutation`, `TestPlanErrorListsTheProblems`, `TestLoadInputRefusesBrokenSettings` | rollback, the 409 mapping, broken settings (`keepalive` or `udp_retry` not a number among them) |
| | `TestRollbackIsANewVersion` | restoring version N writes a new version recording N, notifies the changed nodes, writes nothing when the state already matches, 404 for an unknown N |
| `guard_test.go` | `TestReplayCache`, `TestReplayCacheRefusesWhenFullOfLiveEntries` | the replay window, refusing rather than evicting |
| `hub_test.go` | `TestHubLatestWins`, `TestHubReplacesKicksAndCloses`, `TestHubNudgesEveryStream`, `TestHubDeliversChallenges` | latest-wins delivery; one stream per node; kick and shutdown; a mesh nudge reaches every stream of its mesh and no other, and nudges collapse into one; a challenge reaches its node's stream, latest wins (amendment A50) |
| `session_test.go` | `TestTickets`, `TestHelloIsGranted`, `TestDuplicateIsRefused`, `TestSessionLapses`, `TestStaleAnswerAsksAgain`, `TestForeignAndPinning`, `TestChallengeNonce`, `TestStreamCarriesChallenges`, `TestSessionCallFailures`, `TestUnansweredHolderLapses`, `TestJoinNamesItsMesh` | amendment A50, sessions: every answer carries the next ticket, a handler's 400 too; the previous ticket is taken once more after a lost answer; a replaced, an old or no ticket and another session are 409 `session`; the event stream takes the current or previous ticket and moves neither; a hello with no live holder is granted (a session that works, audited), malformed hellos refused; a copy's hello while the holder is alive waits (Retry-After 5, unsigned), the holder is challenged on its stream and its next answer with the same nonce, a wrong nonce is ignored, and once it answers the copy is a signed `duplicate`, recorded, audited, shown by `node show` and the dashboard; no answer within the window, a goodbye or a silent holder lets the copy in and the old holder is sent to hello; an answer older than the window asks again; another machine is a signed `foreign`, recorded and audited; a join pins its machine and leaves no session, a token ends the session; the challenge nonce is stable and per session and challenge; the event stream opens with an open challenge and carries one sent again; no session, another session, an unsigned hello, alive or bye, a malformed alive and a keyless hello refused, and a store failure in hello, alive, bye or the stream is a 500 without the cause; a replaced key's failing audit leaves the answer; a holder that keeps sending but never answers lapses when the window from the challenge is over (audited as a lapse), with a window of the server's own; a join that names another mesh is refused before its token is used, a malformed mesh name refused (amendment A51) |
| `meshes_test.go` | `TestSoleMesh`, `TestMeshesAreApartOnTheAgentAPI`, `TestNodesServiceInAMesh` | amendment A49: a request naming no mesh works on the only one, is refused with two (400, the names, `--mesh`) and with none (404), and a change without a mesh is an error; a node of a second mesh with a first-mesh node's name joins through its token's mesh (the answer names the mesh, its uuid and slot), gets a config (with the mesh's slot) and a mesh view of its mesh only, versioned from v1 there and audited there, and the first mesh's nodes get no event and no peer; the slot's default port (51821) and container network names (`meshctl-mesh1`, `meshctl1`); the service's `Tx`, `Apply` and `Rollback` (the web UI's) work in its mesh and leave the other's settings alone, and refuse to guess between two |
| | `TestMeshAdmin` | a mesh added with the defaults (next slot, next free /16, its name as the zone, a unique local /64, the first mesh's resolvers and MTU, the allow-all policy, `mesh.add` in its own audit) or given values (IPv6 off); a bad name, a zone ending in local, a /8, a /32 or an IPv4 prefix refused before the database; a taken name, an overlapping network, a zone another mesh has or one inside another's, the same IPv6 prefix refused as conflicts; listed; renamed (uuid and slot kept, the old name gone) and its zone and default hub changed as a config version; every bad set (nothing, bad names, unknown or taken, a taken or nested zone or domain, a network with nodes or overlapping, MTU, resolvers, zone, the server's domain, a hub that is not this mesh's server) refused with its status; a mesh with a node kept, then removed as the control plane's `mesh.rm` |
| | `TestMeshesStayApart` | the reconciler refuses a mesh moved onto another's IPv6 prefix; nothing changes |
| | `TestSetSettings` | the Settings page's write changes its mesh's zone as a config version, refuses a bad MTU before the database, and with two meshes asks for one |
| | `TestAdminRoutesNameTheirMesh` | `?mesh=` picks the mesh of the node and firewall routes; an unknown mesh is 404 naming `meshctl mesh list`, a bad name 400 before any transaction; the admin client with two meshes asks for `--mesh`, and `In` names the mesh (on a path with a query too); its mesh calls add, list, rename, show and remove, and a mesh with a node stays |
| `failover_test.go` | `TestJudgeHubs`, `TestFailoverMovesRelays`, `TestFailoverRun` | relay failover (amendment A40): a hub is down only when its heartbeat AND what the nodes hear from it are stale (never heard of counts; silence before the server started does not), back after a steady heartbeat of 2.5 times the threshold; vps-1's agent silent while vps-2 still receives from it (A59) moves nothing; vps-1 silent and unheard moves the NAS <-> laptop pair to vps-2 in a new version audited `relay.failover`, the node list shows it down and warns, a second check changes nothing, healthy-since is recorded without a version, and after 5 minutes the pair returns (`relay.restore`); a disabled hub loses its state; a failing store is an error; `Run` judges on its own and does nothing with the threshold 0; `Check` alone takes the wall clock |
| `names_test.go` | `TestContainerAddr`, `TestPublishNames` | a container's address is in the node's /24 and not .0, .1, .2 or .255, or (M8) in its /112 and not ::0, ::1 or ::2, never in the other family's network; why not, an IPv6 address of a node without the containers' IPv6 included; what is published (amendment A38): one label in the zone (`web.mesh` is `web`), once per node and address, by name, node and address; a node's name, a custom record's, the zone's and the server URL's host refused, as are dotted names outside an extra domain, an extra domain itself, an address the node's network no longer holds and a disabled node's names; a name inside an extra domain published as it is (amendment A39); what each published name resolves as |
| | `TestCheckServerDomains` | an extra domain may not hold the server URL's host (any case, any port); a server known by its address has none |
| | `TestNamesEndpoint`, `TestNamesEndpointWithIPv6`, `TestNamesEndpointRefuses` | `PUT names` stores what is in the node's network and drops the rest with the reason, says what is not published, nudges every stream only when something changed; the mesh view and the DNS page show them; an empty report clears them; IPv6 addresses on the /112 kept and published beside the IPv4 ones, one off it dropped with why (M8); a node without a container network (409), a malformed name (400) and an unsigned request (401, no transaction) store nothing |
| `downloads_test.go` | `TestDownloadsServeOnlyAllowlistedNames`, `TestInstallScriptPinsTheChecksums`, `TestInstallPS1PinsTheChecksum`, `TestInstallScriptFailsWithoutChecksums` | the download allowlist; install.sh, reinstall.sh and uninstall.sh (amendment A55) carry origin, version, both checksums and the unit, install.ps1, reinstall.ps1 and uninstall.ps1 origin, version and the Windows checksum (amendments A51, A55); missing checksums or dist dir fail with a reason |
| `docs_test.go` | `TestRoutesAreDocumented` | every public and admin route appears in docs/agent-protocol.md |

## `internal/server` and `internal/server/export`

`server_test.go`: `TestRunServesAndShutsDown` (health, the UI on the same listener, `secret.key`
created, a 0600 admin socket, a second server on the same data dir refused, clean shutdown; Linux
only), `TestRoutesSendTheAPIPathsToTheAPI` (every path the agent API serves, scripts and
downloads included, reaches it on the public listener, the rest the web UI; `/install.ps1` went to
the web UI before amendment A55), `TestRunGivesTheMeshIPv6` (M8: the first start gives the mesh a unique local /64; given up,
it stays IPv4 only across a restart), `TestRunLogsTheSetupCode` (A52: a start without an admin logs a
setup code the setup page takes; a start with an admin logs none), `TestRunRefusesBadConfig`,
`TestListenAdminRefusesALongPath`. `zone_test.go`: `TestServerZone` (the zone the schedules default
to: TZ's name, else where `/etc/localtime` links, else UTC for no link, a link outside a zone
database or to an unknown zone). `import_test.go` (Linux only, flock): `TestImportRestoresAnExport`,
`TestImportRefusesWhileTheServerRuns` (nothing created), `TestImportRefusesInvalidDocumentsUntouched`,
`TestImportIntoANamedMesh` (a missing mesh made with the file's network and zone, taken away again when another
mesh's node ids refuse the import, refused while being made on another mesh's network, then filled),
`TestLockIsExclusive`. `exporter_test.go`: `TestNextExport`, `TestExportOnceSkipsUnchangedAndKeepsFourteen`
(0600 files, no file for an unchanged night, the newest 14 kept), `TestExportOnceWritesEachMesh` (one directory per
mesh, each with its own state), `TestExportOnceFails` (a failing store, a directory that cannot be made),
`TestExporterRunExportsAtNight` (at the export hour the file is written and logged; a failed export is logged and
Run goes on), `TestExporterRunStopsWithItsContext`.
`export_test.go`: `TestExportIsDeterministicAndByName` (same state, same bytes; references by name;
a schedule and its zone; no secrets), `TestReadRoundTripsAndRefusesUnknownShapes`, `TestToSnapshotRoundTrips`,
`TestToSnapshotRefusesHostileDocuments` (every field validated before an import may restore it, the extra domains and the
mesh firewall included), `TestToSnapshotReadsAnOlderExport` (custom rules become policies above `allow-all`, role `server` becomes `hub`),
`TestSegmentationFile` (`meshctl firewall show --yaml` and `apply`: round trip, unknown fields and bad values refused),
`TestDualStackExport` (M8: the IPv6 prefix, addresses, endpoint, families, container /112s, an IPv6-only node without
`mesh_ip`, an IPv6 record and upstream round-trip; each malformed or injected IPv6 value refused).
`TestTCPPortExport` (A57: a hub's `tcp_port` only when set, round-trips, a port out of range refused).
`TestKeepaliveExport` (A59: a spoke's own keepalive and the mesh's round-trip; either out of range or not a number refused).
`TestUDPRetryExport` (A60: the mesh's UDP retry 0, 30 and 1440 round-trip; 1441, -1 and text refused with its name).
`TestImportRestoresAnExport` imports an export made before the mesh firewall: its custom rule becomes a policy.

## `deploy`

| Test | Pins |
| --- | --- |
| `TestUnitPosture` | the template unit's `[Service]` section exactly (`--mesh %i`, `StateDirectory=meshctl/%i`, `ProtectKernelLogs=yes`, `RestartPreventExitStatus=3` included) -- any added, removed or widened setting fails; no line of it ends install.sh's here-document (amendment A51) |
| `TestInstallGolden`, `TestInstallChangesOnlyTheMarkers`, `TestInstallParses`, `TestInstallPS1Parses` | `testdata/install.golden.sh`, `reinstall.golden.sh`, `uninstall.golden.sh`, `install.golden.ps1`, `reinstall.golden.ps1` and `uninstall.golden.ps1` (amendments A51, A55); each script's one marker is its system's shared part (`lib.sh.tmpl`, with the four quoted value markers and the unit's here-document; `lib.ps1.tmpl`, with three); rendering changes only those, the Windows scripts stay ASCII; `sh -n` accepts the three Linux scripts, Windows PowerShell's parser the three Windows ones (Windows runners) |
| `TestInstallRefusesHostileValues` | quotes, paths, `$(...)`, newlines and bad checksums are refused before rendering, by every script that uses the value (the three Linux scripts and the three Windows ones) |
| `TestPS1ScriptsNeverShowTheToken`, `TestPS1ScriptsKeepToTheirBlock`, `TestPS1ScriptsCheckTheirVariables` | amendment A55, the Windows scripts: no double-quoted string names `$token` and no line passes `--token`; each script is one `& { ... }` block with no `exit`, `$global:` or `$script:` (nothing stays in or closes the session that pipes it into iex); piped into iex on Windows runners, each refuses a bad `MESHCTL_MESH`, install.ps1 a missing token, reinstall.ps1 an `MESHCTL_ACTION` outside reinstall/rejoin/fresh (case counts) and uninstall.ps1 an `MESHCTL_YES` other than `yes`, all before its elevation check |
| `TestScriptsCheckTheirArguments`, `TestScriptsReadTheTerminal`, `TestScriptsNeverPrintTheToken` | amendment A55: before its root check each Linux script refuses an argument it does not take (install.sh `--action`, reinstall.sh `--yes`, uninstall.sh `--token`), a bad `--mesh` or `--action`, and install.sh a missing token; what it takes reaches the root check on runners that are not root. Every `read` takes `/dev/tty` (the script arrives on stdin), and no `die`, `echo` or `printf` prints the token |
| `TestScriptsNeverRunInstall` | no Linux script runs `install`: files are placed with `cp`, `chmod` and `mv` (`put` in lib.sh.tmpl), since on a Synology NAS the first `install` on PATH can be a package's own program |
| `TestInstallChecksTheDataDir`, `TestInstallDataDropIn` | amendments A54, A55. Before its root check, each Linux script (install.sh, reinstall.sh, uninstall.sh) refuses a `--data` (or `MESHCTL_DATA`) that is not a plain absolute path: `$(...)`, spaces, quotes, `%`, newlines, `.` or `..` parts, `//`, a trailing `/`. It also refuses one under `/home`, `/root`, `/run`, `/tmp` or `/var/lib/meshctl`. On runners that are not root, a plain path reaches the root check, `@` included (`/v2/@apps/meshctl`). On Windows the MSYS sh parses its command line again, so only `MESHCTL_DATA` is checked there. The drop-in sets exactly `RequiresMountsFor` in `[Unit]`, then an empty `StateDirectory`, an empty `ReadWritePaths` and `ReadWritePaths`, an empty `ExecStart` and the unit's command (`--mesh %i`) with `--data` and `--socket /run/meshctl/%i.sock` in `[Service]`, from the checked path only |
| `TestInstallDataRecord` | amendment A56: the record `/etc/meshctl/<mesh>.env` holds exactly one line, `MESHCTL_DATA=<dir>`, and the scripts keep the records in `/etc/meshctl`, where meshctl reads them |
| `TestImageDataDir` | the image's `/data` is 65532:0, mode 0770 (Dockerfile; copied as a child of `/`, since COPY makes a missing destination 0755), so a new volume made from it is writable by the control plane (uid 65532) and by a node (root without `CAP_DAC_OVERRIDE`, through group 0) |
| `TestControlComposePosture`, `TestDevComposePosture` | the exact service keys (no `command`), user, no privileges, no capabilities, read-only root, named volumes only, no widening token anywhere in the file; the control plane's environment exactly (`MESHCTL_MODE=control`, the port, the required origin, the optional variables, `TZ`; amendments A47, A48), `expose` of that port only, the `healthcheck start` check |
| `TestControlStackPosture` | the Swarm stack's exact service keys, user, no capabilities, read-only root, the named volume and a tmpfs only, one replicated task on the node labelled `meshctl.control=true` stopped before the next, the external network, the compose file's environment and healthcheck; no widening token |
| `TestContainerSamples` (`samples_test.go`) | every node sample mounts the host's `/etc/machine-id` read-only (amendment A50), Docker Desktop's the `./machine-id` file beside it; every sample in docs/containers.md (amendment A48) parses: the control plane's, a client node's on the host network and a container-mode agent's compose services (Linux and Docker Desktop), three Swarm services (amendment A53: kernel WireGuard, the two capabilities, read-only, pinned by a label, UDP published in host mode, nothing a stack cannot state), the two Kubernetes Deployments and the three `podman run` lines (counted, so none drops out of the check); each keeps privileged off, every capability dropped, no-new-privileges and a read-only root, uid 65532 for the control plane and 0 for a node; a node adds only NET_ADMIN and NET_BIND_SERVICE, the tun device, the gateway's sysctls, the host network, its data directory and the runtime socket read-only, the control plane none of them; ports on loopback (the control plane) or UDP (a node); no join token written into a sample |
| `TestContainersDocSamples`, `TestNodeSamples`, `TestWindowsSamples`, `TestSampleImage`, `TestSamplesRefuseHostileValues` (`samples_render_test.go`) | amendment A53: docs/containers.md shows every sample kind as `deploy/samples` renders it for its example nodes (`regen` rewrites a stale one); a node gets the samples that fit it (a host-network hub none but its containers' network, a host-network client compose and Swarm, a container-mode node its network, compose and Swarm, then Docker Desktop's network and compose; a hub's port and the containers' IPv6 where they apply), each passing the posture checks; Docker Desktop's network command continues its lines with PowerShell's backtick, its compose file mounts `./machine-id` and its start writes the PC's `MachineGuid` there first; the image is the release (a build that is none says `<release>`); a value off its grammar fails the render and yields no text; a container-mode hub's TCP fallback port is published as is beside its UDP port, and one off its grammar fails the render |

## Agent (`internal/agent/...`)

`internal/agent/agentfake` holds in-memory fakes of the host (`Host` for links, addresses and
WireGuard; `Routes`; `Policy` for exit mode's rules and table routes; `Sysctl`; `Firewall`, which
counts the drift check's `Recheck`; `DNS`, which answers the state a host with or without
systemd-resolved would; `Kernel`, the mesh firewall's table by fingerprint, each call's failure
injectable; `TCPServer` and `TCPClient`, the TCP fallback's two ends without sockets, a tunnel's
socket made up from 127.0.0.1:40001 on, `Lose` ending its connection and `Fail` refusing one,
amendment A57) that apply changes as the kernel would and count every mutation.
Production code must not import it (`TestModuleBoundaries`). Its own tests
(`TestNetHasKernelSemantics`, `TestConfigureHasKernelSemantics`, `TestLinksAddressesAndFailures`, `TestRoutesSysctlAndFirewall`,
`TestPolicyHasKernelSemantics`, `TestDNS`, `TestKernelHoldsOneTable`, `TestTeardownFakes`, `TestTCPFakes` in `tcp_test.go`) pin that fidelity -- append versus
replace of AllowedIPs, removals, copies, EEXIST and ENOENT, and what a teardown removes (amendment A50) -- because every
idempotency test depends on it. `Host.SetFail`
and `Policy.Fail`/`FailOn` inject a failure into one method, also while an agent runs.

| Package | Tests | Pins |
| --- | --- | --- |
| `agent` | `TestContainerNamesAreReported`, `TestContainerNamesNeedAContainerNetwork`, `TestMeshNamesReachTheResolver`, `TestMeshNamesReachTheNeighbourEntries`, `TestProxyLoopAppliesAgain`, `TestOpenRuntime` | container names (amendment A38): reported once the config has a network, again only when they change, a refused report sent with the next change, unpublished names and a failing runtime logged (the same failure once); nothing listed or sent without a network, a failing event stream logged; the mesh view's names reach the resolver from mesh.json, from the server and at once on a `mesh` event, and their IPv6 addresses the bridge's proxy entries after a `mesh` event (M8), each such pass logged, a failed one too; `--runtime-socket` off, a path, auto |
| `names` | `TestOf`, `TestOfWithIPv6`, `TestOfSwarmWithoutAStack`, `TestOfCapsTheNames`, `TestHostAddr` | the names of the containers on the network: compose service, Swarm service without its stack, container name, aliases, hostname and hostname.domainname, each once per address, lower case, by name; the ID defaults, invalid names (a Swarm task's), the gateway's and other networks' addresses left out; with the containers' IPv6 (M8) each name once per address of either family, the IPv6 gateway, an address off the /112 and IPv4 in IPv6 left out; at most 512, with the count left out |
| | `TestList`, `TestListAnotherSlotsNetwork`, `TestListFailures`, `TestWatch`, `TestDetect` | against a fake Docker-compatible API on a unix socket: GET only, the mesh network filter (`meshctl-mesh1` for slot 1, amendment A49), a listed ID that is not one never in a path, a container gone or off the network skipped, its IPv6 address on the network read (M8); a refusal, an oversized or non-JSON answer, a failing inspect and a dead socket name the call; every event line a change, an overlong one an error; the first path that is a socket |
| | `TestHelloAndBye`, `TestCacheOnlyWhereTheDataDirRan`, `TestWaitThenDuplicate`, `TestForeignWipes`, `TestSessionLostSaysHello`, `TestChallengeIsAnswered`, `TestOneAgentPerMeshHere`, `TestStartWithLeftovers` (`session_test.go`) | amendment A50: without a saved session the agent says hello, keeps its session and host.json, and a clean stop says goodbye and marks it released (the next start says hello again); the cache is applied at boot only where the data dir last ran; a copy told to wait touches nothing and asks again, and on a signed duplicate stops with its enrollment and keys, its session gone and refused.json written; a foreign refusal wipes the data dir but the lock and refused.json, and a start with the token it joined with is told to get a new one after a pause; `agent run` then names the refusal; a lost session sends the agent to hello with the tunnel up; a challenge on an answer is answered; a second agent of the mesh in the namespace is refused, and mesh keys do not collide; damaged session and host files and an earlier refusal are named in the log and the agent says hello, a shorter heartbeat from the hello is kept, and while the agent waits a change of its own exit is refused at once |
| | `TestRunStopsOnASignedRefusal`, `TestRunNeedsTheDataDirToItself` | amendment A50: a `replaced` signed for the request ends the run with `ErrRefused`, after the agent took what it brought up from its cache off the host (interface, firewall, DNS), the enrollment kept, and a failing teardown step is logged with `agent reset`; the same unsigned is logged and retried; a data dir another process holds is refused before anything is read or touched |
| | `TestReset` | amendment A50, `agent reset`: refused while the agent runs, then takes its interface, firewall and DNS off the host and keeps the enrollment; a second reset changes nothing; a data dir without a node says to pass `--data`, a malformed one is refused; a damaged cached config is ignored, an unknown backend refused before anything opens, a damaged enrollment reported |
| `agent` | `TestRunExplainsRefusals`, `TestIsPublic` | `node_disabled` and `clock_skew` logged with what to do while the cached config stays up; public-address detection, IPv4 and IPv6 |
| | `TestRunFollowsTheServer`, `TestRunPollsWhenTheStreamIsSilent`, `TestRunBootsFromTheCacheWithoutTheServer`, `TestRunKeepsTheOldConfigWhenANewOneFails`, `TestRunNeedsAnEnrollment`, `TestRunNamesItsSlot` | the run loop against a fake server that verifies every signature: first apply and heartbeat, pushed and polled changes, the cache, boot without the server, a refused config reported and not cached; an agent of slot 2 applies on `wg2`, never `wg0`, its UI by default on 7445 (amendment A49) |
| | `TestJoinOnStart`, `TestTokenFingerprint`, `TestJoinOnStartNeedsAReadableDataDir`, `TestJoinOnStartCannotRemember`, `TestJoinOnStartAsksTheServer` (`startjoin_test.go`) | a container's join at start (amendment A47), every row: the first start joins, a restart with the same token or none does not, a new token joins again; a spent token is remembered and keeps a joined node running, stops a new one, and is not asked about again; no answer, a rate limit or a disabled node is asked again next start, a data dir it cannot write is not (no restart fixes it); the fingerprint is neither the token nor the server's sha256; a damaged enrollment or join.json stops the start before the server is asked; the token never in the log or the error |
| | `TestJoin`, `TestJoinValidatesBeforeCallingTheServer`, `TestMeshAddresses`, `TestCleanHostname`, `TestOneLine` | the join request (with its IPv6 endpoint and detected IPv6), how join names the mesh addresses, enrollment (the mesh, its uuid and slot, and their names; a slot past 63 refused, nothing recorded; amendment A49), the mesh it names (amendment A51; no service installed, the hint to run the agent printed), cache dropped on a node change, the machine id presented and host.json written and no session kept (a host without a machine id sends nothing; amendment A50), fresh keys at every join and the old ones kept by a join refused after the answer (no config key) or under a running agent (amendment A50); status text always passes the server's validation |
| | `TestRunRefusesAnUnusableDataDir`, `TestRunIgnoresDamagedConfigFiles`, `TestRunReportsUnreadablePeerStatus`, `TestReportKeepsToTheServersLimits`, `TestDefaultSocket` | a bad data dir path, a damaged enrollment, missing keys, an unknown `--wg-backend` or an unusable socket stop Run before the host is touched, the socket even with a cached and a pending config (neither applied nor removed, no step asked); a damaged cached or pending config is ignored (the pending one removed, no rollback reported); unreadable peer status is a reported error; a report keeps at most 32 errors; on Windows the pipe is the one of the slot in the data dir's enrollment (`meshctl-agent-2` for slot 2, amendment A49); a mesh's data dir under /var/lib/meshctl has `/run/meshctl/<mesh>.sock` (amendment A51) |
| | `TestReportNamesTheBackend` | the heartbeat names the backend in use; a fake host stands for the kernel unless the test names userspace |
| | `TestDNSOnAndOffStayOnTheNode`, `TestDNSSettingThatCannotBeSaved` | `POST /v1/dns` reaches the DNS step at once, is reported, is kept in `local.json` across a restart and never reaches the server; the resolver stops with the agent; a setting that cannot be saved is a 500 that applies nothing |
| | `TestReportsTheHostFamilies` | the heartbeat names the families the host can use (M8): both, or IPv4 alone on a host without IPv6 |
| | `TestTCPFallbackEnds` | amendment A57: a hub runs the TCP fallback's listening end, a spoke its dialling one; its connections carry the fwmark, and on a host that knows its default route's interface (Windows) are bound to it |
| | `TestScheduleAppliesAtTheEdge` | a hub's scheduled rule comes into the table when its window opens, without a new config (the agent's clock moved within the signatures' skew) |
| | `TestDNSFailureIsReported`, `TestDriftCheckPutsBackWhatChanged` | a failing DNS step degrades the node with its error and the tunnel up; the drift check rebuilds a deleted `wg0` without a new config, after the firewall was asked to look again |
| | `TestPrefsNeedTheServer` | `meshctl exit` with the server down is a 502 naming the call, and exit mode stays off |
| | `TestExitThroughTheLocalAPI` | `POST /v1/prefs` reaches the server signed, the agent fetches the new config without an event, exit mode comes on, the status shows the exit and its choices; a server refusal comes back with its status |
| | `TestMeshViewIsCached`, `TestMeshViewIsRefreshed` | the mesh view fetched at start into `mesh.json`; under 10 s old it is shown without asking again; a new config has it fetched again at once, and a look right after is answered from that fetch; a restarted agent with the server down shows the cached view and the server's reason; refreshed every `MeshEvery` |
| | `TestLogsAreServed` | `GET /v1/logs` reads the ring the agent's log writes to |
| | `TestLocalUIThroughTheAgent`, `TestLocalUIOffOrUnavailable`, `TestRestartNeedsAConfig` | `POST /v1/ui-token`'s link signs a real browser into the UI, whose dashboard shows the node and whose restart drops and re-adds both peers; the status carries the MTU; without a UI, or with its port taken, the agent runs and the link is refused with the reason; a UI address off loopback stops Run before the host is touched when no config is cached (`agent run` refuses it before Run); a restart before any config is refused |
| `agent` (`safeapply_test.go`) | `TestSafeApplyStateMachine` | the state machine on a fake clock: a report sent before the apply does not confirm, the window, a pending config replaced keeps the confirmed one as prev, disarm |
| | `TestSafeApplyConfirmsWhenTheServerAnswers`, `TestSafeApplyRollsBackWithoutAnAnswer`, `TestSafeApplyRecoversAPendingConfigAtBoot`, `TestSpokesDoNotArmSafeApply`, `TestSafeApplyDisarmsWhenTheServerGoesBack`, `TestSafeApplyReportsAFailedRollback` | the runner with a 1 s window on a fake clock: confirm moves the cache; no answer puts the previous config back, reports the rollback and never re-applies the rejected version, while the next version is applied and confirmed; a pending config found at boot is rolled back the same way; spokes cache at once; the server going back to the confirmed config disarms without a rollback; a rollback that fails too is reported as an error with the rollback |
| `apply` | `TestApplyIsIdempotent` | the second apply of the same config changes nothing on the host |
| | `TestDualStack` | M8: both addresses, both families' routes but ::/0, the IPv6 sysctls, idempotent, families reported; on a host without IPv6 the IPv4 side alone (no IPv6 address, route, allowed IP or endpoint, an IPv6-first hub dialled on its IPv4 fallback, no IPv6 sysctl), the hash of the config as sent, the caller's config untouched; an IPv6-only node refused there before the host is touched |
| | `TestTCPFallback`, `TestTCPFallbackStep` | amendment A57: a hub silent on its endpoint and its IPv6 fallback for 39 s each is dialled through a TCP fallback tunnel to its endpoint's address on its `tcp_port` (the device's endpoint the tunnel's socket), kept by a re-apply, kept while it answers, reported with `transport: tcp` and the hub's TCP address; a connection that ends sends it to its endpoint at once and closes the tunnel; silent everywhere it goes round; a tunnel that does not open leaves it on its endpoint with the error; a config without such hubs closes the tunnels; an agent without a TCP client has no such way. `TestUDPRetry` (A60): a hub reached over TCP for 30 minutes is dialled on its endpoint (`(UDP retry)`, the tunnel closed), silent there for 39 s it is on TCP again at once, not on its IPv6 fallback; heard there it stays on UDP, and goes back to TCP once silent; without `udp_retry` it stays on TCP for hours while it hears the hub. The hub's step 12: TLS on the port handed to 127.0.0.1 and its listen port, unchanged on a re-apply, a spoke on it reported at its TCP address, a taken port degraded `tcp`, no `tcp_port` stops it, `Close` closes it, an agent without one degraded |
| | `TestEndpointFailover` | M8, amendment A59: a hub that sends nothing on its endpoint for two of the hubs' 20 s keepalives (39 s, not 38) is dialled on its other-family one, kept there by a re-apply, left while its received bytes change at each heartbeat (a count that fell counts), moved back 39 s after its last packet; a failed move reported and not recorded; no fallback, nothing to move; the node's own longer keepalive (60 s) waits 119 s; a config without `hub_keepalive` waits 3 minutes |
| | `TestForHostWithoutIPv6` (`forhost_test.go`) | the IPv6 side left out of a config on a host without IPv6: the address, a peer's IPv6 allowed IP, an IPv6 endpoint given up for the IPv4 fallback, IPv6 fallbacks, the IPv6 sysctls, the exit's IPv6 masquerade and the containers' IPv6; a host with IPv6 keeps all of it; the caller's config untouched; a hub's `tcp_port` kept with an IPv4 endpoint and gone with an IPv6-only one (A57) |
| | `TestExitModeWithoutIPv6PolicyRouting` | on a kernel with IPv6 but no IPv6 policy routing a spoke without an exit applies cleanly; with one, IPv4 exit rules only and a degraded `exit` step (amendment A45) |
| | `TestExitModeThroughTheHost` (another mesh's exit) | amendment A49: a host whose exit another mesh's adapter holds degrades `exit`, naming its interface |
| | `TestOtherMeshesOnTheHost` | amendment A49: a config for another slot refused before the host is touched; with another slot's exit rules on the host, the exit is degraded naming that slot's interface, the tunnel up and the resolver not in exit mode |
| | `TestScheduledPolicy` | a scheduled rule in the table for the time of the apply, `PolicyNext` its end; applied then, the rule is out and `PolicyNext` the next start; none without a schedule (amendment A44) |
| | `TestMeshFirewallStep` | the mesh firewall (amendment A43): in the kernel when the firewall step runs, left alone when unchanged, replaced (re-judging flows) when changed; a config without a policy removes it after the firewall step, keeps it while that step fails (degraded firewall only), a failed removal degrades `policy`; a refused table stops the apply before the firewall step; a node without a mesh firewall refuses a policy, and one for another mesh is not applied |
| `policy` | `TestCompileGolden` | `testdata/ruleset.golden.txt`: the table of a hub, of one with containers, and of that one on the dual-stack mesh (M8: a rule per family, ICMPv6 ping), in nft's spelling with where each rule comes from |
| | `TestCompileAgreesWithDecide` | for every pair of addresses of one family (hubs, spokes, a phone, containers, the mesh's unassigned, outside; IPv4 and, on the dual-stack mesh, IPv6), protocol and port, forwarded, received and sent, inside a schedule's window and outside it: the table admits exactly what `proto.Matcher.Decide` allows at that time, but for traffic within the node and loopback |
| | `TestCompileSchedules` | a scheduled rule is in the table only inside its window; the fingerprint follows the rules, not the clock; `Next` is the next edge, zero without schedules |
| | `TestCompileMerges` | a rule's addresses and ports merged when the config's overlap, touch or nest; tcp without ports is every port |
| | `TestCompileRefuses`, `TestRulesetText` | a bad mesh, an address outside it for the node, bad entries, services, ports, actions, a schedule without a zone; one rule in nft's spelling, the count and the fingerprint |
| | `TestEnforcer` | `Sync` installs once, leaves the same table alone, replaces a changed or foreign one and deletes the mesh flows' conntrack (not on a first install), removes for nil; a failed read, install or removal says which (another slot's table by its name), a failed conntrack deletion does not fail the step |
| | `TestBuildBatch`, `TestIntervalElems`, `TestIntervalAddrElems`, `TestExprs` (`nft_linux_test.go`) | the netlink batch of the `inet` table (slot 0's `meshctl`, which replaces the legacy `ip` one; slot 3's `meshctl3`, which replaces none): the six chains, the base ones accepting by default; every set added before the rule that looks it up; the fingerprint on the first rule only; interval elements as nft sends them (an end at 0 first, none past the top; 4- and 16-byte address keys), and each match's expressions, the family and the IPv6 header's offsets and ICMPv6 echo included |
| | `TestKernelNeedsPrivilege`, `TestNoKernelOffLinux` | without CAP_NET_ADMIN every kernel call is refused and says so (skipped as root, where it would change the host); off Linux there is no table and one is refused |
| | `TestApplyValidatesBeforeTouchingTheHost`, `TestApplyStopsAtTheFailingStep`, `TestContainersStep`, `TestFirewallFailureOnlyDegrades`, `TestRemovedPeerLeavesDeviceAndRoutes`, `TestStatsNamesKnownPeers` | step order and failure modes; the stats name only known peers, with no `rx_age` at a first sample and 0 once the received bytes change (A59) |
| | `TestContainersStepWithIPv6` | M8: the containers' side answers neighbour discovery for the node's own IPv6 address and every peer's, and from the next apply the mesh view's containers' IPv6 addresses (not its own containers', not IPv4 names; `SetMeshNames` reports a change once); without IPv6 policy routing the step is degraded and DNS still answers on the IPv4 gateway |
| | `TestRestartRenewsEveryPeer` | restart drops both peers and adds them back (two Configure calls, routes untouched) after rechecking the firewall; a missing wg0 is rebuilt, a failed drop is the peers step's error, a foreign wg0 is refused with nothing changed |
| | `TestDNSFailureOnlyDegrades`, `TestDNSFollowsDNSOffAndExitMode`, `TestReassertPutsBackWhatDrifted` | step 11 gets the mesh IP, the config's DNS, exit mode and `dns off`, and only degrades; `Reassert` rechecks the firewall, changes nothing on an unchanged host and rebuilds a deleted interface; `Close` stops the DNS step |
| | `TestExitModeThroughTheHost` | without policy routing, step 6 hands exit mode to a host that does it itself (Windows): on with an exit, off without, nothing on a repeat, a failure fatal |
| | `TestTryStats` | amendment A50: the peers at once, or `ErrBusy` while an apply runs, so a heartbeat never waits behind one |
| | `TestTeardown`, `TestTeardownLeavesAForeignInterface`, `TestTeardownTriesEveryStep`, `TestTeardownThroughTheHost` | amendment A50: after an apply the interface, routes, the mesh firewall's table, firewalld's and the DNS registration go, and a spoke's exit rules; sysctls stay; a second teardown changes nothing; a foreign `wg0` stays with its DNS; a failing firewall and DNS step are both reported by name with the interface still removed, and an interface that cannot be looked at is not touched; a host that does exit mode (Windows) turns it off; a container network's rules and blackhole go |
| | `TestExitModeOnSwitchOff`, `TestExitModeFailureIsFatal` | exit on installs the rules, a switch moves 0.0.0.0/0 between peers without touching them, off removes them, 0.0.0.0/0 never in the main table; a policy failure is fatal; an engine without policy routing refuses exit on |
| `exitmode` | `TestDesiredIsWgQuicksExitRouting`, `TestSyncTurnsExitModeOnAndOff`, `TestSyncReplacesAStaleRuleOfItsOwn`, `TestSyncStopsAtTheFirstFailure`, `TestSyncReportsEachFailure` | the exact rules and routes (IPv4 and IPv6 blackhole), routes before rules on, rules before routes off, idempotent, a stale own rule replaced, exit off on a clean host touches nothing; a failure of each call stops Sync there and counts the changes before it |
| | `TestHolder` | amendment A49: the lowest other slot keeps the exit unless this one holds its own too and is lower; `Taken` names its interface |
| | `TestSlotOf`, `TestOneMeshCarriesTheExit` | amendment A49: every slot's two priorities and no other; slot 1's rules and table; slot 0's exit stays off while slot 1 holds the host's (naming `wg1`), its exit off leaves slot 1's alone; of two holding rules at once the lower slot keeps them and the other removes its own |
| | `TestSyncWithoutIPv6PolicyRouting` | a kernel with IPv6 but no IPv6 policy routing (amendment A45): exit off does nothing, exit on installs the IPv4 rules and route and returns `ErrIPv6Unguarded`, which says how to turn IPv6 off |
| | `TestSyncCarriesIPv6ThroughTheExit` | an exit that carries IPv6 (M8): IPv6 `default dev wg0` in table 51820 instead of the blackhole, replaced in place (one call, never without a route) when the exit changes, both removed with exit off |
| | `TestKernelShapes`, `TestOwnsOnlyItsPriorities`, `TestKernelPolicyWithoutPrivilege` (Linux) | the netlink rule and route each one becomes (protocol 201, inverted fwmark, blackhole; slot 2's priorities and table); every slot's exit rules listed, the container network's not; unprivileged listing works and every change is refused with what it attempted (skipped as root; the kernel path itself is e2e's) |
| `wintun` | `TestInstall`, `TestEnsureWithoutABundle` | the Windows driver is written beside the binary once and only when it matches its pin; one there that matches is kept, a changed one replaced, a bundle that misses its pin refused; a build without the `wintun` tag has nothing bundled and says how to get a binary that has it. The Windows host itself (`wg/userspace_windows.go` with its exit mode, `routes/table_windows.go`, `dns/nrpt_windows.go`) needs an elevated prompt, the bundled DLL and the registry, so it has no unit test: it is checked on a Windows laptop (spec S10) |
| | `TestAdapterGUID` (`adapter_test.go`) | amendment A49: the Windows adapter's GUID per slot, slot 0's unchanged; every slot read back from its GUID; a name that is no slot's refused; another GUID is no slot's |
| `wg` | `TestDiffChangesOnlyWhatDiffers`, `TestDiffLeavesARoamingDialInPeerAlone`, `TestSyncIsIdempotent`, `TestSyncLinkRefusesAForeignInterface`, `TestSyncSurfacesHostFailures`, `TestParseKey`, `TestDesiredFromServerConfig` | the device diff and the interface steps (amendment A18); both families' addresses, added before others go, and a failing add or removal reported (M8) |
| | `TestUAPISetGolden`, `TestParseUAPI`, `TestParseUAPIRejectsMalformedValues` | the userspace backend's text protocol: `testdata/uapi-set.golden.txt` for a change of every kind (an empty change renders nothing); a device's "get" answer read back with peers sorted and a zero handshake kept zero, so a re-apply diffs to nothing; malformed values named by line and key, a key's value never quoted |
| | `TestOpenRefusesUnknownBackends`, `TestUserspaceWithoutADevice` (Linux) | `--wg-backend` takes only auto, kernel and userspace; the userspace host with no device: no interface is ours, reads and writes refused, wireguard-go's log mapped to debug and warn (creating the tun is e2e's) |
| | `TestOpen`, `TestCreateLinkNeedsPrivilege` (Linux) | each backend opens unprivileged and is the one reported (auto: what DetectBackend finds; no /dev/net/tun names the device); without CAP_NET_ADMIN either CreateLink fails with the interface and a hint, leaving no interface or device (skipped as root) |
| | `TestDeleteLink` (Linux) | amendment A50: either backend removing a missing interface does nothing, and `lo` is not ours |
| `dns` | `TestZoneFollowsTheConfig` | another zone in the config answers its own names, refuses the default's, and is the one registered with systemd-resolved and NRPT |
| `dns` | `TestNRPTRules`, `TestNRPTKeysPerSlot`, `TestNRPTServers` | the Windows registration as NRPT rules: `.mesh`, each extra domain, and `.` in exit mode, each under a key with the agent's prefix (a domain's from its name; the pre-A39 zone key is the agent's too, another program's is not), reading back as the same registration; each slot's keys its own, owned by no other slot (amendment A49); a search domain has no rule; the server list round-trips and skips junk |
| `dns` | `TestZoneAnswersExtraDomains` | extra domains (amendment A39): a container's name there answered (case kept, TTL 10 s, not authoritative), NOERROR for another type, every other name there forwarded from a split node too, a domain that is not extra still refused, CHAOS refused; the host registers the zone and the domains |
| `dns` | `TestZoneAnswersContainerNames` | container names (amendment A38): `web.mesh` every node's addresses, rotated, `web.nas.mesh` one node's, TTL 10 s; NODATA for another type; a node's record wins; a container may fill an empty non-terminal; dotted and non-IPv4 names, and another node's, are NXDOMAIN |
| `dns` | `TestZoneAnswers`, `TestNewZoneRejects` | A records (the name's case kept), NODATA for another type and for an empty non-terminal, NXDOMAIN with an SOA, the apex SOA; other zones REFUSED in split mode, forwarded in exit mode and for a `forward_for` phone; another class REFUSED, two questions FORMERR; a section that does not parse; an IPv6-only name without an A record (M8) |
| | `TestZoneAnswersAAAA`, `TestServiceAnswersOverIPv6` | M8: AAAA records beside A ones, both for ANY, NODATA for a family a name has none of, a container's IPv6 name; an IPv4 address as a record's IPv6 one refused; a second listener on the node's IPv6 mesh address (skipped without an IPv6 loopback), both addresses registered, stopped when the node loses IPv6, a bind failure named |
| | `TestServiceAnswersTheContainers`, `TestServiceAnswersAndRegisters` | on a loopback socket against a loopback upstream: the zone over UDP and TCP, REFUSED then forwarded after exit mode came on, SERVFAIL with the upstream gone; the registration (`~mesh`, plus `~.` and default-route in exit mode) set once and left alone on a repeat; `dns off` takes it back and the resolver keeps answering; no DNS section stops both |
| | `TestServiceRevert` | amendment A50, teardown: the resolver stops and this process's registration goes (counted), an earlier process's too (not counted); no registrar or resolved not running is nothing to do; a failing revert says `agent reset` tries again |
| | `TestServiceWithoutAResolverToRegisterWith`, `TestServiceRegistrationFailuresAreReported`, `TestServiceBinding`, `TestSameRegistration` | no registrar or resolved not running: `unavailable` (`off` when turned off) and nothing written; a failing read, set or revert named, with the resolver still answering; a taken port and a foreign address reported before any registration; a resolver that died is started again; registrations compared as sets, `mesh.`/`MESH`/`""`/`.` normalised |
| | `TestClassifyBusErrors`, `TestRegistrarNeedsTheInterface` (Linux) | resolved's absence on the bus is `unavailable`, a refusal names CAP_NET_ADMIN; a missing interface fails Get and Set before anything reaches resolved, and its Revert is nothing to do (amendment A50) |
| `relay` | `TestFrames`, `TestHello`, `TestCertificate` | amendment A57's framing: every WireGuard size (32 bytes up to the largest MTU plus 32) round-trips; an empty, short, oversized or cut-short frame, a hello of another version or half a hello is an error, never a datagram; the hub's certificate is self-signed, names nothing of the mesh and outlives a process |
| | `TestServerCarriesDatagrams`, `TestServerClosesWhatIsNotTheFraming`, `TestServerLimitsConnections`, `TestServerDropsAnIdleSpoke`, `TestServerApply` | the hub on loopback against a UDP socket standing for WireGuard: each connection's datagrams reach WireGuard from a socket of its own and the answers come back, a short answer dropped; `Spokes` maps each socket to its spoke's TCP address until the spoke leaves; a bad hello, no hello within the handshake limit, a short, oversized, empty or cut-short frame and a stream without TLS are closed with nothing reaching WireGuard; past MaxConns a connection is closed at once and a freed slot taken again; a spoke without a frame for Idle is closed; Apply starts, keeps (0 changes), moves (closing its connections), restarts a listener that stopped, stops, and refuses a taken port or a want without WireGuard's port |
| | `TestClientCarriesDatagrams`, `TestClientDialsAgainAfterALoss`, `TestClientWaitsBeforeDiallingAgain`, `TestClientApply`, `TestBypassMarksTheSocket` (Linux), `TestBypassBindsTheSocket` (Windows) | the spoke against that hub: WireGuard's datagram reaches the hub and the answer comes from the tunnel's socket (WireGuard's endpoint), another sender's or a short datagram dropped; a connection the hub ends counts as lost and the next datagram dials again from the same socket; a failed dial or a hub without TLS drops the datagram and the next dial waits out Redial; Apply opens, keeps, replaces a tunnel whose hub moved, reopens one whose socket failed, closes, and names each route it cannot carry without opening it; the dial's socket carries fwmark 51820 (or says CAP_NET_ADMIN refused it) on Linux and is bound to the interface asked for its family on Windows, a missing interface stopping the dial |
| `routes` | `TestDesiredSkipsTheDefaultRoutesAndDuplicates`, `TestSyncAddsThenRemovesAndIsIdempotent` | routes follow AllowedIPs of both families, never 0.0.0.0/0 or ::/0 |
| `firewall` | `TestFreshHostArgvGolden` | `testdata/fresh.golden.jsonl`: the exact firewall-cmd argv for a fresh host |
| | `TestApplyIsIdempotent`, `TestRemovedRuleIsRemovedBothWays`, `TestNilFirewallRemovesOnlyOurRules` | state-file diffing, runtime and permanent |
| | `TestRemove`, `TestRemoveWithoutFirewalld`, `TestEachFailingCallStopsTheRemoval` | amendment A50, teardown: the recorded rules both ways, then the slot's policy before its zone, one reload; the stock and another slot's policies stay; a second removal changes nothing; no firewalld is nothing to do, a stopped one keeps the zone and says to run `agent reset` again; each failing call stops there and is reported |
| | `TestPingRule` | a ping rule is the rich rule accepting ICMP echo requests from its source, added at runtime and permanently (amendment A42); one with a port or without a source is refused before firewall-cmd (`TestHostileRulesNeverReachFirewallCmd`) |
| | `TestAcceptAllRule` | the mesh zone's accept-all rule (amendment A43) is the rich rule accepting everything from its source, added at runtime and permanently, an IPv6 source as an IPv6 rich rule (M8); one without a source, with a port or outside the mesh zone is refused before firewall-cmd |
| | `TestHostileRulesNeverReachFirewallCmd` | a hostile rule runs no command at all |
| | `TestContainersBridgeZone`, `TestForwardingPolicies` | `testdata/policies.golden.jsonl`: the relay and exit policies created --permanent and one reload; not asked again while unchanged; a restarted agent finds them and changes nothing; one edited by hand is put back whole; one no longer wanted is deleted |
| | `TestAnotherSlotsZoneAndPolicies` | amendment A49: slot 2's agent creates zone `mesh2` on `wg2`, puts its mesh-zone rules there and its port in the public zone, makes `meshctl2-relay`, and never touches slot 0's zone or policies; slot 0's bridge is refused |
| | `TestExitPolicyMasqueradesIPv6` | an exit with IPv6 (M8): `meshctl-exit` gets the IPv6 masquerade rich rule, found in place by a restarted agent, put back when missing, taken away when the exit loses IPv6; a hostile prefix never reaches firewall-cmd |
| | `TestMissingFirewalldIsActionable`, `TestOldFirewalldIsRefused`, `TestPolicyFailureIsReported`, `TestAtLeast`, `TestDamagedStateIsActionable` | failure messages; a failed policy is tried again on the next apply |
| | `TestRecheckPutsBackWhatDrifted`, `TestRecheckAsksAboutARuleSpelledDifferently` | after `Recheck` an unchanged host changes nothing; wg0 moved out of the zone at runtime and a rule removed by hand are put back (runtime binding only, the rule both ways); a rule listed in other words is confirmed with `--query-rich-rule`; without `Recheck` nothing is asked |
| | `TestEachFailingCallStopsTheApply` | each firewall-cmd call of a fresh host with a hand-edited policy, failed in turn: the apply returns that error and runs nothing after it |
| `execrun` | `TestCheckAllowsFirewallArgv`, `TestCheckRefuses`, `TestRunRefusesBeforeExecuting`, `TestCappedKeepsTheHead` | the allowlist (firewall-cmd alone; systemctl refused, amendment A51) and the argv gate |
| | `TestRunCapturesOutputWithAMinimalEnvironment`, `TestRunFoldsStderrIntoTheError`, `TestRunTimesOut`, `TestRunReportsAMissingProgram` | the real exec path against a fake `firewall-cmd` script on a temp PATH (not on Windows) |
| `containers` | `TestRemoveHostMode`, `TestRemoveContainerMode`, `TestRemoveFailures` | amendment A50, teardown: host mode loses the slot's rules, blackhole routes and bridge (another slot's stay; without a config the bridge goes all the same); container mode keeps the runtime's interface and its addresses and loses the rules and the IPv6 drops; a failing step is reported and the rest still runs |
| | `TestSlotsKeepTheirOwn`, `TestSlotOf` | amendment A49: two slots' host-mode networks on one host, each with its bridge, rules, blackhole table and sysctl keys, one taken away leaving the other; slot 2's gateway rules; every slot's gateway and guard priorities and no other |
| | `TestGatewayRules`, `TestGuardRules`, `TestSyncContainerMode`, `TestSyncWithoutTheMeshNetwork`, `TestSyncHostMode`, `TestSyncFailures`, `TestKernelShapes`, `TestKernelNetWithoutPrivilege` | the gateway's rules and the host-mode guard exactly as the M6 trial proved them; the gateway's .2, blackhole route before the rules, a stale owned rule removed, idempotence, rules then route taken away; the agent off the mesh network says what to do; host mode makes the bridge, its .1 and sysctls; every failure named; the netlink shapes (an IPv6 rule, the unreachable rule, the IPv6 blackhole, a proxy entry, the main-table drop), and no change without privilege; deleting a missing bridge does nothing and `lo` is left alone |
| | `TestGatewayRulesWithIPv6`, `TestGuardRulesWithIPv6`, `TestSyncContainerModeWithIPv6`, `TestSyncHostModeWithIPv6`, `TestSyncWithoutIPv6PolicyRouting`, `TestSyncFailuresWithIPv6` | M8: the rules repeated for IPv6 with the /112 and the IPv6 prefix, a host-mode bridge's IPv6 to the mesh only and refused otherwise; the gateway's ::2 (the bridge's ::1 and proxy NDP), each family's blackhole route before its rules, proxy entries for the far mesh addresses only (not outside the prefix, not the node's own containers), an entry that goes, the IPv6 side taken off leaving address and entries; without IPv6 policy routing IPv4 only, no IPv6 address, rule, route or entry, the /112 dropped in the main table (and the drop gone again with policy routing), and the error says to turn `--containers6` off; every IPv6 failure named |
| `sysctl` | `TestApplyWithoutProc`, `TestApplyChangesOnlyWhatDiffers`, `TestApplyRefusesUnknownKeysBeforeTouchingAPath`, `TestApplyReportsAMissingParameter`, `TestApplyContainerKeys`, `TestApplyReportsAReadOnlyParameter`, `TestIPv6ForwardingKeepsRouterAdvertisements`, `TestIPv6`, `TestApplySlotKeys` | against a fake `/proc/sys`; the container network's keys; a slot's own interface keys and no other slot's (amendment A49); a read-only parameter names the compose file; IPv6 forwarding moves RA-taking interfaces to `accept_ra` 2 first (a later one at the next apply; one it may not write, and no IPv6 tree, refused); whether the host can use IPv6 (M8) |
| `state` | `TestMeshCache`, `TestLocalSettings`, `TestJoinRecord`, `TestFreshKeysAreSavedAndRead`, `TestLoadKeysRefusesLooseOrDamagedFiles`, `TestEnrollmentRoundTrip`, `TestConfigCacheKeepsThePrevious`, `TestCachesAreCheckedWithThePinnedKey`, `TestLock`, `TestLockInADirItCannotWrite`, `TestSessionFiles`, `TestSessionFilesThatCannotBeUsed`, `TestWipe`, `TestLockMesh`, `TestPendingConfigIsKeptApart`, `TestWriteAtomicLeavesNoTempFiles`, `TestOpenValidatesThePath`, `TestUnusableFilesAreReported` | fresh keys at every join (amendment A50), modes, atomic writes; the enrollment with its mesh, slot and pinned key (a slot past 63, or no valid key, is damaged; role `server` reads as `hub`, amendment A58); every cache used only as the control plane signed it for this node and slot -- changed on disk, without its signature or another node's, it is ignored and named; one process per data dir, the holder's pid named; a data dir it cannot write refused with what to do (user or group 0), no lock file made; the pending config beside the confirmed one, dropped by a re-join; the mesh view cached without its staleness reason, a damaged or invalid one refused; `join.json` (amendment A47) 0600, a damaged one refused with what to do; host.json, session.json (a malformed session says hello again) and refused.json (amendment A50), a wipe that keeps only the lock and what it is told, the mesh lock held once per process and per mesh; a file that cannot be read, replaced or removed is an error naming it, and a failed save leaves the cache as it was |
| `hostid` | `TestRead`, `TestHashes`, `TestFirst` | amendment A50: a machine id file read trimmed, an empty, all-zero, uninitialized, spaced or over-long one refused; the host's own found or the error says what to mount; the first source that holds one wins, none names where it looked; what leaves the host and what the data dir keeps are two different hashes, neither the id |
| `client` | `TestConfigHonoursTheETag`, `TestAnswersMustBeSigned`, `TestStatusRoundTrip`, `TestADeadConnectionIsReplaced`, `TestPrefsRoundTrip`, `TestMeshIsCheckedBeforeUse`, `TestNamesRoundTrip`, `TestErrorsCarryTheCode`, `TestEventsDeliversConfigEvents`, `TestEventsRefusesAnythingButAStream`, `TestJoinIsUnsigned`, `TestUnreachableAndMalformedAnswers`, `TestTicketsRoll`, `TestSessionLostAndHello`, `TestChallengesAreAnswered`, `TestBye`, `TestHelloAnswerIsChecked`, `TestWithoutASession` (`session_test.go`) | amendment A50: every request presents the ticket the last answer carried and keeps the next, a refusal without one leaves it; 409 `session` releases the session (Lost closes, requests wait, Prefs refuses at once) until a hello, which lets the waiting request go on; a challenge on an answer is answered before the next request, one on the stream at once, neither twice; a goodbye releases the session only when heard; a released saved session waits for a hello; a malformed hello answer is refused; without a session Alive refuses and Events stops when told to, and a hello told to wait is that refusal. Against a server that verifies signatures; a config or mesh view unsigned, signed for another request, changed on the way or of another kind is refused (amendment A50), and a `replaced` is definitive only when signed for this request and node; a mesh view that does not validate is never returned; `PUT names` and its refusal; `mesh` events reach their callback; a server that is down, a long error page (clipped), a 200 or an event that is not JSON; a connection that stops delivering what the server sends while staying open (a proxy that drops it) is pinged and replaced, so the call after it goes out on a new one well within the 15 s call timeout |
| `localapi` | `TestStatusOverTheSocket`, `TestStatusErrorsAreReported`, `TestPrefsAreRelayed`, `TestDNSIsLocal`, `TestMeshView`, `TestLogs`, `TestUIToken`, `TestClientExplainsAMissingAgent`, `TestListenRemovesAStaleSocket`, `TestListenExplainsAnUnusablePath`, `TestServeReportsAClosedListener`, `TestClientExplainsUnexpectedAnswers` | the socket's mode, one agent per socket; a prefs request validated before it leaves the node, the server's refusal passed on, an unreachable server as 502; the mesh view with its staleness reason; the UI link or the reason there is none; `logs` as text, `follow=true` until the reader leaves (nil) or the agent stops (an error), a dropped reader told so, any other `follow` a 400; an unusable socket path; a foreign field, a status-only agent's missing prefs route, another program on the socket |
| `service` | `TestNoWindowsServiceHere` | off Windows no process is a Windows service, and running as one fails (the binary installs no service, amendment A51) |
| `service` (Windows) | `TestNotAService`, `TestHandlerStopsTheAgent`, `TestHandlerReportsAFailedRun` | a test is no service, and a mesh's service is named as install.ps1 names it (amendment A51); Stop and Shutdown cancel the agent's run (Interrogate answered), a failed run exits 1 for the recovery to restart it -- the service manager itself is not driven by tests |
| `localapi` (Windows) | `TestPipeIsForAdministratorsOnly`, `TestStatusOverAPipe` | the pipe's DACL is Administrators and SYSTEM only, and the pipe carries it as shipped: unelevated, the client is refused with ACCESS_DENIED and the elevation hint (the pipe is left unserved, as go-winio's Accept needs the read and write the DACL refuses this process too), elevated it is answered; a second listener and a bad pipe name refused; over a pipe the test user may open, the API answers; a listener that cannot serve (Serve returns anything but a clean stop) fails the test |
| `state` (Windows) | `TestDataDirIsProtectedOnWindows` | the data dir's ACL is protected and a key file's inherited: SYSTEM and Administrators (plus the unelevated creator), never Users, Everyone or Authenticated Users; the creator still reads its key |
| `netconv` | `TestPrefixRoundTrip`, `TestPrefixUnmapsIPv4`, `TestAddrPort` | net/netip conversions |
| `localui` | `TestParseAddr`, `TestSignIn`, `TestSessionsAndLinksAreBounded` | `--ui-listen` takes loopback ip:port only; a `meshctl ui` link signs in once within 2 minutes, a used, expired, malformed or unknown one is refused, the cookie is HttpOnly, SameSite=Strict and not logged; sign-out ends the session; an idle hour or 12 hours end it; at most 8 links and 8 sessions, the oldest dropped |
| | `TestOnlyTheUIsOwnHostIsServed`, `TestChangesNeedTheUIsOriginAndCSRF` | any Host but 127.0.0.1:7443 or localhost:7443 is a 421 that reaches nothing, a link included; a change without a session, without or with a foreign, opaque or https Origin, without or with another session's CSRF token, or over 16 KiB is refused and never reaches the agent |
| | `TestDashboard`, `TestForms`, `TestLogsPage`, `TestTemplatesHaveNoScript`, `TestServeAndListen` | `testdata/dashboard.golden.html` (a laptop with an exit, its peers, the forms and a stale mesh view) and its headers (CSP, no framing, no-store); a fresh server's page; the stylesheet and the icon served with their types, a missing asset a 500; each form sends exactly its values (a keepalive of `default` as `keepalive_default`, amendment A59), a bad value never leaves the page, a refusal shows its status and message, an unreachable server is 502; the log page escapes markup; no script, inline style or handler in any template; a real socket, a port in use, a closed listener |
| `logbuf` | `TestFileRotates`, `TestRingKeepsTheLastLines`, `TestFollow`, `TestSlowFollowerIsDropped` | the Windows service's log file rotates to one `.1` copy past its cap and appends after a restart; a rotation that fails is reported and the log goes on in the old file; the last N lines, oldest first, a line only once it is whole, a long line cut at 8 KiB; a follower gets the held lines then each new one until it leaves; one that stops reading is dropped after 256 lines and never holds up the log |

## `cmd/meshctl`

| Test | Pins |
| --- | --- |
| `TestCommandsDoc` | docs/commands.md equals the registry's rendering (`./scripts/dev.sh regen` rewrites it) |
| `TestDocsOpenWithContents`, `TestWithContents` | README.md and every docs/*.md open with a `## Contents` section that lists their `##` and `###` headings with GitHub's anchors (repeats numbered, fenced code skipped); `regen` rewrites a stale one |
| `TestContainersDocNamesRealVariables` | every `MESHCTL_` variable docs/containers.md names is one `meshctl start` reads (or `MESHCTL_VERSION`), so a sample sets none that does nothing |
| `TestEveryCommandHasHelp`, `TestHelpShowsFlagsAsTheDocsDo`, `TestGroupsNeedASubcommand`, `TestFlagsMayFollowPositionalArguments` | the command tree; help spells flags as the docs do (`--name`, a one-letter `-f`) with their kind and a non-zero default |
| `TestNodeLifecycle`, `TestNodeCommandsExplainAMissingServer` | every `node` command against a real admin socket (`node set --mesh-ip` with its note; `--keepalive 15`, `default` and a word, `node show` marking the mesh's keepalive, amendment A59), `node show` with a container network's values in container and host mode and none without one (amendment A48); a missing control plane named as `meshctl control` |
| `TestIPv6Command` (`ipv6_test.go`) | `meshctl ipv6` (M8): IPv4 only, a prefix, `--json`, a swap refused, two arguments a usage error, `off`; the node flags `--family`, `--ip6`, `--endpoint6`, `--containers6` at add and `--family`, `--mesh-ip6` (with its note), `--endpoint6 none`, `--containers6=false` at set, and how list and show print an IPv6-only node and an IPv6 endpoint |
| `TestNodeTCPPortFlag` (`tcp_test.go`) | `node add --tcp-port` and `node set --tcp-port` (amendment A57): `node show` names the port while it is on, 0 turns it off, out of range and on a spoke refused |
| `TestNodePhone` | `node add --role phone` prints the profile command, not a token; `node phone` prints the profile alone on stdout (the note on stderr) and `--json`; `node list` and `node show` of a phone; a hub and a non-exit exit refused |
| `TestStartMode`, `TestStartControl`, `TestStartNodeJoin`, `TestStartNodeRuns`, `TestHealthcheckStart`, `TestStartVarsNameRealFlags` (`start_test.go`) | `meshctl start` (amendments A47, A48): an unset mode is a node, and one that never joined says the control plane sets `MESHCTL_MODE=control`; an unknown mode and the old `server` and `agent` refused; the control plane's and a node's variables reach `control`'s and `agent run`'s flags (`MESHCTL_URL` only the control plane's), an error naming the variable; the port, data dir, token and token file (absolute, capped, its grammar) checked before anything is asked and the token never shown; both token sources refused; a joined node runs with no token; `healthcheck start` finds the port or the socket as start does, a node when the mode is unset; every variable start hands on is a real flag of one of its modes' commands; a token file that does not exist holds no token: the error names it for a node that has not joined, and a joined node runs on (amendment A53) |
| `TestExportCommand`, `TestControlFlagErrors`, `TestAgentJoinTakesTheTokenFromTheEnvironment`, `TestHealthcheckControl`, `TestStatusAndAgentHealthcheck`, `TestPrintStatusOfALaptop`, `TestBytesize` | the other commands; the token never echoed, `agent join --endpoint6` sent; `status` of a laptop with nothing applied, an exit and errors; `control --hub-down-after` only 0 or 1s to 1h |
| `TestNodeShowAnEnrolledServer` | `node show` of a joined hub: rows, peers (one heard of only by a handshake: last seen 3s ago), the computed config, a reported rollback; `node list` shows it rolled back; `TestNodeStateDead`: a node that stopped reporting is `dead` (A59), one never heard from is not |
| `TestAgentRunRuntimeSocket` (`agent_test.go`) | `agent run --runtime-socket` takes auto, off or a clean absolute path; a relative path, `..`, a metacharacter and an empty value are usage errors before the agent starts; `--status-every` only from 1s to 5m |
| `TestUICommand`, `TestAgentRunUIListen` (`ui_test.go`) | `meshctl ui` prints the link alone on stdout and its lifetime and the ssh hint for the link's port (7444 for slot 1) on stderr; a refusal is exit 1; `agent run --ui-listen` refuses addresses off loopback before the agent starts and takes `off` and `auto` |
| `TestAgentReset` | `agent reset` of a data dir without a node says there is nothing to reset, extra arguments are a usage error; neither touches the host |
| `TestAgentRunNeedsAJoin` (machine id) | amendment A50: `--machine-id-file` with a `?` is a usage error for `agent run` and `agent join`; `TestStartNodeJoin` checks `MESHCTL_MACHINE_ID_FILE` the same way |
| `TestNoInstallCommands`, `TestMeshFlags`, `TestLocalCommandsCheckTheMesh` | amendment A51: `agent install` and `agent uninstall` are gone; every command that reaches the local agent refuses a bad `--mesh` as a usage error; `--data` wins, then `--mesh` (checked), then the one mesh that has joined under the root (none, or several, says what to pass); `agent join` names the mesh's data dir, `default` for none, and sends the mesh only when it chose the dir; Windows paths |
| `TestDataDirRecords`, `TestDataDirFromTheEnvironment` | amendment A56: `--mesh` finds a data dir recorded in `/etc/meshctl/<mesh>.env`, and so do `agent join` and the one-mesh lookup, where a record wins over the dir under the root and a recorded dir without an enrollment is no mesh; files that are not `<mesh>.env` are ignored; an installed mesh's socket is `/run/meshctl/<mesh>.sock` wherever its data is (also when its record is bad), another dir's is `<data>/agent.sock`, `--socket` wins; a relative or unclean path, no `MESHCTL_DATA` line or a record over 4 KiB is an error saying to correct or remove the file. `MESHCTL_DATA` names the dir when `--data` does not; a dir given either way whose node joined another mesh than `--mesh` is refused by local commands, `status` (a usage error, nothing dialled) and `agent join`; a dir without an enrollment has nothing to check; a `MESHCTL_DATA` with `?` is a usage error |
| `TestAnUnreadableDataDirSaysRunAsRoot` (`commands_test.go`) | a data dir this user may not look into (0700 root) is an error naming the dir and saying to run as root (`sudo meshctl ...`, an elevated PowerShell on Windows), for a dir under the agent root and for a recorded one, not "no node has joined"; skipped on Windows and as root |
| `TestAgentRunNeedsAJoin`, `TestAgentLog` | `agent run` before a join says to join first and a bad `--log-level` is a usage error, neither touching the host; the agent logs to stderr, or as the Windows service to `agent.log` in its data dir; an unusable data dir or a directory in the log's place refused |
| `TestLogsCommand` | `meshctl logs` prints the agent's ring as it holds it; an argument is a usage error; no agent is exit 1 |
| `TestDNSCommand` (`exit_test.go`) | `meshctl dns` shows the state, `on`/`off` switch it through the agent, usage errors never reach it, no agent is exit 1; the state names the zone the node serves |
| `TestExitCommand`, `TestExitReportsAnAgentThatDoesNotApply` (`exit_test.go`) | `meshctl exit` shows the exit and choices, switches and waits for the applied hash, `off` sends an empty exit, `--wait 0`; a refusal is exit 1 with the server's reason; usage errors never reach the agent; an agent that does not apply in time is reported with its error |
| `TestPrintEnrollmentInTheLocalZone` (`commands_test.go`) | a join token's expiry in the local time zone; no enrollment, nothing printed |
| `TestUserCommands` | passwords only from a terminal (a fake in tests), twice and matching, never echoed; add, passwd, reset-totp |
| `TestUserAccessCommands` | amendment A49: `user add` (the first user an admin, `--admin`), `user grant` and `revoke` of a mesh or the admin role (not both, not neither, no mesh, no user, the last admin), `user list`; `user add --mesh` (not with `--admin`) makes no admin, and is refused for the first user |
| `TestImportCommand` | import then export round trip; a file with unknown fields refused (Linux only) |
| `TestMeshCommands` (`mesh_test.go`) | `meshctl mesh add` (defaults; network, zone and IPv6 off given; a taken name; no name), `list` (table and `--json`), `show`, `set` (every flag, `--keepalive` and `--udp-retry` included, `--json`, nothing to change, a zone another mesh has) and `rm` (refused with a node, then `--json`); with three meshes `node list` asks for `--mesh`, `--mesh` picks the mesh of `node add`, `node list` and `export`, an unknown mesh says so, a bad name is a usage error |
| `TestImportIntoAMesh` | `import --mesh` creates a mesh it does not find and fills it; an export whose node id another mesh holds is refused and the new mesh goes again; each mesh exports its own nodes; a bad `--mesh` is a usage error (Linux only) |
| `TestFirewallCommands` (`firewall_test.go`) | `node add --groups`; `firewall show` (policies, the rules every hub enforces), `--yaml` and `--json`; `firewall apply` of a file; `firewall check` by node and address with the deciding rule, not mesh traffic, a service without one port; a scheduled policy's WHEN column and zone line, `check --at` inside and outside its window (naming it as not in force), a bad `--at` a usage error; a bad file, a missing one and a dangling reference change nothing; `node show` lists the groups and `node set --groups` replaces them, a bad group refused |

## End to end -- `test/e2e`

Build tags `e2e linux`, root, `./scripts/dev.sh e2e`. Network namespaces on a bridge run the real
binary with kernel WireGuard -- the NAS spoke with the userspace backend -- and the server behind a
TLS proxy (a helper process of the test binary). Every lab's mesh is dual stack, as the server
gives it an IPv6 prefix at its first start (M8).

`TestServerMesh` checks: join -> two peers and traffic between every pair within 60 s; `node set
vps-2 --mesh-ip` -> vps-2 reports the new address and the others reach it there, not at the old
one; `node disable` -> the node leaves both other hubs within 30 s and is unreachable; server stopped, an
agent killed and its `wg0` deleted -> the restarted agent rebuilds `wg0` from its cache and reaches
the other server.

`TestTwoMeshes` (`meshes_test.go`, amendment A49): the default mesh (vps-1, vps-2) and a mesh
`lab` added by `mesh add` (vps-1 again, through a second agent with its own data dir, and vps-3).
Both meshes pass traffic; vps-1's namespace holds `wg0` on 51820 and `wg1` on 51821, the
tables `inet meshctl` and `inet meshctl1`, both resolvers (each mesh's zone answered), and local
UIs on 7443 and 7444; vps-3 has no `wg0`; vps-2, routing the lab's network into its tunnel to
vps-1 with IP forwarding on there, still cannot reach the lab's vps-3. Then `agent reset` of
vps-1's stopped lab agent (amendment A50) removes `wg1`, its routes and `inet meshctl1`, leaving
`wg0`, `inet meshctl` and the default mesh's traffic; a second reset finds nothing.

`TestOneRunningCopy` (`sessions_test.go`, amendment A50): the three hubs; vps-2's agent killed
with SIGKILL and started again carries on with its session, without a hello or a wait; a copy of
vps-2's data dir in another namespace of the machine, its ticket fallen behind (and its WireGuard
port blocked, so peers never roam to it), is sent to hello, waits, and exits 3 as a duplicate when
the original answers the challenge, keeping its enrollment and taking its interface down; `node
show` says so and the original stays in the mesh; a copy of vps-3's data dir started with another
machine id is refused as foreign, exits 3 and leaves only `agent.lock` and `refused.json`; `node
token vps-3` while it runs makes its agent exit 3 with its interface gone.

`TestContainerNetworks` (`containers_test.go`, amendment A37) adds box in container mode -- its
agent in a namespace whose second interface is a port of a bridge in a "host" namespace holding
.1, with an attached container -- and pc in host mode with its containers on the mesh, whose
agent makes `meshctl0`. It checks: box's gateway claims .2 and installs its rules; box's container
reaches vps-1 and is reached from vps-2, and resolves `vps-1.mesh` at the gateway; box's host
reaches no mesh address and vps-1 cannot reach the host's .1; box's agent reads a fake runtime
socket whose container is `web` (amendment A38), and vps-2's resolver answers `web.mesh` and
`web.box.mesh`, the gateway `web.mesh`, with the container's address (every other agent runs with
`--runtime-socket off`, so none reads the host's runtime); pc's agent gives `meshctl0` its .1;
vps-1, box's container (relayed by vps-1) and pc's host reach pc's container; a LAN host routing
the subnet through pc does not (the guard); `node set pc --containers=false` takes the guard away
and leaves the bridge. Both nodes' containers have IPv6 too (M8, prefix `fd10:77::/64`): box's
gateway claims ::2 with its IPv6 rules and proxy entries, box's container and vps-1/vps-2 reach
each other over IPv6, it resolves `vps-1.mesh`'s AAAA at the gateway, box's host and the mesh do
not reach each other over IPv6; pc's `meshctl0` gets ::1, vps-1 reaches pc's container over
IPv6, an IPv6 internet address from it is refused at once (its default route is the bridge, as
Docker makes it), a LAN host routing the /112 through pc gets nowhere, and the IPv6 guard goes
with the containers. pc's agent reads a fake runtime too, whose container is `db`: vps-2 answers
`web.mesh`'s AAAA, and box's and pc's containers reach each other over IPv6 by the proxy entries
their names' addresses give.

`TestDualStack` (`dualstack_test.go`, M8) runs the agents with `--status-every 1s` (so endpoint
failover is judged every second, 39 s into an endpoint the hub sends nothing on), gives the mesh
`fd10:77::/64`, vps-2 an IPv6 endpoint,
the NAS a host with IPv6 off, and the laptop a network that cannot reach vps-2 over IPv4: the
laptop reaches vps-1 and vps-3 over IPv6 inside IPv4 tunnels, through the hubs' `inet meshctl`
table (which holds IPv6 rules); the server plans the NAS on IPv4 alone (`node show` names what its
host can use, with the warning) and it still reaches the laptop; the laptop fails over to vps-2's
IPv6 endpoint and reaches it; an IPv6-only spoke (no IPv4 mesh address) dials vps-2's IPv6
endpoint and reaches the laptop through it.

`TestRelayFailover` (`failover_test.go`, amendment A40) runs the agents with `--status-every 1s` and
the server with `--hub-down-after 3s`: the laptop (hub vps-2) and the NAS (hub vps-3) talk through
vps-2; its agent stops and its wg0 goes, and the pair moves to vps-3 and keeps talking while the
node list shows vps-2 down; its agent comes back, the spokes re-handshake with its new wg0 (their data
to it unanswered for 15 s), and the pair returns to vps-2 and talks through it.

`TestSpokesAndExit` runs the agents with `--status-every 1s` and adds a laptop (hub vps-1), a NAS
(hub vps-3) and an "internet" namespace that
routes for every node and runs an echo service answering the caller's address; vps-2 and vps-3
are made exit-capable and get the masquerade firewalld would add (`nft`, since the firewall is off
in e2e). It checks: the two spokes ping each other across their different hubs; with exit off the
internet sees the laptop; after `meshctl exit vps-2`, then `vps-3`, it sees that hub within
5 s; a TCP stream from the laptop to vps-1's mesh address carries data through both switches;
`meshctl exit off` brings the laptop's own address back and leaves no policy rule behind. Every node
answers the mesh zone: the laptop resolves `nas.mesh` and `vps-3.mesh` at its own resolver, the
NAS `laptop.mesh` at vps-1's; `example.com` is REFUSED; both spokes report DNS `unavailable`, since
an agent in a lab namespace must not register with the host's systemd-resolved. With the server
and the laptop's agent stopped and its `wg0` deleted, the restarted laptop resolves `nas.mesh`
and reaches the NAS from its cache. A phone (hub and exit vps-2) brings its `node phone --exit vps-2`
profile up the way the WireGuard app does (`wgQuick`: wgctrl, address, a route per allowed IPv4
prefix): its DNS is the hub's mesh IP, it pings the NAS through its hub, resolves `nas.mesh` at
the hub and reaches the internet as vps-2; a hub's heartbeat then reports its handshake. The
laptop's mesh view (`GET /v1/mesh`) lists all six nodes; after the restart with the server down
it is the cached view with the reason, and `meshctl logs` shows the agent's start. Before that,
`meshctl ui` on the laptop prints a link that signs a browser (dialing inside the laptop's
namespace) into its local UI, whose dashboard lists the mesh; a post without the UI's Origin is a
403. The NAS
runs `--wg-backend userspace`: its `wg0` is a tun with the `meshctl` alias, a UAPI "get" on
`/var/run/wireguard/wg0.sock` (what `wg show` does) lists its three peers, and the NAS, the laptop
and the server's `node show` report `userspace` and `kernel`. The test's sockets are opened inside
the namespaces from the test process (`inNS`).

`TestMeshFirewall` (`firewall_test.go`, amendment A43): every hub's namespace holds the table
`inet meshctl` with its fingerprint comment and allow-all; after `meshctl firewall apply` of a policy
denying the laptop TCP to the NAS, an open laptop-NAS connection stops at its next packet (the
relay deleted its connection tracking) and a new one is refused, ping still crosses (a system
rule), `meshctl firewall check` names the policy, and vps-1 reports no error; allow-all alone
lets new connections through again. The same deny with a schedule (UTC, amendment A44) refuses new
connections while its window holds now, and lets them through with a window later in the day. Every other e2e test runs with the default allow-all table on
every server.

## `internal/server/planner`

Goldens: `testdata/{servers,full,degraded}.golden.json`, derived by hand from the rules in
`planner.go` (see [developer.md](developer.md#goldens)); the full topology carries custom records
and the mesh firewall of `meshFirewall()` (`segment_test.go`). The fixtures are built by `topology()`
in `planner_test.go` from the testfix reference topology.

| Test | Pins |
| --- | --- |
| `TestComputeGolden` | full output for three hubs; the full topology (exit, hubs, phone); the degraded one (disabled laptop, endpointless vps-3); the dual-stack one (M8: IPv6 addresses, vps-2's IPv6 endpoint, the laptop's exit carrying ::/0, the nas's containers with IPv6, an IPv4-only phone); every hub's and spoke's config ends with `hub_keepalive` 20, a phone's has none (A59) |
| `TestComputeIsDeterministic` | output is independent of input order |
| `TestComputedConfigsPassAgentValidation` | every emitted config passes `proto.NodeConfig.Validate` |
| `TestServerPeersForSpokesAreExactly32` | on a hub, a spoke or phone owns only its /32 and has no endpoint; the hub keeps the other hubs and its spokes alive with the mesh's keepalive and leaves phones alone (amendment A59) |
| `TestEveryPairCanTalk` | packet simulation with WireGuard's longest-prefix cryptokey routing: every pair of planned nodes reaches each other both ways (amendment A3), in IPv4 and, on the dual-stack mesh, in IPv6 |
| `TestDualStack`, `TestCheckRejectsIPv6` | the dual-stack plan (M8): the IPv4 endpoint with the IPv6 one as fallback, ::/0 only through an exit with public IPv6, a relay routing both families of the nas and its containers, the exit's IPv6 masquerade and forwarding, a hub routing a spoke's two addresses only, an IPv4-only phone without IPv6, records with both, an IPv6-only laptop dialling and relaying through the one hub with an IPv6 endpoint (and warned when there is none); refused: prefix size, no prefix, an address outside it, twice or in the container part, a family contradicting the addresses, a spoke's IPv6 endpoint, container /112s of the wrong size, outside, alone or twice, a record outside or without a prefix, an upstream inside |
| `TestReportedHostFamilies` | a family a node's agent reports its host cannot use (M8): left out for that node (its address, containers, routes at every peer, DNS) with a warning, the caller's input untouched; a hub going IPv6 only; a node that cannot do without it (no other family, a container network) planned as configured, warned; nothing to leave out, no warning |
| `TestContainersTalkToEveryNode` | the same simulation for a container behind each node with a container network: it reaches every other node and is reached from it (amendment A37) |
| `TestSlotInEveryConfig` | amendment A49: a mesh in slot 3 gives every config the slot and a host-mode hub's firewall the bridge `meshctl3`, and changes nothing else |
| `TestContainerNetworks` | each peer routes a container subnet with the node's /32 and nothing more; forward_for (every container network on every resolver), the `containers` section, the sysctls of host and container mode, no firewall section in container mode (the gateway isolates by policy routing), no exit in container mode |
| `TestSpokesWithDifferentHubsShareOneRelay`, `TestExitRouting`, `TestRelayAndExitServersForward` | relay choice, exit routing, ip_forward and firewall policy flags |
| `TestUnreachableHubFallsBack`, `TestEndpointlessServerWarns` | fallbacks and their actionable warnings |
| `TestDNS` | the zone (every active node and custom record, an alias of a disabled node dropped), upstreams in order, split off only in exit mode, `forward_for` only on the phone's hub; the default zone in every config, another set for the mesh in every config; the extra domains in every resolver's section, sorted, and none without them |
| `TestFirewallRules` | every hub's mesh zone holds the accept-all rule from the mesh and udp/51820 in the public zone, and the one compiled policy, a container-mode hub too; no spoke or phone has a policy (amendment A43) |
| `TestTCPFallback` | amendment A57: a hub with a TCP port listens there (`interface.tcp_port`) and opens it in firewalld, a container-mode one without a rule; every spoke's peer for it carries the port, other hubs' peers, links between hubs and phone profiles none; the spoke's config carries the mesh's `udp_retry` (A60), a hub's none, a spoke's without such a hub none; every config passes the agent's validation; a spoke's port and one out of range refused (`TestCheckRejects`) |
| `TestPolicyCompiles`, `TestPolicyMerges` (`segment_test.go`) | the compiled policy, derived by hand: system rules (ping, DNS to the hubs, Swarm between them), the enabled policies in order with references resolved (0.0.0.0/0 clipped to the mesh, a group, a role, a zone, a service object), allow-all, each allowing zone; it passes the agent's check; `role:server` compiles as `role:hub`; a mesh without a firewall keeps the system rules and is warned; addresses and ports merged (touching ranges joined, a network read as one, every port winning) |
| `TestPolicyCompilesDualStack` (`segment_test.go`) | M8: references resolve to both families (the hubs in DNS, a laptop, a zone of a node and an object), IPv6 literals clipped to the prefix (one outside warned), the policy names the prefix, a hub with IPv6 lets it into its mesh zone; an IPv6 literal in an IPv4-only mesh warned and matching nothing |
| `TestCheckSegmentation`, `TestSegmentationWarnings` | a reference to no node, group, zone or object, a bad role, a group of strangers, bad literals, services, object entries, intra and actions -- a disabled policy's references too -- block the plan; a container network a node does not have, an address outside the mesh, an empty zone and a policy that matches nothing are warnings, and the empty ones are left out of the policy |
| `TestSummarize`, `TestOverlaps` | the zone matrix's verdicts (allow, partial, deny) with the rules that decide them, without allow-all too; whether a rule side reaches a zone (any reaches every non-empty zone) |
| `TestServerIPs` | a Swarm service's resolvers: the mesh IPs of the hubs in peer lists, by id (a hub without an endpoint is in none) |
| `TestRelayFailover` | with any one hub down, in the full and the containers topologies, every pair still gets through and no pair of spokes relays through the down hub; the choice is symmetric; a down hub without a phone on it stops relaying and is warned about; the default hub before the lowest-id hub; all down moves nothing |
| `TestCheckRejects`, `TestProblemString` | every blocking constraint (custom records and upstreams included), and that a plan with errors yields no configs; an invalid zone and a record name ending in the zone; an extra domain inside the zone, and two that overlap; a mesh keepalive over 3600 (A59) |

`alloc_test.go`: `TestRangeFor`, `TestBlockMatchesTheSpecAddressPlan`, `TestAllocateLowestFree`, `TestAllocateContainers`,
`TestCheckRequested`, `TestCheckMeshCIDR` -- the S4 address plan and its limits. `TestIPv6AddressPlan`: the IPv6
plan (M8) -- the role blocks' numbers in the low 32 bits, the lowest free host, container /112s from 0x8000, an operator's
address inside the prefix and outside the container part, the supported prefix sizes.

## `internal/fsutil`

`TestWriteAtomicReplacesAndLeavesNoTempFiles`: the atomic write both sides use.
`TestWriteAtomicReplacesAFileThatIsOpen`, `TestRenameRetrying`, `TestTransientRename`: on Windows
a reader holding the target open (every `os.Open` shares no delete access) makes the rename fail;
it is retried for up to 2 s, any other failure returns at once.

## Coverage

`./scripts/dev.sh cov` totals every package, including the adapters the unit tests cannot reach
by design: `internal/agent/wg/{kernel,link,userspace}_linux.go`,
`internal/agent/routes/netlink_linux.go`, `internal/agent/exitmode/policy_linux.go`, the privileged half of
`internal/agent/policy/nft_linux.go` (netlink,
wgctrl, wireguard-go's tun) and `internal/agent/dns/resolved_linux.go` (systemd-resolved, which a
test must not change on the host it runs on). Their unprivileged paths (opening a backend, a refused create) are
unit-tested; the rest needs root and the wireguard module, and is exercised by
`./scripts/dev.sh e2e` (`TestServerMesh`, and `TestSpokesAndExit` for exit mode and the userspace
backend).

## `internal/tools/fetchwintun`

`TestFetchRefusesAnythingButThePinnedRelease`, `TestFetchKeepsAMatchingDLL`,
`TestExtractChecksTheDLL`, `TestFetchWritesACheckedDLL`, `TestRun`, `TestDownload`: a download
that is not the pinned zip, or none at all, writes nothing; a DLL already in place that matches is
kept without a download; inside a zip that matches, a DLL that is missing, too large or not the
pinned one is refused; one that matches is written, and an unwritable dir is the error; bad flags
are exit 2, an unpinned download exit 1; the download reads up to its size limit and reports a
failed status, an oversize body and an unreachable server.

## `internal/tools/vulnjudge`

Copied from solace-cnt-scripts with its tests and govulncheck JSON fixtures in `testdata/`:
fatal on a fixable called vulnerability, warning on one without a released fix, quiet on
findings the code does not call.
