// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Injected lookup owner, wrong response, duplicate, cross-profile and late-message tests.
// SPDX-AI-Date: 2026-12-21

package mapkit

import (
	"testing"
	"testing/synctest"
	"time"

	"github.com/gomaja/go-asn1-tcap"
	"github.com/gomaja/go-asn1-tcap/gsmmap"
	"github.com/skill215/mapkit/codec"
	"github.com/skill215/mapkit/internal/link"
)

func TestLookupOwnerIsolation(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		newNode := func(id string) *Node {
			n, e := NewNode(Config{ID: id, RequestTimeout: time.Second})
			if e != nil {
				t.Fatal(e)
			}
			t.Cleanup(n.Close)
			return n
		}
		a, b, c := newNode("a"), newNode("b"), newNode("c")
		access := LookupAccess{SendIMSIv2: true, Phase1SRISM: true}
		cfg := MemoryEndpoint{Originate: []Procedure{}, Receive: []Procedure{}, Interop: InteropPolicy{Originate: access, Receive: access}}
		p, q, e := ConnectMemoryWithInterop(a, b, 16, cfg, cfg)
		if e != nil {
			t.Fatal(e)
		}
		_, alien, e := ConnectMemoryWithInterop(a, c, 16, cfg, cfg)
		if e != nil {
			t.Fatal(e)
		}
		ctx := t.Context()
		for _, stem := range []string{"imsi", "sri"} {
			for _, kind := range []string{"result", "unknown"} {
				var info CallInfo
				var check func()
				origin := Address{Digits: "99900001"}
				if stem == "imsi" {
					call, e := p.StartSendIMSI(ctx, SendIMSIRequest{MSISDN: origin})
					if e != nil {
						t.Fatal(e)
					}
					info = call.Info()
					check = func() {
						o := <-call.Done()
						if o.Err != nil || o.Reply == nil {
							t.Fatal(o)
						}
					}
				} else {
					call, e := p.StartPhase1SRISM(ctx, Phase1SRISMRequest{MSISDN: origin, ServiceCentreAddress: origin})
					if e != nil {
						t.Fatal(e)
					}
					info = call.Info()
					check = func() {
						o := <-call.Done()
						if o.Err != nil || o.Reply == nil {
							t.Fatal(o)
						}
					}
				}
				in, e := b.Receive(ctx)
				if e != nil || in.Ignore() != nil {
					t.Fatal(e)
				}
				frame := func() *tcap.End {
					v := legacySample(t, stem+"-"+kind).(*tcap.End)
					v.DTID = tcap.TransactionID(info.TransactionID)
					if kind == "result" {
						v.Components[0].ReturnResultLast.InvokeID = int64(info.InvokeID)
					} else {
						v.Components[0].ReturnError.InvokeID = int64(info.InvokeID)
					}
					return v
				}
				sendDiagnostic(t, alien, frame())
				bad := frame()
				bad.DTID = bad.DTID[1:]
				sendDiagnostic(t, q, bad)
				bad = frame()
				bad.Dialogue = tcap.NewAcceptDialogue(gsmmap.ShortMsgGatewayContextV3, nil)
				sendDiagnostic(t, q, bad)
				bad = frame()
				if bad.Dialogue == nil {
					bad.Dialogue = tcap.NewAcceptDialogue(gsmmap.ImsiRetrievalContextV2, nil)
				} else {
					bad.Dialogue = nil
				}
				sendDiagnostic(t, q, bad)
				bad = frame()
				if kind == "result" {
					bad.Components[0].ReturnResultLast.Result.OpCode = tcap.LocalCode(46)
					sendDiagnostic(t, q, bad)
					bad = frame()
					bad.Components[0].ReturnResultLast.InvokeID++
				} else {
					bad.Components[0].ReturnError.InvokeID++
				}
				sendDiagnostic(t, q, bad)
				v := frame()
				sendDiagnostic(t, q, &tcap.Continue{OTID: tcap.TransactionID{9}, DTID: v.DTID, Dialogue: v.Dialogue, Components: v.Components})
				if a.Stats().Pending != 1 || a.Stats().Dialogues != 1 {
					t.Fatal("lost owner", a.Stats())
				}
				sendDiagnostic(t, q, frame())
				check()
				sendDiagnostic(t, q, frame())
				if a.Stats().Dialogues != 0 {
					t.Fatal("stale entry")
				}
			}
		}
		// One duplicate domain across procedure families, independent on c.
		sendDiagnostic(t, q, legacySample(t, "imsi-begin"))
		sendDiagnostic(t, q, legacySample(t, "sri-begin"))
		sendDiagnostic(t, alien, legacySample(t, "sri-begin"))
		if a.Stats().Inbound != 2 || p.DiscardStats().DuplicateBegin != 1 {
			t.Fatal(a.Stats(), p.DiscardStats())
		}
		for range 2 {
			in, e := a.Receive(ctx)
			if e != nil || in.Ignore() != nil {
				t.Fatal(e)
			}
		}
		if a.Stats().Inbound != 0 {
			t.Fatal(a.Stats())
		}
	})
}

