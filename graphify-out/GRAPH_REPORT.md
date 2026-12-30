# Graph Report - vpn-mesh-utility  (2026-12-30)

## Corpus Check
- 403 files · ~545,371 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 24 file(s) not represented in the graph (top: .tmpl 18, (none) 5, .service 1)

## Summary
- 4988 nodes · 24566 edges · 166 communities (138 shown, 28 thin omitted)
- Extraction: 83% EXTRACTED · 17% INFERRED · 0% AMBIGUOUS · INFERRED: 4097 edges (avg confidence: 0.87)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `2f8260f2`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- ui/ui_test.go
- WGKey
- action
- Schedule
- htmx.min.js
- Name
- meshctl — Design Spec
- segResolver
- dev.sh
- dev.ps1
- newClient
- .Segment
- relay_test.go
- github.com/hafio/vpn-mesh-utility
- Node
- `internal/server/api`
- api
- firewall/firewall_test.go
- planner_test.go
- key
- usagef
- Sync
- net/netip.Prefix
- Net
- time.Time
- ui
- log/slog.Logger
- Snapshot
- storeNode
- Command reference
- Operations
- harness
- runner
- New
- Container
- agent/agent_test.go
- testing.T
- `internal/server/auth`
- `cmd/meshctl`
- Registration
- .exec
- `internal/server/store`
- Host
- netlinkNet
- Sync
- DNS
- Compile
- rulesFor
- lab
- scanAll
- net.Conn
- serveRuntime
- net/http.Handler
- ui/ui_test.go
- .startUI
- net/netip.AddrPort
- context.Context
- splitExit
- Net
- dns_test.go
- Config
- .NodeByName
- Firewall
- with
- net/netip.Addr
- routedHost
- UI
- liveness
- deploy_test.go
- Security
- embed.go
- Container-mode agent
- fail
- meshctl/main.go
- Hub
- Containers
- exprs
- .readJSON
- service_windows.go
- netlinkPolicy
- Policy
- github.com/hafio/vpn-mesh-utility/internal/proto.Rollback
- cancelDB
- .renderPolicies
- newSplitExit
- net.Listener
- io.Writer
- nullInt
- proto.NodeConfig
- 7. Agent
- Input
- MeshChange
- state.Dir
- dials
- tag.yml
- Deps
- env
- userspace
- fakeServer
- Runtime
- `internal/proto`
- ImageRef
- usageError
- AliveRequest
- .AddMesh
- Service
- .settingsView
- errorf
- meshctl
- Agent protocol
- CLAUDE.md
- env
- Store
- 8. Server
- copy
- Diff
- forms.js
- Handler
- direct_test.go
- entry
- AdminClient
- archtest.go
- TestMain
- AdminError
- setupUserGrant
- dial_test.go
- Slot
- binaries
- wgdev
- Critical review - vpn-mesh-utility (meshctl)
- Ruleset
- Refusal
- net.Conn
- NewNet
- Error
- NewNet
- Refusal
- Nodes
- Open
- connection
- NewKernel
- StatusError
- Error
- NewKernel
- StepError
- Findings by area
- .Reach
- hostid.go
- correctness
- `internal/server` and `internal/server/export`
- cicd
- resilience
- hasher
- net/http.Handler
- interfaces
- observability
- tests
- download.js
- steps
- Session
- changedFields
- .nodeView

## God Nodes (most connected - your core abstractions)
1. `Agent (`internal/agent/...`)` - 389 edges
2. ``internal/server/api`` - 118 edges
3. `ui` - 112 edges
4. `Slot` - 107 edges
5. `ServerConfig()` - 97 edges
6. `Session` - 86 edges
7. `newHarness()` - 83 edges
8. `NodeConfig` - 74 edges
9. `api` - 65 edges
10. `runner` - 62 edges

## Surprising Connections (you probably didn't know these)
- `2. Enroll the hub nodes` --references--> `ui`  [INFERRED]
  docs/operations.md → internal/server/ui/dns.go
- `Mesh view` --references--> `NodeConfig`  [INFERRED]
  docs/agent-protocol.md → internal/proto/config.go
- `Releases` --references--> `plan`  [INFERRED]
  docs/developer.md → internal/server/planner/planner.go
- `The host firewall` --references--> `TestForwardingPolicies()`  [INFERRED]
  docs/security.md → internal/agent/firewall/firewall_test.go
- `Several meshes on one host` --references--> `TestTwoMeshes()`  [INFERRED]
  docs/security.md → test/e2e/meshes_test.go

