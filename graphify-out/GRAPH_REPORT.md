# Graph Report - vpn-mesh-utility  (2026-12-03)

## Corpus Check
- 376 files · ~469,423 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 24 file(s) not represented in the graph (top: .tmpl 18, (none) 5, .service 1)

## Summary
- 4437 nodes · 22141 edges · 155 communities (136 shown, 19 thin omitted)
- Extraction: 85% EXTRACTED · 15% INFERRED · 0% AMBIGUOUS · INFERRED: 3391 edges (avg confidence: 0.87)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `9b25dc37`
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
- deploy_test.go
- relay_test.go
- github.com/hafio/vpn-mesh-utility
- .NodeByName
- newHarness
- api
- firewall/firewall_test.go
- planner_test.go
- net/netip.AddrPort
- start.go
- netlinkPolicy
- net/netip.Prefix
- Net
- time.Time
- net/http.Request
- sync.Mutex
- Snapshot
- `internal/server/api`
- Command reference
- Operations
- harness
- runner
- links
- Container
- agent/agent_test.go
- Agent (`internal/agent/...`)
- `internal/server/auth`
- `cmd/meshctl`
- client/client_test.go
- .exec
- `internal/server/store`
- Host
- netlinkNet
- Sync
- DNS
- Compile
- serve
- lab
- User
- Server
- serveRuntime
- Extending the code
- testing.T
- RenderSample
- net/netip.AddrPort
- Client
- meshInfo
- Net
- meshDNS
- `internal/validate`
- Role
- Firewall
- Agent protocol
- net/netip.Addr
- PhoneConfig
- UI
- NodeInfo
- HashPassword
- Security
- fetchwintun/main_test.go
- embed.go
- rulesFor
- commands.go
- Hub
- Containers
- Sync
- .readJSON
- service_windows_test.go
- resolved
- Policy
- Policy
- proto.NodeConfig
- .renderPolicies
- net/http.HandlerFunc
- Service
- File
- IdentityKeyB64
- Engine
- 7. Agent
- Handler
- MeshChange
- WriteAtomic
- meshctl/docs_test.go
- Run
- state.Dir
- usagef
- userspace
- Tx
- ConfigKeyB64
- exprs
- .BeginEnrollment
- store.Segmentation
- PublishNames
- Service
- contents_test.go
- Nodes
- samples_test.go
- meshctl
- Store
- build
- .nodeView
- .Set
- sync.Mutex
- github.com/hafio/vpn-mesh-utility/internal/server/store.Segmentation
- 8. Server
- copy
- versionData
- forms.js
- `internal/server` and `internal/server/export`
- Host
- Allocate
- context.Context
- archtest.go
- connection
- otherPolicy
- route
- service_windows.go
- Slot
- wgdev
- NewNet
- Kernel
- NewKernel
- CLAUDE.md
- Table
- Error
- Agent service (systemd)
- loadMigrations
- AliveRequest
- Read
- NewHub
- .nodesView
- compareRelease
- rig
- 6. Control plane
- Refusal
- StepError
- printStatus
- .AddMesh
- .validate
- newQR

## God Nodes (most connected - your core abstractions)
1. `Agent (`internal/agent/...`)` - 325 edges
2. `ui` - 111 edges
3. ``internal/server/api`` - 107 edges
4. `ServerConfig()` - 91 edges
5. `Session` - 86 edges
6. `Slot` - 82 edges
7. `env` - 75 edges
8. `newHarness()` - 75 edges
9. `api` - 65 edges
10. `runner` - 55 edges

## Surprising Connections (you probably didn't know these)
- `A node's agent as a Swarm service` --references--> `checkStackSample()`  [INFERRED]
  docs/security.md → deploy/samples_test.go
- `2. Enroll the hub nodes` --references--> `ui`  [INFERRED]
  docs/operations.md → internal/server/ui/pages.go
- `Dev script tasks` --references--> `build()`  [INFERRED]
  docs/developer.md → internal/agent/policy/nft_linux.go
- `The host firewall` --references--> `TestForwardingPolicies()`  [INFERRED]
  docs/security.md → internal/agent/firewall/firewall_test.go
- `Packages, and which way they may import` --references--> `TestModuleBoundaries()`  [INFERRED]
  CLAUDE.md → internal/archtest/archtest_test.go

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

## Communities (155 total, 19 thin omitted)

