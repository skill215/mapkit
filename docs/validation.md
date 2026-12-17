<!--
SPDX-AI-Disclosure: ai-generated
SPDX-AI-Model: GPT-6
SPDX-AI-Provider: OpenAI
SPDX-AI-Scope: Evidence matrix, synthetic fixture provenance and validation commands.
SPDX-AI-Date: 2026-12-17
-->

# Validation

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
diff -u docs/api-v0.1.0.md "$out/api.md"
go build -mod=readonly ./...
go vet -mod=readonly ./...
go test -mod=readonly -count=1 -timeout=90s ./...
go test -mod=readonly -race -count=1 -timeout=90s ./...
go test -mod=readonly -race -run='^Test(Transport|Procedure|Serve|HandlerExit|AbortedHandler|BoundedWorkers)' -shuffle=on -count=100 -timeout=120s .
python3 -B scripts/test_check_candidate.py -v
MAPKIT_LOAD_ROUNDS=100 go test -mod=readonly -race -run='^TestMixedLoad' -shuffle=on -count=3 -timeout=90s .
go test -mod=readonly -race -shuffle=on -count=50 -timeout=160s ./...
go test -mod=readonly -race -run='^$' -bench='^Benchmark(SRISM|TPDU|ForwardSM|AlertServiceCentre|ReportSMDeliveryStatus|ReadyForSM|TransportLifecycle|SIGTRAN)' -benchtime=32x -cpu=2 -timeout=90s . ./codec ./sms ./sigtran
go test -mod=readonly ./codec -run='^$' -fuzz=FuzzSRISM -fuzztime=100000x -parallel=2
go test -mod=readonly ./codec -run='^$' -fuzz=FuzzRelay -fuzztime=100000x -parallel=2
go test -mod=readonly ./codec -run='^$' -fuzz=FuzzForwardSM -fuzztime=100000x -parallel=2
go test -mod=readonly ./codec -run='^$' -fuzz=FuzzAlertServiceCentre -fuzztime=100000x -parallel=2
go test -mod=readonly ./codec -run='^$' -fuzz=FuzzReportSMDeliveryStatus -fuzztime=100000x -parallel=2
go test -mod=readonly ./codec -run='^$' -fuzz=FuzzReadyForSM -fuzztime=100000x -parallel=2
go test -mod=readonly ./sms -run='^$' -fuzz=FuzzTPDU -fuzztime=100000x -parallel=2
go test -mod=readonly ./sigtran -run='^$' -fuzz=FuzzSIGTRAN -fuzztime=100000x -parallel=2
go run -mod=readonly ./examples/srism
go run -mod=readonly ./examples/failures
go run -mod=readonly ./examples/routing
go run -mod=readonly ./examples/hss
go run -mod=readonly ./examples/sms
go run -mod=readonly ./examples/forward
go run -mod=readonly ./examples/alert
go run -mod=readonly ./examples/report
go run -mod=readonly ./examples/ready
go run -mod=readonly ./examples/sigtran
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
