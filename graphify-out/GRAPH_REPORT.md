# Graph Report - vpn-mesh-utility  (2026-12-01)

## Corpus Check
- 366 files · ~456,894 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 22 file(s) not represented in the graph (top: .tmpl 16, (none) 5, .service 1)

## Summary
- 4349 nodes · 21832 edges · 148 communities (128 shown, 20 thin omitted)
- Extraction: 85% EXTRACTED · 15% INFERRED · 0% AMBIGUOUS · INFERRED: 3231 edges (avg confidence: 0.88)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `bce1ac50`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- ui/ui_test.go
- WGKey
- flag.FlagSet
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
- ui
- `internal/server/api`
- api
- Net
- planner_test.go
- NodeConfig
- Agent (`internal/agent/...`)
- Server
- net/netip.Prefix
- Net
- ns
- `internal/server/api`
- net/netip.AddrPort
- Snapshot
- newClient
- Command reference
- Operations
- harness
- runner
- NodeConfig
- validate_test.go
- agent/agent_test.go
- Agent (`internal/agent/...`)
- `internal/server/auth`
- testing.T
- Session
- .exec
- `internal/server/store`
- Key
- netlinkNet
- Test catalogue
- AddrEntry
- AddrRange
- env
- lab
- .query
- sync.Mutex
- serveRuntime
- Handler
- tunnel
- RenderSample
- IPNet
- Client
- MeshChange
- time.Time
- meshDNS
- WriteAtomic
- Sync
- Firewall
- Agent protocol
- net/netip.Addr
- PublishNames
- UI
- NodeInfo
- otherNet
- Security
- fetchwintun/main_test.go
- embed.go
- rulesFor
- meshctl/docs_test.go
- Hub
- Containers
- Sync
- .readJSON
- service_windows_test.go
- resolved
- .Segmentation
- testing.T
- withLib
- policyForm
- Extending the code
- Service
- File
- .Restore
- archtest.go
- 7. Agent
- SignedBody
- .Set
- policy
- route
- .file
- Registration
- userspace
- wgdev
- serve
- syncBuffer
- Read
- state_test.go
- install
- time.Duration
- Service
- ReachResult
- errorf
- samples_test.go
- tabsIn
- DNSView
- newQR
- zonesView
- net.Listener
- 6. Control plane
- 8. Server
- service_windows.go
- versionData
- forms.js
- `internal/server` and `internal/server/export`
- contents_test.go
- context.Context
- TestMain
- Container
- Slot
- stream
- CLAUDE.md
- NewHub
- exprs
- NewKernel
- AdminError
- NewNet
- Error
- entry
- AliveRequest
- rig
- .settings
- validate.go
- meshctl
- Refusal
- StepError
- net/http.Handler
- NewKernel
- copy
- StatusError

## God Nodes (most connected - your core abstractions)
1. `Agent (`internal/agent/...`)` - 316 edges
2. `ui` - 110 edges
3. ``internal/server/api`` - 103 edges
4. `ServerConfig()` - 91 edges
5. `Session` - 85 edges
6. `Slot` - 82 edges
7. `newHarness()` - 75 edges
8. `env` - 73 edges
9. `api` - 61 edges
10. `NodeConfig` - 59 edges

## Surprising Connections (you probably didn't know these)
- `2. Enroll the hub nodes` --references--> `ui`  [INFERRED]
  docs/operations.md → internal/server/ui/pages.go
- `Mesh view` --references--> `NodeConfig`  [INFERRED]
  docs/agent-protocol.md → internal/proto/config.go
- `Determinism and goldens` --references--> `TestHashIsPinned()`  [INFERRED]
  CLAUDE.md → internal/proto/config_test.go
- `A node's agent as a Swarm service` --references--> `checkStackSample()`  [INFERRED]
  docs/security.md → deploy/samples_test.go
- `The host firewall` --references--> `TestForwardingPolicies()`  [INFERRED]
  docs/security.md → internal/agent/firewall/firewall_test.go

