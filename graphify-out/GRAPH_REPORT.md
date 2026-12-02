# Graph Report - vpn-mesh-utility  (2026-12-02)

## Corpus Check
- 372 files · ~465,047 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 22 file(s) not represented in the graph (top: .tmpl 16, (none) 5, .service 1)

## Summary
- 4420 nodes · 22098 edges · 149 communities (116 shown, 33 thin omitted)
- Extraction: 85% EXTRACTED · 15% INFERRED · 0% AMBIGUOUS · INFERRED: 3367 edges (avg confidence: 0.87)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `7a69abd1`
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
- Net
- planner_test.go
- net/netip.AddrPort
- Agent (`internal/agent/...`)
- Sync
- net/netip.Prefix
- Net
- log/slog.Logger
- ui
- sync.Mutex
- Snapshot
- SignedBody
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
- User
- Server
- serveRuntime
- exprs
- testing.T
- RenderSample
- TCPClient
- Client
- .AddMesh
- Tx
- meshDNS
- `internal/validate`
- logs
- Firewall
- Agent protocol
- net/netip.Addr
- PhoneConfig
- UI
- api.NodeInfo
- netlinkPolicy
- Security
- fetchwintun/main_test.go
- embed.go
- rulesFor
- meshctl/docs_test.go
- Hub
- Containers
- otherPolicy
- .readJSON
- service_windows_test.go
- resolved
- `internal/proto`
- otherNet
- AgentSession
- .renderPolicies
- ConfigKey
- Service
- File
- Version
- archtest.go
- 7. Agent
- LocalStatus
- AddrEntry
- WriteAtomic
- deploy_test.go
- Run
- state.Dir
- fail
- userspace
- .BeginEnrollment
- Run
- Runtime
- .Login
- install
- time.Time
- Service
- contents_test.go
- errorf
- samples_test.go
- meshctl
- rig
- io.Reader
- IP
- ServerURL
- syncBuffer
- github.com/hafio/vpn-mesh-utility/internal/server/store.Segmentation
- 8. Server
- copy
- .renderVersion
- forms.js
- `internal/server` and `internal/server/export`
- printStatus
- versions.Diff
- context.Context
- AuditEntry
- TestMain
- syncBuffer
- CLAUDE.md
- github.com/hafio/vpn-mesh-utility/internal/proto.Rollback
- Slot
- adapterGUID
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
- Error
- Refusal
- StepError
- NewKernel
- StatusError

## God Nodes (most connected - your core abstractions)
1. `Agent (`internal/agent/...`)` - 319 edges
2. `ui` - 111 edges
3. ``internal/server/api`` - 107 edges
4. `ServerConfig()` - 91 edges
5. `Session` - 86 edges
6. `Slot` - 82 edges
7. `newHarness()` - 75 edges
8. `env` - 75 edges
9. `api` - 62 edges
10. `NodeConfig` - 60 edges

## Surprising Connections (you probably didn't know these)
- `2. Enroll the hub nodes` --references--> `ui`  [INFERRED]
  docs/operations.md → internal/server/ui/ui.go
- `Mesh view` --references--> `NodeConfig`  [INFERRED]
  docs/agent-protocol.md → internal/proto/config.go
- `A node's agent as a Swarm service` --references--> `checkStackSample()`  [INFERRED]
  docs/security.md → deploy/samples_test.go
- `The host firewall` --references--> `TestForwardingPolicies()`  [INFERRED]
  docs/security.md → internal/agent/firewall/firewall_test.go
- `Several meshes on one host` --references--> `TestTwoMeshes()`  [INFERRED]
  docs/security.md → test/e2e/meshes_test.go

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

## Communities (149 total, 33 thin omitted)

### Community 0 - "ui/ui_test.go"
Cohesion: 0.08
Nodes (19): linkDNS, DNSRecord, FirewallRule, Node, logsData, inspected, listed, ChallengeEvent (+11 more)

### Community 1 - "WGKey"
Cohesion: 0.13
Nodes (50): rig, TestProxyLoopAppliesAgain(), TestRetryUDPRequest(), NewHost(), NewRoutes(), IsStepError(), New(), failed() (+42 more)

### Community 2 - "io.Writer"
Cohesion: 0.09
Nodes (37): TestNodeStateDead(), TestPrintEnrollmentInTheLocalZone(), printExit(), setupFirewallShow(), setupIPv6(), printMesh(), setupMeshAdd(), setupMeshRemove() (+29 more)

