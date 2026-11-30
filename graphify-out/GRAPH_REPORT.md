# Graph Report - vpn-mesh-utility  (2026-11-29)

## Corpus Check
- 351 files · ~440,432 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 24 file(s) not represented in the graph (top: .tmpl 16, (none) 5, .css 2)

## Summary
- 4272 nodes · 22893 edges · 152 communities (116 shown, 36 thin omitted)
- Extraction: 88% EXTRACTED · 12% INFERRED · 0% AMBIGUOUS · INFERRED: 2756 edges (avg confidence: 0.88)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `07bd7222`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- ui/ui_test.go
- WGKey
- env
- Schedule
- htmx.min.js
- Matcher
- meshctl — Design Spec
- segResolver
- dev.sh
- dev.ps1
- Test catalogue
- deploy_test.go
- relay_test.go
- github.com/hafio/vpn-mesh-utility
- ui
- netlinkPolicy
- api
- Handler
- Join
- Dir
- Agent (`internal/agent/...`)
- listener
- net/netip.Prefix
- Net
- .events
- meshctl/docs_test.go
- ns
- Snapshot
- otherNet
- Command reference
- .mesh
- cli
- runner
- `internal/server/ui`
- Service
- agent/agent_test.go
- Agent (`internal/agent/...`)
- testing.T
- testing.T
- Policy
- .exec
- `internal/server/store`
- sync.Mutex
- netlinkNet
- NodeConfig
- planner_test.go
- Node
- env
- lab
- .query
- Input
- serveRuntime
- LocalStatus
- tunnel
- samples_test.go
- `deploy`
- Client
- errorf
- Session
- meshDNS
- Of
- Sync
- .Apply
- Run
- net/netip.Addr
- .Segment
- UI
- `internal/server/api`
- time.Time
- Security
- fetchwintun/main_test.go
- embed.go
- rulesFor
- net/http.Request
- Hub
- Containers
- Sync
- log/slog.Logger
- exprs
- resolved
- Node
- safeRig
- .Reach
- policyForm
- otherPolicy
- DNS
- File
- 7. Agent
- PublishNames
- Bypass
- .queryRow
- .readJSON
- userspace
- PlanError
- .do
- .InsertMesh
- meshctl/main.go
- archtest.go
- time.Duration
- Service
- Version
- Nodes
- samples_test.go
- StepError
- Host
- io.Writer
- Name
- net/netip.AddrPort
- Extending the code
- service_windows.go
- Diff
- forms.js
- `internal/server` and `internal/server/export`
- NewKernel
- context.Context
- nftKernel
- TestMain
- .Apply
- entry
- AdminError
- Slot
- Error
- NewNet
- NewNet
- Ruleset
- NewKernel
- Refusal
- .add
- Refusal
- usageError
- StatusError
- AliveRequest
- Document
- sync.Mutex
- Error
- .nodeView
- meshctl
- nullStr
- Machine
- ns
- copy
- AuditEntry
- .SetSegmentation
- PeerStat

## God Nodes (most connected - your core abstractions)
1. `Agent (`internal/agent/...`)` - 320 edges
2. `ui` - 110 edges
3. ``internal/server/api`` - 102 edges
4. `ServerConfig()` - 89 edges
5. `Session` - 85 edges
6. `Slot` - 82 edges
7. `newHarness()` - 74 edges
8. `env` - 73 edges
9. `NodeConfig` - 69 edges
10. `api` - 62 edges

## Surprising Connections (you probably didn't know these)
- `A node's agent as a Swarm service` --references--> `checkStackSample()`  [INFERRED]
  docs/security.md → deploy/samples_test.go
- `Dev script tasks` --references--> `build()`  [INFERRED]
  docs/developer.md → internal/agent/policy/nft_linux.go
- `Prefs` --references--> `version()`  [INFERRED]
  docs/agent-protocol.md → internal/agent/safeapply_test.go
- `Errors` --references--> `message()`  [INFERRED]
  docs/agent-protocol.md → internal/server/ui/render.go
- `1. Run the control plane (Dokploy)` --references--> `v()`  [INFERRED]
  docs/operations.md → internal/server/ui/static/htmx.min.js

