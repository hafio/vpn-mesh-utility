# Graph Report - vpn-mesh-utility  (2026-12-01)

## Corpus Check
- 364 files · ~452,181 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 22 file(s) not represented in the graph (top: .tmpl 16, (none) 5, .service 1)

## Summary
- 4309 nodes · 21680 edges · 157 communities (123 shown, 34 thin omitted)
- Extraction: 85% EXTRACTED · 15% INFERRED · 0% AMBIGUOUS · INFERRED: 3161 edges (avg confidence: 0.88)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `c94ef3ad`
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
- Node
- NodeConfig
- Agent (`internal/agent/...`)
- listener
- net/netip.Prefix
- Net
- ns
- `internal/server/api`
- log/slog.Logger
- Snapshot
- newClient
- Command reference
- Operations
- harness
- runner
- Policy
- Registrar
- agent/agent_test.go
- Agent (`internal/agent/...`)
- `internal/server/auth`
- testing.T
- `internal/proto`
- .exec
- `internal/server/store`
- Key
- netlinkNet
- Test catalogue
- planner_test.go
- AddrRange
- env
- lab
- .query
- env
- serveRuntime
- LocalStatus
- tunnel
- RenderSample
- IPNet
- Client
- MeshChange
- time.Time
- meshDNS
- .queryRow
- Sync
- .Apply
- Agent protocol
- net/netip.Addr
- Extending the code
- UI
- liveness
- otherNet
- Security
- fetchwintun/main_test.go
- embed.go
- rulesFor
- meshctl/docs_test.go
- Hub
- Containers
- Policy
- key
- netlinkPolicy
- resolved
- store.Segmentation
- TestDefaultSocket
- `deploy`
- .renderPolicies
- Extending the code
- Service
- File
- .Restore
- archtest.go
- 7. Agent
- Table
- exprs
- policy.Ruleset
- Bypass
- Tx
- .file
- Store
- userspace
- wgdev
- Node
- .sh
- meshctl/main.go
- state_test.go
- nftKernel
- mustAffect
- Service
- Version
- errorf
- samples_test.go
- Health
- NameSet
- Rollback
- planner.Input
- route
- net.Listener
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
- AuditEntry
- rig
- logs
- Slot
- inNS
- CLAUDE.md
- NewHub
- policy.Ruleset
- NewKernel
- AdminError
- NewNet
- Error
- Refusal
- AgentSession
- AliveRequest
- .nodeView
- rig
- Container-mode agent
- usageError
- Error
- meshctl
- Refusal
- StepError
- newReplayCache
- entry
- NewNet
- NewKernel
- copy
- StatusError

## God Nodes (most connected - your core abstractions)
1. `Agent (`internal/agent/...`)` - 312 edges
2. `ui` - 110 edges
3. ``internal/server/api`` - 104 edges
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
- 2-file cycle: `internal/proto/api_test.go -> internal/proto/config_test.go -> internal/proto/api_test.go`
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
- 3-file cycle: `internal/agent/agentfake/agentfake.go -> internal/agent/containers/net_linux.go -> internal/agent/routes/routes_test.go -> internal/agent/agentfake/agentfake.go`
- 3-file cycle: `internal/agent/agentfake/agentfake.go -> internal/agent/containers/net_linux_test.go -> internal/agent/routes/routes_test.go -> internal/agent/agentfake/agentfake.go`
- 3-file cycle: `internal/agent/agentfake/agentfake.go -> internal/agent/exitmode/policy_linux.go -> internal/agent/routes/routes_test.go -> internal/agent/agentfake/agentfake.go`

## Communities (157 total, 34 thin omitted)

### Community 0 - "ui/ui_test.go"
Cohesion: 0.08
Nodes (21): linkDNS, DNSRecord, FirewallRule, Node, logsData, inspected, listed, ChallengeEvent (+13 more)

### Community 1 - "WGKey"
Cohesion: 0.11
Nodes (50): rig, Determinism and goldens, TestProxyLoopAppliesAgain(), NewHost(), NewRoutes(), IsStepError(), New(), failed() (+42 more)