### Community 3 - "Schedule"
Cohesion: 0.11
Nodes (15): Matrix, MatrixCell, The mesh firewall, PolicyRule, Schedule, Clock(), Window, Schedule() (+7 more)

### Community 4 - "htmx.min.js"
Cohesion: 0.08
Nodes (103): A(), Ae(), an(), at(), B(), Be(), bn(), bt() (+95 more)

### Community 5 - "Name"
Cohesion: 0.18
Nodes (19): check(), ParseRole(), newNode(), validateSet(), settingInt(), ToSnapshot(), IPv6(), plain6() (+11 more)

### Community 6 - "meshctl — Design Spec"
Cohesion: 0.09
Nodes (23): 10. Requirements, 11. CLI reference, 12. Deployment, 13. Build, 14. Swarm notes (informational, not managed by meshctl), 15. Milestones, 16. Open questions, 1. Problem (+15 more)

### Community 7 - "segResolver"
Cohesion: 0.17
Nodes (9): hosts(), Overlaps(), parseSpans(), TestOverlaps(), Segmentation, segResolver, SegZone, span (+1 more)

### Community 8 - "dev.sh"
Cohesion: 0.14
Nodes (31): finish(), has_linux_docker(), log_init(), logline(), main(), NO_COLOR, dev.sh script, build_image() (+23 more)

### Community 9 - "dev.ps1"
Cohesion: 0.15
Nodes (34): Get-HostArch(), Get-HostOs(), Get-Log(), Get-Now(), Get-Text(), Invoke-TrivyImage(), Build-Image(), Build-One() (+26 more)

### Community 10 - "fakeServer"
Cohesion: 0.11
Nodes (9): fakeServer, signed(), ETag(), NamesRequest, WriteRetry(), Definitive(), SignRefusal(), TestSignedRefusals() (+1 more)

### Community 11 - "deploy_test.go"
Cohesion: 0.27
Nodes (15): TestInstallChangesOnlyTheMarkers(), TestInstallGolden(), TestInstallParses(), TestInstallPS1Parses(), TestInstallRefusesHostileValues(), testParams(), TestPS1ScriptsCheckTheirVariables(), TestPS1ScriptsKeepToTheirBlock() (+7 more)

### Community 12 - "relay_test.go"
Cohesion: 0.17
Nodes (26): NewClient(), TestClientApply(), TestClientCarriesDatagrams(), TestClientDialsAgainAfterALoss(), TestClientWaitsBeforeDiallingAgain(), clientTLS(), addrOf(), closedByPeer() (+18 more)

### Community 14 - "Session"
Cohesion: 0.11
Nodes (8): Session, listOf(), meshChanged(), atoi(), changed(), actor(), dnsData, recordForm

### Community 15 - "`internal/server/api`"
Cohesion: 0.06
Nodes (108): brokenStream, `internal/server/api`, cli(), ErrorMessage(), adminCall(), TestAdminAddIssuesAToken(), TestAdminAddRefusesBadInput(), TestAdminClientOverTheSocket() (+100 more)

### Community 16 - "api"
Cohesion: 0.10
Nodes (14): api, hostFamilies(), decodeJSON(), readBody(), writeJSON(), readSums(), containerAddr(), notContainerAddr() (+6 more)

### Community 17 - "Net"
Cohesion: 0.23
Nodes (5): ensureAddr(), Net, Rule, syncDropped(), syncRules()

### Community 18 - "planner_test.go"
Cohesion: 0.05
Nodes (75): PlanError, Add a topology rule, `internal/server/planner`, peer(), Policy, TestCheckRequested(), TestRangeFor(), Check() (+67 more)

### Community 19 - "net/netip.AddrPort"
Cohesion: 0.12
Nodes (14): dialing, resolver, bindBoth(), bindPair(), serve(), Listen(), dial(), isPipe() (+6 more)

### Community 20 - "Agent (`internal/agent/...`)"
Cohesion: 0.18
Nodes (31): fakeRunner, atLeast(), appliedHost(), encodeCalls(), freshHost(), golden(), newFirewall(), policyInfo() (+23 more)

### Community 21 - "Sync"
Cohesion: 0.10
Nodes (19): Policy, mutate(), Desired(), Policy, Route, Rule, Priorities(), SlotOf() (+11 more)

