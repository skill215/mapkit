// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Controlled failure frames, stale identities, unsupported components, duplicates and write failure.
// SPDX-AI-Date: 2026-12-17

package mapkit

import (
	"context"
	"testing"
	"testing/synctest"
	"time"

	"github.com/gomaja/go-asn1-tcap"

	"github.com/skill215/mapkit/codec"
	"github.com/skill215/mapkit/internal/link"
)

func sendAbort(t *testing.T, q *Peer, id codec.TransactionID, cause AbortCause) {
	t.Helper()
	data, err := (codec.AbortMessage{DTID: id, Cause: cause}).Marshal()
	if err != nil {
		t.Fatal(err)
	}
	if err := q.port.Send(data); err != nil {
		t.Fatal(err)
	}
	synctest.Wait()
}

func TestAbortCorrelationAndLateRefusal(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		p, q := memoryPeers(t)
		done, r := manualResponse(t, t.Context(), p, q)
		cause := ProviderAbort{Source: TransactionProvider, Cause: 1}
		wire, err := (codec.AbortMessage{DTID: r.DTID, Cause: cause}).Marshal()
		if err != nil {
			t.Fatal(err)
		}
		stale := p.port.Remote()
		stale.Generation++
		p.deliver(link.Message{From: stale, Data: wire})
		other, err := NewNode(Config{ID: "other"})
		if err != nil {
			t.Fatal(err)
		}
		defer other.Close()
		_, otherBack, err := ConnectMemory(p.node, other, 1)
		if err != nil {
			t.Fatal(err)
		}
		sendAbort(t, otherBack, r.DTID, cause)
		sendAbort(t, q, r.DTID[1:], cause)
		sendFrame(t, q, r)
		sendAbort(t, q, r.DTID, DialogueRefusal{Diagnostic: 1})
		if got := p.node.Stats(); got != (Stats{Pending: 1, Dialogues: 1, Dropped: 2, Unmatched: 2}) {
			t.Fatal(got)
		}
		sendAbort(t, q, r.DTID, cause)
		checkOutcome(t, done, SRISMOutcome{Err: cause})
		sendAbort(t, q, r.DTID, cause)
		if got := p.node.Stats(); got != (Stats{Dropped: 2, Unmatched: 3}) || p.node.calls.HasRemote(p.port.Remote(), r.OTID) {
			t.Fatal(got)
		}
	})
}

func TestRejectBindingAndClosure(t *testing.T) {
	for _, mode := range []string{"End", "Abort", "deadline", "disconnect", "shutdown"} {
		t.Run(mode, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				p, q := memoryPeers(t)
				ctx, cancel := context.WithCancel(t.Context())
				defer cancel()
				done, r := manualResponse(t, ctx, p, q)
				r.Reject = &ComponentReject{HasInvokeID: true, InvokeID: 0, Problem: Problem{Class: InvokeProblem, Code: 2}}
				sendFrame(t, q, r)
				r.Reject.HasInvokeID = false
				r.Reject.Problem.Class = ReturnResultProblem
				sendFrame(t, q, r)
				if got := p.node.Stats(); got != (Stats{Pending: 1, Dialogues: 1, Dropped: 1, Unmatched: 1}) {
					t.Fatal(got)
				}
				if p.node.calls.HasRemote(p.port.Remote(), r.OTID) {
					t.Fatal("wrong ID bound Continue")
				}
				r.Reject.Problem.Class = GeneralProblem
				time.Sleep(900 * time.Millisecond)
				sendFrame(t, q, r)
				checkOutcome(t, done, SRISMOutcome{Err: *r.Reject})
				if got := p.DiscardStats(); got != (DiscardStats{Generation: p.TransportStats().Generation, Other: 1}) {
					t.Fatal("only the invalid problem class is a discard", got)
				}
				cancel()
				sendFrame(t, q, r)
				if got := p.node.Stats(); got != (Stats{Dialogues: 1, Dropped: 1, Unmatched: 2}) {
					t.Fatal(got)
				}
				switch mode {
				case "End":
					sendFrame(t, q, codec.SRISMResponse{Kind: codec.End, DTID: r.DTID})
				case "Abort":
					sendAbort(t, q, r.DTID, UserAbort{})
				case "deadline":
					time.Sleep(100 * time.Millisecond)
				case "disconnect":
					p.Close()
				case "shutdown":
					p.node.Close()
				}
				synctest.Wait()
				if _, ok := <-done; ok || p.node.Stats().Dialogues != 0 || p.node.calls.HasRemote(p.port.Remote(), r.OTID) {
					t.Fatal("duplicate outcome or retained binding")
				}
			})
		})
	}
}

func TestRejectNullEndAndAbortAfterResult(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		p, q := memoryPeers(t)
		done, r := manualResponse(t, t.Context(), p, q)
		rej := ComponentReject{Problem: Problem{Class: GeneralProblem}}
		sendFrame(t, q, codec.SRISMResponse{Kind: codec.End, DTID: r.DTID, Accept: true, Reject: &rej})
		checkOutcome(t, done, SRISMOutcome{Err: rej})
		done, r = manualResponse(t, t.Context(), p, q)
		r.Reply, r.InvokeID = UnknownSubscriber{}, 1
		sendFrame(t, q, r)
		sendAbort(t, q, r.DTID, ProviderAbort{Source: MAPProvider, Cause: 1})
		checkOutcome(t, done, SRISMOutcome{Reply: UnknownSubscriber{}})
		if got := p.node.Stats(); got != (Stats{}) {
			t.Fatal(got)
		}
	})
}

