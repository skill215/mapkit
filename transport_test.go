// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Socket-free transport ownership, backpressure, ordering, failure and shutdown races.
// SPDX-AI-Date: 2026-12-17

package mapkit

import (
	"bytes"
	"context"
	"io"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/skill215/mapkit/codec"
	"github.com/skill215/mapkit/internal/link"
)

var syntheticPath = link.Path{Remote: "remote", Route: "primary", Association: 5, Epoch: 2}

// stalledTransport delivers one frame per read. A nil frame simulates
// EOF. Each write waits for an explicit result or transport closure.
type stalledTransport struct {
	input  chan link.Frame
	writes chan []byte
	ack    chan error
	closed chan struct{}
}

func newStalledTransport() *stalledTransport {
	return &stalledTransport{
		input: make(chan link.Frame), writes: make(chan []byte),
		ack: make(chan error), closed: make(chan struct{}),
	}
}

func (s *stalledTransport) Read() (link.Frame, error) {
	select {
	case frame := <-s.input:
		if frame.Data == nil {
			return link.Frame{}, io.EOF
		}
		return frame, nil
	case <-s.closed:
		return link.Frame{}, io.ErrClosedPipe
	}
}

func (s *stalledTransport) Write(frame link.Frame) error {
	if frame.Path != syntheticPath {
		return ErrConfig
	}
	select {
	case s.writes <- frame.Data:
	case <-s.closed:
		return io.ErrClosedPipe
	}
	select {
	case err := <-s.ack:
		return err
	case <-s.closed:
		return io.ErrClosedPipe
	}
}

func (s *stalledTransport) Close() error {
	close(s.closed) // A second driver close is a test failure.
	return nil
}

func attachStalled(t *testing.T, n *Node, depth int) (*Peer, *stalledTransport) {
	t.Helper()
	s := newStalledTransport()
	p, err := n.attachTransport(syntheticPath, depth, PeerCapabilities{}, s)
	if err != nil {
		t.Fatal(err)
	}
	return p, s
}

func transportNode(t *testing.T) *Node {
	t.Helper()
	n, err := NewNode(Config{ID: "local"})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(n.Close)
	return n
}

func submitTransport(t *testing.T, ctx context.Context, p *Peer) <-chan SRISMOutcome {
	t.Helper()
	done, err := p.SubmitSRISM(ctx, syntheticQuery)
	if err != nil {
		t.Fatal(err)
	}
	return done
}

func (s *stalledTransport) inject(t *testing.T, frame interface{ Marshal() ([]byte, error) }) {
	t.Helper()
	data, err := frame.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	s.input <- link.Frame{Path: syntheticPath, Data: data}
	synctest.Wait()
}

func (s *stalledTransport) begin(t *testing.T) codec.SRISMBegin {
	t.Helper()
	b, err := codec.ParseSRISMBegin(<-s.writes)
	if err != nil || b.Request != syntheticQuery {
		t.Fatal(b, err)
	}
	return b
}

