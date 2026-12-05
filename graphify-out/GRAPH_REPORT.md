# Graph Report - vpn-mesh-utility  (2026-12-05)

## Corpus Check
- 376 files · ~470,791 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 24 file(s) not represented in the graph (top: .tmpl 18, (none) 5, .service 1)

## Summary
- 4444 nodes · 22165 edges · 146 communities (120 shown, 26 thin omitted)
- Extraction: 85% EXTRACTED · 15% INFERRED · 0% AMBIGUOUS · INFERRED: 3394 edges (avg confidence: 0.87)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `0e7019a9`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- ui/ui_test.go
- WGKey
- io.Writer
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
- net/netip.AddrPort
- meshctl/docs_test.go
- Sync
- net/netip.Prefix
- Net
- time.Time
- net/http.Request
- tunnel
- Snapshot
- start.go
- Command reference
- Operations
- harness
- runner
- route
- Container
- agent/agent_test.go
- Agent (`internal/agent/...`)
- `internal/server/auth`
- `cmd/meshctl`
- client/client_test.go
- .exec
- `internal/server/store`
- wg.go
- netlinkNet
- Sync
- DNS
- Compile
- otherNet
- lab
- scanAll
- planner.Input
- serveRuntime
- Extending the code
- testing.T
- RenderSample
- net/netip.AddrPort
- Client
- .AddMesh
- Net
- meshDNS
- .Reach
- Role
- Firewall
- kernel
- nameTable
- PhoneConfig
- UI
- liveness
- `deploy`
- Security
- fetchwintun/main_test.go
- embed.go
- .authenticateAs
- commands.go
- Hub
- Containers
- Registration
- .readJSON
- service_windows_test.go
- resolved
- Policy
- mustAffect
- Run
- .renderPolicies
- sync.Mutex
- Service
- io.Writer
- Version
- Engine
- 7. Agent
- SignedBody
- MeshChange
- WriteAtomic
- boolInt
- Ring
- state.Dir
- env
- userspace
- .queryRow
- Handler
- exprs
- ImageRef
- ParseConfigKey
- PublishNames
- Service
- socketFlags
- Nodes
- samples_test.go
- meshctl
- Agent protocol
- build
- Firewall
- rulesFor
- versions.Diff
- proto.NodeConfig
- loadMigrations
- copy
- .renderVersion
- forms.js
- `internal/server` and `internal/server/export`
- NewUserspace
- entry
- NodeInfo
- archtest.go
- TestMain
- AdminError
- route
- PlanError
- Slot
- wgdev
- luidOf
- Kernel
- NewNet
- Error
- Refusal
- AliveRequest
- Run
- usageError
- .nodeView
- StatusError
- Error
- StepError

## God Nodes (most connected - your core abstractions)
1. `Agent (`internal/agent/...`)` - 321 edges
2. `ui` - 111 edges
3. ``internal/server/api`` - 108 edges
4. `ServerConfig()` - 92 edges
5. `Session` - 86 edges
6. `Slot` - 82 edges
7. `env` - 75 edges
8. `newHarness()` - 75 edges
9. `api` - 65 edges
10. ``internal/server/store`` - 55 edges

## Surprising Connections (you probably didn't know these)
- `2. Enroll the hub nodes` --references--> `ui`  [INFERRED]
  docs/operations.md → internal/server/ui/pages.go
- `A node's agent as a Swarm service` --references--> `checkStackSample()`  [INFERRED]
  docs/security.md → deploy/samples_test.go
- `The host firewall` --references--> `TestForwardingPolicies()`  [INFERRED]
  docs/security.md → internal/agent/firewall/firewall_test.go
- `Several meshes on one host` --references--> `TestTwoMeshes()`  [INFERRED]
  docs/security.md → test/e2e/meshes_test.go
- `Add a validator` --references--> `mask()`  [INFERRED]
  docs/developer.md → internal/validate/validate.go

## Import Cycles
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
- 3-file cycle: `internal/agent/agentfake/agentfake.go -> internal/agent/exitmode/policy_linux_test.go -> internal/agent/routes/routes_test.go -> internal/agent/agentfake/agentfake.go`