### Community 2 - "flag.FlagSet"
Cohesion: 0.20
Nodes (27): TestNodeStateDead(), setupFirewallCheck(), setupFirewallShow(), setupIPv6(), setupMeshAdd(), setupMeshList(), setupMeshRemove(), setupMeshSet() (+19 more)

### Community 3 - "Schedule"
Cohesion: 0.11
Nodes (15): Matrix, MatrixCell, The mesh firewall, PolicyRule, Schedule, Clock(), Window, Schedule() (+7 more)

### Community 4 - "htmx.min.js"
Cohesion: 0.08
Nodes (103): A(), Ae(), an(), at(), B(), Be(), bn(), bt() (+95 more)

### Community 5 - "Name"
Cohesion: 0.06
Nodes (76): RecordRequest, Security invariants, `internal/validate`, check(), ParseRole(), validateMeshNames(), newNode(), validateSet() (+68 more)

### Community 6 - "meshctl — Design Spec"
Cohesion: 0.11
Nodes (18): 10. Requirements, 11. CLI reference, 12. Deployment, 13. Build, 14. Swarm notes (informational, not managed by meshctl), 15. Milestones, 16. Open questions, 1. Problem (+10 more)

### Community 7 - "segResolver"
Cohesion: 0.14
Nodes (13): Service, hosts(), mergePorts(), mergeServices(), Overlaps(), parseSpans(), TestOverlaps(), portRange (+5 more)

### Community 8 - "dev.sh"
Cohesion: 0.14
Nodes (31): finish(), has_linux_docker(), log_init(), logline(), main(), NO_COLOR, dev.sh script, build_image() (+23 more)

### Community 9 - "dev.ps1"
Cohesion: 0.15
Nodes (34): Get-HostArch(), Get-HostOs(), Get-Log(), Get-Now(), Get-Text(), Invoke-TrivyImage(), Build-Image(), Build-One() (+26 more)

### Community 10 - "fakeServer"
Cohesion: 0.14
Nodes (7): fakeServer, signed(), ETag(), TestETagQuotesTheHash(), Definitive(), SignRefusal(), MeshView

### Community 11 - "deploy_test.go"
Cohesion: 0.19
Nodes (21): checkPosture(), controlEnv(), hereDoc(), keys(), mustRead(), runScript(), sameSet(), service() (+13 more)

### Community 12 - "relay_test.go"
Cohesion: 0.18
Nodes (26): NewClient(), TestClientApply(), TestClientCarriesDatagrams(), TestClientDialsAgainAfterALoss(), TestClientWaitsBeforeDiallingAgain(), clientTLS(), addrOf(), closedByPeer() (+18 more)

### Community 14 - "ui"
Cohesion: 0.09
Nodes (11): Session, meshChanged(), atoi(), before(), changed(), versionNumber(), message(), writeHTML() (+3 more)

### Community 15 - "`internal/server/api`"
Cohesion: 0.08
Nodes (75): apiError, `internal/server/api`, adminCall(), TestAdminAddIssuesAToken(), TestAdminAddRefusesBadInput(), TestAdminClientOverTheSocket(), TestAdminContainerMode(), TestAdminErrorCodes() (+67 more)

### Community 16 - "api"
Cohesion: 0.07
Nodes (21): api, Nodes, PhoneRequest, decode(), reply(), nodeInfo(), hostFamilies(), decodeJSON() (+13 more)

### Community 17 - "Net"
Cohesion: 0.14
Nodes (7): ensureAddr(), Net, Rule, Remove(), syncDropped(), syncProxies(), syncRules()

### Community 18 - "Node"
Cohesion: 0.15
Nodes (12): checkUsable(), ContainerNetwork(), endpoints(), sortPeers(), sortPrefixes(), sortRules(), fam, Node (+4 more)

### Community 19 - "NodeConfig"
Cohesion: 0.09
Nodes (12): NodeDetail, PeerInfo, dialing, Engine, Result, rxSeen, forHost(), proxied() (+4 more)

