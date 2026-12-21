<!--
SPDX-AI-Disclosure: ai-generated
SPDX-AI-Model: GPT-6
SPDX-AI-Provider: OpenAI
SPDX-AI-Scope: MT and MO relay v3 wire contracts, public API, upstream review and application boundary.
SPDX-AI-Date: 2026-12-21
-->

# MT-ForwardSM and MO-ForwardSM

Run `go run ./examples/forward` to exercise [two nodes](../examples/forward/main.go)
in both directions. The first operation delivers a short text and receives
a successful response after Continue. The second submits binary data and
receives a simulated service centre congestion error. All values are synthetic.

## Choose the operation

| | Mobile terminated | Mobile originated |
| --- | --- | --- |
| MAP local code | 44 | 46 |
| Application context | shortMsgMT-RelayContext-v3 | shortMsgMO-RelayContext-v3 |
| Context OID | `0.4.0.0.1.0.25.3` | `0.4.0.0.1.0.21.3` |
| Input | `MTForwardSMRequest` | `MOForwardSMRequest` |
| SM-RP-DA | IMSI or LMSI | Service centre |
| SM-RP-OA | Service centre | MSISDN |
| TPDU | `sms.MT` DELIVER | `sms.MO` SUBMIT |
| Wait for a reply | `peer.MTForwardSM` | `peer.MOForwardSM` |
| One buffered outcome | `peer.SubmitMTForwardSM` | `peer.SubmitMOForwardSM` |
| Explicit Abort control | `peer.StartMTForwardSM` | `peer.StartMOForwardSM` |
| Receive handle | `*mapkit.MTForwardSMInbound` | `*mapkit.MOForwardSMInbound` |
| Serve callback | `OnMTForwardSM` | `OnMOForwardSM` |

Build a [TPDU](sms.md) using `EncodeText` or `EncodeBinary`. For existing
wire data, use `sms.Parse` with the direction from the table. Assign one
validated TPDU to the request's `TPDU` field. Its original octets become
SM-RP-UI. Received `Request()` values can be copied safely. Inspect the
payload with `TPDU.Decode()` or obtain independent bytes with `TPDU.Bytes()`.

Each operation uses a fresh TC-Begin and a single Invoke. A multipart
SMS still requires one transfer per TPDU. The caller chooses the order,
addressing, references and whether to try another delivery. The adapter
preserves the MAP MoreMessagesToSend indicator separately from TP-MMS.
It does not send subsequent Invokes on an established dialogue. Neither
NULL address is accepted for this first-transfer profile.

## Will the message fit?

For SIGTRAN, compare the length of the **complete encoded TCAP message**
with `sigtran.MaxPayload(called, calling)` for the outbound route. Each
SMS segment needs its own check. A single TPDU can exceed the available
space once MAP, TCAP and the SCCP addresses are included.

The [offline regression](../sigtran/forward_sm_test.go) encodes 160 GSM
7-bit `A` characters from `Lab` in one 156-octet SMS-DELIVER. A 15-digit
IMSI, eight-digit service centre, four-octet OTID and Invoke ID 1 produce
a 232-octet MT-ForwardSM Begin. Both parties route on a 15-digit global
title and include an SSN.

| SCCP addresses with a point code | UDT payload limit in octets | 232-octet Begin |
| --- | ---: | --- |
| Neither | 234 | Fits |
| Called or calling only | 232 | Exact fit |
| Both | 230 | Rejected |

Changing only the service centre to ten digits grows the Begin to 233
octets. The middle case now fails. Recompute the budget for the actual
addresses and encode all optional fields before comparing sizes.

