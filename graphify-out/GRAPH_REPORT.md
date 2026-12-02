# Graph Report - vpn-mesh-utility  (2026-12-02)

## Corpus Check
- 367 files · ~461,475 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 22 file(s) not represented in the graph (top: .tmpl 16, (none) 5, .service 1)

## Summary
- 4372 nodes · 21837 edges · 148 communities (121 shown, 27 thin omitted)
- Extraction: 85% EXTRACTED · 15% INFERRED · 0% AMBIGUOUS · INFERRED: 3295 edges (avg confidence: 0.87)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `40458994`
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
- Session
- newHarness
- api
- Net
- planner_test.go
- NodeConfig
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
- joinFlags
- Container
- agent/agent_test.go
- Agent (`internal/agent/...`)
- `internal/server/auth`
- testing.T
- client/client_test.go
- .exec
- store_test.go
- Host
- netlinkNet
- Sync
- serve
- services
- env
- lab
- .query
- Store
- serveRuntime
- wgdev
- `internal/server/ui`
- RenderSample
- Nodes
- Client
- .AddMesh
- `internal/server/api`
- meshDNS
- .Reach
- TestPageGoldens
- Firewall
- Agent protocol
- net/netip.Addr
- .Restore
- UI
- liveness
- netlinkPolicy
- Security
- fetchwintun/main_test.go
- embed.go
- rulesFor
- meshctl/docs_test.go
- rig
- Containers
- otherPolicy
- .readJSON
- service_windows.go
- resolved
- Policy
- otherNet
- MeshChange
- .renderPolicies
- `internal/server/auth`
- Service
- File
- .InsertNode
- .nodeView
- 7. Agent
- LocalStatus
- nameTable
- WriteAtomic
- deploy_test.go
- Run
- state.Dir
- PublishNames
- userspace
- hostid.go
- state_test.go
- Table
- HashPassword
- install
- time.Time
- Service
- contents_test.go
- errorf
- samples_test.go
- meshctl
- wgdev
- Agent service (systemd)
- NewHub
- toAPIError
- 6. Control plane
- Store
- 8. Server
- copy
- versionData
- forms.js
- `internal/server` and `internal/server/export`
- socketFlags
- versions.Diff
- .do
- AuditEntry
- TestMain
- newEmptyRig
- connection
- TestQRCode
- Slot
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
1. `Agent (`internal/agent/...`)` - 317 edges
2. `ui` - 110 edges
3. ``internal/server/api`` - 105 edges
4. `ServerConfig()` - 91 edges
5. `Session` - 85 edges
6. `Slot` - 82 edges
7. `newHarness()` - 75 edges
8. `env` - 74 edges
9. `api` - 61 edges
10. `NodeConfig` - 60 edges

## Surprising Connections (you probably didn't know these)
- `Mesh view` --references--> `NodeConfig`  [INFERRED]
  docs/agent-protocol.md → internal/proto/config.go
- `2. Enroll the hub nodes` --references--> `ui`  [INFERRED]
  docs/operations.md → internal/server/ui/pages.go
- `The host firewall` --references--> `TestForwardingPolicies()`  [INFERRED]
  docs/security.md → internal/agent/firewall/firewall_test.go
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

## Communities (148 total, 27 thin omitted)

### Community 0 - "ui/ui_test.go"
Cohesion: 0.08
Nodes (19): linkDNS, DNSRecord, FirewallRule, Node, logsData, inspected, listed, ChallengeEvent (+11 more)

### Community 1 - "WGKey"
Cohesion: 0.12
Nodes (52): rig, Determinism and goldens, TestProxyLoopAppliesAgain(), TestTCPFallbackEnds(), NewHost(), NewRoutes(), IsStepError(), New() (+44 more)

### Community 2 - "flag.FlagSet"
Cohesion: 0.19
Nodes (32): setupFirewallApply(), setupFirewallCheck(), setupFirewallShow(), setupIPv6(), setupMeshAdd(), setupMeshList(), setupMeshRemove(), setupMeshSet() (+24 more)

