# Graph Report - vpn-mesh-utility  (2026-12-03)

## Corpus Check
- 372 files · ~466,420 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 24 file(s) not represented in the graph (top: .tmpl 18, (none) 5, .service 1)

## Summary
- 4425 nodes · 22007 edges · 156 communities (126 shown, 30 thin omitted)
- Extraction: 85% EXTRACTED · 15% INFERRED · 0% AMBIGUOUS · INFERRED: 3377 edges (avg confidence: 0.87)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `726791bd`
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
- Session
- `internal/server/api`
- api
- Node
- planner_test.go
- net/netip.AddrPort
- start.go
- Sync
- net/netip.Prefix
- Net
- time.Time
- ui
- sync.Mutex
- Snapshot
- Pinned
- Command reference
- Operations
- harness
- runner
- IPNet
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
- env
- lab
- scanAll
- Server
- serveRuntime
- Extending the code
- testing.T
- RenderSample
- TCPClient
- Client
- .AddMesh
- Tx
- meshDNS
- `internal/validate`
- Serve
- Firewall
- Agent protocol
- net/netip.Addr
- PhoneConfig
- UI
- api.NodeInfo
- planner.Input
- Security
- fetchwintun/main_test.go
- embed.go
- rulesFor
- meshctl/docs_test.go
- Hub
- Containers
- Deps
- .readJSON
- service_windows_test.go
- resolved
- Policy
- otherNet
- proto.NodeConfig
- .renderPolicies
- newClient
- Service
- File
- Version
- Engine
- 7. Agent
- LocalStatus
- MeshChange
- WriteAtomic
- TestControlComposePosture
- Run
- state.Dir
- usagef
- userspace
- .queryRow
- Run
- Runtime
- testEnv
- install
- PublishNames
- Service
- contents_test.go
- MeshTx
- samples_test.go
- meshctl
- Tx
- io.Reader
- .nodeView
- .Set
- sync.Mutex
- errorf
- 8. Server
- copy
- .renderVersion
- forms.js
- `internal/server` and `internal/server/export`
- .SetExit
- versions.Diff
- context.Context
- AuditEntry
- TestMain
- Registration
- route
- service_windows.go
- Slot
- wgdev
- NewNet
- exprs
- NewKernel
- AdminError
- NewNet
- Error
- entry
- Refusal
- AliveRequest
- usageError
- IPv6View
- .nodesView
- Error
- Keys
- 6. Control plane
- Refusal
- StepError
- planner.Problem
- Container-mode agent
- NewKernel
- StatusError

## God Nodes (most connected - your core abstractions)
1. `Agent (`internal/agent/...`)` - 319 edges
2. `ui` - 111 edges
3. ``internal/server/api`` - 106 edges
4. `ServerConfig()` - 91 edges
5. `Session` - 86 edges
6. `Slot` - 82 edges
7. `env` - 75 edges
8. `newHarness()` - 75 edges
9. `api` - 65 edges
10. `runner` - 55 edges

## Surprising Connections (you probably didn't know these)
- `2. Enroll the hub nodes` --references--> `ui`  [INFERRED]
  docs/operations.md → internal/server/ui/pages.go
- `A node's agent as a Swarm service` --references--> `checkStackSample()`  [INFERRED]
  docs/security.md → deploy/samples_test.go
- `Dev script tasks` --references--> `build()`  [INFERRED]
  docs/developer.md → internal/agent/policy/nft_linux.go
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

## Communities (156 total, 30 thin omitted)

### Community 0 - "ui/ui_test.go"
Cohesion: 0.07
Nodes (23): linkDNS, DNSRecord, FirewallRule, Node, Priorities(), SlotOf(), TestSlotOf(), logsData (+15 more)

### Community 1 - "WGKey"
Cohesion: 0.12
Nodes (46): TestProxyLoopAppliesAgain(), TestRetryUDPRequest(), TestRunNeedsTheDataDirToItself(), NewHost(), NewRoutes(), IsStepError(), New(), failed() (+38 more)