### Community 20 - "Agent (`internal/agent/...`)"
Cohesion: 0.19
Nodes (30): fakeRunner, appliedHost(), encodeCalls(), freshHost(), golden(), newFirewall(), policyInfo(), removable() (+22 more)

### Community 21 - "listener"
Cohesion: 0.11
Nodes (13): watchdog, Listen(), ParseAddr(), dropAll(), certificate(), fits(), readFrame(), readHello() (+5 more)

### Community 22 - "net/netip.Prefix"
Cohesion: 0.10
Nodes (21): Routes, compare(), luidOf(), onLink(), TestULAPrefix(), ULAPrefix(), Allocate(), Allocate6() (+13 more)

### Community 24 - "ns"
Cohesion: 0.28
Nodes (16): Coverage, End to end -- `test/e2e`, TestContainerNetworks(), TestDualStack(), deleteNamespaces(), eventually(), newLab(), ns() (+8 more)

### Community 25 - "`internal/server/api`"
Cohesion: 0.21
Nodes (23): cli(), ErrorMessage(), TestAdminKeepalive(), TestIPv6DNSRecords(), TestReportedHostFamilies(), TestMeshAdmin(), TestMeshesStayApart(), TestNodesServiceInAMesh() (+15 more)

### Community 26 - "log/slog.Logger"
Cohesion: 0.09
Nodes (14): Deps, Deps, MeshFirewall, Sysctls, Reset(), New(), logger(), NewUserspace() (+6 more)

### Community 27 - "Snapshot"
Cohesion: 0.14
Nodes (19): `internal/server/versions`, snapNode(), Compare(), describeDNS(), describeSegmentation(), fields(), fingerprint(), keepalive() (+11 more)

### Community 28 - "newClient"
Cohesion: 0.11
Nodes (28): Options, Join(), New(), newClient(), sign(), TestAnswersMustBeSigned(), TestConfigHonoursTheETag(), TestErrorsCarryTheCode() (+20 more)

### Community 29 - "Command reference"
Cohesion: 0.05
Nodes (42): Command reference, Contents, meshctl agent join, meshctl agent reset, meshctl agent run, meshctl control, meshctl dns, meshctl exit (+34 more)

### Community 30 - "Operations"
Cohesion: 0.11
Nodes (18): 10. Backups, 11. When the control plane is down, 12. Troubleshooting, 13. Upgrading, 1. Run the control plane (Dokploy), 2. Enroll the hub nodes, 3. Swarm over the mesh, 4. Spokes and exits (+10 more)

### Community 32 - "runner"
Cohesion: 0.10
Nodes (9): pendingApply, runner, safeApply, kick(), oneLine(), drain(), TestSafeApplyStateMachine(), LocalMesh (+1 more)

### Community 33 - "Policy"
Cohesion: 0.13
Nodes (28): NewPolicy(), NewPolicy(), NewPolicy(), TestBuildBatch(), TestKernelNeedsPrivilege(), Compile(), compile(), dualPolicy() (+20 more)

### Community 34 - "Registrar"
Cohesion: 0.29
Nodes (4): Registrar, NewRegistrar(), NewRegistrar(), NewRegistrar()

### Community 35 - "agent/agent_test.go"
Cohesion: 0.08
Nodes (80): rig, meshKey(), Run(), enroll(), enrollAs(), eventually(), freePort(), joinedTo() (+72 more)

### Community 36 - "Agent (`internal/agent/...`)"
Cohesion: 0.03
Nodes (158): Add a web UI page, The web UI's pages (internal/server/ui), Agent (`internal/agent/...`), `internal/server/ui`, TestIsPublic(), TestOneLine(), TestReportKeepsToTheServersLimits(), TestRestartNeedsAConfig() (+150 more)

### Community 37 - "`internal/server/auth`"
Cohesion: 0.09
Nodes (40): Config, DB, Params, rig, `internal/server/auth`, New(), newRig(), TestAccountChangesEndSessions() (+32 more)

