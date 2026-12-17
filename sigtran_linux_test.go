// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Opt-in kernel SCTP loopback with synthetic routing and bidirectional MAP exchanges.
// SPDX-AI-Date: 2026-12-17

//go:build linux && mapkit_sctp

package mapkit

import (
	"context"
	"errors"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	m3ua "github.com/gomaja/go-m3ua"

	"github.com/skill215/mapkit/codec"
	"github.com/skill215/mapkit/internal/link"
	"github.com/skill215/mapkit/sigtran"
)

func loopbackConfig() SIGTRANLoopbackConfig {
	return SIGTRANLoopbackConfig{Depth: 8, Route: sigtran.Route{
		OPC: 11, DPC: 22, NI: 2,
		Scope: sigtran.Scope{NetworkAppearance: Some(uint32(7)), RoutingContext: Some(uint32(1))},
		Called: sigtran.Address{SSN: 6, RouteOnGT: true, GlobalTitle: Some(sigtran.GlobalTitle{
			Digits: "99900003", NumberingPlan: 1, NatureOfAddress: 4})},
		Calling: sigtran.Address{SSN: 8, PointCode: Some(uint16(11))},
	}}
}

func requireLoopback(t testing.TB) {
	t.Helper()
	if os.Getenv("MAPKIT_SCTP_LOOPBACK") != "1" {
		t.Skip("set MAPKIT_SCTP_LOOPBACK=1 on an isolated Linux kernel to enable SCTP loopback")
	}
	if _, err := os.Stat("/proc/net/sctp/assocs"); err != nil {
		t.Skipf("native Linux SCTP unavailable: %v", err)
	}
}

func loopbackNodes(t testing.TB) (*Node, *Node) {
	t.Helper()
	requireLoopback(t)
	makeNode := func(id string) *Node {
		n, err := NewNode(Config{ID: id})
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(n.Close)
		return n
	}
	return makeNode("local"), makeNode("remote")
}