func (s *stalledTransport) request(t *testing.T, n *Node) *SRISMInbound {
	t.Helper()
	s.inject(t, codec.SRISMBegin{OTID: "\x35", InvokeID: 7, Request: syntheticQuery})
	in, err := n.Receive(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	return in.(*SRISMInbound)
}

func TestTransportAdmission(t *testing.T) {
	n := transportNode(t)
	s := newStalledTransport()
	for _, tc := range []struct {
		id    string
		depth int
		t     link.Transport
	}{
		{"remote", 0, s}, {"remote", 65537, s}, {" ", 1, s}, {"local", 1, s}, {"remote", 1, nil},
	} {
		if p, err := n.attachTransport(link.Path{Remote: tc.id, Route: "primary"}, tc.depth, PeerCapabilities{}, tc.t); err != ErrConfig || p != nil {
			t.Fatal(tc.id, tc.depth, err)
		}
	}
	if _, err := n.attachTransport(link.Path{Remote: "remote"}, 1, PeerCapabilities{}, s); err != ErrConfig {
		t.Fatal(err)
	}
	p, d := attachStalled(t, n, 1)
	if _, err := n.attachTransport(syntheticPath, 1, PeerCapabilities{}, s); err != ErrConfig {
		t.Fatal(err)
	}
	b, err := NewNode(Config{ID: "remote"})
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()
	if _, _, err := ConnectMemory(n, b, 1); err != ErrConfig {
		t.Fatal(err)
	}
	n.Close()
	p.Close()
	if p.ID() != "remote" || p.port.(*transportPort).out != nil {
		t.Fatal("retired port lost identity or retained its queue")
	}
	select {
	case <-d.closed:
	default:
		t.Fatal("driver still open after node shutdown")
	}
	if _, err = n.attachTransport(syntheticPath, 1, PeerCapabilities{}, s); err != ErrClosed {
		t.Fatal(err)
	}
	select {
	case <-s.closed:
		t.Fatal("failed attachment took driver ownership")
	default:
	}
}

func TestTransportSendCopies(t *testing.T) {
	p := &transportPort{out: make(chan []byte, 1)}
	b := []byte{1, 2, 3}
	if err := p.Send(b); err != nil {
		t.Fatal(err)
	}
	clear(b)
	if err := p.Send(b); err != link.ErrFull {
		t.Fatal(err)
	}
	if got := <-p.out; !bytes.Equal(got, []byte{1, 2, 3}) {
		t.Fatal(got)
	}
}

func TestTransportBackpressure(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		n := transportNode(t)
		p, s := attachStalled(t, n, 1)
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		first := submitTransport(t, ctx, p)
		s.begin(t) // The driver holds this write until ack.
		queued := submitTransport(t, t.Context(), p)
		overflow := submitTransport(t, t.Context(), p)
		checkOutcome(t, overflow, SRISMOutcome{Err: ErrTransport})
		if stats := p.TransportStats(); stats != (TransportStats{Generation: p.port.Remote().Generation, QueueFull: 1}) {
			t.Fatal(stats)
		}
		if got := n.Stats(); got != (Stats{Pending: 2, Dialogues: 2}) {
			t.Fatal(got)
		}
		cancel()
		synctest.Wait()
		checkOutcome(t, first, SRISMOutcome{Err: context.Canceled})

		// Another peer must still be able to complete a full exchange.
		b, err := NewNode(Config{ID: "other"})
		if err != nil {
			t.Fatal(err)
		}
		defer b.Close()
		q, _, err := ConnectMemory(n, b, 1)
		if err != nil {
			t.Fatal(err)
		}
		done := submitTransport(t, t.Context(), q)
		in, err := b.Receive(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		if err = in.(*SRISMInbound).ReturnError(t.Context(), UnknownSubscriber{}); err != nil {
			t.Fatal(err)
		}
		synctest.Wait()
		checkOutcome(t, done, SRISMOutcome{Reply: UnknownSubscriber{}})
		s.ack <- nil
		next := s.begin(t)
		s.ack <- nil
		synctest.Wait()
		if got := n.Stats(); got != (Stats{Pending: 1, Dialogues: 1}) {
			t.Fatal(got)
		}
		s.inject(t, codec.SRISMResponse{Kind: codec.End, DTID: next.OTID, Accept: true, InvokeID: next.InvokeID, Reply: UnknownSubscriber{}})
		checkOutcome(t, queued, SRISMOutcome{Reply: UnknownSubscriber{}})
		if got := n.Stats(); got != (Stats{}) {
			t.Fatal(got)
		}
	})
}

func TestServeRetiredBeforeDispatch(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		n := transportNode(t)
		p, s := attachStalled(t, n, 1)
		in := s.request(t, n)
		p.Close()
		h := Handlers{OnSRISM: func(context.Context, *SRISMInbound) error {
			t.Fatal("retired handle reached the callback")
			return nil
		}}
		if err := dispatch(t.Context(), h, in); err != nil || in.Err() != ErrTransport {
			t.Fatal(err, in.Err())
		}
		requireProcedureDrain(t, n)
	})
}

