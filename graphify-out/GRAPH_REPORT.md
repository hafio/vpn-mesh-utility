# Graph Report - vpn-mesh-utility  (2026-12-01)

## Corpus Check
- 362 files · ~449,517 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 22 file(s) not represented in the graph (top: .tmpl 16, (none) 5, .service 1)

## Summary
- 4290 nodes · 21602 edges · 159 communities (131 shown, 28 thin omitted)
- Extraction: 85% EXTRACTED · 15% INFERRED · 0% AMBIGUOUS · INFERRED: 3144 edges (avg confidence: 0.88)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `b566201c`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- ui/ui_test.go
- WGKey
- flag.FlagSet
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
- joinOnStart
- NodeConfig
- Agent (`internal/agent/...`)
- listener
- net/netip.Prefix
- Net
- ns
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
- .settings
- Run
- LocalStatus
- tunnel
- RenderSample
- .Login
- Client
- MeshChange
- time.Time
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
- meshctl/docs_test.go
- Hub
- Containers
- Policy
- key
- netlinkPolicy
- resolved
- PublishNames
- Agent protocol
- `deploy`
- ruleRows
- Extending the code
- DNS
- File
- .Restore
- archtest.go
- 7. Agent
- exprs
- Runtime
- Bypass
- New
- .file
- Store
- userspace
- wgdev
- .SecondFactor
- .BeginEnrollment
- meshctl/main.go
- state_test.go
- newEmptyRig
- time.Duration
- Service
- Version
- errorf
- samples_test.go
- loadMigrations
- NameSet
- Rollback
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
- toAPIError
- rig
- printStatus
- Slot
- stream
- CLAUDE.md
- NewHub
- policy.Ruleset
- NewKernel
- AdminError
- NewNet
- Error
- Refusal
- ReachResult
- AliveRequest
- .nodeView
- rig
- objectRows
- usageError
- Error
- meshctl
- Refusal
- StepError
- TestPageGoldens
- newQR
- entry
- ValidSecret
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
- `Determinism and goldens` --references--> `TestHashIsPinned()`  [INFERRED]
  CLAUDE.md → internal/proto/config_test.go
- `2. Enroll the hub nodes` --references--> `ui`  [INFERRED]
  docs/operations.md → internal/server/ui/pages.go
- `A node's agent as a Swarm service` --references--> `checkStackSample()`  [INFERRED]
  docs/security.md → deploy/samples_test.go
- `Add a validator` --references--> `mask()`  [INFERRED]
  docs/developer.md → internal/validate/validate.go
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
- 3-file cycle: `internal/agent/agentfake/agentfake.go -> internal/agent/containers/net_linux.go -> internal/agent/routes/routes_test.go -> internal/agent/agentfake/agentfake.go`
- 3-file cycle: `internal/agent/agentfake/agentfake.go -> internal/agent/containers/net_linux_test.go -> internal/agent/routes/routes_test.go -> internal/agent/agentfake/agentfake.go`
- 3-file cycle: `internal/agent/agentfake/agentfake.go -> internal/agent/exitmode/policy_linux.go -> internal/agent/routes/routes_test.go -> internal/agent/agentfake/agentfake.go`

## Communities (159 total, 28 thin omitted)

### Community 0 - "ui/ui_test.go"
Cohesion: 0.08
Nodes (21): linkDNS, DNSRecord, FirewallRule, Node, logsData, inspected, listed, ChallengeEvent (+13 more)

### Community 1 - "WGKey"
Cohesion: 0.12
Nodes (48): rig, TestProxyLoopAppliesAgain(), TestRunNeedsTheDataDirToItself(), NewHost(), NewRoutes(), IsStepError(), New(), failed() (+40 more)

### Community 2 - "flag.FlagSet"
Cohesion: 0.18
Nodes (32): TestPrintEnrollmentInTheLocalZone(), printExit(), setupFirewallApply(), setupFirewallCheck(), setupFirewallShow(), setupIPv6(), printMesh(), setupMeshAdd() (+24 more)

