// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Sequencing, late frames, peer generation isolation and closure deadlines on a memory link.
// SPDX-AI-Date: 2026-12-17

package mapkit

import (
	"bytes"
	"context"
	"testing"
	"testing/synctest"
	"time"

	"github.com/skill215/mapkit/codec"
	"github.com/skill215/mapkit/internal/link"
)

var syntheticQuery = SRISMRequest{MSISDN: "99900001234", ServiceCentreAddress: "99900002"}

func memoryPeers(t *testing.T) (*Peer, *Peer) {
	t.Helper()
	a, err := NewNode(Config{ID: "a", MaxPending: 1, RequestTimeout: time.Second})
	if err != nil {
		t.Fatal(err)
	}
	b, err := NewNode(Config{ID: "b"})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(a.Close)
	t.Cleanup(b.Close)
	p, q, err := ConnectMemory(a, b, 16)
	if err != nil {
		t.Fatal(err)
	}
	return p, q
}

// Take over the responder's wire output so End can be delayed, lost or
// duplicated independently of the public handler's automatic closure.
func manualResponse(t *testing.T, ctx context.Context, p, q *Peer) (<-chan SRISMOutcome, codec.SRISMResponse) {
	t.Helper()
	call, r := manualCall(t, ctx, p, q)
	return call.Done(), r
}

func manualCall(t *testing.T, ctx context.Context, p, q *Peer) (*SRISMCall, codec.SRISMResponse) {
	t.Helper()
	call, err := p.StartSRISM(ctx, syntheticQuery)
	if err != nil {
		t.Fatal(err)
	}
	in, err := q.node.Receive(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err := in.Ignore(); err != nil {
		t.Fatal(err)
	}
	return call, codec.SRISMResponse{Kind: codec.Continue, DTID: in.Info().TransactionID, OTID: "\x00\xbe\x01", Accept: true}
}

func sendFrame(t *testing.T, q *Peer, r codec.SRISMResponse) {
	t.Helper()
	wire, err := r.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	if err := q.port.Send(wire); err != nil {
		t.Fatal(err)
	}
	synctest.Wait()
}

func checkOutcome(t *testing.T, done <-chan SRISMOutcome, want SRISMOutcome) {
	t.Helper()
	select {
	case got, ok := <-done:
		if !ok || got != want {
			t.Fatalf("got %+v want %+v", got, want)
		}
	default:
		t.Fatal("missing outcome")
	}
	if _, ok := <-done; ok {
		t.Fatal("second outcome")
	}
}

func TestWaitForEnd(t *testing.T) {
	for _, mode := range []string{"end", "timeout", "disconnect", "shutdown"} {
		t.Run(mode, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				p, q := memoryPeers(t)
				a := p.node
				ctx, cancel := context.WithCancel(t.Context())
				defer cancel()
				call, r := manualCall(t, ctx, p, q)
				done, original := call.Done(), call.Info()
				time.Sleep(800 * time.Millisecond)
				r.InvokeID, r.Reply = 1, UnknownSubscriber{}
				sendFrame(t, q, r)
				checkOutcome(t, done, SRISMOutcome{Reply: UnknownSubscriber{}})
				cancel()
				synctest.Wait()
				if got := a.Stats(); got != (Stats{Dialogues: 1}) {
					t.Fatalf("waiting for End %+v", got)
				}
				if _, err := p.SubmitSRISM(t.Context(), syntheticQuery); err != ErrCapacity {
					t.Fatalf("slot released early: %v", err)
				}
				sendFrame(t, q, r)
				r.Accept = false
				sendFrame(t, q, r)
				end := codec.SRISMResponse{Kind: codec.End, DTID: r.DTID}
				sendFrame(t, q, codec.SRISMResponse{Kind: codec.End, DTID: r.DTID, InvokeID: 1, Reply: UnknownSubscriber{}})
				time.Sleep(200*time.Millisecond - time.Nanosecond)
				if got := a.Stats(); got != (Stats{Dialogues: 1, Unmatched: 3}) {
					t.Fatalf("duplicate: %+v", got)
				}
				switch mode {
				case "end":
					sendFrame(t, q, end)
				case "timeout":
					time.Sleep(time.Nanosecond)
				case "disconnect":
					q.Close()
				case "shutdown":
					a.Close()
				}
				synctest.Wait()
				if got := a.Stats(); got != (Stats{Unmatched: 3}) || a.calls.HasRemote(p.port.Remote(), r.OTID) {
					t.Fatalf("leaked: %+v", got)
				}
				if _, ok := <-done; ok {
					t.Fatal("republished outcome")
				}
				if original.TransactionID != r.DTID || !original.BeginEnqueued || call.Info() != original {
					t.Fatal("closure changed the original Begin identity")
				}
				if mode == "end" || mode == "timeout" {
					next, fresh := manualResponse(t, t.Context(), p, q)
					sendFrame(t, q, end)
					if got := a.Stats(); got != (Stats{Unmatched: 4, Pending: 1, Dialogues: 1}) {
						t.Fatal(got)
					}
					sendFrame(t, q, fresh)
					sendFrame(t, q, codec.SRISMResponse{Kind: codec.End, DTID: fresh.DTID})
					checkOutcome(t, next, SRISMOutcome{Err: ErrMissingReply})
					if got := a.Stats(); got != (Stats{Unmatched: 4}) {
						t.Fatalf("after missing reply: %+v", got)
					}
				}
			})
		})
	}
}

