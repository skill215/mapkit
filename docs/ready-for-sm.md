<!--
SPDX-AI-Disclosure: ai-generated
SPDX-AI-Model: GPT-6
SPDX-AI-Provider: OpenAI
SPDX-AI-Scope: ReadyForSM field contract, standards review and application decisions.
SPDX-AI-Date: 2026-12-16
-->

# ReadyForSM

Use ReadyForSM to tell the HLR that a subscriber is reachable or has
memory available. A successful reply confirms the notification. It
does not confirm delivery of a waiting SMS.

Run `go run ./examples/ready` to see a [VLR, HLR and SMS-IWMSC](../examples/ready/main.go)
exchange three confirmed requests over two memory links. The VLR
first reports presence. The HLR acknowledges it and leaves the message
waiting because the subscriber previously ran out of memory. When
the VLR reports available memory, the HLR acknowledges that request
and the application initiates a separate [AlertServiceCentre](alert-service-centre.md)
dialogue. This is one application policy for [TS 29.002 §12.4](https://www.etsi.org/deliver/etsi_ts/129000_129099/129002/19.01.00_60/ts_129002v190100p.pdf#page=247)
and [§12.5](https://www.etsi.org/deliver/etsi_ts/129000_129099/129002/19.01.00_60/ts_129002v190100p.pdf#page=249).

## Standards and upstream review

| Contract | Wire selection |
| --- | --- |
| [§17.3.2.25](https://www.etsi.org/deliver/etsi_ts/129000_129099/129002/19.01.00_60/ts_129002v190100p.pdf#page=340) and [context OIDs](https://www.etsi.org/deliver/etsi_ts/129000_129099/129002/19.01.00_60/ts_129002v190100p.pdf#page=347) | `mwdMngtContext-v3`, OID `0.4.0.0.1.0.24.3`, exposed as `MWDManagementV3` |
| §17.6.5 in [V19.1.0](https://www.etsi.org/deliver/etsi_ts/129000_129099/129002/19.01.00_60/ts_129002v190100p.pdf#page=370) and [V17.3.0](https://www.etsi.org/deliver/etsi_ts/129000_129099/129002/17.03.00_60/ts_129002v170300p.pdf#page=370) | Local operation 66, one argument, optional result parameter and four errors |
| §17.7.6 in [V19.1.0](https://www.etsi.org/deliver/etsi_ts/129000_129099/129002/19.01.00_60/ts_129002v190100p.pdf#page=454) and [V17.3.0](https://www.etsi.org/deliver/etsi_ts/129000_129099/129002/17.03.00_60/ts_129002v170300p.pdf#page=454) | Both editions define the same argument fields, two reason values and extensible result SEQUENCE for this profile |

The [pinned gomaja versions](../go.mod) provide `MwdMngtContextV3` and
`OpCodeReadyForSM` in `go-asn1-tcap/gsmmap`. The generated GSM MAP
package in `go-asn1` supplies `ReadyForSMArg`, `ReadyForSMRes`,
`AlertReason`, BER methods and the operation's error definitions.
The [request adapter](../codec/ready.go) checks relationships between
optional fields. The [response adapter](../codec/ready_response.go)
preserves presence and checks the selected operation. These revisions
support the tested subset without a fork or an extra release capability.

## Forming a notification

Use a keyed `mapkit.ReadyForSMRequest`. The following fields implement
the HLR-facing IMSI profile. The MSC–VLR TMSI variant is outside this
profile. See [§12.4.3](https://www.etsi.org/deliver/etsi_ts/129000_129099/129002/19.01.00_60/ts_129002v190100p.pdf#page=248) and
[§§7.6.8.8, 7.6.8.10 and 7.6.8.10A](https://www.etsi.org/deliver/etsi_ts/129000_129099/129002/19.01.00_60/ts_129002v190100p.pdf#page=105).

| Field | Public contract |
| --- | --- |
| `IMSI` | Supply 6–15 decimal digits, including leading zeros. The adapter uses TBCD with a final high nibble of F for odd lengths. |
| `AlertReason` | The mandatory ENUMERATED is `MSPresent` (0) or `MemoryAvailable` (1). A zero Go value sends a real reason. |
| `Indicator` | Leave `NoNodeIndicator` for the VLR example. `GPRSNode` sets the universal NULL and `IMSNode` sets the additional context-specific [1] NULL for IP-SM-GW. The adapter rejects both indicators together. |
| `MaximumUEAvailabilityTime` | Optional four-octet MAP Time, exposed as a big-endian unsigned value. `mapkit.Some(uint32(0))` preserves explicit zero. |
| `Extensions` | Preserve empty container and PCS presence. Check `Ignored` before using an incomplete value. |

Mapkit limits availability time to `MSPresent` with the unmarked or
GPRS form, following the MSC and SGSN reachability use in §12.4.3.
It rejects a time on memory recovery or an IMS indication. The wire
indicators do not authenticate the sender. The application checks the
configured peer and role before applying any state change.

## Results and errors

A responder can call `in.Respond(ctx, mapkit.ReadyForSMResult{})` to send
a ReturnResultLast containing just the Invoke ID. To include operation
66 and an empty MAP SEQUENCE, set `Parameter` to
`mapkit.Some(mapkit.ReadyForSMResultParam{})`. The result parameter can
also carry its own extension container. An End with no component while
the Invoke is pending yields `ErrMissingReply`.

For a MAP failure, call `in.ReturnError` with a `ReadyForSMError`.
The caller receives this typed reply with a nil Go error. TCAP failures,
timeouts and local failures use the [Go error path](tcap-failures.md).

| Code | Constant | Optional parameter |
| ---: | --- | --- |
| 1 | `UnknownSubscriberCode` | `Diagnostic` can carry `mapkit.Some(mapkit.IMSIUnknown)`, including its zero value |
| 21 | `FacilityNotSupported` | Extension container |
| 35 | `DataMissing` | Extension container |
| 36 | `UnexpectedDataValue` | `UnexpectedSubscriber` presence and extension container |

The [§12.4.3 service description](https://www.etsi.org/deliver/etsi_ts/129000_129099/129002/19.01.00_60/ts_129002v190100p.pdf#page=248) also lists
`systemFailure`. Mapkit follows the four errors in the
[§17.6.5 ASN.1 operation](https://www.etsi.org/deliver/etsi_ts/129000_129099/129002/19.01.00_60/ts_129002v190100p.pdf#page=370) and gomaja's
`ReadyForSMErrors`. Encoding or decoding `systemFailure` or the
delivery-report error `messageWaitingListFull` returns `ErrComponent`.
The [shared error codec](../codec/sm_error.go) checks codes per operation.
A missing error parameter, an empty one and a diagnostic of zero are
distinct. Unknown additions and unsupported location-specific facility
flags set `Extensions.Ignored`. Encoding partial values fails with
`ErrIgnoredFields`.

## Calling from mapsim

- Use `peer.ReadyForSM` for synchronous scenarios. Use
  `SubmitReadyForSM` for a single buffered outcome or
  `StartReadyForSM` for explicit caller Abort after acceptance.
- Register `Handlers{OnReadyForSM: handle}` on the HLR, or dispatch
  `*mapkit.ReadyForSMInbound` from `Node.Receive`. Inspect `in.Request()`
  and the peer in `in.Info()`. Make one terminal decision. An accepting
  `Continue` keeps the original deadline.
- Keep waiting flags, stored service centre numbers and alert selection
  in the application. For an alert, use a separate peer call with an
  application context that outlives the readiness handler. The example
  confines one waiting record to one worker. Multiple workers need
  synchronized application state.

Offline callers use `codec.ReadyForSMBegin.Marshal`,
`codec.ParseReadyForSMBegin`, `codec.ReadyForSMResponse.Marshal` and
`Envelope.ReadyForSMResponse`. Retain the original procedure, peer and
identifiers. Neither a bare success nor a ReturnError identifies the
operation. See [acceptance evidence](validation.md#readyforsm-checks)
and [benchmarks](benchmarks.md#readyforsm) for the tested scope.
