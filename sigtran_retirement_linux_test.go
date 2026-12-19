// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Bounded single-ended submission, withdrawal, shutdown and stale generation checks.
// SPDX-AI-Date: 2026-12-18

//go:build linux && mapkit_sctp

package mapkit

import (
	"context"
	"io"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/skill215/mapkit/codec"
	"github.com/skill215/mapkit/internal/link"
	"github.com/skill215/mapkit/sigtran"
)

func readyPeer(t *testing.T, ctx context.Context, l *SIGTRANLink) *Peer {
	t.Helper()
	if err := l.WaitReady(ctx); err != nil {
		t.Fatal(err, l.Status())
	}
	p, err := l.Peer()
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func requireRetired(t *testing.T, n *Node, l *SIGTRANLink, p *Peer) {
	t.Helper()
	select {
	case <-l.Done():
	case <-time.After(5 * time.Second):
		t.Fatal("link failed to join")
	}
	for _, b := range l.ports {
		if b.port.out != nil || b.port.wake != nil || b.port.eligible != nil {
			t.Fatal("retained transport queue or driver", b.peer.ID())
		}
	}
	if l.driver != nil || len(n.reservations)+len(n.peers) != 0 ||
		!l.Status().Retired || !p.TransportStats().Retired {
		t.Fatal("resources retained", l.Status(), p.TransportStats())
	}
	requireProcedureDrain(t, n)
}

// R2. The blocked write leaves room for a terminal Continue but no End.
func TestSIGTRANEndpointPartial(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		n, d, cfg := transportNode(t), controlled(SIGTRANUnblocked), endpointConfig()
		cfg.Depth = 1
		l := startControlled(t, t.Context(), n, cfg, d)
		p := readyPeer(t, t.Context(), l)
		first := startFaultCall(t, p, syntheticQuery, true)
		if d.begin(t).OTID != first.Info().TransactionID {
			t.Fatal("wrong first write")
		}
		in := d.request(t, n)
		if err := in.RespondInContinue(t.Context(), UnknownSubscriber{}); err != ErrTransport {
			t.Fatal(err)
		}
		requireProcedureDecision(t, in, ErrTransport)
		over := startFaultCall(t, p, syntheticQuery, false)
		checkOutcome(t, over.Done(), SRISMOutcome{Err: ErrTransport})
		if p.TransportStats() != (TransportStats{Generation: first.Info().Generation, Partial: 1, QueueFull: 2}) ||
			n.Stats() != (Stats{Dialogues: 1, Pending: 1}) || !l.Status().Ready {
			t.Fatal(p.TransportStats(), n.Stats())
		}
		d.ack <- nil
		env, err := codec.ParseEnvelope(<-d.writes)
		if err != nil {
			t.Fatal(err)
		}
		r, err := env.SRISMResponse()
		if err != nil || r.Kind != codec.Continue || r.DTID != in.Info().TransactionID || r.InvokeID != in.Info().InvokeID ||
			!r.Accept || r.Reply != (UnknownSubscriber{}) {
			t.Fatal(r, err)
		}
		d.ack <- nil
		d.inject(t, faultAnswer(first))
		checkOutcome(t, first.Done(), SRISMOutcome{Reply: UnknownSubscriber{}})
		select {
		case <-d.writes:
			t.Fatal("replayed refused submission")
		default:
		}
		requireProcedureDrain(t, n)
	})
}

// R3. Both triggers have the same virtual deadline. The report returns
// success only after the driver's Close has interrupted it.
func TestSIGTRANEndpointWithdrawalRace(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		n, d, cfg := transportNode(t), controlled(SIGTRANBlockedDestination), endpointConfig()
		cfg.Role, d.holdWithdrawal = SIGTRANSGP, true
		l := startControlled(t, t.Context(), n, cfg, d)
		p := readyPeer(t, t.Context(), l)
		if !<-d.reports {
			t.Fatal("missing DAVA")
		}
		ctx, cancel := context.WithTimeout(t.Context(), time.Millisecond)
		defer cancel()
		result := make(chan error, 1)
		go func() { result <- l.Withdraw(ctx) }()
		if <-d.reports || !l.Status().Retired || l.Status().BlockedBy != SIGTRANBlockedDestination {
			t.Fatal(l.Status())
		}
		joined := make(chan struct{})
		time.AfterFunc(time.Millisecond, func() { l.Close(); close(joined) })
		err := <-result
		<-joined
		orderly := err == ErrClosed && l.Err() == nil && l.Status().BlockedBy == SIGTRANClosed
		expired := err == context.DeadlineExceeded && l.Err() == err && l.Status().BlockedBy == SIGTRANBlockedDestination
		if (!orderly && !expired) || l.advance(syntheticPath, SIGTRANUnblocked, nil) {
			t.Fatal(err, l.Err(), l.Status())
		}
		requireRetired(t, n, l, p)
	})
}