### Community 3 - "Schedule"
Cohesion: 0.11
Nodes (15): Matrix, MatrixCell, The mesh firewall, PolicyRule, Schedule, Clock(), Window, Schedule() (+7 more)

### Community 4 - "htmx.min.js"
Cohesion: 0.08
Nodes (103): A(), Ae(), an(), at(), B(), Be(), bn(), bt() (+95 more)

### Community 5 - "validate_test.go"
Cohesion: 0.08
Nodes (39): Security invariants, `internal/validate`, Endpoint6(), PeerEndpoint(), TestIPv6Grammar(), TestTimestamp(), TestTimeZone(), Timestamp() (+31 more)

### Community 6 - "meshctl — Design Spec"
Cohesion: 0.11
Nodes (18): 10. Requirements, 11. CLI reference, 12. Deployment, 13. Build, 14. Swarm notes (informational, not managed by meshctl), 15. Milestones, 16. Open questions, 1. Problem (+10 more)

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
Cohesion: 0.08
Nodes (18): fakeServer, signed(), TestEventsDeliversConfigEvents(), writeJSONT(), ETag(), NamesRequest, TestSSERoundTrip(), TestSSEWriterRefusesFrameInjection() (+10 more)

### Community 11 - "deploy_test.go"
Cohesion: 0.19
Nodes (21): checkPosture(), controlEnv(), hereDoc(), keys(), mustRead(), runScript(), sameSet(), service() (+13 more)

### Community 12 - "relay_test.go"
Cohesion: 0.18
Nodes (26): NewClient(), TestClientApply(), TestClientCarriesDatagrams(), TestClientDialsAgainAfterALoss(), TestClientWaitsBeforeDiallingAgain(), clientTLS(), addrOf(), closedByPeer() (+18 more)

### Community 14 - "ui"
Cohesion: 0.08
Nodes (21): decode(), reply(), TestCookieAndCSRF(), ClearCookie(), CookieValue(), Session, SetCookie(), anyText() (+13 more)

### Community 15 - "serve"
Cohesion: 0.12
Nodes (37): joinBody(), postJoin(), serve(), signed(), storeNode(), TestConfigAnswers304ForTheAppliedHash(), TestEventsEndAtAFailedSend(), TestHealth() (+29 more)

### Community 16 - "api"
Cohesion: 0.08
Nodes (14): api, Signed, ParseSigned(), hostFamilies(), decodeJSON(), readBody(), writeJSON(), readSums() (+6 more)

### Community 17 - "Net"
Cohesion: 0.14
Nodes (7): ensureAddr(), Net, Rule, Remove(), syncDropped(), syncProxies(), syncRules()

### Community 18 - "joinOnStart"
Cohesion: 0.26
Nodes (12): TestMeshAddresses(), meshAddresses(), isRefusal(), JoinOnStart(), joinOnStart(), startDir(), TestJoinOnStart(), TestJoinOnStartAsksTheServer() (+4 more)

### Community 19 - "NodeConfig"
Cohesion: 0.11
Nodes (11): dialing, Engine, Result, rxSeen, forHost(), proxied(), Desired(), withDomains() (+3 more)

### Community 20 - "Agent (`internal/agent/...`)"
Cohesion: 0.15
Nodes (34): fakeRunner, appliedHost(), encodeCalls(), freshHost(), golden(), newFirewall(), policyInfo(), removable() (+26 more)

### Community 21 - "listener"
Cohesion: 0.22
Nodes (6): dropAll(), certificate(), fits(), readFrame(), listener, Server

### Community 22 - "net/netip.Prefix"
Cohesion: 0.09
Nodes (27): Routes, NewTable(), compare(), Table, Sync(), NewTable(), luidOf(), NewTable() (+19 more)

### Community 24 - "ns"
Cohesion: 0.17
Nodes (16): Coverage, End to end -- `test/e2e`, TestContainerNetworks(), TestDualStack(), deleteNamespaces(), eventually(), newLab(), ns() (+8 more)