func TestLookupAbortAndRefusal(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		a, e := NewNode(Config{ID: "left"})
		if e != nil {
			t.Fatal(e)
		}
		defer a.Close()
		b, e := NewNode(Config{ID: "right"})
		if e != nil {
			t.Fatal(e)
		}
		defer b.Close()
		rights := LookupAccess{SendIMSIv2: true, Phase1SRISM: true}
		p, q, e := ConnectMemoryWithInterop(a, b, 8, MemoryEndpoint{Originate: []Procedure{}, Interop: InteropPolicy{Originate: rights}}, MemoryEndpoint{Receive: []Procedure{}, Interop: InteropPolicy{Receive: rights}})
		if e != nil {
			t.Fatal(e)
		}
		ctx := t.Context()
		send := func(m interface{ Marshal() ([]byte, error) }) {
			raw, err := m.Marshal()
			if err != nil {
				t.Fatal(err)
			}
			if err = q.port.Send(raw); err != nil {
				t.Fatal(err)
			}
			synctest.Wait()
		}
		clearRequest := func() {
			h, e := b.Receive(ctx)
			if e != nil || h.Ignore() != nil {
				t.Fatal(e)
			}
		}
		origin := Address{Digits: "99900001"}
		y, e := p.StartSendIMSI(ctx, SendIMSIRequest{MSISDN: origin})
		if e != nil {
			t.Fatal(e)
		}
		clearRequest()
		s, e := p.StartPhase1SRISM(ctx, Phase1SRISMRequest{MSISDN: origin, ServiceCentreAddress: origin})
		if e != nil {
			t.Fatal(e)
		}
		clearRequest()
		refused := codec.DialogueRefusal{Procedure: IMSIRetrievalV2SendIMSI, Diagnostic: 2}
		wire, err := (codec.AbortMessage{DTID: y.Info().TransactionID, Cause: refused}).Marshal()
		if err != nil {
			t.Fatal(err)
		}
		stale := p.port.Remote()
		stale.Generation++
		p.deliver(link.Message{From: stale, Data: wire})
		sendAbort(t, q, y.Info().TransactionID[1:], refused)
		if p.IngressStats().RouteMismatch != 1 || a.Stats().Unmatched != 1 {
			t.Fatal(p.IngressStats(), a.Stats())
		}
		send(codec.AbortMessage{DTID: s.Info().TransactionID, Cause: refused})
		send(codec.AbortMessage{DTID: s.Info().TransactionID, Cause: codec.UserAbort{}})
		send(codec.AbortMessage{DTID: y.Info().TransactionID, Cause: codec.DialogueRefusal{Diagnostic: 2}})
		if a.Stats().Pending != 2 {
			t.Fatal(a.Stats())
		}
		send(codec.AbortMessage{DTID: y.Info().TransactionID, Cause: refused})
		if o := <-y.Done(); o.Err != refused || o.Reply != nil {
			t.Fatal(o)
		}
		pa := codec.ProviderAbort{Source: codec.TransactionProvider, Cause: 4}
		send(codec.AbortMessage{DTID: s.Info().TransactionID, Cause: pa})
		if o := <-s.Done(); o.Err != pa || o.Reply != nil {
			t.Fatal(o)
		}
		if a.Stats().Dialogues != 0 {
			t.Fatal(a.Stats())
		}
	})
}

func TestLookupRefusalCannotEndGateway(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		a, err := NewNode(Config{ID: "left"})
		if err != nil {
			t.Fatal(err)
		}
		defer a.Close()
		b, err := NewNode(Config{ID: "right"})
		if err != nil {
			t.Fatal(err)
		}
		defer b.Close()
		// Both peers allow sendIMSI. The transaction selects the decoder.
		cfg := MemoryEndpoint{Interop: InteropPolicy{Originate: LookupAccess{SendIMSIv2: true}}}
		p, q, err := ConnectMemoryWithInterop(a, b, 8, cfg, cfg)
		if err != nil {
			t.Fatal(err)
		}
		ctx := t.Context()
		call, err := p.StartSRISM(ctx, syntheticQuery)
		if err != nil {
			t.Fatal(err)
		}
		in, err := b.Receive(ctx)
		if err != nil {
			t.Fatal(err)
		}
		h := in.(*SRISMInbound)
		refusal := DialogueRefusal{Procedure: IMSIRetrievalV2SendIMSI, Diagnostic: 2}
		sendAbort(t, q, call.Info().TransactionID, refusal)
		if err := h.Continue(ctx); err != nil {
			t.Fatal(err)
		}
		<-call.Accepted()
		sendAbort(t, q, call.Info().TransactionID, refusal)
		// Also check the accepted inbound owner on the other endpoint.
		sendAbort(t, p, h.localID, refusal)
		if p.DiscardStats().Other != 2 || q.DiscardStats().Other != 1 || a.Stats().Pending != 1 {
			t.Fatal(p.DiscardStats(), q.DiscardStats(), a.Stats())
		}
		result := SRISMResult{IMSI: "001010000000042", NetworkNodeNumber: "99900003"}
		if err := h.Respond(ctx, result); err != nil {
			t.Fatal(err)
		}
		synctest.Wait()
		checkOutcome(t, call.Done(), SRISMOutcome{Reply: result})
	})
}