### Community 3 - "Schedule"
Cohesion: 0.11
Nodes (15): Matrix, MatrixCell, The mesh firewall, PolicyRule, Schedule, Clock(), Window, Schedule() (+7 more)

### Community 4 - "htmx.min.js"
Cohesion: 0.08
Nodes (103): A(), Ae(), an(), at(), B(), Be(), bn(), bt() (+95 more)

### Community 5 - "Name"
Cohesion: 0.06
Nodes (72): Security invariants, `internal/validate`, check(), ParseRole(), validateMeshNames(), newNode(), validateSet(), meshCIDR() (+64 more)

### Community 6 - "meshctl — Design Spec"
Cohesion: 0.11
Nodes (18): 10. Requirements, 11. CLI reference, 12. Deployment, 13. Build, 14. Swarm notes (informational, not managed by meshctl), 15. Milestones, 16. Open questions, 1. Problem (+10 more)

### Community 7 - "segResolver"
Cohesion: 0.14
Nodes (12): Service, hosts(), mergePorts(), mergeServices(), parseSpans(), PrefixRange(), portRange, Segmentation (+4 more)

### Community 8 - "dev.sh"
Cohesion: 0.14
Nodes (31): finish(), has_linux_docker(), log_init(), logline(), main(), NO_COLOR, dev.sh script, build_image() (+23 more)

### Community 9 - "dev.ps1"
Cohesion: 0.15
Nodes (34): Get-HostArch(), Get-HostOs(), Get-Log(), Get-Now(), Get-Text(), Invoke-TrivyImage(), Build-Image(), Build-One() (+26 more)

### Community 10 - "fakeServer"
Cohesion: 0.13
Nodes (6): fakeServer, signed(), decode(), reply(), NamesRequest, writeHTML()

### Community 11 - "deploy_test.go"
Cohesion: 0.27
Nodes (15): TestInstallChangesOnlyTheMarkers(), TestInstallGolden(), TestInstallParses(), TestInstallPS1Parses(), TestInstallRefusesHostileValues(), testParams(), TestPS1ScriptsCheckTheirVariables(), TestPS1ScriptsKeepToTheirBlock() (+7 more)

### Community 12 - "relay_test.go"
Cohesion: 0.17
Nodes (27): NewClient(), TestClientApply(), TestClientCarriesDatagrams(), TestClientDialsAgainAfterALoss(), TestClientWaitsBeforeDiallingAgain(), clientTLS(), addrOf(), closedByPeer() (+19 more)

### Community 14 - "Session"
Cohesion: 0.12
Nodes (10): Session, listOf(), meshChanged(), atoi(), changed(), versionNumber(), message(), actor() (+2 more)

### Community 15 - "newHarness"
Cohesion: 0.11
Nodes (36): adminCall(), TestAdminAddIssuesAToken(), TestAdminAddRefusesBadInput(), TestAdminClientOverTheSocket(), TestAdminContainerMode(), TestAdminErrorCodes(), TestAdminPlanErrorsChangeNothing(), TestAdminSetClearsReferences() (+28 more)

### Community 16 - "api"
Cohesion: 0.09
Nodes (10): api, hostFamilies(), decodeJSON(), readBody(), writeJSON(), readSums(), errSession(), newSecret() (+2 more)

### Community 17 - "Net"
Cohesion: 0.17
Nodes (6): ensureAddr(), Net, Rule, Remove(), syncDropped(), syncRules()

### Community 18 - "planner_test.go"
Cohesion: 0.05
Nodes (77): PlanError, Add a topology rule, `internal/server/planner`, activeAt(), zoneOf(), TestCheckRequested(), TestRangeFor(), Check() (+69 more)

### Community 19 - "NodeConfig"
Cohesion: 0.08
Nodes (12): dialing, Engine, Result, rxSeen, forHost(), proxied(), Desired(), withDomains() (+4 more)