### Community 25 - "`internal/server/api`"
Cohesion: 0.14
Nodes (35): `internal/server/api`, cli(), ErrorMessage(), TestAdminKeepalive(), TestJoinIsRateLimitedPerClient(), newReplayCache(), TestReplayCache(), TestReplayCacheRefusesWhenFullOfLiveEntries() (+27 more)

### Community 26 - "Host"
Cohesion: 0.15
Nodes (4): link, blockingHost, exitHost, Host

### Community 27 - "Snapshot"
Cohesion: 0.15
Nodes (18): `internal/server/versions`, snapNode(), Compare(), describeDNS(), fields(), fingerprint(), keepalive(), names() (+10 more)

### Community 28 - "Name"
Cohesion: 0.14
Nodes (15): addrText(), merged(), portText(), services(), Service, mergePorts(), mergeServices(), Ref() (+7 more)

### Community 29 - "Command reference"
Cohesion: 0.05
Nodes (42): Command reference, Contents, meshctl agent join, meshctl agent reset, meshctl agent run, meshctl control, meshctl dns, meshctl exit (+34 more)

### Community 30 - "Operations"
Cohesion: 0.11
Nodes (18): 10. Backups, 11. When the control plane is down, 12. Troubleshooting, 13. Upgrading, 1. Run the control plane (Dokploy), 2. Enroll the hub nodes, 3. Swarm over the mesh, 4. Spokes and exits (+10 more)

### Community 31 - "harness"
Cohesion: 0.10
Nodes (4): brokenStream, countingDB, harness, PeerStat

### Community 32 - "runner"
Cohesion: 0.10
Nodes (7): pendingApply, runner, safeApply, kick(), oneLine(), drain(), TestSafeApplyStateMachine()

### Community 33 - "ui/ui_test.go"
Cohesion: 0.15
Nodes (29): The web UI's pages (internal/server/ui), `internal/server/ui`, TestFirewallPages(), TestNodeGroupsOnPages(), TestAccessByGrant(), TestHomeWithoutMeshes(), TestMeshPages(), TestPhonePage() (+21 more)

### Community 34 - "Service"
Cohesion: 0.13
Nodes (11): Registrar, resolver, Service, Start, stop and remove an agent, Windows (M5, in progress), New(), NewRegistrar(), NewRegistrar() (+3 more)

### Community 35 - "agent/agent_test.go"
Cohesion: 0.07
Nodes (80): rig, enroll(), enroll(), enrollAs(), eventually(), freePort(), joinedTo(), newDir() (+72 more)

### Community 36 - "Agent (`internal/agent/...`)"
Cohesion: 0.03
Nodes (126): Agent (`internal/agent/...`), TestOneLine(), TestReportKeepsToTheServersLimits(), TestRestartNeedsAConfig(), pfx(), TestConfigureHasKernelSemantics(), TestDNS(), TestKernelHoldsOneTable() (+118 more)

### Community 37 - "`internal/server/auth`"
Cohesion: 0.12
Nodes (29): rig, `internal/server/auth`, New(), newRig(), TestAccountChangesEndSessions(), TestAccountManagementValidates(), TestAdminsAndGrants(), TestChangePassword() (+21 more)

### Community 38 - "testing.T"
Cohesion: 0.09
Nodes (54): TestAgentRunRuntimeSocket(), passwords(), runWith(), shortDir(), startAdmin(), TestAgentJoinTakesTheTokenFromTheEnvironment(), TestAgentLog(), TestAgentReset() (+46 more)

### Community 39 - "`internal/proto`"
Cohesion: 0.05
Nodes (84): Options, ticketServer, `internal/proto`, Join(), New(), TestJoinIsUnsigned(), testSession(), TestUnreachableAndMalformedAnswers() (+76 more)

### Community 40 - ".exec"
Cohesion: 0.05
Nodes (13): newUUID(), mustAffect(), AgentSession, boolInt(), classify(), HashToken(), NewToken(), changed() (+5 more)

