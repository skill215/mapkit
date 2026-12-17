// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: In-memory SRI-SM and relay round trips, bounded submission and shared-peer throughput.
// SPDX-AI-Date: 2026-12-17

package mapkit_test

import (
	"context"
	"errors"
	"runtime"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/skill215/mapkit"
)

func benchmarkNode(b *testing.B, id string) *mapkit.Node {
	b.Helper()
	limit := max(64, 2*runtime.GOMAXPROCS(0))
	n, err := mapkit.NewNode(mapkit.Config{ID: id, MaxPending: limit, MaxInbound: limit})
	if err != nil {
		b.Fatal(err)
	}
	b.Cleanup(n.Close)
	return n
}

// Keep setup, worker shutdown and final state checks outside the measurement.
func benchmarkPair(b *testing.B, workers int, h mapkit.Handlers) (*mapkit.Peer, *mapkit.Node) {
	return benchmarkLink(b, benchmarkNode(b, "client"), "server", workers, h)
}

func benchmarkLink(b *testing.B, client *mapkit.Node, id string, workers int, h mapkit.Handlers) (*mapkit.Peer, *mapkit.Node) {
	b.Helper()
	server := benchmarkNode(b, id)
	peer, _, err := mapkit.ConnectMemory(client, server, max(64, 2*runtime.GOMAXPROCS(0)))
	if err != nil {
		b.Fatal(err)
	}
	ctx, cancel := context.WithCancel(b.Context())
	exits := make(chan error, workers)
	for range workers {
		go func() { exits <- server.Serve(ctx, h) }()
	}
	b.Cleanup(func() {
		cancel()
		for range workers {
			if err := <-exits; !errors.Is(err, context.Canceled) {
				b.Errorf("Serve stopped: %v", err)
			}
		}
		if client.Stats() != (mapkit.Stats{}) || server.Stats() != (mapkit.Stats{}) {
			b.Errorf("unexpected state after exchange: client %+v, server %+v", client.Stats(), server.Stats())
		}
	})
	b.ReportAllocs()
	return peer, server
}

func direct(ctx context.Context, in *mapkit.SRISMInbound) error {
	return in.Respond(ctx, route)
}

// Hold server count, link count and concurrency constant. Only the
// ownership of the two outbound peers and the encoded payload vary.
func BenchmarkSRISMPeerContention(b *testing.B) {
	for _, payload := range []string{"Basic", "Correlation"} {
		req := query
		if payload == "Correlation" {
			req.CorrelationID = mapkit.Some(mapkit.CorrelationID{SIPURIB: "sip:" + strings.Repeat("a", 200) + "@example.invalid"})
		}
		for _, layout := range []string{"Shared", "Separate"} {
			b.Run(payload+"/"+layout, func(b *testing.B) {
				left := benchmarkNode(b, "client-a")
				right := left
				if layout == "Separate" {
					right = benchmarkNode(b, "client-b")
				}
				h := mapkit.Handlers{OnSRISM: direct}
				a, _ := benchmarkLink(b, left, "server-a", 2, h)
				c, _ := benchmarkLink(b, right, "server-b", 2, h)
				peers := [...]*mapkit.Peer{a, c}
				var next atomic.Uint64
				ctx := b.Context()
				b.SetParallelism(2)
				b.ResetTimer()
				b.RunParallel(func(pb *testing.PB) {
					p := peers[(next.Add(1)-1)%2]
					for pb.Next() {
						if reply, err := p.SendRoutingInfoForSM(ctx, req); err != nil || reply != route {
							b.Errorf("unexpected %T: %v", reply, err)
							return
						}
					}
				})
				b.StopTimer()
				reportRate(b)
			})
		}
	}
}

