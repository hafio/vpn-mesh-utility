# Graph Report - vpn-mesh-utility  (2026-12-01)

## Corpus Check
- 361 files · ~447,860 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 27 file(s) not represented in the graph (top: .tmpl 16, (none) 5, .0 5)

## Summary
- 4282 nodes · 21615 edges · 159 communities (132 shown, 27 thin omitted)
- Extraction: 85% EXTRACTED · 15% INFERRED · 0% AMBIGUOUS · INFERRED: 3135 edges (avg confidence: 0.88)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `746e1558`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- ui/ui_test.go
- WGKey
- env
- Schedule
- htmx.min.js
- validate_test.go
- meshctl — Design Spec
- segResolver
- dev.sh
- dev.ps1
- fakeServer
- deploy_test.go
- relay_test.go
- github.com/hafio/vpn-mesh-utility
- ui
- serve
- api
- Net
- Join
- Dir
- Agent (`internal/agent/...`)
- listener
- net/netip.Prefix
- Net
- Node
- `internal/server/api`
- Host
- Snapshot
- Name
- Command reference
- Operations
- harness
- runner
- ui/ui_test.go
- Service
- agent/agent_test.go
- Agent (`internal/agent/...`)
- `internal/server/auth`
- testing.T
- Policy
- .exec
- `internal/server/store`
- Key
- netlinkNet
- Test catalogue
- planner_test.go
- AddrRange
- start.go
- lab
- .query
- .settings
- serveRuntime
- LocalStatus
- tunnel
- RenderSample
- Input
- Client
- MeshChange
- Session
- meshDNS
- Of
- Sync
- .Apply
- Run
- net/netip.Addr
- Deps
- UI
- newHarness
- otherNet
- Security
- fetchwintun/main_test.go
- embed.go
- rulesFor
- WriteAtomic
- Hub
- Containers
- Policy
- kernel
- netlinkPolicy
- resolved
- PublishNames
- Agent protocol
- Writer
- ruleRows
- Extending the code
- DNS
- io.Writer
- .Restore
- archtest.go
- 7. Agent
- exprs
- Runtime
- Bypass
- Segmentation
- Pinned
- Store
- userspace
- wgdev
- .readJSON
- Registration
- meshctl/main.go
- ConfigKey
- service_windows_test.go
- time.Duration
- Service
- nullInt
- errorf
- samples_test.go
- .IPv6
- Agent service (systemd)
- Table
- NodeInfo
- fail
- net/netip.AddrPort
- 6. Control plane
- 8. Server
- service_windows.go
- Diff
- forms.js
- `internal/server` and `internal/server/export`
- contents_test.go
- ExitRouter
- context.Context
- otherPolicy
- TestMain
- syncBuffer
- syncBuffer
- toRule
- Slot
- luidOf
- CLAUDE.md
- NewHub
- policy.Ruleset
- NewKernel
- source
- planner.Problem
- Error
- install
- ReachResult
- AliveRequest
- nodeRow
- rig
- objectRows
- adapterPart
- meshctl
- Refusal
- StepError
- TestPageGoldens
- newQR
- entry
- .Validate
- NewNet
- NewKernel
- copy
- StatusError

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
10. `NodeConfig` - 58 edges

## Surprising Connections (you probably didn't know these)
- `2. Enroll the hub nodes` --references--> `ui`  [INFERRED]
  docs/operations.md → internal/server/ui/pages.go
- `Determinism and goldens` --references--> `TestHashIsPinned()`  [INFERRED]
  CLAUDE.md → internal/proto/config_test.go
- `A node's agent as a Swarm service` --references--> `checkStackSample()`  [INFERRED]
  docs/security.md → deploy/samples_test.go
- `Add a validator` --references--> `mask()`  [INFERRED]
  docs/developer.md → internal/validate/validate.go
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

## Communities (159 total, 27 thin omitted)

### Community 0 - "ui/ui_test.go"
Cohesion: 0.08
Nodes (23): AdminError, linkDNS, DNSRecord, FirewallRule, Node, logsData, inspected, listed (+15 more)

