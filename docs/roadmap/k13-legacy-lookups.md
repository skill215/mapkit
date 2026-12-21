<!--
SPDX-AI-Disclosure: ai-generated
SPDX-AI-Model: GPT-6
SPDX-AI-Provider: OpenAI
SPDX-AI-Scope: K13 source and field review, offline sample checks and conditional admission criteria.
SPDX-AI-Date: 2026-12-21
-->

# K13 · Originator lookup evidence

**2026-12-21 update.** The [S2 ledger](v0.4.0-acceptance.md#s2-ledger)
qualifies both procedures for the [v0.4.0 release](v0.4.0.md). That plan
uses K13a for sendIMSI v2 and K13b for phase 1 SRI-SM. The historical
v0.3.0 evidence below uses the reverse numbering.

**2026-12-19 · Evidence review closed. Both runtime profiles remain deferred.**
[Stage decision](v0.3.0.md#k13-and-k14--which-mo-test-is-possible) ·
[Offline checker](../../internal/legacycheck/main.go) · [Public API](../api-v0.3.0.md)

The S2 question is whether an ordinary mobile-originated transfer (MO)
caused a particular HLR lookup for the **originating** MSISDN. A query
for the recipient in S3 or Home Routing cannot answer it. Neither K13a
nor K13b is a v0.3.0 release prerequisite on the available evidence.
The six runtime procedures, procedure IDs, Memory and SIGTRAN constructors,
SRI reply profiles and strict outbound MO rules remain unchanged.

The [subsequent capture review](relay-captures.md#w--sms-fw-and-the-k13-decision)
identified two Gateway v3 queries to the originator. Each followed the
recipient's delivery result, requested STATUS-REPORT and preceded a
matching report. The two other MO requests ended with systemFailure.
There is no phase 1 SRI or sendIMSI in that sample. Gateway captures
confirm **received** MO without IMSI and direct MT Invoke in Begin.
The four SMS-FW MOs all supplied IMSI. Keep the sender rule independent.

## SMS-FW Home Routing observations

A read-only review followed the running supervisor's configuration
directory. Its active file selected four Home Routing launchers and
zero ordinary `MAPSIG` entries. Alternate files contained ordinary
entries. The four configured launch targets resolved to the same Home
binary. The Home configuration contained `SendIMSIbyDefault=N` and ten
empty IMSI override slots. The separate regular configuration on disk
contained phase 3 destination defaults. These are file observations.

During repeated process snapshots the launcher PIDs changed, the Home
worker was briefly visible and no regular XMM was observed. Stable worker
readiness, loaded settings, the actual wire phase and the cause of
the restarts remain unverified. The checked application log directory
yielded no candidate trace files in the sampled levels. No services or
configurations were changed and no signaling was sent. Deployment
identifiers, raw logs and subscriber data stay outside this repository.

The source comparison uses `sms-fw` at `3099841f` under
`c-cpp/appsrc/gsmif/`. No build provenance links that commit to the
installed binary. In `xmmhomerou/xmmcnfmx.cc` lines 2469–2557, Home
reads its own config and calls the IMSI settings reader. The regular
phase reader is commented out there. In `xmmhomerou/giw.aut` lines
1090–1180, the ordinary MO verification call is commented out. The
active transfer path issues `GIW_MTdataInd`, can wait for another
transfer with more-messages set, and dispatches incoming SRI separately.
A shared configuration key alone therefore cannot establish S2.

## IP-SM-GW relay observations

On 2026-12-18 one isolated lab run exercised the installed IP-SM-GW
kernel and SIP services with a CSCF simulator and a queue-based MAP
simulator. Only loopback was available. The run used private POSIX
queues, a fresh temporary database, IMS-only delivery and one synthetic
registration. The simulator used TCP for registration. Registration
succeeded after both UDP and TCP listeners were available.

| Check | Result |
| --- | --- |
| MO | One submission, SIP 202, one MO ACK and one automatic conversion to MT with the same queue reference. |
| MT receipt | One stored DELIVER matching the expected recipient and text. No additional MT was submitted. |
| MT completion | Failed. The CSCF simulator logged a UDP size error for the RP response with the stored Call-ID. No RP-ACK completed. The kernel timed out after 30 seconds. The error on the private reply queue matched the message reference. |

The test ended with the temporary services stopped and their namespaces
removed. It exercised the local SIP and queue path. No MAP traffic crossed
a signaling link. It provides no independent mapkit interoperability,
Diameter, fallback or ordinary SMSC originator lookup verdict.

Separately, historical captures on the lab host showed two relay shapes.
Only decoded structure and correlation were reviewed. The captures cannot
be attributed to the current deployment or to the isolated run.

- A v3 MO Begin carried one local 46 with no IMSI. The matching End
  accepted the dialogue and returned parameterless error 34. This is a
  negative example. Keep the strict outgoing IMSI requirement.
- A v3 MT Begin with no components received an accepting Continue. A
  second Continue carried the first Invoke (local 44), followed by a bare
  matching result in End. Even a single Invoke in this position is outside
  the [first-transfer contract](../forward-sm.md#choose-the-operation).

[Memory regressions](../../legacy_ingress_test.go) use synthetic fields.
They check incoming MO omission, refusal to originate that request, a
fresh MO with IMSI and error 34, and refusal to open or continue the
deferred MT transaction. An ordinary MT Begin carrying the same Invoke
still reaches its handler. Neither observation selects a K13 lookup.

## Gateway preflight on 2026-12-19

These observations precede the [independent management exchange](../validation.md#independent-hd-management).
The later run activated the second IPSP path and ended before any
business traffic. Its DATA scope finding belongs to [K9](v0.3.0.md#next-decision-on-k9).

| Layer | Observation | Remaining question |
| --- | --- | --- |
| Local relay | The performance simulator that converted queued MO into MT was stopped. All eight XFW instances restarted with local ACK emulation disabled and each received two positive bind confirmations. Only XFW remained as business readers of the MO queue. | Can the gateway send a real MO over HD and receive the correlated MAP response? Local binding confirms only the internal path. |
| HD and peer configuration | A read-only comparison matched the former MSC simulator's address pair, ports and point codes to the second configured HD peer. Its HD record describes IPSP Single Exchange, a remote SCTP server and a remote ASP messaging client. The older simulator stayed offline. | Verify actual initiation, activation, bidirectional DATA scope, translation and return path. A configured RC of zero leaves presence on the wire unknown. The old service centre and the SIP example differed. |
| Runtime reachability | The HD association counter was zero. Both remote SPs and ASes were Down and both remote SCCP point codes were Prohibited. | No candidate-to-HD exchange occurred. Neither peer compatibility nor the cause of the idle path was established. |

This preflight generated no MO, MT or ordinary SMSC originator samples.
The separate consumer run used mapkit v0.2.0 for synthetic SRI-SM over
Memory and isolated ASP/SGP loopback. Its three guest runs exercised
neither the v0.3.0 IPSP adapter nor the deployed HD. The
[runtime reopening criteria](#when-to-reopen-runtime-implementation)
therefore remain unmet.

## Ordinary worker decision points

Read the following paths in `xmmman/`. Reconcile them with the deployed
worker, a specific MO and its product event window before choosing a case.

| Decision | Source evidence | Required observation |
| --- | --- | --- |
| Fraud verification | `giw.aut` 138–176, 922–991 and `xmmgiw.cc` 2775–2868, 2905–3100 | Check licensing, switches and actual trust classification. An uncertain MO can use priority SRI even with a supplied IMSI. Record the serving-node comparison, including prefix or address exceptions, and the positive and negative cases. |
| Routing before enrichment | `giw.aut` 211–243 | Verify that the MO reached the local enrichment branch. Rerouting and rejection can bypass it. |
| Enrichment | `xmmgiw.cc` 590–623, 1744–1810 and `xmmcnfmx.cf` 387–444 | Record IMSI presence at the decision point, VMSC addressing, ordered prefix match and default. The first matching prefix wins. The non-GT path can use the default. A present IMSI can suppress enrichment. |
| Request selection | `giw.aut` 178–209 and `xmmgiwparam.cc` 3332–3458, 3899–4000, 4090–4106 | `N` skips enrichment, `SRI` selects K13a and `Y` selects K13b. Both requests use the originator. Verify the actual translated calling GT, SSN and service centre where applicable. Invoke values 60 and 55 in the automaton are independent of the MAP operation codes. |
| Completion | `giw.aut` 935–1042 and `xmmgiwparam.cc` 2922–2941, 3071–3083 | Refusal, negative confirmation and Abort can still lead to MO indication. A final MO acknowledgement alone cannot prove a successful lookup. Verify the returned identity and decision separately. |

## Distinct wire profiles

| | K13a · Phase 1 SRI-SM | K13b · Phase 2 sendIMSI |
| --- | --- | --- |
| Selection | Explicit Phase 1 case, no dialogue portion in the direct pair, local operation 45 | Explicit `imsiRetrievalContext-v2`, `0.4.0.0.1.0.26.2`, local operation 58 |
| Request checked | Origin MSISDN, priority true and expected service centre | Origin MSISDN as an ISDN address |
| Positive control | IMSI and MSC number in the location alternative | IMSI as the complete result |
| Negative control | Parameterless `unknownSubscriber`, local 1 | Parameterless `unknownSubscriber`, local 1 |
| Still required | Observed dialogue shape, permitted alternatives, service-centre translation, serving-node comparison and error parameters | Evidence of the VLR-facing role, actual calling SSN, address form and each selected error and parameter |

[TS 29.002 V19.1.0 §15.2.2](https://www.etsi.org/deliver/etsi_ts/129000_129099/129002/19.01.00_60/ts_129002v190100p.pdf#page=275)
distinguishes omitted context information from an abnormal explicit v1
context. The Phase 1 controls use the pinned GSM 09.02 V3.11.0 ASN.1
types. [§17.3.2.13](https://www.etsi.org/deliver/etsi_ts/129000_129099/129002/19.01.00_60/ts_129002v190100p.pdf#page=336)
assigns IMSI retrieval to a VLR and HLR.
[§17.6.2](https://www.etsi.org/deliver/etsi_ts/129000_129099/129002/19.01.00_60/ts_129002v190100p.pdf#page=361)
specifies sendIMSI, including dataMissing and unexpectedDataValue.
The probe covers only the error control in the table.

The [public codec test](../../codec/legacy_test.go) removes the dialogue
portion from a matching Gateway v3 Begin, result and error. After TCAP
length adjustment **all three frames match the Phase 1 controls byte for
byte**. Operation and payload matching alone would admit the wrong
procedure. A v3 first response needs an accepting AARE. A later End can
omit it only after prior acceptance on that transaction.

## Reproduce offline

The [six synthetic hex files](../../codec/testdata) contain complete
short-form TCAP frames, assembled independently of the encoder. The
`k13-sri-` Begin, result and unknown frames have 37, 41 and 18 octets.
The `k13-imsi-` equivalents have 57, 74 and 62. Both sets use the same
four OTID octets `0012a007` and Invoke 7 as independent controls.
[Fresh encoding tests](../../internal/legacycheck/main_test.go) build
each frame from typed values using pinned dependencies. OpenSSL checks
the BER structure independently.

```sh
export GOWORK=off GOTOOLCHAIN=local GOPROXY=off MAPKIT_SCTP_LOOPBACK=0
for f in codec/testdata/k13-*.hex; do
  xxd -r -p "$f" | openssl asn1parse -inform DER -i
done
s=codec/testdata/k13-sri
i=codec/testdata/k13-imsi
echo '{"origin":"99900001","serviceCentre":"99900002","outcome":"result","imsi":"001010000000042","msc":"99900003"}' |
  go run -mod=readonly ./internal/legacycheck sri-v1 "$s-begin.hex" "$s-result.hex"
echo '{"origin":"99900001","outcome":"result","imsi":"001010000000042"}' |
  go run -mod=readonly ./internal/legacycheck send-imsi-v2 "$i-begin.hex" "$i-result.hex"
echo '{"origin":"99900001","serviceCentre":"99900002","outcome":"unknownSubscriber"}' |
  go run -mod=readonly ./internal/legacycheck sri-v1 "$s-begin.hex" "$s-unknown.hex"
echo '{"origin":"99900001","outcome":"unknownSubscriber"}' |
  go run -mod=readonly ./internal/legacycheck send-imsi-v2 "$i-begin.hex" "$i-unknown.hex"
go test -mod=readonly -race -shuffle=on -count=100 -run '^TestLegacy' . ./codec ./internal/legacycheck
```

Use only sanitized captures in an untracked location. Supply independent
expectations on stdin. The checker accepts one Begin and one direct End
with matching transaction octets, one unlinked Invoke, one matching final
component and the narrow field set above. It assumes international ISDN
numbers and decimal TBCD. It rejects unsupported shapes and mismatches
without printing input values. Exit zero records a local comparison only.
The tool has no transport or product controls.

The [Memory tests](../../legacy_ingress_test.go) deliver both legacy
Begins and multiple Invokes in both directions. Valid v3 calls still
complete. With a live v3 call, even matching TID and Invoke values in
a legacy first response cannot accept or finish it. The tests follow
recovery, Reject, timeout and disconnect through owner cleanup and check
that a later Invoke cannot take over an accepted dialogue.

## When to reopen runtime implementation

1. Identify the running regular worker, binary and effective configuration
   revision. Independently establish MO and MT relay versions, dialogue
   forms, Invoke counts over the whole transaction and any repeat transfer.
   An unsupported sender phase, repeat Invoke or missing trigger blocks
   stimulus. The [K14 sender gate](v0.3.0.md#k13-and-k14--which-mo-test-is-possible)
   remains separate.
2. Correlate one authorized MO with its trust decision, policy selection,
   origin, serving node and a complete observation window. Include a
   no-lookup control and distinguish other recipient traffic. For each
   selected operation require independent sanitized request, success
   and error samples including SCCP directions, TCAP sequencing and the
   expected product outcome.
3. Specify a separate procedure ID, binding permission, typed request,
   error set, initiator and handler for each evidenced profile. Keep
   `StartPhase1SRISM` and `StartSendIMSI` as design names only. Require
   both roles, negative phase and identity cases, no implicit downgrade,
   v3 regression, isolated transport tests and end-to-end cleanup before
   enabling that profile. Qualify the product decision separately.
