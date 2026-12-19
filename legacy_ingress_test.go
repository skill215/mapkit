// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Memory isolation of legacy lookups, repeated Invokes and v3 dialogue ownership.
// SPDX-AI-Date: 2026-12-18

package mapkit

import (
	"encoding/hex"
	"os"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/gomaja/go-asn1-tcap"
	wire "github.com/gomaja/go-asn1/telecom/ss7/gsm_map"
	"github.com/skill215/mapkit/codec"
)

func legacySample(t *testing.T, name string) tcap.Message {
	t.Helper()
	return syntheticTCAP(t, "k13-"+name)
}

func syntheticTCAP(t *testing.T, name string) tcap.Message {
	t.Helper()
	data, err := os.ReadFile("codec/testdata/" + name + ".hex")
	if err != nil {
		t.Fatal(err)
	}
	wire, err := hex.DecodeString(strings.Join(strings.Fields(string(data)), ""))
	if err != nil {
		t.Fatal(err)
	}
	m, err := tcap.Parse(wire)
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func TestLegacyMemoryIsolation(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		p, q := memoryPeers(t)
		for range 2 {
			before := p.node.Stats()
			for _, stem := range []string{"sri", "imsi"} {
				sendDiagnostic(t, p, legacySample(t, stem+"-begin"))
			}
			// A v3 context with a second Invoke still cannot enter the
			// single-invoke runtime.
			raw, err := (codec.SRISMBegin{OTID: "\x00\x19", InvokeID: 7, Request: syntheticQuery}).Marshal()
			if err != nil {
				t.Fatal(err)
			}
			m, err := tcap.Parse(raw)
			if err != nil {
				t.Fatal(err)
			}
			b := m.(*tcap.Begin)
			second := *b.Components[0].Invoke
			second.InvokeID++
			b.Components = append(b.Components, tcap.Component{Invoke: &second})
			sendDiagnostic(t, p, b)
			if q.node.Stats() != (Stats{Dropped: 3}) || p.node.Stats() != before {
				t.Fatal("unexpected admission or response", p.node.Stats(), q.node.Stats())
			}
			d := q.DiscardStats()
			if d.UnsupportedContext != 1 || d.Other != 1 || d.MultipleComponents != 1 {
				t.Fatal(d)
			}
			p, q = q, p
		}
		// A valid v3 request in either direction still reaches exactly
		// one handler after the drops.
		for range 2 {
			done, err := p.SubmitSRISM(t.Context(), syntheticQuery)
			if err != nil {
				t.Fatal(err)
			}
			in, err := q.node.Receive(t.Context())
			if err != nil {
				t.Fatal(err)
			}
			if err = in.(*SRISMInbound).ReturnError(t.Context(), UnknownSubscriber{}); err != nil {
				t.Fatal(err)
			}
			synctest.Wait()
			checkOutcome(t, done, SRISMOutcome{Reply: UnknownSubscriber{}})
			if p.node.Stats() != (Stats{Dropped: 3}) || q.node.Stats() != (Stats{Dropped: 3}) {
				t.Fatal(p.node.Stats(), q.node.Stats())
			}
			p, q = q, p
		}
	})
}

func TestLegacyResponseCannotAcceptV3(t *testing.T) {
	for _, finish := range []string{"reply", "reject", "expiry", "disconnect"} {
		t.Run(finish, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				p, q := memoryPeers(t)
				call, r := manualCall(t, t.Context(), p, q)
				info := call.Info()
				for _, name := range []string{"sri-result", "sri-unknown", "imsi-result", "imsi-unknown"} {
					// Even the correct DTID and Invoke cannot bypass the
					// requirement for a first response accepting Gateway v3.
					e := legacySample(t, name).(*tcap.End)
					e.DTID = tcap.TransactionID(info.TransactionID)
					c := e.Components[0]
					if c.ReturnError != nil {
						c.ReturnError.InvokeID = int64(info.InvokeID)
					} else {
						c.ReturnResultLast.InvokeID = int64(info.InvokeID)
					}
					sendDiagnostic(t, q, e)
					select {
					case <-call.Accepted():
						t.Fatal(name, "accepted")
					case <-call.Done():
						t.Fatal(name, "completed")
					default:
					}
				}
				if got := p.node.Stats(); got != (Stats{Pending: 1, Dialogues: 1, Dropped: 4}) {
					t.Fatal(got)
				}
				var want SRISMOutcome
				switch finish {
				case "reply":
					sendFrame(t, q, r)
					<-call.Accepted()
					// A later Invoke is outside the first-transfer contract.
					b := legacySample(t, "sri-begin").(*tcap.Begin)
					sendDiagnostic(t, q, &tcap.Continue{OTID: tcap.TransactionID(r.OTID), DTID: tcap.TransactionID(r.DTID), Components: b.Components})
					if p.node.Stats() != (Stats{Pending: 1, Dialogues: 1, Dropped: 5}) {
						t.Fatal(p.node.Stats())
					}
					// A bare End is valid now, with the procedure supplied
					// by the accepted transaction.
					want.Reply = UnknownSubscriber{}
					sendFrame(t, q, codec.SRISMResponse{Kind: codec.End, DTID: r.DTID, InvokeID: info.InvokeID, Reply: want.Reply})
				case "reject":
					reject := ComponentReject{Problem: Problem{Class: InvokeProblem, Code: 1}, HasInvokeID: true, InvokeID: info.InvokeID}
					want.Err = reject
					sendFrame(t, q, codec.SRISMResponse{Kind: codec.End, DTID: r.DTID, Accept: true, Reject: &reject})
				case "expiry":
					time.Sleep(time.Second)
					want.Err = ErrTimeout
				case "disconnect":
					q.Close()
					want.Err = ErrTransport
				}
				synctest.Wait()
				checkOutcome(t, call.Done(), want)
				if s := p.node.Stats(); s.Pending != 0 || s.Dialogues != 0 || s.Inbound != 0 || q.node.Stats() != (Stats{}) || p.node.calls.HasRemote(p.port.Remote(), r.OTID) {
					t.Fatal(s, q.node.Stats())
				}
			})
		})
	}
}