### Community 1 - "WGKey"
Cohesion: 0.06
Nodes (63): TestProxyLoopAppliesAgain(), TestRunNeedsAnEnrollment(), TestRunNeedsTheDataDirToItself(), NewHost(), NewRoutes(), TestLinksAddressesAndFailures(), TestRoutesSysctlAndFirewall(), TestTeardownFakes() (+55 more)

### Community 2 - "env"
Cohesion: 0.14
Nodes (53): joinedAt(), sep(), setupAgentJoin(), setupAgentReset(), setupAgentRun(), socketFlags(), newLogger(), setupVersion() (+45 more)

### Community 3 - "Schedule"
Cohesion: 0.15
Nodes (11): The mesh firewall, PolicyRule, Schedule, Clock(), Window, Schedule(), TestSchedule(), TestWindowHolds() (+3 more)

### Community 4 - "htmx.min.js"
Cohesion: 0.08
Nodes (103): A(), Ae(), an(), at(), B(), Be(), bn(), bt() (+95 more)

### Community 5 - "validate_test.go"
Cohesion: 0.11
Nodes (31): `internal/validate`, TestTimestamp(), TestTimeZone(), Timestamp(), Arg(), POSIXPath(), FuzzArg(), FuzzName() (+23 more)

### Community 6 - "meshctl — Design Spec"
Cohesion: 0.11
Nodes (18): 10. Requirements, 11. CLI reference, 12. Deployment, 13. Build, 14. Swarm notes (informational, not managed by meshctl), 15. Milestones, 16. Open questions, 1. Problem (+10 more)

### Community 7 - "segResolver"
Cohesion: 0.25
Nodes (6): hosts(), parseSpans(), segResolver, SegZone, span, spans

### Community 8 - "dev.sh"
Cohesion: 0.14
Nodes (31): finish(), has_linux_docker(), log_init(), logline(), main(), NO_COLOR, dev.sh script, build_image() (+23 more)

### Community 9 - "dev.ps1"
Cohesion: 0.15
Nodes (34): Get-HostArch(), Get-HostOs(), Get-Log(), Get-Now(), Get-Text(), Invoke-TrivyImage(), Build-Image(), Build-One() (+26 more)

### Community 10 - "fakeServer"
Cohesion: 0.13
Nodes (8): fakeServer, newFakeServer(), ETag(), NamesRequest, Definitive(), ConfigEvent, MeshNode, MeshView

### Community 11 - "deploy_test.go"
Cohesion: 0.17
Nodes (30): checkPosture(), controlEnv(), keys(), mustRead(), runScript(), sameSet(), service(), startHealth() (+22 more)

### Community 12 - "relay_test.go"
Cohesion: 0.18
Nodes (25): NewClient(), dropAll(), TestClientApply(), TestClientCarriesDatagrams(), TestClientDialsAgainAfterALoss(), TestClientWaitsBeforeDiallingAgain(), clientTLS(), addrOf() (+17 more)

### Community 14 - "ui"
Cohesion: 0.06
Nodes (29): TestCookieAndCSRF(), ClearCookie(), CookieValue(), Session, SetCookie(), anyText(), listOf(), listText() (+21 more)

### Community 15 - "serve"
Cohesion: 0.18
Nodes (29): joinBody(), postJoin(), serve(), signed(), storeNode(), TestConfigAnswers304ForTheAppliedHash(), TestJoinEnrollsAndConsumesTheToken(), TestJoinRefusesAPhone() (+21 more)

### Community 16 - "api"
Cohesion: 0.10
Nodes (15): api, decode(), reply(), hostFamilies(), decodeJSON(), readBody(), writeJSON(), readSums() (+7 more)

### Community 17 - "Net"
Cohesion: 0.16
Nodes (5): ensureAddr(), Net, Rule, syncProxies(), syncRules()

### Community 18 - "Join"
Cohesion: 0.07
Nodes (35): hostname(), meshKey(), Reset(), Run(), TestCleanHostname(), TestJoin(), TestJoinValidatesBeforeCallingTheServer(), TestMeshAddresses() (+27 more)

### Community 19 - "Dir"
Cohesion: 0.18
Nodes (3): SignedBody, JoinRecord, Local

### Community 20 - "Agent (`internal/agent/...`)"
Cohesion: 0.19
Nodes (30): fakeRunner, appliedHost(), encodeCalls(), freshHost(), golden(), newFirewall(), policyInfo(), removable() (+22 more)

