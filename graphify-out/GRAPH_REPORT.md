# Graph Report - vpn-mesh-utility  (2026-11-29)

## Corpus Check
- 339 files · ~433,415 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 24 file(s) not represented in the graph (top: .tmpl 16, (none) 5, .css 2)

## Summary
- 4183 nodes · 22477 edges · 166 communities (127 shown, 39 thin omitted)
- Extraction: 88% EXTRACTED · 12% INFERRED · 0% AMBIGUOUS · INFERRED: 2669 edges (avg confidence: 0.89)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `419d5b8f`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- ui/ui_test.go
- WGKey
- flag.FlagSet
- Schedule
- htmx.min.js
- AddrRange
- meshctl — Design Spec
- segResolver
- dev.sh
- dev.ps1
- Test catalogue
- deploy_test.go
- wantArgs
- github.com/hafio/vpn-mesh-utility
- .show
- newHarness
- api
- Segmentation
- Join
- Dir
- Agent (`internal/agent/...`)
- hostid.go
- net/netip.Prefix
- Net
- net/http.Request
- contents_test.go
- ns
- Snapshot
- usagef
- Command reference
- .mesh
- cli
- context.Context
- `internal/server/ui`
- Service
- agent/agent_test.go
- testing.T
- `internal/server/auth`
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
- fail
- samples_test.go
- serve
- Client
- .do
- Ticket
- meshDNS
- IPNet
- Sync
- .Apply
- Run
- net/netip.Addr
- Name
- UI
- serve
- `internal/proto`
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
- context.Context
- Net
- Open
- policyForm
- newRig
- DNS
- File
- Host
- PublishNames
- Kernel
- .queryRow
- .readJSON
- userspace
- Runtime
- .do
- rig
- meshctl/main.go
- Prefix6
- archtest.go
- time.Duration
- Service
- TestMigrationTurnsRulesIntoPolicies
- Nodes
- samples_test.go
- StepError
- wgdev
- Key
- time.Location
- `internal/validate`
- net/netip.AddrPort
- ServerURL
- Extending the code
- service_windows.go
- Diff
- forms.js
- `internal/server` and `internal/server/export`
- ToSnapshot
- NewKernel
- loadMigrations
- nftKernel
- TestMain
- Table
- entry
- AdminError
- Slot
- Error
- NewNet
- NewNet
- .Sync
- NewKernel
- Refusal
- .add
- Refusal
- usageError
- StatusError
- AliveRequest
- setupImport
- syncBuffer
- Error
- .nodeView
- Writer
- meshctl
- noKernel
- build
- Add a web UI page
- newQR
- nullStr
- Machine
- userRun
- TestOneRunningCopy
- .IssueToken
- copy
- AuditEntry
- walk
- .SetSegmentation
- PeerStat
- AgentSession
- dnsData

## God Nodes (most connected - your core abstractions)
1. `Agent (`internal/agent/...`)` - 305 edges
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

## Communities (166 total, 39 thin omitted)

### Community 0 - "ui/ui_test.go"
Cohesion: 0.10
Nodes (18): linkDNS, DNSRecord, FirewallRule, Node, logsData, inspected, listed, ChallengeEvent (+10 more)

### Community 1 - "WGKey"
Cohesion: 0.14
Nodes (45): blockingHost, rig, watchingFirewall, TestProxyLoopAppliesAgain(), NewHost(), NewRoutes(), IsStepError(), New() (+37 more)

### Community 2 - "flag.FlagSet"
Cohesion: 0.19
Nodes (32): setupFirewallApply(), setupFirewallCheck(), setupFirewallShow(), setupIPv6(), setupMeshAdd(), setupMeshList(), setupMeshRemove(), setupMeshSet() (+24 more)

### Community 3 - "Schedule"
Cohesion: 0.15
Nodes (11): Matrix, MatrixCell, PolicyRule, Schedule, Clock(), Window, Schedule(), TestSchedule() (+3 more)

### Community 4 - "htmx.min.js"
Cohesion: 0.08
Nodes (103): A(), Ae(), an(), at(), B(), Be(), bn(), bt() (+95 more)

