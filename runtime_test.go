// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Public API tests for overlapping peer identities, owned handles, callbacks, deadlines and link retirement.
// SPDX-AI-Date: 2026-12-16

package mapkit_test

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/skill215/mapkit"
	"github.com/skill215/mapkit/codec"
)

var query = mapkit.SRISMRequest{MSISDN: "99900001234", ServiceCentreAddress: "99900002", Priority: true}
var route = mapkit.SRISMResult{IMSI: "001010000000042", NetworkNodeNumber: "99900003"}

func node(t *testing.T, c mapkit.Config) *mapkit.Node {
	t.Helper()
	n, err := mapkit.NewNode(c)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(n.Close)
	return n
}

func connect(t *testing.T, a, b *mapkit.Node) (*mapkit.Peer, *mapkit.Peer) {
	t.Helper()
	p, q, err := mapkit.ConnectMemory(a, b, 64)
	if err != nil {
		t.Fatal(err)
	}
	return p, q
}

func pair(t *testing.T) (*mapkit.Node, *mapkit.Node, *mapkit.Peer) {
	t.Helper()
	a := node(t, mapkit.Config{ID: "a", RequestTimeout: time.Second})
	b := node(t, mapkit.Config{ID: "b", InboundTimeout: 2 * time.Second})
	p, _ := connect(t, a, b)
	return a, b, p
}

func submit(t *testing.T, p *mapkit.Peer) <-chan mapkit.SRISMOutcome {
	t.Helper()
	done, err := p.SubmitSRISM(t.Context(), query)
	if err != nil {
		t.Fatal(err)
	}
	return done
}

func take(t *testing.T, n *mapkit.Node) *mapkit.SRISMInbound {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	raw, err := n.Receive(ctx)
	if err != nil {
		t.Fatal(err)
	}
	in, ok := raw.(*mapkit.SRISMInbound)
	if !ok || in.Request() != query {
		t.Fatal("wrong request")
	}
	return in
}

func expect(t *testing.T, done <-chan mapkit.SRISMOutcome, reply mapkit.SRISMReply, err error) {
	t.Helper()
	select {
	case out, ok := <-done:
		if !ok || out.Reply != reply || !errors.Is(out.Err, err) {
			t.Fatalf("outcome %+v, want %+v / %v", out, reply, err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("missing completion")
	}
	if _, ok := <-done; ok {
		t.Fatal("duplicate completion")
	}
}

func TestIndependentOrigins(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		hlr := node(t, mapkit.Config{ID: "hlr"})
		a := node(t, mapkit.Config{ID: "first"})
		b := node(t, mapkit.Config{ID: "second"})
		first, _ := connect(t, a, hlr)
		second, _ := connect(t, b, hlr)
		da, db := submit(t, first), submit(t, second)
		ins := map[string]*mapkit.SRISMInbound{}
		for range 2 {
			in := take(t, hlr)
			info := in.Info()
			if info.LocalID != "hlr" || info.TransactionID != "\x00\x00\x00\x01" || info.InvokeID != 1 || info.Generation == 0 {
				t.Fatalf("wrong identity %+v", info)
			}
			ins[info.PeerID] = in
		}
		if len(ins) != 2 {
			t.Fatal("lost an origin")
		}
		if err := ins["second"].Respond(t.Context(), route); err != nil {
			t.Fatal(err)
		}
		if err := ins["first"].ReturnError(t.Context(), mapkit.UnknownSubscriber{}); err != nil {
			t.Fatal(err)
		}
		expect(t, da, mapkit.UnknownSubscriber{}, nil)
		expect(t, db, route, nil)
		for _, n := range []*mapkit.Node{a, b, hlr} {
			if stats := n.Stats(); stats != (mapkit.Stats{}) {
				t.Fatalf("resources %+v", stats)
			}
		}
	})
}