### Community 2 - "io.Writer"
Cohesion: 0.13
Nodes (31): setupFirewallApply(), setupFirewallShow(), setupIPv6(), printMesh(), setupMeshAdd(), setupMeshRemove(), setupMeshSet(), setupMeshShow() (+23 more)

### Community 3 - "Schedule"
Cohesion: 0.11
Nodes (15): Matrix, MatrixCell, The mesh firewall, PolicyRule, Schedule, Clock(), Window, Schedule() (+7 more)

### Community 4 - "htmx.min.js"
Cohesion: 0.08
Nodes (103): A(), Ae(), an(), at(), B(), Be(), bn(), bt() (+95 more)

### Community 5 - "Name"
Cohesion: 0.12
Nodes (39): check(), ParseRole(), validateMeshNames(), newNode(), validateSet(), settingInt(), ToSnapshot(), Endpoint6() (+31 more)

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
Cohesion: 0.15
Nodes (6): fakeServer, newFakeServer(), ETag(), Definitive(), SignRefusal(), TestSignedRefusals()

### Community 11 - "deploy_test.go"
Cohesion: 0.19
Nodes (26): hereDoc(), mustRead(), runScript(), TestImageDataDir(), TestInstallChangesOnlyTheMarkers(), TestInstallChecksTheDataDir(), TestInstallDataDropIn(), TestInstallDataRecord() (+18 more)

### Community 12 - "relay_test.go"
Cohesion: 0.17
Nodes (25): freePort(), NewClient(), dropAll(), TestClientApply(), TestClientCarriesDatagrams(), TestClientDialsAgainAfterALoss(), TestClientWaitsBeforeDiallingAgain(), clientTLS() (+17 more)

### Community 14 - "Session"
Cohesion: 0.10
Nodes (10): Session, listOf(), meshChanged(), title(), atoi(), changed(), message(), actor() (+2 more)

### Community 15 - "`internal/server/api`"
Cohesion: 0.06
Nodes (97): brokenStream, `internal/server/api`, cli(), ErrorMessage(), NewNodes(), adminCall(), TestAdminAddIssuesAToken(), TestAdminAddRefusesBadInput() (+89 more)

### Community 16 - "api"
Cohesion: 0.09
Nodes (18): api, Nodes, decode(), reply(), hostFamilies(), decodeJSON(), readBody(), writeJSON() (+10 more)

### Community 17 - "Node"
Cohesion: 0.15
Nodes (11): checkUsable(), ContainerNetwork(), endpoints(), sortPeers(), sortPrefixes(), sortRules(), fam, Node (+3 more)

### Community 18 - "planner_test.go"
Cohesion: 0.12
Nodes (49): Add a topology rule, `internal/server/planner`, peer(), TestCheckRequested(), TestRangeFor(), Compute(), deliver(), deliverAddr() (+41 more)

### Community 19 - "net/netip.AddrPort"
Cohesion: 0.15
Nodes (11): bindBoth(), bindPair(), Listen(), dial(), isPipe(), Listen(), listenSocket(), Listen() (+3 more)

### Community 20 - "start.go"
Cohesion: 0.12
Nodes (29): flagName(), cell(), envDoc(), renderCommands(), sentence(), startFlag(), TestCommandsDoc(), TestContainersDocNamesRealVariables() (+21 more)

### Community 21 - "Sync"
Cohesion: 0.05
Nodes (28): IPv6Host, Family, netlinkPolicy, otherPolicy, Policy, mutate(), Desired(), Policy (+20 more)

### Community 22 - "net/netip.Prefix"
Cohesion: 0.08
Nodes (27): Routes, NewTable(), compare(), Table, Sync(), NewTable(), luidOf(), NewTable() (+19 more)

### Community 24 - "time.Time"
Cohesion: 0.08
Nodes (18): Failover, replayCache, failures, hitWindow, LockoutError, dnsLine(), waitApplied(), ago() (+10 more)

### Community 25 - "ui"
Cohesion: 0.08
Nodes (15): 17. Amendments, TestCookieAndCSRF(), ClearCookie(), CookieValue(), SetCookie(), before(), writeHTML(), New() (+7 more)

