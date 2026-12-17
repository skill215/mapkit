<!--
SPDX-AI-Disclosure: ai-generated
SPDX-AI-Model: GPT-6
SPDX-AI-Provider: OpenAI
SPDX-AI-Scope: K7.1 public component inspection, bounded discard counters and consumer guidance.
SPDX-AI-Date: 2026-12-17
-->

# Discard diagnostics

**K7.1 · Unreleased** · [Plan](roadmap/v0.2.0.md) · [Acceptance](roadmap/v0.2.0-acceptance.md#diagnostics) · [Tests](validation.md#k71-discard-diagnostics)

A negative test needs to distinguish unsupported component forms. A running
application needs bounded explanations for discarded traffic. Only
[Call.Done](call-identity.md#submission-and-completion) determines a call
outcome. No application should wait for a diagnostic before completing
an operation.

## Offline inspection

Use [codec.InspectComponents](../codec/inspection.go) to inspect one
complete TCAP message from an offline test or a verified UDT.

```go
type ComponentForm uint8
const (
    NoComponents ComponentForm = iota
    SingleComponent
    MultipleComponents
    PartialResult
)

func InspectComponents(data []byte) (ComponentForm, error)
```

The inspector uses [ParseEnvelope](../codec/envelope.go) once. A failed
parse returns the original error. Ignore the form on error. On success,
the classifier considers the **whole** component portion.

| Condition in order | Form |
| --- | --- |
| More than one component, even if one is partial | MultipleComponents |
| Exactly one ReturnResultNotLast | PartialResult |
| Exactly one other component | SingleComponent |
| No components | NoComponents |

When an Envelope is already available, use `env.Inspect()` to inspect
the parsed value without reading the bytes again.

```go
type EnvelopeInspection struct {
    Components           ComponentForm
    UnsupportedContext   bool
    UnsupportedOperation bool
    MissingArgument      bool
}

func (e Envelope) Inspect() EnvelopeInspection
```

Only Begin can set the three flags. The procedure table checks the
proposal and operation. All six supported Invokes require an argument.
MissingArgument detects an absent one. Inspection never decodes an
argument, authorizes a route or resolves a transaction. False flags
cannot prove that a typed decode will succeed. The existing decoder
errors retain direct equality, including `err == codec.ErrComponent`
for the [unsupported response fixtures](../codec/inspection_test.go).

## Accounting

Both builds expose [Peer snapshots](../diagnostics.go). Stats and
TransportStats retain their released layouts.

```go
type DiscardStats struct {
    Generation           uint64
    MalformedFrame       uint64
    UnsupportedContext   uint64
    UnsupportedOperation uint64
    MultipleComponents   uint64
    PartialResult        uint64
    DuplicateBegin       uint64
    InboundCapacity      uint64
    Other                uint64
}

func (p *Peer) DiscardStats() DiscardStats
```

Before identity validation, **RouteMismatch** belongs to the local
receiving port. Its generation identifies the observer only. Never
attribute such a frame to the expected remote Peer or an operation.

```go
type IngressStats struct {
    Generation     uint64
    RouteMismatch  uint64
    MalformedFrame uint64
}

func (p *Peer) IngressStats() IngressStats
```

In both Linux adapters, a matching UDTS increments Notices only.
Missing Protocol Data and invalid SCCP framing count as ingress
MalformedFrame. A mismatched association, epoch, scope, label or SCCP
party counts as RouteMismatch. Frames rejected upstream without a
mapkit observation cannot be counted. A
[dedicated Link](sigtran-endpoint.md#frame-processing) exposes the
same RouteMismatch total as `Status().RejectedRoutes`.

After verification, attribute a discarded frame to at most one reason
on the receiving Peer generation. Preserve the existing decision points
in [ingress](../ingress.go) and [inbound admission](../inbound.go).

| Decision | Reason |
| --- | --- |
| TCAP framing fails or a recognized Begin lacks its required Invoke argument | MalformedFrame |
| A valid envelope is refused for multiple components or a single partial result | MultipleComponents or PartialResult, in that order |
| A well-formed proposal names an unsupported application context or version | UnsupportedContext |
| The proposed context is supported but the local operation binding is unsupported | UnsupportedOperation |
| A Begin reuses an active remote transaction on that generation | DuplicateBegin, including when capacity is also full |
| A fresh valid Begin cannot acquire a Node inbound slot | InboundCapacity |
| A missing AARQ, linked Invoke, backward operation mismatch, ambiguous parameter failure or another profile, capability or state failure | Other |

Keep `Dropped` once per existing drop, even when a reason is also counted.
Keep `Unmatched` for existing transaction lookup failures. For example,
an unknown DTID resolved before typed decoding increments Unmatched only.
Never classify a legitimate MAP error, TCAP failure or a valid request
without an installed handler as an unsupported component. The existing
Serve policy for missing handlers still applies.

Derive the reason from the actual failing check. Reuse the
[procedure table](../codec/procedure.go) for Begin. Gateway v3 alone
cannot distinguish SRI-SM and ReportSM-DeliveryStatus. Resolve backward
traffic from the saved binding. Do not infer a reason from an error
string or guess a missing context. Check the fixed path before any TCAP
lookup. Recheck the current generation after decoding. An old worker
cannot update a replacement's counters.

A discard commits no AARE, peer OTID, result, deadline change, new
handle, cancellation, response or automatic retry. A later valid
response may still succeed. Ordinary timeout and disconnect arbitration
continue. Read consistent snapshots by value, including after close.
Use fixed storage per owner with saturating counters and no retained
frame, identifier map or unbounded history.

## Consumer guidance

Use a single sample for each display or metrics update. For example,
this function reports local route refusals and verified capacity drops
without storing subscriber data.

```go
func sample(p *mapkit.Peer) (generation, wrongRoute, atCapacity uint64) {
    port := p.IngressStats()
    verified := p.DiscardStats()
    return port.Generation, port.RouteMismatch, verified.InboundCapacity
}
```

Each call reads a consistent copy under the Node lock. Separate reads
can observe different instants. A Peer keeps its generation even after
Close. Start a new time series on reconnect. A saturated counter stays
at the maximum uint64 value. Retain the old handle if its last sample
matters. Counters contain no payloads, addresses, transaction IDs,
subscriber identifiers, error text or per-frame history.

For the mapsim [capacity case](roadmap/v0.2.0-acceptance.md#capacity-counterexample),
read InboundCapacity on the **receiver**. The caller can still report
BeginEnqueued and eventually ErrTimeout. Emit an invoke from Call.Info,
a decision only from actual application handling, and a completion from
the sole Done reader. Never infer a particular operation, invent a rule
match or change an HTTP receipt from a counter delta. Use the inspector
or a controlled single-input test for frame-specific assertions.

K7.1 ships counters only. The optional diagnostic stream has no current
consumer requirement. A future stream needs bounded nonblocking delivery
and explicit loss accounting, independent of any REST cursor.
