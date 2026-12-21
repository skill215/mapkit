<!--
SPDX-AI-Disclosure: ai-generated
SPDX-AI-Model: GPT-6
SPDX-AI-Provider: OpenAI
SPDX-AI-Scope: K2.2 upstream review, application contract, state transitions and wire limits.
SPDX-AI-Date: 2026-12-21
-->

# TCAP failures and application integration

## Calling mapkit from mapsim

The [executable example](../examples/failures/main.go) scripts five
synthetic responses on a memory link. Run `go run ./examples/failures`.
Its labels belong to the example. A mapsim integration can use the
same calls while keeping its REST schema, rule revisions, scenario
deadlines and result retention in the application.

1. Create one Node per logical endpoint. Keep Peer handles for the
   lifetime of each connection. Run bounded Serve workers or consume
   Receive handles with an application-owned worker pool.
2. Associate each admitted operation with its own typed outcome channel,
   such as `SubmitSRISM` or [`SubmitAlertServiceCentre`](alert-service-centre.md).
   Use an operation context that survives the HTTP submission request.
   A synchronous admission failure yields no channel. Read one outcome
   after admission. Keep idempotency keys outside the TCAP dialogue.
3. Snapshot the rule on receipt. Delays should observe the callback
   context or handle Done channel. The existing mapsim `sim/unmatched`
   label describes a local condition. It supplies no evidence of a wire
   Abort. Choose explicitly whether a rule sends one.
4. Record the caller's observed outcome separately from the responder's
   write status. Export only selected codes and labels. Avoid retaining
   frame bytes, digit strings and transaction IDs in ordinary events.

| Action on `*SRISMInbound` | Caller observes |
| --- | --- |
| `Respond(ctx, route)` | `SRISMResult` in Reply |
| `ReturnError(ctx, mapkit.UnknownSubscriber{})` | `UnknownSubscriber` in Reply |
| `Abort(ctx, mapkit.UserAbort{Reason: mapkit.UserResourceLimitation})` | `UserAbort` in Err |
| `Abort(ctx, mapkit.ProviderAbort{Source: mapkit.TransactionProvider, Cause: 4})` | `ProviderAbort` in Err, transaction resource limitation |
| `Abort(ctx, mapkit.DialogueRefusal{Diagnostic: 2, AlternativeVersion: 2})` | `DialogueRefusal` in Err with a Gateway v2 suggestion |
| `Reject(ctx, mapkit.Problem{Class: mapkit.InvokeProblem, Code: 1})` | `ComponentReject` in Err, unrecognized operation in End |
| `RejectInContinue(ctx, problem)` | The same failure in Continue followed by empty End |
| `Ignore()` | No further wire message. The caller's local deadline or cancellation applies. |

Validation and cancellation before commitment leave the handle available.
Refusal after `Continue` returns `ErrAlreadyContinued`. A committed write
failure consumes the handle and reports `ErrTransport`. Sending a failure
successfully returns nil to the handler.

### Classifying outcomes

The concrete errors are values. Use Go error chain matching so the
application can add local context without parsing error strings.

```go
var reject mapkit.ComponentReject
var refused mapkit.DialogueRefusal
var user mapkit.UserAbort
var provider mapkit.ProviderAbort
switch {
case errors.As(out.Err, &reject):
    // Read reject.Problem.Class and Code. Check HasInvokeID before InvokeID.
case errors.As(out.Err, &refused):
    // Report the offered version. Retrying requires a new application decision.
case errors.As(out.Err, &user):
    // Inspect Reason and Detail.
case errors.As(out.Err, &provider):
    // Interpret Cause according to Source.
case out.Err != nil:
    // Handle cancellation, ErrAborted, deadline, link or other local failures.
default:
    // Type-switch on out.Reply for the MAP outcome.
}
```

### Explicit caller abort

Use `StartSRISM` to control an outstanding invoke. The existing Submit
and synchronous APIs keep their signatures.

```go
call, err := peer.StartSRISM(operationCtx, request)
if err != nil {
    return err
}
var out mapkit.SRISMOutcome
select {
case out = <-call.Done():
case <-call.Accepted():
    err = call.Abort(controlCtx, mapkit.UserAbort{Reason: mapkit.UserSpecificReason})
    // Record the control result separately. ErrDecided means the invoke won.
    out = <-call.Done()
}
```

The first valid Continue closes Accepted, even when it carries a terminal
component. Always observe Done because a direct End or failure can bypass
Continue. Before acceptance, explicit Abort completes locally with
`ErrAborted`. After acceptance it sends user ABRT to the stored peer OTID
and publishes `ErrAborted` locally on successful submission. A failed
write produces `ErrTransport`. Canceling the original context alone never
emits a frame. Canceling the control context before commitment leaves the
invoke under its original context.

