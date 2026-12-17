// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Public AlertServiceCentre calls, dispatch, concurrent decisions and transaction cleanup.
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

func alertRequest() mapkit.AlertServiceCentreRequest {
	return mapkit.AlertServiceCentreRequest{MSISDN: query.MSISDN, ServiceCentreAddress: query.ServiceCentreAddress}
}

func requireAlert(t *testing.T, done <-chan mapkit.AlertServiceCentreOutcome, reply mapkit.AlertServiceCentreReply, err error) {
	t.Helper()
	got, ok := <-done
	if !ok || got.Reply != reply || !errors.Is(got.Err, err) {
		t.Fatalf("got %+v want %+v %v", got, reply, err)
	}
	if _, more := <-done; more {
		t.Fatal("duplicate completion")
	}
}

func TestAlertServiceCentreMixedQueue(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		a, b, p := pair(t)
		ctx := t.Context()
		if _, err := p.SubmitAlertServiceCentre(ctx, mapkit.AlertServiceCentreRequest{}); err != mapkit.ErrParameter {
			t.Fatal(err)
		}
		mt, mo := relayRequests(t)
		sri := submit(t, p)
		mtDone, err := p.SubmitMTForwardSM(ctx, mt)
		if err != nil {
			t.Fatal(err)
		}
		moDone, err := p.SubmitMOForwardSM(ctx, mo)
		if err != nil {
			t.Fatal(err)
		}
		call, err := p.StartAlertServiceCentre(ctx, alertRequest())
		if err != nil {
			t.Fatal(err)
		}
		s := take(t, b)
		m := relayTake(t, b).(*mapkit.MTForwardSMInbound)
		o := relayTake(t, b).(*mapkit.MOForwardSMInbound)
		in := relayTake(t, b).(*mapkit.AlertServiceCentreInbound)
		if in.Request() != alertRequest() || a.Stats().Pending != 4 || b.Stats().Inbound != 4 {
			t.Fatal(a.Stats(), b.Stats())
		}
		if err = in.Continue(ctx); err != nil {
			t.Fatal(err)
		}
		<-call.Accepted()
		time.Sleep(50 * time.Millisecond)
		if err = in.ReturnError(ctx, mapkit.AlertServiceCentreError{Code: mapkit.SMDeliveryFailure}); err != codec.ErrComponent {
			t.Fatal(err)
		}
		if err = in.RespondInContinue(ctx, nil); err != codec.ErrComponent {
			t.Fatal(err)
		}
		if err = in.ReturnError(ctx, mapkit.AlertServiceCentreError{Code: mapkit.DataMissing, NetworkResource: mapkit.Some(uint8(0))}); err != mapkit.ErrParameter {
			t.Fatal(err)
		}
		failure := mapkit.AlertServiceCentreError{Code: mapkit.SystemFailure, NetworkResource: mapkit.Some(uint8(0))}
		if err = in.ReturnError(ctx, failure); err != nil {
			t.Fatal(err)
		}
		requireAlert(t, call.Done(), failure, nil)
		if err = in.Respond(ctx); err != mapkit.ErrDecided {
			t.Fatal(err)
		}
		if err = o.Respond(ctx, mapkit.ForwardSMResult{}); err != nil {
			t.Fatal(err)
		}
		requireForward(t, moDone, mapkit.ForwardSMResult{}, nil)
		if err = m.Respond(ctx, mapkit.ForwardSMResult{}); err != nil {
			t.Fatal(err)
		}
		requireForward(t, mtDone, mapkit.ForwardSMResult{}, nil)
		if err = s.Respond(ctx, route); err != nil {
			t.Fatal(err)
		}
		if out := <-sri; out.Err != nil || out.Reply != route {
			t.Fatal(out)
		}
		synctest.Wait()
		if a.Stats() != (mapkit.Stats{}) || b.Stats() != (mapkit.Stats{}) {
			t.Fatal(a.Stats(), b.Stats())
		}
	})
}

