<!--
SPDX-AI-Disclosure: ai-generated
SPDX-AI-Model: GPT-6
SPDX-AI-Provider: OpenAI
SPDX-AI-Scope: K7.2 public identity, local enqueue evidence and concurrent consumer ordering for v0.2.0.
SPDX-AI-Date: 2026-12-17
-->

# Call identity and local submission

**K7.2 · Unreleased** · [Plan](roadmap/v0.2.0.md) · [Acceptance](roadmap/v0.2.0-acceptance.md#call-identity) · [Runnable example](../example_test.go)

The [development API](api-v0.2.0.md) adds Info to the Call returned
by all six Start methods. Applications using v0.1.0 can continue to
use Done, Accepted and Abort. Info requires the newer source tree.

## Public contract

Both builds expose the same declarations in package `mapkit`.
All existing Start, Submit and synchronous signatures are unchanged.

```go
type CallInfo struct {
    LocalID       string
    PeerID        string
    Generation    uint64
    TransactionID codec.TransactionID
    InvokeID      int8
    Procedure     Procedure
    BeginEnqueued bool
}

func (c *Call[R]) Info() CallInfo
```

Every successful Start returns a non-nil Call with a complete snapshot.
Info returns a comparable value by copy. Reads may run concurrently
with Done, cancellation, Close and reconnect. Changing a returned
copy has no effect on the Call. The values remain readable and unchanged
after completion and retirement. Reading the snapshot requires no
live peer lookup, protocol lock, callback or channel read.

| Field | Meaning |
| --- | --- |
| LocalID | Initiating Node's configured ID. |
| PeerID | Logical destination alias in the initiating Node. |
| Generation | Nonzero local peer generation at admission. Memory shares one generation between its two ports. A new connection gets a fresh generation. |
| TransactionID | Original local OTID as the exact octets in the encoded Begin. Preserve length and leading zeroes. Never substitute the peer OTID from Continue. |
| InvokeID | Original signed Invoke ID. The existing allocator sends 1. Preserve the signed representation in both directions. |
| Procedure | Original operation and application context from the transaction binding. |
| BeginEnqueued | True exactly when the first local `Send(Begin)` returned nil. Exclude this field from identity comparisons. |

The internal [CallOf](../internal/dialogue/table.go) carries the selected
profile, signed Invoke ID and OTID from admission. The encoder and tracker
use the same Invoke ID. [startCall](../node.go) combines those fields with
the immutable peer binding and the result of Send before returning. This
keeps Call comparable and avoids retaining the Begin buffer or querying
a transaction table that may already have released the entry. Keep raw
identifiers out of logs and REST events.

## Procedure binding

Use the existing [procedure bindings](../codec/procedure.go). Two relay
operations return the same `*ForwardSMCall`. The type alone cannot identify
the direction. On receipt the concrete inbound type supplies the check.

| Start method | Procedure | Inbound type |
| --- | --- | --- |
| StartSRISM | GatewayV3SRISM | `*SRISMInbound` |
| StartMTForwardSM | MTRelayV3 | `*MTForwardSMInbound` |
| StartMOForwardSM | MORelayV3 | `*MOForwardSMInbound` |
| StartAlertServiceCentre | AlertV2 | `*AlertServiceCentreInbound` |
| StartReportSMDeliveryStatus | GatewayV3ReportSMDeliveryStatus | `*ReportSMDeliveryStatusInbound` |
| StartReadyForSM | MWDManagementV3 | `*ReadyForSMInbound` |

## Submission and completion

| Observation | Call | BeginEnqueued | Consumer action |
| --- | --- | --- | --- |
| Start rejects configuration, arguments, capacity, a closed peer or an already canceled context before admission | None | No snapshot | Roll back reservations. No invoke event and no Done waiter. |
| Call created, local queue full or transport payload too large | Returned | False | No invoke event. Consume Done once, even if already buffered. |
| Begin copied to a local queue | Returned | True | Record one outbound invoke. No inference about a write or delivery. |
| Queued Begin then disconnect, remote capacity loss or expiry | Returned | True | Keep the invoke. Only record a decision actually observed. |

A local refusal and a later disconnect can both produce `ErrTransport`.
If Send fails, keep the existing SendFailed path. Never turn that
post-admission failure into a Start error or remove a buffered outcome.
Keep the existing arbitration between send failure, cancellation, expiry
and disconnect. The immutable bit records the send even if another event
wins the outcome race. Never infer it from Done, cumulative counters,
diagnostic events or the state of the connection. It covers only Begin.
A later partial Continue/End submission has its own transport accounting.

`Accepted()` observes the first valid backward Continue. A direct End can
finish the operation without closing Accepted. `Done()` delivers one
typed outcome and closes. A MAP ReturnError is a typed reply. A terminal
Continue can finish an Invoke while its dialogue waits for End under the
original Node budget. Track `Pending` and `Dialogues` separately.

## Concurrent memory registration

Run `go run ./examples/correlation` from the development checkout.
The [example](../examples/correlation/main.go) starts a receiver before
submitting three identical queries. A bounded inbox lets Receive finish
early while a single goroutine owns the index. That owner cancels one
call and processes the handles in reverse order. The batch is deliberately
small and fixed. The shared-lock design below also supports independent
submitters and receivers.

The lookup key belongs to one simulator lifetime. Store these values in
initiator order and compare Procedure separately.

```text
outbound   (LocalID, PeerID,  Generation, TransactionID, InvokeID)
inbound    (PeerID,  LocalID, Generation, TransactionID, InvokeID)
```

Swap only the inbound endpoint names. Never convert the OTID to an
integer. Keep the [shared generation](../memory.go) and the
[non-wrapping local allocator](../internal/dialogue/table.go).
Do not reuse a complete identity while a stale handle can surface.
The [generation allocator](../connection.go) reserves one value per
memory pair or transport port and two together for a loopback pair.
It returns ErrExhausted before wrapping through zero.
Node restarts require fresh links. Never compare generation numbers across
SIGTRAN processes.

Start may take local locks and encode a request. It never calls a handler
inline, waits for a handler, waits for queue space or performs blocking
transport I/O. The memory reader can deliver Begin **before Start
returns**. Receive releases protocol locks before returning a handle.
Serve runs callbacks outside those locks. This allows an application
to use one short lock for admission, rule replacement and lookup.

| Order | Owner | Required action |
| --- | --- | --- |
| 1 | Submitter, under application lock | Check idempotency, reserve capacity, capture immutable policy and revision, and start the absolute operation deadline. Call Start. Roll back on a pre-Call failure. |
| 2 | Submitter, still locked | Read Info and publish the operation and original receipt. For a true bit, register the live memory entry and record the invoke. Publish no entry on local refusal. |
| 3 | Submitter, unlocked | Arrange one Done reader for every returned Call and return the receipt without waiting for a decision. A buffered outcome is safe. |
| 4 | Receiver | Receive outside the lock. Under the same lock, resolve the reversed key and verify the procedure, request, expiry, generation and decision right. Select once from the saved revision and record the decision before replying. |
| 5 | Receiver, unlocked | Ignore stale or missing work without consulting newer rules. Ignore silence. For a local miss, Ignore and cancel only the paired local operation with a private cause. Schedule any reply on bounded workers. |
| 6 | Completion owner | Read Done outside the lock. Under the lock, remove only this operation's entry, stop delayed work, release capacity and publish the winning outcome once. Evict retained receipts and route references with the result. |

A completion can win before step 4. A receiver finding no live entry
must release the handle without inventing a decision. Guard the event
order per operation. Never wait for a timer, worker, outcome or shutdown
while holding the registry lock. Recheck cancellation and handle ownership
before a delayed reply. Release an unused live handle outside the lock.
Use Receive when work must outlive dispatch. A Serve callback must decide
before returning. See the [worker contract](architecture.md#worker-lifetime).

## Consumer boundary

For the mapsim M2 migration, HTTP 202 means the application committed
admission with a Call. The decision wait is **0 ms** on either transport.
An already failed returned Call can still have a queued receipt. Only
a successful local enqueue produces `invoke`. Generate `completed`
from the single actual outcome. Only a winning local unmatched cancellation
maps to a simulator abort. Calling inbound Abort would send a wire message.

Memory fixes the rule revision at application admission. An independent
wire receiver uses its own policy at first application dispatch and its
own inbound budget. It has no access to the caller's registry or HTTP
deadline. The application owns timers, idempotency and route validation.
There is no decision acknowledgement, extra inbound accessor, token,
deadline field, rejection subcode or write notification in this API.
See the [separate migration checks](roadmap/v0.2.0-acceptance.md#consumer-compatibility).

Run `go test -run '^ExampleCall_Info$' .` for a single concurrent
registration. The [public consumer tests](../call_info_test.go) cover
overlapping calls, policy replacement and stale handles. See the
[K7.2 validation record](validation.md#k72-call-identity) for the
boundary between those tests and application integration.
