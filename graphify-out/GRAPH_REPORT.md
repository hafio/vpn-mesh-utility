# Graph Report - vpn-mesh-utility  (2026-12-26)

## Corpus Check
- 402 files · ~538,781 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 24 file(s) not represented in the graph (top: .tmpl 18, (none) 5, .service 1)

## Summary
- 4969 nodes · 24530 edges · 178 communities (149 shown, 29 thin omitted)
- Extraction: 84% EXTRACTED · 16% INFERRED · 0% AMBIGUOUS · INFERRED: 4009 edges (avg confidence: 0.87)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `a06f688d`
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
- WriteEvent
- TestControlComposePosture
- relay_test.go
- github.com/hafio/vpn-mesh-utility
- Node
- `internal/server/api`
- api
- firewall/firewall_test.go
- planner_test.go
- net.Listener
- usagef
- Sync
- net/netip.Prefix
- Net
- time.Time
- ui
- listener
- Snapshot
- storeNode
- Command reference
- Operations
- harness
- runner
- `internal/validate`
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
- otherNet
- lab
- scanAll
- net.Conn
- serveRuntime
- net/http.Handler
- testing.T
- RenderSample
- net/netip.AddrPort
- Client
- splitExit
- Net
- dns_test.go
- log/slog.Logger
- .NodeByName
- Firewall
- with
- net/netip.Addr
- PhoneConfig
- UI
- liveness
- `deploy`
- Security
- fetchwintun/main_test.go
- embed.go
- .FirstAdmin
- meshctl/main.go
- Hub
- Containers
- exprs
- .readJSON
- service_windows.go
- netlinkPolicy
- Policy
- ns
- cli
- .renderPolicies
- newSplitExit
- log/slog.Logger
- io.Writer
- nullInt
- proto.NodeConfig
- 7. Agent
- planner.Input
- MeshChange
- WriteAtomic
- Check
- tag.yml
- Deps
- env
- userspace
- fakeAgent
- Runtime
- `internal/proto`
- ImageRef
- Deps
- PublishNames
- Service
- .Segmentation
- Nodes
- samples_test.go
- meshctl
- Agent protocol
- github.com/hafio/vpn-mesh-utility/internal/server/store.Segmentation
- CLAUDE.md
- env
- Store
- 8. Server
- otherPolicy
- copy
- Diff
- forms.js
- Handler
- direct_test.go
- entry
- context.Context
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
- .settings
- Run
- net/http.Handler
- printRetry
- NewKernel
- StatusError
- Error
- NewKernel
- StepError
- ServiceEntry
- Findings by area
- .Reach
- hostid.go
- correctness
- `internal/server` and `internal/server/export`
- contents_test.go
- cicd
- resilience
- hasher
- NewHub
- Agent service (systemd)
- interfaces
- observability
- Developer guide
- tests
- download.js
- steps
- stream
- newQR
- .nodeView
- ValidSecret
- nodeRow
- proto.Role
- .validate

## God Nodes (most connected - your core abstractions)
1. `Agent (`internal/agent/...`)` - 386 edges
2. ``internal/server/api`` - 116 edges
3. `ui` - 112 edges
4. `Slot` - 107 edges
5. `ServerConfig()` - 97 edges
6. `Session` - 86 edges
7. `newHarness()` - 83 edges
8. `api` - 65 edges
9. `runner` - 62 edges
10. ``cmd/meshctl`` - 60 edges

## Surprising Connections (you probably didn't know these)
- `2. Enroll the hub nodes` --references--> `ui`  [INFERRED]
  docs/operations.md → internal/server/ui/login.go
- `A node's agent as a Swarm service` --references--> `checkStackSample()`  [INFERRED]
  docs/security.md → deploy/samples_test.go
- `The host firewall` --references--> `TestForwardingPolicies()`  [INFERRED]
  docs/security.md → internal/agent/firewall/firewall_test.go
- `Several meshes on one host` --references--> `TestTwoMeshes()`  [INFERRED]
  docs/security.md → test/e2e/meshes_test.go
- `Releases` --references--> `plan`  [INFERRED]
  docs/developer.md → internal/server/planner/check.go