func TestProfileResolutionBeforeComponentDecode(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		p, q := memoryPeers(t)
		done, r := manualResponse(t, t.Context(), p, q)
		r.InvokeID, r.Reply = 1, UnknownSubscriber{}
		for _, id := range []codec.TransactionID{"\x01", r.DTID} {
			wrong := r
			wrong.DTID = id
			wire, err := wrong.Marshal()
			if err != nil {
				t.Fatal(err)
			}
			wrongContext := bytes.Replace(wire, []byte{0, 20, 3}, []byte{0, 20, 2}, 1)
			p.deliver(link.Message{From: p.port.Remote(), Data: wrongContext})
		}
		// Unknown TID skips MAP decoding. A matched TID checks the context.
		if got := p.node.Stats(); got != (Stats{Pending: 1, Dialogues: 1, Unmatched: 1, Dropped: 1}) {
			t.Fatal(got)
		}
		sendFrame(t, q, r)
		checkOutcome(t, done, SRISMOutcome{Reply: UnknownSubscriber{}})
		sendFrame(t, q, codec.SRISMResponse{Kind: codec.End, DTID: r.DTID})
		if p.node.Stats().Dialogues != 0 {
			t.Fatal("profile remained after End")
		}
	})
}

func TestContinueIdentityAndPhase(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		p, q := memoryPeers(t)
		a := p.node
		done, accept := manualResponse(t, t.Context(), p, q)
		r := accept
		r.InvokeID, r.Reply = 1, UnknownSubscriber{}
		wrong := r
		wrong.DTID = "\x01"
		sendFrame(t, q, wrong)
		wrong = r
		wrong.InvokeID = 2
		sendFrame(t, q, wrong)
		wrong = r
		wrong.Accept = false
		sendFrame(t, q, wrong)
		wire, err := r.Marshal()
		if err != nil {
			t.Fatal(err)
		}
		badContext := bytes.Replace(wire, []byte{0, 20, 3}, []byte{0, 20, 2}, 1)
		if err := q.port.Send(badContext); err != nil {
			t.Fatal(err)
		}
		synctest.Wait()
		if got := a.Stats(); got != (Stats{Pending: 1, Dialogues: 1, Dropped: 2, Unmatched: 2}) || a.calls.HasRemote(p.port.Remote(), r.OTID) {
			t.Fatalf("invalid acceptance changed state %+v", got)
		}
		sendFrame(t, q, accept)
		sendFrame(t, q, accept)
		sendFrame(t, q, r)
		sendFrame(t, q, codec.SRISMResponse{Kind: codec.End, DTID: r.DTID, Accept: true, InvokeID: 1, Reply: UnknownSubscriber{}})
		wrong = accept
		wrong.Accept = false
		sendFrame(t, q, wrong)
		r.Accept = false
		wrong = r
		wrong.OTID = r.OTID[1:]
		sendFrame(t, q, wrong)
		if got := a.Stats(); got != (Stats{Pending: 1, Dialogues: 1, Dropped: 6, Unmatched: 3}) {
			t.Fatalf("invalid follow-up changed state %+v", got)
		}
		sendFrame(t, q, r)
		checkOutcome(t, done, SRISMOutcome{Reply: UnknownSubscriber{}})
		sendFrame(t, q, codec.SRISMResponse{Kind: codec.End, DTID: r.DTID})
		if a.Stats().Dialogues != 0 {
			t.Fatal("missing closure")
		}
	})
}

