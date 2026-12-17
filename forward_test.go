// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Public mixed-operation queue, typed relay callbacks, delayed decisions and resource release.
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
	"github.com/skill215/mapkit/sms"
)

func relayRequests(t testing.TB) (mapkit.MTForwardSMRequest, mapkit.MOForwardSMRequest) {
	t.Helper()
	addr := sms.Address{TOA: 0x91, Value: "1234"}
	mt, err := (sms.Fields{Direction: sms.MT, Address: addr, Timestamp: time.Unix(1700000000, 0).UTC()}).EncodeText("hello")
	if err != nil {
		t.Fatal(err)
	}
	mo, err := (sms.Fields{Direction: sms.MO, Address: addr, DCS: sms.Binary}).EncodeBinary([]byte{0, 1, 255})
	if err != nil {
		t.Fatal(err)
	}
	centre := mapkit.Some(mapkit.Address{Digits: query.ServiceCentreAddress})
	return mapkit.MTForwardSMRequest{SMRPDA: mapkit.SMRPDA{IMSI: mapkit.Some(route.IMSI)}, SMRPOA: mapkit.SMRPOA{ServiceCentre: centre}, TPDU: mt[0]},
		mapkit.MOForwardSMRequest{SMRPDA: mapkit.SMRPDA{ServiceCentre: centre}, SMRPOA: mapkit.SMRPOA{MSISDN: mapkit.Some(mapkit.Address{Digits: query.MSISDN})}, IMSI: route.IMSI, TPDU: mo[0]}
}

func relayTake(t *testing.T, n *mapkit.Node) mapkit.Inbound {
	t.Helper()
	v, err := n.Receive(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	return v
}

func requireForward(t *testing.T, done <-chan mapkit.ForwardSMOutcome, reply mapkit.ForwardSMReply, err error) {
	t.Helper()
	got, ok := <-done
	if !ok || got.Reply != reply || !errors.Is(got.Err, err) {
		t.Fatalf("got %+v want %+v %v", got, reply, err)
	}
	if _, more := <-done; more {
		t.Fatal("duplicate completion")
	}
}

func TestForwardMixedQueue(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		a, b, p := pair(t)
		ctx := t.Context()
		mt, mo := relayRequests(t)
		mt.MaximumRetransmissionTime = mapkit.Some(uint32(100))
		mt.SMSGMSCAddress = mo.SMRPOA.MSISDN
		sri := submit(t, p)
		first, err := p.StartMTForwardSM(ctx, mt)
		if err != nil {
			t.Fatal(err)
		}
		second, err := p.SubmitMOForwardSM(ctx, mo)
		if err != nil {
			t.Fatal(err)
		}
		s := take(t, b)
		m := relayTake(t, b).(*mapkit.MTForwardSMInbound)
		o := relayTake(t, b).(*mapkit.MOForwardSMInbound)
		if m.Request() != mt || o.Request() != mo || s.Info().TransactionID == m.Info().TransactionID || m.Info().TransactionID == o.Info().TransactionID {
			t.Fatal("wrong binding")
		}
		if err = m.Continue(ctx); err != nil {
			t.Fatal(err)
		}
		<-first.Accepted()
		time.Sleep(time.Millisecond * 100)
		if err = m.Continue(ctx); err != mapkit.ErrAlreadyContinued {
			t.Fatal(err)
		}
		busy := mapkit.ForwardSMError{Code: mapkit.AbsentSubscriberSM, Parameter: mapkit.AbsentSubscriberSMParam{RequestedRetransmissionTime: mapkit.Some(uint32(101))}}
		if err = m.ReturnError(ctx, busy); err != mapkit.ErrParameter {
			t.Fatal("exceeded retransmission budget", err)
		}
		if err = o.ReturnError(ctx, mapkit.ForwardSMError{Code: mapkit.DataMissing}); err != codec.ErrComponent {
			t.Fatal("MT error on MO", err)
		}
		ui, err := mapkit.NewSMRPUI([]byte{1, 2, 3})
		if err != nil {
			t.Fatal(err)
		}
		ack := mapkit.ForwardSMResult{Parameter: mapkit.Some(mapkit.ForwardSMResultParam{SMRPUI: ui})}
		if err = o.RespondInContinue(ctx, ack); err != nil {
			t.Fatal(err)
		}
		requireForward(t, second, ack, nil)
		busy.Parameter = mapkit.AbsentSubscriberSMParam{RequestedRetransmissionTime: mapkit.Some(uint32(100))}
		if err = m.ReturnError(ctx, busy); err != nil {
			t.Fatal(err)
		}
		requireForward(t, first.Done(), busy, nil)
		if err = m.Ignore(); err != mapkit.ErrDecided {
			t.Fatal(err)
		}
		if err = s.Respond(ctx, route); err != nil {
			t.Fatal(err)
		}
		if out := <-sri; out.Reply != route || out.Err != nil {
			t.Fatal(out.Err)
		}
		synctest.Wait()
		if a.Stats() != (mapkit.Stats{}) || b.Stats() != (mapkit.Stats{}) {
			t.Fatal(a.Stats(), b.Stats())
		}
	})
}

