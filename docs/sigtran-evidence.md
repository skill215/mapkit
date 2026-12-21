<!--
SPDX-AI-Disclosure: ai-generated
SPDX-AI-Model: GPT-6
SPDX-AI-Provider: OpenAI
SPDX-AI-Scope: K11 consumer attribution, rejection semantics and isolated verification.
SPDX-AI-Date: 2026-12-21
-->

# Binding identity and diagnostics

In v0.4.0 the original six permission slots remain unchanged.
Read [BindingInterop](sigtran-bindings.md#sharing-an-sri-route) on the
same association for the two lookup grants, sharing and lab MO.
A lab transmission has procedure `MORelayV3`. Save its mode separately.

**v0.3.0 · K11** · [Frozen API](roadmap/v0.3.0-acceptance.md#k11--attribution-and-evidence) · [Provisioning](sigtran-bindings.md) · [Consumer tests](../sigtran_evidence_linux_test.go)

On Linux with `-tags mapkit_sctp`, each association binding has
a local Peer generation. All bindings published together share one
association instance. Both numbers are process-local. Reopening the
same aliases creates new identities. Cross-process correlation uses
the observed routes, exact transaction ID octets and signed Invoke ID.

For [directional IPSP](sigtran-ipsp.md#explicit-data-rc-selection),
the inbound and outbound routes describe the exact DATA parameters.
An absent RC remains absent even when activation used RC 0. Keep
activation and reply policy in the provisioning record. The
[external test](../sigtran_ipsp_consumer_linux_test.go) compares the
same snapshots before and after the aliases are reused.

## Record the selected binding

After `WaitReady`, select the Peer and retain its binding alongside the
call metadata. This example owns the only outcome read.

```go
p, err := a.Peer("home")
if err != nil {
    return err
}
call, err := p.StartSRISM(ctx, request)
if err != nil {
    return err
}
info := call.Info()
binding, attributed := call.Binding()
outcome := <-call.Done()
```

On the other side, obtain the binding before handing off the request.

```go
in, err := node.Receive(ctx)
if err != nil {
    return err
}
info := in.Info()
binding, attributed := mapkit.BindingOf(in)
```

`BindingOutbound` and `BindingInbound` describe the original Begin on
this Node. `Inbound` and `Outbound` always describe the respective
local routes. A translated response uses the provisioned outbound leg.
`Procedure` distinguishes the two relay operations and the operations
sharing Gateway v3. A failed local handoff still has a binding when
Start returned a Call. Check `info.BeginEnqueued` and the [one-shot
outcome](call-identity.md) separately.

Both accessors return value copies that survive completion, Close and
alias reuse. Memory, `OpenSIGTRAN` and the original loopback adapter
return zero and false. There is no extra consumer of `Done`. Submit
and synchronous callers can retain the selected Peer and procedure.

## Sample a binding

`a.BindingStatus("home")` returns `ErrConfig` for an unknown ID.
A known ID reports its provisioning even during setup or after a
failed Open attempt that returned a handle. Instance and Generation
stay zero until publication. Permission index `p-1` corresponds to
procedure `p`. The limits include inherited Node defaults.

| Field | Observation |
| --- | --- |
| Eligible | Local readiness with no latched failure or lifetime cancellation. A write can still fail. |
| InboundBudget, OutboundBudget | TCAP bytes available in one UDT with that direction's actual SCCP addresses. |
| Queued, Depth | Frames awaiting the writer and total FIFO slots. A frame already taken by the writer is excluded. |
| InboundActive, MaxInbound | Admitted incoming requests including those awaiting Receive, and the binding limit. |
| Pending, Dialogues, MaxPending | Outstanding outgoing Invokes, all open outgoing dialogues and the limit on those dialogues. A terminal Continue can leave Pending at zero and Dialogues at one until End. |

After retirement, eligibility is false and live counts are zero.
Identity, paths, limits and final counters remain on the old handle.
Independent snapshots can observe different instants. Restrict metric
labels to configured aliases and fixed reason names. Keep titles,
subscriber identifiers, TIDs and payloads out of metrics.

## Read rejection counters

`a.Rejections()` counts unassigned frames. Missing protocol data
counts as Malformed. Otherwise the first failing check wins in this order.

1. **Endpoint** checks association ID and epoch.
2. **Stream** checks the nonzero DATA stream against the negotiated range.
3. **Scope** checks the AS and actual RC and NA, including presence.
4. **Label** checks SI, OPC, DPC, NI, MP and SLS.
5. **Malformed** covers SCCP decoding failure.
6. **Party** checks both complete SCCP addresses against the table.

`Status().RejectedRoutes` aggregates the route failures and excludes
malformed frames. Matching UDTS increments Notices only. Frames discarded
below the driver's DATA interface are outside this observation point.

`BindingStatus.Rejections` counts failures on the selected local binding.

| Reason | Decision |
| --- | --- |
| Procedure | Originate or Receive denied a supported operation. |
| Owner | A live transaction belongs to another generation or the response fails its bound identity check, including an incorrect Invoke. Charge the receiving binding. |
| Duplicate | A live remote OTID on that generation already belongs to a Begin or Continue. |
| Capacity | A binding or Node limit refused an inbound Begin or outgoing start. |
| Oversized | The selected output path cannot carry the encoded TCAP message. |
| Queue | The local output FIFO refused a submission. |

Each refusal in these categories adds one primary reason. Counters
saturate at `MaxUint64`. Legacy [discard and transport statistics](diagnostics.md)
may describe the same event. Do not sum the two views. An unknown DTID
increments Unmatched alone. Verified TCAP decoding failures remain in
DiscardStats. A valid MAP error, Ignore, timeout or disconnect does
not itself count as a rejection. The sender cannot distinguish a
remote capacity refusal from intentional silence by timeout alone.

## Verification

The local worktree is based on `ec238d9a9eb2bc7ed2e989298c62ea3d25ecb3c9`
with Go 1.27.5 linux/amd64 and unchanged [module versions](../go.mod).
Go source and test SHA-256 using the [K9 commands](sigtran-ipsp.md#reproduction-and-results)
is `a39c54110cab5dcf87ccae612c7ab8976dc8b355be4a20921e56def2b86ab14d`.
The [API inventory](api-v0.3.0.md) includes 11 new tagged declarations
and retains all 625 K10 declarations. The default build is unchanged.

| Gate | Local check |
| --- | --- |
| B1 | [External provisioning](../sigtran_shared_process_linux_test.go) verifies unknown IDs, setup, copied permissions, paths, capacities and fresh generations. [Controlled tests](../sigtran_shared_linux_test.go) cover generation exhaustion. |
| B2 | Two processes match 20 shared and dedicated records per profile. They check every original binding again after alias reuse. The [single-binding case](../sigtran_evidence_linux_test.go) exercises all six procedures in both directions. |
| B3 | The [wire peer](../sigtran_shared_wire_linux_test.go) produces one label, one malformed and two party failures. Six wrong-owner messages on another authorized path and one wrong Invoke count as Owner. A separate unknown DTID brings Unmatched to eight. One valid UDTS adds one notice. A valid reply still completes the original. |
| B4 | Two duplicate Begins, one capacity refusal and one procedure denial bring Dropped to eight including the four unassigned frames. Raw OTIDs and negative Invokes are checked on translated replies. |
| B5 | The wire test uses a request that fits one path exactly and exceeds the other by one byte. It holds the empty End to inspect the remaining dialogue. [Controlled writes](../sigtran_shared_lifecycle_linux_test.go) exercise queue pressure and cancellation. |
| B6 | Close, reopen and independent loss preserve old identities and drain live counts. [Controlled races](../sigtran_evidence_internal_linux_test.go) cover saturation, collision, single-binding legacy accounting and sampling during retirement. |

Run the offline commands linked above, including 100 shuffled socket-free
SIGTRAN rounds under the race detector. With the pinned versions cached,
the following compiles a second test executable from an external module
with no replacement. Use a new output file outside the repository.

```sh
export GOWORK=off GOTOOLCHAIN=local GOPROXY=off MAPKIT_SCTP_LOOPBACK=0
guestdir=$(mktemp -d)
python3 -B scripts/check_candidate.py --worktree --loopback-binary "$guestdir/consumer.test"
```

The script verifies the module bytes and runs current and unmodified
v0.1.0 through v0.3.0 clients against the same local candidate. Install
the resulting executable with its runtime libraries in the [isolated
Linux guest](validation.md#isolated-linux-evidence). Inside the guest only,
run the three external K11 cases with the following command.

```sh
MAPKIT_SCTP_LOOPBACK=1 GOMAXPROCS=2 GORACE='atexit_sleep_ms=0 halt_on_error=1' \
  /consumer.test -test.v -test.timeout=175s -test.run '^TestSIGTRANLoopbackShared'
```

The K11 run selected `^TestSIGTRANLoopback` on three clean guest boots
and required all 25 top-level cases on each boot with no skips or races.
[K12](srism-absent.md#verification) adds a 26th case. The external module and controlled peer still use the pinned
stack. See the later [mapsim checks](validation.md#v030-consumer-acceptance).
Independent HD interoperability and product acceptance remain open.
