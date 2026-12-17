// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Application-visible abort control, typed remote failures, worker isolation and races.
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

func TestRemoteFailures(t *testing.T) {
	problem := mapkit.Problem{Class: mapkit.InvokeProblem, Code: 1}
	reject := mapkit.ComponentReject{Problem: problem, HasInvokeID: true, InvokeID: 1}
	for _, tc := range []struct {
		name                 string
		accepted, inContinue bool
		want                 error
	}{
		{"user", false, false, mapkit.UserAbort{Reason: mapkit.UserResourceLimitation}},
		{"accepted user", true, false, mapkit.UserAbort{Reason: mapkit.ResourceUnavailable, Detail: 1}},
		{"provider", false, false, mapkit.ProviderAbort{Source: mapkit.DialogueProvider}},
		{"transaction", true, false, mapkit.ProviderAbort{Source: mapkit.TransactionProvider, Cause: 4}},
		{"MAP provider", true, false, mapkit.ProviderAbort{Source: mapkit.MAPProvider, Cause: 1}},
		{"refusal", false, false, mapkit.DialogueRefusal{Diagnostic: 2, AlternativeVersion: 2}},
		{"refusal reason zero", false, false, mapkit.DialogueRefusal{HasReason: true}},
		{"reject in direct End", false, false, reject},
		{"reject after acceptance", true, false, reject},
		{"reject in Continue", false, true, reject},
		{"reject in later Continue", true, true, reject},
	} {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				a, b, p := pair(t)
				done := submit(t, p)
				in := take(t, b)
				ctx := t.Context()
				if tc.accepted {
					if err := in.Continue(ctx); err != nil {
						t.Fatal(err)
					}
					if err := in.Abort(ctx, &mapkit.DialogueRefusal{}); err != mapkit.ErrAlreadyContinued {
						t.Fatal(err)
					}
				}
				var err error
				if cause, ok := tc.want.(mapkit.AbortCause); ok {
					err = in.Abort(ctx, cause)
				} else if tc.inContinue {
					err = in.RejectInContinue(ctx, problem)
				} else {
					err = in.Reject(ctx, problem)
				}
				if err != nil || in.Err() != nil || in.Ignore() != mapkit.ErrDecided {
					t.Fatalf("commit %v, %v", err, in.Err())
				}
				expect(t, done, nil, tc.want)
				synctest.Wait()
				if a.Stats() != (mapkit.Stats{}) || b.Stats() != (mapkit.Stats{}) {
					t.Fatal(a.Stats(), b.Stats())
				}
			})
		})
	}
}

func TestInvalidFailureKeepsHandle(t *testing.T) {
	_, b, p := pair(t)
	done := submit(t, p)
	in := take(t, b)
	ctx := t.Context()
	canceled, cancel := context.WithCancel(ctx)
	cancel()
	if err := in.Abort(canceled, mapkit.UserAbort{}); err != context.Canceled {
		t.Fatal(err)
	}
	for _, cause := range []mapkit.AbortCause{nil, (*mapkit.UserAbort)(nil), mapkit.ProviderAbort{Source: mapkit.MissingDialogue}, mapkit.DialogueRefusal{Diagnostic: 10}} {
		if err := in.Abort(ctx, cause); err != codec.ErrDialogue {
			t.Fatal(err)
		}
	}
	for _, problem := range []mapkit.Problem{{Class: mapkit.ReturnResultProblem}, {Class: mapkit.ReturnErrorProblem}, {Class: mapkit.InvokeProblem, Code: 10}} {
		if err := in.Reject(ctx, problem); err != codec.ErrComponent {
			t.Fatal(err)
		}
	}
	if err := in.Respond(ctx, route); err != nil {
		t.Fatal(err)
	}
	expect(t, done, route, nil)
}

