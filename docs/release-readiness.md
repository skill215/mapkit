<!--
SPDX-AI-Disclosure: ai-generated
SPDX-AI-Model: GPT-6
SPDX-AI-Provider: OpenAI
SPDX-AI-Scope: Public Go module release review, prioritized gaps and acceptance evidence.
SPDX-AI-Date: 2026-12-19
-->

# v0.3.0 release readiness

[Consumer acceptance](validation.md#v030-consumer-acceptance) · [Library scope](roadmap/v0.3.0.md#release-decision) · [API](api-v0.3.0.md) · [Upgrade notes](../CHANGELOG.md#v030)

v0.3.0 covers [IPSP](sigtran-ipsp.md), [shared bindings](sigtran-bindings.md),
[attribution](sigtran-evidence.md) and [Gateway v3 local 6](srism-absent.md).
Keep both earlier tags and their API inventories unchanged. The commands
on this page target v0.3.0. Gates 1–4 of the [library plan](roadmap/v0.3.0.md#release-gates)
apply here. Real Tieto HD interoperability and product acceptance remain
unverified and require their own evidence.

**Inherited scope** — The library
covers both roles of all six [planned procedures](roadmap/v0.1.0.md)
in the [offline and memory profiles](validation.md#evidence-matrix),
including [K3.5 ReadyForSM](ready-for-sm.md). The optional Linux
[loopback matrix](validation.md#k44--procedure-matrix) covers each
operation in both directions with success and MAP errors. The source
distribution includes the module, examples, tests, fixtures, documentation
and workflow.

This review uses the project's declared scope. Go's [v0 versioning
guidance](https://go.dev/doc/modules/version-numbers) allows an evolving
API. The six-operation target comes from the roadmap. A narrower
preview would require an explicit scope decision and its own tested
source revision.

## Release gates

Compare the 309-file [mapsim input](validation.md#v030-consumer-acceptance)
with the release tree. Review documentation and release tooling changes
separately. Requalify any changed runtime, dependency, example, Go test
or fixture. Record the commit, workflow URL, resolved Go version,
inventory SHA-256 and both Go checksums for each selected revision.
The module sum depends on the versioned paths. A local preview sum
cannot stand in for the published tag.

| Gate | Scope | Acceptance evidence |
| --- | --- | --- |
| Source | Clean checkout of the candidate | Review every path, confirm the [API baseline](api-v0.2.0.md), run [validation](validation.md#reproduce-the-checks) and compare downloaded bytes with the selected tree. |
| Hosted CI | GitHub Actions on the exact SHA | Require a passing [Offline acceptance](../.github/workflows/ci.yml) run. The workflow opens no SCTP sockets. |
| Public module | New consumer fetching the exact SHA | Run the [public revision check](#public-revision-check) with no replacement. Confirm file contents, module checksums, API tests and all examples. |
| Integration | Commit selected on main | Repeat the source, hosted CI and public module checks on that SHA. Compare its tree with the reviewed branch. Refresh the [dependency review](#dependency-inventory) and requalify changed inputs. |
| Tag and publication | Separate authorization to publish | A new upstream `v0.3.0` tag starts [verification and publication](#tagged-module-and-github-release). Check installation in a clean module, documentation and release notes. |

For pull requests, record the tested merge SHA separately from the branch
head. The earlier push run covers the branch commit only. After merge
compare tree IDs, then verify main by its own SHA before tagging. Keep
the mapsim dependency change and its acceptance in the consumer repository.

### Candidate inventory and API

The API checker requires all 563 v0.1.0 and 603 v0.2.0 declarations in
their original builds. The [v0.3.0 inventory](api-v0.3.0.md) has 586
default and 68 additional Linux declarations. The consumer check compares
both historical inventories with the original Git blobs.

```sh
export GOWORK=off GOTOOLCHAIN=local
out=$(mktemp -d)
go run -mod=readonly ./internal/apicheck > "$out/api.md"
diff -u docs/api-v0.3.0.md "$out/api.md"
```

### Historical v0.1.0 candidate

The [source candidate](https://github.com/skill215/mapkit/commit/d89047b23ad32ed90ed3292f32d63da8002eab1d)
passed [hosted CI](https://github.com/skill215/mapkit/actions/runs/49965838857).
The public module resolved to `v0.0.0-20261217030958-d89047b23ad3` and
matched all 214 files. The candidate inventory SHA-256 was
`8bc2ab7f84a38beada9d1a98c4c2455e5541456ae3a435155bc23b266db35826`.
The merge and tag require their own checks.

The initial candidate contains 214 files, including 120 Go sources and
tests, 65 synthetic hex fixtures, 21 Markdown files, two Python scripts,
the CI workflow, license, ignore rules and three Go version or module
files. It retains the K5.1 runtime and dependency pins. No external
capture, subscriber configuration or vendored SDK belongs in this tree.

The [declaration baseline](api-v0.1.0.md) matches the K5.1 implementation.
It covers the root, codec, sms and sigtran packages. The optional Linux
driver adds seven declarations. CI compares both configurations using
the pinned compiler. Inspect all differences, including changes to
constants, aliases, struct layout, method sets and generic constraints.
Record additive changes in a separate inventory and the upgrade notes.

## Local candidate check

On Linux with Go 1.27.5, Python 3.11 or later, Git and a C compiler, populate the
dependency cache first. Keep the v0.1.0 and v0.2.0 commits pinned in
[BASELINES](../scripts/check_candidate.py) available locally. CI
checks out full history. Run from the repository root.

```sh
export GOWORK=off GOTOOLCHAIN=local
go mod download
go mod verify
go mod tidy -diff
python3 -B scripts/test_check_candidate.py -v
python3 scripts/check_candidate.py --worktree
```

For release checks and CI, run `python3 scripts/check_candidate.py`
without `--worktree`. The [script](../scripts/check_candidate.py)
requires a clean checkout, explicitly requests all untracked files
from Git and logs the resolved commit. It reads regular blobs from that
tree with replacement objects disabled. The ZIP, proxy module file,
consumer checksums and inventory digest all use the same captured bytes.
Local changes after capture cannot alter the archive.

The script checks the required examples, file inventory, Go
version, module path, disclosure fields and fixture format. It records
a SHA-256 digest over sorted paths and file hashes. The preview includes
non-ignored untracked files. Review content separately for private inputs
and provenance. File type checks alone cannot determine either.
The [isolation tests](../scripts/test_check_candidate.py) create
disposable Git repositories. They cover hidden untracked files,
staged and unstaged edits, index flags, symlinks, a changed HEAD after
capture, a missing example, a module replacement and a modified download.
They also verify the historical baseline, consumer file selection and
the sensitivity of the digest to both names and contents.

The script serves a synthetic `v0.0.0-localtest` archive via a temporary
file proxy. A second file proxy reads the populated dependency cache.
The consumer starts with an empty module cache and the reviewed dependency
checksums. It verifies the selected version, absence of a replacement
and module checksums. It runs the candidate's external tests alongside
the original v0.1.0 and v0.2.0 external tests and examples. Each set has its own
directories for the root, codec, sms, sigtran and synthetic fixtures.
All three import the same downloaded version of mapkit. The consumer
runs both configurations with
the race detector, skips live sockets, executes all eleven current
default programs and builds all three tagged loopback programs.

## Public revision check

After the source commit is public, use a clean checkout of that exact
revision. This explicit mode sends the module path and revision to
public Go services. It starts with a new module cache, enables checksum
verification and uses the public Go proxy with a direct Git fallback.
The application under test imports mapkit through Go module resolution.
Every downloaded file must match its Git blob before any example runs.

```sh
export GOWORK=off GOTOOLCHAIN=local
git rev-parse HEAD
python3 scripts/check_candidate.py --public
```

The command records the resolved version and checks for a replacement.
The local file proxy and public fetch are distinct runs. Neither creates
a tag, changes the default branch or publishes a release.

## Tagged module and GitHub Release

From a clean checkout with the authorized `v0.3.0` tag pointing to HEAD, run
the following command with public network access.

```sh
GOWORK=off GOTOOLCHAIN=local python3 scripts/check_candidate.py --release
```

This mode requests the exact module version and checks the selected
version again after `go mod tidy`. The file comparison, module verification,
race tests and examples are the same as in the public revision check.

The [workflow](../.github/workflows/ci.yml) runs this check on a
`v0.3.0` tag push. Only a new tag in the upstream repository enables
the separate publication job. The job has no checkout and runs no
project code. It compares the tag and main with the tested commit,
then uses [GitHub CLI](https://cli.github.com/manual/gh_release_create)
with `--verify-tag` to publish the notes. A branch push, pull request
or manual run cannot create the release. Investigate any failure before
retrying the failed job. Preserve the published tag and its contents.

After tag verification, run the [quick start](../README.md#quick-start)
in a fresh module with `GOWORK=off`. Confirm that
`go list -m -json github.com/skill215/mapkit` selects `v0.3.0` with no
replacement. Check `go mod verify`, the example output and links from
the GitHub Release. The earlier pseudo-version cannot prove that this
installation path works.

### K5.1 review outcome

The [hardening checks](validation.md#k51--pre-release-hardening) cover
peer loss during active callbacks, deadline races, candidate isolation,
procedure registration and per-generation submission diagnostics.
The revised worker contract and new `Peer.TransportStats` API are
documented in the [upgrade notes](../CHANGELOG.md). The local preview
and disposable fixtures cannot establish hosted or public results.

### K5 inventory · 2026-12-17

- The local preview contained 209 files. It included 117 Go files,
  65 synthetic hex fixtures, 20 Markdown files, the CI workflow, the
  candidate script, `LICENSE`, `.gitignore`, `.go-version`, `go.mod`
  and `go.sum`. The review found no captures, credentials, private SDKs
  or vendored dependencies. Recheck the final staged content.
- Compared with the K4.4 working tree, all production Go files and both
  module files are byte-identical. Both default and tagged package file
  selections match. The public package set remains the root, `codec`,
  `sms` and `sigtran`. There is no previous release tag for a compatibility
  comparison. Review [upgrade notes](../CHANGELOG.md) for earlier previews.
- The [mixed load tests](validation.md#k5--bounded-load) passed with
  two memory links and in a separate Linux guest. Generation retirement
  and transaction exhaustion have distinct recovery paths.

## Public contract review

- **Dispatch and outcomes.** K3.2 moved the completion contract to
  [codec.Outcome](../codec/procedure.go) and added [mixed-operation
  tests](../forward_test.go) for a shared queue, profile checks, typed
  callbacks and missing handlers. [K3.3 tests](../alert_test.go)
  interleave four procedures and check concurrent handling of alerts.
  [Gateway tests](../report_ingress_test.go) verify shared-context
  correlation and per-request Release 19 list authorization.
  [K3.5 tests](../ready_test.go) exercise all six operations on one peer
  with reverse-order replies. Preserve one completion per admitted Invoke.
- **Handlers and failures.** Review the default Reject for unconfigured
  handlers and the [relay error sets](forward-sm.md#replies-and-errors)
  with consumers. Verify parameter presence, cancellation and shutdown
  for each new procedure before committing to a stable API.
- **Resource limits.** Encoding a Begin holds the node and table locks.
  The [load measurements](validation.md#load-observations--2026-12-17)
  include contention across two peers. The [mutex profile](benchmarks.md#peer-contention)
  records the cost of shared admission. The [allocator](architecture.md#transaction-id-exhaustion)
  stops at exhaustion. A completion can precede dialogue release.
- **Packaging.** Review the exact distribution, Go version availability,
  dependency changes, advisories, licenses, notices and disclosure files
  at the candidate revision. Document any incompatible changes and a
  migration path in the [changelog](../CHANGELOG.md). Provide a verified
  reporting channel before advertising vulnerability intake.

## Claims that need separate evidence

The [K4 Linux adapter](roadmap/v0.1.0.md#k4--optional-linux-transport)
is optional. Keep any unverified capabilities out of the release claims.

| Claim | Evidence still needed |
| --- | --- |
| Wider SIGTRAN support | Dedicated and shared associations passed isolated tests. Check independent wire behavior, site routing and restart separately. |
| mapsim adoption | M3.3c/d passed against the local candidate. Verify the selected public module, HTTP, Memory, tagged builds and isolated process tests again on the migrated application. |
| Transparent gateway transfer | Validate the original bytes and return path before local admission, authorize the alternate responder and prevent duplicate replies. The [HSS example](../examples/hss/README.md) models A with function calls and runs B on a memory link. |
| Independent interoperability | Record sanitized per-operation, per-role results from an authorized independent peer. Two mapkit nodes share the same codec. |
| Production throughput | Specify hardware, transport, traffic mix, concurrency, latency distribution and loss. The current results apply to the synthetic local workloads only. |

## Dependency inventory

The build and test dependency scan found the following external modules.
Versions are pinned in [go.mod](../go.mod). This is a source inventory.
Review the actual contents of any redistributed artifacts separately.

| Module | Revision | Files observed in the module root |
| --- | --- | --- |
| github.com/gomaja/go-asn1 | `311603d0890a` | Apache-2.0 LICENSE and NOTICE covering generated ASN.1 packages |
| github.com/gomaja/go-asn1-gsmmap | `373ff37231d0` | MIT LICENSE |
| github.com/gomaja/go-asn1-tcap | `e02d1a2d05fd` | MIT LICENSE |
| github.com/gomaja/go-ctxsync | `23c9cb67b19b` | Apache-2.0 LICENSE and NOTICE, indirect Linux driver dependency |
| github.com/gomaja/go-m3ua | `184d9ca3a994` | MIT LICENSE |
| github.com/gomaja/go-pointcode | `53f963a604bd` | MIT LICENSE |
| github.com/gomaja/go-sccp | `6414df072e0c` | MIT LICENSE |
| github.com/gomaja/go-sctp | `2d7d4d9cb936` | Apache-2.0 LICENSE and NOTICE, Linux driver only |
| github.com/gomaja/go-sms | `c1b86051a1b3` | MIT LICENSE |
| github.com/gomaja/go-tbcd | `64bd86dfe62e` | MIT LICENSE |

K5 used a fresh module cache with `https://proxy.golang.org` and
verified the pins against [go.sum](../go.sum). Eight upstream modules
participate in the default build and tests. The tagged build adds
go-sctp and go-ctxsync. All ten license files and the three notices
listed above were present. Additional checksum entries support the Go
module graph and upstream tests.

On 2026-12-19 the v0.3.0 review reconfirmed all ten license files and
three notices. The module and checksum files matched v0.2.0. A local
`govulncheck -tags mapkit_sctp ./...` run built from `golang.org/x/vuln`
v1.11.0 reported no findings with database timestamp 2026-12-16
21:59:06 UTC. Repeat at the release revision with the current database.
This scan covers known advisories only.

## Verification order

1. Run `git status --short --branch --untracked-files=all`, `git ls-files` and
   `git ls-tree -r HEAD --name-only`. Check untracked inputs as well as
   the tracked diff. Confirm the intended tag points at the reviewed
   commit when a release is authorized.
2. On a fresh checkout, run the [offline suite](validation.md) and
   [benchmark checks](benchmarks.md). Confirm the workflow runs with
   a publicly obtainable toolchain and dependencies.
3. In a separate directory, initialize a consumer module, fetch the
   candidate by commit, import the root, codec, sms and sigtran packages
   and run the examples.
   Use `GOWORK=off` and inspect `go list -m -json github.com/skill215/mapkit`
   for the selected version and absence of a replacement.
4. Follow [Go's module publication procedure](https://go.dev/doc/modules/publishing)
   for an authorized release. Repeat the consumer check using the exact
   tag. Verify published documentation and installation instructions.
