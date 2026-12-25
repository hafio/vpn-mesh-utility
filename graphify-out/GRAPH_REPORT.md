# Graph Report - vpn-mesh-utility  (2026-12-25)

## Corpus Check
- 388 files · ~495,217 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 24 file(s) not represented in the graph (top: .tmpl 18, (none) 5, .service 1)

## Summary
- 4589 nodes · 22685 edges · 173 communities (144 shown, 29 thin omitted)
- Extraction: 85% EXTRACTED · 15% INFERRED · 0% AMBIGUOUS · INFERRED: 3466 edges (avg confidence: 0.87)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `73af389c`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- ui/ui_test.go
- WGKey
- env
- Schedule
- htmx.min.js
- Name
- meshctl — Design Spec
- segResolver
- dev.sh
- dev.ps1
- fakeServer
- TestControlComposePosture
- relay_test.go
- github.com/hafio/vpn-mesh-utility
- Node
- `internal/server/api`
- api
- firewall/firewall_test.go
- planner_test.go
- net.Listener
- meshctl/docs_test.go
- Sync
- net/netip.Prefix
- Net
- time.Time
- net/http.Request
- tunnel
- Snapshot
- storeNode
- Command reference
- Operations
- harness
- runner
- time.Time
- Container
- agent/agent_test.go
- testing.T
- `internal/server/auth`
- `cmd/meshctl`
- `internal/proto`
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
- Key
- serveRuntime
- net/http.Handler
- `internal/server/ui`
- RenderSample
- net/netip.AddrPort
- Client
- .AddMesh
- Net
- meshDNS
- log/slog.Logger
- NodeInfo
- Firewall
- Store
- net/netip.Addr
- PhoneConfig
- UI
- liveness
- `deploy`
- Security
- fetchwintun/main_test.go
- embed.go
- AgentSession
- commands.go
- Hub
- Containers
- Registration
- .readJSON
- service_windows.go
- resolved
- Policy
- ns
- cli
- .renderPolicies
- syncBuffer
- Service
- io.Writer
- .InsertNode
- NodeConfig
- 7. Agent
- .NodeByName
- MeshChange
- WriteAtomic
- alloc.go
- sync.Mutex
- .file
- onlyMesh
- userspace
- fakeAgent
- Handler
- Session
- ImageRef
- Deps
- PublishNames
- Service
- printStatus
- Nodes
- samples_test.go
- meshctl
- Agent protocol
- github.com/hafio/vpn-mesh-utility/internal/server/store.Segmentation
- CLAUDE.md
- .Set
- rig
- 8. Server
- loadMigrations
- copy
- versionData
- forms.js
- `internal/server` and `internal/server/export`
- direct_test.go
- entry
- .do
- archtest.go
- TestMain
- AdminError
- TestPageGoldens
- dial_test.go
- Slot
- AdminClient
- wgdev
- Critical review - vpn-mesh-utility (meshctl)
- Kernel
- Refusal
- Dialer
- NewNet
- Error
- NewNet
- Refusal
- AliveRequest
- Run
- usageError
- .nodeView
- NewKernel
- StatusError
- Error
- NewKernel
- StepError
- Deps
- Findings by area
- .Reach
- Server
- correctness
- time.Location
- contents_test.go
- cicd
- resilience
- logs
- NewHub
- connection
- interfaces
- observability
- 6. Control plane
- tests
- download.js
- fakeAgent
- service_other.go
- newQR
- droppedLogs

## God Nodes (most connected - your core abstractions)
1. `Agent (`internal/agent/...`)` - 339 edges
2. `ui` - 111 edges
3. ``internal/server/api`` - 108 edges
4. `ServerConfig()` - 93 edges
5. `Slot` - 86 edges
6. `Session` - 86 edges
7. `env` - 75 edges
8. `newHarness()` - 75 edges
9. `api` - 65 edges
10. `NodeConfig` - 63 edges

## Surprising Connections (you probably didn't know these)
- `Mesh view` --references--> `NodeConfig`  [INFERRED]
  docs/agent-protocol.md → internal/proto/config.go
- `2. Enroll the hub nodes` --references--> `ui`  [INFERRED]
  docs/operations.md → internal/server/ui/phone.go
- `Packages, and which way they may import` --references--> `TestModuleBoundaries()`  [INFERRED]
  CLAUDE.md → internal/archtest/archtest_test.go
- `A node's agent as a Swarm service` --references--> `checkStackSample()`  [INFERRED]
  docs/security.md → deploy/samples_test.go
- `The host firewall` --references--> `TestForwardingPolicies()`  [INFERRED]
  docs/security.md → internal/agent/firewall/firewall_test.go

