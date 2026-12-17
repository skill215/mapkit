<!--
SPDX-AI-Disclosure: ai-generated
SPDX-AI-Model: GPT-6
SPDX-AI-Provider: OpenAI
SPDX-AI-Scope: HSS and IP-SM-GW SRI-SM example, 3GPP references and simulation limits.
SPDX-AI-Date: 2026-12-16
-->

# HSS and IP-SM-GW routing for an incoming short message

Run from the mapkit root with Go 1.27.5.

```sh
go run ./examples/hss
go test -race ./examples/hss
```

The SMSC performs the SMS-GMSC role. The HSS simulator supplies the
MAP-facing HLR function. The IP-SM-GW makes a separate MAP query for the
subscriber's provisioned route. All data is synthetic and stays in the
process. The example stops before short message delivery.

## 3GPP procedure

The scenario follows [3GPP TS 23.204 V19.1.0, clause 6.4, Figure 6.4,
steps 3a–3c and Note 1](https://www.etsi.org/deliver/etsi_ts/123200_123299/123204/19.01.00_60/ts_123204v190100p.pdf#page=22).
It uses the MSISDN branch and a gateway assigned by the HSS.
[Steps 3b and 3c](https://www.etsi.org/deliver/etsi_ts/123200_123299/123204/19.01.00_60/ts_123204v190100p.pdf#page=23)
explain the two different routing results.

```mermaid
sequenceDiagram
    participant S as SMSC (SMS-GMSC)
    participant H as HSS simulator (HLR)
    participant G as IP-SM-GW
    S->>H: 3a · A · SRI-SM by MSISDN
    H->>G: 3a · A · Original Begin and return path
    G->>H: 3b · B · New SRI-SM for the same MSISDN
    H-->>G: 3b · B · Subscriber IMSI and serving MSC number
    G-->>S: 3c · A · MT Correlation ID and gateway number
```

| Observation | IMSI field | Network Node Number |
| --- | --- | --- |
| B received at the IP-SM-GW | `001010000000042` | `99900003` (MSC) |
| A received at the SMS-GMSC | `001019000000001` (MT Correlation ID) | `99900004` (IP-SM-GW) |

The gateway retains the underlying result under a single synthetic MT
Correlation ID for the lifetime of this run. The identifier occupies the
IMSI field of A's result. It is independent of TCAP transaction IDs and
the optional MAP CorrelationID parameter. The example has no production
identifier allocator, retention timer or MT-ForwardSM operation.

[3GPP TS 29.002 V19.1.0](https://www.etsi.org/deliver/etsi_ts/129000_129099/129002/19.01.00_60/ts_129002v190100p.pdf)
defines the MAP service in §12.1 and the SMS data types in §17.7.6.
Compare the V17.3.0 baseline for the [service and directions](https://www.etsi.org/deliver/etsi_ts/129000_129099/129002/17.03.00_60/ts_129002v170300p.pdf#page=238),
[parameter use](https://www.etsi.org/deliver/etsi_ts/129000_129099/129002/17.03.00_60/ts_129002v170300p.pdf#page=241)
and [RoutingInfoForSM-Res](https://www.etsi.org/deliver/etsi_ts/129000_129099/129002/17.03.00_60/ts_129002v170300p.pdf#page=450).
This is ordinary MT routing, so §12.1.3 requires the IMS Node Indicator
to be absent outside T4 device triggering. A number alone cannot prove
which role it represents.

## How the example works

- **A, original query.** The [driver](main.go) builds a Gateway v3
  SRI-SM Begin. In [hss.forward](flow.go), the HSS reads the MSISDN,
  selects the assigned gateway and transfers an owned copy of the exact
  bytes and a direct reply callback. The handoff happens before local
  dialogue admission. Calling `SendRoutingInfoForSM` on this path would
  create an extra dialogue. The HSS sends no End for A.
- **B, gateway lookup.** The gateway calls
  `Peer.SendRoutingInfoForSM` over a bidirectional `ConnectMemory` link.
  The HSS runs `Node.Serve` with `Handlers{OnSRISM: h.onSRISM}`.
  It checks the configured peer before looking up the subscriber. Note 1
  prevents a forwarding loop. This path never consults the assignment
  table, even for a subscriber assigned to the same gateway. The handler
  uses `in.Respond` to return the provisioned IMSI and MSC address on B.
- **A, direct response.** The gateway constructs a fresh result with
  just its own number and MT Correlation ID. The SMS-GMSC checks the
  approved gateway, the original transaction ID octets and the Invoke ID
  before accepting one End. The two dialogues have separate owners.
  Their numeric identifiers need not differ in general.

For a missing record on B, this example passes `UnknownSubscriber`
back on A and creates no correlation. Missing gateway assignments,
information-only queries, T4 and MSISDN-less delivery are outside this
scenario. Unrecognized peers on the dedicated lookup link receive no
subscriber data.

## Scope of the simulation

The two paths have different evidence. A uses the public standalone
codec and local function calls to model transfer and direct return. B
exercises real mapkit transaction and handler code on a memory link.
The [tests](main_test.go) verify byte preservation, independent lookups,
one direct response and the different results seen by the two recipients.

The isolated endpoints and approved gateway object model trusted paths.
A future wire integration needs verified origin and return addressing.
This example implements no general transparent forwarding API, SCCP,
M3UA or SCTP. No external HSS or gateway is contacted.