## Import Cycles
- 2-file cycle: `internal/proto/config_test.go -> internal/testfix/testfix.go -> internal/proto/config_test.go`
- 2-file cycle: `internal/proto/sign_test.go -> internal/testfix/testfix.go -> internal/proto/sign_test.go`
- 2-file cycle: `internal/agent/apply/apply_test.go -> internal/agent/apply/enforce_test.go -> internal/agent/apply/apply_test.go`
- 2-file cycle: `internal/agent/apply/apply_test.go -> internal/agent/apply/hearing_test.go -> internal/agent/apply/apply_test.go`
- 2-file cycle: `internal/agent/apply/apply_test.go -> internal/agent/apply/marks_test.go -> internal/agent/apply/apply_test.go`
- 2-file cycle: `internal/agent/apply/enforce_test.go -> internal/agent/apply/hearing_test.go -> internal/agent/apply/enforce_test.go`
- 2-file cycle: `internal/agent/apply/enforce_test.go -> internal/agent/apply/marks_test.go -> internal/agent/apply/enforce_test.go`
- 2-file cycle: `internal/agent/apply/hearing_test.go -> internal/agent/apply/marks_test.go -> internal/agent/apply/hearing_test.go`
- 2-file cycle: `internal/agent/exitmode/direct_test.go -> internal/agent/exitmode/exitmode_test.go -> internal/agent/exitmode/direct_test.go`
- 2-file cycle: `internal/agent/exitmode/exitmode_test.go -> internal/agent/exitmode/marks_test.go -> internal/agent/exitmode/exitmode_test.go`
- 2-file cycle: `internal/agent/policy/nft_other_test.go -> internal/agent/policy/policy_test.go -> internal/agent/policy/nft_other_test.go`
- 2-file cycle: `internal/agent/agentfake/agentfake.go -> internal/agent/exitmode/exitmode_test.go -> internal/agent/agentfake/agentfake.go`
- 2-file cycle: `internal/agent/agentfake/agentfake.go -> internal/agent/exitmode/marks_test.go -> internal/agent/agentfake/agentfake.go`
- 2-file cycle: `internal/agent/agentfake/agentfake.go -> internal/agent/policy/policy_test.go -> internal/agent/agentfake/agentfake.go`
- 2-file cycle: `internal/agent/agentfake/agentfake_test.go -> internal/agent/policy/policy_test.go -> internal/agent/agentfake/agentfake_test.go`
- 2-file cycle: `internal/agent/agentfake/agentfake_test.go -> internal/agent/exitmode/exitmode_test.go -> internal/agent/agentfake/agentfake_test.go`
- 2-file cycle: `internal/agent/agentfake/agentfake_test.go -> internal/agent/exitmode/marks_test.go -> internal/agent/agentfake/agentfake_test.go`
- 3-file cycle: `internal/proto/names_test.go -> internal/proto/policy_test.go -> internal/testfix/trust.go -> internal/proto/names_test.go`
- 3-file cycle: `internal/proto/names_test.go -> internal/proto/session_test.go -> internal/testfix/trust.go -> internal/proto/names_test.go`
- 3-file cycle: `internal/proto/names_test.go -> internal/proto/sign_test.go -> internal/testfix/trust.go -> internal/proto/names_test.go`

## Communities (178 total, 29 thin omitted)

### Community 0 - "ui/ui_test.go"
Cohesion: 0.07
Nodes (22): attemptKey, linkDNS, DNSRecord, FirewallRule, Node, dashboardData, logsData, meshRow (+14 more)

### Community 1 - "WGKey"
Cohesion: 0.10
Nodes (61): TestCachedConfigIsNotAppliedOver(), TestExitFollowsTheControlPlanesAddress(), TestProxyLoopAppliesAgain(), TestRetryUDPRequest(), NewHost(), NewRoutes(), TestTCPFakes(), IsStepError() (+53 more)

### Community 2 - "action"
Cohesion: 0.16
Nodes (32): setupFirewallApply(), setupFirewallCheck(), setupFirewallShow(), setupIPv6(), setupMeshAdd(), setupMeshList(), setupMeshRemove(), setupMeshSet() (+24 more)

### Community 3 - "Schedule"
Cohesion: 0.11
Nodes (15): Matrix, MatrixCell, The mesh firewall, PolicyRule, Schedule, Clock(), Window, Schedule() (+7 more)

### Community 4 - "htmx.min.js"
Cohesion: 0.08
Nodes (103): A(), Ae(), an(), at(), B(), Be(), bn(), bt() (+95 more)

### Community 5 - "Name"
Cohesion: 0.15
Nodes (32): check(), ParseRole(), validateMeshNames(), newNode(), validateSet(), settingInt(), ToSnapshot(), Endpoint6() (+24 more)

### Community 6 - "meshctl — Design Spec"
Cohesion: 0.09
Nodes (23): 10. Requirements, 11. CLI reference, 12. Deployment, 13. Build, 14. Swarm notes (informational, not managed by meshctl), 15. Milestones, 16. Open questions, 1. Problem (+15 more)

### Community 7 - "segResolver"
Cohesion: 0.14
Nodes (12): hosts(), parseSpans(), AddrEntry(), MergeRanges(), TestAddrEntry(), TestAddrRangePrefix(), TestMergeRanges(), Segmentation (+4 more)

### Community 8 - "dev.sh"
Cohesion: 0.16
Nodes (33): finish(), has_linux_docker(), host_arch(), host_os(), log_init(), logline(), main(), NO_COLOR (+25 more)

### Community 9 - "dev.ps1"
Cohesion: 0.15
Nodes (36): Get-HostArch(), Get-HostOs(), Get-Log(), Get-Now(), Get-Text(), Invoke-TrivyImage(), New-LogWriter(), Build-Image() (+28 more)

### Community 10 - "WriteEvent"
Cohesion: 0.25
Nodes (8): TestEventsDeliversConfigEvents(), TestSSERoundTrip(), TestSSEWriterRefusesFrameInjection(), WriteComment(), WriteEvent(), WriteRetry(), Event, Reader

### Community 11 - "TestControlComposePosture"
Cohesion: 0.28
Nodes (16): checkPosture(), controlEnv(), keys(), mustRead(), runShell(), sameSet(), service(), shellFunc() (+8 more)

### Community 12 - "relay_test.go"
Cohesion: 0.15
Nodes (32): NewClient(), TestClientApply(), TestClientCarriesDatagrams(), TestClientDialsAgainAfterALoss(), TestClientWaitsBeforeDiallingAgain(), certificate(), clientTLS(), addrOf() (+24 more)

### Community 14 - "Node"
Cohesion: 0.16
Nodes (9): checkUsable(), ContainerNetwork(), endpoints(), sortPeers(), sortPrefixes(), fam, Node, plan (+1 more)

### Community 15 - "`internal/server/api`"
Cohesion: 0.08
Nodes (45): adminCall(), TestAdminAddIssuesAToken(), TestAdminAddRefusesBadInput(), TestAdminClientOverTheSocket(), TestAdminContainerMode(), TestAdminErrorCodes(), TestAdminPlanErrorsChangeNothing(), TestAdminSetClearsReferences() (+37 more)

