<!--
SPDX-AI-Disclosure: ai-generated
SPDX-AI-Model: GPT-6
SPDX-AI-Provider: OpenAI
SPDX-AI-Scope: Public overview, installation, operation index, examples and links to integration and validation guides.
SPDX-AI-Date: 2026-12-21
-->

<h1 align="center">mapkit</h1>

<p align="center">
  <strong>GSM MAP for SMS applications in Go</strong>
</p>

<p align="center">
  <a href="https://github.com/skill215/mapkit/releases/latest"><img alt="Latest release" src="https://img.shields.io/github/v/release/skill215/mapkit?color=0969da"></a>
  <a href="https://pkg.go.dev/github.com/skill215/mapkit"><img alt="Go Reference" src="https://pkg.go.dev/badge/github.com/skill215/mapkit.svg"></a>
  <a href="https://github.com/skill215/mapkit/actions/workflows/ci.yml"><img alt="Offline acceptance on main" src="https://github.com/skill215/mapkit/actions/workflows/ci.yml/badge.svg?branch=main"></a>
  <a href="LICENSE"><img alt="Apache License 2.0" src="https://img.shields.io/badge/license-Apache--2.0-59636e"></a>
</p>

Build a **MAP client**, answer requests with **typed Go handlers**, or
**decode frames offline**. mapkit manages TCAP dialogues, request deadlines
and reply matching. Your application supplies subscriber data and routing rules.