func TestDuplicateBeginAfterClosure(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		p, q := memoryPeers(t)
		ctx := t.Context()
		done, err := p.SubmitSRISM(ctx, syntheticQuery)
		if err != nil {
			t.Fatal(err)
		}
		first, err := q.node.Receive(ctx)
		if err != nil {
			t.Fatal(err)
		}
		info := first.Info()
		b, err := (codec.SRISMBegin{OTID: info.TransactionID, InvokeID: info.InvokeID, Request: syntheticQuery}).Marshal()
		if err != nil {
			t.Fatal(err)
		}
		repeat := func() {
			if err := p.port.Send(b); err != nil {
				t.Fatal(err)
			}
			synctest.Wait()
		}
		repeat()
		if got := q.node.Stats(); got != (Stats{Inbound: 1, Dropped: 1}) {
			t.Fatal(got)
		}
		if err := first.(*SRISMInbound).Abort(ctx, UserAbort{}); err != nil {
			t.Fatal(err)
		}
		synctest.Wait()
		checkOutcome(t, done, SRISMOutcome{Err: UserAbort{}})
		repeat()
		next, err := q.node.Receive(ctx)
		if err != nil || next == first || next.Info().TransactionID != info.TransactionID {
			t.Fatal("missing fresh handle", err)
		}
		if first.Ignore() != ErrDecided || next.Ignore() != nil || q.node.Stats() != (Stats{Dropped: 1}) {
			t.Fatal("stale handle or replay")
		}
	})
}

func TestUnsupportedComponentsDoNotCommit(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		p, q := memoryPeers(t)
		done, r := manualResponse(t, t.Context(), p, q)
		wire, err := (codec.SRISMEnd{DTID: r.DTID, InvokeID: 1, Reply: SRISMResult{IMSI: "001010000000042", NetworkNodeNumber: "99900003"}}).Marshal()
		if err != nil {
			t.Fatal(err)
		}
		for _, edit := range []func(*tcap.End){
			func(e *tcap.End) { e.Components[0].ReturnResultLast.Result.OpCode = tcap.LocalCode(99) },
			func(e *tcap.End) {
				e.Components[0] = tcap.Component{ReturnResultNotLast: e.Components[0].ReturnResultLast}
			},
			func(e *tcap.End) { e.Components = append(e.Components, e.Components[0]) },
			func(e *tcap.End) { e.Components[0].ReturnResultLast.Result = nil },
			func(e *tcap.End) {
				e.Components[0] = tcap.Component{ReturnError: &tcap.ReturnError{InvokeID: 1, ErrorCode: tcap.LocalCode(99)}}
			},
		} {
			m, err := tcap.Parse(wire)
			if err != nil {
				t.Fatal(err)
			}
			edit(m.(*tcap.End))
			data, err := m.Marshal()
			if err != nil {
				t.Fatal(err)
			}
			if err := q.port.Send(data); err != nil {
				t.Fatal(err)
			}
		}
		synctest.Wait()
		if got := p.node.Stats(); got != (Stats{Pending: 1, Dialogues: 1, Dropped: 5}) {
			t.Fatal(got)
		}
		want := DiscardStats{Generation: p.TransportStats().Generation, MultipleComponents: 1, PartialResult: 1, Other: 3}
		if p.DiscardStats() != want {
			t.Fatal(p.DiscardStats())
		}
		sendAbort(t, q, r.DTID, UserAbort{})
		checkOutcome(t, done, SRISMOutcome{Err: UserAbort{}})
		if p.DiscardStats() != want {
			t.Fatal("Abort changed discard counters")
		}
	})
}

func TestFailedAbortSend(t *testing.T) {
	for _, originates := range []bool{false, true} {
		synctest.Test(t, func(t *testing.T) {
			p, q := memoryPeers(t)
			ctx := t.Context()
			call, err := p.StartSRISM(ctx, syntheticQuery)
			if err != nil {
				t.Fatal(err)
			}
			raw, err := q.node.Receive(ctx)
			if err != nil {
				t.Fatal(err)
			}
			in := raw.(*SRISMInbound)
			if err := in.Continue(ctx); err != nil {
				t.Fatal(err)
			}
			<-call.Accepted()
			sender := q
			if originates {
				sender = p
			}
			sender.node.mu.Lock()
			sender.port = &failWrite{Sender: sender.port, remaining: 1}
			sender.node.mu.Unlock()
			if originates {
				if call.Abort(ctx, UserAbort{}) != ErrTransport {
					t.Fatal("missing transport failure")
				}
				checkOutcome(t, call.Done(), SRISMOutcome{Err: ErrTransport})
			} else {
				if in.Abort(ctx, UserAbort{}) != ErrTransport || in.Ignore() != ErrTransport {
					t.Fatal("reused failed handle")
				}
				time.Sleep(time.Second)
				synctest.Wait()
				checkOutcome(t, call.Done(), SRISMOutcome{Err: ErrTimeout})
			}
			p.Close()
			if q.node.Stats().Inbound != 0 || len(q.node.accepted) != 0 || p.node.Stats().Dialogues != 0 {
				t.Fatal("retained state")
			}
		})
	}
}
