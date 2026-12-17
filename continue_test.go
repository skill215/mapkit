// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Public Continue sequences, handler behavior and concurrent decisions over memory links.
// SPDX-AI-Date: 2026-12-16

package mapkit_test

import (
	"context"
	"errors"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/skill215/mapkit"
	"github.com/skill215/mapkit/codec"
)

func TestContinueSequences(t *testing.T) {
	for _, tc := range []struct {
		name                         string
		acceptFirst, replyInContinue bool
		reply                        mapkit.SRISMReply
	}{
		{"accept then result in End", true, false, route},
		{"accept then error in End", true, false, mapkit.UnknownSubscriber{}},
		{"result then empty End", false, true, route},
		{"error then empty End", false, true, mapkit.UnknownSubscriber{}},
		{"accept then result then empty End", true, true, route},
	} {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				a, b, p := pair(t)
				done := submit(t, p)
				in := take(t, b)
				ctx := t.Context()
				other := *in
				canceled, cancel := context.WithCancel(ctx)
				cancel()
				if err := in.Continue(canceled); err != context.Canceled {
					t.Fatal(err)
				}
				if err := other.RespondInContinue(ctx, mapkit.SRISMResult{}); err != codec.ErrParameter {
					t.Fatal(err)
				}
				if err := in.RespondInContinue(ctx, nil); err != codec.ErrComponent {
					t.Fatal(err)
				}
				if tc.acceptFirst {
					if err := in.Continue(ctx); err != nil {
						t.Fatal(err)
					}
					if err := other.Continue(ctx); err != mapkit.ErrAlreadyContinued {
						t.Fatal(err)
					}
					time.Sleep(200 * time.Millisecond)
					synctest.Wait()
					if got := a.Stats(); got != (mapkit.Stats{Pending: 1, Dialogues: 1}) || b.Stats().Inbound != 1 {
						t.Fatalf("after acceptance %+v, %+v", got, b.Stats())
					}
					select {
					case <-in.Done():
						t.Fatal("Continue consumed the decision")
					case <-done:
						t.Fatal("Continue completed an invoke without a component")
					default:
					}
				}
				var err error
				if tc.replyInContinue {
					err = other.RespondInContinue(ctx, tc.reply)
				} else if cause, ok := tc.reply.(mapkit.SRISMError); ok {
					err = other.ReturnError(ctx, cause)
				} else {
					err = other.Respond(ctx, route)
				}
				if err != nil {
					t.Fatal(err)
				}
				expect(t, done, tc.reply, nil)
				synctest.Wait()
				if in.Continue(ctx) != mapkit.ErrDecided || in.Err() != nil || a.Stats() != (mapkit.Stats{}) || b.Stats() != (mapkit.Stats{}) {
					t.Fatalf("final stats %+v, %+v", a.Stats(), b.Stats())
				}
			})
		})
	}
}

func TestContinueRequiresDecision(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		a, b, p := pair(t)
		done := submit(t, p)
		err := b.Serve(t.Context(), mapkit.Handlers{OnSRISM: func(ctx context.Context, in *mapkit.SRISMInbound) error {
			return in.Continue(ctx)
		}})
		if err != mapkit.ErrUndecided || b.Stats().Inbound != 0 {
			t.Fatalf("undecided: %v %+v", err, b.Stats())
		}
		expect(t, done, nil, mapkit.ErrTimeout)
		if a.Stats() != (mapkit.Stats{}) {
			t.Fatal(a.Stats())
		}
	})
}

func TestContinueAndCloseRace(t *testing.T) {
	for range 32 {
		a, b, p := pair(t)
		done := submit(t, p)
		in := take(t, b)
		other := *in
		ctx := t.Context()
		var wg sync.WaitGroup
		for _, act := range []func() error{
			func() error { return in.Continue(ctx) },
			func() error { return other.RespondInContinue(ctx, route) },
			func() error { return in.Respond(ctx, route) },
		} {
			wg.Go(func() {
				if err := act(); err != nil && err != mapkit.ErrDecided && err != mapkit.ErrTransport {
					t.Errorf("response: %v", err)
				}
			})
		}
		wg.Go(p.Close)
		wg.Go(a.Close)
		wg.Go(b.Close)
		wg.Wait()
		out, ok := <-done
		if !ok || out != (mapkit.SRISMOutcome{Reply: route}) && out != (mapkit.SRISMOutcome{Err: mapkit.ErrTransport}) {
			t.Fatalf("outcome %+v", out)
		}
		if _, ok := <-done; ok || a.Stats().Dialogues != 0 || b.Stats().Inbound != 0 {
			t.Fatalf("leaked: %+v, %+v", a.Stats(), b.Stats())
		}
	}
}

func TestBidirectionalContinue(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		a := node(t, mapkit.Config{ID: "a"})
		b := node(t, mapkit.Config{ID: "b"})
		p, q := connect(t, a, b)
		first, second := submit(t, p), submit(t, q)
		left, right := take(t, a), take(t, b)
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		if err := errors.Join(left.Continue(ctx), right.Continue(ctx)); err != nil {
			t.Fatal(err)
		}
		synctest.Wait()
		for _, n := range []*mapkit.Node{a, b} {
			if got := n.Stats(); got != (mapkit.Stats{Pending: 1, Dialogues: 1, Inbound: 1}) {
				t.Fatal(got)
			}
		}
		if err := errors.Join(right.Respond(ctx, route), left.RespondInContinue(ctx, mapkit.UnknownSubscriber{})); err != nil {
			t.Fatal(err)
		}
		expect(t, first, route, nil)
		expect(t, second, mapkit.UnknownSubscriber{}, nil)
		synctest.Wait()
		if a.Stats() != (mapkit.Stats{}) || b.Stats() != (mapkit.Stats{}) {
			t.Fatal(a.Stats(), b.Stats())
		}
	})
}

func TestSynchronousContinueHandler(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		a, b, p := pair(t)
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		exit := make(chan error, 1)
		go func() {
			exit <- b.Serve(ctx, mapkit.Handlers{OnSRISM: func(ctx context.Context, in *mapkit.SRISMInbound) error {
				if err := in.Continue(ctx); err != nil {
					return err
				}
				time.Sleep(time.Millisecond)
				return in.RespondInContinue(ctx, route)
			}})
		}()
		got, err := p.SendRoutingInfoForSM(ctx, query)
		if err != nil || got != route {
			t.Fatalf("reply %v, %v", got, err)
		}
		cancel()
		if err := <-exit; err != context.Canceled {
			t.Fatal(err)
		}
		synctest.Wait()
		if a.Stats() != (mapkit.Stats{}) || b.Stats() != (mapkit.Stats{}) {
			t.Fatal(a.Stats(), b.Stats())
		}
	})
}