### Community 21 - "listener"
Cohesion: 0.15
Nodes (11): New(), certificate(), fits(), logger(), readFrame(), NewUserspace(), listener, Server (+3 more)

### Community 22 - "net/netip.Prefix"
Cohesion: 0.08
Nodes (28): network, Config and events, Routes, gateway(), host(), syncDropped(), index(), route() (+20 more)

### Community 24 - "Node"
Cohesion: 0.15
Nodes (11): checkUsable(), ContainerNetwork(), endpoints(), sortPeers(), sortPrefixes(), fam, Node, plan (+3 more)

### Community 25 - "`internal/server/api`"
Cohesion: 0.21
Nodes (23): cli(), ErrorMessage(), TestAdminKeepalive(), TestIPv6DNSRecords(), TestMeshAdmin(), TestMeshesStayApart(), TestNodesServiceInAMesh(), TestSetSettings() (+15 more)

### Community 26 - "Host"
Cohesion: 0.13
Nodes (4): link, exitHost, rig, Host

### Community 27 - "Snapshot"
Cohesion: 0.13
Nodes (20): `internal/server/versions`, restoredKeepalive(), snapNode(), Compare(), describeDNS(), describeSegmentation(), fields(), fingerprint() (+12 more)

### Community 28 - "Name"
Cohesion: 0.11
Nodes (17): addrText(), merged(), portText(), services(), Service, mergePorts(), mergeServices(), Ref() (+9 more)

### Community 29 - "Command reference"
Cohesion: 0.05
Nodes (42): Command reference, Contents, meshctl agent join, meshctl agent reset, meshctl agent run, meshctl control, meshctl dns, meshctl exit (+34 more)

### Community 30 - "Operations"
Cohesion: 0.11
Nodes (18): 10. Backups, 11. When the control plane is down, 12. Troubleshooting, 13. Upgrading, 1. Run the control plane (Dokploy), 2. Enroll the hub nodes, 3. Swarm over the mesh, 4. Spokes and exits (+10 more)

### Community 31 - "harness"
Cohesion: 0.12
Nodes (5): brokenStream, countingDB, harness, signedAs(), rig

### Community 32 - "runner"
Cohesion: 0.07
Nodes (16): pendingApply, runner, safeApply, statusDetail, dialing, Engine, Result, kick() (+8 more)

### Community 33 - "ui/ui_test.go"
Cohesion: 0.14
Nodes (35): `internal/server/ui`, TestFirewallPages(), TestNodeGroupsOnPages(), group(), TestAccessByGrant(), TestHomeWithoutMeshes(), TestMeshPages(), TestPhonePage() (+27 more)

### Community 34 - "Service"
Cohesion: 0.20
Nodes (5): resolver, Service, Start, stop and remove an agent, exchange(), serve()

### Community 35 - "agent/agent_test.go"
Cohesion: 0.10
Nodes (64): rig, enroll(), enrollAs(), eventually(), joinedTo(), newDir(), ranHere(), shortTemp() (+56 more)

### Community 36 - "Agent (`internal/agent/...`)"
Cohesion: 0.03
Nodes (146): Agent (`internal/agent/...`), freePort(), TestOneLine(), TestReportKeepsToTheServersLimits(), TestRestartNeedsAConfig(), pfx(), TestConfigureHasKernelSemantics(), TestDNS() (+138 more)

### Community 37 - "`internal/server/auth`"
Cohesion: 0.10
Nodes (38): Params, rig, `internal/server/auth`, New(), newRig(), TestAccountChangesEndSessions(), TestAccountManagementValidates(), TestAdminsAndGrants() (+30 more)

### Community 38 - "testing.T"
Cohesion: 0.08
Nodes (66): meshDir(), onlyMesh(), TestAgentRunRuntimeSocket(), enroll(), parseJoin(), parseMesh(), passwords(), runWith() (+58 more)

### Community 39 - "Policy"
Cohesion: 0.07
Nodes (45): `internal/proto`, NewPolicy(), NewPolicy(), NewPolicy(), TestBuildBatch(), TestKernelNeedsPrivilege(), Compile(), compile() (+37 more)

