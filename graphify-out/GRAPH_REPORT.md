# Graph Report - vpn-mesh-utility  (2026-11-30)

## Corpus Check
- 360 files · ~444,621 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 22 file(s) not represented in the graph (top: .tmpl 16, (none) 5, .service 1)

## Summary
- 4267 nodes · 21627 edges · 142 communities (117 shown, 25 thin omitted)
- Extraction: 86% EXTRACTED · 14% INFERRED · 0% AMBIGUOUS · INFERRED: 3066 edges (avg confidence: 0.88)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `1030c6f6`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- ui/ui_test.go
- WGKey
- start.go
- Schedule
- htmx.min.js
- validate_test.go
- meshctl — Design Spec
- AddrRange
- dev.sh
- dev.ps1
- fakeServer
- deploy_test.go
- relay_test.go
- github.com/hafio/vpn-mesh-utility
- ui
- netlinkPolicy
- api
- Net
- Join
- Dir
- Agent (`internal/agent/...`)
- listener
- net/netip.Prefix
- Net
- action
- meshctl/docs_test.go
- Host
- Snapshot
- otherNet
- Command reference
- Operations
- harness
- runner
- `internal/server/ui`
- Service
- agent/agent_test.go
- Agent (`internal/agent/...`)
- `internal/server/auth`
- testing.T
- Policy
- .exec
- `internal/server/store`
- key
- netlinkNet
- archtest.go
- planner_test.go
- Node
- env
- lab
- .query
- Input
- serveRuntime
- LocalStatus
- tunnel
- RenderSample
- `deploy`
- Client
- MeshChange
- Session
- meshDNS
- Of
- Sync
- .Apply
- Extending the code
- net/netip.Addr
- PolicyRule
- UI
- `internal/server/api`
- time.Time
- Security
- fetchwintun/main_test.go
- embed.go
- rulesFor
- .Login
- Hub
- Containers
- Sync
- kernel
- NodeInfo
- resolved
- Node
- Agent protocol
- ReachResult
- policyForm
- otherPolicy
- DNS
- File
- 7. Agent
- .BeginEnrollment
- Bypass
- .queryRow
- NodeConfig
- userspace
- wgdev
- Mesh
- Runtime
- meshctl/main.go
- ConfigKey
- service_windows_test.go
- log/slog.Logger
- Service
- Version
- errorf
- samples_test.go
- TestDefaultSocket
- Agent service (systemd)
- Key
- flag.FlagSet
- Name
- net/netip.AddrPort
- 6. Control plane
- 8. Server
- service_windows.go
- Segmentation
- forms.js
- `internal/server` and `internal/server/export`
- Overlaps
- ExitRouter
- context.Context
- TestMain
- Deps
- AdminError
- Slot
- exprs
- NewKernel
- .add
- Refusal
- usageError
- AliveRequest
- rig
- Error
- New
- meshctl
- DNSRecord
- copy

## God Nodes (most connected - your core abstractions)
1. `Agent (`internal/agent/...`)` - 312 edges
2. `ui` - 110 edges
3. ``internal/server/api`` - 100 edges
4. `ServerConfig()` - 90 edges
5. `Session` - 85 edges
6. `Slot` - 82 edges
7. `newHarness()` - 74 edges
8. `env` - 73 edges
9. `api` - 61 edges
10. `NodeConfig` - 57 edges

## Surprising Connections (you probably didn't know these)
- `Determinism and goldens` --references--> `TestHashIsPinned()`  [INFERRED]
  CLAUDE.md → internal/proto/config_test.go
- `2. Enroll the hub nodes` --references--> `ui`  [INFERRED]
  docs/operations.md → internal/server/ui/pages.go
- `Several meshes on one host` --references--> `TestTwoMeshes()`  [INFERRED]
  docs/security.md → test/e2e/meshes_test.go
- `A node's agent as a Swarm service` --references--> `checkStackSample()`  [INFERRED]
  docs/security.md → deploy/samples_test.go
