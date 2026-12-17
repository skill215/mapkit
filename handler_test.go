// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Serve cancellation, handler failure and bounded parallel dispatch tests.
// SPDX-AI-Date: 2026-12-17

package mapkit_test

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/skill215/mapkit"
)

func TestHandlerExitReleasesHandle(t *testing.T) {
	failure := errors.New("handler failure")
	for _, tc := range []struct {
		name      string
		ret, want error
	}{
		{"missing decision", nil, mapkit.ErrUndecided},
		{"application failure", failure, failure},
	} {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				_, b, p := pair(t)
				done := submit(t, p)
				err := b.Serve(t.Context(), mapkit.Handlers{OnSRISM: func(context.Context, *mapkit.SRISMInbound) error { return tc.ret }})
				if err != tc.want || b.Stats().Inbound != 0 {
					t.Fatalf("exit %v, stats %+v", err, b.Stats())
				}
				expect(t, done, nil, mapkit.ErrTimeout)
			})
		})
	}
}

func TestServeCancellationAndLinkLoss(t *testing.T) {
	for _, mode := range []string{"cancel", "disconnect", "deadline"} {
		t.Run(mode, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				_, b, p := pair(t)
				done := submit(t, p)
				ctx, cancel := context.WithCancel(t.Context())
				defer cancel()
				started := make(chan struct{})
				exit := make(chan error, 1)
				go func() {
					exit <- b.Serve(ctx, mapkit.Handlers{OnSRISM: func(call context.Context, in *mapkit.SRISMInbound) error {
						close(started)
						<-call.Done()
						return call.Err()
					}})
				}()
				<-started
				switch mode {
				case "cancel":
					cancel()
				case "disconnect":
					p.Close()
				case "deadline":
					time.Sleep(2 * time.Second)
				}
				if err := <-exit; err != context.Canceled && err != context.DeadlineExceeded {
					t.Fatalf("callback context: %v", err)
				}
				if b.Stats().Inbound != 0 {
					t.Fatal("retained handle")
				}
				want := mapkit.ErrTimeout
				if mode == "disconnect" {
					want = mapkit.ErrTransport
				}
				expect(t, done, nil, want)
			})
		})
	}
}

// Interrupt every worker inside a callback. The same workers must serve B
// after A reconnects or its inbound budget expires, without supervision.
func TestServeWorkerContinuity(t *testing.T) {
	for _, tc := range []struct {
		name    string
		workers int
		expire  bool
	}{
		{"disconnect", 1, false},
		{"pool", 4, false},
		{"deadline", 1, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				a := node(t, mapkit.Config{ID: "a", RequestTimeout: 2 * time.Second})
				b := node(t, mapkit.Config{ID: "b"})
				hub := node(t, mapkit.Config{ID: "hub", InboundTimeout: time.Second})
				pb, _ := connect(t, b, hub)
				ctx, stop := context.WithCancel(t.Context())
				defer stop()
				entered := make(chan struct{}, tc.workers)
				exit := make(chan error, tc.workers)
				h := mapkit.Handlers{OnSRISM: func(call context.Context, in *mapkit.SRISMInbound) error {
					if in.Info().PeerID == "a" {
						entered <- struct{}{}
						<-call.Done()
						return nil
					}
					return in.Respond(call, route)
				}}
				for range tc.workers {
					go func() { exit <- hub.Serve(ctx, h) }()
				}
				for range 3 {
					pa, _ := connect(t, a, hub)
					requests := make([]<-chan mapkit.SRISMOutcome, tc.workers)
					for i := range requests {
						requests[i] = submit(t, pa)
					}
					for range requests {
						select {
						case <-entered:
						case err := <-exit:
							t.Fatalf("worker exited: %v", err)
						case <-time.After(time.Second):
							t.Fatal("callback did not start")
						}
					}
					want := mapkit.ErrTransport
					if tc.expire {
						want = mapkit.ErrTimeout
					} else {
						pa.Close()
					}
					for _, done := range requests {
						expect(t, done, nil, want)
					}
					pa.Close()
					request, cancel := context.WithTimeout(ctx, time.Second)
					got, err := pb.SendRoutingInfoForSM(request, query)
					cancel()
					if err != nil || got != route {
						t.Fatalf("healthy peer reply %T, error %v, hub %+v", got, err, hub.Stats())
					}
				}
				stop()
				for range tc.workers {
					if err := <-exit; err != context.Canceled {
						t.Fatal(err)
					}
				}
				for _, n := range []*mapkit.Node{a, b, hub} {
					if stats := n.Stats(); stats != (mapkit.Stats{}) {
						t.Fatal(stats)
					}
				}
			})
		})
	}
}

func TestServeRetirementErrors(t *testing.T) {
	for _, tc := range []struct {
		name      string
		ret, want error
	}{
		{"same sentinel", mapkit.ErrTransport, mapkit.ErrTransport},
		{"shutdown", nil, mapkit.ErrClosed},
		{"cancel", nil, context.Canceled},
	} {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				_, hub, p := pair(t)
				ctx, cancel := context.WithCancel(t.Context())
				defer cancel()
				done := submit(t, p)
				err := hub.Serve(ctx, mapkit.Handlers{OnSRISM: func(call context.Context, in *mapkit.SRISMInbound) error {
					switch tc.name {
					case "shutdown":
						hub.Close()
					case "cancel":
						cancel()
					default:
						p.Close()
					}
					<-call.Done()
					return tc.ret
				}})
				if err != tc.want || hub.Stats().Inbound != 0 {
					t.Fatal(err, hub.Stats())
				}
				p.Close()
				expect(t, done, nil, mapkit.ErrTransport)
			})
		})
	}
}

func TestBoundedWorkers(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		a, b, p := pair(t)
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		var visits atomic.Int32
		h := mapkit.Handlers{OnSRISM: func(ctx context.Context, in *mapkit.SRISMInbound) error {
			visits.Add(1)
			if in.Request().MSISDN == query.MSISDN {
				time.Sleep(100 * time.Millisecond)
				return in.Respond(ctx, route)
			}
			return in.ReturnError(ctx, mapkit.UnknownSubscriber{})
		}}
		var workers sync.WaitGroup
		for range 4 {
			workers.Go(func() {
				if err := b.Serve(ctx, h); err != context.Canceled {
					t.Errorf("worker: %v", err)
				}
			})
		}
		var calls [32]<-chan mapkit.SRISMOutcome
		var clients sync.WaitGroup
		for i := range calls {
			clients.Go(func() {
				q := query
				if i%2 == 1 {
					q.MSISDN = "99900001235"
				}
				ch, err := p.SubmitSRISM(ctx, q)
				if err != nil {
					t.Errorf("submit: %v", err)
				}
				calls[i] = ch
			})
		}
		clients.Wait()
		for i, ch := range calls {
			var want mapkit.SRISMReply = route
			if i%2 == 1 {
				want = mapkit.UnknownSubscriber{}
			}
			expect(t, ch, want, nil)
		}
		cancel()
		workers.Wait()
		if visits.Load() != int32(len(calls)) || a.Stats().Pending != 0 || b.Stats().Inbound != 0 {
			t.Fatal("bad final counts")
		}
	})
}
