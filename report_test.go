// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Gateway v3 mixed calls, capability isolation, concurrency and terminal cleanup for delivery reports.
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

func reportRequest(outcome mapkit.SMDeliveryOutcome) mapkit.ReportSMDeliveryStatusRequest {
	return mapkit.ReportSMDeliveryStatusRequest{MSISDN: query.MSISDN, ServiceCentreAddress: query.ServiceCentreAddress, DeliveryOutcome: outcome}
}

func requireReport(t *testing.T, done <-chan mapkit.ReportSMDeliveryStatusOutcome, want mapkit.ReportSMDeliveryStatusReply, err error) {
	t.Helper()
	got, ok := <-done
	if !ok || !errors.Is(got.Err, err) || got.Reply != want {
		t.Fatalf("got %+v want %+v %v", got, want, err)
	}
	if _, ok := <-done; ok {
		t.Fatal("duplicate completion")
	}
}

func TestReportSMDeliveryStatusCapabilities(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		a, b, p := pair(t)
		c := node(t, mapkit.Config{ID: "modern"})
		caps := mapkit.PeerCapabilities{SMServingNodeLists: true}
		modern, _, err := mapkit.ConnectMemoryWithCapabilities(a, c, 16, caps)
		if err != nil {
			t.Fatal(err)
		}
		caps.SMServingNodeLists = false
		ctx := t.Context()
		failed, err := mapkit.NewSMServingNodeList(mapkit.SMServingNodeAddress{Number: mapkit.Some(mapkit.Address{Digits: "99900003"})})
		if err != nil {
			t.Fatal(err)
		}
		registered, err := mapkit.NewSMServingNodeList(mapkit.SMServingNodeAddress{Diameter: mapkit.Some(mapkit.DiameterAddress{Name: "node.example", Realm: "realm.example"})})
		if err != nil {
			t.Fatal(err)
		}
		req := reportRequest(mapkit.DeliveryAbsentSubscriber)
		req.FailedSMServingNodes = failed
		if _, err = p.ReportSMDeliveryStatus(ctx, req); err != mapkit.ErrParameter {
			t.Fatal("baseline sent a list", err)
		}
		if a.Stats() != (mapkit.Stats{}) || b.Stats() != (mapkit.Stats{}) {
			t.Fatal(a.Stats(), b.Stats())
		}
		sri := submit(t, p)
		call, err := modern.StartReportSMDeliveryStatus(ctx, req)
		if err != nil {
			t.Fatal(err)
		}
		plain, err := modern.SubmitReportSMDeliveryStatus(ctx, reportRequest(mapkit.DeliverySuccessfulTransfer))
		if err != nil {
			t.Fatal(err)
		}
		in := relayTake(t, c).(*mapkit.ReportSMDeliveryStatusInbound)
		other := relayTake(t, c).(*mapkit.ReportSMDeliveryStatusInbound)
		if in.Request() != req || in.Info().TransactionID == other.Info().TransactionID {
			t.Fatal("wrong request binding")
		}
		if err = in.Continue(ctx); err != nil {
			t.Fatal(err)
		}
		<-call.Accepted()
		time.Sleep(100 * time.Millisecond)
		result := mapkit.ReportSMDeliveryStatusResult{Parameter: mapkit.Some(mapkit.ReportSMDeliveryStatusResultParam{RegisteredSMServingNodes: registered})}
		if err = other.RespondInContinue(ctx, &result); err != mapkit.ErrParameter {
			t.Fatal("unoffered registered list", err)
		}
		if err = other.ReturnError(ctx, mapkit.ReportSMDeliveryStatusError{Code: mapkit.SystemFailure}); err != codec.ErrComponent {
			t.Fatal(err)
		}
		if err = other.Respond(ctx, mapkit.ReportSMDeliveryStatusResult{}); err != nil {
			t.Fatal(err)
		}
		requireReport(t, plain, mapkit.ReportSMDeliveryStatusResult{}, nil)
		if err = in.RespondInContinue(ctx, result); err != nil {
			t.Fatal(err)
		}
		requireReport(t, call.Done(), result, nil)
		if err = in.Ignore(); err != mapkit.ErrDecided {
			t.Fatal(err)
		}
		if err = take(t, b).Respond(ctx, route); err != nil {
			t.Fatal(err)
		}
		if v := <-sri; v.Reply != route || v.Err != nil {
			t.Fatal(v)
		}
		synctest.Wait()
		for _, n := range []*mapkit.Node{a, b, c} {
			if n.Stats() != (mapkit.Stats{}) {
				t.Fatal(n.Stats())
			}
		}
		modern.Close()
		again, _ := connect(t, a, c)
		if _, err = again.SubmitReportSMDeliveryStatus(ctx, req); err != mapkit.ErrParameter {
			t.Fatal("capability crossed generation", err)
		}
	})
}