### Community 26 - "sync.Mutex"
Cohesion: 0.17
Nodes (10): dial(), fits(), readFrame(), sendFrame(), TestFrames(), writeFrame(), unmapped(), Client (+2 more)

### Community 27 - "Snapshot"
Cohesion: 0.12
Nodes (22): Contents, `internal/server/versions`, `internal/tools/vulnjudge`, Test catalogue, dualSnapshot(), snapNode(), Compare(), describeDNS() (+14 more)

### Community 28 - "Pinned"
Cohesion: 0.29
Nodes (3): bodyMessage(), Pinned, refusalMessage()

### Community 29 - "Command reference"
Cohesion: 0.05
Nodes (43): Command reference, Contents, meshctl agent join, meshctl agent reset, meshctl agent run, meshctl control, meshctl dns, meshctl exit (+35 more)

### Community 30 - "Operations"
Cohesion: 0.11
Nodes (18): 10. Backups, 11. When the control plane is down, 12. Troubleshooting, 13. Upgrading, 1. Run the control plane (Dokploy), 2. Enroll the hub nodes, 3. Swarm over the mesh, 4. Spokes and exits (+10 more)

### Community 31 - "harness"
Cohesion: 0.09
Nodes (6): harness, policyNames(), ContainerName, describeSegmentation(), SegGroup, SegObject

### Community 32 - "runner"
Cohesion: 0.08
Nodes (12): pendingApply, runner, safeApply, statusDetail, Result, kick(), oneLine(), TestOneLine() (+4 more)

### Community 33 - "IPNet"
Cohesion: 0.08
Nodes (15): Status, One image, two modes, AddrPort(), IPNet(), Prefix(), TestAddrPort(), TestPrefixRoundTrip(), TestPrefixUnmapsIPv4() (+7 more)

### Community 34 - "Container"
Cohesion: 0.12
Nodes (12): fakeRuntime, newFakeRuntime(), clip(), Ring, Container, Of(), TestOf(), TestOfCapsTheNames() (+4 more)

### Community 35 - "agent/agent_test.go"
Cohesion: 0.09
Nodes (70): rig, Shared fixtures -- `internal/testfix`, enroll(), enrollAs(), eventually(), joinedTo(), newDir(), ranHere() (+62 more)

### Community 36 - "Agent (`internal/agent/...`)"
Cohesion: 0.05
Nodes (80): The host firewall, Agent (`internal/agent/...`), fakeRunner, TestRestartNeedsAConfig(), pfx(), TestConfigureHasKernelSemantics(), TestKernelHoldsOneTable(), TestNetHasKernelSemantics() (+72 more)

### Community 37 - "`internal/server/auth`"
Cohesion: 0.11
Nodes (30): rig, `internal/server/auth`, newRig(), TestAccountChangesEndSessions(), TestAccountManagementValidates(), TestAdminsAndGrants(), TestChangePassword(), TestEnrolmentReusesItsSecretAndPeekDoesNotSlide() (+22 more)

### Community 38 - "`cmd/meshctl`"
Cohesion: 0.09
Nodes (53): TestAgentRunRuntimeSocket(), shortDir(), startAdmin(), TestAgentLog(), TestAgentReset(), TestAgentRunNeedsAJoin(), TestBytesize(), TestControlFlagErrors() (+45 more)

### Community 39 - "client/client_test.go"
Cohesion: 0.05
Nodes (67): ticketServer, `internal/proto`, TestEventsDeliversConfigEvents(), testSession(), newTicketServer(), sessionClient(), TestBye(), TestChallengesAreAnswered() (+59 more)

### Community 40 - ".exec"
Cohesion: 0.12
Nodes (5): newUUID(), boolInt(), classify(), changed(), Session

### Community 41 - "`internal/server/store`"
Cohesion: 0.07
Nodes (72): `internal/server/store`, TestReconcilerVersionsOnlyRealChanges(), TestKeyHistory(), TestRestoreKeepsWhatTheNodeBrought(), addMesh(), TestMeshes(), TestMeshesAreApart(), TestMigrationMakesMeshOne() (+64 more)