### Community 41 - "`internal/server/store`"
Cohesion: 0.13
Nodes (50): `internal/server/store`, TestKeyHistory(), TestRestoreKeepsWhatTheNodeBrought(), addMesh(), TestMeshes(), TestNodeIDsAreNeverReused(), TestRecordsStayInTheirMesh(), TestServerSettings() (+42 more)

### Community 42 - "Key"
Cohesion: 0.09
Nodes (20): Deps, MeshFirewall, peer(), AddrPort(), hexKey(), ParseUAPI(), uapiInt(), compareKeys() (+12 more)

### Community 43 - "netlinkNet"
Cohesion: 0.12
Nodes (13): netlinkNet, blackhole(), dropRoute(), dump(), family(), prefixOf(), TestKernelShapes(), toRule() (+5 more)

### Community 44 - "Test catalogue"
Cohesion: 0.15
Nodes (20): Keys and tokens, Contents, `internal/server/phone`, `internal/tools/vulnjudge`, Shared fixtures -- `internal/testfix`, Test catalogue, Hub(), joinSet() (+12 more)

### Community 45 - "planner_test.go"
Cohesion: 0.05
Nodes (76): PlanError, Sysctls, Add a topology rule, `internal/server/planner`, containerNetwork(), TestCheckRequested(), TestRangeFor(), Check() (+68 more)

### Community 46 - "AddrRange"
Cohesion: 0.20
Nodes (14): addrs(), contains(), ofFamily(), inRanges(), inRange(), AddrEntry(), AddrRange, LastOf() (+6 more)

### Community 47 - "env"
Cohesion: 0.10
Nodes (54): checkMachineIDFile(), dataHelp(), dirMesh(), givenDir(), installedDir(), joinedAt(), joinFlags(), machineIDFlag() (+46 more)

### Community 49 - "lab"
Cohesion: 0.13
Nodes (5): 5. Day to day, host, lab, inNS(), uapiGet()

### Community 50 - ".query"
Cohesion: 0.16
Nodes (5): scanMesh(), scanNode(), scanAll(), AuditEntry, scanner

### Community 51 - ".settings"
Cohesion: 0.33
Nodes (5): meshCIDR(), Domains(), TestDomains(), TestZone(), Zone()

### Community 52 - "Run"
Cohesion: 0.07
Nodes (33): Deps, source, hostname(), meshKey(), Reset(), Run(), TestCleanHostname(), TestOpenRuntime() (+25 more)

### Community 53 - "LocalStatus"
Cohesion: 0.09
Nodes (22): Client, Logs, Handler(), logs(), refusal(), laptop(), LocalMesh, LocalStatus (+14 more)

### Community 54 - "tunnel"
Cohesion: 0.17
Nodes (6): syncBuffer, dial(), Client, Route, tunnel, syncBuffer

### Community 55 - "RenderSample"
Cohesion: 0.20
Nodes (15): SampleParams, Sample, NodeSamples(), docWithSamples(), parseSample(), TestContainersDocSamples(), TestNodeSamples(), TestSampleImage() (+7 more)

### Community 56 - ".Login"
Cohesion: 0.17
Nodes (14): Access, Params, Pending, insertUser(), CheckPassword(), DefaultParams(), HashPassword(), TestCheckPasswordNeverEchoesThePassword() (+6 more)

### Community 57 - "Client"
Cohesion: 0.13
Nodes (7): Session, apiError(), clip(), Client, NamesResponse, ValidChallenge(), DroppedName

### Community 58 - "MeshChange"
Cohesion: 0.22
Nodes (9): MeshChange, meshChange(), movePolicy(), place(), refKind(), rename(), saveAt(), setSegmentation() (+1 more)

### Community 59 - "time.Time"
Cohesion: 0.11
Nodes (13): replayCache, hitWindow, LockoutError, ago(), serves(), sgt(), CanonicalRequest(), phoneHealth() (+5 more)

### Community 60 - "meshDNS"
Cohesion: 0.22
Nodes (24): same(), answerOf(), ask(), meshDNS(), newRegistrar(), query(), TestNewZoneRejects(), TestSameRegistration() (+16 more)

### Community 61 - "Of"
Cohesion: 0.29
Nodes (4): fakeRuntime, newFakeRuntime(), Container, ContainerName

