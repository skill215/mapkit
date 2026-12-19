// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Shared OTID domains, quota lifetime, fair scheduling, path budgets and retirement races.
// SPDX-AI-Date: 2026-12-18

//go:build linux && mapkit_sctp

package mapkit

import (
	"context"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/skill215/mapkit/codec"
	"github.com/skill215/mapkit/internal/link"
)

func sharedBegin(id codec.TransactionID, invoke int8) codec.SRISMBegin {
	return codec.SRISMBegin{OTID: id, InvokeID: invoke, Request: syntheticQuery}
}

func (f *sharedFixture) response(i int) codec.SRISMResponse {
	f.Helper()
	e, err := codec.ParseEnvelope(f.written(i))
	if err != nil {
		f.Fatal(err)
	}
	r, err := e.SRISMResponse()
	if err != nil {
		f.Fatal(err)
	}
	return r
}

func TestSIGTRANSharedOTIDs(t *testing.T) {
	eachShared(t, func(t *testing.T, c AssociationConfig) {
		f := openShared(t, transportNode(t), c, false)
		const tid = "\x00\x01"
		for _, i := range []int{0, 1, 0} {
			f.deliver(i, sharedBegin(tid, -7))
		}
		f.deliver(0, sharedBegin(tid, 8))
		f.deliver(0, sharedBegin("\x01", -128))
		if f.n.Stats() != (Stats{Inbound: 3, Dropped: 2}) || f.a.DiscardStats().DuplicateBegin != 2 {
			t.Fatal(f.n.Stats())
		}
		home, other, short := f.receive("home"), f.receive("other"), f.receive("home")
		if home.Info().TransactionID != tid || other.Info().TransactionID != tid || short.Info().TransactionID != "\x01" || short.Info().InvokeID != -128 {
			t.Fatal(home.Info(), other.Info(), short.Info())
		}

		// A different Invoke cannot expand the duplicate domain. Neither can a
		// backward Continue reserve the same OTID as a live Begin.
		call := startFaultCall(t, f.a, syntheticQuery, true)
		f.written(0)
		accept := codec.SRISMResponse{Kind: codec.Continue, DTID: call.Info().TransactionID, OTID: tid, Accept: true}
		f.deliver(0, accept)
		select {
		case <-call.Accepted():
			t.Fatal("claimed an inbound OTID")
		default:
		}
		accept.OTID = "X"
		f.deliver(0, accept)
		select {
		case <-call.Accepted():
		default:
			t.Fatal("no acceptance")
		}
		f.deliver(0, sharedBegin("X", 5))
		if f.a.DiscardStats().DuplicateBegin != 3 {
			t.Fatal(f.a.DiscardStats())
		}
		f.deliver(1, sharedBegin("X", 5))
		if err := f.receive("other").Ignore(); err != nil {
			t.Fatal(err)
		}
		answer := faultAnswer(call)
		answer.Accept = false
		f.deliver(0, answer)
		checkOutcome(t, call.Done(), SRISMOutcome{Reply: UnknownSubscriber{}})

		if err := home.Continue(t.Context()); err != nil {
			t.Fatal(err)
		}
		r := f.response(0)
		if r.DTID != tid || !r.Accept || r.OTID == "" {
			t.Fatal(r)
		}
		f.deliver(1, codec.SRISMResponse{Kind: codec.End, DTID: r.OTID})
		f.deliver(1, codec.AbortMessage{DTID: r.OTID, Cause: ProviderAbort{Source: TransactionProvider, Cause: 1}})
		select {
		case <-home.Done():
			t.Fatal("wrong binding ended inbound")
		default:
		}
		if s := f.status("home"); s.Rejections != (BindingRejections{Duplicate: 4}) {
			t.Fatal(s)
		}
		if s := f.status("other"); s.Rejections != (BindingRejections{Owner: 2}) {
			t.Fatal(s)
		}
		for _, x := range []struct {
			i  int
			in *SRISMInbound
		}{{1, other}, {0, short}, {0, home}} {
			if err := x.in.ReturnError(t.Context(), UnknownSubscriber{}); err != nil {
				t.Fatal(err)
			}
			got := f.response(x.i)
			if got.DTID != x.in.Info().TransactionID || got.InvokeID != x.in.Info().InvokeID || got.Reply != (UnknownSubscriber{}) {
				t.Fatal(got, x.in.Info())
			}
		}
		f.deliver(0, sharedBegin(tid, 1))
		if err := f.receive("home").Ignore(); err != nil {
			t.Fatal(err)
		}
		if got := f.n.Stats(); got.Inbound+got.Pending+got.Dialogues != 0 {
			t.Fatal(got)
		}
	})
}

