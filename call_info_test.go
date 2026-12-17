// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: External consumer tests for memory correlation, immutable rule revisions, capacity and completion.
// SPDX-AI-Date: 2026-12-17

package mapkit_test

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/skill215/mapkit"
	"github.com/skill215/mapkit/codec"
)

// Consumer-owned indexes. The same fields also work when every request
// has identical content and opposite ends allocate the same local OTID.
type callKey struct {
	local, peer string
	generation  uint64
	tid         codec.TransactionID
	invoke      int8
}

func outbound(i mapkit.CallInfo) callKey {
	return callKey{i.LocalID, i.PeerID, i.Generation, i.TransactionID, i.InvokeID}
}

func incoming(i mapkit.InboundInfo) callKey {
	return callKey{i.PeerID, i.LocalID, i.Generation, i.TransactionID, i.InvokeID}
}

type registration struct {
	ctx                 context.Context
	call                *mapkit.SRISMCall
	revision, operation int
	decided             bool
}

type registry struct {
	mu       sync.Mutex
	revision int
	live     map[callKey]*registration
}

// Caller holds mu from rule snapshot through publication.
func (r *registry) publish(ctx context.Context, call *mapkit.SRISMCall, revision, operation int) *registration {
	entry := &registration{ctx: ctx, call: call, revision: revision, operation: operation}
	info := call.Info()
	if info.BeginEnqueued {
		r.live[outbound(info)] = entry
	}
	return entry
}

func (r *registry) claim(h mapkit.InboundInfo, procedure mapkit.Procedure) *registration {
	r.mu.Lock()
	defer r.mu.Unlock()
	e := r.live[incoming(h)]
	if e == nil || e.decided || e.ctx.Err() != nil || e.call.Info().Procedure != procedure {
		return nil
	}
	e.decided = true
	return e
}

// Exactly one reader runs for each admitted Call, even on immediate failure.
func (r *registry) finish(t *testing.T, e *registration) mapkit.SRISMOutcome {
	done := e.call.Done()
	out, ok := <-done
	if !ok {
		t.Error("missing outcome")
	}
	if _, ok := <-done; ok {
		t.Error("duplicate outcome")
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	info := e.call.Info()
	if info.BeginEnqueued {
		k := outbound(info)
		if r.live[k] != e {
			t.Error("completion lost its registration")
		} else {
			delete(r.live, k)
		}
	}
	return out
}

func startQuery(t *testing.T, ctx context.Context, p *mapkit.Peer) *mapkit.SRISMCall {
	t.Helper()
	c, err := p.StartSRISM(ctx, query)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestCallInfoEqualOTIDs(t *testing.T) {
	a := node(t, mapkit.Config{ID: "a"})
	b := node(t, mapkit.Config{ID: "b"})
	p, r := connect(t, a, b)
	other := node(t, mapkit.Config{ID: "other"})
	q, _ := connect(t, other, b)
	index := map[callKey]*mapkit.SRISMCall{}
	for _, peer := range []*mapkit.Peer{p, q, r} {
		c := startQuery(t, t.Context(), peer)
		k := outbound(c.Info())
		if k.tid != "\x00\x00\x00\x01" || k.invoke != 1 || index[k] != nil {
			t.Fatal("aliased identity", k)
		}
		index[k] = c
	}
	for _, destination := range []*mapkit.Node{b, b, a} {
		in := take(t, destination)
		k := incoming(in.Info())
		c := index[k]
		if c == nil {
			t.Fatal("wrong origin")
		}
		delete(index, k)
		if err := in.Respond(t.Context(), route); err != nil {
			t.Fatal(err)
		}
		expect(t, c.Done(), route, nil)
	}
	if len(index) != 0 || b.Stats() != (mapkit.Stats{}) || a.Stats() != (mapkit.Stats{}) || other.Stats() != (mapkit.Stats{}) {
		t.Fatal("leaked transactions")
	}
}

func TestCallInfoEarlyReceive(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		_, b, p := pair(t)
		r := registry{live: make(map[callKey]*registration), revision: 1}
		received := make(chan mapkit.InboundInfo)
		matched := make(chan *registration, 1)
		r.mu.Lock()
		version := r.revision
		c := startQuery(t, t.Context(), p)
		go func() {
			raw, err := b.Receive(t.Context())
			if err != nil {
				t.Error(err)
				close(received)
				return
			}
			h := raw.Info()
			received <- h
			matched <- r.claim(h, mapkit.GatewayV3SRISM)
			if err := raw.(*mapkit.SRISMInbound).Respond(t.Context(), route); err != nil {
				t.Error(err)
			}
		}()
		// Force receipt after Start but before publication. Only this test
		// waits for that barrier while holding the application lock.
		h := <-received
		entry := r.publish(t.Context(), c, version, 7)
		r.mu.Unlock()
		if got := <-matched; got != entry || r.claim(h, mapkit.GatewayV3SRISM) != nil {
			t.Fatal("missing or duplicate decision")
		}
		if out := r.finish(t, entry); out.Err != nil || out.Reply != route || len(r.live) != 0 {
			t.Fatal(out)
		}
	})
}