### Community 40 - ".exec"
Cohesion: 0.05
Nodes (13): newUUID(), mustAffect(), AgentSession, boolInt(), classify(), HashToken(), NewToken(), changed() (+5 more)

### Community 41 - "`internal/server/store`"
Cohesion: 0.13
Nodes (48): `internal/server/store`, TestKeyHistory(), TestRestoreKeepsWhatTheNodeBrought(), addMesh(), TestMeshes(), TestNodeIDsAreNeverReused(), TestRecordsStayInTheirMesh(), TestServerSettings() (+40 more)

### Community 42 - "Key"
Cohesion: 0.07
Nodes (38): peer(), AddrPort(), TestAddrPort(), intervalElems(), TestIntervalElems(), hexKey(), ParseUAPI(), getAnswer() (+30 more)

### Community 43 - "netlinkNet"
Cohesion: 0.13
Nodes (9): netlinkNet, blackhole(), dropRoute(), dump(), family(), prefixOf(), TestKernelShapes(), toRule() (+1 more)

### Community 44 - "Test catalogue"
Cohesion: 0.14
Nodes (22): Contents, `internal/archtest`, `internal/server/phone`, `internal/tools/vulnjudge`, Shared fixtures -- `internal/testfix`, Test catalogue, TestCheckerCatchesViolations(), TestModuleBoundaries() (+14 more)

### Community 45 - "planner_test.go"
Cohesion: 0.15
Nodes (39): Add a topology rule, `internal/server/planner`, deliver(), deliverAddr(), encode(), firstDiff(), hasProblem(), lookup() (+31 more)

### Community 46 - "AddrRange"
Cohesion: 0.12
Nodes (18): addrs(), contains(), ofFamily(), inRanges(), serves(), inRange(), AddrEntry(), AddrRange (+10 more)

### Community 47 - "start.go"
Cohesion: 0.14
Nodes (31): JoinOptions, checkMachineIDFile(), dataHelp(), dirMesh(), givenDir(), installedDir(), joinFlags(), machineIDFlag() (+23 more)

### Community 49 - "lab"
Cohesion: 0.08
Nodes (22): 5. Day to day, Coverage, End to end -- `test/e2e`, host, lab, stream, TestContainerNetworks(), TestDualStack() (+14 more)

### Community 50 - ".query"
Cohesion: 0.16
Nodes (3): ContainerName, scanAll(), AuditEntry

### Community 51 - ".settings"
Cohesion: 0.19
Nodes (10): RecordRequest, Container-mode agent, validateMeshNames(), meshCIDR(), CheckServerDomains(), TestCheckServerDomains(), checkDNS(), DNSName() (+2 more)

### Community 52 - "serveRuntime"
Cohesion: 0.20
Nodes (14): TestOpenRuntime(), Detect(), New(), Sockets(), inspectOf(), serveRuntime(), serveRuntimeOn(), TestDetect() (+6 more)

### Community 53 - "LocalStatus"
Cohesion: 0.07
Nodes (27): dnsLine(), printExit(), waitApplied(), ago(), bytesize(), printStatus(), Client, Logs (+19 more)

### Community 54 - "tunnel"
Cohesion: 0.24
Nodes (6): dial(), sendFrame(), writeFrame(), Client, Route, tunnel

### Community 55 - "RenderSample"
Cohesion: 0.18
Nodes (15): SampleParams, Sample, NodeSamples(), docWithSamples(), TestContainersDocSamples(), TestNodeSamples(), TestSampleImage(), TestSamplesRefuseHostileValues() (+7 more)

### Community 56 - "Input"
Cohesion: 0.10
Nodes (28): Matrix, MatrixCell, containerNetwork(), plannerNode(), activeAt(), zoneOf(), Check(), checkContainers() (+20 more)

### Community 57 - "Client"
Cohesion: 0.14
Nodes (7): Session, apiError(), clip(), Client, NamesResponse, ValidChallenge(), DroppedName

### Community 58 - "MeshChange"
Cohesion: 0.21
Nodes (9): MeshChange, meshChange(), movePolicy(), place(), refKind(), rename(), saveAt(), setSegmentation() (+1 more)

### Community 59 - "Session"
Cohesion: 0.09
Nodes (45): Options, ticketServer, Join(), New(), testSession(), TestUnreachableAndMalformedAnswers(), newTicketServer(), sessionClient() (+37 more)