### Community 62 - "Sync"
Cohesion: 0.13
Nodes (33): Sysctls, NewNet(), TestTeardownFakes(), TestForHostWithoutIPv6(), Gateway(), Guard(), Owned(), parse() (+25 more)

### Community 63 - ".Apply"
Cohesion: 0.17
Nodes (11): applied, Firewall, policy, Runner, atLeast(), exitPolicy(), normalize(), relayPolicy() (+3 more)

### Community 64 - "Run"
Cohesion: 0.09
Nodes (28): Deps, Route, route, Add an agent API route, NewNodes(), AdminRoutes(), describe(), New() (+20 more)

### Community 65 - "net/netip.Addr"
Cohesion: 0.08
Nodes (27): network, hostAddrs, nameTable, zone, Config and events, TestIsPublic(), gateway(), host() (+19 more)

### Community 66 - "Deps"
Cohesion: 0.13
Nodes (8): Firewall, Rechecker, watchingFirewall, Add an apply step, Firewall, sortRules(), Firewall, FWRule

### Community 67 - "UI"
Cohesion: 0.10
Nodes (18): asset(), hostOf(), New(), oldest(), validOrNot(), bytesize(), loadPages(), prefsFlash() (+10 more)

### Community 68 - "newHarness"
Cohesion: 0.17
Nodes (26): adminCall(), TestAdminAddIssuesAToken(), TestAdminAddRefusesBadInput(), TestAdminClientOverTheSocket(), TestAdminContainerMode(), TestAdminErrorCodes(), TestAdminPlanErrorsChangeNothing(), TestAdminSetClearsReferences() (+18 more)

### Community 70 - "Security"
Cohesion: 0.13
Nodes (15): A node's agent as a Swarm service, Changes a node asks for, Container-mode agent, Contents, DNS, Interfaces the agent did not create, Security, Several meshes on one host (+7 more)

### Community 71 - "fetchwintun/main_test.go"
Cohesion: 0.06
Nodes (31): `internal/fsutil`, `internal/tools/fetchwintun`, NewUserspace(), Ensure(), Pin, install(), Sum(), renameRetrying() (+23 more)

### Community 72 - "embed.go"
Cohesion: 0.41
Nodes (10): ComposeControl(), InstallParams, RenderInstall(), RenderInstallPS1(), renderPS1(), RenderReinstall(), RenderReinstallPS1(), renderShell() (+2 more)

### Community 73 - "rulesFor"
Cohesion: 0.18
Nodes (18): nrpt, nrptRule, desired(), domainName(), fromRules(), keyPart(), nrptKey(), ownedKey() (+10 more)

### Community 74 - "meshctl/docs_test.go"
Cohesion: 0.17
Nodes (17): cell(), envDoc(), renderCommands(), sentence(), startFlag(), TestCommandsDoc(), TestContainersDocNamesRealVariables(), TestEveryCommandHasHelp() (+9 more)

### Community 75 - "Hub"
Cohesion: 0.12
Nodes (10): Change, Hub, Reconciler, Result, subscription, logger(), NewUserspace(), NewReconciler() (+2 more)

### Community 76 - "Containers"
Cohesion: 0.14
Nodes (14): 1. The mesh network, once per host, 2. The agent, 3. A service on the mesh, 4. Docker Desktop on Windows, A client node on the host network, A host-mode node's containers, Choosing how to run each node, Container mode (+6 more)

### Community 77 - "Policy"
Cohesion: 0.15
Nodes (9): Policy, mutate(), Desired(), Policy, Route, Rule, Sync(), TestSyncWithoutIPv6PolicyRouting() (+1 more)

### Community 78 - "key"
Cohesion: 0.17
Nodes (17): intervalElems(), TestIntervalElems(), getAnswer(), hexOf(), pfxs(), TestParseUAPI(), TestParseUAPIRejectsMalformedValues(), TestUAPISetGolden() (+9 more)