## Import Cycles
- 3-file cycle: `internal/agent/agentfake/agentfake.go -> internal/agent/containers/net_linux.go -> internal/agent/routes/routes_test.go -> internal/agent/agentfake/agentfake.go`
- 3-file cycle: `internal/agent/agentfake/agentfake.go -> internal/agent/containers/net_linux_test.go -> internal/agent/routes/routes_test.go -> internal/agent/agentfake/agentfake.go`
- 3-file cycle: `internal/agent/agentfake/agentfake.go -> internal/agent/exitmode/policy_linux.go -> internal/agent/routes/routes_test.go -> internal/agent/agentfake/agentfake.go`
- 3-file cycle: `internal/agent/agentfake/agentfake.go -> internal/agent/exitmode/policy_linux_test.go -> internal/agent/routes/routes_test.go -> internal/agent/agentfake/agentfake.go`
- 3-file cycle: `internal/agent/agentfake/agentfake.go -> internal/agent/wg/userspace_windows.go -> internal/agent/routes/routes_test.go -> internal/agent/agentfake/agentfake.go`
- 3-file cycle: `internal/agent/agentfake/agentfake_test.go -> internal/agent/wg/userspace_windows.go -> internal/agent/routes/routes_test.go -> internal/agent/agentfake/agentfake_test.go`
- 3-file cycle: `internal/agent/agentfake/agentfake_test.go -> internal/agent/containers/net_linux.go -> internal/agent/routes/routes_test.go -> internal/agent/agentfake/agentfake_test.go`
- 3-file cycle: `internal/agent/agentfake/agentfake_test.go -> internal/agent/exitmode/policy_linux_test.go -> internal/agent/routes/routes_test.go -> internal/agent/agentfake/agentfake_test.go`
- 3-file cycle: `internal/agent/agentfake/agentfake_test.go -> internal/agent/exitmode/policy_linux.go -> internal/agent/routes/routes_test.go -> internal/agent/agentfake/agentfake_test.go`
- 3-file cycle: `internal/agent/agentfake/agentfake_test.go -> internal/agent/containers/net_linux_test.go -> internal/agent/routes/routes_test.go -> internal/agent/agentfake/agentfake_test.go`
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

## Communities (152 total, 36 thin omitted)

### Community 0 - "ui/ui_test.go"
Cohesion: 0.09
Nodes (18): linkDNS, DNSRecord, FirewallRule, Node, logsData, inspected, listed, ChallengeEvent (+10 more)

### Community 1 - "WGKey"
Cohesion: 0.11
Nodes (52): blockingHost, rig, watchingFirewall, TestProxyLoopAppliesAgain(), TestRunNeedsAnEnrollment(), TestRunNeedsTheDataDirToItself(), TestRunRefusesAnUnusableDataDir(), NewHost() (+44 more)

### Community 2 - "env"
Cohesion: 0.13
Nodes (61): checkMachineIDFile(), givenDir(), joinFlags(), machineIDFlag(), setupAgentJoin(), setupAgentReset(), setupAgentRun(), socketFlags() (+53 more)

### Community 3 - "Schedule"
Cohesion: 0.13
Nodes (12): SegmentView, ZoneView, The mesh firewall, PolicyRule, Schedule, Clock(), Window, Schedule() (+4 more)

### Community 4 - "htmx.min.js"
Cohesion: 0.07
Nodes (107): Status, One image, two modes, TestCreateLinkNeedsPrivilege(), A(), Ae(), an(), at(), B() (+99 more)

### Community 5 - "Matcher"
Cohesion: 0.25
Nodes (4): serves(), Service, Matcher, matchRule

### Community 6 - "meshctl — Design Spec"
Cohesion: 0.07
Nodes (27): 10. Requirements, 11. CLI reference, 12. Deployment, 13. Build, 14. Swarm notes (informational, not managed by meshctl), 15. Milestones, 16. Open questions, 1. Problem (+19 more)

### Community 7 - "segResolver"
Cohesion: 0.12
Nodes (19): addrs(), Service, plannerSegmentation(), checkSegmentation(), Segmentation, hosts(), mergePorts(), mergeServices() (+11 more)

### Community 8 - "dev.sh"
Cohesion: 0.14
Nodes (31): finish(), has_linux_docker(), log_init(), logline(), main(), NO_COLOR, dev.sh script, build_image() (+23 more)

### Community 9 - "dev.ps1"
Cohesion: 0.15
Nodes (34): Get-HostArch(), Get-HostOs(), Get-Log(), Get-Now(), Get-Text(), Invoke-TrivyImage(), Build-Image(), Build-One() (+26 more)

