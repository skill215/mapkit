// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Public SRI error, callback and lifecycle matrix reused across Memory and native associations.
// SPDX-AI-Date: 2026-12-18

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

type absentCase struct {
	name                    string
	profile                 mapkit.SRISMProfile
	client                  string
	serve, accept, terminal bool
	want                    mapkit.SRISMError
	failure                 error
}

func absentCases() []absentCase {
	p := mapkit.SRISMWithAbsentSubscriberSM
	v := func(param mapkit.AbsentSubscriberSMParam) mapkit.SRISMAbsentSubscriberSM {
		return mapkit.SRISMAbsentSubscriberSM{Parameter: mapkit.Some(param)}
	}
	zero, max := mapkit.Some(uint8(0)), mapkit.Some(uint8(255))
	return []absentCase{
		{"absent", p, "start", false, false, false, mapkit.SRISMAbsentSubscriberSM{}, nil},
		{"empty", p, "submit", true, true, false, v(mapkit.AbsentSubscriberSMParam{}), nil},
		{"zero", p, "sync", true, false, true, v(mapkit.AbsentSubscriberSMParam{Diagnostic: zero}), nil},
		{"dual", p, "start", false, true, true, v(mapkit.AbsentSubscriberSMParam{Diagnostic: max, AdditionalDiagnostic: zero}), nil},
		{"imsi", mapkit.SRISMRequireAbsentIMSI, "start", true, true, false, v(mapkit.AbsentSubscriberSMParam{Diagnostic: zero, AdditionalDiagnostic: max, IMSI: "001010000000042"}), nil},
		{"unknown", p, "submit", false, false, false, mapkit.UnknownSubscriber{}, nil},
		{"legacy", mapkit.SRISMLegacy, "start", true, false, false, mapkit.UnknownSubscriber{}, nil},
		{"abort", p, "start", false, true, false, nil, mapkit.UserAbort{Reason: mapkit.UserResourceLimitation}},
		{"reject", p, "start", true, false, false, nil, mapkit.ComponentReject{Problem: mapkit.Problem{Class: mapkit.InvokeProblem, Code: 1}, HasInvokeID: true, InvokeID: 1}},
		{"timeout", p, "submit", false, false, false, nil, context.DeadlineExceeded},
	}
}

// The same public client and server paths run in Memory and separate
// Linux processes. Start also exposes the exact TID for matching.
func (tc absentCase) call(t *testing.T, ctx context.Context, p *mapkit.Peer) codec.TransactionID {
	t.Helper()
	var done <-chan mapkit.SRISMOutcome
	var err error
	var call *mapkit.SRISMCall
	if tc.name == "timeout" {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, 500*time.Millisecond)
		defer cancel()
	}
	switch tc.client {
	case "sync":
		reply, err := p.SendRoutingInfoForSM(ctx, query)
		if err != nil || reply != tc.want {
			t.Fatal(tc.name, reply, err)
		}
		return ""
	case "start":
		call, err = p.StartSRISM(ctx, query)
		if err == nil {
			done = call.Done()
		}
	case "submit":
		done, err = p.SubmitSRISM(ctx, query)
	}
	if err != nil {
		t.Fatal(tc.name, err)
	}
	expect(t, done, tc.want, tc.failure)
	if call == nil {
		return ""
	}
	info := call.Info()
	if !info.BeginEnqueued || info.InvokeID != 1 || info.PeerID != p.ID() || info.Procedure != mapkit.GatewayV3SRISM {
		t.Fatal(info)
	}
	select {
	case <-call.Accepted():
		if !tc.accept && !tc.terminal {
			t.Fatal("unexpected Continue")
		}
	default:
		if tc.accept || tc.terminal {
			t.Fatal("missing Continue")
		}
	}
	return info.TransactionID
}

func (tc absentCase) decide(ctx context.Context, in *mapkit.SRISMInbound) error {
	if tc.accept {
		if err := in.Continue(ctx); err != nil {
			return err
		}
	}
	switch v := tc.failure.(type) {
	case mapkit.UserAbort:
		return in.Abort(ctx, v)
	case mapkit.ComponentReject:
		return in.Reject(ctx, v.Problem)
	case nil:
	default:
		return in.Ignore()
	}
	// Every policy refusal must leave the same invoke available.
	if tc.profile != mapkit.SRISMWithAbsentSubscriberSM {
		want := codec.ErrParameter
		if tc.profile == mapkit.SRISMLegacy {
			want = codec.ErrComponent
		}
		missing := mapkit.SRISMAbsentSubscriberSM{}
		if err := in.ReturnError(ctx, &missing); err != want {
			return fmt.Errorf("missing parameter got %v, want %v", err, want)
		}
		if err := in.RespondInContinue(ctx, missing); err != want {
			return fmt.Errorf("missing IMSI got %v, want %v", err, want)
		}
	} else {
		bad := mapkit.SRISMAbsentSubscriberSM{Parameter: mapkit.Some(mapkit.AbsentSubscriberSMParam{RequestedRetransmissionTime: mapkit.Some(uint32(0))})}
		if err := in.ReturnError(ctx, bad); err != codec.ErrParameter {
			return fmt.Errorf("MT parameter got %v", err)
		}
	}
	if tc.terminal {
		return in.RespondInContinue(ctx, tc.want)
	}
	if v, ok := tc.want.(mapkit.SRISMAbsentSubscriberSM); ok {
		return in.ReturnError(ctx, &v)
	}
	return in.ReturnError(ctx, tc.want)
}