## Import Cycles
- 2-file cycle: `internal/agent/apply/apply_test.go -> internal/agent/apply/probe_test.go -> internal/agent/apply/apply_test.go`
- 2-file cycle: `internal/proto/config_test.go -> internal/testfix/testfix.go -> internal/proto/config_test.go`
- 2-file cycle: `internal/proto/sign_test.go -> internal/testfix/testfix.go -> internal/proto/sign_test.go`
- 3-file cycle: `internal/proto/names_test.go -> internal/proto/policy_test.go -> internal/testfix/trust.go -> internal/proto/names_test.go`
- 3-file cycle: `internal/proto/names_test.go -> internal/proto/session_test.go -> internal/testfix/trust.go -> internal/proto/names_test.go`
- 3-file cycle: `internal/proto/names_test.go -> internal/proto/sign_test.go -> internal/testfix/trust.go -> internal/proto/names_test.go`
- 3-file cycle: `internal/proto/names_test.go -> internal/proto/trust_test.go -> internal/testfix/trust.go -> internal/proto/names_test.go`
- 3-file cycle: `internal/proto/sse_test.go -> internal/proto/trust_test.go -> internal/testfix/trust.go -> internal/proto/sse_test.go`
- 3-file cycle: `internal/proto/names_test.go -> internal/proto/policy_test.go -> internal/testfix/testfix_test.go -> internal/proto/names_test.go`
- 3-file cycle: `internal/proto/names_test.go -> internal/proto/session_test.go -> internal/testfix/testfix_test.go -> internal/proto/names_test.go`
- 3-file cycle: `internal/proto/names_test.go -> internal/proto/sign_test.go -> internal/testfix/testfix_test.go -> internal/proto/names_test.go`
- 3-file cycle: `internal/proto/names_test.go -> internal/proto/trust_test.go -> internal/testfix/testfix_test.go -> internal/proto/names_test.go`
- 3-file cycle: `internal/proto/sse_test.go -> internal/proto/trust_test.go -> internal/testfix/testfix_test.go -> internal/proto/sse_test.go`
- 3-file cycle: `internal/proto/config_test.go -> internal/proto/sign_test.go -> internal/testfix/testfix.go -> internal/proto/config_test.go`
- 3-file cycle: `internal/proto/sign_test.go -> internal/proto/trust_test.go -> internal/testfix/testfix.go -> internal/proto/sign_test.go`
- 3-file cycle: `internal/proto/sse_test.go -> internal/proto/trust_test.go -> internal/testfix/testfix.go -> internal/proto/sse_test.go`
- 3-file cycle: `internal/agent/agentfake/agentfake.go -> internal/agent/wg/userspace_windows.go -> internal/agent/routes/routes_test.go -> internal/agent/agentfake/agentfake.go`
- 3-file cycle: `internal/agent/agentfake/agentfake.go -> internal/agent/containers/net_linux.go -> internal/agent/routes/routes_test.go -> internal/agent/agentfake/agentfake.go`
- 3-file cycle: `internal/agent/agentfake/agentfake.go -> internal/agent/containers/net_linux_test.go -> internal/agent/routes/routes_test.go -> internal/agent/agentfake/agentfake.go`
- 3-file cycle: `internal/agent/agentfake/agentfake.go -> internal/agent/exitmode/policy_linux.go -> internal/agent/routes/routes_test.go -> internal/agent/agentfake/agentfake.go`

## Communities (173 total, 29 thin omitted)

### Community 0 - "ui/ui_test.go"
Cohesion: 0.08
Nodes (22): linkDNS, DNSRecord, FirewallRule, Node, dashboardData, logsData, meshRow, peerRow (+14 more)

### Community 1 - "WGKey"
Cohesion: 0.09
Nodes (66): prober, rig, TestNodePhone(), TestNodeShowAnEnrolledServer(), TestImportIntoAMesh(), TestNodeRetryUDP(), TestExitFollowsTheControlPlanesAddress(), TestProxyLoopAppliesAgain() (+58 more)

### Community 2 - "env"
Cohesion: 0.14
Nodes (61): checkMachineIDFile(), dataHelp(), dirMesh(), givenDir(), installedDir(), joinFlags(), machineIDFlag(), meshFlags() (+53 more)

### Community 3 - "Schedule"
Cohesion: 0.11
Nodes (15): Matrix, MatrixCell, The mesh firewall, PolicyRule, Schedule, Clock(), Window, Schedule() (+7 more)

### Community 4 - "htmx.min.js"
Cohesion: 0.08
Nodes (103): A(), Ae(), an(), at(), B(), Be(), bn(), bt() (+95 more)

### Community 5 - "Name"
Cohesion: 0.05
Nodes (76): RecordRequest, Security invariants, `internal/validate`, check(), ParseRole(), validateMeshNames(), newNode(), validateSet() (+68 more)

### Community 6 - "meshctl — Design Spec"
Cohesion: 0.11
Nodes (18): 10. Requirements, 11. CLI reference, 12. Deployment, 13. Build, 14. Swarm notes (informational, not managed by meshctl), 15. Milestones, 16. Open questions, 1. Problem (+10 more)

### Community 7 - "segResolver"
Cohesion: 0.15
Nodes (11): Service, hosts(), mergePorts(), mergeServices(), parseSpans(), portRange, Segmentation, segResolver (+3 more)

### Community 8 - "dev.sh"
Cohesion: 0.14
Nodes (31): finish(), has_linux_docker(), log_init(), logline(), main(), NO_COLOR, dev.sh script, build_image() (+23 more)

### Community 9 - "dev.ps1"
Cohesion: 0.15
Nodes (34): Get-HostArch(), Get-HostOs(), Get-Log(), Get-Now(), Get-Text(), Invoke-TrivyImage(), Build-Image(), Build-One() (+26 more)

### Community 10 - "fakeServer"
Cohesion: 0.17
Nodes (4): fakeServer, newFakeServer(), Definitive(), SignRefusal()

### Community 11 - "TestControlComposePosture"
Cohesion: 0.31
Nodes (11): checkPosture(), controlEnv(), keys(), sameSet(), service(), startHealth(), TestControlComposePosture(), TestControlStackPosture() (+3 more)