### Community 16 - "api"
Cohesion: 0.07
Nodes (22): fakeServer, api, route, signed(), writeJSONT(), decode(), reply(), Definitive() (+14 more)

### Community 17 - "firewall/firewall_test.go"
Cohesion: 0.19
Nodes (30): fakeRunner, appliedHost(), encodeCalls(), freshHost(), golden(), newFirewall(), policyInfo(), removable() (+22 more)

### Community 18 - "planner_test.go"
Cohesion: 0.16
Nodes (33): Add a topology rule, `internal/server/planner`, TestCheckRequested(), TestRangeFor(), deliver(), deliverAddr(), encode(), firstDiff() (+25 more)

### Community 19 - "net.Listener"
Cohesion: 0.24
Nodes (7): Listen(), dial(), isPipe(), Listen(), listenSocket(), serve(), flakyListener

### Community 20 - "usagef"
Cohesion: 0.12
Nodes (35): checkMachineIDFile(), machineIDFlag(), setupAgentRun(), socketFlags(), newLogger(), setupVersion(), wantArgs(), setupDNS() (+27 more)

### Community 21 - "Sync"
Cohesion: 0.11
Nodes (21): MarkState, Policy, Route, Rule, mutate(), TestPolicyHasKernelSemantics(), TestPolicyHoldsMarkTables(), Desired() (+13 more)

### Community 22 - "net/netip.Prefix"
Cohesion: 0.10
Nodes (23): Routes, index(), route(), compare(), luidOf(), onLink(), TestULAPrefix(), Allocate() (+15 more)

### Community 24 - "time.Time"
Cohesion: 0.18
Nodes (6): Failover, hubMove, hubState, waitApplied(), Exec, TestJudgeHubs()

### Community 25 - "ui"
Cohesion: 0.06
Nodes (28): 17. Amendments, TestCookieAndCSRF(), ClearCookie(), CookieValue(), Session, SetCookie(), listOf(), meshChanged() (+20 more)

### Community 26 - "listener"
Cohesion: 0.09
Nodes (9): syncBuffer, TCPServer, stallProxy, dropAll(), logger(), listener, Server, ServerWant (+1 more)

### Community 27 - "Snapshot"
Cohesion: 0.16
Nodes (22): `internal/server/versions`, dualSnapshot(), snapNode(), Compare(), describeDNS(), fields(), fingerprint(), keepalive() (+14 more)

### Community 28 - "storeNode"
Cohesion: 0.16
Nodes (30): joinBody(), postJoin(), serve(), signed(), storeNode(), TestConfigAnswers304ForTheAppliedHash(), TestHealth(), TestJoinEnrollsAndConsumesTheToken() (+22 more)

### Community 29 - "Command reference"
Cohesion: 0.05
Nodes (43): Command reference, Contents, meshctl agent join, meshctl agent reset, meshctl agent run, meshctl control, meshctl dns, meshctl exit (+35 more)

### Community 30 - "Operations"
Cohesion: 0.11
Nodes (18): 10. Backups, 11. When the control plane is down, 12. Troubleshooting, 13. Upgrading, 1. Run the control plane (Dokploy), 2. Enroll the hub nodes, 3. Swarm over the mesh, 4. Spokes and exits (+10 more)

### Community 31 - "harness"
Cohesion: 0.11
Nodes (3): brokenStream, countingDB, harness

### Community 32 - "runner"
Cohesion: 0.08
Nodes (10): pendingApply, runner, safeApply, statusDetail, kick(), oneLine(), drain(), TestSafeApplyStateMachine() (+2 more)

### Community 33 - "`internal/validate`"
Cohesion: 0.08
Nodes (27): Security invariants, `internal/validate`, TestTimestamp(), TestTimeZone(), Timestamp(), Arg(), DataDir(), isLoopbackHost() (+19 more)

### Community 34 - "Container"
Cohesion: 0.15
Nodes (6): fakeRuntime, clip(), Ring, Container, ContainerName, NamesRequest

### Community 35 - "agent/agent_test.go"
Cohesion: 0.09
Nodes (86): rig, Shared fixtures -- `internal/testfix`, enroll(), enrollAs(), eventually(), exitless(), freePort(), joinedTo() (+78 more)

### Community 36 - "testing.T"
Cohesion: 0.02
Nodes (114): Agent (`internal/agent/...`), TestIsPublic(), TestJoinValidatesBeforeCallingTheServer(), TestOneLine(), TestReportKeepsToTheServersLimits(), TestRestartNeedsAConfig(), TestRunNeedsAnEnrollment(), TestUpdateHint() (+106 more)

### Community 37 - "`internal/server/auth`"
Cohesion: 0.09
Nodes (44): Config, Params, `internal/server/auth`, New(), newRig(), TestAccountChangesEndSessions(), TestAccountManagementValidates(), TestAConfirmedEnrolmentClearsTheCounts() (+36 more)

### Community 38 - "`cmd/meshctl`"
Cohesion: 0.07
Nodes (65): TestAgentRunRuntimeSocket(), emptyDB(), passwords(), runWith(), shortDir(), startAdmin(), TestAgentJoinTakesTheTokenFromTheEnvironment(), TestAgentLog() (+57 more)

### Community 39 - "Registration"
Cohesion: 0.13
Nodes (13): Domain, fakeRegistrar, linkDomain, nrpt, Registration, resolved, parseServers(), serverList() (+5 more)