func (tc absentCase) answer(ctx context.Context, n *mapkit.Node, peer string) (codec.TransactionID, error) {
	var tid codec.TransactionID
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	handle := func(call context.Context, in *mapkit.SRISMInbound) error {
		info := in.Info()
		if in.Request() != query || info.PeerID != peer || info.InvokeID != 1 {
			return fmt.Errorf("wrong inbound %+v", info)
		}
		tid = info.TransactionID
		if err := tc.decide(call, in); err != nil {
			return err
		}
		if in.Ignore() != mapkit.ErrDecided || in.Err() != nil {
			return errors.New("decision not consumed")
		}
		cancel()
		return nil
	}
	if tc.serve {
		err := n.Serve(ctx, mapkit.Handlers{OnSRISM: handle})
		if err == context.Canceled && tid != "" {
			err = nil
		}
		return tid, err
	}
	raw, err := n.Receive(ctx)
	if err != nil {
		return "", err
	}
	err = handle(ctx, raw.(*mapkit.SRISMInbound))
	return tid, err
}

func absentPair(t *testing.T, profile mapkit.SRISMProfile) (*mapkit.Node, *mapkit.Node, *mapkit.Peer, *mapkit.Peer) {
	t.Helper()
	a, b := node(t, mapkit.Config{ID: "a"}), node(t, mapkit.Config{ID: "b"})
	if x, y, err := mapkit.ConnectMemoryWithSRISMProfile(a, b, 8, 255); err != mapkit.ErrConfig || x != nil || y != nil {
		t.Fatal(err)
	}
	p, q, err := mapkit.ConnectMemoryWithSRISMProfile(a, b, 8, profile)
	if err != nil {
		t.Fatal(err)
	}
	return a, b, p, q
}

func TestSRISMAbsentMemory(t *testing.T) {
	for _, tc := range absentCases() {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				a, b, p, q := absentPair(t, tc.profile)
				for range 2 {
					var tid codec.TransactionID
					var err error
					var wg sync.WaitGroup
					wg.Go(func() { tid, err = tc.answer(t.Context(), b, q.ID()) })
					id := tc.call(t, t.Context(), p)
					wg.Wait()
					synctest.Wait()
					if err != nil || tid == "" || id != "" && id != tid || a.Stats() != (mapkit.Stats{}) || b.Stats() != (mapkit.Stats{}) {
						t.Fatal(err, id, tid, a.Stats(), b.Stats())
					}
					a, b, p, q = b, a, q, p
				}
			})
		})
	}
}

// Race a valid terminal error against each competing decision. The
// deadline cases use the same virtual instant as the call timeout.
func TestSRISMAbsentRaces(t *testing.T) {
	for _, event := range []string{"abort", "reject", "timeout", "disconnect", "local-abort"} {
		t.Run(event, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				a, b, p, _ := absentPair(t, mapkit.SRISMWithAbsentSubscriberSM)
				ctx := t.Context()
				call, err := p.StartSRISM(ctx, query)
				if err != nil {
					t.Fatal(err)
				}
				in := take(t, b)
				if err = in.Continue(ctx); err != nil {
					t.Fatal(err)
				}
				<-call.Accepted()
				v := mapkit.SRISMAbsentSubscriberSM{Parameter: mapkit.Some(mapkit.AbsentSubscriberSMParam{Diagnostic: mapkit.Some(uint8(0))})}
				reason := mapkit.UserAbort{Reason: mapkit.UserResourceLimitation}
				problem := mapkit.Problem{Class: mapkit.InvokeProblem, Code: 1}
				var wg sync.WaitGroup
				var failure error
				switch event {
				case "abort":
					failure = reason
					wg.Go(func() { _ = in.Abort(ctx, reason) })
				case "reject":
					failure = mapkit.ComponentReject{Problem: problem, HasInvokeID: true, InvokeID: 1}
					wg.Go(func() { _ = in.RejectInContinue(ctx, problem) })
				case "local-abort":
					failure = mapkit.ErrAborted
					wg.Go(func() { _ = call.Abort(ctx, reason) })
				case "disconnect":
					failure = mapkit.ErrTransport
					wg.Go(p.Close)
				case "timeout":
					failure = mapkit.ErrTimeout
					time.Sleep(time.Until(in.Info().Deadline))
				}
				wg.Go(func() { _ = in.RespondInContinue(ctx, v) })
				wg.Wait()
				out, ok := <-call.Done()
				if !ok || !(out.Err == nil && out.Reply == v || out.Err == failure && out.Reply == nil) {
					t.Fatal(out, ok)
				}
				if event == "timeout" && out.Err != mapkit.ErrTimeout {
					t.Fatal("late reply", out)
				}
				synctest.Wait()
				if _, ok := <-call.Done(); ok || a.Stats().Pending != 0 || a.Stats().Dialogues != 0 || b.Stats().Inbound != 0 {
					t.Fatal("leak or duplicate", a.Stats(), b.Stats())
				}
			})
		})
	}
}

func TestSRISMAbsentLegacyConstructors(t *testing.T) {
	a, b := node(t, mapkit.Config{ID: "a"}), node(t, mapkit.Config{ID: "b"})
	for _, withCaps := range []bool{false, true} {
		var p *mapkit.Peer
		var err error
		if withCaps {
			p, _, err = mapkit.ConnectMemoryWithCapabilities(a, b, 4, mapkit.PeerCapabilities{SMServingNodeLists: true})
		} else {
			p, _, err = mapkit.ConnectMemory(a, b, 4)
		}
		if err != nil {
			t.Fatal(err)
		}
		done := submit(t, p)
		in := take(t, b)
		if err = in.ReturnError(t.Context(), mapkit.SRISMAbsentSubscriberSM{}); err != codec.ErrComponent {
			t.Fatal(err)
		}
		if err = in.Respond(t.Context(), route); err != nil {
			t.Fatal(err)
		}
		expect(t, done, route, nil)
		p.Close()
	}
}