### Community 12 - "relay_test.go"
Cohesion: 0.16
Nodes (25): NewClient(), dropAll(), TestClientApply(), TestClientCarriesDatagrams(), TestClientDialsAgainAfterALoss(), TestClientWaitsBeforeDiallingAgain(), clientTLS(), addrOf() (+17 more)

### Community 14 - "Node"
Cohesion: 0.15
Nodes (12): Sysctls, checkUsable(), ContainerNetwork(), endpoints(), record(), sortPeers(), sortPrefixes(), fam (+4 more)

### Community 15 - "`internal/server/api`"
Cohesion: 0.11
Nodes (45): `internal/server/api`, adminCall(), TestAdminAddIssuesAToken(), TestAdminAddRefusesBadInput(), TestAdminClientOverTheSocket(), TestAdminContainerMode(), TestAdminErrorCodes(), TestAdminPlanErrorsChangeNothing() (+37 more)

### Community 16 - "api"
Cohesion: 0.09
Nodes (16): api, Nodes, Signed, hostFamilies(), decodeJSON(), readBody(), writeJSON(), readSums() (+8 more)

### Community 17 - "firewall/firewall_test.go"
Cohesion: 0.19
Nodes (30): fakeRunner, appliedHost(), encodeCalls(), freshHost(), golden(), newFirewall(), policyInfo(), removable() (+22 more)

### Community 18 - "planner_test.go"
Cohesion: 0.09
Nodes (55): Add a topology rule, `internal/server/planner`, activeAt(), zoneOf(), Compute(), newPlan(), ServerIPs(), deliver() (+47 more)

### Community 19 - "net.Listener"
Cohesion: 0.16
Nodes (10): bindBoth(), bindPair(), Listen(), dial(), isPipe(), Listen(), listenSocket(), Listen() (+2 more)

### Community 20 - "meshctl/docs_test.go"
Cohesion: 0.14
Nodes (23): flagName(), cell(), envDoc(), renderCommands(), sentence(), startFlag(), TestCommandsDoc(), TestContainersDocNamesRealVariables() (+15 more)

### Community 21 - "Sync"
Cohesion: 0.06
Nodes (18): IPv6Host, Family, netlinkPolicy, otherPolicy, Policy, Sysctl, mutate(), Policy (+10 more)

### Community 22 - "net/netip.Prefix"
Cohesion: 0.09
Nodes (20): network, Config and events, Routes, gateway(), host(), index(), NewTable(), route() (+12 more)

### Community 24 - "time.Time"
Cohesion: 0.12
Nodes (9): Failover, hubMove, hubState, hitWindow, Exec, TestJudgeHubs(), RateLimiter, NewRateLimiter() (+1 more)

### Community 25 - "net/http.Request"
Cohesion: 0.08
Nodes (22): 17. Amendments, TestCookieAndCSRF(), ClearCookie(), CookieValue(), Session, SetCookie(), meshChanged(), group() (+14 more)

### Community 26 - "tunnel"
Cohesion: 0.17
Nodes (10): fakeNet, dial(), fits(), readFrame(), sendFrame(), writeFrame(), unmapped(), Client (+2 more)

### Community 27 - "Snapshot"
Cohesion: 0.10
Nodes (23): `internal/server/versions`, DecodeSnapshot(), restoredKeepalive(), snapNode(), TestDecodeSnapshotRefusesUnknownShapes(), Compare(), describeDNS(), fields() (+15 more)

### Community 28 - "storeNode"
Cohesion: 0.15
Nodes (34): joinBody(), postJoin(), serve(), signed(), storeNode(), TestConfigAnswers304ForTheAppliedHash(), TestEventsEndAtAFailedSend(), TestHealth() (+26 more)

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
Cohesion: 0.11
Nodes (8): pendingApply, runner, safeApply, kick(), oneLine(), drain(), TestSafeApplyStateMachine(), SignedBody

### Community 33 - "time.Time"
Cohesion: 0.13
Nodes (9): replayCache, failures, Lockout, LockoutError, ago(), meshSeen(), CanonicalRequest(), record() (+1 more)

### Community 34 - "Container"
Cohesion: 0.18
Nodes (5): fakeRuntime, Container, Source, ContainerName, NamesRequest

### Community 35 - "agent/agent_test.go"
Cohesion: 0.09
Nodes (78): rig, Shared fixtures -- `internal/testfix`, enroll(), enrollAs(), eventually(), freePort(), joinedTo(), newDir() (+70 more)

### Community 36 - "testing.T"
Cohesion: 0.03
Nodes (150): TestStatusAndAgentHealthcheck(), TestLogsCommand(), TestHealthcheckStart(), TestUICommand(), Agent (`internal/agent/...`), `internal/archtest`, TestIsPublic(), TestJoinValidatesBeforeCallingTheServer() (+142 more)

### Community 37 - "`internal/server/auth`"
Cohesion: 0.07
Nodes (45): Config, Params, rig, Sealer, `internal/server/auth`, New(), newRig(), TestAccountChangesEndSessions() (+37 more)

### Community 38 - "`cmd/meshctl`"
Cohesion: 0.09
Nodes (51): TestAgentRunRuntimeSocket(), enroll(), passwords(), runWith(), shortDir(), startAdmin(), TestAgentLog(), TestAgentReset() (+43 more)

### Community 39 - "`internal/proto`"
Cohesion: 0.04
Nodes (92): Options, ticketServer, TestAgentJoinTakesTheTokenFromTheEnvironment(), `internal/proto`, signed(), TestDefaultSocket(), Join(), New() (+84 more)