func TestServeLocalSubmissionFailure(t *testing.T) {
	for _, automatic := range []bool{false, true} {
		synctest.Test(t, func(t *testing.T) {
			n := transportNode(t)
			p, s := attachStalled(t, n, 1)
			blocked := submitTransport(t, t.Context(), p)
			s.begin(t)
			queued := submitTransport(t, t.Context(), p)
			s.inject(t, codec.SRISMBegin{OTID: "\x35", InvokeID: 7, Request: syntheticQuery})
			h := Handlers{OnReadyForSM: func(context.Context, *ReadyForSMInbound) error { return ErrConfig }}
			if !automatic {
				h.OnSRISM = func(c context.Context, in *SRISMInbound) error {
					if err := in.ReturnError(c, UnknownSubscriber{}); err != ErrTransport {
						t.Fatal(err)
					}
					return nil // Even a discarded local submission error must surface.
				}
			}
			if err := n.Serve(t.Context(), h); err != ErrTransport {
				t.Fatal(err)
			}
			if n.Stats().Inbound != 0 || p.TransportStats().QueueFull != 1 {
				t.Fatal(n.Stats(), p.TransportStats())
			}
			p.Close()
			checkOutcome(t, blocked, SRISMOutcome{Err: ErrTransport})
			checkOutcome(t, queued, SRISMOutcome{Err: ErrTransport})
		})
	}
}

func TestTransportOversizedIsolation(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		n := transportNode(t)
		s := newStalledTransport()
		raw, err := (codec.SRISMBegin{OTID: "\x00\x00\x00\x01", InvokeID: 1, Request: syntheticQuery}).Marshal()
		if err != nil {
			t.Fatal(err)
		}
		generation, err := generations.reserve(1)
		if err != nil {
			t.Fatal(err)
		}
		n.mu.Lock()
		p := n.attachTransportLocked(syntheticPath, 2, PeerCapabilities{}, s, len(raw), generation)
		n.mu.Unlock()
		first := submitTransport(t, t.Context(), p)
		begin := s.begin(t)
		q := syntheticQuery
		q.CorrelationID = Some(CorrelationID{SIPURIB: "sip:user@example.invalid"})
		oversized, err := p.StartSRISM(t.Context(), q)
		if err != nil || oversized.Info().BeginEnqueued {
			t.Fatalf("oversized Begin: %v, %v", oversized, err)
		}
		checkOutcome(t, oversized.Done(), SRISMOutcome{Err: ErrTransport})
		if _, err := p.SendRoutingInfoForSM(t.Context(), q); err != ErrTransport {
			t.Fatal(err)
		}
		if got := p.TransportStats(); got != (TransportStats{Generation: p.port.Remote().Generation, Oversized: 2}) {
			t.Fatal(got)
		}
		s.ack <- nil
		s.inject(t, codec.SRISMResponse{Kind: codec.End, DTID: begin.OTID, Accept: true, InvokeID: 1, Reply: UnknownSubscriber{}})
		checkOutcome(t, first, SRISMOutcome{Reply: UnknownSubscriber{}})
		p.Close()
		fresh, _ := attachStalled(t, n, 1)
		old, current := p.TransportStats(), fresh.TransportStats()
		if !old.Retired || old.Oversized != 2 || current.Generation == old.Generation || current != (TransportStats{Generation: fresh.port.Remote().Generation}) {
			t.Fatal(old, current)
		}
		requireProcedureDrain(t, n)
	})
}