## Import Cycles
- 2-file cycle: `internal/proto/api_test.go -> internal/proto/config_test.go -> internal/proto/api_test.go`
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
- 3-file cycle: `internal/proto/api_test.go -> internal/testfix/testfix.go -> internal/proto/config_test.go -> internal/proto/api_test.go`
- 3-file cycle: `internal/proto/sign_test.go -> internal/proto/trust_test.go -> internal/testfix/testfix.go -> internal/proto/sign_test.go`
- 3-file cycle: `internal/proto/sse_test.go -> internal/proto/trust_test.go -> internal/testfix/testfix.go -> internal/proto/sse_test.go`
- 3-file cycle: `internal/proto/config_test.go -> internal/proto/sign_test.go -> internal/testfix/testfix.go -> internal/proto/config_test.go`
- 3-file cycle: `internal/agent/agentfake/agentfake.go -> internal/agent/wg/userspace_windows.go -> internal/agent/routes/routes_test.go -> internal/agent/agentfake/agentfake.go`
- 3-file cycle: `internal/agent/agentfake/agentfake.go -> internal/agent/containers/net_linux.go -> internal/agent/routes/routes_test.go -> internal/agent/agentfake/agentfake.go`
- 3-file cycle: `internal/agent/agentfake/agentfake.go -> internal/agent/containers/net_linux_test.go -> internal/agent/routes/routes_test.go -> internal/agent/agentfake/agentfake.go`

## Communities (148 total, 20 thin omitted)

### Community 0 - "ui/ui_test.go"
Cohesion: 0.08
Nodes (21): linkDNS, DNSRecord, FirewallRule, Node, logsData, inspected, listed, ChallengeEvent (+13 more)

### Community 1 - "WGKey"
Cohesion: 0.10
Nodes (50): TestProxyLoopAppliesAgain(), TestRunNeedsTheDataDirToItself(), NewHost(), NewRoutes(), peer(), TestConfigureHasKernelSemantics(), TestLinksAddressesAndFailures(), TestRoutesSysctlAndFirewall() (+42 more)

### Community 2 - "flag.FlagSet"
Cohesion: 0.12
Nodes (50): setupAgentJoin(), socketFlags(), setupVersion(), TestPrintEnrollmentInTheLocalZone(), wantArgs(), dnsLine(), setupDNS(), printExit() (+42 more)

### Community 3 - "Schedule"
Cohesion: 0.11
Nodes (15): Matrix, MatrixCell, The mesh firewall, PolicyRule, Schedule, Clock(), Window, Schedule() (+7 more)

### Community 4 - "htmx.min.js"
Cohesion: 0.08
Nodes (103): A(), Ae(), an(), at(), B(), Be(), bn(), bt() (+95 more)

### Community 5 - "Name"
Cohesion: 0.16
Nodes (25): RecordRequest, check(), ParseRole(), validateMeshNames(), newNode(), validateSet(), settingInt(), ToSnapshot() (+17 more)

### Community 6 - "meshctl — Design Spec"
Cohesion: 0.11
Nodes (18): 10. Requirements, 11. CLI reference, 12. Deployment, 13. Build, 14. Swarm notes (informational, not managed by meshctl), 15. Milestones, 16. Open questions, 1. Problem (+10 more)

### Community 7 - "segResolver"
Cohesion: 0.14
Nodes (10): hosts(), Overlaps(), parseSpans(), TestOverlaps(), Segmentation, segResolver, SegZone, span (+2 more)

### Community 8 - "dev.sh"
Cohesion: 0.14
Nodes (31): finish(), has_linux_docker(), log_init(), logline(), main(), NO_COLOR, dev.sh script, build_image() (+23 more)

### Community 9 - "dev.ps1"
Cohesion: 0.15
Nodes (34): Get-HostArch(), Get-HostOs(), Get-Log(), Get-Now(), Get-Text(), Invoke-TrivyImage(), Build-Image(), Build-One() (+26 more)

### Community 10 - "fakeServer"
Cohesion: 0.08
Nodes (15): fakeServer, statusDetail, signed(), ETag(), WriteEvent(), WriteRetry(), Definitive(), SignRefusal() (+7 more)

### Community 11 - "deploy_test.go"
Cohesion: 0.17
Nodes (29): checkPosture(), controlEnv(), hereDoc(), keys(), mustRead(), runScript(), sameSet(), service() (+21 more)

### Community 12 - "relay_test.go"
Cohesion: 0.21
Nodes (23): NewClient(), dropAll(), TestClientApply(), TestClientCarriesDatagrams(), TestClientDialsAgainAfterALoss(), TestClientWaitsBeforeDiallingAgain(), addrOf(), closedByPeer() (+15 more)

