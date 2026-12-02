# Graph Report - vpn-mesh-utility  (2026-12-02)

## Corpus Check
- 366 files · ~457,750 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 22 file(s) not represented in the graph (top: .tmpl 16, (none) 5, .service 1)

## Summary
- 4357 nodes · 21835 edges · 155 communities (125 shown, 30 thin omitted)
- Extraction: 85% EXTRACTED · 15% INFERRED · 0% AMBIGUOUS · INFERRED: 3263 edges (avg confidence: 0.87)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `97384442`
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
- Sync
- net/netip.Prefix
- Net
- ns
- net/http.Request
- net/netip.AddrPort
- Snapshot
- newClient
- Command reference
- Operations
- harness
- runner
- `internal/proto`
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
- ServiceEntry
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
- .AddMesh
- Firewall
- meshDNS
- planner.Input
- Node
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
- Policy
- testing.T
- wantArgs
- policyForm
- exprs
- Service
- File
- Version
- archtest.go
- 7. Agent
- Health
- Registration
- command
- route
- state.Dir
- .Apply
- userspace
- joinOnStart
- New
- proto.NodeConfig
- .get
- Run
- install
- time.Duration
- Service
- ReachResult
- errorf
- samples_test.go
- tabsIn
- dnsData
- New
- Allocate
- Ring
- net.Listener
- 6. Control plane
- 8. Server
- .sh
- versionData
- forms.js
- `internal/server` and `internal/server/export`
- Agent service (systemd)
- .openRuntime
- context.Context
- AuditEntry
- TestMain
- planner.Problem
- Container
- node
- Slot
- apiError
- CLAUDE.md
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
- rig
- .settings
- Error
- fail
- meshctl
- Refusal
- StepError
- Run
- NewKernel
- copy
- StatusError

## God Nodes (most connected - your core abstractions)
1. `Agent (`internal/agent/...`)` - 317 edges
2. `ui` - 110 edges
3. ``internal/server/api`` - 103 edges
4. `ServerConfig()` - 91 edges
5. `Session` - 85 edges
6. `Slot` - 82 edges
7. `newHarness()` - 75 edges
8. `env` - 73 edges
9. `api` - 61 edges
10. ``internal/server/store`` - 54 edges

## Surprising Connections (you probably didn't know these)
- `2. Enroll the hub nodes` --references--> `ui`  [INFERRED]
  docs/operations.md → internal/server/ui/pages.go
- `A node's agent as a Swarm service` --references--> `checkStackSample()`  [INFERRED]
  docs/security.md → deploy/samples_test.go
- `Add a validator` --references--> `mask()`  [INFERRED]
  docs/developer.md → internal/validate/validate.go
- `The host firewall` --references--> `TestForwardingPolicies()`  [INFERRED]
  docs/security.md → internal/agent/firewall/firewall_test.go
- `Several meshes on one host` --references--> `TestTwoMeshes()`  [INFERRED]
  docs/security.md → test/e2e/meshes_test.go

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
- 3-file cycle: `internal/agent/agentfake/agentfake.go -> internal/agent/wg/userspace_windows.go -> internal/agent/routes/routes_test.go -> internal/agent/agentfake/agentfake.go`
- 3-file cycle: `internal/agent/agentfake/agentfake.go -> internal/agent/containers/net_linux.go -> internal/agent/routes/routes_test.go -> internal/agent/agentfake/agentfake.go`
- 3-file cycle: `internal/agent/agentfake/agentfake.go -> internal/agent/containers/net_linux_test.go -> internal/agent/routes/routes_test.go -> internal/agent/agentfake/agentfake.go`

## Communities (155 total, 30 thin omitted)

### Community 0 - "ui/ui_test.go"
Cohesion: 0.08
Nodes (20): linkDNS, DNSRecord, FirewallRule, Node, logsData, inspected, listed, ChallengeEvent (+12 more)

### Community 1 - "WGKey"
Cohesion: 0.11
Nodes (54): rig, Keys and tokens, TestProxyLoopAppliesAgain(), NewHost(), NewRoutes(), peer(), IsStepError(), New() (+46 more)