func TestTransportTerminalContinue(t *testing.T) {
	for _, depth := range []int{1, 2} {
		synctest.Test(t, func(t *testing.T) {
			n := transportNode(t)
			p, s := attachStalled(t, n, depth)
			blocked := submitTransport(t, t.Context(), p)
			s.begin(t)
			in := s.request(t, n)
			if info := in.Info(); info.PeerID != p.ID() || info.Generation != p.port.Remote().Generation {
				t.Fatal(info)
			}
			// While the writer is stalled, both frames must fit in
			// the queue for the second submission to succeed.
			var want error
			if depth == 1 {
				want = ErrTransport
			}
			if err := in.RespondInContinue(t.Context(), UnknownSubscriber{}); err != want || in.Err() != want {
				t.Fatal(depth, err, in.Err())
			}
			stats := TransportStats{Generation: in.Info().Generation}
			if depth == 1 {
				stats.QueueFull, stats.Partial = 1, 1
			}
			if got := p.TransportStats(); got != stats {
				t.Fatal(got)
			}
			if got := n.Stats(); got.Inbound != 0 {
				t.Fatal(got)
			}
			s.ack <- nil
			env, err := codec.ParseEnvelope(<-s.writes)
			if err != nil {
				t.Fatal(err)
			}
			r, err := env.SRISMResponse()
			if err != nil || r.Kind != codec.Continue || !r.Accept || r.DTID != "\x35" || r.InvokeID != 7 || r.Reply != (UnknownSubscriber{}) {
				t.Fatal(r, err)
			}
			s.ack <- nil
			if depth == 2 {
				env, err = codec.ParseEnvelope(<-s.writes)
				if err != nil || !env.IsEmptyEnd() || env.DTID() != r.DTID {
					t.Fatal(env, err)
				}
				s.ack <- nil
			}
			synctest.Wait()
			select {
			case <-s.writes:
				t.Fatal("unexpected extra write")
			default:
			}
			p.Close()
			checkOutcome(t, blocked, SRISMOutcome{Err: ErrTransport})
		})
	}
}

func TestTransportWorkerFailure(t *testing.T) {
	for _, failure := range []string{"read", "write", "close"} {
		t.Run(failure, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				n := transportNode(t)
				p, s := attachStalled(t, n, 4)
				// A reply published by Continue must survive loss of End.
				completed := submitTransport(t, t.Context(), p)
				b := s.begin(t)
				s.ack <- nil
				s.inject(t, codec.SRISMResponse{Kind: codec.Continue, DTID: b.OTID,
					OTID: "\x31", Accept: true, InvokeID: b.InvokeID, Reply: UnknownSubscriber{}})
				checkOutcome(t, completed, SRISMOutcome{Reply: UnknownSubscriber{}})

				pending := submitTransport(t, t.Context(), p)
				s.begin(t)
				queued := submitTransport(t, t.Context(), p)
				in := s.request(t, n)
				if err := in.Continue(t.Context()); err != nil {
					t.Fatal(err)
				}
				s.inject(t, codec.SRISMBegin{OTID: "\x36", InvokeID: 3, Request: syntheticQuery})
				if got := n.Stats(); got != (Stats{Pending: 2, Dialogues: 3, Inbound: 2}) {
					t.Fatal(got)
				}

				switch failure {
				case "read":
					s.input <- link.Frame{}
				case "write":
					s.ack <- io.ErrUnexpectedEOF
				case "close":
					p.Close()
				}
				// No explicit Close is needed for driver failures.
				synctest.Wait()
				select {
				case <-s.closed:
				default:
					t.Fatal("failure did not interrupt the other worker")
				}
				checkOutcome(t, pending, SRISMOutcome{Err: ErrTransport})
				checkOutcome(t, queued, SRISMOutcome{Err: ErrTransport})
				if got := p.TransportStats(); got != (TransportStats{Generation: in.Info().Generation, Retired: true, DriverFailed: failure != "close"}) {
					t.Fatal(got)
				}
				if err := in.Ignore(); err != ErrTransport || in.Err() != ErrTransport {
					t.Fatal(err, in.Err())
				}
				if got := n.Stats(); got != (Stats{}) || n.queue.Len() != 0 || len(n.accepted) != 0 || len(n.peers) != 0 {
					t.Fatal("retained work", got)
				}
				if _, err := p.SubmitSRISM(t.Context(), syntheticQuery); err != ErrClosed {
					t.Fatal(err)
				}
				p.Close()
				if p.port.(*transportPort).out != nil {
					t.Fatal("retained outbound queue")
				}
			})
		})
	}
}