### Community 42 - "Host"
Cohesion: 0.05
Nodes (36): link, rig, Host, Sysctl, TestLinksAddressesAndFailures(), hexKey(), ParseUAPI(), getAnswer() (+28 more)

### Community 43 - "netlinkNet"
Cohesion: 0.11
Nodes (12): netlinkNet, Owned(), SlotOf(), TestSlotOf(), blackhole(), dropRoute(), dump(), family() (+4 more)

### Community 44 - "Sync"
Cohesion: 0.09
Nodes (35): Sysctls, NewNet(), TestTeardownFakes(), ensureAddr(), Gateway(), Net, Rule, Guard() (+27 more)

### Community 45 - "DNS"
Cohesion: 0.15
Nodes (5): nameServer, DNS, Want, newNameTable(), MeshName

### Community 46 - "Compile"
Cohesion: 0.09
Nodes (22): addrs(), addrText(), contains(), merged(), ofFamily(), portText(), services(), inRanges() (+14 more)

### Community 47 - "env"
Cohesion: 0.20
Nodes (31): setupAgentJoin(), setupAgentReset(), socketFlags(), setupVersion(), parseSocket(), wantArgs(), setupDNS(), setupExit() (+23 more)

### Community 49 - "lab"
Cohesion: 0.05
Nodes (40): Rule, Violation, Determinism and goldens, graphify, Packages, and which way they may import, Security invariants, Style, What this repo is (+32 more)

### Community 50 - "scanAll"
Cohesion: 0.23
Nodes (4): scanMesh(), scanNode(), scanAll(), scanner

### Community 51 - "Server"
Cohesion: 0.13
Nodes (9): TCPServer, certificate(), logger(), TestCertificate(), NewUserspace(), NewUserspace(), Server, ImportConfig (+1 more)

### Community 52 - "serveRuntime"
Cohesion: 0.20
Nodes (14): TestOpenRuntime(), Detect(), New(), Sockets(), inspectOf(), serveRuntime(), serveRuntimeOn(), TestDetect() (+6 more)

### Community 53 - "Extending the code"
Cohesion: 0.20
Nodes (10): Add a command, Add a database migration, Add a validator, Contents, Dev script tasks, Developer guide, Extending the code, Goldens (+2 more)

### Community 54 - "testing.T"
Cohesion: 0.06
Nodes (71): Add a web UI page, The web UI's pages (internal/server/ui), `internal/server/ui`, TestDNS(), TestTemplatesHaveNoScript(), next(), distHarness(), TestDownloadsServeOnlyAllowlistedNames() (+63 more)

### Community 55 - "RenderSample"
Cohesion: 0.24
Nodes (11): SampleParams, Sample, NodeSamples(), TestNodeSamples(), TestSampleImage(), TestWindowsSamples(), RenderSample(), stackSuffix() (+3 more)

### Community 56 - "TCPClient"
Cohesion: 0.14
Nodes (4): TCPClient, TCPServer, TCPClient, TestTCPFakes()

### Community 57 - "Client"
Cohesion: 0.12
Nodes (7): Client, Session, apiError(), clip(), NamesResponse, ValidChallenge(), DroppedName

### Community 58 - ".AddMesh"
Cohesion: 0.08
Nodes (23): AdminClient, MeshAddRequest, MeshInfo, MeshList, MeshSetRequest, meshSpace, MeshUpdate, UDPRetryAsk (+15 more)

### Community 59 - "Tx"
Cohesion: 0.14
Nodes (3): mustAffect(), StatusUpdate, Tx

### Community 60 - "meshDNS"
Cohesion: 0.20
Nodes (21): same(), answerOf(), ask(), meshDNS(), newRegistrar(), query(), TestNewZoneRejects(), TestSameRegistration() (+13 more)