### Community 5 - "AddrRange"
Cohesion: 0.13
Nodes (15): addrs(), contains(), ofFamily(), inRanges(), serves(), inRange(), AddrRange, Service (+7 more)

### Community 6 - "meshctl — Design Spec"
Cohesion: 0.06
Nodes (35): 10. Requirements, 11. CLI reference, 12. Deployment, 13. Build, 14. Swarm notes (informational, not managed by meshctl), 15. Milestones, 16. Open questions, 1. Problem (+27 more)

### Community 7 - "segResolver"
Cohesion: 0.15
Nodes (16): Service, checkSegmentation(), hosts(), mergePorts(), mergeServices(), newSegResolver(), Overlaps(), parseSpans() (+8 more)

### Community 8 - "dev.sh"
Cohesion: 0.14
Nodes (31): finish(), has_linux_docker(), log_init(), logline(), main(), NO_COLOR, dev.sh script, build_image() (+23 more)

### Community 9 - "dev.ps1"
Cohesion: 0.15
Nodes (34): Get-HostArch(), Get-HostOs(), Get-Log(), Get-Now(), Get-Text(), Invoke-TrivyImage(), Build-Image(), Build-One() (+26 more)

### Community 10 - "Test catalogue"
Cohesion: 0.14
Nodes (13): graphify, Packages, and which way they may import, Style, What this repo is, You do not run the gates, Contents, `internal/archtest`, `internal/tools/vulnjudge` (+5 more)

### Community 11 - "deploy_test.go"
Cohesion: 0.14
Nodes (36): checkPosture(), controlEnv(), hereDoc(), keys(), mustRead(), runScript(), sameSet(), service() (+28 more)

### Community 12 - "wantArgs"
Cohesion: 0.21
Nodes (14): socketFlags(), TestBytesize(), wantArgs(), dnsLine(), setupDNS(), setupExit(), setupHealthAgent(), setupLogs() (+6 more)

### Community 14 - ".show"
Cohesion: 0.10
Nodes (12): 17. Amendments, TestCookieAndCSRF(), ClearCookie(), CookieValue(), SetCookie(), group(), New(), sameOrigin() (+4 more)

### Community 15 - "newHarness"
Cohesion: 0.11
Nodes (31): ErrorBody, adminCall(), TestAdminAddIssuesAToken(), TestAdminAddRefusesBadInput(), TestAdminClientOverTheSocket(), TestAdminContainerMode(), TestAdminErrorCodes(), TestAdminPlanErrorsChangeNothing() (+23 more)

### Community 16 - "api"
Cohesion: 0.10
Nodes (11): api, decode(), reply(), hostFamilies(), decodeJSON(), readBody(), writeJSON(), readSums() (+3 more)

### Community 17 - "Segmentation"
Cohesion: 0.10
Nodes (13): segLiteral, SegmentView, ZoneView, segDoc, segLiterals(), plannerSegmentation(), PolicyZone(), policyNames() (+5 more)

### Community 18 - "Join"
Cohesion: 0.12
Nodes (27): Options, hostname(), meshKey(), Run(), TestJoin(), uiListen(), Join(), New() (+19 more)

### Community 19 - "Dir"
Cohesion: 0.05
Nodes (53): `internal/fsutil`, newClient(), sign(), TestAnswersMustBeSigned(), TestConfigHonoursTheETag(), TestEventsDeliversConfigEvents(), TestMeshIsCheckedBeforeUse(), TestNamesRoundTrip() (+45 more)

### Community 20 - "Agent (`internal/agent/...`)"
Cohesion: 0.20
Nodes (29): fakeRunner, appliedHost(), encodeCalls(), freshHost(), golden(), newFirewall(), policyInfo(), removable() (+21 more)

### Community 21 - "hostid.go"
Cohesion: 0.38
Nodes (7): source, clean(), first(), fromFile(), sources(), Read(), sources()

### Community 22 - "net/netip.Prefix"
Cohesion: 0.06
Nodes (26): otherNet, Routes, index(), route(), compare(), luidOf(), onLink(), Allocate() (+18 more)

### Community 23 - "Net"
Cohesion: 0.16
Nodes (3): hole, Net, Rule