### Community 10 - "Test catalogue"
Cohesion: 0.18
Nodes (10): Determinism and goldens, graphify, Packages, and which way they may import, Style, What this repo is, You do not run the gates, `internal/archtest`, ModuleRoot() (+2 more)

### Community 11 - "deploy_test.go"
Cohesion: 0.19
Nodes (21): checkPosture(), controlEnv(), hereDoc(), keys(), mustRead(), runScript(), sameSet(), service() (+13 more)

### Community 12 - "relay_test.go"
Cohesion: 0.19
Nodes (23): NewClient(), TestClientApply(), TestClientCarriesDatagrams(), TestClientDialsAgainAfterALoss(), TestClientWaitsBeforeDiallingAgain(), clientTLS(), addrOf(), closedByPeer() (+15 more)

### Community 14 - "ui"
Cohesion: 0.07
Nodes (23): TestCookieAndCSRF(), ClearCookie(), CookieValue(), SetCookie(), group(), before(), versionNumber(), message() (+15 more)

### Community 15 - "netlinkPolicy"
Cohesion: 0.18
Nodes (9): Family, netlinkPolicy, dump(), family(), owned(), TestKernelShapes(), TestOwnsOnlyItsPriorities(), toRoute() (+1 more)

### Community 16 - "api"
Cohesion: 0.10
Nodes (15): api, fakeServer, signed(), writeJSONT(), decode(), reply(), hostFamilies(), decodeJSON() (+7 more)

### Community 17 - "Handler"
Cohesion: 0.18
Nodes (18): TestStatusAndAgentHealthcheck(), TestLogsCommand(), TestHealthcheckStart(), TestUICommand(), Handler(), Serve(), serve(), shortDir() (+10 more)

### Community 18 - "Join"
Cohesion: 0.08
Nodes (36): enroll(), source, TestCleanHostname(), TestDefaultSocket(), TestJoin(), TestJoinValidatesBeforeCallingTheServer(), TestMeshAddresses(), clean() (+28 more)

### Community 19 - "Dir"
Cohesion: 0.07
Nodes (32): meshKey(), TestDataDirIsProtectedOnWindows(), TestWipe(), Dir, Enrollment, NewKeys(), newSeed(), newWGKey() (+24 more)

### Community 20 - "Agent (`internal/agent/...`)"
Cohesion: 0.18
Nodes (31): fakeRunner, atLeast(), appliedHost(), encodeCalls(), freshHost(), golden(), newFirewall(), policyInfo() (+23 more)

### Community 21 - "listener"
Cohesion: 0.18
Nodes (10): dropAll(), certificate(), fits(), readFrame(), TestCertificate(), TestFrames(), writeFrame(), listener (+2 more)

### Community 22 - "net/netip.Prefix"
Cohesion: 0.09
Nodes (25): Routes, index(), route(), compare(), luidOf(), onLink(), Allocate(), Allocate6() (+17 more)

### Community 23 - "Net"
Cohesion: 0.17
Nodes (3): hole, Net, Rule

### Community 24 - ".events"
Cohesion: 0.27
Nodes (8): TestEventsDeliversConfigEvents(), TestSSERoundTrip(), TestSSEWriterRefusesFrameInjection(), WriteComment(), WriteEvent(), WriteRetry(), Event, Reader

### Community 25 - "meshctl/docs_test.go"
Cohesion: 0.17
Nodes (19): flagName(), docFiles(), heading(), slug(), TestDocsOpenWithContents(), TestWithContents(), withContents(), cell() (+11 more)

### Community 26 - "ns"
Cohesion: 0.14
Nodes (10): Several meshes on one host, End to end -- `test/e2e`, host, stream, inNS(), lab, stream, TestMeshFirewall() (+2 more)

### Community 27 - "Snapshot"
Cohesion: 0.13
Nodes (21): Contents, `internal/server/versions`, `internal/tools/vulnjudge`, Shared fixtures -- `internal/testfix`, Test catalogue, SnapNode, snapNode(), Compare() (+13 more)

### Community 29 - "Command reference"
Cohesion: 0.05
Nodes (42): Command reference, Contents, meshctl agent join, meshctl agent reset, meshctl agent run, meshctl control, meshctl dns, meshctl exit (+34 more)