- `The host firewall` --references--> `TestForwardingPolicies()`  [INFERRED]
  docs/security.md → internal/agent/firewall/firewall_test.go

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
- 3-file cycle: `internal/agent/agentfake/agentfake.go -> internal/agent/containers/net_linux.go -> internal/agent/routes/routes_test.go -> internal/agent/agentfake/agentfake.go`
- 3-file cycle: `internal/agent/agentfake/agentfake.go -> internal/agent/containers/net_linux_test.go -> internal/agent/routes/routes_test.go -> internal/agent/agentfake/agentfake.go`
- 3-file cycle: `internal/agent/agentfake/agentfake.go -> internal/agent/exitmode/policy_linux.go -> internal/agent/routes/routes_test.go -> internal/agent/agentfake/agentfake.go`
- 3-file cycle: `internal/agent/agentfake/agentfake.go -> internal/agent/exitmode/policy_linux_test.go -> internal/agent/routes/routes_test.go -> internal/agent/agentfake/agentfake.go`
- 3-file cycle: `internal/agent/agentfake/agentfake.go -> internal/agent/wg/userspace_windows.go -> internal/agent/routes/routes_test.go -> internal/agent/agentfake/agentfake.go`

## Communities (142 total, 25 thin omitted)

### Community 0 - "ui/ui_test.go"
Cohesion: 0.08
Nodes (27): Refusal, entry, StepError, Error, linkDNS, DNSRecord, FirewallRule, Node (+19 more)

### Community 1 - "WGKey"
Cohesion: 0.12
Nodes (43): rig, TestProxyLoopAppliesAgain(), TestRunNeedsTheDataDirToItself(), NewHost(), NewRoutes(), IsStepError(), New(), failed() (+35 more)

### Community 2 - "start.go"
Cohesion: 0.20
Nodes (23): checkMachineIDFile(), machineIDFlag(), setupAgentRun(), newLogger(), parsePrefixes(), wantArgs(), setupExport(), checkControl() (+15 more)

### Community 3 - "Schedule"
Cohesion: 0.13
Nodes (12): The mesh firewall, Schedule, Clock(), Window, Schedule(), TestSchedule(), TestWindowHolds(), TimeZone() (+4 more)

### Community 4 - "htmx.min.js"
Cohesion: 0.08
Nodes (103): A(), Ae(), an(), at(), B(), Be(), bn(), bt() (+95 more)

### Community 5 - "validate_test.go"
Cohesion: 0.11
Nodes (31): `internal/validate`, TestTimestamp(), TestTimeZone(), Timestamp(), TestServiceEntry(), Arg(), FuzzArg(), FuzzName() (+23 more)

### Community 6 - "meshctl — Design Spec"
Cohesion: 0.11
Nodes (18): 10. Requirements, 11. CLI reference, 12. Deployment, 13. Build, 14. Swarm notes (informational, not managed by meshctl), 15. Milestones, 16. Open questions, 1. Problem (+10 more)

### Community 7 - "AddrRange"
Cohesion: 0.06
Nodes (36): addrs(), addrText(), contains(), merged(), ofFamily(), portText(), services(), Service (+28 more)

### Community 8 - "dev.sh"
Cohesion: 0.14
Nodes (31): finish(), has_linux_docker(), log_init(), logline(), main(), NO_COLOR, dev.sh script, build_image() (+23 more)

### Community 9 - "dev.ps1"
Cohesion: 0.15
Nodes (34): Get-HostArch(), Get-HostOs(), Get-Log(), Get-Now(), Get-Text(), Invoke-TrivyImage(), Build-Image(), Build-One() (+26 more)

### Community 10 - "fakeServer"
Cohesion: 0.12
Nodes (10): fakeServer, signed(), StatusReport, validStatus(), NamesRequest, Definitive(), SignRefusal(), ConfigEvent (+2 more)

### Community 11 - "deploy_test.go"
Cohesion: 0.28
Nodes (15): checkPosture(), controlEnv(), keys(), mustRead(), runScript(), sameSet(), service(), startHealth() (+7 more)

### Community 12 - "relay_test.go"
Cohesion: 0.17
Nodes (27): NewClient(), dropAll(), TestClientApply(), TestClientCarriesDatagrams(), TestClientDialsAgainAfterALoss(), TestClientWaitsBeforeDiallingAgain(), clientTLS(), addrOf() (+19 more)