## Communities (146 total, 26 thin omitted)

### Community 0 - "ui/ui_test.go"
Cohesion: 0.07
Nodes (29): Refusal, linkDNS, DNSRecord, FirewallRule, Node, NewNet(), TestBypassBindsTheSocket(), NewKernel() (+21 more)

### Community 1 - "WGKey"
Cohesion: 0.12
Nodes (51): rig, TestProxyLoopAppliesAgain(), TestRetryUDPRequest(), NewHost(), NewRoutes(), IsStepError(), New(), failed() (+43 more)

### Community 2 - "io.Writer"
Cohesion: 0.22
Nodes (29): TestNodeStateDead(), setupFirewallApply(), setupFirewallCheck(), setupFirewallShow(), setupIPv6(), setupMeshAdd(), setupMeshList(), setupMeshRemove() (+21 more)

### Community 3 - "Schedule"
Cohesion: 0.11
Nodes (15): Matrix, MatrixCell, The mesh firewall, PolicyRule, Schedule, Clock(), Window, Schedule() (+7 more)

### Community 4 - "htmx.min.js"
Cohesion: 0.08
Nodes (103): A(), Ae(), an(), at(), B(), Be(), bn(), bt() (+95 more)

### Community 5 - "Name"
Cohesion: 0.06
Nodes (73): Security invariants, `internal/validate`, check(), ParseRole(), validateMeshNames(), newNode(), validateSet(), meshCIDR() (+65 more)

### Community 6 - "meshctl — Design Spec"
Cohesion: 0.07
Nodes (28): 10. Requirements, 11. CLI reference, 12. Deployment, 13. Build, 14. Swarm notes (informational, not managed by meshctl), 15. Milestones, 16. Open questions, 1. Problem (+20 more)

### Community 7 - "segResolver"
Cohesion: 0.13
Nodes (13): Service, hosts(), mergePorts(), mergeServices(), Overlaps(), parseSpans(), TestOverlaps(), portRange (+5 more)

### Community 8 - "dev.sh"
Cohesion: 0.14
Nodes (31): finish(), has_linux_docker(), log_init(), logline(), main(), NO_COLOR, dev.sh script, build_image() (+23 more)

### Community 9 - "dev.ps1"
Cohesion: 0.15
Nodes (34): Get-HostArch(), Get-HostOs(), Get-Log(), Get-Now(), Get-Text(), Invoke-TrivyImage(), Build-Image(), Build-One() (+26 more)

### Community 10 - "fakeServer"
Cohesion: 0.14
Nodes (11): fakeServer, newFakeServer(), signed(), sign(), TestAnswersMustBeSigned(), NamesRequest, Definitive(), SignBody() (+3 more)

### Community 11 - "TestControlComposePosture"
Cohesion: 0.31
Nodes (11): checkPosture(), controlEnv(), keys(), sameSet(), service(), startHealth(), TestControlComposePosture(), TestControlStackPosture() (+3 more)

### Community 12 - "relay_test.go"
Cohesion: 0.15
Nodes (27): NewClient(), dropAll(), TestClientApply(), TestClientCarriesDatagrams(), TestClientDialsAgainAfterALoss(), TestClientWaitsBeforeDiallingAgain(), clientTLS(), addrOf() (+19 more)

### Community 14 - "Node"
Cohesion: 0.15
Nodes (11): checkUsable(), ContainerNetwork(), endpoints(), sortPeers(), sortPrefixes(), sortRules(), fam, Node (+3 more)

### Community 15 - "`internal/server/api`"
Cohesion: 0.06
Nodes (111): `internal/server/api`, cli(), ErrorMessage(), adminCall(), TestAdminAddIssuesAToken(), TestAdminAddRefusesBadInput(), TestAdminClientOverTheSocket(), TestAdminContainerMode() (+103 more)

### Community 16 - "api"
Cohesion: 0.12
Nodes (12): api, decode(), reply(), hostFamilies(), decodeJSON(), readBody(), writeJSON(), readSums() (+4 more)