### Community 24 - "net/http.Request"
Cohesion: 0.12
Nodes (12): fakeServer, signed(), writeJSONT(), TestSSERoundTrip(), TestSSEWriterRefusesFrameInjection(), WriteComment(), WriteEvent(), WriteRetry() (+4 more)

### Community 25 - "contents_test.go"
Cohesion: 0.57
Nodes (6): docFiles(), heading(), slug(), TestDocsOpenWithContents(), TestWithContents(), withContents()

### Community 26 - "ns"
Cohesion: 0.10
Nodes (17): Several meshes on one host, End to end -- `test/e2e`, host, lab, TestContainerNetworks(), lab, TestDualStack(), stream (+9 more)

### Community 27 - "Snapshot"
Cohesion: 0.11
Nodes (22): `internal/server/versions`, SnapNode, Snapshot, snapNode(), TestHubState(), TestNodeContainerColumns(), TestNodeDualStackColumns(), TestRestoreOfAnOlderSnapshot() (+14 more)

### Community 28 - "usagef"
Cohesion: 0.16
Nodes (22): agentLog(), checkMachineIDFile(), machineIDFlag(), setupAgentRun(), newLogger(), parsePrefixes(), setupExport(), checkAgent() (+14 more)

### Community 29 - "Command reference"
Cohesion: 0.05
Nodes (42): Command reference, Contents, meshctl agent join, meshctl agent reset, meshctl agent run, meshctl control, meshctl dns, meshctl exit (+34 more)

### Community 30 - ".mesh"
Cohesion: 0.08
Nodes (28): Agent protocol, Container names, Contents, Errors, Join, Local API, Mesh view, Prefs (+20 more)

### Community 31 - "cli"
Cohesion: 0.11
Nodes (40): apiError, `internal/server/api`, cli(), ErrorMessage(), toAPIError(), NewHub(), closed(), TestHubDeliversChallenges() (+32 more)

### Community 32 - "context.Context"
Cohesion: 0.10
Nodes (9): pendingApply, runner, safeApply, 12. Troubleshooting, kick(), oneLine(), Result, drain() (+1 more)

### Community 33 - "`internal/server/ui`"
Cohesion: 0.19
Nodes (30): `internal/server/ui`, TestFirewallPages(), TestNodeGroupsOnPages(), TestAccessByGrant(), TestHomeWithoutMeshes(), TestMeshPages(), TestPhonePage(), newRig() (+22 more)

### Community 34 - "Service"
Cohesion: 0.14
Nodes (9): Registrar, resolver, Service, New(), NewRegistrar(), NewRegistrar(), NewRegistrar(), exchange() (+1 more)

### Community 35 - "agent/agent_test.go"
Cohesion: 0.07
Nodes (80): rig, enroll(), enrollAs(), eventually(), freePort(), joinedTo(), newDir(), newFakeRuntime() (+72 more)

### Community 36 - "testing.T"
Cohesion: 0.03
Nodes (139): Agent (`internal/agent/...`), TestCleanHostname(), TestDefaultSocket(), TestJoinValidatesBeforeCallingTheServer(), TestMeshAddresses(), TestOneLine(), TestReportKeepsToTheServersLimits(), TestRestartNeedsAConfig() (+131 more)

### Community 37 - "`internal/server/auth`"
Cohesion: 0.09
Nodes (39): Params, rig, `internal/server/auth`, New(), newRig(), TestAccountChangesEndSessions(), TestAccountManagementValidates(), TestAdminsAndGrants() (+31 more)

### Community 38 - "testing.T"
Cohesion: 0.08
Nodes (60): TestAgentRunRuntimeSocket(), enroll(), passwords(), runWith(), shortDir(), startAdmin(), TestAgentJoinTakesTheTokenFromTheEnvironment(), TestAgentLog() (+52 more)

### Community 39 - "Policy"
Cohesion: 0.18
Nodes (21): NewPolicy(), NewPolicy(), NewPolicy(), Compile(), compile(), dualPolicy(), officeHours(), sgt() (+13 more)

### Community 40 - ".exec"
Cohesion: 0.10
Nodes (6): newUUID(), mustAffect(), boolInt(), classify(), changed(), Session

