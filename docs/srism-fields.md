<!--
SPDX-AI-Disclosure: ai-generated
SPDX-AI-Model: GPT-6
SPDX-AI-Provider: OpenAI
SPDX-AI-Scope: K2.3 compatibility review, public field contract and mapsim integration.
SPDX-AI-Date: 2026-12-18
-->

# SRI-SM fields and routing

K2.3 covers one SendRoutingInfoForSM invoke in shortMsgGatewayContext-v3.
The root package and [codec](../codec/fields.go) share the same typed
values. Use keyed literals. The original fields keep their default
encoding. For optional local error 6 and its two diagnostics, see
[Gateway v3 absent subscriber](srism-absent.md).

## Standards and upstream review

The development reference is [3GPP TS 29.002 V19.1.0](https://www.etsi.org/deliver/etsi_ts/129000_129099/129002/19.01.00_60/ts_129002v190100p.pdf).
The compatibility baseline is [V17.3.0 §17.1.4](https://www.etsi.org/deliver/etsi_ts/129000_129099/129002/17.03.00_60/ts_129002v170300p.pdf#page=316).
Both use ASN.1 extension markers for future additions. Apply the receive
rules after selecting the context and operation.

- Accept well-formed unknown additions at extensible SEQUENCE tails.
  Discard unsupported values in extensible ENUMERATED fields. Keep the
  other fields and signal omissions. The common definitions are in
  [§17.7.6](https://www.etsi.org/deliver/etsi_ts/129000_129099/129002/17.03.00_60/ts_129002v170300p.pdf#page=450)
  and [§17.7.7](https://www.etsi.org/deliver/etsi_ts/129000_129099/129002/17.03.00_60/ts_129002v170300p.pdf#page=458).
- In v3, private additions belong in the private extension list with
  1–10 entries. PCS additions belong in the PCS container. Check BER
  structure even for opaque values. Reject PRIVATE tags directly on MAP
  sequence tails. Foreign value semantics remain outside mapkit.
- Reject malformed BER, missing mandatory values, repeated or out-of-order
  known fields, invalid non-extensible CHOICE arms and out-of-range
  integers. The generated decoder must represent integers and enumerations
  in signed 64 bits. Check the field domain before narrowing. The local
  frame limit in both directions is 4096 octets.
- Apply the sequence rule to the supported MAP user and provider Abort
  and refusal information too. Keep their typed reasons. Failure values
  normalize away extension containers. Inspect omissions separately.
  The reason enumerations and [TCAP rules](tcap-failures.md#upstream-review-and-wire-limits)
  are unchanged.

The [pinned versions](../go.mod) remain unchanged. The gomaja
[SRI-SM conversions](https://github.com/gomaja/go-asn1-gsmmap/blob/373ff37231d0/convert_srism.go)
support optional arguments, node choices, guidance and correlation.
They normalize some presence and leave unknown additions outside the
high-level model. The [generated MAP types](https://github.com/gomaja/go-asn1/blob/311603d0890a/telecom/ss7/gsm_map/mapsmdatatypes.go)
expose pointers, full-width integers and `ExtData_` on extensible sequences.
The reader checks the first unknown addition against trailing optional
tags. The [adapter](../codec/extensions.go) checks every addition for
collisions with known tags, including root fields. Using generated
values in both directions preserves ASN.1 order, including T4 before
single-attempt delivery. No fork or module replacement is needed.

## Field presence

Use `mapkit.Some(v)` for present fields and `o.Get()` for a value and
its presence. The zero value of `Optional[T]` means absent. Request,
result and error values remain comparable. Strings and arrays are
independent of the source buffer. A true NULL flag means present.

| Field | Representation and checks |
| --- | --- |
| MSISDN, service centre, network node | Existing digit strings plus `MSISDNType`, `ServiceCentreType` and `NetworkNodeType`. This profile requires 1–15 decimal digits, valid TBCD and a single address header. |
| Address metadata | Default international ISDN (0x91). `NewAddressType(nature, plan)` takes unshifted codes. Supported nature codes are 0, 1, 2, 3, 4 and 6. Plans are 0, 1, 3, 4, 6, 8 and 9. Explicit unknown/unknown (0x80) survives decoding. |
| Request controls | Priority is mandatory even when false. GPRSSupport, IPSMGWGuidanceIndicator, T4Trigger, SingleAttemptDelivery and SMSFSupport are independent NULLs. |
| SM-RP-MTI | `Some(SMSDeliver)` encodes zero. SMSStatusReport encodes one. Discard reserved 2–10 on receive and reject them on send. |
| SM-RP-SMEA | Empty string omits the field. Otherwise supply 1–12 original address octets. Interpretation under TS 23.040 is outside this step. |
| Delivery not intended | OnlyIMSIRequested or OnlyMCCMNCRequested. Unknown values select neither mode. |
| IMSI and HLR ID | 6–15 decimal digits. Request IMSI and HLR ID are optional. Result IMSI is mandatory. |
| Correlation | Optional CorrelationID with mandatory nonempty SIPURIB. Empty HLRID and SIPURIA mean absent. URI strings hold opaque octets. SIP grammar is outside this adapter. |
| LMSI | `Some([4]byte{})` preserves four zero octets. |
| Location | Preserve the primary indicator, additional and third CHOICEs, both SMSF numbers and all five Diameter positions. At most one primary indicator. Additional and third must use distinct arms when both occur. Diameter name and realm each carry 9–255 ASCII octets. |
| Guidance | Minimum and recommended times each cover 30–600 seconds. The application decides how to use them. |
| unknownSubscriber | `UnknownSubscriber{}` omits the parameter. `Some(UnknownSubscriberParam{})` encodes an empty SEQUENCE. The optional diagnostic can be IMSIUnknown, GPRSEPSSubscriptionUnknown or NPDBMismatch. |

`Extensions.Container` and `Extensions.PCS` preserve empty containers.
`Extensions.Ignored` marks discarded additions or values at each level.
Check LocationExtensions separately on results. Requests, results and
error parameters carrying omissions fail fresh encoding with
`ErrIgnoredFields`. Build a new reply from understood fields.

## Using the fields in mapsim

Run `go run ./examples/routing`. The [example](../examples/routing/main.go)
uses an isolated memory topology and keeps the route table in the
application. Both calls return the same MAP result parameter. The first
remains unresolved. The second matches an independently configured MSC
route on a peer known to honor explicit SMSF fields.

1. Keep the submitted request and approved peer binding with the
   scenario. Use `SendRoutingInfoForSM`, `SubmitSRISM` or `StartSRISM`.
   Advertise only supported capabilities. Use `in.Request()` from
   `Receive` or `OnSRISM` to choose a response. An information-only
   request cannot start the example's MT step.
2. Handle a local or TCAP error first. Type-switch the MAP reply.
   Inspect `UnknownSubscriber.Parameter.Get()` before reading its
   diagnostic. Keep the MAP correlation parameter, TCAP identifiers,
   scenario ID and any gateway-issued MT correlation in the IMSI field
   separate.
3. Inspect `result.RoutingForm()` before selecting a route. Individual
   fields remain available for other application policies.

| Form, in precedence order | Meaning for the example |
| --- | --- |
| `RoutingIncomplete` | An omission in the result, location or guidance, or a missing primary number. Stop. |
| `RoutingAlternatives` | Additional, third or dedicated SMSF fields are present. Leave selection to application rules. |
| `RoutingIndicated` | Primary indicator, Diameter address or guidance present. The simple MSC policy declines this case. |
| `RoutingUnqualified` | One number. Require the approved peer, capability agreement, exact digits, nature and plan before using the configured route. |

The [location definition](https://itecspec.com/3gpp/rel-19/29.002/s/17.7.6)
permits an SMSF address in existing number slots when the caller omits
SMSF support. A primary address can also identify an MME. The CHOICE
label `MSCNumber` can carry a router or MME address. An offer alone
cannot prove peer support or the role behind a number. A peer label in
the local example supplies no authentication for future wire deployments.

Dedicated SMSF fields require the offer. Standalone tools can call
`response.CheckSMSFSupport(request.SMSFSupport)`. The runtime checks
each invoke independently. Invalid local replies return `ErrParameter`
and leave the handle available. A conflicting inbound reply increments
`Dropped` without claiming a peer ID, committing acceptance, completing
the call or extending the original deadline.

Build explicit application DTOs for REST. Read optionals with `Get`
and address codes with `Nature` and `Plan`. Keep binary octets distinct
from text. Do not log entire requests or replies.

## Diagnostic tools

`codec.InspectSRISM(frame)` runs the normal standalone decoder and returns
the frame kind, an omission count and up to eight entries. Iterate
`d.Entries[:min(d.Count, len(d.Entries))]`. Each entry names its scope
and field. Unknown TLVs include a class, tag number and encoded size.
No payload, identity, private OID or discarded numeric value is returned.
A rejected frame yields an empty report and the usual layer error.
Diagnostics perform no transaction lookup. The runtime allocates no
report and adds no identity labels to counters.