func TestAlertServiceCentreHandler(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		a, b, p := pair(t)
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		worker := make(chan error, 1)
		go func() { worker <- b.Serve(ctx, mapkit.Handlers{OnSRISM: direct}) }()
		_, err := p.AlertServiceCentre(ctx, alertRequest())
		var reject mapkit.ComponentReject
		if !errors.As(err, &reject) || reject.Problem != (mapkit.Problem{Class: mapkit.InvokeProblem, Code: 1}) {
			t.Fatal(err)
		}
		cancel()
		if err = <-worker; err != context.Canceled {
			t.Fatal(err)
		}

		live, stop := context.WithCancel(t.Context())
		defer stop()
		h := mapkit.Handlers{OnAlertServiceCentre: func(ctx context.Context, in *mapkit.AlertServiceCentreInbound) error {
			if v, ok := in.Request().SMSGMSCAlertEvent.Get(); ok && v == mapkit.MSAvailableForMTSMS {
				return in.RespondInContinue(ctx, mapkit.AlertServiceCentreResult{})
			}
			return in.ReturnError(ctx, mapkit.AlertServiceCentreError{Code: mapkit.DataMissing})
		}}
		for range 2 {
			go func() { worker <- b.Serve(live, h) }()
		}
		var callers sync.WaitGroup
		for i := range 16 {
			callers.Go(func() {
				r := alertRequest()
				var want mapkit.AlertServiceCentreReply = mapkit.AlertServiceCentreError{Code: mapkit.DataMissing}
				if i%2 == 0 {
					r.MSISDN, r.IMSI, r.SMSGMSCAlertEvent = mapkit.DummyMSISDN, route.IMSI, mapkit.Some(mapkit.MSAvailableForMTSMS)
					want = mapkit.AlertServiceCentreResult{}
				}
				got, err := p.AlertServiceCentre(live, r)
				if err != nil || got != want {
					t.Error(got, err)
				}
			})
		}
		callers.Wait()
		stop()
		for range 2 {
			if err := <-worker; err != context.Canceled {
				t.Fatal(err)
			}
		}
		synctest.Wait()
		if a.Stats() != (mapkit.Stats{}) || b.Stats() != (mapkit.Stats{}) {
			t.Fatal(a.Stats(), b.Stats())
		}
	})
}

func TestAlertServiceCentreLifecycle(t *testing.T) {
	for _, mode := range []string{"ignored", "expired", "cancel", "close", "refusal", "abort", "reject", "race"} {
		t.Run(mode, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				a, b, p := pair(t)
				ctx, cancel := context.WithCancel(t.Context())
				defer cancel()
				call, err := p.StartAlertServiceCentre(ctx, alertRequest())
				if err != nil {
					t.Fatal(err)
				}
				in := relayTake(t, b).(*mapkit.AlertServiceCentreInbound)
				var want error
				var reply mapkit.AlertServiceCentreReply
				switch mode {
				case "ignored":
					err = in.Ignore()
					want = mapkit.ErrTimeout
				case "expired":
					time.Sleep(3 * time.Second)
					if in.Respond(ctx) != mapkit.ErrTimeout {
						t.Fatal("expired handle")
					}
					want = mapkit.ErrTimeout
				case "cancel":
					cancel()
					err = in.Ignore()
					want = context.Canceled
				case "close":
					p.Close()
					want = mapkit.ErrTransport
				case "refusal":
					if err = in.Abort(ctx, mapkit.DialogueRefusal{Procedure: mapkit.MTRelayV3}); err != codec.ErrDialogue {
						t.Fatal(err)
					}
					err = in.Abort(ctx, mapkit.DialogueRefusal{Diagnostic: 2})
					want = mapkit.DialogueRefusal{Diagnostic: 2, Procedure: mapkit.AlertV2}
				case "abort":
					if err = in.Continue(ctx); err != nil {
						t.Fatal(err)
					}
					<-call.Accepted()
					err = call.Abort(ctx, mapkit.UserAbort{})
					want = mapkit.ErrAborted
					<-in.Done()
					if in.Err() != (mapkit.UserAbort{}) {
						t.Fatal(in.Err())
					}
				case "reject":
					problem := mapkit.Problem{Class: mapkit.InvokeProblem, Code: 2}
					err = in.RejectInContinue(ctx, problem)
					want = mapkit.ComponentReject{HasInvokeID: true, InvokeID: 1, Problem: problem}
				case "race":
					results := make(chan error, 2)
					for range 2 {
						go func() { results <- in.Respond(ctx) }()
					}
					x, y := <-results, <-results
					if !(x == nil && y == mapkit.ErrDecided || y == nil && x == mapkit.ErrDecided) {
						t.Fatal(x, y)
					}
					reply = mapkit.AlertServiceCentreResult{}
				}
				if err != nil {
					t.Fatal(err)
				}
				requireAlert(t, call.Done(), reply, want)
				synctest.Wait()
				if a.Stats() != (mapkit.Stats{}) || b.Stats() != (mapkit.Stats{}) {
					t.Fatal(a.Stats(), b.Stats())
				}
			})
		})
	}
}