## Import Cycles
- 2-file cycle: `internal/agent/apply/apply_test.go -> internal/agent/apply/enforce_test.go -> internal/agent/apply/apply_test.go`
- 2-file cycle: `internal/agent/apply/apply_test.go -> internal/agent/apply/hearing_test.go -> internal/agent/apply/apply_test.go`
- 2-file cycle: `internal/agent/apply/apply_test.go -> internal/agent/apply/marks_test.go -> internal/agent/apply/apply_test.go`
- 2-file cycle: `internal/agent/apply/enforce_test.go -> internal/agent/apply/hearing_test.go -> internal/agent/apply/enforce_test.go`
- 2-file cycle: `internal/agent/apply/enforce_test.go -> internal/agent/apply/marks_test.go -> internal/agent/apply/enforce_test.go`
- 2-file cycle: `internal/agent/apply/hearing_test.go -> internal/agent/apply/marks_test.go -> internal/agent/apply/hearing_test.go`
- 2-file cycle: `internal/agent/exitmode/direct_test.go -> internal/agent/exitmode/exitmode_test.go -> internal/agent/exitmode/direct_test.go`
- 2-file cycle: `internal/agent/exitmode/exitmode_test.go -> internal/agent/exitmode/marks_test.go -> internal/agent/exitmode/exitmode_test.go`
- 2-file cycle: `internal/agent/policy/nft_other_test.go -> internal/agent/policy/policy_test.go -> internal/agent/policy/nft_other_test.go`
- 2-file cycle: `internal/proto/config_test.go -> internal/testfix/testfix.go -> internal/proto/config_test.go`
- 2-file cycle: `internal/proto/config_test.go -> internal/proto/release_test.go -> internal/proto/config_test.go`
- 2-file cycle: `internal/proto/sign_test.go -> internal/testfix/testfix.go -> internal/proto/sign_test.go`
- 2-file cycle: `internal/agent/agentfake/agentfake.go -> internal/agent/exitmode/exitmode_test.go -> internal/agent/agentfake/agentfake.go`
- 2-file cycle: `internal/agent/agentfake/agentfake.go -> internal/agent/exitmode/marks_test.go -> internal/agent/agentfake/agentfake.go`
- 2-file cycle: `internal/agent/agentfake/agentfake.go -> internal/agent/policy/policy_test.go -> internal/agent/agentfake/agentfake.go`
- 2-file cycle: `internal/agent/agentfake/agentfake_test.go -> internal/agent/policy/policy_test.go -> internal/agent/agentfake/agentfake_test.go`
- 2-file cycle: `internal/agent/agentfake/agentfake_test.go -> internal/agent/exitmode/exitmode_test.go -> internal/agent/agentfake/agentfake_test.go`
- 2-file cycle: `internal/agent/agentfake/agentfake_test.go -> internal/agent/exitmode/marks_test.go -> internal/agent/agentfake/agentfake_test.go`
- 3-file cycle: `internal/proto/names_test.go -> internal/proto/policy_test.go -> internal/testfix/trust.go -> internal/proto/names_test.go`
- 3-file cycle: `internal/proto/names_test.go -> internal/proto/session_test.go -> internal/testfix/trust.go -> internal/proto/names_test.go`

## Communities (166 total, 28 thin omitted)

### Community 0 - "ui/ui_test.go"
Cohesion: 0.07
Nodes (23): attemptKey, linkDNS, linkDomain, DNSRecord, FirewallRule, Node, dashboardData, logsData (+15 more)

### Community 1 - "WGKey"
Cohesion: 0.08
Nodes (67): prober, TestCachedConfigIsNotAppliedOver(), TestExitFollowsTheControlPlanesAddress(), TestProxyLoopAppliesAgain(), TestRetryUDPRequest(), TestRunNeedsTheDataDirToItself(), TestTCPFallbackEnds(), NewHost() (+59 more)

### Community 2 - "action"
Cohesion: 0.12
Nodes (47): ContainerNetwork, setupAgentJoin(), setupAgentReset(), socketFlags(), setupVersion(), wantArgs(), setupDNS(), setupExit() (+39 more)

### Community 3 - "Schedule"
Cohesion: 0.17
Nodes (10): The mesh firewall, Clock(), Window, Schedule(), TestSchedule(), TestWindowHolds(), TimeZone(), weekday() (+2 more)

### Community 4 - "htmx.min.js"
Cohesion: 0.08
Nodes (103): A(), Ae(), an(), at(), B(), Be(), bn(), bt() (+95 more)

### Community 5 - "Name"
Cohesion: 0.06
Nodes (75): Security invariants, `internal/validate`, check(), ParseRole(), validateMeshNames(), newNode(), validateSet(), settingInt() (+67 more)

### Community 6 - "meshctl — Design Spec"
Cohesion: 0.09
Nodes (23): 10. Requirements, 11. CLI reference, 12. Deployment, 13. Build, 14. Swarm notes (informational, not managed by meshctl), 15. Milestones, 16. Open questions, 1. Problem (+15 more)

### Community 7 - "segResolver"
Cohesion: 0.13
Nodes (14): Service, hosts(), mergePorts(), mergeServices(), Overlaps(), parseSpans(), Summarize(), TestOverlaps() (+6 more)

### Community 8 - "dev.sh"
Cohesion: 0.16
Nodes (33): finish(), has_linux_docker(), host_arch(), host_os(), log_init(), logline(), main(), NO_COLOR (+25 more)

### Community 9 - "dev.ps1"
Cohesion: 0.15
Nodes (36): Get-HostArch(), Get-HostOs(), Get-Log(), Get-Now(), Get-Text(), Invoke-TrivyImage(), New-LogWriter(), Build-Image() (+28 more)

### Community 10 - "newClient"
Cohesion: 0.10
Nodes (27): Options, Join(), New(), newPinging(), newClient(), sign(), TestADeadConnectionIsReplaced(), TestAnswersMustBeSigned() (+19 more)

### Community 11 - ".Segment"
Cohesion: 0.15
Nodes (10): Matrix, MatrixCell, SegmentView, ZoneView, PolicyRule, Schedule, activeAt(), zoneOf() (+2 more)