func TestCallInfoConcurrentRegistration(t *testing.T) {
	for _, mode := range []string{"reply", "expire", "shutdown", "reconnect"} {
		t.Run(mode, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				a, b, p := pair(t)
				r := registry{live: make(map[callKey]*registration)}
				const count = 32
				var entries [count]*registration
				var results [count]mapkit.SRISMOutcome
				var cancels [count]context.CancelFunc
				var finishers sync.WaitGroup
				for batch := range 2 {
					r.mu.Lock()
					r.revision = batch + 1
					r.mu.Unlock()
					var admissions sync.WaitGroup
					for offset := range count / 2 {
						id := batch*(count/2) + offset
						admissions.Go(func() {
							r.mu.Lock()
							version := r.revision
							deadline := time.Second
							if mode == "expire" && id%4 == 1 {
								deadline = 50 * time.Millisecond
							}
							ctx, cancel := context.WithTimeout(t.Context(), deadline)
							c, err := p.StartSRISM(ctx, query)
							if err != nil {
								r.mu.Unlock()
								cancel()
								t.Error(err)
								return
							}
							e := r.publish(ctx, c, version, id)
							entries[id], cancels[id] = e, cancel
							r.mu.Unlock()
							finishers.Go(func() {
								results[id] = r.finish(t, e)
								cancel()
							})
						})
					}
					admissions.Wait()
				}
				if t.Failed() {
					return
				}
				synctest.Wait()
				if len(r.live) != count {
					t.Fatal("lost admission")
				}
				// Delay every decision until both batches have been admitted.
				var handles [count]*mapkit.SRISMInbound
				for i := range handles {
					handles[i] = take(t, b)
				}
				if mode == "expire" {
					for i := 0; i < count; i += 4 {
						cancels[i]()
					}
					time.Sleep(50 * time.Millisecond)
					synctest.Wait()
				}
				if mode == "shutdown" {
					a.Close()
				}
				if mode == "reconnect" {
					p.Close()
					fresh, _ := connect(t, a, b)
					current := startQuery(t, t.Context(), fresh)
					in := take(t, b)
					if current.Info().Generation == entries[0].call.Info().Generation || incoming(in.Info()) != outbound(current.Info()) {
						t.Fatal("wrong replacement generation")
					}
					if err := in.Respond(t.Context(), route); err != nil {
						t.Fatal(err)
					}
					expect(t, current.Done(), route, nil)
				}
				synctest.Wait()
				// Deliver in reverse wire order. The admission order of the
				// goroutines and the request content cannot identify a caller.
				for i := len(handles) - 1; i >= 0; i-- {
					h := handles[i]
					if r.claim(h.Info(), mapkit.GatewayV3ReportSMDeliveryStatus) != nil {
						t.Fatal("wrong procedure accepted")
					}
					e := r.claim(h.Info(), mapkit.GatewayV3SRISM)
					if e == nil {
						err := h.Ignore()
						if err != nil && err != mapkit.ErrTransport {
							t.Fatal(err)
						}
						continue
					}
					var err error
					if e.operation%2 == 0 {
						reply := route
						reply.NetworkNodeNumber = fmt.Sprint(99900000 + 100*e.revision + e.operation)
						err = h.Respond(t.Context(), reply)
					} else {
						err = h.ReturnError(t.Context(), mapkit.UnknownSubscriber{})
					}
					if err != nil {
						t.Fatal(err)
					}
				}
				finishers.Wait()
				for id, e := range entries {
					version := 1 + id/(count/2)
					var want mapkit.SRISMOutcome
					switch {
					case mode == "shutdown" || mode == "reconnect":
						want.Err = mapkit.ErrTransport
					case mode == "expire" && id%4 == 0:
						want.Err = context.Canceled
					case mode == "expire" && id%4 == 1:
						want.Err = context.DeadlineExceeded
					case id%2 == 1:
						want.Reply = mapkit.UnknownSubscriber{}
					default:
						reply := route
						reply.NetworkNodeNumber = fmt.Sprint(99900000 + 100*version + id)
						want.Reply = reply
					}
					if results[id] != want || e.revision != version || e.decided != (want.Err == nil) {
						t.Fatalf("operation %d: %+v, revision %d, decided %t, want %+v", id, results[id], e.revision, e.decided, want)
					}
				}
				if len(r.live) != 0 || a.Stats() != (mapkit.Stats{}) || b.Stats() != (mapkit.Stats{}) {
					t.Fatal("leaked registration or dialogue", len(r.live), a.Stats(), b.Stats())
				}
			})
		})
	}
}