### Community 60 - "meshDNS"
Cohesion: 0.20
Nodes (22): same(), answerOf(), ask(), meshDNS(), newRegistrar(), query(), TestNewZoneRejects(), TestServiceAnswersAndRegisters() (+14 more)

### Community 61 - "Of"
Cohesion: 0.17
Nodes (6): fakeRuntime, newFakeRuntime(), clip(), Ring, Container, ContainerName

### Community 62 - "Sync"
Cohesion: 0.14
Nodes (32): Sysctls, NewNet(), TestForHostWithoutIPv6(), Gateway(), Guard(), Owned(), parse(), Remove() (+24 more)

### Community 63 - ".Apply"
Cohesion: 0.17
Nodes (11): applied, Firewall, policy, Runner, atLeast(), exitPolicy(), normalize(), relayPolicy() (+3 more)

### Community 64 - "Run"
Cohesion: 0.13
Nodes (22): Deps, Route, route, Add an agent API route, NewNodes(), AdminRoutes(), describe(), New() (+14 more)

### Community 65 - "net/netip.Addr"
Cohesion: 0.07
Nodes (29): hostAddrs, nameTable, zone, TestIsPublic(), proxy(), parseServers(), serverList(), TestNRPTServers() (+21 more)

### Community 66 - "Deps"
Cohesion: 0.11
Nodes (13): Deps, Deps, DNS, Firewall, MeshFirewall, Rechecker, Sysctls, watchingFirewall (+5 more)

### Community 67 - "UI"
Cohesion: 0.08
Nodes (20): asset(), hostOf(), New(), oldest(), validOrNot(), ago(), bytesize(), loadPages() (+12 more)

### Community 68 - "newHarness"
Cohesion: 0.10
Nodes (46): apiError, `internal/server/api`, adminCall(), TestAdminAddIssuesAToken(), TestAdminAddRefusesBadInput(), TestAdminClientOverTheSocket(), TestAdminContainerMode(), TestAdminErrorCodes() (+38 more)

### Community 70 - "Security"
Cohesion: 0.14
Nodes (14): A node's agent as a Swarm service, Changes a node asks for, Contents, DNS, Interfaces the agent did not create, Keys and tokens, Security, Several meshes on one host (+6 more)

### Community 71 - "fetchwintun/main_test.go"
Cohesion: 0.24
Nodes (15): `internal/tools/fetchwintun`, Pin, Sum(), download(), extract(), fetch(), main(), run() (+7 more)

### Community 72 - "embed.go"
Cohesion: 0.41
Nodes (10): ComposeControl(), InstallParams, RenderInstall(), RenderInstallPS1(), renderPS1(), RenderReinstall(), RenderReinstallPS1(), renderShell() (+2 more)

### Community 73 - "rulesFor"
Cohesion: 0.22
Nodes (15): nrpt, nrptRule, desired(), domainName(), fromRules(), keyPart(), nrptKey(), ownedKey() (+7 more)

### Community 74 - "WriteAtomic"
Cohesion: 0.18
Nodes (9): `internal/fsutil`, renameRetrying(), syncDir(), TestRenameRetrying(), TestTransientRename(), TestWriteAtomicReplacesAFileThatIsOpen(), TestWriteAtomicReplacesAndLeavesNoTempFiles(), WriteAtomic() (+1 more)

### Community 75 - "Hub"
Cohesion: 0.15
Nodes (6): Change, Hub, Result, subscription, blockingHost, NewReconciler()

### Community 76 - "Containers"
Cohesion: 0.14
Nodes (14): 1. The mesh network, once per host, 2. The agent, 3. A service on the mesh, 4. Docker Desktop on Windows, A client node on the host network, A host-mode node's containers, Choosing how to run each node, Container mode (+6 more)

### Community 77 - "Policy"
Cohesion: 0.16
Nodes (5): Policy, mutate(), Policy, Route, Rule

### Community 78 - "kernel"
Cohesion: 0.18
Nodes (5): Status, One image, two modes, lookup(), kernel, links

### Community 79 - "netlinkPolicy"
Cohesion: 0.29
Nodes (5): Family, netlinkPolicy, dump(), family(), toRoute()

