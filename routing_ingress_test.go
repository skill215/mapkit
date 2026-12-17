// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Ingress tests for unknown routing additions and unoffered SMSF capabilities.
// SPDX-AI-Date: 2026-12-16

package mapkit

import (
	"testing"
	"testing/synctest"
	"time"

	"github.com/gomaja/go-asn1-tcap"
	"github.com/skill215/mapkit/codec"
)

func TestUnsolicitedSMSF(t *testing.T) {
	for _, kind := range []codec.MessageKind{codec.End, codec.Continue} {
		synctest.Test(t, func(t *testing.T) {
			p, q := memoryPeers(t)
			done, r := manualResponse(t, t.Context(), p, q)
			r.Kind, r.InvokeID = kind, 1
			if kind == codec.End {
				r.OTID = ""
			}
			v := SRISMResult{IMSI: "001010", NetworkNodeNumber: "123", Indicator: SMSF3GPPNode}
			r.Reply = v
			time.Sleep(800 * time.Millisecond)
			sendFrame(t, q, r)
			if p.node.Stats() != (Stats{Pending: 1, Dialogues: 1, Dropped: 1}) {
				t.Fatal("committed unoffered SMSF")
			}
			if kind == codec.End {
				time.Sleep(200 * time.Millisecond)
				synctest.Wait()
				checkOutcome(t, done, SRISMOutcome{Err: ErrTimeout})
			} else {
				// A dropped Continue cannot claim a remote ID or the AARE.
				r.Kind, r.OTID = codec.End, ""
				v.Indicator = NoNodeIndicator
				r.Reply = v
				sendFrame(t, q, r)
				checkOutcome(t, done, SRISMOutcome{Reply: v})
			}
			if p.node.Stats() != (Stats{Dropped: 1}) {
				t.Fatal("leaked call")
			}
		})
	}
}

func TestFutureRoutingOnMemoryLink(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		p, q := memoryPeers(t)
		done, r := manualResponse(t, t.Context(), p, q)
		v := SRISMResult{IMSI: "001010", NetworkNodeNumber: "123"}
		r.InvokeID, r.Reply = 1, v
		data, err := r.Marshal()
		if err != nil {
			t.Fatal(err)
		}
		m, err := tcap.Parse(data)
		if err != nil {
			t.Fatal(err)
		}
		result := m.(*tcap.Continue).Components[0].ReturnResultLast.Result
		result.Parameter[1] += 2
		result.Parameter = append(result.Parameter, 0x86, 0)
		data, err = m.Marshal()
		if err != nil {
			t.Fatal(err)
		}
		if err = q.port.Send(data); err != nil {
			t.Fatal(err)
		}
		synctest.Wait()
		v.Extensions.Ignored = true
		checkOutcome(t, done, SRISMOutcome{Reply: v})
		if p.node.Stats() != (Stats{Dialogues: 1}) {
			t.Fatal("lost closure state")
		}
		sendFrame(t, q, codec.SRISMResponse{DTID: r.DTID, Kind: codec.End})
		if p.node.Stats() != (Stats{}) {
			t.Fatal("leaked dialogue")
		}
	})
}

func TestFutureRequestOnMemoryLink(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		p, q := memoryPeers(t)
		data, err := (codec.SRISMBegin{OTID: "id", Request: syntheticQuery, InvokeID: 7}).Marshal()
		if err != nil {
			t.Fatal(err)
		}
		m, err := tcap.Parse(data)
		if err != nil {
			t.Fatal(err)
		}
		i := m.(*tcap.Begin).Components[0].Invoke
		i.Parameter[1] += 4
		i.Parameter = append(i.Parameter, 0x90, 0, 0x91, 0)
		data, err = m.Marshal()
		if err != nil {
			t.Fatal(err)
		}
		if err := p.port.Send(data); err != nil {
			t.Fatal(err)
		}
		synctest.Wait()
		if q.node.Stats() != (Stats{Inbound: 1}) {
			t.Fatal("unexpected drop")
		}
		raw, err := q.node.Receive(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		in := raw.(*SRISMInbound)
		req := in.Request()
		if !req.SMSFSupport || !req.Extensions.Ignored || req.MSISDN != syntheticQuery.MSISDN {
			t.Fatal("lost request fields")
		}
		req.SMSFSupport = false
		if !in.Request().SMSFSupport {
			t.Fatal("shared mutable request")
		}
		if err := in.Ignore(); err != nil || q.node.Stats() != (Stats{}) {
			t.Fatal("leaked request")
		}
	})
}