### Community 41 - "`internal/server/store`"
Cohesion: 0.11
Nodes (50): `internal/server/store`, TestKeyHistory(), TestKeyHistoryErrors(), TestRestoreKeepsWhatTheNodeBrought(), addMesh(), TestMeshes(), TestMeshesAreApart(), TestNodeIDsAreNeverReused() (+42 more)

### Community 42 - "sync.Mutex"
Cohesion: 0.06
Nodes (16): Deps, syncBuffer, Deps, dialing, Rechecker, Add an apply step, Reset(), Sysctl (+8 more)

### Community 43 - "netlinkNet"
Cohesion: 0.14
Nodes (11): netlinkNet, blackhole(), dropRoute(), dump(), family(), prefixOf(), TestKernelShapes(), toRule() (+3 more)

### Community 44 - "NodeConfig"
Cohesion: 0.09
Nodes (30): Determinism and goldens, `internal/server/phone`, forHost(), TestForHostWithoutIPv6(), Desired(), prefixes(), TestDesiredSkipsTheDefaultRoutesAndDuplicates(), NodeConfig (+22 more)

### Community 45 - "planner_test.go"
Cohesion: 0.14
Nodes (41): Add a topology rule, `internal/server/planner`, peer(), deliver(), deliverAddr(), encode(), firstDiff(), hasProblem() (+33 more)

### Community 46 - "Node"
Cohesion: 0.22
Nodes (10): Config and events, 4. Roles and topology, Peer, ContainerNetwork(), endpoints(), Node, sortPeers(), sortPrefixes() (+2 more)

### Community 47 - "env"
Cohesion: 0.21
Nodes (24): dataHelp(), dirMesh(), givenDir(), installedDir(), joinedAt(), joinFlags(), meshDir(), meshFlags() (+16 more)

### Community 49 - "lab"
Cohesion: 0.17
Nodes (9): Coverage, deleteNamespaces(), eventually(), lab, newLab(), tail(), TestServerMesh(), TestSpokesAndExit() (+1 more)

### Community 50 - ".query"
Cohesion: 0.19
Nodes (3): ContainerName, scanAll(), splitList()

### Community 51 - "Input"
Cohesion: 0.12
Nodes (17): PlanError, Record, Check(), checkContainers(), checkContainers6(), checkNode6(), checkUsable(), Problem (+9 more)

### Community 52 - "serveRuntime"
Cohesion: 0.16
Nodes (16): TestOpenRuntime(), asset(), Detect(), New(), Sockets(), inspectOf(), serveRuntime(), serveRuntimeOn() (+8 more)

### Community 53 - "LocalStatus"
Cohesion: 0.09
Nodes (23): printExit(), Client, Logs, Handler(), logs(), refusal(), laptop(), PrefsRequest (+15 more)

### Community 54 - "fail"
Cohesion: 0.23
Nodes (18): newNode(), validateSet(), Endpoint6(), IP(), IPv6(), PeerEndpoint(), TestIPv6Grammar(), Endpoint() (+10 more)

### Community 55 - "samples_test.go"
Cohesion: 0.22
Nodes (14): SampleParams, Sample, NodeSamples(), docWithSamples(), parseSample(), TestContainersDocSamples(), TestNodeSamples(), TestSampleImage() (+6 more)

### Community 56 - "serve"
Cohesion: 0.23
Nodes (13): serve(), TestHealth(), TestHealthFailsWithoutTheDatabase(), distHarness(), TestDownloadsServeOnlyAllowlistedNames(), TestInstallPS1PinsTheChecksum(), TestInstallScriptFailsWithoutChecksums(), TestInstallScriptPinsTheChecksums() (+5 more)

### Community 57 - "Client"
Cohesion: 0.07
Nodes (19): fakeRuntime, Session, apiError(), clip(), Client, dial(), dial(), isPipe() (+11 more)

### Community 58 - ".do"
Cohesion: 0.12
Nodes (20): MeshList, meshSpace, MeshUpdate, SoleMesh(), checkApart(), clash(), freeCIDR(), freeSlot() (+12 more)

### Community 59 - "Ticket"
Cohesion: 0.12
Nodes (29): brokenStream, ticketServer, testSession(), newTicketServer(), sessionClient(), TestBye(), TestChallengesAreAnswered(), TestSessionLostAndHello() (+21 more)