### Community 2 - "flag.FlagSet"
Cohesion: 0.24
Nodes (27): setupFirewallApply(), setupFirewallCheck(), setupFirewallShow(), setupIPv6(), setupMeshAdd(), setupMeshList(), setupMeshRemove(), setupMeshSet() (+19 more)

### Community 3 - "Schedule"
Cohesion: 0.10
Nodes (15): Matrix, MatrixCell, The mesh firewall, PolicyRule, Schedule, Clock(), Window, Schedule() (+7 more)

### Community 4 - "htmx.min.js"
Cohesion: 0.08
Nodes (103): A(), Ae(), an(), at(), B(), Be(), bn(), bt() (+95 more)

### Community 5 - "Name"
Cohesion: 0.17
Nodes (16): check(), ParseRole(), validateMeshNames(), newNode(), validateSet(), Enum(), IntRange(), IPv4() (+8 more)

### Community 6 - "meshctl — Design Spec"
Cohesion: 0.11
Nodes (18): 10. Requirements, 11. CLI reference, 12. Deployment, 13. Build, 14. Swarm notes (informational, not managed by meshctl), 15. Milestones, 16. Open questions, 1. Problem (+10 more)

### Community 7 - "segResolver"
Cohesion: 0.14
Nodes (13): hosts(), Overlaps(), parseSpans(), TestOverlaps(), AddrEntry(), PrefixRange(), TestAddrEntry(), TestAddrRangePrefix() (+5 more)

### Community 8 - "dev.sh"
Cohesion: 0.14
Nodes (31): finish(), has_linux_docker(), log_init(), logline(), main(), NO_COLOR, dev.sh script, build_image() (+23 more)

### Community 9 - "dev.ps1"
Cohesion: 0.15
Nodes (34): Get-HostArch(), Get-HostOs(), Get-Log(), Get-Now(), Get-Text(), Invoke-TrivyImage(), Build-Image(), Build-One() (+26 more)

### Community 10 - "fakeServer"
Cohesion: 0.11
Nodes (4): fakeServer, newFakeServer(), NamesRequest, Definitive()

### Community 11 - "deploy_test.go"
Cohesion: 0.17
Nodes (30): checkPosture(), controlEnv(), keys(), mustRead(), runScript(), sameSet(), service(), startHealth() (+22 more)

### Community 12 - "relay_test.go"
Cohesion: 0.18
Nodes (26): NewClient(), TestClientApply(), TestClientCarriesDatagrams(), TestClientDialsAgainAfterALoss(), TestClientWaitsBeforeDiallingAgain(), clientTLS(), addrOf(), closedByPeer() (+18 more)

### Community 14 - "ui"
Cohesion: 0.08
Nodes (16): Session, anyText(), listOf(), listText(), meshChanged(), objectRows(), scheduleText(), atoi() (+8 more)

### Community 15 - "`internal/server/api`"
Cohesion: 0.06
Nodes (104): brokenStream, `internal/server/api`, cli(), ErrorMessage(), adminCall(), TestAdminAddIssuesAToken(), TestAdminAddRefusesBadInput(), TestAdminClientOverTheSocket() (+96 more)

### Community 16 - "api"
Cohesion: 0.10
Nodes (15): api, decode(), reply(), hostFamilies(), decodeJSON(), readBody(), writeJSON(), readSums() (+7 more)

### Community 17 - "Net"
Cohesion: 0.15
Nodes (8): Sysctls, ensureAddr(), Net, Rule, Sync(), syncDropped(), syncProxies(), syncRules()

### Community 18 - "planner_test.go"
Cohesion: 0.16
Nodes (40): Add a topology rule, `internal/server/planner`, TestCheckRequested(), Compute(), deliver(), deliverAddr(), encode(), firstDiff() (+32 more)

### Community 19 - "NodeConfig"
Cohesion: 0.21
Nodes (4): dialing, Engine, rxSeen, PeerStatus

### Community 20 - "Agent (`internal/agent/...`)"
Cohesion: 0.20
Nodes (29): fakeRunner, appliedHost(), encodeCalls(), freshHost(), golden(), newFirewall(), policyInfo(), removable() (+21 more)