func TestSIGTRANSharedQuotas(t *testing.T) {
	eachShared(t, func(t *testing.T, c AssociationConfig) {
		n, err := NewNode(Config{ID: "local", MaxPending: 2, MaxInbound: 2})
		if err != nil {
			t.Fatal(err)
		}
		defer n.Close()
		c.Bindings[0].MaxPending, c.Bindings[0].MaxInbound = 1, 1
		c.Bindings[0].Originate = []Procedure{GatewayV3SRISM}
		c.Bindings[1].Receive = []Procedure{GatewayV3SRISM}
		f := openShared(t, n, c, false)
		f.deliver(0, sharedBegin("a", 1))
		held := f.receive("home")
		f.deliver(0, sharedBegin("b", 2))
		f.deliver(1, sharedBegin("b", 2))
		other := f.receive("other")
		f.deliver(1, sharedBegin("c", 3))
		if f.a.DiscardStats().InboundCapacity != 1 || f.b.DiscardStats().InboundCapacity != 1 || n.Stats().Inbound != 2 {
			t.Fatal(n.Stats())
		}
		if err := other.Ignore(); err != nil {
			t.Fatal(err)
		}
		if err := held.Ignore(); err != nil {
			t.Fatal(err)
		}
		if len(f.d.sent) != 0 {
			t.Fatal("Ignore or capacity refusal sent traffic")
		}
		f.deliver(0, sharedBegin("b", 2))
		if err := f.receive("home").Ignore(); err != nil {
			t.Fatal(err)
		}

		first := startFaultCall(t, f.a, syntheticQuery, true)
		f.written(0)
		full := func(p *Peer) {
			t.Helper()
			if call, err := p.StartSRISM(t.Context(), syntheticQuery); call != nil || err != ErrCapacity {
				t.Fatal("expected quota refusal", err)
			}
		}
		full(f.a)
		r := faultAnswer(first)
		r.Kind, r.OTID = codec.Continue, "r"
		f.deliver(0, r)
		checkOutcome(t, first.Done(), SRISMOutcome{Reply: UnknownSubscriber{}})
		full(f.a)
		second := startFaultCall(t, f.b, syntheticQuery, true)
		f.written(1)
		full(f.b)
		end := codec.SRISMResponse{Kind: codec.End, DTID: r.DTID}
		f.deliver(1, end)
		full(f.a)
		f.deliver(0, end)
		ctx, cancel := context.WithCancel(t.Context())
		third, err := f.a.StartSRISM(ctx, syntheticQuery)
		if err != nil {
			t.Fatal(err)
		}
		f.written(0)
		cancel()
		synctest.Wait()
		checkOutcome(t, third.Done(), SRISMOutcome{Err: context.Canceled})
		fourth := startFaultCall(t, f.a, syntheticQuery, true)
		f.written(0)
		f.deliver(1, faultAnswer(second))
		checkOutcome(t, second.Done(), SRISMOutcome{Reply: UnknownSubscriber{}})
		time.Sleep(n.cfg.RequestTimeout + time.Millisecond)
		checkOutcome(t, fourth.Done(), SRISMOutcome{Err: ErrTimeout})
		fresh := startFaultCall(t, f.a, syntheticQuery, true)
		f.written(0)
		f.Close()
		checkOutcome(t, fresh.Done(), SRISMOutcome{Err: ErrTransport})
		if got := n.Stats(); got.Pending+got.Dialogues+got.Inbound != 0 {
			t.Fatal(got)
		}
	})
}