func TestForwardPartialHandlers(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		a, b, p := pair(t)
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		mt, mo := relayRequests(t)
		worker := make(chan error, 1)
		go func() {
			worker <- b.Serve(ctx, mapkit.Handlers{
				OnMTForwardSM: func(ctx context.Context, in *mapkit.MTForwardSMInbound) error {
					if in.Request() != mt {
						return errors.New("wrong MT payload")
					}
					if err := in.Continue(ctx); err != nil {
						return err
					}
					time.Sleep(10 * time.Millisecond)
					return in.Respond(ctx, mapkit.ForwardSMResult{})
				},
				OnMOForwardSM: func(ctx context.Context, in *mapkit.MOForwardSMInbound) error {
					if in.Request() != mo {
						return errors.New("wrong MO payload")
					}
					return in.ReturnError(ctx, mapkit.ForwardSMError{Code: mapkit.SystemFailure})
				},
			})
		}()
		_, err := p.SendRoutingInfoForSM(ctx, query)
		var reject mapkit.ComponentReject
		if !errors.As(err, &reject) || reject.Problem != (mapkit.Problem{Class: mapkit.InvokeProblem, Code: 1}) {
			t.Fatal("missing handler", err)
		}
		var callers sync.WaitGroup
		for range 8 {
			callers.Go(func() {
				r, err := p.MTForwardSM(ctx, mt)
				if err != nil || r != (mapkit.ForwardSMResult{}) {
					t.Error("MT", err)
				}
			})
			callers.Go(func() {
				r, err := p.MOForwardSM(ctx, mo)
				if err != nil || r != (mapkit.ForwardSMError{Code: mapkit.SystemFailure}) {
					t.Error("MO", err)
				}
			})
		}
		callers.Wait()
		cancel()
		if err := <-worker; err != context.Canceled {
			t.Fatal(err)
		}
		if a.Stats() != (mapkit.Stats{}) || b.Stats() != (mapkit.Stats{}) {
			t.Fatal(a.Stats(), b.Stats())
		}
	})
}