### Community 80 - "resolved"
Cohesion: 0.35
Nodes (4): linkDomain, resolved, classify(), foreignNetns()

### Community 81 - "PublishNames"
Cohesion: 0.16
Nodes (13): DNSEntry, NameEntry, NameSet, compareAddr(), containerAddr(), LoadNames(), notContainerAddr(), PublishNames() (+5 more)

### Community 82 - "Agent protocol"
Cohesion: 0.15
Nodes (13): Agent protocol, Apply (agent), Container names, Contents, Errors, Join, Local API, Mesh view (+5 more)

### Community 83 - "Writer"
Cohesion: 0.29
Nodes (3): New(), New(), Writer

### Community 84 - "ruleRows"
Cohesion: 0.22
Nodes (9): readZoneForm(), ruleRows(), policiesView, policyRow, ruleRow, zoneForm, zoneRow, zonesView (+1 more)

### Community 85 - "Extending the code"
Cohesion: 0.20
Nodes (10): Add a command, Add a database migration, Add a validator, Contents, Dev script tasks, Developer guide, Extending the code, Goldens (+2 more)

### Community 86 - "DNS"
Cohesion: 0.20
Nodes (4): nameServer, DNS, Want, MeshName

### Community 87 - "io.Writer"
Cohesion: 0.09
Nodes (21): CopyInfo, agentLog(), main(), printMesh(), printChange(), printEnrollment(), ttyPassword(), OpenFile() (+13 more)

### Community 88 - ".Restore"
Cohesion: 0.14
Nodes (15): TestMeshesAreApart(), DefaultPolicy(), joinList(), splitList(), TestRestoreOfASnapshotWithFirewallRules(), testSegmentation(), TestSegmentationRoundTrip(), TestSegmentationValidate() (+7 more)

### Community 89 - "archtest.go"
Cohesion: 0.33
Nodes (7): Rule, Violation, Check(), importsOf(), ModuleRoot(), under(), underAny()

### Community 90 - "7. Agent"
Cohesion: 0.25
Nodes (8): 7.1 WireGuard backend, 7.2 Routes, 7.3 Exit switching (spokes), 7.4 DNS, 7.5 Firewall rendering, 7.6 Local UI, 7.7 Platform packaging, 7. Agent

### Community 92 - "exprs"
Cohesion: 0.18
Nodes (7): build(), exprs(), ifname(), intervalAddrElems(), TestExprs(), nftBatch, nftOp

### Community 93 - "Runtime"
Cohesion: 0.31
Nodes (3): clip(), meshFilter(), Runtime

### Community 95 - "Segmentation"
Cohesion: 0.13
Nodes (9): segLiteral, segDoc, segLiterals(), plannerSegmentation(), PolicyZone(), policyNames(), Segmentation, SegGroup (+1 more)

### Community 96 - "Pinned"
Cohesion: 0.29
Nodes (3): bodyMessage(), Pinned, refusalMessage()

### Community 97 - "Store"
Cohesion: 0.29
Nodes (8): TestMigrationMakesMeshOne(), LegacySegmentation(), insertAt5(), openAt(), TestMigrationRenamesServerToHub(), TestMigrationTurnsRulesIntoPolicies(), Store, FirewallRule

### Community 98 - "userspace"
Cohesion: 0.10
Nodes (6): NewUserspace(), defaultInterface(), exitRoutes(), unspecified(), Link, userspace

### Community 100 - ".readJSON"
Cohesion: 0.22
Nodes (3): Host, Refused, Session

### Community 101 - "Registration"
Cohesion: 0.19
Nodes (8): Domain, fakeRegistrar, Registrar, Registration, TestServiceRevert(), NewRegistrar(), NewRegistrar(), NewRegistrar()

### Community 102 - "meshctl/main.go"
Cohesion: 0.13
Nodes (27): agentCommands(), argSynopsis(), commands(), flagName(), newFlags(), parseArgs(), parseFlags(), parsePrefixes() (+19 more)

### Community 103 - "ConfigKey"
Cohesion: 0.15
Nodes (22): signed(), TestDefaultSocket(), sign(), TestAnswersMustBeSigned(), TestCachesAreCheckedWithThePinnedKey(), TestConfigCacheKeepsThePrevious(), TestEnrollmentFileHasAFieldToALine(), TestEnrollmentRoundTrip() (+14 more)