### Community 14 - "ui"
Cohesion: 0.07
Nodes (18): 17. Amendments, TestCookieAndCSRF(), ClearCookie(), CookieValue(), Session, SetCookie(), group(), atoi() (+10 more)

### Community 15 - "netlinkPolicy"
Cohesion: 0.18
Nodes (9): Family, netlinkPolicy, dump(), family(), owned(), TestKernelShapes(), TestOwnsOnlyItsPriorities(), toRoute() (+1 more)

### Community 16 - "api"
Cohesion: 0.10
Nodes (15): api, decode(), reply(), Signed, hostFamilies(), decodeJSON(), readBody(), writeJSON() (+7 more)

### Community 17 - "Net"
Cohesion: 0.16
Nodes (6): ensureAddr(), Net, Remove(), syncDropped(), syncProxies(), syncRules()

### Community 18 - "Join"
Cohesion: 0.06
Nodes (44): source, hostname(), meshKey(), Run(), TestCleanHostname(), TestJoin(), TestJoinValidatesBeforeCallingTheServer(), TestMeshAddresses() (+36 more)

### Community 19 - "Dir"
Cohesion: 0.06
Nodes (20): `internal/fsutil`, open(), renameRetrying(), syncDir(), TestRenameRetrying(), TestTransientRename(), TestWriteAtomicReplacesAFileThatIsOpen(), TestWriteAtomicReplacesAndLeavesNoTempFiles() (+12 more)

### Community 20 - "Agent (`internal/agent/...`)"
Cohesion: 0.18
Nodes (31): fakeRunner, atLeast(), appliedHost(), encodeCalls(), freshHost(), golden(), newFirewall(), policyInfo() (+23 more)

### Community 21 - "listener"
Cohesion: 0.15
Nodes (10): watchdog, certificate(), fits(), readFrame(), readHello(), TestCertificate(), TestHello(), listener (+2 more)

### Community 22 - "net/netip.Prefix"
Cohesion: 0.09
Nodes (23): Routes, index(), NewTable(), route(), compare(), Table, Sync(), NewTable() (+15 more)

### Community 23 - "Net"
Cohesion: 0.16
Nodes (3): hole, Net, Rule

### Community 24 - "action"
Cohesion: 0.15
Nodes (21): socketFlags(), dnsLine(), setupDNS(), printExit(), setupExit(), checkAgent(), setupHealthAgent(), setupLogs() (+13 more)

### Community 25 - "meshctl/docs_test.go"
Cohesion: 0.24
Nodes (13): flagName(), cell(), envDoc(), renderCommands(), sentence(), startFlag(), TestCommandsDoc(), TestContainersDocNamesRealVariables() (+5 more)

### Community 26 - "Host"
Cohesion: 0.15
Nodes (4): link, blockingHost, exitHost, Host

### Community 27 - "Snapshot"
Cohesion: 0.11
Nodes (23): `internal/server/versions`, snapNode(), Compare(), describeDNS(), describeSegmentation(), fields(), fingerprint(), Diff (+15 more)

### Community 29 - "Command reference"
Cohesion: 0.05
Nodes (42): Command reference, Contents, meshctl agent join, meshctl agent reset, meshctl agent run, meshctl control, meshctl dns, meshctl exit (+34 more)

### Community 30 - "Operations"
Cohesion: 0.11
Nodes (18): 10. Backups, 11. When the control plane is down, 12. Troubleshooting, 13. Upgrading, 1. Run the control plane (Dokploy), 2. Enroll the hub nodes, 3. Swarm over the mesh, 4. Spokes and exits (+10 more)

### Community 31 - "harness"
Cohesion: 0.08
Nodes (9): countingDB, harness, segDoc, PolicyZone(), policyNames(), secretHash(), SegGroup, Segmentation (+1 more)

### Community 32 - "runner"
Cohesion: 0.07
Nodes (14): pendingApply, runner, safeApply, dialing, Engine, Result, kick(), oneLine() (+6 more)

