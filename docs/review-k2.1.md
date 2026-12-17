<!--
SPDX-AI-Disclosure: ai-generated
SPDX-AI-Model: GPT-6
SPDX-AI-Provider: OpenAI
SPDX-AI-Scope: K0 and K1 review, K2.1 remedies and remaining design constraints.
SPDX-AI-Date: 2026-12-16
-->

# K0 and K1 review · 2026-12-16

The review covered the local sources, tests, fixtures, example, CI,
module graph and API documentation before implementing K2.1. The direct
example, ordinary tests and race suite passed on Go 1.27.5. The baseline
included untracked implementation files. The initial Git commit alone
does not reproduce that baseline.

## Findings addressed in K2.1

| Priority | Observation in the baseline | Change and regression evidence |
| --- | --- | --- |
| High | The table removed the transaction on any completion. Reusing this path for a result in Continue would lose the binding needed to process End. | [Dialogue table](../internal/dialogue/table.go) detaches the invoke and keeps the original timer and slot. [Wait-for-End tests](../continue_ingress_test.go) check capacity, late traffic, cancellation and bounded reclamation. |
| High | The direct parser required an AARE on every End. Using it after a valid Continue would discard an inherited-context result. | [Envelope](../codec/envelope.go) and [response decoder](../codec/response.go) separate message validity from state. [Fixed vectors](../codec/response_test.go) exercise both orders and preserve the stricter direct API. |
| High | Peer retirement removed both peer entries before joining readers. A concurrent node close could see an empty map and return while readers were still running. Stale ports could also keep queue contents reachable. | [Connection ownership](../memory.go) now tracks each generation through reader exit and releases the port queues. `TestCloseWaitsForRetiringReaders` holds a reader open after removal. |
| Medium | The memory adapter selected the SRI-SM parser by tag while holding the node lock. That coupled protocol dispatch to a transport and serialized decoding for unrelated peers. | [Ingress](../ingress.go) decodes before acquiring the lock, then verifies the live peer and generation. [Negative tests](../continue_ingress_test.go) cover old generations, conflicting TIDs and wrong phases. |
| Medium | Only initiators allocated local IDs. Assigning an independent counter to responders could alias a live local transaction. | Both roles share a non-wrapping allocator. [Table tests](../internal/dialogue/table_test.go) and [bidirectional exchanges](../continue_test.go) check exhaustion, generation isolation and simultaneous requests. |

## Public API and concurrency

Keep the synchronous wrapper, buffered one-shot completion, typed MAP
errors and explicit inbound decisions. They let applications use a fixed
worker pool, transfer a Receive handle or query another peer without
placing subscriber policy in mapkit. The original direct API and bytes
remain covered. The extra field in `Stats` affects users constructing
unkeyed literals. The meaning of `MaxPending` now includes the wait for
End, which matters when setting a small limit.

Connection changes lock both nodes in immutable ID order. The node may
acquire the dialogue table lock. Timer and cancellation callbacks in
the table never acquire a node lock. Response writers serialize per
handle, encode outside the node lock and recheck the deadline before
commitment. A successful write can still be followed by link loss.
[Closure and delivery semantics](architecture.md#invoke-and-dialogue-lifetimes)
describe the observable outcomes.

## Remaining work and constraints at K2.1

The [K2.2 failure guide](tcap-failures.md) and [K2.3 field guide](srism-fields.md)
supersede the first two items below.

- **K2.2.** Abort, refusal and Reject lack typed terminal paths. The
  current dispatcher drops unsupported frames and live invokes can
  expire. Define correlation for Reject without an Invoke ID and for
  partial or multiple components. Decide how to treat a replayed Begin
  after closure. Active-ID checks alone cannot detect that replay.
- **K2.3.** The strict circuit-switched subset rejects extra fields,
  including well-formed extensions. Apply the receive rules with
  explicit presence and size checks. Keep diagnostic output bounded.
- **K3.** The table still builds SRI-SM requests and publishes typed
  SRI-SM outcomes. Ingress and `Serve` also select a single procedure.
  Before adding a second procedure, store the selected operation and
  application context on the transaction. Decode replies against that
  binding and dispatch typed requests through the existing bounded
  queue. Review the public outcome alias to an internal type and the
  policy for missing handlers before freezing the API.
- **K4.** Link sends must remain bounded and nonblocking while a node
  lock is held. Network I/O belongs behind an adapter with independent
  readiness and teardown. Today `Peer.Close` knows the memory pair.
  Disconnect scans active work per peer and outbound Begin encoding
  still holds node and table locks. Measure contention at high fan-out
  before promising throughput or adding per-peer indexes.

The reviewed gomaja TCAP revision `e02d1a2d05fd` provides strict Parse,
Continue, End and accepting AARE construction. mapkit owns sequencing
and identity. No upstream patch or fork was needed. The
[validation matrix](validation.md) records the limits of this review.