func TestTransportBlockedWriterDeadline(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		n := transportNode(t)
		p, s := attachStalled(t, n, 1)
		done := submitTransport(t, t.Context(), p)
		s.begin(t)
		in := s.request(t, n)
		time.Sleep(6 * time.Second)
		synctest.Wait()
		checkOutcome(t, done, SRISMOutcome{Err: ErrTimeout})
		if err := in.Continue(t.Context()); err != ErrTimeout || n.Stats() != (Stats{}) {
			t.Fatal(err, n.Stats())
		}
		n.Close()
	})
}

func TestTransportConcurrentShutdown(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		n := transportNode(t)
		p, s := attachStalled(t, n, 4)
		blocked := submitTransport(t, t.Context(), p)
		s.begin(t)
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		var wg sync.WaitGroup
		start := make(chan struct{})
		race := func(f func()) {
			wg.Go(func() {
				<-start
				f()
			})
		}
		var done <-chan SRISMOutcome
		var err error
		race(func() { done, err = p.SubmitSRISM(ctx, syntheticQuery) })
		race(func() {
			select {
			case s.input <- link.Frame{}:
			case <-s.closed:
			}
		})
		race(func() {
			select {
			case s.ack <- io.ErrClosedPipe:
			case <-s.closed:
			}
		})
		race(p.Close)
		race(p.Close)
		race(n.Close)
		race(cancel)
		close(start)
		wg.Wait()
		checkOutcome(t, blocked, SRISMOutcome{Err: ErrTransport})
		if err == nil {
			outcome, ok := <-done
			if !ok || outcome.Reply != nil || (outcome.Err != ErrTransport && outcome.Err != context.Canceled) {
				t.Fatal(outcome, ok)
			}
			if _, ok := <-done; ok {
				t.Fatal("duplicate outcome")
			}
		} else if done != nil || (err != ErrClosed && err != context.Canceled) {
			t.Fatal(done, err)
		}
		if got := n.Stats(); got != (Stats{}) {
			t.Fatal(got)
		}
	})
}

// lateReader models a read already in progress when Close interrupts
// the driver. The test controls when that read returns its last frame.
type lateReader struct {
	*stalledTransport
	entered chan struct{}
	last    chan []byte
}

func (s *lateReader) Read() (link.Frame, error) {
	close(s.entered)
	<-s.closed
	return link.Frame{Path: syntheticPath, Data: <-s.last}, nil
}

func TestTransportGenerationIsolation(t *testing.T) {
	for _, mode := range []string{"reconnect", "node-close"} {
		t.Run(mode, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				n := transportNode(t)
				d := &lateReader{newStalledTransport(), make(chan struct{}), make(chan []byte, 1)}
				defer close(d.last)
				old, err := n.attachTransport(syntheticPath, 1, PeerCapabilities{}, d)
				if err != nil {
					t.Fatal(err)
				}
				<-d.entered
				retired := make(chan struct{})
				go func() {
					old.Close()
					close(retired)
				}()
				<-d.closed
				synctest.Wait()
				select {
				case <-retired:
					t.Fatal("Close returned with a read outstanding")
				default:
				}
				if mode == "node-close" {
					joined := make(chan struct{})
					go func() {
						n.Close()
						close(joined)
					}()
					synctest.Wait()
					select {
					case <-joined:
						t.Fatal("Node.Close missed a retiring generation")
					default:
					}
					d.last <- nil
					<-retired
					<-joined
					return
				}

				fresh, s := attachStalled(t, n, 1)
				if old.port.Remote().Generation == fresh.port.Remote().Generation {
					t.Fatal("generation reused")
				}
				done := submitTransport(t, t.Context(), fresh)
				b := s.begin(t)
				s.ack <- nil
				// Even a valid answer for the new TID cannot be accepted
				// when returned from the old reader.
				answer := codec.SRISMResponse{Kind: codec.End, DTID: b.OTID, Accept: true, InvokeID: b.InvokeID, Reply: UnknownSubscriber{}}
				raw, err := answer.Marshal()
				if err != nil {
					t.Fatal(err)
				}
				d.last <- raw
				<-retired
				old.Close()
				if got := n.Stats(); got != (Stats{Pending: 1, Dialogues: 1}) {
					t.Fatal(got)
				}
				s.inject(t, answer)
				checkOutcome(t, done, SRISMOutcome{Reply: UnknownSubscriber{}})
				if got := n.Stats(); got != (Stats{}) {
					t.Fatal(got)
				}
			})
		})
	}
}