func TestCallInfoDelayedDecision(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		a, b, p := pair(t)
		r := registry{live: make(map[callKey]*registration)}
		ctx, cancel := context.WithTimeout(t.Context(), 20*time.Millisecond)
		defer cancel()
		r.mu.Lock()
		c := startQuery(t, ctx, p)
		e := r.publish(ctx, c, 1, 1)
		r.mu.Unlock()
		in := take(t, b)
		if r.claim(in.Info(), mapkit.GatewayV3SRISM) != e {
			t.Fatal("decision missed")
		}
		// A timer can fire after the operation has expired while the remote
		// inbound handle still has time left. Recheck before sending.
		released := make(chan error, 1)
		go func() {
			time.Sleep(30 * time.Millisecond)
			if e.ctx.Err() != nil {
				released <- in.Ignore()
				return
			}
			released <- in.Respond(e.ctx, route)
		}()
		out := r.finish(t, e)
		if out.Err != context.DeadlineExceeded || len(r.live) != 0 {
			t.Fatal("delayed completion", out)
		}
		if err := <-released; err != nil {
			t.Fatal(err)
		}
		synctest.Wait()
		if a.Stats() != (mapkit.Stats{}) || b.Stats() != (mapkit.Stats{}) {
			t.Fatal("late traffic or retained work", a.Stats(), b.Stats())
		}
	})
}

func TestCallInfoAdmission(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		a := node(t, mapkit.Config{ID: "caller", MaxPending: 1})
		b := node(t, mapkit.Config{ID: "responder"})
		p, _ := connect(t, a, b)
		check := func(ctx context.Context, req mapkit.SRISMRequest, want error) {
			t.Helper()
			c, err := p.StartSRISM(ctx, req)
			if c != nil || !errors.Is(err, want) {
				t.Fatalf("rejected Start returned %v, %v, want %v", c, err, want)
			}
		}
		ctx, cancel := context.WithCancel(t.Context())
		cancel()
		check(ctx, query, context.Canceled)
		check(t.Context(), mapkit.SRISMRequest{}, codec.ErrParameter)
		c := startQuery(t, t.Context(), p)
		check(t.Context(), query, mapkit.ErrCapacity)
		p.Close()
		expect(t, c.Done(), nil, mapkit.ErrTransport)
		check(t.Context(), query, mapkit.ErrClosed)
		if !c.Info().BeginEnqueued || a.Stats() != (mapkit.Stats{}) {
			t.Fatal("incorrect rollback")
		}
	})
}

func TestCallInfoCapacityDrop(t *testing.T) {
	for _, mode := range []string{"timeout", "disconnect"} {
		t.Run(mode, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				a := node(t, mapkit.Config{ID: "a", MaxPending: 2, RequestTimeout: time.Minute})
				b := node(t, mapkit.Config{ID: "b", MaxInbound: 1, InboundTimeout: time.Minute})
				p, receiver, err := mapkit.ConnectMemory(a, b, 4)
				if err != nil {
					t.Fatal(err)
				}
				first := startQuery(t, t.Context(), p)
				held := take(t, b)
				second := startQuery(t, t.Context(), p)
				synctest.Wait()
				if b.Stats() != (mapkit.Stats{Inbound: 1, Dropped: 1}) || incoming(held.Info()) != outbound(first.Info()) {
					t.Fatal("expected one held request and one drop", b.Stats())
				}
				g := first.Info().Generation
				if receiver.DiscardStats() != (mapkit.DiscardStats{Generation: g, InboundCapacity: 1}) ||
					p.DiscardStats() != (mapkit.DiscardStats{Generation: g}) {
					t.Fatal("capacity drop attributed to wrong endpoint", receiver.DiscardStats(), p.DiscardStats())
				}
				if err := held.Ignore(); err != nil {
					t.Fatal(err)
				}
				start := time.Now()
				for _, second := range []time.Duration{5, 10, 59} {
					time.Sleep(time.Until(start.Add(second * time.Second)))
					synctest.Wait()
					if a.Stats() != (mapkit.Stats{Pending: 2, Dialogues: 2}) {
						t.Fatal("early completion", a.Stats())
					}
					if mode == "disconnect" {
						break
					}
				}
				want := mapkit.ErrTimeout
				if mode == "disconnect" {
					p.Close()
					want = mapkit.ErrTransport
				} else {
					time.Sleep(time.Until(start.Add(time.Minute)))
					synctest.Wait()
				}
				if a.Stats() != (mapkit.Stats{}) || b.Stats() != (mapkit.Stats{Dropped: 1}) {
					t.Fatal("invalid final state", a.Stats(), b.Stats())
				}
				for _, c := range []*mapkit.SRISMCall{first, second} {
					expect(t, c.Done(), nil, want)
					if !c.Info().BeginEnqueued {
						t.Fatal("drop erased local send")
					}
				}
			})
		})
	}
}
