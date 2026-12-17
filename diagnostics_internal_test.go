// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Discard accounting, transaction isolation, saturation and generation retirement tests.
// SPDX-AI-Date: 2026-12-17

package mapkit

import (
	"math"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/gomaja/go-asn1-tcap"
	"github.com/skill215/mapkit/codec"
	"github.com/skill215/mapkit/internal/link"
)

// Deliver through memory so the test also checks the actual receiving
// port. Every input must settle before inspecting the counters.
func sendDiagnostic(t *testing.T, sender *Peer, msg tcap.Message) {
	t.Helper()
	data, err := msg.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	if err := sender.port.Send(data); err != nil {
		t.Fatal(err)
	}
	synctest.Wait()
}

func TestDiscardContinue(t *testing.T) {
	for _, mode := range []string{"reply", "deadline"} {
		t.Run(mode, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				p, q := memoryPeers(t)
				call, r := manualCall(t, t.Context(), p, q)
				info := call.Info()
				r.InvokeID = info.InvokeID
				r.Reply = SRISMResult{IMSI: "001010000000042", NetworkNodeNumber: "99900003"}
				wire, err := r.Marshal()
				if err != nil {
					t.Fatal(err)
				}
				msg, err := tcap.Parse(wire)
				if err != nil {
					t.Fatal(err)
				}
				c := msg.(*tcap.Continue)
				last := c.Components[0]
				partial := tcap.Component{ReturnResultNotLast: last.ReturnResultLast}
				time.Sleep(900 * time.Millisecond)
				for _, parts := range [][]tcap.Component{{partial}, {last, last}, {partial, last}} {
					c.Components = parts
					sendDiagnostic(t, q, c)
					select {
					case <-call.Accepted():
						t.Fatal("discard committed acceptance")
					case <-call.Done():
						t.Fatal("discard completed the Invoke")
					default:
					}
					if p.node.calls.HasRemote(p.port.Remote(), r.OTID) || call.Info() != info {
						t.Fatal("discard bound the peer OTID or changed the Call")
					}
				}
				// Resolution precedes component diagnostics for backward traffic.
				c.DTID = tcap.TransactionID{9}
				sendDiagnostic(t, q, c)
				want := DiscardStats{Generation: info.Generation, MultipleComponents: 2, PartialResult: 1}
				if p.DiscardStats() != want || p.node.Stats() != (Stats{Pending: 1, Dialogues: 1, Dropped: 3, Unmatched: 1}) {
					t.Fatal(p.DiscardStats(), p.node.Stats())
				}
				if mode == "deadline" {
					time.Sleep(100 * time.Millisecond)
					synctest.Wait()
					checkOutcome(t, call.Done(), SRISMOutcome{Err: ErrTimeout})
				} else {
					// A fresh accepting Continue can still claim a different OTID.
					sendFrame(t, q, codec.SRISMResponse{Kind: codec.Continue, OTID: "\x43", DTID: info.TransactionID, Accept: true})
					select {
					case <-call.Accepted():
					default:
						t.Fatal("valid acceptance lost")
					}
					sendFrame(t, q, codec.SRISMResponse{Kind: codec.End, DTID: info.TransactionID, InvokeID: info.InvokeID, Reply: UnknownSubscriber{}})
					checkOutcome(t, call.Done(), SRISMOutcome{Reply: UnknownSubscriber{}})
				}
				if p.DiscardStats() != want || p.node.Stats() != (Stats{Dropped: 3, Unmatched: 1}) || q.node.Stats() != (Stats{}) {
					t.Fatal(p.node.Stats(), q.node.Stats())
				}
			})
		})
	}
}

func TestDiscardBeginBinding(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		p, q := memoryPeers(t)
		g := q.TransportStats().Generation
		wire, err := (codec.SRISMBegin{OTID: "\x00\x19", InvokeID: -5, Request: syntheticQuery}).Marshal()
		if err != nil {
			t.Fatal(err)
		}
		for _, edit := range []func(*tcap.Begin){
			func(b *tcap.Begin) { b.Dialogue.Request.ApplicationContextName = "1.2.3.99" },
			func(b *tcap.Begin) { b.Components[0].Invoke.OpCode = tcap.LocalCode(99) },
			func(b *tcap.Begin) { b.Components = append(b.Components, b.Components[0]) },
			func(b *tcap.Begin) { b.Dialogue = nil },
			func(b *tcap.Begin) { b.Components[0].Invoke.Parameter = nil },
			func(b *tcap.Begin) { id := int64(2); b.Components[0].Invoke.LinkedID = &id },
		} {
			m, err := tcap.Parse(wire)
			if err != nil {
				t.Fatal(err)
			}
			edit(m.(*tcap.Begin))
			sendDiagnostic(t, p, m)
		}
		if err := p.port.Send([]byte{0x62, 1}); err != nil {
			t.Fatal(err)
		}
		synctest.Wait()
		want := DiscardStats{Generation: g, UnsupportedContext: 1, UnsupportedOperation: 1, MultipleComponents: 1, Other: 2, MalformedFrame: 2}
		if q.DiscardStats() != want || q.node.Stats() != (Stats{Dropped: 7}) || p.node.Stats() != (Stats{}) {
			t.Fatal(q.DiscardStats(), q.node.Stats(), p.node.Stats())
		}
		// Both Gateway v3 operations must still dispatch independently.
		cases := procedureCases(t)
		for _, op := range []procedureCase{cases[0], cases[4]} {
			c := op.start(t, t.Context(), p)
			in := c.receive(t, t.Context(), q)
			if err := procedureEnd(t.Context(), in, op.failure); err != nil {
				t.Fatal(err)
			}
			c.complete(t, t.Context(), op.failure, nil)
		}
		if q.DiscardStats() != want || p.DiscardStats() != (DiscardStats{Generation: g}) {
			t.Fatal("valid exchanges counted as drops")
		}
	})
}