### Community 33 - "`internal/server/ui`"
Cohesion: 0.06
Nodes (73): TestLogsCommand(), Add a web UI page, The web UI's pages (internal/server/ui), `internal/server/ui`, TestDNS(), serve(), shortDir(), TestClientExplainsAMissingAgent() (+65 more)

### Community 34 - "Service"
Cohesion: 0.13
Nodes (10): Registrar, resolver, Service, Start, stop and remove an agent, New(), NewRegistrar(), NewRegistrar(), NewRegistrar() (+2 more)

### Community 35 - "agent/agent_test.go"
Cohesion: 0.11
Nodes (65): rig, enroll(), enrollAs(), eventually(), freePort(), joinedTo(), newDir(), newFakeServer() (+57 more)

### Community 36 - "Agent (`internal/agent/...`)"
Cohesion: 0.04
Nodes (70): Agent (`internal/agent/...`), TestOneLine(), TestReportKeepsToTheServersLimits(), TestRestartNeedsAConfig(), pfx(), TestConfigureHasKernelSemantics(), TestKernelHoldsOneTable(), TestLinksAddressesAndFailures() (+62 more)

### Community 37 - "`internal/server/auth`"
Cohesion: 0.10
Nodes (34): rig, Contents, `internal/server/auth`, `internal/tools/vulnjudge`, Test catalogue, New(), newRig(), TestAccountChangesEndSessions() (+26 more)

### Community 38 - "testing.T"
Cohesion: 0.07
Nodes (67): TestAgentRunRuntimeSocket(), enroll(), passwords(), runWith(), shortDir(), startAdmin(), TestAgentJoinTakesTheTokenFromTheEnvironment(), TestAgentLog() (+59 more)

### Community 39 - "Policy"
Cohesion: 0.13
Nodes (27): NewPolicy(), NewPolicy(), NewPolicy(), TestBuildBatch(), TestKernelNeedsPrivilege(), Compile(), compile(), dualPolicy() (+19 more)

### Community 40 - ".exec"
Cohesion: 0.07
Nodes (8): newUUID(), mustAffect(), boolInt(), classify(), nullStr(), changed(), Session, StatusUpdate

### Community 41 - "`internal/server/store`"
Cohesion: 0.06
Nodes (72): `internal/server/store`, Open(), TestOpenValidatesThePath(), TestReconcilerVersionsOnlyRealChanges(), TestKeyHistory(), TestRestoreKeepsWhatTheNodeBrought(), addMesh(), TestMeshes() (+64 more)

### Community 42 - "key"
Cohesion: 0.19
Nodes (17): getAnswer(), pfxs(), TestParseUAPI(), uapiChange(), Desired(), Diff(), Change, samePrefixes() (+9 more)

### Community 43 - "netlinkNet"
Cohesion: 0.10
Nodes (13): netlinkNet, blackhole(), dropRoute(), dump(), family(), prefixOf(), proxy(), TestKernelShapes() (+5 more)

### Community 44 - "archtest.go"
Cohesion: 0.08
Nodes (34): Rule, Violation, Determinism and goldens, graphify, Packages, and which way they may import, Security invariants, Style, What this repo is (+26 more)

### Community 45 - "planner_test.go"
Cohesion: 0.15
Nodes (37): Add a topology rule, `internal/server/planner`, TestCheckRequested(), TestRangeFor(), encode(), firstDiff(), hasProblem(), mustCompute() (+29 more)

### Community 46 - "Node"
Cohesion: 0.16
Nodes (10): checkUsable(), ContainerNetwork(), endpoints(), sortPeers(), sortPrefixes(), fam, Node, plan (+2 more)

### Community 47 - "env"
Cohesion: 0.22
Nodes (23): JoinOptions, dataHelp(), dirMesh(), givenDir(), installedDir(), joinedAt(), joinFlags(), meshDir() (+15 more)

### Community 49 - "lab"
Cohesion: 0.08
Nodes (22): 5. Day to day, Coverage, End to end -- `test/e2e`, host, lab, stream, TestContainerNetworks(), TestDualStack() (+14 more)

### Community 50 - ".query"
Cohesion: 0.13
Nodes (5): ContainerName, User, scanUser(), AuditEntry, scanner