### Community 0 - "ui/ui_test.go"
Cohesion: 0.07
Nodes (28): entry, linkDNS, DNSRecord, FirewallRule, Node, NewNet(), NewKernel(), Refusal (+20 more)

### Community 1 - "WGKey"
Cohesion: 0.06
Nodes (59): TCPClient, TestImportIntoAMesh(), TestProxyLoopAppliesAgain(), TestRetryUDPRequest(), TestRunNeedsAnEnrollment(), NewHost(), NewRoutes(), peer() (+51 more)

### Community 2 - "io.Writer"
Cohesion: 0.17
Nodes (39): setupAgentJoin(), socketFlags(), setupVersion(), wantArgs(), setupDNS(), setupExit(), setupFirewallApply(), setupFirewallCheck() (+31 more)

### Community 3 - "Schedule"
Cohesion: 0.11
Nodes (15): Matrix, MatrixCell, The mesh firewall, PolicyRule, Schedule, Clock(), Window, Schedule() (+7 more)

### Community 4 - "htmx.min.js"
Cohesion: 0.08
Nodes (103): A(), Ae(), an(), at(), B(), Be(), bn(), bt() (+95 more)

### Community 5 - "Name"
Cohesion: 0.14
Nodes (34): RecordRequest, check(), ParseRole(), validateMeshNames(), checkGroups(), newNode(), validateSet(), settingInt() (+26 more)

### Community 6 - "meshctl — Design Spec"
Cohesion: 0.11
Nodes (18): 10. Requirements, 11. CLI reference, 12. Deployment, 13. Build, 14. Swarm notes (informational, not managed by meshctl), 15. Milestones, 16. Open questions, 1. Problem (+10 more)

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
Cohesion: 0.12
Nodes (12): fakeServer, newFakeServer(), signed(), sign(), TestAnswersMustBeSigned(), ETag(), TestETagQuotesTheHash(), Definitive() (+4 more)

### Community 11 - "deploy_test.go"
Cohesion: 0.17
Nodes (30): checkPosture(), controlEnv(), keys(), mustRead(), runScript(), sameSet(), service(), startHealth() (+22 more)

### Community 12 - "relay_test.go"
Cohesion: 0.17
Nodes (27): NewClient(), dropAll(), TestClientApply(), TestClientCarriesDatagrams(), TestClientDialsAgainAfterALoss(), TestClientWaitsBeforeDiallingAgain(), clientTLS(), addrOf() (+19 more)

### Community 14 - ".NodeByName"
Cohesion: 0.14
Nodes (18): TestMeshesAreApart(), DefaultPolicy(), joinList(), splitList(), TestMigrationGivesTheMeshAKeepalive(), TestRestoreOfASnapshotWithFirewallRules(), testSegmentation(), TestSegmentationRoundTrip() (+10 more)

### Community 15 - "newHarness"
Cohesion: 0.10
Nodes (38): adminCall(), TestAdminAddIssuesAToken(), TestAdminAddRefusesBadInput(), TestAdminClientOverTheSocket(), TestAdminContainerMode(), TestAdminErrorCodes(), TestAdminPlanErrorsChangeNothing(), TestAdminSetClearsReferences() (+30 more)

### Community 16 - "api"
Cohesion: 0.08
Nodes (21): api, apiError, decode(), reply(), hostFamilies(), decodeJSON(), errorf(), invalid() (+13 more)

### Community 17 - "firewall/firewall_test.go"
Cohesion: 0.19
Nodes (30): fakeRunner, appliedHost(), encodeCalls(), freshHost(), golden(), newFirewall(), policyInfo(), removable() (+22 more)

### Community 18 - "planner_test.go"
Cohesion: 0.05
Nodes (71): PlanError, Add a topology rule, `internal/server/planner`, containers6(), TestCheckRequested(), Check(), checkContainers(), checkContainers6() (+63 more)

### Community 19 - "net/netip.AddrPort"
Cohesion: 0.23
Nodes (8): bindBoth(), bindPair(), Listen(), dial(), isPipe(), Listen(), listenSocket(), serve()

### Community 20 - "start.go"
Cohesion: 0.19
Nodes (16): startFlag(), TestContainersDocNamesRealVariables(), checkAgent(), setupHealthStart(), fromVar(), readCapped(), runAs(), setupStart() (+8 more)

### Community 21 - "netlinkPolicy"
Cohesion: 0.19
Nodes (8): Family, netlinkPolicy, SlotOf(), dump(), family(), owned(), toRoute(), toRule()