### Community 17 - "firewall/firewall_test.go"
Cohesion: 0.18
Nodes (31): fakeRunner, atLeast(), appliedHost(), encodeCalls(), freshHost(), golden(), newFirewall(), policyInfo() (+23 more)

### Community 18 - "planner_test.go"
Cohesion: 0.12
Nodes (45): Add a topology rule, `internal/server/planner`, peer(), TestCheckRequested(), TestRangeFor(), Compute(), deliver(), deliverAddr() (+37 more)

### Community 19 - "net/netip.AddrPort"
Cohesion: 0.21
Nodes (12): Listen(), dial(), isPipe(), Listen(), listenPipe(), pipeName(), servePipe(), TestPipeIsForAdministratorsOnly() (+4 more)

### Community 20 - "meshctl/docs_test.go"
Cohesion: 0.15
Nodes (21): argSynopsis(), flagName(), newFlags(), parseArgs(), parseFlags(), printFlags(), setupVersion(), shownDefault() (+13 more)

### Community 21 - "Sync"
Cohesion: 0.05
Nodes (28): IPv6Host, Family, netlinkPolicy, otherPolicy, Policy, mutate(), Desired(), Policy (+20 more)

### Community 22 - "net/netip.Prefix"
Cohesion: 0.08
Nodes (30): network, Config and events, Routes, gateway(), host(), NewTable(), compare(), Desired() (+22 more)

### Community 24 - "time.Time"
Cohesion: 0.05
Nodes (29): Failover, hubMove, hubState, replayCache, failures, hitWindow, LockoutError, waitApplied() (+21 more)

### Community 25 - "net/http.Request"
Cohesion: 0.07
Nodes (21): 17. Amendments, TestCookieAndCSRF(), ClearCookie(), CookieValue(), Session, SetCookie(), listOf(), meshChanged() (+13 more)

### Community 26 - "tunnel"
Cohesion: 0.12
Nodes (11): dial(), Listen(), ParseAddr(), TestParseAddr(), fits(), logger(), readFrame(), unmapped() (+3 more)

### Community 27 - "Snapshot"
Cohesion: 0.08
Nodes (27): Contents, `internal/server/versions`, `internal/tools/vulnjudge`, Test catalogue, policyNames(), LegacySegmentation(), snapNode(), Compare() (+19 more)

### Community 28 - "start.go"
Cohesion: 0.18
Nodes (24): checkMachineIDFile(), machineIDFlag(), setupAgentReset(), setupAgentRun(), newLogger(), parsePrefixes(), wantArgs(), setupExit() (+16 more)

### Community 29 - "Command reference"
Cohesion: 0.05
Nodes (43): Command reference, Contents, meshctl agent join, meshctl agent reset, meshctl agent run, meshctl control, meshctl dns, meshctl exit (+35 more)

### Community 30 - "Operations"
Cohesion: 0.11
Nodes (18): 10. Backups, 11. When the control plane is down, 12. Troubleshooting, 13. Upgrading, 1. Run the control plane (Dokploy), 2. Enroll the hub nodes, 3. Swarm over the mesh, 4. Spokes and exits (+10 more)

### Community 31 - "harness"
Cohesion: 0.06
Nodes (8): brokenStream, countingDB, harness, secretHash(), rig, Node, faultyDB, rig

### Community 32 - "runner"
Cohesion: 0.09
Nodes (9): pendingApply, runner, safeApply, kick(), oneLine(), TestOneLine(), TestReportKeepsToTheServersLimits(), drain() (+1 more)

### Community 33 - "route"
Cohesion: 0.53
Nodes (3): index(), route(), netlinkTable

### Community 34 - "Container"
Cohesion: 0.16
Nodes (11): fakeRuntime, newFakeRuntime(), Container, hostAddr(), Of(), TestHostAddr(), TestOf(), TestOfCapsTheNames() (+3 more)

### Community 35 - "agent/agent_test.go"
Cohesion: 0.09
Nodes (77): rig, Shared fixtures -- `internal/testfix`, enroll(), enrollAs(), eventually(), freePort(), joinedTo(), newDir() (+69 more)