### Community 38 - "testing.T"
Cohesion: 0.06
Nodes (72): TestAgentRunRuntimeSocket(), passwords(), runWith(), shortDir(), startAdmin(), TestAgentJoinTakesTheTokenFromTheEnvironment(), TestAgentLog(), TestAgentReset() (+64 more)

### Community 39 - "`internal/proto`"
Cohesion: 0.06
Nodes (59): ticketServer, `internal/proto`, testSession(), newTicketServer(), sessionClient(), TestBye(), TestChallengesAreAnswered(), TestSessionLostAndHello() (+51 more)

### Community 40 - ".exec"
Cohesion: 0.10
Nodes (5): newUUID(), boolInt(), classify(), changed(), Session

### Community 41 - "`internal/server/store`"
Cohesion: 0.13
Nodes (48): `internal/server/store`, TestKeyHistory(), TestRestoreKeepsWhatTheNodeBrought(), addMesh(), TestMeshes(), TestRecordsStayInTheirMesh(), TestServerSettings(), TestTokenMesh() (+40 more)

### Community 42 - "Key"
Cohesion: 0.08
Nodes (17): link, exitHost, Host, peer(), AddrPort(), hexKey(), ParseUAPI(), uapiInt() (+9 more)

### Community 43 - "netlinkNet"
Cohesion: 0.14
Nodes (9): netlinkNet, blackhole(), dropRoute(), dump(), family(), prefixOf(), TestKernelShapes(), toRule() (+1 more)

### Community 44 - "Test catalogue"
Cohesion: 0.21
Nodes (16): Keys and tokens, `internal/server/phone`, Hub(), joinSet(), NewKey(), Render(), aliceKey(), dualPhone() (+8 more)

### Community 45 - "planner_test.go"
Cohesion: 0.14
Nodes (37): Add a topology rule, `internal/server/planner`, TestCheckRequested(), TestRangeFor(), deliver(), deliverAddr(), encode(), firstDiff() (+29 more)

### Community 46 - "AddrRange"
Cohesion: 0.12
Nodes (20): addrs(), addrText(), contains(), merged(), ofFamily(), portText(), services(), admit() (+12 more)

### Community 47 - "env"
Cohesion: 0.15
Nodes (34): checkMachineIDFile(), machineIDFlag(), setupAgentRun(), socketFlags(), newLogger(), parsePrefixes(), wantArgs(), setupDNS() (+26 more)

### Community 49 - "lab"
Cohesion: 0.15
Nodes (3): 5. Day to day, lab, uapiGet()

### Community 50 - ".query"
Cohesion: 0.18
Nodes (5): scanMesh(), ContainerName, scanNode(), scanAll(), scanner

### Community 51 - "env"
Cohesion: 0.24
Nodes (20): dataHelp(), dirMesh(), givenDir(), installedDir(), joinedAt(), joinFlags(), meshDir(), meshFlags() (+12 more)

### Community 52 - "serveRuntime"
Cohesion: 0.20
Nodes (14): TestOpenRuntime(), Detect(), New(), Sockets(), inspectOf(), serveRuntime(), serveRuntimeOn(), TestDetect() (+6 more)

### Community 53 - "LocalStatus"
Cohesion: 0.11
Nodes (11): laptop(), LocalStatus, dashboardData, fakeAgent, meshRow, peerRow, fakeAgent, JoinResponse (+3 more)

### Community 54 - "tunnel"
Cohesion: 0.15
Nodes (7): syncBuffer, dial(), Client, Route, Tunnel, tunnel, syncBuffer

### Community 55 - "RenderSample"
Cohesion: 0.20
Nodes (15): SampleParams, Sample, NodeSamples(), docWithSamples(), parseSample(), TestContainersDocSamples(), TestNodeSamples(), TestSampleImage() (+7 more)

### Community 56 - "IPNet"
Cohesion: 0.15
Nodes (6): Status, One image, two modes, IPNet(), lookup(), kernel, links

### Community 57 - "Client"
Cohesion: 0.13
Nodes (7): Session, apiError(), clip(), Client, NamesResponse, ValidChallenge(), DroppedName

