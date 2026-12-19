// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Controlled counter priority, saturation, single-binding defaults and lifecycle snapshot races.
// SPDX-AI-Date: 2026-12-18

//go:build linux && mapkit_sctp

package mapkit

import (
	"math"
	"sync"
	"testing"
	"testing/synctest"

	"github.com/skill215/mapkit/codec"
	"github.com/skill215/mapkit/internal/link"
)

func TestSIGTRANBindingSingle(t *testing.T) {
	eachShared(t, func(t *testing.T, c AssociationConfig) {
		n := transportNode(t)
		c.Bindings = c.Bindings[:1]
		d := &sharedEndpoint{controlledEndpoint: controlled(SIGTRANBlockedAS), sent: make(chan link.Frame, 2)}
		a, err := openAssociation(t.Context(), n, c, d.factory)
		if err != nil {
			t.Fatal(err)
		}
		defer a.Close()
		s, err := a.BindingStatus("home")
		all := [6]bool{true, true, true, true, true, true}
		if err != nil || s.Eligible || s.Instance != 0 || s.Generation != 0 || s.MaxPending != n.cfg.MaxPending ||
			s.MaxInbound != n.cfg.MaxInbound || s.Originate != all || s.Receive != all {
			t.Fatal(s, err)
		}
		s.Receive[0] = false
		s.Inbound.Called.SSN++
		d.block.Store(uint32(SIGTRANUnblocked))
		if err := a.WaitReady(t.Context()); err != nil {
			t.Fatal(err)
		}
		p, err := a.Peer("home")
		if err != nil {
			t.Fatal(err)
		}
		f := &sharedFixture{T: t, Association: a, n: n, d: d, a: p}
		s = f.status("home")
		if !s.Eligible || s.Generation != p.TransportStats().Generation || s.Instance != a.Status().Instance ||
			s.Receive != all || s.Inbound != c.Bindings[0].Inbound {
			t.Fatal(s)
		}
		f.inject(nil)
		frame := f.frame(c.Bindings[0].Inbound, []byte{0})
		frame.Epoch++
		frame.Stream = 0
		f.inject(frame)
		frame.Epoch--
		f.inject(frame)
		frame.Stream = 1
		f.inject(frame) // A verified bad TCAP payload stays in DiscardStats.
		want := AssociationRejections{Endpoint: 1, Stream: 1, Malformed: 1}
		if a.Rejections() != want || p.IngressStats() != (IngressStats{Generation: s.Generation, RouteMismatch: 2, MalformedFrame: 1}) ||
			a.Status().RejectedRoutes != 2 || p.DiscardStats().MalformedFrame != 1 || n.Stats() != (Stats{Dropped: 4}) {
			t.Fatal(a.Rejections(), p.IngressStats(), p.DiscardStats(), n.Stats())
		}
		call := startFaultCall(t, p, syntheticQuery, true)
		f.written(0)
		out, ok := call.Binding()
		if !ok || out.Instance != s.Instance || out.Generation != s.Generation || out.Direction != BindingOutbound {
			t.Fatal(out)
		}
		f.deliver(0, sharedBegin("a", 1))
		in := f.receive("home")
		recv, ok := BindingOf(in)
		if !ok || recv.Direction != BindingInbound || recv.Outbound != s.Outbound {
			t.Fatal(recv)
		}
		a.Close()
		checkOutcome(t, call.Done(), SRISMOutcome{Err: ErrTransport})
		if got, ok := BindingOf(in); !ok || got != recv {
			t.Fatal(got)
		}
		s.Eligible = false
		if f.status("home") != s || a.Rejections() != want {
			t.Fatal(f.status("home"), a.Rejections())
		}
	})
}

func TestSIGTRANBindingCollision(t *testing.T) {
	eachShared(t, func(t *testing.T, c AssociationConfig) {
		f := openShared(t, transportNode(t), c, false)
		first := startFaultCall(t, f.a, syntheticQuery, true)
		second := startFaultCall(t, f.a, syntheticQuery, true)
		f.written(0)
		f.written(0)
		accept := codec.SRISMResponse{Kind: codec.Continue, DTID: first.Info().TransactionID, Accept: true, OTID: "q"}
		f.deliver(0, accept)
		accept.DTID = second.Info().TransactionID
		f.deliver(0, accept)
		if s := f.status("home"); s.Rejections != (BindingRejections{Duplicate: 1}) || s.Pending != 2 || s.Dialogues != 2 || f.n.Stats().Unmatched != 1 {
			t.Fatal(s)
		}
		accept.OTID = "s"
		f.deliver(0, accept)
		for _, call := range []*SRISMCall{first, second} {
			reply := faultAnswer(call)
			reply.Accept = false
			f.deliver(0, reply)
			checkOutcome(t, call.Done(), SRISMOutcome{Reply: UnknownSubscriber{}})
		}
		if s := f.status("home"); s.Pending+s.Dialogues != 0 || s.Rejections != (BindingRejections{Duplicate: 1}) {
			t.Fatal(s)
		}
	})
}