### Community 36 - "Agent (`internal/agent/...`)"
Cohesion: 0.04
Nodes (75): Agent (`internal/agent/...`), TestRestartNeedsAConfig(), Sysctl, pfx(), TestConfigureHasKernelSemantics(), TestKernelHoldsOneTable(), TestNetHasKernelSemantics(), TestRoutesSysctlAndFirewall() (+67 more)

### Community 37 - "`internal/server/auth`"
Cohesion: 0.10
Nodes (37): Params, rig, `internal/server/auth`, New(), newRig(), TestAccountChangesEndSessions(), TestAccountManagementValidates(), TestAdminsAndGrants() (+29 more)

### Community 38 - "`cmd/meshctl`"
Cohesion: 0.08
Nodes (60): TestAgentRunRuntimeSocket(), passwords(), shortDir(), startAdmin(), TestAgentJoinTakesTheTokenFromTheEnvironment(), TestAgentLog(), TestAgentReset(), TestAgentRunNeedsAJoin() (+52 more)

### Community 39 - "client/client_test.go"
Cohesion: 0.06
Nodes (63): Determinism and goldens, Options, ticketServer, `internal/proto`, New(), newPinging(), testSession(), TestUnreachableAndMalformedAnswers() (+55 more)

### Community 40 - ".exec"
Cohesion: 0.13
Nodes (3): newUUID(), classify(), changed()

### Community 41 - "`internal/server/store`"
Cohesion: 0.08
Nodes (70): `internal/server/store`, TestReconcilerVersionsOnlyRealChanges(), TestKeyHistory(), TestRestoreKeepsWhatTheNodeBrought(), addMesh(), TestMeshes(), TestMeshesAreApart(), TestMigrationMakesMeshOne() (+62 more)

### Community 42 - "wg.go"
Cohesion: 0.05
Nodes (35): routedHost, link, blockingHost, exitHost, Host, TestLinksAddressesAndFailures(), hexKey(), ParseUAPI() (+27 more)

### Community 43 - "netlinkNet"
Cohesion: 0.11
Nodes (13): netlinkNet, blackhole(), dropRoute(), dump(), family(), prefixOf(), proxy(), TestKernelShapes() (+5 more)

### Community 44 - "Sync"
Cohesion: 0.15
Nodes (31): Sysctls, NewNet(), TestTeardownFakes(), Gateway(), Guard(), Owned(), parse(), SlotOf() (+23 more)

### Community 45 - "DNS"
Cohesion: 0.15
Nodes (5): nameServer, DNS, Want, newNameTable(), MeshName

### Community 46 - "Compile"
Cohesion: 0.08
Nodes (38): hostAddrs, TestIsPublic(), firstAddr(), isPublic(), isPublic6(), PublicIPv4(), PublicIPv6(), addrs() (+30 more)

### Community 49 - "lab"
Cohesion: 0.08
Nodes (24): 5. Day to day, Coverage, End to end -- `test/e2e`, host, lab, stream, TestContainerNetworks(), TestDualStack() (+16 more)

### Community 50 - "scanAll"
Cohesion: 0.14
Nodes (10): SoleMesh(), freeSlot(), PickMesh(), pickMesh(), Mesh, scanMesh(), scanNode(), scanAll() (+2 more)

### Community 51 - "planner.Input"
Cohesion: 0.15
Nodes (17): containers6(), Check(), checkContainers(), checkContainers6(), checkNode6(), sortedByID(), newPlan(), record() (+9 more)

### Community 52 - "serveRuntime"
Cohesion: 0.13
Nodes (17): TestOpenRuntime(), clip(), Detect(), meshFilter(), New(), Sockets(), inspectOf(), serveRuntime() (+9 more)

### Community 53 - "Extending the code"
Cohesion: 0.22
Nodes (6): Rechecker, Add a command, Add a database migration, Add a validator, Add an apply step, Extending the code

### Community 54 - "testing.T"
Cohesion: 0.06
Nodes (81): Add a web UI page, The web UI's pages (internal/server/ui), `internal/server/ui`, TestDNS(), newClient(), newStallProxy(), TestADeadConnectionIsReplaced(), TestConfigHonoursTheETag() (+73 more)