### Community 20 - "Agent (`internal/agent/...`)"
Cohesion: 0.19
Nodes (30): fakeRunner, appliedHost(), encodeCalls(), freshHost(), golden(), newFirewall(), policyInfo(), removable() (+22 more)

### Community 21 - "Sync"
Cohesion: 0.15
Nodes (9): Policy, mutate(), Desired(), Policy, Route, Rule, Sync(), TestSyncWithoutIPv6PolicyRouting() (+1 more)

### Community 22 - "net/netip.Prefix"
Cohesion: 0.08
Nodes (31): Routes, index(), route(), compare(), luidOf(), onLink(), samePrefixes(), SortPrefixes() (+23 more)

### Community 24 - "log/slog.Logger"
Cohesion: 0.06
Nodes (21): Deps, Deps, Firewall, MeshFirewall, Rechecker, Sysctls, watchingFirewall, Add an apply step (+13 more)

### Community 25 - "ui"
Cohesion: 0.08
Nodes (15): 17. Amendments, TestCookieAndCSRF(), ClearCookie(), CookieValue(), SetCookie(), group(), before(), bytesize() (+7 more)

### Community 26 - "sync.Mutex"
Cohesion: 0.06
Nodes (20): syncBuffer, TCPClient, TCPServer, TCPClient, TCPServer, stallProxy, TestTCPFakes(), dial() (+12 more)

### Community 27 - "Snapshot"
Cohesion: 0.13
Nodes (20): `internal/server/versions`, DecodeSnapshot(), restoredKeepalive(), TestDecodeSnapshotRefusesUnknownShapes(), Compare(), describeDNS(), fields(), fingerprint() (+12 more)

### Community 28 - "SignedBody"
Cohesion: 0.27
Nodes (3): bodyMessage(), SignedBody, refusalMessage()

### Community 29 - "Command reference"
Cohesion: 0.05
Nodes (42): Command reference, Contents, meshctl agent join, meshctl agent reset, meshctl agent run, meshctl control, meshctl dns, meshctl exit (+34 more)

### Community 30 - "Operations"
Cohesion: 0.11
Nodes (18): 10. Backups, 11. When the control plane is down, 12. Troubleshooting, 13. Upgrading, 1. Run the control plane (Dokploy), 2. Enroll the hub nodes, 3. Swarm over the mesh, 4. Spokes and exits (+10 more)

### Community 32 - "runner"
Cohesion: 0.09
Nodes (7): pendingApply, runner, safeApply, kick(), oneLine(), drain(), TestSafeApplyStateMachine()

### Community 33 - "joinFlags"
Cohesion: 0.14
Nodes (27): asAdmin(), dataHelp(), dirMesh(), installedDir(), joinedAt(), joinFlags(), machineIDFlag(), meshDir() (+19 more)

### Community 34 - "Container"
Cohesion: 0.09
Nodes (10): fakeRuntime, clip(), Ring, Container, clip(), Source, meshFilter(), ContainerName (+2 more)

### Community 35 - "agent/agent_test.go"
Cohesion: 0.08
Nodes (80): rig, Shared fixtures -- `internal/testfix`, enroll(), enrollAs(), eventually(), freePort(), joinedTo(), newDir() (+72 more)

### Community 36 - "Agent (`internal/agent/...`)"
Cohesion: 0.03
Nodes (100): Agent (`internal/agent/...`), TestJoinValidatesBeforeCallingTheServer(), TestOneLine(), TestReportKeepsToTheServersLimits(), TestRestartNeedsAConfig(), TestKernelHoldsOneTable(), TestLinksAddressesAndFailures(), TestPolicyHasKernelSemantics() (+92 more)

### Community 37 - "`internal/server/auth`"
Cohesion: 0.19
Nodes (15): rig, newRig(), TestAccountChangesEndSessions(), TestChangePassword(), TestEnrolmentReusesItsSecretAndPeekDoesNotSlide(), TestLoginLocksOutAfterFiveFailures(), TestLoginRefusals(), TestLoginUpgradesAnOldHash() (+7 more)