### Community 22 - "net/netip.Prefix"
Cohesion: 0.08
Nodes (17): otherNet, Routes, index(), route(), compare(), luidOf(), onLink(), TestULAPrefix() (+9 more)

### Community 24 - "time.Time"
Cohesion: 0.07
Nodes (25): Failover, hubMove, hubState, replayCache, failures, hitWindow, LockoutError, Options (+17 more)

### Community 25 - "net/http.Request"
Cohesion: 0.08
Nodes (17): 17. Amendments, Session, meshChanged(), title(), atoi(), before(), changed(), versionNumber() (+9 more)

### Community 26 - "sync.Mutex"
Cohesion: 0.16
Nodes (8): watchdog, dial(), fits(), readFrame(), readHello(), unmapped(), Client, tunnel

### Community 27 - "Snapshot"
Cohesion: 0.11
Nodes (20): `internal/server/versions`, snapNode(), Compare(), describeDNS(), fields(), fingerprint(), keepalive(), names() (+12 more)

### Community 28 - "`internal/server/api`"
Cohesion: 0.21
Nodes (29): `internal/server/api`, cli(), ErrorMessage(), TestAdminKeepalive(), TestAdminUDPRetry(), TestContainerNetworksWithIPv6(), TestDefaultIPv6(), TestIPv6DNSRecords() (+21 more)

### Community 29 - "Command reference"
Cohesion: 0.05
Nodes (43): Command reference, Contents, meshctl agent join, meshctl agent reset, meshctl agent run, meshctl control, meshctl dns, meshctl exit (+35 more)

### Community 30 - "Operations"
Cohesion: 0.11
Nodes (18): 10. Backups, 11. When the control plane is down, 12. Troubleshooting, 13. Upgrading, 1. Run the control plane (Dokploy), 2. Enroll the hub nodes, 3. Swarm over the mesh, 4. Spokes and exits (+10 more)

### Community 31 - "harness"
Cohesion: 0.09
Nodes (6): brokenStream, countingDB, harness, signedAs(), ContainerName, Node

### Community 32 - "runner"
Cohesion: 0.09
Nodes (7): pendingApply, runner, safeApply, kick(), oneLine(), drain(), TestSafeApplyStateMachine()

### Community 34 - "Container"
Cohesion: 0.15
Nodes (7): fakeRuntime, newFakeRuntime(), clip(), Ring, Container, ContainerName, NamesRequest

### Community 35 - "agent/agent_test.go"
Cohesion: 0.07
Nodes (87): rig, hostname(), meshKey(), Run(), enroll(), enrollAs(), eventually(), joinedTo() (+79 more)

### Community 36 - "Agent (`internal/agent/...`)"
Cohesion: 0.03
Nodes (87): Agent (`internal/agent/...`), Exec, TestOneLine(), TestReportKeepsToTheServersLimits(), TestRestartNeedsAConfig(), TestUpdateHint(), TestKernelHoldsOneTable(), TestPolicyHasKernelSemantics() (+79 more)

### Community 37 - "`internal/server/auth`"
Cohesion: 0.11
Nodes (31): rig, `internal/server/auth`, New(), newRig(), TestAccountChangesEndSessions(), TestAccountManagementValidates(), TestAdminsAndGrants(), TestChangePassword() (+23 more)

### Community 38 - "`cmd/meshctl`"
Cohesion: 0.09
Nodes (49): TestAgentRunRuntimeSocket(), passwords(), runWith(), shortDir(), startAdmin(), TestAgentJoinTakesTheTokenFromTheEnvironment(), TestAgentLog(), TestAgentReset() (+41 more)

### Community 39 - "client/client_test.go"
Cohesion: 0.05
Nodes (81): ticketServer, `internal/proto`, TestJoinValidatesBeforeCallingTheServer(), Join(), New(), newClient(), TestADeadConnectionIsReplaced(), TestConfigHonoursTheETag() (+73 more)

### Community 40 - ".exec"
Cohesion: 0.07
Nodes (7): mustAffect(), boolInt(), classify(), changed(), Session, StatusUpdate, Tx

### Community 41 - "`internal/server/store`"
Cohesion: 0.15
Nodes (42): `internal/server/store`, TestKeyHistory(), TestRestoreKeepsWhatTheNodeBrought(), addMesh(), TestMeshes(), TestNodeIDsAreNeverReused(), TestRecordsStayInTheirMesh(), TestServerSettings() (+34 more)

