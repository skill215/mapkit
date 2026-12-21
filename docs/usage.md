<!--
SPDX-AI-Disclosure: ai-generated
SPDX-AI-Model: GPT-6
SPDX-AI-Provider: OpenAI
SPDX-AI-Scope: Go integration examples, MAP requests, standalone codecs and Linux SIGTRAN links.
SPDX-AI-Date: 2026-12-21
-->

# Using mapkit in a Go application

[Quick start](../README.md#quick-start) · [Operation index](../README.md#map-operations) · [API reference](https://pkg.go.dev/github.com/skill215/mapkit)

Start with the [single-file program](#send-and-answer-one-request) to
see a complete exchange. For a service that handles multiple requests,
use [Serve and typed callbacks](#api-and-lifecycle).

For [v0.4.0 lookups and lab MO](#opt-in-originator-lookups) use a
Receive loop. For existing transport and Gateway v3 capabilities see [IPSP and directional DATA](sigtran-ipsp.md),
[shared bindings](sigtran-bindings.md), [binding diagnostics](sigtran-evidence.md)
and [opt-in SRI-SM errors](srism-absent.md). The [upgrade notes](../CHANGELOG.md#v040)
list the unchanged defaults.

- **Calls** · [Asynchronous methods](#send-and-receive-map-requests) · [Errors and cancellation](#errors-and-cancellation) · [Limits and ownership](#limits-and-ownership)
- **Data** · [Fields and routes](#fields-and-routes) · [Standalone codec](#standalone-codec) · [SMS payloads](#prepare-an-sms-payload)
- **SIGTRAN** · [Offline encapsulation](#wrap-a-tcap-message-offline) · [Linux loopback](#try-sri-sm-over-linux-loopback) · [Single-ended link](#open-one-side-of-a-sigtran-association)

## Imports

Import `github.com/skill215/mapkit` for nodes, peers and typed operations.
Import `github.com/skill215/mapkit/codec` for standalone BER tools and
`github.com/skill215/mapkit/sms` for SMS transfer protocol data units.
Use `github.com/skill215/mapkit/sigtran` for the offline SCCP and M3UA codecs.
The public API hides generated ASN.1 types.

Use keyed struct literals. The API can change during v0 development.
Review the [changelog](../CHANGELOG.md) when updating.

## Send and answer one request

This program uses the asynchronous API so that one goroutine
can act as both endpoints. [The package example](../example_test.go) runs
the same exchange under `go test`. A long-running service can instead
run [a handler](../examples/srism/main.go) on a separate goroutine.

For the v0.4.0 tag, save the program as `main.go` in an empty directory
and run these commands there. To test a source checkout,
run `go test -run '^ExamplePeer_SubmitSRISM$' .` in the repository root.

```sh
export GOWORK=off GOTOOLCHAIN=local
go mod init example.org/mapkit-demo
go get github.com/skill215/mapkit@v0.4.0
go mod tidy
go run -mod=readonly .
```

```go
package main

import (
	"context"
	"fmt"
	"time"

	"github.com/skill215/mapkit"
)

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	client, err := mapkit.NewNode(mapkit.Config{ID: "gmsc"})
	if err != nil {
		panic(err)
	}
	defer client.Close()
	server, err := mapkit.NewNode(mapkit.Config{ID: "hlr"})
	if err != nil {
		panic(err)
	}
	defer server.Close()
	peer, _, err := mapkit.ConnectMemory(client, server, 8)
	if err != nil {
		panic(err)
	}

	done, err := peer.SubmitSRISM(ctx, mapkit.SRISMRequest{
		MSISDN: "99900001234", ServiceCentreAddress: "99900002",
	})
	if err != nil {
		panic(err)
	}
	// The request is in flight. This example handles it on the same goroutine.
	raw, err := server.Receive(ctx)
	if err != nil {
		panic(err)
	}
	in := raw.(*mapkit.SRISMInbound)
	err = in.Respond(ctx, mapkit.SRISMResult{
		IMSI: "001010000000042", NetworkNodeNumber: "99900003",
	})
	if err != nil {
		panic(err)
	}

	out := <-done
	if out.Err != nil {
		panic(out.Err)
	}
	switch out.Reply.(type) {
	case mapkit.SRISMResult:
		fmt.Println("routing result received")
	case mapkit.UnknownSubscriber:
		fmt.Println("unknown subscriber")
	}
}
```

This small program panics on setup or transport failure. In an application,
handle errors at admission and completion, and decide how to handle MAP
errors separately.

## Send and receive MAP requests

The [operation index](../README.md#map-operations) lists synchronous
methods and handlers. Use `Submit…` for a single result channel or
`Start…` to observe acceptance and request an explicit Abort.

| Procedure | Asynchronous | Explicit Abort |
| --- | --- | --- |
| SRI-SM | `SubmitSRISM` | `StartSRISM` |
| MT | `SubmitMTForwardSM` | `StartMTForwardSM` |
| MO | `SubmitMOForwardSM` | `StartMOForwardSM` |
| Alert | `SubmitAlertServiceCentre` | `StartAlertServiceCentre` |
| Delivery report | `SubmitReportSMDeliveryStatus` | `StartReportSMDeliveryStatus` |
| Readiness | `SubmitReadyForSM` | `StartReadyForSM` |

All six Start methods expose
[`call.Info()`](call-identity.md). Check the Start error first.
If a Call was returned, consume Done exactly once even when
`call.Info().BeginEnqueued` is false. A true value records local queue
admission. A later disconnect can still produce `ErrTransport`.
See the [concurrent memory example](../example_test.go) for matching
the original operation to an inbound request.

The commands below run from the repository root.

Run `go run ./examples/forward` for a complete bidirectional exchange.
Use one validated [TPDU](sms.md) per request. The application
chooses the destination, initiates any SRI-SM query and manages retries.

For MT, pass a DELIVER and a service centre originator. For MO, pass
a SUBMIT and a service centre destination. The [ForwardSM guide](forward-sm.md)
describes IMSI and LMSI handling, optional result parameters, error
codes and the distinction between MAP success and delivery status.

Run `go run ./examples/alert` to send a confirmed HLR notification.
The SMS-IWMSC handler calls `in.Respond(ctx)`. The caller receives an
`AlertServiceCentreResult` with no MAP parameter. The [AlertServiceCentre
guide](alert-service-centre.md) covers the SMS-GMSC event path,
alternative subscriber identities and v2 error parameters.

Run `go run ./examples/report` to report an earlier delivery attempt.
An HLR can acknowledge an unsuccessful delivery. Check the MAP reply
separately from `request.DeliveryOutcome`. The [delivery report guide](report-sm-delivery-status.md)
covers the shared Gateway context, optional fields and per-connection
opt-in for Release 19 serving-node lists.

Run `go run ./examples/ready` to notify an HLR by IMSI. Set
`AlertReason` to `mapkit.MSPresent` or `mapkit.MemoryAvailable`.
The `OnReadyForSM` handler can acknowledge with
`in.Respond(ctx, mapkit.ReadyForSMResult{})`. The application owns
the waiting list and decides whether to start a separate alert.
See the [ReadyForSM guide](ready-for-sm.md) for the GPRS and IMS
indicators, availability time and supported errors.

For manual dispatch, type-switch on `*mapkit.SRISMInbound`,
`*mapkit.MTForwardSMInbound`, `*mapkit.MOForwardSMInbound`,
`*mapkit.AlertServiceCentreInbound`, `*mapkit.ReportSMDeliveryStatusInbound`
or `*mapkit.ReadyForSMInbound`.
Serve requires at least one callback. A missing callback for a supported
request sends an unrecognized-operation Reject. Use the same handler set
on workers sharing a queue.

## Opt-in originator lookups

Run the [Memory examples](../interop_example_test.go) with
`go test -run '^Example(ConnectMemoryWithInterop|Peer_StartPhase1SRISM)$' .`
from a checkout. The second keeps MO in flight while answering a separate
phase 1 query. Reserve capacity to receive both directions. A worker
waiting for MO completion cannot answer that query.

Use `ConnectMemoryWithInterop` with a `MemoryEndpoint` per side or
[OpenIPSPWithInterop](sigtran-bindings.md#sharing-an-sri-route) with one
`InteropPolicy` per binding. Grant `Originate` at the caller and `Receive`
at the responder independently. A zero policy adds no rights. Existing
lists and the six status slots remain reserved for procedures 1–6.

| Grant | Peer method | Node.Receive type | Respond or ReturnError |
| --- | --- | --- | --- |
| `SendIMSIv2` | `StartSendIMSI` | `*SendIMSIInbound` | `SendIMSIResult` or `SendIMSIUnknownSubscriber` |
| `Phase1SRISM` | `StartPhase1SRISM` | `*Phase1SRISMInbound` | `Phase1SRISMResult` with MSC number or `Phase1SRISMUnknownSubscriber` |

Handle both types in your Receive loop. A competing Serve worker can
take the request and send a missing-handler Reject. Inspect the request
and its owner before deciding once. Use `Ignore` for intentional silence,
and watch the inbound `Done` and `Err` when scheduling delayed work.
Both profiles use direct End only. On a successful Start, consume
`call.Done()` once even if `BeginEnqueued` is false. Do not wait for
`Accepted`. Check `Err` before switching on the typed reply. Local 1
is a parameterless MAP error. [TCAP refusal](tcap-failures.md#lookup-failures)
and timeout arrive in `Err`.

For a [lab MO without IMSI](forward-sm.md#lab-mo-without-imsi), grant
MO origination and `AllowLabMOWithoutIMSI` on the transmitting endpoint.
Keep the fixture selection with the call. Both MO modes use `MORelayV3`.

## API and lifecycle

The handler and Continue options below apply to the six original procedures.

| Task | Public API | Contract |
| --- | --- | --- |
| Create endpoints | `NewNode`, `ConnectMemory` | Use distinct IDs. The first returned peer sends from the first node to the second. |
| Wait for a reply | Synchronous peer method | The responder must be able to run while the caller waits. |
| Submit without waiting | `Submit…` | After admission the buffered channel delivers one outcome and closes. |
| Control an invoke | `Start…` | Select on `Done()` as well as `Accepted()`. Direct End can skip acceptance notification. |
| Receive manually | `node.Receive` | The application owns the returned handle until one decision, expiry or disconnect. |
| Dispatch a handler | `node.Serve(ctx, mapkit.Handlers{OnSRISM: fn})` | One worker per loop. Receive and Serve consume the same queue. Returning nil with a live, undecided request stops the loop with `ErrUndecided`. |
| Inspect a connection | `peer.TransportStats()` | Check the generation, retirement and local submission counters even after Close. |
| Send a final answer | `in.Respond`, `in.ReturnError`, `in.Abort`, `in.Reject` | Handle copies share one decision. `in.Ignore()` releases the handle silently. |
| Continue first | `in.Continue` | Accept once, then make a final decision within the original deadline. |
| Finish an invoke in Continue | `in.RespondInContinue`, `in.RejectInContinue` | The library submits an empty End after the terminal component. |
| Shut down | `peer.Close`, `node.Close` | Cancel and join application-owned Serve and Receive loops. Node closure joins the link readers. |

### Errors and cancellation

- **Admission** can fail immediately, for example with `ErrParameter`,
  `ErrCapacity` or `ErrClosed`. Check the returned error before waiting.
- **MAP replies** include `SRISMResult`, `UnknownSubscriber`,
  `ForwardSMResult`, `ForwardSMError`, `AlertServiceCentreResult`,
  `AlertServiceCentreError`, `ReportSMDeliveryStatusResult`,
  `ReportSMDeliveryStatusError`, `ReadyForSMResult` and `ReadyForSMError`.
  The [K12 profile](srism-absent.md) adds `SRISMAbsentSubscriberSM` on
  explicitly enabled paths. They arrive with a nil Go error. Type-switch
  on the reply.
- **TCAP failures** appear as Go errors. Use `errors.As` for `UserAbort`,
  `ProviderAbort`, `DialogueRefusal` and `ComponentReject`.
- **Local failures** include `ErrTimeout`, `ErrTransport` and context
  errors. Use `errors.Is`. Context cancellation stays local. For an
  outstanding call, `call.Abort` can send a user Abort after acceptance.
  See [failure handling](tcap-failures.md).

Keep the service context separate from the callback context. In a
multi-peer server, return nil when a disconnect or inbound deadline
ends the callback's work. The same worker can then handle the next
request. Returning `call.Err()` for either event explicitly stops that
worker. Propagate independent application failures. See the
[worker contract](architecture.md#worker-lifetime) for cancellation,
remote Abort and failed writes.

### Limits and ownership

`MaxPending` and `MaxInbound` default to 64 per node. Request and inbound
timeouts each default to five seconds. A link requires an explicit queue
depth per direction. Limits and depth accept 1–65,536. Each TCAP message
is limited to 4,096 octets. The transaction ID allocator refuses to wrap.

`Stats().Pending` counts outstanding invokes. `Stats().Dialogues` also
counts completed invokes waiting for End. A Continue never extends the
original deadline. Monitor `Inbound`, `Dropped` and `Unmatched` for
undecided work and discarded traffic. See [architecture](architecture.md)
for overload, disconnect and shutdown behavior.

`peer.TransportStats()` separates oversized frames, queue pressure and
partial Continue/End submissions. Counters belong to a single generation
and restart on reconnect. A partial submission can already have delivered
the reply. Never infer that a retry is safe from `ErrTransport` alone.

Use [discard diagnostics](diagnostics.md)
to check why traffic was dropped. Inspect `peer.IngressStats()` for
unverified route and framing failures. Read `peer.DiscardStats()` on the
receiving side for verified traffic, including inbound capacity refusals.
Compare counters only for the same generation. Keep using `call.Done()`
for the outcome of each request. Use `codec.InspectComponents(data)` for
an offline frame or `env.Inspect()` for an already parsed Envelope.

Treat `ErrExhausted` as a node lifecycle event. New outbound dialogues
and first responder Continues share one 32-bit ID space. Stop new work,
drain outstanding decisions, close the node and attach a new node on
fresh links. Reconnecting the old node preserves its allocator.

### Fields and routes

Use `mapkit.Some(mapkit.SMSDeliver)` to send a present zero MTI.
Read an optional LMSI with `lmsi, present := result.LMSI.Get()`.
Address fields default to international ISDN. `NewAddressType` accepts
unshifted nature and numbering plan codes.

`result.RoutingForm()` distinguishes incomplete information, alternatives,
indications and a single unqualified number. A number alone cannot
establish an MSC. Applications own trusted peer bindings and routing rules.
The [field guide](srism-fields.md) covers SMSF offers, address
alternatives and extension handling.

## Standalone codec

Use `codec.SRISMBegin.Marshal` and `codec.ParseSRISMBegin` for a request.
`codec.SRISMEnd.Marshal` and `codec.ParseSRISMEnd` cover a direct accepting
End with a MAP reply. For a continued exchange, Reject or Abort, use
`codec.ParseEnvelope`, inspect `Kind()`, then call `SRISMResponse()` or
`Abort()` as appropriate. Standalone callers check transaction identity,
request capabilities and dialogue sequencing.

For MT and MO use `codec.ForwardSMBegin.Marshal` and
`codec.ParseForwardSMBegin`. Keep the decoded request's `Procedure()`
with the transaction. Pass it to `Envelope.ForwardSMResponse` when
decoding a backward frame. A successful response may omit the opcode.

For alerts use `codec.AlertServiceCentreBegin.Marshal`,
`codec.ParseAlertServiceCentreBegin` and `Envelope.AlertServiceCentreResponse`.
The acknowledgement contains only the Invoke ID. A component-free End
while a reply is outstanding yields `ErrMissingReply` in the runtime.

For reports use `codec.ReportSMDeliveryStatusBegin.Marshal`,
`codec.ParseReportSMDeliveryStatusBegin` and
`Envelope.ReportSMDeliveryStatusResponse`. Record the operation when
the transaction opens. A Gateway v3 refusal or an unknownSubscriber
error alone cannot distinguish a report from SRI-SM.

For readiness use `codec.ReadyForSMBegin.Marshal`,
`codec.ParseReadyForSMBegin` and `Envelope.ReadyForSMResponse`.
A bare ReturnResultLast and a result carrying an empty MAP SEQUENCE
are distinct. Use `result.Parameter.Present()` to tell them apart.

[The codec example](../codec/example_test.go) shows a round trip with an
explicit zero. The decoder preserves supported fields alongside
well-formed unknown additions. `codec.InspectSRISM` gives a bounded report
of omissions. Fresh encoding of partial SRI-SM parameters returns
`ErrIgnoredFields`. Keep raw frames and identity fields out of logs.

## Wrap a TCAP message offline

Run `go run ./examples/sigtran`. Use `sigtran.MaxPayload(called, calling)`
to check the single-message budget for the actual SCCP addresses. Put
the TCAP bytes in `sigtran.UDT.Payload`, then call `sigtran.Data.Marshal`.
On receipt, `route.ParseUDT` checks the provisioned direction and scope
before exposing user bytes. A returned message yields `sigtran.ErrNotice`.
Use `sigtran.ParseData` to inspect the cause. Keep returned bytes out of
MAP handler dispatch. The [wire profile](sigtran.md) lists the
supported address formats and limits.

## Try SRI-SM over Linux loopback

Use a dedicated Linux kernel with native SCTP already registered. Keep
hosts with incompatible SCTP stacks separate. The tagged example opens
ephemeral IPv4 ports on `127.0.0.1` and accepts no external address.

```sh
MAPKIT_SCTP_LOOPBACK=1 go run -tags mapkit_sctp ./examples/loopback
```

The [example](../examples/loopback/main_linux.go) calls
`ConnectSIGTRANLoopback`, checks the association, AS and destination,
then uses `Peer.SendRoutingInfoForSM` and `Handlers.OnSRISM`. The handler
sends Continue followed by a result in End. Keep the connection context
live until both sides finish. Call `Close` on the pair before reconnecting.
To check the [six-operation matrix](validation.md#k44--procedure-matrix)
on the same isolated kernel, run the following tests. Check verbose
output for skips if the kernel lacks SCTP.

```sh
MAPKIT_SCTP_LOOPBACK=1 go test -tags mapkit_sctp -race -v -count=1 \
  -run='^TestSIGTRANLoopback(Procedures|Overlap|ReportLists)$' -timeout=90s .
```

The suite checks direct End, accepting Continue followed by End and a
terminal Continue followed by an empty End. Each procedure runs from
both sides with a typed success and a representative MAP error. See the
[transport contract](sigtran-testing.md#k43--linux-loopback) for
route limits, link ownership and cleanup.

## Open one side of a SIGTRAN association

Build on Linux with `-tags mapkit_sctp`. Each association serves one
logical Peer. The library never reconnects or replays a request
automatically. Check the [single UDT limit](forward-sm.md#will-the-message-fit)
for each route before sending.
The [examples](../sigtran_example_linux_test.go) show an ASP dialing
an SGP and an SGP dialing a listening ASP. Choose the socket direction
separately from the M3UA role. Either process can issue a MAP call after
its Peer becomes ready.

| SCTP connection | G (ASP) | H (SGP) | MAP caller |
| --- | --- | --- | --- |
| G dials H | `SIGTRANDial` | `SIGTRANListen` | G or H |
| H dials G | `SIGTRANListen` | `SIGTRANDial` | G or H |

When switching which side dials, change `Mode` and the socket addresses.
Keep `Role`, the configured inbound and outbound routes, and MT or MO
TPDU direction unchanged. On listen, a zero remote port permits any
source port on the specified IP. On dial, set the remote port to the
listener's actual port. The [two-process test](../sigtran_process_linux_test.go)
uses an ephemeral listener and asymmetric routes. Run the short SRI-SM
test or the full [orientation matrix](validation.md#k62-both-sctp-orientations)
only on an isolated Linux kernel with native SCTP already registered.
Check the verbose output for a pass without skips.

```sh
MAPKIT_SCTP_LOOPBACK=1 go test -tags mapkit_sctp -race -v -count=1 \
  -run='^TestSIGTRANLoopbackEndpointProcesses$' -timeout=90s .
MAPKIT_SCTP_LOOPBACK=1 go test -tags mapkit_sctp -race -v -count=1 \
  -run='^TestSIGTRANLoopbackOrientations$' -timeout=240s .
```

For a simulator such as mapsim, keep the Node and its links in the
service lifecycle. The following sequence allows independent setup of
several destinations.

1. Assign a unique local `PeerID` to each dedicated link. Configure
   both wire directions, including SCCP parties, and use the same AS
   scope in each, including one explicit routing context. Supply the
   adjacent socket identity separately. The
   SGP advertises its inbound DPC. The ASP starts activation and requires
   a matching DAVA for its outbound DPC.
2. Call `OpenSIGTRAN(serviceCtx, node, cfg)` for each link before
   waiting. A successful open reserves the alias. For a listener,
   `LocalAddr()` exposes the bound port before acceptance. Use a shorter
   context for `WaitReady` if the application needs a separate wait
   budget. Canceling the service context retires the whole link.
3. Use `link.Peer()` after readiness. Route a request through that Peer
   and retain `call.Info()` for local correlation. Read `call.Done()`
   even when `BeginEnqueued` is false. On the responder, use
   `Node.Receive` or `Handlers.OnSRISM`. Respond on the original
   handle. A separate onward query starts its own dialogue.
4. Within one process, use the local alias and generation to scope
   observations. Independent processes allocate generations separately.
   Their shared wire evidence is the original OTID, Invoke ID, direction
   and operation. An application that needs cross-process tracing owns
   that correlation and its retention policy.
5. Inspect `Status().BlockedBy` and `Err()` on failure. Keep connection
   setup errors separate from typed MAP errors. Use `Withdraw(ctx)` on a
   ready SGP to attempt DUNA and retire, or `Close()` to interrupt
   immediately. Wait for `Done()` before reusing the alias. Open a fresh
   link explicitly and obtain a new Peer. Set `Capabilities` from the
   new binding's agreed profile. A reconnect with baseline capabilities
   rejects Release 19 serving-node lists. Never replay an uncertain send
   based on a counter or readiness snapshot.

The [five-role test](../sigtran_topology_linux_test.go) uses one Node
per role. G sends SRI-SM to H. Before starting MT-ForwardSM, G checks
the returned IMSI and serving number against a separate application
grant for M, including expiry, authorization and the local GM generation.
Keep the approved Peer with the reference. Invalidate the reference on
retirement and repeat authorization on a new generation. A stale handle
cannot select the replacement. Leave GH running if only GM fails.

See the [link contract](sigtran-endpoint.md) for failure handling,
address checks and [validation limits](validation.md#k63-routing-and-retirement).

## Prepare an SMS payload

Use an explicit direction and address type. This example prepares a
SUBMIT and wraps its first TPDU in SM-RP-UI. It performs no network I/O.

```go
fields := sms.Fields{
	Direction: sms.MO,
	Address:   sms.Address{TOA: 0x91, Value: "99900003"},
	Reference: 7,
	DCS:       sms.GSM7,
}
parts, err := fields.EncodeText("hello")
if err != nil {
	return err
}
ui, err := codec.NewSMRPUI(parts[0].Bytes())
if err != nil {
	return err
}
tpdu, err := ui.TPDU(sms.MO)
if err != nil {
	return err
}
segment, err := tpdu.Decode()
if err != nil {
	return err
}
fmt.Println(segment.Direction == sms.MO && segment.Text == "hello")
```

For binary user data use `EncodeBinary` and an 8-bit DCS. For an existing
TPDU use `sms.Parse(direction, raw)`. Each segment has its own TPDU.
The [SMS guide](sms.md) covers byte ownership, reference allocation,
capacity, optional fields and unsupported encodings.