### Community 38 - "testing.T"
Cohesion: 0.05
Nodes (97): TestAgentRunRuntimeSocket(), shortDir(), startAdmin(), TestAgentJoinTakesTheTokenFromTheEnvironment(), TestAgentLog(), TestAgentReset(), TestAgentRunNeedsAJoin(), TestBytesize() (+89 more)

### Community 39 - "client/client_test.go"
Cohesion: 0.04
Nodes (93): Options, ticketServer, `internal/proto`, Join(), New(), newPinging(), newClient(), newStallProxy() (+85 more)

### Community 40 - ".exec"
Cohesion: 0.05
Nodes (11): mustAffect(), ownKeepalive(), boolInt(), classify(), HashToken(), changed(), Session, Machine (+3 more)

### Community 41 - "store_test.go"
Cohesion: 0.13
Nodes (47): `internal/server/store`, TestKeyHistory(), TestRestoreKeepsWhatTheNodeBrought(), addMesh(), TestMeshes(), TestMeshesAreApart(), TestNodeIDsAreNeverReused(), TestRecordsStayInTheirMesh() (+39 more)

### Community 42 - "Host"
Cohesion: 0.08
Nodes (11): routedHost, link, exitHost, bypass(), Host, SyncAddrs(), SyncLink(), Change (+3 more)

### Community 43 - "netlinkNet"
Cohesion: 0.09
Nodes (12): netlinkNet, blackhole(), dropRoute(), dump(), family(), prefixOf(), proxy(), TestKernelShapes() (+4 more)

### Community 44 - "Sync"
Cohesion: 0.11
Nodes (38): Sysctls, NewNet(), peer(), pfx(), TestConfigureHasKernelSemantics(), TestNetHasKernelSemantics(), TestTeardownFakes(), TestForHostWithoutIPv6() (+30 more)

### Community 45 - "serve"
Cohesion: 0.15
Nodes (29): brokenStream, joinBody(), postJoin(), serve(), signed(), storeNode(), TestConfigAnswers304ForTheAppliedHash(), TestJoinEnrollsAndConsumesTheToken() (+21 more)

### Community 46 - "services"
Cohesion: 0.32
Nodes (7): addrText(), merged(), portText(), services(), Range, Rule, service

### Community 47 - "env"
Cohesion: 0.18
Nodes (30): checkMachineIDFile(), givenDir(), setupAgentReset(), setupAgentRun(), newLogger(), parsePrefixes(), wantArgs(), setupExit() (+22 more)

### Community 49 - "lab"
Cohesion: 0.06
Nodes (39): Rule, Violation, graphify, Packages, and which way they may import, Style, What this repo is, You do not run the gates, 5. Day to day (+31 more)

### Community 50 - ".query"
Cohesion: 0.13
Nodes (8): freeSlot(), Mesh, newUUID(), scanMesh(), ContainerName, scanNode(), scanAll(), scanner

### Community 51 - "Store"
Cohesion: 0.12
Nodes (15): policyNames(), DefaultPolicy(), joinList(), LegacySegmentation(), splitList(), TestMigrationTurnsRulesIntoPolicies(), testSegmentation(), TestSegmentationRoundTrip() (+7 more)

### Community 52 - "serveRuntime"
Cohesion: 0.20
Nodes (14): TestOpenRuntime(), Detect(), New(), Sockets(), inspectOf(), serveRuntime(), serveRuntimeOn(), TestDetect() (+6 more)

### Community 53 - "wgdev"
Cohesion: 0.12
Nodes (24): intervalElems(), TestIntervalElems(), hexKey(), ParseUAPI(), getAnswer(), hexOf(), pfxs(), TestParseUAPI() (+16 more)

### Community 54 - "`internal/server/ui`"
Cohesion: 0.11
Nodes (35): The web UI's pages (internal/server/ui), `internal/server/ui`, TestFirewallPages(), TestNodeGroupsOnPages(), TestAccessByGrant(), TestHomeWithoutMeshes(), TestMeshPages(), TestPhonePage() (+27 more)