### Community 55 - "RenderSample"
Cohesion: 0.21
Nodes (13): Sample, SampleParams, NodeSamples(), parseSample(), TestNodeSamples(), TestSampleImage(), TestSamplesRefuseHostileValues(), TestWindowsSamples() (+5 more)

### Community 56 - "net/netip.AddrPort"
Cohesion: 0.09
Nodes (10): TCPClient, TCPServer, TCPClient, tcpLeft, TCPServer, TestTCPFakes(), certificate(), TestCertificate() (+2 more)

### Community 57 - "Client"
Cohesion: 0.13
Nodes (8): Client, Session, apiError(), clip(), NamesResponse, ValidChallenge(), DroppedName, StatusResponse

### Community 58 - ".AddMesh"
Cohesion: 0.09
Nodes (20): AdminClient, Change, MeshAddRequest, MeshInfo, MeshList, MeshSetRequest, meshSpace, MeshUpdate (+12 more)

### Community 59 - "Net"
Cohesion: 0.14
Nodes (7): ensureAddr(), Net, Rule, Remove(), syncDropped(), syncProxies(), syncRules()

### Community 60 - "meshDNS"
Cohesion: 0.23
Nodes (23): same(), answerOf(), ask(), meshDNS(), newRegistrar(), query(), TestNewZoneRejects(), TestSameRegistration() (+15 more)

### Community 61 - ".Reach"
Cohesion: 0.22
Nodes (8): ReachRequest, ReachResult, zoneOf(), TestTimestamp(), Timestamp(), matrixCell, matrixRow, reachView

### Community 62 - "Role"
Cohesion: 0.14
Nodes (11): statusDetail, laptop(), sameRollback(), fakeAgent, LocalMesh, LocalStatus, PrefsRequest, PrefsResponse (+3 more)

### Community 63 - "Firewall"
Cohesion: 0.18
Nodes (10): applied, Firewall, policy, Runner, exitPolicy(), normalize(), relayPolicy(), richRule() (+2 more)

### Community 64 - "kernel"
Cohesion: 0.11
Nodes (8): Status, One image, two modes, AddrPort(), TestAddrPort(), TestCreateLinkNeedsPrivilege(), lookup(), kernel, links

### Community 65 - "nameTable"
Cohesion: 0.26
Nodes (3): nameTable, zone, records()

### Community 66 - "PhoneConfig"
Cohesion: 0.10
Nodes (23): segLiteral, watchdog, `internal/server/phone`, segDoc, readHello(), TestHello(), segLiterals(), plannerSegmentation() (+15 more)

### Community 67 - "UI"
Cohesion: 0.15
Nodes (10): asset(), hostOf(), oldest(), validOrNot(), bytesize(), prefsFlash(), handler, page (+2 more)

### Community 68 - "liveness"
Cohesion: 0.35
Nodes (6): live, liveness(), PeerAlive(), PeerSeen(), quietLimit(), TestPeerAlive()

### Community 69 - "`deploy`"
Cohesion: 0.20
Nodes (25): hereDoc(), mustRead(), runScript(), TestImageDataDir(), TestInstallChangesOnlyTheMarkers(), TestInstallChecksTheDataDir(), TestInstallDataDropIn(), TestInstallDataRecord() (+17 more)

### Community 70 - "Security"
Cohesion: 0.12
Nodes (16): A node's agent as a Swarm service, Changes a node asks for, Container-mode agent, Contents, DNS, Interfaces the agent did not create, Keys and tokens, Security (+8 more)

### Community 71 - "fetchwintun/main_test.go"
Cohesion: 0.21
Nodes (17): `internal/tools/fetchwintun`, Pin, install(), Sum(), TestInstall(), download(), extract(), fetch() (+9 more)

### Community 72 - "embed.go"
Cohesion: 0.36
Nodes (12): RenderInstall(), RenderInstallPS1(), renderPS1(), RenderReinstall(), RenderReinstallPS1(), renderShell(), RenderUninstall(), RenderUninstallPS1() (+4 more)