### Community 21 - "Sync"
Cohesion: 0.10
Nodes (16): Policy, mutate(), Desired(), Policy, Route, Rule, Sync(), TestDesiredIsWgQuicksExitRouting() (+8 more)

### Community 22 - "net/netip.Prefix"
Cohesion: 0.09
Nodes (21): Routes, index(), NewTable(), route(), compare(), Table, Sync(), NewTable() (+13 more)

### Community 24 - "ns"
Cohesion: 0.17
Nodes (16): Coverage, End to end -- `test/e2e`, TestContainerNetworks(), TestDualStack(), deleteNamespaces(), eventually(), newLab(), ns() (+8 more)

### Community 25 - "net/http.Request"
Cohesion: 0.12
Nodes (12): 17. Amendments, TestCookieAndCSRF(), ClientIP(), ClearCookie(), CookieValue(), SetCookie(), group(), before() (+4 more)

### Community 26 - "net/netip.AddrPort"
Cohesion: 0.11
Nodes (12): TCPClient, TCPServer, TCPClient, TCPServer, TestTCPFakes(), dropAll(), certificate(), TestCertificate() (+4 more)

### Community 27 - "Snapshot"
Cohesion: 0.11
Nodes (20): `internal/server/versions`, snapNode(), Compare(), describeDNS(), fields(), fingerprint(), keepalive(), names() (+12 more)

### Community 28 - "newClient"
Cohesion: 0.15
Nodes (23): signed(), newClient(), sign(), TestADeadConnectionIsReplaced(), TestAnswersMustBeSigned(), TestConfigHonoursTheETag(), TestErrorsCarryTheCode(), TestEventsRefusesAnythingButAStream() (+15 more)

### Community 29 - "Command reference"
Cohesion: 0.05
Nodes (42): Command reference, Contents, meshctl agent join, meshctl agent reset, meshctl agent run, meshctl control, meshctl dns, meshctl exit (+34 more)

### Community 30 - "Operations"
Cohesion: 0.11
Nodes (18): 10. Backups, 11. When the control plane is down, 12. Troubleshooting, 13. Upgrading, 1. Run the control plane (Dokploy), 2. Enroll the hub nodes, 3. Swarm over the mesh, 4. Spokes and exits (+10 more)

### Community 31 - "harness"
Cohesion: 0.08
Nodes (10): countingDB, harness, segDoc, policyNames(), ReadSegmentation(), TestSegmentationFile(), WriteSegmentation(), describeSegmentation() (+2 more)

### Community 32 - "runner"
Cohesion: 0.09
Nodes (10): pendingApply, runner, safeApply, Result, kick(), oneLine(), TestOneLine(), TestReportKeepsToTheServersLimits() (+2 more)

### Community 33 - "`internal/proto`"
Cohesion: 0.08
Nodes (31): `internal/proto`, TestEventsDeliversConfigEvents(), ETag(), TestETagQuotesTheHash(), TestJoinRequestErrorNeverEchoesTheToken(), TestJoinRequestValidateNormalises(), TestJoinRequestValidateRejects(), TestPrefsRequestValidate() (+23 more)

### Community 34 - "validate_test.go"
Cohesion: 0.09
Nodes (22): Security invariants, `internal/validate`, TestTimestamp(), TestTimeZone(), Arg(), DataDir(), PipePath(), FuzzArg() (+14 more)

### Community 35 - "agent/agent_test.go"
Cohesion: 0.09
Nodes (73): rig, Shared fixtures -- `internal/testfix`, enroll(), enrollAs(), eventually(), freePort(), joinedTo(), newDir() (+65 more)

### Community 36 - "Agent (`internal/agent/...`)"
Cohesion: 0.04
Nodes (83): Agent (`internal/agent/...`), TestJoinValidatesBeforeCallingTheServer(), TestRestartNeedsAConfig(), Sysctl, NewNet(), pfx(), TestConfigureHasKernelSemantics(), TestKernelHoldsOneTable() (+75 more)