### Community 60 - "meshDNS"
Cohesion: 0.19
Nodes (25): same(), answerOf(), ask(), meshDNS(), newRegistrar(), query(), TestNewZoneRejects(), TestSameRegistration() (+17 more)

### Community 61 - "IPNet"
Cohesion: 0.15
Nodes (5): Status, One image, two modes, lookup(), kernel, links

### Community 62 - "Sync"
Cohesion: 0.16
Nodes (31): Sysctls, NewNet(), Gateway(), Guard(), Owned(), parse(), Remove(), SlotOf() (+23 more)

### Community 63 - ".Apply"
Cohesion: 0.12
Nodes (15): applied, Firewall, policy, Firewall, Runner, atLeast(), exitPolicy(), normalize() (+7 more)

### Community 64 - "Run"
Cohesion: 0.14
Nodes (17): Deps, Route, route, Add an agent API route, NewNodes(), AdminRoutes(), describe(), New() (+9 more)

### Community 65 - "net/netip.Addr"
Cohesion: 0.07
Nodes (25): network, hostAddrs, nameTable, zone, TestIsPublic(), gateway(), host(), proxy() (+17 more)

### Community 66 - "Name"
Cohesion: 0.18
Nodes (10): validateMeshNames(), Ref(), TestRef(), Enum(), Name(), TestEnum(), TestName(), TestText() (+2 more)

### Community 67 - "UI"
Cohesion: 0.11
Nodes (15): hostOf(), oldest(), validOrNot(), ago(), bytesize(), loadPages(), prefsFlash(), TestULAPrefix() (+7 more)

### Community 68 - "serve"
Cohesion: 0.13
Nodes (30): countingDB, ETag(), TestETagQuotesTheHash(), harness, joinBody(), postJoin(), signed(), storeNode() (+22 more)

### Community 69 - "`internal/proto`"
Cohesion: 0.09
Nodes (30): `internal/proto`, JoinRequest, TestJoinRequestErrorNeverEchoesTheToken(), TestJoinRequestValidateNormalises(), TestJoinRequestValidateRejects(), TestPrefsRequestValidate(), validJoin(), TestNamesRequestNormalises() (+22 more)

### Community 70 - "Security"
Cohesion: 0.14
Nodes (17): 8. The web UI, Each node's local UI, The mesh firewall, A node's agent as a Swarm service, A node's container on the host network (the NAS), Changes a node asks for, Contents, DNS (+9 more)

### Community 71 - "fetchwintun/main_test.go"
Cohesion: 0.20
Nodes (13): `internal/tools/fetchwintun`, Pin, Sum(), download(), extract(), fetch(), TestDownload(), TestExtractChecksTheDLL() (+5 more)

### Community 72 - "embed.go"
Cohesion: 0.41
Nodes (10): InstallParams, RenderInstall(), RenderInstallPS1(), renderPS1(), RenderReinstall(), RenderReinstallPS1(), renderShell(), RenderUninstall() (+2 more)

### Community 73 - "rulesFor"
Cohesion: 0.18
Nodes (18): nrpt, nrptRule, desired(), domainName(), fromRules(), keyPart(), nrptKey(), ownedKey() (+10 more)

### Community 74 - "net/http.Request"
Cohesion: 0.09
Nodes (15): Session, anyText(), listOf(), listText(), meshChanged(), objectRows(), title(), atoi() (+7 more)

### Community 75 - "Hub"
Cohesion: 0.17
Nodes (5): Change, Hub, subscription, ConfigEvent, Result

### Community 76 - "Containers"
Cohesion: 0.14
Nodes (14): 1. The mesh network, once per host, 2. The agent, 3. A service on the mesh, 4. Docker Desktop on Windows, A client node on the host network, A host-mode node's containers, Choosing how to run each node, Container mode (+6 more)

### Community 77 - "Sync"
Cohesion: 0.07
Nodes (16): Family, netlinkPolicy, otherPolicy, Policy, mutate(), Policy, Route, Rule (+8 more)