func TestForwardLifecycle(t *testing.T) {
	for _, isMT := range []bool{true, false} {
		for _, mode := range []string{"silent", "expired", "cancel", "disconnect", "caller-abort", "refuse", "reject", "continued", "compete"} {
			name := "mo/"
			if isMT {
				name = "mt/"
			}
			t.Run(name+mode, func(t *testing.T) {
				synctest.Test(t, func(t *testing.T) {
					a, b, p := pair(t)
					mt, mo := relayRequests(t)
					ctx, cancel := context.WithCancel(t.Context())
					defer cancel()
					var call *mapkit.ForwardSMCall
					var err error
					proc := codec.MORelayV3
					if isMT {
						proc = codec.MTRelayV3
						call, err = p.StartMTForwardSM(ctx, mt)
					} else {
						call, err = p.StartMOForwardSM(ctx, mo)
					}
					if err != nil {
						t.Fatal(err)
					}
					in := relayTake(t, b).(interface {
						mapkit.Inbound
						Continue(context.Context) error
						Respond(context.Context, mapkit.ForwardSMResult) error
						RespondInContinue(context.Context, mapkit.ForwardSMReply) error
						Abort(context.Context, mapkit.AbortCause) error
						RejectInContinue(context.Context, mapkit.Problem) error
					})
					var want error
					var reply mapkit.ForwardSMReply
					switch mode {
					case "silent":
						err = in.Ignore()
						want = mapkit.ErrTimeout
					case "expired":
						time.Sleep(3 * time.Second)
						want = mapkit.ErrTimeout
						if in.Respond(ctx, mapkit.ForwardSMResult{}) != mapkit.ErrTimeout {
							t.Fatal("expired handle")
						}
					case "cancel":
						cancel()
						want = context.Canceled
						err = in.Ignore()
					case "disconnect":
						p.Close()
						want = mapkit.ErrTransport
					case "caller-abort":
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
					case "refuse":
						err = in.Abort(ctx, mapkit.DialogueRefusal{Diagnostic: 2})
						want = mapkit.DialogueRefusal{Diagnostic: 2, Procedure: proc}
					case "reject":
						problem := mapkit.Problem{Class: mapkit.InvokeProblem, Code: 2}
						err = in.RejectInContinue(ctx, problem)
						want = mapkit.ComponentReject{HasInvokeID: true, InvokeID: 1, Problem: problem}
					case "continued":
						reply = mapkit.ForwardSMError{Code: mapkit.UnexpectedDataValue}
						err = in.RespondInContinue(ctx, reply)
					case "compete":
						results := make(chan error, 2)
						for range 2 {
							go func() { results <- in.Respond(ctx, mapkit.ForwardSMResult{}) }()
						}
						a, b := <-results, <-results
						if !(a == nil && b == mapkit.ErrDecided || b == nil && a == mapkit.ErrDecided) {
							t.Fatal(a, b)
						}
						reply = mapkit.ForwardSMResult{}
					}
					if err != nil {
						t.Fatal(err)
					}
					requireForward(t, call.Done(), reply, want)
					synctest.Wait()
					if a.Stats() != (mapkit.Stats{}) || b.Stats() != (mapkit.Stats{}) {
						t.Fatal(a.Stats(), b.Stats())
					}
				})
			})
		}
	}
}

func TestForwardCapacity(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		a := node(t, mapkit.Config{ID: "a", MaxPending: 2})
		b := node(t, mapkit.Config{ID: "b", MaxInbound: 1})
		p, _ := connect(t, a, b)
		mt, mo := relayRequests(t)
		bad := mt
		bad.TPDU = mo.TPDU
		if _, err := p.SubmitMTForwardSM(t.Context(), bad); err != mapkit.ErrParameter || a.Stats().Pending != 0 {
			t.Fatal(err)
		}
		sri := submit(t, p)
		m, err := p.SubmitMOForwardSM(t.Context(), mo)
		if err != nil {
			t.Fatal(err)
		}
		if _, err = p.SubmitMTForwardSM(t.Context(), mt); err != mapkit.ErrCapacity {
			t.Fatal(err)
		}
		synctest.Wait()
		if got := b.Stats(); got != (mapkit.Stats{Dropped: 1, Inbound: 1}) {
			t.Fatal(got)
		}
		b.Close()
		requireForward(t, m, nil, mapkit.ErrTransport)
		if out := <-sri; out.Err != mapkit.ErrTransport {
			t.Fatal(out.Err)
		}
		if a.Stats() != (mapkit.Stats{}) || b.Stats().Inbound != 0 {
			t.Fatal(a.Stats(), b.Stats())
		}
	})
}