### Community 12 - "relay_test.go"
Cohesion: 0.18
Nodes (27): freePort(), NewClient(), dropAll(), TestClientApply(), TestClientCarriesDatagrams(), TestClientDialsAgainAfterALoss(), TestClientWaitsBeforeDiallingAgain(), addrOf() (+19 more)

### Community 14 - "Node"
Cohesion: 0.17
Nodes (10): checkUsable(), ContainerNetwork(), endpoints(), sortPeers(), sortPrefixes(), sortRules(), fam, Node (+2 more)

### Community 15 - "`internal/server/api`"
Cohesion: 0.07
Nodes (78): apiError, `internal/server/api`, cli(), ErrorMessage(), adminCall(), TestAdminAddIssuesAToken(), TestAdminAddRefusesBadInput(), TestAdminClientOverTheSocket() (+70 more)

### Community 16 - "api"
Cohesion: 0.10
Nodes (16): api, route, decode(), reply(), hostFamilies(), decodeJSON(), decodeOne(), decodeSigned() (+8 more)

### Community 17 - "firewall/firewall_test.go"
Cohesion: 0.20
Nodes (29): fakeRunner, appliedHost(), encodeCalls(), freshHost(), golden(), newFirewall(), policyInfo(), removable() (+21 more)

### Community 18 - "planner_test.go"
Cohesion: 0.13
Nodes (46): `internal/server/planner`, TestCheckRequested(), TestRangeFor(), Compute(), deliver(), deliverAddr(), encode(), firstDiff() (+38 more)

### Community 19 - "key"
Cohesion: 0.24
Nodes (15): getAnswer(), hexOf(), pfxs(), TestParseUAPI(), TestParseUAPIRejectsMalformedValues(), uapiChange(), Desired(), Diff() (+7 more)

### Community 20 - "usagef"
Cohesion: 0.16
Nodes (22): checkMachineIDFile(), setupAgentRun(), newLogger(), parsePrefixes(), setupExport(), checkAgent(), checkControl(), setupHealthStart() (+14 more)

### Community 21 - "Sync"
Cohesion: 0.08
Nodes (27): MarkState, otherPolicy, Policy, Route, Rule, mutate(), TestPolicyHasKernelSemantics(), TestPolicyHoldsMarkTables() (+19 more)

### Community 22 - "net/netip.Prefix"
Cohesion: 0.05
Nodes (32): Routes, otherNet, index(), NewTable(), route(), compare(), Table, Sync() (+24 more)

### Community 24 - "time.Time"
Cohesion: 0.13
Nodes (11): Failover, hubMove, hubState, hitWindow, waitApplied(), TestJudgeHubs(), RateLimiter, NewRateLimiter() (+3 more)

### Community 25 - "ui"
Cohesion: 0.10
Nodes (13): 17. Amendments, TestCookieAndCSRF(), ClearCookie(), CookieValue(), SetCookie(), group(), before(), New() (+5 more)

### Community 26 - "log/slog.Logger"
Cohesion: 0.18
Nodes (7): Options, certificate(), logger(), NewServer(), NewUserspace(), NewUserspace(), Server

### Community 27 - "Snapshot"
Cohesion: 0.15
Nodes (21): `internal/server/versions`, snapNode(), Compare(), describeDNS(), fields(), fingerprint(), keepalive(), names() (+13 more)

### Community 28 - "storeNode"
Cohesion: 0.13
Nodes (34): New(), joinBody(), postJoin(), serve(), signed(), storeNode(), TestConfigAnswers304ForTheAppliedHash(), TestEventsEndAtAFailedSend() (+26 more)

### Community 29 - "Command reference"
Cohesion: 0.05
Nodes (43): Command reference, Contents, meshctl agent join, meshctl agent reset, meshctl agent run, meshctl control, meshctl dns, meshctl exit (+35 more)

### Community 30 - "Operations"
Cohesion: 0.11
Nodes (18): 10. Backups, 11. When the control plane is down, 12. Troubleshooting, 13. Upgrading, 1. Run the control plane (Dokploy), 2. Enroll the hub nodes, 3. Swarm over the mesh, 4. Spokes and exits (+10 more)

### Community 31 - "harness"
Cohesion: 0.11
Nodes (4): brokenStream, countingDB, harness, signedAs()

### Community 32 - "runner"
Cohesion: 0.10
Nodes (5): runner, Handlers, kick(), oneLine(), drain()

### Community 33 - "New"
Cohesion: 0.26
Nodes (12): Params, New(), New(), DefaultParams(), HashPassword(), TestHashUsesTheSpecParameters(), TestVerifyPassword(), TestVerifyRefusesMalformedHashes() (+4 more)

### Community 34 - "Container"
Cohesion: 0.08
Nodes (10): fakeRuntime, syncBuffer, Sysctl, newFakeRuntime(), webContainer(), clip(), Ring, Container (+2 more)

### Community 35 - "agent/agent_test.go"
Cohesion: 0.08
Nodes (83): rig, Shared fixtures -- `internal/testfix`, enroll(), enrollAs(), eventually(), exitless(), joinedTo(), newDir() (+75 more)

### Community 36 - "testing.T"
Cohesion: 0.03
Nodes (162): Agent (`internal/agent/...`), Exec, TestCleanHostname(), TestControlNetDialer(), TestJoinValidatesBeforeCallingTheServer(), TestMeshAddresses(), TestOneLine(), TestReportKeepsToTheServersLimits() (+154 more)