### Community 22 - "net/netip.Prefix"
Cohesion: 0.07
Nodes (31): Routes, NewTable(), compare(), Desired(), Table, Sync(), prefixes(), TestDesiredSkipsTheDefaultRoutesAndDuplicates() (+23 more)

### Community 24 - "log/slog.Logger"
Cohesion: 0.09
Nodes (15): Failover, hubMove, hubState, hitWindow, waitApplied(), Exec, NewUserspace(), NewUserspace() (+7 more)

### Community 25 - "ui"
Cohesion: 0.08
Nodes (20): 17. Amendments, TestCookieAndCSRF(), ClearCookie(), CookieValue(), SetCookie(), before(), phoneState(), message() (+12 more)

### Community 26 - "sync.Mutex"
Cohesion: 0.15
Nodes (8): stallProxy, dial(), fits(), readFrame(), unmapped(), Client, listener, tunnel

### Community 27 - "Snapshot"
Cohesion: 0.11
Nodes (22): Contents, `internal/server/versions`, `internal/tools/vulnjudge`, Test catalogue, restoredKeepalive(), snapNode(), Compare(), describeDNS() (+14 more)

### Community 28 - "SignedBody"
Cohesion: 0.27
Nodes (3): bodyMessage(), SignedBody, refusalMessage()

### Community 29 - "Command reference"
Cohesion: 0.05
Nodes (43): Command reference, Contents, meshctl agent join, meshctl agent reset, meshctl agent run, meshctl control, meshctl dns, meshctl exit (+35 more)

### Community 30 - "Operations"
Cohesion: 0.11
Nodes (18): 10. Backups, 11. When the control plane is down, 12. Troubleshooting, 13. Upgrading, 1. Run the control plane (Dokploy), 2. Enroll the hub nodes, 3. Swarm over the mesh, 4. Spokes and exits (+10 more)

### Community 31 - "harness"
Cohesion: 0.08
Nodes (6): countingDB, harness, policyNames(), describeSegmentation(), SegGroup, SegObject

### Community 32 - "runner"
Cohesion: 0.05
Nodes (16): pendingApply, runner, safeApply, Engine, Result, rxSeen, kick(), oneLine() (+8 more)

### Community 33 - "IPNet"
Cohesion: 0.08
Nodes (15): Status, One image, two modes, AddrPort(), IPNet(), Prefix(), TestAddrPort(), TestPrefixRoundTrip(), TestPrefixUnmapsIPv4() (+7 more)

### Community 34 - "Container"
Cohesion: 0.13
Nodes (11): fakeRuntime, newFakeRuntime(), clip(), Ring, Container, Of(), TestOf(), TestOfCapsTheNames() (+3 more)

### Community 35 - "agent/agent_test.go"
Cohesion: 0.09
Nodes (72): rig, enroll(), enrollAs(), eventually(), freePort(), joinedTo(), newDir(), newFakeServer() (+64 more)

### Community 36 - "Agent (`internal/agent/...`)"
Cohesion: 0.03
Nodes (83): Agent (`internal/agent/...`), TestOneLine(), TestReportKeepsToTheServersLimits(), TestRestartNeedsAConfig(), Sysctl, pfx(), TestConfigureHasKernelSemantics(), TestKernelHoldsOneTable() (+75 more)

### Community 37 - "`internal/server/auth`"
Cohesion: 0.11
Nodes (31): rig, `internal/server/auth`, New(), newRig(), TestAccountChangesEndSessions(), TestAccountManagementValidates(), TestAdminsAndGrants(), TestChangePassword() (+23 more)

### Community 38 - "`cmd/meshctl`"
Cohesion: 0.09
Nodes (53): TestAgentRunRuntimeSocket(), enroll(), passwords(), runWith(), shortDir(), startAdmin(), TestAgentJoinTakesTheTokenFromTheEnvironment(), TestAgentLog() (+45 more)

### Community 39 - "client/client_test.go"
Cohesion: 0.08
Nodes (54): Options, ticketServer, New(), newPinging(), newClient(), newStallProxy(), TestADeadConnectionIsReplaced(), TestConfigHonoursTheETag() (+46 more)

### Community 40 - ".exec"
Cohesion: 0.09
Nodes (7): newUUID(), mustAffect(), boolInt(), classify(), changed(), Session, Machine

