// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: ReadyForSM transaction binding, rejected backward frames and delayed closure.
// SPDX-AI-Date: 2026-12-16

package mapkit

import (
	"testing"
	"testing/synctest"

	"github.com/skill215/mapkit/codec"
	"github.com/skill215/mapkit/internal/link"
)

func TestReadyForSMBinding(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		p, q := memoryPeers(t)
		ctx := t.Context()
		req := ReadyForSMRequest{IMSI: "001010000000042", AlertReason: MSPresent}
		begin := func() (<-chan ReadyForSMOutcome, codec.TransactionID) {
			t.Helper()
			done, err := p.SubmitReadyForSM(ctx, req)
			if err != nil {
				t.Fatal(err)
			}
			in, err := q.node.Receive(ctx)
			if err != nil {
				t.Fatal(err)
			}
			if err = in.Ignore(); err != nil {
				t.Fatal(err)
			}
			return done, in.Info().TransactionID
		}
		inject := func(v interface{ Marshal() ([]byte, error) }) {
			t.Helper()
			b, err := v.Marshal()
			if err != nil {
				t.Fatal(err)
			}
			p.deliver(link.Message{From: p.port.Remote(), Data: b})
		}

		done, id := begin()
		// The same bare result shape appears in other SMS contexts.
		inject(codec.AlertServiceCentreResponse{Kind: codec.End, DTID: id, Accept: true, InvokeID: 1, Reply: AlertServiceCentreResult{}})
		inject(codec.AbortMessage{DTID: id, Cause: DialogueRefusal{Procedure: GatewayV3ReportSMDeliveryStatus}})
		inject(codec.ReadyForSMResponse{Kind: codec.End, DTID: id, Accept: true, InvokeID: 2, Reply: ReadyForSMResult{}})
		if got := p.node.Stats(); got != (Stats{Pending: 1, Dialogues: 1, Dropped: 2, Unmatched: 1}) {
			t.Fatal(got)
		}

		inject(codec.ReadyForSMResponse{Kind: codec.Continue, OTID: "\x23", DTID: id, Accept: true})
		inject(codec.AbortMessage{DTID: id, Cause: DialogueRefusal{Procedure: MWDManagementV3}})
		// After acceptance the result opcode still has to match.
		inject(codec.ReportSMDeliveryStatusResponse{Kind: codec.End, DTID: id, InvokeID: 1,
			Reply: ReportSMDeliveryStatusResult{Parameter: Some(ReportSMDeliveryStatusResultParam{})}})
		if got := p.node.Stats(); got != (Stats{Pending: 1, Dialogues: 1, Dropped: 4, Unmatched: 1}) {
			t.Fatal(got)
		}

		// A ReturnError carries no opcode. The existing transaction
		// determines which typed error reaches the caller.
		inject(codec.ReadyForSMResponse{Kind: codec.Continue, OTID: "\x23", DTID: id, InvokeID: 1,
			Reply: ReadyForSMError{Code: UnknownSubscriberCode}})
		if out := <-done; out.Err != nil || out.Reply != (ReadyForSMError{Code: UnknownSubscriberCode}) {
			t.Fatal(out)
		}
		if got := p.node.Stats(); got.Pending != 0 || got.Dialogues != 1 {
			t.Fatal(got)
		}
		if _, err := p.SubmitReadyForSM(ctx, req); err != ErrCapacity {
			t.Fatal(err)
		}
		inject(codec.ReadyForSMResponse{Kind: codec.End, DTID: id})
		if _, ok := <-done; ok {
			t.Fatal("duplicate completion")
		}

		done, id = begin()
		inject(codec.ReadyForSMResponse{Kind: codec.End, DTID: id, Accept: true})
		if out := <-done; out.Err != ErrMissingReply || out.Reply != nil {
			t.Fatal(out)
		}
		if got := p.node.Stats(); got != (Stats{Dropped: 4, Unmatched: 1}) {
			t.Fatal(got)
		}
	})
}