### Community 37 - "`internal/server/auth`"
Cohesion: 0.10
Nodes (38): Params, rig, `internal/server/auth`, New(), newRig(), TestAccountChangesEndSessions(), TestAccountManagementValidates(), TestAdminsAndGrants() (+30 more)

### Community 38 - "testing.T"
Cohesion: 0.07
Nodes (63): TestAgentRunRuntimeSocket(), passwords(), runWith(), shortDir(), startAdmin(), TestAgentJoinTakesTheTokenFromTheEnvironment(), TestAgentLog(), TestAgentReset() (+55 more)

### Community 39 - "Session"
Cohesion: 0.10
Nodes (39): ticketServer, testSession(), newTicketServer(), sessionClient(), TestBye(), TestChallengesAreAnswered(), TestHelloAnswerIsChecked(), TestSessionLostAndHello() (+31 more)

### Community 40 - ".exec"
Cohesion: 0.05
Nodes (13): errWait(), mustAffect(), AgentSession, boolInt(), classify(), HashToken(), NewToken(), changed() (+5 more)

### Community 41 - "`internal/server/store`"
Cohesion: 0.08
Nodes (69): `internal/server/store`, TestReconcilerVersionsOnlyRealChanges(), TestKeyHistory(), TestRestoreKeepsWhatTheNodeBrought(), addMesh(), TestMeshes(), TestMeshesAreApart(), TestMigrationMakesMeshOne() (+61 more)

### Community 42 - "Key"
Cohesion: 0.05
Nodes (40): routedHost, link, blockingHost, exitHost, Host, TestLinksAddressesAndFailures(), hexKey(), ParseUAPI() (+32 more)

### Community 43 - "netlinkNet"
Cohesion: 0.14
Nodes (9): netlinkNet, blackhole(), dropRoute(), dump(), family(), prefixOf(), proxy(), TestKernelShapes() (+1 more)

### Community 44 - "Test catalogue"
Cohesion: 0.17
Nodes (16): Contents, `internal/server/phone`, `internal/tools/vulnjudge`, Test catalogue, Hub(), joinSet(), NewKey(), Render() (+8 more)

### Community 45 - "ServiceEntry"
Cohesion: 0.24
Nodes (8): Service, mergePorts(), mergeServices(), Ref(), ServiceEntry(), TestRef(), TestServiceEntry(), portRange

### Community 46 - "AddrRange"
Cohesion: 0.09
Nodes (23): addrs(), addrText(), contains(), merged(), portText(), services(), admit(), walk() (+15 more)

### Community 47 - "env"
Cohesion: 0.13
Nodes (37): checkMachineIDFile(), dataHelp(), dirMesh(), givenDir(), installedDir(), joinedAt(), joinFlags(), meshDir() (+29 more)

### Community 49 - "lab"
Cohesion: 0.14
Nodes (4): 5. Day to day, lab, inNS(), uapiGet()

### Community 50 - ".query"
Cohesion: 0.17
Nodes (9): SoleMesh(), PickMesh(), pickMesh(), Mesh, newUUID(), scanMesh(), scanNode(), scanAll() (+1 more)

### Community 51 - "sync.Mutex"
Cohesion: 0.18
Nodes (4): syncBuffer, stallProxy, newStallProxy(), syncBuffer

### Community 52 - "serveRuntime"
Cohesion: 0.26
Nodes (11): New(), inspectOf(), serveRuntime(), serveRuntimeOn(), TestList(), TestListAnotherSlotsNetwork(), TestListFailures(), TestWatch() (+3 more)

### Community 53 - "Handler"
Cohesion: 0.09
Nodes (19): Client, Logs, Handler(), logs(), refusal(), laptop(), LocalMesh, LocalStatus (+11 more)

### Community 54 - "tunnel"
Cohesion: 0.13
Nodes (10): watchdog, dial(), fits(), readFrame(), readHello(), TestHello(), unmapped(), Client (+2 more)

### Community 55 - "RenderSample"
Cohesion: 0.20
Nodes (15): SampleParams, Sample, NodeSamples(), docWithSamples(), parseSample(), TestContainersDocSamples(), TestNodeSamples(), TestSampleImage() (+7 more)