### Community 40 - ".exec"
Cohesion: 0.05
Nodes (11): newUUID(), mustAffect(), boolInt(), classify(), HashToken(), NewToken(), changed(), Machine (+3 more)

### Community 41 - "`internal/server/store`"
Cohesion: 0.15
Nodes (42): `internal/server/store`, TestKeyHistory(), TestRestoreKeepsWhatTheNodeBrought(), addMesh(), TestMeshes(), TestNodeIDsAreNeverReused(), TestRecordsStayInTheirMesh(), TestServerSettings() (+34 more)

### Community 42 - "Host"
Cohesion: 0.10
Nodes (8): routedHost, link, Host, SyncAddrs(), SyncLink(), Change, Host, PeerChange

### Community 43 - "netlinkNet"
Cohesion: 0.09
Nodes (13): netlinkNet, blackhole(), dropRoute(), dump(), family(), prefixOf(), proxy(), TestKernelShapes() (+5 more)

### Community 44 - "Sync"
Cohesion: 0.12
Nodes (35): Sysctls, NewNet(), pfx(), TestNetHasKernelSemantics(), TestTeardownFakes(), TestForHostWithoutIPv6(), Gateway(), Guard() (+27 more)

### Community 45 - "DNS"
Cohesion: 0.11
Nodes (5): nameServer, DNS, DNS, Want, MeshName

### Community 46 - "Compile"
Cohesion: 0.09
Nodes (25): addrs(), addrText(), contains(), merged(), ofFamily(), portText(), services(), inRanges() (+17 more)

### Community 49 - "lab"
Cohesion: 0.13
Nodes (4): 5. Day to day, lab, inNS(), uapiGet()

### Community 50 - "scanAll"
Cohesion: 0.15
Nodes (5): ContainerName, scanNode(), scanAll(), AuditEntry, scanner

### Community 51 - "Key"
Cohesion: 0.12
Nodes (26): hexKey(), ParseUAPI(), getAnswer(), hexOf(), pfxs(), TestParseUAPI(), TestParseUAPIRejectsMalformedValues(), TestUAPISetGolden() (+18 more)

### Community 52 - "serveRuntime"
Cohesion: 0.20
Nodes (14): TestOpenRuntime(), Detect(), New(), Sockets(), inspectOf(), serveRuntime(), serveRuntimeOn(), TestDetect() (+6 more)

### Community 53 - "net/http.Handler"
Cohesion: 0.11
Nodes (21): Route, route, Add a command, Add a database migration, Add a validator, Add an agent API route, Contents, Dev script tasks (+13 more)

### Community 54 - "`internal/server/ui`"
Cohesion: 0.12
Nodes (31): Keys and tokens, `internal/server/ui`, TestFirewallPages(), TestNodeGroupsOnPages(), TestAccessByGrant(), TestHomeWithoutMeshes(), TestMeshPages(), TestPhonePage() (+23 more)

### Community 55 - "RenderSample"
Cohesion: 0.16
Nodes (13): Sample, SampleParams, ImageRef(), NodeSamples(), parseSample(), TestNodeSamples(), TestSampleImage(), TestWindowsSamples() (+5 more)

### Community 56 - "net/netip.AddrPort"
Cohesion: 0.12
Nodes (5): TCPClient, TCPServer, TCPClient, TCPServer, TestTCPFakes()

### Community 57 - "Client"
Cohesion: 0.13
Nodes (7): Session, apiError(), clip(), NamesResponse, ValidChallenge(), DroppedName, StatusResponse

### Community 58 - ".AddMesh"
Cohesion: 0.14
Nodes (17): MeshInfo, MeshList, meshSpace, SoleMesh(), checkApart(), clash(), freeCIDR(), freeSlot() (+9 more)

### Community 59 - "Net"
Cohesion: 0.14
Nodes (7): ensureAddr(), Net, Rule, Remove(), syncDropped(), syncProxies(), syncRules()

### Community 60 - "meshDNS"
Cohesion: 0.18
Nodes (23): answerOf(), ask(), meshDNS(), newRegistrar(), query(), TestNewZoneRejects(), TestServiceAnswersAndRegisters(), TestServiceAnswersOverIPv6() (+15 more)

### Community 61 - "log/slog.Logger"
Cohesion: 0.10
Nodes (12): watchdog, fakeConn, Options, readHello(), NewUserspace(), NewUserspace(), NewReconciler(), Config (+4 more)

### Community 62 - "NodeInfo"
Cohesion: 0.14
Nodes (10): ContainerNetwork, CopyInfo, NodeDetail, NodeList, PhoneProfile, addresses(), keepaliveRow(), phoneState() (+2 more)

### Community 63 - "Firewall"
Cohesion: 0.17
Nodes (11): applied, Firewall, policy, Runner, atLeast(), exitPolicy(), normalize(), relayPolicy() (+3 more)

### Community 64 - "Store"
Cohesion: 0.10
Nodes (17): policyNames(), TestMigrationMakesMeshOne(), LegacySegmentation(), splitList(), insertAt5(), openAt(), TestMigrationGivesTheMeshAKeepalive(), TestMigrationGivesTheMeshAUDPRetry() (+9 more)

### Community 65 - "net/netip.Addr"
Cohesion: 0.09
Nodes (23): exitHost, exitHost, hostAddrs, nameTable, zone, records(), firstAddr(), isPublic() (+15 more)

### Community 66 - "PhoneConfig"
Cohesion: 0.25
Nodes (14): `internal/server/phone`, joinSet(), NewKey(), Render(), aliceKey(), dualPhone(), golden(), TestDualStackProfile() (+6 more)