### Community 14 - "ui"
Cohesion: 0.07
Nodes (27): 17. Amendments, TestCookieAndCSRF(), ClearCookie(), CookieValue(), Session, SetCookie(), anyText(), listOf() (+19 more)

### Community 15 - "`internal/server/api`"
Cohesion: 0.12
Nodes (39): apiError, `internal/server/api`, adminCall(), TestAdminAddIssuesAToken(), TestAdminAddRefusesBadInput(), TestAdminClientOverTheSocket(), TestAdminContainerMode(), TestAdminErrorCodes() (+31 more)

### Community 16 - "api"
Cohesion: 0.09
Nodes (17): api, writeJSONT(), decode(), reply(), ParseSigned(), hostFamilies(), decodeJSON(), readBody() (+9 more)

### Community 17 - "Net"
Cohesion: 0.16
Nodes (6): ensureAddr(), Net, Remove(), syncDropped(), syncProxies(), syncRules()

### Community 18 - "planner_test.go"
Cohesion: 0.05
Nodes (70): PlanError, Add a topology rule, `internal/server/planner`, Check(), checkContainers(), checkContainers6(), checkNode6(), checkUsable() (+62 more)

### Community 19 - "NodeConfig"
Cohesion: 0.10
Nodes (7): dialing, Engine, Rechecker, Result, rxSeen, Add an apply step, PeerStatus

### Community 20 - "Agent (`internal/agent/...`)"
Cohesion: 0.15
Nodes (34): fakeRunner, appliedHost(), encodeCalls(), freshHost(), golden(), newFirewall(), policyInfo(), removable() (+26 more)

### Community 21 - "Server"
Cohesion: 0.27
Nodes (3): certificate(), logger(), Server

### Community 22 - "net/netip.Prefix"
Cohesion: 0.07
Nodes (32): Routes, index(), NewTable(), route(), compare(), Table, Sync(), NewTable() (+24 more)

### Community 23 - "Net"
Cohesion: 0.17
Nodes (3): hole, Net, Rule

### Community 24 - "ns"
Cohesion: 0.20
Nodes (16): Coverage, End to end -- `test/e2e`, TestContainerNetworks(), TestDualStack(), deleteNamespaces(), eventually(), newLab(), ns() (+8 more)

### Community 25 - "`internal/server/api`"
Cohesion: 0.21
Nodes (23): cli(), ErrorMessage(), TestAdminKeepalive(), TestIPv6DNSRecords(), TestMeshAdmin(), TestMeshesStayApart(), TestNodesServiceInAMesh(), TestSetSettings() (+15 more)

### Community 26 - "net/netip.AddrPort"
Cohesion: 0.13
Nodes (8): TCPClient, TCPServer, TestTCPFakes(), Listen(), ParseAddr(), Route, ServerWant, Tunnel

### Community 27 - "Snapshot"
Cohesion: 0.10
Nodes (21): `internal/server/versions`, snapNode(), mustSnapshot(), Compare(), describeDNS(), fields(), fingerprint(), keepalive() (+13 more)

### Community 28 - "newClient"
Cohesion: 0.09
Nodes (36): Options, ticketServer, Join(), New(), newClient(), sign(), TestAnswersMustBeSigned(), TestConfigHonoursTheETag() (+28 more)

### Community 29 - "Command reference"
Cohesion: 0.05
Nodes (42): Command reference, Contents, meshctl agent join, meshctl agent reset, meshctl agent run, meshctl control, meshctl dns, meshctl exit (+34 more)

### Community 30 - "Operations"
Cohesion: 0.11
Nodes (18): 10. Backups, 11. When the control plane is down, 12. Troubleshooting, 13. Upgrading, 1. Run the control plane (Dokploy), 2. Enroll the hub nodes, 3. Swarm over the mesh, 4. Spokes and exits (+10 more)

### Community 31 - "harness"
Cohesion: 0.14
Nodes (3): countingDB, harness, NewNodes()

### Community 32 - "runner"
Cohesion: 0.11
Nodes (7): pendingApply, runner, safeApply, kick(), oneLine(), drain(), TestSafeApplyStateMachine()

### Community 33 - "NodeConfig"
Cohesion: 0.05
Nodes (64): `internal/proto`, forHost(), proxied(), TestForHostWithoutIPv6(), TestEventsDeliversConfigEvents(), NewPolicy(), NewPolicy(), NewPolicy() (+56 more)