// One operation always counts one completed request, including for
// the pipelined and parallel cases.
func BenchmarkSRISMMemory(b *testing.B) {
	for _, tc := range []struct {
		name   string
		handle func(context.Context, *mapkit.SRISMInbound) error
		want   mapkit.SRISMReply
	}{
		{"Direct", direct, route},
		{"ContinueThenEnd", func(ctx context.Context, in *mapkit.SRISMInbound) error {
			if err := in.Continue(ctx); err != nil {
				return err
			}
			return in.Respond(ctx, route)
		}, route},
		{"ReturnError", func(ctx context.Context, in *mapkit.SRISMInbound) error {
			return in.ReturnError(ctx, mapkit.UnknownSubscriber{})
		}, mapkit.UnknownSubscriber{}},
	} {
		b.Run(tc.name, func(b *testing.B) {
			p, _ := benchmarkPair(b, 1, mapkit.Handlers{OnSRISM: tc.handle})
			ctx := b.Context()
			for b.Loop() {
				if reply, err := p.SendRoutingInfoForSM(ctx, query); err != nil || reply != tc.want {
					b.Fatalf("unexpected %T: %v", reply, err)
				}
			}
			reportRate(b)
		})
	}

	b.Run("Receive", func(b *testing.B) {
		p, server := benchmarkPair(b, 0, mapkit.Handlers{})
		ctx := b.Context()
		for b.Loop() {
			done, err := p.SubmitSRISM(ctx, query)
			if err != nil {
				b.Fatal(err)
			}
			raw, err := server.Receive(ctx)
			if err != nil {
				b.Fatal(err)
			}
			if err := raw.(*mapkit.SRISMInbound).Respond(ctx, route); err != nil {
				b.Fatal(err)
			}
			if out := <-done; out.Err != nil || out.Reply != route {
				b.Fatalf("unexpected %T: %v", out.Reply, out.Err)
			}
		}
		reportRate(b)
	})

	b.Run("AsyncWindow16", func(b *testing.B) {
		p, _ := benchmarkPair(b, 1, mapkit.Handlers{OnSRISM: direct})
		ctx := b.Context()
		var slots [16]<-chan mapkit.SRISMOutcome
		// Use b.N so filling and draining the window are both timed.
		b.ResetTimer()
		for sent, received := 0, 0; received < b.N; received++ {
			for sent < b.N && sent-received < len(slots) {
				done, err := p.SubmitSRISM(ctx, query)
				if err != nil {
					b.Fatal(err)
				}
				slots[sent%len(slots)] = done
				sent++
			}
			if out := <-slots[received%len(slots)]; out.Err != nil || out.Reply != route {
				b.Fatalf("unexpected %T: %v", out.Reply, out.Err)
			}
		}
		b.StopTimer()
		reportRate(b)
	})

	b.Run("Parallel", func(b *testing.B) {
		p, _ := benchmarkPair(b, 4, mapkit.Handlers{OnSRISM: direct})
		ctx := b.Context()
		b.ResetTimer()
		b.RunParallel(func(pb *testing.PB) {
			for pb.Next() {
				if reply, err := p.SendRoutingInfoForSM(ctx, query); err != nil || reply != route {
					b.Errorf("unexpected %T: %v", reply, err)
					return
				}
			}
		})
		b.StopTimer()
		reportRate(b)
	})
}

func BenchmarkForwardSMMemory(b *testing.B) {
	mt, mo := relayRequests(b)
	for _, name := range []string{"MT", "MO"} {
		b.Run(name, func(b *testing.B) {
			p, _ := benchmarkPair(b, 1, mapkit.Handlers{
				OnMTForwardSM: func(ctx context.Context, in *mapkit.MTForwardSMInbound) error {
					return in.Respond(ctx, mapkit.ForwardSMResult{})
				},
				OnMOForwardSM: func(ctx context.Context, in *mapkit.MOForwardSMInbound) error {
					return in.Respond(ctx, mapkit.ForwardSMResult{})
				},
			})
			ctx := b.Context()
			for b.Loop() {
				var reply mapkit.ForwardSMReply
				var err error
				if name == "MT" {
					reply, err = p.MTForwardSM(ctx, mt)
				} else {
					reply, err = p.MOForwardSM(ctx, mo)
				}
				if err != nil || reply != (mapkit.ForwardSMResult{}) {
					b.Fatal("relay exchange failed", err)
				}
			}
			reportRate(b)
		})
	}
}

func reportRate(b *testing.B) {
	b.ReportMetric(float64(b.N)/b.Elapsed().Seconds(), "queries/s")
}

func BenchmarkAlertServiceCentreMemory(b *testing.B) {
	p, _ := benchmarkPair(b, 1, mapkit.Handlers{OnAlertServiceCentre: func(ctx context.Context, in *mapkit.AlertServiceCentreInbound) error {
		return in.Respond(ctx)
	}})
	req := alertRequest()
	ctx := b.Context()
	for b.Loop() {
		reply, err := p.AlertServiceCentre(ctx, req)
		if err != nil || reply != (mapkit.AlertServiceCentreResult{}) {
			b.Fatal(reply, err)
		}
	}
	reportRate(b)
}