### Community 67 - "UI"
Cohesion: 0.11
Nodes (14): asset(), hostOf(), New(), oldest(), validOrNot(), bytesize(), loadPages(), prefsFlash() (+6 more)

### Community 68 - "liveness"
Cohesion: 0.25
Nodes (7): live, PeerInfo, liveness(), PeerAlive(), PeerSeen(), quietLimit(), TestPeerAlive()

### Community 69 - "`deploy`"
Cohesion: 0.18
Nodes (26): hereDoc(), mustRead(), runScript(), TestImageDataDir(), TestInstallChangesOnlyTheMarkers(), TestInstallChecksTheDataDir(), TestInstallDataDropIn(), TestInstallDataRecord() (+18 more)

### Community 70 - "Security"
Cohesion: 0.11
Nodes (18): TestSamplesRefuseHostileValues(), A node's agent as a Swarm service, A node's container on the host network (the NAS), Changes a node asks for, Container-mode agent, Contents, DNS, Interfaces the agent did not create (+10 more)

### Community 71 - "fetchwintun/main_test.go"
Cohesion: 0.20
Nodes (15): `internal/tools/fetchwintun`, Pin, Sum(), download(), extract(), fetch(), main(), run() (+7 more)

### Community 72 - "embed.go"
Cohesion: 0.41
Nodes (11): RenderInstall(), RenderInstallPS1(), renderPS1(), RenderReinstall(), RenderReinstallPS1(), renderShell(), RenderUninstall(), RenderUninstallPS1() (+3 more)

### Community 74 - "commands.go"
Cohesion: 0.12
Nodes (28): agentCommands(), argSynopsis(), commands(), newFlags(), newLogger(), parseArgs(), parseFlags(), parsePrefixes() (+20 more)

### Community 75 - "Hub"
Cohesion: 0.14
Nodes (5): Stream, subscription, blockingHost, Handlers, ConfigEvent

### Community 76 - "Containers"
Cohesion: 0.12
Nodes (16): docWithSamples(), TestContainersDocSamples(), 1. The mesh network, once per host, 2. The agent, 3. A service on the mesh, 4. Docker Desktop on Windows, A client node on the host network, A host-mode node's containers (+8 more)

### Community 77 - "Registration"
Cohesion: 0.14
Nodes (20): Domain, fakeRegistrar, nrptRule, Registrar, Registration, desired(), domainName(), New() (+12 more)

### Community 78 - ".readJSON"
Cohesion: 0.22
Nodes (3): Host, Refused, Session

### Community 80 - "resolved"
Cohesion: 0.35
Nodes (4): linkDomain, resolved, classify(), foreignNetns()

### Community 81 - "Policy"
Cohesion: 0.13
Nodes (28): NewPolicy(), NewPolicy(), TestBuildBatch(), TestKernelNeedsPrivilege(), Compile(), compile(), dualPolicy(), officeHours() (+20 more)

### Community 82 - "ns"
Cohesion: 0.15
Nodes (19): Coverage, End to end -- `test/e2e`, host, TestContainerNetworks(), TestDualStack(), deleteNamespaces(), eventually(), meshNames() (+11 more)

### Community 83 - "cli"
Cohesion: 0.19
Nodes (25): cli(), ErrorMessage(), TestAdminKeepalive(), TestAdminUDPRetry(), TestIPv6DNSRecords(), TestMeshAdmin(), TestMeshesStayApart(), TestNodesServiceInAMesh() (+17 more)

### Community 84 - ".renderPolicies"
Cohesion: 0.09
Nodes (23): anyText(), listOf(), listText(), newPolicyForm(), objectRows(), readPolicyForm(), readZoneForm(), ruleRows() (+15 more)

### Community 86 - "Service"
Cohesion: 0.19
Nodes (6): resolver, Service, Start, stop and remove an agent, Windows (M5, in progress), exchange(), serve()

### Community 87 - "io.Writer"
Cohesion: 0.18
Nodes (9): agentLog(), main(), ttyPassword(), OpenFile(), lockFile(), unlockFile(), lockFile(), unlockFile() (+1 more)

### Community 88 - ".InsertNode"
Cohesion: 0.14
Nodes (5): ownKeepalive(), DNSRecord, nullInt(), nullStr(), Version

### Community 89 - "NodeConfig"
Cohesion: 0.07
Nodes (16): asking, dialing, Engine, Result, rxSeen, tcpLeft, forHost(), proxied() (+8 more)

### Community 90 - "7. Agent"
Cohesion: 0.25
Nodes (8): 7.1 WireGuard backend, 7.2 Routes, 7.3 Exit switching (spokes), 7.4 DNS, 7.5 Firewall rendering, 7.6 Local UI, 7.7 Platform packaging, 7. Agent

### Community 91 - ".NodeByName"
Cohesion: 0.19
Nodes (12): TestMeshesAreApart(), DefaultPolicy(), joinList(), testSegmentation(), TestSegmentationRoundTrip(), TestSegmentationValidate(), node(), TestNodeDualStackColumns() (+4 more)

### Community 92 - "MeshChange"
Cohesion: 0.21
Nodes (9): MeshChange, meshChange(), movePolicy(), place(), refKind(), rename(), saveAt(), setSegmentation() (+1 more)

### Community 93 - "WriteAtomic"
Cohesion: 0.14
Nodes (14): Contents, `internal/fsutil`, `internal/tools/vulnjudge`, Test catalogue, NewUserspace(), Ensure(), install(), renameRetrying() (+6 more)