func TestCallAbortScope(t *testing.T) {
	for _, mode := range []string{"opening", "accepted", "context"} {
		t.Run(mode, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				a, b, p := pair(t)
				ctx, cancel := context.WithCancel(t.Context())
				defer cancel()
				call, err := p.StartSRISM(ctx, query)
				if err != nil {
					t.Fatal(err)
				}
				in := take(t, b)
				if mode != "opening" {
					if err := in.Continue(ctx); err != nil {
						t.Fatal(err)
					}
					select {
					case <-call.Accepted():
					case <-call.Done():
						t.Fatal("completed before acceptance")
					}
				}
				cause := mapkit.UserAbort{Reason: mapkit.ProcedureCancellation, Detail: 6}
				if err := call.Abort(ctx, mapkit.UserAbort{Detail: 1}); err != codec.ErrDialogue {
					t.Fatal(err)
				}
				stopCtx, stop := context.WithCancel(ctx)
				stop()
				if err := call.Abort(stopCtx, cause); err != context.Canceled {
					t.Fatal(err)
				}
				if mode == "context" {
					cancel()
					expect(t, call.Done(), nil, context.Canceled)
				} else {
					if err := call.Abort(ctx, cause); err != nil {
						t.Fatal(err)
					}
					expect(t, call.Done(), nil, mapkit.ErrAborted)
				}
				if err := call.Abort(t.Context(), cause); err != mapkit.ErrDecided {
					t.Fatal(err)
				}
				synctest.Wait()
				if mode == "accepted" {
					var got mapkit.UserAbort
					if !errors.As(in.Err(), &got) || got != cause || in.Respond(t.Context(), route) != cause {
						t.Fatalf("remote cause %#v", in.Err())
					}
				} else if b.Stats().Inbound != 1 || in.Ignore() != nil {
					t.Fatal("local cancellation sent a wire abort")
				}
				if a.Stats() != (mapkit.Stats{}) || b.Stats() != (mapkit.Stats{}) {
					t.Fatal(a.Stats(), b.Stats())
				}
			})
		})
	}
}

func TestAbortedHandlerKeepsServing(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		_, b, p := pair(t)
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		exit := make(chan error, 1)
		observed := make(chan error, 1)
		go func() {
			first := true
			exit <- b.Serve(ctx, mapkit.Handlers{OnSRISM: func(ctx context.Context, in *mapkit.SRISMInbound) error {
				if !first {
					return in.Respond(ctx, route)
				}
				first = false
				if err := in.Continue(ctx); err != nil {
					return err
				}
				<-ctx.Done()
				observed <- in.Err()
				return ctx.Err()
			}})
		}()
		call, err := p.StartSRISM(ctx, query)
		if err != nil {
			t.Fatal(err)
		}
		<-call.Accepted()
		cause := mapkit.UserAbort{Reason: mapkit.UserSpecificReason}
		if err := call.Abort(ctx, cause); err != nil {
			t.Fatal(err)
		}
		expect(t, call.Done(), nil, mapkit.ErrAborted)
		if err := <-observed; err != cause {
			t.Fatal(err)
		}
		got, err := p.SendRoutingInfoForSM(ctx, query)
		if err != nil || got != route {
			t.Fatal(got, err)
		}
		cancel()
		if err := <-exit; err != context.Canceled {
			t.Fatal(err)
		}
	})
}

func TestAbortRacingTerminalEvents(t *testing.T) {
	for range 32 {
		a, b, p := pair(t)
		ctx, cancel := context.WithCancel(t.Context())
		call, err := p.StartSRISM(ctx, query)
		if err != nil {
			cancel()
			t.Fatal(err)
		}
		in := take(t, b)
		if err := in.Continue(ctx); err != nil {
			cancel()
			t.Fatal(err)
		}
		select {
		case <-call.Accepted():
		case <-time.After(2 * time.Second):
			cancel()
			t.Fatal("no Continue")
		}
		copyOfHandle := *in
		var wg sync.WaitGroup
		wg.Go(func() { _ = call.Abort(t.Context(), mapkit.UserAbort{}) })
		wg.Go(func() { _ = copyOfHandle.Abort(t.Context(), mapkit.ProviderAbort{}) })
		wg.Go(func() { _ = in.RejectInContinue(t.Context(), mapkit.Problem{Class: mapkit.GeneralProblem}) })
		wg.Go(func() { _ = in.Respond(t.Context(), route) })
		wg.Go(cancel)
		wg.Go(p.Close)
		wg.Wait()
		out, ok := <-call.Done()
		if !ok {
			t.Fatal("missing outcome")
		}
		switch out.Err {
		case nil:
			if out.Reply != route {
				t.Fatal(out)
			}
		case mapkit.ErrAborted, mapkit.ErrTransport, context.Canceled, mapkit.ProviderAbort{}, mapkit.ComponentReject{Problem: mapkit.Problem{Class: mapkit.GeneralProblem}, HasInvokeID: true, InvokeID: 1}:
			if out.Reply != nil {
				t.Fatal(out)
			}
		default:
			t.Fatal(out)
		}
		if _, ok := <-call.Done(); ok || a.Stats().Dialogues != 0 || b.Stats().Inbound != 0 {
			t.Fatal("multiple outcomes or retained state")
		}
	}
}