### Community 30 - ".mesh"
Cohesion: 0.07
Nodes (32): Agent protocol, Container names, Contents, Errors, Join, Local API, Mesh view, Prefs (+24 more)

### Community 31 - "cli"
Cohesion: 0.16
Nodes (24): cli(), TestIPv6DNSRecords(), TestReportedHostFamilies(), harness, TestMeshesStayApart(), TestNodesServiceInAMesh(), TestSetSettings(), TestSoleMesh() (+16 more)

### Community 32 - "runner"
Cohesion: 0.20
Nodes (4): runner, kick(), oneLine(), drain()

### Community 33 - "`internal/server/ui`"
Cohesion: 0.08
Nodes (56): Add a command, Add a database migration, Add a validator, Add a web UI page, Extending the code, The web UI's pages (internal/server/ui), `internal/server/ui`, TestTemplatesHaveNoScript() (+48 more)

### Community 34 - "Service"
Cohesion: 0.14
Nodes (9): Registrar, resolver, Service, New(), NewRegistrar(), NewRegistrar(), NewRegistrar(), exchange() (+1 more)

### Community 35 - "agent/agent_test.go"
Cohesion: 0.11
Nodes (61): rig, enroll(), enrollAs(), eventually(), freePort(), joinedTo(), newDir(), newFakeRuntime() (+53 more)

### Community 36 - "Agent (`internal/agent/...`)"
Cohesion: 0.04
Nodes (61): Agent (`internal/agent/...`), Exec, TestOneLine(), TestReportKeepsToTheServersLimits(), TestRestartNeedsAConfig(), pfx(), TestConfigureHasKernelSemantics(), TestKernelHoldsOneTable() (+53 more)

### Community 37 - "testing.T"
Cohesion: 0.05
Nodes (85): rig, `internal/fsutil`, `internal/proto`, `internal/server/auth`, TestDNS(), golden(), newRig(), TestChangesNeedTheUIsOriginAndCSRF() (+77 more)

### Community 38 - "testing.T"
Cohesion: 0.09
Nodes (50): TestAgentRunRuntimeSocket(), passwords(), runWith(), shortDir(), startAdmin(), TestAgentJoinTakesTheTokenFromTheEnvironment(), TestAgentLog(), TestAgentReset() (+42 more)

### Community 39 - "Policy"
Cohesion: 0.17
Nodes (23): NewPolicy(), NewPolicy(), NewPolicy(), TestBuildBatch(), TestKernelNeedsPrivilege(), Compile(), Local, compile() (+15 more)

### Community 40 - ".exec"
Cohesion: 0.11
Nodes (4): mustAffect(), boolInt(), classify(), changed()

### Community 41 - "`internal/server/store`"
Cohesion: 0.08
Nodes (62): `internal/server/store`, TestKeyHistory(), TestRestoreKeepsWhatTheNodeBrought(), addMesh(), TestMeshes(), TestMeshesAreApart(), TestMigrationMakesMeshOne(), TestNodeIDsAreNeverReused() (+54 more)

### Community 42 - "sync.Mutex"
Cohesion: 0.09
Nodes (13): Deps, Deps, dialing, Reset(), Run(), uiListen(), DNS, Engine (+5 more)

### Community 43 - "netlinkNet"
Cohesion: 0.10
Nodes (16): netlinkNet, Owned(), SlotOf(), TestSlotOf(), blackhole(), dropRoute(), dump(), family() (+8 more)

### Community 44 - "NodeConfig"
Cohesion: 0.12
Nodes (19): Add a topology rule, Keys and tokens, `internal/server/phone`, NodeConfig, Hub(), joinSet(), NewKey(), Render() (+11 more)

### Community 45 - "planner_test.go"
Cohesion: 0.14
Nodes (44): `internal/server/planner`, Problem, Compute(), deliver(), deliverAddr(), encode(), firstDiff(), hasProblem() (+36 more)

### Community 46 - "Node"
Cohesion: 0.21
Nodes (10): Config and events, 4. Roles and topology, Peer, ContainerNetwork(), endpoints(), Node, sortPeers(), sortPrefixes() (+2 more)

### Community 47 - "env"
Cohesion: 0.16
Nodes (20): dataHelp(), dirMesh(), installedDir(), joinedAt(), meshDir(), meshFlags(), onlyMesh(), recorded() (+12 more)