### Community 34 - "validate_test.go"
Cohesion: 0.12
Nodes (28): `internal/validate`, TestTimestamp(), TestTimeZone(), Timestamp(), FuzzArg(), FuzzName(), TestArg(), TestDataDir() (+20 more)

### Community 35 - "agent/agent_test.go"
Cohesion: 0.08
Nodes (74): rig, Shared fixtures -- `internal/testfix`, enroll(), enrollAs(), eventually(), joinedTo(), newDir(), newFakeServer() (+66 more)

### Community 36 - "Agent (`internal/agent/...`)"
Cohesion: 0.03
Nodes (90): Agent (`internal/agent/...`), TestJoinValidatesBeforeCallingTheServer(), TestOneLine(), TestReportKeepsToTheServersLimits(), TestRestartNeedsAConfig(), TestKernelHoldsOneTable(), TestPolicyHasKernelSemantics(), TestKernelNetWithoutPrivilege() (+82 more)

### Community 37 - "`internal/server/auth`"
Cohesion: 0.10
Nodes (33): rig, `internal/server/auth`, New(), newRig(), TestAccountChangesEndSessions(), TestAccountManagementValidates(), TestAdminsAndGrants(), TestChangePassword() (+25 more)

### Community 38 - "testing.T"
Cohesion: 0.08
Nodes (56): TestAgentRunRuntimeSocket(), passwords(), runWith(), shortDir(), startAdmin(), TestAgentJoinTakesTheTokenFromTheEnvironment(), TestAgentLog(), TestAgentReset() (+48 more)

### Community 39 - "Session"
Cohesion: 0.13
Nodes (27): TestSessionFiles(), TestSessionShapes(), ValidSecret(), CanonicalRequest(), Signed, Sign(), SignSession(), TestCheckClockNeedsNoKey() (+19 more)

### Community 40 - ".exec"
Cohesion: 0.05
Nodes (12): newUUID(), mustAffect(), boolInt(), classify(), HashToken(), NewToken(), changed(), Session (+4 more)

### Community 41 - "`internal/server/store`"
Cohesion: 0.10
Nodes (60): `internal/server/store`, TestReconcilerVersionsOnlyRealChanges(), TestKeyHistory(), TestRestoreKeepsWhatTheNodeBrought(), addMesh(), TestMeshes(), TestMeshesAreApart(), TestMigrationMakesMeshOne() (+52 more)

### Community 42 - "Key"
Cohesion: 0.08
Nodes (16): routedHost, link, rig, Host, compareKeys(), Diff(), SyncAddrs(), SyncDevice() (+8 more)

### Community 43 - "netlinkNet"
Cohesion: 0.14
Nodes (9): netlinkNet, blackhole(), dropRoute(), dump(), family(), prefixOf(), proxy(), TestKernelShapes() (+1 more)

### Community 44 - "Test catalogue"
Cohesion: 0.08
Nodes (36): Keys and tokens, Contents, `internal/archtest`, `internal/server/phone`, `internal/tools/vulnjudge`, Test catalogue, intervalElems(), TestIntervalElems() (+28 more)

### Community 45 - "AddrEntry"
Cohesion: 0.11
Nodes (18): addrText(), merged(), portText(), services(), Service, mergePorts(), mergeServices(), AddrEntry() (+10 more)

### Community 46 - "AddrRange"
Cohesion: 0.18
Nodes (14): addrs(), contains(), ofFamily(), admit(), walk(), inRanges(), inRange(), AddrRange (+6 more)

### Community 47 - "env"
Cohesion: 0.11
Nodes (45): checkMachineIDFile(), dataHelp(), dirMesh(), givenDir(), installedDir(), joinedAt(), joinFlags(), machineIDFlag() (+37 more)

### Community 49 - "lab"
Cohesion: 0.13
Nodes (5): 5. Day to day, host, lab, inNS(), uapiGet()

### Community 50 - ".query"
Cohesion: 0.17
Nodes (5): scanMesh(), scanNode(), scanAll(), AuditEntry, scanner

### Community 51 - "sync.Mutex"
Cohesion: 0.17
Nodes (4): syncBuffer, clip(), Ring, syncBuffer