func TestOneDecisionAcrossCopies(t *testing.T) {
	_, n, p := pair(t)
	done := submit(t, p)
	in := take(t, n)
	copyOfHandle := *in
	view := in.Request()
	view.MSISDN = "modified"
	if in.Request() != query {
		t.Fatal("mutable request view")
	}
	if err := in.Respond(t.Context(), mapkit.SRISMResult{}); err != codec.ErrParameter {
		t.Fatalf("invalid reply: %v", err)
	}
	if err := in.ReturnError(t.Context(), nil); err != codec.ErrComponent {
		t.Fatalf("invalid cause: %v", err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if err := in.Respond(ctx, route); err != context.Canceled {
		t.Fatalf("canceled response: %v", err)
	}
	var wg sync.WaitGroup
	outcomes := make(chan error, 16)
	for i := range cap(outcomes) {
		wg.Go(func() {
			if i%2 == 0 {
				outcomes <- in.Respond(t.Context(), route)
			} else {
				outcomes <- copyOfHandle.Respond(t.Context(), route)
			}
		})
	}
	wg.Wait()
	close(outcomes)
	wins := 0
	for err := range outcomes {
		if err == nil {
			wins++
		} else if err != mapkit.ErrDecided {
			t.Fatal(err)
		}
	}
	if wins != 1 || in.Ignore() != mapkit.ErrDecided {
		t.Fatalf("commits %d", wins)
	}
	<-in.Done()
	if err := in.Err(); err != nil {
		t.Fatal(err)
	}
	expect(t, done, route, nil)
}

func TestTimeoutAndLateAnswer(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		a, b, p := pair(t)
		lost := submit(t, p)
		in := take(t, b)
		if err := in.Ignore(); err != nil {
			t.Fatal(err)
		}
		if b.Stats().Inbound != 0 || a.Stats().Pending != 1 {
			t.Fatal("incorrect silence")
		}
		time.Sleep(time.Second)
		expect(t, lost, nil, mapkit.ErrTimeout)
		late := submit(t, p)
		delayed := take(t, b)
		time.Sleep(time.Second)
		expect(t, late, nil, mapkit.ErrTimeout)
		if err := delayed.Respond(t.Context(), route); err != nil {
			t.Fatal(err)
		}
		synctest.Wait()
		if a.Stats().Unmatched != 1 || a.Stats().Pending != 0 {
			t.Fatalf("late reply %+v", a.Stats())
		}
	})
}

func TestCallerCancellation(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		a, b, p := pair(t)
		ctx, cancel := context.WithCancel(t.Context())
		done, err := p.SubmitSRISM(ctx, query)
		if err != nil {
			t.Fatal(err)
		}
		in := take(t, b)
		cancel()
		expect(t, done, nil, context.Canceled)
		if a.Stats().Pending != 0 || b.Stats().Inbound != 1 {
			t.Fatal("wrong cancellation scope")
		}
		if err := in.Ignore(); err != nil {
			t.Fatal(err)
		}
		if _, err := p.SubmitSRISM(ctx, query); err != context.Canceled {
			t.Fatalf("admission after cancel: %v", err)
		}
		if _, err := b.Receive(ctx); err != context.Canceled {
			t.Fatalf("receive after cancel: %v", err)
		}
		ctx, stop := context.WithTimeout(t.Context(), 20*time.Millisecond)
		defer stop()
		if _, err = p.SendRoutingInfoForSM(ctx, query); err != context.DeadlineExceeded {
			t.Fatalf("deadline: %v", err)
		}
		if _, err = p.SendRoutingInfoForSM(t.Context(), mapkit.SRISMRequest{}); err != codec.ErrParameter {
			t.Fatalf("empty: %v", err)
		}
	})
}

func TestInboundCapacityAndExpiry(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		a := node(t, mapkit.Config{ID: "a", MaxPending: 2})
		b := node(t, mapkit.Config{ID: "b", MaxInbound: 1, InboundTimeout: time.Millisecond})
		p, _ := connect(t, a, b)
		first := submit(t, p)
		second := submit(t, p)
		synctest.Wait()
		if s := b.Stats(); s.Inbound != 1 || s.Dropped != 1 {
			t.Fatalf("inbound %+v", s)
		}
		if _, err := p.SubmitSRISM(t.Context(), query); err != mapkit.ErrCapacity {
			t.Fatalf("outbound limit: %v", err)
		}
		time.Sleep(time.Millisecond)
		synctest.Wait()
		if b.Stats().Inbound != 0 {
			t.Fatal("queued request survived expiry")
		}
		p.Close()
		expect(t, first, nil, mapkit.ErrTransport)
		expect(t, second, nil, mapkit.ErrTransport)
		p, _ = connect(t, a, b)
		last := submit(t, p)
		in := take(t, b)
		time.Sleep(time.Millisecond)
		<-in.Done()
		if in.Err() != mapkit.ErrTimeout || in.Respond(t.Context(), route) != mapkit.ErrTimeout {
			t.Fatal("expired handle accepted")
		}
		p.Close()
		expect(t, last, nil, mapkit.ErrTransport)
	})
}

