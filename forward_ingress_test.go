// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Controlled relay responses for wrong peer, context, opcode and request budget.
// SPDX-AI-Date: 2026-12-16

package mapkit

import (
	"testing"
	"testing/synctest"
	"time"

	"github.com/skill215/mapkit/codec"
	"github.com/skill215/mapkit/internal/link"
	"github.com/skill215/mapkit/sms"
)

func TestForwardResponseBinding(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		p, q := memoryPeers(t)
		ctx := t.Context()
		f := sms.Fields{Direction: sms.MT, Address: sms.Address{TOA: 0x91, Value: "1234"}, Timestamp: time.Unix(1700000000, 0).UTC()}
		parts, err := f.EncodeText("test")
		if err != nil {
			t.Fatal(err)
		}
		call, err := p.StartMTForwardSM(ctx, MTForwardSMRequest{SMRPDA: SMRPDA{IMSI: Some("001010000000042")}, SMRPOA: SMRPOA{ServiceCentre: Some(Address{Digits: "99900002"})}, TPDU: parts[0]})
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
		id := in.Info().TransactionID
		inject := func(from link.Peer, frame interface{ Marshal() ([]byte, error) }) {
			t.Helper()
			raw, err := frame.Marshal()
			if err != nil {
				t.Fatal(err)
			}
			p.deliver(link.Message{From: from, Data: raw})
		}
		peer := p.port.Remote()
		wrong := peer
		wrong.Generation++
		r := codec.ForwardSMResponse{Procedure: codec.MTRelayV3, Kind: codec.Continue, DTID: id, OTID: "\x00\x01", Accept: true}
		inject(wrong, r)
		inject(peer, codec.AbortMessage{DTID: id, Cause: codec.DialogueRefusal{Procedure: codec.MORelayV3}})
		r.Procedure = codec.MORelayV3
		inject(peer, r)
		r.Procedure = codec.MTRelayV3
		inject(peer, r)
		<-call.Accepted()
		// After acceptance no AARE is available. A result with a mismatched
		// local operation must still fail. A bare success inherits the binding.
		r = codec.ForwardSMResponse{Procedure: codec.MORelayV3, Kind: codec.End, DTID: id, InvokeID: 1, Reply: ForwardSMResult{Parameter: Some(ForwardSMResultParam{})}}
		inject(peer, r)
		r.Procedure = codec.MTRelayV3
		r.Reply = ForwardSMError{Code: AbsentSubscriberSM, Parameter: AbsentSubscriberSMParam{RequestedRetransmissionTime: Some(uint32(5))}}
		inject(peer, r)
		r.Reply = ForwardSMResult{}
		r.InvokeID = 2
		inject(peer, r)
		if s := p.node.Stats(); s != (Stats{Pending: 1, Dialogues: 1, Dropped: 5, Unmatched: 1}) {
			t.Fatal(s)
		}
		r.InvokeID = 1
		inject(peer, r)
		if out := <-call.Done(); out.Err != nil || out.Reply != (ForwardSMResult{}) {
			t.Fatal(out)
		}
		if s := p.node.Stats(); s.Pending != 0 || s.Dialogues != 0 {
			t.Fatal(s)
		}
	})
}