### Community 42 - "Host"
Cohesion: 0.06
Nodes (35): Deps, Deps, bypass(), Reset(), TestTCPFallbackEnds(), TestOpen(), Open(), hexKey() (+27 more)

### Community 43 - "netlinkNet"
Cohesion: 0.12
Nodes (10): netlinkNet, blackhole(), dropRoute(), dump(), family(), prefixOf(), proxy(), TestKernelShapes() (+2 more)

### Community 44 - "Sync"
Cohesion: 0.13
Nodes (34): Sysctls, NewNet(), pfx(), TestNetHasKernelSemantics(), TestForHostWithoutIPv6(), Gateway(), Guard(), Owned() (+26 more)

### Community 45 - "DNS"
Cohesion: 0.15
Nodes (4): nameServer, DNS, Want, MeshName

### Community 46 - "Compile"
Cohesion: 0.13
Nodes (21): addrs(), addrText(), contains(), merged(), ofFamily(), portText(), services(), inRanges() (+13 more)

### Community 47 - "serve"
Cohesion: 0.19
Nodes (28): joinBody(), postJoin(), serve(), signed(), storeNode(), TestConfigAnswers304ForTheAppliedHash(), TestJoinEnrollsAndConsumesTheToken(), TestJoinRefusesAPhone() (+20 more)

### Community 49 - "lab"
Cohesion: 0.07
Nodes (26): 5. Day to day, Start, stop and remove an agent, Several meshes on one host, Coverage, End to end -- `test/e2e`, host, lab, stream (+18 more)

### Community 50 - "User"
Cohesion: 0.15
Nodes (6): scanNode(), scanAll(), User, scanUser(), AuditEntry, scanner

### Community 51 - "Server"
Cohesion: 0.14
Nodes (8): certificate(), logger(), NewUserspace(), NewUserspace(), listener, Server, ImportConfig, Options

### Community 52 - "serveRuntime"
Cohesion: 0.13
Nodes (17): TestOpenRuntime(), clip(), Detect(), meshFilter(), New(), Sockets(), inspectOf(), serveRuntime() (+9 more)

### Community 53 - "Extending the code"
Cohesion: 0.13
Nodes (12): Rechecker, Add a command, Add a database migration, Add a validator, Add an apply step, Contents, Dev script tasks, Developer guide (+4 more)

### Community 54 - "testing.T"
Cohesion: 0.05
Nodes (89): TestLogsCommand(), Add a web UI page, The web UI's pages (internal/server/ui), `internal/server/ui`, freePort(), TestDNS(), TestOtherMeshesOnTheHost(), Desired() (+81 more)

### Community 55 - "RenderSample"
Cohesion: 0.19
Nodes (15): Sample, SampleParams, NodeSamples(), docWithSamples(), parseSample(), TestContainersDocSamples(), TestNodeSamples(), TestSampleImage() (+7 more)

### Community 56 - "net/netip.AddrPort"
Cohesion: 0.13
Nodes (6): TCPServer, Listen(), ParseAddr(), Config, Funcs, UIToken

### Community 57 - "Client"
Cohesion: 0.14
Nodes (8): Client, Session, apiError(), clip(), NamesResponse, ValidChallenge(), DroppedName, StatusResponse

### Community 58 - "meshInfo"
Cohesion: 0.22
Nodes (7): AdminClient, MeshAddRequest, MeshInfo, MeshList, MeshUpdate, meshInfo(), meshPath()

### Community 59 - "Net"
Cohesion: 0.14
Nodes (7): ensureAddr(), Net, Rule, Remove(), syncDropped(), syncProxies(), syncRules()

### Community 60 - "meshDNS"
Cohesion: 0.16
Nodes (25): same(), answerOf(), ask(), meshDNS(), newRegistrar(), query(), TestNewZoneRejects(), TestSameRegistration() (+17 more)

### Community 61 - "`internal/validate`"
Cohesion: 0.09
Nodes (37): `internal/validate`, TestTimestamp(), TestTimeZone(), Timestamp(), TestRef(), TestServiceEntry(), Arg(), Key32() (+29 more)

### Community 62 - "Role"
Cohesion: 0.11
Nodes (14): statusDetail, laptop(), sameRollback(), fakeAgent, JoinResponse, LocalMesh, LocalStatus, PeerStatus (+6 more)

### Community 63 - "Firewall"
Cohesion: 0.17
Nodes (11): applied, Firewall, policy, Runner, atLeast(), exitPolicy(), normalize(), relayPolicy() (+3 more)

