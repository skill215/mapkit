<!--
SPDX-AI-Disclosure: ai-generated
SPDX-AI-Model: GPT-6
SPDX-AI-Provider: OpenAI
SPDX-AI-Scope: Gateway v3 delivery reports, release compatibility, API use and application boundaries.
SPDX-AI-Date: 2026-12-16
-->

# ReportSM-DeliveryStatus

An SMS-GMSC or external IP-SM-GW sends this confirmed MAP operation to
an HLR. The report describes an earlier delivery attempt. The MAP reply
describes what happened when the HLR processed the report. For example,
the HLR can accept an absent-subscriber report and return a stored MSISDN.

Run the [memory example](../examples/report/main.go) with
`go run ./examples/report`. It sends three synthetic reports. A rule in
the example gives one subscriber a full message waiting list. The library
does not infer a full list from the delivery outcome.

## Standards and upstream review

Use [TS 29.002 V19.1.0 §12.3](https://www.etsi.org/deliver/etsi_ts/129000_129099/129002/19.01.00_60/ts_129002v190100p.pdf#page=244) for the service and
[§12.3.3](https://www.etsi.org/deliver/etsi_ts/129000_129099/129002/19.01.00_60/ts_129002v190100p.pdf#page=245) for the conditional parameters. Compare
[V17.3.0 §12.3](https://www.etsi.org/deliver/etsi_ts/129000_129099/129002/17.03.00_60/ts_129002v170300p.pdf#page=244) for the compatibility baseline.

| Wire feature | Implementation |
| --- | --- |
| [Gateway v3 context OID](https://www.etsi.org/deliver/etsi_ts/129000_129099/129002/19.01.00_60/ts_129002v190100p.pdf#page=347) and [§17.6.5](https://www.etsi.org/deliver/etsi_ts/129000_129099/129002/19.01.00_60/ts_129002v190100p.pdf#page=370) | `0.4.0.0.1.0.20.3`, local operation 47. SRI-SM uses 45 under the same context. |
| [§17.7.6 V17.3.0](https://www.etsi.org/deliver/etsi_ts/129000_129099/129002/17.03.00_60/ts_129002v170300p.pdf#page=453) | Two addresses and a mandatory delivery outcome, optional fields through context tag 17 and an optional result |
| [§17.7.6 V19.1.0](https://www.etsi.org/deliver/etsi_ts/129000_129099/129002/19.01.00_60/ts_129002v190100p.pdf#page=453) | Failed serving nodes in request tag 18 and registered serving nodes in response tag 0 |
| [§17.6.6](https://www.etsi.org/deliver/etsi_ts/129000_129099/129002/19.01.00_60/ts_129002v190100p.pdf#page=377) and [§17.7.7](https://www.etsi.org/deliver/etsi_ts/129000_129099/129002/19.01.00_60/ts_129002v190100p.pdf#page=458) | Four local errors with optional parameter sequences |

The [pinned revisions](../go.mod) supply the operation and error codes
through `go-asn1-tcap/gsmmap`. The generated `go-asn1` GSM MAP package
supplies `ReportSMDeliveryStatusArg`, `ReportSMDeliveryStatusRes`, both
node address choices, the list and all four error parameters.
The generated Go types expose independent optional fields. The
[request adapter](../codec/report.go) checks their relationships, including
mutually exclusive indicators and diagnostic presence. The [response
adapter](../codec/report_response.go) distinguishes a missing parameter
from an empty SEQUENCE. The current upstream versions cover this subset
without a fork.

## Forming a report

Use `ReportSMDeliveryStatusRequest`. Supply the subscriber MSISDN and
service centre address as decimal ISDN numbers. The zero address type
selects international ISDN. For an unavailable MSISDN use `DummyMSISDN`
with the T4 IMSI or an IMS retry correlation ID containing SIP-URI-B
only. In that retry the IMSI field can also carry the HLR-ID.

`DeliveryOutcome` is mandatory. Its zero value is a real report.
Use the following values from [§7.6.8](https://www.etsi.org/deliver/etsi_ts/129000_129099/129002/19.01.00_60/ts_129002v190100p.pdf#page=105).

| Value | Constant | Meaning |
| ---: | --- | --- |
| 0 | `DeliveryMemoryCapacityExceeded` | The MS lacked storage |
| 1 | `DeliveryAbsentSubscriber` | The subscriber was absent |
| 2 | `DeliverySuccessfulTransfer` | Transfer succeeded after polling |

`Diagnostic` is optional for an absent subscriber. Use
`Some(uint8(0))` for an explicit zero. Additional outcomes carry their
own optional diagnostic in `Some(SMDeliveryStatus{...})`. A diagnostic
must accompany an absent-subscriber outcome in the same domain.

| Primary `Indicator` | Additional status field for this domain when another domain is primary |
| --- | --- |
| `NoNodeIndicator` | No additional field for the unmarked primary |
| `GPRSNode` | `AdditionalGPRS`, which requires `GPRSSupport` |
| `IMSNode` | `IPSMGW` |
| `SMSF3GPPNode` | `SMSF3GPP` |
| `SMSFNon3GPPNode` | `SMSFNon3GPP` |

Set `GPRSSupport` when the gateway handles combined delivery outcomes.
The adapter rejects multiple primary indicators, a duplicate primary
domain and orphan diagnostics. In this profile a success in any reported
domain rules out `SingleAttemptDelivery` and `FailedSMServingNodes`.
An application decides whether to record the service centre in message
waiting data. Unknown well-formed additions mark `Extensions.Ignored`.
Encoding such a partial value returns `ErrIgnoredFields`.

## Release 19 lists

`ConnectMemory` uses the baseline. For a pair known to support both new
fields, call `ConnectMemoryWithCapabilities` with
`PeerCapabilities{SMServingNodeLists: true}` as its fourth argument.
The setting is immutable for that connection. Reconnecting with
`ConnectMemory` restores the baseline. There is no negotiation of a
3GPP release in a Gateway v3 AARE.

For example, with a caller-owned `gateway` and `hlr` already running a
report handler, submit one unsuccessful delivery with a failed MSC number.

```go
peer, _, err := mapkit.ConnectMemoryWithCapabilities(gateway, hlr, 8,
    mapkit.PeerCapabilities{SMServingNodeLists: true})
if err != nil {
    return err
}
defer peer.Close()
failed, err := mapkit.NewSMServingNodeList(mapkit.SMServingNodeAddress{
    Number: mapkit.Some(mapkit.Address{Digits: "99900003"}),
})
if err != nil {
    return err
}
reply, err := peer.ReportSMDeliveryStatus(ctx, mapkit.ReportSMDeliveryStatusRequest{
    MSISDN: "99900001", ServiceCentreAddress: "99900002",
    DeliveryOutcome: mapkit.DeliveryAbsentSubscriber,
    FailedSMServingNodes: failed,
})
if err != nil {
    return err
}
if failure, ok := reply.(mapkit.ReportSMDeliveryStatusError); ok {
    return fmt.Errorf("HLR returned MAP error %d", failure.Code)
}
```

Use `NewSMServingNodeList` with one to five `SMServingNodeAddress` values.
Select exactly one of `Number` and `Diameter` per entry. The zero list
is absent. The [list adapter](../codec/report_nodes.go) copies entries
in order and `Addresses()` returns a fresh slice.

- An outbound failed list on a baseline connection returns `ErrParameter`
  before admission. An unexpected inbound list is dropped before dispatch.
- A registered list is permitted only when the **same report** included
  a failed list. The check applies in End and Continue in both directions.
  A local validation failure leaves the handle available for correction.
- Applications supply the failed addresses, select registered nodes
  where delivery was not attempted, apply home-network routing and
  disclosure restrictions, and decide whether to retry. The codec cannot
  establish node identity across aliases or determine routing policy.

## Calling from mapsim or another application

Register `Handlers.OnReportSMDeliveryStatus` and `OnSRISM` on the same
worker when serving both operations. For manual dispatch, type-switch the
result of `Node.Receive` to `*mapkit.ReportSMDeliveryStatusInbound`.
Read `in.Request()` and select the response from the application scenario.
There is no automatic SRI-SM lookup, MT transfer, alert or retry.

- `in.Respond(ctx, mapkit.ReportSMDeliveryStatusResult{})` sends a bare
  ReturnResultLast. `Parameter: mapkit.Some(mapkit.ReportSMDeliveryStatusResultParam{})`
  sends an explicit empty result. Use `StoredMSISDN` to return a different
  stored alert number after an unsuccessful delivery. The HLR owns that
  comparison.
- `in.ReturnError(ctx, mapkit.ReportSMDeliveryStatusError{Code: mapkit.MessageWaitingListFull})`
  sends local error 33. Other permitted codes are `UnknownSubscriberCode`
  (1), `DataMissing` (35) and `UnexpectedDataValue` (36). Only code 1
  accepts a subscriber diagnostic. Only code 36 accepts the unexpected
  subscriber flag. All four preserve absent and empty parameters.
- `in.Continue(ctx)` accepts a delayed decision. `RespondInContinue`
  sends the terminal reply and follows it with an empty End.
  [TCAP failure and cancellation rules](tcap-failures.md) still apply.

The caller chooses `Peer.ReportSMDeliveryStatus`,
`Peer.SubmitReportSMDeliveryStatus` or `Peer.StartReportSMDeliveryStatus`.
A MAP error arrives as a typed reply with a nil Go error. Local failures,
Abort, refusal and Reject arrive in the Go error channel.

## Offline framing and correlation

Use `codec.ReportSMDeliveryStatusBegin.Marshal` and
`codec.ParseReportSMDeliveryStatusBegin` for requests. For a response use
`codec.ReportSMDeliveryStatusResponse.Marshal`, `codec.ParseEnvelope`
and `Envelope.ReportSMDeliveryStatusResponse`. Offline tools can construct
either release's frames. The caller selects allowed fields and calls
`response.CheckServingNodes(request.FailedSMServingNodes.Present())`
to check request-dependent list presence.

The runtime selects the decoder using the transaction's peer, generation
and TID. It checks the Invoke ID and any explicit result opcode. A bare
result and a ReturnError can omit the opcode. Both Gateway operations
permit unknownSubscriber. A rejected AARE also contains no opcode, so
the offline refusal represents the Gateway context with a zero procedure.
The runtime recovers the report procedure from the transaction.

See the [acceptance cases](validation.md#reportsm-deliverystatus-checks)
and [benchmarks](benchmarks.md#reportsm-deliverystatus). Evidence covers
offline BER and the in-process link. Linux SIGTRAN loopback and a separate
peer implementation remain unverified.