### Community 78 - "log/slog.Logger"
Cohesion: 0.10
Nodes (17): NewUserspace(), NewUserspace(), Reconciler, NewReconciler(), LoadOrCreateKey(), TestLoadOrCreateKey(), hostOf(), ListenAdmin() (+9 more)

### Community 79 - "exprs"
Cohesion: 0.21
Nodes (6): exprs(), ifname(), intervalAddrElems(), intervalElems(), TestExprs(), nftOp

### Community 80 - "resolved"
Cohesion: 0.22
Nodes (7): Domain, fakeRegistrar, linkDomain, Registration, resolved, classify(), foreignNetns()

### Community 81 - "context.Context"
Cohesion: 0.07
Nodes (55): MeshSetRequest, PhoneRequest, RecordRequest, SettingsRequest, Role, addIPv6(), blockOf(), checkGroups() (+47 more)

### Community 82 - "Net"
Cohesion: 0.15
Nodes (5): ensureAddr(), Net, syncDropped(), syncProxies(), syncRules()

### Community 83 - "Open"
Cohesion: 0.23
Nodes (12): emptyService(), TestExportOnceFails(), TestExportOnceSkipsUnchangedAndKeepsFourteen(), TestExportOnceWritesEachMesh(), TestMigrationMakesMeshOne(), insertAt5(), openAt(), Store (+4 more)

### Community 84 - "policyForm"
Cohesion: 0.08
Nodes (23): SegPolicy, SegSchedule, newPolicyForm(), readPolicyForm(), readZoneForm(), ruleRows(), scheduleText(), tabsIn() (+15 more)

### Community 85 - "newRig"
Cohesion: 0.36
Nodes (10): golden(), newRig(), TestChangesNeedTheUIsOriginAndCSRF(), TestDashboard(), TestForms(), TestLogsPage(), TestOnlyTheUIsOwnHostIsServed(), TestSessionsAndLinksAreBounded() (+2 more)

### Community 86 - "DNS"
Cohesion: 0.17
Nodes (4): nameServer, DNS, Want, MeshName

### Community 87 - "File"
Cohesion: 0.19
Nodes (8): main(), ttyPassword(), OpenFile(), lockFile(), unlockFile(), lockFile(), unlockFile(), File

### Community 90 - "Host"
Cohesion: 0.15
Nodes (3): link, exitHost, Host

### Community 93 - "PublishNames"
Cohesion: 0.20
Nodes (11): DNSEntry, NameEntry, NameSet, compareAddr(), containerAddr(), LoadNames(), notContainerAddr(), PublishNames() (+3 more)

### Community 95 - ".queryRow"
Cohesion: 0.14
Nodes (3): scanMesh(), scanUser(), scanner

### Community 96 - ".readJSON"
Cohesion: 0.22
Nodes (3): Host, Refused, Session

### Community 98 - "userspace"
Cohesion: 0.08
Nodes (12): Holder(), Taken(), TestHolder(), adapterPart(), adapterSlot(), NewUserspace(), adapterGUID(), defaultInterface() (+4 more)

### Community 99 - "Runtime"
Cohesion: 0.31
Nodes (3): clip(), meshFilter(), Runtime

### Community 100 - ".do"
Cohesion: 0.14
Nodes (16): NodeAddRequest, NodeDetail, NodeList, NodeSetRequest, PhoneProfile, statusDetail, Rollback, AdminClient (+8 more)

### Community 101 - "rig"
Cohesion: 0.27
Nodes (7): code(), cookieOf(), newEmptyRig(), TestFirstAdminFromTheWeb(), TestSignInFlow(), faultyDB, rig

### Community 102 - "meshctl/main.go"
Cohesion: 0.12
Nodes (30): agentCommands(), argSynopsis(), commands(), flagName(), newFlags(), parseArgs(), parseFlags(), printFlags() (+22 more)

### Community 103 - "Prefix6"
Cohesion: 0.27
Nodes (6): check(), plain6(), Prefix(), Prefix6(), Prefix4(), TestPrefix4()

### Community 104 - "archtest.go"
Cohesion: 0.39
Nodes (6): Rule, Violation, Check(), importsOf(), under(), underAny()

### Community 105 - "time.Duration"
Cohesion: 0.13
Nodes (11): Failover, hubMove, hubState, hitWindow, waitApplied(), Exec, TestJudgeHubs(), RateLimiter (+3 more)