### Community 37 - "`internal/server/auth`"
Cohesion: 0.12
Nodes (35): `internal/server/auth`, newRig(), TestAccountChangesEndSessions(), TestAccountManagementValidates(), TestAConfirmedEnrolmentClearsTheCounts(), TestAdminsAndGrants(), TestAPasswordDoesNotForgiveWrongCodes(), TestAStoreFailureDoesNotNameTheUser() (+27 more)

### Community 38 - "`cmd/meshctl`"
Cohesion: 0.07
Nodes (64): TestAgentRunRuntimeSocket(), emptyDB(), enroll(), passwords(), runWith(), shortDir(), startAdmin(), TestAgentJoinTakesTheTokenFromTheEnvironment() (+56 more)

### Community 39 - "Registration"
Cohesion: 0.11
Nodes (15): Domain, exactFake, exactRegistrar, fakeRegistrar, nrpt, Registration, resolved, parseServers() (+7 more)

### Community 40 - ".exec"
Cohesion: 0.05
Nodes (12): newUUID(), mustAffect(), AgentSession, boolInt(), classify(), HashToken(), changed(), Session (+4 more)

### Community 41 - "`internal/server/store`"
Cohesion: 0.14
Nodes (50): `internal/server/store`, TestKeyHistory(), TestRestoreKeepsWhatTheNodeBrought(), addMesh(), TestMeshes(), TestMeshesAreApart(), TestNodeIDsAreNeverReused(), TestRecordsStayInTheirMesh() (+42 more)

### Community 42 - "Host"
Cohesion: 0.05
Nodes (26): Deps, link, Deps, Firewall, gate, MeshFirewall, rig, stuckHost (+18 more)

### Community 43 - "netlinkNet"
Cohesion: 0.12
Nodes (11): netlinkNet, blackhole(), dropRoute(), dump(), family(), prefixOf(), proxy(), TestKernelShapes() (+3 more)

### Community 44 - "Sync"
Cohesion: 0.15
Nodes (30): Sysctls, NewNet(), Gateway(), Guard(), Owned(), parse(), SlotOf(), Sync() (+22 more)

### Community 45 - "DNS"
Cohesion: 0.14
Nodes (4): nameServer, DNS, TestDNS(), MeshName

### Community 46 - "Compile"
Cohesion: 0.08
Nodes (28): addrs(), addrText(), contains(), merged(), ofFamily(), portText(), services(), admit() (+20 more)

### Community 47 - "rulesFor"
Cohesion: 0.33
Nodes (12): nrptRule, desired(), domainName(), TestZoneFollowsTheConfig(), fromRules(), keyPart(), nrptKey(), ownedKey() (+4 more)

### Community 49 - "lab"
Cohesion: 0.06
Nodes (42): 5. Day to day, Start, stop and remove an agent, Contents, Coverage, End to end -- `test/e2e`, `internal/server/phone`, `internal/tools/vulnjudge`, Test catalogue (+34 more)

### Community 50 - "scanAll"
Cohesion: 0.18
Nodes (3): ContainerName, scanAll(), AuditEntry

### Community 51 - "net.Conn"
Cohesion: 0.12
Nodes (13): fakeNet, routes, dial(), clientTLS(), fits(), readFrame(), TestFrames(), writeFrame() (+5 more)

### Community 52 - "serveRuntime"
Cohesion: 0.20
Nodes (14): TestOpenRuntime(), Detect(), New(), Sockets(), inspectOf(), serveRuntime(), serveRuntimeOn(), TestDetect() (+6 more)

### Community 53 - "net/http.Handler"
Cohesion: 0.14
Nodes (17): Route, Add a command, Add a database migration, Add a topology rule, Add a validator, Add an agent API route, Contents, Dev script tasks (+9 more)

### Community 54 - "ui/ui_test.go"
Cohesion: 0.10
Nodes (44): Keys and tokens, `internal/server/ui`, TestFirewallPages(), TestNodeGroupsOnPages(), TestAccessByGrant(), TestHomeWithoutMeshes(), TestMeshPages(), TestOverlapDoesNotNameAnUngrantedMesh() (+36 more)

### Community 55 - ".startUI"
Cohesion: 0.22
Nodes (6): Listen(), New(), ParseAddr(), loadPages(), Config, Funcs

### Community 56 - "net/netip.AddrPort"
Cohesion: 0.12
Nodes (7): TCPClient, TCPServer, TCPClient, tcpLeft, TCPServer, TestTCPFakes(), ServerWant

### Community 57 - "context.Context"
Cohesion: 0.06
Nodes (16): watchingFirewall, Client, Session, apiError(), clip(), laptop(), Source, RunWindowsService() (+8 more)

### Community 58 - "splitExit"
Cohesion: 0.10
Nodes (10): Family, adapterSlot(), defaultInterface(), unspecified(), exitHost, exitSocket, fakeNet, ipHelper (+2 more)

### Community 59 - "Net"
Cohesion: 0.17
Nodes (6): ensureAddr(), Net, Rule, Remove(), syncDropped(), syncRules()

### Community 60 - "dns_test.go"
Cohesion: 0.13
Nodes (30): attempt, Service, Want, same(), answerOf(), ask(), meshDNS(), newRegistrar() (+22 more)

