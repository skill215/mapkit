// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Raw Alert v2 response injection and dialogue release after partial completion.
// SPDX-AI-Date: 2026-12-16

package mapkit

import (
	"testing"
	"testing/synctest"

	"github.com/skill215/mapkit/codec"
	"github.com/skill215/mapkit/internal/link"
)

func TestAlertServiceCentreBinding(t *testing.T) {
	for _, mode := range []string{"empty", "continued", "shutdown"} {
		t.Run(mode, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				p, q := memoryPeers(t)
				ctx := t.Context()
				req := AlertServiceCentreRequest{MSISDN: "99900001", ServiceCentreAddress: "99900002"}
				done, err := p.SubmitAlertServiceCentre(ctx, req)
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
				tid := in.Info().TransactionID
				inject := func(v interface{ Marshal() ([]byte, error) }) {
					t.Helper()
					b, err := v.Marshal()
					if err != nil {
						t.Fatal(err)
					}
					p.deliver(link.Message{From: p.port.Remote(), Data: b})
				}
				r := codec.AlertServiceCentreResponse{Kind: codec.End, DTID: tid, Accept: true}
				// A syntactically identical bare acknowledgement for a different
				// application context must not consume the outstanding alert.
				inject(codec.ForwardSMResponse{Procedure: codec.MTRelayV3, Kind: codec.End, DTID: tid, Accept: true, InvokeID: 1, Reply: codec.ForwardSMResult{}})
				inject(codec.AlertServiceCentreResponse{Kind: codec.End, DTID: tid, Accept: true, InvokeID: 2, Reply: codec.AlertServiceCentreResult{}})
				inject(codec.AlertServiceCentreResponse{Kind: codec.End, DTID: tid, InvokeID: 1, Reply: codec.AlertServiceCentreResult{}})
				if s := p.node.Stats(); s.Pending != 1 || s.Dialogues != 1 || s.Dropped != 2 || s.Unmatched != 1 {
					t.Fatal(s)
				}
				switch mode {
				case "empty":
					inject(r)
					if out := <-done; out.Err != ErrMissingReply || out.Reply != nil {
						t.Fatal(out)
					}
				case "continued":
					r.Kind, r.OTID, r.InvokeID, r.Reply = codec.Continue, "\x11", 1, codec.AlertServiceCentreResult{}
					inject(r)
					if out := <-done; out.Err != nil || out.Reply != (AlertServiceCentreResult{}) {
						t.Fatal(out)
					}
					if s := p.node.Stats(); s.Pending != 0 || s.Dialogues != 1 {
						t.Fatal(s)
					}
					if _, err := p.SubmitAlertServiceCentre(ctx, req); err != ErrCapacity {
						t.Fatal(err)
					}
					inject(codec.AlertServiceCentreResponse{Kind: codec.End, DTID: tid})
				case "shutdown":
					p.node.Close()
					if out := <-done; out.Err != ErrTransport || out.Reply != nil {
						t.Fatal(out)
					}
					if _, err := p.SubmitAlertServiceCentre(ctx, req); err != ErrClosed {
						t.Fatal(err)
					}
				}
				if _, ok := <-done; ok {
					t.Fatal("duplicate outcome")
				}
				if s := p.node.Stats(); s.Pending != 0 || s.Dialogues != 0 {
					t.Fatal(s)
				}
			})
		})
	}
}