### Community 61 - "`internal/validate`"
Cohesion: 0.10
Nodes (33): `internal/validate`, TestTimeZone(), AddrEntry(), TestAddrEntry(), TestAddrRangePrefix(), TestRef(), TestServiceEntry(), Arg() (+25 more)

### Community 62 - "Serve"
Cohesion: 0.10
Nodes (25): listenPipe(), pipeName(), servePipe(), TestPipeIsForAdministratorsOnly(), TestStatusOverAPipe(), waitPipe(), Serve(), serve() (+17 more)

### Community 63 - "Firewall"
Cohesion: 0.12
Nodes (14): Rechecker, Add an apply step, applied, Firewall, policy, Runner, atLeast(), exitPolicy() (+6 more)

### Community 64 - "Agent protocol"
Cohesion: 0.15
Nodes (13): Agent protocol, Apply (agent), Container names, Contents, Errors, Join, Local API, Mesh view (+5 more)

### Community 65 - "net/netip.Addr"
Cohesion: 0.08
Nodes (26): network, hostAddrs, nameTable, zone, Config and events, TestIsPublic(), gateway(), host() (+18 more)

### Community 66 - "PhoneConfig"
Cohesion: 0.21
Nodes (16): Keys and tokens, `internal/server/phone`, Hub(), joinSet(), NewKey(), Render(), aliceKey(), dualPhone() (+8 more)

### Community 67 - "UI"
Cohesion: 0.12
Nodes (16): asset(), hostOf(), New(), oldest(), golden(), TestDashboard(), validOrNot(), bytesize() (+8 more)

### Community 68 - "api.NodeInfo"
Cohesion: 0.21
Nodes (11): live, PeerInfo, liveness(), PeerAlive(), PeerSeen(), quietLimit(), TestPeerAlive(), PeerStatus (+3 more)

### Community 69 - "planner.Input"
Cohesion: 0.13
Nodes (17): activeAt(), zoneOf(), Check(), checkContainers(), checkContainers6(), checkDNS(), checkNode6(), sortedByID() (+9 more)

### Community 70 - "Security"
Cohesion: 0.14
Nodes (14): TestSamplesRefuseHostileValues(), A node's agent as a Swarm service, A node's container on the host network (the NAS), Changes a node asks for, Contents, DNS, Interfaces the agent did not create, Security (+6 more)

### Community 71 - "fetchwintun/main_test.go"
Cohesion: 0.21
Nodes (17): `internal/tools/fetchwintun`, Pin, install(), Sum(), TestInstall(), download(), extract(), fetch() (+9 more)

### Community 72 - "embed.go"
Cohesion: 0.36
Nodes (12): RenderInstall(), RenderInstallPS1(), renderPS1(), RenderReinstall(), RenderReinstallPS1(), renderShell(), RenderUninstall(), RenderUninstallPS1() (+4 more)

### Community 73 - "rulesFor"
Cohesion: 0.33
Nodes (12): nrptRule, desired(), domainName(), TestZoneFollowsTheConfig(), fromRules(), keyPart(), nrptKey(), ownedKey() (+4 more)

### Community 74 - "meshctl/docs_test.go"
Cohesion: 0.18
Nodes (19): agentCommands(), argSynopsis(), commands(), newFlags(), parseArgs(), parseFlags(), printFlags(), shownDefault() (+11 more)

### Community 75 - "Hub"
Cohesion: 0.11
Nodes (9): Change, Result, Stream, subscription, blockingHost, Handlers, NewReconciler(), ConfigEvent (+1 more)

### Community 76 - "Containers"
Cohesion: 0.12
Nodes (16): docWithSamples(), TestContainersDocSamples(), 1. The mesh network, once per host, 2. The agent, 3. A service on the mesh, 4. Docker Desktop on Windows, A client node on the host network, A host-mode node's containers (+8 more)

### Community 77 - "Deps"
Cohesion: 0.13
Nodes (15): Deps, Sysctls, New(), New(), fakeProc(), TestApplyChangesOnlyWhatDiffers(), TestApplyContainerKeys(), TestApplyRefusesUnknownKeysBeforeTouchingAPath() (+7 more)

