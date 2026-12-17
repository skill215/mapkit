<!--
SPDX-AI-Disclosure: ai-generated
SPDX-AI-Model: GPT-6
SPDX-AI-Provider: OpenAI
SPDX-AI-Scope: AlertServiceCentre v2 protocol review, API usage and validation boundaries.
SPDX-AI-Date: 2026-12-16
-->

# AlertServiceCentre

Use this confirmed MAP operation to notify an SMS-IWMSC or SMS-GMSC.
The [runnable example](../examples/alert/main.go) sends one synthetic
HLR notification and waits for the SMS-IWMSC acknowledgement.

```sh
go run ./examples/alert
```

An acknowledgement completes the notification. It says nothing about
the delivery of a queued SMS. The caller owns message waiting data,
peer selection, retries and the decision to send any later MT-ForwardSM.

## Wire contract and upstream support

The implementation follows 3GPP TS 29.002 [V19.1.0 §12.5](https://www.etsi.org/deliver/etsi_ts/129000_129099/129002/19.01.00_60/ts_129002v190100p.pdf#page=249)
and checks the common fields against [V17.3.0 §12.5](https://www.etsi.org/deliver/etsi_ts/129000_129099/129002/17.03.00_60/ts_129002v170300p.pdf#page=249).
The MAP application context version and the 3GPP release are independent.

| Reference in TS 29.002 V19.1.0 | Binding in mapkit |
| --- | --- |
| [§17.3.2.24](https://www.etsi.org/deliver/etsi_ts/129000_129099/129002/19.01.00_60/ts_129002v190100p.pdf#page=340) | `codec.AlertV2` selects `shortMsgAlertContext-v2`, OID `0.4.0.0.1.0.23.2` |
| [MAP short message operations](https://www.etsi.org/deliver/etsi_ts/129000_129099/129002/19.01.00_60/ts_129002v190100p.pdf#page=370) | One confirmed Invoke, local code 64. The legacy unconfirmed operation 49 and v1 context are unsupported. |
| [§17.7.6, AlertServiceCentreArg](https://www.etsi.org/deliver/etsi_ts/129000_129099/129002/19.01.00_60/ts_129002v190100p.pdf#page=454) | Two required address fields, ten optional additions, no ExtensionContainer field |
| [MAP errors](https://www.etsi.org/deliver/etsi_ts/129000_129099/129002/19.01.00_60/ts_129002v190100p.pdf#page=373) and [§17.7.7, SystemFailureParam](https://www.etsi.org/deliver/etsi_ts/129000_129099/129002/19.01.00_60/ts_129002v190100p.pdf#page=457) | Three permitted local errors with v2 parameter rules |

The [pinned modules](../go.mod) supply the context, operation and error
codes in `go-asn1-tcap/gsmmap`, the TCAP components and dialogue PDUs
in `go-asn1-tcap`, and the generated argument, event, Diameter and
system failure types in `go-asn1/telecom/ss7/gsm_map`. They can express
all the supported forms. The [argument adapter](../codec/alert.go)
checks combinations that BER alone cannot validate. The [reply
adapter](../codec/alert_response.go) selects the permitted error set
and parameter form. No fork or new dependency is required.

## Building the request

Both paths use decimal ISDN numbers. The zero address type selects
international ISDN. `DummyMSISDN` is the international placeholder of
15 zero digits in [TS 23.003 §3](https://www.etsi.org/deliver/etsi_ts/123000_123099/123003/17.09.00_60/ts_123003v170900p.pdf#page=35).
The following profile implements [TS 29.002 §12.5.3](https://www.etsi.org/deliver/etsi_ts/129000_129099/129002/19.01.00_60/ts_129002v190100p.pdf#page=250).

| Field | HLR to SMS-IWMSC | Serving node or router to SMS-GMSC |
| --- | --- | --- |
| `MSISDN` | Stored number, or `DummyMSISDN` when unavailable | `DummyMSISDN` |
| `ServiceCentreAddress` | E.164 service centre number | SMS-GMSC or router number from the MT request |
| `IMSI`, `CorrelationID` | For the placeholder, use exactly one of the T4 IMSI and a correlation ID containing only SIP-URI-B. Omit both for a stored number. | Supply the IMSI or the corresponding user identifier alert in the IMSI field. Omit the correlation ID. |
| `MaximumUEAvailabilityTime` | Supply the four-octet MAP Time as a uint32 when available | Omit |
| `SMSGMSCAlertEvent` | Omit | Use `Some(MSAvailableForMTSMS)` for zero or `Some(MSUnderNewServingNode)` for one |
| `SMSGMSCDiameterAddress` | Omit | Include the previous SMS-GMSC or router Diameter address if available |
| New serving node | Omit | For a move, include the known number or Diameter address or both for one SGSN or MME, or the number for an MSC |

These two paths are distinguished by event presence. A present zero
event or time survives decoding. No topology is inferred. An application
with serving-node information decides which move is possible and which
addresses are available. A move with no known address is supported.
`Ignored` marks discarded well-formed unknown additions. Re-encoding
such a request returns `codec.ErrIgnoredFields`. Repeated known fields,
invalid events and malformed additions fail decoding.

## Calling from an application

A simulator such as mapsim can register `Handlers.OnAlertServiceCentre`
alongside `OnSRISM`, `OnMTForwardSM` and `OnMOForwardSM`. For manual
dispatch, type-switch the result of `Node.Receive` to
`*mapkit.AlertServiceCentreInbound`. Read `Request()` and `Info()` to
select a scenario. Copying the handle shares the same decision right.

- Use `in.Respond(ctx)` for an immediate positive acknowledgement.
  For delayed work, call `in.Continue(ctx)` first and finish before the
  existing deadline. `in.RespondInContinue(ctx, mapkit.AlertServiceCentreResult{})`
  sends the acknowledgement in Continue followed by a component-free End.
- Use `in.ReturnError(ctx, reason)` for a MAP error. A local validation
  failure leaves the decision available. Rejection, refusal before
  acceptance, Abort and explicit silence follow the [TCAP rules](tcap-failures.md).
- On the calling side, choose `Peer.AlertServiceCentre`,
  `Peer.SubmitAlertServiceCentre` or `Peer.StartAlertServiceCentre`.
  The last exposes acceptance and caller Abort. After a nil Go error,
  type-switch on `AlertServiceCentreResult` or `AlertServiceCentreError`.

| Error code | Parameter in Alert v2 |
| --- | --- |
| `SystemFailure` (34) | Absent or a simple NetworkResource ENUMERATED from 0 through 7. Use `mapkit.Some(uint8(0))` for an explicit zero. |
| `DataMissing` (35) | Absent |
| `UnexpectedDataValue` (36) | Absent |

## Offline use and transaction ownership

Encode `codec.AlertServiceCentreBegin` with `Marshal` and decode with
`codec.ParseAlertServiceCentreBegin`. For the reverse direction, use
`codec.AlertServiceCentreResponse.Marshal`, `codec.ParseEnvelope` and
`Envelope.AlertServiceCentreResponse`. Set `Accept` only for the first
backward Continue or End.

A successful ReturnResultLast contains only the Invoke ID. Its result
sequence, opcode and MAP parameter are all absent. A nil reply and nil
Reject omit the entire component. An End in that form with an outstanding
Invoke yields `ErrMissingReply`. After a terminal Continue the same End
releases the dialogue without publishing a second outcome. The runtime
selects the profile by peer generation and transaction ID before
decoding a response and checks the original Invoke ID before completion.

See [validation](validation.md#alertservicecentre-checks) for offline
vectors and memory tests. Linux SIGTRAN loopback and independent-peer
interoperability remain unverified.