### Community 94 - "alloc.go"
Cohesion: 0.12
Nodes (28): PlanError, TestULAPrefix(), ULAPrefix(), Allocate(), Allocate6(), AllocateContainers(), AllocateContainers6(), Block() (+20 more)

### Community 95 - "sync.Mutex"
Cohesion: 0.14
Nodes (5): syncBuffer, stallProxy, clip(), Ring, syncBuffer

### Community 96 - ".file"
Cohesion: 0.15
Nodes (3): bodyMessage(), Pinned, refusalMessage()

### Community 97 - "onlyMesh"
Cohesion: 0.14
Nodes (16): asAdmin(), joinedAt(), meshDir(), onlyMesh(), recorded(), sep(), parseJoin(), parseMesh() (+8 more)

### Community 98 - "userspace"
Cohesion: 0.07
Nodes (12): Holder(), adapterPart(), adapterSlot(), adapterGUID(), defaultInterface(), exitRoutes(), hostRoutes(), syncDirect() (+4 more)

### Community 99 - "fakeAgent"
Cohesion: 0.11
Nodes (10): statusDetail, laptop(), validStatus(), sameRollback(), fakeAgent, LocalMesh, PrefsRequest, PrefsResponse (+2 more)

### Community 100 - "Handler"
Cohesion: 0.16
Nodes (6): waitApplied(), Client, refusal(), clip(), meshFilter(), Runtime

### Community 101 - "Session"
Cohesion: 0.16
Nodes (20): TestSessionFiles(), TestSessionShapes(), ValidSecret(), SignSession(), TestVerifyRejectsTampering(), TestEventsStreamPushesChanges(), Health(), phoneHealth() (+12 more)

### Community 102 - "ImageRef"
Cohesion: 0.28
Nodes (9): updateHint(), comparePreToken(), compareRelease(), isDigit(), OlderRelease(), parseRelease(), preToken(), UpdateCommand() (+1 more)

### Community 104 - "Deps"
Cohesion: 0.10
Nodes (10): Deps, Firewall, MeshFirewall, Rechecker, watchingFirewall, Add an apply step, Firewall, sortRules() (+2 more)

### Community 105 - "PublishNames"
Cohesion: 0.22
Nodes (10): DNSEntry, NameEntry, NameSet, compareAddr(), LoadNames(), PublishNames(), TestPublishNames(), DNSView (+2 more)

### Community 106 - "Service"
Cohesion: 0.08
Nodes (22): Access, DB, Pending, newPassword(), passwdUser(), resetTOTP(), fullExpiry(), Service (+14 more)

### Community 107 - "printStatus"
Cohesion: 0.40
Nodes (5): TestBytesize(), dnsLine(), ago(), bytesize(), printStatus()

### Community 108 - "Nodes"
Cohesion: 0.08
Nodes (41): Actor, apiError, Change, Enrollment, MeshSetRequest, NodeChange, PhoneRequest, Result (+33 more)

### Community 109 - "samples_test.go"
Cohesion: 0.30
Nodes (12): block, checkComposeSample(), checkKubeSample(), checkRunSample(), checkStackSample(), dig(), docBlocks(), mountsMachineID() (+4 more)

### Community 110 - "meshctl"
Cohesion: 0.29
Nodes (7): Building, Contents, Documentation, How it fits together, meshctl, Quick start, Status

### Community 111 - "Agent protocol"
Cohesion: 0.08
Nodes (17): Agent protocol, Apply (agent), Container names, Contents, Errors, Join, Local API, Mesh view (+9 more)

### Community 112 - "github.com/hafio/vpn-mesh-utility/internal/server/store.Segmentation"
Cohesion: 0.25
Nodes (8): segLiteral, segDoc, segLiterals(), plannerSegmentation(), PolicyZone(), ReadSegmentation(), TestSegmentationFile(), WriteSegmentation()

### Community 113 - "CLAUDE.md"
Cohesion: 0.25
Nodes (7): Determinism and goldens, graphify, Packages, and which way they may import, Style, What this repo is, Which model a sub-agent runs on, You do not run the gates

### Community 114 - ".Set"
Cohesion: 0.31
Nodes (7): nrpt, parseServers(), serverList(), TestNRPTServers(), deleteRule(), flush(), ownedKeys()

### Community 115 - "rig"
Cohesion: 0.14
Nodes (9): code(), cookieOf(), newEmptyRig(), TestEnrolmentQRCodeIsAPNG(), TestFirstAdminFromTheWeb(), TestSignInFlow(), TestWrongEnrolmentCodeKeepsTheSecret(), faultyDB (+1 more)

### Community 116 - "8. Server"
Cohesion: 0.40
Nodes (5): 8.1 Storage, 8.2 Data model, 8.3 Web UI, 8.4 Authentication, 8. Server

### Community 117 - "loadMigrations"
Cohesion: 0.33
Nodes (3): loadMigrations(), TestLoadMigrationsValidatesNames(), migration

### Community 118 - "copy"
Cohesion: 0.70
Nodes (4): add(), copy(), done(), select()

### Community 119 - "versionData"
Cohesion: 0.50
Nodes (3): versionData, versionRow, versionsData

### Community 120 - "forms.js"
Cohesion: 0.60
Nodes (5): holds(), update(), updateAll(), valueOf(), wanted()