func TestDisconnectAndReconnect(t *testing.T) {
	a, b, p := pair(t)
	first := submit(t, p)
	old := take(t, b)
	p.Close()
	expect(t, first, nil, mapkit.ErrTransport)
	if old.Err() != mapkit.ErrTransport {
		t.Fatal("inbound survived link loss")
	}
	fresh, _ := connect(t, a, b)
	next := submit(t, fresh)
	current := take(t, b)
	if current.Info().Generation == old.Info().Generation {
		t.Fatal("reused generation")
	}
	p.Close()
	if _, err := p.SubmitSRISM(t.Context(), query); err != mapkit.ErrClosed {
		t.Fatalf("old peer: %v", err)
	}
	if err := old.Respond(t.Context(), route); err != mapkit.ErrTransport {
		t.Fatalf("old handle: %v", err)
	}
	if err := current.Respond(t.Context(), route); err != nil {
		t.Fatal(err)
	}
	expect(t, next, route, nil)
	pending := submit(t, fresh)
	handle := take(t, b)
	var wg sync.WaitGroup
	wg.Go(a.Close)
	wg.Go(b.Close)
	wg.Go(fresh.Close)
	wg.Wait()
	expect(t, pending, nil, mapkit.ErrTransport)
	if handle.Err() != mapkit.ErrTransport {
		t.Fatal("stale inbound")
	}
	if _, err := b.Receive(t.Context()); err != mapkit.ErrClosed {
		t.Fatalf("closed receive: %v", err)
	}
	if _, _, err := mapkit.ConnectMemory(a, b, 1); err != mapkit.ErrClosed {
		t.Fatalf("closed node: %v", err)
	}
}

func TestConfiguration(t *testing.T) {
	for _, cfg := range []mapkit.Config{{}, {ID: "a", MaxPending: -1}, {ID: "a", MaxInbound: 65537}, {ID: "a", InboundTimeout: -1}, {ID: "a", RequestTimeout: -1}} {
		if _, err := mapkit.NewNode(cfg); err != mapkit.ErrConfig {
			t.Fatalf("accepted %+v", cfg)
		}
	}
	a, b, p := pair(t)
	if p.ID() != "b" {
		t.Fatal("remote identity")
	}
	for i, peer := range []*mapkit.Node{nil, a, b, node(t, mapkit.Config{ID: "a"})} {
		if _, _, err := mapkit.ConnectMemory(a, peer, 1); err != mapkit.ErrConfig {
			t.Fatalf("invalid peer %d: %v", i, err)
		}
	}
	if err := a.Serve(t.Context(), mapkit.Handlers{}); err != mapkit.ErrConfig {
		t.Fatalf("missing handler: %v", err)
	}
}

func TestHandlerCanQueryAnotherPeer(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		a, b, p := pair(t)
		c := node(t, mapkit.Config{ID: "c"})
		back, _ := connect(t, b, c)
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		exits := make(chan error, 2)
		go func() {
			exits <- c.Serve(ctx, mapkit.Handlers{OnSRISM: func(ctx context.Context, in *mapkit.SRISMInbound) error {
				return in.Respond(ctx, route)
			}})
		}()
		go func() {
			exits <- b.Serve(ctx, mapkit.Handlers{OnSRISM: func(ctx context.Context, in *mapkit.SRISMInbound) error {
				if in.Info().PeerID != "a" || b.Stats().Inbound != 1 {
					return errors.New("wrong origin")
				}
				reply, err := back.SendRoutingInfoForSM(ctx, in.Request())
				if err != nil || reply != route {
					return fmt.Errorf("nested call %v: %v", reply, err)
				}
				return in.Respond(ctx, route)
			}})
		}()
		got, err := p.SendRoutingInfoForSM(ctx, query)
		if err != nil || got != route {
			t.Fatalf("result %v: %v", got, err)
		}
		cancel()
		for range 2 {
			if err := <-exits; err != context.Canceled {
				t.Fatalf("handler stopped: %v", err)
			}
		}
		if a.Stats().Pending != 0 || b.Stats().Inbound != 0 || b.Stats().Pending != 0 {
			t.Fatal("pending work")
		}
	})
}