### Community 49 - "lab"
Cohesion: 0.20
Nodes (6): Coverage, eventually(), lab, TestServerMesh(), TestSpokesAndExit(), uapiGet()

### Community 50 - ".query"
Cohesion: 0.13
Nodes (6): scanMesh(), ContainerName, scanAll(), splitList(), scanUser(), scanner

### Community 51 - "Input"
Cohesion: 0.16
Nodes (11): Record, Check(), checkContainers(), checkContainers6(), checkNode6(), checkUsable(), sortedByID(), Input (+3 more)

### Community 52 - "serveRuntime"
Cohesion: 0.13
Nodes (17): TestOpenRuntime(), clip(), Detect(), meshFilter(), New(), Sockets(), inspectOf(), serveRuntime() (+9 more)

### Community 53 - "LocalStatus"
Cohesion: 0.10
Nodes (20): statusDetail, Logs, logs(), laptop(), PrefsRequest, PrefsResponse, Rollback, LocalMesh (+12 more)

### Community 54 - "tunnel"
Cohesion: 0.27
Nodes (4): dial(), Client, Route, tunnel

### Community 55 - "samples_test.go"
Cohesion: 0.20
Nodes (15): SampleParams, Sample, NodeSamples(), docWithSamples(), parseSample(), TestContainersDocSamples(), TestNodeSamples(), TestSampleImage() (+7 more)

### Community 56 - "`deploy`"
Cohesion: 0.27
Nodes (15): TestInstallChangesOnlyTheMarkers(), TestInstallGolden(), TestInstallParses(), TestInstallPS1Parses(), TestInstallRefusesHostileValues(), testParams(), TestPS1ScriptsCheckTheirVariables(), TestPS1ScriptsKeepToTheirBlock() (+7 more)

### Community 57 - "Client"
Cohesion: 0.13
Nodes (9): Session, apiError(), clip(), Client, StatusResponse, NamesResponse, HelloResponse, ValidChallenge() (+1 more)

### Community 58 - "errorf"
Cohesion: 0.07
Nodes (38): apiError, MeshList, meshSpace, MeshUpdate, RecordRequest, segDoc, Actor, SoleMesh() (+30 more)

### Community 59 - "Session"
Cohesion: 0.07
Nodes (60): Options, ticketServer, Join(), New(), newClient(), sign(), TestAnswersMustBeSigned(), TestConfigHonoursTheETag() (+52 more)

### Community 60 - "meshDNS"
Cohesion: 0.21
Nodes (23): answerOf(), ask(), meshDNS(), newRegistrar(), query(), TestNewZoneRejects(), TestServiceAnswersAndRegisters(), TestServiceAnswersOverIPv6() (+15 more)

### Community 61 - "Of"
Cohesion: 0.20
Nodes (9): fakeRuntime, Container, Of(), TestOf(), TestOfCapsTheNames(), TestOfSwarmWithoutAStack(), TestOfWithIPv6(), ContainerName (+1 more)

### Community 62 - "Sync"
Cohesion: 0.09
Nodes (34): Sysctls, NewNet(), TestTeardownFakes(), ensureAddr(), Gateway(), Net, Guard(), parse() (+26 more)

### Community 63 - ".Apply"
Cohesion: 0.13
Nodes (14): applied, Firewall, policy, Firewall, Runner, exitPolicy(), normalize(), relayPolicy() (+6 more)

### Community 64 - "Run"
Cohesion: 0.09
Nodes (31): Deps, Route, route, Add an agent API route, NewNodes(), AdminRoutes(), describe(), New() (+23 more)

### Community 65 - "net/netip.Addr"
Cohesion: 0.08
Nodes (30): network, hostAddrs, nameTable, zone, TestIsPublic(), gateway(), host(), records() (+22 more)

### Community 66 - ".Segment"
Cohesion: 0.21
Nodes (10): Matrix, MatrixCell, activeAt(), zoneOf(), newSegResolver(), Overlaps(), Summarize(), TestOverlaps() (+2 more)

### Community 67 - "UI"
Cohesion: 0.15
Nodes (11): asset(), hostOf(), validOrNot(), ago(), bytesize(), prefsFlash(), ULAPrefix(), handler (+3 more)