**New in v0.4.0** · [Opt-in originator lookups](docs/usage.md#opt-in-originator-lookups) · [Lab MO without IMSI](docs/forward-sm.md#lab-mo-without-imsi) · [Shared SRI paths](docs/sigtran-bindings.md#sharing-an-sri-route) · [Public API](docs/api-v0.4.0.md)

**v0.3.0** · [IPSP Single Exchange](docs/sigtran-ipsp.md) · [Directional DATA RC](docs/sigtran-ipsp.md#explicit-data-rc-selection) · [Static shared bindings](docs/sigtran-bindings.md) · [Binding identity and diagnostics](docs/sigtran-evidence.md) · [SRI-SM absent subscriber](docs/srism-absent.md) · [Frozen K9–K11 contract](docs/roadmap/v0.3.0-acceptance.md) · [Public API](docs/api-v0.3.0.md)

**New in v0.2.0** · [Track an outbound call](docs/call-identity.md) · [Diagnose discarded traffic](docs/diagnostics.md) · [Open one side of a SIGTRAN link](docs/usage.md#open-one-side-of-a-sigtran-association)

**Contents** &nbsp; [Quick start](#quick-start) · [MAP operations](#map-operations) · [Examples](#examples) · [Codecs](#standalone-codec) · [Transports](#transports) · [Testing](#testing) · [Docs](#documentation)

## Quick start

With [Go 1.27.5](.go-version), install the v0.4.0 tag in an existing Go module.
The example connects an SMS-GMSC and an HLR in memory. No SCTP setup is required.

```sh
go get github.com/skill215/mapkit@v0.4.0
go run github.com/skill215/mapkit/examples/srism
```

To try a source checkout, run `go run ./examples/srism`
from the repository root.

The first query finds a synthetic subscriber. The second returns a MAP error.

```text
SRI-SM result: IMSI and network node matched
SRI-SM error: unknownSubscriber
```

[View the complete example](examples/srism/main.go) · [Start in a new module](docs/usage.md#send-and-answer-one-request)

<details>
<summary><strong>How does the HLR answer an SRI-SM request?</strong></summary>

Register this function as `mapkit.Handlers{OnSRISM: lookup}` with `hlr.Serve`.
The handler checks the peer and the requested number before returning an
IMSI and a network node number.

```go
func lookup(ctx context.Context, in *mapkit.SRISMInbound) error {
	if in.Info().PeerID != "gmsc" || in.Request().MSISDN != "99900001234" {
		return in.ReturnError(ctx, mapkit.UnknownSubscriber{})
	}
	return in.Respond(ctx, mapkit.SRISMResult{
		IMSI:              "001010000000042",
		NetworkNodeNumber: "99900003",
	})
}
```

The caller checks the Go error first, then switches on the reply type.
Both `SRISMResult` and `UnknownSubscriber` are valid MAP replies with a nil Go error.
The [opt-in SRI-SM profile](docs/srism-absent.md) also delivers
`SRISMAbsentSubscriberSM`. Extend the reply switch before enabling it.
See [errors and cancellation](docs/usage.md#errors-and-cancellation).

</details>

## MAP operations

Use a `Peer` method to send a request and `Node.Serve` to dispatch incoming
requests. The six default operations support both roles on Memory and Linux loopback links.

| Operation guide | Client method | Handler | Example |
| --- | --- | --- | --- |
| [SendRoutingInfoForSM](docs/srism-fields.md) | `SendRoutingInfoForSM` | `OnSRISM` | [srism](examples/srism/main.go) |
| [MT-ForwardSM](docs/forward-sm.md) | `MTForwardSM` | `OnMTForwardSM` | [forward](examples/forward/main.go) |
| [MO-ForwardSM](docs/forward-sm.md) | `MOForwardSM` | `OnMOForwardSM` | [forward](examples/forward/main.go) |
| [AlertServiceCentre](docs/alert-service-centre.md) | `AlertServiceCentre` | `OnAlertServiceCentre` | [alert](examples/alert/main.go) |
| [ReportSM-DeliveryStatus](docs/report-sm-delivery-status.md) | `ReportSMDeliveryStatus` | `OnReportSMDeliveryStatus` | [report](examples/report/main.go) |
| [ReadyForSM](docs/ready-for-sm.md) | `ReadyForSM` | `OnReadyForSM` | [ready](examples/ready/main.go) |

**K13 requires opt-in.** Grant sendIMSI v2 and phase 1 SRI-SM separately
with `ConnectMemoryWithInterop` or `OpenIPSPWithInterop`. Dispatch both with
`Node.Receive` and use `Done` directly for outbound calls. See the
[Memory examples](interop_example_test.go) and the
[shared IPSP example and wire checks](sigtran_interop_linux_test.go).
Both direct lookups support success and parameterless local error 1.

**K14 is experimental.** Ordinary MO requires IMSI. For a lab negative
test only, grant MO and `AllowLabMOWithoutIMSI` and call
`StartLabMOWithoutIMSI` with the separate request type.

For the six default operations and their [asynchronous calls](docs/usage.md#send-and-receive-map-requests), use
`Submit…` to receive one outcome or `Start…` to track acceptance and request
an Abort. For [manual dispatch](docs/usage.md#api-and-lifecycle), use `Node.Receive`.

## Examples

From a checkout, run the [default examples](examples) with `go run ./examples/<name>`.
All eleven use synthetic data and run without a signaling network.

**HSS and IP-SM-GW routing** · [Sequence diagram and 3GPP TS 23.204 §6.4](examples/hss/README.md#3gpp-procedure)

```sh
go run ./examples/hss
```

An SMS-GMSC sends an SRI-SM to the HSS, which passes the request to the
IP-SM-GW. The gateway starts a second SRI-SM to get the subscriber's IMSI
and MSC number. It returns a correlation ID and its own number to the
SMS-GMSC. The example models the initial handoff locally.

- [routing](examples/routing/main.go) — Decide whether a returned number identifies an MSC.
- [correlation](examples/correlation/main.go) — Match identical requests with `Call.Info()`, reverse the responses and cancel one call.
- [failures](examples/failures/main.go) — Handle TCAP Abort, dialogue refusal and component Reject.
- [sms](examples/sms/main.go) — Encode a two-part SMS-DELIVER and a binary SMS-SUBMIT.
- [sigtran](examples/sigtran/main.go) — Wrap a TCAP frame and inspect a returned SCCP message.

## Standalone codec

Use these packages without creating a node or opening a socket.

| Package | What it handles | Walkthrough |
| --- | --- | --- |
| [`mapkit/codec`](codec) | MAP and TCAP BER, SMS relay fields | [Round-trip an SRI-SM](codec/example_test.go) |
| [`mapkit/sms`](sms) | SMS-DELIVER and SMS-SUBMIT TPDUs, segmentation | [Prepare a payload](docs/usage.md#prepare-an-sms-payload) |
| [`mapkit/sigtran`](sigtran) | SCCP UDT and UDTS, M3UA DATA | [Wrap a TCAP message](docs/sigtran.md) |

When decoding replies yourself, keep the original operation with the transaction.
A successful reply can omit the operation code. See the [codec guide](docs/usage.md#standalone-codec).

## Transports

- **In memory** — `ConnectMemory` links two nodes with bounded queues. Both peers exchange encoded TCAP messages.
- **Linux SIGTRAN loopback** — [Run the optional example](docs/usage.md#try-sri-sm-over-linux-loopback) on an isolated kernel with native SCTP. The `mapkit_sctp` build uses two local endpoints on `127.0.0.1`.
- **Single-ended Linux SIGTRAN** — [Open one side of an association](docs/usage.md#open-one-side-of-a-sigtran-association) with `OpenSIGTRAN` and `-tags mapkit_sctp`. Either side can dial or initiate MAP calls. Linux tests cover [144 cases across six operations](docs/validation.md#k62-both-sctp-orientations) and [failure isolation across five links](docs/validation.md#k63-routing-and-retirement).
- **Shared Linux SIGTRAN** — [OpenAssociation](docs/sigtran-bindings.md) supports 1–256 static bindings on an ASP, SGP or IPSP Single Exchange association. All bindings share link loss. For IPSP with omitted DATA RC, select [OpenIPSPWithDataRC](docs/sigtran-ipsp.md#explicit-data-rc-selection) explicitly. The default requires an explicit matching RC.

> [!IMPORTANT]
> Each dialogue carries one Invoke. The [OpenSIGTRAN profile](docs/sigtran-endpoint.md#static-profile)
> binds one Peer per association. Configure both routes with the same AS scope
> and one explicit routing context. An ASP requires DAVA for its outbound DPC.
> Each TCAP message must [fit one SCCP UDT](docs/forward-sm.md#will-the-message-fit).
> Reconnect explicitly. The library never replays requests.
> [Library acceptance](docs/validation.md#v040-library-acceptance) covers isolated peers and sanitized samples.
> Tieto HD interoperability remains unverified. Reordered SCCP UDT fields
> and MP 4 [remain rejected](docs/roadmap/relay-captures.md#isolated-differences).

## Testing

From the repository root, run the race tests and SRI-SM benchmarks separately.
On Linux, the race detector requires a C compiler.

```sh
go test -race ./...
go test -run='^$' -bench='^BenchmarkSRISM' -benchmem ./codec .
```

The [validation matrix](docs/validation.md#evidence-matrix) separates offline
vectors, memory exchanges, Linux loopback and independent peers.
[Benchmarks](docs/benchmarks.md) report codec costs, allocations and round-trip throughput.

## Documentation

- **Integration** · [Usage guide](docs/usage.md) · [Go reference](https://pkg.go.dev/github.com/skill215/mapkit) · [v0.4.0 API](docs/api-v0.4.0.md) · [Upgrade from v0.3.0](CHANGELOG.md#v040) · [Architecture](docs/architecture.md) · [TCAP failures](docs/tcap-failures.md)
- **Protocol** · [SRI-SM fields](docs/srism-fields.md) · [SMS TPDUs](docs/sms.md) · [SIGTRAN](docs/sigtran.md) · [TS 29.002 V19.1.0 and V17.3.0](docs/roadmap/v0.1.0.md#scope)
- **Interop** · [v0.4.0 originator lookups and lab MO](docs/roadmap/v0.4.0.md) · [Evidence and acceptance plan](docs/roadmap/v0.4.0-acceptance.md)
- **Project** · [Changelog](CHANGELOG.md) · [v0.3.0 scope](docs/roadmap/v0.3.0.md) · [v0.2.0 plan](docs/roadmap/v0.2.0.md) · [Release checks](docs/release-readiness.md) · [AI disclosure](AI_DISCLOSURE.md) · [Apache-2.0](LICENSE)

Use keyed struct literals while the v0 API evolves. For bug reports,
include the Go version, platform and a minimal synthetic
reproducer. Keep subscriber data, credentials, private captures, customer
configurations and proprietary SDKs out of issues and pull requests.