### Community 64 - "Agent protocol"
Cohesion: 0.10
Nodes (16): Agent protocol, Apply (agent), Container names, Contents, Errors, Join, Local API, Mesh view (+8 more)

### Community 65 - "net/netip.Addr"
Cohesion: 0.07
Nodes (29): network, hostAddrs, nameTable, zone, Config and events, TestIsPublic(), gateway(), host() (+21 more)

### Community 66 - "PhoneConfig"
Cohesion: 0.15
Nodes (21): Keys and tokens, Contents, `internal/archtest`, `internal/server/phone`, `internal/tools/vulnjudge`, Shared fixtures -- `internal/testfix`, Test catalogue, TestCheckerCatchesViolations() (+13 more)

### Community 67 - "UI"
Cohesion: 0.10
Nodes (15): hostOf(), New(), oldest(), validOrNot(), bytesize(), loadPages(), prefsFlash(), handler (+7 more)

### Community 68 - "NodeInfo"
Cohesion: 0.11
Nodes (18): ContainerNetwork, CopyInfo, live, NodeDetail, NodeInfo, NodeList, PeerInfo, PhoneProfile (+10 more)

### Community 69 - "HashPassword"
Cohesion: 0.18
Nodes (13): Access, Params, Pending, insertUser(), CheckPassword(), DefaultParams(), HashPassword(), TestCheckPasswordNeverEchoesThePassword() (+5 more)

### Community 70 - "Security"
Cohesion: 0.17
Nodes (12): A node's agent as a Swarm service, Changes a node asks for, Contents, DNS, Interfaces the agent did not create, Security, TCP fallback (internal/agent/relay), The host firewall (+4 more)

### Community 71 - "fetchwintun/main_test.go"
Cohesion: 0.20
Nodes (15): `internal/tools/fetchwintun`, Pin, Sum(), download(), extract(), fetch(), main(), run() (+7 more)

### Community 72 - "embed.go"
Cohesion: 0.36
Nodes (12): ComposeControl(), RenderInstall(), RenderInstallPS1(), renderPS1(), RenderReinstall(), RenderReinstallPS1(), renderShell(), RenderUninstall() (+4 more)

### Community 73 - "rulesFor"
Cohesion: 0.36
Nodes (11): nrptRule, desired(), domainName(), fromRules(), keyPart(), nrptKey(), ownedKey(), rootKey() (+3 more)

### Community 74 - "commands.go"
Cohesion: 0.08
Nodes (37): agentCommands(), agentLog(), argSynopsis(), commands(), newFlags(), parseArgs(), parseFlags(), printFlags() (+29 more)

### Community 75 - "Hub"
Cohesion: 0.11
Nodes (8): Change, Stream, subscription, blockingHost, Handlers, NewReconciler(), ConfigEvent, UDPRetryEvent

### Community 76 - "Containers"
Cohesion: 0.14
Nodes (14): 1. The mesh network, once per host, 2. The agent, 3. A service on the mesh, 4. Docker Desktop on Windows, A client node on the host network, A host-mode node's containers, Choosing how to run each node, Container mode (+6 more)

### Community 77 - "Sync"
Cohesion: 0.22
Nodes (4): IPv6Host, Policy, V6Support, Sync()

### Community 78 - ".readJSON"
Cohesion: 0.22
Nodes (3): Host, Refused, Session

### Community 79 - "service_windows_test.go"
Cohesion: 0.24
Nodes (6): Name(), TestNoWindowsServiceHere(), executes(), TestHandlerReportsAFailedRun(), TestHandlerStopsTheAgent(), TestNotAService()

### Community 80 - "resolved"
Cohesion: 0.22
Nodes (7): Domain, fakeRegistrar, linkDomain, Registration, resolved, classify(), foreignNetns()

### Community 81 - "Policy"
Cohesion: 0.13
Nodes (27): NewPolicy(), NewPolicy(), NewPolicy(), TestBuildBatch(), TestKernelNeedsPrivilege(), Compile(), compile(), dualPolicy() (+19 more)

### Community 82 - "Policy"
Cohesion: 0.25
Nodes (4): Policy, mutate(), Route, Rule

### Community 83 - "proto.NodeConfig"
Cohesion: 0.15
Nodes (6): forHost(), proxied(), Desired(), withDomains(), phoneDNS(), Interface

