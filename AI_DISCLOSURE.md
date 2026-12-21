---
disclosure-default: ai-generated
models-used:
  - GPT-6
providers:
  - OpenAI
scope: |
  Project-authored protocol and runtime code, tests, synthetic vectors,
  examples, module selection, documentation and CI workflow.
last-updated: 2026-12-21
---

# AI disclosure

OpenAI Codex (GPT-6) prepared the initial implementation under maintainer
direction. The architecture and scope reflect the maintainer's requirements.
The direct SRI-SM adapter, synthetic vectors, transaction and memory code
originated in the maintainer's Apache-2.0 mapsim working tree. The mapkit
checkout contains the adapted sources, its own module metadata and tests.
It builds independently of that working tree.

Codex (GPT-6) also prepared the K0/K1 review, K2.1 dialogue handling,
adapter changes, tests, six additional synthetic vectors and updated
documentation under maintainer direction. The new vectors reuse the
original synthetic components and were assembled separately from the
serializer.

K2.2 adds Codex-assisted upstream review, typed failures, control and
handler changes, eight synthetic vectors, tests, an application example
and English integration notes. The same model and provider apply.

K2.3 adds a Codex-assisted standards and upstream review, optional
fields, extension diagnostics, per-invoke capability checks, four
separately assembled synthetic vectors, a routing example, tests and
documentation. The same model and provider apply.

Codex (GPT-6, OpenAI) also prepared the HSS and IP-SM-GW example,
its synthetic scenario, tests and procedure documentation.

The public library review, benchmark workloads, Go package examples,
README and CI additions were prepared with the same model and provider.
The benchmark tables summarize local Go tool output.

The same model and provider prepared the K3.1 SMS and MAP relay
adapters, transaction profile binding, synthetic vectors, tests,
benchmarks, offline example, CI changes and documentation.

Codex (GPT-6, OpenAI) prepared the K3.2 ForwardSM adapter, shared
runtime changes, six synthetic fixtures, tests, benchmarks, bidirectional
example, CI changes and documentation. Measurements use local Go output.

Codex (GPT-6, OpenAI) prepared the K3.3 AlertServiceCentre adapter,
shared response and runtime updates, relay error correction, six synthetic
hex fixtures, tests, HLR example, benchmark workloads, CI changes and
documentation. The reported medians use local Go benchmark output.

Codex (GPT-6, OpenAI) prepared the K3.4 delivery report adapters and
runtime, Gateway refusal correlation, MT error flag correction, twelve
synthetic hex fixtures, API tests, example, benchmark workloads, CI
updates and documentation. Benchmark medians use local Go output.

Codex (GPT-6, OpenAI) prepared the K3.5 ReadyForSM adapters, shared
SMS error handling, runtime changes, twelve synthetic hex fixtures,
tests, benchmarks, example, CI updates and documentation. The benchmark
medians come from local Go measurements.

Codex (GPT-6, OpenAI) prepared the K4 transport source review, test
plan and related roadmap, handoff and validation notes. This review
adds no network test evidence.

Codex (GPT-6, OpenAI) prepared the K4.1 local peer lifecycle, internal
transport contract, memory adapter changes, socket-free tests, benchmark,
CI checks and documentation. Measurements use local Go benchmark output.

Codex (GPT-6, OpenAI) prepared the K4.2 offline SCCP and M3UA adapters,
dependency selection, eight synthetic hex fixtures, tests, benchmarks,
example, CI updates and documentation. The outer wire vectors were
assembled separately from the Go adapters around existing synthetic TCAP
frames. Measurements use local Go benchmark output.

Codex (GPT-6, OpenAI) prepared the K4.3 Linux loopback driver, transport
admission changes, dependency pins, synthetic tests, benchmark, consumer
example, CI checks and documentation. Kernel test evidence comes from
a disposable local guest with only a loopback interface.

Codex (GPT-6, OpenAI) prepared the K4.4 bidirectional procedure tests,
synthetic requests and replies, resource checks, CI update and validation
notes. The memory and kernel runs use the same fixtures. The Linux runs
use two local mapkit nodes in an isolated guest.