// R4. A closure-only dialogue, an accepted inbound, an unread Begin and
// a pending call coexist while both transport workers are blocked.
func TestSIGTRANEndpointCloseRace(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		n, d := transportNode(t), controlled(SIGTRANUnblocked)
		l := startControlled(t, ctx, n, endpointConfig(), d)
		p := readyPeer(t, t.Context(), l)
		done := startFaultCall(t, p, syntheticQuery, true)
		d.begin(t)
		d.ack <- nil
		r := faultAnswer(done)
		r.Kind, r.OTID = codec.Continue, "\x43"
		d.inject(t, r)
		checkOutcome(t, done.Done(), SRISMOutcome{Reply: UnknownSubscriber{}})
		in := d.request(t, n)
		if err := in.Continue(t.Context()); err != nil {
			t.Fatal(err)
		}
		<-d.writes
		d.ack <- nil
		d.inject(t, codec.SRISMBegin{OTID: "\x55", InvokeID: 2, Request: syntheticQuery})
		pending := startFaultCall(t, p, syntheticQuery, true)
		d.begin(t)
		if n.Stats() != (Stats{Pending: 1, Dialogues: 2, Inbound: 2}) {
			t.Fatal(n.Stats())
		}
		start := make(chan struct{})
		var wg sync.WaitGroup
		for _, f := range []func(){n.Close, l.Close, p.Close, cancel, func() {
			select {
			case d.ack <- io.ErrClosedPipe:
			case <-d.closed:
			}
		}} {
			wg.Go(func() { <-start; f() })
		}
		close(start)
		joined := make(chan struct{})
		go func() { wg.Wait(); close(joined) }()
		select {
		case <-joined:
		case <-time.After(time.Second):
			t.Fatal("blocked close")
		}
		checkOutcome(t, pending.Done(), SRISMOutcome{Err: ErrTransport})
		requireProcedureDecision(t, in, ErrTransport)
		if err := l.Err(); err != nil && err != context.Canceled && err != ErrTransport {
			t.Fatal(err)
		}
		requireRetired(t, n, l, p)
	})
}

// R5. Reuse the alias and the same synthetic transport identifiers.
func TestSIGTRANEndpointReplacement(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		n, cfg := transportNode(t), endpointConfig()
		cfg.Capabilities.SMServingNodeLists = true
		old, p, d := openFault(t, n, cfg, false)
		held := d.request(t, n)
		d.inject(t, codec.SRISMBegin{OTID: "\x55", InvokeID: 2, Request: syntheticQuery})
		c := startFaultCall(t, p, syntheticQuery, true)
		queued := startFaultCall(t, p, syntheticQuery, true)
		synctest.Wait()
		d.epoch.Add(1)
		requireRetired(t, n, old, p)
		if old.Status().BlockedBy != SIGTRANBlockedRoute || old.Err() != ErrTransport || len(d.sent) != 0 {
			t.Fatal(old.Status())
		}
		for _, call := range []*SRISMCall{c, queued} {
			checkOutcome(t, call.Done(), SRISMOutcome{Err: ErrTransport})
		}
		l, fresh, next := openFault(t, n, endpointConfig(), false)
		if old.Status().Generation == l.Status().Generation {
			t.Fatal("reused generation")
		}
		p.Close()
		old.Close()
		old.workerFailed()
		if old.advance(syntheticPath, SIGTRANUnblocked, nil) {
			t.Fatal("old callback published")
		}
		if _, err := p.StartSRISM(t.Context(), syntheticQuery); err != ErrClosed {
			t.Fatal(err)
		}
		if err := held.ReturnError(t.Context(), UnknownSubscriber{}); err != ErrTransport {
			t.Fatal(err)
		}
		failed, err := NewSMServingNodeList(SMServingNodeAddress{Number: Some(Address{Digits: "99900003"})})
		if err != nil {
			t.Fatal(err)
		}
		if _, err = fresh.StartReportSMDeliveryStatus(t.Context(), deliveryReportRequest(failed)); err != ErrParameter {
			t.Fatal(err)
		}
		requireProcedureDrain(t, n)
		active := startFaultCall(t, fresh, syntheticQuery, true)
		next.gate <- struct{}{}
		msg, err := sigtran.ParseSCCP((<-next.sent).ProtocolData.Data)
		if err != nil {
			t.Fatal(err)
		}
		b, err := codec.ParseSRISMBegin(msg.(sigtran.UDT).Payload)
		if err != nil || b.OTID != active.Info().TransactionID || b.OTID == c.Info().TransactionID {
			t.Fatal("unexpected replay", err)
		}
		raw, err := faultAnswer(active).Marshal()
		if err != nil {
			t.Fatal(err)
		}
		p.receiveFrame(syntheticPath, link.Frame{Path: syntheticPath, Data: raw})
		next.inject(t, faultAnswer(c))
		if !l.Status().Ready || n.Stats() != (Stats{Pending: 1, Dialogues: 1, Unmatched: 1}) {
			t.Fatal(l.Status(), n.Stats())
		}
		next.inject(t, faultAnswer(active))
		checkOutcome(t, active.Done(), SRISMOutcome{Reply: UnknownSubscriber{}})
		select {
		case next.gate <- struct{}{}:
			t.Fatal("unexpected write after new generation completed")
		default:
		}
		if n.Stats() != (Stats{Unmatched: 1}) {
			t.Fatal(n.Stats())
		}
	})
}
