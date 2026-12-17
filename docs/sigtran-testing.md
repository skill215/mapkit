<!--
SPDX-AI-Disclosure: ai-generated
SPDX-AI-Model: GPT-6
SPDX-AI-Provider: OpenAI
SPDX-AI-Scope: K4 transport source review, test isolation and acceptance criteria.
SPDX-AI-Date: 2026-12-17
-->

# K4 transport review and test decision

**Decision · 2026-12-17.** Keep the [memory link](../memory.go) as the
default. Use the optional [Linux pair](#k43--linux-loopback) only on
an isolated kernel. All six MAP operations passed in both directions in
a disposable guest. See the [validation record](validation.md#k44--procedure-matrix)
for the exact scope. Independent peer validation remains separate.

## Reviewed dependencies

K4.2 pins the SCCP and M3UA revisions below with go-pointcode
`53f963a604bd` in [go.mod](../go.mod). The [offline checks](validation.md#offline-sigtran-checks)
exercise their codec packages. K4.3 pins the SCTP binding used by
the upstream endpoint. Both remain outside the default build. All
three reviewed snapshots declare Go 1.26 and retract earlier tags.

| Module and inspected commit | Consequence for mapkit |
| --- | --- |
| [go-sccp](https://github.com/gomaja/go-sccp/tree/6414df072e0ceffa03b3060e083d7e7941d89bb5) | The codec and connectionless stack perform no network I/O. Start with one UDT. The stack can also segment, so enforce the chosen message type and encoded size explicitly. Keep returned messages separate from TCAP input. |
| [go-m3ua](https://github.com/gomaja/go-m3ua/tree/184d9ca3a994110b8882fa5245247bcf9cfd9ec9) | Configure ASP and SGP roles, a static Application Server (AS) and an explicit congestion method. This revision requires the go-sctp revision below. |
| [go-sctp](https://github.com/gomaja/go-sctp/tree/2d7d4d9cb936a9175560cc0e345527b8742dff20) | The Go binding uses the Linux kernel SCTP socket interface. Isolate the dependency behind the optional transport. Keep default builds and tests usable without SCTP. |

Review the [one-to-one socket interface](https://www.rfc-editor.org/rfc/rfc6458.html#section-4),
[M3UA ASP activation](https://www.rfc-editor.org/rfc/rfc4666.html#section-4.3.4.3)
and [destination availability](https://www.rfc-editor.org/rfc/rfc4666.html#section-4.5)
as separate steps. In this snapshot, [Association.WriteData](https://github.com/gomaja/go-m3ua/blob/184d9ca3a994110b8882fa5245247bcf9cfd9ec9/datatransfer.go)
checks activation and the AS binding but leaves destination selection to
its caller. Track destination availability and the allowed SCCP route
before admitting a request. A successful local write cannot complete an Invoke.

## K4.1 · Socket-free transport

The current [sender contract](../internal/link/link.go) copies bytes into
a bounded queue. [Begin](../node.go), [responses](../inbound.go) and
[caller Abort](../internal/dialogue/table.go) can submit while holding
protocol locks. Keep blocking network work in the transport worker.

The [local peer lifecycle](../connection.go) now serves both memory pairs
and an [internal transport](../transport.go) attached to a single Node.
The [test driver](../transport_test.go) blocks until the test supplies
a frame, acknowledges a write or interrupts the driver. This exercises
the two workers and cleanup using synthetic TCAP bytes.

| Event | Required behavior |
| --- | --- |
| Attach | Check the peer name, route, depth and duplicate peers under local admission rules. Driver ownership transfers on success. |
| Submit | Copy into a bounded FIFO. Only the writer calls the blocking driver. A full queue fails the affected submission. |
| Read | Match the configured peer, route, association and epoch exactly before TCAP decoding. Count mismatches as dropped. |
| Read or write failure | Retire the affected generation. Complete outstanding calls once, expire inbound handles and release transactions waiting for End. |
| Close | Interrupt both workers outside the protocol locks. Join them and release queue references before returning. |
| Reconnect | Assign a new local generation. Reject late frames even if the driver reuses its path metadata and the TCAP identifiers match. |

See the [socket-free checks](validation.md#socket-free-transport-checks)
and [lifecycle benchmark](benchmarks.md#transport-lifecycle). The path
labels are synthetic. The Linux driver derives them from
validated wire addresses, provisioning and the association epoch in
[DATA metadata](https://github.com/gomaja/go-m3ua/blob/184d9ca3a994110b8882fa5245247bcf9cfd9ec9/dataread.go).
An observed epoch change retires the path. Reconnection, subscriber
lookup and route selection policy stay in the application.

## K4.2 · Offline wire adapters

The [offline example](../examples/sigtran/main.go) wraps an SRI-SM
Begin, checks a static route and separates a returned message. The
wire adapters enforce a narrowband single-message size budget and
preserve network appearance and routing context presence.

## K4.3 · Linux loopback

The [public constructor](../sigtran_linux.go) and [driver](../sigtran_driver_linux.go)
require Linux and the `mapkit_sctp` build tag. The API connects two
in-process nodes through a real kernel SCTP association on `127.0.0.1`.
Each end binds one ephemeral IPv4 port. There is no parameter for
a remote host. Use this profile for local integration tests.

### Application contract

1. Create two nodes with distinct IDs. Pass the ASP first and the SGP
   second. Neither transport role assigns an SMS business role.
2. Provide one `SIGTRANLoopbackConfig` with a depth of 1–65536 and
   a [route](sigtran.md) from the ASP to the SGP. Use distinct ITU
   point codes, NI 0–3, an explicit Routing Context and an optional
   Network Appearance. Zero and absence remain distinct. The other
   direction swaps both point codes and both SCCP addresses. The
   capability set applies to both peer handles.
3. Call `ConnectSIGTRANLoopback` with the **link lifetime** context.
   Use separate shorter contexts for individual MAP requests.
   Invalid configuration or duplicate remote names return `ErrConfig`.
   Stopped nodes return `ErrClosed`. Transport setup errors match
   `ErrTransport`. Cancellation during setup returns the context error.
4. Use `pair.Peers()` to obtain the ASP-side and SGP-side handles, in
   that order. Use the existing request, `Receive` and `Serve` APIs.
   The [example](../examples/loopback/main_linux.go) uses `OnSRISM`
   with synthetic data. An application such as mapsim can keep the same
   handler on its memory and loopback links. It supplies the subscriber
   result, routing policy and retry decisions.
5. Stop and join application workers and call `pair.Close()` before
   reconnecting. The pair joins both link generations. Repeated calls
   are safe. An earlier peer cannot submit on a later association.

### Admission and failure behavior

| Check | Behavior |
| --- | --- |
| SCTP | Check for the registered stack through procfs before opening sockets. Verify the two port pairs and kernel ESTABLISHED status on both sides. Failed dial closes the listener to release a blocked Accept. |
| M3UA | Use one static, loadsharing AS and the national congestion profile without priorities. Require ASP-ACTIVE on both associations and AS-ACTIVE at the SGP. The ASP endpoint resolves one provisioned SG, SGP and AS. |
| Destination | The SGP advertises its synthetic DPC using DAVA. Require a received, exact, non-pending report at the ASP, including scope, association and epoch. This conservative loopback policy gates both directions on that evidence. Unknown, restricted and unavailable states fail closed. |
| Attachment | Allow five seconds after handshake for readiness. Recheck node admission under both locks before publishing either peer. `Status()` is a diagnostic snapshot. |
| Submission | Encode class 0 UDT with return on error. Use MP and SLS zero and let gomaja select a nonzero DATA stream. Reject a TCAP payload over `sigtran.MaxPayload` before enqueue. The affected operation reports `ErrTransport` and other dialogues stay active. |
| Ingress | Check the association, epoch, resolved AS, exact wire scope, stream, SI, NI, OPC, DPC, priority, SLS and full SCCP addresses. Invalid frames increment the receiving node's Dropped count. Matching UDTS increments the pair's Notices count and leaves Invoke completion to the normal response or deadline. |
| Loss | Recheck eligibility on reads and writes and sample it every 20 ms while idle. Link cancellation, disconnect, observed epoch change, AS loss or destination withdrawal retire the pair. Outstanding calls and undecided handles fail with `ErrTransport`. No automatic replay occurs. |

The live API consumes gomaja's decoded DATA metadata. It does not
provide raw parameter preservation, global title translation, arbitrary
peer connectivity, live restart recovery or SCTP multihoming. The
upstream endpoint has a package-wide asynchronous logger. Mapkit
leaves its settings alone. Expect M3UA status lines on standard error.
Use synthetic data only.

## K4.4 · Procedure coverage

The [kernel suite](../sigtran_procedures_linux_test.go) uses the same
[synthetic requests and replies](../procedure_matrix_test.go) as the
memory tests. In test names, Forward means the ASP initiates the MAP
dialogue and Reverse means the SGP initiates. Each side uses the same
provisioned route for all operations. The routing label and SSNs are
test fixtures. They do not prescribe MSC, HLR or gateway deployment.

For each operation both peers use `Start…` and `Receive`. A successful
MAP ReturnError exchange yields the exact application error in the
typed reply with a nil Go error. Closing the association with active
calls instead yields `ErrTransport` and no MAP reply. A separate pair
enables `SMServingNodeLists` to exercise Release 19 delivery reports.
See the [procedure matrix](validation.md#k44--procedure-matrix) for
the selected error parameters, cleanup checks and run commands.

## Acceptance by layer

| Layer | Required evidence |
| --- | --- |
| Offline | Independent SCCP UDT and M3UA DATA fixtures. Verify called and calling addresses, routing label, AS scope and exact TCAP bytes. Use the actual address overhead to test the largest fitting payload and the next byte. Reject oversize input before sending. |
| In memory | Simulate association up with an inactive AS, an active AS with an unknown or unavailable destination, a mismatched SCCP route and a valid route. Verify that only the last admits traffic. A returned UDT must never dispatch as a new MAP request. |
| Linux loopback | On an isolated Linux kernel with native SCTP, use synthetic routes, loopback-only addresses and an ephemeral listener. Confirm SCTP, AS activation and destination readiness separately. Start with SRI-SM, then exercise each advertised operation initiated from each side. Check notices, loss of routing, disconnect, fresh association, stale frames, deadlines and shutdown under race detection. |
| Independent peer | Use a separately authorized lab and record sanitized evidence by operation and role. Two mapkit endpoints, even in separate processes, provide loopback evidence only. |

## Isolation and skip criteria

- Never probe SCTP sockets or change kernel modules on a host that may
  run an incompatible stack. Use a separate kernel for the Linux tests.
  Keep configuration changes, module loading and external endpoints out
  of the test harness.
- Treat a fresh connection after close and a restart of a live association
  as distinct cases. The [upstream listener notes](https://github.com/gomaja/go-m3ua/blob/184d9ca3a994110b8882fa5245247bcf9cfd9ec9/config.go)
  describe a dependency on the listener namespace's PR-SCTP setting
  during restart. Defer that case if the setting conflicts with the
  selected reliability policy. Do not change host settings to force a pass.
- Keep socket tests opt-in. Record the reason when the suite is disabled
  or the kernel cannot provide the required interface. Once prerequisites
  hold, a failed handshake, blocked shutdown or failed assertion is a
  test failure. Update the [evidence matrix](validation.md#evidence-matrix)
  only for cases that actually ran.