func TestTransportImmediateEOF(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		n := transportNode(t)
		s := newStalledTransport()
		close(s.input)
		p, err := n.attachTransport(syntheticPath, 1, PeerCapabilities{}, s)
		if err != nil {
			t.Fatal(err)
		}
		synctest.Wait()
		if len(n.peers) != 0 || p.port.(*transportPort).out != nil {
			t.Fatal("early failure leaked the attachment")
		}
	})
}

func TestTransportPathBinding(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		n := transportNode(t)
		p, s := attachStalled(t, n, 1)
		done := submitTransport(t, t.Context(), p)
		b := s.begin(t)
		s.ack <- nil
		answer := codec.SRISMResponse{Kind: codec.End, DTID: b.OTID, Accept: true, InvokeID: b.InvokeID, Reply: UnknownSubscriber{}}
		raw, err := answer.Marshal()
		if err != nil {
			t.Fatal(err)
		}
		begin := codec.SRISMBegin{OTID: "\x42", InvokeID: 7, Request: syntheticQuery}
		request, err := begin.Marshal()
		if err != nil {
			t.Fatal(err)
		}
		other, route, association, epoch := syntheticPath, syntheticPath, syntheticPath, syntheticPath
		other.Remote = "other"
		route.Route = "other"
		association.Association = 0
		epoch.Epoch--
		for _, wrong := range []link.Path{other, route, association, epoch} {
			s.input <- link.Frame{Path: wrong, Data: bytes.Clone(request)}
			s.input <- link.Frame{Path: wrong, Data: bytes.Clone(raw)}
		}
		synctest.Wait()
		if got := n.Stats(); got != (Stats{Pending: 1, Dialogues: 1, Dropped: 8}) {
			t.Fatal(got)
		}
		g := p.TransportStats().Generation
		if p.IngressStats() != (IngressStats{Generation: g, RouteMismatch: 8}) || p.DiscardStats() != (DiscardStats{Generation: g}) {
			t.Fatal(p.IngressStats(), p.DiscardStats())
		}
		s.inject(t, answer)
		checkOutcome(t, done, SRISMOutcome{Reply: UnknownSubscriber{}})
		s.inject(t, begin)
		in, err := n.Receive(t.Context())
		if err != nil || in.Info().TransactionID != begin.OTID {
			t.Fatal(in, err)
		}
		if err = in.Ignore(); err != nil || n.Stats() != (Stats{Dropped: 8}) {
			t.Fatal(err, n.Stats())
		}
	})
}

// BenchmarkTransportLifecycle includes the test driver's channels,
// attachment, both workers, retirement and join on an existing node.
func BenchmarkTransportLifecycle(b *testing.B) {
	n, err := NewNode(Config{ID: "local"})
	if err != nil {
		b.Fatal(err)
	}
	defer n.Close()
	b.ReportAllocs()
	for b.Loop() {
		p, err := n.attachTransport(syntheticPath, 1, PeerCapabilities{}, newStalledTransport())
		if err != nil {
			b.Fatal(err)
		}
		p.Close()
	}
	if len(n.peers) != 0 || n.Stats() != (Stats{}) {
		b.Fatal("retained generation")
	}
}
