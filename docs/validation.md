<!--
SPDX-AI-Disclosure: ai-generated
SPDX-AI-Model: GPT-6
SPDX-AI-Provider: OpenAI
SPDX-AI-Scope: Evidence matrix, synthetic fixture provenance and validation commands.
SPDX-AI-Date: 2026-12-21
-->

# Validation

Start with [v0.4.0 library acceptance](#v040-library-acceptance)
and the [release checks](release-readiness.md#release-gates).

See [K7.2 call identity](#k72-call-identity), [K7.1 discard diagnostics](#k71-discard-diagnostics),
[K6.1 single-ended SIGTRAN](#k61-single-ended-sigtran),
[K6.2 both SCTP orientations](#k62-both-sctp-orientations),
[K6.3 routing and retirement](#k63-routing-and-retirement),
[K9 local qualification](#k9-local-qualification)
and the [v0.2.0 source candidate](#v020-source-candidate). The [v0.2.0 acceptance matrix](roadmap/v0.2.0-acceptance.md)
tracks pending gates. The procedure evidence below records v0.1.0 coverage.

For the separate v0.3.0 SRI-SM extension, see the [K12 fixtures,
policy checks and isolated exchanges](srism-absent.md#verification).

[K13 legacy lookup checks](roadmap/k13-legacy-lookups.md#reproduce-offline)
cover synthetic wire samples, rejection at the public codec boundary and
Memory isolation. Both legacy profiles require opt-in on v0.4.0.
The separate [isolated IP-SM-GW run](roadmap/k13-legacy-lookups.md#ip-sm-gw-relay-observations)
confirmed MO acknowledgement and MT receipt. The MT acknowledgement
failed. The MAP side used local queues, so the independent-peer column
below is unchanged.

## v0.4.0 library acceptance

2026-12-21, Go 1.27.5 on Linux amd64. The [protocol and runtime
matrix](roadmap/v0.4.0-acceptance.md#candidate-checks) covers K13a,
K13b and K14 alongside the original operations and K9–K12. Both
323-file snapshots below include uncommitted work on `6af07ee`.
The second adds refusal isolation, tests, examples, package documentation
and the regenerated [API](api-v0.4.0.md). Each local consumer uses a fresh
cache. Keep release metadata and public checksums separate.

| Input | Inventory SHA-256 |
| --- | --- |
| First consumer review | `824f58a1678dac5ddf706ca45a5dcc78d4b906743347c2d9a82c25e981c59c6d` |
| After R1, used to build both guest binaries | `7c50d684ff10ceab54db604969224065a9e7aec45b4e2903d5b8cdbb962336e7` |

- **Compatibility**. The original candidate accepted an AC 26.2 refusal
  on old Abort and SRI inspection entry points. The [fixed input](../codec/lookup_test.go)
  again yields `ErrDialogue` there. Only `SendIMSIAbort` accepts that
  refusal. [Memory tests](../interop_ingress_test.go) reject wrong owners,
  DTIDs and contexts, including after a Gateway Continue, and allow the
  matching End or refusal. All 654 v0.3.0 declarations remain available.
- **Offline and Memory**. Both builds passed vet, build and shuffled
  race tests, with 258 default and 314 tagged top-level passes.
  Repeated the focused matrix ten times and the refusal tests 100 times.
  All eleven CI fuzz targets passed with a budget of 100,000 inputs each.
  The [sample package](roadmap/v0.4.0-acceptance.md#samples-before-freeze)
  passed 68 checksums, 37 OpenSSL trees, five legacycheck pairs and
  byte-exact re-encoding of 34 sanitized messages and three constructed
  controls. A separate probe passed 4,096 signed Invoke and TID width checks.
- **Independent module**. A file proxy and empty module cache selected
  the reviewed bytes without a workspace or replacements. Current clients
  plus the original v0.1.0, v0.2.0 and v0.3.0 clients passed 120 package
  runs across both builds, with examples and all module files verified.
- **Q1–Q7**. Each binary ran in three cold boots of a loopback-only
  QEMU guest. All 35 library and 10 external top-level tests per
  respective boot passed with no skips, race reports or residual SCTP
  associations. Strict, HLR/CS and SMSC each ran Dial and Listen. Across
  36 mixed cases the two processes agreed on 576 call records, including
  expected disconnects. One pending MO overlapped MT and three HLR
  queries. The tests covered separate and explicitly shared routes,
  exact-fit and one-over UDT sizes, retirement, ID reuse and old evidence.

The [release checks](release-readiness.md) compare the final tree to
this qualification. The independent module still uses mapkit. mapsim
application adoption and [product replay](roadmap/v0.4.0-acceptance.md#layer-5--mapsim-product-replay)
follow publication. No new field or independent product verdict follows
from these tests.

## v0.3.0 consumer acceptance

On 2026-12-19 mapsim M3.3c/d tested the 309-file mapkit worktree
based on v0.2.0 commit `ec238d9a9eb2bc7ed2e989298c62ea3d25ecb3c9`.
The source is identified by its inventory, since the base commit alone
does not contain the additions. A fresh inventory at release review
matched the consumer's report byte for byte.

| Reviewed input | SHA-256 |
| --- | --- |
| Consumer worktree inventory, sorted paths and file digests | `681b5fce02ff4130d2939210ef13a103b9a451fd7e160cc5b4ca2c2b7ca325c2` |
| Staged mapsim input reported by the consumer | `92df0b921afb69fc352ee12b4f141ac160edc333c7ab7307171a7b185667f43c` |
| Consumer console across three cold boots, reported by mapsim | `f86b58d4fdef17511672da4bcd9c6c1de797bb596d91ed2b1e0e0b8a517551d6` |

The consumer report (`docs/roadmap/m3-3-candidate-results.md` in mapsim)
used Go 1.27.5, an independent module, a file proxy, `GOWORK=off` and
no replacement. The application used HTTP and a controlled SCTP peer
with shared public codecs. Each of three no-NIC QEMU boots exercised
strict, HLR/CS and SMSC profiles as both dialer and listener. The 18
cases produced 108 inbound decisions, 126 outbound terminal outcomes
and 360 events. Outcomes include intentional silence, cancellation
and link loss. The report records no failures, skips, races or residual
SCTP associations.

These checks covered K9 activation and DATA, K10 service permissions,
K11 owner and generation checks, and K12 success, unknown subscriber
and both local 6 policies with direct End. The [library's separate
consumer suite](#directional-ipsp-acceptance) also exercises Continue.
Keep the two sets of transaction counts separate.

Release preparation updates documentation, the API inventory heading
and release tooling. Compare the resulting tree separately by commit
and tag. The [public inventory](api-v0.3.0.md) contains 654 declarations,
including all 603 v0.2.0 declarations in the original builds. The
mapsim application pin remained v0.2.0 during this review. Its migration
and M4 relay acceptance are separate tasks. Real Tieto HD interoperability
remains unverified. The [earlier management check](#independent-hd-management)
did not qualify either field MO or MT.

## Gateway profile review

On 2026-12-19 the local v0.3.0 worktree based on `ec238d9` ran the
following checks with Go 1.27.5 on Linux amd64. The [Go source and test
digest](sigtran-ipsp.md#reproduction-and-results) for this run was
`bd7dd5f928a6749e33094de2db2c3fb697352caca056d757011e9e603cc2f066`.

```sh
export GOWORK=off GOTOOLCHAIN=local GOPROXY=off MAPKIT_SCTP_LOOPBACK=0
go test -mod=readonly -race -shuffle=on -count=1 -tags mapkit_sctp \
  -run '^Test(Legacy|Forward|SRISMAbsent|SIGTRAN(Association|Shared|Binding))' \
  . ./codec ./internal/legacycheck
go run -mod=readonly ./examples/forward
```

All 46 selected top-level tests passed without skips. The Memory
example completed MT after an accepting Continue and returned a typed
congestion error for MO. The [relay controls](../legacy_ingress_test.go)
accepted an inbound MO without IMSI and rejected a new outbound MO
with that omission. The MT control rejected an empty Begin followed
by the first Invoke in Continue. The same Invoke in Begin reached its
handler. Acceptance of a pending Invoke and deferred submission of a
first Invoke have different state requirements.

A separate socket-free public API check followed
[`TestSIGTRANAssociationContract`](../sigtran_association_linux_test.go).
Starting from `singleConfig()`, set both management initiators to
`InitiateLocally`, both SSNs to 8, `Receive` to `{MORelayV3}` and
`Originate` to `{MTRelayV3}`. Call `OpenAssociation` with an already
canceled context. Configuration validation precedes cancellation.

| Inbound / outbound RC | Inbound / outbound NA | Expected and observed |
| --- | --- | --- |
| 0 / 0 | omitted / omitted | `context.Canceled` |
| 0 / 0 | 0 / 0 | `context.Canceled` |
| omitted / omitted | omitted / omitted | `ErrConfig` |
| 0 / 1 | omitted / omitted | `ErrConfig` |
| 0 / 0 | omitted / 0 | `ErrConfig` |

Zero denotes a present field. Every call returned a nil association
and left node statistics at zero. This tests local configuration only.
The [HD preflight](roadmap/k13-legacy-lookups.md#gateway-preflight-on-2026-12-19)
did not establish the peer's wire scope. The following run exercised
management independently. Live DATA and both relay legs remain open.

## Independent HD management

**2026-12-19 · IP-SM-GW · second IPSP pair · management passed.**
An [external Go listener](../examples/hdpeer/README.md) ran on the MSC
simulator server in a dedicated Linux 6.6.114.1 guest. It used only
mapkit public APIs. The legacy ASP stayed offline and read-only. A
temporary point-to-point link restricted the guest to the selected
SCTP address and port pair, with no default route. The link blocked
M3UA DATA in both directions. Both MAP procedure lists were empty.
Neither host loaded kernel SCTP.

The build used the unreleased worktree based on `ec238d9`, Go 1.27.5
linux/amd64, `CGO_ENABLED=0`, `-tags mapkit_sctp -mod=readonly -trimpath`
and `-ldflags='-s -w'`. The separate module `example.org/hdqualification`
selected a private file-proxy preview `v0.0.0-localtest`, without a
replacement. The [pins](../go.mod) included go-m3ua at `184d9ca3a994`
and go-sctp at `2d7d4d9cb936`. These SHA-256 values identify the
**field build**, before the follow-up regression and documentation.

| Input or artifact | Digest |
| --- | --- |
| Candidate inventory, 295 files | `c3957eee49ab16f41db606e40feff705e89ee2f26177fe3d08c2d50ce87c8166` |
| Go sources and tests | `5ead3a2e0e8319358519c7b539bc933454ec95c0798d12f7af670517a830e671` |
| External module list, `go list -m -mod=readonly all` | `c5c4775367a8ef69b6d925703f4bd47bea4b871916109e68640aa821b5604df3` |
| Executable verified on the MSC server | `aac033915d7559fd3124180a6e1902f241abb21c3b7107d6bc827dd7b6e01346` |

### Observed management exchange

The initial link check missed a split serial readiness line and passed
zero frames. After buffering complete lines, the following correlated
sample ran from 04:00:54 to 04:01:19 UTC. The read-only HD status
queries executed during the hold and again after close. The manager
reported an audit log rotation warning. No log permissions were changed.

| Check | Observation |
| --- | --- |
| SCTP | HD sent INIT. The listener answered. Both cookie messages completed. The socket reported 17 streams in each direction. HD counted one established association. |
| IPSP Single Exchange | Stream 0 carried client ASPUP and HD ACK without RC or NA, then client ASPAC and HD ACK with Loadshare and one explicit RC 0 each, without NA. HD sent AS state notifications without RC. |
| Readiness | `WaitReady` returned successfully. The AS and binding remained eligible after 25 seconds. HD showed the second SP and AS Active and the second SCCP destination Allowed. The other path stayed Down and Prohibited. |
| Retirement | ASPIA and ASPDN were acknowledged. A fresh HD INIT during shutdown completed SCTP setup and immediately shut down without another ASPUP. The guest reported zero associations and the client had zero pending, dialogue, inbound and rejection counts. HD returned to zero associations, both SPs and ASes Down and both SCCP destinations Prohibited. |

### DATA evidence and decision

No live DATA was observed. Two **historical** captures matched the
same two addresses, ports, point codes, NI and SCCP service indicator.
Counts below are complete, unfragmented M3UA DATA observations, without
deduplication. They cannot establish the current deployment's behavior.

| Direction | Capture A | Capture B | RC field | NA field |
| --- | ---: | ---: | --- | --- |
| HD to MSC | 9 | 10 | absent | 8 |
| MSC to HD | 7 | 8 | present, 0 | 8 |

The historical sample includes deferred MT Invokes and no observed
local 46 Invoke for this exact pair. The [earlier MO example](roadmap/k13-legacy-lookups.md#ip-sm-gw-relay-observations)
cannot supply the missing evidence. The active gateway allowed CS
fallback after IMS failure. ReadyForSM and number conversion were
enabled. The guide and older peer used different service centres.
An isolated subscriber, translated parties and safe return path were
unconfirmed. The field run stopped at management by agreement.

| Live case | Verdict |
| --- | --- |
| I1, gateway MO to mapkit | **Blocked before exchange.** No registration or SIP submission. |
| Direct MT to gateway | **Blocked before exchange.** No MT Begin or IMS delivery attempt. |

Both CSCF simulators retained zero registration, MO and MT counters.
The queue simulator stayed stopped, XFW local ACK stayed off, and all
three queues were empty with their prior sizes. The temporary link,
private profile and guest images were removed. No product configuration,
dependency or release changed.

### Controlled DATA reproduction

Run [TestSIGTRANLoopbackIPSPRelayScope](../sigtran_ipsp_wire_linux_test.go)
on a separate isolated kernel. Compile on the build machine and run
the resulting executable only in a guest with loopback and SCTP.

```sh
CGO_ENABLED=0 GOWORK=off GOTOOLCHAIN=local GOPROXY=off go test \
  -tags mapkit_sctp -mod=readonly -trimpath -ldflags='-s -w' -c -o /tmp/scope.test .
# Inside the loopback-only guest
MAPKIT_SCTP_LOOPBACK=1 GOMAXPROCS=2 /scope.test -test.v -test.timeout=70s \
  -test.run '^TestSIGTRANLoopbackIPSP(RelayScope|Wire)$' -test.count=3 -test.shuffle=on
```

All three repetitions passed in one fresh MSC guest with no network
adapter, no skips and zero remaining associations. The synthetic peer
acknowledged Loadshare with explicit RC 0. All DATA carried NA 8.
With RC omitted, the MO Begin was rejected before admission and the
matching MT End left the original Call pending. Each refusal added one
association `Scope` rejection. Adding only RC 0 to the same payload
admitted the MO, produced its matching End and completed the MT Call
exactly once. Both outgoing DATA messages matched the exact route.
The public [driver path](../sigtran_driver_linux.go) requires explicit
RC even after the AS is resolved. This strict regression remains in
place alongside the [private HLR/CS tests](sigtran-ipsp.md#internal-hlr-and-cs-adapter).

## Offline relay captures

The [three-trace review](roadmap/relay-captures.md) checked 1,116 DATA
observations from two IP-SM-GW captures and one merged SMS-FW capture.
The candidate parsed 1,100 at the offline DATA layer and 1,106 at the
typed MAP layer when given independently extracted TCAP. These sets
overlap. [Frame-level controls](roadmap/relay-captures.md#isolated-differences)
separate priority, UDT ordering, context, component count and TPDU
failures. No live DATA claim or independent procedure pass follows.

The subsequent [K9 directional DATA matrix](sigtran-ipsp.md#directional-data-scope)
used synthetic SCCP markers on a loopback-only kernel. It distinguishes
AS resolution, received TLVs, the two pinned write APIs and the current
mapkit admission rules for each observed scope. The
[writer tests](roadmap/k9-directional-rc.md#what-the-pinned-writer-guarantees)
cover raw DATA under socket and control contention, shared deadlines,
owner cancellation and peer ABORT. Separate fault injection checks
single completion and no replay in the existing driver.

The [internal HLR/CS adapter](sigtran-ipsp.md#internal-hlr-and-cs-adapter)
passed isolated SRI-SM, MO and MT tests with omitted inbound RC and
explicit outbound RC 0. The [internal SMSC adapter](sigtran-ipsp.md#internal-smsc-adapter)
omits RC in both DATA directions. Both profiles require NA 8. The
SMSC tests also cover stalled submission, shutdown during control
contention and generation reuse.

After [API review](roadmap/k9-directional-rc.md#public-api-review),
[OpenIPSPWithDataRC](sigtran-ipsp.md#explicit-data-rc-selection)
added a single declaration under `linux && mapkit_sctp`. Existing
constructors and the default inventory stayed unchanged. The
[external suite](sigtran-ipsp.md#external-consumer-verification)
uses separate application and raw socket processes to check K11 and
K12 in both DATA profiles. The earlier review wrapper is retired.
The [external acceptance criteria](roadmap/v0.3.0-acceptance.md#external-acceptance-for-the-new-entry-point)
apply to the candidate. Independent HD DATA remains unverified.

### Directional IPSP acceptance

**2026-12-19 · Passed locally on the v0.3.0 worktree based on
`ec238d9`.** The [external consumer procedure](sigtran-ipsp.md#external-consumer-verification)
used Go 1.27.5 linux/amd64, race detection and an offline file proxy.
The test binary reports `example.org/mapkit-consumer.test` and
`github.com/skill215/mapkit v0.0.0-localtest`. All ten module versions
match [go.mod](../go.mod) with no replacement. The build had 586
default declarations and 68 tagged additions. The only change to
the prior inventory was `OpenIPSPWithDataRC`.

| Input at test time | SHA-256 |
| --- | --- |
| Go source and tests | `de6aba74f1fa0fc7ff244ca7aaa7e16ec20c2a0e1cd511590168b08e9a272bc2` |
| 309-file module inventory before recording these results | `488baff411e5587b923c200e90a6e35e160c80b75bb50b71d20a4e20da880535` |
| Consumer binary | `23909cdbba9af6e3ad3c79ac090333d71cb897493517101ba6bdf5bf652e53bd` |
| Internal binary | `15b5f3c11ca31dbd765d5029b67ae08f5947e9f08d37a3ebd07b4af8a98241ef` |

QEMU 10.2.1 TCG ran Linux 6.6.114.1 with two virtual CPUs, 1536 MiB,
loopback only, no network device and no shared mounts. The host had no
registered SCTP stack. Each seed below identifies a separate cold boot.

| Test selection | Groups per boot | Shuffle seeds |
| --- | --- | --- |
| External client | 9 loopback and 2 configuration | `1797660279114125860`, `1797660351955114660`, `1797660419967753860` |
| Internal complement | 25 loopback and 1 configuration | `1797659967918112360`, `1797660039100582090`, `1797660108836267370` |

All selected groups passed with no skips, race reports or remaining
SCTP associations. Each external boot matched 19 OTID and Invoke pairs
per [client and socket combination](sigtran-ipsp.md#external-consumer-verification).
That gives 228 matched transactions over three boots, including
deliberate cancellation and loss. The four combinations per boot
each exercised one ordinary MO and one ordinary MT. The raw peer
shared public codecs with the client. Independent product routing and
delivery remain unverified.

Both builds passed vet and socket-free race suites. The tagged SIGTRAN
suite passed 100 shuffled socket-free rounds. The verifier installed
53 current, 31 v0.1.0 and 40 v0.2.0 external test files. Each client
set passed in both builds. The inventory checks passed 13 unit tests.

## Evidence matrix

| Procedure and role | Fixed bytes | Memory API | Linux SIGTRAN loopback | Independent peer |
| --- | --- | --- | --- | --- |
| SRI-SM initiator, direct Gateway v3 | Pass | Pass | Pass | Unverified |
| SRI-SM responder, direct Gateway v3 | Pass | Pass | Pass | Unverified |
| SRI-SM initiator, accepting Continue then result in End | Pass | Pass | Pass | Unverified |
| SRI-SM responder, accepting Continue then result in End | Pass | Pass | Pass | Unverified |
| SRI-SM initiator, terminal Continue then empty End | Pass | Pass | Pass | Unverified |
| SRI-SM responder, terminal Continue then empty End | Pass | Pass | Pass | Unverified |
| User Abort, both directions after acceptance | Pass | Pass | Unverified | Unverified |
| Dialogue, transaction and MAP provider Abort, responder to initiator | Pass | Pass | Unverified | Unverified |
| Rejected AARE, responder to initiator | Pass | Pass | Unverified | Unverified |
| Reject in End or Continue, original ID or NULL | Pass | Pass | Unverified | Unverified |
| Optional SRI-SM parameters and unknownSubscriber diagnostic, both roles | Pass | Pass | SM-RP-MTI and IMSI unknown | Unverified |
| Future MAP additions, receiving request or result | Pass | Pass | Unverified | Unverified |
| HSS example, original SRI-SM A and IP-SM-GW lookup B | A uses generated frames | Pass for B | Unverified | Unverified |
| SMS-DELIVER and SMS-SUBMIT, encode and parse | Pass | Offline only | Unverified | Unverified |
| MAP SM-RP-DA, SM-RP-OA and SM-RP-UI fields | Pass | Offline only | Unverified | Unverified |
| MT-ForwardSM, both roles, first transfer | Pass | Pass | Pass | Unverified |
| MO-ForwardSM, both roles, first transfer | Pass | Pass | Pass | Unverified |
| AlertServiceCentre v2, both roles | Pass | Pass | Pass | Unverified |
| ReportSM-DeliveryStatus, both roles, baseline | Pass | Pass | Pass | Unverified |
| ReportSM-DeliveryStatus, Release 19 serving-node lists | Pass | Pass | Pass | Unverified |
| ReadyForSM v3, both roles, IMSI | Pass | Pass | Pass | Unverified |
| Internal transport lifetime and path binding | Uses existing TCAP codecs | Pass with a test driver | Pass for fresh associations | Unverified |
| SCCP UDT and UDTS, SSN, point code and GTI 4 | Pass | Offline only | Pass for static routes | Unverified |
| M3UA DATA, routing label, scope and notice separation | Pass | Offline only | Pass | Unverified |

Pass applies only to the tested subset below. Memory tests exchange
owned TCAP bytes. They exercise no SCCP, M3UA or SCTP path. No
independent gateway or vendor stack participated. NULL Reject input is
injected through a controlled memory port. A public responder reflects
the known Invoke ID. No mapsim REST service participated.

**K4.4 · 2026-12-17.** The [socket-free checks](#socket-free-transport-checks),
[offline codecs](#offline-sigtran-checks) and [Linux loopback](#linux-loopback-checks)
validate separate layers. The Linux column records local kernel
exchanges between two mapkit endpoints. The [procedure matrix](#k44--procedure-matrix)
records the exact role, outcome and cleanup checks. No external peer was contacted.

## Supported single-invoke profile

One TC-Begin carries an AARQ and one local Invoke. Gateway v3 context
`0.4.0.0.1.0.20.3` selects SRI-SM with opcode 45 or
[ReportSM-DeliveryStatus](report-sm-delivery-status.md) with opcode 47.
The two [relay v3
profiles](forward-sm.md) select MT with opcode 44 or MO with opcode 46.
The [Alert v2 profile](alert-service-centre.md) selects opcode 64
under `0.4.0.0.1.0.23.2`. The [ReadyForSM profile](ready-for-sm.md)
selects opcode 66 under `0.4.0.0.1.0.24.3`.
The first TC-Continue or
direct TC-End carries an accepting AARE. An exchange delivers at most
one terminal component. Abort has no component portion.
[TCAP failures](tcap-failures.md#upstream-review-and-wire-limits)
describe the supported reason and problem values. Input and output are capped
at 4096 bytes per TCAP message. TIDs are one to four octets. The runtime
issues four-octet IDs and uses Invoke ID 1 within each new dialogue.
The codec handles signed one-octet Invoke IDs.

| SRI-SM parameter | Current behavior |
| --- | --- |
| Request | MSISDN, priority, service centre, address metadata, optional control flags, MTI, SMEA, delivery intent, IMSI and correlation. |
| Result | Mandatory IMSI and primary number. Preserve LMSI, additional and third numbers, node indicators, Diameter fields, dedicated SMSF addresses and guidance. |
| Error | Local code 1, unknownSubscriber. Preserve absent and empty parameters and explicit diagnostics including zero. |
| Extensions | Accept supported values alongside unknown additions. Flag ignored data, reject malformed BER and prevent implicit encoding of partial parameters. |

See the [K2.3 field contract and limits](srism-fields.md). The supported
MAP dialogue information covers Abort, refusal and the MT LMSI
destination reference in MAP-OPEN.
The standalone decoder cannot check a response against a request without
the caller supplying the offer.

## Synthetic wire vectors

The three direct files were originally constructed for mapsim independently
of the serializer using [Q.773](https://www.itu.int/rec/T-REC-Q.773/en)
and [TS 29.002 V17.3.0](https://www.etsi.org/deliver/etsi_ts/129000_129099/129002/17.03.00_60/ts_129002v170300p.pdf)
§§17.3, 17.6.6, 17.7.6 and 17.7.8. They contain synthetic data only.
The development reference is
[TS 29.002 V19.1.0](https://www.etsi.org/deliver/etsi_ts/129000_129099/129002/19.01.00_60/ts_129002v190100p.pdf).
The baseline does not demonstrate compatibility outside these tested fields.

| File | Octets | Expected component |
| --- | ---: | --- |
| [begin.hex](../codec/testdata/begin.hex) | 71 | OTID `0012a007`, Invoke 7, operation 45 |
| [result.hex](../codec/testdata/result.hex) | 85 | Same DTID, ReturnResultLast 7, operation 45 |
| [unknown.hex](../codec/testdata/unknown.hex) | 62 | Same DTID, ReturnError 7, error 1 |

The K2.1 vectors below were assembled by hand from the synthetic direct
AARE, component and TID octets. Their transaction tags and lengths follow
[Q.773](https://www.itu.int/rec/T-REC-Q.773/en) Tables 5 and 6. The
peer OTID is `00be01` and the DTID is `0012a007`. The two different
lengths and leading zeroes are intentional. Dialogue confirmation follows
[Q.774](https://www.itu.int/rec/T-REC-Q.774/en) §3.2.1 and the mapping in
[TS 29.002 V19.1.0 §7.5](https://www.etsi.org/deliver/etsi_ts/129000_129099/129002/19.01.00_60/ts_129002v190100p.pdf#page=66).
[The V17.3.0 baseline, Annex C.2.2](https://www.etsi.org/deliver/etsi_ts/129000_129099/129002/17.03.00_60/ts_129002v170300p.pdf#page=1012)
describes the component-free first backward Continue. These are local
tests of the common fields and sequencing. They cover no negotiated
Release 19 options or generic parameter segmentation.

| File | Octets | Expected backward frame |
| --- | ---: | --- |
| [continue.hex](../codec/testdata/continue.hex) | 57 | Continue with AARE only |
| [continued-end.hex](../codec/testdata/continued-end.hex) | 41 | End with result 7, no AARE |
| [continue-result.hex](../codec/testdata/continue-result.hex) | 90 | Continue with AARE and result 7 |
| [continue-error.hex](../codec/testdata/continue-error.hex) | 67 | Continue with AARE and error 1 for invoke 7 |
| [followup-result.hex](../codec/testdata/followup-result.hex) | 46 | Subsequent Continue with result 7, no AARE |
| [empty-end.hex](../codec/testdata/empty-end.hex) | 8 | End with DTID only |

K2.2 adds eight synthetic vectors assembled separately from the
serializer. The Abort encodings use the original synthetic DTID,
the dialogue abstract syntax and, where present, one MAP EXTERNAL.
The Reject fixtures use an integer Invoke ID or explicit ASN.1 NULL.
See the [upstream and standards review](tcap-failures.md#upstream-review-and-wire-limits).

| File | Octets | Expected failure |
| --- | ---: | --- |
| [user-abort.hex](../codec/testdata/user-abort.hex) | 28 | User ABRT, no user information |
| [provider-abort.hex](../codec/testdata/provider-abort.hex) | 28 | Dialogue-provider ABRT |
| [p-abort.hex](../codec/testdata/p-abort.hex) | 11 | Transaction P-Abort, resource limitation |
| [map-user-abort.hex](../codec/testdata/map-user-abort.hex) | 47 | MAP user resource limitation |
| [map-provider-abort.hex](../codec/testdata/map-provider-abort.hex) | 48 | MAP provider invalid PDU |
| [refusal.hex](../codec/testdata/refusal.hex) | 52 | Rejected AARE, Gateway v2 suggestion |
| [reject.hex](../codec/testdata/reject.hex) | 62 | End, Invoke 7, unrecognized operation |
| [reject-null.hex](../codec/testdata/reject-null.hex) | 66 | Continue, NULL ID, general problem zero |

K2.3 adds four hand-assembled vectors built from the original TCAP
headers, independently calculated MAP tags and updated lengths. The first
three cover the common V17.3.0 and V19.1.0 definitions. The last one
simulates future additions. Its unknown fields carry no assigned meaning.

| File | Octets | Expected fields |
| --- | ---: | --- |
| [optional-begin.hex](../codec/testdata/optional-begin.hex) | 122 | National ISDN and unknown/unknown, empty PCS, flags, explicit zero MTI and delivery intent, SMEA, IMSI and correlation |
| [optional-result.hex](../codec/testdata/optional-result.hex) | 114 | All-zero LMSI, GPRS indicator, MSC and SGSN CHOICEs, delivery times 30 and 600 |
| [diagnostic.hex](../codec/testdata/diagnostic.hex) | 67 | unknownSubscriber with explicit diagnostic zero |
| [extended-result.hex](../codec/testdata/extended-result.hex) | 109 | Location tag 18 and result tag 32 ignored, LMSI, GPRS indicator and guidance retained, routing incomplete |

[Field tests](../codec/fields_test.go) check exact bytes for the first
three vectors, all supported address code pairs, independent Diameter
positions, SMSF offers and optional zeroes. [Extension tests](../codec/extensions_test.go)
verify the receive-only fourth vector, reserved MTI, unknown enums,
containers, private and PCS entries, malformed and duplicate fields,
unsafe integer conversion and the eight-entry diagnostic limit.
Fuzzing checks semantic round trips and the refusal to re-encode
partially understood SRI-SM values.

[Direct tests](../codec/srism_test.go), [Continue tests](../codec/response_test.go)
and [failure tests](../codec/failure_test.go) check decoded values and
fixed output bytes. They include a leading zero, both supported BER true
encodings, truncated prefixes and malformed values. The fixture author
and implementation share AI assistance. To inspect the ASN.1 structure
independently, use OpenSSL and xxd from the repository root.

```sh
for f in codec/testdata/*.hex; do
  xxd -r -p "$f" | openssl asn1parse -inform DER -i
done
```

## SMS adapter checks

- [Independent TPDU vectors](../sms/sms_test.go) cover both directions,
  packed GSM 7-bit, strict UCS-2, binary, alphanumeric originators, a
  negative time zone, validity formats and TP flags. Verify the first
  multipart boundary, one- and two-octet references, escape pairs,
  MR wrap and custom headers. The header-only pair verifies that six
  header octets need seven septets and a fill bit.
- [Negative cases](../sms/negative_test.go) reject truncated frames,
  invalid dates, wrong directions, incompatible fields, surrogate
  pairs, duplicate concatenation IEs and overflow beyond 255 segments.
  Concurrency tests reuse one template and decode shared immutable
  segments. Fuzzing checks direction exclusivity and original bytes.
- [Relay tests](../codec/relay_test.go) use hand-assembled V17.3.0
  CHOICE alternatives, including all-zero LMSI and both explicit
  NULLs. Verify absent and conflicting choices, SignalInfo at 1 and
  200 octets, invalid lengths, byte ownership and BER re-encoding.
- [Ingress tests](../continue_ingress_test.go) distinguish a mismatched
  transaction from an invalid context on a matched one. [Table tests](../internal/dialogue/table_test.go)
  check that an operation binding outlives the invoke, expires with the
  transaction and cannot be resolved by a stale peer generation.
- The [SMS example](../examples/sms/main.go) checks each BER field
  separately. The ForwardSM checks below cover complete arguments.

## ForwardSM checks

The [six fixtures](../codec/testdata) use independently assembled
V17.3.0 BER fields. The common four-octet TID and Invoke ID 7 come
from the synthetic SRI-SM examples. The two relay OIDs, local codes,
component tags, arguments and lengths were assembled without the MAP
serializer. The TPDU contents come from the independent SMS vectors.

| Fixture pair | MT | MO |
| --- | --- | --- |
| `mt-begin`, `mo-begin` | IMSI DA, SC OA, packed DELIVER | SC DA, MSISDN OA, binary SUBMIT, IMSI |
| `mt-result`, `mo-result` | Bare ReturnResultLast | Opcode and present empty SEQUENCE |
| `mt-error`, `mo-error` | Absent subscriber with diagnostic zero | SM delivery failure with congestion cause |

- [Argument tests](../codec/forward_test.go) compare exact octets in
  both directions, preserve optional zeroes, verify MAP-OPEN for LMSI
  and reject mismatched choices, context, opcode and TPDU. A separate
  case strips the optional MO IMSI to check receive compatibility.
- [Reply tests](../codec/forward_reply_test.go) exercise each allowed
  error, both system failure alternatives, cause sets, result presence,
  unknown additions, wrong-direction replies and malformed extensions.
- [Memory tests](../forward_test.go) interleave MT, MO and SRI-SM,
  answer out of order and exercise partially configured workers,
  Continue, refusal, explicit Abort, Reject, silence, deadlines, closure,
  bounded admission and competing writers. [Injected responses](../forward_ingress_test.go)
  verify that the wrong generation, refusal, context, operation, Invoke
  ID or an unoffered retransmission time cannot consume an MT request.
- The [application example](../examples/forward/main.go) runs MT and MO
  in opposite directions over one memory connection. It performs no
  automatic SRI-SM query, retransmission or domain selection.

## AlertServiceCentre checks

K3.3 requires the v2 context and code 64, a confirmed reply without
a MAP result parameter, correct v2 user errors and one completion per
admitted invoke. Both roles share the same limits and deadlines as the
three previous procedures. See the [wire contract](alert-service-centre.md)
for the TS 29.002 V19.1.0 and V17.3.0 references.

- Six synthetic [fixtures](../codec/testdata) were assembled separately
  from the encoder with TID `0012a007`, Invoke ID 7 and the Alert v2 OID.
  `alert-begin` uses two ISDN addresses. `alert-event` uses a dummy
  MSISDN, an IMSI and event zero. `alert-result` ends in
  `6c 05 a2 03 02 01 07`. The `alert-system`, `alert-missing` and
  `alert-unexpected` frames carry codes 34, 35 and 36. Only the first
  includes a parameter, NetworkResource zero.
- [Codec tests](../codec/alert_test.go) compare the six frames in both
  directions and check event, time, address and alternative identity
  presence. They reject legacy context and opcode combinations, invalid
  event values, hidden repeats, result sequences and cross-version
  system failure parameters. Unknown additions block re-encoding.
  Fuzzing covers both forward and backward frames.
- [Public API tests](../alert_test.go) interleave four procedures, complete
  in reverse order, dispatch concurrent calls and check missing callbacks,
  validation retries, silence, refusal, Reject, cancellation, explicit
  Abort, close and competing decisions. [Injected frames](../alert_ingress_test.go)
  verify context and Invoke ID checks, missing replies, retained capacity
  after a terminal Continue, End cleanup and shutdown.
  [Table tests](../internal/dialogue/table_test.go) also reject mixed
  reply types before encoding or completing a live alert.
- The [example](../examples/alert/main.go) runs an HLR and SMS-IWMSC in
  memory. No external service centre, subscriber database or transport
  participates. The [benchmarks](benchmarks.md#alertservicecentre) measure
  fixed bytes and memory exchanges separately.

## ReportSM-DeliveryStatus checks

K3.4 requires independent operation binding under Gateway v3, both
roles, all three delivery outcomes, optional result presence and the
four permitted errors. [TS 29.002 field rules and release boundaries](report-sm-delivery-status.md)
apply to both the encoder and decoder.

- The twelve synthetic [report fixtures](../codec/testdata) reuse the
  Gateway v3 dialogue fields, TID `0012a007` and Invoke ID 7. The BER
  component tags and lengths were assembled separately from mapkit.
  The ten baseline frames use fields shared by V17.3.0 and V19.1.0.
  `report-memory`, `report-absent` and `report-success` encode outcomes
  0, 1 and 2. The second includes diagnostic zero. `report-bare`,
  `report-empty` and `report-stored` distinguish an omitted result
  sequence, an explicit empty parameter and a stored MSISDN.
  `report-unknown`, `report-full`, `report-missing` and `report-unexpected`
  carry codes 1, 33, 35 and 36. The two Release 19 frames,
  `report-failed` and `report-registered`, exercise an ISDN number
  in tag 18 and a Diameter identity pair in tag 0 respectively.
- [Offline tests](../codec/report_test.go) compare exact bytes in both
  directions. They cover the five-entry limit, list ownership, all
  domain indicators, diagnostic zero and 255, alternate identities,
  single-attempt restrictions and malformed or repeated fields.
  The fuzz target checks semantic round trips and partial-value handling.
- [Public tests](../report_test.go) interleave SRI-SM and delivery reports
  across workers, check capability isolation across links and reconnects,
  and exercise validation retries, delayed Continue, terminal Continue,
  cancellation, explicit Abort, refusal, silence, shutdown, competing
  decisions and missing callbacks. [Injected responses](../report_ingress_test.go)
  verify that wrong opcodes, an unsolicited registered list and an
  invalid refusal cannot consume the report. Identical unknownSubscriber
  components reach their original typed calls.
- The [application example](../examples/report/main.go) separates the
  delivery outcome from the HLR's MAP reply. [Benchmark cases](benchmarks.md#reportsm-deliverystatus)
  exercise fixed frames and a memory round trip independently.

## ReadyForSM checks

K3.5 requires the IMSI form of operation 66 under MWD management v3,
both reasons, all supported indicators, distinct result parameter
forms, the four operation errors and one completion per admitted call.
The [field contract](ready-for-sm.md) explains the service text and
ASN.1 difference for `systemFailure`.

- Twelve synthetic [ready fixtures](../codec/testdata) were assembled
  separately from the encoder using TID `0012a007` and Invoke ID 7.
  [ready-present](../codec/testdata/ready-present.hex) has context OID
  bytes `04 00 00 01 00 18 03`, operation `02 01 42` and a 15-digit
  IMSI ending in `40 f2`. `ready-memory` uses six digits without a
  filler nibble. `ready-gprs` includes NULL and four zero time octets.
  `ready-ims` uses the additional [1] NULL after an empty container.
- `ready-bare`, `ready-empty` and `ready-container` distinguish a bare
  acknowledgement, an empty result parameter and an empty extension
  container inside the result. `ready-continue` returns the bare
  acknowledgement with OTID `00be01`. `ready-unknown`, `ready-facility`,
  `ready-missing` and `ready-unexpected` cover diagnostic zero, an empty
  error parameter, an absent parameter and unexpected subscriber presence.
- [Codec tests](../codec/ready_test.go) compare bytes in both directions,
  mutate the context, operation, TBCD, ENUMERATED, indicators, time,
  extension ordering and error codes, and prevent re-encoding omitted
  fields. They check that delivery report and readiness error parameters
  remain distinct named types. Fuzzing starts from all twelve frames.
- [Public tests](../ready_test.go) submit all six operations to one
  peer and answer in reverse order. Two workers also handle concurrent
  notifications. Cases include cancellation, expiry, competing handles,
  refusal, Abort, Reject, shutdown and an unconfigured handler.
  [Injected responses](../ready_ingress_test.go) check wrong contexts,
  Invoke IDs and result opcodes, a refusal after acceptance, missing
  replies, and capacity retained after a terminal Continue until End.
- The [application example](../examples/ready/main.go) confirms two
  readiness notifications and sends one subsequent alert under its own
  context. [Benchmarks](benchmarks.md#readyforsm) measure the two
  request shapes, result presence, unknownSubscriber and a memory exchange.

## Socket-free transport checks

K4.1 requires bounded submission while a writer stalls, independent
progress on another peer, accurate identity checks and complete cleanup
on failure or concurrent shutdown. The [transport tests](../transport_test.go)
exercise real Node and TCAP code with a channel-based driver.

- Invalid or duplicate attachment leaves the driver with its caller.
  A successful attachment closes the driver once and releases its
  queue, including when the first read fails immediately.
- The sender owns a byte copy. With one frame in flight and one queued,
  the next submission yields one `ErrTransport` outcome. A second peer
  can still complete a memory exchange. Cancellation and both local
  deadlines progress while the driver is blocked.
- A terminal Continue precedes the empty End. A one-slot queue behind
  a blocked write admits only Continue. Two free slots admit both.
- The reader discards matching TCAP frames with a wrong remote, route,
  association or epoch. Both a valid Begin and a matching reply must
  still work on the selected path.
- Read or write failure releases pending, queued, accepted and
  waiting-for-End work. A result delivered in Continue remains final.
  The shutdown race combines submission, cancellation, driver failures
  and competing Close calls. A stale reader cannot complete a new call
  even if it supplies the correct TID. Node shutdown waits for a
  detached generation still finishing its last read.

The fake driver supplies path metadata directly. SCCP address checks,
M3UA readiness, SCTP restart and physical I/O need separate evidence.

## Offline SIGTRAN checks

K4.2 requires byte-exact SCCP UDT, UDTS and M3UA DATA, scope presence,
address-dependent size checks and separation of return notices. See the
[supported wire profile](sigtran.md). The [eight fixtures](../sigtran/testdata)
were assembled independently of the Go adapters using the existing
synthetic TCAP Begin and result. The SCCP pointers were calculated
from the address lengths. Each DATA has a network-order common header,
Protocol Data tag 0x0210 and padding to a four-octet boundary.

| Fixture suffix | SCCP octets | DATA octets | Independent check |
| --- | ---: | ---: | --- |
| ssn | 83 | 108 | Class 0, SSNs 6 and 8, no optional DATA parameters |
| pc | 101 | 136 | Reverse label, little-endian SCCP point codes, class 1 with return option, explicit routing context zero |
| gt | 97 | 148 | Odd and even GT digits, pointers 3/12/21, network appearance and correlation ID zero, routing context 17 |
| notice | 97 | 140 | UDTS cause 4, reversed addresses and label, unchanged original Begin |

- [Adapter tests](../sigtran/sigtran_test.go) compare all eight encodings
  and decode owned values. Both UDT and UDTS accept 255, 252 and 242
  user octets for the SSN, point-code and GT pairs respectively. Each
  case rejects one additional octet with no partial output.
- Mutations cover invalid BCD, spare bits, unsupported addresses and
  causes, class, pointers, truncation, header lengths, repeated scope,
  invalid labels and non-SCCP service indicators. Unknown parameters
  prevent implicit re-encoding. The route checks reject wrong addresses,
  missing or mismatched scope, and a returned Begin.
- [Workload tests](../sigtran/workload_test.go) exercise concurrent
  readers and writers with immutable inputs. FuzzSIGTRAN checks exact
  SCCP bytes and semantic DATA round trips. See the [benchmark
  results](benchmarks.md#offline-sigtran) and [example](../examples/sigtran/main.go).
- The cached upstream tests passed for go-sccp, go-sccp/params,
  go-m3ua/messages, go-m3ua/messages/params and go-pointcode. The
  default package dependency list contains neither go-sctp nor the
  go-m3ua endpoint package.

## Linux loopback checks

K4.3 requires separate evidence of SCTP establishment, AS activation,
exact destination availability, SCCP routing and a completed Invoke.
Follow the [isolation rules](sigtran-testing.md#isolation-and-skip-criteria).
The default build omits the native endpoint. The offline workflow
compiles the optional driver on Linux and runs its
[socket-free checks](../sigtran_driver_linux_test.go) under the race detector.

```sh
go vet -mod=readonly -tags mapkit_sctp ./...
go test -mod=readonly -race -tags mapkit_sctp -run='^TestSIGTRAN' \
  -skip='^TestSIGTRANLoopback' -shuffle=on -count=10 .
```

Use the following commands **only inside an isolated Linux environment**
with native SCTP already registered, loopback up and procfs mounted.
The [kernel tests](../sigtran_linux_test.go) skip explicitly without
opt-in or a visible `/proc/net/sctp/assocs`. A skip gives no loopback
evidence. After admission an error or timeout fails the test.

```sh
MAPKIT_SCTP_LOOPBACK=1 go test -mod=readonly -tags mapkit_sctp -v -race \
  -run='^TestSIGTRANLoopback' -shuffle=on -count=1 -timeout=90s .
MAPKIT_SCTP_LOOPBACK=1 go run -tags mapkit_sctp ./examples/loopback
```

| Case | Acceptance criterion |
| --- | --- |
| Establishment | Both SCTP sockets report ESTABLISHED, both associations have an active ASP, the SGP has an active AS and the ASP has received DAVA for its exact DPC. |
| SRI-SM | From each side complete a direct End and an accepting Continue followed by a result in End. Check the caller's acceptance signal, IMSI, network node number, one outcome and drained state. |
| Ingress | Send a UDTS carrying a complete Begin, a wrong DPC and a wrong SSN over the same stream as a valid MAP error. Count one notice and two drops. Only the valid response completes the pending call. |
| Limits and deadlines | Reject an oversize request without retiring the pair, time out a separately ignored request, then exchange another valid request. |
| AS withdrawal | On a connected pair before worker attachment, confirm ASP Inactive Ack and refuse writes in both directions. With workers running, withdraw the AS at the SGP and check retirement separately. |
| Failure and reconnect | Exercise DUNA, AS loss, SCTP abort and context cancellation with a live Invoke. Check both owners, a single transport failure, an invalidated old handle and a successful fresh association. |
| Cleanup | Race peer, node, pair and context shutdown. Verify endpoint completion and empty association tables. Cancel setup with a waiting listener and compare socket descriptor counts. |

The [driver tests](../sigtran_driver_linux_test.go) also inject stale
epochs, pending or missing bindings, missing and duplicate scope fields,
invalid routing labels and malformed payloads without sockets. The live
tests cover absent and explicit zero Network Appearance and explicit
zero Routing Context. A live SCTP restart remains unverified.

### Local loopback run · 2026-12-17

Go 1.27.5 linux/amd64 built the tagged race test binary. A disposable
QEMU guest booted Linux `6.6.114.1-microsoft-standard-WSL2` with only
the loopback interface and the matching native SCTP module in the guest.
No host module, host setting or external endpoint was used for the link.
The tagged SIGTRAN suite passed 25 shuffled repetitions with no skips.
A separate Go module used a fresh cache and a local file proxy with
a synthetic archive and no replacement. Its race-enabled
[example](../examples/loopback/main_linux.go) completed SRI-SM in the
guest. This first run covered SRI-SM. K4.4 adds the cases below.

## K4.4 · Procedure matrix

The [shared cases](../procedure_matrix_test.go) exercise the same six
requests on an in-memory link and a [Linux pair](../sigtran_procedures_linux_test.go).
Forward uses the ASP as caller and the SGP as responder. Reverse swaps
the roles. MT and MO keep their original TPDU directions in both runs.

Each Pass below covers a direct End, an accepting Continue followed by
End and a terminal Continue followed by a separate empty End. Each
response path runs once with success and once with the listed MAP error.
The error columns cover one representative error per operation.

| Procedure | Success checked | MAP error checked | ASP calls, success | ASP calls, error | SGP calls, success | SGP calls, error |
| --- | --- | --- | --- | --- | --- | --- |
| SendRoutingInfoForSM | IMSI and network node number | unknownSubscriber with IMSI unknown | Pass | Pass | Pass | Pass |
| MT-ForwardSM | Bare acknowledgement of a text DELIVER | absentSubscriberSM with the requested retransmission time at the offered limit | Pass | Pass | Pass | Pass |
| MO-ForwardSM | SM-RP-UI acknowledgement of a binary SUBMIT | smDeliveryFailure with service centre congestion | Pass | Pass | Pass | Pass |
| AlertServiceCentre | Parameterless v2 acknowledgement for event zero | systemFailure with explicit NetworkResource zero | Pass | Pass | Pass | Pass |
| ReportSM-DeliveryStatus | Stored MSISDN | messageWaitingListFull | Pass | Pass | Pass | Pass |
| ReadyForSM | Present empty result parameter for MS present | unknownSubscriber with IMSI unknown | Pass | Pass | Pass | Pass |

### Acceptance criteria

- **72 baseline exchanges.** Check the full request value, including
  optional fields and TPDU bytes, the peer IDs, receiving generation,
  transaction ID and Invoke ID. Require the exact typed reply, nil Go
  error, one outcome followed by channel closure and the expected
  acceptance signal. Consume each inbound decision exactly once.
- **Release 19 reports.** On a second profile with
  `SMServingNodeLists` enabled, repeat all 12 report cases with a failed
  node number. A success also carries the registered Diameter identity.
  Reconnect the same nodes with baseline capabilities. Both peers must
  reject a failed-node list with `ErrParameter` before sending.
- **Resource release.** Before moving to the next case, require zero
  pending Invokes, open dialogues, inbound work, drops and unmatched
  replies on both nodes. Check the inbound queue, accepted handles
  and responder TID bindings. A terminal Continue may publish before
  End arrives. Allow one second for that last transaction to drain,
  within the five-second dialogue budget.
- **Overlapping calls.** Start all six operations from each peer before
  replying. Each pair of opposite requests uses the same numeric TID.
  Accept all twelve, check both directions' live counts and complete in
  reverse order with alternating successes and MAP errors. Repeat with
  a forced SCTP abort in the guest or peer closure in memory. All twelve
  callers must receive exactly one `ErrTransport` and no MAP reply. Every
  inbound handle must expire with the same error. The kernel abort
  exercises association loss. TCAP Abort remains a separate validation
  target.
- **Teardown.** Close the pair and verify detached peers, released
  outbound queues, no queued or discarded M3UA DATA, closed endpoints
  and empty association tables. Compare the process's socket descriptor
  count with its pre-connection value.

### Reproduce K4.4

The memory test runs in default CI. For the kernel tests use only an
[isolated Linux kernel](sigtran-testing.md#isolation-and-skip-criteria)
with SCTP already registered. The kernel suite requires explicit opt-in.
Check the verbose results for each direction. A skipped test gives no
evidence for that case.

```sh
go test -mod=readonly -race -run='^TestProcedureMatrixMemory$' -count=1 .
MAPKIT_SCTP_LOOPBACK=1 go test -mod=readonly -tags mapkit_sctp -race -v \
  -run='^TestSIGTRANLoopback(Procedures|Overlap|ReportLists)$' \
  -shuffle=on -count=1 -timeout=90s .
```

On 2026-12-17 the isolated QEMU guest described above ran the full
`^TestSIGTRAN` suite with the Go 1.27.5 race detector, shuffled order
and 10 repetitions. Every operation and direction passed all three paths
for both outcomes. The log contained 720 passing baseline exchanges,
120 passing list-enabled report exchanges and 10 passes each of reverse
completion and disconnect. There were no skips or race reports.
No external gateway, subscriber database or private capture was used.

## K5 · Bounded load

The [load tests](../load_test.go) use synthetic K4.4 requests. One caller
per procedure per direction has at most one Invoke outstanding. Each
node runs two `Serve` workers with all six callbacks. Within each phase,
half the callers receive direct successes and half receive an accepting
Continue followed by a typed MAP error in End. Phase two swaps the
outcomes. Each sender checks its exact reply, a nil Go error and closure
after one outcome. Responders check decoded requests. The suite joins
all workers and requires zero outstanding work, unexpected drops and
unmatched responses before moving on.

| Test | Acceptance criteria |
| --- | --- |
| Two memory links | Run 24 callers against three nodes with 12 slots per direction at the shared node and six per direction at each neighbor. Disconnect one peer with six accepted calls. Each fails once with `ErrTransport`. A request already pending on the other link succeeds. Reconnect the first peer, reject work on the retired handle and repeat the load. |
| Controlled overload | In each of eight virtual-time rounds, hold six accepted requests. Drop the seventh Begin at the responder. Refuse the eighth locally with `ErrCapacity`. Cancel the seven admitted calls and return six late results. Require exactly eight drops, 48 unmatched replies, 56 canceled outcomes and no retained work after all rounds. |
| [Linux loopback](../sigtran_procedures_linux_test.go) | Run 12 callers across a single ASP/SGP pair. Abort SCTP with twelve additional accepted calls after phase one. Check every outcome, endpoint, queue, association and socket count. Reconnect the same nodes for phase two. |
| [ID exhaustion](../internal/dialogue/table_test.go) | Allocate the last valid 32-bit ID, reject reuse after reconnect, replace the allocator on a fresh generation and ignore a stale reply. See [node replacement](architecture.md#transaction-id-exhaustion). |

The default is eight requests per caller per phase. Set
`MAPKIT_LOAD_ROUNDS` to an integer from 1 to 10,000. Both transports
use depth 32 in the mixed workload. The pressure test uses a separate
memory pair and deterministic barriers. CI exercises the memory paths.

```sh
MAPKIT_LOAD_ROUNDS=5000 go test -mod=readonly -race -v -cpu=4 -count=2 \
  -timeout=6m -run='^TestMixedLoad(Memory|Pressure)$' .
```

Run the following command only on an [isolated kernel](sigtran-testing.md#isolation-and-skip-criteria)
with SCTP already loaded. A skip gives no kernel evidence.

```sh
MAPKIT_SCTP_LOOPBACK=1 MAPKIT_LOAD_ROUNDS=300 go test -mod=readonly \
  -tags mapkit_sctp -race -v -cpu=2 -count=1 -shuffle=on -timeout=4m \
  -run='^TestSIGTRAN' .
```

### Load observations · 2026-12-17

Go 1.27.5 linux/amd64 with race detection on an AMD Ryzen 7 6800H.
Memory ran under WSL with four Go processors. The separate QEMU guest
used two emulated CPUs, the [K4.3 kernel](#local-loopback-run--2026-12-17),
loopback only and a tagged test binary. The runs overlapped on the
host. Percentiles are nearest ranks from submission through reply
validation and channel closure, including queue and handler time. These
are correctness runs under instrumentation. They set no latency target.

| Run and phase | Calls | Seconds | p50 ms | p95 ms | p99 ms | Max ms |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| Memory 1, initial | 120,000 | 40.92 | 7.93 | 11.81 | 14.50 | 29.26 |
| Memory 1, reconnected | 120,000 | 46.12 | 8.84 | 14.19 | 17.27 | 42.00 |
| Memory 2, initial | 120,000 | 53.18 | 10.38 | 14.89 | 17.82 | 45.05 |
| Memory 2, reconnected | 120,000 | 51.24 | 9.51 | 16.40 | 23.28 | 124.06 |
| Linux, initial | 3,600 | 58.66 | 189.50 | 279.16 | 327.74 | 422.86 |
| Linux, reconnected | 3,600 | 89.39 | 300.60 | 397.83 | 447.47 | 499.02 |

All six phases passed with zero drops and unmatched replies. Controlled
overload and disconnect calls are excluded from the latency samples.
Both pressure runs matched all counters. All 15 top-level SIGTRAN tests
passed in the guest with no skips. No race reports appeared.

| Run | HeapAlloc bytes before / between / after | Goroutines before / between / after |
| --- | --- | --- |
| Memory 1 | 358,968 / 601,416 / 569,576 | 2 / 6 / 2 |
| Memory 2 | 509,304 / 601,560 / 617,528 | 2 / 6 / 2 |
| Linux | 180,592 / 320,936 / 380,632 | 3 / 3 / 3 |

The tests sample process-wide heap after forced GC. The intermediate
memory sample includes four active link readers. Linux samples follow
pair closure. Heap usage ended above the starting values. These finite
samples cannot establish a long-term heap bound. The pass criteria use
protocol counters, worker joins and transport ownership checks.

## K5.1 · Pre-release hardening

### Acceptance criteria

| Area | Required result |
| --- | --- |
| [Worker continuity](../handler_test.go) | Interrupt the only callback or all four callbacks, retire A and successfully serve B through the original workers. Repeat three times. Check inbound expiry separately. Preserve explicit errors, including an error equal to the retirement sentinel. Cancel and join each worker with zero retained work. |
| [Submission and retirement](../transport_test.go) | Skip a retired request before dispatch. Surface a failed local response or automatic Reject. Count queue pressure, oversize refusal and partial Continue/End submission. Preserve unrelated work and keep old snapshots separate after reconnect. |
| [Procedure binding](../codec/procedure_test.go) | Require a unique nonempty context/opcode pair for every procedure. Verify envelope selection and reject invalid identifiers. |
| [Callback matrix](../procedure_matrix_test.go) | Register each callback alone, check the other five Rejects, then complete success and MAP error exactly once. A response with the right transaction and Invoke IDs but the wrong procedure must leave the original request live, including the two Gateway v3 opcodes. |
| [Candidate isolation](../scripts/test_check_candidate.py) | Reject dirty state with untracked files hidden. Compare archive paths and contents with one commit even across a HEAD change. Reject symlinks, replacements and missing required programs. Only explicit previews can include untracked files. |
| [Contention](benchmarks.md#peer-contention) | Compare small and larger requests over two peers with shared and separate client nodes. Report processor counts, measurement scope and mutex attribution. |

### Local results on 2026-12-17

- **Offline and memory.** Go 1.27.5 on linux/amd64 passed build, vet,
  Staticcheck and the shuffled race suite in both default and
  `mapkit_sctp` configurations with sockets disabled. The default root
  package covered 95.8% of statements and codec covered 88.1%. The
  worker, transport and procedure selection below passed 100 repetitions.
  Two race-enabled memory runs with 1,000 rounds completed 96,000
  mixed calls, plus the separate controlled pressure checks. The eight
  offline fuzz targets each passed 100,000 iterations.
- **Linux SIGTRAN loopback.** The isolated two-CPU guest ran all 11
  loopback tests under the race detector with 300 load rounds. No test
  skipped. Both directions of the six-operation matrix passed, including
  MAP errors, overlap, disconnection and cleanup. The two phases each
  completed 3,600 mixed calls with zero drops and unmatched messages.
  An oversized request incremented only the local oversize counter
  and a subsequent request reached the responder.
- **Candidate.** The seven disposable Git tests passed. See the
  [candidate procedure](release-readiness.md#local-candidate-check)
  for the separate consumer and revision requirements.
- **Independent interoperability.** No external peer, vendor stack
  or live subscriber participated. Hosted CI and fetching an approved
  public source revision are separate release checks.

## v0.1.0 source candidate

Use a clean checkout and record its full SHA. The [API check](../internal/apicheck/main.go)
loads compiler export data for Linux amd64 in two configurations. It
compares exported declarations, constant values, exported struct fields
and promoted methods. The tagged configuration must retain the default
surface. Changing private storage alone need not change the inventory.
The [generator tests](../internal/apicheck/main_test.go) cover aliases,
receiver changes, promoted methods and loss of comparability. Protocol
semantics still require the runtime tests.

The [candidate script](../scripts/check_candidate.py) compares the
downloaded tree against the inventory before running consumer code.
The [nine isolation tests](../scripts/test_check_candidate.py) include
missing, modified and extra module files and a tag that resolves to a
different commit. Run the local consumer before
pushing. Record the [public revision result](release-readiness.md#public-revision-check)
and hosted workflow URL for each public SHA. Keep release-tag verification
separate from branch verification. On the tagged checkout, follow the
[tagged module check](release-readiness.md#tagged-module-and-github-release)
and confirm the [quick start](../README.md#quick-start) in a new module
without any replacement directive.

## K7.2 call identity

Local run on 2026-12-17, Linux amd64, Go 1.27.5, uncommitted worktree
based on `4c21658e0a`. The [public consumer](../call_info_test.go)
uses only exported APIs. The [internal tests](../call_info_internal_test.go)
use a barrier at the actual Send boundary and virtual time. The barrier
exists only in tests. Start never invokes a handler inline. A separate
receiver can enter the handler while Start is still running.

| Gate | Result | Evidence |
| --- | --- | --- |
| I1 | Pass | TestCallInfoAllProcedures checks both directions for all six procedures, distinct MT and MO profiles, mutation of a copy, concurrent readers and stability through completion, close and reopen. |
| I2 | Pass | TestCallInfoEqualOTIDs reverses only endpoint names across three origins. TestCallInfoSignedInvoke injects −128, −1, 0 and 127 with exact OTID bytes. The outbound allocator still uses 1. TestCallInfoGenerationExhaustion races reservations at the final three values. The [dialogue tests](../internal/dialogue/table_test.go) cover 32-bit exhaustion. |
| I3 | Pass | TestCallInfoEarlyHandler forces callback entry before Start returns. TestCallInfoEarlyReceive takes the inbound before registry publication. A shared application lock protects lookup. TestCallInfoTransportQueue keeps a writer blocked while the next submissions return. |
| I4 | Pass | TestCallInfoAdmission checks pre-Call errors. TestCallInfoSendRaces crosses a real empty or full memory queue with cancellation, timeout and close. TestCallInfoTransportQueue and [TestTransportOversizedIsolation](../transport_test.go) separate local rejection from later link loss. |
| I5 | Pass | TestCallInfoConcurrentRegistration runs 32 identical requests, switches revision after 16 admissions, then replies in reverse wire order with results and MAP errors. Repeated with cancellation, expiry, shutdown and reconnect. TestCallInfoDelayedDecision releases an unused handle when its caller expires before the reply. |
| I6 | Pass | The [memory procedure matrix](../procedure_matrix_test.go) checks Info on all three response paths. [TestWaitForEnd](../continue_ingress_test.go) retains the original OTID after a terminal Continue through delayed End, lost End, disconnect and shutdown. TestCallInfoCapacityDrop reproduces the [capacity case](roadmap/v0.2.0-acceptance.md#capacity-counterexample). |

With two outbound slots, one inbound slot, depth four and 60 s budgets,
both local Begins entered the queue. The receiver held one request and
dropped the other. After Ignore, both calls were pending at 5, 10 and
59 s. Both completed once with ErrTimeout at 60 s. Closing at 5 s in
the control run produced two ErrTransport outcomes. Neither path changes
the enqueue evidence. This is why a simulator cannot wait for a decision
on every admitted operation.

The full ordinary and race suites passed in 17 packages. The focused
suite passed 50 shuffled race repetitions. The tagged socket-free suite
passed 10. The [API check](../internal/apicheck/main.go) retained every
released declaration with exactly two additions in the default build,
CallInfo and Call.Info. The optional driver adds no further changes.

For a source compatibility check, a temporary module imported the
worktree through a local file proxy with no replacement. Its 33 Go files
were copied unchanged from the v0.1.0 tag, including root black-box tests
and the examples. The consumer and ten default example packages passed
under the race detector. The tagged loopback example compiled without
opening a socket. The worktree check below exercises the newer consumer
tests separately.

```sh
export GOWORK=off GOTOOLCHAIN=local MAPKIT_SCTP_LOOPBACK=0
go test -mod=readonly -race -shuffle=on -count=50 -timeout=150s \
  -run='^(Test(CallInfo|WaitForEnd|ProcedureMatrixMemory|TransportOversizedIsolation)|ExampleCall_Info)' .
go test -mod=readonly -tags mapkit_sctp -race -count=10 -shuffle=on \
  -run='^Test(SIGTRAN|CallInfo|TransportOversizedIsolation)' -skip='^TestSIGTRANLoopback' -timeout=90s .
python3 -B scripts/check_candidate.py --worktree
```

These results establish local identity and submission semantics. The
mapsim HTTP path, live Linux loopback, separate processes, independent
peers and real applications were outside this run.

## K7.1 discard diagnostics

Local run on 2026-12-17, Linux amd64, Go 1.27.5, uncommitted K7.2 and
K7.1 changes on `main` at `4c21658e0a`. The [diagnostic contract](diagnostics.md)
covers standalone inspection, memory and socket-free transport tests.
All traffic is synthetic.

| Gate | Result | Evidence |
| --- | --- | --- |
| D1 | Pass | [Inspection tests](../codec/inspection_test.go) cover malformed and oversized input, empty, single, partial and multiple components including both mixed orders. Typed and standalone errors retain direct sentinel equality. The version test changes the protocol BIT STRING in the existing Begin fixture. |
| D2 | Pass | [TestDiscardContinue and TestDiscardBeginBinding](../diagnostics_internal_test.go) check acceptance, OTID, deadline, a later valid reply and both Gateway v3 bindings. [Typed failures](../diagnostics_test.go) and [missing handlers](../procedure_matrix_test.go) produce no diagnostic drop. |
| D3 | Pass | Duplicate Begin wins over exhausted inbound capacity. The [two-call capacity test](../call_info_test.go) charges the receiver once. [Wrong paths](../transport_test.go), wrong generation, unknown DTID and [cross-direction collisions](../continue_ingress_test.go) preserve the aggregate split. [TestSIGTRANIngressStats](../sigtran_driver_linux_test.go) injects bad SCCP, a matching UDTS, malformed TCAP and a wrong calling SSN. Expect one notice and three drops in distinct buckets. |
| D4 | Pass | Concurrent retirement and stale-worker tests preserve monotonic snapshots and independent generations. Counters saturate at MaxUint64. The [public contract test](../diagnostics_test.go) verifies copied snapshots, zero allocations per read in this run, and an exact set of uint64 fields without identity or payload buffers. No event stream ships. |

Both default suites passed in 17 packages. The diagnostic suite passed
100 shuffled race repetitions, the K7.2 subset 50 and the tagged
socket-free subset 10. FuzzInspectComponents and FuzzSRISM each passed
100,000 executions. Additional regression checks covered 100 repetitions
of dispatch, worker and transport tests, three mixed-load repetitions,
85 benchmark smoke cases under race detection and nine candidate tests.

The [development inventory](api-v0.2.0.md) preserves all 563 released
declarations. K7.1 adds 12 declarations after the two K7.2 additions.
The unchanged 33 Go files from the tagged consumer passed the separate
module check again, including a tagged build of the loopback example.

```sh
export GOWORK=off GOTOOLCHAIN=local MAPKIT_SCTP_LOOPBACK=0
go test -mod=readonly -race -shuffle=on -count=100 -timeout=150s \
  -run='^Test(Inspect|Discard|UnsupportedComponents|TransportPathBinding|PeerOTID|RejectBinding|CallInfoCapacityDrop)' . ./codec
go test -mod=readonly -tags mapkit_sctp -race -count=10 -shuffle=on \
  -run='^Test(SIGTRAN|CallInfo|TransportOversizedIsolation)' -skip='^TestSIGTRANLoopback' -timeout=90s .
go test -mod=readonly ./codec -run='^$' -fuzz='^FuzzInspectComponents$' -fuzztime=100000x -parallel=2
python3 -B scripts/check_candidate.py --worktree
```

The tagged tests inject decoded M3UA DATA at the adapter boundary.
Live Linux loopback, two-process endpoints, independent interoperability,
mapsim HTTP integration and real applications were outside the K7.1 run.

## K6.1 single-ended SIGTRAN

Local run on 2026-12-17 with Go 1.27.5, Linux amd64, `main` at
`4c21658e0a82c973519ad20c125a6e89e8c78690` plus uncommitted work for
K6.0, K7.2, K7.1 and K6.1. The [endpoint contract](sigtran-endpoint.md)
uses the pinned gomaja revisions. Default builds exclude native transport
packages. The new API requires `linux && mapkit_sctp`.

| Gate | Result | Evidence |
| --- | --- | --- |
| L1 | Pass | [Profile and alias tests](../sigtran_link_linux_test.go) reject invalid arguments, mismatched AS scope and address metadata. Present zero survives configuration. Sixteen concurrent opens have one winner. Memory, loopback and private transport attachments cannot take the alias during setup, traffic or cleanup. |
| L2 | Pass | Virtual time crosses five blocked stages with four stop causes, including a late report return. Seven withdrawal cases cover success, failure, timeout and interruption. First-read failure retires its generation. A blocked driver close allows the other Node-owned link to stop. [Real listener tests](../sigtran_endpoint_linux_test.go) rebind one port across lifetime cancellation, Node close, expiry and explicit close. |
| L3 | Pass | [Destination and DATA checks](../sigtran_driver_linux_test.go) cover absent, stale, wrong-source, ambiguous and wrong-scope evidence, stream limits and route metadata. In the guest an unauthorized source fails before attachment, a wrong outbound DPC leaves the ASP waiting while the SGP is ready, and a mismatched SCCP party increments RejectedRoutes without inbound admission. |
| L4 | Pass | [Two public Go processes](../sigtran_process_linux_test.go) each own one Node. The ASP dials a listening SGP. Two direct Gateway v3 SRI-SM calls return a result and unknownSubscriber on independently configured asymmetric routes. Each process checks its own generation. The coordinator compares exact OTID octets and signed Invoke IDs. Both processes verify cleanup after withdrawal. |

### Socket-free regression

Default tests and race tests passed in 17 packages. Tagged race tests
passed with live cases excluded. The SIGTRAN subset passed 100 shuffled
race repetitions. The [development inventory](api-v0.2.0.md) contains
603 declarations, including all 563 from v0.1.0. K6.1 adds 26 tagged
declarations. An independent local module built the unchanged 33 Go files
from the v0.1.0 public tests and examples against the working library.
Its race tests passed and the tagged loopback program compiled.

```sh
export GOWORK=off GOTOOLCHAIN=local MAPKIT_SCTP_LOOPBACK=0
go test -mod=readonly -race -count=1 -timeout=90s ./...
go test -mod=readonly -tags mapkit_sctp -race -count=1 \
  -skip='^TestSIGTRANLoopback' -timeout=120s ./...
go test -mod=readonly -tags mapkit_sctp -race -count=100 -shuffle=on \
  -run='^TestSIGTRAN' -skip='^TestSIGTRANLoopback' -timeout=90s .
python3 -B scripts/check_candidate.py --worktree
```

### Isolated Linux evidence

The guest used QEMU TCG, two virtual CPUs, no network adapter, loopback
only and kernel `6.6.114.1-microsoft-standard-WSL2` with its matching
SCTP module loaded inside the guest. No host module or setting changed.
Build the binary on Linux amd64. Supply the race runtime dependencies,
procfs, a writable temporary directory and the executable in the guest.
Run the last two commands only in that isolated environment.

```sh
go test -mod=readonly -race -tags mapkit_sctp -c -o /tmp/mapkit.test .
MAPKIT_SCTP_LOOPBACK=1 MAPKIT_LOAD_ROUNDS=100 GOMAXPROCS=2 \
  /mapkit.test -test.v -test.count=1 -test.shuffle=on -test.timeout=240s \
  -test.run='^TestSIGTRAN'
MAPKIT_SCTP_LOOPBACK=1 GOMAXPROCS=2 \
  /mapkit.test -test.v -test.count=3 -test.shuffle=on -test.timeout=240s \
  -test.run='^TestSIGTRAN(LoopbackEndpoint|Endpoint|Destination|DataBinding|IngressStats)'
```

The complete SIGTRAN run passed 24 top-level tests including the original
loopback procedure matrix and two mixed-load phases of 1,200 calls each
with zero drops and zero unmatched replies. After adding the simultaneous
shutdown check, the focused run passed 36 top-level executions across
three repetitions, including three fresh process pairs. No guest case
skipped or reported a data race.

Only L4 establishes a two-process exchange. The paired loopback matrix
and load results do not qualify the new endpoint for the
[K6.2 matrix](roadmap/v0.2.0-acceptance.md#orientations). Reverse SCTP
initiation, both MAP initiators across all six procedures, the K6.3 fault
campaign, mapsim integration and an independent implementation remain
unverified by this stage.

## K6.2 both SCTP orientations

Local run on 2026-12-17 with Go 1.27.5, Linux amd64, `main` at
`4c21658e0a82c973519ad20c125a6e89e8c78690` plus uncommitted development
through K6.2. The runtime, pinned modules and public API are unchanged
from K6.1. The [process coordinator](../sigtran_process_linux_test.go)
owns no Node. It starts two fresh processes for each orientation. Each
uses the public API with one Node and a dedicated, asymmetric route pair.
Only the association carries MAP messages. Files carry a bound address,
test barriers and identity reports. A missing child pass, failed exit or
missing report fails the parent.

| Gate | SCTP dialer → listener | ASP calls | SGP calls | Result |
| --- | --- | ---: | ---: | --- |
| T1 | G (ASP) → H (SGP) | 36 | 36 | 72 passed |
| T2 | H (SGP) → G (ASP) | 36 | 36 | 72 passed |

The ASP initiates M3UA activation in both orientations. The pinned
go-m3ua Dial and Accept paths start the same association monitor.
Its ASP state machine initiates ASP Up and then ASP Active. The test
observes local SCTP, AS, destination, route and peer readiness through
mapkit. It does not inspect control packets. The SGP advertises its
inbound DPC even when it dials.

The [typed fixtures](../sigtran_matrix_linux_test.go) use the
[K4.4 requests and expected replies](#k44--procedure-matrix). Each caller
runs six operations, each with three response paths and two outcomes.
Direct End must leave Accepted open. For Continue then End, the caller
observes acceptance with an outstanding Invoke before the responder can
send End. For terminal Continue and empty End the caller must observe
acceptance, one outcome and prompt dialogue release. MAP errors carry
the exact expected typed reply and a nil Go error. MT uses DELIVER and
MO uses SUBMIT in both directions.

Each process checks its local alias, generation, complete typed request
or reply, decision ownership and resource counts. The coordinator checks
both reports against the ordered case list and matches the original OTID
octets and signed Invoke ID by caller and operation. The two processes
allocate generations independently. The eight direct SRI-SM cases
are part of the 144. L4 remains a separate smoke test.

### T3 overlap, loss and recovery

The [dialogue checks](../sigtran_exchange_linux_test.go) add 38 calls
per orientation outside the base count.

| Calls per orientation | Check | Observed result |
| ---: | --- | --- |
| 12 | Alternate initiators across the six operations, hold every dialogue after Continue, then reply in reverse order | Six outbound and six inbound on each Node. All mixed success and MAP error results matched. |
| 12 | Reopen with serving-node lists enabled on both sides | Both callers exercised three paths and two outcomes. Failed and registered node lists retained their values where applicable. |
| 12 | Repeat the accepted overlap and close the dialer's link without withdrawal | The remote link retired independently. Every Call completed once with ErrTransport and every inbound handle became unusable. |
| 2 | Reopen the same aliases with baseline capabilities | Fresh generations rejected old Peer calls and unsupported lists. After a refused list reply, each direction completed a plain report. |

Both processes checked for empty Node state, zero discards, zero
unmatched traffic, retired handles, joined links and the starting socket
descriptor count. The interruption test closes the local association
through the public API. It gives no physical network outage or SCTP
retransmission evidence.

### Repeating the orientation tests

The socket-free suite ran 100 shuffled race repetitions. Its memory
test reuses the 72 public cases and rejects missing, extra, duplicated,
reordered and mismatched reports. The default and optional builds passed
vet and race tests. The API inventory still contains 603 declarations.

```sh
export GOWORK=off GOTOOLCHAIN=local MAPKIT_SCTP_LOOPBACK=0
go test -mod=readonly -tags mapkit_sctp -race -count=100 -shuffle=on \
  -run='^TestSIGTRAN' -skip='^TestSIGTRANLoopback' -timeout=120s .
go test -mod=readonly -tags mapkit_sctp -race -count=1 \
  -run='^(TestSIGTRANProcessMatrix|ExampleSIGTRANConfig)$' -timeout=90s .
python3 -B scripts/check_candidate.py --worktree
go test -mod=readonly -tags mapkit_sctp -race -c -o /tmp/mapkit.test .
```

Use the [isolated guest setup](#isolated-linux-evidence) with the
race-enabled binary installed as `/mapkit.test`. Run the following
commands **inside the guest**. The original paired loopback and K6.1
endpoint tests run separately.

```sh
export MAPKIT_SCTP_LOOPBACK=1 GOMAXPROCS=2
/mapkit.test -test.v -test.count=3 -test.shuffle=on -test.timeout=240s \
  -test.run='^TestSIGTRANLoopbackOrientations$'
MAPKIT_LOAD_ROUNDS=100 /mapkit.test -test.v -test.count=1 -test.shuffle=on \
  -test.timeout=240s -test.run='^TestSIGTRANLoopback' \
  -test.skip='^TestSIGTRANLoopback(Orientations|RouteLoss|DedicatedTopology)$'
```

Three repetitions passed with six fresh process pairs, 432 base calls
and 228 additional calls. No skips or data races were observed. The
separate regression passed 14 top-level tests, including the original
paired mixed load of 2,400 calls with no dropped or unmatched traffic.
These results cover two instances of mapkit. The [K6.3 fault and topology
checks](#k63-routing-and-retirement) have separate counts.

## K6.3 routing and retirement

Local run on 2026-12-17 with Go 1.27.5, Linux amd64, `main` at
`4c21658e0a82c973519ad20c125a6e89e8c78690` plus uncommitted changes
through K6.3. The [acceptance matrix](roadmap/v0.2.0-acceptance.md#routing-and-retirement)
defines the static profile. The dependencies and public API stayed unchanged.

### Controlled failures

The [DATA tests](../sigtran_fault_linux_test.go) use encoded synthetic
messages, the actual route checks, a controlled driver and a write
function at the gomaja boundary. The [retirement tests](../sigtran_retirement_linux_test.go)
control scheduling with virtual time. These checks require no SCTP sockets.

| Gate | Observed result |
| --- | --- |
| R1 | All 13 DATA metadata variations and 14 called or calling address variations were rejected before TCAP lookup. Each frame contained a valid reply to a live call. A matching UDTS counted once and the correct End still completed the call. |
| R2 | An exact-size Begin passed. One extra octet refused only that submission. A full queue refused an End after terminal Continue and one additional Begin, giving two queue refusals and one partial response. A short write retired the link with the original BeginEnqueued still true. |
| R3 | A loss between enqueue and write prevented submission to gomaja. The first loss survived a competing monitor or healthy writer sample. A blocked withdrawal racing its deadline and Close returned the winning cause and never restored readiness. |
| R4 | Node, Link and Peer closure raced cancellation and write failure with both workers blocked. An accepted request, a queued Begin, a pending call and a dialogue awaiting only End drained. The driver closed once and the alias and queue were released. |
| R5 | An epoch change retired the old generation. Reopening the alias rejected stale calls, a delayed callback, old inbound decisions and the previous list capability. An old Peer could not deliver a reply even with the new DTID. A delayed old DTID on the new Peer counted once as unmatched. The fresh call completed without replay. |

The R3 regression exposed a window before a worker acquired the Node
lock. Another worker could sample a healthy AS and send after loss.
The [supervisor and workers](../sigtran_lifecycle_linux.go) now share
the first failure for the generation. A local refusal after that
observation leaves BeginEnqueued false. Earlier submissions retain their
evidence. There is no cancellation guarantee for an upstream write in progress.

### Five dedicated links

R6 passed with the same [public scenario](../sigtran_topology_linux_test.go)
in memory and in five Linux processes. Each Node had 32 slots per direction.
Every pair had two explicit routes. Labels and scope could repeat across
associations. The coordinator compared both observations of every original
OTID and Invoke ID in order, scoped by caller. Generations stayed local.

| Dialogues per run | Application sequence and assertions |
| ---: | --- |
| 3 | SRI-SM on GH, MT on GM after independent authorization, then MO on MI. Unknown, expired, unauthorized, stale generation, wrong Peer, IMSI or MSC references failed selection. |
| 3 | Report on GH, Ready on VH and Alert on HI completed as independent dialogues. |
| 4 | Hold GH, VH and GM after acceptance. G closes GM. Only GM fails and its grant becomes unusable. A new GH call succeeds before VH and the original GH call finish. All five Nodes drain. |

The application grant lives only in the test. This run supplies no mapsim
migration, subscriber policy or independent peer evidence.

### Repeating the routing checks

The default and tagged builds passed vet and race tests across 17 packages.
The socket-free tagged suite passed 100 shuffled repetitions. The worktree
preview runs the public memory scenario from a separate Go module.

```sh
export GOWORK=off GOTOOLCHAIN=local MAPKIT_SCTP_LOOPBACK=0
go test -mod=readonly -race -tags mapkit_sctp -count=100 -shuffle=on \
  -run='^TestSIGTRAN' -skip='^TestSIGTRANLoopback' -timeout=120s .
python3 -B scripts/check_candidate.py --worktree
go test -mod=readonly -tags mapkit_sctp -race -c -o /tmp/mapkit.test .
```

Install the race-enabled binary in the [isolated Linux guest](#isolated-linux-evidence).
Run the following command **inside that guest** with only loopback available.

```sh
MAPKIT_SCTP_LOOPBACK=1 GOMAXPROCS=2 /mapkit.test -test.v -test.count=3 \
  -test.shuffle=on -test.timeout=240s \
  -test.run='^TestSIGTRANLoopback(RouteLoss|DedicatedTopology)$'
```

Three repetitions passed without skips or races. The [live tests](../sigtran_native_fault_linux_test.go)
repeated the wrong calling party, UDTS, exact size and local oversize
checks. A scoped DUNA and a separate ASP Inactive handshake initiated
retirement at the destination and AS layers respectively while SCTP
was established. Concurrent local shutdown also restored the original
socket count. The five-process runs matched 30 dialogues in total.
Separate regressions repeated the 144-case orientation matrix three times
with 76 extra calls per run and the 14 earlier loopback tests once,
including 2,400 mixed calls without drops or unmatched replies.
All live checks used the same mapkit implementation. Short writes,
epoch changes and delayed callbacks were injected locally.

## K9 local qualification

**2026-12-17 · Go 1.27.5 · Linux amd64 · uncommitted preview**

The base was `main` at `4c21658e0a82c973519ad20c125a6e89e8c78690`.
The preview included the untracked development files. To let this
record change without hashing itself, the tested input digest covers
all non-Markdown files plus the two API inventories. The 217 inputs
had SHA-256 `059e20a856d47fe3cf92d2373ff3f1e99de98d0cae9b4f1e7b87875638c048a6`.
The [candidate script](../scripts/check_candidate.py) separately
checks every file including documentation and reports the full digest.

| Gate | Local evidence |
| --- | --- |
| Packaging and API | Formatting, dependency verification, tidy, build and vet passed. The default dependency graph excluded the native transport. Both API inventories matched. All 563 released declarations remain among the 603 candidate declarations. The module files, toolchain pin and license match v0.1.0. |
| Offline and memory | 18 packages passed default tests, default race tests and tagged race tests without sockets. The full default race suite passed 50 shuffled rounds. I1–I6 and D1–D4 passed 20 targeted rounds. Dispatch and transport shutdown passed 100 rounds. |
| Pressure and recovery | Three rounds of two phases with 2,400 memory calls each completed 14,400 normal calls with zero drops or unmatched responses. The separate pressure test produced the expected eight drops and 48 late responses per round. |
| Fuzzing and benchmarks | All nine targets passed 100,000 executions each, including FuzzInspectComponents. All 85 workloads ran under race detection. See the [separate timing comparison](benchmarks.md#k9-comparison-with-v010). |
| Build portability | All default packages passed on Linux amd64 with cgo disabled. Linux 386 and Windows amd64 passed default cross-builds only. |
| Linux driver | 100 shuffled socket-free race rounds covered the deterministic L and R cases. One race-enabled binary ran the live groups below in separate isolated guest boots. |
| Dependency review | The eight default and ten tagged gomaja modules matched the [license inventory](release-readiness.md#dependency-inventory). A local tagged govulncheck run reported no findings against the database dated 2026-12-16 21:59:06 UTC. Repeat at release time. |

### Isolated Linux reruns

Use the [guest configuration](#isolated-linux-evidence) with no network
interface except loopback. The host kept live SCTP tests disabled. The
following counts exclude all socket-free checks. None of the selected
guest tests skipped or reported a race.

| Group | Repetitions | Result |
| --- | ---: | --- |
| Earlier paired loopback and single-ended endpoint checks | 1 | 14 top-level tests including L4 and 2,400 mixed calls without drops or unmatched replies |
| [Both orientations](#repeating-the-orientation-tests) | 3 | 432 base exchanges and 228 extra overlap, capability, interruption and recovery calls |
| [Route loss and five roles](#repeating-the-routing-checks) | 3 | Four live fault cases per run and 30 five-process dialogues in total |

### Compatibility and release boundary

The [local file proxy](release-readiness.md#local-candidate-check)
supplies a single synthetic module version to a separate consumer.
The 31 original v0.1.0 external test files and 39 preview files ran
alongside their own examples and fixtures. The consumer checks the
download byte for byte, runs both build profiles under race detection
and builds the two tagged loopback examples without opening sockets.
The [correlation example](../examples/correlation/main.go) also passed
100 targeted race rounds. Twelve Python tests cover source isolation,
the historical contract and version checks. Local workflow checks
parsed the YAML and shell steps and used a stub CLI to reject mismatched
main, tag or missing commit evidence. No release was created.

## v0.2.0 source candidate

**2026-12-17 · Go 1.27.5 · Linux amd64**

| Evidence | Observed result |
| --- | --- |
| Frozen source | [`49f2d381cb4c596d3bbd6f6a7fd60d23773d02d2`](https://github.com/skill215/mapkit/commit/49f2d381cb4c596d3bbd6f6a7fd60d23773d02d2) passed [hosted CI](https://github.com/skill215/mapkit/actions/runs/50004131543). Tag verification and publication were skipped. |
| Go resolution by SHA | `github.com/skill215/mapkit@v0.1.1-0.20261217074729-49f2d381cb4c`. All 243 downloaded files matched the frozen tree. The inventory SHA-256 was `173a2bf5c112f3cdff92d0d595f253bd680be219c1ed9ddc8868525d10908d0d`. |
| External Go clients | The local file proxy and the public module each passed 29 packages per build with race detection, including unchanged v0.1.0 clients. The default examples ran and both loopback examples compiled. |
| Linux sockets | The isolated guest repeated the three groups [above](#isolated-linux-reruns) on the frozen source. Every selected case passed. All endpoints used mapkit. |

The mapsim consumer review reported 12 default and 13 tagged top-level
tests passing 20 shuffled race rounds each. The probe used a separate Go
module with `GOWORK=off`, no replacement and no live sockets. It exercised
all six procedures, concurrent registration, deadlines, capacity loss,
reconnection and link isolation. It found no blocking library gap within
the agreed scope. These tests ran outside this repository.

### Release preparation

The [offline MT test](../sigtran/forward_sm_test.go) adds seven cases to
the public consumer suite. The release preparation tree has 244 files,
including 40 current external test files. The protocol sources, module
pins and all 603 public declarations match the frozen candidate. The
218 inputs measured by the [K9 method](#k9-local-qualification) had SHA-256
`eaeb30976133506410f9fb41cc3e40015e61976011ebe5fcf623bbb95a6d415c`.

On 2026-12-17 the local preparation run passed both race builds across
18 packages, 50 shuffled default race rounds, 100 rounds of payload
boundary checks in each build, 100 socket-free endpoint rounds and
100 dispatch and shutdown rounds. It also passed three mixed-load runs,
85 benchmark workloads under race detection and nine fuzz targets at
100,000 executions each. A fresh race binary repeated all three
[isolated Linux groups](#isolated-linux-reruns) with the same counts
and no skips.

```sh
go test -mod=readonly -race -shuffle=on -count=100 \
  -run='^Test(MTForwardSMUDTBudget|SingleMessageLimit)$' ./sigtran
MAPKIT_SCTP_LOOPBACK=0 go test -mod=readonly -tags mapkit_sctp -race \
  -shuffle=on -count=100 -timeout=90s \
  -run='^Test(MTForwardSMUDTBudget|SingleMessageLimit|SIGTRANEndpointUDTBudget|TransportOversizedIsolation)$' ./sigtran .
```

Each later commit and the exact tag require their own
[release checks](release-readiness.md#release-gates). The consumer
review leaves [C1–C7](roadmap/v0.2.0-acceptance.md#consumer-compatibility),
M3/M4 workflows, independent MAP interoperability and production traffic
unverified.

## Reproduce the checks

Use the Go release in [.go-version](../.go-version). Race detection on
Linux requires a C compiler. Use `GOPROXY=off` with a populated module
cache for a fully offline run.

```sh
export GOWORK=off GOTOOLCHAIN=local
test -z "$(gofmt -l .)"
go mod download
go mod verify
go mod tidy -diff
out=$(mktemp -d)
go run -mod=readonly ./internal/apicheck > "$out/api.md"
diff -u docs/api-v0.4.0.md "$out/api.md"
go build -mod=readonly ./...
go vet -mod=readonly ./...
go test -mod=readonly -count=1 -timeout=90s ./...
go test -mod=readonly -race -count=1 -timeout=90s ./...
go build -mod=readonly -tags mapkit_sctp ./...
go vet -mod=readonly -tags mapkit_sctp ./...
MAPKIT_SCTP_LOOPBACK=0 go test -mod=readonly -race -tags mapkit_sctp \
  -skip='^TestSIGTRANLoopback' -count=1 -timeout=120s ./...
go test -mod=readonly -race -shuffle=on -count=100 ./examples/correlation
go test -mod=readonly -race -run='^Test(Transport|Procedure|Serve|HandlerExit|AbortedHandler|BoundedWorkers)' -shuffle=on -count=100 -timeout=120s .
python3 -B scripts/test_check_candidate.py -v
MAPKIT_LOAD_ROUNDS=100 go test -mod=readonly -race -run='^TestMixedLoad' -shuffle=on -count=3 -timeout=90s .
go test -mod=readonly -race -shuffle=on -count=50 -timeout=160s ./...
go test -mod=readonly -race -run='^$' -bench='^Benchmark(SRISM|TPDU|ForwardSM|AlertServiceCentre|ReportSMDeliveryStatus|ReadyForSM|TransportLifecycle|SIGTRAN)' -benchtime=32x -cpu=2 -timeout=90s . ./codec ./sms ./sigtran
go test -mod=readonly ./codec -run='^$' -fuzz=FuzzSRISM -fuzztime=100000x -parallel=2
go test -mod=readonly ./codec -run='^$' -fuzz='^FuzzInspectComponents$' -fuzztime=100000x -parallel=2
go test -mod=readonly ./codec -run='^$' -fuzz=FuzzRelay -fuzztime=100000x -parallel=2
go test -mod=readonly ./codec -run='^$' -fuzz=FuzzForwardSM -fuzztime=100000x -parallel=2
go test -mod=readonly ./codec -run='^$' -fuzz=FuzzAlertServiceCentre -fuzztime=100000x -parallel=2
go test -mod=readonly ./codec -run='^$' -fuzz=FuzzReportSMDeliveryStatus -fuzztime=100000x -parallel=2
go test -mod=readonly ./codec -run='^$' -fuzz=FuzzReadyForSM -fuzztime=100000x -parallel=2
go test -mod=readonly ./sms -run='^$' -fuzz=FuzzTPDU -fuzztime=100000x -parallel=2
go test -mod=readonly ./sigtran -run='^$' -fuzz=FuzzSIGTRAN -fuzztime=100000x -parallel=2
go run -mod=readonly ./examples/srism
go run -mod=readonly ./examples/correlation
go run -mod=readonly ./examples/failures
go run -mod=readonly ./examples/routing
go run -mod=readonly ./examples/hss
go run -mod=readonly ./examples/sms
go run -mod=readonly ./examples/forward
go run -mod=readonly ./examples/alert
go run -mod=readonly ./examples/report
go run -mod=readonly ./examples/ready
go run -mod=readonly ./examples/sigtran
python3 -B scripts/check_candidate.py --worktree
```

The benchmark command above exercises all workloads under race detection.
Collect comparable [time, throughput and allocation measurements](benchmarks.md)
in a separate run without instrumentation. The package examples in
[mapkit](../example_test.go) and [codec](../codec/example_test.go) also
run as tests. The [release review](release-readiness.md) tracks checks
that need a candidate revision or an external peer.

## Runtime checks

- [Public API](../runtime_test.go) exercises the same MSISDN, TID and
  Invoke ID from two peers, reverse-order responses, competing copies of
  a handle, nested queries, expiry, admission limits and reconnection.
- [Workers](../handler_test.go) use virtual time to test 32 calls and
  four consumers, missing decisions, handler errors, link loss and
  cancellation. [Ingress tests](../ingress_test.go) check malformed and
  duplicate active Begins and exact-deadline behavior.
- [Dialogue tests](../internal/dialogue/table_test.go) cover leading
  zeroes, generation mismatch, ID exhaustion, capacity and one terminal
  outcome when a reply races disconnection.
- [Continued exchanges](../continue_test.go) use public APIs for both
  directions, result and error paths, competing handle copies, missing
  handler decisions and concurrent close. [Controlled memory frames](../continue_ingress_test.go)
  exercise generation, exact ID octets, missing and duplicate acceptance,
  premature End, late End, two-stage write failure and absolute deadlines.
  The tests check that the same slot is unavailable while waiting for
  End and reusable after closure, with no second outcome.
- [Public failure tests](../failures_test.go) cover responder decisions,
  explicit abort in both phases, handler cancellation and continued
  service, plus competing terminal writes, cancellation and disconnect.
  [Controlled failure frames](../failure_ingress_test.go) exercise NULL
  versus zero, stale generations, wrong direction and phase, missing or
  partial results, duplicate Begins, lost writes and late Abort.
  [Table tests](../internal/dialogue/failure_test.go) verify exact deadlines,
  per-transaction cleanup and cancellation during a committed send.
- [Public field tests](../routing_test.go) exercise 24 simultaneous calls
  with mixed capabilities and four handlers, both reply paths and
  correction after a local validation error. [Controlled ingress](../routing_ingress_test.go)
  injects future fields in Begin and Continue. An unoffered SMSF field
  cannot take ownership of a peer ID or extend the original deadline.
  [Application tests](../examples/routing/main_test.go) stop ambiguous
  routes before any MT action. The routing example does not send an MT transfer.
- [HSS and gateway tests](../examples/hss/main_test.go) check the
  [TS 23.204 §6.4 scenario](../examples/hss/README.md#3gpp-procedure).
  Original query A uses the standalone codec with a noncanonical BER
  TRUE to detect accidental re-encoding. The SMS-GMSC checks the
  gateway and both identifiers before accepting a single direct End.
  Lookup B uses `ConnectMemory` and `OnSRISM`. Tests cover four overlapping
  lookups without a prior A, an unapproved peer, a missing record and
  separate underlying and substituted results. The application models
  the handoff locally. No transparent network transfer was tested.

### Local run · 2026-12-17

The K5 working tree passed build, vet, module checks, default and
socket-free tagged tests, 50 shuffled race suite repetitions, 100
transport and procedure matrix repetitions, the benchmark smoke tests
and at least 100,000 executions for each of the eight fuzz targets.
Linux amd64 tests also passed without cgo. Linux 386 and Windows amd64
cross-builds passed. OpenSSL parsed the 57 TCAP fixtures. See the
[candidate check](release-readiness.md#local-candidate-check) for the
separate consumer and the [load results](#load-observations--2026-12-17)
for the isolated kernel. Hosted CI and installation from a release tag
remain unverified.

### K4.4 local run · 2026-12-17

The default checks, tagged socket-free race tests, cross-builds,
all eight 100,000-execution fuzz checks and the ten default examples
passed on the K4.4 tree. The transport and memory procedure tests
passed 100 shuffled repetitions under race detection. The full default
race suite passed 50 shuffled repetitions.

A separate Go module used a fresh cache, a local file proxy and a
synthetic `v0.0.0-k44local` archive without a replacement directive.
The ten default example test suites, the memory matrix and the
socket-free SIGTRAN tests passed under race detection.
The guest also passed the three K4.4 tests from the packaged module
once with the race detector, including all 72 baseline exchanges and
12 list-enabled reports. The [guest run](#local-loopback-run--2026-12-17) and
[loopback workloads](benchmarks.md#linux-sigtran-loopback) used a
separate kernel. Hosted CI and a published version remain unverified.

### Local run · 2026-12-16

Go 1.27.5 on Linux amd64 passed the checks above with a populated module
cache, including 100 shuffled transport race-test repetitions,
50 full race-test repetitions with shuffled test order and
at least 100,000 executions each of FuzzSRISM, FuzzRelay, FuzzTPDU,
FuzzForwardSM, FuzzAlertServiceCentre, FuzzReportSMDeliveryStatus,
FuzzReadyForSM and FuzzSIGTRAN. OpenSSL parsed all 57 TCAP fixture
structures. The tests use Go's virtual clock for deadline cases.
A fresh source copy passed the race suite. A separate
temporary Go module used a local replacement pointing to that copy,
ran all ten examples and exercised the public API under race detection with
`GOWORK=off` and `GOPROXY=off`. The repository module contains no
replacement directive. Hosted CI and installation from a published tag
remain unverified.

A separate consumer compiled the pre-K3.5 public tests and eight earlier
examples against the updated working tree. They passed under the race
detector. This checks the existing call sites. Consumers using unkeyed
`Handlers` literals must account for the new callback field.

The README consumer commands, standalone Go program, SMS snippet and
[Release 19 report snippet](report-sm-delivery-status.md#release-19-lists)
ran in temporary modules. The report handler verified failed-list
presence. A separate consumer used a fresh module cache and a synthetic
`v0.0.0-localtest` archive served through a local file proxy, with cached
dependency archives and no replacement directive. Its public API race
tests, codec, SMS and SIGTRAN tests and all ten example programs passed. That exercise
covered packaging from local files only. No release tag was created.

The full test suite also passed on Linux amd64 with `CGO_ENABLED=0`.
Linux 386 and Windows amd64 passed cross-builds with cgo disabled.
Those cross-builds did not run tests on either target.