### Community 73 - ".authenticateAs"
Cohesion: 0.09
Nodes (17): TestEventsDeliversConfigEvents(), writeJSONT(), CanonicalRequest(), Signed, ParseSigned(), TestSSERoundTrip(), TestSSEWriterRefusesFrameInjection(), WriteComment() (+9 more)

### Community 74 - "commands.go"
Cohesion: 0.16
Nodes (20): agentCommands(), commands(), runWith(), firewallCommands(), healthCommands(), find(), isHelp(), printUsage() (+12 more)

### Community 75 - "Hub"
Cohesion: 0.15
Nodes (5): Stream, subscription, Handlers, ConfigEvent, UDPRetryEvent

### Community 76 - "Containers"
Cohesion: 0.12
Nodes (16): docWithSamples(), TestContainersDocSamples(), 1. The mesh network, once per host, 2. The agent, 3. A service on the mesh, 4. Docker Desktop on Windows, A client node on the host network, A host-mode node's containers (+8 more)

### Community 77 - "Registration"
Cohesion: 0.21
Nodes (7): Domain, fakeRegistrar, Registrar, Registration, NewRegistrar(), NewRegistrar(), NewRegistrar()

### Community 78 - ".readJSON"
Cohesion: 0.22
Nodes (3): Host, Refused, Session

### Community 79 - "service_windows_test.go"
Cohesion: 0.12
Nodes (8): Name(), TestNoWindowsServiceHere(), RunWindowsService(), executes(), TestHandlerReportsAFailedRun(), TestHandlerStopsTheAgent(), TestNotAService(), handler

### Community 80 - "resolved"
Cohesion: 0.31
Nodes (5): linkDomain, resolved, classify(), foreignNetns(), TestClassifyBusErrors()

### Community 81 - "Policy"
Cohesion: 0.10
Nodes (30): NewPolicy(), NewPolicy(), NewPolicy(), TestKernelNeedsPrivilege(), admit(), compile(), dualPolicy(), officeHours() (+22 more)

### Community 82 - "mustAffect"
Cohesion: 0.16
Nodes (3): mustAffect(), StatusUpdate, Tx

### Community 83 - "Run"
Cohesion: 0.10
Nodes (23): DB, Deps, NewNodes(), New(), NewAdmin(), newAPI(), distHarness(), TestDownloadsServeOnlyAllowlistedNames() (+15 more)

### Community 84 - ".renderPolicies"
Cohesion: 0.07
Nodes (26): anyText(), listText(), newPolicyForm(), objectRows(), readPolicyForm(), readZoneForm(), ruleRows(), scheduleText() (+18 more)

### Community 85 - "sync.Mutex"
Cohesion: 0.12
Nodes (5): syncBuffer, stallProxy, capped, syncBuffer, syncBuffer

### Community 86 - "Service"
Cohesion: 0.16
Nodes (7): resolver, Service, Start, stop and remove an agent, bindBoth(), bindPair(), exchange(), serve()

### Community 87 - "io.Writer"
Cohesion: 0.09
Nodes (20): agentLog(), TestPrintEnrollmentInTheLocalZone(), printExit(), main(), printMesh(), udpRetryRow(), printChange(), printEnrollment() (+12 more)

### Community 89 - "Engine"
Cohesion: 0.09
Nodes (9): Deps, dialing, Engine, Result, rxSeen, Sysctls, forHost(), proxied() (+1 more)

### Community 90 - "7. Agent"
Cohesion: 0.25
Nodes (8): 7.1 WireGuard backend, 7.2 Routes, 7.3 Exit switching (spokes), 7.4 DNS, 7.5 Firewall rendering, 7.6 Local UI, 7.7 Platform packaging, 7. Agent

### Community 91 - "SignedBody"
Cohesion: 0.27
Nodes (3): bodyMessage(), SignedBody, refusalMessage()

### Community 92 - "MeshChange"
Cohesion: 0.29
Nodes (7): MeshChange, movePolicy(), place(), refKind(), rename(), saveAt(), without()

