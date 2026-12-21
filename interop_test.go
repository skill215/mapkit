// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Public Memory permissions, simultaneous MSC and HLR calls, direct completion and retirement.
// SPDX-AI-Date: 2026-12-21

package mapkit_test

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"

	"github.com/skill215/mapkit"
	"github.com/skill215/mapkit/codec"
)

func interopEndpoint() mapkit.MemoryEndpoint {
	access := mapkit.LookupAccess{SendIMSIv2: true, Phase1SRISM: true}
	return mapkit.MemoryEndpoint{Originate: []mapkit.Procedure{mapkit.GatewayV3SRISM, mapkit.MORelayV3, mapkit.MTRelayV3}, Receive: []mapkit.Procedure{mapkit.GatewayV3SRISM, mapkit.MORelayV3, mapkit.MTRelayV3}, Interop: mapkit.InteropPolicy{Originate: access, Receive: access, AllowSharedSRISM: true, AllowLabMOWithoutIMSI: true}}
}

func labMO(t *testing.T) mapkit.LabMOWithoutIMSIRequest {
	_, mo := relayRequests(t)
	da, _ := mo.SMRPDA.ServiceCentre.Get()
	oa, _ := mo.SMRPOA.MSISDN.Get()
	return mapkit.LabMOWithoutIMSIRequest{ServiceCentre: da, Origin: oa, TPDU: mo.TPDU}
}
func checkOutcome[R comparable](t *testing.T, call *mapkit.Call[R], want R, failure error) {
	t.Helper()
	select {
	case o, ok := <-call.Done():
		if !ok || o.Reply != want || !errors.Is(o.Err, failure) {
			t.Fatal("outcome", ok, o, want, failure)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("outcome not delivered")
	}
	if _, ok := <-call.Done(); ok {
		t.Fatal("duplicate outcome")
	}
	select {
	case <-call.Accepted():
		t.Fatal("direct End accepted as Continue")
	default:
	}
}
func TestInteropPermissions(t *testing.T) {
	a, b, p := pair(t)
	ctx := t.Context()
	lab := labMO(t)
	if c, e := p.StartLabMOWithoutIMSI(ctx, lab); c != nil || e != mapkit.ErrConfig {
		t.Fatal(c, e)
	}
	if c, e := p.StartSendIMSI(ctx, mapkit.SendIMSIRequest{MSISDN: lab.Origin}); c != nil || e != mapkit.ErrConfig {
		t.Fatal(c, e)
	}
	p.Close()
	for _, bad := range []mapkit.MemoryEndpoint{
		{Originate: []mapkit.Procedure{mapkit.IMSIRetrievalV2SendIMSI}},
		{Receive: []mapkit.Procedure{mapkit.GatewayV1SRISM}},
		{Receive: []mapkit.Procedure{0}},
		{Receive: []mapkit.Procedure{1, 1}},
		{Interop: mapkit.InteropPolicy{AllowSharedSRISM: true}},
		{Originate: []mapkit.Procedure{}, Interop: mapkit.InteropPolicy{AllowLabMOWithoutIMSI: true}},
		{Interop: mapkit.InteropPolicy{Receive: mapkit.LookupAccess{Phase1SRISM: true}, AllowSharedSRISM: true}},
		{Originate: []mapkit.Procedure{1}, Interop: mapkit.InteropPolicy{Originate: mapkit.LookupAccess{Phase1SRISM: true}}},
	} {
		if x, y, e := mapkit.ConnectMemoryWithInterop(a, b, 1, mapkit.MemoryEndpoint{}, bad); x != nil || y != nil || e != mapkit.ErrConfig {
			t.Fatal("invalid setup", bad)
		}
	}
	left := mapkit.MemoryEndpoint{Interop: mapkit.InteropPolicy{AllowLabMOWithoutIMSI: true, Receive: mapkit.LookupAccess{SendIMSIv2: true}}}
	x, y, err := mapkit.ConnectMemoryWithInterop(a, b, 2, left, mapkit.MemoryEndpoint{})
	if err != nil {
		t.Fatal(err)
	}
	if c, e := y.StartLabMOWithoutIMSI(ctx, lab); c != nil || e != mapkit.ErrConfig {
		t.Fatal(c, e)
	}
	if c, e := x.StartSendIMSI(ctx, mapkit.SendIMSIRequest{MSISDN: lab.Origin}); c != nil || e != mapkit.ErrConfig {
		t.Fatal(c, e)
	}
	call, err := x.StartLabMOWithoutIMSI(ctx, lab)
	if err != nil {
		t.Fatal(err)
	}
	mo := relayTake(t, b).(*mapkit.MOForwardSMInbound)
	if mo.Request().IMSI != "" {
		t.Fatal("IMSI present")
	}
	if err = mo.Respond(ctx, mapkit.ForwardSMResult{}); err != nil {
		t.Fatal(err)
	}
	checkOutcome(t, call, mapkit.ForwardSMReply(mapkit.ForwardSMResult{}), nil)
}

func TestInteropFiveServices(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		a, b := node(t, mapkit.Config{ID: "lab"}), node(t, mapkit.Config{ID: "remote"})
		cfg := interopEndpoint()
		p, q, err := mapkit.ConnectMemoryWithInterop(a, b, 16, cfg, cfg)
		if err != nil {
			t.Fatal(err)
		}
		clear(cfg.Receive)
		clear(cfg.Originate)
		ctx := t.Context()
		for turn := range 2 {
			lab := labMO(t)
			mo, e := p.StartLabMOWithoutIMSI(ctx, lab)
			if e != nil {
				t.Fatal(e)
			}
			held := relayTake(t, b).(*mapkit.MOForwardSMInbound)
			if held.Request().IMSI != "" || mo.Info().Procedure != mapkit.MORelayV3 || !mo.Info().BeginEnqueued {
				t.Fatal("lab identity")
			}
			mtReq, _ := relayRequests(t)
			mt, e := q.StartMTForwardSM(ctx, mtReq)
			if e != nil {
				t.Fatal(e)
			}
			s, e := q.StartSRISM(ctx, query)
			if e != nil {
				t.Fatal(e)
			}
			i, e := q.StartSendIMSI(ctx, mapkit.SendIMSIRequest{MSISDN: lab.Origin})
			if e != nil {
				t.Fatal(e)
			}
			r, e := q.StartPhase1SRISM(ctx, mapkit.Phase1SRISMRequest{MSISDN: lab.Origin, Priority: true, ServiceCentreAddress: lab.ServiceCentre})
			if e != nil {
				t.Fatal(e)
			}
			mi := relayTake(t, a).(*mapkit.MTForwardSMInbound)
			si := relayTake(t, a).(*mapkit.SRISMInbound)
			ii := relayTake(t, a).(*mapkit.SendIMSIInbound)
			ri := relayTake(t, a).(*mapkit.Phase1SRISMInbound)
			if a.Stats().Inbound != 4 || a.Stats().Pending != 1 || b.Stats().Pending != 4 || b.Stats().Inbound != 1 || ii.Request().MSISDN != lab.Origin || ri.Request().MSISDN != lab.Origin || !ri.Request().Priority {
				t.Fatal("bad overlap", a.Stats(), b.Stats())
			}
			for _, v := range []mapkit.Inbound{ii, ri} {
				if _, ok := v.(interface{ Continue(context.Context) error }); ok {
					t.Fatal("Continue on direct handle")
				}
			}
			if i.Info().Procedure != mapkit.IMSIRetrievalV2SendIMSI || r.Info().Procedure != mapkit.GatewayV1SRISM || i.Info().TransactionID != ii.Info().TransactionID || r.Info().TransactionID != ri.Info().TransactionID || ri.Info().TransactionID == ii.Info().TransactionID {
				t.Fatal("owner")
			}
			if ri.Respond(ctx, mapkit.Phase1SRISMResult{}) != codec.ErrParameter || ii.ReturnError(ctx, nil) != codec.ErrComponent {
				t.Fatal("bad local validation")
			}
			time.Sleep(time.Millisecond)
			var iw mapkit.SendIMSIReply = mapkit.SendIMSIUnknownSubscriber{}
			var rw mapkit.Phase1SRISMReply = mapkit.Phase1SRISMUnknownSubscriber{}
			if turn == 0 {
				iv := mapkit.SendIMSIResult{IMSI: route.IMSI}
				rv := mapkit.Phase1SRISMResult{IMSI: route.IMSI, Location: mapkit.Phase1LocationInfoWithLMSI{MSCNumber: mapkit.Address{Digits: "99900099"}}}
				iw, rw = iv, rv
				if ri.Respond(ctx, rv) != nil || ii.Respond(ctx, iv) != nil {
					t.Fatal("reply")
				}
			} else if ii.ReturnError(ctx, mapkit.SendIMSIUnknownSubscriber{}) != nil || ri.ReturnError(ctx, mapkit.Phase1SRISMUnknownSubscriber{}) != nil {
				t.Fatal("error reply")
			}
			checkOutcome(t, i, iw, nil)
			checkOutcome(t, r, rw, nil)
			if ri.Ignore() != mapkit.ErrDecided || ii.Err() != nil {
				t.Fatal("decision")
			}
			if si.Respond(ctx, route) != nil || mi.Respond(ctx, mapkit.ForwardSMResult{}) != nil {
				t.Fatal("control")
			}
			checkOutcome(t, s, mapkit.SRISMReply(route), nil)
			checkOutcome(t, mt, mapkit.ForwardSMReply(mapkit.ForwardSMResult{}), nil)
			if a.Stats().Pending != 1 || b.Stats().Inbound != 1 {
				t.Fatal("MO released by lookup")
			}
			if held.Respond(ctx, mapkit.ForwardSMResult{}) != nil {
				t.Fatal("MO response")
			}
			checkOutcome(t, mo, mapkit.ForwardSMReply(mapkit.ForwardSMResult{}), nil)
			if a.Stats() != (mapkit.Stats{}) || b.Stats() != (mapkit.Stats{}) {
				t.Fatal(a.Stats(), b.Stats())
			}
			a, b, p, q = b, a, q, p
		}
	})
}