Offline, `UDT.Marshal` returns `sigtran.ErrTooLarge` and no bytes. On a
live link, an oversized Begin that reached local submission returns a
Call with `BeginEnqueued == false` and increments `TransportStats().Oversized`.
Read [Done](call-identity.md#submission-and-completion) once for the outcome,
normally `ErrTransport`. There is no SCCP segmentation or automatic retry.

## Lab MO without IMSI

Ordinary `MOForwardSMRequest` always requires IMSI on send. For an
authorized negative test only, use a separate `LabMOWithoutIMSIRequest`
with service centre, originating MSISDN and an MO SMS-SUBMIT TPDU.
The encoding omits the whole field. Empty or sentinel digits cannot
select this mode. Inbound decoding still distinguishes absence from
an invalid field. See [wire scope](roadmap/v0.4.0.md#standards-and-k14).

Grant `MORelayV3` and `AllowLabMOWithoutIMSI` explicitly. A nil
origination list includes MO, an empty list excludes it. With `a`
ready and `peer` obtained from `a.Peer(id)`, preflight the exact
Begin on this generation. A fixed length subtraction fails at BER
boundaries.

```go
status, err := a.BindingStatus(id)
if err != nil {
    return err
}
wire, err := (codec.LabMOWithoutIMSIBegin{
    OTID: "\x00\x00\x00\x01", InvokeID: 1, Request: req,
}).Marshal()
if err != nil {
    return err
}
if len(wire) > status.OutboundBudget {
    return fmt.Errorf("MO needs %d bytes, budget %d", len(wire), status.OutboundBudget)
}
call, err := peer.StartLabMOWithoutIMSI(ctx, req)
```

Start checks authorization and the final budget. Check its error and
consume any returned Call's `Done` once. An oversized Begin is never
enqueued and ends in `ErrTransport`. A transport error alone does
not identify a size failure. See the [Memory example](../interop_example_test.go).

## Request rules

- **MT** uses IMSI in SM-RP-DA by default. For an LMSI, also supply
  `DestinationIMSI`. The adapter encodes that IMSI in MAP-OPEN's
  destination reference using international land-mobile addressing.
  This profile requires the reference for LMSI and rejects it for IMSI.
  The application selects an appropriate MSC and must avoid sending LMSI
  to an SGSN. Additional MAP-OPEN information is outside this subset.
- **MT options** include a 30–600 second delivery timer, delivery start
  time, SMS-over-IP-only indicator, maximum retransmission time and
  SMS-GMSC ISDN and Diameter addresses. Time fields are unsigned
  four-octet MAP Time values in network byte order. An offered maximum
  requires the SMS-GMSC ISDN address. Supply the Diameter address when
  available. A correlation ID carries both SIP URIs, with the HLR ID
  occupying the IMSI arm of SM-RP-DA instead of the correlation field.
- **MO** uses the originating IMSI on send. The ASN.1 field is optional.
  A received omission remains visible as an empty string. Supply an IMSI
  before constructing a new request. The MSISDN-less IMS case still
  uses the MSISDN arm with a value supplied by the application.
  For this case provide both SIP URIs and the destination HLR ID in
  `CorrelationID` together with an unsuccessful `DeliveryOutcome`.
  The adapter accepts the two fields as a pair. Present zero means
  memory capacity exceeded. The other accepted outcome is absent subscriber.
- **Extensions** follow the [existing receive policy](srism-fields.md).
  Well-formed unknown trailing additions set `Extensions.Ignored`.
  Fresh encoding rejects incomplete values. The TCAP frame budget remains
  4096 octets. The library does not interpret SIP URI content, determine
  the recipient's network role or make retry decisions.

## Replies and errors

Both operations return `ForwardSMReply`. Type-switch on the received
value. A success or a MAP ReturnError leaves the Go error nil. Local
failures, Abort, refusal and Reject use the Go error channel. On async
calls read `ForwardSMOutcome.Reply` and `ForwardSMOutcome.Err`.

| Responder value | TCAP encoding |
| --- | --- |
| `ForwardSMResult{}` | ReturnResultLast with only the Invoke ID |
| `ForwardSMResult{Parameter: Some(ForwardSMResultParam{})}` | Operation code and an empty result SEQUENCE |
| `ForwardSMResultParam{SMRPUI: ui}` inside a present result | Optional acknowledgement octets supplied with `NewSMRPUI` |
| `ForwardSMError{Code: SystemFailure}` | ReturnError without an optional parameter |
| `ForwardSMError{Code: SMDeliveryFailure, Parameter: SMDeliveryFailureParam{Cause: EquipmentProtocolError}}` | ReturnError with a mandatory cause |

A bare successful component is distinct from a TC-End with no component.
The latter produces `ErrMissingReply` for an outstanding invoke. Result
SM-RP-UI and diagnostic data are opaque. The DELIVER/SUBMIT decoder
does not attempt to interpret report TPDUs.

| Error | Code | Permitted | Parameter when present |
| --- | ---: | --- | --- |
| UnidentifiedSubscriber | 5 | MT | ForwardSMErrorParam |
| AbsentSubscriberSM | 6 | MT | AbsentSubscriberSMParam |
| IllegalSubscriber | 9 | MT | ForwardSMErrorParam |
| IllegalEquipment | 12 | MT | ForwardSMErrorParam |
| FacilityNotSupported | 21 | Both | ForwardSMErrorParam |
| SubscriberBusyForMTSMS | 31 | MT | ForwardSMErrorParam |
| SMDeliveryFailure | 32 | Both | SMDeliveryFailureParam, mandatory |
| SystemFailure | 34 | Both | SystemFailureParam |
| DataMissing | 35 | MT | ForwardSMErrorParam |
| UnexpectedDataValue | 36 | Both | ForwardSMErrorParam |

The SM delivery failure cause set is 0, 1 or 2 for MT and 1, 3, 4, 5
or 6 for MO. If present, the v3 system failure parameter must use the
extensible SEQUENCE. Set `SystemFailureParam.Extensible` to true even
for an empty SEQUENCE. A simple NetworkResource is reserved for
pre-v3 contexts such as [Alert v2](alert-service-centre.md), as specified
in [TS 29.002 §17.7.7](https://www.etsi.org/deliver/etsi_ts/129000_129099/129002/19.01.00_60/ts_129002v190100p.pdf#page=457).
GPRS connection suspended belongs to subscriber busy. Only MO permits
the unexpected subscriber flag in unexpected data. MT has the separate
unidentifiedSubscriber error under [§17.7.7](https://www.etsi.org/deliver/etsi_ts/129000_129099/129002/19.01.00_60/ts_129002v190100p.pdf#page=458).
Location-service
facility flags are receive-only omissions.

An MT absent-subscriber reply may request a retransmission time only
when the caller offered a maximum, and cannot exceed that maximum.
The runtime checks this rule on both ends. Offline tools must pass
the original offer to `ForwardSMError.CheckRetransmission`. Router-specific
alert identifiers and subsequent scheduling remain application inputs.

## Dispatch and lifecycle

Use `Receive` for application-managed scheduling or register callbacks
in `Handlers`. All operations share capacity, a FIFO queue and a TID
allocator. Register the same set on competing workers. At least one
callback is required. A known operation with no callback receives
Invoke Reject code 1 and the worker continues after a successful write.
Use `Ignore` explicitly for silence.

A responder can `Continue` once and decide later, or use
`RespondInContinue` for a terminal component followed by a bare End.
Invalid arguments leave the handle available until the original deadline.
A relay refusal uses its original v3 context. Alternative versions are
supported only for Gateway refusals. See [dialogue ownership](architecture.md#invoke-and-dialogue-lifetimes)
and [failure handling](tcap-failures.md).

## Standards and upstream review

- [TS 29.002 V19.1.0 §12.2](https://www.etsi.org/deliver/etsi_ts/129000_129099/129002/19.01.00_60/ts_129002v190100p.pdf#page=243)
  and [§12.9](https://www.etsi.org/deliver/etsi_ts/129000_129099/129002/19.01.00_60/ts_129002v190100p.pdf#page=255)
  govern address choices, conditional fields and error causes. The
  [MT_SM_GMSC procedure](https://www.etsi.org/deliver/etsi_ts/129000_129099/129002/19.01.00_60/ts_129002v190100p.pdf#page=814)
  specifies the LMSI destination reference.
- The [V17.3.0 operation definitions](https://www.etsi.org/deliver/etsi_ts/129000_129099/129002/17.03.00_60/ts_129002v170300p.pdf#page=370)
  and [MAP-SM-DataTypes](https://www.etsi.org/deliver/etsi_ts/129000_129099/129002/17.03.00_60/ts_129002v170300p.pdf#page=452)
  supply the common wire baseline. The [six synthetic vectors](validation.md#forwardsm-checks)
  cover a subset, without an external peer.
- The pinned [gomaja adapters](../go.mod) supply generated arguments,
  results, errors, MAP-OPEN, context OIDs, codes and TPDU handling.
  TCAP represents an absent result by a nil result part. If the result
  part is present it requires an operation code and encoded parameter.
  The library supplies cross-field validation and transaction correlation.
  No fork or generated type is required in application code.
