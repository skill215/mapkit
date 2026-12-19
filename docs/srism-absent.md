<!--
SPDX-AI-Disclosure: ai-generated
SPDX-AI-Model: GPT-6
SPDX-AI-Provider: OpenAI
SPDX-AI-Scope: K12 Gateway v3 error policy, integration, BER provenance and test gates.
SPDX-AI-Date: 2026-12-19
-->

# Gateway v3 absent subscriber

**v0.3.0 · K12** · [Plan](roadmap/v0.3.0.md#k12--gateway-v3-absentsubscribersm) · [Public API](api-v0.3.0.md) · [Codec](../codec/srism_absent.go)

A valid SendRoutingInfoForSM ReturnError with local code 6 delivers
`mapkit.SRISMAbsentSubscriberSM` with a nil Go error. Extend the caller's
reply switch and allowed responses before opting in. A sender and a
receiver must agree on the reply set out of band. AARE cannot negotiate
it. Keep the result and `UnknownSubscriber` branches in both modes.

| `SRISMProfile` | Reply policy |
| --- | --- |
| `SRISMLegacy` (zero) | Result and `UnknownSubscriber` (local 1). Existing constructors and decoders keep this behavior. |
| `SRISMWithAbsentSubscriberSM` | Also permit local 6 with an optional parameter. |
| `SRISMRequireAbsentIMSI` | Also permit local 6 and require a valid IMSI on that error. Use for HLR to IP-SM-GW with UNRI clear. |

## Select the policy

Use `mapkit.ConnectMemoryWithSRISMProfile(a, b, depth, profile)` for
both ends of a Memory connection. Other capabilities use the Memory
defaults. On Linux with `mapkit_sctp`, select the profile by binding ID
on each endpoint, including a single-binding association.

```go
a, err := mapkit.OpenAssociationWithSRISMProfiles(ctx, node, cfg,
    map[string]mapkit.SRISMProfile{
        "home": mapkit.SRISMWithAbsentSubscriberSM,
    })
```

With [OpenIPSPWithDataRC](sigtran-ipsp.md#explicit-data-rc-selection)
pass the same map after the activation RC. DATA scope selection never
enables local 6. The runtime copies the policy before starting the endpoint. It applies
to both directions on that binding only. Omitted IDs remain legacy.
Unknown IDs and invalid profiles fail with `mapkit.ErrConfig` before
reservation. `OpenSIGTRAN` and `OpenAssociation` remain legacy. Neither
the published configuration structs nor the frozen binding shapes change.

The application owns UNRI. On a mixed binding, select the optional
profile and apply the stronger check where required by subscriber state.
Call `(codec.SRISMResponse{Reply: reply}).CheckProfile(codec.SRISMRequireAbsentIMSI)`
before responding or acting on a received reply. Use a strict binding if
missing IMSI must be rejected before the runtime completes an invoke.

```go
reason := mapkit.SRISMAbsentSubscriberSM{
    Parameter: mapkit.Some(mapkit.AbsentSubscriberSMParam{
        Diagnostic:           mapkit.Some(uint8(0)),
        AdditionalDiagnostic: mapkit.Some(uint8(255)),
        IMSI:                 "001010000000042",
    }),
}
return in.ReturnError(ctx, reason)
```

`RespondInContinue(ctx, reason)` sends a terminal Continue followed by
an empty End. An earlier `in.Continue(ctx)` only accepts the dialogue.
An invalid local response leaves the handle available for a correction.
The legacy policy returns `codec.ErrComponent` on code 6. A required
IMSI omission or a forbidden field returns `codec.ErrParameter` under
an enabled profile. The runtime drops an invalid incoming frame without
accepting it or completing the invoke. A valid later response can still
win before the original deadline.

```go
// After checking the Go error and handling the other reply types.
if absent, ok := reply.(mapkit.SRISMAbsentSubscriberSM); ok {
    param, hasParameter := absent.Parameter.Get()
    primary, hasPrimary := param.Diagnostic.Get()
    additional, hasAdditional := param.AdditionalDiagnostic.Get()
    fmt.Printf("parameter=%t primary=(%d,%t) additional=(%d,%t)\n",
        hasParameter, primary, hasPrimary, additional, hasAdditional)
    // parameter=true primary=(0,true) additional=(255,true)
}
```

For standalone encoding, choosing the concrete value explicitly enables
code 6 in `codec.SRISMEnd.Marshal` and `codec.SRISMResponse.Marshal`.
Use `codec.ParseSRISMEndWithProfile(data, profile)` for an accepting End
or `env.SRISMResponseWithProfile(profile)` on an already bound dialogue.
`codec.InspectSRISMWithProfile` uses the same rules for diagnostics.
The unqualified decoders still return `codec.ErrComponent` on local 6.

## Wire rules

[TS 29.002 V17.3.0](https://www.etsi.org/deliver/etsi_ts/129000_129099/129002/17.03.00_60/ts_129002v170300p.pdf)
and [V19.1.0](https://www.etsi.org/deliver/etsi_ts/129000_129099/129002/19.01.00_60/ts_129002v190100p.pdf#page=457)
agree in §§12.1, 17.6.5, 17.6.6 and 17.7.7. Operation 45 permits
absentSubscriberSM. Its optional SEQUENCE uses the following fields
in ASN.1 order.

| Field | Local treatment |
| --- | --- |
| Primary INTEGER | Optional unsigned value 0–255, including explicit zero. Alone it can describe either domain. |
| ExtensionContainer | Preserve empty container and PCS presence. Follow the [extension rules](srism-fields.md#standards-and-upstream-review). |
| Additional [0] | Optional 0–255. With both diagnostics present the primary is non-GPRS and the additional is GPRS. |
| IMSI [1] | TBCD with 6–15 decimal digits under the existing mapkit IMSI rules. Required in the UNRI-clear case above. |
| Requested retransmission time [2] and user identifier alert [3] | Reject both on SRI. §12.9.3 assigns their use to MT forwarding. The MT request budget and [relay error type](../codec/forward_error.go) remain separate. |

At the outer parameter tail the SRI decoder admits unknown context-specific
additions beyond [3] after BER checks. A misplaced ENUMERATED diagnostic
from code 1 fails. Ignored additions set `Extensions.Ignored` and prevent
implicit retransmission with `ErrIgnoredFields`. Use inspection for bounded
omission metadata. Code 29 belongs to the consuming product. No numeric
error escape, fallback lookup or other [deferred H3 error](roadmap/v0.3.0.md#k12--gateway-v3-absentsubscribersm)
is included.

## Verification

The [fixed frames](../codec/testdata) use the pre-existing synthetic
Gateway v3 AARE, DTID `0012a007` and Invoke 7. Continue adds OTID
`00be01`. The twelve new frames were assembled separately from the
encoder. The code 1 controls are `unknown.hex` and `continue-error.hex`.
The [codec tests](../codec/srism_absent_test.go) compare both encoding and
decoding to the original octets. Lengths below include the TCAP header.

| `sri6-` and `sri6-continue-` suffix | Parameter hex | End / Continue octets |
| --- | --- | --- |
| `absent.hex` | omitted | 62 / 67 |
| `empty.hex` | `3000` | 64 / 69 |
| `zero.hex` | `3003020100` | 67 / 72 |
| `max.hex` | `3004020200ff` | 68 / 73 |
| `dual.hex` | `3007020100800200ff` | 71 / 76 |
| `imsi.hex` | `3015020200ff3002a100800100810800010100000040f2` | 85 / 90 |

Use OpenSSL to inspect the full BER structure independently. The
negative cases replace the component tail in the fixed End while
preserving the enclosing lengths.

```sh
for f in codec/testdata/sri6-*.hex codec/testdata/unknown.hex codec/testdata/continue-error.hex; do
  xxd -r -p "$f" | openssl asn1parse -inform DER -i
done
export GOWORK=off GOTOOLCHAIN=local GOPROXY=off MAPKIT_SCTP_LOOPBACK=0
go test -mod=readonly -race -count=100 -shuffle=on -run '^TestSRISMAbsent' . ./codec
go test -mod=readonly ./codec -run='^$' -fuzz='^FuzzAbsentSRISM$' -fuzztime=60s -parallel=2
```

The [public matrix](../srism_absent_test.go) runs ten scenarios each
way over Memory and [two separate Linux processes](../sigtran_srism_linux_test.go)
on ASP/SGP and IPSP Single Exchange. Each association has three policies.
Check direct End, acceptance followed by End, terminal Continue with
closure, Abort, Reject and deadline expiry. Compare 12 Start transaction
identities per association. [Ingress injection](../srism_absent_ingress_test.go)
checks refusal before acceptance and retention only until the empty End.
Memory races enforce one outcome and release of both owners.

The local Go 1.27.5 linux/amd64 worktree at base `ec238d9` has
[Go source digest](sigtran-ipsp.md#reproduction-and-results)
`0836d29d49f72d90157bf6b6c923cefb6213345236bbc4be0ed2812a9893405f`.
The API inventory retains all 636 K11 declarations and adds 16 default
and one tagged declaration. Reuse the [external module export](sigtran-evidence.md#verification)
to run unmodified v0.1.0 and v0.2.0 clients and build the current consumer.
Run the following only in an [isolated guest](validation.md#isolated-linux-evidence)
with native SCTP on loopback.

```sh
MAPKIT_SCTP_LOOPBACK=1 GOMAXPROCS=2 GORACE='atexit_sleep_ms=0 halt_on_error=1' \
  /consumer.test -test.v -test.timeout=175s -test.run '^TestSIGTRANLoopbackSRISM'
```

Require both profiles in the external run and all 26 top-level
`^TestSIGTRANLoopback` cases in the repository run on three clean boots
without skips or races. Both endpoints use the same library. Independent
peer interoperability and the product's I5 decision remain unverified.
