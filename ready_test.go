// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Six-operation exchanges, typed ReadyForSM decisions, deadlines and memory benchmark.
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

func readyRequest(reason mapkit.AlertReason) mapkit.ReadyForSMRequest {
	return mapkit.ReadyForSMRequest{IMSI: route.IMSI, AlertReason: reason}
}

func requireReady(t *testing.T, done <-chan mapkit.ReadyForSMOutcome, want mapkit.ReadyForSMReply, err error) {
	t.Helper()
	got, ok := <-done
	if !ok || got.Reply != want || !errors.Is(got.Err, err) {
		t.Fatalf("got %+v want %+v %v", got, want, err)
	}
	if _, ok := <-done; ok {
		t.Fatal("duplicate completion")
	}
}

func TestReadyForSMSixOperations(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		a, b, p := pair(t)
		ctx := t.Context()
		if _, err := p.ReadyForSM(ctx, mapkit.ReadyForSMRequest{}); err != mapkit.ErrParameter {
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
		alert, err := p.SubmitAlertServiceCentre(ctx, alertRequest())
		if err != nil {
			t.Fatal(err)
		}
		report, err := p.SubmitReportSMDeliveryStatus(ctx, reportRequest(mapkit.DeliveryAbsentSubscriber))
		if err != nil {
			t.Fatal(err)
		}
		req := readyRequest(mapkit.MSPresent)
		req.MaximumUEAvailabilityTime = mapkit.Some(uint32(0))
		call, err := p.StartReadyForSM(ctx, req)
		if err != nil {
			t.Fatal(err)
		}

		s := take(t, b)
		m := relayTake(t, b).(*mapkit.MTForwardSMInbound)
		o := relayTake(t, b).(*mapkit.MOForwardSMInbound)
		al := relayTake(t, b).(*mapkit.AlertServiceCentreInbound)
		rep := relayTake(t, b).(*mapkit.ReportSMDeliveryStatusInbound)
		in := relayTake(t, b).(*mapkit.ReadyForSMInbound)
		ids := make(map[codec.TransactionID]bool)
		for _, v := range []mapkit.Inbound{s, m, o, al, rep, in} {
			ids[v.Info().TransactionID] = true
		}
		if len(ids) != 6 || in.Request() != req || a.Stats().Pending != 6 || b.Stats().Inbound != 6 {
			t.Fatal("incorrect admission", a.Stats(), b.Stats())
		}
		if err = in.Continue(ctx); err != nil {
			t.Fatal(err)
		}
		<-call.Accepted()
		time.Sleep(50 * time.Millisecond)
		if err = in.ReturnError(ctx, mapkit.ReadyForSMError{Code: mapkit.SystemFailure}); err != codec.ErrComponent {
			t.Fatal(err)
		}
		if err = in.RespondInContinue(ctx, nil); err != codec.ErrComponent {
			t.Fatal(err)
		}
		if err = in.RespondInContinue(ctx, (*mapkit.ReadyForSMResult)(nil)); err != codec.ErrComponent {
			t.Fatal(err)
		}
		empty := mapkit.ReadyForSMResult{Parameter: mapkit.Some(mapkit.ReadyForSMResultParam{})}
		if err = in.Respond(ctx, empty); err != nil {
			t.Fatal(err)
		}
		requireReady(t, call.Done(), empty, nil)
		if err = in.Ignore(); err != mapkit.ErrDecided {
			t.Fatal(err)
		}
		if err = rep.Respond(ctx, mapkit.ReportSMDeliveryStatusResult{}); err != nil {
			t.Fatal(err)
		}
		requireReport(t, report, mapkit.ReportSMDeliveryStatusResult{}, nil)
		if err = al.Respond(ctx); err != nil {
			t.Fatal(err)
		}
		requireAlert(t, alert, mapkit.AlertServiceCentreResult{}, nil)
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
		expect(t, sri, route, nil)
		synctest.Wait()
		if a.Stats() != (mapkit.Stats{}) || b.Stats() != (mapkit.Stats{}) {
			t.Fatal(a.Stats(), b.Stats())
		}
	})
}

func TestReadyForSMHandlers(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		a, b, p := pair(t)
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		unknown := mapkit.ReadyForSMError{Code: mapkit.UnknownSubscriberCode,
			Parameter: mapkit.Some(mapkit.ReadyForSMErrorParam{Diagnostic: mapkit.Some(mapkit.IMSIUnknown)})}
		h := mapkit.Handlers{OnReadyForSM: func(ctx context.Context, in *mapkit.ReadyForSMInbound) error {
			r := in.Request()
			if r.IMSI != route.IMSI {
				return in.ReturnError(ctx, unknown)
			}
			if r.AlertReason == mapkit.MemoryAvailable {
				return in.RespondInContinue(ctx, mapkit.ReadyForSMResult{})
			}
			return in.Respond(ctx, mapkit.ReadyForSMResult{Parameter: mapkit.Some(mapkit.ReadyForSMResultParam{})})
		}}
		workers := make(chan error, 2)
		for range 2 {
			go func() { workers <- b.Serve(ctx, h) }()
		}
		var callers sync.WaitGroup
		for i := range 24 {
			callers.Go(func() {
				req := readyRequest(mapkit.MSPresent)
				var want mapkit.ReadyForSMReply = mapkit.ReadyForSMResult{Parameter: mapkit.Some(mapkit.ReadyForSMResultParam{})}
				switch i % 3 {
				case 1:
					req.AlertReason = mapkit.MemoryAvailable
					want = mapkit.ReadyForSMResult{}
				case 2:
					req.IMSI = "001010000000043"
					want = unknown
				}
				got, err := p.ReadyForSM(ctx, req)
				if err != nil || got != want {
					t.Error(got, err)
				}
			})
		}
		callers.Wait()
		cancel()
		for range 2 {
			if err := <-workers; err != context.Canceled {
				t.Fatal(err)
			}
		}
		synctest.Wait()
		if a.Stats() != (mapkit.Stats{}) || b.Stats() != (mapkit.Stats{}) {
			t.Fatal(a.Stats(), b.Stats())
		}
	})
}