### Community 55 - "RenderSample"
Cohesion: 0.27
Nodes (11): SampleParams, Sample, NodeSamples(), parseSample(), TestNodeSamples(), TestSampleImage(), TestWindowsSamples(), RenderSample() (+3 more)

### Community 56 - "Nodes"
Cohesion: 0.15
Nodes (11): Actor, Enrollment, MeshSetRequest, Nodes, PhoneProfile, PhoneRequest, SettingsRequest, checkName() (+3 more)

### Community 57 - "Client"
Cohesion: 0.11
Nodes (6): Session, apiError(), clip(), NamesResponse, ValidChallenge(), DroppedName

### Community 58 - ".AddMesh"
Cohesion: 0.24
Nodes (11): MeshInfo, meshSpace, MeshUpdate, checkApart(), clash(), freeCIDR(), meshInfo(), spaceOf() (+3 more)

### Community 59 - "`internal/server/api`"
Cohesion: 0.19
Nodes (30): `internal/server/api`, cli(), ErrorMessage(), TestAdminKeepalive(), TestAdminUDPRetry(), SeenLabel(), TestDashboardHealth(), TestContainerNetworksWithIPv6() (+22 more)

### Community 60 - "meshDNS"
Cohesion: 0.16
Nodes (25): same(), answerOf(), ask(), meshDNS(), newRegistrar(), query(), TestNewZoneRejects(), TestSameRegistration() (+17 more)

### Community 61 - ".Reach"
Cohesion: 0.20
Nodes (9): ReachRequest, flowEnd(), flowEnds(), ReachResult, TestTimestamp(), Timestamp(), matrixCell, matrixRow (+1 more)

### Community 62 - "TestPageGoldens"
Cohesion: 0.08
Nodes (23): Add a command, Add a database migration, Add a validator, Add a web UI page, Extending the code, Logs, logs(), New() (+15 more)

### Community 63 - "Firewall"
Cohesion: 0.17
Nodes (11): applied, Firewall, policy, Runner, atLeast(), exitPolicy(), normalize(), relayPolicy() (+3 more)

### Community 64 - "Agent protocol"
Cohesion: 0.15
Nodes (13): Agent protocol, Apply (agent), Container names, Contents, Errors, Join, Local API, Mesh view (+5 more)

### Community 65 - "net/netip.Addr"
Cohesion: 0.07
Nodes (36): network, hostAddrs, Config and events, TestIsPublic(), gateway(), host(), syncProxies(), firstAddr() (+28 more)

### Community 66 - ".Restore"
Cohesion: 0.27
Nodes (4): snapNode(), TestNodeKeepalive(), TestRestoreOfAnOlderSnapshot(), MeshTx

### Community 67 - "UI"
Cohesion: 0.12
Nodes (13): asset(), hostOf(), oldest(), validOrNot(), ago(), bytesize(), meshSeen(), prefsFlash() (+5 more)

### Community 68 - "liveness"
Cohesion: 0.35
Nodes (7): live, liveness(), PeerAlive(), PeerSeen(), quietLimit(), TestPeerAlive(), PeerStat

### Community 69 - "netlinkPolicy"
Cohesion: 0.19
Nodes (8): Family, netlinkPolicy, SlotOf(), dump(), family(), owned(), toRoute(), toRule()

### Community 70 - "Security"
Cohesion: 0.12
Nodes (17): TestSamplesRefuseHostileValues(), A node's container on the host network (the NAS), Changes a node asks for, Container-mode agent, Contents, DNS, Interfaces the agent did not create, Keys and tokens (+9 more)

### Community 71 - "fetchwintun/main_test.go"
Cohesion: 0.20
Nodes (15): `internal/tools/fetchwintun`, Pin, Sum(), download(), extract(), fetch(), main(), run() (+7 more)

### Community 72 - "embed.go"
Cohesion: 0.38
Nodes (9): InstallParams, RenderInstall(), RenderInstallPS1(), renderPS1(), RenderReinstall(), RenderReinstallPS1(), renderShell(), RenderUninstall() (+1 more)