func TestInteropSendIMSILifetime(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		a := node(t, mapkit.Config{ID: "a", RequestTimeout: time.Second, MaxPending: 1})
		b := node(t, mapkit.Config{ID: "b", InboundTimeout: 500 * time.Millisecond})
		p, _, err := mapkit.ConnectMemoryWithInterop(a, b, 8, interopEndpoint(), interopEndpoint())
		if err != nil {
			t.Fatal(err)
		}
		req := mapkit.SendIMSIRequest{MSISDN: mapkit.Address{Digits: query.MSISDN}}
		for _, mode := range []string{"ignore", "expire", "cancel", "abort", "close"} {
			ctx, cancel := context.WithCancel(t.Context())
			c, err := p.StartSendIMSI(ctx, req)
			if err != nil {
				cancel()
				t.Fatal(err)
			}
			in := relayTake(t, b).(*mapkit.SendIMSIInbound)
			if cc, e := p.StartSendIMSI(ctx, req); cc != nil || e != mapkit.ErrCapacity {
				t.Fatal(cc, e)
			}
			want := mapkit.ErrTimeout
			switch mode {
			case "ignore":
				if in.Ignore() != nil {
					t.Fatal("ignore")
				}
			case "expire":
				<-in.Done()
				if in.Err() != mapkit.ErrTimeout {
					t.Fatal(in.Err())
				}
			case "cancel":
				cancel()
				want = context.Canceled
				in.Ignore()
			case "abort":
				if e := c.Abort(ctx, mapkit.UserAbort{}); e != nil {
					t.Fatal(e)
				}
				want = mapkit.ErrAborted
				in.Ignore()
			case "close":
				p.Close()
				want = mapkit.ErrTransport
			}
			checkOutcome(t, c, mapkit.SendIMSIReply(nil), want)
			cancel()
			<-in.Done()
			if in.ReturnError(t.Context(), mapkit.SendIMSIUnknownSubscriber{}) == nil || a.Stats().Dialogues != 0 || b.Stats().Inbound != 0 {
				t.Fatal("stale decision or leak")
			}
		}
	})
}