func TestSIGTRANBindingSaturation(t *testing.T) {
	eachShared(t, func(t *testing.T, c AssociationConfig) {
		c.Bindings[0].MaxInbound = 1
		c.Bindings[0].Originate = []Procedure{}
		f := openShared(t, transportNode(t), c, false)
		f.deliver(0, sharedBegin("a", 1))
		in := f.receive("home")
		if err := in.Continue(t.Context()); err != nil {
			t.Fatal(err)
		}
		local := f.response(0).OTID
		const max = math.MaxUint64
		const high = max - 1
		f.n.mu.Lock()
		f.link.rejections = AssociationRejections{high, high, high, high, high, high}
		f.link.rejected = high
		limit := f.a.admission
		limit.procedure, limit.capacity, limit.duplicate = high, high, high
		f.b.admission.owner = high
		f.a.transport.QueueFull, f.a.transport.Oversized = high, high
		f.n.mu.Unlock()
		port := &transportPort{maxPayload: 1, out: make(chan []byte, 1)}
		port.out <- []byte{1}
		for range 2 {
			for _, why := range []link.Mismatch{link.EndpointMismatch, link.StreamMismatch, link.ScopeMismatch, link.LabelMismatch, link.PartyMismatch} {
				f.link.receiveBinding(link.Frame{Mismatch: why})
			}
			f.link.receiveBinding(link.Frame{Malformed: true})
			f.deliver(0, sharedBegin("a", 2))
			f.deliver(0, sharedBegin("b", 3))
			f.deliver(1, codec.SRISMResponse{Kind: codec.End, DTID: local})
			if _, err := f.a.StartSRISM(t.Context(), syntheticQuery); err != ErrConfig {
				t.Fatal(err)
			}
			f.n.mu.Lock()
			sender := peerSender{port, &f.a.transport}
			_ = sender.Send([]byte{1})
			_ = sender.Send([]byte{1, 2})
			f.n.mu.Unlock()
		}
		if got := f.Rejections(); got != (AssociationRejections{max, max, max, max, max, max}) || f.Status().RejectedRoutes != max {
			t.Fatal(got)
		}
		if s := f.status("home"); s.Rejections != (BindingRejections{Procedure: max, Capacity: max, Duplicate: max, Queue: max, Oversized: max}) {
			t.Fatal(s)
		}
		if s := f.status("other"); s.Rejections != (BindingRejections{Owner: max}) {
			t.Fatal(s)
		}
		if saturatingSum(high, 2) != max {
			t.Fatal("counter merge wrapped")
		}
	})
}

func TestSIGTRANBindingSnapshotRace(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := openShared(t, transportNode(t), sharedConfig(AssociationIPSPSingle), true)
		call := startFaultCall(t, f.a, syntheticQuery, true)
		f.written(0)
		f.deliver(1, sharedBegin("a", 1))
		in := f.receive("other")
		out, _ := call.Binding()
		incoming, _ := BindingOf(in)
		var wg sync.WaitGroup
		wg.Go(func() {
			for range 100 {
				s, err := f.BindingStatus("home")
				if err != nil || s.Generation != out.Generation || s.Pending != s.Dialogues || (!s.Eligible && s.Pending != 0) {
					t.Error(s, err)
					return
				}
				if got, ok := call.Binding(); !ok || got != out {
					t.Error(got)
					return
				}
				if got, ok := BindingOf(in); !ok || got != incoming {
					t.Error(got)
					return
				}
				if f.Rejections() != (AssociationRejections{}) {
					t.Error("unexpected rejection")
					return
				}
			}
		})
		wg.Go(f.a.Close)
		wg.Go(f.n.Close)
		wg.Wait()
		checkOutcome(t, call.Done(), SRISMOutcome{Err: ErrTransport})
	})
}