### Community 41 - "`internal/server/store`"
Cohesion: 0.07
Nodes (76): TestNodePhone(), TestNodeShowAnEnrolledServer(), TestNodeRetryUDP(), `internal/server/store`, TestReconcilerVersionsOnlyRealChanges(), TestKeyHistory(), TestKeyHistoryErrors(), TestRestoreKeepsWhatTheNodeBrought() (+68 more)

### Community 42 - "Host"
Cohesion: 0.05
Nodes (39): routedHost, link, blockingHost, exitHost, bypass(), TestTCPFallbackEnds(), Host, TestLinksAddressesAndFailures() (+31 more)

### Community 43 - "netlinkNet"
Cohesion: 0.12
Nodes (9): netlinkNet, blackhole(), dropRoute(), dump(), family(), prefixOf(), proxy(), TestKernelShapes() (+1 more)

### Community 44 - "Sync"
Cohesion: 0.12
Nodes (32): Sysctls, NewNet(), TestTeardownFakes(), TestForHostWithoutIPv6(), Gateway(), Guard(), Owned(), Remove() (+24 more)

### Community 45 - "DNS"
Cohesion: 0.10
Nodes (7): nameServer, DNS, DNS, Want, TestMeshViewValidate(), MeshName, MeshNames()

### Community 46 - "Compile"
Cohesion: 0.13
Nodes (21): TestKernelNeedsPrivilege(), addrs(), addrText(), Compile(), contains(), merged(), ofFamily(), portText() (+13 more)

### Community 47 - "env"
Cohesion: 0.10
Nodes (67): asAdmin(), checkMachineIDFile(), dataHelp(), dirMesh(), givenDir(), installedDir(), joinedAt(), joinFlags() (+59 more)

### Community 49 - "lab"
Cohesion: 0.08
Nodes (22): 5. Day to day, Coverage, End to end -- `test/e2e`, host, lab, stream, TestContainerNetworks(), TestDualStack() (+14 more)

### Community 50 - "User"
Cohesion: 0.10
Nodes (9): scanMesh(), ContainerName, scanNode(), scanAll(), HashToken(), User, scanUser(), Refusal (+1 more)

### Community 51 - "Server"
Cohesion: 0.13
Nodes (8): TCPServer, TCPServer, TestTCPFakes(), dropAll(), certificate(), logger(), TestCertificate(), Server

### Community 52 - "serveRuntime"
Cohesion: 0.20
Nodes (14): TestOpenRuntime(), Detect(), New(), Sockets(), inspectOf(), serveRuntime(), serveRuntimeOn(), TestDetect() (+6 more)

### Community 53 - "exprs"
Cohesion: 0.10
Nodes (17): Contents, Dev script tasks, Developer guide, Goldens, Releases, Toolchain, build(), exprs() (+9 more)

### Community 54 - "testing.T"
Cohesion: 0.05
Nodes (81): Add a web UI page, The web UI's pages (internal/server/ui), `internal/server/ui`, TestDNS(), allowed(), Check(), fakeProgram(), TestCappedKeepsTheHead() (+73 more)

### Community 55 - "RenderSample"
Cohesion: 0.20
Nodes (15): SampleParams, Sample, NodeSamples(), docWithSamples(), parseSample(), TestContainersDocSamples(), TestNodeSamples(), TestSampleImage() (+7 more)

### Community 57 - "Client"
Cohesion: 0.13
Nodes (7): Client, Session, apiError(), clip(), NamesResponse, ValidChallenge(), DroppedName

### Community 58 - ".AddMesh"
Cohesion: 0.08
Nodes (29): AdminClient, DNSEntry, MeshAddRequest, MeshInfo, MeshList, meshSpace, MeshUpdate, NameEntry (+21 more)

### Community 60 - "meshDNS"
Cohesion: 0.22
Nodes (24): same(), answerOf(), ask(), meshDNS(), newRegistrar(), query(), TestNewZoneRejects(), TestSameRegistration() (+16 more)

### Community 61 - "`internal/validate`"
Cohesion: 0.08
Nodes (27): Security invariants, `internal/validate`, TestTimestamp(), TestTimeZone(), Timestamp(), Arg(), DataDir(), PipePath() (+19 more)

### Community 62 - "logs"
Cohesion: 0.47
Nodes (4): decode(), Logs, logs(), reply()

### Community 63 - "Firewall"
Cohesion: 0.09
Nodes (16): Firewall, Rechecker, watchingFirewall, Add an apply step, applied, Firewall, policy, Firewall (+8 more)