A remote Abort closes inbound Done, sets `in.Err()` and cancels the active
callback. Returning nil, the remote cause or the callback's
`context.Canceled` allows a live Serve worker to take the next request.
A separate application error still stops the worker.
For a disconnected peer or expired inbound request, return nil when
the callback has no independent error. Returning the callback context
error explicitly ends that worker. See [worker lifetime](architecture.md#worker-lifetime)
and [transport diagnostics](architecture.md#transport-lifetime).

## Lookup failures

For sendIMSI v2 only, select `Envelope.SendIMSIAbort()` after matching
the outbound transaction. This accepts an AARE refusal only for AC 26.2.
The [regression vector](../codec/lookup_test.go) parses as an envelope
but `Envelope.Abort`, `InspectSRISM` and `InspectSRISMWithProfile`
return `ErrDialogue` for that refusal, as in v0.3.0. A suggested
alternative version never initiates a new request.

At runtime the peer generation and exact DTID select the original
procedure. Completion rechecks ownership and dialogue state. Phase 1
SRI-SM accepts a transaction provider cause or bare Abort only.
Neither lookup accepts Continue. The typed inbound handles support
`Respond`, `ReturnError` and `Ignore`. The original operation table
below describes the broader Continue and Abort lifecycle.

## Correlation and state

The active peer, link generation and exact local DTID must match.
A Continue must also preserve the bound peer OTID and the
[acceptance sequence](architecture.md#invoke-and-dialogue-lifetimes).
Refusal uses a rejected AARE in Abort. Reject is a component in
Continue or End and can accompany an accepting AARE.

| State | Input | Outcome and resource ownership |
| --- | --- | --- |
| Opening | Valid refusal | Publish refusal and release the transaction |
| Accepted or awaiting End | Refusal | Drop it. Keep the prior binding and deadline. |
| Opening or accepted | User or provider Abort | Publish the cause and release the transaction |
| Opening or accepted | Matching Reject in End | Publish Reject and release the transaction |
| Opening or accepted | Matching Reject in Continue | Publish Reject, detach the caller and keep the slot until closure |
| Awaiting End | Empty End or valid Abort | Release the transaction without another outcome |
| Accepted inbound handle | Matching user or provider Abort | Release both indexes, stop the timer and notify the handler |

A present Reject ID must match the signed Invoke ID. NULL never aliases
integer zero. Under the single-invoke policy a NULL Reject reports failure
of the sole pending call on the matched transaction, preserving
`HasInvokeID == false`. Revisit this policy before supporting multiple
invokes. Admitted handlers always reflect the known ID. The standalone
codec can encode NULL.

The codec preserves general (0–2), invoke (0–7), return-result (0–2)
and return-error (0–4) problems. Only general and invoke problems can
reject the single outgoing Invoke here. Wrong IDs or directions, invalid
BER, repeated acceptance, partial results, unsupported operations, absent
required results and multiple components cannot commit a reply. This
profile drops unsupported frames and keeps the original deadline. It
never rejects a Reject. Automatic replies to malformed traffic and a
general multi-component state machine remain outside K2.2.

Duplicate Begins are suppressed while their peer generation and OTID
are active. Reuse after closure creates a fresh inbound handle. Old
handles retain their final state. There is no replay cache. The local
allocator never reuses a TID within a node.

## Upstream review and wire limits

The pinned [gomaja TCAP revision](https://github.com/gomaja/go-asn1-tcap/tree/e02d1a2d05fd)
supplies Abort, NewUserAbortDialogue, NewProviderAbortDialogue,
NewRejectDialogue, nullable Reject IDs and all four Problem alternatives.
Strict Parse enforces the AARE result, version and one-octet ID constraints.
Its named INTEGERs can exceed int64. The adapter checks conversion and
class-specific ranges before narrowing. No fork was needed.

[Q.773](https://www.itu.int/rec/T-REC-Q.773/en) defines the transaction
and component encodings. [Q.774](https://www.itu.int/rec/T-REC-Q.774/en)
§§3.2.1–3.2.3 and 3.3.4 cover confirmation, refusal and abnormal termination.
The service mapping follows
[TS 29.002 V19.1.0 §7.5](https://www.etsi.org/deliver/etsi_ts/129000_129099/129002/19.01.00_60/ts_129002v190100p.pdf#page=66).
The generated MAP dialogue adapter uses the common choices in
[V17.3.0 §17.4](https://www.etsi.org/deliver/etsi_ts/129000_129099/129002/17.03.00_60/ts_129002v170300p.pdf#page=350).

- Transaction P-Abort carries cause 0–4. Dialogue-provider ABRT has no
  MAP payload. In this AARQ profile a bare Abort reports provider failure
  with source `MissingDialogue`. Only the offline codec emits that form.
- User ABRT can omit user information or carry one MAP dialogue EXTERNAL
  with the expected OID and single ASN.1 value. MAP-UserAbortInfo preserves
  its choice and resource or cancellation detail. MAP-ProviderAbortInfo
  inside TC-user ABRT reports source `MAPProvider` and reason 0 or 1.
- Rejected AARE supports service-user diagnostics 0–2 and provider
  no-common-dialogue-portion (2). Only user diagnostic 2 can offer
  Gateway v1 or v2 instead of v3. No downgrade or retry occurs.
  For MT, MO, Alert and ReadyForSM, use the original context.
  An inbound handle
  supplies its own procedure when the caller leaves `Procedure` zero.
  A rejected Gateway AARE does not identify the Invoke opcode. The
  offline decoder leaves `Procedure` zero. The transaction owner
  restores `GatewayV3ReportSMDeliveryStatus` for reports and retains
  the historical zero value for SRI-SM.
  MAP-RefuseInfo can carry reason 0–2, including explicit zero.
  Extra EXTERNALs and the optional separate alternative context inside
  MAP-RefuseInfo remain unsupported.
- [MAP extension rules](srism-fields.md#standards-and-upstream-review)
  apply to these three MAP information sequences. The cause preserves
  the reason and omits extension data. Inspect omissions separately with
  `codec.InspectSRISM`.
- Diagnostics retain only bounded values. The 4096-byte input ceiling
  still applies. See the [evidence matrix](validation.md) for actual tests.
