// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Injected Gateway responses, offer checks and transactions sharing a context and error code.
// SPDX-AI-Date: 2026-12-16

package mapkit

import (
	"testing"
	"testing/synctest"

	"github.com/skill215/mapkit/codec"
	"github.com/skill215/mapkit/internal/link"
)

func TestReportSMDeliveryStatusGatewayBinding(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		a, err := NewNode(Config{ID: "gateway"})
		if err != nil {
			t.Fatal(err)
		}
		b, err := NewNode(Config{ID: "hlr"})
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(a.Close)
		t.Cleanup(b.Close)
		p, _, err := ConnectMemory(a, b, 8)
		if err != nil {
			t.Fatal(err)
		}
		ctx := t.Context()
		sri, err := p.SubmitSRISM(ctx, syntheticQuery)
		if err != nil {
			t.Fatal(err)
		}
		req := ReportSMDeliveryStatusRequest{MSISDN: syntheticQuery.MSISDN, ServiceCentreAddress: syntheticQuery.ServiceCentreAddress, DeliveryOutcome: DeliveryAbsentSubscriber}
		report, err := p.SubmitReportSMDeliveryStatus(ctx, req)
		if err != nil {
			t.Fatal(err)
		}
		takeID := func() codec.TransactionID {
			t.Helper()
			in, err := b.Receive(ctx)
			if err != nil {
				t.Fatal(err)
			}
			if err = in.Ignore(); err != nil {
				t.Fatal(err)
			}
			return in.Info().TransactionID
		}
		s, r := takeID(), takeID()
		inject := func(frame interface{ Marshal() ([]byte, error) }) {
			t.Helper()
			wire, err := frame.Marshal()
			if err != nil {
				t.Fatal(err)
			}
			p.deliver(link.Message{From: p.port.Remote(), Data: wire})
		}
		list, err := NewSMServingNodeList(SMServingNodeAddress{Number: Some(Address{Digits: "99900003"})})
		if err != nil {
			t.Fatal(err)
		}
		req.FailedSMServingNodes = list
		inject(codec.ReportSMDeliveryStatusBegin{OTID: "\x55", InvokeID: 1, Request: req})
		inject(codec.ReportSMDeliveryStatusResponse{Kind: codec.End, DTID: s, Accept: true, InvokeID: 1, Reply: ReportSMDeliveryStatusResult{Parameter: Some(ReportSMDeliveryStatusResultParam{})}})
		inject(codec.SRISMResponse{Kind: codec.End, DTID: r, Accept: true, InvokeID: 1, Reply: SRISMResult{IMSI: "001010000000042", NetworkNodeNumber: "99900003"}})
		inject(codec.AbortMessage{DTID: r, Cause: DialogueRefusal{Procedure: AlertV2}})
		inject(codec.ReportSMDeliveryStatusResponse{Kind: codec.Continue, OTID: "\x33", DTID: r, Accept: true, InvokeID: 1, Reply: ReportSMDeliveryStatusResult{Parameter: Some(ReportSMDeliveryStatusResultParam{RegisteredSMServingNodes: list})}})
		if got := a.Stats(); got != (Stats{Pending: 2, Dialogues: 2, Dropped: 5}) {
			t.Fatal(got)
		}
		// A rejected first Continue must not bind its peer OTID or AARE.
		inject(codec.ReportSMDeliveryStatusResponse{Kind: codec.Continue, OTID: "\x34", DTID: r, Accept: true})
		inject(codec.AbortMessage{DTID: r, Cause: DialogueRefusal{Diagnostic: 2}})
		// Both unknownSubscriber components omit the opcode. Decode by
		// transaction even when the first response also omits the AARE.
		inject(codec.SRISMResponse{Kind: codec.End, DTID: r, InvokeID: 1, Reply: UnknownSubscriber{}})
		if out := <-report; out.Err != nil || out.Reply != (ReportSMDeliveryStatusError{Code: UnknownSubscriberCode}) {
			t.Fatal(out)
		}
		inject(codec.ReportSMDeliveryStatusResponse{Kind: codec.End, DTID: s, Accept: true, InvokeID: 1, Reply: ReportSMDeliveryStatusError{Code: UnknownSubscriberCode}})
		if out := <-sri; out.Err != nil || out.Reply != (UnknownSubscriber{}) {
			t.Fatal(out)
		}
		if got := a.Stats(); got != (Stats{Dropped: 6}) {
			t.Fatal(got)
		}
	})
}