### Community 58 - "MeshChange"
Cohesion: 0.21
Nodes (9): MeshChange, meshChange(), movePolicy(), place(), refKind(), rename(), saveAt(), setSegmentation() (+1 more)

### Community 59 - "time.Time"
Cohesion: 0.08
Nodes (18): Failover, hubMove, hubState, replayCache, hitWindow, LockoutError, Exec, ago() (+10 more)

### Community 60 - "meshDNS"
Cohesion: 0.22
Nodes (24): same(), answerOf(), ask(), meshDNS(), newRegistrar(), query(), TestNewZoneRejects(), TestSameRegistration() (+16 more)

### Community 61 - ".queryRow"
Cohesion: 0.12
Nodes (4): HashToken(), NewToken(), Machine, Refusal

### Community 62 - "Sync"
Cohesion: 0.14
Nodes (31): Sysctls, NewNet(), TestTeardownFakes(), TestForHostWithoutIPv6(), Gateway(), Guard(), Owned(), parse() (+23 more)

### Community 63 - ".Apply"
Cohesion: 0.10
Nodes (15): Firewall, watchingFirewall, applied, Firewall, policy, Firewall, Runner, atLeast() (+7 more)

### Community 64 - "Agent protocol"
Cohesion: 0.06
Nodes (36): Deps, Route, route, Agent protocol, Apply (agent), Container names, Contents, Errors (+28 more)

### Community 65 - "net/netip.Addr"
Cohesion: 0.08
Nodes (27): network, hostAddrs, nameTable, zone, Config and events, gateway(), host(), proxy() (+19 more)

### Community 66 - "Extending the code"
Cohesion: 0.22
Nodes (6): Rechecker, Add a command, Add a database migration, Add a validator, Add an apply step, Extending the code

### Community 67 - "UI"
Cohesion: 0.11
Nodes (17): asset(), hostOf(), New(), oldest(), validOrNot(), bytesize(), loadPages(), prefsFlash() (+9 more)

### Community 68 - "liveness"
Cohesion: 0.33
Nodes (6): live, liveness(), PeerAlive(), PeerSeen(), quietLimit(), TestPeerAlive()

### Community 70 - "Security"
Cohesion: 0.15
Nodes (13): A node's agent as a Swarm service, Changes a node asks for, Contents, DNS, Interfaces the agent did not create, Security, Several meshes on one host, TCP fallback (internal/agent/relay) (+5 more)

### Community 71 - "fetchwintun/main_test.go"
Cohesion: 0.07
Nodes (29): `internal/fsutil`, `internal/tools/fetchwintun`, NewUserspace(), Ensure(), Pin, install(), Sum(), renameRetrying() (+21 more)

### Community 72 - "embed.go"
Cohesion: 0.41
Nodes (10): ComposeControl(), InstallParams, RenderInstall(), RenderInstallPS1(), renderPS1(), RenderReinstall(), RenderReinstallPS1(), renderShell() (+2 more)

### Community 73 - "rulesFor"
Cohesion: 0.14
Nodes (21): Domain, fakeRegistrar, nrpt, nrptRule, Registration, desired(), domainName(), fromRules() (+13 more)

### Community 74 - "meshctl/docs_test.go"
Cohesion: 0.15
Nodes (21): argSynopsis(), flagName(), newFlags(), parseArgs(), parseFlags(), printFlags(), setupVersion(), shownDefault() (+13 more)

### Community 75 - "Hub"
Cohesion: 0.17
Nodes (4): Hub, subscription, blockingHost, NewReconciler()

### Community 76 - "Containers"
Cohesion: 0.14
Nodes (14): 1. The mesh network, once per host, 2. The agent, 3. A service on the mesh, 4. Docker Desktop on Windows, A client node on the host network, A host-mode node's containers, Choosing how to run each node, Container mode (+6 more)

### Community 77 - "Policy"
Cohesion: 0.15
Nodes (9): Policy, mutate(), Desired(), Policy, Route, Rule, Sync(), TestSyncWithoutIPv6PolicyRouting() (+1 more)