### Community 64 - "Agent protocol"
Cohesion: 0.15
Nodes (13): Agent protocol, Apply (agent), Container names, Contents, Errors, Join, Local API, Mesh view (+5 more)

### Community 65 - "net/netip.Addr"
Cohesion: 0.08
Nodes (24): network, hostAddrs, nameTable, zone, Config and events, TestIsPublic(), gateway(), host() (+16 more)

### Community 66 - "PhoneConfig"
Cohesion: 0.21
Nodes (16): Keys and tokens, `internal/server/phone`, Hub(), joinSet(), NewKey(), Render(), aliceKey(), dualPhone() (+8 more)

### Community 67 - "UI"
Cohesion: 0.09
Nodes (18): asset(), hostOf(), New(), oldest(), golden(), TestDashboard(), validOrNot(), bytesize() (+10 more)

### Community 68 - "api.NodeInfo"
Cohesion: 0.09
Nodes (19): CopyInfo, live, NodeDetail, NodeList, PeerInfo, PhoneProfile, TestStatusReportValidate(), validStatus() (+11 more)

### Community 69 - "netlinkPolicy"
Cohesion: 0.18
Nodes (9): Family, netlinkPolicy, dump(), family(), owned(), TestKernelShapes(), TestOwnsOnlyItsPriorities(), toRoute() (+1 more)

### Community 70 - "Security"
Cohesion: 0.13
Nodes (15): A node's agent as a Swarm service, Changes a node asks for, Container-mode agent, Contents, DNS, Interfaces the agent did not create, Security, Several meshes on one host (+7 more)

### Community 71 - "fetchwintun/main_test.go"
Cohesion: 0.24
Nodes (15): `internal/tools/fetchwintun`, Pin, Sum(), download(), extract(), fetch(), main(), run() (+7 more)

### Community 72 - "embed.go"
Cohesion: 0.41
Nodes (10): ComposeControl(), InstallParams, RenderInstall(), RenderInstallPS1(), renderPS1(), RenderReinstall(), RenderReinstallPS1(), renderShell() (+2 more)

### Community 73 - "rulesFor"
Cohesion: 0.18
Nodes (18): nrpt, nrptRule, desired(), domainName(), fromRules(), keyPart(), nrptKey(), ownedKey() (+10 more)

### Community 74 - "meshctl/docs_test.go"
Cohesion: 0.09
Nodes (37): agentCommands(), argSynopsis(), commands(), flagName(), newFlags(), parseArgs(), parseFlags(), parsePrefixes() (+29 more)

### Community 75 - "Hub"
Cohesion: 0.15
Nodes (8): Change, Hub, Result, Stream, subscription, Handlers, ConfigEvent, UDPRetryEvent

### Community 76 - "Containers"
Cohesion: 0.14
Nodes (14): 1. The mesh network, once per host, 2. The agent, 3. A service on the mesh, 4. Docker Desktop on Windows, A client node on the host network, A host-mode node's containers, Choosing how to run each node, Container mode (+6 more)

### Community 77 - "otherPolicy"
Cohesion: 0.18
Nodes (3): IPv6Host, otherPolicy, V6Support

### Community 78 - ".readJSON"
Cohesion: 0.22
Nodes (3): Host, Refused, Session

### Community 79 - "service_windows_test.go"
Cohesion: 0.12
Nodes (8): Name(), TestNoWindowsServiceHere(), RunWindowsService(), executes(), TestHandlerReportsAFailedRun(), TestHandlerStopsTheAgent(), TestNotAService(), handler

### Community 80 - "resolved"
Cohesion: 0.20
Nodes (8): Domain, fakeRegistrar, linkDomain, Registration, resolved, classify(), foreignNetns(), TestClassifyBusErrors()

### Community 81 - "`internal/proto`"
Cohesion: 0.06
Nodes (50): Determinism and goldens, `internal/proto`, TestEventsDeliversConfigEvents(), NewPolicy(), NewPolicy(), NewPolicy(), compile(), dualPolicy() (+42 more)

### Community 84 - ".renderPolicies"
Cohesion: 0.07
Nodes (25): anyText(), listText(), newPolicyForm(), objectRows(), readPolicyForm(), readZoneForm(), ruleRows(), scheduleText() (+17 more)