func TestDiscardDuplicateAndCapacity(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		a := transportNode(t)
		b, err := NewNode(Config{ID: "remote", MaxInbound: 1})
		if err != nil {
			t.Fatal(err)
		}
		defer b.Close()
		p, q, err := ConnectMemory(a, b, 4)
		if err != nil {
			t.Fatal(err)
		}
		first, err := p.StartSRISM(t.Context(), syntheticQuery)
		if err != nil {
			t.Fatal(err)
		}
		in, err := b.Receive(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		h := in.Info()
		wire, err := (codec.SRISMBegin{OTID: h.TransactionID, InvokeID: h.InvokeID, Request: syntheticQuery}).Marshal()
		if err != nil {
			t.Fatal(err)
		}
		if err := p.port.Send(wire); err != nil {
			t.Fatal(err)
		}
		second, err := p.StartSRISM(t.Context(), syntheticQuery)
		if err != nil {
			t.Fatal(err)
		}
		synctest.Wait()
		want := DiscardStats{Generation: h.Generation, DuplicateBegin: 1, InboundCapacity: 1}
		if q.DiscardStats() != want || b.Stats() != (Stats{Inbound: 1, Dropped: 2}) || in.Info() != h {
			t.Fatal(q.DiscardStats(), b.Stats())
		}
		if err := in.(*SRISMInbound).ReturnError(t.Context(), UnknownSubscriber{}); err != nil {
			t.Fatal(err)
		}
		synctest.Wait()
		checkOutcome(t, first.Done(), SRISMOutcome{Reply: UnknownSubscriber{}})
		p.Close()
		checkOutcome(t, second.Done(), SRISMOutcome{Err: ErrTransport})
		if q.DiscardStats() != want || b.Stats() != (Stats{Dropped: 2}) {
			t.Fatal("lost counters on close")
		}
	})
}

func TestDiscardWrongSource(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		p, q := memoryPeers(t)
		done, r := manualResponse(t, t.Context(), p, q)
		remote := p.port.Remote()
		foreign := remote
		foreign.Generation++
		wire, err := r.Marshal()
		if err != nil {
			t.Fatal(err)
		}
		for _, data := range [][]byte{wire, {0x62}} {
			p.deliver(link.Message{From: foreign, Data: data})
		}
		if p.IngressStats() != (IngressStats{Generation: remote.Generation, RouteMismatch: 2}) || p.DiscardStats() != (DiscardStats{Generation: remote.Generation}) || p.node.Stats() != (Stats{Pending: 1, Dialogues: 1, Dropped: 2}) {
			t.Fatal(p.IngressStats(), p.DiscardStats(), p.node.Stats())
		}
		sendAbort(t, q, r.DTID, DialogueRefusal{Diagnostic: 1})
		checkOutcome(t, done, SRISMOutcome{Err: DialogueRefusal{Diagnostic: 1}})
		if p.node.Stats() != (Stats{Dropped: 2}) || p.DiscardStats() != (DiscardStats{Generation: remote.Generation}) {
			t.Fatal("refusal counted as discard")
		}
	})
}

func TestDiscardSaturation(t *testing.T) {
	p, _ := memoryPeers(t)
	from := p.port.Remote()
	p.node.mu.Lock()
	p.node.dropped = math.MaxUint64 - 1
	p.discards.MalformedFrame = math.MaxUint64 - 1
	p.ingress.RouteMismatch = math.MaxUint64 - 1
	p.node.mu.Unlock()
	for range 3 {
		p.deliver(link.Message{From: from})
		p.deliver(link.Message{})
	}
	if p.node.Stats().Dropped != math.MaxUint64 || p.DiscardStats().MalformedFrame != math.MaxUint64 || p.IngressStats().RouteMismatch != math.MaxUint64 {
		t.Fatal("counter wrapped")
	}
}

func TestDiscardConcurrentRetirement(t *testing.T) {
	p, q := memoryPeers(t)
	from := p.port.Remote()
	traffic := func() {
		p.deliver(link.Message{From: from})
		p.deliver(link.Message{})
	}
	traffic()
	var readers sync.WaitGroup
	start := make(chan struct{})
	for range 4 {
		readers.Go(func() {
			<-start
			var malformed, mismatch uint64
			for range 200 {
				d, i := p.DiscardStats(), p.IngressStats()
				if d.Generation != from.Generation || i.Generation != from.Generation || d.MalformedFrame < malformed || i.RouteMismatch < mismatch {
					t.Error("counter regression", d, i)
					return
				}
				malformed, mismatch = d.MalformedFrame, i.RouteMismatch
			}
		})
	}
	readers.Go(func() {
		<-start
		for range 200 {
			traffic()
		}
	})
	close(start)
	p.Close()
	d, i := p.DiscardStats(), p.IngressStats()
	fresh, _, err := ConnectMemory(p.node, q.node, 4)
	if err != nil {
		t.Fatal(err)
	}
	traffic()
	readers.Wait()
	g := fresh.TransportStats().Generation
	if g == from.Generation || fresh.DiscardStats() != (DiscardStats{Generation: g}) || fresh.IngressStats() != (IngressStats{Generation: g}) {
		t.Fatal("new generation inherited counters")
	}
	if d != p.DiscardStats() || i != p.IngressStats() || p.node.Stats().Dropped != d.MalformedFrame+i.RouteMismatch {
		t.Fatal("stale worker altered counters")
	}
}