### Community 73 - "rulesFor"
Cohesion: 0.18
Nodes (18): nrpt, nrptRule, desired(), domainName(), fromRules(), keyPart(), nrptKey(), ownedKey() (+10 more)

### Community 74 - "meshctl/docs_test.go"
Cohesion: 0.11
Nodes (32): agentCommands(), argSynopsis(), commands(), flagName(), newFlags(), parseArgs(), parseFlags(), printFlags() (+24 more)

### Community 75 - "rig"
Cohesion: 0.07
Nodes (12): Change, Hub, Reconciler, Result, subscription, blockingHost, capped, NewReconciler() (+4 more)

### Community 76 - "Containers"
Cohesion: 0.12
Nodes (16): docWithSamples(), TestContainersDocSamples(), 1. The mesh network, once per host, 2. The agent, 3. A service on the mesh, 4. Docker Desktop on Windows, A client node on the host network, A host-mode node's containers (+8 more)

### Community 77 - "otherPolicy"
Cohesion: 0.14
Nodes (4): IPv6Host, otherPolicy, Sysctl, V6Support

### Community 78 - ".readJSON"
Cohesion: 0.22
Nodes (3): Host, Refused, Session

### Community 80 - "resolved"
Cohesion: 0.22
Nodes (7): Domain, fakeRegistrar, linkDomain, Registration, resolved, classify(), foreignNetns()

### Community 81 - "Policy"
Cohesion: 0.13
Nodes (28): NewPolicy(), NewPolicy(), NewPolicy(), TestBuildBatch(), TestKernelNeedsPrivilege(), Compile(), compile(), dualPolicy() (+20 more)

### Community 83 - "MeshChange"
Cohesion: 0.13
Nodes (15): RecordRequest, SoleMesh(), errorf(), PickMesh(), MeshChange, meshChange(), movePolicy(), place() (+7 more)

### Community 84 - ".renderPolicies"
Cohesion: 0.09
Nodes (22): anyText(), listText(), newPolicyForm(), objectRows(), readPolicyForm(), readZoneForm(), ruleRows(), scheduleText() (+14 more)

### Community 85 - "`internal/server/auth`"
Cohesion: 0.18
Nodes (15): `internal/server/auth`, New(), TestAccountManagementValidates(), TestAdminsAndGrants(), NewLockout(), TestFailuresOutsideTheWindowAreForgotten(), TestLockoutPerAddress(), TestLockoutPerUsernameAcrossAddresses() (+7 more)

### Community 86 - "Service"
Cohesion: 0.06
Nodes (23): nameServer, DNS, Registrar, resolver, Service, Start, stop and remove an agent, Windows (M5, in progress), DNS (+15 more)

### Community 87 - "File"
Cohesion: 0.10
Nodes (18): CopyInfo, agentLog(), printExit(), main(), printMesh(), udpRetryRow(), printChange(), printEnrollment() (+10 more)

### Community 88 - ".InsertNode"
Cohesion: 0.14
Nodes (4): DNSRecord, nullInt(), nullStr(), Version

### Community 89 - ".nodeView"
Cohesion: 0.16
Nodes (10): Health(), phoneHealth(), SharesLine(), phoneState(), dashboardData, nodeData, nodeForm, nodeRow (+2 more)

### Community 90 - "7. Agent"
Cohesion: 0.25
Nodes (8): 7.1 WireGuard backend, 7.2 Routes, 7.3 Exit switching (spokes), 7.4 DNS, 7.5 Firewall rendering, 7.6 Local UI, 7.7 Platform packaging, 7. Agent

### Community 91 - "LocalStatus"
Cohesion: 0.10
Nodes (14): Client, refusal(), laptop(), LocalMesh, LocalStatus, UIToken, Funcs, dashboardData (+6 more)

### Community 92 - "nameTable"
Cohesion: 0.26
Nodes (3): nameTable, zone, records()

