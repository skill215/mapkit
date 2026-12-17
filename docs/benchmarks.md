<!--
SPDX-AI-Disclosure: ai-generated
SPDX-AI-Model: GPT-6
SPDX-AI-Provider: OpenAI
SPDX-AI-Scope: MAP, SMS and SIGTRAN benchmarks, local measurements and profile interpretation.
SPDX-AI-Date: 2026-12-17
-->

# MAP, SMS and SIGTRAN benchmarks

The [codec benchmarks](../codec/benchmark_test.go) time individual
TCAP frames. The [memory benchmarks](../benchmark_test.go) time
completed MAP requests on an existing in-process link. The
[SMS benchmarks](../sms/benchmark_test.go) exercise offline TPDU
encoding and strict parsing. The [SIGTRAN benchmarks](../sigtran/workload_test.go)
measure SCCP and M3UA DATA encoding and parsing. These default workloads
run without SCTP, a database or a remote peer. The separate
[Linux benchmark](#linux-sigtran-loopback) requires explicit opt-in.

For concurrent six-procedure traffic see the [K5 load observations](validation.md#load-observations--2026-12-17).
Those instrumented runs measure latency, heap and worker counts through
link loss and recovery. Keep them separate from the timed benchmarks.

## Reproduce the measurements

Use the toolchain in [.go-version](../.go-version). From the repository root
on an otherwise quiet machine, run the following command for each revision.

```sh
export GOWORK=off GOTOOLCHAIN=local
out=$(mktemp -d)
go test -mod=readonly -p=1 -run='^$' -bench='^Benchmark(SRISM|TPDU|ForwardSM|AlertServiceCentre|ReportSMDeliveryStatus|ReadyForSM|TransportLifecycle|SIGTRAN)' -benchmem \
  -cpu=4 -benchtime=300ms -count=5 -timeout=180s ./codec ./sms ./sigtran . > "$out/bench.txt"
```

Keep the output outside the release tree. Record the revision, Go
version, CPU, OS, architecture and any resource limits. Use the same
host and flags for both revisions. Use longer samples and more repeats
for small differences. If available, run `benchstat before.txt after.txt`
on the two outputs. To exercise concurrent callers at different processor
counts, use `-bench='^BenchmarkSRISMMemory$/^Parallel$' -cpu=1,2,4,8`
on the root package.

CI runs a short correctness check under the race detector. Its times
are unsuitable for comparisons. There is no release throughput threshold.

## K9 comparison with v0.1.0

On 2026-12-17 the [development tree](validation.md#k9-local-qualification)
and the v0.1.0 release at `c1eb336be0d189ce2a88d2170ca9219f3863db0a`
ran all 85 workloads on the same Linux amd64 WSL host with an AMD Ryzen
7 6800H, 16 logical CPUs available and Go 1.27.5. Use the command above
with `-count=1` five times per tree. Alternate which tree runs first
each round. Keep fuzzing, race and guest runs separate from timing.
The table shows per-case medians. The median of the 85 relative time
changes was −1.0%. This single-host sample provides no throughput guarantee.

| Workload | v0.1.0 ns/op | K9 ns/op | v0.1.0 → K9 B/op | v0.1.0 → K9 allocs/op |
| --- | ---: | ---: | ---: | ---: |
| SRI-SM Begin decode | 34,333 | 32,716 | 19,480 → 19,480 | 180 → 180 |
| SRI-SM result in Continue decode | 44,345 | 49,047 | 24,544 → 24,544 | 223 → 223 |
| SRI-SM direct in memory | 230,171 | 224,933 | 53,897 → 53,950 | 623 → 623 |
| SRI-SM Continue then End | 223,935 | 238,486 | 54,137 → 54,127 | 623 → 623 |
| SRI-SM window of 16 | 89,029 | 85,477 | 53,699 → 53,729 | 623 → 623 |
| MT-ForwardSM | 217,703 | 213,028 | 49,723 → 49,746 | 590 → 590 |
| MO-ForwardSM | 216,038 | 207,517 | 49,270 → 49,321 | 598 → 598 |
| AlertServiceCentre | 212,850 | 196,851 | 46,127 → 46,144 | 546 → 546 |
| ReportSM-DeliveryStatus | 196,789 | 194,576 | 46,526 → 46,613 | 554 → 554 |
| ReadyForSM | 195,568 | 198,111 | 45,520 → 45,554 | 543 → 543 |
| Transport attach and close | 3,110 | 3,114 | 1,424 → 1,536 | 20 → 21 |

The only higher median allocation count was in
[TransportLifecycle](../transport_test.go). That workload attaches
and closes a fresh socket-free transport each iteration. The extra
112 bytes and one allocation apply to that lifecycle. None of the
steady-state request benchmarks added a median allocation.

The first pass showed a 10.6% increase in Continue result decode time
and 6.5% in the memory Continue exchange. A follow-up isolated those
two cases for ten alternating one-second samples per tree at four CPUs.
Decode medians were 44,297.5 and 43,607.5 ns/op. Memory exchange medians
were 222,789.5 and 219,865.5 ns/op. Candidate decode samples ranged from
42,810 to 112,776 ns/op. The direction changed between runs, so these
measurements cannot establish a stable speed change. Retain both cases
in future comparisons.

## Offline codec

One operation encodes or decodes a complete frame, including TCAP and MAP.
Inputs come from [synthetic fixtures](../codec/testdata). Each paired case
checks that encoding reproduces the independent bytes before timing.
The timer excludes file access, hex conversion and setup. Encoded output
and decoded values are owned. The throughput column printed by Go uses
encoded frame size. The extended result has receive-only fields.
Inspect includes full decoding and the bounded report. TruncatedBegin
checks rejection of a frame missing its last byte.

### Local sample on 2026-12-16

Go 1.27.5, Linux amd64 under WSL, AMD Ryzen 7 6800H, GOMAXPROCS=4.
These are medians of five local samples per case on the uncommitted
K2.3 development tree with the benchmark additions. Each column is
summarized separately. The values illustrate cost on one host.

| Frame | Encode ns/op | Encode B/op | Encode allocs/op | Decode ns/op | Decode B/op | Decode allocs/op |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| Begin | 8,489 | 2,893 | 90 | 33,333 | 19,480 | 180 |
| OptionalBegin | 11,654 | 3,986 | 145 | 43,736 | 24,096 | 211 |
| Result | 10,907 | 3,576 | 104 | 42,456 | 24,408 | 217 |
| OptionalResult | 13,368 | 4,340 | 137 | 52,827 | 27,504 | 236 |
| ReturnError | 8,411 | 2,890 | 84 | 31,017 | 19,184 | 188 |
| ContinueResult | 10,989 | 3,637 | 108 | 43,734 | 24,544 | 223 |
| Reject | 8,740 | 2,922 | 89 | 30,125 | 19,344 | 196 |
| Abort | 10,012 | 5,815 | 74 | 27,227 | 22,976 | 131 |
| ExtendedResult | — | — | — | 50,019 | 25,792 | 229 |
| ExtendedResult with Inspect | — | — | — | 50,831 | 25,792 | 229 |
| TruncatedBegin | — | — | — | 4,079 | 2,664 | 43 |

## In-memory exchanges

One operation completes one SRI-SM query and checks the typed reply.
Measurements include request admission, timers, both codecs, byte
copies, queueing, application dispatch and completion. Setup and
shutdown are excluded. Each case joins its workers and checks both
nodes for pending work, drops and unmatched responses before closing.
Capacity per node and queue depth are each max(64, GOMAXPROCS).

| Workload | Callers and responders | Median ns/op | B/op | Allocs/op | Queries/s |
| --- | --- | ---: | ---: | ---: | ---: |
| Direct | One synchronous caller, one Serve worker, result in End | 211,145 | 53,373 | 621 | 4,736 |
| ContinueThenEnd | Same with an empty accepting Continue before End | 207,639 | 53,637 | 621 | 4,816 |
| ReturnError | One synchronous caller, one worker, unknownSubscriber | 188,732 | 47,329 | 572 | 5,299 |
| Receive | Submit, Receive, Respond and collect on one goroutine | 195,491 | 52,332 | 612 | 5,115 |
| AsyncWindow16 | One producer, up to 16 pending, one worker | 80,984 | 53,194 | 621 | 12,348 |
| Parallel | One shared peer, GOMAXPROCS callers, four workers | 117,620 | 53,089 | 621 | 8,502 |

The window includes initial fill and final drain, collecting outcomes in
submission order. RunParallel shares one link among the callers.
For both concurrent cases, ns/op divides elapsed wall time by completed
requests. Individual latency percentiles require separate instrumentation.
The timing ranges for Direct and ContinueThenEnd overlap in this run.
Do not infer an advantage from their ordering.

## Peer contention

`BenchmarkSRISMPeerContention` compares two peers on one client node
with the same peers on separate clients. Each link has its own responder
node and two Serve workers. There are two synchronous callers per Go
processor, split evenly across the links. One operation includes a
successful SRI-SM round trip. The larger request adds a synthetic
correlation URI containing 200 repeated characters.

```sh
go test -mod=readonly -run='^$' -bench='^BenchmarkSRISMPeerContention$' \
  -benchtime=300ms -count=5 -benchmem -cpu=1,2,4 -timeout=180s .
out=$(mktemp -d)
MAPKIT_LOAD_ROUNDS=1000 go test -mod=readonly -count=1 -cpu=4 \
  -run='^TestMixedLoadMemory$' -mutexprofile="$out/mutex.out" \
  -mutexprofilefraction=1 -o "$out/profile.test" -v .
go tool pprof -top -cum -unit=ms "$out/profile.test" "$out/mutex.out"
```

Median nanoseconds per completed operation across five runs on
2026-12-17, Go 1.27.5 linux/amd64, WSL, AMD Ryzen 7 6800H. The rate
uses elapsed time across concurrent callers. It does not measure the
latency of an individual request.

| Payload | Client nodes | 1 processor | 2 processors | 4 processors |
| --- | --- | ---: | ---: | ---: |
| Basic | Shared | 140,492 | 84,556 | 69,584 |
| Basic | Separate | 135,076 | 75,652 | 61,947 |
| Correlation | Shared | 146,024 | 83,702 | 76,545 |
| Correlation | Separate | 144,728 | 76,497 | 62,598 |

The separate mixed workload completed 48,000 calls in two phases
with zero drops or unmatched replies. The five generic `startCall`
paths accounted for about 8.85 of 12.98 cumulative seconds of mutex
delay (68%). Concurrent waits overlap. The profile attributes delay
to lock holders and does not isolate encoding time or predict speedup.

Keep admission and ID allocation atomic in K5.1. The measurements
support investigating parameter preparation before acquiring the node
and transaction locks. A follow-up experiment should compare both
payloads and recheck peer generation, context, capacity, ID exhaustion
and exactly-once completion before changing the locking protocol.

## Offline SMS TPDUs

The K3.1 sample used Go 1.27.5 on Linux amd64 under WSL, AMD Ryzen 7
6800H, GOMAXPROCS=4 on 2026-12-16. Each column reports the median of
five 300 ms samples. The SRI-SM tables above retain the K2.3 baseline.

| Workload | Unit of work | Median ns/op | B/op | Allocs/op |
| --- | --- | ---: | ---: | ---: |
| Deliver160 | Encode 160 GSM septets as one DELIVER | 2,665 | 1,288 | 13 |
| Deliver161 | Encode 161 GSM septets as two DELIVER segments | 3,605 | 1,960 | 28 |
| ParseSubmit | Validate and retain a packed five-character SUBMIT | 935.7 | 560 | 17 |
| DecodeDeliver | Decode a retained two-character UCS-2 DELIVER | 918.9 | 560 | 16 |

The encoder tests count one input message per operation. Parse checks
the supplied raw bytes and owns a copy on success. Decode repeats
validation to produce a fresh, mutable result. Each measurement excludes
test data construction, relay BER fields, TCAP and transport.

## ForwardSM

The K3.2 sample used Go 1.27.5 on Linux amd64 under WSL, AMD Ryzen 7
6800H, GOMAXPROCS=4 on 2026-12-16. Medians cover five 300 ms runs per
case with `-bench='^BenchmarkForwardSM'`. The [codec workload](../codec/forward_test.go)
checks the [six vectors](validation.md#forwardsm-checks) before timing.
Begin encoding takes an already prepared TPDU. Decode includes TPDU
validation. The MT result omits its parameter and the MO result includes
an empty SEQUENCE.

| Frame | Encode ns/op | B/op | Allocs/op | Decode ns/op | B/op | Allocs/op |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| MT Begin | 11,327 | 3,214 | 93 | 49,849 | 22,208 | 212 |
| MT success | 9,919 | 2,684 | 78 | 32,130 | 17,984 | 175 |
| MT error | 10,963 | 3,106 | 92 | 45,514 | 21,896 | 205 |
| MO Begin | 13,695 | 3,206 | 100 | 47,445 | 21,984 | 213 |
| MO success | 12,382 | 3,083 | 90 | 44,485 | 22,584 | 210 |
| MO error | 12,614 | 3,093 | 91 | 47,428 | 21,840 | 204 |

The [memory workload](../benchmark_test.go) sends one prepared request
per iteration. One Serve worker replies with a bare successful result
in End. The MT median was 257,537 ns/op, 49,677 B/op and 590 allocations.
The MO median was 248,255 ns/op, 49,244 B/op and 598 allocations.
These samples exclude network transport, retries and delivery policy.

## AlertServiceCentre

The K3.3 sample used Go 1.27.5 on Linux amd64 under WSL, AMD Ryzen 7
6800H. The values below are medians of five 300 ms runs with `-cpu=4`
and `-bench='^BenchmarkAlertServiceCentre'`. The [codec workload](../codec/alert_test.go)
checks independent bytes before timing. The [memory workload](../benchmark_test.go)
reuses one peer and one Serve worker. Each iteration sends a prepared
HLR request and waits for a parameterless acknowledgement in End.

| Workload | ns/op | B/op | allocs/op |
| --- | ---: | ---: | ---: |
| HLR Begin encode | 9,637 | 2,796 | 86 |
| HLR Begin decode | 35,919 | 19,376 | 178 |
| Event zero Begin encode | 9,647 | 2,979 | 93 |
| Event zero Begin decode | 34,112 | 19,720 | 181 |
| Acknowledgement encode | 8,403 | 2,683 | 78 |
| Acknowledgement decode | 28,049 | 17,952 | 174 |
| System failure encode | 9,290 | 3,011 | 90 |
| System failure decode | 40,739 | 21,736 | 204 |
| Memory round trip | 247,837 | 46,066 | 546 |

The memory sample includes TCAP and MAP on both sides. It excludes
message waiting data lookups, service centre delivery and network I/O.

## ReportSM-DeliveryStatus

The K3.4 sample used Go 1.27.5 on Linux amd64 under WSL, AMD Ryzen 7
6800H. These are medians of five 300 ms runs at `-cpu=4` with
`-bench='^BenchmarkReportSMDeliveryStatus'`. The [offline cases](../codec/report_test.go)
verify fixed bytes before measuring. The [memory case](../report_test.go)
reports an absent subscriber with diagnostic zero to one Serve worker.
Each iteration waits for a bare acknowledgement in End on the same link.

| Workload | ns/op | B/op | allocs/op |
| --- | ---: | ---: | ---: |
| Absent subscriber Begin encode | 17,530 | 2,972 | 93 |
| Absent subscriber Begin decode | 61,608 | 19,544 | 179 |
| Failed node Begin encode | 17,401 | 3,432 | 110 |
| Failed node Begin decode | 66,078 | 21,568 | 191 |
| Stored MSISDN result encode | 20,942 | 3,189 | 96 |
| Stored MSISDN result decode | 71,411 | 23,336 | 213 |
| Registered node result encode | 20,244 | 4,123 | 114 |
| Registered node result decode | 75,113 | 25,976 | 227 |
| Waiting list full error encode | 14,381 | 2,892 | 84 |
| Waiting list full error decode | 49,946 | 19,184 | 188 |
| Memory round trip | 317,921 | 46,537 | 554 |

These figures exclude SMS delivery attempts, HLR data access and
SIGTRAN. Compare revisions using the same workload and machine load.

## ReadyForSM

The K3.5 sample used Go 1.27.5 on Linux amd64 under WSL, AMD Ryzen 7
6800H, on 2026-12-16. The table reports medians of five 300 ms samples
per case with `-cpu=4 -p=1 -bench='^BenchmarkReadyForSM'`. The
[codec cases](../codec/ready_test.go) check the fixed frames before
timing. The GPRS request includes an explicit zero time.

| Workload | ns/op | B/op | allocs/op |
| --- | ---: | ---: | ---: |
| MS present Begin encode | 8,146 | 2,713 | 82 |
| MS present Begin decode | 31,776 | 19,320 | 178 |
| GPRS Begin encode | 8,422 | 2,787 | 87 |
| GPRS Begin decode | 32,867 | 19,424 | 179 |
| Bare result encode | 8,133 | 2,682 | 78 |
| Bare result decode | 27,959 | 17,952 | 174 |
| Empty result SEQUENCE encode | 9,329 | 3,083 | 90 |
| Empty result SEQUENCE decode | 35,852 | 22,560 | 210 |
| Unknown subscriber encode | 9,104 | 3,074 | 92 |
| Unknown subscriber decode | 35,798 | 21,784 | 204 |
| Memory round trip | 189,826 | 45,492 | 543 |

The [memory benchmark](../ready_test.go) sends one synchronous
`MSPresent` request at a time to one Serve worker and waits for a bare
result in End. The median rate was 5,268 completed requests per second.
The workload excludes waiting-list updates, subsequent alerts and SIGTRAN.

## Transport lifecycle

[BenchmarkTransportLifecycle](../transport_test.go) creates a test driver,
attaches one peer to an existing Node, starts both workers, then closes
and joins that generation. Each iteration uses a one-slot queue. No
TCAP frame is sent. The benchmark excludes association establishment
and network traffic.

On 2026-12-16, Go 1.27.5 on Linux amd64 under WSL, AMD Ryzen 7 6800H,
produced the following medians with `-bench='^BenchmarkTransportLifecycle$'`,
`-cpu=4 -benchtime=300ms -count=5` in the root package.

| Workload | ns/op | B/op | allocs/op |
| --- | ---: | ---: | ---: |
| Attach and close one test transport | 2,973 | 1,408 | 21 |

## Offline SIGTRAN

On 2026-12-16, Go 1.27.5 on Linux amd64 under WSL, AMD Ryzen 7 6800H,
produced these medians of five 300 ms samples using `-cpu=4` and
`-bench='^BenchmarkSIGTRAN'` in `./sigtran`. Each case checks its
[fixed frame](validation.md#offline-sigtran-checks) before timing.

| Frame | Encode ns/op | B/op | Allocs/op | Decode ns/op | B/op | Allocs/op |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| 97-byte GT UDT | 435.9 | 368 | 13 | 850.8 | 784 | 23 |
| 148-byte DATA with UDT | 849.2 | 872 | 24 | 1,189 | 1,056 | 33 |
| 140-byte DATA with UDTS | 798.5 | 816 | 21 | 1,154 | 1,016 | 31 |

DATA includes SCCP processing. Decode checks the canonical SCCP
encoding. The TCAP payload is opaque. No association, routing lookup
or network transfer is timed.

## Linux SIGTRAN loopback

[BenchmarkSIGTRANLoopback](../sigtran_linux_test.go) times one SRI-SM
at a time on an established ASP/SGP pair. It submits the Begin, receives
and validates the request, responds and checks the outcome and channel
closure. ContinueEnd also waits for the caller to observe acceptance
before responding. Setup, teardown and subscriber lookup are excluded.
Use only an [isolated Linux environment](sigtran-testing.md#isolation-and-skip-criteria)
with native SCTP already registered.

```sh
MAPKIT_SCTP_LOOPBACK=1 go test -mod=readonly -tags mapkit_sctp -run='^$' \
  -bench='^BenchmarkSIGTRANLoopback$' -benchmem -benchtime=32x -count=3 .
```

On 2026-12-17 the [local guest](validation.md#local-loopback-run--2026-12-17)
ran Go 1.27.5 with two emulated CPUs. Medians of three 32-iteration
samples are shown below. These values include QEMU software emulation,
kernel scheduling and work by the endpoint goroutines. Use the sample
as a workload check only. Measure on the target hardware for sizing.

| SRI-SM exchange | ms/op | B/op | allocs/op |
| --- | ---: | ---: | ---: |
| Direct End | 8.24 | 59,625 | 759 |
| Accepting Continue then End | 9.75 | 63,218 | 831 |

Both workloads also passed a separate 16-iteration race check.

## Investigating allocation cost

A separate two-second Direct run showed about 29% of sampled allocated
bytes in the TCAP BER runtime's `ChildDecodeOptions` and `TrackTCAPForm`
combined (flat allocation space). This identifies where to investigate.
It does not measure live heap or establish a leak. Preserve strict
validation and returned-value ownership when evaluating any changes.

```sh
out=$(mktemp -d)
go test -mod=readonly -run='^$' -bench='^BenchmarkSRISMMemory$/^Direct$' \
  -cpu=4 -benchtime=2s -o "$out/mapkit.test" -memprofile="$out/heap.pprof" .
go tool pprof -top -alloc_space "$out/mapkit.test" "$out/heap.pprof"
```
