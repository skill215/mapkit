<!--
SPDX-AI-Disclosure: ai-generated
SPDX-AI-Model: GPT-6
SPDX-AI-Provider: OpenAI
SPDX-AI-Scope: K10 static binding configuration, admission, routing and verification.
SPDX-AI-Date: 2026-12-21
-->

# Static shared bindings

**v0.3.0 · K10** · [Configuration and two-process example](../sigtran_shared_process_linux_test.go) · [Public API](api-v0.4.0.md) · [B1–B6 contract](roadmap/v0.3.0.md#external-acceptance-matrix)

Use `OpenAssociation` on Linux with `-tags mapkit_sctp` to carry
multiple services over one ASP/SGP or [IPSP Single Exchange](sigtran-ipsp.md)
association. Use dedicated associations when a service must stay up
through the loss or closure of another. The v0.2.0 `OpenSIGTRAN`
constructor still binds a single Peer.

## Configure and select a service

The example's `services` function provisions the following perspective
on H. G uses the corresponding wire paths in the opposite directions.
G has title `99900001` and SSN 8. The AS uses RC 1, NA present zero,
NI 2, OPC 11 and DPC 22 towards H. H sends with OPC 22 and DPC 11.
Each binding has eight output slots and two concurrent operations per
direction. The Node has room for other services when one reaches two.

| H binding ID | Inbound called GT / SSN | Outbound calling GT / SSN | H may receive | H may originate |
| --- | --- | --- | --- | --- |
| home | 99900002 / 6 | 99900002 / 6 | SRI-SM | None |
| serving | 99900003 / 8 | 99900003 / 8 | MT-ForwardSM | MO-ForwardSM |
| alternate | 99900004 / 6 | 99900005 / 6 | SRI-SM | None |

1. Supply one to 256 `BindingConfig` entries, each with an ID unique
   across the Node, a LocalService and a RemotePeer. Service and remote
   aliases may recur. Give every binding a positive `Depth` with at most
   65536 slots in total. Validation precedes socket creation. Open copies
   the routes and permission lists and reserves all IDs together.
2. Configure both directions explicitly. Use one AS, explicit RC, exact
   optional NA and one fixed OPC, DPC and NI per direction. Give each
   inbound pair and each outbound pair a unique combination of calling
   and called SCCP addresses. An operation restriction cannot distinguish
   duplicate paths. A translated return leg is valid. With
   [OpenIPSPWithDataRC](sigtran-ipsp.md#explicit-data-rc-selection),
   all bindings share the same provisioned inbound and outbound DATA
   scopes. The activation RC remains explicit even when DATA omits it.
3. Set `Originate` and `Receive` independently. A nil list allows all six
   procedures subject to capabilities. An empty list denies those six.
   New grants are separate. A denied start returns `ErrConfig` and no Call. A denied
   inbound Begin never enters `Node.Receive`. Responses follow the
   admitting binding even when it cannot originate a new Begin.
4. After `a.WaitReady(ctx)`, G can call `a.Peer("home")` for SRI-SM
   and `a.Peer("serving")` for MT. On H, route inbound work using
   `in.Info().PeerID` and the concrete request type. The same serving Peer
   can start MO concurrently. See [Call ownership](call-identity.md).
5. Closing any Peer retires the entire association. Wait for `a.Done()`
   before reopening the same IDs. Obtain fresh handles. A failed write
   may have reached the peer. No binding is retried on another path.

## Sharing an SRI route

In v0.4.0 use `OpenIPSPWithInterop` with the same activation and
[DATA settings](sigtran-ipsp.md#explicit-data-rc-selection) as
`OpenIPSPWithDataRC`. This example assumes three provisioned bindings
in order, with independent exact inbound and outbound SCCP pairs.
`msc` originates MO and receives MT. `hlr7` receives sendIMSI v2.
`hlr8` receives both SRI versions on one route.

```go
msc, hlr7, hlr8 := &cfg.Bindings[0], &cfg.Bindings[1], &cfg.Bindings[2]
msc.Originate = []mapkit.Procedure{mapkit.MORelayV3}
msc.Receive = []mapkit.Procedure{mapkit.MTRelayV3}
hlr7.Originate, hlr7.Receive = []mapkit.Procedure{}, []mapkit.Procedure{}
hlr8.Originate = []mapkit.Procedure{}
hlr8.Receive = []mapkit.Procedure{mapkit.GatewayV3SRISM}
policies := map[string]mapkit.InteropPolicy{
    msc.ID:  {AllowLabMOWithoutIMSI: true}, // test sender only
    hlr7.ID: {Receive: mapkit.LookupAccess{SendIMSIv2: true}},
    hlr8.ID: {Receive: mapkit.LookupAccess{Phase1SRISM: true}, AllowSharedSRISM: true},
}
a, err := mapkit.OpenIPSPWithInterop(ctx, node, cfg, activationRC, nil, policies)
```

Use a single binding only if both complete SRI paths coincide. Explicitly
list Gateway v3 for each overlapping direction. Nil base permissions
cannot acknowledge sharing. A v3 Begin stripped of its Dialogue Portion
can be byte-identical to a valid phase 1 Begin. For strict isolation give
each version a distinct pair in both directions, use empty base lists
on the phase 1 path and omit `AllowSharedSRISM`. The flag is invalid
without overlap. Never infer a version from SSN or try another decoder
after a failure. Keep the v3 reply profile map separate.

Check the open error, wait for readiness and obtain the peer by ID.
Use `a.BindingInterop(id)` alongside `a.BindingStatus(id)`. Retain
`a` to read the same policy after `a.Done()`, even when another
association reuses the ID. An unknown ID returns `ErrConfig`.
[Executable IPSP tests](../sigtran_interop_linux_test.go) cover both
layouts, translated returns and ownership across reconnection.

## Dispatch and limits

One reader checks association, epoch, data stream, AS, scope and routing
label, then matches both decoded SCCP parties before parsing TCAP.
Each binding gets a distinct Peer generation. Live Begin and Continue
OTIDs share a duplicate domain within that generation, preserving every
octet. The same OTID can be active on another binding. Backward messages
must match the owning generation and local DTID before changing state.

One writer drains one frame per nonempty FIFO each round. Each binding's
outbound UDT budget accounts for its own address sizes. A full queue or
oversized Begin yields a Call with `BeginEnqueued` false and a transport
error. A successful handoff cannot establish remote acceptance.

`MaxInbound` and `MaxPending` default to the Node limits. Lower them to
bound one service. All bindings also consume the Node-wide limits.
A terminal Continue releases the Invoke while the dialogue still occupies
a slot through End or expiry. A pre-admission capacity refusal returns
`ErrCapacity` without a Call. Applications must also reserve worker
capacity for the other services. One stalled socket or a full Node can
affect every binding.

For a shared association, `a.Status().RejectedRoutes` counts unassigned
route failures. They also count towards Node drops. They are never
assigned to the first Peer. Matched traffic retains the existing
[diagnostics](diagnostics.md), including duplicate and inbound capacity
counts. Permission denials on inbound Begin use `DiscardStats.Other`.
See [K11 binding identity and rejection details](sigtran-evidence.md)
for per-call attribution and the additional counters.
The [mapsim consumer checks](validation.md#v030-consumer-acceptance)
exercise shared bindings in an isolated application.

## K10 verification

Local development on `ec238d9a9eb2bc7ed2e989298c62ea3d25ecb3c9`,
Go 1.27.5 linux/amd64, unchanged [module pins](../go.mod). Go source and
test digest `cc8d85e282bb12872accc8342aee0527a467f53134a33db771100ca89996430c`.
Use the [offline commands and isolated Linux procedure](sigtran-ipsp.md#reproduction-and-results).
The socket-free cases use controlled clocks, a blocked writer and the
adapter's real frame checks. Run the loopback tests only in a separate
SCTP kernel with no external interfaces.

| Case | Checks and local observations |
| --- | --- |
| B1 | [Provisioning](../sigtran_shared_linux_test.go) covers ambiguous tuples, alias conflicts, full-table generation exhaustion using a private allocator, all-or-nothing publication and mutation after Open. |
| B2 | [Two processes](../sigtran_shared_process_linux_test.go) hold two SRI calls, MT and MO, then finish in reverse order. Both processes match 20 records per profile including End, accepted and terminal Continue, loss, translated return after reopen and the dedicated control. Each process checks kernel association rows against its own socket inodes. |
| B3 | [Driver injection](../sigtran_shared_linux_test.go) changes 30 route fields or combinations and exercises wrong-owner backward forms. A [controlled wire peer](../sigtran_shared_wire_linux_test.go) sends two unauthorized addresses and a valid DTID on the other authorized service, then completes the original. |
| B4 | The wire peer reuses OTID `00 01` and Invoke −7 across HLRs. Same-binding replays fail even with a different Invoke. `01` with Invoke −128 remains distinct. [Controlled tests](../sigtran_shared_lifecycle_linux_test.go) also cross Begin and Continue OTIDs. |
| B5 | A full HLR quota leaves room for MSC. Controlled tests cover FIFO order, queue refusal, a one-byte path budget difference and quota release. Capacity refusal and deliberate Ignore both time out at the sender. Typed MAP errors arrive on the selected path. |
| B6 | Retire shared work during a blocked write, cancellation and concurrent Close. Hold cleanup while attempting to reuse both aliases. Reject stale callbacks and frames after explicit reopen. In the dedicated control one of two live associations survives, finishes MT and admits MO. |

The default and tagged race and vet suites passed, along with 100
shuffled socket-free SIGTRAN rounds. The K10 API had
625 declarations, including all 603 from v0.2.0. Three clean QEMU
boots on Linux 6.6.114.1 passed all 24 top-level loopback tests per
boot with race detection and no skips. The local file-proxy check
uses a synthetic module version with no replacement. It exercises
the current external tests and unmodified v0.1.0 and v0.2.0 clients.

The two application processes use the same library. The controlled
partner uses the pinned M3UA stack directly. Neither establishes
independent product interoperability or site acceptance.
