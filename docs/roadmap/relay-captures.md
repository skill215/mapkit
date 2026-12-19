<!--
SPDX-AI-Disclosure: ai-generated
SPDX-AI-Model: GPT-6
SPDX-AI-Provider: OpenAI
SPDX-AI-Scope: Sanitized offline relay observations, packet correlations and candidate compatibility checks.
SPDX-AI-Date: 2026-12-19
-->

# IP-SM-GW and SMS-FW relay captures

**2026-12-19 · Offline evidence for [v0.3.0](v0.3.0.md#independent-gateway-qualification).**
The gateway traces demonstrate ordinary MO and MT with the first Invoke
in Begin. The relay DATA on the SMSC-facing leg omits RC **both ways**.
The second leg uses different scopes. The [live management check](../validation.md#independent-hd-management)
alone cannot identify the DATA profile. Keep the live test on hold.

| Reference | Input | Capture date | Frames | M3UA DATA |
| --- | --- | --- | ---: | ---: |
| F | `fallback_mt_isg_20260903_095306.pcap` | 2026-09-03 | 76 | 19 |
| R | `reg_mo_isg_20260903_093838.pcap` | 2026-09-03 | 1,181 | 1,073 |
| W | `Merged.pcap` (SMS-FW) | 2025-08-11 | 24 | 24 |

Frame numbers start at one. A suffix such as F30.2 selects the second
SCTP DATA chunk in one frame. G denotes the gateway capture endpoint,
S the SMSC-facing peer and H the peer answering HLR and CS-side traffic.
These are observed roles. No assumption ties a capture to the deployed
build or to the currently authorized association. W merges multiple
endpoints. Keep capture files and identifying values outside the repository.

## F · Successful CS fallback

```mermaid
sequenceDiagram
    participant U as SIP side
    participant G as IP-SM-GW
    participant S as SMSC side
    participant H as HLR / CS side
    U->>G: F26 MO SUBMIT
    G->>S: F28 MO Begin 46
    S-->>G: F30.1 MO End result
    S->>G: F30.2 SRI-SM A
    G-->>U: F31 RP-ACK for MO
    G->>H: F35 SRI-SM B
    H-->>G: F36 Result and Invoke 63
    G-->>S: F38 Result for A
    S->>G: F39 MT Begin 44 with LMSI
    G->>U: F41 RP-DATA with DELIVER
    U-->>G: F44 RP-ERROR 111
    G->>H: F48 New MT Begin 44 with IMSI
    H-->>G: F49 CS End result
    G-->>S: F51 Original MT End result
```

- F13–23 include two registration exchanges and two ReadyForSM requests.
  F26 and F28 contain the same SUBMIT. The MO has no IMSI. Its End is a
  bare ReturnResultLast after 72 ms. F31 matches the MO RP reference.
- F30.2 and F35 have distinct OTIDs. The query fields match. Between
  F36 and F38 the returned IMSI and node change, while LMSI is retained.
  F39 selects the F38 node and uses the F38 LMSI in SM-RP-DA with the
  returned IMSI in the MAP-OPEN destination reference. A linked sender
  must preserve **both** parts of this observed address form.
- F41 and F44 share an RP reference. F42 is SIP 200, followed by the RP
  failure. F48 starts 143 ms after F44 with a fresh TID, the F36 IMSI
  in SM-RP-DA and the F36 node as called GT. F39, F41 and F48 carry the
  same DELIVER octets. F49 answers F48. F51 answers F39 after 1.258 s
  overall. The two Invokes use the same numeric ID on different dialogues.
- F53–58 query the MO originator after delivery. The first SRI requests
  STATUS-REPORT and the second selects DELIVER. F60 and F62 contain
  the same STATUS-REPORT with the original SUBMIT reference and recipient.
  F63 is SIP 200. No corresponding RP completion or MAP End for F60
  appears before capture end. Keep that outcome open.

## R · MO result and later errors

| Frames | Observation |
| --- | --- |
| R423–436 | Two registration exchanges, two ReadyForSM requests and their responses. |
| R432–439 | SIP MESSAGE and 202. R437 and R439.2 contain the same MO Begin, SCTP verification tag and TSN. The SUBMIT matches R432. IMSI is absent. Count one stimulus. |
| R446.1 and R447 | A successful MO End matches R437 after 214 ms. The same TCAP End appears on the other leg at R447. The capture alone does not establish why. |
| R446.2, R450, R452, R459 | A new SRI Begin shares a packet with the MO End. Its OTID equals the End's DTID. Direction, operation and ownership distinguish them. The two queries and result substitutions follow the F pattern. |
| R462.2, R464–465 | MT Begin with LMSI and MAP-OPEN IMSI from R459. Its DELIVER matches SIP RP-DATA. SIP returns 200. |
| R870–871 | RP-ERROR 41 is network-to-mobile with the **MO** reference about 15.064 s after R432. It has a different reference and direction from the response required for R464. |
| R1121.2 | The R462.2 MT ends with MAP systemFailure 34 after 38.011 s. No matching CS retry was identified. |

Another 1,059 MO Begin observations span R1–1181. Their TCAP bytes
are identical and their SUBMIT and service centre differ from R432's
transaction. There are 1,028 distinct directional SCTP tag/TSN keys
in this group. The repetition cannot be explained solely by duplicate
TSNs. The cause and number of original application submissions are
unknown. Keep this group separate from the selected MO.

## W · SMS-FW and the K13 decision

All four MO Begins carry IMSI, request a status report and use MO Relay
v3 local 46. They share the origin, destination and service centre.
The differences in the captured TCAP bytes are confined to transaction
ID octets, TP-MR and the final TPDU octet. No configuration or product
logs identify the cause of the distinct outcomes.

| MO | Recipient delivery | Report back to originator |
| --- | --- | --- |
| W1–2, success | W3–4 SRI-SM, W5–6 MT DELIVER and result | W7–8 SRI-SM, W9–10 MT STATUS-REPORT and result |
| W11–12, systemFailure 34 after 17.004 s | No corresponding query observed | No corresponding report observed |
| W13–14, success | W15–16 SRI-SM, W17–18 MT DELIVER and result | W19–20 SRI-SM, W21–22 MT STATUS-REPORT and result |
| W23–24, systemFailure 34 after 17.004 s | No corresponding query observed | No corresponding report observed |

W3 and W15 select DELIVER. Their query digits differ in prefix from
the SUBMIT destination and share the last nine digits. All four SRI
results supply the IMSI and called GT of the ensuing MT. W7 and W19
target the MO originator **after** the DELIVER result and select
STATUS-REPORT. W9 and W21 match the earlier SUBMIT reference and
recipient, with TP-Status zero. All four queries use Gateway v3 local
45. There is no phase 1 SRI or local 58 sendIMSI in W. This supports
report routing and leaves the [S2 reopening criteria](k13-legacy-lookups.md#when-to-reopen-runtime-implementation)
unmet. It also supplies no evidence that a fresh MO without IMSI is
needed from mapkit.

## DATA and address profiles

Counts are observations, including repeated chunks. RC 0 is present on
the wire. Absent indicates no TLV. NI is 2, SI is SCCP and all observed
DATA streams are nonzero. These files contain no ASPAC exchange from
which to derive an activation rule.

| Direction | F | R | W | RC | NA | MP |
| --- | ---: | ---: | ---: | --- | --- | --- |
| G → S | 4 | 547 | | absent | 8 | 0 |
| S → G | 5 | 519 | | absent | 8 | 0 |
| G → H | 5 | 4 | | absent | 8 | 0 |
| H → G | 5 | 3 | | 0 | 8 | 4 |
| W, both directions | | | 24 | absent | absent | 0 |

- **K9.** The SMSC-facing path needs evaluation of omitted DATA RC in
  both directions. The H-facing path has asymmetric RC. An inbound-only
  exception cannot reproduce both. Assess management and DATA separately
  with a single, unambiguous AS and precise NA presence. Keep the frozen
  defaults and never infer omitted RC from zero.
- **K10.** F39 and R462.2 address SSN 8. F51 and R1121.2 use the same
  GT with calling SSN 6. Their other party reverses exactly. Configure
  both directions explicitly. The selected MO pair reverses exactly.
  W has some response point codes different from the reversed request
  pair. Do not infer one usable association from a merged file.
- **K8 and test scope.** The F and R gateway SRI pairs use separate
  transactions. This proves neither an original-Begin transfer nor the
  full I3 topology. Require the actual SRI answer, matching LMSI or
  IMSI form, authorized node, MT dialogue pair, RP outcome and gateway
  evidence for each separately approved case.

## Candidate checks

Offline Linux amd64, Go 1.27.5, mapkit worktree based on `ec238d9`.
The [Go source digest](../sigtran-ipsp.md#reproduction-and-results) was
`bba2b6e10e7f678ab3faaf841f4d496fd50b730482e2e3ad630ec34fe8cbb324`.
No network client was started. No capture was replayed.

1. Inventory with TShark 4.6.6, name resolution disabled. Read Linux
   cooked v2 for F and R and v1 for W. Count each complete SCTP DATA
   chunk with PPID 3 individually. Check M3UA TLV presence and length.
   For duplicates compare endpoints, verification tag, TSN and bytes.
2. Use the UDT pointers to extract TCAP independently of strict route
   admission. Match exact TID octets and signed Invoke ID within the
   observed direction, parties and original application context. Use
   TPDU equality, RP direction/reference and SRI fields to join legs.
3. Pass all 1,116 DATA messages to [ParseData](../../sigtran/data.go)
   and their independently extracted TCAP payloads to
   [ParseEnvelope](../../codec/envelope.go) and the corresponding
   typed Begin or response parser. Bind each response to the original
   procedure. Keep these two results separate from runtime dispatch.

| Layer | F | R | W |
| --- | ---: | ---: | ---: |
| Offline DATA parsed | 14/19 | 1,070/1,073 | 16/24 |
| Typed MAP parsed independently | 14/19 | 1,070/1,073 | 22/24 |

### Isolated differences

Diagnostic controls below changed copies in memory only. They identify
where the candidate rejects the sample. They confer no authority to
modify wire traffic or relax admission.

| Original observation | Candidate behavior and control |
| --- | --- |
| F18, 23, 36, 49, 55 and R431, 436, 452 have MP 4 | `ErrData` at the two-bit priority check. Changing only MP to 0 permits all eight DATA decodes. The rejection applies when consuming this peer's traffic. A simulator acting as H can send a supported MP. |
| W1, 8, 10, 11, 13, 20, 22, 23 have UDT variable fields ordered calling, data, called | `ErrSCCP`. The three pointers select contiguous, non-overlapping fields. Reordering just these fields and updating the pointers to called, calling, data permits all eight decodes. Review [canonical parsing](../../sigtran/sccp.go) separately from RC. |
| F17/22 and R430.1/.2 propose ReadyForSM context 24.3. F18/23 and R431/436 accept context 20.3 | `ErrDialogue` under the original ReadyForSM binding. Changing only the response context to 24.3 permits all four typed responses. Retain context validation. |
| F36/55 and R452 contain SRI result plus local 63 informServiceCentre | `ErrComponent`. Decoding only the result with adjusted lengths succeeds. The runtime has a single-component contract. Preserve evidence of the second component. |
| F60 and W9/21 carry SMS-STATUS-REPORT in MT-ForwardSM | `ErrParameter`. Direct `sms.Parse(sms.MT, ...)` also rejects those three TPDUs. The current MT relay covers DELIVER. Evaluate STATUS-REPORT separately if delivery reports are in scope. |
| Inbound MO from F and R omits IMSI | All decode. Fresh marshal rejects omission. W1/11/13/23 with supplied IMSI decode and marshal successfully. Keep K14 conditional. |
| MT DELIVER in F39, F48, R462.2, W5 and W17 | The five typed Begins decode and marshal successfully. Both LMSI with MAP-OPEN IMSI and direct IMSI are represented. All five corresponding Ends decode, including R's error 34. |

The offline [DATA parser](../../sigtran/data.go) represents missing RC.
The [default live path](../../sigtran_driver_linux.go) requires explicit RC.
[Directional IPSP](../sigtran-ipsp.md#explicit-data-rc-selection) changes
only the selected DATA RC policy. Reordered UDT fields and MP 4 stay
open compatibility questions. The isolated mapsim control reproduced
`ErrSCCP` and `ErrData` respectively. Confirm an actual receiving role
before considering either change. Preserve bounds, overlap and ambiguity
checks in any future SCCP review.
An offline decode never establishes readiness, runtime acceptance or a
product verdict. See the [scope decision](v0.3.0.md#next-decision-on-k9).