func TestRetiredGenerationContinue(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		p, q := memoryPeers(t)
		prev, first := manualResponse(t, t.Context(), p, q)
		sendFrame(t, q, first)
		p.Close()
		checkOutcome(t, prev, SRISMOutcome{Err: ErrTransport})
		live, back, err := ConnectMemory(p.node, q.node, 4)
		if err != nil {
			t.Fatal(err)
		}
		done, r := manualResponse(t, t.Context(), live, back)
		r.InvokeID, r.Reply = 1, UnknownSubscriber{}
		wire, err := r.Marshal()
		if err != nil {
			t.Fatal(err)
		}
		stale := link.Message{From: p.port.Remote(), Data: wire}
		p.deliver(stale)
		live.deliver(stale)
		if got := p.node.Stats(); got != (Stats{Pending: 1, Dialogues: 1, Dropped: 1}) {
			t.Fatal(got)
		}
		sendFrame(t, back, r)
		checkOutcome(t, done, SRISMOutcome{Reply: UnknownSubscriber{}})
		live.Close()
		if p.node.Stats().Dialogues != 0 {
			t.Fatal("leaked generation")
		}
	})
}

// Simulate loss of exactly one write without relying on queue scheduling.
type failWrite struct {
	link.Sender
	remaining int
}

func (s *failWrite) Send(wire []byte) error {
	s.remaining--
	if s.remaining == 0 {
		return ErrTransport
	}
	return s.Sender.Send(wire)
}

func TestContinueWriteFailure(t *testing.T) {
	for _, at := range []int{1, 2} {
		synctest.Test(t, func(t *testing.T) {
			p, q := memoryPeers(t)
			q.node.mu.Lock()
			q.port = &failWrite{Sender: q.port, remaining: at}
			q.node.mu.Unlock()
			done, err := p.SubmitSRISM(t.Context(), syntheticQuery)
			if err != nil {
				t.Fatal(err)
			}
			in, err := q.node.Receive(t.Context())
			if err != nil {
				t.Fatal(err)
			}
			err = in.(*SRISMInbound).RespondInContinue(t.Context(), UnknownSubscriber{})
			if err != ErrTransport || in.Err() != ErrTransport || in.Ignore() != ErrTransport || q.node.Stats().Inbound != 0 {
				t.Fatalf("write %d: %v, %v", at, err, in.Err())
			}
			synctest.Wait()
			if at == 2 {
				checkOutcome(t, done, SRISMOutcome{Reply: UnknownSubscriber{}})
				if got := p.node.Stats(); got != (Stats{Dialogues: 1}) {
					t.Fatal(got)
				}
			}
			time.Sleep(time.Second)
			synctest.Wait()
			if at == 1 {
				checkOutcome(t, done, SRISMOutcome{Err: ErrTimeout})
			}
			if p.node.Stats() != (Stats{}) {
				t.Fatal(p.node.Stats())
			}
		})
	}
}