### Community 40 - ".exec"
Cohesion: 0.05
Nodes (12): newUUID(), mustAffect(), boolInt(), classify(), HashToken(), NewToken(), changed(), Session (+4 more)

### Community 41 - "`internal/server/store`"
Cohesion: 0.14
Nodes (46): `internal/server/store`, TestKeyHistory(), TestRestoreKeepsWhatTheNodeBrought(), addMesh(), TestMeshes(), TestMeshesAreApart(), TestNodeIDsAreNeverReused(), TestRecordsStayInTheirMesh() (+38 more)

### Community 42 - "Host"
Cohesion: 0.07
Nodes (21): link, stuckHost, peer(), AddrPort(), hexKey(), ParseUAPI(), uapiInt(), compareKeys() (+13 more)

### Community 43 - "netlinkNet"
Cohesion: 0.12
Nodes (11): netlinkNet, blackhole(), dropRoute(), dump(), family(), prefixOf(), proxy(), TestKernelShapes() (+3 more)

### Community 44 - "Sync"
Cohesion: 0.14
Nodes (32): Sysctls, NewNet(), TestTeardownFakes(), TestForHostWithoutIPv6(), Gateway(), Guard(), Owned(), parse() (+24 more)

### Community 45 - "DNS"
Cohesion: 0.13
Nodes (6): nameServer, DNS, TestDNS(), Want, newNameTable(), MeshName

### Community 46 - "Compile"
Cohesion: 0.09
Nodes (22): addrText(), contains(), merged(), ofFamily(), portText(), services(), admit(), walk() (+14 more)

### Community 49 - "lab"
Cohesion: 0.13
Nodes (6): 5. Day to day, host, lab, inNS(), ns(), uapiGet()

### Community 50 - "scanAll"
Cohesion: 0.11
Nodes (6): scanMesh(), ContainerName, scanAll(), scanUser(), AuditEntry, scanner

### Community 51 - "net.Conn"
Cohesion: 0.14
Nodes (9): cancelDB, watchdog, dial(), fits(), readFrame(), readHello(), unmapped(), Client (+1 more)

### Community 52 - "serveRuntime"
Cohesion: 0.20
Nodes (14): TestOpenRuntime(), Detect(), New(), Sockets(), inspectOf(), serveRuntime(), serveRuntimeOn(), TestDetect() (+6 more)

### Community 53 - "net/http.Handler"
Cohesion: 0.16
Nodes (12): Route, Rechecker, Add a command, Add a database migration, Add a validator, Add an agent API route, Add an apply step, Extending the code (+4 more)

### Community 54 - "testing.T"
Cohesion: 0.05
Nodes (96): prober, Add a web UI page, Keys and tokens, The web UI's pages (internal/server/ui), `internal/server/ui`, TestDefaultSocket(), listenPipe(), pipeName() (+88 more)

### Community 55 - "RenderSample"
Cohesion: 0.21
Nodes (12): SampleParams, NodeSamples(), parseSample(), TestNodeSamples(), TestSampleImage(), TestSamplesRefuseHostileValues(), TestWindowsSamples(), RenderSample() (+4 more)

### Community 56 - "net/netip.AddrPort"
Cohesion: 0.09
Nodes (7): TCPClient, tcpLeft, elsewhereConn, fakeConn, Listen(), ParseAddr(), Config

### Community 57 - "Client"
Cohesion: 0.12
Nodes (8): Client, Handlers, Session, apiError(), clip(), NamesResponse, ValidChallenge(), DroppedName

### Community 58 - "splitExit"
Cohesion: 0.10
Nodes (10): Family, adapterSlot(), defaultInterface(), unspecified(), exitHost, exitSocket, fakeNet, ipHelper (+2 more)

### Community 59 - "Net"
Cohesion: 0.17
Nodes (6): ensureAddr(), Net, Rule, Remove(), syncDropped(), syncRules()

### Community 60 - "dns_test.go"
Cohesion: 0.12
Nodes (35): nrptRule, desired(), domainName(), same(), answerOf(), ask(), meshDNS(), newRegistrar() (+27 more)

### Community 61 - "log/slog.Logger"
Cohesion: 0.20
Nodes (10): DB, Deps, Reconciler, Options, NewUserspace(), NewUserspace(), NewReconciler(), Hub() (+2 more)

### Community 62 - ".NodeByName"
Cohesion: 0.17
Nodes (12): Change, joinList(), DecodeSnapshot(), mustNode(), mustSnapshot(), TestDecodeSnapshotRefusesUnknownShapes(), TestNodeDualStackColumns(), TestNodeKeepalive() (+4 more)

### Community 63 - "Firewall"
Cohesion: 0.17
Nodes (11): applied, Firewall, policy, Runner, atLeast(), exitPolicy(), normalize(), relayPolicy() (+3 more)

### Community 64 - "with"
Cohesion: 0.07
Nodes (30): with, build-args, cache-from, cache-to, context, exit-code, fetch-depth, file (+22 more)

### Community 65 - "net/netip.Addr"
Cohesion: 0.07
Nodes (28): exitHost, exitHost, network, hostAddrs, nameTable, zone, Config and events, gateway() (+20 more)

### Community 66 - "PhoneConfig"
Cohesion: 0.25
Nodes (14): `internal/server/phone`, joinSet(), NewKey(), Render(), aliceKey(), dualPhone(), golden(), TestDualStackProfile() (+6 more)

### Community 67 - "UI"
Cohesion: 0.11
Nodes (18): asset(), hostOf(), New(), oldest(), validOrNot(), ago(), bytesize(), loadPages() (+10 more)