### Community 93 - "WriteAtomic"
Cohesion: 0.18
Nodes (9): `internal/fsutil`, renameRetrying(), syncDir(), TestRenameRetrying(), TestTransientRename(), TestWriteAtomicReplacesAFileThatIsOpen(), TestWriteAtomicReplacesAndLeavesNoTempFiles(), WriteAtomic() (+1 more)

### Community 94 - "deploy_test.go"
Cohesion: 0.26
Nodes (16): checkPosture(), controlEnv(), keys(), mustRead(), runScript(), sameSet(), service(), startHealth() (+8 more)

### Community 95 - "Run"
Cohesion: 0.11
Nodes (26): Deps, Route, route, Add an agent API route, NewNodes(), AdminRoutes(), describe(), New() (+18 more)

### Community 96 - "state.Dir"
Cohesion: 0.16
Nodes (3): Pinned, JoinRecord, Local

### Community 97 - "PublishNames"
Cohesion: 0.19
Nodes (11): DNSEntry, NameEntry, NameSet, compareAddr(), containerAddr(), LoadNames(), notContainerAddr(), PublishNames() (+3 more)

### Community 98 - "userspace"
Cohesion: 0.06
Nodes (9): Status, One image, two modes, AddrPort(), adapterPart(), adapterGUID(), defaultInterface(), DefaultRouter, kernel (+1 more)

### Community 99 - "hostid.go"
Cohesion: 0.39
Nodes (7): source, clean(), first(), fromFile(), sources(), Read(), sources()

### Community 100 - "state_test.go"
Cohesion: 0.09
Nodes (33): TestMeshAddresses(), meshAddresses(), isRefusal(), JoinOnStart(), joinOnStart(), startDir(), TestJoinOnStart(), TestJoinOnStartAsksTheServer() (+25 more)

### Community 101 - "Table"
Cohesion: 0.36
Nodes (5): NewTable(), Table, Sync(), NewTable(), NewTable()

### Community 102 - "HashPassword"
Cohesion: 0.52
Nodes (7): Params, DefaultParams(), HashPassword(), TestHashUsesTheSpecParameters(), TestVerifyPassword(), TestVerifyRefusesMalformedHashes(), VerifyPassword()

### Community 104 - "install"
Cohesion: 0.50
Nodes (3): NewUserspace(), Ensure(), install()

### Community 105 - "time.Time"
Cohesion: 0.06
Nodes (21): Failover, hubMove, hubState, replayCache, failures, hitWindow, Lockout, LockoutError (+13 more)

### Community 106 - "Service"
Cohesion: 0.06
Nodes (32): AdminClient, MeshAddRequest, MeshList, Access, Config, DB, Pending, Sealer (+24 more)

### Community 107 - "contents_test.go"
Cohesion: 0.57
Nodes (6): docFiles(), heading(), slug(), TestDocsOpenWithContents(), TestWithContents(), withContents()

### Community 108 - "errorf"
Cohesion: 0.06
Nodes (46): IPv6Request, IPv6View, NodeDetail, NodeList, PeerInfo, segLiteral, statusDetail, addresses() (+38 more)

### Community 109 - "samples_test.go"
Cohesion: 0.19
Nodes (13): block, checkComposeSample(), checkKubeSample(), checkRunSample(), checkStackSample(), dig(), docBlocks(), mountsMachineID() (+5 more)

### Community 110 - "meshctl"
Cohesion: 0.29
Nodes (7): Building, Contents, Documentation, How it fits together, meshctl, Quick start, Status

### Community 112 - "Agent service (systemd)"
Cohesion: 0.40
Nodes (6): hereDoc(), TestInstallDataDropIn(), TestInstallDataRecord(), TestUnitPosture(), SystemdUnit(), Agent service (systemd)

### Community 113 - "NewHub"
Cohesion: 0.40
Nodes (6): NewHub(), closed(), TestHubDeliversChallenges(), TestHubLatestWins(), TestHubNudgesEveryStream(), TestHubReplacesKicksAndCloses()