### Community 68 - "`internal/server/api`"
Cohesion: 0.06
Nodes (89): brokenStream, countingDB, `internal/server/api`, ErrorBody, ErrorMessage(), adminCall(), TestAdminAddIssuesAToken(), TestAdminAddRefusesBadInput() (+81 more)

### Community 69 - "time.Time"
Cohesion: 0.12
Nodes (11): pendingApply, safeApply, replayCache, failures, LockoutError, TestSafeApplyStateMachine(), CanonicalRequest(), Signed (+3 more)

### Community 70 - "Security"
Cohesion: 0.16
Nodes (15): 8. The web UI, Each node's local UI, The mesh firewall, A node's agent as a Swarm service, Changes a node asks for, Contents, DNS, Interfaces the agent did not create (+7 more)

### Community 71 - "fetchwintun/main_test.go"
Cohesion: 0.13
Nodes (20): `internal/tools/fetchwintun`, NewUserspace(), Ensure(), Pin, install(), Sum(), TestEnsureWithoutABundle(), TestInstall() (+12 more)

### Community 72 - "embed.go"
Cohesion: 0.41
Nodes (10): ComposeControl(), InstallParams, RenderInstall(), RenderInstallPS1(), renderPS1(), RenderReinstall(), RenderReinstallPS1(), renderShell() (+2 more)

### Community 73 - "rulesFor"
Cohesion: 0.13
Nodes (23): Domain, fakeRegistrar, nrpt, nrptRule, Registration, desired(), domainName(), same() (+15 more)

### Community 74 - "net/http.Request"
Cohesion: 0.11
Nodes (7): Session, listOf(), meshChanged(), title(), atoi(), changed(), actor()

### Community 75 - "Hub"
Cohesion: 0.17
Nodes (5): Change, Hub, subscription, ConfigEvent, Result

### Community 76 - "Containers"
Cohesion: 0.14
Nodes (14): 1. The mesh network, once per host, 2. The agent, 3. A service on the mesh, 4. Docker Desktop on Windows, A client node on the host network, A host-mode node's containers, Choosing how to run each node, Container mode (+6 more)

### Community 77 - "Sync"
Cohesion: 0.10
Nodes (17): Policy, mutate(), Desired(), Policy, Route, Rule, V6Support, Sync() (+9 more)

### Community 78 - "log/slog.Logger"
Cohesion: 0.25
Nodes (5): logger(), NewServer(), NewUserspace(), Config, Options

### Community 79 - "exprs"
Cohesion: 0.17
Nodes (8): exprs(), ifname(), intervalAddrElems(), intervalElems(), TestExprs(), TestIntervalAddrElems(), TestIntervalElems(), nftOp

### Community 80 - "resolved"
Cohesion: 0.31
Nodes (5): linkDomain, resolved, classify(), foreignNetns(), TestClassifyBusErrors()

### Community 81 - "Node"
Cohesion: 0.09
Nodes (34): IPv6Request, IPv6View, Role, addIPv6(), blockOf(), checkGroups(), containerNetwork(), containerSubnet() (+26 more)

### Community 82 - "safeRig"
Cohesion: 0.38
Nodes (9): pendingExists(), safeRig(), TestSafeApplyConfirmsWhenTheServerAnswers(), TestSafeApplyDisarmsWhenTheServerGoesBack(), TestSafeApplyRecoversAPendingConfigAtBoot(), TestSafeApplyReportsAFailedRollback(), TestSafeApplyRollsBackWithoutAnAnswer(), TestSpokesDoNotArmSafeApply() (+1 more)

### Community 83 - ".Reach"
Cohesion: 0.25
Nodes (7): ReachRequest, ReachResult, TestTimestamp(), Timestamp(), matrixCell, matrixRow, reachView

### Community 84 - "policyForm"
Cohesion: 0.07
Nodes (26): SegPolicy, SegSchedule, anyText(), listText(), newPolicyForm(), objectRows(), readPolicyForm(), readZoneForm() (+18 more)

### Community 86 - "DNS"
Cohesion: 0.16
Nodes (5): nameServer, DNS, Want, MeshName, MeshNames()

### Community 87 - "File"
Cohesion: 0.16
Nodes (10): agentLog(), main(), ttyPassword(), OpenFile(), TestFileRotates(), lockFile(), unlockFile(), lockFile() (+2 more)

