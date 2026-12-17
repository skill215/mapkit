<!--
SPDX-AI-Disclosure: ai-generated
SPDX-AI-Model: GPT-6
SPDX-AI-Provider: OpenAI
SPDX-AI-Scope: K3.1 SMS transfer and MAP relay adapter contract, constraints and evidence.
SPDX-AI-Date: 2026-12-16
-->

# SMS payloads and MAP relay fields

K3.1 provides offline encoders and decoders. A [runnable example](../examples/sms/main.go)
prepares MT and MO payloads and verifies each of the three MAP fields.
Run `go run ./examples/sms` from the repository root. The example opens
no connection. [MT-ForwardSM and MO-ForwardSM](forward-sm.md) bind
these fields to their own MAP contexts, results and errors.

## Choose an input

Use [sms.Fields](../sms/sms.go) for a new message. A TP address belongs
to the short message. The MAP relay addresses and any SCCP addresses
have separate roles.

| Direction | TPDU | Address | Required or direction-specific fields |
| --- | --- | --- | --- |
| `sms.MT` | SMS-DELIVER | TP-OA, the sender | Supply `Timestamp`. `MoreMessages` inverts TP-MMS. `LoopPrevention` controls TP-LP. |
| `sms.MO` | SMS-SUBMIT | TP-DA, the recipient | `Reference` sets the first TP-MR. `RejectDuplicates` and `Validity` are optional. |

Both accept PID, DCS, a user data header, reply path and the direction's
status report flag. Use an explicit TOA octet, decimal digits without
a plus sign (up to 20 digits), or an alphanumeric value with TOA
`0xd0` (up to 11 GSM septets). The library checks the selected shape.
The application supplies all addresses and decides how to route.

| Input | API | Contract |
| --- | --- | --- |
| UTF-8 text | `fields.EncodeText(text)` | Select `sms.GSM7` or `sms.UCS2`. Unrepresentable text fails. No fallback or substitution. |
| Binary user data | `fields.EncodeBinary(data)` | Select `sms.Binary`. The adapter builds the header and TPDU. |
| Encoded TPDU | `sms.Parse(direction, raw)` | Supply one complete DELIVER or SUBMIT, without an SMSC prefix or RP envelope. The direction must agree with TP-MTI. |

The first two APIs return one or more owned segments. An empty payload
still produces one TPDU. The raw path never resegments. `TPDU.Bytes()`
copies the original octets. `Decode()` returns a fresh `sms.Segment`
including owned header data and either text or binary data. Call
`segment.DCS.Alphabet()` to distinguish even empty payloads. An application
can share a TPDU across goroutines. Keep input slices stable during calls.

The DCS subset is the uncompressed general group with GSM default and
extension tables, 8-bit data or strict UCS-2, including explicit message
classes. Compressed data, national language shifts, reserved codings,
surrogates, reports and commands are outside this profile. PID is
preserved as an octet. The adapter makes no service decision from PID.

## Numbering and capacity

Choose `ConcatRef` for each logical message. Zero is valid. `Concat16`
selects 16-bit references independently of their value. No counter or
reassembly cache is shared. On SUBMIT, part i uses
`(Reference + i - 1) mod 256`. The application allocates references
across sends and manages retries and any assembly lifetime.

| Alphabet | Single | Per part with 8-bit ref | Per part with 16-bit ref |
| --- | ---: | ---: | ---: |
| GSM 7-bit septets | 160 | 153 | 152 |
| UCS-2 characters | 70 | 67 | 66 |
| Binary octets | 140 | 134 | 133 |

The table assumes no other header. A GSM extension character occupies
two septets and stays in one part. Additional IEs reduce the available
space. Supply their IDs and data in `Header`, excluding UDHL, IE lengths
and concatenation IEs. The adapter adds concatenation only when needed.
Decoding exposes it via `ConcatRef`, `Concat16`, `Part` and `Total`.
Part numbers start at one. Both counters are zero for a standalone TPDU.
A message requiring more than 255 parts fails without partial output.
Other IE contents are opaque. Use `Bytes()` for exact header ordering.

