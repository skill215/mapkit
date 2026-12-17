<!--
SPDX-AI-Disclosure: ai-generated
SPDX-AI-Model: GPT-6
SPDX-AI-Provider: OpenAI
SPDX-AI-Scope: Single-ended SIGTRAN ownership, route checks, verified orientations and termination contract.
SPDX-AI-Date: 2026-12-17
-->

# Single-ended SIGTRAN links

**v0.2.0 · K6.1–K6.3** · [Examples](../sigtran_example_linux_test.go) · [Setup guide](usage.md#open-one-side-of-a-sigtran-association) · [L1–L4](validation.md#k61-single-ended-sigtran) · [T1–T3](validation.md#k62-both-sctp-orientations) · [R1–R6](validation.md#k63-routing-and-retirement)

The [public API](../sigtran_link_linux.go) requires v0.2.0 or later
on Linux with `-tags mapkit_sctp`. The v0.1.0 driver provides only the
[local pair](sigtran-testing.md#k43--linux-loopback).
K6.2 verifies both SCTP orientations with two instances of mapkit.
K6.3 verifies route rejection, retirement and isolation across five
dedicated links. Independent interoperability remains open.
A standalone application controls
one side of each association. It cannot inspect the other process's Node,
AS state, handlers or transaction table.

## Ownership

A Peer identifies a logical MAP destination in one Node.
An adjacent signaling gateway (SG) is part of the link configuration.

| Object | Owns | Boundary |
| --- | --- | --- |
| Node | Local ID, aliases, setup reservations, live peers, admission budgets, transactions, invokes, inbound queue and shutdown | Many independent links. MaxPending and MaxInbound remain Node-wide. |
| Peer | A logical alias bound to one immutable generation and capability set | Public handle for the existing six call families. A retired handle never selects a replacement. |
| Link | Configuration snapshot, local M3UA endpoint, setup, one listener or dial attempt, readiness, transport workers and shutdown | One association and one Peer per open. Owns the single DATA reader. |
| Association | SCTP connection and streams, identified locally by the adapter's association ID and epoch | Private to the Link. An epoch change retires the binding. |
| Route | One authorized direction of M3UA DATA and SCCP addressing | Two explicit values per binding. Validate Inbound and send through Outbound. |

The application resolves an approved target or validated route reference
to a Peer. The Peer ID and generation select exactly one route pair within
the Node. No caller supplies raw SCCP fields on a MAP request. Revalidate a
retained route reference against current authorization and generation before
use. A returned MSC address alone cannot authorize a transfer.

For example, G can reach H and M through the same adjacent SG on separate
associations. Both may use RC 1 and point codes 11 → 22, with distinct
called titles and SSNs 6 and 8. H can also serve G and V concurrently
over distinct associations with distinct aliases. Neither case needs a
second simultaneous path to the same local alias.

Keep one place between DATA validation and TCAP dispatch for a future
static route table. Today it can select exactly one binding. Reject
ambiguous profiles. Multiple DPCs, GTs, SSNs, routing contexts or calling
parties on one association, and redundant paths to one Peer, are deferred.
Lab limits on ports, association counts, shared AS scope and source
identities are **unknown**. If a gateway requires shared access, qualify
that topology separately before offering it.

## Public surface

These declarations belong to package `mapkit` under `linux && mapkit_sctp`.
The sketches omit method bodies and private fields. The loopback API
and default dependency graph are unchanged. The [native adapter](../sigtran_endpoint_linux.go)
keeps gomaja types private.

```go
type SIGTRANRole uint8
const (
    SIGTRANASP SIGTRANRole = iota + 1
    SIGTRANSGP
)

type SIGTRANMode uint8
const (
    SIGTRANDial SIGTRANMode = iota + 1
    SIGTRANListen
)

type SIGTRANConfig struct {
    PeerID       string
    Role         SIGTRANRole
    Mode         SIGTRANMode
    Local        netip.AddrPort
    Remote       netip.AddrPort
    Inbound      sigtran.Route
    Outbound     sigtran.Route
    Depth        int
    SetupTimeout time.Duration
    Capabilities PeerCapabilities
}

type SIGTRANLink struct { /* private */ }

func OpenSIGTRAN(ctx context.Context, n *Node, cfg SIGTRANConfig) (*SIGTRANLink, error)
func (l *SIGTRANLink) LocalAddr() (netip.AddrPort, bool)
func (l *SIGTRANLink) WaitReady(ctx context.Context) error
func (l *SIGTRANLink) Peer() (*Peer, error)
func (l *SIGTRANLink) Status() SIGTRANLinkStatus
func (l *SIGTRANLink) Withdraw(ctx context.Context) error
func (l *SIGTRANLink) Done() <-chan struct{}
func (l *SIGTRANLink) Err() error
func (l *SIGTRANLink) Close()
```

Open validates and reserves synchronously. Success returns a starting
handle. Listen publishes the bound address through LocalAddr before
waiting for the peer. The boolean indicates whether binding has occurred.
Keep the last bound address available after shutdown. An application may
wait for readiness in any order across several links. Peer returns a handle
only while ready. A following Start still performs normal admission checks.

```go
type SIGTRANBlock uint8
const (
    SIGTRANUnblocked SIGTRANBlock = iota
    SIGTRANBlockedSCTP
    SIGTRANBlockedAS
    SIGTRANBlockedDestination
    SIGTRANBlockedRoute
    SIGTRANClosed
)

type SIGTRANLinkStatus struct {
    Generation           uint64
    SCTPEstablished      bool
    ASActive             bool
    DestinationAvailable bool
    RouteBound           bool
    Ready                bool
    Retired              bool
    BlockedBy            SIGTRANBlock
    Notices              uint64
    RejectedRoutes       uint64
}
```

The [supervisor](../sigtran_lifecycle_linux.go) samples eligibility every
10 ms after connection and checks it again after a local DAVA. The DATA
workers check live eligibility on reads and writes. BlockedBy identifies
the first unmet local prerequisite. RouteBound
means that the verified association and epoch own both configured
routes. It carries no claim about any particular received frame.
Retain the first failure layer through shutdown, or closed for an explicit
close. Keep zero generation until attachment. Publish coherent value
snapshots without live driver calls. A terminal snapshot retains generation
and counters, clears readiness and live flags, and sets Retired. Status is
local evidence. A successful check cannot guarantee a future write.

## Static profile

- Require a non-empty, non-self alias unique among active and starting
  peers across all adapters. Reserve it through worker cleanup. A new
  open after Done creates a distinct generation even with identical values.
- Require an explicit role and mode, positive setup timeout, depth 1–65536,
  and concrete unicast IPv4 addresses for one local and one remote host.
  Local port zero requests an ephemeral bind. Require a nonzero remote
  port when dialing. On listen a zero remote port permits any source
  port on the specified IP. A nonzero port pins it. Check both
  ends of the actual socket. Reject extra source addresses.
- Use one static AS, Loadshare traffic mode with one member, and the
  existing national congestion profile without priorities, maximum level
  three. Bind the ASP inventory to one SG and SGP in the Link. Their
  internal names are independent of the logical MAP alias.
- Require one explicit routing context (RC) and the same AS scope in
  both directions. Network appearance is optional. Preserve absent
  versus present zero for each field. Reject missing RC, ranges and
  multiple scopes. Match the resolved AS **and** the on-wire scope.
- Validate each [route](sigtran.md#sccp-profile) separately. Use distinct
  14-bit OPC and DPC within each direction, NI 0–3, SI SCCP, and full
  called and calling addresses including routing indicator, SSN, optional
  point code and all GT attributes. No symmetry check or inferred swap.
  Reject an invalid address pair before opening. Compute the outward
  TCAP limit with `sigtran.MaxPayload` for that direction.
- Send class 0 UDT with return on error, MP and SLS zero. Use the driver's
  SLS mapping to a negotiated nonzero DATA stream. Require usable DATA
  streams both ways. Accept valid MP 0–3 and SLS 0–15. A correlation ID
  grants no routing authority. There is no fragmentation or retry.

## Establishment and readiness

The [pinned upstream](../go.mod) separates M3UA role and SCTP initiation.
The ASP initiates ASP Up and Active in **both** orientations. A dialing
SGP still serves the AS. The ASP supplies the provisioned PeerSGP on dial
or through the accepted association selector before inventory validation.
Validate the selected peer from the socket addresses before promoting it.
Use one accept attempt and retain ownership of its listener until shutdown.

| State | Allowed transition and action |
| --- | --- |
| Reserved | Under the Node lock reserve the alias and register a cancelable setup owner counted by Node.Close. Start work only after registration. |
| Establishing | Bind or dial, validate the transport peer, bind association ID and epoch, negotiate streams and activate the configured AS. No visible Peer yet. |
| Activating | Evaluate the role-specific destination test below. Prepare the immutable path and independent route pair. |
| Ready | Recheck cancellation, reservation and Node state under the lock. Install the generation, bounded queue, reader, writer and retirement owner before publication. Wake waiters. |
| Retiring | Block admissions and further writes. Detach only this generation, resolve its work, interrupt setup and I/O, and join outside protocol locks. |
| Retired | Complete cleanup, release the reservation, preserve terminal evidence and close Done exactly once. Reopen explicitly. |

Every live state may enter Retiring. There is no automatic transition
from Retiring back to Ready. Use a separate setup timer covering all
steps through Ready. Stop it at the ready transition. A stale timer must
never cancel a healthy link. The Open context covers the entire lifetime.
WaitReady's context limits only that caller's wait. MAP deadlines remain
independent of setup and the link lifetime.

**ASP.** Require SCTP established, current epoch, an active configured AS
binding and an explicit DAVA from the bound SGP for Outbound.DPC. Check
the authorized SG/AS partition, association, epoch, exact scope and single
point code. Empty, default, stale, restricted or ambiguous knowledge cannot
establish availability. DUNA or loss of required evidence after activation
retires the generation.

**SGP.** Require the authorized ASP active in the configured local AS.
The static service covers Inbound.DPC. Advertise it with scoped DAVA on
activation. A successful local report establishes the local service flag.
Do not wait for a reflected DAVA or inspect the ASP's state in memory.
Withdraw is an explicit ready SGP operation. Block new traffic, attempt
scoped DUNA while the association is still up and retire even on failure.
Bound the attempt by the caller, link cancellation and setup timeout.
Concurrent Close can interrupt it. Local report success conveys no remote
acknowledgement. Ordinary Close never waits for graceful withdrawal.
An already canceled withdrawal context leaves the ready link intact.
After withdrawal starts, cancellation or deadline expiry retires the
link and records the context error. A concurrent orderly Close interrupts
Withdraw with ErrClosed and keeps Err nil.

The pinned ReportDestinationAvailability call has no context argument.
The supervisor closes the endpoint before joining report work on expiry.
A timed-out report cannot publish readiness later. The
[setup and withdrawal tests](../sigtran_link_linux_test.go) force a late
return after the driver closes.

## Frame processing

1. Recheck link eligibility, socket binding, association ID, epoch, DATA
   stream, AS, wire scope and routing label before exposing TCAP bytes.
2. Parse the complete SCCP message. Match the independently configured
   inbound addresses. Count a matching UDTS as a notice and discard its
   payload. Drop malformed frames or wrong identities, even with a valid
   DTID. Count only frames visible to the adapter.
3. Deliver a verified UDT with its fixed path to the
   [transport worker](../transport.go). Check that the Peer is current
   before any transaction lookup. Apply existing DTID, Invoke, context,
   procedure, duplicate and capability checks. A wrong frame on a healthy
   association leaves other traffic intact. Actual epoch change retires it.
4. Pin each inbound handle and response to that exact generation and
   its authorized Outbound route. Reuse this binding for Continue, End,
   errors, Reject and Abort. Never select a path from untrusted bytes,
   a fresh alias lookup or the latest routing policy.
5. Check cached eligibility and payload size at local nonblocking
   submission. Recheck live eligibility in the writer before each send.
   Only the writer performs DATA I/O. A short write or uncertain failure
   retires the path. Preserve [BeginEnqueued](call-identity.md#submission-and-completion)
   and any committed terminal outcome. Never replay.

After admission, the first worker to observe a failed prerequisite
records the blocked layer before waiting for the Node lock. Both the
queue check and the final DATA check consult that record. A later
healthy observation cannot clear it. During this interval a Start may
still return a Call with `BeginEnqueued == false` and `ErrTransport`
on Done. An earlier enqueue keeps its original evidence. A write that
already passed its last check may have reached the wire.

## Errors and cleanup

| Situation | Observable contract |
| --- | --- |
| Invalid profile, duplicate alias, unsupported role or invalid withdrawal | ErrConfig. Reject static errors before allocating driver resources. |
| Closed Node or explicit close | ErrClosed for new admissions and interrupted setup. Repeated Close is safe. |
| Already canceled Open context or canceled waiter | Return the relevant context error. A canceled waiter leaves the Link running. |
| Peer requested during setup | ErrNotReady. No Peer is visible until activation. |
| Setup timer expires | ErrTimeout with the blocked layer in status. |
| Driver, address authorization, activation, report or readiness failure | ErrTransport. Preserve the first terminal cause. |
| Missing kernel SCTP registration or unavailable procfs | The asynchronous attempt ends with ErrTransport at SIGTRANBlockedSCTP. The adapter checks procfs before opening any socket. |
| Lifetime context ends | Record the context error on the Link. Disconnect unresolved work on an attached Peer with ErrTransport. |

WaitReady returns nil only when ready. On retirement it and Peer return
the terminal cause, or ErrClosed for an orderly close. Err returns nil
while running and after orderly close. Done signals that all owned work
has exited. Close on Link or Peer initiates the same idempotent stop and
joins it. Node.Close stops admissions and signals **all** starting and
attached links before waiting. Preserve the current shutdown semantics of
memory and loopback peers.

[Node.Close](../node.go) tracks reservations before attachment.
Memory, loopback and transport attachment check the same reservation
set under the Node lock, including the final post-setup check.
The supervisor owns cleanup throughout the lifetime. A failing worker
signals retirement and returns. It must never wait for its own join.
Under the Node lock use [generation retirement](../connection.go) to fail
pending calls, invalidate inbound handles and release dialogues waiting
for End. Completed Invokes stay completed. Remove stale queue entries
and stop owned timers. Run no handler, socket operation or join under
this lock. The private [transport](../internal/link/link.go) interrupts
its own I/O. Only the Link owner waits for mapkit workers.

The adapter passes the lifetime context to upstream Dial and Accept. At the pinned
go-m3ua revision, canceling the context alone cannot interrupt a blocked
Accept. Upstream Endpoint.Close explicitly closes tracked listeners
and partial associations. The supervisor then joins setup, monitoring,
reports, reader and writer before releasing the alias. Old close callbacks
refer only to their own link.
Other links, their queues and their outstanding transactions remain live.
The application joins its own handlers and decides whether to reconnect.