### Community 90 - "7. Agent"
Cohesion: 0.25
Nodes (8): 7.1 WireGuard backend, 7.2 Routes, 7.3 Exit switching (spokes), 7.4 DNS, 7.5 Firewall rendering, 7.6 Local UI, 7.7 Platform packaging, 7. Agent

### Community 93 - "PublishNames"
Cohesion: 0.18
Nodes (12): DNSEntry, NameEntry, NameSet, compareAddr(), containerAddr(), LoadNames(), PublishNames(), DNSView (+4 more)

### Community 95 - ".queryRow"
Cohesion: 0.11
Nodes (4): AgentSession, HashToken(), NewToken(), Refusal

### Community 96 - ".readJSON"
Cohesion: 0.22
Nodes (3): Host, Refused, Session

### Community 98 - "userspace"
Cohesion: 0.09
Nodes (6): lookup(), NewUserspace(), defaultInterface(), Link, links, userspace

### Community 100 - ".do"
Cohesion: 0.19
Nodes (8): MeshSetRequest, NodeAddRequest, NodeSetRequest, SettingsRequest, AdminClient, nodePath(), NodeChange, meshPath()

### Community 102 - "meshctl/main.go"
Cohesion: 0.16
Nodes (20): agentCommands(), argSynopsis(), commands(), newFlags(), parseArgs(), parseFlags(), parsePrefixes(), printFlags() (+12 more)

### Community 104 - "archtest.go"
Cohesion: 0.39
Nodes (6): Rule, Violation, Check(), importsOf(), under(), underAny()

### Community 105 - "time.Duration"
Cohesion: 0.18
Nodes (7): Failover, hubMove, hubState, hitWindow, RateLimiter, NewRateLimiter(), TestRateLimiter()

### Community 106 - "Service"
Cohesion: 0.07
Nodes (32): Access, Config, DB, Lockout, Params, Pending, Sealer, newPassword() (+24 more)

### Community 108 - "Nodes"
Cohesion: 0.10
Nodes (23): CopyInfo, NodeDetail, NodeList, PhoneProfile, PhoneRequest, addresses(), heard(), checkName() (+15 more)

### Community 109 - "samples_test.go"
Cohesion: 0.30
Nodes (12): block, checkComposeSample(), checkKubeSample(), checkRunSample(), checkStackSample(), dig(), docBlocks(), mountsMachineID() (+4 more)

### Community 112 - "Host"
Cohesion: 0.06
Nodes (37): link, exitHost, Host, peer(), TestLinksAddressesAndFailures(), AddrPort(), TestAddrPort(), hexKey() (+29 more)

### Community 113 - "io.Writer"
Cohesion: 0.13
Nodes (20): TestBytesize(), TestPrintEnrollmentInTheLocalZone(), TestPrintStatusOfALaptop(), dnsLine(), printExit(), printMesh(), joinNonEmpty(), nodeState() (+12 more)

### Community 114 - "Name"
Cohesion: 0.05
Nodes (79): Security invariants, Container-mode agent, `internal/validate`, check(), ParseAddr(), TestParseAddr(), validateMeshNames(), HelloRequest (+71 more)

### Community 115 - "net/netip.AddrPort"
Cohesion: 0.10
Nodes (21): bindBoth(), bindPair(), Listen(), dial(), isPipe(), Listen(), listenPipe(), pipeName() (+13 more)

### Community 117 - "Extending the code"
Cohesion: 0.33
Nodes (6): Contents, Dev script tasks, Developer guide, Goldens, Releases, Toolchain

### Community 119 - "Diff"
Cohesion: 0.29
Nodes (6): Diff, versionData, versionRow, versionsData, FieldChange, NodeDiff

### Community 120 - "forms.js"
Cohesion: 0.60
Nodes (5): holds(), update(), updateAll(), valueOf(), wanted()

### Community 121 - "`internal/server` and `internal/server/export`"
Cohesion: 0.09
Nodes (38): `internal/server` and `internal/server/export`, TestRead(), FromSnapshot(), dualSnapshot(), legacy(), snapshot(), TestDualStackExport(), TestExportIsDeterministicAndByName() (+30 more)

### Community 124 - "context.Context"
Cohesion: 0.08
Nodes (14): Rechecker, waitApplied(), Add an apply step, Result, Client, refusal(), oldest(), Source (+6 more)