### Community 79 - "netlinkPolicy"
Cohesion: 0.19
Nodes (8): Family, netlinkPolicy, SlotOf(), dump(), family(), owned(), toRoute(), toRule()

### Community 80 - "resolved"
Cohesion: 0.22
Nodes (7): Domain, fakeRegistrar, linkDomain, Registration, resolved, classify(), foreignNetns()

### Community 81 - "PublishNames"
Cohesion: 0.18
Nodes (8): compareAddr(), containerAddr(), notContainerAddr(), PublishNames(), TestContainerAddr(), TestPublishNames(), ContainerName, DNSRecord

### Community 82 - "Agent protocol"
Cohesion: 0.15
Nodes (13): Agent protocol, Apply (agent), Container names, Contents, Errors, Join, Local API, Mesh view (+5 more)

### Community 83 - "`deploy`"
Cohesion: 0.27
Nodes (15): TestInstallChangesOnlyTheMarkers(), TestInstallGolden(), TestInstallParses(), TestInstallPS1Parses(), TestInstallRefusesHostileValues(), testParams(), TestPS1ScriptsCheckTheirVariables(), TestPS1ScriptsKeepToTheirBlock() (+7 more)

### Community 84 - "ruleRows"
Cohesion: 0.12
Nodes (15): newPolicyForm(), readPolicyForm(), readZoneForm(), ruleRows(), title(), dayBox, policiesView, policyForm (+7 more)

### Community 85 - "Extending the code"
Cohesion: 0.20
Nodes (10): Add a command, Add a database migration, Add a validator, Contents, Dev script tasks, Developer guide, Extending the code, Goldens (+2 more)

### Community 86 - "DNS"
Cohesion: 0.14
Nodes (5): nameServer, DNS, DNS, Want, MeshName

### Community 87 - "File"
Cohesion: 0.18
Nodes (9): agentLog(), main(), ttyPassword(), OpenFile(), lockFile(), unlockFile(), lockFile(), unlockFile() (+1 more)

### Community 88 - ".Restore"
Cohesion: 0.14
Nodes (15): TestReconcilerVersionsOnlyRealChanges(), TestMeshesAreApart(), ownKeepalive(), DefaultPolicy(), joinList(), testSegmentation(), TestSegmentationRoundTrip(), TestSegmentationValidate() (+7 more)

### Community 89 - "archtest.go"
Cohesion: 0.23
Nodes (11): Rule, Violation, Packages, and which way they may import, `internal/archtest`, Check(), importsOf(), ModuleRoot(), TestCheckerCatchesViolations() (+3 more)

### Community 90 - "7. Agent"
Cohesion: 0.25
Nodes (8): 7.1 WireGuard backend, 7.2 Routes, 7.3 Exit switching (spokes), 7.4 DNS, 7.5 Firewall rendering, 7.6 Local UI, 7.7 Platform packaging, 7. Agent

### Community 92 - "exprs"
Cohesion: 0.18
Nodes (7): build(), exprs(), ifname(), intervalAddrElems(), TestExprs(), nftBatch, nftOp

### Community 93 - "Runtime"
Cohesion: 0.31
Nodes (3): clip(), meshFilter(), Runtime

### Community 95 - "New"
Cohesion: 0.24
Nodes (5): DB, New(), sameOrigin(), Deps, handler

### Community 96 - ".file"
Cohesion: 0.15
Nodes (4): bodyMessage(), Pinned, SignedBody, refusalMessage()

### Community 97 - "Store"
Cohesion: 0.09
Nodes (17): watchdog, segDoc, readHello(), policyNames(), ReadSegmentation(), TestMigrationMakesMeshOne(), LegacySegmentation(), splitList() (+9 more)

### Community 98 - "userspace"
Cohesion: 0.06
Nodes (14): Status, One image, two modes, Holder(), adapterPart(), adapterSlot(), lookup(), NewUserspace(), adapterGUID() (+6 more)

### Community 100 - ".SecondFactor"
Cohesion: 0.24
Nodes (6): failures, Lockout, fullExpiry(), record(), matchStep(), TestMatchStepAllowsOneStepOfSkew()