### Community 78 - ".readJSON"
Cohesion: 0.22
Nodes (3): Host, Refused, Session

### Community 79 - "service_windows_test.go"
Cohesion: 0.24
Nodes (6): Name(), TestNoWindowsServiceHere(), executes(), TestHandlerReportsAFailedRun(), TestHandlerStopsTheAgent(), TestNotAService()

### Community 80 - "resolved"
Cohesion: 0.31
Nodes (5): linkDomain, resolved, classify(), foreignNetns(), TestClassifyBusErrors()

### Community 81 - "Policy"
Cohesion: 0.13
Nodes (28): NewPolicy(), NewPolicy(), NewPolicy(), TestBuildBatch(), TestKernelNeedsPrivilege(), Compile(), compile(), dualPolicy() (+20 more)

### Community 83 - "proto.NodeConfig"
Cohesion: 0.11
Nodes (15): forHost(), proxied(), TestForHostWithoutIPv6(), Desired(), prefixes(), TestDesiredSkipsTheDefaultRoutesAndDuplicates(), TestSyncAddsThenRemovesAndIsIdempotent(), goldenConfig() (+7 more)

### Community 84 - ".renderPolicies"
Cohesion: 0.09
Nodes (23): anyText(), listText(), newPolicyForm(), objectRows(), readPolicyForm(), readZoneForm(), ruleRows(), scheduleText() (+15 more)

### Community 85 - "newClient"
Cohesion: 0.09
Nodes (33): Options, signed(), TestDefaultSocket(), TestJoinValidatesBeforeCallingTheServer(), Join(), New(), newPinging(), newClient() (+25 more)

### Community 86 - "Service"
Cohesion: 0.13
Nodes (10): Registrar, resolver, Service, Start, stop and remove an agent, New(), NewRegistrar(), NewRegistrar(), NewRegistrar() (+2 more)

### Community 87 - "File"
Cohesion: 0.16
Nodes (10): agentLog(), main(), ttyPassword(), OpenFile(), TestFileRotates(), lockFile(), unlockFile(), lockFile() (+2 more)

### Community 89 - "Engine"
Cohesion: 0.15
Nodes (3): dialing, Engine, rxSeen

### Community 90 - "7. Agent"
Cohesion: 0.25
Nodes (8): 7.1 WireGuard backend, 7.2 Routes, 7.3 Exit switching (spokes), 7.4 DNS, 7.5 Firewall rendering, 7.6 Local UI, 7.7 Platform packaging, 7. Agent

### Community 91 - "LocalStatus"
Cohesion: 0.09
Nodes (22): printExit(), Client, Logs, Handler(), logs(), refusal(), LocalMesh, LocalStatus (+14 more)

### Community 92 - "MeshChange"
Cohesion: 0.18
Nodes (10): RecordRequest, MeshChange, meshChange(), movePolicy(), place(), refKind(), rename(), saveAt() (+2 more)

### Community 93 - "WriteAtomic"
Cohesion: 0.31
Nodes (8): `internal/fsutil`, renameRetrying(), syncDir(), TestRenameRetrying(), TestTransientRename(), TestWriteAtomicReplacesAFileThatIsOpen(), TestWriteAtomicReplacesAndLeavesNoTempFiles(), WriteAtomic()

### Community 94 - "TestControlComposePosture"
Cohesion: 0.31
Nodes (11): checkPosture(), controlEnv(), keys(), sameSet(), service(), startHealth(), TestControlComposePosture(), TestControlStackPosture() (+3 more)

### Community 95 - "Run"
Cohesion: 0.08
Nodes (21): Deps, New(), NewAdmin(), newAPI(), newReplayCache(), TestReplayCache(), TestReplayCacheRefusesWhenFullOfLiveEntries(), TestChallengeNonce() (+13 more)

### Community 96 - "state.Dir"
Cohesion: 0.21
Nodes (4): open(), SignedBody, JoinRecord, Local

### Community 97 - "usagef"
Cohesion: 0.21
Nodes (20): checkMachineIDFile(), dataHelp(), dirMesh(), givenDir(), installedDir(), joinFlags(), machineIDFlag(), meshDir() (+12 more)