### Community 84 - ".renderPolicies"
Cohesion: 0.08
Nodes (24): anyText(), listOf(), listText(), newPolicyForm(), objectRows(), readPolicyForm(), readZoneForm(), ruleRows() (+16 more)

### Community 85 - "net/http.HandlerFunc"
Cohesion: 0.19
Nodes (9): asset(), TestCookieAndCSRF(), ClearCookie(), CookieValue(), SetCookie(), group(), sameOrigin(), TestHelpers() (+1 more)

### Community 86 - "Service"
Cohesion: 0.14
Nodes (9): Registrar, resolver, Service, New(), NewRegistrar(), NewRegistrar(), NewRegistrar(), exchange() (+1 more)

### Community 87 - "File"
Cohesion: 0.24
Nodes (6): OpenFile(), lockFile(), unlockFile(), lockFile(), unlockFile(), File

### Community 88 - "IdentityKeyB64"
Cohesion: 0.12
Nodes (11): TestNodePhone(), TestNodeShowAnEnrolledServer(), TestNodeRetryUDP(), TestKeyHistoryErrors(), ownKeepalive(), DNSRecord, restoredKeepalive(), nullInt() (+3 more)

### Community 90 - "7. Agent"
Cohesion: 0.25
Nodes (8): 7.1 WireGuard backend, 7.2 Routes, 7.3 Exit switching (spokes), 7.4 DNS, 7.5 Firewall rendering, 7.6 Local UI, 7.7 Platform packaging, 7. Agent

### Community 91 - "Handler"
Cohesion: 0.25
Nodes (6): Client, Logs, Handler(), logs(), refusal(), Funcs

### Community 92 - "MeshChange"
Cohesion: 0.21
Nodes (9): MeshChange, meshChange(), movePolicy(), place(), refKind(), rename(), saveAt(), setSegmentation() (+1 more)

### Community 93 - "WriteAtomic"
Cohesion: 0.13
Nodes (12): `internal/fsutil`, NewUserspace(), Ensure(), install(), renameRetrying(), syncDir(), TestRenameRetrying(), TestTransientRename() (+4 more)

### Community 94 - "meshctl/docs_test.go"
Cohesion: 0.26
Nodes (11): flagName(), cell(), envDoc(), renderCommands(), sentence(), TestCommandsDoc(), TestEveryCommandHasHelp(), TestHelpShowsFlagsAsTheDocsDo() (+3 more)

### Community 95 - "Run"
Cohesion: 0.12
Nodes (18): DB, Deps, NewNodes(), New(), NewAdmin(), newAPI(), distHarness(), TestDownloadsServeOnlyAllowlistedNames() (+10 more)

### Community 96 - "state.Dir"
Cohesion: 0.12
Nodes (6): bodyMessage(), Pinned, SignedBody, refusalMessage(), JoinRecord, Local

### Community 97 - "usagef"
Cohesion: 0.14
Nodes (38): asAdmin(), checkMachineIDFile(), dataHelp(), dirMesh(), givenDir(), installedDir(), joinedAt(), joinFlags() (+30 more)

### Community 98 - "userspace"
Cohesion: 0.07
Nodes (9): Holder(), adapterPart(), adapterSlot(), adapterGUID(), defaultInterface(), exitRoutes(), unspecified(), DefaultRouter (+1 more)

### Community 99 - "Tx"
Cohesion: 0.09
Nodes (11): SoleMesh(), freeSlot(), PickMesh(), pickMesh(), Mesh, newUUID(), scanMesh(), Tx (+3 more)

### Community 100 - "ConfigKeyB64"
Cohesion: 0.11
Nodes (25): TestDefaultSocket(), TestMeshAddresses(), meshAddresses(), listenPipe(), pipeName(), servePipe(), TestPipeIsForAdministratorsOnly(), TestStatusOverAPipe() (+17 more)

### Community 101 - "exprs"
Cohesion: 0.21
Nodes (6): exprs(), ifname(), intervalAddrElems(), intervalElems(), TestExprs(), nftOp

### Community 102 - ".BeginEnrollment"
Cohesion: 0.24
Nodes (6): Config, DB, Sealer, aad(), newTOTPKey(), TestNewTOTPKeyRebuildsAStoredSecret()

### Community 104 - "store.Segmentation"
Cohesion: 0.18
Nodes (6): policyNames(), LegacySegmentation(), describeSegmentation(), FirewallRule, SegGroup, SegObject