### Community 101 - ".BeginEnrollment"
Cohesion: 0.31
Nodes (4): Sealer, aad(), newTOTPKey(), TestNewTOTPKeyRebuildsAStoredSecret()

### Community 102 - "meshctl/main.go"
Cohesion: 0.13
Nodes (27): agentCommands(), argSynopsis(), commands(), flagName(), newFlags(), parseArgs(), parseFlags(), printFlags() (+19 more)

### Community 103 - "state_test.go"
Cohesion: 0.07
Nodes (41): newClient(), sign(), TestAnswersMustBeSigned(), TestConfigHonoursTheETag(), TestErrorsCarryTheCode(), TestEventsRefusesAnythingButAStream(), TestMeshIsCheckedBeforeUse(), TestNamesRoundTrip() (+33 more)

### Community 104 - "newEmptyRig"
Cohesion: 0.22
Nodes (9): group(), code(), cookieOf(), newEmptyRig(), TestEnrolmentQRCodeIsAPNG(), TestFirstAdminFromTheWeb(), TestHelpers(), TestSignInFlow() (+1 more)

### Community 105 - "time.Duration"
Cohesion: 0.15
Nodes (7): Failover, hubMove, hubState, waitApplied(), Exec, TestFailoverRun(), TestJudgeHubs()

### Community 106 - "Service"
Cohesion: 0.13
Nodes (11): Config, DB, resetTOTP(), Service, keepAdmin(), load(), session(), hashCookie() (+3 more)

### Community 108 - "errorf"
Cohesion: 0.04
Nodes (75): Actor, AdminClient, Enrollment, IPv6Request, IPv6View, MeshAddRequest, MeshInfo, MeshList (+67 more)

### Community 109 - "samples_test.go"
Cohesion: 0.30
Nodes (12): block, checkComposeSample(), checkKubeSample(), checkRunSample(), checkStackSample(), dig(), docBlocks(), mountsMachineID() (+4 more)

### Community 110 - "loadMigrations"
Cohesion: 0.33
Nodes (3): loadMigrations(), TestLoadMigrationsValidatesNames(), migration

### Community 111 - "NameSet"
Cohesion: 0.33
Nodes (6): DNSEntry, NameEntry, NameSet, DNSView, dnsData, recordForm

### Community 112 - "Rollback"
Cohesion: 0.33
Nodes (6): statusDetail, TestStatusReportValidate(), validStatus(), sameRollback(), Rollback, StatusReport

### Community 113 - "NodeInfo"
Cohesion: 0.17
Nodes (12): ContainerNetwork, CopyInfo, NodeDetail, NodeInfo, NodeList, PhoneProfile, addresses(), heard() (+4 more)

### Community 114 - "fail"
Cohesion: 0.14
Nodes (25): RecordRequest, check(), ParseRole(), validateMeshNames(), newNode(), validateSet(), settingInt(), ToSnapshot() (+17 more)

### Community 115 - "net/netip.AddrPort"
Cohesion: 0.14
Nodes (14): bindBoth(), bindPair(), Listen(), dial(), isPipe(), Listen(), listenPipe(), listenSocket() (+6 more)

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
Cohesion: 0.10
Nodes (36): `internal/server` and `internal/server/export`, Document, FromSnapshot(), Read(), dualSnapshot(), legacy(), snapshot(), TestDualStackExport() (+28 more)

### Community 122 - "contents_test.go"
Cohesion: 0.57
Nodes (6): docFiles(), heading(), slug(), TestDocsOpenWithContents(), TestWithContents(), withContents()

### Community 124 - "context.Context"
Cohesion: 0.12
Nodes (9): NodeAddRequest, NodeSetRequest, SegmentView, ZoneView, Source, RunWindowsService(), AdminClient, nodePath() (+1 more)

### Community 125 - "otherPolicy"
Cohesion: 0.14
Nodes (4): IPv6Host, otherPolicy, Sysctl, V6Support

### Community 127 - "toAPIError"
Cohesion: 0.40
Nodes (4): apiError, toAPIError(), TestPlanErrorListsTheProblems(), TestRollbackIsANewVersion()