### Community 56 - "IPNet"
Cohesion: 0.09
Nodes (12): Status, One image, two modes, AddrPort(), IPNet(), Prefix(), TestAddrPort(), TestPrefixRoundTrip(), TestPrefixUnmapsIPv4() (+4 more)

### Community 57 - "Client"
Cohesion: 0.12
Nodes (7): Client, Session, apiError(), clip(), NamesResponse, ValidChallenge(), DroppedName

### Community 58 - ".AddMesh"
Cohesion: 0.09
Nodes (20): AdminClient, Change, MeshAddRequest, MeshInfo, MeshList, meshSpace, MeshUpdate, Result (+12 more)

### Community 59 - "Firewall"
Cohesion: 0.15
Nodes (6): Firewall, Rechecker, watchingFirewall, Add an apply step, Firewall, Firewall

### Community 60 - "meshDNS"
Cohesion: 0.22
Nodes (24): same(), answerOf(), ask(), meshDNS(), newRegistrar(), query(), TestNewZoneRejects(), TestSameRegistration() (+16 more)

### Community 61 - "planner.Input"
Cohesion: 0.13
Nodes (20): activeAt(), zoneOf(), Check(), checkContainers(), checkContainers6(), checkNode6(), sortedByID(), newPlan() (+12 more)

### Community 62 - "Node"
Cohesion: 0.14
Nodes (11): checkUsable(), ContainerNetwork(), endpoints(), sortPeers(), sortPrefixes(), sortRules(), fam, Node (+3 more)

### Community 63 - "Firewall"
Cohesion: 0.16
Nodes (12): applied, Firewall, policy, Runner, atLeast(), exitPolicy(), normalize(), relayPolicy() (+4 more)

### Community 64 - "Agent protocol"
Cohesion: 0.15
Nodes (13): Agent protocol, Apply (agent), Container names, Contents, Errors, Join, Local API, Mesh view (+5 more)

### Community 65 - "net/netip.Addr"
Cohesion: 0.08
Nodes (27): network, hostAddrs, nameTable, zone, Config and events, TestIsPublic(), proxied(), gateway() (+19 more)

### Community 66 - "PublishNames"
Cohesion: 0.18
Nodes (10): DNSEntry, NameEntry, NameSet, compareAddr(), LoadNames(), PublishNames(), TestPublishNames(), DNSView (+2 more)

### Community 67 - "UI"
Cohesion: 0.12
Nodes (15): asset(), hostOf(), New(), validOrNot(), ago(), bytesize(), loadPages(), meshSeen() (+7 more)

### Community 68 - "NodeInfo"
Cohesion: 0.10
Nodes (21): ContainerNetwork, live, NodeDetail, NodeInfo, NodeList, PeerInfo, PhoneProfile, statusDetail (+13 more)

### Community 70 - "Security"
Cohesion: 0.12
Nodes (16): A node's agent as a Swarm service, Changes a node asks for, Container-mode agent, Contents, DNS, Interfaces the agent did not create, Security, Several meshes on one host (+8 more)

### Community 71 - "fetchwintun/main_test.go"
Cohesion: 0.18
Nodes (17): `internal/tools/fetchwintun`, Pin, install(), Sum(), TestInstall(), download(), extract(), fetch() (+9 more)

### Community 72 - "embed.go"
Cohesion: 0.41
Nodes (10): ComposeControl(), InstallParams, RenderInstall(), RenderInstallPS1(), renderPS1(), RenderReinstall(), RenderReinstallPS1(), renderShell() (+2 more)

### Community 73 - "rulesFor"
Cohesion: 0.36
Nodes (11): nrptRule, desired(), domainName(), fromRules(), keyPart(), nrptKey(), ownedKey(), rootKey() (+3 more)

### Community 74 - "meshctl/docs_test.go"
Cohesion: 0.16
Nodes (20): argSynopsis(), flagName(), newFlags(), parseArgs(), parseFlags(), printFlags(), setupVersion(), shownDefault() (+12 more)

### Community 75 - "Hub"
Cohesion: 0.12
Nodes (8): Hub, subscription, logger(), NewUserspace(), NewUserspace(), NewReconciler(), ImportConfig, Options