### Community 105 - "PublishNames"
Cohesion: 0.13
Nodes (18): DNSEntry, meshSpace, NameEntry, NameSet, checkApart(), clash(), freeCIDR(), spaceOf() (+10 more)

### Community 106 - "Service"
Cohesion: 0.14
Nodes (10): Lockout, resetTOTP(), fullExpiry(), Service, keepAdmin(), load(), session(), hashCookie() (+2 more)

### Community 107 - "contents_test.go"
Cohesion: 0.57
Nodes (6): docFiles(), heading(), slug(), TestDocsOpenWithContents(), TestWithContents(), withContents()

### Community 108 - "Nodes"
Cohesion: 0.08
Nodes (43): Actor, Enrollment, NodeChange, Nodes, PhoneRequest, Result, updateHint(), OlderRelease() (+35 more)

### Community 109 - "samples_test.go"
Cohesion: 0.22
Nodes (15): block, ImageRef(), checkComposeSample(), checkKubeSample(), checkRunSample(), checkStackSample(), dig(), docBlocks() (+7 more)

### Community 110 - "meshctl"
Cohesion: 0.29
Nodes (7): Building, Contents, Documentation, How it fits together, meshctl, Quick start, Status

### Community 111 - "Store"
Cohesion: 0.13
Nodes (10): TestMigrationMakesMeshOne(), insertAt5(), openAt(), TestMigrationGivesTheMeshAUDPRetry(), TestMigrationRenamesServerToHub(), TestMigrationTurnsRulesIntoPolicies(), Store, code() (+2 more)

### Community 112 - "build"
Cohesion: 0.33
Nodes (4): build(), conn(), nftBatch, nftKernel

### Community 113 - ".nodeView"
Cohesion: 0.27
Nodes (10): CopyLine(), Health(), SeenLabel(), SharesLine(), TestDashboardHealth(), TestLiveness(), TestDuplicateIsRefused(), bytesize() (+2 more)

### Community 114 - ".Set"
Cohesion: 0.31
Nodes (7): nrpt, parseServers(), serverList(), TestNRPTServers(), deleteRule(), flush(), ownedKeys()

### Community 115 - "sync.Mutex"
Cohesion: 0.11
Nodes (6): syncBuffer, stallProxy, capped, newStallProxy(), syncBuffer, syncBuffer

### Community 116 - "github.com/hafio/vpn-mesh-utility/internal/server/store.Segmentation"
Cohesion: 0.25
Nodes (7): segLiteral, segDoc, segLiterals(), plannerSegmentation(), PolicyZone(), ReadSegmentation(), TestSegmentationFile()

### Community 117 - "8. Server"
Cohesion: 0.40
Nodes (5): 8.1 Storage, 8.2 Data model, 8.3 Web UI, 8.4 Authentication, 8. Server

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
Cohesion: 0.09
Nodes (42): `internal/server` and `internal/server/export`, Document, FromSnapshot(), Read(), dualSnapshot(), legacy(), snapshot(), TestDualStackExport() (+34 more)

### Community 122 - "Host"
Cohesion: 0.09
Nodes (6): routedHost, link, exitHost, Host, SyncAddrs(), ExitRouter

### Community 123 - "Allocate"
Cohesion: 0.27
Nodes (10): Allocate(), AllocateContainers(), Block(), CheckMeshCIDR(), RangeFor(), TestAllocateContainers(), TestAllocateLowestFree(), TestBlockMatchesTheSpecAddressPlan() (+2 more)

### Community 124 - "context.Context"
Cohesion: 0.05
Nodes (25): IPv6Request, IPv6View, NodeAddRequest, NodeSetRequest, ReachRequest, SegmentView, UDPRetryAsk, ZoneView (+17 more)

### Community 125 - "archtest.go"
Cohesion: 0.33
Nodes (7): Rule, Violation, Check(), importsOf(), ModuleRoot(), under(), underAny()

### Community 126 - "connection"
Cohesion: 0.13
Nodes (9): AdminError, andList(), connection(), retryFlash(), TestConnection(), runProxy(), TestMain(), peerRow (+1 more)

### Community 128 - "route"
Cohesion: 0.21
Nodes (11): Route, route, Add an agent API route, AdminRoutes(), describe(), Routes(), TestRoutesAreDocumented(), Routes() (+3 more)

### Community 130 - "Slot"
Cohesion: 0.14
Nodes (10): Pipe(), Priorities(), TestSlotOf(), NewKernel(), NewKernel(), SysctlKeys(), Slot, InterfaceSlot() (+2 more)