### Community 128 - "rig"
Cohesion: 0.15
Nodes (5): capped, clip(), Ring, rig, syncBuffer

### Community 129 - "printStatus"
Cohesion: 0.40
Nodes (5): dnsLine(), setupDNS(), ago(), bytesize(), printStatus()

### Community 130 - "Slot"
Cohesion: 0.15
Nodes (9): Priorities(), TestSlotOf(), NewKernel(), NewKernel(), SysctlKeys(), Slot, InterfaceSlot(), TestInterfaceSlot() (+1 more)

### Community 132 - "CLAUDE.md"
Cohesion: 0.33
Nodes (5): Determinism and goldens, graphify, Style, What this repo is, You do not run the gates

### Community 133 - "NewHub"
Cohesion: 0.33
Nodes (7): NewHub(), closed(), TestHubDeliversChallenges(), TestHubLatestWins(), TestHubNudgesEveryStream(), TestHubReplacesKicksAndCloses(), TestNamesEndpoint()

### Community 134 - "policy.Ruleset"
Cohesion: 0.11
Nodes (7): Kernel, conn(), Chain, Enforcer, Kernel, nftKernel, noKernel

### Community 140 - "ReachResult"
Cohesion: 0.67
Nodes (3): matrixCell, matrixRow, reachView

### Community 142 - ".nodeView"
Cohesion: 0.18
Nodes (10): Health(), SharesLine(), ago(), bytesize(), phoneState(), dashboardData, nodeForm, nodeRow (+2 more)

### Community 145 - "objectRows"
Cohesion: 0.50
Nodes (4): objectRows(), objectForm, objectRow, objectsView

### Community 148 - "meshctl"
Cohesion: 0.29
Nodes (7): Building, Contents, Documentation, How it fits together, meshctl, Quick start, Status

### Community 151 - "TestPageGoldens"
Cohesion: 0.20
Nodes (11): Add a web UI page, tabsIn(), dnsState(), newRenderer(), golden(), TestEveryPageRenders(), TestFavicon(), TestFormsShowWhatApplies() (+3 more)

### Community 152 - "newQR"
Cohesion: 0.50
Nodes (4): newQR(), TestQRCode(), phoneData, qrCode

### Community 154 - "ValidSecret"
Cohesion: 0.40
Nodes (3): ValidSecret(), HelloRequest, HelloResponse

### Community 158 - "copy"
Cohesion: 0.70
Nodes (4): add(), copy(), done(), select()

## Knowledge Gaps
- **2 isolated node(s):** `github.com/hafio/vpn-mesh-utility`, `NO_COLOR`
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 423 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **28 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Command reference` connect `Command reference` to `README.md`, `meshctl/docs_test.go`?**
  _High betweenness centrality (0.028) - this node is a cross-community bridge._
- **Are the 311 inferred relationships involving `Agent (`internal/agent/...`)` (e.g. with `.SetFail()` and `TestCleanHostname()`) actually correct?**
  _`Agent (`internal/agent/...`)` has 311 INFERRED edges - model-reasoned connections that need verification._
- **What connects `github.com/hafio/vpn-mesh-utility`, `NO_COLOR` to the rest of the system?**
  _2 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `ui/ui_test.go` be split into smaller, more focused modules?**
  _Cohesion score 0.07936746987951807 - nodes in this community are weakly interconnected._
- **Why does `TestCommandsDoc()` connect `meshctl/docs_test.go` to `Agent (`internal/agent/...`)`, `Command reference`, `testing.T`?**
  _High betweenness centrality (0.028) - this node is a cross-community bridge._
- **Should `WGKey` be split into smaller, more focused modules?**
  _Cohesion score 0.11918367346938775 - nodes in this community are weakly interconnected._
- **Why does `lab` connect `lab` to `ui/ui_test.go`, `stream`, `Agent (`internal/agent/...`)`, `time.Duration`, `ns`?**
  _High betweenness centrality (0.017) - this node is a cross-community bridge._