### Community 121 - "`internal/server` and `internal/server/export`"
Cohesion: 0.08
Nodes (45): `internal/server` and `internal/server/export`, stream, Document, NewNodes(), FromSnapshot(), Read(), dualSnapshot(), legacy() (+37 more)

### Community 122 - "direct_test.go"
Cohesion: 0.29
Nodes (13): HostRoute, compareHostRoutes(), Direct(), DirectMetric(), directTargets(), describeRoutes(), downRoute(), hostRoute() (+5 more)

### Community 124 - ".do"
Cohesion: 0.13
Nodes (9): IPv6Request, IPv6View, NodeAddRequest, NodeSetRequest, SegmentView, ZoneView, AdminClient, nodePath() (+1 more)

### Community 125 - "archtest.go"
Cohesion: 0.33
Nodes (7): Rule, Violation, Check(), importsOf(), ModuleRoot(), under(), underAny()

### Community 128 - "TestPageGoldens"
Cohesion: 0.15
Nodes (14): Add a web UI page, The web UI's pages (internal/server/ui), tabsIn(), dnsState(), newRenderer(), golden(), TestEveryPageRenders(), TestFavicon() (+6 more)

### Community 129 - "dial_test.go"
Cohesion: 0.35
Nodes (11): New(), addrs(), TestAddressAsHost(), TestAnotherHostIsDialledPlainly(), TestAtMostFourAreRemembered(), TestCancelledStopsTrying(), TestLearn(), TestNameDialIsRememberedAndKeptOnChange() (+3 more)

### Community 130 - "Slot"
Cohesion: 0.15
Nodes (9): Priorities(), TestSlotOf(), NewKernel(), NewKernel(), SysctlKeys(), Slot, InterfaceSlot(), TestInterfaceSlot() (+1 more)

### Community 131 - "AdminClient"
Cohesion: 0.21
Nodes (5): AdminClient, MeshAddRequest, MeshUpdate, UDPRetryAsk, meshPath()

### Community 133 - "Critical review - vpn-mesh-utility (meshctl)"
Cohesion: 0.17
Nodes (11): Accepted (not re-litigated), Coverage, CR-0010 [major] [new] Linux exit mode may cut itself off on hosts with strict reverse path filtering, CR-0017 [minor] [new] After a network change on Windows the tunnel socket may stay blocked while the drift check reports success, CR-0030 [minor] [new] dev.ps1 may not build a Linux binary under Windows PowerShell 5.1, Critical review - vpn-mesh-utility (meshctl), Dynamic checks, Fixed since last report (+3 more)

### Community 134 - "Kernel"
Cohesion: 0.07
Nodes (15): Kernel, build(), conn(), exprs(), ifname(), intervalAddrElems(), intervalElems(), TestExprs() (+7 more)

### Community 136 - "Dialer"
Cohesion: 0.33
Nodes (4): Dialer, refused(), sameHost(), usable()

### Community 142 - "Run"
Cohesion: 0.05
Nodes (45): Deps, source, bypass(), hostname(), meshKey(), Reset(), Run(), TestCleanHostname() (+37 more)

### Community 145 - ".nodeView"
Cohesion: 0.13
Nodes (9): bytesize(), writeHTML(), dashboardData, nodeForm, nodeRow, nodesData, page, peerSeen (+1 more)

### Community 151 - "Deps"
Cohesion: 0.24
Nodes (9): DB, Deps, New(), NewAdmin(), newAPI(), newReplayCache(), TestReplayCache(), TestReplayCacheRefusesWhenFullOfLiveEntries() (+1 more)

### Community 152 - "Findings by area"
Cohesion: 0.20
Nodes (10): build, conventions, CR-0001 [minor] [new] The node edit page writes back every field, so a stale form undoes concurrent changes, CR-0027 [minor] [new] A failed update on Windows leaves the other meshes' agents stopped, and a second run does not start them, CR-0028 [minor] [new] uninstall.sh does not stop an agent that is between two restarts, CR-0039 [minor] [new] screenshot.png in the working tree shows the live hubs' addresses and public keys, CR-0040 [nit] [new] docs/test.md names a test that does not exist, design (+2 more)

### Community 153 - ".Reach"
Cohesion: 0.25
Nodes (7): ReachRequest, ReachResult, TestTimestamp(), Timestamp(), matrixCell, matrixRow, reachView

### Community 154 - "Server"
Cohesion: 0.31
Nodes (3): certificate(), logger(), Server

### Community 155 - "correctness"
Cohesion: 0.25
Nodes (8): correctness, CR-0002 [blocker] [new] A correct password clears the count of wrong authenticator codes, so the second factor has no limit, CR-0003 [major] [new] A version that only turns containers on or off is shown as no change and cannot be rolled back in the web UI, CR-0004 [minor] [new] A rollback or import is refused when an address moved from one node to another, CR-0005 [minor] [new] Hubs with only an IPv6 endpoint never fail over and cannot serve phones, CR-0006 [major] [new] A failing mesh firewall step leaves the new peers, routes and forwarding live without their policy, CR-0008 [minor] [new] The overlap check tells a user of one mesh the names, networks and domains of the others, CR-0009 [minor] [new] The agent remembers a control plane address at the TCP connect, before TLS proves whose it is

### Community 156 - "time.Location"
Cohesion: 0.29
Nodes (6): TestPrintEnrollmentInTheLocalZone(), printMesh(), udpRetryRow(), printEnrollment(), CopyLine(), serverZone()

### Community 157 - "contents_test.go"
Cohesion: 0.57
Nodes (6): docFiles(), heading(), slug(), TestDocsOpenWithContents(), TestWithContents(), withContents()