// Both locally enqueued calls see only a timeout. Only the receiver can
// distinguish a capacity refusal from an application decision to Ignore.
func TestSIGTRANSharedSilence(t *testing.T) {
	eachShared(t, func(t *testing.T, c AssociationConfig) {
		sender := openShared(t, transportNode(t), c, false)
		for i := range c.Bindings {
			b := &c.Bindings[i]
			b.Inbound, b.Outbound = b.Outbound, b.Inbound
		}
		c.Bindings[0].MaxInbound = 1
		receiver := openShared(t, transportNode(t), c, false)
		send := func() *SRISMCall {
			call := startFaultCall(t, sender.a, syntheticQuery, true)
			receiver.inject(receiver.frame(c.Bindings[0].Inbound, sender.written(0)))
			return call
		}
		first := send()
		in := receiver.receive("home")
		second := send()
		if in.Info().TransactionID != first.Info().TransactionID || receiver.n.Stats() != (Stats{Inbound: 1, Dropped: 1}) ||
			receiver.a.DiscardStats().InboundCapacity != 1 {
			t.Fatal(in.Info(), receiver.n.Stats())
		}
		if err := in.Ignore(); err != nil {
			t.Fatal(err)
		}
		time.Sleep(sender.n.cfg.RequestTimeout + time.Millisecond)
		for _, call := range []*SRISMCall{first, second} {
			checkOutcome(t, call.Done(), SRISMOutcome{Err: ErrTimeout})
		}
		if len(receiver.d.sent) != 0 || receiver.n.Stats() != (Stats{Dropped: 1}) || sender.n.Stats() != (Stats{}) {
			t.Fatal(receiver.n.Stats(), sender.n.Stats())
		}
	})
}

func TestSIGTRANSharedPermissions(t *testing.T) {
	eachShared(t, func(t *testing.T, c AssociationConfig) {
		c.Bindings[0].Receive = []Procedure{}
		c.Bindings[0].Originate = []Procedure{}
		f := openShared(t, transportNode(t), c, false)
		p, ctx := f.a, t.Context()
		deny := func(nilCall bool, err error) {
			t.Helper()
			if !nilCall || err != ErrConfig {
				t.Fatal(nilCall, err)
			}
		}
		sri, err := p.StartSRISM(ctx, syntheticQuery)
		deny(sri == nil, err)
		mt, err := p.StartMTForwardSM(ctx, MTForwardSMRequest{})
		deny(mt == nil, err)
		mo, err := p.StartMOForwardSM(ctx, MOForwardSMRequest{})
		deny(mo == nil, err)
		report, err := p.StartReportSMDeliveryStatus(ctx, ReportSMDeliveryStatusRequest{})
		deny(report == nil, err)
		alert, err := p.StartAlertServiceCentre(ctx, AlertServiceCentreRequest{})
		deny(alert == nil, err)
		ready, err := p.StartReadyForSM(ctx, ReadyForSMRequest{})
		deny(ready == nil, err)
		f.deliver(0, sharedBegin("d", 1))
		if s := f.status("home"); s.Rejections != (BindingRejections{Procedure: 7}) || s.InboundActive+s.Dialogues+s.Pending != 0 {
			t.Fatal(s)
		}
		if f.n.Stats() != (Stats{Dropped: 1}) || p.DiscardStats().Other != 1 || len(f.d.sent) != 0 {
			t.Fatal(f.n.Stats())
		}
		f.deliver(1, sharedBegin("d", 1))
		in := f.receive("other")
		if err := in.Ignore(); err != nil {
			t.Fatal(err)
		}
	})
}

