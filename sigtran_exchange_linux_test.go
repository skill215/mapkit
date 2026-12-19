// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Per-process dialogue checks, opposite-direction overlap, interruption and baseline recovery.
// SPDX-AI-Date: 2026-12-18

//go:build linux && mapkit_sctp

package mapkit_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/skill215/mapkit"
)

type wireExchange struct {
	wireCase
	call wireCall
	in   mapkit.Inbound
}

// Each side observes only its own handles. Recording the original octets
// lets the parent detect a mismatch even when both replies look correct.
func (e *processSide) begin(stage string, c wireCase) wireExchange {
	return e.beginOn(stage, c, c.from)
}

func (e *processSide) beginOn(stage string, c wireCase, inboundID string) wireExchange {
	t := e.t
	t.Helper()
	x := wireExchange{wireCase: c}
	record := wireRecord{Case: stage + "/" + c.name()}
	t.Log(record.Case)
	if c.from == e.id {
		x.call = c.op.start(t, e.ctx, e.peer, c.negative)
		k := x.call.info
		if !k.BeginEnqueued || k.LocalID != e.id || k.PeerID != e.peer.ID() || k.Generation != e.generation || k.Procedure != c.op.procedure {
			t.Fatal("outbound identity mismatch", record.Case, k)
		}
		record.OTID, record.Invoke = fmt.Sprintf("%x", k.TransactionID), k.InvokeID
	} else {
		in, err := e.node.Receive(e.ctx)
		if err != nil {
			t.Fatal(record.Case, err)
		}
		if !c.op.matches(in) {
			t.Fatalf("%s request mismatch (%T)", record.Case, in)
		}
		k := in.Info()
		if k.LocalID != e.id || k.PeerID != inboundID || k.Generation != e.generation || !k.Deadline.After(time.Now()) {
			t.Fatal("inbound identity mismatch", record.Case, k)
		}
		record.OTID, record.Invoke = fmt.Sprintf("%x", k.TransactionID), k.InvokeID
		x.in = in
	}
	if e.link != nil {
		var got mapkit.BindingInfo
		var ok bool
		if x.in != nil {
			got, ok = mapkit.BindingOf(x.in)
		} else {
			got, ok = x.call.binding()
		}
		if ok || got != (mapkit.BindingInfo{}) {
			t.Fatal("legacy OpenSIGTRAN returned binding", got)
		}
	}
	e.records = append(e.records, record)
	return x
}

func (x wireExchange) accept(t *testing.T, ctx context.Context) {
	t.Helper()
	if x.in != nil {
		in := x.in.(interface{ Continue(context.Context) error })
		if err := in.Continue(ctx); err != nil {
			t.Fatal(x.name(), err)
		}
		return
	}
	select {
	case <-x.call.accepted:
	case <-ctx.Done():
		t.Fatal(x.name(), ctx.Err())
	case <-time.After(5 * time.Second):
		t.Fatal(x.name(), "missing acceptance")
	}
}

func (x wireExchange) finish(t *testing.T, ctx context.Context, wantErr error) any {
	t.Helper()
	if x.in == nil {
		reply := x.call.complete(t, ctx, wantErr)
		select {
		case <-x.call.accepted:
			if x.path == directEnd {
				t.Fatal(x.name(), "unexpected Continue")
			}
		default:
			if x.path != directEnd {
				t.Fatal(x.name(), "missing Continue")
			}
		}
		return reply
	}
	if wantErr == nil {
		if err := x.op.reply(ctx, x.in, x.negative, x.path == terminalContinue); err != nil {
			t.Fatal(x.name(), err)
		}
	}
	select {
	case <-x.in.Done():
		if x.in.Err() != wantErr {
			t.Fatal(x.name(), x.in.Err())
		}
	default:
		t.Fatal(x.name(), "inbound handle still active")
	}
	retry := wantErr
	if retry == nil {
		retry = mapkit.ErrDecided
	}
	if err := x.in.Ignore(); err != retry {
		t.Fatal(x.name(), "decision reused", err)
	}
	return nil
}

func (e *processSide) serial(stage string, cases []wireCase, plan wirePlan) {
	for i, c := range cases {
		x := e.begin(stage, c)
		token := fmt.Sprintf("%s.%d", stage, i)
		if x.path == acceptEnd {
			x.accept(e.t, e.ctx)
			// The initiator must actually observe acceptance before End.
			if x.in == nil && e.node.Stats() != (mapkit.Stats{Pending: 1, Dialogues: 1}) {
				e.t.Fatal(x.name(), "Invoke completed during acceptance")
			}
			e.barrier(token + ".accepted")
		}
		if stage == "recovery" && x.in != nil {
			result := mapkit.ReportSMDeliveryStatusResult{Parameter: mapkit.Some(mapkit.ReportSMDeliveryStatusResultParam{
				RegisteredSMServingNodes: plan.registered,
			})}
			if err := x.in.(*mapkit.ReportSMDeliveryStatusInbound).Respond(e.ctx, result); err != mapkit.ErrParameter {
				e.t.Fatal("baseline sent an unoffered registered list", err)
			}
		}
		x.finish(e.t, e.ctx, nil)
		e.drain()
		e.barrier(token + ".drained")
	}
}

// The two originators alternate. Each sees the preceding Begin before
// starting its own. In reverse order, the next responder is always the
// previous caller, so its End follows the preceding observed outcome.
func (e *processSide) overlap(stage string, cases []wireCase, loss bool) {
	t, ctx := e.t, e.ctx
	all := make([]wireExchange, 0, len(cases))
	for _, c := range cases {
		all = append(all, e.begin(stage, c))
	}
	e.barrier(stage + ".begun")
	// Send all six local Continues before waiting for the opposite six.
	for _, x := range all {
		if x.in != nil {
			x.accept(t, ctx)
		}
	}
	for _, x := range all {
		if x.in == nil {
			x.accept(t, ctx)
		}
	}
	if s := e.node.Stats(); s != (mapkit.Stats{Pending: 6, Dialogues: 6, Inbound: 6}) {
		t.Fatal(stage, "expected twelve accepted dialogues", s)
	}
	e.barrier(stage + ".held")
	var wantErr error
	if loss {
		e.shutdown(stage, true)
		wantErr = mapkit.ErrTransport
	}
	for i := len(all) - 1; i >= 0; i-- {
		all[i].finish(t, ctx, wantErr)
	}
	e.drain()
	e.barrier(stage + ".drained")
}