### Community 98 - "userspace"
Cohesion: 0.09
Nodes (4): routedHost, defaultInterface(), DefaultRouter, userspace

### Community 99 - ".queryRow"
Cohesion: 0.14
Nodes (3): HashToken(), Machine, Refusal

### Community 100 - "Run"
Cohesion: 0.06
Nodes (43): Deps, source, bypass(), hostname(), meshKey(), Reset(), Run(), TestCleanHostname() (+35 more)

### Community 101 - "Runtime"
Cohesion: 0.22
Nodes (4): clip(), meshFilter(), rig, Runtime

### Community 102 - "testEnv"
Cohesion: 0.21
Nodes (14): asAdmin(), joinedAt(), sep(), enroll(), parseMesh(), passwords(), runWith(), TestAgentJoinTakesTheTokenFromTheEnvironment() (+6 more)

### Community 104 - "install"
Cohesion: 0.50
Nodes (3): NewUserspace(), Ensure(), TestEnsureWithoutABundle()

### Community 105 - "PublishNames"
Cohesion: 0.18
Nodes (11): DNSEntry, NameEntry, NameSet, compareAddr(), LoadNames(), PublishNames(), TestPublishNames(), DNSView (+3 more)

### Community 106 - "Service"
Cohesion: 0.07
Nodes (31): Access, Config, DB, Lockout, Params, Pending, Sealer, resetTOTP() (+23 more)

### Community 107 - "contents_test.go"
Cohesion: 0.57
Nodes (6): docFiles(), heading(), slug(), TestDocsOpenWithContents(), TestWithContents(), withContents()

### Community 108 - "MeshTx"
Cohesion: 0.08
Nodes (27): Actor, ContainerNetwork, CopyInfo, Enrollment, NodeChange, NodeDetail, NodeInfo, NodeList (+19 more)

### Community 109 - "samples_test.go"
Cohesion: 0.28
Nodes (13): block, parseSample(), checkComposeSample(), checkKubeSample(), checkRunSample(), checkStackSample(), dig(), docBlocks() (+5 more)

### Community 110 - "meshctl"
Cohesion: 0.29
Nodes (7): Building, Contents, Documentation, How it fits together, meshctl, Quick start, Status

### Community 111 - "Tx"
Cohesion: 0.16
Nodes (5): countingDB, DB, Tx, brokenDB, faultyDB

### Community 112 - "io.Reader"
Cohesion: 0.29
Nodes (4): watchdog, readHello(), TestHello(), ReadSegmentation()

### Community 113 - ".nodeView"
Cohesion: 0.22
Nodes (12): CopyLine(), Health(), SeenLabel(), SharesLine(), TestLiveness(), TestDuplicateIsRefused(), andList(), connection() (+4 more)

### Community 114 - ".Set"
Cohesion: 0.31
Nodes (7): nrpt, parseServers(), serverList(), TestNRPTServers(), deleteRule(), flush(), ownedKeys()

### Community 115 - "sync.Mutex"
Cohesion: 0.12
Nodes (6): syncBuffer, stallProxy, capped, newStallProxy(), syncBuffer, syncBuffer

### Community 116 - "errorf"
Cohesion: 0.09
Nodes (37): apiError, hubMove, hubState, NodeAddRequest, NodeSetRequest, segLiteral, segDoc, addIPv6() (+29 more)

### Community 117 - "8. Server"
Cohesion: 0.40
Nodes (5): 8.1 Storage, 8.2 Data model, 8.3 Web UI, 8.4 Authentication, 8. Server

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
Nodes (41): `internal/server` and `internal/server/export`, Document, FromSnapshot(), Read(), legacy(), snapshot(), TestDualStackExport(), TestExportIsDeterministicAndByName() (+33 more)

### Community 122 - ".SetExit"
Cohesion: 0.25
Nodes (6): exitHost, Holder(), Taken(), TestHolder(), unspecified(), ExitRouter