### Community 134 - "Kernel"
Cohesion: 0.13
Nodes (5): Kernel, Chain, Enforcer, Kernel, noKernel

### Community 136 - "CLAUDE.md"
Cohesion: 0.25
Nodes (7): Determinism and goldens, graphify, Packages, and which way they may import, Security invariants, Style, What this repo is, You do not run the gates

### Community 137 - "Table"
Cohesion: 0.36
Nodes (5): NewTable(), Table, Sync(), NewTable(), NewTable()

### Community 139 - "Agent service (systemd)"
Cohesion: 0.33
Nodes (7): hereDoc(), TestInstallDataDropIn(), TestInstallDataRecord(), TestUnitPosture(), SystemdUnit(), Agent service (systemd), DataDir()

### Community 140 - "loadMigrations"
Cohesion: 0.33
Nodes (3): loadMigrations(), TestLoadMigrationsValidatesNames(), migration

### Community 142 - "Read"
Cohesion: 0.38
Nodes (7): source, clean(), first(), fromFile(), sources(), Read(), sources()

### Community 144 - "NewHub"
Cohesion: 0.33
Nodes (7): NewHub(), closed(), TestHubDeliversChallenges(), TestHubDeliversUDPRetries(), TestHubLatestWins(), TestHubNudgesEveryStream(), TestHubReplacesKicksAndCloses()

### Community 145 - ".nodesView"
Cohesion: 0.33
Nodes (5): dashboardData, nodeForm, nodeRow, nodesData, peerSeen

### Community 146 - "compareRelease"
Cohesion: 0.40
Nodes (6): comparePreToken(), compareRelease(), isDigit(), parseRelease(), preToken(), release

### Community 148 - "6. Control plane"
Cohesion: 0.40
Nodes (5): 6.1 Enrollment, 6.2 Request authentication, 6.3 Config sync, 6.4 Safe apply, 6. Control plane

### Community 151 - "printStatus"
Cohesion: 0.40
Nodes (5): TestBytesize(), dnsLine(), ago(), bytesize(), printStatus()

### Community 152 - ".AddMesh"
Cohesion: 0.24
Nodes (8): MeshSetRequest, SettingsRequest, Container-mode agent, meshCIDR(), CheckServerDomains(), TestCheckServerDomains(), Domains(), Zone()

### Community 154 - "newQR"
Cohesion: 0.67
Nodes (3): newQR(), phoneData, qrCode

## Knowledge Gaps
- **2 isolated node(s):** `github.com/hafio/vpn-mesh-utility`, `NO_COLOR`
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 447 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **19 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Agent (`internal/agent/...`)` connect `Agent (`internal/agent/...`)` to `WGKey`, `fakeServer`, `relay_test.go`, `firewall/firewall_test.go`, `rig`, `time.Time`, `runner`, `agent/agent_test.go`, `client/client_test.go`, `Host`, `Sync`, `DNS`, `serveRuntime`, `testing.T`, `net/netip.AddrPort`, `meshDNS`, `net/netip.Addr`, `PhoneConfig`, `rulesFor`, `service_windows_test.go`, `Policy`, `proto.NodeConfig`, `ConfigKeyB64`, `exprs`, `.Set`, `Host`?**
  _High betweenness centrality (0.034) - this node is a cross-community bridge._
- **Are the 324 inferred relationships involving `Agent (`internal/agent/...`)` (e.g. with `.SetFail()` and `TCPClient`) actually correct?**
  _`Agent (`internal/agent/...`)` has 324 INFERRED edges - model-reasoned connections that need verification._
- **What connects `github.com/hafio/vpn-mesh-utility`, `NO_COLOR` to the rest of the system?**
  _2 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `ui/ui_test.go` be split into smaller, more focused modules?**
  _Cohesion score 0.07019412305755918 - nodes in this community are weakly interconnected._
- **Why does `Node` connect `planner_test.go` to `ui/ui_test.go`, `net/netip.Addr`, `Nodes`, `net/netip.Prefix`, `net/netip.AddrPort`, `Role`?**
  _High betweenness centrality (0.028) - this node is a cross-community bridge._
- **Should `WGKey` be split into smaller, more focused modules?**
  _Cohesion score 0.06202435312024353 - nodes in this community are weakly interconnected._
- **Why does `lab` connect `lab` to `ui/ui_test.go`, `testing.T`?**
  _High betweenness centrality (0.025) - this node is a cross-community bridge._