### Community 51 - "Input"
Cohesion: 0.13
Nodes (23): PlanError, containerNetwork(), Check(), checkContainers(), checkContainers6(), checkDNS(), checkNode6(), sortedByID() (+15 more)

### Community 52 - "serveRuntime"
Cohesion: 0.20
Nodes (14): TestOpenRuntime(), Detect(), New(), Sockets(), inspectOf(), serveRuntime(), serveRuntimeOn(), TestDetect() (+6 more)

### Community 53 - "LocalStatus"
Cohesion: 0.10
Nodes (20): Client, Logs, Handler(), logs(), refusal(), laptop(), PrefsRequest, PrefsResponse (+12 more)

### Community 54 - "tunnel"
Cohesion: 0.17
Nodes (6): syncBuffer, dial(), Client, Route, tunnel, syncBuffer

### Community 55 - "RenderSample"
Cohesion: 0.28
Nodes (9): SampleParams, Sample, NodeSamples(), TestSampleImage(), RenderSample(), stackSuffix(), view, SemVer() (+1 more)

### Community 56 - "`deploy`"
Cohesion: 0.27
Nodes (15): TestInstallChangesOnlyTheMarkers(), TestInstallGolden(), TestInstallParses(), TestInstallPS1Parses(), TestInstallRefusesHostileValues(), testParams(), TestPS1ScriptsCheckTheirVariables(), TestPS1ScriptsKeepToTheirBlock() (+7 more)

### Community 57 - "Client"
Cohesion: 0.12
Nodes (10): Session, apiError(), clip(), Client, StatusResponse, NamesResponse, HelloRequest, HelloResponse (+2 more)

### Community 58 - "MeshChange"
Cohesion: 0.22
Nodes (9): MeshChange, meshChange(), movePolicy(), place(), refKind(), rename(), saveAt(), setSegmentation() (+1 more)

### Community 59 - "Session"
Cohesion: 0.05
Nodes (85): Options, ticketServer, `internal/proto`, Join(), New(), newClient(), TestConfigHonoursTheETag(), TestErrorsCarryTheCode() (+77 more)

### Community 60 - "meshDNS"
Cohesion: 0.18
Nodes (23): same(), answerOf(), ask(), meshDNS(), newRegistrar(), query(), TestNewZoneRejects(), TestSameRegistration() (+15 more)

### Community 61 - "Of"
Cohesion: 0.19
Nodes (9): fakeRuntime, newFakeRuntime(), Container, Of(), TestOf(), TestOfCapsTheNames(), TestOfSwarmWithoutAStack(), TestOfWithIPv6() (+1 more)

### Community 62 - "Sync"
Cohesion: 0.14
Nodes (32): Sysctls, NewNet(), TestTeardownFakes(), TestForHostWithoutIPv6(), Gateway(), Guard(), Owned(), parse() (+24 more)

### Community 63 - ".Apply"
Cohesion: 0.14
Nodes (12): Rechecker, Add an apply step, applied, Firewall, policy, Runner, exitPolicy(), normalize() (+4 more)

### Community 64 - "Extending the code"
Cohesion: 0.26
Nodes (11): Route, route, Add a command, Add a database migration, Add a validator, Add an agent API route, Extending the code, AdminRoutes() (+3 more)

### Community 65 - "net/netip.Addr"
Cohesion: 0.08
Nodes (27): network, hostAddrs, nameTable, zone, Config and events, TestIsPublic(), gateway(), host() (+19 more)

### Community 66 - "PolicyRule"
Cohesion: 0.33
Nodes (5): Matrix, MatrixCell, SegmentView, ZoneView, PolicyRule

### Community 67 - "UI"
Cohesion: 0.14
Nodes (12): asset(), hostOf(), oldest(), validOrNot(), ago(), bytesize(), prefsFlash(), LocalToken() (+4 more)

### Community 68 - "`internal/server/api`"
Cohesion: 0.06
Nodes (109): brokenStream, `internal/server/api`, ErrorBody, TestSignedRefusals(), cli(), ErrorMessage(), adminCall(), TestAdminAddIssuesAToken() (+101 more)