func TestReadyForSMLifecycle(t *testing.T) {
	for _, mode := range []string{"silent", "expiry", "cancel", "close", "shutdown", "abort", "refusal", "reject", "race"} {
		t.Run(mode, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				a, b, p := pair(t)
				ctx, cancel := context.WithCancel(t.Context())
				defer cancel()
				call, err := p.StartReadyForSM(ctx, readyRequest(mapkit.MemoryAvailable))
				if err != nil {
					t.Fatal(err)
				}
				in := relayTake(t, b).(*mapkit.ReadyForSMInbound)
				var want error
				var reply mapkit.ReadyForSMReply
				switch mode {
				case "silent":
					err = in.Ignore()
					want = mapkit.ErrTimeout
				case "expiry":
					time.Sleep(3 * time.Second)
					want = mapkit.ErrTimeout
					if in.Respond(ctx, mapkit.ReadyForSMResult{}) != mapkit.ErrTimeout {
						t.Fatal("expired handle")
					}
				case "cancel":
					cancel()
					err = in.Ignore()
					want = context.Canceled
				case "close":
					p.Close()
					want = mapkit.ErrTransport
				case "shutdown":
					a.Close()
					want = mapkit.ErrTransport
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
				case "refusal":
					if err = in.Abort(ctx, mapkit.DialogueRefusal{Procedure: mapkit.AlertV2}); err != codec.ErrDialogue {
						t.Fatal(err)
					}
					err = in.Abort(ctx, mapkit.DialogueRefusal{Diagnostic: 2})
					want = mapkit.DialogueRefusal{Procedure: mapkit.MWDManagementV3, Diagnostic: 2}
				case "reject":
					problem := mapkit.Problem{Class: mapkit.InvokeProblem, Code: 2}
					err = in.RejectInContinue(ctx, problem)
					want = mapkit.ComponentReject{HasInvokeID: true, InvokeID: 1, Problem: problem}
				case "race":
					copyOfHandle := *in
					results := make(chan error, 2)
					go func() { results <- in.Respond(ctx, mapkit.ReadyForSMResult{}) }()
					go func() { results <- copyOfHandle.Respond(ctx, mapkit.ReadyForSMResult{}) }()
					x, y := <-results, <-results
					if !(x == nil && y == mapkit.ErrDecided || y == nil && x == mapkit.ErrDecided) {
						t.Fatal(x, y)
					}
					reply = mapkit.ReadyForSMResult{}
				}
				if err != nil {
					t.Fatal(err)
				}
				requireReady(t, call.Done(), reply, want)
				synctest.Wait()
				if a.Stats() != (mapkit.Stats{}) || b.Stats() != (mapkit.Stats{}) {
					t.Fatal(a.Stats(), b.Stats())
				}
			})
		})
	}
}

func TestReadyForSMMissingHandler(t *testing.T) {
	_, b, p := pair(t)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	worker := make(chan error, 1)
	go func() { worker <- b.Serve(ctx, mapkit.Handlers{OnSRISM: direct}) }()
	done, err := p.SubmitReadyForSM(ctx, readyRequest(mapkit.MSPresent))
	if err != nil {
		t.Fatal(err)
	}
	requireReady(t, done, nil, mapkit.ComponentReject{HasInvokeID: true, InvokeID: 1, Problem: mapkit.Problem{Class: mapkit.InvokeProblem, Code: 1}})
	cancel()
	if err = <-worker; err != context.Canceled {
		t.Fatal(err)
	}
}

func BenchmarkReadyForSMMemory(b *testing.B) {
	p, _ := benchmarkPair(b, 1, mapkit.Handlers{OnReadyForSM: func(ctx context.Context, in *mapkit.ReadyForSMInbound) error {
		return in.Respond(ctx, mapkit.ReadyForSMResult{})
	}})
	req := readyRequest(mapkit.MSPresent)
	ctx := b.Context()
	for b.Loop() {
		reply, err := p.ReadyForSM(ctx, req)
		if err != nil || reply != (mapkit.ReadyForSMResult{}) {
			b.Fatal(reply, err)
		}
	}
	reportRate(b)
}