func loopback(t testing.TB, ctx context.Context, a, b *Node, cfg SIGTRANLoopbackConfig) *SIGTRANLoopback {
	t.Helper()
	l, err := ConnectSIGTRANLoopback(ctx, a, b, cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(l.Close)
	if s := l.Status(); !s.SCTPEstablished || !s.ASActive || !s.DestinationAvailable {
		t.Fatalf("initial status %+v", s)
	}
	return l
}

func exchangeLoopback(t testing.TB, ctx context.Context, p *Peer, remote *Node, accept bool) {
	t.Helper()
	call, err := p.StartSRISM(ctx, syntheticQuery)
	if err != nil {
		t.Fatal(err)
	}
	req, err := remote.Receive(ctx)
	if err != nil {
		t.Fatal(err)
	}
	in := req.(*SRISMInbound)
	if in.Request() != syntheticQuery || in.Info().PeerID != p.node.cfg.ID {
		t.Fatal("unexpected Begin")
	}
	if accept {
		if err = in.Continue(ctx); err != nil {
			t.Fatal(err)
		}
		select {
		case <-call.Accepted():
		case <-ctx.Done():
			t.Fatal(ctx.Err())
		}
	}
	result := SRISMResult{IMSI: "001010000000042", NetworkNodeNumber: "99900003"}
	if err = in.Respond(ctx, result); err != nil {
		t.Fatal(err)
	}
	if got := <-call.Done(); got.Err != nil || got.Reply != result {
		t.Fatal(got)
	}
	if _, ok := <-call.Done(); ok {
		t.Fatal("repeated completion")
	}
}

func TestSIGTRANLoopback(t *testing.T) {
	a, b := loopbackNodes(t)
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	l := loopback(t, ctx, a, b, loopbackConfig())
	asp, sgp := l.Peers()
	for _, accept := range []bool{false, true} {
		exchangeLoopback(t, ctx, asp, b, accept)
		exchangeLoopback(t, ctx, sgp, a, accept)
	}
	l.Close()
	if s := l.Status(); s != (SIGTRANStatus{}) {
		t.Fatal(s)
	}
	if a.Stats() != (Stats{}) || b.Stats() != (Stats{}) {
		t.Fatal(a.Stats(), b.Stats())
	}
}

// BenchmarkSIGTRANLoopback times one outstanding SRI-SM at a time on
// an established association, excluding setup, shutdown and any database.
func BenchmarkSIGTRANLoopback(b *testing.B) {
	for _, tc := range []struct {
		name   string
		accept bool
	}{{"DirectEnd", false}, {"ContinueEnd", true}} {
		b.Run(tc.name, func(b *testing.B) {
			asp, sgp := loopbackNodes(b)
			ctx := b.Context()
			pair := loopback(b, ctx, asp, sgp, loopbackConfig())
			peer, _ := pair.Peers()
			b.ReportAllocs()
			for b.Loop() {
				exchangeLoopback(b, ctx, peer, sgp, tc.accept)
			}
		})
	}
}

func TestSIGTRANLoopbackIngress(t *testing.T) {
	a, b := loopbackNodes(t)
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	cfg := loopbackConfig()
	cfg.Route.Scope = sigtran.Scope{RoutingContext: Some(uint32(0))}
	l := loopback(t, ctx, a, b, cfg)
	asp, _ := l.Peers()
	pending := submitTransport(t, ctx, asp)
	req, err := b.Receive(ctx)
	if err != nil {
		t.Fatal(err)
	}
	// Neither the return nor a mismatched UDT may dispatch a second Begin.
	data, err := (codec.SRISMBegin{OTID: req.Info().TransactionID, InvokeID: req.Info().InvokeID, Request: syntheticQuery}).Marshal()
	if err != nil {
		t.Fatal(err)
	}
	d := &l.pair.sgp
	send := func(m sigtran.Message, wrongLabel bool) {
		t.Helper()
		bytes, err := m.Marshal()
		if err != nil {
			t.Fatal(err)
		}
		r := d.request(bytes)
		if wrongLabel {
			r.ProtocolData.DestinationPointCode++
		}
		if _, err = d.assoc.WriteDataContext(ctx, r); err != nil {
			t.Fatal(err)
		}
	}
	send(sigtran.UDTS{Called: d.out.Called, Calling: d.out.Calling, Cause: 4, Returned: data}, false)
	u := sigtran.UDT{Called: d.out.Called, Calling: d.out.Calling, Payload: data}
	send(u, true)
	u.Called.SSN++
	send(u, false)
	// The subsequent reply on the same stream is an ordering barrier.
	if err = req.(*SRISMInbound).ReturnError(ctx, UnknownSubscriber{}); err != nil {
		t.Fatal(err)
	}
	if out := <-pending; out.Err != nil || out.Reply != (UnknownSubscriber{}) {
		t.Fatal(out)
	}
	if s := a.Stats(); s != (Stats{Dropped: 2}) || l.Status().Notices != 1 {
		t.Fatal(s, l.Status())
	}
	g := asp.TransportStats().Generation
	if asp.IngressStats() != (IngressStats{Generation: g, RouteMismatch: 2}) || asp.DiscardStats() != (DiscardStats{Generation: g}) {
		t.Fatal(asp.IngressStats(), asp.DiscardStats())
	}
}

func TestSIGTRANLoopbackBoundaries(t *testing.T) {
	a, b := loopbackNodes(t)
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	cfg := loopbackConfig()
	cfg.Route.Scope.NetworkAppearance = Some(uint32(0))
	l := loopback(t, ctx, a, b, cfg)
	asp, _ := l.Peers()
	q := syntheticQuery
	q.CorrelationID = Some(CorrelationID{SIPURIB: "sip:" + strings.Repeat("a", 200) + "@example.invalid"})
	if _, err := asp.SendRoutingInfoForSM(ctx, q); err != ErrTransport {
		t.Fatalf("oversize: %v", err)
	}
	if stats := asp.TransportStats(); stats != (TransportStats{Generation: asp.port.Remote().Generation, Oversized: 1}) {
		t.Fatal(stats)
	}
	if a.Stats() != (Stats{}) {
		t.Fatal(a.Stats())
	}
	short, stop := context.WithTimeout(ctx, 300*time.Millisecond)
	defer stop()
	done := submitTransport(t, short, asp)
	req, err := b.Receive(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if req.(*SRISMInbound).Request() != syntheticQuery {
		t.Fatal("oversize submission reached receiver")
	}
	if err = req.Ignore(); err != nil {
		t.Fatal(err)
	}
	if out := <-done; !errors.Is(out.Err, context.DeadlineExceeded) {
		t.Fatal(out)
	}
	exchangeLoopback(t, ctx, asp, b, true)
}

func TestSIGTRANLoopbackInactive(t *testing.T) {
	requireLoopback(t)
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	// Observe the deactivation handshake before attaching any workers.
	// The retirement monitor would correctly close on the first loss
	// of eligibility, possibly before ASP Inactive Ack is delivered.
	p, err := openSIGTRANPair(ctx, loopbackConfig().Route, "local", "remote")
	if err != nil {
		t.Fatal(err)
	}
	defer p.close()
	if err = p.asp.assoc.ASPInactive(ctx, p.key); err != nil {
		t.Fatal(err)
	}
	if s := p.status(); !s.SCTPEstablished || s.ASActive || p.usable() {
		t.Fatalf("inactive status %+v", s)
	}
	for _, d := range []*sigtranDriver{&p.asp, &p.sgp} {
		if err = d.Write(link.Frame{Path: d.path, Data: []byte{1}}); err != ErrTransport {
			t.Fatal(err)
		}
	}
}

func TestSIGTRANLoopbackRetirement(t *testing.T) {
	requireLoopback(t)
	for _, cause := range []string{"DUNA", "inactive", "disconnect", "cancel"} {
		t.Run(cause, func(t *testing.T) {
			a, b := loopbackNodes(t)
			ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
			defer cancel()
			life, stop := context.WithCancel(ctx)
			defer stop()
			l := loopback(t, life, a, b, loopbackConfig())
			old, _ := l.Peers()
			done := submitTransport(t, ctx, old)
			req, err := b.Receive(ctx)
			if err != nil {
				t.Fatal(err)
			}
			select {
			case <-done:
				t.Fatal("local send completed the invoke")
			default:
			}
			switch cause {
			case "DUNA":
				err = l.pair.report(m3ua.DestinationUnavailable)
			case "inactive":
				err = l.pair.sgp.assoc.SetASAvailableForAS(l.pair.key, false)
			case "disconnect":
				err = l.pair.sgp.assoc.Abort()
			case "cancel":
				stop()
			}
			if err != nil {
				t.Fatal(err)
			}
			if out := <-done; out.Err != ErrTransport {
				t.Fatal(out)
			}
			if _, ok := <-done; ok {
				t.Fatal("repeated outcome")
			}
			select {
			case <-req.Done():
			case <-ctx.Done():
				t.Fatal(ctx.Err())
			}
			if req.Err() != ErrTransport {
				t.Fatal(req.Err())
			}
			l.Close()
			if a.Stats() != (Stats{}) || b.Stats() != (Stats{}) {
				t.Fatal(a.Stats(), b.Stats())
			}
			next := loopback(t, ctx, a, b, loopbackConfig())
			peer, _ := next.Peers()
			if old.port.Remote() == peer.port.Remote() {
				t.Fatal("generation reused")
			}
			if _, err = old.SubmitSRISM(ctx, syntheticQuery); err != ErrClosed {
				t.Fatal(err)
			}
			l.Close()
			exchangeLoopback(t, ctx, peer, b, true)
		})
	}
}

func TestSIGTRANLoopbackShutdown(t *testing.T) {
	a, b := loopbackNodes(t)
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	l := loopback(t, ctx, a, b, loopbackConfig())
	asp, sgp := l.Peers()
	if _, err := ConnectSIGTRANLoopback(ctx, a, b, loopbackConfig()); err != ErrConfig {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for _, f := range []func(){a.Close, b.Close, asp.Close, sgp.Close, l.Close, l.Close, cancel, func() { _ = l.Status() }} {
		wg.Go(f)
	}
	wg.Wait()
	for _, ep := range []*m3ua.Endpoint{l.pair.asp.endpoint, l.pair.sgp.endpoint} {
		select {
		case <-ep.Done():
		default:
			t.Fatal("endpoint not closed")
		}
		if len(ep.AssociationStatuses()) != 0 {
			t.Fatal("retained association")
		}
	}
}

func socketCount(t *testing.T) int {
	t.Helper()
	entries, err := os.ReadDir("/proc/self/fd")
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, entry := range entries {
		dest, _ := os.Readlink("/proc/self/fd/" + entry.Name())
		if strings.HasPrefix(dest, "socket:") {
			n++
		}
	}
	return n
}

func TestSIGTRANLoopbackCanceledDial(t *testing.T) {
	requireLoopback(t)
	// Exercise the setup path after Listen but before a connection
	// reaches Accept. Cancellation must also release the listener.
	before := socketCount(t)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	for range 3 {
		if _, err := openSIGTRANPair(ctx, loopbackConfig().Route, "local", "remote"); err != context.Canceled {
			t.Fatal(err)
		}
	}
	if after := socketCount(t); after != before {
		t.Fatalf("socket count changed from %d to %d", before, after)
	}
}
