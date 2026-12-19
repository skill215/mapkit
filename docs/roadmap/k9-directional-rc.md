<!--
SPDX-AI-Disclosure: ai-generated
SPDX-AI-Model: GPT-6
SPDX-AI-Provider: OpenAI
SPDX-AI-Scope: K9 directional DATA RC, isolated writer evidence and external API review.
SPDX-AI-Date: 2026-12-19
-->

# K9 directional DATA routing context

**Design decision · 2026-12-19 · v0.3.0.** Keep the
[frozen contract](v0.3.0-acceptance.md) and the original entry points
strict. Separate the static application server (AS) from the exact DATA
parameters on each route. The [internal HLR/CS adapter](../sigtran-ipsp.md#internal-hlr-and-cs-adapter)
uses this split with the existing typed writer. The [SMSC writer](../sigtran-ipsp.md#internal-smsc-adapter)
uses one synchronous `WriteSignal` owned by the association. It cannot
provide per-request cancellation. The [API review](#public-api-review)
led to [OpenIPSPWithDataRC](../sigtran-ipsp.md#explicit-data-rc-selection).
The original entry points stay strict. No field traffic is authorized
by these checks.

## What the pinned writer guarantees

The [Linux tests](../../sigtran_ipsp_writesignal_linux_test.go) use a
single active IPSP AS with RC 0 and NA 8. A separate SCTP socket checks
activation and then stops reading synthetic UDTs on stream 1. Every
test clears the fixture's write deadline first, fills the send buffer
until `EAGAIN` and then obtains a real deadline refusal with a 200 ms
budget. Buffer capacity and scheduler timings are not acceptance values.

| Test | Observed boundary |
| --- | --- |
| `sharedDeadline` | Without a write deadline, a full socket returned `EAGAIN`. A timed send returned `os.ErrDeadlineExceeded`. Both returned zero and `DataNotSent`. The expired deadline also refused typed DATA. |
| `sharedDeadline`, recovery | Canceling a contending `WriteDataContext` returned `context.Canceled` and `DataNotSent`. The raw call stayed pending. Moving the shared deadline into the past interrupted it with `DataNotSent`. Clearing it, draining the accepted frames in order and checking two fresh markers proved recovery without a leaked refusal. |
| `controlDeadline` | A peer heartbeat under the expired deadline forced a failed control response. The association ended with `os.ErrDeadlineExceeded`. |
| `cancelBehindControl` | With the deadline cleared, a blocked heartbeat response held the send gate. A typed contender timed out on its context. Raw DATA still waited. Canceling the lifetime passed to `Accept` interrupted the write and ended the association with `context.Canceled`. |
| `ownerCancel` and `localClose` | During a socket wait, owner cancellation and local `Close` interrupted the write. We saw `ESHUTDOWN` with `DataNotSent`. The terminal causes were `context.Canceled` and `ErrAssociationClosed` respectively. |
| `peerAbort` | Peer ABORT ended the association with `ErrSCTPNotAlive`. We observed `ECONNRESET` with **zero bytes and `DataSendIndeterminate`**. Local teardown can race the reset. An explicit whole-message refusal still retains its own classification. |

The interruption checks require the blocked writer to return within
two seconds, well ahead of the six-second socket guard where present.
They check the terminal cause and a subsequent `ErrNotEstablished`.
The first run exposed a separate wait. A two-second limit for the
return of `Close` expired after the writer had exited. The pinned SCTP
socket allows three seconds for graceful shutdown. The final test gives
`Close` five seconds to return, checks descriptors after cleanup and
keeps the shorter writer check. These are test bounds, not a service
latency guarantee. Upstream `Done` alone does not join local cleanup.

At the [current pins](../../go.mod), `go-m3ua@184d9ca3a994`
(`datatransfer.go`, `association.go` and `datawriteerror.go`) uses
`context.Background()` for raw DATA admission and submission. A zero
socket deadline selects a nonblocking SCTP application send. A control
writer can still hold the serialization gate. Its default control
timeout is five seconds. A socket write deadline changes behavior for
all writers. `go-sctp@2d7d4d9cb936` owns descriptor shutdown.

The [fault tests](../../sigtran_fault_linux_test.go) separately inject
both observed outcome classes at the current driver's submission
boundary, with and without cancellation of the first enqueued Begin.
Only the first OTID and Invoke reach submission. The queued successor
fails on retirement, both Calls complete exactly once and the Node
drains. The [SMSC tests](../../sigtran_smsc_linux_test.go) also exercise
the omitted-RC writer and its timer through the association scheduler.

## Provisioning contract

Directions are relative to the external mapkit endpoint, including
replies. Preserve `BindingConfig.Inbound.Scope` and
`BindingConfig.Outbound.Scope` as the sole descriptions of wire DATA.
The additional argument supplies only the activation RC. Linux callers
using `mapkit_sctp` can select this constructor.

```go
func OpenIPSPWithDataRC(ctx context.Context, n *Node, cfg AssociationConfig,
    activationRC Optional[uint32], profiles map[string]SRISMProfile) (*Association, error)
```

Require `AssociationIPSPSingle`, Loadshare and one static AS. Retain
the existing rules for SCTP mode, Up, Active and the optional K12
profile map. Nil profiles select the legacy SRI-SM reply policy.
Existing public structs, numeric constants and constructors stay
unchanged. No environment variable, peer discovery or traffic can
enable the option.

| Selection | Activation RC | Inbound DATA RC | Outbound DATA RC | DATA NA both ways | Writer |
| --- | --- | --- | --- | --- | --- |
| Strict, including zero-value option | From the two equal explicit RCs | Explicit R | Explicit R | Exact same optional NA | `WriteDataContext` |
| HLR/CS | Explicit 0 | Absent | Explicit 0 | Explicit 8 | `WriteDataContext` |
| SMSC | Explicit 0 | Absent | Absent | Explicit 8 | Internal `WriteSignal` |

An unset `activationRC` selects strict validation. If both routes are
strict and an activation value is supplied, require it to equal R.
R may be zero. In an omission row require the caller to supply
`Some(uint32(0))` explicitly. The zero value of `Optional[uint32]`
represents absence. Neither value matches the other. For HLR/CS, set
the two route scopes independently.

```go
in := sigtran.Scope{NetworkAppearance: mapkit.Some(uint32(8))}
out := in
out.RoutingContext = mapkit.Some(uint32(0))
```

For SMSC use `in` in both directions and keep the activation argument.
The [historical captures](relay-captures.md#data-and-address-profiles)
describe DATA. The management choice is a separately provisioned
hypothesis for each pair. The [HD check](../validation.md#independent-hd-management)
only established management on one pair.

Reject other combinations with `ErrConfig` before reservations, setup
or I/O. This includes an absent activation override with omitted DATA,
outbound-only omission, a different RC or NA in an omission row,
mixed profiles across bindings, and any contextless AS. Reject an
unimplemented row even if the pin can encode it. Keep the merged
SMS-FW trace, absent NA with omitted RC, MP 4 and noncanonical UDT
ordering [separate](relay-captures.md#isolated-differences).

## Driver contract

The [public constructor](../../sigtran_association_linux.go) checks
the IPSP role before delegating to the shared opener.
Outbound omission requires the exact SMSC row on every binding.

1. **Compile once.** Give the [binding compiler](../../sigtran_bindings_linux.go)
   a private value containing the AS key, inbound scope and outbound
   scope. Split scope validation from unchanged address, label, budget,
   permission and alias checks. Validate every binding against the same
   directional pair and label per direction. Copy before reserving any
   ID. Keep all legacy validators on the strict path. Store the exact
   wire routes in `BindingInfo` and `BindingStatus`, including after
   retirement. They must never report an invented RC.
2. **Activate by key.** Supply the compiled AS key to the
   [native endpoint](../../sigtran_endpoint_linux.go). This removes the
   dependency on outbound DATA for activation. Keep the management state machine, stream
   counts and readiness checks. In the two new rows provision RC 0 and
   NA 8 in the AS key. Test ASPAC/ACK with explicit RC 0 and no NA on
   stream 0. Preserve the [management limits](../sigtran-ipsp.md#wire-observations)
   of the pin. An active snapshot cannot attest to all peer TLVs.
3. **Admit by key and wire.** In [decode](../../sigtran_driver_linux.go)
   require the current association, epoch, valid DATA stream and the
   exact resolved `m.AS`. Independently match `m.Scope` to the inbound
   route. Absent RC requires a clear flag and zero entries. Present RC
   requires a set flag and exactly one matching value. Match NA presence
   and value exactly. Use a dedicated DATA comparison and leave SSNM
   matching unchanged. A scope failure delivered to mapkit increments
   the existing scope rejection once before label, SCCP, binding or
   TCAP lookup. The pin can reject a message earlier. Preserve label,
   party, notice, procedure, generation and dialogue-owner checks.
4. **Send once.** Reuse the [single writer](../../sigtran_dispatch_linux.go),
   path, outbound budget, canonical UDT and final live check. Select the
   configured outbound route for Begins, replies and subsequent frames.
   Preserve `WriteDataContext` with the driver lifetime for explicit RC.
   For omitted RC, construct one DATA with NA 8, nil RC and the same
   Protocol Data, including OPC, DPC, SCCP SI, NI, MP and SLS. No
   correlation ID or extra TLVs. Submit synchronously on the same AS.
   Compare the raw count with `MarshalLen()` of the entire DATA. Only
   full success converts to the UDT length expected by `writeFrame`.
   Never try the other writer or resend a remainder.

## Cancellation and retirement

- The Open context owns the link. A Call context owns its local outcome.
  Once enqueued, a frame may still be submitted after Call cancellation.
  Keep `BeginEnqueued` as local handoff evidence. A canceled wait or
  Call cannot cancel sibling bindings or reset a socket deadline.
- The [SMSC writer](../../sigtran_smsc_linux.go) keeps the socket write deadline clear
  throughout. Never set and restore it around a send. Never return from
  a timed select leaving a detached goroutine in `WriteSignal`. Use a
  single synchronous submitter with no Node lock across I/O.
- Bound a stalled raw submission at the **association** level.
  The writer uses a five-second watchdog matching the pinned
  `DefaultControlWriteTimeout`. This is independent of `SetupTimeout`
  and request timeouts. Arm it immediately before submission. Resolve
  expiry and completion once per attempt. On completion stop and join
  the timer callback before taking another frame. On expiry record
  transport failure for that generation, retire admission and signal
  the [lifetime owner](../../sigtran_lifecycle_linux.go) to cancel and
  close the endpoint. The callback must not wait for the writer. Join
  the actual writer even if the timeout won. A late success cannot
  revive the generation or settle a Call again.
- Preserve the first retirement cause. An orderly IPSP close retains
  its existing bounded Inactive/Down attempt. If a control write holds
  the send gate past that budget, the [SMSC endpoint](../../sigtran_endpoint_linux.go)
  also interrupts the association and joins the close callback. Failure
  bypasses orderly withdrawal. Interrupt outstanding I/O before joining the workers.
  Release aliases and close mapkit `Done` only after timers, workers
  and endpoint resources have been joined. The watchdog starts
  retirement. It cannot promise completion of SCTP shutdown within
  five seconds.
- A submission failure follows the existing link failure path with
  `ErrTransport` for pending work. Preserve a prior local cancellation.
  Classify the original `DataWriteError.Outcome` internally before
  mapping it. A known preflight rejection or `DataNotSent` means no
  submission. A partial count, uncertain failure after entry or
  `DataSendIndeterminate` leaves delivery unknown, even at zero bytes.
  Local acceptance gives no delivery receipt. Neither outcome allows
  automatic replay. A consumer requiring independent send cancellation
  would still need a context-aware upstream API that can express omitted RC.

## Adapter acceptance

| Check | Required result before enabling the row |
| --- | --- |
| Configuration | Run the [13 scope cases](../sigtran-ipsp.md#single-as-matrix) against both entry paths. Include a canceled valid Open, invalid later binding, mixed legs, mutation after Open and unknown K12 IDs. Invalid input produces no socket, alias or worker. Existing callers and the zero option stay strict. |
| Wire | Test each enabled pair with independent socket inspection in dial and listen modes. Match management, actual DATA TLVs, PPID, stream, label, parties and byte units. Repeat the [six controls](../sigtran-ipsp.md#refusal-controls), swapped presence bits, missing NA, wrong resolved AS, stale epoch and multiple bindings. No route fallback, lookup or completion on rejection. |
| Relay | On isolated synthetic peers exercise inbound MO and outbound MT with Invoke in Begin and independently provisioned return parties. A wrong-scope MO never reaches Receive. A wrong-scope End leaves MT pending. Only the exact reply completes its OTID and Invoke. Check rejection attribution and both immutable wire routes. |
| Lifetime | Repeat the pressure tests through the actual adapter. Force control contention, watchdog expiry, owner cancellation, normal close, peer ABORT and a late full or short result. Check first cause, one submission, one outcome, no queued successor, no replay, no timer affecting the next frame, worker and descriptor cleanup, fresh generation and safe alias reuse. |
| Public boundary | Review the additive declaration, consumer tests, generated inventory and [acceptance record](v0.3.0-acceptance.md) together. Keep the existing API defaults, module pins and mapsim dependency. Field authorization and isolation remain [separate gates](v0.3.0.md#next-decision-on-k9). |

## Public API review

**2026-12-19 · Accept with an IPSP-only guard.** Use the
[signature and three rows](#provisioning-contract) with the
[external acceptance criteria](v0.3.0-acceptance.md#external-acceptance-for-the-new-entry-point).
The two route scopes specify the wire contract once. Additional
omission flags could contradict those scopes. Adding fields to the
frozen structs would break positional literals. The final argument
reuses K12 selection by binding ID. It never selects a transport mode.

Check `cfg.Profile == AssociationIPSPSingle` **before** forwarding
to the shared opener, even if `activationRC` is unset. Direct forwarding
in a disposable build let an ASP configuration with strict routes and
an unset override reach `context.Canceled`. The new constructor must
return `ErrConfig` there. A blanket restriction inside the shared
opener would break ASP and SGP callers of the existing constructors.

Review the outbound scope independently. With activation 0, NA 8 and
omitted inbound RC, deleting the explicit outbound RC from HLR/CS
selects the valid SMSC row. A configuration loader must preserve field
presence and reject incomplete provisioning. The library cannot infer
the intended role from SCCP addresses or a successful handshake.

```go
// cfg already contains a complete IPSP configuration.
zero := mapkit.Some(uint32(0))
in := sigtran.Scope{NetworkAppearance: mapkit.Some(uint32(8))}
out := sigtran.Scope{NetworkAppearance: in.NetworkAppearance, RoutingContext: zero}
for i := range cfg.Bindings {
    cfg.Bindings[i].Inbound.Scope = in
    cfg.Bindings[i].Outbound.Scope = out
}
profiles := map[string]mapkit.SRISMProfile{"home": mapkit.SRISMRequireAbsentIMSI}
a, err := mapkit.OpenIPSPWithDataRC(ctx, node, cfg, zero, profiles)
```

This HLR/CS example selects the stronger policy only for `home`.
For SMSC use `out := in` and pass nil profiles for legacy SRI.
See [K12](../srism-absent.md#select-the-policy) for UNRI and support
at both ends. Preserve a copy of the original provisioning for audit.

### Pre-implementation review

The [strict external test](../../sigtran_ipsp_contract_linux_test.go)
and [opt-in test](../../sigtran_ipsp_optin_linux_test.go) now run
together. The earlier review used a temporary wrapper. A separate
client used a local file proxy, `GOWORK=off`, no replacement and a
fresh module cache. The worktree on `ec238d9` had Go source and test
SHA-256 `9d412d8024fc8e76a33a88534a62f94160ecf27ad8bbce5458163fcf5e4b49a7`
using the [Go file digest command](../sigtran-ipsp.md#reproduction-and-results).

| Probe | Result with Go 1.27.5 on Linux amd64 |
| --- | --- |
| Compiler export data | Default 586 declarations unchanged. Tagged additions 67 → 68 in the copy, with only `OpenIPSPWithDataRC` added. The [current inventory](../api-v0.3.0.md) includes that one addition. |
| Existing constructors | 16 inbound × 16 outbound scopes × three roles × three entry points gave 2,304 checks. Both association constructors admitted only equal scopes with explicit RC. `OpenSIGTRAN` also rejected role 3. |
| Guarded copy | The same pairs and roles × four activation choices gave 3,072 checks. Exactly 24 strict cases and two omissions reached cancellation. All others returned `ErrConfig`. Nil, empty, mixed and invalid K12 maps and invalid later bindings were checked separately. Both suites passed 100 race-enabled rounds. |
| Early setup failure | A separate 100-round external probe without registered SCTP reached the [procfs check](../../sigtran_endpoint_linux.go) before socket creation. Both omission rows retired with `ErrTransport` and zero instance. After input mutation, status retained the original routes and permissions. All three aliases could be reused after Done. |

The canceled tests check validation order. An early setup failure
cannot demonstrate active generations, K12 reply behavior or wire
delivery. Keep [internal results](../sigtran-ipsp.md#internal-smsc-adapter)
separate from external runtime acceptance.

**Peer selection matters.** A local HLR/CS endpoint sends explicit
RC 0 and receives omitted RC. Its test peer must receive explicit 0
and send omitted RC. This reverse row stays invalid in mapkit. Pairing
HLR/CS directly with SMSC would reject the HLR/CS reply at SMSC.
Use an independent socket peer with complementary scopes and separately
provisioned SCCP parties. Even two SMSC endpoints that agree on
omission require independent wire inspection.

### Implemented constructor

Use [the external test procedure](../sigtran-ipsp.md#external-consumer-verification)
with the unmodified candidate. The [application](../../sigtran_ipsp_consumer_linux_test.go)
imports the public package. Its [peer](../../sigtran_ipsp_partner_linux_test.go)
controls the socket in a separate process. No temporary API or test
injection is required.

## Reproduction

Follow the [isolated build procedure](../sigtran-ipsp.md#reproduce-the-matrix).
Use the unchanged module graph and run the fault test on the host.

```sh
GOWORK=off GOTOOLCHAIN=local GOPROXY=off MAPKIT_SCTP_LOOPBACK=0 \
  go test -mod=readonly -race -tags mapkit_sctp -count=100 \
  -run '^TestSIGTRANDataWriteOutcomes$' .

# Inside the isolated guest only
MAPKIT_SCTP_LOOPBACK=1 GOMAXPROCS=2 GORACE='atexit_sleep_ms=0 halt_on_error=1' \
  /mapkit.test -test.v -test.shuffle=on -test.timeout=200s \
  -test.run '^TestSIGTRAN(Loopback|DirectionalScopeConfig$)'
```

On 2026-12-19 the local worktree based on `ec238d9` had Go source
and test SHA-256
`f61929e0c7c5aa1987afc4688812015fdba4eb8df1c60719cf6749320c9b61d9`.
Go 1.27.5 linux/amd64 passed 100 rounds of the fault and strict
configuration checks. Three new QEMU 10.2.1 TCG boots used Linux
6.6.114.1, two vCPUs, 1536 MiB, loopback only and no host mounts.
The shuffle seeds were `1797655894765607040`, `1797655970736535310`
and `1797656048718476030`. Each passed 30 loopback groups and the
configuration group, including all six writer cases, 13 directional
cases and six refusal controls. Every boot observed the indeterminate
peer reset, no skips or race warnings and zero remaining associations.