### Community 106 - "Service"
Cohesion: 0.07
Nodes (29): replayCache, Access, Config, DB, failures, Lockout, LockoutError, Pending (+21 more)

### Community 107 - "TestMigrationTurnsRulesIntoPolicies"
Cohesion: 0.20
Nodes (5): LegacySegmentation(), TestMigrationTurnsRulesIntoPolicies(), nullInt(), FirewallRule, Version

### Community 108 - "Nodes"
Cohesion: 0.10
Nodes (12): IPv6Request, IPv6View, ReachRequest, Nodes, ipv6View(), activeAt(), ReachResult, zoneOf() (+4 more)

### Community 109 - "samples_test.go"
Cohesion: 0.22
Nodes (15): block, checkComposeSample(), checkKubeSample(), checkRunSample(), checkStackSample(), dig(), docBlocks(), mountsMachineID() (+7 more)

### Community 112 - "Key"
Cohesion: 0.09
Nodes (27): IPv6Host, proxied(), hexKey(), ParseUAPI(), getAnswer(), hexOf(), pfxs(), TestParseUAPI() (+19 more)

### Community 113 - "time.Location"
Cohesion: 0.25
Nodes (7): CopyInfo, TestPrintEnrollmentInTheLocalZone(), printMesh(), printEnrollment(), Enrollment, CopyLine(), TimeZone()

### Community 114 - "`internal/validate`"
Cohesion: 0.08
Nodes (29): Security invariants, `internal/validate`, TestTimestamp(), TestTimeZone(), AddrEntry(), TestAddrEntry(), TestAddrRangePrefix(), Arg() (+21 more)

### Community 115 - "net/netip.AddrPort"
Cohesion: 0.18
Nodes (11): bindBoth(), bindPair(), Listen(), Listen(), listenSocket(), Listen(), New(), ParseAddr() (+3 more)

### Community 116 - "ServerURL"
Cohesion: 0.25
Nodes (6): HelloRequest, Hostname(), isLoopbackHost(), ServerURL(), TestHostnameFoldsCase(), TestServerURL()

### Community 117 - "Extending the code"
Cohesion: 0.20
Nodes (10): Add a command, Add a database migration, Add a validator, Contents, Dev script tasks, Developer guide, Extending the code, Goldens (+2 more)

### Community 119 - "Diff"
Cohesion: 0.29
Nodes (6): Diff, versionData, versionRow, versionsData, FieldChange, NodeDiff

### Community 120 - "forms.js"
Cohesion: 0.60
Nodes (5): holds(), update(), updateAll(), valueOf(), wanted()

### Community 121 - "`internal/server` and `internal/server/export`"
Cohesion: 0.09
Nodes (33): `internal/server` and `internal/server/export`, FromSnapshot(), Document, dualSnapshot(), legacy(), snapshot(), TestDualStackExport(), TestExportIsDeterministicAndByName() (+25 more)

### Community 122 - "ToSnapshot"
Cohesion: 0.43
Nodes (7): ToSnapshot(), checkDNS(), DNSName(), Domains(), TestDNSName(), TestDomains(), Zone()

### Community 124 - "loadMigrations"
Cohesion: 0.33
Nodes (3): loadMigrations(), TestLoadMigrationsValidatesNames(), migration

### Community 127 - "Table"
Cohesion: 0.36
Nodes (5): NewTable(), Table, Sync(), NewTable(), NewTable()

### Community 130 - "Slot"
Cohesion: 0.14
Nodes (10): Pipe(), Priorities(), TestSlotOf(), NewKernel(), NewKernel(), SysctlKeys(), Slot, InterfaceSlot() (+2 more)

### Community 134 - ".Sync"
Cohesion: 0.26
Nodes (4): Ruleset, Chain, Enforcer, Kernel

### Community 137 - ".add"
Cohesion: 0.16
Nodes (11): clip(), Ring, addrText(), Rule, merged(), portText(), services(), ServiceEntry() (+3 more)

### Community 142 - "setupImport"
Cohesion: 0.29
Nodes (4): watchdog, setupImport(), Read(), ReadSegmentation()