### Community 104 - "service_windows_test.go"
Cohesion: 0.24
Nodes (6): Name(), TestNoWindowsServiceHere(), executes(), TestHandlerReportsAFailedRun(), TestHandlerStopsTheAgent(), TestNotAService()

### Community 105 - "time.Duration"
Cohesion: 0.12
Nodes (10): Failover, hubMove, hubState, hitWindow, Exec, TestJudgeHubs(), RateLimiter, NewRateLimiter() (+2 more)

### Community 106 - "Service"
Cohesion: 0.06
Nodes (33): replayCache, Access, Config, DB, failures, Lockout, LockoutError, Pending (+25 more)

### Community 107 - "nullInt"
Cohesion: 0.14
Nodes (5): ownKeepalive(), DNSRecord, nullInt(), nullStr(), Version

### Community 108 - "errorf"
Cohesion: 0.05
Nodes (66): Actor, Enrollment, IPv6Request, IPv6View, MeshInfo, MeshList, MeshSetRequest, meshSpace (+58 more)

### Community 109 - "samples_test.go"
Cohesion: 0.28
Nodes (13): block, parseSample(), checkComposeSample(), checkKubeSample(), checkRunSample(), checkStackSample(), dig(), docBlocks() (+5 more)

### Community 110 - ".IPv6"
Cohesion: 0.28
Nodes (3): IPv6Host, Sysctl, V6Support

### Community 111 - "Agent service (systemd)"
Cohesion: 0.33
Nodes (7): hereDoc(), TestInstallDataDropIn(), TestInstallDataRecord(), TestUnitPosture(), SystemdUnit(), Agent service (systemd), DataDir()

### Community 112 - "Table"
Cohesion: 0.36
Nodes (5): NewTable(), Table, Sync(), NewTable(), NewTable()

### Community 113 - "NodeInfo"
Cohesion: 0.20
Nodes (10): ContainerNetwork, NodeDetail, NodeInfo, NodeList, PhoneProfile, addresses(), heard(), keepaliveRow() (+2 more)

### Community 114 - "fail"
Cohesion: 0.15
Nodes (31): check(), ParseRole(), newNode(), validateSet(), settingInt(), ToSnapshot(), Endpoint6(), IP() (+23 more)

### Community 115 - "net/netip.AddrPort"
Cohesion: 0.16
Nodes (11): bindBoth(), bindPair(), Listen(), dial(), isPipe(), Listen(), listenSocket(), Listen() (+3 more)

### Community 116 - "6. Control plane"
Cohesion: 0.40
Nodes (5): 6.1 Enrollment, 6.2 Request authentication, 6.3 Config sync, 6.4 Safe apply, 6. Control plane

### Community 117 - "8. Server"
Cohesion: 0.40
Nodes (5): 8.1 Storage, 8.2 Data model, 8.3 Web UI, 8.4 Authentication, 8. Server

### Community 119 - "Diff"
Cohesion: 0.29
Nodes (6): versionData, versionRow, versionsData, Diff, FieldChange, NodeDiff

### Community 120 - "forms.js"
Cohesion: 0.60
Nodes (5): holds(), update(), updateAll(), valueOf(), wanted()

### Community 121 - "`internal/server` and `internal/server/export`"
Cohesion: 0.08
Nodes (45): watchdog, setupExport(), `internal/server` and `internal/server/export`, Document, readHello(), FromSnapshot(), Read(), ReadSegmentation() (+37 more)

### Community 122 - "contents_test.go"
Cohesion: 0.57
Nodes (6): docFiles(), heading(), slug(), TestDocsOpenWithContents(), TestWithContents(), withContents()

### Community 124 - "context.Context"
Cohesion: 0.06
Nodes (17): AdminClient, MeshAddRequest, NodeAddRequest, NodeSetRequest, ReachRequest, SegmentView, ZoneView, resetTOTP() (+9 more)

### Community 129 - "toRule"
Cohesion: 0.38
Nodes (3): SlotOf(), owned(), toRule()