### Community 68 - "liveness"
Cohesion: 0.35
Nodes (6): live, liveness(), PeerAlive(), PeerSeen(), quietLimit(), TestPeerAlive()

### Community 69 - "`deploy`"
Cohesion: 0.18
Nodes (20): runScript(), TestInstallChangesOnlyTheMarkers(), TestInstallChecksTheDataDir(), TestInstallGolden(), TestInstallParses(), TestInstallPS1Parses(), TestInstallRefusesHostileValues(), testParams() (+12 more)

### Community 70 - "Security"
Cohesion: 0.12
Nodes (17): A node's agent as a Swarm service, Changes a node asks for, Container-mode agent, Contents, DNS, Interfaces the agent did not create, Security, Several meshes on one host (+9 more)

### Community 71 - "fetchwintun/main_test.go"
Cohesion: 0.20
Nodes (15): `internal/tools/fetchwintun`, Pin, Sum(), download(), extract(), fetch(), main(), run() (+7 more)

### Community 72 - "embed.go"
Cohesion: 0.36
Nodes (12): ComposeControl(), RenderInstall(), RenderInstallPS1(), renderPS1(), RenderReinstall(), RenderReinstallPS1(), renderShell(), RenderUninstall() (+4 more)

### Community 73 - ".FirstAdmin"
Cohesion: 0.11
Nodes (21): replayCache, Attempt, failures, hitWindow, Lockout, LockoutError, sgt(), RateLimiter (+13 more)

### Community 74 - "meshctl/main.go"
Cohesion: 0.09
Nodes (36): agentCommands(), argSynopsis(), commands(), flagName(), newFlags(), parseArgs(), parseFlags(), parsePrefixes() (+28 more)

### Community 76 - "Containers"
Cohesion: 0.12
Nodes (16): docWithSamples(), TestContainersDocSamples(), 1. The mesh network, once per host, 2. The agent, 3. A service on the mesh, 4. Docker Desktop on Windows, A client node on the host network, A host-mode node's containers (+8 more)

### Community 77 - "exprs"
Cohesion: 0.15
Nodes (11): markChain, buildMarks(), installMarks(), tagged(), build(), exprs(), ifname(), intervalAddrElems() (+3 more)

### Community 78 - ".readJSON"
Cohesion: 0.22
Nodes (3): Host, Refused, Session

### Community 80 - "netlinkPolicy"
Cohesion: 0.20
Nodes (7): netlinkPolicy, SlotOf(), dump(), family(), owned(), toRoute(), toRule()

### Community 81 - "Policy"
Cohesion: 0.12
Nodes (30): TestMarksWithoutPrivilege(), NewPolicy(), NewPolicy(), NewPolicy(), TestBuildBatch(), TestKernelNeedsPrivilege(), addrs(), Compile() (+22 more)

### Community 82 - "ns"
Cohesion: 0.13
Nodes (20): Contents, Coverage, End to end -- `test/e2e`, `internal/tools/vulnjudge`, Test catalogue, TestContainerNetworks(), TestDualStack(), deleteNamespaces() (+12 more)

### Community 83 - "cli"
Cohesion: 0.14
Nodes (39): `internal/server/api`, cli(), ErrorMessage(), TestAdminKeepalive(), TestAdminUDPRetry(), TestFailoverMovesRelays(), newReplayCache(), TestReplayCache() (+31 more)

### Community 84 - ".renderPolicies"
Cohesion: 0.08
Nodes (27): anyText(), listText(), newPolicyForm(), objectRows(), readPolicyForm(), readZoneForm(), ruleRows(), scheduleText() (+19 more)

### Community 85 - "newSplitExit"
Cohesion: 0.19
Nodes (21): capped, down(), hostRow(), meshRow(), newSplitExit(), onSplitExit(), TestDefaultInterface(), TestSplitExitClose() (+13 more)

### Community 86 - "log/slog.Logger"
Cohesion: 0.12
Nodes (12): Registrar, resolver, Service, Start, stop and remove an agent, New(), NewRegistrar(), NewRegistrar(), NewRegistrar() (+4 more)

### Community 87 - "io.Writer"
Cohesion: 0.10
Nodes (19): agentLog(), TestPrintEnrollmentInTheLocalZone(), dnsLine(), printExit(), printMesh(), udpRetryRow(), printChange(), printEnrollment() (+11 more)

### Community 88 - "nullInt"
Cohesion: 0.12
Nodes (6): ownKeepalive(), DNSRecord, restoredKeepalive(), nullInt(), nullStr(), Version

### Community 89 - "proto.NodeConfig"
Cohesion: 0.04
Nodes (17): asking, dialing, Engine, Result, rxSeen, forHost(), proxied(), askings() (+9 more)

### Community 90 - "7. Agent"
Cohesion: 0.25
Nodes (8): 7.1 WireGuard backend, 7.2 Routes, 7.3 Exit switching (spokes), 7.4 DNS, 7.5 Firewall rendering, 7.6 Local UI, 7.7 Platform packaging, 7. Agent

### Community 91 - "planner.Input"
Cohesion: 0.14
Nodes (15): activeAt(), zoneOf(), newPlan(), record(), ServerIPs(), checkSegmentation(), CompilePolicy(), newSegResolver() (+7 more)

### Community 92 - "MeshChange"
Cohesion: 0.22
Nodes (9): MeshChange, meshChange(), movePolicy(), place(), refKind(), rename(), saveAt(), setSegmentation() (+1 more)

### Community 93 - "WriteAtomic"
Cohesion: 0.15
Nodes (12): `internal/fsutil`, NewUserspace(), Ensure(), install(), renameRetrying(), syncDir(), TestRenameRetrying(), TestTransientRename() (+4 more)

