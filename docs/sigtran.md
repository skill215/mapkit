<!--
SPDX-AI-Disclosure: ai-generated
SPDX-AI-Model: GPT-6
SPDX-AI-Provider: OpenAI
SPDX-AI-Scope: Offline SCCP and M3UA contracts, fixed wire profile and application boundaries.
SPDX-AI-Date: 2026-12-17
-->

# Offline SCCP and M3UA DATA

Use [`github.com/skill215/mapkit/sigtran`](../sigtran) to wrap one TCAP
frame in SCCP unitdata, inspect an M3UA DATA message or identify a
returned SCCP message. K4.2 operates on byte slices. It has no listener,
SCTP association, ASP or SGP state machine.

Run the [SRI-SM example](../examples/sigtran/main.go) from the module root.

```sh
go run ./examples/sigtran
```

```text
SRI-SM verified using 71 of 247 UDT user octets
Returned message kept separate from TCAP, cause 4
```

The example uses a synthetic GT for the HLR and a point code plus SSN
for the gateway. The second frame illustrates an alternative outcome
where SCCP returns the original bytes to the sender.

## Using the adapters

1. Build a MAP request with the [standalone codec](../README.md#standalone-codec).
   Supply the two SCCP addresses from the application's route configuration.
   Check `sigtran.MaxPayload(called, calling)` against the encoded TCAP size.
2. Put the bytes in `sigtran.UDT.Payload`. Use `UDT.Marshal` for just SCCP,
   or pass the UDT as `sigtran.Data.Message` and call `Data.Marshal` for
   the complete DATA frame. Class and return handling are explicit.
3. To inspect received bytes use `ParseSCCP` or `ParseData`. A type switch on
   the decoded message distinguishes `sigtran.UDT` and `sigtran.UDTS`.
   Decoded slices own their contents. Avoid concurrent writes to a slice
   while a caller marshals or parses it.
4. To accept traffic for one provisioned direction, call
   `route.ParseUDT(frame)`. It verifies OPC, DPC, NI, scope and the complete
   called and calling addresses. Only success permits the caller to
   pass `Payload` to `codec.ParseEnvelope` or a typed MAP decoder.
   SLS, priority and correlation ID can vary for the same route.

The two signalling point codes in a DATA label and any point codes
in the SCCP addresses are independent fields. Provision both directions
explicitly. A route check cannot authenticate a sender, perform global
title translation or establish destination availability. The optional
[Linux driver](sigtran-testing.md#k43--linux-loopback) adds peer,
association and epoch checks for a fixed loopback route.
Applications such as mapsim own the mapping from a scenario to a peer
and route. No routing decision follows from an IMSI or MSISDN alone.

## SCCP profile

The [SCCP adapter](../sigtran/sccp.go) uses
[ITU-T Q.713 (03/2001)](https://www.itu.int/rec/T-REC-Q.713-200103-I/en)
sections 3.4–3.6, 3.12, 3.16, 4.10 and 4.11. This first profile
deliberately limits the accepted formats.

| Field | Supported values |
| --- | --- |
| Message | One UDT (0x09), class 0 or 1 with optional return on error, or one UDTS (0x0a) |
| Routing indicator | Route by SSN by default. Set `RouteOnGT` only when a title is present. Both addresses include an SSN. Zero is allowed for GT routing. |
| Point code | Optional 14-bit ITU value. `codec.Some(uint16(0))` carries an explicit zero. |
| Global title | Optional GTI 4, translation type, numbering plan 1, 6 or 7, nature 0, 1, 3 or 4 and 1–15 decimal digits. The codec derives BCD parity and uses zero filler for odd digits. |
| Return cause | 0–7 and 11–14. Values 8–10 apply to XUDT(S). Reserved values are rejected. |
| User data | 1–255 octets, also bounded by the complete 268-octet narrowband SCCP limit |

For an address pair, the available size is the smaller of 255 and 268
minus the full encoded overhead. The latter includes message type,
class or cause, three pointers, three length octets and both address
bodies. `MaxPayload` measures that overhead using the same encoder.
The 4096-octet TCAP ceiling cannot guarantee that a message fits one UDT.
Overflows return `ErrTooLarge` without truncation or automatic conversion
to XUDT, LUDT or multiple messages. See the [MT-ForwardSM example](forward-sm.md#will-the-message-fit)
for a single SMS segment that fits only some routes.

The upstream decoder tolerates some layouts and normalizes spare bits.
This profile compares the canonical re-encoding to the supplied SCCP
bytes. It rejects gaps, trailing bytes, unsupported indicators, invalid
filler and any other lossy conversion. This limits interoperability with
noncanonical layouts. Keep the original bytes if lossless relay is required.

## M3UA profile

The [DATA adapter](../sigtran/data.go) uses
[RFC 4666 §3.3.1](https://www.rfc-editor.org/rfc/rfc4666.html#section-3.3.1)
and the [common header and parameter rules](https://www.rfc-editor.org/rfc/rfc4666.html#section-3).
The selected profile is version 1, Transfer class 1, DATA type 1 and
service indicator 3. It uses 14-bit OPC and DPC, NI and MP in 0–3 and
SLS in 0–15. The application supplies values appropriate to its network.

`Scope.NetworkAppearance`, `Scope.RoutingContext` and `Data.CorrelationID`
each preserve omission and explicit zero via `codec.Optional[uint32]`.
One DATA can carry one routing context. Network Appearance comes first
when present. The upstream parser checks required parameters, singleton
lengths and duplicates. The encoder includes zero padding. The decoder
accepts a header length excluding final parameter padding and normalizes
it on output. The input limit is 4096 octets including extensions.

| Error or result | Caller action |
| --- | --- |
| `ErrAddress`, `ErrSCCP`, `ErrData` | Reject the malformed or unsupported value at the indicated layer. Errors omit the input bytes. |
| `ErrTooLarge` | Check the configured address pair and actual payload size. |
| `ErrRoute` | Do not dispatch data from a different direction or scope. Missing fields never act as wildcards. |
| `ErrNotice` | Inspect `ParseData` for the `UDTS.Cause` and `Returned` bytes. Preserve the distinction from MAP errors and successful replies. |
| `Data.Ignored` | Unknown parameters were omitted. Inspection is available. `Data.Marshal` and `Route.ParseUDT` return `codec.ErrIgnoredFields` for the partial representation. |

## Dependency boundary

The [module](../go.mod) pins `go-sccp` at `6414df072e0c`,
`go-m3ua` at `184d9ca3a994` and their common `go-pointcode` at
`53f963a604bd`. Only the message codecs are used from go-m3ua.
The root M3UA endpoint and go-sctp packages are absent from the
offline build. No fork or local replacement is required.
See the [fixed vectors and checks](validation.md#offline-sigtran-checks)
and [benchmarks](benchmarks.md#offline-sigtran).