func TestSIGTRANSharedFairness(t *testing.T) {
	eachShared(t, func(t *testing.T, c AssociationConfig) {
		c.Bindings[0].Depth = 2
		f := openShared(t, transportNode(t), c, true)
		start := func(p *Peer) *SRISMCall { return startFaultCall(t, p, syntheticQuery, true) }
		expect := func(i int, call *SRISMCall) {
			raw := f.written(i)
			b, err := codec.ParseSRISMBegin(raw)
			if err != nil || b.OTID != call.Info().TransactionID {
				t.Fatal(err, b.OTID)
			}
		}
		first := start(f.a)
		expect(0, first)
		second, third := start(f.a), start(f.a)
		refused := startFaultCall(t, f.a, syntheticQuery, false)
		checkOutcome(t, refused.Done(), SRISMOutcome{Err: ErrTransport})
		if f.a.TransportStats().QueueFull != 1 || f.b.TransportStats().QueueFull != 0 {
			t.Fatal("wrong queue charged")
		}
		msc := start(f.b)
		if s := f.status("home"); s.Queued != 2 || s.Depth != 2 || s.Dialogues != 3 || s.Pending != 3 || s.Rejections != (BindingRejections{Queue: 1}) {
			t.Fatal(s)
		}
		if s := f.status("other"); s.Queued != 1 || s.Dialogues != 1 || s.Pending != 1 || s.Rejections != (BindingRejections{}) {
			t.Fatal(s)
		}
		if info, ok := refused.Binding(); !ok || info.ID != "home" || info.Generation != refused.Info().Generation {
			t.Fatal(info)
		}
		f.d.gate <- struct{}{}
		expect(1, msc)
		f.d.gate <- struct{}{}
		expect(0, second)
		f.d.gate <- struct{}{}
		expect(0, third)
		f.Close()
		for _, call := range []*SRISMCall{first, second, third, msc} {
			checkOutcome(t, call.Done(), SRISMOutcome{Err: ErrTransport})
		}
	})
}

func TestSIGTRANSharedBudgets(t *testing.T) {
	eachShared(t, func(t *testing.T, c AssociationConfig) {
		c.Bindings[1].MaxPending = 1
		f := openShared(t, transportNode(t), c, false)
		high, low := f.link.ports[0].port.maxPayload, f.link.ports[1].port.maxPayload
		if high != low+1 {
			t.Fatal(high, low)
		}
		req := queryAtLimit(t, high)
		over := startFaultCall(t, f.b, req, false)
		checkOutcome(t, over.Done(), SRISMOutcome{Err: ErrTransport})
		fits := startFaultCall(t, f.a, req, true)
		raw := f.written(0)
		if len(raw) != high || f.b.TransportStats().Oversized != 1 || f.a.TransportStats().Oversized != 0 {
			t.Fatal(len(raw), high)
		}
		// Identical bytes, including the original TID, must also fail at
		// the narrower driver's last check before actual submission.
		if err := f.d.Write(link.Frame{Path: f.link.ports[1].path, Data: raw}); err == nil {
			t.Fatal("oversized write")
		}
		if len(f.d.sent) != 0 {
			t.Fatal("unexpected retry")
		}
		next := startFaultCall(t, f.b, queryAtLimit(t, low), true)
		if len(f.written(1)) != low {
			t.Fatal("truncation")
		}
		f.deliver(0, faultAnswer(fits))
		f.deliver(1, faultAnswer(next))
		for _, call := range []*SRISMCall{fits, next} {
			checkOutcome(t, call.Done(), SRISMOutcome{Reply: UnknownSubscriber{}})
		}
	})
}