### Community 94 - "Check"
Cohesion: 0.16
Nodes (18): PlanError, containers6(), Check(), checkContainers(), checkContainers6(), checkNode6(), sortedByID(), Compute() (+10 more)

### Community 95 - "tag.yml"
Cohesion: 0.07
Nodes (32): permissions, concurrency, cancel-in-progress, group, needs, uses, if, needs (+24 more)

### Community 96 - "Deps"
Cohesion: 0.12
Nodes (8): Sysctl, IPv6Host, rig, V6Support, New(), New(), Sysctl, Writer

### Community 97 - "env"
Cohesion: 0.20
Nodes (21): asAdmin(), dataHelp(), dirMesh(), givenDir(), installedDir(), joinedAt(), joinFlags(), meshDir() (+13 more)

### Community 98 - "userspace"
Cohesion: 0.05
Nodes (12): routedHost, blockingHost, Status, One image, two modes, adapterPart(), lookup(), adapterGUID(), DefaultRouter (+4 more)

### Community 99 - "fakeAgent"
Cohesion: 0.15
Nodes (3): laptop(), validStatus(), fakeAgent

### Community 100 - "Runtime"
Cohesion: 0.14
Nodes (5): clip(), meshFilter(), rig, Runtime, rig

### Community 101 - "`internal/proto`"
Cohesion: 0.05
Nodes (88): Options, ticketServer, `internal/proto`, Join(), New(), newPinging(), newClient(), newStallProxy() (+80 more)

### Community 102 - "ImageRef"
Cohesion: 0.29
Nodes (8): comparePreToken(), compareRelease(), isDigit(), parseRelease(), preToken(), SemVer(), TestVersionAndSemVer(), release

### Community 104 - "Deps"
Cohesion: 0.19
Nodes (13): Deps, Deps, Firewall, gate, MeshFirewall, Sysctls, TCPClient, TCPServer (+5 more)

### Community 105 - "PublishNames"
Cohesion: 0.18
Nodes (11): DNSEntry, NameEntry, NameSet, compareAddr(), containerAddr(), notContainerAddr(), PublishNames(), TestContainerAddr() (+3 more)

### Community 106 - "Service"
Cohesion: 0.06
Nodes (27): Access, DB, Pending, rig, Sealer, Service, resetTOTP(), fullExpiry() (+19 more)

### Community 107 - ".Segmentation"
Cohesion: 0.13
Nodes (11): policyNames(), DefaultPolicy(), LegacySegmentation(), splitList(), TestMigrationTurnsRulesIntoPolicies(), testSegmentation(), TestSegmentationRoundTrip(), TestSegmentationValidate() (+3 more)

### Community 108 - "Nodes"
Cohesion: 0.04
Nodes (75): Actor, apiError, IPv6Request, IPv6View, MeshAddRequest, MeshInfo, MeshList, MeshSetRequest (+67 more)

### Community 109 - "samples_test.go"
Cohesion: 0.27
Nodes (12): block, checkComposeSample(), checkKubeSample(), checkRunSample(), checkStackSample(), dig(), docBlocks(), mountsMachineID() (+4 more)

### Community 110 - "meshctl"
Cohesion: 0.29
Nodes (7): Building, Contents, Documentation, How it fits together, meshctl, Quick start, Status

### Community 111 - "Agent protocol"
Cohesion: 0.15
Nodes (13): Agent protocol, Apply (agent), Container names, Contents, Errors, Join, Local API, Mesh view (+5 more)

### Community 112 - "github.com/hafio/vpn-mesh-utility/internal/server/store.Segmentation"
Cohesion: 0.22
Nodes (9): segLiteral, segDoc, segLiterals(), plannerSegmentation(), PolicyZone(), ReadSegmentation(), TestSegmentationFile(), WriteSegmentation() (+1 more)

### Community 113 - "CLAUDE.md"
Cohesion: 0.29
Nodes (6): Determinism and goldens, graphify, Style, What this repo is, Which model a sub-agent runs on, You do not run the gates

### Community 114 - "env"
Cohesion: 0.10
Nodes (21): env, BINARIES, BUILD_TARGETS, DIGEST, DOCKERFILE, GH_TOKEN, IMAGE, LATEST (+13 more)

### Community 115 - "Store"
Cohesion: 0.16
Nodes (12): TestMigrationMakesMeshOne(), loadMigrations(), insertAt5(), openAt(), openBeforeM8(), openWith(), TestMigrationGivesTheMeshAKeepalive(), TestMigrationGivesTheMeshAUDPRetry() (+4 more)

### Community 116 - "8. Server"
Cohesion: 0.40
Nodes (5): 8.1 Storage, 8.2 Data model, 8.3 Web UI, 8.4 Authentication, 8. Server

### Community 117 - "otherPolicy"
Cohesion: 0.17
Nodes (3): otherPolicy, uplink(), withoutMarks()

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

### Community 124 - "context.Context"
Cohesion: 0.07
Nodes (17): AdminClient, NodeAddRequest, NodeSetRequest, SegmentView, UDPRetryAsk, ZoneView, watchingFirewall, Source (+9 more)

### Community 125 - "archtest.go"
Cohesion: 0.23
Nodes (11): Rule, Violation, Packages, and which way they may import, `internal/archtest`, Check(), importsOf(), ModuleRoot(), TestCheckerCatchesViolations() (+3 more)

### Community 128 - "setupUserGrant"
Cohesion: 0.35
Nodes (11): TestControlDataDefault(), controlData(), newPassword(), openUsers(), passwdUser(), setupUser(), setupUserAdd(), setupUserGrant() (+3 more)

