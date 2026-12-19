// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Reject invalid SRI errors before acceptance and track both owners through closure.
// SPDX-AI-Date: 2026-12-18

package mapkit

import (
	"bytes"
	"testing"
	"testing/synctest"
	"time"

	"github.com/skill215/mapkit/codec"
)

func TestSRISMAbsentIngress(t *testing.T) {
	for _, profile := range []SRISMProfile{SRISMLegacy, SRISMWithAbsentSubscriberSM, SRISMRequireAbsentIMSI} {
		synctest.Test(t, func(t *testing.T) {
			a, err := NewNode(Config{ID: "a", RequestTimeout: time.Second})
			if err != nil {
				t.Fatal(err)
			}
			defer a.Close()
			b, err := NewNode(Config{ID: "b"})
			if err != nil {
				t.Fatal(err)
			}
			defer b.Close()
			p, q, err := ConnectMemoryWithSRISMProfile(a, b, 16, profile)
			if err != nil {
				t.Fatal(err)
			}
			call, r := manualCall(t, t.Context(), p, q)
			r.InvokeID, r.Reply = 1, SRISMAbsentSubscriberSM{Parameter: Some(AbsentSubscriberSMParam{Diagnostic: Some(uint8(0))})}
			valid, err := r.Marshal()
			if err != nil {
				t.Fatal(err)
			}
			// A real pending DTID and Invoke ID with corrupted parameters,
			// product code, or another procedure's accepting AARE.
			bad := [][]byte{
				valid[:len(valid)-1],
				bytes.Replace(valid, []byte{2, 1, 6, 48}, []byte{2, 1, 29, 48}, 1),
				bytes.Replace(valid, []byte{48, 3, 2, 1, 0}, []byte{48, 3, 10, 1, 0}, 1),
				bytes.Replace(valid, []byte{48, 3, 2, 1, 0}, []byte{48, 3, 2, 1, 255}, 1),
				bytes.Replace(valid, []byte{0, 20, 3}, []byte{0, 25, 3}, 1),
			}
			if profile != SRISMWithAbsentSubscriberSM {
				bad = append(bad, valid)
			}
			for i, wire := range bad {
				if err := q.port.Send(wire); err != nil {
					t.Fatal(err)
				}
				synctest.Wait()
				if got := a.Stats(); got != (Stats{Pending: 1, Dialogues: 1, Dropped: uint64(i + 1)}) {
					t.Fatal(profile, i, got)
				}
				select {
				case <-call.Accepted():
					t.Fatal("invalid Continue accepted")
				case <-call.Done():
					t.Fatal("invalid Continue completed")
				default:
				}
			}
			if profile == SRISMLegacy {
				time.Sleep(time.Second)
				synctest.Wait()
				checkOutcome(t, call.Done(), SRISMOutcome{Err: ErrTimeout})
			} else {
				if profile == SRISMRequireAbsentIMSI {
					r.Reply = SRISMAbsentSubscriberSM{Parameter: Some(AbsentSubscriberSMParam{IMSI: "001010000000042"})}
				}
				sendFrame(t, q, r)
				checkOutcome(t, call.Done(), SRISMOutcome{Reply: r.Reply})
				if a.Stats().Dialogues != 1 || !a.calls.HasRemote(p.port.Remote(), r.OTID) {
					t.Fatal("lost OTID before closure")
				}
				sendFrame(t, q, codec.SRISMResponse{Kind: codec.End, DTID: r.DTID})
			}
			if a.Stats() != (Stats{Dropped: uint64(len(bad))}) || b.Stats() != (Stats{}) || a.calls.HasRemote(p.port.Remote(), r.OTID) {
				t.Fatal(a.Stats(), b.Stats())
			}
		})
	}
}