### Community 52 - "serveRuntime"
Cohesion: 0.18
Nodes (15): TestOpenRuntime(), Detect(), New(), Sockets(), inspectOf(), serveRuntime(), serveRuntimeOn(), TestDetect() (+7 more)

### Community 53 - "Handler"
Cohesion: 0.10
Nodes (19): Client, Logs, Handler(), logs(), refusal(), laptop(), LocalMesh, LocalStatus (+11 more)

### Community 54 - "tunnel"
Cohesion: 0.17
Nodes (11): dial(), clientTLS(), fits(), readFrame(), sendFrame(), TestFrames(), writeFrame(), unmapped() (+3 more)

### Community 55 - "RenderSample"
Cohesion: 0.20
Nodes (15): SampleParams, Sample, NodeSamples(), docWithSamples(), parseSample(), TestContainersDocSamples(), TestNodeSamples(), TestSampleImage() (+7 more)

### Community 56 - "IPNet"
Cohesion: 0.11
Nodes (8): Status, One image, two modes, AddrPort(), IPNet(), Prefix(), lookup(), kernel, links

### Community 57 - "Client"
Cohesion: 0.14
Nodes (7): Session, apiError(), clip(), Client, NamesResponse, ValidChallenge(), DroppedName

### Community 58 - "MeshChange"
Cohesion: 0.29
Nodes (7): MeshChange, movePolicy(), place(), refKind(), rename(), saveAt(), without()

### Community 59 - "time.Time"
Cohesion: 0.08
Nodes (26): Deps, replayCache, Deps, DNS, Firewall, MeshFirewall, Sysctls, TCPClient (+18 more)

### Community 60 - "meshDNS"
Cohesion: 0.17
Nodes (24): same(), answerOf(), ask(), meshDNS(), newRegistrar(), query(), TestNewZoneRejects(), TestSameRegistration() (+16 more)

### Community 61 - "WriteAtomic"
Cohesion: 0.18
Nodes (9): `internal/fsutil`, renameRetrying(), syncDir(), TestRenameRetrying(), TestTransientRename(), TestWriteAtomicReplacesAFileThatIsOpen(), TestWriteAtomicReplacesAndLeavesNoTempFiles(), WriteAtomic() (+1 more)

### Community 62 - "Sync"
Cohesion: 0.13
Nodes (32): Sysctls, NewNet(), pfx(), TestNetHasKernelSemantics(), TestTeardownFakes(), Gateway(), Guard(), Owned() (+24 more)

### Community 63 - "Firewall"
Cohesion: 0.23
Nodes (7): applied, Firewall, Runner, atLeast(), normalize(), richRule(), RuleArgv()

### Community 64 - "Agent protocol"
Cohesion: 0.15
Nodes (13): Agent protocol, Apply (agent), Container names, Contents, Errors, Join, Local API, Mesh view (+5 more)

### Community 65 - "net/netip.Addr"
Cohesion: 0.08
Nodes (27): network, hostAddrs, nameTable, zone, Config and events, TestIsPublic(), gateway(), host() (+19 more)

### Community 66 - "PublishNames"
Cohesion: 0.18
Nodes (8): compareAddr(), containerAddr(), notContainerAddr(), PublishNames(), TestContainerAddr(), TestPublishNames(), ContainerName, DNSRecord

### Community 67 - "UI"
Cohesion: 0.08
Nodes (21): asset(), hostOf(), New(), oldest(), validOrNot(), bytesize(), loadPages(), prefsFlash() (+13 more)

### Community 68 - "NodeInfo"
Cohesion: 0.08
Nodes (27): ContainerNetwork, CopyInfo, live, NodeDetail, NodeInfo, NodeList, PeerInfo, PhoneProfile (+19 more)

### Community 70 - "Security"
Cohesion: 0.15
Nodes (13): A node's agent as a Swarm service, Changes a node asks for, Contents, DNS, Interfaces the agent did not create, Security, Several meshes on one host, TCP fallback (internal/agent/relay) (+5 more)

### Community 71 - "fetchwintun/main_test.go"
Cohesion: 0.20
Nodes (15): `internal/tools/fetchwintun`, Pin, Sum(), download(), extract(), fetch(), main(), run() (+7 more)

### Community 72 - "embed.go"
Cohesion: 0.41
Nodes (10): ComposeControl(), InstallParams, RenderInstall(), RenderInstallPS1(), renderPS1(), RenderReinstall(), RenderReinstallPS1(), renderShell() (+2 more)