### Community 114 - "toAPIError"
Cohesion: 0.40
Nodes (4): apiError, toAPIError(), TestPlanErrorListsTheProblems(), TestRollbackIsANewVersion()

### Community 115 - "6. Control plane"
Cohesion: 0.40
Nodes (5): 6.1 Enrollment, 6.2 Request authentication, 6.3 Config sync, 6.4 Safe apply, 6. Control plane

### Community 116 - "Store"
Cohesion: 0.16
Nodes (10): pickMesh(), TestMigrationMakesMeshOne(), loadMigrations(), insertAt5(), openAt(), TestMigrationGivesTheMeshAUDPRetry(), TestMigrationRenamesServerToHub(), Store (+2 more)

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
Cohesion: 0.06
Nodes (57): watchdog, `internal/server` and `internal/server/export`, `internal/server/phone`, stream, Document, readHello(), FromSnapshot(), Read() (+49 more)

### Community 122 - "socketFlags"
Cohesion: 0.22
Nodes (11): socketFlags(), dnsLine(), setupDNS(), setupLogs(), ago(), bytesize(), printStatus(), setupStatus() (+3 more)

### Community 124 - ".do"
Cohesion: 0.19
Nodes (6): NodeAddRequest, NodeSetRequest, SegmentView, ZoneView, AdminClient, nodePath()

### Community 127 - "newEmptyRig"
Cohesion: 0.50
Nodes (4): NewSealer(), TestSealerBindsTheSecretToItsUser(), newEmptyRig(), TestFirstAdminFromTheWeb()

### Community 128 - "connection"
Cohesion: 0.67
Nodes (4): andList(), connection(), TestConnection(), peerRow

### Community 129 - "TestQRCode"
Cohesion: 0.50
Nodes (4): newQR(), TestQRCode(), phoneData, qrCode

### Community 130 - "Slot"
Cohesion: 0.11
Nodes (16): Pipe(), Holder(), Priorities(), Taken(), TestHolder(), TestSlotOf(), NewKernel(), NewKernel() (+8 more)

### Community 134 - "exprs"
Cohesion: 0.06
Nodes (20): Contents, Dev script tasks, Developer guide, Goldens, Releases, Toolchain, Kernel, build() (+12 more)

## Knowledge Gaps
- **2 isolated node(s):** `github.com/hafio/vpn-mesh-utility`, `NO_COLOR`
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 433 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **27 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Command reference` connect `Command reference` to `README.md`, `meshctl/docs_test.go`?**
  _High betweenness centrality (0.028) - this node is a cross-community bridge._
- **Are the 316 inferred relationships involving `Agent (`internal/agent/...`)` (e.g. with `.SetFail()` and `TestCleanHostname()`) actually correct?**
  _`Agent (`internal/agent/...`)` has 316 INFERRED edges - model-reasoned connections that need verification._
- **What connects `github.com/hafio/vpn-mesh-utility`, `NO_COLOR` to the rest of the system?**
  _2 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `ui/ui_test.go` be split into smaller, more focused modules?**
  _Cohesion score 0.07530365238217432 - nodes in this community are weakly interconnected._
- **Why does `Slot` connect `Slot` to `ui/ui_test.go`, `Name`, `fakeServer`, `api`, `Net`, `planner_test.go`, `Sync`, `log/slog.Logger`, `ui`, `SignedBody`, `Agent (`internal/agent/...`)`, `testing.T`, `client/client_test.go`, `netlinkNet`, `Sync`, `serveRuntime`, `Firewall`, `net/netip.Addr`, `netlinkPolicy`, `rulesFor`, `Service`, `state.Dir`, `state_test.go`, `errorf`?**
  _High betweenness centrality (0.028) - this node is a cross-community bridge._
- **Should `WGKey` be split into smaller, more focused modules?**
  _Cohesion score 0.11530398322851153 - nodes in this community are weakly interconnected._
- **Why does `TestCommandsDoc()` connect `meshctl/docs_test.go` to `Command reference`, `testing.T`?**
  _High betweenness centrality (0.028) - this node is a cross-community bridge._