### Community 85 - "ConfigKey"
Cohesion: 0.22
Nodes (14): Shared fixtures -- `internal/testfix`, sign(), TestAnswersMustBeSigned(), TestMeshIsCheckedBeforeUse(), TestCachesAreCheckedWithThePinnedKey(), TestConfigCacheKeepsThePrevious(), TestEnrollmentRoundTrip(), TestMeshCache() (+6 more)

### Community 86 - "Service"
Cohesion: 0.14
Nodes (8): Registrar, Service, Start, stop and remove an agent, New(), NewRegistrar(), NewRegistrar(), NewRegistrar(), exchange()

### Community 87 - "File"
Cohesion: 0.16
Nodes (10): agentLog(), main(), ttyPassword(), OpenFile(), TestFileRotates(), lockFile(), unlockFile(), lockFile() (+2 more)

### Community 89 - "archtest.go"
Cohesion: 0.23
Nodes (11): Rule, Violation, Packages, and which way they may import, `internal/archtest`, Check(), importsOf(), ModuleRoot(), TestCheckerCatchesViolations() (+3 more)

### Community 90 - "7. Agent"
Cohesion: 0.25
Nodes (8): 7.1 WireGuard backend, 7.2 Routes, 7.3 Exit switching (spokes), 7.4 DNS, 7.5 Firewall rendering, 7.6 Local UI, 7.7 Platform packaging, 7. Agent

### Community 91 - "LocalStatus"
Cohesion: 0.11
Nodes (14): Client, Handler(), refusal(), LocalMesh, LocalStatus, UIToken, Funcs, dashboardData (+6 more)

### Community 92 - "AddrEntry"
Cohesion: 0.16
Nodes (11): Service, mergePorts(), mergeServices(), AddrEntry(), Ref(), ServiceEntry(), TestAddrEntry(), TestAddrRangePrefix() (+3 more)

### Community 93 - "WriteAtomic"
Cohesion: 0.18
Nodes (9): `internal/fsutil`, renameRetrying(), syncDir(), TestRenameRetrying(), TestTransientRename(), TestWriteAtomicReplacesAFileThatIsOpen(), TestWriteAtomicReplacesAndLeavesNoTempFiles(), WriteAtomic() (+1 more)

### Community 94 - "deploy_test.go"
Cohesion: 0.19
Nodes (21): checkPosture(), controlEnv(), hereDoc(), keys(), mustRead(), runScript(), sameSet(), service() (+13 more)

### Community 95 - "Run"
Cohesion: 0.08
Nodes (31): Deps, Route, route, Add a command, Add a database migration, Add a validator, Add an agent API route, Extending the code (+23 more)

### Community 96 - "state.Dir"
Cohesion: 0.15
Nodes (4): open(), Pinned, JoinRecord, Local

### Community 97 - "fail"
Cohesion: 0.27
Nodes (13): Endpoint6(), PeerEndpoint(), TestIPv6Grammar(), Endpoint(), fail(), Key32(), LocalToken(), mask() (+5 more)

### Community 98 - "userspace"
Cohesion: 0.08
Nodes (4): defaultInterface(), DefaultRouter, userspace, wgdev

### Community 99 - ".BeginEnrollment"
Cohesion: 0.24
Nodes (6): Config, DB, Sealer, aad(), newTOTPKey(), TestNewTOTPKeyRebuildsAStoredSecret()

### Community 100 - "Run"
Cohesion: 0.06
Nodes (43): Deps, Deps, MeshFirewall, Sysctls, source, hostname(), meshKey(), Reset() (+35 more)

### Community 101 - "Runtime"
Cohesion: 0.31
Nodes (3): clip(), meshFilter(), Runtime

### Community 102 - ".Login"
Cohesion: 0.20
Nodes (12): Access, Params, Pending, insertUser(), CheckPassword(), DefaultParams(), HashPassword(), TestHashUsesTheSpecParameters() (+4 more)

### Community 104 - "install"
Cohesion: 0.33
Nodes (5): NewUserspace(), Ensure(), install(), TestEnsureWithoutABundle(), TestInstall()

### Community 105 - "time.Time"
Cohesion: 0.09
Nodes (14): replayCache, failures, Lockout, LockoutError, ago(), meshSeen(), serves(), CanonicalRequest() (+6 more)

### Community 106 - "Service"
Cohesion: 0.11
Nodes (11): resetTOTP(), fullExpiry(), Service, keepAdmin(), load(), session(), hashCookie(), newSecret() (+3 more)