### Community 73 - "rulesFor"
Cohesion: 0.36
Nodes (11): nrptRule, desired(), domainName(), fromRules(), keyPart(), nrptKey(), ownedKey(), rootKey() (+3 more)

### Community 74 - "meshctl/docs_test.go"
Cohesion: 0.09
Nodes (37): agentCommands(), argSynopsis(), commands(), flagName(), newFlags(), parseArgs(), parseFlags(), printFlags() (+29 more)

### Community 75 - "Hub"
Cohesion: 0.15
Nodes (6): Change, Hub, Result, subscription, blockingHost, NewReconciler()

### Community 76 - "Containers"
Cohesion: 0.14
Nodes (14): 1. The mesh network, once per host, 2. The agent, 3. A service on the mesh, 4. Docker Desktop on Windows, A client node on the host network, A host-mode node's containers, Choosing how to run each node, Container mode (+6 more)

### Community 77 - "Sync"
Cohesion: 0.06
Nodes (18): IPv6Host, Family, netlinkPolicy, otherPolicy, Policy, Sysctl, mutate(), Policy (+10 more)

### Community 78 - ".readJSON"
Cohesion: 0.22
Nodes (3): Host, Refused, Session

### Community 79 - "service_windows_test.go"
Cohesion: 0.24
Nodes (6): Name(), TestNoWindowsServiceHere(), executes(), TestHandlerReportsAFailedRun(), TestHandlerStopsTheAgent(), TestNotAService()

### Community 80 - "resolved"
Cohesion: 0.35
Nodes (4): linkDomain, resolved, classify(), foreignNetns()

### Community 81 - ".Segmentation"
Cohesion: 0.11
Nodes (12): segDoc, policyNames(), DefaultPolicy(), LegacySegmentation(), splitList(), testSegmentation(), TestSegmentationRoundTrip(), TestSegmentationValidate() (+4 more)

### Community 82 - "testing.T"
Cohesion: 0.06
Nodes (76): Add a web UI page, The web UI's pages (internal/server/ui), `internal/server/ui`, freePort(), TestDNS(), Desired(), TestDesiredIsWgQuicksExitRouting(), TestOneMeshCarriesTheExit() (+68 more)

### Community 83 - "withLib"
Cohesion: 0.43
Nodes (7): TestPS1ScriptsKeepToTheirBlock(), TestPS1ScriptsNeverShowTheToken(), TestScriptsNeverPrintTheToken(), TestScriptsNeverRunInstall(), TestScriptsReadTheTerminal(), withLib(), Input and commands

### Community 84 - "policyForm"
Cohesion: 0.17
Nodes (10): newPolicyForm(), readPolicyForm(), title(), dayBox, policiesView, policyForm, policyRow, policyView (+2 more)

### Community 85 - "Extending the code"
Cohesion: 0.20
Nodes (10): Add a command, Add a database migration, Add a validator, Contents, Dev script tasks, Developer guide, Extending the code, Goldens (+2 more)

### Community 86 - "Service"
Cohesion: 0.07
Nodes (15): nameServer, Registrar, resolver, Service, Start, stop and remove an agent, DNS, Want, New() (+7 more)

### Community 87 - "File"
Cohesion: 0.18
Nodes (9): agentLog(), main(), ttyPassword(), OpenFile(), lockFile(), unlockFile(), lockFile(), unlockFile() (+1 more)

### Community 88 - ".Restore"
Cohesion: 0.12
Nodes (7): ownKeepalive(), joinList(), restoredKeepalive(), nullInt(), nullStr(), MeshTx, Version

### Community 89 - "archtest.go"
Cohesion: 0.33
Nodes (7): Rule, Violation, Check(), importsOf(), ModuleRoot(), under(), underAny()

### Community 90 - "7. Agent"
Cohesion: 0.25
Nodes (8): 7.1 WireGuard backend, 7.2 Routes, 7.3 Exit switching (spokes), 7.4 DNS, 7.5 Firewall rendering, 7.6 Local UI, 7.7 Platform packaging, 7. Agent

### Community 91 - "SignedBody"
Cohesion: 0.27
Nodes (3): bodyMessage(), SignedBody, refusalMessage()

### Community 92 - ".Set"
Cohesion: 0.33
Nodes (6): nrpt, parseServers(), serverList(), deleteRule(), flush(), ownedKeys()

