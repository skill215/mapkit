<!--
SPDX-AI-Disclosure: ai-generated
SPDX-AI-Model: GPT-6
SPDX-AI-Provider: OpenAI
SPDX-AI-Scope: K9 integration guidance, isolated wire observations and compatibility results.
SPDX-AI-Date: 2026-12-21
-->

# IPSP Single Exchange

**v0.3.0 · K9** · [Compilable listener example](../sigtran_association_linux_test.go) · [API](api-v0.3.0.md) · [Frozen acceptance](roadmap/v0.3.0-acceptance.md)

Use `OpenAssociation` on Linux with `-tags mapkit_sctp`. This page
records the K9 single-binding baseline. See [K10 static bindings](sigtran-bindings.md)
for shared HLR and MSC services, permissions and quotas. The existing
[OpenSIGTRAN](sigtran-endpoint.md) API retains its ASP and SGP roles.
The tagged package requires a registered Linux SCTP stack. Use a separate
kernel for testing, especially on hosts running another SCTP stack.

## Explicit DATA RC selection

Use [OpenIPSPWithDataRC](../sigtran_association_linux.go) when one
static IPSP AS requires a different RC on DATA than on ASPAC. Use
`OpenAssociation` or `OpenAssociationWithSRISMProfiles` for the strict
default. All constructors take a lifetime context.
For [opt-in lookups or lab MO](sigtran-bindings.md#sharing-an-sri-route),
`OpenIPSPWithInterop` accepts the same DATA profiles as
`OpenIPSPWithDataRC`. Other constructors retain strict DATA settings.

| Local endpoint | Activation RC | Inbound DATA RC | Outbound DATA RC | DATA NA |
| --- | --- | --- | --- | --- |
| Strict IPSP | Unset override or matching R | Explicit R | Explicit R | Equal optional NA |
| HLR/CS | Explicit 0 | Absent | Explicit 0 | Explicit 8 both ways |
| SMSC | Explicit 0 | Absent | Absent | Explicit 8 both ways |

```go
// cfg already provisions IPSP Single Exchange and independent SCCP
// parties. The home binding has the required IMSI policy for local 6.
zero := mapkit.Some(uint32(0))
in := sigtran.Scope{NetworkAppearance: mapkit.Some(uint32(8))}
out := sigtran.Scope{NetworkAppearance: in.NetworkAppearance, RoutingContext: zero}
for i := range cfg.Bindings {
    cfg.Bindings[i].Inbound.Scope = in
    cfg.Bindings[i].Outbound.Scope = out
}
profiles := map[string]mapkit.SRISMProfile{"home": mapkit.SRISMRequireAbsentIMSI}
a, err := mapkit.OpenIPSPWithDataRC(ctx, node, cfg, zero, profiles)
if err != nil {
    return err
}
defer a.Close()
if err := a.WaitReady(ctx); err != nil {
    return err
}
```

For SMSC set `out := in` instead. Pass nil for legacy SRI. A zero
`mapkit.Optional[uint32]{}` activation argument keeps strict validation.
The new constructor rejects ASP and SGP even then. Every binding must
agree on the same directional pair. Omitted RC must be absent on the
wire. There is no fallback to explicit zero. These settings apply to
Begins and replies relative to the local Node. Use the complementary
wire routes on a controlled peer. HLR/CS and SMSC are not a matching pair.

[Binding evidence](sigtran-evidence.md) retains the two provisioned
routes after close. Keep the activation RC and [K12 choices](srism-absent.md)
in the caller's configuration record. They cannot be recovered from
a readiness snapshot. An enqueued frame may still be sent after Call
cancellation. The [SMSC watchdog](#interruption-and-cleanup) initiates
association shutdown after five seconds of stalled submission.
Wait for Done before reusing aliases. Neither path automatically retries.

## Provision a pair

Pick an authorized IPv4 address and port at each end. A listening
endpoint can set the remote port to zero to admit any source port
on that one IP. The dialer must know the listener's actual port.
Choose both control initiators separately from the dialer.

| AssociationConfig | Listener initiating both exchanges | Connecting partner |
| --- | --- | --- |
| Profile | AssociationIPSPSingle | AssociationIPSPSingle |
| Mode | SIGTRANListen | SIGTRANDial |
| Up | InitiateLocally | InitiateRemotely |
| Active | InitiateLocally | InitiateRemotely |
| TrafficMode | TrafficLoadshare | TrafficLoadshare |
| Local, Remote | 127.0.0.1:2905, 127.0.0.1:0 | 127.0.0.1:0, 127.0.0.1:2905 |
| SetupTimeout | 10 seconds | 10 seconds |

Each side supplies its own `[]BindingConfig` with one nonempty ID, local
service alias, remote peer alias, bounded Depth and both routes.
Use explicit RC and identical optional NA in both directions.
`mapkit.Some(uint32(0))` is present zero. Provision both calling and
called SCCP addresses on each leg. An inbound route must match the
other side's actual outbound route. Obtain both independently when
address translation is involved. For K9 behavior leave the procedure
lists nil and the limits zero. The Node's budgets remain in effect.

1. Open with a lifetime context and defer `a.Close()`. Setup starts
   asynchronously. A listener can publish `a.LocalAddr()` before it is
   ready. `WaitReady` can use a shorter context for an individual wait.
2. Select `a.Peer(id)` after readiness. The API returns `ErrNotReady`
   during setup and `ErrConfig` for an unknown ID. Both sides may
   initiate MAP operations. Follow [Call ownership](call-identity.md)
   and receive requests through `Node.Receive` as on a dedicated link.
3. Check `a.Status()` and `a.Err()` for the first locally detected loss.
   A ready state requires established SCTP, stable identity and epoch,
   both stream counts at least two, ASP Active, the exact AS Active and
   the fixed routes. The native IPSP profile requires no DAVA. Withdraw
   remains exclusive to a ready SGP. Existing ASPs still require DAVA
   covering their exact outbound DPC.
4. Closing the Peer, association or Node retires admission. Orderly
   IPSP shutdown attempts Inactive and Down for at most the smaller of
   SetupTimeout and one second. Endpoint close also interrupts a pending
   Accept. Wait for Done before reusing an alias. Reopen explicitly and
   obtain the new Peer. An in-flight write may have reached the remote
   end. The library never replays it.

## Wire observations

One static AS with one Loadshare member uses the pinned
`go-m3ua@184d9ca3a994` Single Exchange policy. Local procedures are
Automatic. Remote procedures are Explicit with no local startup calls.
Both shutdown procedures are Automatic. [Control tests](../sigtran_ipsp_wire_linux_test.go)
use a separate SCTP socket to inspect or construct the management traffic.

| Message | Observed and required boundary |
| --- | --- |
| ASPUP / ACK | Stream 0, no RC or NA. Setup can be waiting for a management response after SCTP establishment. |
| ASPAC / ACK | Stream 0, Loadshare, RC 1 on the local request and matching test ACK, no NA. No peer before activation. Missing or wrong RC in the requested ACK, incompatible traffic mode and a sole unconfigured RC could not publish a Peer. |
| DATA | Stream 1 for outgoing SLS 0. The control peer observes RC 1 and NA 7, OPC 33, DPC 44, NI 2 and the provisioned SCCP parties. Reverse traffic uses OPC 11, DPC 22 and its own parties. An otherwise valid response omitting NA increments RejectedRoutes once and leaves the Invoke pending. The correctly scoped response completes it once. |
| ASPIA / ASPDN | Orderly close emits both requests in sequence on stream 0 when the peer acknowledges them. Remote Inactive retires a pending call with ErrTransport at the AS layer. |

**Management limit.** The pin can resolve an omitted RC in a peer
activation request, accept the configured subset of a mixed request,
or apply an unsolicited Active ACK naming the configured RC. All three
cases yielded DATA scoped to the sole authorized AS. Therefore a
snapshot cannot prove the sender or every TLV of the peer exchange.
The adapter independently checks the resolved AS and actual DATA scope.
The original single-binding K9 baseline excludes stricter control
admission, asymmetric or omitted RC, Double Exchange and multiple
paths. K10 adds shared bindings. The [directional constructor](#explicit-data-rc-selection) changes DATA selection only. The original matrix used isolated peers. A later
[independent HD check](validation.md#independent-hd-management) verified
management activation with explicit RC 0. The separate synthetic relay
test demonstrates how inbound DATA without RC fails with that profile.

## Directional DATA scope

**2026-12-19 · Isolated probe, no API change.** The
[capture review](roadmap/relay-captures.md#data-and-address-profiles)
showed two different gateway legs. The pinned go-m3ua can receive and
emit both DATA patterns under one AS with explicit RC 0 on ASPAC.
The default mapkit profile requires the same explicit RC on every DATA
and both configured routes. It cannot admit either captured pair.

The [test](../sigtran_ipsp_scope_linux_test.go) opens a fresh native
IPSP Single Exchange listener for each row. A separate SCTP socket
dials it, checks ASPUP and Loadshare ASPAC on stream 0, and acknowledges
the observed RC exactly. NA is absent from management. The configured
AS key below pairs that management RC with the AS's NA. All DATA uses
stream 1, SLS 0, NI 2 and synthetic SCCP UDT with an ordered marker.

### Single AS matrix

Each cell shows **RC / NA** at the external client. A dash denotes
an absent TLV. Zero is explicitly present. The merged trace has no
activation evidence. Its two rows test different hypotheses.

| Case | AS key | DATA in | DATA out | Strict ingress | Typed send | Message send |
| --- | --- | --- | --- | --- | --- | --- |
| Explicit control | 0 / 8 | 0 / 8 | 0 / 8 | pass | pass | pass |
| SMSC | 0 / 8 | – / 8 | – / 8 | reject | missing RC | pass |
| HLR or CS | 0 / 8 | – / 8 | 0 / 8 | reject | pass | pass |
| Reverse | 0 / 8 | 0 / 8 | – / 8 | pass | missing RC | pass |
| Omit NA | 0 / 8 | 0 / – | 0 / – | reject | unknown scope | pass |
| Omit both | 0 / 8 | – / – | – / – | reject | missing RC | pass |
| Explicit zeroes | 0 / 0 | 0 / 0 | 0 / 0 | pass | pass | pass |
| Missing inbound NA 0 | 0 / 0 | 0 / – | 0 / 0 | reject | pass | pass |
| Missing outbound NA 0 | 0 / 0 | 0 / 0 | 0 / – | pass | unknown scope | pass |
| No NA configured | 0 / – | 0 / – | 0 / – | pass | pass | pass |
| Merged, explicit activation | 0 / – | – / – | – / – | reject | missing RC | pass |
| Merged, contextless activation | – / – | – / – | – / – | reject | pass | pass |
| Contextless with NA | – / 8 | – / 8 | – / 8 | reject | pass | pass |

- **Read and classify.** All 13 `ReadData` calls for the requested
  inbound patterns resolved the configured AS. The received
  `DataMessage.Scope` preserved the actual TLVs, including absence.
  The test checks the association ID, epoch, stream and payload before
  passing each observation through [driver decode](../sigtran_driver_linux.go).
  Five patterns passed this strict check. Eight produced a scope
  mismatch without exposing a payload. This is a driver check even for
  AS configurations the public constructor rejects.
- **Typed send.** The [current writer](../sigtran_driver_linux.go) uses
  `WriteDataContext` with the configured AS. The test instead asks the
  pin for the exact outbound pattern in each row. Seven succeeded.
  Four omissions returned `ErrMissingRoutingContext` and two returned
  `ErrUnknownApplicationServerScope`, all with zero bytes and
  `DataNotSent`. The peer separately verified an exact configured-key
  write after every case.
- **Message send.** `WriteSignal` with a DATA message admitted all
  13 patterns and the receiving socket observed exactly the requested
  RC and NA presence and values. The test compares the individual
  parameters, Protocol Data and ordered marker. A typed success counts
  user octets. A message success counts the encoded M3UA frame.
  Each path is tested independently. There is no production fallback
  or automatic retry.
- **Public configuration.** A canceled `OpenAssociation` call validates
  the two route scopes without opening a socket. Only three distinct
  route pairs passed validation, each with explicit RC 0 and equal NA
  (8, 0 or absent). The omit-NA and no-NA rows present the same routes
  to this constructor. It derives the latter AS and cannot independently
  set NA 8 for the former.

### Refusal controls

Wrong RC, wrong NA, an extra explicit-zero RC on a contextless AS,
an extra explicit-zero NA on an AS without NA, and omitted RC with
two active ASes (RC 0 and 1, both NA 8) were tested in both directions.
Both writer APIs refused each request before submission. The socket
sent the corresponding inbound DATA and received an M3UA ERR on
stream 0 (invalid RC, invalid NA or missing parameter). Valid incoming
and outgoing markers then crossed on the original association. The
two-AS case tests the pin only. Public K9 has one AS.

A sixth control gave `WriteSignal` a DATA RC list containing 0 and 1.
The encoder returned `params.ErrInvalidLength` before AS admission.
No DATA was submitted for this case. No peer ERR was expected. A
correctly scoped exchange still succeeded. The separate
[relay test](validation.md#controlled-data-reproduction) checks the
effect of an omitted RC on a pending MT and an inbound MO.

### Reproduce the matrix

Use Go 1.27.5 linux/amd64 and the [unchanged pin](../go.mod).
Build the race-enabled binary on the host. Run socket tests **only**
on an isolated kernel with SCTP enabled, loopback up and no other
network interfaces. The [earlier build procedure](#reproduction-and-results)
covers the loader, shared libraries and Go input digest.

```sh
export GOWORK=off GOTOOLCHAIN=local GOPROXY=off MAPKIT_SCTP_LOOPBACK=0
go test -mod=readonly -race -tags mapkit_sctp -count=100 \
  -run '^TestSIGTRANDirectionalScopeConfig$' .
go test -mod=readonly -race -tags mapkit_sctp -c -o /tmp/mapkit.test .

# In the isolated guest, with the test binary copied to /
MAPKIT_SCTP_LOOPBACK=1 GOMAXPROCS=2 GORACE='atexit_sleep_ms=0 halt_on_error=1' \
  /mapkit.test -test.v -test.shuffle=on -test.timeout=200s \
  -test.run '^TestSIGTRAN(LoopbackIPSP(Directional|Invalid|Relay)Scope|DirectionalScopeConfig)$'
```

The 2026-12-19 worktree based on `ec238d9` had Go source and test
SHA-256 `42e0ba4d2a3f69c966b9ad59928dafef801c074d982daa6f07412f1e0c2d9619`.
Three cold boots used QEMU 10.2.1 TCG, two vCPUs, 1536 MiB, Linux
6.6.114.1 and no network device. The full run replaced the selector
above with `^TestSIGTRAN(Loopback|DirectionalScopeConfig$)`. Each boot
passed 29 loopback groups and the configuration group, including all
13 directional cases and six refusal controls. No skips, race warnings
or remaining SCTP associations were observed. The shuffle seeds were
`1797655067732341920`, `1797655130696336930` and `1797655188747754730`.
The host configuration check passed 100 rounds.

The socket tests target the pin and the existing adapter independently.
The original strict profile stays unchanged. Real HD DATA and product-level
MO/MT remain outside this compatibility claim.

The [writer follow-up](roadmap/k9-directional-rc.md#what-the-pinned-writer-guarantees)
tested pressure, cancellation and peer loss. A write deadline can also
end a control exchange. An interrupted send can return zero with an
indeterminate outcome. The [reviewed declaration](roadmap/k9-directional-rc.md#provisioning-contract)
keeps the original constructors strict. See the [next decision](roadmap/v0.3.0.md#next-decision-on-k9).

## Internal HLR and CS adapter

**2026-12-19 · Private implementation.** The [association helper](../sigtran_association_linux.go)
can supply an activation RC independently of the [compiled routes](../sigtran_bindings_linux.go).
The [public opt-in](#explicit-data-rc-selection) now selects this path
with explicit activation RC 0. The original constructors still require
one common explicit RC. The [internal SMSC adapter](#internal-smsc-adapter)
uses the same AS with a different outbound scope.

| Boundary | Required or observed form |
| --- | --- |
| Activation | One static Loadshare AS with RC 0 and NA 8. ASPUP and ASPAC use stream 0. The test observed explicit RC 0 on ASPAC and echoed it in the ACK. Neither carried NA. |
| Incoming DATA | The resolved AS must equal the configured key. The RC flag must be clear with no values. NA must be present with value 8. The same rules apply to a Begin and a matching End. |
| Outgoing DATA | Unchanged `WriteDataContext` with the driver context. The socket observed explicit RC 0, NA 8, stream 1, M3UA PPID, SI SCCP, NI 2, MP 0 and SLS 0. No fallback to `WriteSignal`. |

The [native test](../sigtran_ipsp_hlrcs_linux_test.go) uses two bindings
on one association. The mapkit side listens in one run and dials in
the other. It initiates both management procedures in each. The
independent socket sends a synthetic SRI-SM Begin to the HLR binding
and verifies an UnknownSubscriber End. The CS binding receives an MO
Begin, returns a successful End, then originates an MT Begin and
receives a successful End. Each exchange checks the transaction and
Invoke. The local MT origin uses SSN 8. Its return route uses SSN 6 on
the same GT. The test checks the actual configured SCCP parties.

For each incoming transaction the peer first sends the same payload
with explicit RC 0, then without NA. These six refusals count once
each at the association scope check. No invalid Begin creates work.
The MT remains pending through both errors and completes once on the
exact reply. Two additional controls with RC 1 or NA 0 produced M3UA
ERRs before mapkit admission. The [strict relay control](../sigtran_ipsp_wire_linux_test.go)
still rejects omitted RC and accepts explicit zero.

The socket-free tests cover the 13 configuration rows, mixed bindings,
other roles, invalid profiles, stale association and epoch, invalid
streams, malformed scope lists, label checks and wrong dialogue owner.
A valid reply delivered to the wrong binding leaves the original Call
pending. The [DATA check](../sigtran_driver_linux.go) leaves SSNM
matching unchanged. Both route snapshots survive caller mutation and
retirement. These observations establish isolated behavior only.
They provide no current HD DATA or SMSC interoperability evidence.

### Reproduce the internal adapter checks

Use the [build and isolation procedure](#reproduction-and-results)
with the existing dependencies. The first command runs without sockets.
Run the second command in the loopback-only guest.

```sh
GOWORK=off GOTOOLCHAIN=local GOPROXY=off MAPKIT_SCTP_LOOPBACK=0 \
  go test -race -mod=readonly -tags mapkit_sctp -count=100 \
  -run '^TestSIGTRAN(HLRCSConfig|HLRCSAdmission|DirectionalScopeConfig)$' .

MAPKIT_SCTP_LOOPBACK=1 GOMAXPROCS=2 GORACE='atexit_sleep_ms=0 halt_on_error=1' \
  /mapkit.test -test.v -test.shuffle=on -test.timeout=200s \
  -test.run '^TestSIGTRANLoopbackIPSP(HLRCS|RelayScope|DirectionalScope|InvalidScope)$'
```

Worktree based on `ec238d9`, Go 1.27.5 linux/amd64, Go input SHA-256
`c44b8696bf88c8071839b503ac2f4ff482c03685f677d9bdc0f7bbe5e0f1a42b`.
All socket-free SIGTRAN tests passed 100 shuffled rounds with race
detection. The full guest selector was `^TestSIGTRAN(Loopback|DirectionalScopeConfig$)`.
The reference run with shuffle seed `1797656776812334660` passed
31 loopback groups and the configuration group with no skips, no
race warnings and zero remaining SCTP associations. It used QEMU
10.2.1 TCG, Linux 6.6.114.1, two vCPUs, 1536 MiB, no network device
and no host mounts.

## Internal SMSC adapter

**2026-12-19 · Private implementation.** This profile requires one
IPSP AS with explicit RC 0 and NA 8. Both provisioned DATA routes must
omit RC and carry NA 8. An omitted inbound RC has a clear flag and no
values. The resolved AS is checked independently. All bindings must
choose the same pair through [OpenIPSPWithDataRC](#explicit-data-rc-selection). The [HLR/CS profile](#internal-hlr-and-cs-adapter)
keeps its explicit outbound RC 0.

The [writer](../sigtran_smsc_linux.go) sends one DATA synchronously
through `WriteSignal` using the validated SCCP UDT and label from
[writeFrame](../sigtran_driver_linux.go). It compares the returned
count with the entire M3UA frame size. Only full success converts to
the UDT byte count. A zero-byte typed refusal retains its upstream
outcome. A partial count or an unknown submission error is indeterminate.
There is no retry, fallback writer or per-send socket deadline.

### Interruption and cleanup

A five-second timer asks the [link owner](../sigtran_lifecycle_linux.go)
to retire the association if submission stalls. It covers time waiting
behind a control write. Expiry records the driver failure and retires
the generation under one lock. This prevents the readiness monitor
from consuming the failure before the per-peer cause is recorded.
The sender joins a running timer callback. The owner interrupts I/O,
joins the sender and releases the aliases before closing `Done`.

Canceling a Call settles its local outcome. It cannot retract a frame
already handed to the writer. Canceling the Open context closes the
association. The watchdog bounds the start of retirement. It does
not bound SCTP resource cleanup or guarantee delivery. A request
timeout or the pin's control timeout can win first.

During orderly shutdown the [native endpoint](../sigtran_endpoint_linux.go)
allows the existing Inactive/Down budget, at most one second. Under
pressure a control response can hold the send gate before the pin
reaches its cancellable ACK wait. The SMSC path interrupts the
association on budget expiry and joins this close operation. The
SCTP stack can still spend its three-second grace period on shutdown.

### Isolated SMSC evidence

- The [wire tests](../sigtran_ipsp_hlrcs_linux_test.go) change only
  outbound RC in the two-binding fixture. In dial and listen modes the
  independent socket checked ASPAC with RC 0, three outbound DATA frames
  without RC, then orderly ASPIA with RC 0 and ASPDN. Both directions
  carried NA 8. The SRI-SM error, successful MO response and successful
  MT completion used the same transaction, Invoke, route and six
  wrong-scope checks as HLR/CS. This isolates the transport profile.
  It makes no claim about live gateway routing or product workers.
- The [pressure tests](../sigtran_ipsp_smsc_linux_test.go) stop peer
  reads. A full socket returns `EAGAIN`. A blocked heartbeat response
  lets the tests exercise owner cancellation, orderly close, ABORT and
  watchdog interruption through the actual writer. Only the watchdog
  case shortens the timer to 400 ms to fire before the already waiting
  control operation. Each test separately checks writer exit within
  two seconds of the trigger and cleanup within five more seconds.
  No queued successor was submitted.
- The [socket-free tests](../sigtran_smsc_linux_test.go) cover 3,072
  scope combinations and use a virtual clock for the actual five-second
  timer. They check late full and short sends, callback joining, single
  completion, cancellation, alias retention, fresh generation and a
  successful submission after reuse. The first stress run found a race
  in `DriverFailed` attribution. After the lock fix, 1,000 focused
  race-enabled rounds and 100 socket-free SIGTRAN rounds passed with
  shuffle seed `1797657525424958503`.

Use the [isolated build procedure](#reproduction-and-results). Run only
the second command inside the guest.

```sh
GOWORK=off GOTOOLCHAIN=local GOPROXY=off MAPKIT_SCTP_LOOPBACK=0 \
  go test -race -mod=readonly -tags mapkit_sctp -count=1000 -timeout=180s \
  -shuffle=1797657525424958503 -run '^TestSIGTRANSMSC' .

MAPKIT_SCTP_LOOPBACK=1 GOMAXPROCS=2 GORACE='atexit_sleep_ms=0 halt_on_error=1' \
  /mapkit.test -test.v -test.shuffle=on -test.timeout=200s \
  -test.run '^TestSIGTRAN(Loopback|DirectionalScopeConfig$)'
```

Worktree based on `ec238d9`, Go 1.27.5 linux/amd64, Go input SHA-256
`863511a57d76bdfd26f2afd406868d0a0d6532312a8eeabf388ae11fa849e80e`.
The reference run with shuffle seed `1797657625171568530` passed
33 loopback groups and the configuration group. There were no skips,
race warnings or remaining SCTP associations. QEMU 10.2.1 TCG ran
Linux 6.6.114.1 with two vCPUs, 1536 MiB, loopback only and no host
mounts. The host did not load SCTP.

## External consumer verification

**2026-12-19 · [External and internal checks passed](validation.md#directional-ipsp-acceptance).**
Go 1.27.5 linux/amd64, worktree
based on `ec238d9`. The [Go source and test digest](#reproduction-and-results)
is `de6aba74f1fa0fc7ff244ca7aaa7e16ec20c2a0e1cd511590168b08e9a272bc2`.
The [strict test](../sigtran_ipsp_contract_linux_test.go)
covers 2,304 Open calls. The [IPSP-only test](../sigtran_ipsp_optin_linux_test.go)
checks 3,072 combinations. Exactly 24 strict and two directional
configurations reach the canceled context. An occupied final alias
does not reserve the first one. The tests also cover mixed routes,
invalid profiles and invalid permissions.

The [external Go client](../sigtran_ipsp_consumer_linux_test.go)
and [controlled peer](../sigtran_ipsp_partner_linux_test.go) use
separate processes. Only barriers and the listener port pass through
files during exchanges. Each process independently reports the exact
transaction octets and Invoke ID. The peer uses raw SCTP and the
public message codecs. It does not open another mapkit association.
No live HD or product was involved.

| Check | Evidence per combination |
| --- | --- |
| Transport | Run HLR/CS and SMSC in both listen and dial modes. Check management on stream 0 with explicit RC 0 for ASPAC and ASPIA. Check DATA on stream 1 with the M3UA PPID, exact RC presence and NA 8, OPC, DPC, SI, NI, MP, SLS and SCCP parties. |
| MO and MT | Ordinary MO enters Receive and its response returns on the pinned path. MT carries its Invoke in Begin. Use SSN 8 on the outbound MSC identity and SSN 6 on the return. Two unsupported values produce driver ERRs. For each transaction explicit inbound RC 0 and missing NA cause two mapkit scope refusals. A valid MT End on another binding adds one Owner rejection. Keep the Call pending until the correct End arrives. |
| K11 | Mutate the caller's permissions, routes and profile map immediately after Open. Compare four binding snapshots and all inbound and outbound handles with the original local paths. Recheck after orderly close, fresh alias reuse and loss. Confirm distinct generations and no remaining work or sockets. |
| K12 | Seven incoming and seven outgoing SRI-SM transactions cover legacy, optional and required-IMSI bindings, direct End, terminal Continue followed by empty End, success and UnknownSubscriber. An invalid local 6 must leave the same operation available for correction in each direction. Empty and nil profile maps restore legacy policy on reopen. |
| Lifetime | Cancel a readiness wait. After reopen, cancel an observed Begin locally, complete a sibling Call and disconnect a pending Call by peer ABORT or owner cancellation. Verify the association cause separately from the single `ErrTransport` outcome. This adds three transactions for a total of 19 per combination. |

To reproduce with a populated local cache, create the two race-enabled
binaries on Linux. Use a fresh output directory outside the checkout.
The consumer verifier installs the current and released tests in an
external module with `GOWORK=off`, a private file proxy and no replacement.
Use only the exported consumer binary for the public process tests.

```sh
export GOWORK=off GOTOOLCHAIN=local GOPROXY=off MAPKIT_SCTP_LOOPBACK=0
out=$(mktemp -d)
go test -mod=readonly -tags mapkit_sctp -race -c -o "$out/internal.test" .
python3 -B scripts/check_candidate.py --worktree --loopback-binary "$out/consumer.test"

# In separate loopback-only guests with an independent Linux SCTP kernel
export GOMAXPROCS=2 MAPKIT_SCTP_LOOPBACK=1 GORACE='atexit_sleep_ms=0 halt_on_error=1'
/consumer.test -test.v -test.shuffle=on -test.timeout=215s \
  -test.run='^TestSIGTRAN(Loopback|IPSPOptIn$|StrictDATAScopes$)'
/internal.test -test.v -test.shuffle=on -test.timeout=215s \
  -test.run='^TestSIGTRAN(Loopback|DirectionalScopeConfig$)' \
  -test.skip='^TestSIGTRANLoopback(SharedProcedures|IPSPConsumer|IPSPProcesses|EndpointProcesses|Orientations|SharedProcesses|SharedWire|SRISMAbsent|DedicatedTopology)$'
```

The internal selector excludes the nine external groups executed by
the consumer. Repeat each binary on three clean boots. Require every
selected group, no skips or race warnings, and zero remaining SCTP
associations. The [pressure tests](../sigtran_ipsp_smsc_linux_test.go)
retain internal instrumentation for the blocked control gate, writer
timeout and exact submission counts.

## Reproduction and results

Local worktree based on `ec238d9a9eb2bc7ed2e989298c62ea3d25ecb3c9`,
2026-12-18, Go 1.27.5 linux/amd64, unchanged [module pins](../go.mod).
The Go source and test digest from the first command was
`4681006e78cd5dde0b77b309b4721ea20be182a2e93ba9b3fe4e1b1a3557553a`.
Use a populated module cache. The candidate script prints its full
inventory digest and builds a private file proxy for the preview.

```sh
git ls-files -co --exclude-standard -z '*.go' | LC_ALL=C sort -z | xargs -0 sha256sum | sha256sum
export GOWORK=off GOTOOLCHAIN=local GOPROXY=off MAPKIT_SCTP_LOOPBACK=0
go mod verify
go mod tidy -diff
go run -mod=readonly ./internal/apicheck | diff -u docs/api-v0.4.0.md -
go vet -mod=readonly ./...
go vet -mod=readonly -tags mapkit_sctp ./...
go test -mod=readonly -race -shuffle=on -count=1 -timeout=150s ./...
go test -mod=readonly -race -shuffle=on -count=1 -tags mapkit_sctp -skip '^TestSIGTRANLoopback' -timeout=150s ./...
go test -mod=readonly -race -shuffle=on -count=100 -tags mapkit_sctp -run '^TestSIGTRAN' -skip '^TestSIGTRANLoopback' -timeout=180s .
python3 -B -m unittest discover -s scripts
python3 -B scripts/check_candidate.py --worktree
go test -mod=readonly -race -tags mapkit_sctp -c -o /tmp/mapkit.test .
```

Run the last binary **only inside an isolated guest** with native SCTP
and loopback up. Use the [isolation procedure](validation.md#isolated-linux-evidence).
Keep the test executable in the guest root with the necessary loader
and libraries. Require a pass for every selected test and reject skips.

```sh
MAPKIT_SCTP_LOOPBACK=1 GOMAXPROCS=2 GORACE='atexit_sleep_ms=0 halt_on_error=1' \
  /mapkit.test -test.v -test.timeout=175s -test.run '^TestSIGTRANLoopback'
```

[Two-process matrix](../sigtran_ipsp_process_linux_test.go). G sends
from point code 11, SSN 8 to point code 22, SSN 6. H uses the reverse
route. Both directions use NI 2 and the same stated scope. Each row
requires six matched OTID and Invoke records per boot, including two
successes and two UnknownSubscriber replies across the directions,
one interrupted Begin, then a fresh success after reusing the listener
port and aliases. Old peers must fail. Both processes check their own
generation, drained Node and socket count.

| Dialer | ASPUP | ASPAC | RC | NA | Result |
| --- | --- | --- | --- | --- | --- |
| G | H | H | 0 | absent | Pass |
| G | G | G | 1 | 0 | Pass |
| G | H | G | 0 | 7 | Pass |
| G | G | H | 1 | absent | Pass |
| H | G | G | 0 | 0 | Pass |
| H | H | H | 1 | 7 | Pass |
| H | G | H | 0 | absent | Pass |
| H | H | G | 1 | 0 | Pass |

[Deterministic tests](../sigtran_ipsp_linux_test.go) cover policy
translation, canceled Accept, setup timeout, copied configuration,
alias conflicts, temporary AS loss and bounded close. The [shared DATA
tests](../sigtran_fault_linux_test.go) cover stream and scope rejection,
stale epoch, short write and first loss at enqueue and write.

The default and tagged race suites and vet passed. All 100 shuffled
socket-free SIGTRAN rounds passed. The API comparison preserved all
563 v0.1.0 and 603 v0.2.0 declarations. All 22 additions at the initial
K9 stage were Linux-only. The [final inventory](api-v0.3.0.md) also
includes K10–K12 and the explicit DATA RC constructor.
The default dependency list excluded the M3UA endpoint and SCTP packages.

Three clean QEMU TCG boots with kernel 6.6.114.1, two CPUs, 1536 MiB,
loopback only and no host mounts each passed all 22 top-level loopback
tests with race detection and no skips. Each boot matched 48 IPSP
calls across the eight orientations. This includes the lost calls.
Both legacy ASP/SGP orientations and the five dedicated links passed.
All results apply to the local worktree only.
