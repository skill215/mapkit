// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Failure precedence, generation isolation and precise release of transaction ownership.
// SPDX-AI-Date: 2026-12-16

package dialogue

import (
	"context"
	"testing"
	"testing/synctest"
	"time"

	"github.com/skill215/mapkit/codec"
	"github.com/skill215/mapkit/internal/link"
)

func TestFailureCorrelation(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		d := table(t, 2)
		a, b := start(t, d, hlr), start(t, d, hlr)
		old := link.Peer{Node: hlr.Node, Generation: hlr.Generation + 1}
		abort := codec.AbortMessage{DTID: a.OTID, Cause: codec.UserAbort{}}
		if err := d.ReceiveAbort(old, abort); err != ErrUnmatched {
			t.Fatal(err)
		}
		r := codec.SRISMResponse{Kind: codec.Continue, DTID: b.OTID, OTID: "\x00\x07", Accept: true}
		if err := d.Receive(hlr, r); err != nil {
			t.Fatal(err)
		}
		if err := d.ReceiveAbort(hlr, codec.AbortMessage{DTID: b.OTID, Cause: codec.DialogueRefusal{}}); err != codec.ErrDialogue {
			t.Fatal(err)
		}
		if err := d.ReceiveAbort(hlr, abort); err != abort.Cause || completed(t, a).Err != abort.Cause {
			t.Fatal(err)
		}
		if got := d.Stats(); got != (Stats{Dialogues: 1, Pending: 1, Unmatched: 1}) {
			t.Fatal(got)
		}
		r.Accept = false
		r.Reject = &codec.ComponentReject{Problem: codec.Problem{Class: codec.InvokeProblem, Code: 1}, HasInvokeID: true, InvokeID: 2}
		if err := d.Receive(hlr, r); err != ErrUnmatched {
			t.Fatal(err)
		}
		r.Reject.InvokeID = 1
		if err := d.Receive(hlr, r); err != nil || completed(t, b).Err != *r.Reject {
			t.Fatal(err)
		}
		if got := d.Stats(); got != (Stats{Dialogues: 1, Unmatched: 2}) {
			t.Fatal(got)
		}
		abort.DTID = b.OTID
		d.ReceiveAbort(hlr, abort)
		if d.HasRemote(hlr, r.OTID) || d.Stats().Dialogues != 0 {
			t.Fatal("leaked peer binding")
		}
	})
}

func TestFailureAtDeadline(t *testing.T) {
	for _, mode := range []string{"abort", "reject", "context"} {
		t.Run(mode, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				d := table(t, 1)
				ctx, cancel := context.WithCancel(t.Context())
				defer cancel()
				c, err := d.Start(ctx, hlr, req, time.Second)
				if err != nil {
					t.Fatal(err)
				}
				want := ErrTimeout
				if mode == "context" {
					want = context.Canceled
					cancel()
				} else {
					time.Sleep(time.Second)
				}
				if mode == "reject" {
					err = d.Receive(hlr, codec.SRISMResponse{Kind: codec.Continue, DTID: c.OTID, OTID: "\x00", Accept: true,
						Reject: &codec.ComponentReject{Problem: codec.Problem{Class: codec.GeneralProblem}}})
				} else {
					err = d.ReceiveAbort(hlr, codec.AbortMessage{DTID: c.OTID, Cause: codec.ProviderAbort{}})
				}
				if err != want && err != ErrUnmatched {
					t.Fatal(err)
				}
				synctest.Wait()
				if completed(t, c).Err != want || d.Stats().Dialogues != 0 || len(d.remote) != 0 {
					t.Fatal("late failure replaced local outcome")
				}
			})
		})
	}
}

type abortPort struct {
	peer   link.Peer
	cancel context.CancelFunc
	wire   []byte
}

func (p *abortPort) Remote() link.Peer { return p.peer }

func (p *abortPort) Send(b []byte) error {
	p.wire = b
	p.cancel()
	return nil
}

func TestAbortCommitPrecedesConcurrentCancellation(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		d := table(t, 1)
		c, err := d.Start(ctx, hlr, req, time.Second)
		if err != nil {
			t.Fatal(err)
		}
		r := codec.SRISMResponse{Kind: codec.Continue, DTID: c.OTID, OTID: "\x00\x01", Accept: true}
		if err := d.Receive(hlr, r); err != nil {
			t.Fatal(err)
		}
		port := &abortPort{peer: hlr, cancel: cancel}
		cause := codec.UserAbort{Reason: codec.UserResourceLimitation}
		if err := d.AbortInvoke(t.Context(), port, c.OTID, cause); err != nil {
			t.Fatal(err)
		}
		env, err := codec.ParseEnvelope(port.wire)
		if err != nil {
			t.Fatal(err)
		}
		m, err := env.Abort()
		if err != nil || m.DTID != r.OTID || m.Cause != cause {
			t.Fatal(m, err)
		}
		synctest.Wait()
		if completed(t, c).Err != ErrAborted || d.Stats() != (Stats{}) || len(d.remote) != 0 {
			t.Fatal("cancellation overwrote abort")
		}
	})
}