### Community 93 - "policy"
Cohesion: 0.47
Nodes (4): policy, exitPolicy(), relayPolicy(), wantedPolicies()

### Community 95 - "route"
Cohesion: 0.46
Nodes (7): Route, route, Add an agent API route, AdminRoutes(), describe(), Routes(), TestRoutesAreDocumented()

### Community 96 - ".file"
Cohesion: 0.16
Nodes (3): Pinned, JoinRecord, Local

### Community 97 - "Registration"
Cohesion: 0.52
Nodes (3): Domain, fakeRegistrar, Registration

### Community 98 - "userspace"
Cohesion: 0.06
Nodes (12): exitHost, Holder(), adapterPart(), adapterSlot(), adapterGUID(), defaultInterface(), exitRoutes(), unspecified() (+4 more)

### Community 99 - "wgdev"
Cohesion: 0.19
Nodes (5): hexKey(), ParseUAPI(), uapiInt(), UAPISet(), wgdev

### Community 100 - "serve"
Cohesion: 0.13
Nodes (34): brokenStream, joinBody(), postJoin(), serve(), signed(), storeNode(), TestConfigAnswers304ForTheAppliedHash(), TestJoinEnrollsAndConsumesTheToken() (+26 more)

### Community 102 - "Read"
Cohesion: 0.38
Nodes (7): source, clean(), first(), fromFile(), sources(), Read(), sources()

### Community 103 - "state_test.go"
Cohesion: 0.05
Nodes (50): enroll(), bypass(), hostname(), meshKey(), Reset(), Run(), TestCleanHostname(), TestDefaultSocket() (+42 more)

### Community 104 - "install"
Cohesion: 0.50
Nodes (3): NewUserspace(), Ensure(), install()

### Community 105 - "time.Duration"
Cohesion: 0.16
Nodes (6): Failover, hubMove, hubState, waitApplied(), Exec, TestJudgeHubs()

### Community 106 - "Service"
Cohesion: 0.07
Nodes (32): Access, Config, DB, Params, Pending, Sealer, resetTOTP(), fullExpiry() (+24 more)

### Community 107 - "ReachResult"
Cohesion: 0.50
Nodes (4): ReachResult, matrixCell, matrixRow, reachView

### Community 108 - "errorf"
Cohesion: 0.05
Nodes (73): Actor, Enrollment, IPv6Request, IPv6View, MeshInfo, MeshList, MeshSetRequest, meshSpace (+65 more)

### Community 109 - "samples_test.go"
Cohesion: 0.27
Nodes (12): block, checkComposeSample(), checkKubeSample(), checkRunSample(), checkStackSample(), dig(), docBlocks(), mountsMachineID() (+4 more)

### Community 110 - "tabsIn"
Cohesion: 0.67
Nodes (3): tabsIn(), fwPage, fwTab

### Community 111 - "DNSView"
Cohesion: 0.40
Nodes (5): DNSEntry, NameEntry, DNSView, dnsData, recordForm

### Community 112 - "newQR"
Cohesion: 0.67
Nodes (3): newQR(), phoneData, qrCode

### Community 115 - "net.Listener"
Cohesion: 0.29
Nodes (7): bindBoth(), bindPair(), Listen(), dial(), isPipe(), Listen(), listenSocket()

### Community 116 - "6. Control plane"
Cohesion: 0.40
Nodes (5): 6.1 Enrollment, 6.2 Request authentication, 6.3 Config sync, 6.4 Safe apply, 6. Control plane

### Community 117 - "8. Server"
Cohesion: 0.40
Nodes (5): 8.1 Storage, 8.2 Data model, 8.3 Web UI, 8.4 Authentication, 8. Server

### Community 119 - "versionData"
Cohesion: 0.50
Nodes (3): versionData, versionRow, versionsData

### Community 120 - "forms.js"
Cohesion: 0.60
Nodes (5): holds(), update(), updateAll(), valueOf(), wanted()

### Community 121 - "`internal/server` and `internal/server/export`"
Cohesion: 0.06
Nodes (52): watchdog, `internal/server` and `internal/server/export`, Document, readHello(), DB, FromSnapshot(), Read(), ReadSegmentation() (+44 more)

### Community 122 - "contents_test.go"
Cohesion: 0.57
Nodes (6): docFiles(), heading(), slug(), TestDocsOpenWithContents(), TestWithContents(), withContents()