### Community 129 - "dial_test.go"
Cohesion: 0.19
Nodes (19): fakeNet, routes, New(), addrs(), controlPlane(), dialProved(), get(), portal() (+11 more)

### Community 130 - "Slot"
Cohesion: 0.11
Nodes (10): deaf, Priorities(), TestSlotOf(), NewKernel(), NewKernel(), SysctlKeys(), Slot, InterfaceSlot() (+2 more)

### Community 131 - "binaries"
Cohesion: 0.25
Nodes (8): if, needs, runs-on, strategy, binaries, target, fail-fast, matrix

### Community 133 - "Critical review - vpn-mesh-utility (meshctl)"
Cohesion: 0.17
Nodes (11): Accepted (not re-litigated), Coverage, CR-0010 [major] [new] Linux exit mode may cut itself off on hosts with strict reverse path filtering, CR-0017 [minor] [new] After a network change on Windows the tunnel socket may stay blocked while the drift check reports success, CR-0030 [minor] [new] dev.ps1 may not build a Linux binary under Windows PowerShell 5.1, Critical review - vpn-mesh-utility (meshctl), Dynamic checks, Fixed since last report (+3 more)

### Community 134 - "Ruleset"
Cohesion: 0.10
Nodes (8): TestKernelHoldsOneTable(), conn(), Chain, Enforcer, Kernel, nftKernel, noKernel, Ruleset

### Community 136 - "net.Conn"
Cohesion: 0.14
Nodes (8): attempt, Dialer, ownConn, watched, through(), refused(), sameHost(), usable()

### Community 141 - ".settings"
Cohesion: 0.23
Nodes (9): RecordRequest, meshCIDR(), checkDNS(), DNSName(), Domains(), TestDNSName(), TestDomains(), TestZone() (+1 more)

### Community 142 - "Run"
Cohesion: 0.05
Nodes (52): enroll(), bypass(), controlBypass(), controlNetDialer(), hostname(), meshKey(), Reset(), Run() (+44 more)

### Community 144 - "net/http.Handler"
Cohesion: 0.20
Nodes (9): distHarness(), TestDownloadsServeOnlyAllowlistedNames(), TestInstallPS1PinsTheChecksum(), TestInstallScriptFailsWithoutChecksums(), TestInstallScriptPinsTheChecksums(), Routes(), TestRoutesSendTheAPIPathsToTheAPI(), staticHandler() (+1 more)

### Community 145 - "printRetry"
Cohesion: 0.29
Nodes (7): printRetry(), TestPrintRetry(), andList(), connection(), retryFlash(), TestConnection(), peerRow

### Community 151 - "ServiceEntry"
Cohesion: 0.24
Nodes (8): Service, mergePorts(), mergeServices(), Ref(), ServiceEntry(), TestRef(), TestServiceEntry(), portRange

### Community 152 - "Findings by area"
Cohesion: 0.20
Nodes (10): build, conventions, CR-0001 [minor] [new] The node edit page writes back every field, so a stale form undoes concurrent changes, CR-0027 [minor] [new] A failed update on Windows leaves the other meshes' agents stopped, and a second run does not start them, CR-0028 [minor] [new] uninstall.sh does not stop an agent that is between two restarts, CR-0039 [minor] [new] screenshot.png in the working tree shows the live hubs' addresses and public keys, CR-0040 [nit] [new] docs/test.md names a test that does not exist, design (+2 more)

### Community 153 - ".Reach"
Cohesion: 0.33
Nodes (5): ReachRequest, ReachResult, matrixCell, matrixRow, reachView

### Community 154 - "hostid.go"
Cohesion: 0.50
Nodes (5): source, clean(), fromFile(), sources(), sources()

### Community 155 - "correctness"
Cohesion: 0.25
Nodes (8): correctness, CR-0002 [blocker] [new] A correct password clears the count of wrong authenticator codes, so the second factor has no limit, CR-0003 [major] [new] A version that only turns containers on or off is shown as no change and cannot be rolled back in the web UI, CR-0004 [minor] [new] A rollback or import is refused when an address moved from one node to another, CR-0005 [minor] [new] Hubs with only an IPv6 endpoint never fail over and cannot serve phones, CR-0006 [major] [new] A failing mesh firewall step leaves the new peers, routes and forwarding live without their policy, CR-0008 [minor] [new] The overlap check tells a user of one mesh the names, networks and domains of the others, CR-0009 [minor] [new] The agent remembers a control plane address at the TCP connect, before TLS proves whose it is

### Community 156 - "`internal/server` and `internal/server/export`"
Cohesion: 0.08
Nodes (46): `internal/server` and `internal/server/export`, Document, NewNodes(), LoadOrCreateKey(), TestLoadOrCreateKey(), FromSnapshot(), Read(), legacy() (+38 more)

### Community 157 - "contents_test.go"
Cohesion: 0.57
Nodes (6): docFiles(), heading(), slug(), TestDocsOpenWithContents(), TestWithContents(), withContents()

### Community 158 - "cicd"
Cohesion: 0.29
Nodes (7): cicd, CR-0021 [minor] [new] The release binaries take their version from git describe, not from the tag, CR-0022 [minor] [new] The release image gets its public tags before the scan and the binaries job have passed, CR-0023 [minor] [new] Trivy runs as an unpinned latest image with the Docker socket, CR-0024 [minor] [new] A failed cov run forgets the coverage floor, CR-0025 [minor] [new] dev.ps1 accepts task names dev.sh refuses and shows no output until a tool ends, CR-0026 [nit] [new] The Windows leg of CI runs the tests without the race detector