### Community 124 - "context.Context"
Cohesion: 0.06
Nodes (19): ReachRequest, SegmentView, ZoneView, DNS, Firewall, watchingFirewall, Firewall, Source (+11 more)

### Community 127 - "Registration"
Cohesion: 0.42
Nodes (4): Domain, fakeRegistrar, Registration, TestServiceRevert()

### Community 128 - "route"
Cohesion: 0.43
Nodes (7): Route, route, Add an agent API route, AdminRoutes(), describe(), Routes(), TestRoutesAreDocumented()

### Community 130 - "Slot"
Cohesion: 0.11
Nodes (13): TestPolicyHasKernelSemantics(), NewKernel(), NewKernel(), adapterPart(), adapterSlot(), TestAdapterGUID(), adapterGUID(), exitRoutes() (+5 more)

### Community 134 - "exprs"
Cohesion: 0.06
Nodes (18): MeshFirewall, Kernel, build(), conn(), exprs(), ifname(), intervalAddrElems(), intervalElems() (+10 more)

### Community 144 - "IPv6View"
Cohesion: 0.38
Nodes (3): IPv6Request, IPv6View, ipv6View()

### Community 145 - ".nodesView"
Cohesion: 0.33
Nodes (5): dashboardData, nodeForm, nodeRow, nodesData, peerSeen

### Community 148 - "6. Control plane"
Cohesion: 0.40
Nodes (5): 6.1 Enrollment, 6.2 Request authentication, 6.3 Config sync, 6.4 Safe apply, 6. Control plane

### Community 152 - "Container-mode agent"
Cohesion: 0.67
Nodes (3): Container-mode agent, CheckServerDomains(), TestCheckServerDomains()

## Knowledge Gaps
- **2 isolated node(s):** `github.com/hafio/vpn-mesh-utility`, `NO_COLOR`
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 450 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **30 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `17. Amendments` connect `ui` to `Slot`, `Run`, `meshctl — Design Spec`, ``internal/server/store``, `deploy_test.go`, `Containers`, `samples_test.go`, `env`, `.SetExit`?**
  _High betweenness centrality (0.021) - this node is a cross-community bridge._
- **Are the 318 inferred relationships involving `Agent (`internal/agent/...`)` (e.g. with `.SetFail()` and `TestCleanHostname()`) actually correct?**
  _`Agent (`internal/agent/...`)` has 318 INFERRED edges - model-reasoned connections that need verification._
- **What connects `github.com/hafio/vpn-mesh-utility`, `NO_COLOR` to the rest of the system?**
  _2 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `ui/ui_test.go` be split into smaller, more focused modules?**
  _Cohesion score 0.07317023569845241 - nodes in this community are weakly interconnected._
- **Why does `meshctl — Design Spec` connect `meshctl — Design Spec` to `README.md`, `6. Control plane`, `8. Server`, `ui`, `7. Agent`?**
  _High betweenness centrality (0.018) - this node is a cross-community bridge._
- **Should `WGKey` be split into smaller, more focused modules?**
  _Cohesion score 0.12077294685990338 - nodes in this community are weakly interconnected._
- **Why does `Agent (`internal/agent/...`)` connect `Agent (`internal/agent/...`)` to `WGKey`, `Slot`, `exprs`, `relay_test.go`, `net/netip.AddrPort`, `Sync`, `sync.Mutex`, `Snapshot`, `runner`, `IPNet`, `Container`, `agent/agent_test.go`, `client/client_test.go`, `Host`, `Sync`, `Compile`, `lab`, `Server`, `serveRuntime`, `testing.T`, `TCPClient`, `meshDNS`, `Serve`, `Firewall`, `net/netip.Addr`, `UI`, `fetchwintun/main_test.go`, `rulesFor`, `Deps`, `service_windows_test.go`, `resolved`, `Policy`, `proto.NodeConfig`, `newClient`, `File`, `Run`, `install`, `io.Reader`, `.Set`, `.SetExit`, `Registration`?**
  _High betweenness centrality (0.018) - this node is a cross-community bridge._