### Community 61 - "Config"
Cohesion: 0.33
Nodes (3): elsewhereConn, fakeConn, Config

### Community 62 - ".NodeByName"
Cohesion: 0.16
Nodes (13): DefaultPolicy(), joinList(), TestMigrationKeepsRecordsInTheZone(), TestRestoreOfASnapshotWithTheOldRoleName(), testSegmentation(), TestSegmentationRoundTrip(), TestSegmentationValidate(), TestNodeDualStackColumns() (+5 more)

### Community 63 - "Firewall"
Cohesion: 0.13
Nodes (13): Rechecker, Add an apply step, applied, Firewall, policy, Runner, atLeast(), exitPolicy() (+5 more)

### Community 64 - "with"
Cohesion: 0.07
Nodes (30): with, build-args, cache-from, cache-to, context, exit-code, fetch-depth, file (+22 more)

### Community 65 - "net/netip.Addr"
Cohesion: 0.06
Nodes (34): exitHost, exitHost, network, hostAddrs, nameTable, zone, Config and events, TestIsPublic() (+26 more)

### Community 67 - "UI"
Cohesion: 0.11
Nodes (12): asset(), hostOf(), oldest(), validOrNot(), bytesize(), prefsFlash(), handler, page (+4 more)

### Community 68 - "liveness"
Cohesion: 0.35
Nodes (6): live, liveness(), PeerAlive(), PeerSeen(), quietLimit(), TestPeerAlive()

### Community 69 - "deploy_test.go"
Cohesion: 0.07
Nodes (61): block, checkPosture(), controlEnv(), hereDoc(), keys(), mustRead(), runScript(), runShell() (+53 more)

### Community 70 - "Security"
Cohesion: 0.08
Nodes (27): Add a web UI page, A node's agent as a Swarm service, Changes a node asks for, Contents, DNS, Interfaces the agent did not create, Security, Several meshes on one host (+19 more)

### Community 71 - "embed.go"
Cohesion: 0.07
Nodes (38): RenderInstall(), RenderInstallPS1(), renderPS1(), RenderReinstall(), RenderReinstallPS1(), renderShell(), RenderUninstall(), RenderUninstallPS1() (+30 more)

### Community 72 - "Container-mode agent"
Cohesion: 0.67
Nodes (4): Container-mode agent, CheckServerDomains(), holdsServer(), TestCheckServerDomains()

### Community 73 - "fail"
Cohesion: 0.54
Nodes (8): NewLockout(), fail(), probe(), TestAnOpenAttemptCounts(), TestFailuresOutsideTheWindowAreForgotten(), TestLockoutPerAddress(), TestLockoutPerUsernameAcrossAddresses(), TestLockoutStaysBounded()

### Community 74 - "meshctl/main.go"
Cohesion: 0.09
Nodes (38): agentCommands(), argSynopsis(), commands(), flagName(), newFlags(), parseArgs(), parseFlags(), printFlags() (+30 more)

### Community 75 - "Hub"
Cohesion: 0.13
Nodes (4): Stream, subscription, blockingHost, ConfigEvent

### Community 76 - "Containers"
Cohesion: 0.14
Nodes (14): 1. The mesh network, once per host, 2. The agent, 3. A service on the mesh, 4. Docker Desktop on Windows, A client node on the host network, A host-mode node's containers, Choosing how to run each node, Container mode (+6 more)

### Community 77 - "exprs"
Cohesion: 0.15
Nodes (12): markChain, buildMarks(), installMarks(), tagged(), build(), exprs(), ifname(), intervalAddrElems() (+4 more)

### Community 78 - ".readJSON"
Cohesion: 0.22
Nodes (3): Host, Refused, Session

### Community 80 - "netlinkPolicy"
Cohesion: 0.19
Nodes (7): netlinkPolicy, uplink(), dump(), family(), owned(), toRoute(), toRule()

### Community 81 - "Policy"
Cohesion: 0.16
Nodes (23): NewPolicy(), NewPolicy(), Compile(), compile(), dualPolicy(), officeHours(), sgt(), TestCompileAgreesWithDecide() (+15 more)

### Community 84 - ".renderPolicies"
Cohesion: 0.08
Nodes (23): anyText(), listText(), meshChanged(), newPolicyForm(), objectRows(), readPolicyForm(), readZoneForm(), ruleRows() (+15 more)

### Community 85 - "newSplitExit"
Cohesion: 0.18
Nodes (20): capped, TestCappedKeepsTheHead(), down(), hostRow(), meshRow(), newSplitExit(), onSplitExit(), TestDefaultInterface() (+12 more)

### Community 86 - "net.Listener"
Cohesion: 0.19
Nodes (9): resolver, bindBoth(), bindPair(), serve(), Listen(), dial(), isPipe(), Listen() (+1 more)

### Community 87 - "io.Writer"
Cohesion: 0.07
Nodes (25): agentLog(), TestAgentLog(), TestPrintEnrollmentInTheLocalZone(), TestPrintStatusOfALaptop(), dnsLine(), printExit(), main(), printMesh() (+17 more)

### Community 88 - "nullInt"
Cohesion: 0.12
Nodes (8): TestFailoverGoesOnPastABrokenMesh(), TestKeyHistoryErrors(), ownKeepalive(), restoredKeepalive(), nullInt(), nullStr(), IdentityKeyB64(), Version