### Community 107 - "contents_test.go"
Cohesion: 0.57
Nodes (6): docFiles(), heading(), slug(), TestDocsOpenWithContents(), TestWithContents(), withContents()

### Community 108 - "errorf"
Cohesion: 0.06
Nodes (50): Actor, apiError, MeshSetRequest, Nodes, PhoneRequest, RecordRequest, SettingsRequest, addIPv6() (+42 more)

### Community 109 - "samples_test.go"
Cohesion: 0.30
Nodes (12): block, checkComposeSample(), checkKubeSample(), checkRunSample(), checkStackSample(), dig(), docBlocks(), mountsMachineID() (+4 more)

### Community 110 - "meshctl"
Cohesion: 0.29
Nodes (7): Building, Contents, Documentation, How it fits together, meshctl, Quick start, Status

### Community 112 - "io.Reader"
Cohesion: 0.22
Nodes (6): watchdog, readHello(), TestHello(), ReadSegmentation(), Config, Funcs

### Community 113 - "IP"
Cohesion: 0.28
Nodes (8): validateMeshNames(), IP(), DNSName(), Domains(), TestDNSName(), TestDomains(), TestZone(), Zone()

### Community 114 - "ServerURL"
Cohesion: 0.25
Nodes (5): Hostname(), isLoopbackHost(), ServerURL(), TestHostnameFoldsCase(), TestServerURL()

### Community 116 - "github.com/hafio/vpn-mesh-utility/internal/server/store.Segmentation"
Cohesion: 0.33
Nodes (5): segLiteral, segDoc, segLiterals(), plannerSegmentation(), PolicyZone()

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
Nodes (43): TestImportIntoAMesh(), `internal/server` and `internal/server/export`, Document, FromSnapshot(), Read(), dualSnapshot(), legacy(), snapshot() (+35 more)

### Community 122 - "printStatus"
Cohesion: 0.50
Nodes (4): dnsLine(), ago(), bytesize(), printStatus()

### Community 124 - "context.Context"
Cohesion: 0.06
Nodes (27): IPv6Request, IPv6View, NodeAddRequest, NodeSetRequest, ReachRequest, SegmentView, UDPRetryAsk, UDPRetryResult (+19 more)

### Community 128 - "CLAUDE.md"
Cohesion: 0.40
Nodes (4): graphify, Style, What this repo is, You do not run the gates

### Community 130 - "Slot"
Cohesion: 0.11
Nodes (16): TestPolicyHasKernelSemantics(), Holder(), Taken(), TestHolder(), NewKernel(), NewKernel(), adapterPart(), adapterSlot() (+8 more)

### Community 134 - "exprs"
Cohesion: 0.11
Nodes (7): Kernel, conn(), Chain, Enforcer, Kernel, nftKernel, noKernel

## Knowledge Gaps
- **2 isolated node(s):** `github.com/hafio/vpn-mesh-utility`, `NO_COLOR`
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 443 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **33 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Command reference` connect `Command reference` to `README.md`, `meshctl/docs_test.go`?**
  _High betweenness centrality (0.038) - this node is a cross-community bridge._
- **Are the 318 inferred relationships involving `Agent (`internal/agent/...`)` (e.g. with `.SetFail()` and `TestCleanHostname()`) actually correct?**
  _`Agent (`internal/agent/...`)` has 318 INFERRED edges - model-reasoned connections that need verification._
- **What connects `github.com/hafio/vpn-mesh-utility`, `NO_COLOR` to the rest of the system?**
  _2 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `ui/ui_test.go` be split into smaller, more focused modules?**
  _Cohesion score 0.07618039517577624 - nodes in this community are weakly interconnected._
- **Why does `TestCommandsDoc()` connect `meshctl/docs_test.go` to ``cmd/meshctl``, `Command reference`, `testing.T`?**
  _High betweenness centrality (0.037) - this node is a cross-community bridge._
- **Should `WGKey` be split into smaller, more focused modules?**
  _Cohesion score 0.12594268476621417 - nodes in this community are weakly interconnected._
- **Why does `ui` connect `ui` to `ui/ui_test.go`, `UI`, `Security`, `fakeServer`, `Session`, `.renderPolicies`, `.renderVersion`, `.AddMesh`, `Operations`?**
  _High betweenness centrality (0.024) - this node is a cross-community bridge._