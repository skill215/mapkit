// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Call snapshots across all procedures, early handler entry, send races and generation exhaustion.
// SPDX-AI-Date: 2026-12-17

package mapkit

import (
	"context"
	"fmt"
	"math"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/skill215/mapkit/codec"
	"github.com/skill215/mapkit/internal/link"
	"github.com/skill215/mapkit/internal/link/memory"
)

func TestCallInfoAllProcedures(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		p, q := memoryPeers(t)
		cases := procedureCases(t)
		profiles := []Procedure{GatewayV3SRISM, MTRelayV3, MORelayV3, AlertV2, GatewayV3ReportSMDeliveryStatus, MWDManagementV3}
		if len(cases) != len(profiles) {
			t.Fatal("incomplete profile table")
		}
		ctx := t.Context()
		for i, op := range cases {
			for _, reverseDirection := range []bool{false, true} {
				from, to := p, q
				if reverseDirection {
					from, to = q, p
				}
				c := op.start(t, ctx, from)
				snapshot := c.info()
				in := c.receive(t, ctx, to)
				h := in.Info()
				want := CallInfo{
					LocalID: h.PeerID, PeerID: h.LocalID, Generation: h.Generation,
					TransactionID: h.TransactionID, InvokeID: h.InvokeID,
					Procedure: profiles[i], BeginEnqueued: true,
				}
				if snapshot != want || snapshot.Generation == 0 || len(snapshot.TransactionID) != 4 || snapshot.TransactionID[0] != 0 {
					t.Fatalf("%s: identity %+v, want %+v", op.name, snapshot, want)
				}
				snapshot.LocalID = ""
				snapshot.BeginEnqueued = false
				if c.info() != want {
					t.Fatal("snapshot aliases the Call")
				}
				var readers sync.WaitGroup
				for range 4 {
					readers.Go(func() {
						for range 100 {
							if c.info() != want {
								t.Error("unstable snapshot")
								return
							}
						}
					})
				}
				if err := procedureEnd(ctx, in, op.result); err != nil {
					t.Fatal(err)
				}
				c.complete(t, ctx, op.result, nil)
				select {
				case <-c.accepted:
					t.Fatal("direct End accepted")
				default:
				}
				p.Close()
				fresh, reverse, err := ConnectMemory(p.node, q.node, 16)
				if err != nil {
					t.Fatal(err)
				}
				readers.Wait()
				if fresh.TransportStats().Generation == want.Generation || c.info() != want {
					t.Fatal("retired binding changed or reused")
				}
				p, q = fresh, reverse
			}
		}
		requireProcedureDrain(t, p.node, q.node)
	})
}

func TestCallInfoGenerationExhaustion(t *testing.T) {
	var source generationSource
	source.last.Store(math.MaxUint64 - 3)
	var wg sync.WaitGroup
	allocated := make(chan uint64, 8)
	for range cap(allocated) {
		wg.Go(func() {
			first, err := source.reserve(2)
			if err == nil {
				allocated <- first
			} else if err != ErrExhausted || first != 0 {
				t.Errorf("reserve: %d, %v", first, err)
			}
		})
	}
	wg.Wait()
	close(allocated)
	if len(allocated) != 1 || <-allocated != math.MaxUint64-2 {
		t.Fatal("pair reservation was not atomic")
	}
	if last, err := source.reserve(1); last != math.MaxUint64 || err != nil {
		t.Fatal(last, err)
	}
	if next, err := source.reserve(1); next != 0 || err != ErrExhausted {
		t.Fatal("generation wrapped", next, err)
	}
}

// Only tests pause between the real enqueue decision and the Start return.
// The production Sender stays nonblocking and has no callback.
type observedSend struct {
	link.Sender
	after func(error)
}

func (s observedSend) Send(data []byte) error {
	err := s.Sender.Send(data)
	s.after(err)
	return err
}

func TestCallInfoEarlyHandler(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		p, q := memoryPeers(t)
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		var admission sync.Mutex
		var registered CallInfo
		entered := make(chan struct{})
		p.port = observedSend{p.port, func(err error) {
			if err == nil {
				<-entered
			}
		}}
		stopped := make(chan error, 1)
		go func() {
			stopped <- q.node.Serve(ctx, Handlers{OnSRISM: func(ctx context.Context, in *SRISMInbound) error {
				h := in.Info()
				close(entered)
				admission.Lock()
				got := registered
				admission.Unlock()
				if got != (CallInfo{LocalID: h.PeerID, PeerID: h.LocalID, Generation: h.Generation, TransactionID: h.TransactionID, InvokeID: h.InvokeID, Procedure: GatewayV3SRISM, BeginEnqueued: true}) {
					return fmt.Errorf("missed registration: %+v", got)
				}
				// Both protocol locks must be available inside the handler.
				p.node.Stats()
				q.node.Stats()
				return in.ReturnError(ctx, UnknownSubscriber{})
			}})
		}()
		admission.Lock()
		call, err := p.StartSRISM(ctx, syntheticQuery)
		if err == nil {
			registered = call.Info()
		}
		admission.Unlock()
		if err != nil {
			t.Fatal(err)
		}
		synctest.Wait()
		cancel()
		if err := <-stopped; err != context.Canceled {
			t.Fatal(err)
		}
		checkOutcome(t, call.Done(), SRISMOutcome{Reply: UnknownSubscriber{}})
		requireProcedureDrain(t, p.node, q.node)
	})
}