### Community 78 - "key"
Cohesion: 0.22
Nodes (16): getAnswer(), hexOf(), pfxs(), TestParseUAPI(), TestParseUAPIRejectsMalformedValues(), TestUAPISetGolden(), uapiChange(), Desired() (+8 more)

### Community 79 - "netlinkPolicy"
Cohesion: 0.19
Nodes (8): Family, netlinkPolicy, SlotOf(), dump(), family(), owned(), toRoute(), toRule()

### Community 80 - "resolved"
Cohesion: 0.35
Nodes (4): linkDomain, resolved, classify(), foreignNetns()

### Community 81 - "store.Segmentation"
Cohesion: 0.22
Nodes (5): segDoc, policyNames(), ReadSegmentation(), SegGroup, SegObject

### Community 82 - "TestDefaultSocket"
Cohesion: 0.31
Nodes (9): TestDefaultSocket(), listenPipe(), pipeName(), servePipe(), TestPipeIsForAdministratorsOnly(), TestStatusOverAPipe(), waitPipe(), PipePath() (+1 more)

### Community 83 - "`deploy`"
Cohesion: 0.27
Nodes (15): TestInstallChangesOnlyTheMarkers(), TestInstallGolden(), TestInstallParses(), TestInstallPS1Parses(), TestInstallRefusesHostileValues(), testParams(), TestPS1ScriptsCheckTheirVariables(), TestPS1ScriptsKeepToTheirBlock() (+7 more)

### Community 84 - ".renderPolicies"
Cohesion: 0.09
Nodes (26): anyText(), listOf(), listText(), newPolicyForm(), objectRows(), readPolicyForm(), readZoneForm(), ruleRows() (+18 more)

### Community 85 - "Extending the code"
Cohesion: 0.22
Nodes (8): Contents, Dev script tasks, Developer guide, Goldens, Releases, Toolchain, build(), nftBatch

### Community 86 - "Service"
Cohesion: 0.08
Nodes (12): nameServer, DNS, resolver, Service, Start, stop and remove an agent, DNS, Want, bindBoth() (+4 more)

### Community 87 - "File"
Cohesion: 0.09
Nodes (19): agentLog(), TestPrintEnrollmentInTheLocalZone(), dnsLine(), printExit(), main(), printMesh(), printChange(), printEnrollment() (+11 more)

### Community 88 - ".Restore"
Cohesion: 0.11
Nodes (19): TestMeshesAreApart(), TestNodeIDsAreNeverReused(), ownKeepalive(), DNSRecord, DefaultPolicy(), joinList(), splitList(), TestRestoreOfASnapshotWithFirewallRules() (+11 more)

### Community 89 - "archtest.go"
Cohesion: 0.18
Nodes (14): Rule, Violation, Contents, `internal/archtest`, `internal/tools/vulnjudge`, Shared fixtures -- `internal/testfix`, Test catalogue, Check() (+6 more)

### Community 90 - "7. Agent"
Cohesion: 0.25
Nodes (8): 7.1 WireGuard backend, 7.2 Routes, 7.3 Exit switching (spokes), 7.4 DNS, 7.5 Firewall rendering, 7.6 Local UI, 7.7 Platform packaging, 7. Agent

### Community 91 - "Table"
Cohesion: 0.36
Nodes (5): NewTable(), Table, Sync(), NewTable(), NewTable()

### Community 92 - "exprs"
Cohesion: 0.21
Nodes (6): exprs(), ifname(), intervalAddrElems(), intervalElems(), TestExprs(), nftOp

### Community 95 - "Tx"
Cohesion: 0.07
Nodes (26): AdminClient, Change, MeshAddRequest, MeshInfo, MeshList, meshSpace, MeshUpdate, Result (+18 more)

### Community 96 - ".file"
Cohesion: 0.09
Nodes (8): TestEnrollmentRoundTrip(), Pinned, SignedBody, ParseConfigKey(), refusalMessage(), TestParseConfigKey(), JoinRecord, Local

### Community 97 - "Store"
Cohesion: 0.29
Nodes (8): TestMigrationMakesMeshOne(), LegacySegmentation(), insertAt5(), openAt(), TestMigrationRenamesServerToHub(), TestMigrationTurnsRulesIntoPolicies(), Store, FirewallRule