### Community 93 - "WriteAtomic"
Cohesion: 0.18
Nodes (9): `internal/fsutil`, renameRetrying(), syncDir(), TestRenameRetrying(), TestTransientRename(), TestWriteAtomicReplacesAFileThatIsOpen(), TestWriteAtomicReplacesAndLeavesNoTempFiles(), WriteAtomic() (+1 more)

### Community 96 - "state.Dir"
Cohesion: 0.18
Nodes (4): open(), Pinned, JoinRecord, Local

### Community 97 - "env"
Cohesion: 0.24
Nodes (23): asAdmin(), dataHelp(), dirMesh(), givenDir(), installedDir(), joinedAt(), joinFlags(), meshDir() (+15 more)

### Community 98 - "userspace"
Cohesion: 0.08
Nodes (6): Holder(), adapterGUID(), defaultInterface(), unspecified(), DefaultRouter, userspace

### Community 99 - ".queryRow"
Cohesion: 0.12
Nodes (4): HashToken(), NewToken(), Machine, Refusal

### Community 100 - "Handler"
Cohesion: 0.25
Nodes (6): Client, Logs, Handler(), logs(), refusal(), Funcs

### Community 101 - "exprs"
Cohesion: 0.17
Nodes (8): exprs(), ifname(), intervalAddrElems(), intervalElems(), TestExprs(), TestIntervalAddrElems(), TestIntervalElems(), nftOp

### Community 102 - "ImageRef"
Cohesion: 0.15
Nodes (16): ImageRef(), TestImageRef(), TestUpdateHint(), updateHint(), comparePreToken(), compareRelease(), isDigit(), OlderRelease() (+8 more)

### Community 105 - "PublishNames"
Cohesion: 0.16
Nodes (11): DNSEntry, NameEntry, NameSet, compareAddr(), LoadNames(), PublishNames(), DNSView, ContainerName (+3 more)

### Community 106 - "Service"
Cohesion: 0.05
Nodes (32): DNS, Access, Config, DB, Lockout, Pending, Sealer, resetTOTP() (+24 more)

### Community 107 - "socketFlags"
Cohesion: 0.15
Nodes (15): socketFlags(), parseSocket(), TestBytesize(), dnsLine(), setupDNS(), checkAgent(), setupHealthAgent(), setupLogs() (+7 more)

### Community 108 - "Nodes"
Cohesion: 0.08
Nodes (45): Actor, apiError, Enrollment, NodeChange, Nodes, PhoneRequest, RecordRequest, addIPv6() (+37 more)

### Community 109 - "samples_test.go"
Cohesion: 0.24
Nodes (12): block, checkComposeSample(), checkKubeSample(), checkRunSample(), checkStackSample(), dig(), docBlocks(), mountsMachineID() (+4 more)

### Community 110 - "meshctl"
Cohesion: 0.29
Nodes (7): Building, Contents, Documentation, How it fits together, meshctl, Quick start, Status

### Community 111 - "Agent protocol"
Cohesion: 0.15
Nodes (13): Agent protocol, Apply (agent), Container names, Contents, Errors, Join, Local API, Mesh view (+5 more)

### Community 112 - "build"
Cohesion: 0.20
Nodes (9): Contents, Dev script tasks, Developer guide, Goldens, Releases, Toolchain, build(), TestBuildBatch() (+1 more)

### Community 113 - "Firewall"
Cohesion: 0.24
Nodes (4): Firewall, watchingFirewall, Firewall, Firewall

### Community 114 - "rulesFor"
Cohesion: 0.18
Nodes (18): nrpt, nrptRule, desired(), domainName(), fromRules(), keyPart(), nrptKey(), ownedKey() (+10 more)

### Community 117 - "loadMigrations"
Cohesion: 0.33
Nodes (3): loadMigrations(), TestLoadMigrationsValidatesNames(), migration

### Community 118 - "copy"
Cohesion: 0.70
Nodes (4): add(), copy(), done(), select()

### Community 119 - ".renderVersion"
Cohesion: 0.28
Nodes (4): versionNumber(), versionData, versionRow, versionsData

### Community 120 - "forms.js"
Cohesion: 0.60
Nodes (5): holds(), update(), updateAll(), valueOf(), wanted()