### Community 69 - "time.Time"
Cohesion: 0.10
Nodes (14): replayCache, failures, hitWindow, Lockout, LockoutError, sgt(), CanonicalRequest(), DB (+6 more)

### Community 70 - "Security"
Cohesion: 0.12
Nodes (17): TestSamplesRefuseHostileValues(), A node's agent as a Swarm service, A node's container on the host network (the NAS), Changes a node asks for, Container-mode agent, Contents, DNS, Interfaces the agent did not create (+9 more)

### Community 71 - "fetchwintun/main_test.go"
Cohesion: 0.13
Nodes (20): `internal/tools/fetchwintun`, NewUserspace(), Ensure(), Pin, install(), Sum(), TestEnsureWithoutABundle(), TestInstall() (+12 more)

### Community 72 - "embed.go"
Cohesion: 0.41
Nodes (10): ComposeControl(), InstallParams, RenderInstall(), RenderInstallPS1(), renderPS1(), RenderReinstall(), RenderReinstallPS1(), renderShell() (+2 more)

### Community 73 - "rulesFor"
Cohesion: 0.17
Nodes (19): nrpt, nrptRule, desired(), domainName(), TestZoneFollowsTheConfig(), fromRules(), keyPart(), nrptKey() (+11 more)

### Community 74 - ".Login"
Cohesion: 0.21
Nodes (11): Access, Params, Pending, insertUser(), CheckPassword(), DefaultParams(), HashPassword(), TestHashUsesTheSpecParameters() (+3 more)

### Community 76 - "Containers"
Cohesion: 0.12
Nodes (16): docWithSamples(), TestContainersDocSamples(), 1. The mesh network, once per host, 2. The agent, 3. A service on the mesh, 4. Docker Desktop on Windows, A client node on the host network, A host-mode node's containers (+8 more)

### Community 77 - "Sync"
Cohesion: 0.10
Nodes (19): Policy, mutate(), Desired(), Policy, Route, Rule, Holder(), Sync() (+11 more)

### Community 78 - "kernel"
Cohesion: 0.16
Nodes (6): Status, One image, two modes, TestCreateLinkNeedsPrivilege(), lookup(), kernel, links

### Community 79 - "NodeInfo"
Cohesion: 0.15
Nodes (13): NodeDetail, NodeList, PhoneProfile, statusDetail, addresses(), heard(), Rollback, ContainerNetwork (+5 more)

### Community 80 - "resolved"
Cohesion: 0.20
Nodes (8): Domain, fakeRegistrar, linkDomain, Registration, resolved, classify(), foreignNetns(), TestClassifyBusErrors()

### Community 81 - "Node"
Cohesion: 0.09
Nodes (30): NodeAddRequest, segLiteral, blockOf(), containerSubnet(), defaultMTU(), inRange(), moveMeshIP(), segLiterals() (+22 more)

### Community 82 - "Agent protocol"
Cohesion: 0.15
Nodes (13): Agent protocol, Apply (agent), Container names, Contents, Errors, Join, Local API, Mesh view (+5 more)

### Community 83 - "ReachResult"
Cohesion: 0.50
Nodes (4): ReachResult, matrixCell, matrixRow, reachView

### Community 84 - "policyForm"
Cohesion: 0.08
Nodes (23): anyText(), listOf(), listText(), meshChanged(), objectRows(), readPolicyForm(), readZoneForm(), ruleRows() (+15 more)

### Community 85 - "otherPolicy"
Cohesion: 0.14
Nodes (4): IPv6Host, otherPolicy, Sysctl, V6Support

### Community 86 - "DNS"
Cohesion: 0.09
Nodes (15): nameServer, DNSEntry, NameEntry, NameSet, DNS, DNS, Want, MeshName (+7 more)

### Community 87 - "File"
Cohesion: 0.16
Nodes (10): agentLog(), main(), ttyPassword(), OpenFile(), TestFileRotates(), lockFile(), unlockFile(), lockFile() (+2 more)

### Community 90 - "7. Agent"
Cohesion: 0.25
Nodes (8): 7.1 WireGuard backend, 7.2 Routes, 7.3 Exit switching (spokes), 7.4 DNS, 7.5 Firewall rendering, 7.6 Local UI, 7.7 Platform packaging, 7. Agent