func TestSIGTRANSharedRetirement(t *testing.T) {
	eachShared(t, func(t *testing.T, c AssociationConfig) {
		n := transportNode(t)
		f := openShared(t, n, c, true)
		completed := startFaultCall(t, f.a, syntheticQuery, true)
		f.written(0)
		f.d.gate <- struct{}{}
		r := faultAnswer(completed)
		r.Kind, r.OTID = codec.Continue, "r"
		f.deliver(0, r)
		checkOutcome(t, completed.Done(), SRISMOutcome{Reply: UnknownSubscriber{}})
		f.deliver(1, sharedBegin("o", -1))
		held := f.receive("other")
		ctx, cancel := context.WithCancel(t.Context())
		active, err := f.b.StartSRISM(ctx, syntheticQuery)
		if err != nil {
			t.Fatal(err)
		}
		f.written(1)
		queued := startFaultCall(t, f.a, syntheticQuery, true)
		if n.Stats() != (Stats{Dialogues: 3, Pending: 2, Inbound: 1}) {
			t.Fatal(n.Stats())
		}
		// Hold cleanup past retirement. Every alias must remain reserved
		// while Close joins the old driver, even after all Peers detach.
		f.d.release = make(chan struct{})
		if s := f.status("home"); s.Pending != 1 || s.Dialogues != 2 || s.Queued != 1 {
			t.Fatal(s)
		}
		if s := f.status("other"); s.Pending != 1 || s.Dialogues != 1 || s.InboundActive != 1 {
			t.Fatal(s)
		}
		var wg sync.WaitGroup
		wg.Go(cancel)
		wg.Go(f.a.Close)
		wg.Go(f.b.Close)
		wg.Go(f.Close)
		<-f.d.closed
		for _, id := range []string{"home", "other"} {
			if s := f.status(id); s.Eligible || s.Queued+s.Pending+s.Dialogues+s.InboundActive != 0 {
				t.Fatal(s)
			}
		}
		for _, b := range c.Bindings {
			single := c
			single.Bindings = []BindingConfig{b}
			if a, err := openAssociation(t.Context(), n, single, controlled(SIGTRANBlockedAS).factory); a != nil || err != ErrConfig {
				if a != nil {
					a.Close()
				}
				t.Error("reopened during cleanup", b.ID, err)
			}
		}
		close(f.d.release)
		wg.Wait()
		requireRetired(t, n, f.link, f.a)
		requireRetired(t, n, f.link, f.b)
		if got, ok := <-active.Done(); !ok || (got.Err != ErrTransport && got.Err != context.Canceled) {
			t.Fatal(got)
		}
		if _, ok := <-active.Done(); ok {
			t.Fatal("duplicate completion")
		}
		checkOutcome(t, queued.Done(), SRISMOutcome{Err: ErrTransport})
		if _, ok := <-completed.Done(); ok {
			t.Fatal("repeated completed Invoke")
		}
		if err := held.Ignore(); err != ErrTransport {
			t.Fatal(err)
		}

		next := openShared(t, n, c, false)
		if next.Status().Instance <= f.Status().Instance {
			t.Fatal("reused instance")
		}
		live := startFaultCall(t, next.a, syntheticQuery, true)
		next.written(0)
		f.deliver(0, faultAnswer(live))
		stale := next.link.ports[0].path
		stale.Epoch--
		raw, err := faultAnswer(live).Marshal()
		if err != nil {
			t.Fatal(err)
		}
		next.link.receiveBinding(link.Frame{Path: stale, Data: raw})
		if next.Rejections() != (AssociationRejections{Endpoint: 1}) || f.Rejections() != (AssociationRejections{}) {
			t.Fatal(next.Rejections(), f.Rejections())
		}
		if n.Stats().Pending != 1 || next.Status().RejectedRoutes != 1 || len(next.d.sent) != 0 {
			t.Fatal(n.Stats(), next.Status())
		}
		if err := held.ReturnError(t.Context(), UnknownSubscriber{}); err != ErrTransport {
			t.Fatal("late callback", err)
		}
		next.deliver(0, faultAnswer(live))
		checkOutcome(t, live.Done(), SRISMOutcome{Reply: UnknownSubscriber{}})
		wg.Go(n.Close)
		wg.Go(next.b.Close)
		wg.Go(next.Close)
		wg.Wait()
		if n.Stats() != (Stats{Dropped: 1}) || !next.Status().Retired || len(n.reservations)+len(n.peers) != 0 || next.link.driver != nil {
			t.Fatal(n.Stats(), next.Status())
		}
	})
}