### Community 121 - "`internal/server` and `internal/server/export`"
Cohesion: 0.09
Nodes (43): `internal/server` and `internal/server/export`, Document, FromSnapshot(), Read(), dualSnapshot(), legacy(), snapshot(), TestDualStackExport() (+35 more)

### Community 122 - "NewUserspace"
Cohesion: 0.50
Nodes (3): NewUserspace(), Ensure(), TestEnsureWithoutABundle()

### Community 124 - "NodeInfo"
Cohesion: 0.07
Nodes (21): ContainerNetwork, CopyInfo, IPv6Request, IPv6View, NodeAddRequest, NodeDetail, NodeInfo, NodeList (+13 more)

### Community 125 - "archtest.go"
Cohesion: 0.15
Nodes (15): Rule, Violation, graphify, Packages, and which way they may import, Style, What this repo is, You do not run the gates, `internal/archtest` (+7 more)

### Community 128 - "route"
Cohesion: 0.36
Nodes (7): Route, route, Add an agent API route, AdminRoutes(), describe(), Routes(), TestRoutesAreDocumented()

### Community 130 - "Slot"
Cohesion: 0.11
Nodes (16): Pipe(), TestPolicyHasKernelSemantics(), Priorities(), SlotOf(), TestSlotOf(), NewKernel(), NewKernel(), adapterPart() (+8 more)

### Community 133 - "luidOf"
Cohesion: 0.53
Nodes (3): luidOf(), onLink(), winTable

### Community 134 - "Kernel"
Cohesion: 0.10
Nodes (8): MeshFirewall, Kernel, conn(), Chain, Enforcer, Kernel, nftKernel, noKernel

### Community 142 - "Run"
Cohesion: 0.05
Nodes (48): Deps, source, bypass(), hostname(), meshKey(), Reset(), Run(), TestCleanHostname() (+40 more)

### Community 145 - ".nodeView"
Cohesion: 0.08
Nodes (20): Health(), SharesLine(), group(), andList(), bytesize(), connection(), retryFlash(), phoneState() (+12 more)

## Knowledge Gaps
- **2 isolated node(s):** `github.com/hafio/vpn-mesh-utility`, `NO_COLOR`
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 449 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **26 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `17. Amendments` connect `net/http.Request` to `Slot`, `Name`, `meshctl — Design Spec`, ``internal/server/store``, `wg.go`, `socketFlags`, `Containers`, `samples_test.go`, `Run`?**
  _High betweenness centrality (0.017) - this node is a cross-community bridge._
- **Are the 320 inferred relationships involving `Agent (`internal/agent/...`)` (e.g. with `.SetFail()` and `TestCleanHostname()`) actually correct?**
  _`Agent (`internal/agent/...`)` has 320 INFERRED edges - model-reasoned connections that need verification._
- **What connects `github.com/hafio/vpn-mesh-utility`, `NO_COLOR` to the rest of the system?**
  _2 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `ui/ui_test.go` be split into smaller, more focused modules?**
  _Cohesion score 0.07108676678604749 - nodes in this community are weakly interconnected._
- **Why does `Slot` connect `Slot` to `ui/ui_test.go`, `Name`, `fakeServer`, `Run`, `api`, `Sync`, `net/netip.Prefix`, `net/http.Request`, `Agent (`internal/agent/...`)`, `client/client_test.go`, `netlinkNet`, `Sync`, `planner.Input`, `serveRuntime`, `Net`, `Role`, `Firewall`, `Registration`, `Engine`, `SignedBody`, `state.Dir`, `userspace`, `ParseConfigKey`, `Nodes`, `rulesFor`?**
  _High betweenness centrality (0.017) - this node is a cross-community bridge._
- **Should `WGKey` be split into smaller, more focused modules?**
  _Cohesion score 0.11784511784511785 - nodes in this community are weakly interconnected._
- **Why does `meshctl — Design Spec` connect `meshctl — Design Spec` to `README.md`, `net/http.Request`, `7. Agent`?**
  _High betweenness centrality (0.015) - this node is a cross-community bridge._