### Community 93 - ".BeginEnrollment"
Cohesion: 0.24
Nodes (6): Config, DB, Sealer, aad(), newTOTPKey(), TestNewTOTPKeyRebuildsAStoredSecret()

### Community 95 - ".queryRow"
Cohesion: 0.11
Nodes (4): HashToken(), NewToken(), Machine, Refusal

### Community 96 - "NodeConfig"
Cohesion: 0.21
Nodes (7): deliver(), deliverAddr(), lookup(), TestRelayFailover(), withDown(), Interface, NodeConfig

### Community 98 - "userspace"
Cohesion: 0.10
Nodes (6): NewUserspace(), defaultInterface(), exitRoutes(), unspecified(), Link, userspace

### Community 99 - "wgdev"
Cohesion: 0.24
Nodes (3): TestUAPISetGolden(), UAPISet(), wgdev

### Community 100 - "Mesh"
Cohesion: 0.15
Nodes (12): AdminClient, MeshAddRequest, MeshInfo, MeshList, MeshUpdate, SoleMesh(), meshInfo(), meshPath() (+4 more)

### Community 101 - "Runtime"
Cohesion: 0.31
Nodes (3): clip(), meshFilter(), Runtime

### Community 102 - "meshctl/main.go"
Cohesion: 0.18
Nodes (20): agentCommands(), argSynopsis(), commands(), newFlags(), parseArgs(), parseFlags(), printFlags(), setupVersion() (+12 more)

### Community 103 - "ConfigKey"
Cohesion: 0.35
Nodes (11): sign(), TestAnswersMustBeSigned(), TestMeshIsCheckedBeforeUse(), TestMeshView(), TestCachesAreCheckedWithThePinnedKey(), TestConfigCacheKeepsThePrevious(), TestMeshCache(), SignBody() (+3 more)

### Community 104 - "service_windows_test.go"
Cohesion: 0.24
Nodes (6): Name(), TestNoWindowsServiceHere(), executes(), TestHandlerReportsAFailedRun(), TestHandlerStopsTheAgent(), TestNotAService()

### Community 105 - "log/slog.Logger"
Cohesion: 0.10
Nodes (12): Failover, hubMove, hubState, Reconciler, waitApplied(), Exec, logger(), NewUserspace() (+4 more)

### Community 106 - "Service"
Cohesion: 0.15
Nodes (9): resetTOTP(), fullExpiry(), Service, keepAdmin(), load(), session(), hashCookie(), newSecret() (+1 more)

### Community 108 - "errorf"
Cohesion: 0.07
Nodes (37): Actor, apiError, Change, MeshSetRequest, meshSpace, Nodes, PhoneRequest, Result (+29 more)

### Community 109 - "samples_test.go"
Cohesion: 0.23
Nodes (15): block, parseSample(), TestNodeSamples(), TestWindowsSamples(), checkComposeSample(), checkKubeSample(), checkRunSample(), checkStackSample() (+7 more)

### Community 110 - "TestDefaultSocket"
Cohesion: 0.36
Nodes (8): TestDefaultSocket(), listenPipe(), pipeName(), servePipe(), TestPipeIsForAdministratorsOnly(), TestStatusOverAPipe(), waitPipe(), PipePath()

### Community 111 - "Agent service (systemd)"
Cohesion: 0.33
Nodes (7): hereDoc(), TestInstallDataDropIn(), TestInstallDataRecord(), TestUnitPosture(), SystemdUnit(), Agent service (systemd), DataDir()

### Community 112 - "Key"
Cohesion: 0.17
Nodes (13): peer(), AddrPort(), TestAddrPort(), hexKey(), ParseUAPI(), hexOf(), TestParseUAPIRejectsMalformedValues(), uapiInt() (+5 more)

### Community 113 - "flag.FlagSet"
Cohesion: 0.16
Nodes (32): setupFirewallApply(), setupFirewallCheck(), setupFirewallShow(), setupIPv6(), printMesh(), setupMeshAdd(), setupMeshList(), setupMeshRemove() (+24 more)