func TestReportSMDeliveryStatusHandler(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		a, b, p := pair(t)
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		exit := make(chan error, 2)
		h := mapkit.Handlers{OnSRISM: direct, OnReportSMDeliveryStatus: func(ctx context.Context, in *mapkit.ReportSMDeliveryStatusInbound) error {
			switch in.Request().DeliveryOutcome {
			case mapkit.DeliveryMemoryCapacityExceeded:
				return in.ReturnError(ctx, mapkit.ReportSMDeliveryStatusError{Code: mapkit.MessageWaitingListFull})
			case mapkit.DeliveryAbsentSubscriber:
				return in.Respond(ctx, mapkit.ReportSMDeliveryStatusResult{Parameter: mapkit.Some(mapkit.ReportSMDeliveryStatusResultParam{StoredMSISDN: mapkit.Some(mapkit.Address{Digits: "99900004"})})})
			default:
				return in.RespondInContinue(ctx, mapkit.ReportSMDeliveryStatusResult{})
			}
		}}
		for range 2 {
			go func() { exit <- b.Serve(ctx, h) }()
		}
		var wg sync.WaitGroup
		for range 6 {
			wg.Go(func() {
				v, err := p.SendRoutingInfoForSM(ctx, query)
				if err != nil || v != route {
					t.Error("wrong SRI-SM", err)
				}
			})
			for outcome, want := range map[mapkit.SMDeliveryOutcome]mapkit.ReportSMDeliveryStatusReply{
				mapkit.DeliveryMemoryCapacityExceeded: mapkit.ReportSMDeliveryStatusError{Code: mapkit.MessageWaitingListFull},
				mapkit.DeliveryAbsentSubscriber:       mapkit.ReportSMDeliveryStatusResult{Parameter: mapkit.Some(mapkit.ReportSMDeliveryStatusResultParam{StoredMSISDN: mapkit.Some(mapkit.Address{Digits: "99900004"})})},
				mapkit.DeliverySuccessfulTransfer:     mapkit.ReportSMDeliveryStatusResult{},
			} {
				wg.Go(func() {
					reply, err := p.ReportSMDeliveryStatus(ctx, reportRequest(outcome))
					if err != nil || reply != want {
						t.Error("wrong report outcome", outcome, reply, err)
					}
				})
			}
		}
		wg.Wait()
		cancel()
		for range 2 {
			if err := <-exit; err != context.Canceled {
				t.Fatal(err)
			}
		}
		synctest.Wait()
		if a.Stats() != (mapkit.Stats{}) || b.Stats() != (mapkit.Stats{}) {
			t.Fatal(a.Stats(), b.Stats())
		}
	})
}

func TestReportSMDeliveryStatusLifecycle(t *testing.T) {
	for _, mode := range []string{"silent", "cancel", "close", "shutdown", "abort", "refusal", "race", "missing-handler"} {
		t.Run(mode, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				a, b, p := pair(t)
				ctx, cancel := context.WithCancel(t.Context())
				defer cancel()
				call, err := p.StartReportSMDeliveryStatus(ctx, reportRequest(mapkit.DeliveryAbsentSubscriber))
				if err != nil {
					t.Fatal(err)
				}
				if mode == "missing-handler" {
					exit := make(chan error, 1)
					go func() { exit <- b.Serve(ctx, mapkit.Handlers{OnSRISM: direct}) }()
					requireReport(t, call.Done(), nil, mapkit.ComponentReject{HasInvokeID: true, InvokeID: 1, Problem: mapkit.Problem{Class: mapkit.InvokeProblem, Code: 1}})
					cancel()
					if err = <-exit; err != context.Canceled {
						t.Fatal(err)
					}
				} else {
					in := relayTake(t, b).(*mapkit.ReportSMDeliveryStatusInbound)
					var expected error
					var reply mapkit.ReportSMDeliveryStatusReply
					switch mode {
					case "silent":
						err = in.Ignore()
						expected = mapkit.ErrTimeout
					case "cancel":
						cancel()
						err = in.Ignore()
						expected = context.Canceled
					case "close":
						p.Close()
						expected = mapkit.ErrTransport
					case "shutdown":
						b.Close()
						expected = mapkit.ErrTransport
					case "abort":
						if err = in.Continue(ctx); err != nil {
							t.Fatal(err)
						}
						<-call.Accepted()
						err = call.Abort(ctx, mapkit.UserAbort{})
						expected = mapkit.ErrAborted
						<-in.Done()
						if in.Err() != (mapkit.UserAbort{}) {
							t.Fatal(in.Err())
						}
					case "refusal":
						if err = in.Abort(ctx, mapkit.DialogueRefusal{Procedure: mapkit.AlertV2}); err != codec.ErrDialogue {
							t.Fatal(err)
						}
						err = in.Abort(ctx, mapkit.DialogueRefusal{Diagnostic: 2, AlternativeVersion: 2})
						expected = mapkit.DialogueRefusal{Procedure: mapkit.GatewayV3ReportSMDeliveryStatus, Diagnostic: 2, AlternativeVersion: 2}
					case "race":
						results := make(chan error, 2)
						for range 2 {
							go func() { results <- in.Respond(ctx, mapkit.ReportSMDeliveryStatusResult{}) }()
						}
						x, y := <-results, <-results
						if !(x == nil && y == mapkit.ErrDecided || y == nil && x == mapkit.ErrDecided) {
							t.Fatal(x, y)
						}
						reply = mapkit.ReportSMDeliveryStatusResult{}
					}
					if err != nil {
						t.Fatal(err)
					}
					requireReport(t, call.Done(), reply, expected)
				}
				synctest.Wait()
				if a.Stats() != (mapkit.Stats{}) || b.Stats() != (mapkit.Stats{}) {
					t.Fatal(a.Stats(), b.Stats())
				}
			})
		})
	}
}

func BenchmarkReportSMDeliveryStatusMemory(b *testing.B) {
	p, _ := benchmarkPair(b, 1, mapkit.Handlers{OnReportSMDeliveryStatus: func(ctx context.Context, in *mapkit.ReportSMDeliveryStatusInbound) error {
		return in.Respond(ctx, mapkit.ReportSMDeliveryStatusResult{})
	}})
	r := reportRequest(mapkit.DeliveryAbsentSubscriber)
	r.Diagnostic = mapkit.Some(uint8(0))
	ctx := b.Context()
	for b.Loop() {
		reply, err := p.ReportSMDeliveryStatus(ctx, r)
		if err != nil || reply != (mapkit.ReportSMDeliveryStatusResult{}) {
			b.Fatal(reply, err)
		}
	}
	reportRate(b)
}