### Community 125 - "nftKernel"
Cohesion: 0.29
Nodes (4): build(), conn(), nftBatch, nftKernel

### Community 127 - ".Apply"
Cohesion: 0.09
Nodes (16): IPv6Host, forHost(), proxied(), NewTable(), Desired(), Table, Sync(), prefixes() (+8 more)

### Community 130 - "Slot"
Cohesion: 0.09
Nodes (20): Pipe(), TestPolicyHasKernelSemantics(), Holder(), Priorities(), SlotOf(), Taken(), TestHolder(), TestSlotOf() (+12 more)

### Community 134 - "Ruleset"
Cohesion: 0.08
Nodes (17): TestEveryCommandHasHelp(), Kernel, addrText(), Rule, Ruleset, merged(), portText(), services() (+9 more)

### Community 137 - ".add"
Cohesion: 0.31
Nodes (4): segLiteral, clip(), Ring, segLiterals()

### Community 142 - "Document"
Cohesion: 0.15
Nodes (7): watchdog, readHello(), TestHello(), Document, Read(), ReadSegmentation(), ImportConfig

### Community 144 - "sync.Mutex"
Cohesion: 0.13
Nodes (5): syncBuffer, capped, Sysctl, syncBuffer, syncBuffer

### Community 146 - ".nodeView"
Cohesion: 0.36
Nodes (7): CopyLine(), Health(), SharesLine(), ago(), bytesize(), dnsState(), TestHelpers()

### Community 148 - "meshctl"
Cohesion: 0.29
Nodes (7): Building, Contents, Documentation, How it fits together, meshctl, Quick start, Status

### Community 156 - "ns"
Cohesion: 0.14
Nodes (13): lab, TestContainerNetworks(), lab, TestDualStack(), deleteNamespaces(), newLab(), ns(), tail() (+5 more)

### Community 158 - "copy"
Cohesion: 0.70
Nodes (4): add(), copy(), done(), select()

## Knowledge Gaps
- **9 isolated node(s):** `github.com/hafio/vpn-mesh-utility`, `fakeServer`, `harness`, `harness`, `NO_COLOR` (+4 more)
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 395 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **36 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `on()` connect `htmx.min.js` to `testing.T`, `.mesh`?**
  _High betweenness centrality (0.032) - this node is a cross-community bridge._
- **Are the 319 inferred relationships involving `Agent (`internal/agent/...`)` (e.g. with `.SetFail()` and `.mesh()`) actually correct?**
  _`Agent (`internal/agent/...`)` has 319 INFERRED edges - model-reasoned connections that need verification._
- **What connects `github.com/hafio/vpn-mesh-utility`, `fakeServer`, `harness` to the rest of the system?**
  _9 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `ui/ui_test.go` be split into smaller, more focused modules?**
  _Cohesion score 0.09499672013835053 - nodes in this community are weakly interconnected._
- **Why does `Agent (`internal/agent/...`)` connect `Agent (`internal/agent/...`)` to `WGKey`, `Slot`, `htmx.min.js`, `Matcher`, `Test catalogue`, `relay_test.go`, `Document`, `netlinkPolicy`, `Handler`, `Join`, `Dir`, `Agent (`internal/agent/...`)`, `listener`, `.events`, `Snapshot`, `.mesh`, ``internal/server/ui``, `agent/agent_test.go`, `testing.T`, `Policy`, `netlinkNet`, `Node`, `serveRuntime`, `Session`, `meshDNS`, `Of`, `Sync`, `Run`, `net/netip.Addr`, `time.Time`, `Security`, `fetchwintun/main_test.go`, `rulesFor`, `Sync`, `exprs`, `resolved`, `safeRig`, `DNS`, `File`, `Host`, `Name`, `net/netip.AddrPort`, ``internal/server` and `internal/server/export``, `context.Context`, `.Apply`?**
  _High betweenness centrality (0.031) - this node is a cross-community bridge._
- **Should `WGKey` be split into smaller, more focused modules?**
  _Cohesion score 0.11433756805807622 - nodes in this community are weakly interconnected._
- **Why does ``internal/server/api`` connect ``internal/server/api`` to `Run`, ``internal/server/ui``, `.do`, `testing.T`, `htmx.min.js`, `Snapshot`, ``internal/server/store``, `Session`, `cli`?**
  _High betweenness centrality (0.028) - this node is a cross-community bridge._