### Community 130 - "Slot"
Cohesion: 0.13
Nodes (11): Pipe(), Priorities(), TestSlotOf(), NewKernel(), NewKernel(), adapterSlot(), SysctlKeys(), Slot (+3 more)

### Community 131 - "luidOf"
Cohesion: 0.53
Nodes (3): luidOf(), onLink(), winTable

### Community 132 - "CLAUDE.md"
Cohesion: 0.25
Nodes (7): Determinism and goldens, graphify, Packages, and which way they may import, Security invariants, Style, What this repo is, You do not run the gates

### Community 133 - "NewHub"
Cohesion: 0.40
Nodes (6): NewHub(), closed(), TestHubDeliversChallenges(), TestHubLatestWins(), TestHubNudgesEveryStream(), TestHubReplacesKicksAndCloses()

### Community 134 - "policy.Ruleset"
Cohesion: 0.11
Nodes (7): Kernel, conn(), Chain, Enforcer, Kernel, nftKernel, noKernel

### Community 136 - "source"
Cohesion: 0.50
Nodes (5): source, clean(), fromFile(), sources(), sources()

### Community 138 - "Error"
Cohesion: 0.14
Nodes (4): Error, NewNet(), Refusal, usageError

### Community 139 - "install"
Cohesion: 0.50
Nodes (3): NewUserspace(), Ensure(), install()

### Community 140 - "ReachResult"
Cohesion: 0.50
Nodes (4): ReachResult, matrixCell, matrixRow, reachView

### Community 142 - "nodeRow"
Cohesion: 0.40
Nodes (5): dashboardData, nodeForm, nodeRow, nodesData, peerAge

### Community 145 - "objectRows"
Cohesion: 0.50
Nodes (4): objectRows(), objectForm, objectRow, objectsView

### Community 148 - "meshctl"
Cohesion: 0.29
Nodes (7): Building, Contents, Documentation, How it fits together, meshctl, Quick start, Status

### Community 151 - "TestPageGoldens"
Cohesion: 0.15
Nodes (14): Add a web UI page, The web UI's pages (internal/server/ui), tabsIn(), dnsState(), newRenderer(), golden(), TestEveryPageRenders(), TestFavicon() (+6 more)

### Community 152 - "newQR"
Cohesion: 0.67
Nodes (3): newQR(), phoneData, qrCode

### Community 158 - "copy"
Cohesion: 0.70
Nodes (4): add(), copy(), done(), select()

## Knowledge Gaps
- **2 isolated node(s):** `github.com/hafio/vpn-mesh-utility`, `NO_COLOR`
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 425 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **27 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Hub` connect `Hub` to `Run`, `ui/ui_test.go`, `NewHub`, `errorf`, `tunnel`, `harness`?**
  _High betweenness centrality (0.018) - this node is a cross-community bridge._
- **Are the 311 inferred relationships involving `Agent (`internal/agent/...`)` (e.g. with `.SetFail()` and `TestCleanHostname()`) actually correct?**
  _`Agent (`internal/agent/...`)` has 311 INFERRED edges - model-reasoned connections that need verification._
- **What connects `github.com/hafio/vpn-mesh-utility`, `NO_COLOR` to the rest of the system?**
  _2 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `ui/ui_test.go` be split into smaller, more focused modules?**
  _Cohesion score 0.07522797172611018 - nodes in this community are weakly interconnected._
- **Why does `Agent (`internal/agent/...`)` connect `Agent (`internal/agent/...`)` to `WGKey`, `relay_test.go`, `Join`, `Agent (`internal/agent/...`)`, `Host`, `runner`, `agent/agent_test.go`, `Policy`, `Key`, `Test catalogue`, `AddrRange`, `serveRuntime`, `Session`, `meshDNS`, `Sync`, `net/netip.Addr`, `rulesFor`, `exprs`, `Registration`, `ConfigKey`, `service_windows_test.go`?**
  _High betweenness centrality (0.016) - this node is a cross-community bridge._
- **Should `WGKey` be split into smaller, more focused modules?**
  _Cohesion score 0.060528559249786874 - nodes in this community are weakly interconnected._
- **Why does `userspace` connect `userspace` to `ui/ui_test.go`, `wgdev`, `kernel`, `lab`, `net/netip.AddrPort`?**
  _High betweenness centrality (0.014) - this node is a cross-community bridge._