Codex (GPT-6, OpenAI) prepared the K5 mixed load and exhaustion tests,
local candidate and consumer checks, workflow changes, upgrade notes
and release evidence. Measurements come from local runs with synthetic
requests on memory links and a loopback-only guest.

Codex (GPT-6, OpenAI) prepared the K5.1 worker lifetime changes,
commit-based candidate verification, transport diagnostics, procedure
bindings, regression tests, contention benchmarks, CI changes and
documentation. Evidence comes from local test runs, disposable Git
fixtures and a loopback-only Linux guest.

Codex (GPT-6, OpenAI) prepared the v0.1.0 source candidate checks,
the Go declaration inventory generator, public module verification,
tests, workflow and documentation. The generated API baseline reflects
the public packages compiled with the pinned Go version.

The same model and provider prepared the v0.1.0 installation guide,
release notes, tag verification, publication workflow and regression
test for a mismatched checkout. Runtime code and dependency selections
are unchanged from the candidate.

Codex (GPT-6, OpenAI) prepared the v0.2.0 development plan, acceptance
matrix, call identity, diagnostics and SIGTRAN endpoint designs under
maintainer direction. This K6.0 review changed documentation only.

Codex (GPT-6, OpenAI) implemented K7.2 call snapshots, enqueue accounting
and generation exhaustion checks. The same disclosure covers the tests,
consumer example, API checks, CI changes and documentation.

Codex (GPT-6, OpenAI) implemented K7.1 structural inspection, ingress
and discard counters, adapter changes, synthetic tests, the fuzz target,
example, CI checks and documentation.

Codex (GPT-6, OpenAI) implemented K6.1 single-ended SIGTRAN links, Node
reservations and shared transport checks. This includes the compile-only
ASP example, synthetic driver tests, isolated two-process tests, candidate
verification, development API inventory and documentation.

Codex (GPT-6, OpenAI) extended the K6.2 process harness, public MAP
fixtures, socket-free checks, configuration example, candidate script and
validation records. This stage used the existing runtime and dependencies.

Codex (GPT-6, OpenAI) implemented K6.3 failure tracking and submission
checks, adapter fault injection, live loss tests, a five-process topology,
shared consumer fixtures, candidate checks and documentation.

Codex (GPT-6, OpenAI) added K9 compatibility checks against the original
v0.1.0 clients, the correlation example and its tests, v0.2.0 workflow
guards, release notes, benchmark comparisons and qualification records.

Codex (GPT-6, OpenAI) prepared the v0.2.0 installation and upgrade
guides, public API inventory heading, release notes and validation record.
The same disclosure covers the synthetic MT-ForwardSM test for the
single-UDT limit. This work keeps the source candidate's protocol
implementation and dependency selections unchanged.

Codex (GPT-6, OpenAI) prepared the [v0.3.0 plan](docs/roadmap/v0.3.0.md),
review probes, K9–K11 contract and [K9 implementation](docs/sigtran-ipsp.md),
including examples, deterministic and isolated Linux tests, API inventory,
compatibility tooling and CI checks. The tests use synthetic peers and
the pinned dependencies. Product interoperability remains open.

Codex (GPT-6, OpenAI) implemented [K10 shared bindings](docs/sigtran-bindings.md),
including route selection, admission limits, queue scheduling, joint
retirement, controlled and two-process tests, and candidate checks.

Codex (GPT-6, OpenAI) implemented [K11 attribution](docs/sigtran-evidence.md),
binding status and rejection counters. This includes the dialogue and
driver checks, public consumer tests, documentation and the optional
isolated test binary export.

Codex (GPT-6, OpenAI) prepared the [K12 SRI-SM changes](docs/srism-absent.md),
including standards review, reply policy and adapters, twelve synthetic
frames, Memory and Linux tests, CI checks and integration notes.