func TestResponderEarlyEnd(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		p, q := memoryPeers(t)
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		done, err := p.SubmitSRISM(ctx, syntheticQuery)
		if err != nil {
			t.Fatal(err)
		}
		raw, err := q.node.Receive(ctx)
		if err != nil {
			t.Fatal(err)
		}
		in := raw.(*SRISMInbound)
		if err := in.Continue(ctx); err != nil {
			t.Fatal(err)
		}
		synctest.Wait()
		cancel()
		synctest.Wait()
		checkOutcome(t, done, SRISMOutcome{Err: context.Canceled})
		end := codec.SRISMResponse{Kind: codec.End, DTID: in.localID}
		wrong := end
		wrong.Accept = true
		sendFrame(t, p, wrong)
		if got := q.node.Stats(); got != (Stats{Inbound: 1, Dropped: 1}) {
			t.Fatal(got)
		}
		sendFrame(t, p, end)
		if in.Err() != ErrMissingReply || in.ReturnError(t.Context(), UnknownSubscriber{}) != ErrMissingReply ||
			q.node.Stats().Inbound != 0 || len(q.node.accepted) != 0 {
			t.Fatalf("responder survived End: %v", in.Err())
		}
	})
}

func TestAcceptedResponderDeadline(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		p, q := memoryPeers(t)
		done, err := p.SubmitSRISM(t.Context(), syntheticQuery)
		if err != nil {
			t.Fatal(err)
		}
		raw, err := q.node.Receive(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		in := raw.(*SRISMInbound)
		time.Sleep(500 * time.Millisecond)
		if err := in.Continue(t.Context()); err != nil {
			t.Fatal(err)
		}
		time.Sleep(4500 * time.Millisecond)
		synctest.Wait()
		checkOutcome(t, done, SRISMOutcome{Err: ErrTimeout})
		if in.Err() != ErrTimeout || len(q.node.accepted) != 0 || q.node.Stats().Inbound != 0 {
			t.Fatalf("responder survived deadline: %v", in.Err())
		}
	})
}

func TestPeerOTIDAcrossDirections(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		p, q := memoryPeers(t)
		done, accept := manualResponse(t, t.Context(), p, q)
		begin, err := (codec.SRISMBegin{OTID: accept.OTID, InvokeID: 1, Request: syntheticQuery}).Marshal()
		if err != nil {
			t.Fatal(err)
		}
		sendBegin := func() {
			t.Helper()
			if err := q.port.Send(begin); err != nil {
				t.Fatal(err)
			}
			synctest.Wait()
		}
		sendBegin()
		sendFrame(t, q, accept)
		if got := p.node.Stats(); got != (Stats{Inbound: 1, Pending: 1, Dialogues: 1, Dropped: 1}) {
			t.Fatal(got)
		}
		in, err := p.node.Receive(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		if err := in.Ignore(); err != nil {
			t.Fatal(err)
		}
		sendFrame(t, q, accept)
		sendBegin()
		if got := p.node.Stats(); got != (Stats{Pending: 1, Dialogues: 1, Dropped: 2}) {
			t.Fatal(got)
		}
		if got := p.DiscardStats(); got != (DiscardStats{Generation: p.TransportStats().Generation, DuplicateBegin: 1, Other: 1}) {
			t.Fatal("collision direction lost", got)
		}
		sendFrame(t, q, codec.SRISMResponse{Kind: codec.End, DTID: accept.DTID, InvokeID: 1, Reply: UnknownSubscriber{}})
		checkOutcome(t, done, SRISMOutcome{Reply: UnknownSubscriber{}})
	})
}

func TestCloseWaitsForRetiringReaders(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		p, _ := memoryPeers(t)
		// Hold a reader past removal from the peer map.
		release := make(chan struct{})
		p.conn.workers.Go(func() { <-release })
		go p.Close()
		<-p.conn.done
		synctest.Wait()
		closed := make(chan struct{})
		go func() {
			p.node.Close()
			close(closed)
		}()
		synctest.Wait()
		select {
		case <-closed:
			t.Error("node returned before the retiring connection joined")
		default:
		}
		close(release)
		<-closed
	})
}