### Community 89 - "proto.NodeConfig"
Cohesion: 0.09
Nodes (11): asking, dialing, Engine, Result, rxSeen, forHost(), proxied(), askings() (+3 more)

### Community 90 - "7. Agent"
Cohesion: 0.25
Nodes (8): 7.1 WireGuard backend, 7.2 Routes, 7.3 Exit switching (spokes), 7.4 DNS, 7.5 Firewall rendering, 7.6 Local UI, 7.7 Platform packaging, 7. Agent

### Community 91 - "Input"
Cohesion: 0.14
Nodes (15): PlanError, Check(), checkContainers(), checkContainers6(), checkDNS(), checkFQDN(), checkNode6(), sortedByID() (+7 more)

### Community 92 - "MeshChange"
Cohesion: 0.27
Nodes (6): movePolicy(), place(), refKind(), rename(), saveAt(), without()

### Community 93 - "state.Dir"
Cohesion: 0.06
Nodes (20): pendingApply, safeApply, `internal/fsutil`, meshKey(), TestSafeApplyStateMachine(), open(), renameRetrying(), syncDir() (+12 more)

### Community 95 - "tag.yml"
Cohesion: 0.07
Nodes (32): permissions, concurrency, cancel-in-progress, group, needs, uses, if, needs (+24 more)

### Community 96 - "Deps"
Cohesion: 0.17
Nodes (5): IPv6Host, V6Support, New(), New(), Writer

### Community 97 - "env"
Cohesion: 0.18
Nodes (22): asAdmin(), dataHelp(), dirMesh(), givenDir(), installedDir(), joinedAt(), joinFlags(), machineIDFlag() (+14 more)

### Community 98 - "userspace"
Cohesion: 0.06
Nodes (9): Status, One image, two modes, adapterPart(), lookup(), adapterGUID(), kernel, Link, links (+1 more)

### Community 99 - "fakeServer"
Cohesion: 0.10
Nodes (11): fakeServer, newFakeServer(), signed(), TestStatusReportValidate(), validStatus(), NamesRequest, Definitive(), SignRefusal() (+3 more)

### Community 100 - "Runtime"
Cohesion: 0.21
Nodes (4): clip(), meshFilter(), Runtime, rig

### Community 101 - "`internal/proto`"
Cohesion: 0.06
Nodes (58): ticketServer, `internal/proto`, ranHere(), testSession(), newTicketServer(), sessionClient(), TestBye(), TestChallengesAreAnswered() (+50 more)

### Community 102 - "ImageRef"
Cohesion: 0.24
Nodes (10): updateHint(), comparePreToken(), compareRelease(), isDigit(), OlderRelease(), parseRelease(), preToken(), TestUpdateCommand() (+2 more)

### Community 105 - ".AddMesh"
Cohesion: 0.06
Nodes (31): AdminClient, Change, DNSEntry, DNSView, MeshAddRequest, MeshInfo, MeshList, meshSpace (+23 more)

### Community 106 - "Service"
Cohesion: 0.05
Nodes (35): replayCache, Access, Attempt, Config, failures, Lockout, LockoutError, Pending (+27 more)

### Community 108 - "errorf"
Cohesion: 0.09
Nodes (42): NodeAddRequest, addIPv6(), blockOf(), checkGroups(), containerNetwork(), containerSubnet(), containerSubnet6(), defaultMTU() (+34 more)

### Community 110 - "meshctl"
Cohesion: 0.29
Nodes (7): Building, Contents, Documentation, How it fits together, meshctl, Quick start, Status

### Community 111 - "Agent protocol"
Cohesion: 0.15
Nodes (13): Agent protocol, Apply (agent), Container names, Contents, Errors, Join, Local API, Mesh view (+5 more)

### Community 113 - "CLAUDE.md"
Cohesion: 0.29
Nodes (6): Determinism and goldens, graphify, Style, What this repo is, Which model a sub-agent runs on, You do not run the gates

### Community 114 - "env"
Cohesion: 0.10
Nodes (21): env, BINARIES, BUILD_TARGETS, DIGEST, DOCKERFILE, GH_TOKEN, IMAGE, LATEST (+13 more)

### Community 115 - "Store"
Cohesion: 0.09
Nodes (19): policyNames(), TestMigrationMakesMeshOne(), loadMigrations(), LegacySegmentation(), splitList(), insertAt5(), openAt(), openBeforeM8() (+11 more)

### Community 116 - "8. Server"
Cohesion: 0.40
Nodes (5): 8.1 Storage, 8.2 Data model, 8.3 Web UI, 8.4 Authentication, 8. Server

### Community 118 - "copy"
Cohesion: 0.70
Nodes (4): add(), copy(), done(), select()

### Community 119 - "Diff"
Cohesion: 0.29
Nodes (6): versionData, versionRow, versionsData, Diff, FieldChange, NodeDiff

### Community 120 - "forms.js"
Cohesion: 0.60
Nodes (5): holds(), update(), updateAll(), valueOf(), wanted()

### Community 121 - "Handler"
Cohesion: 0.25
Nodes (6): Client, Logs, Handler(), logs(), refusal(), Funcs

### Community 122 - "direct_test.go"
Cohesion: 0.30
Nodes (13): HostRoute, compareHostRoutes(), Direct(), DirectMetric(), directTargets(), describeRoutes(), downRoute(), hostRoute() (+5 more)