### Community 158 - "cicd"
Cohesion: 0.29
Nodes (7): cicd, CR-0021 [minor] [new] The release binaries take their version from git describe, not from the tag, CR-0022 [minor] [new] The release image gets its public tags before the scan and the binaries job have passed, CR-0023 [minor] [new] Trivy runs as an unpinned latest image with the Docker socket, CR-0024 [minor] [new] A failed cov run forgets the coverage floor, CR-0025 [minor] [new] dev.ps1 accepts task names dev.sh refuses and shows no output until a tool ends, CR-0026 [nit] [new] The Windows leg of CI runs the tests without the race detector

### Community 159 - "resilience"
Cohesion: 0.29
Nodes (7): CR-0011 [major] [new] Password hashing runs inside the only database transaction, so sign-in requests can stall the control plane, CR-0012 [minor] [new] The heartbeat loop waits for a session, which stops endpoint failover, the TCP fallback and hub probes, CR-0013 [major] [new] A cached config that fails to apply at start is not tried again while the control plane is away, CR-0014 [minor] [new] One mesh whose plan has errors stops relay failover for the meshes after it, CR-0015 [minor] [new] A heartbeat is dropped whole when its address families cannot be written, CR-0016 [minor] [new] The TCP fallback listener stops at the first Accept error, resilience

### Community 160 - "logs"
Cohesion: 0.38
Nodes (5): decode(), Logs, logs(), reply(), Funcs

### Community 161 - "NewHub"
Cohesion: 0.33
Nodes (7): NewHub(), closed(), TestHubDeliversChallenges(), TestHubDeliversUDPRetries(), TestHubLatestWins(), TestHubNudgesEveryStream(), TestHubReplacesKicksAndCloses()

### Community 162 - "connection"
Cohesion: 0.40
Nodes (5): andList(), connection(), retryFlash(), TestConnection(), peerRow

### Community 163 - "interfaces"
Cohesion: 0.40
Nodes (5): CR-0031 [nit] [new] `meshctl node rm` and `node token` act at once, where the web UI asks, CR-0032 [minor] [new] The user commands ignore MESHCTL_DATA and create a new database in the wrong place, CR-0033 [minor] [new] An agent newer than the control plane can lose its heartbeats to an unknown field, CR-0034 [nit] [new] `agent run --status-every` takes values it then ignores, interfaces

### Community 164 - "observability"
Cohesion: 0.40
Nodes (5): CR-0035 [minor] [new] The agent does not log that a hub or its exit went silent when there is one way to it, CR-0036 [minor] [new] Failed sign-ins and lockouts leave no trace, CR-0037 [nit] [new] A refused agent request is logged without the node or the address it came from, CR-0038 [nit] [new] Falling back to a remembered control plane address is logged only at debug, observability

### Community 165 - "6. Control plane"
Cohesion: 0.40
Nodes (5): 6.1 Enrollment, 6.2 Request authentication, 6.3 Config sync, 6.4 Safe apply, 6. Control plane

### Community 166 - "tests"
Cohesion: 0.50
Nodes (4): CR-0018 [minor] [new] The Windows exit-mode sequence that fixes the routing loop has no tests, CR-0019 [minor] [new] No test notices when the control plane connection stops bypassing a dead exit, CR-0020 [nit] [new] The tests of the web UI scripts compare source text, tests

### Community 167 - "download.js"
Cohesion: 0.83
Nodes (3): save(), savePicture(), saveText()

### Community 170 - "newQR"
Cohesion: 0.67
Nodes (3): newQR(), phoneData, qrCode

## Knowledge Gaps
- **2 isolated node(s):** `github.com/hafio/vpn-mesh-utility`, `NO_COLOR`
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 489 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **29 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `NodeConfig` connect `NodeConfig` to `ui/ui_test.go`, `WGKey`, `Name`, `fakeServer`, `Node`, `planner_test.go`, `net/netip.Prefix`, `harness`, `runner`, `agent/agent_test.go`, ``internal/proto``, `Sync`, `Key`, `PhoneConfig`, `Policy`, `.file`, `Nodes`, `Agent protocol`, `CLAUDE.md`?**
  _High betweenness centrality (0.025) - this node is a cross-community bridge._
- **Are the 338 inferred relationships involving `Agent (`internal/agent/...`)` (e.g. with `.SetFail()` and `TestCleanHostname()`) actually correct?**
  _`Agent (`internal/agent/...`)` has 338 INFERRED edges - model-reasoned connections that need verification._
- **What connects `github.com/hafio/vpn-mesh-utility`, `NO_COLOR` to the rest of the system?**
  _2 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `ui/ui_test.go` be split into smaller, more focused modules?**
  _Cohesion score 0.07570389117367922 - nodes in this community are weakly interconnected._
- **Why does `17. Amendments` connect `net/http.Request` to `Store`, `onlyMesh`, `Slot`, `net/netip.Addr`, `meshctl — Design Spec`, `Containers`, `samples_test.go`, `Run`, `direct_test.go`?**
  _High betweenness centrality (0.019) - this node is a cross-community bridge._
- **Should `WGKey` be split into smaller, more focused modules?**
  _Cohesion score 0.08531187122736418 - nodes in this community are weakly interconnected._
- **Why does `lab` connect `lab` to `time.Time`, `ui/ui_test.go`, `ns`, `testing.T`?**
  _High betweenness centrality (0.018) - this node is a cross-community bridge._