## Time and validity

Supply whole seconds, a year from 1970 through 2069 and a time zone
offset in quarter hours. The two-digit year follows the pinned adapter's
pivot. For SUBMIT the zero `sms.Validity` omits TP-VP. Relative validity
uses `Duration`, absolute uses `Time`, and enhanced uses `Indicator` and
the corresponding duration. Enhanced indicator extensions are unsupported.
A duration such as six minutes fails because the relative wire value
would round down. The adapter never reads the wall clock.

## Relay choices and presence

[codec](../codec/relay.go) exposes each field separately. Each
`MarshalBER` encodes one field. The matching `ParseSMRPDA`, `ParseSMRPOA`
and `ParseSMRPUI` require one complete BER value.

| Field | Alternatives or contents |
| --- | --- |
| `codec.SMRPDA` | IMSI [0], four-octet LMSI [1], service centre [4], explicit NULL [5] |
| `codec.SMRPOA` | MSISDN [2], service centre [4], explicit NULL [5] |
| `codec.SMRPUI` | SignalInfo, 1–200 octets when present |

Set one address field with `codec.Some` or set `NoAddress: true` for
the NULL alternative. `Present()` distinguishes each from an omitted
field. Encoding an unset or conflicting choice fails. This subset uses
the existing decimal MAP address profile and its 15-digit limit.

`codec.NewSMRPUI(raw)` copies only the SignalInfo contents. This preserves
opaque data, including a result payload outside the DELIVER/SUBMIT
subset. To interpret a request, call `ui.TPDU(sms.MT)` or
`ui.TPDU(sms.MO)`. Standalone fields cannot decide whether a specific
combination is permitted in a first or subsequent transfer. Operation
rules and complete MT/MO arguments are covered in [K3.2](forward-sm.md).

Use `errors.Is` with `sms.ErrDirection`, `sms.ErrField`, `sms.ErrCoding`,
`sms.ErrSize`, `sms.ErrMalformed` and `codec.ErrParameter`. Errors omit
addresses, identifiers and user data. Do not log raw values.

## Adapter review and sources

- [TS 29.002 V19.1.0](https://www.etsi.org/deliver/etsi_ts/129000_129099/129002/19.01.00_60/ts_129002v190100p.pdf)
  §§7.6.8 and 17.7.6 define the relay address roles and MAP-SM-DataTypes.
  The [V17.3.0 baseline](https://www.etsi.org/deliver/etsi_ts/129000_129099/129002/17.03.00_60/ts_129002v170300p.pdf#page=452)
  has the same tested alternatives. The adapter uses the generated
  CHOICE types in go-asn1 and its BER runtime.
- [TS 23.040 V19.0.0](https://www.etsi.org/deliver/etsi_ts/123000_123099/123040/19.00.00_60/ts_123040v190000p.pdf)
  §9.1.2.5 covers addresses, §§9.2.2.1 and 9.2.2.2 cover layouts,
  §§9.2.3.11–12 cover timestamps and validity, and §§9.2.3.16 and
  9.2.3.24 cover TP-UDL and UDH including concatenation.
  [TS 23.038 V19.0.0](https://www.etsi.org/deliver/etsi_ts/123000_123099/123038/19.00.00_60/ts_123038v190000p.pdf)
  §§4 and 6 cover coding groups and alphabets.
- [go-sms at c1b86051a1b3](https://github.com/gomaja/go-sms/tree/c1b86051a1b3/encoding)
  supplies TPDU layouts, segmentation, GSM packing and UCS-2 conversion.
  The low-level API allows explicit DCS and per-message counters.
  `Inspect` reports recoverable problems. The strict parser also checks
  wire stability. For example, six header octets alone consume seven
  septets. Upstream accepts TP-UDL 6 in that case. The adapter rejects
  the inconsistent length and accepts 7 with the fill bit. A local
  check covers this gap without a fork.

The [evidence matrix](validation.md) separates these offline checks from
memory operations, Linux loopback and independent peers.
