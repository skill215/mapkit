<!--
SPDX-AI-Disclosure: ai-generated
SPDX-AI-Model: GPT-6
SPDX-AI-Provider: OpenAI
SPDX-AI-Scope: Development brief for the next mapkit session.
SPDX-AI-Date: 2026-12-17
-->

# Development handoff

The [v0.2.0 plan](roadmap/v0.2.0.md) closes the consumer review at K6.0.
[K7.2 call identity](call-identity.md), [K7.1 diagnostics](diagnostics.md),
[K6.1 single-ended SIGTRAN](sigtran-endpoint.md),
[K6.2 both SCTP orientations](validation.md#k62-both-sctp-orientations)
and [K6.3 routing and retirement](validation.md#k63-routing-and-retirement)
passed their library checks. The [frozen source candidate](validation.md#v020-source-candidate)
passed hosted CI, public Go resolution and an independent Go consumer
review. Release preparation adds an [offline MT boundary regression](../sigtran/forward_sm_test.go)
and updates the installation instructions. Recheck the selected commit
after integration using the [release gates](release-readiness.md#release-gates).
Verify the exact tag separately. Pushing a new v0.2.0 tag starts the
publication workflow.
Keep the pinned v0.1.0 commit available for the consumer tests. The
workflow and tagged verification now target v0.2.0. Preserve the v0.1.0
tag. Obtain explicit authorization before pushing a branch or publishing.
Keep the 144 cases, extra overlap checks and five-role scenario separate.
Neither mapsim migration nor independent peer interoperability is verified.

The following brief can be used to start a new development session.

> Continue development in the current mapkit checkout, module
> `github.com/skill215/mapkit`, Apache-2.0, Go 1.27.5. Communicate with
> the maintainer in Chinese. Write repository documentation and code
> comments in English. Inspect the working tree first, including
> untracked files. Preserve existing work. Check the branch and commit
> before comparing a candidate with the initial hosting scaffold.
>
> Read README.md, AI_DISCLOSURE.md, docs/architecture.md,
> docs/validation.md, docs/roadmap/v0.1.0.md, go.mod and .go-version.
> Then inspect the public API, codec, internal dialogue table, memory
> adapter and example. Run the example and baseline tests before editing.
> Use GOWORK=off and GOTOOLCHAIN=local. Sibling smppkit and diameterkit
> are design references only. Work in mapkit independently.
>
> K0 and K1 provide a direct Gateway v3 SRI-SM codec, an in-memory
> multi-peer Node/Peer runtime, SendRoutingInfoForSM, SubmitSRISM,
> Receive, Respond, ReturnError, Ignore and OnSRISM. A nested outbound
> query is a new dialogue. Transparent forwarding is still unimplemented.
>
> K2.1 adds first backward Continue and closure ownership. Review
> docs/review-k2.1.md and the lifecycle table in docs/architecture.md.
> Pending counts outbound invokes. Dialogues includes the bounded wait
> for End after an invoke completes. Both phases share one absolute budget.
> Preserve the direct path, exact TID octets and the single-invoke limit.
>
> K2.2 adds typed wire failures and explicit caller abort control. Read
> docs/tcap-failures.md and examples/failures/main.go. Preserve local
> context cancellation, bounded diagnostics, active-only duplicate
> suppression and the separation between MAP replies and TCAP failures.
>
> K2.3 adds optional SRI-SM fields, extension handling, bounded
> diagnostics and per-invoke SMSF checks. Read docs/srism-fields.md
> and examples/routing/main.go. Preserve keyed defaults, explicit
> presence, supported fields on future inputs and route ambiguity.
>
> K3.1 adds offline TPDUs, standalone relay fields and transaction
> profile resolution before Continue and End decoding. Read docs/sms.md,
> examples/sms/main.go and docs/release-readiness.md. Preserve raw
> bytes, explicit directions, absence versus NULL and deterministic
> segmentation. The relay fields alone cannot validate an operation.
>
> K3.2 adds v3 MT-ForwardSM and MO-ForwardSM first transfers. Read
> docs/forward-sm.md and examples/forward/main.go. Preserve the shared
> queue and transaction table, procedure-specific address and error
> rules, MAP-OPEN destination reference for LMSI, explicit result
> presence and the original retransmission budget. A missing callback
> on a partially configured worker returns an Invoke Reject.
>
> K3.3 adds confirmed AlertServiceCentre v2. Read
> docs/alert-service-centre.md and examples/alert/main.go. Preserve
> event zero, a bare ReturnResultLast for success, version-specific
> system failure parameters and the distinction from an empty End.
>
> K3.4 adds ReportSM-DeliveryStatus. Read docs/report-sm-delivery-status.md
> and examples/report/main.go. Keep Gateway v3 operations 45 and 47
> distinct, including when the reply carries no operation code. Preserve
> optional result presence, per-link capabilities and the per-request
> dependency between failed and registered serving-node lists.
>
> K3.5 adds ReadyForSM under mwdMngtContext-v3. Read docs/ready-for-sm.md
> and examples/ready/main.go. Preserve the two reasons, optional parameter
> presence and operation-specific errors. The HLR example initiates a
> separate AlertServiceCentre dialogue from application state.
>
> K4.1 adds local peer retirement and socket-free transport workers.
> Read docs/sigtran-testing.md, connection.go, internal/link/link.go,
> transport.go and transport_test.go. Retain the memory pair semantics,
> per-generation cleanup and exact peer, route, association and epoch checks.
>
> K4.2 adds offline SCCP UDT and UDTS and M3UA DATA adapters. Read
> docs/sigtran.md, sigtran/ and examples/sigtran/main.go. Preserve the
> actual address-dependent payload limit, exact scope and direction,
> and the separation between returned data and TCAP ingress.
>
> K4.3 adds ConnectSIGTRANLoopback under the Linux mapkit_sctp build
> tag. Read docs/sigtran-testing.md, sigtran_linux.go, the driver and
> the tagged tests. An isolated guest passed bidirectional SRI-SM,
> notices, AS and destination loss, disconnect and fresh reconnect.
> A live restart and independent peers remain unverified.
>
> K4.4 verifies all six procedures from both sides of the Linux pair.
> Read procedure_matrix_test.go, sigtran_procedures_linux_test.go and
> docs/validation.md. Preserve typed outcomes, one-shot completion,
> three TCAP paths, the single-UDT budget, report capabilities and
> cleanup after twelve overlapping calls, including abrupt disconnect.
>
> K5 adds local release checks. Read load_test.go, scripts/check_candidate.py,
> docs/validation.md and docs/release-readiness.md. Recheck candidate
> contents and the pending gates against the selected commit. The local
> file proxy cannot validate publication. Keep hosted CI, published
> module checks and independent peer interoperability separate.
>
> K5.1 isolates retired handles from shared Serve workers when the
> callback returns nil. Preserve explicit callback and submission errors.
> Read handler.go, handler_test.go, connection.go, codec/procedure.go,
> procedure_matrix_test.go and the K5.1 validation record. Keep transport
> counters scoped to each peer generation. Run the candidate tests
> before testing a clean commit. Only an explicit --worktree preview
> includes local files.
>
> Preserve docs/api-v0.1.0.md for compatibility and regenerate
> docs/api-v0.2.0.md with internal/apicheck when the public surface
> changes. Verify a clean checkout and check hosted CI
> by SHA. Use scripts/check_candidate.py --public only for a public
> revision. Collect the resolved module version and digest alongside
> the CI run. A candidate branch does not authorize a merge or tag.
>
> Keep socket tests out of default builds and CI.
> Use MAPKIT_SCTP_LOOPBACK=1 only on isolated Linux with native SCTP
> already registered. Record the exact reason for any skip.
> Avoid host configuration changes and external destinations.
> Keep incompatible SCTP implementations on separate kernels.
> Test both directions, size limits, notices, reconnect and shutdown.
> Retain race, fuzz, benchmark and external consumer checks. Keep mapsim
> integration in examples and guides unless the maintainer requests changes.
>
> Follow TS 29.002 V19.1.0 for development and V17.3.0 for compatibility
> checks. Use reviewed gomaja pseudo-versions and keep generated types
> behind adapters. Add file-level SPDX-AI declarations. Use synthetic
> fixtures only. Keep private implementation details, credentials,
> subscriber data, network profiles, SDKs and captures outside the repository.
>
> Keep REST, subscriber databases, configurable HLR/MSC behavior, routing
> decisions and test orchestration in applications. Review transparent
> forwarding separately from local dialogue termination.
> Report local codec tests, memory tests, Linux loopback and independent
> peer verification separately. Do not claim interoperability from local
> results. Do not publish or push changes without an explicit request.

## Useful starting points

- [Release readiness](release-readiness.md) and [benchmarks](benchmarks.md)
- [K4 plan](sigtran-testing.md) and [socket-free checks](validation.md#socket-free-transport-checks)
- [Linux loopback checks](validation.md#linux-loopback-checks) and [SRI-SM handler](../examples/loopback/main_linux.go)
- [Six-operation matrix](validation.md#k44--procedure-matrix) and [kernel tests](../sigtran_procedures_linux_test.go)
- [Offline SIGTRAN](sigtran.md) and [encapsulation example](../examples/sigtran/main.go)
- [K3 acceptance criteria](roadmap/v0.1.0.md#k3--sms-and-remaining-map-procedures)
- [SMS adapter](sms.md), [relay fields](../codec/relay.go) and [offline example](../examples/sms/main.go)
- [ForwardSM contracts](forward-sm.md), [procedure binding](../codec/procedure.go) and [memory example](../examples/forward/main.go)
- [AlertServiceCentre v2](alert-service-centre.md) and [HLR example](../examples/alert/main.go)
- [Delivery reports](report-sm-delivery-status.md) and [gateway example](../examples/report/main.go)
- [ReadyForSM](ready-for-sm.md) and [VLR and HLR example](../examples/ready/main.go)
- [SRI-SM field contract](srism-fields.md) and [route selection](../examples/routing/main.go)
- [Public example](../examples/srism/main.go)
- [HSS and IP-SM-GW example](../examples/hss/README.md) with a local handoff and an independent lookup
- [Backward codec](../codec/response.go) and [strict parameters](../codec/parameters.go)
- [Current message classification](../ingress.go) and [pending calls](../internal/dialogue/table.go)
- [Application boundary](architecture.md#ownership) and [current test commands](validation.md#reproduce-the-checks)