### Community 76 - "Containers"
Cohesion: 0.14
Nodes (14): 1. The mesh network, once per host, 2. The agent, 3. A service on the mesh, 4. Docker Desktop on Windows, A client node on the host network, A host-mode node's containers, Choosing how to run each node, Container mode (+6 more)

### Community 77 - "Sync"
Cohesion: 0.10
Nodes (12): IPv6Host, Family, netlinkPolicy, otherPolicy, V6Support, dump(), family(), owned() (+4 more)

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
Cohesion: 0.15
Nodes (25): NewPolicy(), NewPolicy(), NewPolicy(), TestKernelNeedsPrivilege(), Compile(), ofFamily(), compile(), dualPolicy() (+17 more)

### Community 82 - "testing.T"
Cohesion: 0.05
Nodes (86): TestStatusAndAgentHealthcheck(), TestLogsCommand(), TestUICommand(), Add a web UI page, The web UI's pages (internal/server/ui), `internal/server/ui`, TestDNS(), Serve() (+78 more)

### Community 83 - "wantArgs"
Cohesion: 0.13
Nodes (22): machineIDFlag(), setupAgentRun(), socketFlags(), parseSocket(), wantArgs(), dnsLine(), setupDNS(), printExit() (+14 more)

### Community 84 - "policyForm"
Cohesion: 0.12
Nodes (15): newPolicyForm(), readPolicyForm(), readZoneForm(), ruleRows(), title(), dayBox, policiesView, policyForm (+7 more)

### Community 85 - "exprs"
Cohesion: 0.10
Nodes (17): Contents, Dev script tasks, Developer guide, Goldens, Releases, Toolchain, build(), exprs() (+9 more)

### Community 86 - "Service"
Cohesion: 0.07
Nodes (15): nameServer, DNS, Registrar, resolver, Service, Start, stop and remove an agent, DNS, Want (+7 more)

### Community 87 - "File"
Cohesion: 0.14
Nodes (13): agentLog(), main(), printMesh(), printChange(), printEnrollment(), ttyPassword(), OpenFile(), TestFileRotates() (+5 more)

### Community 89 - "archtest.go"
Cohesion: 0.23
Nodes (11): Rule, Violation, Packages, and which way they may import, `internal/archtest`, Check(), importsOf(), ModuleRoot(), TestCheckerCatchesViolations() (+3 more)

### Community 90 - "7. Agent"
Cohesion: 0.25
Nodes (8): 7.1 WireGuard backend, 7.2 Routes, 7.3 Exit switching (spokes), 7.4 DNS, 7.5 Firewall rendering, 7.6 Local UI, 7.7 Platform packaging, 7. Agent

### Community 91 - "Health"
Cohesion: 0.13
Nodes (12): CopyInfo, CopyLine(), Health(), phoneHealth(), SharesLine(), phoneState(), writeHTML(), dashboardData (+4 more)

### Community 92 - "Registration"
Cohesion: 0.19
Nodes (10): Domain, fakeRegistrar, nrpt, Registration, parseServers(), serverList(), TestNRPTServers(), deleteRule() (+2 more)

### Community 93 - "command"
Cohesion: 0.18
Nodes (19): agentCommands(), commands(), firewallCommands(), healthCommands(), find(), isHelp(), printUsage(), run() (+11 more)

### Community 95 - "route"
Cohesion: 0.26
Nodes (11): Route, route, Add a command, Add a database migration, Add a validator, Add an agent API route, Extending the code, AdminRoutes() (+3 more)

### Community 96 - "state.Dir"
Cohesion: 0.07
Nodes (18): `internal/fsutil`, open(), TestEnrollmentRoundTrip(), renameRetrying(), syncDir(), TestRenameRetrying(), TestTransientRename(), TestWriteAtomicReplacesAFileThatIsOpen() (+10 more)

### Community 97 - ".Apply"
Cohesion: 0.16
Nodes (13): New(), New(), fakeProc(), TestApplyChangesOnlyWhatDiffers(), TestApplyContainerKeys(), TestApplyRefusesUnknownKeysBeforeTouchingAPath(), TestApplyReportsAMissingParameter(), TestApplyReportsAReadOnlyParameter() (+5 more)