func TestInteropPhase1SRISMLifetime(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		a := node(t, mapkit.Config{ID: "a", RequestTimeout: time.Second, MaxPending: 1})
		b := node(t, mapkit.Config{ID: "b", InboundTimeout: 500 * time.Millisecond})
		p, _, err := mapkit.ConnectMemoryWithInterop(a, b, 8, interopEndpoint(), interopEndpoint())
		if err != nil {
			t.Fatal(err)
		}
		req := mapkit.Phase1SRISMRequest{MSISDN: mapkit.Address{Digits: query.MSISDN}, ServiceCentreAddress: mapkit.Address{Digits: query.ServiceCentreAddress}}
		for _, mode := range []string{"ignore", "expire", "cancel", "abort", "close"} {
			ctx, cancel := context.WithCancel(t.Context())
			c, err := p.StartPhase1SRISM(ctx, req)
			if err != nil {
				cancel()
				t.Fatal(err)
			}
			in := relayTake(t, b).(*mapkit.Phase1SRISMInbound)
			if cc, e := p.StartPhase1SRISM(ctx, req); cc != nil || e != mapkit.ErrCapacity {
				t.Fatal(cc, e)
			}
			want := mapkit.ErrTimeout
			switch mode {
			case "ignore":
				if in.Ignore() != nil {
					t.Fatal("ignore")
				}
			case "expire":
				<-in.Done()
				if in.Err() != mapkit.ErrTimeout {
					t.Fatal(in.Err())
				}
			case "cancel":
				cancel()
				want = context.Canceled
				in.Ignore()
			case "abort":
				if e := c.Abort(ctx, mapkit.UserAbort{}); e != nil {
					t.Fatal(e)
				}
				want = mapkit.ErrAborted
				in.Ignore()
			case "close":
				p.Close()
				want = mapkit.ErrTransport
			}
			checkOutcome(t, c, mapkit.Phase1SRISMReply(nil), want)
			cancel()
			<-in.Done()
			if in.ReturnError(t.Context(), mapkit.Phase1SRISMUnknownSubscriber{}) == nil || a.Stats().Dialogues != 0 || b.Stats().Inbound != 0 {
				t.Fatal("stale decision or leak")
			}
		}
	})
}

