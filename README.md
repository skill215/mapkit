<!--
SPDX-AI-Disclosure: ai-generated
SPDX-AI-Model: GPT-6
SPDX-AI-Provider: OpenAI
SPDX-AI-Scope: Public module quick start, API contracts, benchmarks, supported scope and release status.
SPDX-AI-Date: 2026-12-17
-->

# mapkit

A Go library for GSM Mobile Application Part (MAP) clients, responders
and offline protocol tools. Encode a TCAP frame, query a peer, or handle
a request with a typed callback. Your application owns subscriber data,
business rules and route selection.

**Development preview** · [Go 1.27.5](.go-version) · [Apache-2.0](LICENSE) · [AI disclosure](AI_DISCLOSURE.md)

The current implementation supports **SendRoutingInfoForSM (SRI-SM)**,
**MT-ForwardSM**, **MO-ForwardSM**, **AlertServiceCentre**,
**ReportSM-DeliveryStatus** and **ReadyForSM**. All six procedures support
both roles over an in-process link and have standalone codecs. Each
dialogue carries one Invoke.
The [offline SMS adapter](docs/sms.md) also encodes and parses
SMS-DELIVER, SMS-SUBMIT and individual MAP relay fields.
The [offline SIGTRAN package](docs/sigtran.md) wraps TCAP bytes in
SCCP unitdata and M3UA DATA and separates returned messages from requests.
An [optional Linux loopback](#try-sri-sm-over-linux-loopback) exercises
all six procedures between two local nodes over kernel SCTP.
This is a source candidate for v0.1.0. See the [public API baseline](docs/api-v0.1.0.md),
[release gates](docs/release-readiness.md) and [validation matrix](docs/validation.md).

| Available in this tree | Outside the current implementation |
| --- | --- |
| SRI-SM and ReportSM-DeliveryStatus on Gateway v3, MT/MO relay v3, AlertServiceCentre v2, ReadyForSM v3 by IMSI | MSC–VLR readiness using TMSI |
| TCAP Begin, Continue, End and Abort | General multi-invoke dialogues |
| Offline DELIVER and SUBMIT, segmentation, SM-RP-DA/OA/UI | SMS-STATUS-REPORT TPDUs, automatic reassembly and delivery retries |
| Multiple peers, bounded memory links, sync and async queries | Dynamic route selection |
| Linux-only static ASP/SGP loopback, both directions, results and MAP errors for all six procedures | External SCTP endpoints, live association restart and independent interoperability |
| Offline SCCP UDT, UDTS and M3UA DATA | SCCP segmentation, global title translation and network management |
| Typed results, unknownSubscriber, refusal, Abort and Reject | Segmented results and general transparent forwarding |

Use `ConnectMemory` by default. The default build and tests need no
SCTP installation or kernel configuration. The Linux API is available
only with the `mapkit_sctp` build tag.

## Quick start

Use a checkout containing `go.mod` and the Go version in
[.go-version](.go-version). Run these commands from the repository root.
The first download needs access to the pinned modules or a populated cache.

```sh
export GOWORK=off GOTOOLCHAIN=local
go mod download
go run ./examples/srism
```

```text
SRI-SM result: IMSI and network node matched
SRI-SM error: unknownSubscriber
```

The default examples use synthetic data and run without a signaling network.

| Run with `go run` | What it demonstrates |
| --- | --- |
| [./examples/srism](examples/srism/main.go) | A synchronous caller and an `OnSRISM` handler returning a result or a MAP error |
| [./examples/failures](examples/failures/main.go) | User and provider Abort, dialogue refusal, component Reject and error classification |
| [./examples/routing](examples/routing/main.go) | How a configured application decides whether it can use an MSC route |
| [./examples/sms](examples/sms/main.go) | A two-part MT text message and a binary MO submission, with separate BER relay fields |
| [./examples/forward](examples/forward/main.go) | Two-way MT and MO exchanges, an accepted Continue and a typed delivery failure |
| [./examples/alert](examples/alert/main.go) | An HLR sends a confirmed alert and the SMS-IWMSC acknowledges it with `Respond(ctx)` |
| [./examples/report](examples/report/main.go) | An SMS-GMSC reports three delivery outcomes. The HLR returns a stored MSISDN, a waiting-list error or a bare acknowledgement. |
| [./examples/ready](examples/ready/main.go) | A VLR signals presence and available memory. A waiting message prompts the HLR to start a separate alert. |
| [./examples/sigtran](examples/sigtran/main.go) | Encapsulate an SRI-SM in UDT and DATA, verify the receiving route and inspect a UDTS notice offline. |
| [./examples/hss](examples/hss/README.md) | HSS handoff, independent IP-SM-GW lookup and direct return under [TS 23.204 §6.4](https://www.etsi.org/deliver/etsi_ts/123200_123299/123204/19.01.00_60/ts_123204v190100p.pdf#page=22) |

## Use from another Go module

Import `github.com/skill215/mapkit` for nodes, peers and typed operations.
Import `github.com/skill215/mapkit/codec` for standalone BER tools and
`github.com/skill215/mapkit/sms` for SMS transfer protocol data units.
Use `github.com/skill215/mapkit/sigtran` for the offline SCCP and M3UA codecs.
The public API hides generated ASN.1 types.

To try the development tree from a separate module, start in the mapkit
root. This creates a temporary consumer with a local replacement. The
placeholder version applies only to that consumer.

```sh
export GOWORK=off GOTOOLCHAIN=local
src=$(pwd)
demo=$(mktemp -d)
cp "$src/examples/srism/main.go" "$demo/main.go"
cd "$demo"
go mod init example.org/mapkit-demo
go mod edit -require=github.com/skill215/mapkit@v0.0.0
go mod edit -replace=github.com/skill215/mapkit="$src"
go mod tidy
go run -mod=readonly .
cd "$src"
```

Use keyed struct literals. The API can change during v0 development.
Review the [changelog](CHANGELOG.md) when updating. Once a tag is
published, use the published version in place of the local replacement.

## Send and answer one request

The following program uses the asynchronous API so that one goroutine
can act as both endpoints. [The package example](example_test.go) runs
the same exchange under `go test`. A long-running service can instead
run [a handler](examples/srism/main.go) on a separate goroutine.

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

Run `go run ./examples/forward` for a complete bidirectional exchange.
Use one validated [TPDU](docs/sms.md) per request. The application
chooses the destination, initiates any SRI-SM query and manages retries.

| Procedure | Synchronous | Asynchronous | Explicit Abort | Handler |
| --- | --- | --- | --- | --- |
| SRI-SM | `SendRoutingInfoForSM` | `SubmitSRISM` | `StartSRISM` | `OnSRISM` |
| MT | `MTForwardSM` | `SubmitMTForwardSM` | `StartMTForwardSM` | `OnMTForwardSM` |
| MO | `MOForwardSM` | `SubmitMOForwardSM` | `StartMOForwardSM` | `OnMOForwardSM` |
| Alert | `AlertServiceCentre` | `SubmitAlertServiceCentre` | `StartAlertServiceCentre` | `OnAlertServiceCentre` |
| Delivery report | `ReportSMDeliveryStatus` | `SubmitReportSMDeliveryStatus` | `StartReportSMDeliveryStatus` | `OnReportSMDeliveryStatus` |
| Readiness | `ReadyForSM` | `SubmitReadyForSM` | `StartReadyForSM` | `OnReadyForSM` |

For MT, pass a DELIVER and a service centre originator. For MO, pass
a SUBMIT and a service centre destination. The [ForwardSM guide](docs/forward-sm.md)
describes IMSI and LMSI handling, optional result parameters, error
codes and the distinction between MAP success and delivery status.

Run `go run ./examples/alert` to send a confirmed HLR notification.
The SMS-IWMSC handler calls `in.Respond(ctx)`. The caller receives an
`AlertServiceCentreResult` with no MAP parameter. The [AlertServiceCentre
guide](docs/alert-service-centre.md) covers the SMS-GMSC event path,
alternative subscriber identities and v2 error parameters.

Run `go run ./examples/report` to report an earlier delivery attempt.
An HLR can acknowledge an unsuccessful delivery. Check the MAP reply
separately from `request.DeliveryOutcome`. The [delivery report guide](docs/report-sm-delivery-status.md)
covers the shared Gateway context, optional fields and per-connection
opt-in for Release 19 serving-node lists.

Run `go run ./examples/ready` to notify an HLR by IMSI. Set
`AlertReason` to `mapkit.MSPresent` or `mapkit.MemoryAvailable`.
The `OnReadyForSM` handler can acknowledge with
`in.Respond(ctx, mapkit.ReadyForSMResult{})`. The application owns
the waiting list and decides whether to start a separate alert.
See the [ReadyForSM guide](docs/ready-for-sm.md) for the GPRS and IMS
indicators, availability time and supported errors.

For manual dispatch, type-switch on `*mapkit.SRISMInbound`,
`*mapkit.MTForwardSMInbound`, `*mapkit.MOForwardSMInbound`,
`*mapkit.AlertServiceCentreInbound`, `*mapkit.ReportSMDeliveryStatusInbound`
or `*mapkit.ReadyForSMInbound`.
Serve requires at least one callback. A missing callback for a supported
request sends an unrecognized-operation Reject. Use the same handler set
on workers sharing a queue.

## API and lifecycle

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
  They arrive with a nil Go
  error. Type-switch on the reply.
- **TCAP failures** appear as Go errors. Use `errors.As` for `UserAbort`,
  `ProviderAbort`, `DialogueRefusal` and `ComponentReject`.
- **Local failures** include `ErrTimeout`, `ErrTransport` and context
  errors. Use `errors.Is`. Context cancellation stays local. For an
  outstanding call, `call.Abort` can send a user Abort after acceptance.
  See [failure handling](docs/tcap-failures.md).

Keep the service context separate from the callback context. In a
multi-peer server, return nil when a disconnect or inbound deadline
ends the callback's work. The same worker can then handle the next
request. Returning `call.Err()` for either event explicitly stops that
worker. Propagate independent application failures. See the
[worker contract](docs/architecture.md#worker-lifetime) for cancellation,
remote Abort and failed writes.

### Limits and ownership

`MaxPending` and `MaxInbound` default to 64 per node. Request and inbound
timeouts each default to five seconds. A link requires an explicit queue
depth per direction. Limits and depth accept 1–65,536. Each TCAP message
is limited to 4,096 octets. The transaction ID allocator refuses to wrap.

`Stats().Pending` counts outstanding invokes. `Stats().Dialogues` also
counts completed invokes waiting for End. A Continue never extends the
original deadline. Monitor `Inbound`, `Dropped` and `Unmatched` for
undecided work and discarded traffic. See [architecture](docs/architecture.md)
for overload, disconnect and shutdown behavior.

`peer.TransportStats()` separates oversized frames, queue pressure and
partial Continue/End submissions. Counters belong to a single generation
and restart on reconnect. A partial submission can already have delivered
the reply. Never infer that a retry is safe from `ErrTransport` alone.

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
The [field guide](docs/srism-fields.md) covers SMSF offers, address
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

[The codec example](codec/example_test.go) shows a round trip with an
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
MAP handler dispatch. The [wire profile](docs/sigtran.md) lists the
supported address formats and limits.

## Try SRI-SM over Linux loopback

Use a dedicated Linux kernel with native SCTP already registered. Keep
hosts with incompatible SCTP stacks separate. The tagged example opens
ephemeral IPv4 ports on `127.0.0.1` and accepts no external address.

```sh
MAPKIT_SCTP_LOOPBACK=1 go run -tags mapkit_sctp ./examples/loopback
```

The [example](examples/loopback/main_linux.go) calls
`ConnectSIGTRANLoopback`, checks the association, AS and destination,
then uses `Peer.SendRoutingInfoForSM` and `Handlers.OnSRISM`. The handler
sends Continue followed by a result in End. Keep the connection context
live until both sides finish. Call `Close` on the pair before reconnecting.
To check the [six-operation matrix](docs/validation.md#k44--procedure-matrix)
on the same isolated kernel, run the following tests. Check verbose
output for skips if the kernel lacks SCTP.

```sh
MAPKIT_SCTP_LOOPBACK=1 go test -tags mapkit_sctp -race -v -count=1 \
  -run='^TestSIGTRANLoopback(Procedures|Overlap|ReportLists)$' -timeout=90s .
```

The suite checks direct End, accepting Continue followed by End and a
terminal Continue followed by an empty End. Each procedure runs from
both sides with a typed success and a representative MAP error. See the
[transport contract](docs/sigtran-testing.md#k43--linux-loopback) for
route limits, link ownership and cleanup.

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
The [SMS guide](docs/sms.md) covers byte ownership, reference allocation,
capacity, optional fields and unsupported encodings.

## Test and benchmark

```sh
go vet -mod=readonly ./...
go test -mod=readonly -count=1 ./...
go test -mod=readonly -race -count=1 ./...
go test -mod=readonly -p=1 -run='^$' -bench='^Benchmark(SRISM|TPDU|ForwardSM|AlertServiceCentre|ReportSMDeliveryStatus|ReadyForSM|TransportLifecycle|SIGTRAN)' -benchmem -cpu=4 ./codec ./sms ./sigtran .
```

Race detection on Linux requires a C compiler. Run benchmarks separately
from the race detector. See [benchmark results and methodology](docs/benchmarks.md)
for per-frame costs, allocation counts, serial round trips and concurrent
throughput. These benchmarks exclude the Linux driver and independent peers.

For a longer memory test, set `MAPKIT_LOAD_ROUNDS=5000` and run
`go test -race -v -cpu=4 -count=1 -timeout=6m -run='^TestMixedLoad' .`.
The [load checks](docs/validation.md#k5--bounded-load) exercise both
directions on two connections, controlled overload, local cancellation
and recovery after a disconnect. The [candidate check](docs/release-readiness.md#local-candidate-check)
tests all ten default examples from a separate module without a replacement.
The [K5.1 checks](docs/validation.md#k51--pre-release-hardening) also
exercise shared workers during peer loss and verify that release archives
use the selected commit's bytes.
To verify an already public commit from a clean checkout, follow the
[public revision check](docs/release-readiness.md#public-revision-check).

## Project and contributions

- [Roadmap](docs/roadmap/v0.1.0.md) and [release review](docs/release-readiness.md)
  describe the supported profiles, optional transport and release checks.
- [Architecture](docs/architecture.md), [initial review](docs/review-k2.1.md)
  and [handoff](docs/handoff.md) explain the design and application boundary.
- Development follows [3GPP TS 29.002 V19.1.0](https://www.etsi.org/deliver/etsi_ts/129000_129099/129002/19.01.00_60/ts_129002v190100p.pdf).
  The [V17.3.0 baseline](https://www.etsi.org/deliver/etsi_ts/129000_129099/129002/17.03.00_60/ts_129002v170300p.pdf)
  applies to the tested subset in [validation](docs/validation.md).

For a bug report, include the Go version, platform, expected behavior and
a minimal synthetic reproducer. Keep subscriber data, private captures,
credentials, customer configurations and proprietary SDKs out of issues
and changes. Include regression tests and update the relevant documentation.
Follow the [AI disclosure conventions](AI_DISCLOSURE.md).

mapkit is distributed under the [Apache License 2.0](LICENSE).