### Community 98 - "userspace"
Cohesion: 0.08
Nodes (6): Holder(), defaultInterface(), unspecified(), DefaultRouter, userspace, wgdev

### Community 99 - "joinOnStart"
Cohesion: 0.26
Nodes (12): TestMeshAddresses(), meshAddresses(), isRefusal(), JoinOnStart(), joinOnStart(), startDir(), TestJoinOnStart(), TestJoinOnStartAsksTheServer() (+4 more)

### Community 100 - "New"
Cohesion: 0.27
Nodes (6): Options, Join(), New(), newPinging(), TestJoinIsUnsigned(), TestUnreachableAndMalformedAnswers()

### Community 101 - "proto.NodeConfig"
Cohesion: 0.20
Nodes (3): RangeFor(), TestRangeFor(), Self

### Community 103 - "Run"
Cohesion: 0.07
Nodes (35): Deps, Deps, MeshFirewall, Sysctls, enroll(), source, bypass(), hostname() (+27 more)

### Community 104 - "install"
Cohesion: 0.50
Nodes (3): NewUserspace(), Ensure(), TestEnsureWithoutABundle()

### Community 105 - "time.Duration"
Cohesion: 0.11
Nodes (11): Failover, hubMove, hubState, hitWindow, waitApplied(), Exec, TestJudgeHubs(), RateLimiter (+3 more)

### Community 106 - "Service"
Cohesion: 0.06
Nodes (31): replayCache, Access, Config, DB, failures, Lockout, LockoutError, Pending (+23 more)

### Community 107 - "ReachResult"
Cohesion: 0.50
Nodes (4): ReachResult, matrixCell, matrixRow, reachView

### Community 108 - "errorf"
Cohesion: 0.08
Nodes (44): Actor, Enrollment, MeshSetRequest, NodeChange, Nodes, PhoneRequest, segLiteral, SettingsRequest (+36 more)

### Community 109 - "samples_test.go"
Cohesion: 0.30
Nodes (12): block, checkComposeSample(), checkKubeSample(), checkRunSample(), checkStackSample(), dig(), docBlocks(), mountsMachineID() (+4 more)

### Community 110 - "tabsIn"
Cohesion: 0.67
Nodes (3): tabsIn(), fwPage, fwTab

### Community 112 - "New"
Cohesion: 0.33
Nodes (4): New(), sameOrigin(), handler, meshHandler

### Community 113 - "Allocate"
Cohesion: 0.36
Nodes (8): Allocate(), AllocateContainers(), Block(), CheckMeshCIDR(), TestAllocateContainers(), TestAllocateLowestFree(), TestBlockMatchesTheSpecAddressPlan(), TestCheckMeshCIDR()

### Community 115 - "net.Listener"
Cohesion: 0.14
Nodes (16): bindBoth(), bindPair(), Listen(), dial(), isPipe(), Listen(), listenPipe(), pipeName() (+8 more)

### Community 116 - "6. Control plane"
Cohesion: 0.40
Nodes (5): 6.1 Enrollment, 6.2 Request authentication, 6.3 Config sync, 6.4 Safe apply, 6. Control plane

### Community 117 - "8. Server"
Cohesion: 0.40
Nodes (5): 8.1 Storage, 8.2 Data model, 8.3 Web UI, 8.4 Authentication, 8. Server

### Community 119 - "versionData"
Cohesion: 0.40
Nodes (3): versionData, versionRow, versionsData

### Community 120 - "forms.js"
Cohesion: 0.60
Nodes (5): holds(), update(), updateAll(), valueOf(), wanted()

### Community 121 - "`internal/server` and `internal/server/export`"
Cohesion: 0.08
Nodes (42): `internal/server` and `internal/server/export`, stream, Document, FromSnapshot(), Read(), dualSnapshot(), legacy(), snapshot() (+34 more)

### Community 122 - "Agent service (systemd)"
Cohesion: 0.40
Nodes (6): hereDoc(), TestInstallDataDropIn(), TestInstallDataRecord(), TestUnitPosture(), SystemdUnit(), Agent service (systemd)

