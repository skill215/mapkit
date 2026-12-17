// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Bounded mixed MAP traffic, capacity, cancellation and recovery checks.
// SPDX-AI-Date: 2026-12-17

package mapkit

import (
	"context"
	"fmt"
	"os"
	"runtime"
	"slices"
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

func loadRounds(t *testing.T) int {
	t.Helper()
	v := os.Getenv("MAPKIT_LOAD_ROUNDS")
	if v == "" {
		return 8
	}
	n, err := strconv.Atoi(v)
	if err != nil || n < 1 || n > 10000 {
		t.Fatal("MAPKIT_LOAD_ROUNDS must be between 1 and 10000")
	}
	return n
}

// Sample process-wide metrics for comparison only. Worker joins and node
// accounting, independent of GC timing and other tests, determine success.
func loadSample(t *testing.T, label string) {
	t.Helper()
	runtime.GC()
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	t.Logf("%s heap_alloc=%d goroutines=%d", label, m.HeapAlloc, runtime.NumGoroutine())
}

// Each worker uses all six public callbacks. Match the decoded request
// before selecting a reply, including the complete TPDU for MT and MO.
func loadHandlers(cases []procedureCase, reply func(int, string) any, handled *atomic.Int64) Handlers {
	handle := func(ctx context.Context, in Inbound) error {
		for i, op := range cases {
			if !op.matches(in) {
				continue
			}
			answer := reply(i, in.Info().PeerID)
			if answer == op.failure {
				if err := in.state().Continue(ctx); err != nil {
					return err
				}
			}
			if err := procedureEnd(ctx, in, answer); err != nil {
				return err
			}
			handled.Add(1)
			return nil
		}
		return fmt.Errorf("unexpected request %T", in)
	}
	return Handlers{
		OnSRISM:                  func(c context.Context, in *SRISMInbound) error { return handle(c, in) },
		OnMTForwardSM:            func(c context.Context, in *MTForwardSMInbound) error { return handle(c, in) },
		OnMOForwardSM:            func(c context.Context, in *MOForwardSMInbound) error { return handle(c, in) },
		OnAlertServiceCentre:     func(c context.Context, in *AlertServiceCentreInbound) error { return handle(c, in) },
		OnReportSMDeliveryStatus: func(c context.Context, in *ReportSMDeliveryStatusInbound) error { return handle(c, in) },
		OnReadyForSM:             func(c context.Context, in *ReadyForSMInbound) error { return handle(c, in) },
	}
}

// Supply both directions of each link. One caller per operation and
// direction runs at a time. Reversing the phase swaps success and error.
func mixedLoad(t *testing.T, rounds, phase int, peers ...*Peer) {
	t.Helper()
	cases := procedureCases(t)
	hub := peers[0].node.cfg.ID
	reply := func(i int, from string) any {
		if (from == hub) == ((i+phase)%2 == 0) {
			return cases[i].result
		}
		return cases[i].failure
	}
	ctx, cancel := context.WithCancelCause(t.Context())
	defer cancel(nil)
	var handled atomic.Int64
	handlers := loadHandlers(cases, reply, &handled)
	var nodes []*Node
	var servers, callers sync.WaitGroup
	for _, p := range peers {
		n := p.node
		if slices.Contains(nodes, n) {
			continue
		}
		nodes = append(nodes, n)
		for range 2 {
			servers.Go(func() {
				if err := n.Serve(ctx, handlers); err != context.Canceled {
					cancel(fmt.Errorf("%s worker stopped: %v", n.cfg.ID, err))
				}
			})
		}
	}
	// Each caller owns its slice. The timed section includes the wait
	// for a reply and the check for exactly one outcome and channel close.
	latency := make([]time.Duration, len(peers)*len(cases)*rounds)
	start := make(chan struct{})
	for j, p := range peers {
		for i, op := range cases {
			base := (j*len(cases) + i) * rounds
			want := reply(i, p.node.cfg.ID)
			callers.Go(func() {
				<-start
				for k := range rounds {
					begin := time.Now()
					if err := op.exchange(ctx, p, want); err != nil {
						cancel(fmt.Errorf("%s -> %s %s round %d: %w", p.node.cfg.ID, p.ID(), op.name, k, err))
						return
					}
					latency[base+k] = time.Since(begin)
				}
			})
		}
	}
	begin := time.Now()
	close(start)
	callers.Wait()
	elapsed := time.Since(begin)
	cancel(nil)
	servers.Wait()
	if err := context.Cause(ctx); err != context.Canceled {
		t.Fatal(err)
	}
	if n := handled.Load(); n != int64(len(latency)) {
		t.Fatalf("handled %d, want %d", n, len(latency))
	}
	requireProcedureDrain(t, nodes...)
	slices.Sort(latency)
	pct := func(p int) time.Duration { return latency[(len(latency)*p-1)/100] }
	t.Logf("phase=%d calls=%d elapsed=%s p50=%s p95=%s p99=%s max=%s dropped=0 unmatched=0",
		phase, len(latency), elapsed, pct(50), pct(95), pct(99), latency[len(latency)-1])
}

func loadNode(t *testing.T, id string, pending, inbound int) *Node {
	t.Helper()
	n, err := NewNode(Config{ID: id, MaxPending: pending, MaxInbound: inbound})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(n.Close)
	return n
}

func TestMixedLoadMemory(t *testing.T) {
	rounds := loadRounds(t)
	loadSample(t, "before")
	hub := loadNode(t, "hub", 12, 12)
	a, b := loadNode(t, "left", 6, 6), loadNode(t, "right", 6, 6)
	connect := func(n *Node) (*Peer, *Peer) {
		p, q, err := ConnectMemory(hub, n, 32)
		if err != nil {
			t.Fatal(err)
		}
		return p, q
	}
	left, reverse := connect(a)
	right, back := connect(b)
	mixedLoad(t, rounds, 0, left, reverse, right, back)
	loadSample(t, "drained")
	// Retire one generation with all six accepted calls. The other
	// peer must remain usable even with its request already in flight.
	ctx, cancel := context.WithTimeout(t.Context(), 4*time.Second)
	defer cancel()
	ops := procedureCases(t)
	survivor := ops[0].start(t, ctx, right)
	kept := survivor.receive(t, ctx, back)
	var calls []pendingProcedure
	var handles []Inbound
	for _, op := range ops {
		c := op.start(t, ctx, left)
		in := c.receive(t, ctx, reverse)
		c.accept(t, ctx, in)
		calls = append(calls, c)
		handles = append(handles, in)
	}
	left.Close()
	for i, c := range calls {
		c.complete(t, ctx, nil, ErrTransport)
		requireProcedureDecision(t, handles[i], ErrTransport)
		requireRemoteReleased(t, left, handles[i])
	}
	if err := procedureEnd(ctx, kept, ops[0].result); err != nil {
		t.Fatal(err)
	}
	survivor.complete(t, ctx, ops[0].result, nil)
	requireProcedureDrain(t, hub, a, b)
	fresh, other := connect(a)
	if _, err := left.StartSRISM(ctx, syntheticQuery); err != ErrClosed {
		t.Fatalf("retired peer accepted work: %v", err)
	}
	mixedLoad(t, rounds, 1, fresh, other, right, back)
	hub.Close()
	a.Close()
	b.Close()
	requireProcedureDrain(t, hub, a, b)
	loadSample(t, "closed")
}

func TestMixedLoadPressure(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		a := loadNode(t, "caller", 7, 6)
		b := loadNode(t, "responder", 6, 6)
		// Close inside the bubble before checking for leaked goroutines.
		defer a.Close()
		defer b.Close()
		p, q, err := ConnectMemory(a, b, 16)
		if err != nil {
			t.Fatal(err)
		}
		ops := procedureCases(t)
		for round := range 8 {
			ctx, cancel := context.WithCancel(t.Context())
			var calls []pendingProcedure
			var handles []Inbound
			for _, op := range ops {
				c := op.start(t, ctx, p)
				in := c.receive(t, ctx, q)
				c.accept(t, ctx, in)
				calls = append(calls, c)
				handles = append(handles, in)
			}
			// The seventh Begin exceeds the responder limit. The eighth
			// caller is refused locally and must not get a completion.
			excess := ops[round%len(ops)].start(t, ctx, p)
			if call, err := p.StartSRISM(ctx, syntheticQuery); call != nil || err != ErrCapacity {
				t.Fatalf("capacity: admitted=%t err=%v", call != nil, err)
			}
			synctest.Wait()
			drops := uint64(round + 1)
			late := uint64(round * len(ops))
			if a.Stats() != (Stats{Pending: 7, Dialogues: 7, Unmatched: late}) ||
				b.Stats() != (Stats{Inbound: 6, Dropped: drops}) {
				t.Fatal("pressure", a.Stats(), b.Stats())
			}
			cancel()
			excess.complete(t, t.Context(), nil, context.Canceled)
			for i, c := range calls {
				c.complete(t, t.Context(), nil, context.Canceled)
				requireRemoteReleased(t, p, handles[i])
			}
			// Local cancellation leaves the remote decision valid. Every
			// late End must be counted exactly once and free its handle.
			for i, in := range handles {
				if err := procedureEnd(t.Context(), in, ops[i].result); err != nil {
					t.Fatal(err)
				}
				requireProcedureDecision(t, in, nil)
			}
			synctest.Wait()
			if a.Stats() != (Stats{Unmatched: late + uint64(len(ops))}) ||
				b.Stats() != (Stats{Dropped: drops}) || len(b.accepted) != 0 || b.queue.Len() != 0 {
				t.Fatal("recovery", a.Stats(), b.Stats())
			}
		}
		t.Logf("caller=%+v responder=%+v", a.Stats(), b.Stats())
	})
}
