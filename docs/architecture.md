<!--
SPDX-AI-Disclosure: ai-generated
SPDX-AI-Model: GPT-6
SPDX-AI-Provider: OpenAI
SPDX-AI-Scope: Protocol and application ownership, API lifecycles and gateway routing boundaries.
SPDX-AI-Date: 2026-12-21
-->

# Architecture and API contract

v0.4.0 adds [two direct lookups](usage.md#opt-in-originator-lookups)
and an [experimental MO sender](forward-sm.md#lab-mo-without-imsi).
Permissions are per direction and peer generation. An originator lookup
during an MO has its own transaction, timer and decision.

v0.3.0 adds [IPSP Single Exchange](sigtran-ipsp.md) and
[static shared bindings](sigtran-bindings.md). Each binding has its own
[identity and diagnostics](sigtran-evidence.md) and shares the association
lifetime. [SRI-SM local 6](srism-absent.md) requires an explicit profile
on each participating link or binding.

v0.2.0 extends v0.1.0 with [call identity](call-identity.md),
[discard diagnostics](diagnostics.md) and [single-ended SIGTRAN links](sigtran-endpoint.md).
See the [validation record](validation.md#v020-source-candidate) for the scope of these checks.

## Ownership

mapkit is the protocol library. An application such as mapsim builds
logical roles using the same public Node and Peer API. Neither repository
needs a cross-repository workspace for its own build. Keep dependencies
one-way when adopting the library in an application.

| Concern | mapkit | Application |
| --- | --- | --- |
| Wire format | Typed MAP, TCAP and TPDU codecs, field presence, validation | Select arguments, test data and expected results |
| Dialogues | Allocate TIDs, scope Invoke IDs, enforce deadlines, correlate outcomes | Start operations and decide whether a new attempt is appropriate |
| Incoming requests | Preserve ingress identity and the original envelope, enforce one decision | Decide result, MAP error, delay or silence |
| Links | Resource limits, generation identity, readiness and transport failure | Provision approved peers, roles, routes and topology |
| Subscribers | Represent MSISDN, IMSI, address and routing fields | Own subscriber records, MSC assignment and gateway selection |
| Automation | Typed replies and resource counters | REST, JSON/YAML, idempotency keys, rule revisions, event history, assertions and redaction |

No HTTP server, subscriber store or rule engine belongs in this module.
The application can use one HLR, one MSC or several logical nodes in the
same process. An ID labels an endpoint without assigning a business role.
A successful SRI-SM reply makes no delivery or routing authorization decision.

## Package boundaries

| Package | Current responsibility |
| --- | --- |
| [mapkit](../node.go) | Public Node, Peer, synchronous queries, asynchronous outcomes, inbound decisions and worker loops |
| [Ingress](../ingress.go) | Classify decoded envelopes, check peer generation and route to the correct dialogue owner |
| [codec](../codec/srism.go) | SRI-SM, [ForwardSM](../codec/forward.go), [AlertServiceCentre](../codec/alert.go), [ReportSM-DeliveryStatus](../codec/report.go), [ReadyForSM](../codec/ready.go), TCAP adapters and [MAP relay fields](../codec/relay.go) |
| [sms](../sms/sms.go) | DELIVER and SUBMIT, alphabet validation, segmentation and immutable TPDU bytes |
| [sigtran](../sigtran/data.go) | Offline SCCP UDT and UDTS, M3UA DATA, exact scope and directional route checks |
| [Linux pair](../sigtran_linux.go) and [driver](../sigtran_driver_linux.go) | Optional kernel SCTP loopback, statically provisioned M3UA, destination status and per-generation ingress |
| [Single-ended link](../sigtran_link_linux.go), [lifecycle](../sigtran_lifecycle_linux.go) and [adapter](../sigtran_endpoint_linux.go) | Reserve one alias, authorize one socket and route pair, monitor role-local eligibility and join the generation |
| [internal/dialogue](../internal/dialogue/table.go) | Shared local TID allocation, outbound dialogues, pending invokes, deadlines and generation-scoped disconnect |
| [internal/link](../internal/link/link.go) | Peer identity, path metadata, TCAP payload ownership and the internal driver contract |
| [Local connection](../connection.go) and [transport](../transport.go) | Generation attachment, bounded submissions, worker shutdown and local retirement |
| [internal/link/memory](../internal/link/memory/pair.go) | Two bounded queues and copies of outbound bytes |

`codec` imports no runtime packages. Public callers can use either the
standalone adapter or the root package. The root aliases the SRI-SM,
ForwardSM, AlertServiceCentre, ReportSM-DeliveryStatus and ReadyForSM
types. The relay adapter depends on the [SMS API](sms.md).
The SMS package has no MAP or lifecycle dependency. Callers never need
to import generated ASN.1 or internal packages.
The Linux driver requires the `mapkit_sctp` build tag.

### Offline transport codecs

The [SIGTRAN package](sigtran.md) uses the existing `codec.Optional`
type for scalar presence. It accepts opaque payload bytes and imports
only the message layer of go-m3ua. The default runtime and MAP codecs
have no dependency on this package. `Route.ParseUDT` checks one explicitly
configured direction, including address metadata and scope. A UDTS
returns `ErrNotice` and no user payload. The inspection API exposes
returned bytes separately.

### Linux loopback

The [static ASP/SGP pair](sigtran-testing.md#k43--linux-loopback) uses
two gomaja endpoints and one kernel SCTP association. Each node owns a
local generation, reader and writer. Setup performs blocking work before
locking both nodes for a second admission check and atomic attachment.
Node locks protect only bounded submissions. An oversize submission
fails its own operation before enqueue. The driver checks the resolved AS,
wire scope, label, addresses and association epoch on received DATA.

Both drivers share a cancellation context and one endpoint cleanup path.
Loss of readiness ends this generation. Mapkit never replays queued data
on a replacement path. Pair shutdown joins both sides. Application
handlers and their goroutines remain the caller's responsibility.

Both endpoints can initiate [all six MAP procedures](validation.md#k44--procedure-matrix).
A MAP ReturnError completes its Invoke with a typed reply. Association
loss fails outstanding calls and invalidates open inbound handles with
`ErrTransport`. A fresh pair takes its capabilities from
`SIGTRANLoopbackConfig.Capabilities`, including the Release 19 report
list option.

### Single-ended Linux link

`OpenSIGTRAN` registers a shutdown callback under the Node lock before
starting setup. The alias stays reserved through the last worker exit.
Node.Close signals every reservation under that same lock before joining
any link. Memory and loopback attachment check the same set. A successful
setup installs the generation and both transport workers before waking
waiters. The Node keeps ownership during teardown even after the Peer
has left the active table.

The link supervisor can interrupt a blocked Accept or destination report
by closing its one gomaja endpoint. A separate worker establishes and
monitors eligibility. Its state transitions and protocol admission share
the Node lock. Socket operations and worker joins run outside it.
The reader and writer share the loopback driver's DATA checks and query
local eligibility on each transfer. Link status uses cached observations.
The first observed failure is recorded atomically for this generation.
The port consults that record before enqueueing. The writer checks it
again after encoding, so a healthy sample cannot reopen a failed path
while the other worker waits for the Node lock. A send already inside
the upstream driver may still reach the peer.
The SCTP dialer, M3UA role and MAP caller are independent choices.
The ASP starts M3UA activation in either orientation. The SGP advertises
the inbound destination. Each side may then initiate or respond to calls
on its own Peer. MT and MO retain their respective TPDU directions.
See the [link contract](sigtran-endpoint.md), [application guide](usage.md#open-one-side-of-a-sigtran-association),
[two-process evidence](validation.md#k62-both-sctp-orientations) and
[routing and retirement checks](validation.md#k63-routing-and-retirement).

## SRI-SM data and capabilities

The [field contract](srism-fields.md) describes the adapter's checks,
including supported optional values, extension containers and unknown
additions. The runtime passes comparable request and reply values.
`Optional[T]` preserves a present zero. NULL indicators use bools.

An outbound invoke retains the SMSF offer bit through completion.
The receiver checks dedicated SMSF fields on the correlated response
before committing a Continue or End. Invalid replies count as drops
and leave the deadline unchanged. The local responder checks its
owned request before reserving an ID or committing a reply. Applications
can correct the result and retry while the handle remains live.

A partial result still completes an invoke. The caller can inspect the
known fields and `RoutingForm()`. Only the application can establish
the route and authorize an MT step. See the [routing example](../examples/routing/main.go).

## One direct exchange

```mermaid
sequenceDiagram
    participant A as Calling application
    participant P as Peer on node A
    participant Q as Node B
    participant H as Application handler
    A->>P: SubmitSRISM
    P->>P: Reserve slot, TID and deadline
    P->>Q: Encoded Begin copied to bounded queue
    Q->>Q: Decode and admit by peer generation and TID
    Q->>H: Receive or OnSRISM
    alt Success or MAP error
        H->>Q: Respond or ReturnError
        Q->>P: Encoded End with original identity
        P->>A: One typed outcome
    else Explicit silence
        H->>Q: Ignore
        P->>A: Local deadline or cancellation
    end
```

### Nodes and peers

`NewNode(Config{ID: ...})` creates an endpoint. Use the returned pointer.
`ConnectMemory(a, b, depth)` returns the A-to-B and B-to-A peer handles.
A node can have several named peers. Each memory connection owns two readers,
two queues and one generation. Duplicate active peer IDs at a node fail.
Only explicitly connected peers can communicate. The application controls
the number of connections.

| Limit | Zero value | Scope |
| --- | --- | --- |
| `MaxPending` | 64 | Outbound dialogues per node, including those awaiting End, allowed range 1–65536 |
| `MaxInbound` | 64 | Queued and delivered, undecided handles per node, allowed range 1–65536 |
| `RequestTimeout` | 5 s | Absolute outbound budget from admission through End |
| `InboundTimeout` | 5 s | Starts at admission on the receiving node |
| `depth` | Invalid | Each outbound queue on a memory, loopback or single-ended link, range 1–65536 |

The timers are independent. A remote caller timing out does not cancel a
responder's work. The current profile uses one signed invoke ID per
dialogue. IDs on the wire remain octet strings, including leading zeroes.
The allocator starts at four-byte ID 1 and refuses to wrap. Replies must
match the original peer, generation, destination TID and invoke. Unknown
or late replies cannot complete another call.

### Invoke and dialogue lifetimes

Only the first backward message carries the accepting AARE. The adapter
checks the proposed context OID, protocol version, result and null service-user
diagnostic. An empty Continue confirms the dialogue without completing the
invoke. A later Continue or End inherits that context. The API accepts
one terminal component per invoke. The table below covers normal replies.
[TCAP failures](tcap-failures.md#correlation-and-state) add abort, refusal
and reject transitions, including a Reject before End.

| Outbound state | Valid backward input | Outcome | Next state |
| --- | --- | --- | --- |
| Opening | End with AARE and reply | Publish reply | Closed |
| Opening | Continue with AARE only | None | Accepted |
| Opening | Continue with AARE and reply | Publish reply | Awaiting End |
| Accepted | End with reply | Publish reply | Closed |
| Accepted | Continue with reply | Publish reply | Awaiting End |
| Opening or accepted | End without reply, with AARE only if opening | Publish `ErrMissingReply` | Closed |
| Awaiting End | Empty End | None | Closed |

The initiator indexes by local DTID and checks the peer generation.
The first Continue binds the peer OTID byte for byte. A subsequent
Continue must preserve it. End has no OTID. A local ID cannot name both
an outgoing transaction and an accepting responder. Each peer generation
can own a given remote ID only once across both directions. Different
peers may use identical octets. Missing or repeated acceptance, a new
context, wrong IDs, extra components and duplicate replies cannot advance
state. This profile also drops a second component-free Continue.

`Stats().Pending` counts outbound invokes still awaiting a reply.
`Stats().Dialogues` counts all outbound slots held against `MaxPending`.
Their difference is the number waiting solely for End. A terminal reply or Reject
in Continue closes the outcome channel and releases the caller's context.
The node retains the TIDs, peer generation and original absolute deadline.
No message renews it. Cancellation before completion terminates the call
locally. Cancellation after completion has no effect on closure. At the
deadline, on disconnect or on shutdown the node releases the remaining
state. A published outcome is final.

`Stats().Inbound` counts queued and delivered decision rights, including
accepted ones. The responder indexes a successful empty Continue by its
new local TID until the decision, deadline or link retirement. An early
empty End from that initiator also releases the handle with
`ErrMissingReply`. A remote Abort also releases the handle and cancels
its callback. Context cancellation alone emits no frame.
`Unmatched` counts unknown transactions and mismatched correlation at
the outbound table. `Dropped` includes invalid syntax, context or phase,
active duplicate Begins, ingress identity conflicts and refused admission.

Each drop updates a single [reason counter](diagnostics.md#accounting)
under the same Node lock. IngressStats belongs to the receiving port
before source verification. DiscardStats belongs to the verified Peer
generation. The codec checks structure outside the lock. Retirement
prevents a late worker from mutating either snapshot. Both counters
and the aggregate Dropped total saturate. Transaction mismatches keep
their separate Unmatched accounting.

After TCAP framing, ingress resolves a backward Continue or End by
peer, generation and exact DTID. An accepted responder can receive a
bare End. An outbound transaction carries a combined operation and
context profile through closure, even after publishing its outcome.
An unknown transaction counts as unmatched before MAP decoding.
For a match, the selected decoder runs outside both locks. Admission
rechecks generation and transaction identity because a deadline or
disconnect can win during decoding. [Procedure selection](../codec/procedure.go)
checks the context and opcode together for each Begin. Gateway v3 carries
SRI-SM (45) and delivery reports (47). A refusal or an unknownSubscriber
error can be identical on the wire. Only the transaction binding can
recover the operation. The table retains the SRI-SM SMSF offer, report
failed-list presence or MT retransmission limit with the
outstanding Invoke. A bare ReturnResultLast completes a relay or Alert
Invoke even without an opcode. Alert v2 requires this form for success.
An empty End leaves an unanswered Invoke with `ErrMissingReply`.
Reports and readiness notifications can also complete with a bare
result. A present result sequence must specify 47 for a Gateway v3
report or 66 for ReadyForSM under `MWDManagementV3`. The transaction
selects the error set even when two operations accept the same code.
Every profile uses the same TID allocator,
capacity, timers and completion path. A typed buffered channel receives
the outcome directly, without an extra goroutine per conversion.

### Delivery report capabilities

`ConnectMemoryWithCapabilities` copies a shared capability set into
both peers at attachment. `ConnectMemory` uses baseline fields.
The [Release 19 lists](report-sm-delivery-status.md#release-19-lists)
require an explicit capability for that generation. Only a request
with a failed list enables a registered list in its response. Both
inbound and outbound owners retain that single presence bit. Neither
owner performs a subscriber lookup or chooses retry candidates.

### Readiness and subsequent alerts

The [ReadyForSM profile](ready-for-sm.md) accepts an IMSI and one
reason. A single indicator selects unmarked, GPRS or IMS encoding.
Neither that indicator nor the IMSI selects an outbound route. The
application owns waiting records. If it chooses to alert a service centre,
it opens another dialogue using `Peer.AlertServiceCentre`. The first
dialogue's reply, deadline and capacity remain independent of the alert.

### Outbound calls

The [MT and MO methods](forward-sm.md), [AlertServiceCentre
methods](alert-service-centre.md), [delivery reports](report-sm-delivery-status.md)
and [readiness notifications](ready-for-sm.md) use the same lifecycle
as the SRI-SM methods below. The public `codec.Outcome` type underlies
`SRISMOutcome`, `ForwardSMOutcome`, `AlertServiceCentreOutcome`,
`ReportSMDeliveryStatusOutcome` and `ReadyForSMOutcome`.

- `StartSRISM(ctx, req)` exposes the same outcome via `call.Done()`
  plus an acceptance signal and explicit Abort. See
  [caller abort](tcap-failures.md#explicit-caller-abort).
- `call.Info()` preserves the original endpoint
  IDs, generation, OTID bytes, signed Invoke ID, procedure and the local
  Begin enqueue result. The transaction may finish before Start returns.
  [Publish a memory registration](call-identity.md#concurrent-memory-registration)
  under the same application lock used for inbound lookup.
- `SendRoutingInfoForSM(ctx, req)` waits on `SubmitSRISM(ctx, req)`.
  The context bounds the invoke. A canceled context before
  admission, an invalid argument, a closed link, lack of capacity or ID
  exhaustion can return a synchronous error.
- After admission the channel receives one `SRISMOutcome` and closes.
  The application can read it later. Successful results and
  `UnknownSubscriber` are values of `Reply` with `Err == nil`. Local
  failures use `Err`, including `ErrTimeout`, `ErrAborted`, `ErrTransport`
  and context errors. Remote TCAP failures also use Err and retain typed
  diagnostics. A full outbound memory queue fails the admitted send.
- A cancellation, transport error or timeout does not establish what the
  peer observed. The library never retries automatically.

### Incoming decisions and callback lifetime

`Node.Receive(ctx)` consumes an invoke from any peer. The context bounds
the wait. The returned `Inbound` has its own deadline and can be passed to
a bounded worker. Type-switch on `*mapkit.SRISMInbound`,
`*mapkit.MTForwardSMInbound`, `*mapkit.MOForwardSMInbound`,
`*mapkit.AlertServiceCentreInbound`, `*mapkit.ReportSMDeliveryStatusInbound`
or `*mapkit.ReadyForSMInbound`. `Info()` and
`Request()` return values. The private correlation envelope survives
changes to those copies. Handle copies share one decision right.

| Action | Local effect |
| --- | --- |
| `Continue(ctx)` | Send an accepting Continue without a component. Keep the handle live. A repeat returns `ErrAlreadyContinued`. |
| `Respond(ctx, result)` | Send ReturnResultLast in End, with AARE only for a direct reply |
| `Respond(ctx)` on an Alert handle | Acknowledge the Invoke in End with no result sequence |
| `ReturnError(ctx, reason)` | Send the operation's typed MAP error in End, with the same acceptance rule |
| `RespondInContinue(ctx, reply)` | Send a result or MAP error in Continue, accepting if necessary, then submit an empty End |
| `Abort(ctx, cause)` | Send a user or provider Abort, or refuse an unaccepted dialogue |
| `Reject(ctx, problem)` | Reflect the original Invoke ID in a Reject in End |
| `RejectInContinue(ctx, problem)` | Send the Reject in Continue and submit an empty End |
| `Ignore()` | Release the handle immediately and send nothing |
| Invalid parameters or canceled response context before commitment | Keep the live handle available for correction |
| Write failure after commitment | Consume the handle and report the transport error |
| Deadline or disconnect | Release queued or delivered work, close `Done()` and report the failure via `Err()` |

Both `RespondInContinue` and `RejectInContinue` use two queue writes. If only
the first succeeds, the responder sees `ErrTransport` and cannot retry
on that handle. The caller can already have a valid reply. Its remaining
wait for End is bounded as above. An Ignore after acceptance sends no
further frames.

Successful commitment gives the caller local send evidence only. Another
valid decision then returns `ErrDecided`. Active duplicate Begins on the
same peer generation and TID and excess inbound requests are discarded
and counted in `Stats().Dropped`. Their callers can time out. There is
no response replay cache or duplicate suppression after closure. A
reused peer OTID is admitted as fresh work, subject to capacity.

### Worker lifetime

`Node.Serve(ctx, handlers)` uses Receive. Register one or more of
`OnSRISM`, `OnMTForwardSM`, `OnMOForwardSM`, `OnAlertServiceCentre`,
`OnReportSMDeliveryStatus` and `OnReadyForSM`. A missing handler for
a supported Invoke sends an unrecognized-operation Reject. An empty
handler set returns `ErrConfig` before consumption. Each invocation
runs one worker outside protocol locks. A fixed number of Serve loops
provides bounded concurrency. Consumers compete for work. Prefer one
consumption strategy per node. A handler can synchronously query another
peer. Do not create a cycle of synchronous calls that requires the same
occupied worker to accept another invoke.

For mapsim, give each worker the service context. Pass the callback
context to a nested lookup. When a wait ends because the origin has
disconnected or its time budget has elapsed, return nil to let Serve
consume another request. Keep explicit application failures visible.

| Event | Worker behavior |
| --- | --- |
| Handle already retired before dispatch | Skip the callback. |
| Peer disconnect, inbound expiry or early peer End during a callback | Return nil to continue. The handle retains its terminal error. Expiry uses the absolute deadline even if its timer is still waiting for the lock. |
| Remote Abort | A live worker continues on nil, the corresponding cause or `context.Canceled`. |
| Explicit callback error outside the Abort exception | Stop with that error, even if it equals `in.Err()`. This includes returning `call.Err()` on disconnect or expiry. |
| Local submission failure | Stop with `ErrTransport` even if the callback discards the write error and returns nil. |
| Live request with no final decision | Stop with `ErrUndecided`. Continue alone leaves the decision open. |
| Service cancellation or node shutdown | A nil callback result cannot keep the loop running. Serve observes the parent context error or `ErrClosed`. |

For example, a handler waiting for an application-owned lookup can
select on the two completion signals. This fragment assumes that
`results` delivers one valid routing result and the producer honors
`call` cancellation.

```go
select {
case <-call.Done():
    return nil
case result := <-results:
    return in.Respond(call, result)
}
```

An unused handle is released without a synthesized reply. Inspect
the return value from each Serve loop and join workers on shutdown.
Use Receive directly to transfer decision ownership beyond a callback.

### Transaction ID exhaustion

The node shares a non-wrapping 32-bit allocator across outbound Begins
and first responder Continues on every peer. A fresh link generation on
the same node keeps that allocator. After `ErrExhausted`, quiesce new
traffic, finish or expire existing work, cancel application workers,
close the old node and join those workers. Create a new node and fresh
links before sending again. Retain no old handles for the new node.
The [allocator tests](../internal/dialogue/table_test.go) check the
last valid ID and rejection of stale replies on the replacement.

The separate process-wide 64-bit generation allocator also fails with
`ErrExhausted` before wraparound. Replacing a Node cannot reset that
allocator. The two local loopback generations are reserved atomically.

### Transport lifetime

`Peer.Close()` retires one generation. A memory pair locks its two
nodes in ID order and detaches both peers together. The internal
[transport](../transport.go) attaches one local peer. A successful
attachment gives mapkit ownership of the driver. The caller retains
ownership if admission fails. No driver types appear in the public API.

Each attached driver has one reader and one writer. A bounded FIFO
holds up to the configured depth in addition to the frame being written.
Queue admission copies the frame. Caller cancellation cannot recall an
accepted frame. A terminal Continue and its End occupy separate slots
in order. The second submission can fail after the first succeeds.
Local submission success provides no remote acknowledgement.

`Peer.TransportStats()` returns a snapshot under the node lock. Key
application metrics by peer ID and generation. The generation matches
`InboundInfo.Generation` on the same node. A retired handle retains its
snapshot. A replacement peer starts with fresh counters. See the
[reconnect example](../example_test.go).

| Field | Interpretation |
| --- | --- |
| `Oversized` | Submissions rejected before enqueue by the local payload budget. |
| `QueueFull` | Frames refused by a full local queue, including memory links. |
| `Partial` | A terminal Continue entered the queue but its empty End failed. This overlaps the counter for the failed End. |
| `Retired` | This peer generation has detached from the node. |
| `DriverFailed` | A transport worker initiated retirement. Explicit closure wins if it starts retirement first. |

These cumulative observations can include other concurrent calls. They
cannot establish delivery of an individual message. The application
owns retry policy. Existing `ErrTransport` comparisons remain valid.

The driver supplies the observed peer, route, association and epoch.
Path mismatches are dropped before TCAP decoding. The local generation
remains independent of those values. Ingress rechecks the current peer
under the node lock after decoding, so a late read cannot answer a new
call through a replacement connection.

Either worker can initiate retirement on a driver error. Under the
node lock, retirement removes the peer and releases its outstanding
work. A separate goroutine interrupts driver I/O, joins both workers
and drops the queue reference. The driver must unblock I/O on close.
The node lock is never held while waiting for the driver or workers.

`Node.Close()` stops admission, closes peers, wakes blocked Receive
calls and joins all generations, including ones already removed from
the peer map. The application cancels and joins its Serve loops and
owns callback errors and panics.

## IP-SM-GW boundary

For the direct-return scenario in
[TS 23.204 V19.1.0 §6.4](https://www.etsi.org/deliver/etsi_ts/123200_123299/123204/19.01.00_60/ts_123204v190100p.pdf#page=22),
an application selects a gateway for an initial SMS-GMSC query A. A
gateway lookup B for the same MSISDN needs the underlying IMSI and MSC
number. The application must identify an authorized gateway origin before
applying a subscriber forwarding rule. Never infer that relationship from
arrival order. The memory example uses trusted peer labels. On a
single-ended link, the application must authorize the configured alias,
generation and static route together. The adapter checks the socket and
SCCP addresses against that profile. It cannot establish the identity of
a subscriber or distinguish multiple origins behind one shared gateway.

The current handler runs after local admission. A nested outbound call
creates a new dialogue and makes the application responsible for the
answer to its caller. This supports an application proxy. The test
`TestHandlerCanQueryAnotherPeer` demonstrates that operation.

The [HSS example](../examples/hss/README.md) models the two dialogues
in one process. A uses a standalone Begin, an application-owned handoff
and a direct End callback. Only B enters the HSS `OnSRISM` callback.
The [tests](../examples/hss/main_test.go) also start B independently
to verify that forwarding does not depend on request order.

Transparent transfer requires an earlier decision, before terminating A.
A future adapter must preserve the original bytes, transaction identity
and return path, prevent a second local answer and verify the permitted
responder at the SMS-GMSC. A handoff at the HLR cannot establish that
the SMS-GMSC received the substituted result. The gateway owns the MT
Correlation ID returned in the IMSI field. Keep it separate from the
optional MAP correlation parameter, TCAP identifiers and test metadata.
The MAP node number and SCCP global title are independent fields.
General transparent transfer in the runtime remains unimplemented.
