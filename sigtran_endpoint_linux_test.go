// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Opt-in Linux checks for listener interruption, socket authorization and route isolation.
// SPDX-AI-Date: 2026-12-17

//go:build linux && mapkit_sctp

package mapkit

import (
	"context"
	"net/netip"
	"testing"
	"time"
)

func boundEndpoint(t *testing.T, ctx context.Context, l *SIGTRANLink) netip.AddrPort {
	t.Helper()
	for {
		if addr, ok := l.LocalAddr(); ok {
			return addr
		}
		select {
		case <-ctx.Done():
			t.Fatal(ctx.Err())
		case <-l.Done():
			t.Fatal(l.Status(), l.Err())
		case <-time.After(5 * time.Millisecond):
		}
	}
}

func listeningConfig() SIGTRANConfig {
	cfg := endpointConfig()
	cfg.Mode, cfg.Role, cfg.Remote = SIGTRANListen, SIGTRANSGP, cfg.Local
	cfg.SetupTimeout = 10 * time.Second
	return cfg
}

func TestSIGTRANLoopbackEndpointRebind(t *testing.T) {
	requireLoopback(t)
	cfg := listeningConfig()
	for _, stop := range []string{"cancel", "node", "timeout", "close"} {
		t.Run(stop, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
			defer cancel()
			n := transportNode(t)
			c := cfg
			if stop == "timeout" {
				c.SetupTimeout = time.Second
			}
			l, err := OpenSIGTRAN(ctx, n, c)
			if err != nil {
				t.Fatal(err)
			}
			defer l.Close()
			cfg.Local = boundEndpoint(t, ctx, l)
			if cfg.Local.Port() == 0 || (c.Local.Port() != 0 && cfg.Local != c.Local) {
				t.Fatal(cfg.Local)
			}
			var cause error
			switch stop {
			case "cancel":
				cancel()
				cause = context.Canceled
			case "node":
				n.Close()
			case "timeout":
				cause = ErrTimeout
			case "close":
				l.Close()
			}
			select {
			case <-l.Done():
			case <-time.After(5 * time.Second):
				t.Fatal("listener did not exit")
			}
			if addr, ok := l.LocalAddr(); !ok || addr != cfg.Local || l.Err() != cause || l.Status().Generation != 0 {
				t.Fatal(addr, l.Status(), l.Err())
			}
		})
	}
}

func TestSIGTRANLoopbackEndpointAuthorization(t *testing.T) {
	for _, wrong := range []string{"source", "destination", "SCCP"} {
		t.Run(wrong, func(t *testing.T) {
			requireLoopback(t)
			ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
			defer cancel()
			server, client := transportNode(t), transportNode(t)
			c := listeningConfig()
			if wrong == "source" {
				c.Remote = netip.MustParseAddrPort("127.0.0.2:0")
			}
			h, err := OpenSIGTRAN(ctx, server, c)
			if err != nil {
				t.Fatal(err)
			}
			defer h.Close()
			d := endpointConfig()
			d.Remote = boundEndpoint(t, ctx, h)
			d.Outbound, d.Inbound = c.Inbound, c.Outbound
			d.SetupTimeout = 10 * time.Second
			switch wrong {
			case "destination":
				d.Outbound.DPC++
			case "SCCP":
				d.Outbound.Called.SSN++
			}
			g, err := OpenSIGTRAN(ctx, client, d)
			if err != nil {
				t.Fatal(err)
			}
			defer g.Close()
			if wrong == "source" {
				if err := h.WaitReady(ctx); err != ErrTransport || h.Status().Generation != 0 {
					t.Fatal(err, h.Status())
				}
				return
			}
			if err := h.WaitReady(ctx); err != nil {
				t.Fatal(err, h.Status())
			}
			if wrong == "destination" {
				wait, end := context.WithTimeout(ctx, time.Second)
				defer end()
				if err := g.WaitReady(wait); err != context.DeadlineExceeded || g.Status().BlockedBy != SIGTRANBlockedDestination ||
					g.Status().Generation != 0 || !h.Status().Ready {
					t.Fatal(err, g.Status(), h.Status())
				}
				return
			}
			if err := g.WaitReady(ctx); err != nil {
				t.Fatal(err, g.Status())
			}
			p, err := g.Peer()
			if err != nil {
				t.Fatal(err)
			}
			call, err := p.StartSRISM(ctx, syntheticQuery)
			if err != nil || !call.Info().BeginEnqueued {
				t.Fatal(err)
			}
			for h.Status().RejectedRoutes == 0 {
				select {
				case <-ctx.Done():
					t.Fatal(ctx.Err(), h.Status())
				case <-time.After(5 * time.Millisecond):
				}
			}
			if server.Stats() != (Stats{Dropped: 1}) || !h.Status().Ready || h.Status().RejectedRoutes != 1 {
				t.Fatal(server.Stats(), h.Status())
			}
			g.Close()
			if out, ok := <-call.Done(); !ok || out.Err != ErrTransport {
				t.Fatal(out)
			}
			if _, ok := <-call.Done(); ok || client.Stats() != (Stats{}) {
				t.Fatal(client.Stats())
			}
		})
	}
}