### Community 123 - ".openRuntime"
Cohesion: 0.60
Nodes (4): TestOpenRuntime(), Detect(), Sockets(), TestDetect()

### Community 124 - "context.Context"
Cohesion: 0.06
Nodes (26): IPv6Request, IPv6View, NodeAddRequest, NodeSetRequest, ReachRequest, RecordRequest, SegmentView, ZoneView (+18 more)

### Community 128 - "Container"
Cohesion: 0.20
Nodes (8): fakeRuntime, Container, Of(), TestOf(), TestOfCapsTheNames(), TestOfSwarmWithoutAStack(), TestOfWithIPv6(), ContainerName

### Community 130 - "Slot"
Cohesion: 0.10
Nodes (17): Pipe(), TestPolicyHasKernelSemantics(), Priorities(), SlotOf(), TestSlotOf(), NewKernel(), NewKernel(), adapterPart() (+9 more)

### Community 132 - "CLAUDE.md"
Cohesion: 0.29
Nodes (6): Determinism and goldens, graphify, Style, What this repo is, You do not run the gates, TestHashIsPinned()

### Community 134 - "exprs"
Cohesion: 0.11
Nodes (7): Kernel, conn(), Chain, Enforcer, Kernel, nftKernel, noKernel

### Community 144 - "rig"
Cohesion: 0.13
Nodes (5): capped, rig, syncBuffer, faultyDB, rig

### Community 145 - ".settings"
Cohesion: 0.22
Nodes (11): meshCIDR(), settingInt(), ToSnapshot(), checkDNS(), DNSName(), Domains(), Prefix4(), TestDNSName() (+3 more)

### Community 147 - "fail"
Cohesion: 0.14
Nodes (25): Endpoint6(), IP(), IPv6(), PeerEndpoint(), plain6(), Prefix(), Prefix6(), TestIPv6Grammar() (+17 more)

### Community 148 - "meshctl"
Cohesion: 0.29
Nodes (7): Building, Contents, Documentation, How it fits together, meshctl, Quick start, Status

### Community 151 - "Run"
Cohesion: 0.09
Nodes (26): Deps, NewNodes(), New(), NewAdmin(), newAPI(), newReplayCache(), TestReplayCache(), TestReplayCacheRefusesWhenFullOfLiveEntries() (+18 more)

### Community 158 - "copy"
Cohesion: 0.70
Nodes (4): add(), copy(), done(), select()

## Knowledge Gaps
- **2 isolated node(s):** `github.com/hafio/vpn-mesh-utility`, `NO_COLOR`
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 431 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **30 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `lab` connect `lab` to `ui/ui_test.go`, `time.Duration`, `testing.T`, `.sh`, `ns`?**
  _High betweenness centrality (0.018) - this node is a cross-community bridge._
- **Are the 316 inferred relationships involving `Agent (`internal/agent/...`)` (e.g. with `.SetFail()` and `TestCleanHostname()`) actually correct?**
  _`Agent (`internal/agent/...`)` has 316 INFERRED edges - model-reasoned connections that need verification._
- **What connects `github.com/hafio/vpn-mesh-utility`, `NO_COLOR` to the rest of the system?**
  _2 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `ui/ui_test.go` be split into smaller, more focused modules?**
  _Cohesion score 0.0776360121513394 - nodes in this community are weakly interconnected._
- **Why does `17. Amendments` connect `net/http.Request` to `Slot`, `joinOnStart`, `validate_test.go`, `meshctl — Design Spec`, `Run`, ``internal/server/store``, `Key`, `samples_test.go`, `ui`, `wantArgs`, `RenderSample`?**
  _High betweenness centrality (0.018) - this node is a cross-community bridge._
- **Should `WGKey` be split into smaller, more focused modules?**
  _Cohesion score 0.10584415584415584 - nodes in this community are weakly interconnected._
- **Why does `meshctl — Design Spec` connect `meshctl — Design Spec` to `README.md`, `6. Control plane`, `8. Server`, `net/http.Request`, `7. Agent`?**
  _High betweenness centrality (0.018) - this node is a cross-community bridge._