### Community 124 - "context.Context"
Cohesion: 0.06
Nodes (19): AdminClient, MeshAddRequest, NodeAddRequest, NodeSetRequest, ReachRequest, SegmentView, ZoneView, watchingFirewall (+11 more)

### Community 128 - "Container"
Cohesion: 0.13
Nodes (7): fakeRuntime, newFakeRuntime(), Container, clip(), meshFilter(), ContainerName, NamesRequest

### Community 130 - "Slot"
Cohesion: 0.14
Nodes (10): Pipe(), Priorities(), TestSlotOf(), NewKernel(), NewKernel(), SysctlKeys(), Slot, InterfaceSlot() (+2 more)

### Community 132 - "CLAUDE.md"
Cohesion: 0.25
Nodes (7): Determinism and goldens, graphify, Packages, and which way they may import, Security invariants, Style, What this repo is, You do not run the gates

### Community 133 - "NewHub"
Cohesion: 0.40
Nodes (6): NewHub(), closed(), TestHubDeliversChallenges(), TestHubLatestWins(), TestHubNudgesEveryStream(), TestHubReplacesKicksAndCloses()

### Community 134 - "exprs"
Cohesion: 0.07
Nodes (14): Kernel, build(), conn(), exprs(), ifname(), intervalAddrElems(), TestExprs(), Chain (+6 more)

### Community 139 - "entry"
Cohesion: 0.14
Nodes (4): entry, NewNet(), Refusal, usageError

### Community 144 - "rig"
Cohesion: 0.21
Nodes (3): code(), faultyDB, rig

### Community 145 - ".settings"
Cohesion: 0.25
Nodes (8): Container-mode agent, meshCIDR(), CheckServerDomains(), TestCheckServerDomains(), checkDNS(), DNSName(), Domains(), Zone()

### Community 147 - "validate.go"
Cohesion: 0.17
Nodes (18): Arg(), DataDir(), fail(), Hostname(), isLoopbackHost(), Key32(), LocalToken(), mask() (+10 more)

### Community 148 - "meshctl"
Cohesion: 0.29
Nodes (7): Building, Contents, Documentation, How it fits together, meshctl, Quick start, Status

### Community 151 - "net/http.Handler"
Cohesion: 0.14
Nodes (15): Deps, New(), NewAdmin(), newAPI(), distHarness(), TestDownloadsServeOnlyAllowlistedNames(), TestInstallPS1PinsTheChecksum(), TestInstallScriptFailsWithoutChecksums() (+7 more)

### Community 158 - "copy"
Cohesion: 0.70
Nodes (4): add(), copy(), done(), select()

## Knowledge Gaps
- **2 isolated node(s):** `github.com/hafio/vpn-mesh-utility`, `NO_COLOR`
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 428 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **20 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `17. Amendments` connect `ui` to `Slot`, `userspace`, `meshctl — Design Spec`, `state_test.go`, `samples_test.go`, `env`, `.Segmentation`, `validate.go`, `RenderSample`?**
  _High betweenness centrality (0.028) - this node is a cross-community bridge._
- **Are the 315 inferred relationships involving `Agent (`internal/agent/...`)` (e.g. with `.SetFail()` and `TestCleanHostname()`) actually correct?**
  _`Agent (`internal/agent/...`)` has 315 INFERRED edges - model-reasoned connections that need verification._
- **What connects `github.com/hafio/vpn-mesh-utility`, `NO_COLOR` to the rest of the system?**
  _2 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `ui/ui_test.go` be split into smaller, more focused modules?**
  _Cohesion score 0.07692059809229183 - nodes in this community are weakly interconnected._
- **Why does `meshctl — Design Spec` connect `meshctl — Design Spec` to `ui`, `README.md`, `6. Control plane`, `8. Server`, `7. Agent`?**
  _High betweenness centrality (0.027) - this node is a cross-community bridge._
- **Should `WGKey` be split into smaller, more focused modules?**
  _Cohesion score 0.09877551020408164 - nodes in this community are weakly interconnected._
- **Why does `ui` connect `ui` to `ui/ui_test.go`, `UI`, `NodeInfo`, `Security`, `errorf`, `time.Time`, `Operations`?**
  _High betweenness centrality (0.017) - this node is a cross-community bridge._