func TestCallInfoSendRaces(t *testing.T) {
	for _, event := range []string{"cancel", "timeout", "close"} {
		for _, full := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/full=%t", event, full), func(t *testing.T) {
				synctest.Test(t, func(t *testing.T) {
					p, q := memoryPeers(t)
					ctx, cancel := context.WithCancel(t.Context())
					defer cancel()
					// Supply an undrained real memory queue with the same binding.
					port, other, err := memory.Pair("a", "b", p.port.Remote().Generation, 1)
					if err != nil {
						t.Fatal(err)
					}
					defer port.Release()
					defer other.Release()
					if full {
						if err := port.Send([]byte{0}); err != nil {
							t.Fatal(err)
						}
					}
					var sendErr error
					var closing sync.WaitGroup
					p.port = observedSend{port, func(err error) {
						sendErr = err
						switch event {
						case "cancel":
							cancel()
							synctest.Wait()
						case "timeout":
							time.Sleep(time.Second)
							synctest.Wait()
						case "close":
							started := make(chan struct{})
							closing.Go(func() { close(started); q.Close() })
							<-started
						}
					}}
					c, err := p.StartSRISM(ctx, syntheticQuery)
					if err != nil {
						t.Fatal(err)
					}
					snapshot := c.Info()
					closing.Wait()
					want := map[string]error{"cancel": context.Canceled, "timeout": ErrTimeout, "close": ErrTransport}[event]
					checkOutcome(t, c.Done(), SRISMOutcome{Err: want})
					if full != (sendErr == link.ErrFull) || snapshot.BeginEnqueued != (sendErr == nil) || snapshot.BeginEnqueued == full || c.Info() != snapshot {
						t.Fatal("send result lost", sendErr, snapshot)
					}
					if !full {
						b, err := codec.ParseSRISMBegin((<-other.Incoming()).Data)
						if err != nil || b.OTID != snapshot.TransactionID || b.InvokeID != snapshot.InvokeID {
							t.Fatal("wrong queued Begin", err)
						}
					}
					p.Close()
					requireProcedureDrain(t, p.node, q.node)
				})
			})
		}
	}
}

func TestCallInfoTransportQueue(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		n := transportNode(t)
		p, s := attachStalled(t, n, 1)
		start := func() *SRISMCall {
			c, err := p.StartSRISM(t.Context(), syntheticQuery)
			if err != nil {
				t.Fatal(err)
			}
			return c
		}
		writing := start()
		wire := s.begin(t)
		queued := start()
		full := start()
		if !writing.Info().BeginEnqueued || writing.Info().TransactionID != wire.OTID || !queued.Info().BeginEnqueued || full.Info().BeginEnqueued {
			t.Fatal("incorrect submission evidence")
		}
		checkOutcome(t, full.Done(), SRISMOutcome{Err: ErrTransport})
		p.Close()
		for _, c := range []*SRISMCall{writing, queued} {
			checkOutcome(t, c.Done(), SRISMOutcome{Err: ErrTransport})
			if !c.Info().BeginEnqueued {
				t.Fatal("disconnect erased enqueue")
			}
		}
		if full.Info().BeginEnqueued || p.TransportStats().QueueFull != 1 {
			t.Fatal("lost refusal")
		}
		requireProcedureDrain(t, n)
	})
}

func TestCallInfoSignedInvoke(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		n := transportNode(t)
		p, s := attachStalled(t, n, 1)
		for _, id := range []int8{-128, -1, 0, 127} {
			s.inject(t, codec.SRISMBegin{OTID: "\x00\x01", InvokeID: id, Request: syntheticQuery})
			in, err := n.Receive(t.Context())
			if err != nil {
				t.Fatal(err)
			}
			h := in.Info()
			if h.InvokeID != id || h.TransactionID != "\x00\x01" || h.Generation != p.TransportStats().Generation {
				t.Fatal(h)
			}
			if err := in.Ignore(); err != nil {
				t.Fatal(err)
			}
		}
		requireProcedureDrain(t, n)
	})
}