func TestInteropLabLifetime(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		a := node(t, mapkit.Config{ID: "lab", RequestTimeout: time.Second})
		b := node(t, mapkit.Config{ID: "receiver"})
		p, _, err := mapkit.ConnectMemoryWithInterop(a, b, 8, interopEndpoint(), mapkit.MemoryEndpoint{})
		if err != nil {
			t.Fatal(err)
		}
		for _, mode := range []string{"error", "continue", "cancel", "abort", "timeout", "close"} {
			ctx, cancel := context.WithCancel(t.Context())
			c, e := p.StartLabMOWithoutIMSI(ctx, labMO(t))
			if e != nil {
				cancel()
				t.Fatal(e)
			}
			in := relayTake(t, b).(*mapkit.MOForwardSMInbound)
			var want error
			var reply mapkit.ForwardSMReply
			switch mode {
			case "error":
				v := mapkit.ForwardSMError{Code: mapkit.SystemFailure}
				e = in.ReturnError(ctx, v)
				reply = v
			case "continue":
				e = in.Continue(ctx)
				if e == nil {
					<-c.Accepted()
					e = in.Respond(ctx, mapkit.ForwardSMResult{})
					reply = mapkit.ForwardSMResult{}
				}
			case "cancel":
				cancel()
				want = context.Canceled
				e = in.Ignore()
			case "abort":
				e = c.Abort(ctx, mapkit.UserAbort{})
				want = mapkit.ErrAborted
				if e == nil {
					e = in.Ignore()
				}
			case "timeout":
				e = in.Ignore()
				want = mapkit.ErrTimeout
			case "close":
				b.Close()
				want = mapkit.ErrTransport
			}
			if e != nil {
				t.Fatal(mode, e)
			}
			requireForward(t, c.Done(), reply, want)
			cancel()
			if a.Stats().Dialogues != 0 {
				t.Fatal(mode, a.Stats())
			}
		}
	})
}

func TestInteropMissingHandler(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		a := node(t, mapkit.Config{ID: "caller"})
		b := node(t, mapkit.Config{ID: "hlr"})
		p, _, e := mapkit.ConnectMemoryWithInterop(a, b, 4, interopEndpoint(), interopEndpoint())
		if e != nil {
			t.Fatal(e)
		}
		ctx, cancel := context.WithCancel(t.Context())
		stopped := make(chan error, 1)
		go func() {
			stopped <- b.Serve(ctx, mapkit.Handlers{OnSRISM: func(_ context.Context, in *mapkit.SRISMInbound) error { return in.Ignore() }})
		}()
		defer func() { cancel(); <-stopped }()
		origin := mapkit.Address{Digits: "99900001"}
		y, e := p.StartSendIMSI(ctx, mapkit.SendIMSIRequest{MSISDN: origin})
		if e != nil {
			t.Fatal(e)
		}
		s, e := p.StartPhase1SRISM(ctx, mapkit.Phase1SRISMRequest{MSISDN: origin, ServiceCentreAddress: origin})
		if e != nil {
			t.Fatal(e)
		}
		reject := mapkit.ComponentReject{Problem: mapkit.Problem{Class: mapkit.InvokeProblem, Code: 1}, HasInvokeID: true, InvokeID: 1}
		checkOutcome(t, y, mapkit.SendIMSIReply(nil), reject)
		checkOutcome(t, s, mapkit.Phase1SRISMReply(nil), reject)
	})
}
