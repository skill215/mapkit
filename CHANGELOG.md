<!--
SPDX-AI-Disclosure: ai-generated
SPDX-AI-Model: GPT-6
SPDX-AI-Provider: OpenAI
SPDX-AI-Scope: Public module releases, compatibility and protocol library changes.
SPDX-AI-Date: 2026-12-21
-->

# Changelog

## v0.4.0

Install with `go get github.com/skill215/mapkit@v0.4.0`. Go 1.27.5 and
all dependency pins are unchanged. The [public API](docs/api-v0.4.0.md)
preserves the 654 v0.3.0 declarations and adds 74 default declarations
and two more for Linux with `-tags mapkit_sctp`.

- **K13a** adds sendIMSI v2 in both directions. Use IMSI retrieval
  AC 26.2, local 58 and a direct End with accepting AARE. The result
  carries an IMSI.
- **K13b** adds phase 1 sendRoutingInfoForSM in both directions.
  Both legs omit the Dialogue Portion. Local 45 returns IMSI and the
  serving MSC number. Both lookups also support parameterless
  `unknownSubscriber` (local 1). Other errors and location arms are excluded.
- **K14** adds a [lab-only negative test](docs/forward-sm.md#lab-mo-without-imsi).
  Ordinary MO still requires IMSI. Only the separate request, method
  and explicit transmit grant permit runtime omission.

### Upgrade from v0.3.0

Existing constructors retain the six default procedures. For new traffic
use [directional permissions](docs/usage.md#opt-in-originator-lookups)
with `ConnectMemoryWithInterop` or `OpenIPSPWithInterop`. Dispatch lookups
with `Node.Receive`. Await `Done` without waiting for `Accepted`.
Store `BindingInterop` and `BindingStatus` from the same association.
[Sharing an SRI route](docs/sigtran-bindings.md#sharing-an-sri-route)
requires explicit grants and an acknowledgement of wire ambiguity.

`Envelope.Abort` and both SRI inspection functions keep their v0.3.0
refusal rules. For sendIMSI v2 use `Envelope.SendIMSIAbort`. A wrong
context cannot settle a call or trigger a retry. There is no general
v1/v2 negotiation, transparent forwarding or dynamic routing. One Invoke
and one UDT per TCAP message remain the limits. MP 4 and reordered UDT
fields remain rejected.

[Library qualification](docs/validation.md#v040-library-acceptance)
covers prior sanitized messages, Memory, isolated Linux SCTP and an
external Go consumer. mapsim adoption, the 15 SMS-FW S2 cases on this
version, Tieto HD interoperability and product regressions require
separate evidence.

## v0.3.0

Install with `go get github.com/skill215/mapkit@v0.3.0`. Go 1.27.5,
the dependency pins and all 603 v0.2.0 declarations are unchanged.
The [public API](docs/api-v0.3.0.md) adds 16 default declarations
and 35 more with Linux `-tags mapkit_sctp`.

- **K9 · [IPSP Single Exchange](docs/sigtran-ipsp.md)**. Select SCTP
  Dial or Listen and the ASPUP and ASPAC initiators independently.
  One static Loadshare AS with one member. `OpenAssociation` requires
  matching explicit DATA RC. Only `OpenIPSPWithDataRC` also accepts
  HLR/CS (inbound absent, outbound 0) and SMSC (absent both ways).
  Both use explicit activation RC 0 and DATA NA 8 in both directions.
- **K10 · [Shared associations](docs/sigtran-bindings.md)**. Provision
  1–256 exact bindings per ASP, SGP or IPSP association with directional
  procedure permissions and per-binding limits. All bindings retire
  together. Reopen explicitly. No replay or automatic failover.
- **K11 · [Attribution](docs/sigtran-evidence.md)**. Use `BindingOf`
  for inbound requests and `Call.Binding` for outbound calls. Capture
  `BindingStatus`, association and binding rejections by generation.
  Errors handled by the underlying driver can fall outside these counters.
- **K12 · [SRI-SM replies](docs/srism-absent.md)**. Opt in to Gateway v3
  `absentSubscriberSM` (local 6), optionally requiring IMSI. Choose
  a Memory link policy or configure individual SIGTRAN bindings.

### Upgrade from v0.2.0

Existing `OpenSIGTRAN`, Memory and codec callers retain their defaults.
Keep the legacy SRI policy until the reply switch handles
`SRISMAbsentSubscriberSM` as a MAP reply with a nil Go error. A MAP
error supplies no successful route. Keep activation settings and policy
with the application configuration. A missing RC differs from explicit
zero. All bindings on an association must use the same DATA profile.

One Invoke per dialogue and one SCCP UDT per TCAP message still apply.
[Reordered UDT fields and MP 4](docs/roadmap/relay-captures.md#isolated-differences)
remain strict rejections pending directional evidence. [K8, K13 and
K14](docs/roadmap/v0.3.0.md#release-decision) stay deferred for runtime
use. The [mapsim acceptance](docs/validation.md#v030-consumer-acceptance)
used an isolated candidate. Tieto HD interoperability, field MO/MT,
product fallback and Home Routing remain unverified.

## v0.2.0

Use `go get github.com/skill215/mapkit@v0.2.0` for the tagged module.
All [v0.1.0 declarations](docs/api-v0.1.0.md) remain available in the
[v0.2.0 API](docs/api-v0.2.0.md). Go 1.27.5 and the dependency pins are unchanged.
Existing callers can keep their Start, Submit and synchronous APIs. The
new [correlation example](examples/correlation/main.go) shows how to
use a memory pair with overlapping calls, reverse replies and cancellation.
The [qualification record](docs/validation.md#v020-source-candidate)
separates local checks from publication and interoperability.

- Added [OpenSIGTRAN](docs/sigtran-endpoint.md) for Linux builds with
  `mapkit_sctp`. A Node can reserve a peer alias during asynchronous
  setup, observe local readiness, exchange MAP calls on a dedicated
  association and join shutdown. An SGP can withdraw its destination.
  [Two-process tests](docs/validation.md#k62-both-sctp-orientations)
  cover both SCTP orientations, both MAP initiators, all six operations,
  overlapping dialogues, link loss and capability changes on reconnect.

- Fixed a race during single-ended link retirement. Once a worker
  records loss of eligibility, a healthy sample cannot re-enable that
  generation. [Routing and retirement tests](docs/validation.md#k63-routing-and-retirement)
  cover local refusal, live destination and AS loss, stale handles and
  five dedicated associations sharing application Nodes.

- Added [discard diagnostics](docs/diagnostics.md). Inspect component
  forms offline and read fixed-size counts for unverified ingress and
  verified peer traffic. Existing decoder errors keep their identities.

- Added [Call.Info and CallInfo](docs/call-identity.md) to all six MAP
  call families. BeginEnqueued records the first local submission
  independently of the final outcome. Existing calling signatures remain
  unchanged.
- Prevented link generation reuse at exhaustion. A Linux loopback pair
  reserves both local generations together.

- Added a [single-UDT regression](sigtran/forward_sm_test.go) for a
  [full-length GSM 7-bit delivery](docs/forward-sm.md#will-the-message-fit).
  A change to either SCCP address or the MAP service centre can affect fit.

The [Linux profile](docs/sigtran-endpoint.md#static-profile) binds one
Peer per association. Configure inbound and outbound routes separately
with the same AS scope and one explicit routing context. The ASP needs
explicit DAVA for its outbound DPC. Each dialogue carries one Invoke and
each message must fit one UDT. Applications own route authorization,
reconnects and retries. There is no automatic replay or transparent gateway transfer.
Independent peer interoperability and mapsim migration remain unverified.

## v0.1.0 · 2026-12-17

The first release supports six MAP SMS procedures in both roles. Install
with `go get github.com/skill215/mapkit@v0.1.0` using Go 1.27.5.
The [API inventory](docs/api-v0.1.0.md) and [validation matrix](docs/validation.md)
document the supported profiles. Each dialogue carries one Invoke.
Linux SIGTRAN is an optional loopback profile. Independent peer
interoperability remains unverified.

### Foundation

- Established the independent Go 1.27.5 module and CI checks.
- Adapted the direct Gateway v3 SRI-SM codec, three synthetic BER
  fixtures, transaction tracking and memory queues from mapsim.
- Added a public Node and Peer API, synchronous and asynchronous queries,
  context cancellation and per-generation link retirement.
- Added a bounded inbound stream with one decision per handle, explicit
  silence, typed MAP errors and optional OnSRISM dispatch.
- Added an executable example and tests for overlapping identities,
  concurrent responders, independent nested calls, expiry and shutdown.

### K2.1 · Continued SRI-SM dialogues

- Added owned TCAP envelopes, a backward SRI-SM codec and six synthetic
  fixtures. The direct codec and default response sequence are unchanged.
- Added `SRISMInbound.Continue` and `RespondInContinue`. An accepted
  dialogue inherits Gateway v3 through End. A valid premature End fails
  an outstanding invoke with `ErrMissingReply`.
- Separated one-shot invoke completion from bounded transaction closure.
  `Stats.Dialogues` includes completed calls still holding a slot against
  `MaxPending`. Use keyed literals when constructing the expanded Stats.
- Moved TCAP dispatch out of the memory adapter. Node shutdown now joins
  concurrently retiring connections and retired ports release their queues.

### K2.2 · TCAP failures

- Added typed user Abort, provider Abort, dialogue refusal and component
  Reject outcomes. Preserved protocol source, bounded diagnostics and
  the distinction between a NULL and a zero Invoke ID.
- Added responder Abort, Reject and RejectInContinue. Added StartSRISM
  with explicit caller Abort and preserved local context cancellation.
- Added eight synthetic vectors, failure races, duplicate Begin tests,
  an executable application example and a mapsim integration guide.
- Added Reject to `codec.SRISMResponse`. Use keyed literals and inspect
  the optional Reject before treating a response as component-free.

### K2.3 · SRI-SM field presence and extensibility

- Preserved address metadata, LMSI, serving-node alternatives, Diameter
  identities, delivery guidance, correlation fields and error diagnostics.
  Use keyed literals and `Some` for optional zero values. An empty
  unknownSubscriber parameter is now distinct from an omitted parameter.
- Accepted well-formed future MAP additions at extension points. Added
  `codec.InspectSRISM` and `ErrIgnoredFields` for partial parameters.
  Applied the 4096-octet frame limit to outgoing messages too.
- Added `RoutingForm`, per-invoke SMSF checks, four synthetic vectors
  and a [routing example](examples/routing/main.go). Applications retain
  responsibility for peer capability and MSC route approval.
- Kept direct module pins and removed unused indirect dependencies
  after moving both parameter directions to the generated MAP types.

### HSS and IP-SM-GW example

- Added a [two-dialogue SRI-SM example](examples/hss/README.md) and
  regression tests for 3GPP TS 23.204 §6.4, steps 3a–3c and Note 1.
  The original handoff is local. The gateway lookup uses a memory link
  and the HSS `OnSRISM` handler. The public API is unchanged.

### Public library preparation

- Added executable Go documentation examples for both public packages,
  a standalone consumer walkthrough and a [release review](docs/release-readiness.md).
- Added [offline and in-memory benchmarks](docs/benchmarks.md) with
  allocation reporting, a 16-request window and concurrent callers.
  CI exercises the workloads under race detection and runs an example
  from a separate local consumer module.

### K3.1 · SMS adapter

- Added the [sms package](sms/sms.go) for directional DELIVER and
  SUBMIT encoding, parsing, segmentation and owned octets. Pinned
  go-sms at `c1b86051a1b3` as a direct dependency.
- Added standalone BER choices for SM-RP-DA and SM-RP-OA and a
  bounded SM-RP-UI value. The `codec.ErrParameter` message now covers
  MAP parameters generally. Compare errors by identity.
- Bound the outbound decoder to the transaction's operation and
  context through closure. An unknown Continue or End DTID now counts
  as unmatched before operation-specific checks.
- Added [an offline example](examples/sms/main.go), independent vectors,
  fuzz targets and [TPDU benchmarks](docs/benchmarks.md#offline-sms-tpdus).
  Standalone relay fields were the scope of this step.

### K3.2 · First MT and MO transfers

- Added [MT-ForwardSM and MO-ForwardSM](docs/forward-sm.md) for relay
  v3, including MAP-OPEN for LMSI, typed results and errors, request
  constraints, raw TPDU preservation and a [two-way example](examples/forward/main.go).
- Added blocking, asynchronous and abortable calls, typed Receive
  handles and callbacks. The three operations share one queue and
  transaction table. A worker rejects an unconfigured operation.
- Moved the public completion type to `codec.Outcome`. Retained
  `SRISMCall` and `SRISMOutcome` as aliases. Use keyed literals for
  the expanded `Handlers` and `DialogueRefusal` structs. The shared
  dialogue and component errors now use operation-neutral messages.
- Added six synthetic wire fixtures, relay fuzzing, mixed-operation
  race tests and [offline and memory benchmarks](docs/benchmarks.md#forwardsm).

### K3.3 · Confirmed AlertServiceCentre

- Added [AlertServiceCentre v2](docs/alert-service-centre.md) for HLR
  and SMS-GMSC notifications, including optional identities, event zero,
  serving-node information and parameterless positive acknowledgements.
- Added synchronous, asynchronous and abortable calls, a typed Receive
  handle and `OnAlertServiceCentre`. The [HLR example](examples/alert/main.go)
  uses `Respond(ctx)` to acknowledge an Invoke.
- Added `MAPErrorCode` and retained `ForwardSMErrorCode` as an alias.
  Corrected MT and MO v3 system failure encoding and decoding. If a
  parameter is present, set `SystemFailureParam.Extensible` to true.
  Only Alert v2 accepts a simple NetworkResource in the current profiles.
- Added six synthetic fixtures, mixed-profile tests, fuzzing, CI coverage
  and [codec and memory benchmarks](docs/benchmarks.md#alertservicecentre).

### K3.4 · ReportSM-DeliveryStatus

- Added the [Gateway v3 delivery report](docs/report-sm-delivery-status.md)
  caller and responder, typed Receive and callback, three delivery
  outcomes, optional stored MSISDN and four MAP errors. See the
  [SMS-GMSC and HLR example](examples/report/main.go).
- Bound reports and SRI-SM to separate operations under Gateway v3.
  A report refusal recovers its operation from the original transaction.
- Added `ConnectMemoryWithCapabilities` for the Release 19 serving-node
  lists. The existing `ConnectMemory` uses baseline fields. A registered
  list requires a failed list on that report.
- Corrected the MT-ForwardSM unexpected data parameter. MT now rejects
  the unexpected subscriber flag on encode and decode. MO and delivery
  reports still support it.
- Added twelve independent synthetic frames, shared-context injection
  tests, concurrent mixed calls, a fuzz target, CI checks and
  [report benchmarks](docs/benchmarks.md#reportsm-deliverystatus).

### K3.5 · ReadyForSM

- Added [ReadyForSM](docs/ready-for-sm.md) for IMSI-based readiness
  notifications under MWD management v3. Both roles support the two
  reasons, GPRS and IMS indications, optional time and distinct absent
  and empty result parameters.
- Added `Peer.ReadyForSM`, `SubmitReadyForSM`, `StartReadyForSM`,
  `ReadyForSMInbound` and `Handlers.OnReadyForSM`. Use keyed handler
  literals when adding this callback.
- Shared error parameter encoding between readiness and delivery
  reports. Each operation retains its own public parameter type
  and permitted error codes.
- Added twelve synthetic frames, six-operation dispatch tests, fuzzing,
  [benchmarks](docs/benchmarks.md#readyforsm) and a [VLR and HLR
  example](examples/ready/main.go) that starts a separate alert.

### K4.1 · Socket-free transport

- Separated local peer retirement from paired memory shutdown. The
  public API and module dependencies are unchanged.
- Added an internal transport for a fixed peer, route, association and
  epoch. Blocking reads and writes run outside protocol locks. Either
  worker can trigger retirement without waiting on itself.
- Added [socket-free tests](transport_test.go) for stalled writers,
  stale frames, reconnect and concurrent shutdown, plus a [lifecycle
  benchmark](docs/benchmarks.md#transport-lifecycle). The live SIGTRAN
  driver remains pending.

### K4.2 · Offline SCCP and M3UA

- Added [sigtran](docs/sigtran.md) for UDT, UDTS and M3UA DATA.
  The package checks the actual address-dependent payload limit and
  preserves explicit zero values in optional fields.
- Added directional route checks and separate notice handling. An
  original Begin returned in a UDTS cannot pass `Route.ParseUDT`.
- Pinned the gomaja SCCP, M3UA and point code modules. Default builds
  continue to exclude the M3UA endpoint and SCTP binding.
- Added eight synthetic frames, negative and concurrent tests, fuzzing,
  [benchmarks](docs/benchmarks.md#offline-sigtran) and an
  [offline example](examples/sigtran/main.go).

### K4.3 · Optional Linux SIGTRAN loopback

- Added [ConnectSIGTRANLoopback](docs/sigtran-testing.md#k43--linux-loopback)
  under the Linux `mapkit_sctp` tag for a static ASP/SGP pair on IPv4
  loopback. The default connection and build remain unchanged.
- Check SCTP, AS activation and scoped DAVA separately. Validate inbound
  DATA and SCCP, count UDTS notices and reject oversize submissions
  before queueing. Retire both directions on loss of readiness.
- Added [bidirectional SRI-SM tests](docs/validation.md#linux-loopback-checks),
  an opt-in benchmark, an [OnSRISM example](examples/loopback/main_linux.go)
  and socket-free Linux driver CI checks.

### K4.4 · Six-operation Linux loopback coverage

- Verified [all six MAP procedures](docs/validation.md#k44--procedure-matrix)
  in both directions on the static ASP/SGP pair. Each operation returns
  a success and a typed MAP error over three TCAP dialogue paths.
- Checked Release 19 delivery report lists on an enabled link and
  restored baseline admission rules on a fresh association.
- Exercised twelve simultaneous calls, reverse reply order and abrupt
  association loss. Verified transaction, queue, endpoint and socket
  cleanup. Reused the procedure cases in the default memory race suite.

### K5 · Local release checks

- Added [mixed traffic tests](docs/validation.md#k5--bounded-load) over
  two memory links and the optional Linux pair. Checked reply ownership
  through overload, local cancellation, peer loss and reconnection.
- Added [candidate verification](scripts/check_candidate.py) with a
  source inventory, an empty consumer cache, public API tests and
  example programs. The local proxy uses a synthetic version.
- No changes to runtime code, exported declarations or dependency pins
  since K4.4. Applications moving from earlier previews should use keyed
  struct literals, check admission separately from completion and handle
  each operation's typed MAP errors. Retire an exhausted node before
  starting a fresh transaction ID space.

### K5.1 · Pre-release hardening

- A disconnected or expired request can release its worker for the
  next peer. Return nil when cancellation ends the handler's work.
  Returning the callback context error on disconnect or expiry still
  stops that loop. Local submission failures remain observable.
- Added `Peer.TransportStats()` for generation, retirement, driver
  failure and local queue, size and partial submission diagnostics.
  Existing `Stats` fields and `ErrTransport` identity are unchanged.
- Consolidated procedure bindings and added isolated handler and
  mismatched response tests for all six operations. Added parallel
  benchmarks for two outbound peers.
- Default candidate verification requires a clean checkout and reads
  the selected commit's blobs. Use `--worktree` for local previews.
  The [acceptance record](docs/validation.md#k51--pre-release-hardening)
  describes the new checks and their limits.

### v0.1.0 source candidate

- Recorded the default and optional Linux [API declarations](docs/api-v0.1.0.md)
  from the K5.1 implementation. CI checks them with the pinned Go compiler.
- Added opt-in verification of a published Git revision from a fresh
  consumer module. Both local and public checks compare all downloaded
  files with the selected inventory. Protocol behavior and dependency
  versions are unchanged from K5.1.