Codex (GPT-6, OpenAI) prepared the [K13 evidence review](docs/roadmap/k13-legacy-lookups.md),
offline sample checker, six synthetic frames, dispatch and dialogue
regressions, and candidate checks. The samples contain synthetic data only.

Codex (GPT-6, OpenAI) revised the [gateway qualification plan](docs/roadmap/v0.3.0.md#independent-gateway-qualification)
and recorded the [socket-free configuration and relay checks](docs/validation.md#gateway-profile-review).
Codex also added the [standalone management client](examples/hdpeer/README.md),
its candidate checks, the [IPSP relay scope regression](sigtran_ipsp_wire_linux_test.go)
and the [independent management evidence](docs/validation.md#independent-hd-management).
Codex analyzed three supplied captures offline and documented the
[sanitized relay observations](docs/roadmap/relay-captures.md) and their
implications for the development plan.
Codex added the [isolated directional scope tests](sigtran_ipsp_scope_linux_test.go)
and recorded the [K9 DATA matrix](docs/sigtran-ipsp.md#directional-data-scope)
and the remaining adapter design questions.
Codex prepared the [directional RC design](docs/roadmap/k9-directional-rc.md),
[isolated writer tests](sigtran_ipsp_writesignal_linux_test.go) and
[submission failure regressions](sigtran_fault_linux_test.go).
Codex implemented the [internal HLR/CS adapter](docs/sigtran-ipsp.md#internal-hlr-and-cs-adapter)
and added its [configuration, admission and isolated wire tests](sigtran_ipsp_hlrcs_linux_test.go).
Codex implemented the [internal SMSC adapter](docs/sigtran-ipsp.md#internal-smsc-adapter)
and added [submission and lifetime tests](sigtran_smsc_linux_test.go)
and [isolated pressure tests](sigtran_ipsp_smsc_linux_test.go).
Codex reviewed the [IPSP opt-in](docs/roadmap/k9-directional-rc.md#public-api-review),
documented [external acceptance](docs/roadmap/v0.3.0-acceptance.md#external-acceptance-for-the-new-entry-point)
and added the [strict caller checks](sigtran_ipsp_contract_linux_test.go)
and [opt-in consumer test](sigtran_ipsp_optin_linux_test.go).
Codex implemented [OpenIPSPWithDataRC](sigtran_association_linux.go),
regenerated the development inventory and added the
[external application](sigtran_ipsp_consumer_linux_test.go) and
[raw SCTP peer](sigtran_ipsp_partner_linux_test.go) for isolated
attribution, reply policy and relay checks.

Codex (GPT-6, OpenAI) prepared the v0.3.0 release checks, workflow
guards, API heading, upgrade instructions and consumer evidence summary.
Release preparation preserves the accepted runtime, Go tests and fixtures.

Codex (GPT-6, OpenAI) prepared the [v0.4.0 design](docs/roadmap/v0.4.0.md)
and [acceptance plan](docs/roadmap/v0.4.0-acceptance.md) from the
consumer's S2 report, standards and local checks. The same model and
provider implemented the direct lookup codecs, opt-in runtime and lab MO
profile, refusal isolation, tests, examples, API inventory and release tooling. Consumer
samples were checked offline. Private captures were not added to the module.

The default covers the hex fixtures. Go sources and tests carry
file-level `SPDX-AI-*` declarations, following the conventions of
[smppkit](https://github.com/skill215/smppkit/blob/main/AI_DISCLOSURE.md)
and [diameterkit](https://github.com/skill215/diameterkit/blob/main/AI_DISCLOSURE.md).
The initial hosting scaffold, standard license text, upstream modules,
Go checksums and raw tool output are excluded. Preserve earlier
declarations and identify contributors accurately when revising files.

Code and tests share authorship. The fixtures were constructed separately
from the encoder. [Validation](docs/validation.md) records the actual
checks. No independent human audit or peer certification is asserted.
These disclosures are voluntary provenance metadata. The
[Apache-2.0 license](LICENSE) applies independently. No AI service runs
as part of the library.