### Community 146 - ".nodeView"
Cohesion: 0.14
Nodes (10): ago(), bytesize(), phoneState(), writeHTML(), TestHelpers(), dashboardData, nodeForm, nodeRow (+2 more)

### Community 147 - "Writer"
Cohesion: 0.29
Nodes (3): New(), New(), Writer

### Community 148 - "meshctl"
Cohesion: 0.29
Nodes (7): Building, Contents, Documentation, How it fits together, meshctl, Quick start, Status

### Community 151 - "Add a web UI page"
Cohesion: 0.33
Nodes (6): Add a web UI page, The web UI's pages (internal/server/ui), newRenderer(), TestEveryPageRenders(), TestFormsShowWhatApplies(), TestTemplatesHaveNoInlineScriptOrStyle()

### Community 152 - "newQR"
Cohesion: 0.50
Nodes (4): newQR(), TestQRCode(), phoneData, qrCode

### Community 155 - "userRun"
Cohesion: 0.60
Nodes (5): setupUser(), setupUserGrant(), userCommands(), userRun(), userAction

### Community 156 - "TestOneRunningCopy"
Cohesion: 0.50
Nodes (3): lab, staleTicket(), TestOneRunningCopy()

### Community 158 - "copy"
Cohesion: 0.70
Nodes (4): add(), copy(), done(), select()

### Community 160 - "walk"
Cohesion: 0.83
Nodes (3): admit(), walk(), packet

## Knowledge Gaps
- **9 isolated node(s):** `github.com/hafio/vpn-mesh-utility`, `fakeServer`, `harness`, `harness`, `NO_COLOR` (+4 more)
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 397 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **39 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Agent (`internal/agent/...`)` connect `testing.T` to `WGKey`, `AddrRange`, `Test catalogue`, `Join`, `Dir`, `Agent (`internal/agent/...`)`, `.mesh`, `context.Context`, `agent/agent_test.go`, `Policy`, `sync.Mutex`, `netlinkNet`, `NodeConfig`, `Node`, `serveRuntime`, `Ticket`, `meshDNS`, `Sync`, `Run`, `net/netip.Addr`, `Security`, `rulesFor`, `exprs`, `newRig`, `DNS`, `Host`, `userspace`, `Key`, `net/netip.AddrPort`?**
  _High betweenness centrality (0.028) - this node is a cross-community bridge._
- **Are the 304 inferred relationships involving `Agent (`internal/agent/...`)` (e.g. with `.SetFail()` and `.mesh()`) actually correct?**
  _`Agent (`internal/agent/...`)` has 304 INFERRED edges - model-reasoned connections that need verification._
- **What connects `github.com/hafio/vpn-mesh-utility`, `fakeServer`, `harness` to the rest of the system?**
  _9 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `ui/ui_test.go` be split into smaller, more focused modules?**
  _Cohesion score 0.09531778529464127 - nodes in this community are weakly interconnected._
- **Why does `NodeConfig` connect `NodeConfig` to `ui/ui_test.go`, `WGKey`, `Test catalogue`, `Join`, `Dir`, `net/http.Request`, `.mesh`, `cli`, `context.Context`, `agent/agent_test.go`, `Policy`, `sync.Mutex`, `planner_test.go`, `Node`, `Input`, `LocalStatus`, `Client`, `Sync`, `Name`, `Hub`, `context.Context`, `.do`, `Key`?**
  _High betweenness centrality (0.019) - this node is a cross-community bridge._
- **Should `WGKey` be split into smaller, more focused modules?**
  _Cohesion score 0.14204081632653062 - nodes in this community are weakly interconnected._
- **Why does `Slot` connect `Slot` to `ui/ui_test.go`, `.show`, `api`, `Join`, `Dir`, `Writer`, `net/http.Request`, `.mesh`, `Service`, `testing.T`, `sync.Mutex`, `netlinkNet`, `Input`, `serveRuntime`, `LocalStatus`, `Sync`, `.Apply`, `net/netip.Addr`, `rulesFor`, `Sync`, `context.Context`, `Net`, `userspace`, `Prefix6`?**
  _High betweenness centrality (0.018) - this node is a cross-community bridge._