### Community 124 - "AdminClient"
Cohesion: 0.10
Nodes (14): CopyInfo, IPv6Request, IPv6View, NodeDetail, NodeInfo, NodeList, NodeSetRequest, PeerInfo (+6 more)

### Community 125 - "archtest.go"
Cohesion: 0.23
Nodes (11): Rule, Violation, Packages, and which way they may import, `internal/archtest`, Check(), importsOf(), ModuleRoot(), TestCheckerCatchesViolations() (+3 more)

### Community 128 - "setupUserGrant"
Cohesion: 0.38
Nodes (9): TestControlDataDefault(), newPassword(), passwdUser(), setupUser(), setupUserAdd(), setupUserGrant(), userCommands(), userRun() (+1 more)

### Community 129 - "dial_test.go"
Cohesion: 0.24
Nodes (17): New(), addrs(), controlPlane(), dialProved(), get(), portal(), TestAddressAsHost(), TestAnotherHostIsDialledPlainly() (+9 more)

### Community 130 - "Slot"
Cohesion: 0.09
Nodes (15): Registrar, deaf, NewRegistrar(), NewRegistrar(), NewRegistrar(), Priorities(), SlotOf(), TestSlotOf() (+7 more)

### Community 131 - "binaries"
Cohesion: 0.25
Nodes (8): if, needs, runs-on, strategy, binaries, target, fail-fast, matrix

### Community 132 - "wgdev"
Cohesion: 0.12
Nodes (9): AddrPort(), hexKey(), ParseUAPI(), uapiInt(), UAPISet(), compareKeys(), samePrefixes(), SortPrefixes() (+1 more)

### Community 133 - "Critical review - vpn-mesh-utility (meshctl)"
Cohesion: 0.17
Nodes (11): Accepted (not re-litigated), Coverage, CR-0010 [major] [new] Linux exit mode may cut itself off on hosts with strict reverse path filtering, CR-0017 [minor] [new] After a network change on Windows the tunnel socket may stay blocked while the drift check reports success, CR-0030 [minor] [new] dev.ps1 may not build a Linux binary under Windows PowerShell 5.1, Critical review - vpn-mesh-utility (meshctl), Dynamic checks, Fixed since last report (+3 more)

### Community 134 - "Ruleset"
Cohesion: 0.09
Nodes (9): TestKernelHoldsOneTable(), conn(), TestEnforcer(), Chain, Enforcer, Kernel, nftKernel, noKernel (+1 more)

### Community 136 - "net.Conn"
Cohesion: 0.12
Nodes (9): stallProxy, Dialer, ownConn, watched, through(), newStallProxy(), refused(), sameHost() (+1 more)

### Community 141 - "Nodes"
Cohesion: 0.11
Nodes (16): Actor, MeshChange, MeshSetRequest, NodeChange, Nodes, PhoneRequest, RecordRequest, Result (+8 more)

### Community 142 - "Open"
Cohesion: 0.10
Nodes (30): hostname(), TestDefaultSocket(), TestJoin(), Local(), Presented(), TestHashes(), cleanHostname(), Join() (+22 more)

### Community 145 - "connection"
Cohesion: 0.67
Nodes (4): andList(), connection(), TestConnection(), peerRow

### Community 152 - "Findings by area"
Cohesion: 0.20
Nodes (10): build, conventions, CR-0001 [minor] [new] The node edit page writes back every field, so a stale form undoes concurrent changes, CR-0027 [minor] [new] A failed update on Windows leaves the other meshes' agents stopped, and a second run does not start them, CR-0028 [minor] [new] uninstall.sh does not stop an agent that is between two restarts, CR-0039 [minor] [new] screenshot.png in the working tree shows the live hubs' addresses and public keys, CR-0040 [nit] [new] docs/test.md names a test that does not exist, design (+2 more)

### Community 153 - ".Reach"
Cohesion: 0.20
Nodes (9): ReachRequest, flowEnd(), flowEnds(), ReachResult, TestTimestamp(), Timestamp(), matrixCell, matrixRow (+1 more)

### Community 154 - "hostid.go"
Cohesion: 0.39
Nodes (7): source, clean(), first(), fromFile(), sources(), Read(), sources()

### Community 155 - "correctness"
Cohesion: 0.25
Nodes (8): correctness, CR-0002 [blocker] [new] A correct password clears the count of wrong authenticator codes, so the second factor has no limit, CR-0003 [major] [new] A version that only turns containers on or off is shown as no change and cannot be rolled back in the web UI, CR-0004 [minor] [new] A rollback or import is refused when an address moved from one node to another, CR-0005 [minor] [new] Hubs with only an IPv6 endpoint never fail over and cannot serve phones, CR-0006 [major] [new] A failing mesh firewall step leaves the new peers, routes and forwarding live without their policy, CR-0008 [minor] [new] The overlap check tells a user of one mesh the names, networks and domains of the others, CR-0009 [minor] [new] The agent remembers a control plane address at the TCP connect, before TLS proves whose it is

### Community 156 - "`internal/server` and `internal/server/export`"
Cohesion: 0.06
Nodes (61): segLiteral, watchdog, openUsers(), `internal/server` and `internal/server/export`, Document, segDoc, readHello(), segLiterals() (+53 more)