### Community 98 - "userspace"
Cohesion: 0.10
Nodes (6): adapterPart(), NewUserspace(), adapterGUID(), defaultInterface(), Link, userspace

### Community 102 - "meshctl/main.go"
Cohesion: 0.18
Nodes (19): agentCommands(), commands(), firewallCommands(), healthCommands(), find(), isHelp(), printUsage(), run() (+11 more)

### Community 103 - "state_test.go"
Cohesion: 0.06
Nodes (50): enroll(), source, hostname(), TestCleanHostname(), TestJoin(), TestJoinValidatesBeforeCallingTheServer(), TestMeshAddresses(), clean() (+42 more)

### Community 105 - "mustAffect"
Cohesion: 0.14
Nodes (3): mustAffect(), StatusUpdate, Tx

### Community 106 - "Service"
Cohesion: 0.07
Nodes (25): Access, failures, Lockout, Pending, Sealer, resetTOTP(), fullExpiry(), Service (+17 more)

### Community 108 - "errorf"
Cohesion: 0.07
Nodes (46): Actor, Enrollment, MeshSetRequest, NodeChange, NodeInfo, NodeList, PhoneProfile, segLiteral (+38 more)

### Community 109 - "samples_test.go"
Cohesion: 0.30
Nodes (12): block, checkComposeSample(), checkKubeSample(), checkRunSample(), checkStackSample(), dig(), docBlocks(), mountsMachineID() (+4 more)

### Community 110 - "Health"
Cohesion: 0.33
Nodes (6): CopyInfo, CopyLine(), Health(), phoneHealth(), SharesLine(), TestDashboardHealth()

### Community 111 - "NameSet"
Cohesion: 0.22
Nodes (10): DNSEntry, NameEntry, NameSet, compareAddr(), LoadNames(), PublishNames(), TestPublishNames(), DNSView (+2 more)

### Community 112 - "Rollback"
Cohesion: 0.33
Nodes (6): statusDetail, TestStatusReportValidate(), validStatus(), sameRollback(), Rollback, StatusReport

### Community 113 - "planner.Input"
Cohesion: 0.09
Nodes (31): ContainerNetwork, PlanError, containerNetwork(), activeAt(), zoneOf(), containers6(), Check(), checkContainers() (+23 more)

### Community 114 - "route"
Cohesion: 0.53
Nodes (3): index(), route(), netlinkTable

### Community 115 - "net.Listener"
Cohesion: 0.38
Nodes (5): Listen(), dial(), isPipe(), Listen(), listenSocket()

### Community 116 - "6. Control plane"
Cohesion: 0.40
Nodes (5): 6.1 Enrollment, 6.2 Request authentication, 6.3 Config sync, 6.4 Safe apply, 6. Control plane

### Community 117 - "8. Server"
Cohesion: 0.40
Nodes (5): 8.1 Storage, 8.2 Data model, 8.3 Web UI, 8.4 Authentication, 8. Server

### Community 119 - "Diff"
Cohesion: 0.29
Nodes (5): versionData, versionRow, versionsData, FieldChange, NodeDiff

### Community 120 - "forms.js"
Cohesion: 0.60
Nodes (5): holds(), update(), updateAll(), valueOf(), wanted()

### Community 121 - "`internal/server` and `internal/server/export`"
Cohesion: 0.06
Nodes (52): `internal/server` and `internal/server/export`, stream, Document, NewNodes(), FromSnapshot(), Read(), dualSnapshot(), legacy() (+44 more)

### Community 122 - "contents_test.go"
Cohesion: 0.57
Nodes (6): docFiles(), heading(), slug(), TestDocsOpenWithContents(), TestWithContents(), withContents()

### Community 124 - "context.Context"
Cohesion: 0.05
Nodes (27): IPv6Request, IPv6View, NodeAddRequest, NodeSetRequest, ReachRequest, SegmentView, ZoneView, waitApplied() (+19 more)