// The controls reproduce dialogue shapes only. They never replay field data.
func TestLegacyRelayAdmission(t *testing.T) {
	t.Run("MO without IMSI", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			p, q := memoryPeers(t)
			ctx := t.Context()
			b := syntheticTCAP(t, "mo-begin").(*tcap.Begin)
			i := b.Components[0].Invoke
			var arg wire.MOForwardSMArg
			if err := arg.UnmarshalBER(i.Parameter); err != nil || arg.Imsi == nil {
				t.Fatal("missing control IMSI", err)
			}
			arg.Imsi = nil
			param, err := arg.MarshalBER()
			if err != nil {
				t.Fatal(err)
			}
			i.Parameter = param
			sendDiagnostic(t, p, b)
			in, err := q.node.Receive(ctx)
			if err != nil {
				t.Fatal(err)
			}
			req := in.(*MOForwardSMInbound).Request()
			if req.IMSI != "" || in.Info().InvokeID != int8(i.InvokeID) {
				t.Fatal("unexpected MO fields")
			}
			if err := in.Ignore(); err != nil {
				t.Fatal(err)
			}
			// A received omission does not grant permission to originate it.
			if call, err := p.StartMOForwardSM(ctx, req); err != ErrParameter || call != nil {
				t.Fatal("sent without IMSI", err)
			}
			if p.node.Stats() != (Stats{}) || q.node.Stats() != (Stats{}) {
				t.Fatal(p.node.Stats(), q.node.Stats())
			}

			// A fresh, supported request can finish with a parameterless error 34.
			req.IMSI = "001010000000042"
			call, err := p.StartMOForwardSM(ctx, req)
			if err != nil {
				t.Fatal(err)
			}
			in, err = q.node.Receive(ctx)
			if err != nil || in.(*MOForwardSMInbound).Request() != req {
				t.Fatal("wrong MO", err)
			}
			failure := ForwardSMError{Code: SystemFailure}
			if err = in.(*MOForwardSMInbound).ReturnError(ctx, failure); err != nil {
				t.Fatal(err)
			}
			synctest.Wait()
			if out := <-call.Done(); out.Err != nil || out.Reply != failure {
				t.Fatal(out)
			}
			if p.node.Stats() != (Stats{}) || q.node.Stats() != (Stats{}) {
				t.Fatal(p.node.Stats(), q.node.Stats())
			}
		})
	})
	t.Run("MT first Invoke in Continue", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			p, q := memoryPeers(t)
			b := syntheticTCAP(t, "mt-begin").(*tcap.Begin)
			open := *b
			open.Components = nil
			sendDiagnostic(t, p, &open)
			if q.node.Stats() != (Stats{Dropped: 1}) || p.node.Stats() != (Stats{}) {
				t.Fatal("empty Begin opened a dialogue", p.node.Stats(), q.node.Stats())
			}
			// No receiving OTID was granted. A follow-up cannot create ownership.
			sendDiagnostic(t, p, &tcap.Continue{OTID: b.OTID, DTID: tcap.TransactionID{0, 9}, Components: b.Components})
			want := Stats{Dropped: 1, Unmatched: 1}
			if q.node.Stats() != want {
				t.Fatal(q.node.Stats())
			}
			// The identical Invoke in a complete Begin remains valid.
			sendDiagnostic(t, p, b)
			in, err := q.node.Receive(t.Context())
			if err != nil {
				t.Fatal(err)
			}
			if _, ok := in.(*MTForwardSMInbound); !ok || in.Info().TransactionID != codec.TransactionID(b.OTID) {
				t.Fatal("wrong MT owner")
			}
			if err := in.Ignore(); err != nil {
				t.Fatal(err)
			}
			if q.node.Stats() != want || p.node.Stats() != (Stats{}) {
				t.Fatal(p.node.Stats(), q.node.Stats())
			}
		})
	})
}