### Community 158 - "cicd"
Cohesion: 0.29
Nodes (7): cicd, CR-0021 [minor] [new] The release binaries take their version from git describe, not from the tag, CR-0022 [minor] [new] The release image gets its public tags before the scan and the binaries job have passed, CR-0023 [minor] [new] Trivy runs as an unpinned latest image with the Docker socket, CR-0024 [minor] [new] A failed cov run forgets the coverage floor, CR-0025 [minor] [new] dev.ps1 accepts task names dev.sh refuses and shows no output until a tool ends, CR-0026 [nit] [new] The Windows leg of CI runs the tests without the race detector

### Community 159 - "resilience"
Cohesion: 0.29
Nodes (7): CR-0011 [major] [new] Password hashing runs inside the only database transaction, so sign-in requests can stall the control plane, CR-0012 [minor] [new] The heartbeat loop waits for a session, which stops endpoint failover, the TCP fallback and hub probes, CR-0013 [major] [new] A cached config that fails to apply at start is not tried again while the control plane is away, CR-0014 [minor] [new] One mesh whose plan has errors stops relay failover for the meshes after it, CR-0015 [minor] [new] A heartbeat is dropped whole when its address families cannot be written, CR-0016 [minor] [new] The TCP fallback listener stops at the first Accept error, resilience

### Community 161 - "net/http.Handler"
Cohesion: 0.11
Nodes (22): DB, Deps, Reconciler, NewNodes(), NewAdmin(), newAPI(), newReplayCache(), TestReplayCache() (+14 more)

### Community 163 - "interfaces"
Cohesion: 0.40
Nodes (5): CR-0031 [nit] [new] `meshctl node rm` and `node token` act at once, where the web UI asks, CR-0032 [minor] [new] The user commands ignore MESHCTL_DATA and create a new database in the wrong place, CR-0033 [minor] [new] An agent newer than the control plane can lose its heartbeats to an unknown field, CR-0034 [nit] [new] `agent run --status-every` takes values it then ignores, interfaces

### Community 164 - "observability"
Cohesion: 0.40
Nodes (5): CR-0035 [minor] [new] The agent does not log that a hub or its exit went silent when there is one way to it, CR-0036 [minor] [new] Failed sign-ins and lockouts leave no trace, CR-0037 [nit] [new] A refused agent request is logged without the node or the address it came from, CR-0038 [nit] [new] Falling back to a remembered control plane address is logged only at debug, observability

### Community 166 - "tests"
Cohesion: 0.50
Nodes (4): CR-0018 [minor] [new] The Windows exit-mode sequence that fixes the routing loop has no tests, CR-0019 [minor] [new] No test notices when the control plane connection stops bypassing a dead exit, CR-0020 [nit] [new] The tests of the web UI scripts compare source text, tests

### Community 167 - "download.js"
Cohesion: 0.83
Nodes (3): save(), savePicture(), saveText()

### Community 168 - "steps"
Cohesion: 0.20
Nodes (16): steps, steps, plan, latest, ship_binaries, ship_image, outputs, runs-on (+8 more)

### Community 170 - "Session"
Cohesion: 0.10
Nodes (11): Session, listOf(), atoi(), changed(), versionNumber(), fileName(), newQR(), message() (+3 more)

### Community 172 - "changedFields"
Cohesion: 0.47
Nodes (5): changedFields(), editFields(), formValue(), TestChangedFields(), formField

### Community 175 - ".nodeView"
Cohesion: 0.11
Nodes (11): Health(), SharesLine(), writeHTML(), pages, dashboardData, nodeForm, nodeRow, nodesData (+3 more)

## Knowledge Gaps
- **2 isolated node(s):** `github.com/hafio/vpn-mesh-utility`, `NO_COLOR`
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 535 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **28 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Command reference` connect `Command reference` to `README.md`, `meshctl/main.go`?**
  _High betweenness centrality (0.036) - this node is a cross-community bridge._
- **Are the 388 inferred relationships involving `Agent (`internal/agent/...`)` (e.g. with `.Flush()` and `.SetReplaceErr()`) actually correct?**
  _`Agent (`internal/agent/...`)` has 388 INFERRED edges - model-reasoned connections that need verification._
- **What connects `github.com/hafio/vpn-mesh-utility`, `NO_COLOR` to the rest of the system?**
  _2 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `ui/ui_test.go` be split into smaller, more focused modules?**
  _Cohesion score 0.0741131084950684 - nodes in this community are weakly interconnected._
- **Why does `TestCommandsDoc()` connect `meshctl/main.go` to `testing.T`, `Command reference`, ``cmd/meshctl``?**
  _High betweenness centrality (0.035) - this node is a cross-community bridge._
- **Should `WGKey` be split into smaller, more focused modules?**
  _Cohesion score 0.08281573498964803 - nodes in this community are weakly interconnected._
- **Why does `Slot` connect `Slot` to `ui/ui_test.go`, `Name`, `newClient`, `Open`, `api`, `Sync`, `ui`, `testing.T`, `Registration`, `Host`, `netlinkNet`, `Sync`, `rulesFor`, `serveRuntime`, `context.Context`, `splitExit`, `Net`, `Firewall`, `net/netip.Addr`, `newSplitExit`, `Input`, `state.Dir`, `Deps`, `env`, `fakeServer`, `errorf`, `direct_test.go`?**
  _High betweenness centrality (0.022) - this node is a cross-community bridge._