### Community 125 - "otherPolicy"
Cohesion: 0.14
Nodes (4): IPv6Host, otherPolicy, Sysctl, V6Support

### Community 128 - "rig"
Cohesion: 0.13
Nodes (7): fakeRuntime, clip(), Ring, Container, ContainerName, NamesRequest, rig

### Community 130 - "Slot"
Cohesion: 0.11
Nodes (16): Pipe(), Holder(), Priorities(), Taken(), TestHolder(), TestSlotOf(), NewKernel(), NewKernel() (+8 more)

### Community 132 - "CLAUDE.md"
Cohesion: 0.33
Nodes (5): graphify, Packages, and which way they may import, Style, What this repo is, You do not run the gates

### Community 133 - "NewHub"
Cohesion: 0.40
Nodes (6): NewHub(), closed(), TestHubDeliversChallenges(), TestHubLatestWins(), TestHubNudgesEveryStream(), TestHubReplacesKicksAndCloses()

### Community 134 - "policy.Ruleset"
Cohesion: 0.15
Nodes (4): Kernel, Enforcer, Kernel, noKernel

### Community 142 - ".nodeView"
Cohesion: 0.25
Nodes (6): phoneState(), dashboardData, nodeForm, nodeRow, nodesData, peerSeen

### Community 144 - "rig"
Cohesion: 0.12
Nodes (6): capped, code(), syncBuffer, Clock, faultyDB, rig

### Community 145 - "Container-mode agent"
Cohesion: 0.67
Nodes (3): Container-mode agent, CheckServerDomains(), TestCheckServerDomains()

### Community 148 - "meshctl"
Cohesion: 0.29
Nodes (7): Building, Contents, Documentation, How it fits together, meshctl, Quick start, Status

### Community 151 - "newReplayCache"
Cohesion: 0.67
Nodes (3): newReplayCache(), TestReplayCache(), TestReplayCacheRefusesWhenFullOfLiveEntries()

### Community 158 - "copy"
Cohesion: 0.70
Nodes (4): add(), copy(), done(), select()

## Knowledge Gaps
- **2 isolated node(s):** `github.com/hafio/vpn-mesh-utility`, `NO_COLOR`
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 427 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **34 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `17. Amendments` connect `ExitRouter` to `Slot`, `Name`, `meshctl — Design Spec`, `state_test.go`, `samples_test.go`, `ui`, `env`, `RenderSample`, `.Restore`?**
  _High betweenness centrality (0.019) - this node is a cross-community bridge._
- **Are the 311 inferred relationships involving `Agent (`internal/agent/...`)` (e.g. with `.SetFail()` and `TestCleanHostname()`) actually correct?**
  _`Agent (`internal/agent/...`)` has 311 INFERRED edges - model-reasoned connections that need verification._
- **What connects `github.com/hafio/vpn-mesh-utility`, `NO_COLOR` to the rest of the system?**
  _2 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `ui/ui_test.go` be split into smaller, more focused modules?**
  _Cohesion score 0.07924998001621542 - nodes in this community are weakly interconnected._
- **Why does `meshctl — Design Spec` connect `meshctl — Design Spec` to `README.md`, `6. Control plane`, `8. Server`, `7. Agent`, `ExitRouter`?**
  _High betweenness centrality (0.017) - this node is a cross-community bridge._
- **Should `WGKey` be split into smaller, more focused modules?**
  _Cohesion score 0.11085972850678733 - nodes in this community are weakly interconnected._
- **Why does `Agent (`internal/agent/...`)` connect `Agent (`internal/agent/...`)` to `WGKey`, `Slot`, `relay_test.go`, `Agent (`internal/agent/...`)`, `newClient`, `runner`, `Policy`, `agent/agent_test.go`, `testing.T`, ``internal/proto``, `Key`, `serveRuntime`, `time.Time`, `meshDNS`, `Sync`, `rulesFor`, `key`, `TestDefaultSocket`, `archtest.go`, `exprs`, `.file`, `state_test.go`?**
  _High betweenness centrality (0.016) - this node is a cross-community bridge._