### Community 114 - "Name"
Cohesion: 0.11
Nodes (40): RecordRequest, check(), ParseRole(), validateMeshNames(), checkGroups(), newNode(), validateSet(), meshCIDR() (+32 more)

### Community 115 - "net/netip.AddrPort"
Cohesion: 0.13
Nodes (15): bindBoth(), bindPair(), Listen(), dial(), isPipe(), Listen(), listenSocket(), Listen() (+7 more)

### Community 116 - "6. Control plane"
Cohesion: 0.40
Nodes (5): 6.1 Enrollment, 6.2 Request authentication, 6.3 Config sync, 6.4 Safe apply, 6. Control plane

### Community 117 - "8. Server"
Cohesion: 0.40
Nodes (5): 8.1 Storage, 8.2 Data model, 8.3 Web UI, 8.4 Authentication, 8. Server

### Community 120 - "forms.js"
Cohesion: 0.60
Nodes (5): holds(), update(), updateAll(), valueOf(), wanted()

### Community 121 - "`internal/server` and `internal/server/export`"
Cohesion: 0.06
Nodes (59): Deps, `internal/server` and `internal/server/export`, Document, NewNodes(), New(), NewAdmin(), newAPI(), newReplayCache() (+51 more)

### Community 124 - "context.Context"
Cohesion: 0.07
Nodes (19): IPv6Request, IPv6View, NodeSetRequest, ReachRequest, Firewall, Source, RunWindowsService(), AdminClient (+11 more)

### Community 127 - "Deps"
Cohesion: 0.15
Nodes (10): Deps, Deps, Firewall, MeshFirewall, Sysctls, Reset(), Host, SyncAddrs() (+2 more)

### Community 130 - "Slot"
Cohesion: 0.10
Nodes (16): Pipe(), TestPolicyHasKernelSemantics(), Priorities(), SlotOf(), TestSlotOf(), NewKernel(), NewKernel(), adapterPart() (+8 more)

### Community 134 - "exprs"
Cohesion: 0.05
Nodes (25): watchingFirewall, Contents, Dev script tasks, Developer guide, Goldens, Releases, Toolchain, Kernel (+17 more)

### Community 144 - "rig"
Cohesion: 0.12
Nodes (6): capped, rig, syncBuffer, Clock, faultyDB, rig

### Community 146 - "New"
Cohesion: 0.06
Nodes (29): CopyInfo, TestBytesize(), loadPages(), CopyLine(), Health(), SharesLine(), newPolicyForm(), tabsIn() (+21 more)

### Community 148 - "meshctl"
Cohesion: 0.29
Nodes (7): Building, Contents, Documentation, How it fits together, meshctl, Quick start, Status

### Community 158 - "copy"
Cohesion: 0.70
Nodes (4): add(), copy(), done(), select()

## Knowledge Gaps
- **2 isolated node(s):** `github.com/hafio/vpn-mesh-utility`, `NO_COLOR`
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 420 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **25 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Command reference` connect `Command reference` to `README.md`, `meshctl/docs_test.go`?**
  _High betweenness centrality (0.028) - this node is a cross-community bridge._
- **Are the 311 inferred relationships involving `Agent (`internal/agent/...`)` (e.g. with `.SetFail()` and `TestCleanHostname()`) actually correct?**
  _`Agent (`internal/agent/...`)` has 311 INFERRED edges - model-reasoned connections that need verification._
- **What connects `github.com/hafio/vpn-mesh-utility`, `NO_COLOR` to the rest of the system?**
  _2 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `ui/ui_test.go` be split into smaller, more focused modules?**
  _Cohesion score 0.07616970319048841 - nodes in this community are weakly interconnected._
- **Why does `TestCommandsDoc()` connect `meshctl/docs_test.go` to ``internal/server/ui``, `Command reference`, `testing.T`?**
  _High betweenness centrality (0.028) - this node is a cross-community bridge._
- **Should `WGKey` be split into smaller, more focused modules?**
  _Cohesion score 0.11627906976744186 - nodes in this community are weakly interconnected._
- **Why does `Containers` connect `Containers` to `README.md`, `samples_test.go`, `kernel`?**
  _High betweenness centrality (0.021) - this node is a cross-community bridge._