### Community 159 - "resilience"
Cohesion: 0.29
Nodes (7): CR-0011 [major] [new] Password hashing runs inside the only database transaction, so sign-in requests can stall the control plane, CR-0012 [minor] [new] The heartbeat loop waits for a session, which stops endpoint failover, the TCP fallback and hub probes, CR-0013 [major] [new] A cached config that fails to apply at start is not tried again while the control plane is away, CR-0014 [minor] [new] One mesh whose plan has errors stops relay failover for the meshes after it, CR-0015 [minor] [new] A heartbeat is dropped whole when its address families cannot be written, CR-0016 [minor] [new] The TCP fallback listener stops at the first Accept error, resilience

### Community 161 - "NewHub"
Cohesion: 0.33
Nodes (7): NewHub(), closed(), TestHubDeliversChallenges(), TestHubDeliversUDPRetries(), TestHubLatestWins(), TestHubNudgesEveryStream(), TestHubReplacesKicksAndCloses()

### Community 162 - "Agent service (systemd)"
Cohesion: 0.40
Nodes (6): hereDoc(), TestInstallDataDropIn(), TestInstallDataRecord(), TestUnitPosture(), SystemdUnit(), Agent service (systemd)

### Community 163 - "interfaces"
Cohesion: 0.40
Nodes (5): CR-0031 [nit] [new] `meshctl node rm` and `node token` act at once, where the web UI asks, CR-0032 [minor] [new] The user commands ignore MESHCTL_DATA and create a new database in the wrong place, CR-0033 [minor] [new] An agent newer than the control plane can lose its heartbeats to an unknown field, CR-0034 [nit] [new] `agent run --status-every` takes values it then ignores, interfaces

### Community 164 - "observability"
Cohesion: 0.40
Nodes (5): CR-0035 [minor] [new] The agent does not log that a hub or its exit went silent when there is one way to it, CR-0036 [minor] [new] Failed sign-ins and lockouts leave no trace, CR-0037 [nit] [new] A refused agent request is logged without the node or the address it came from, CR-0038 [nit] [new] Falling back to a remembered control plane address is logged only at debug, observability

### Community 165 - "Developer guide"
Cohesion: 0.33
Nodes (6): Contents, Dev script tasks, Developer guide, Goldens, Releases, Toolchain

### Community 166 - "tests"
Cohesion: 0.50
Nodes (4): CR-0018 [minor] [new] The Windows exit-mode sequence that fixes the routing loop has no tests, CR-0019 [minor] [new] No test notices when the control plane connection stops bypassing a dead exit, CR-0020 [nit] [new] The tests of the web UI scripts compare source text, tests

### Community 167 - "download.js"
Cohesion: 0.83
Nodes (3): save(), savePicture(), saveText()

### Community 168 - "steps"
Cohesion: 0.20
Nodes (16): steps, steps, plan, latest, ship_binaries, ship_image, outputs, runs-on (+8 more)

### Community 170 - "newQR"
Cohesion: 0.67
Nodes (3): newQR(), phoneData, qrCode

### Community 172 - ".nodeView"
Cohesion: 0.10
Nodes (20): ContainerNetwork, CopyInfo, NodeDetail, NodeInfo, NodeList, PeerInfo, PhoneProfile, ImageRef() (+12 more)

### Community 175 - "nodeRow"
Cohesion: 0.40
Nodes (5): dashboardData, nodeForm, nodeRow, nodesData, peerSeen

## Knowledge Gaps
- **2 isolated node(s):** `github.com/hafio/vpn-mesh-utility`, `NO_COLOR`
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 535 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **29 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `17. Amendments` connect `ui` to ``internal/validate``, `Slot`, `net/netip.Addr`, `meshctl — Design Spec`, `.Segmentation`, `Containers`, `samples_test.go`, `Run`, `usagef`, `direct_test.go`?**
  _High betweenness centrality (0.027) - this node is a cross-community bridge._
- **Are the 385 inferred relationships involving `Agent (`internal/agent/...`)` (e.g. with `.SetFail()` and `.SetFail()`) actually correct?**
  _`Agent (`internal/agent/...`)` has 385 INFERRED edges - model-reasoned connections that need verification._
- **What connects `github.com/hafio/vpn-mesh-utility`, `NO_COLOR` to the rest of the system?**
  _2 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `ui/ui_test.go` be split into smaller, more focused modules?**
  _Cohesion score 0.07229086107705367 - nodes in this community are weakly interconnected._
- **Why does `Slot` connect `Slot` to `ui/ui_test.go`, `Name`, `Run`, `api`, `usagef`, `Sync`, `ui`, `testing.T`, `Registration`, `Host`, `netlinkNet`, `Sync`, `proto.Role`, `serveRuntime`, `splitExit`, `Net`, `dns_test.go`, `Firewall`, `net/netip.Addr`, `netlinkPolicy`, `newSplitExit`, `log/slog.Logger`, `proto.NodeConfig`, `planner.Input`, `Deps`, ``internal/proto``, `Deps`, `Nodes`, `otherPolicy`, `direct_test.go`?**
  _High betweenness centrality (0.027) - this node is a cross-community bridge._
- **Should `WGKey` be split into smaller, more focused modules?**
  _Cohesion score 0.09779825908858167 - nodes in this community are weakly interconnected._
- **Why does `meshctl — Design Spec` connect `meshctl — Design Spec` to `README.md`, `ui`, `7. Agent`, `8. Server`?**
  _High betweenness centrality (0.026) - this node is a cross-community bridge._