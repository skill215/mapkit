// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Opt-in socket tests of UDT and UDTS isolation, live M3UA loss and shutdown.
// SPDX-AI-Date: 2026-12-19

//go:build linux && mapkit_sctp

package mapkit

import (
	"context"
	"net/netip"
	"sync"
	"testing"
	"time"

	m3ua "github.com/gomaja/go-m3ua"

	"github.com/skill215/mapkit/sigtran"
)

// Use a bare ASP for ASP Inactive. Its own monitor must not close SCTP
// before the SGP can observe the loss of AS eligibility.
func TestSIGTRANLoopbackRouteLoss(t *testing.T) {
	requireLoopback(t)
	for _, mode := range []string{"route", "DUNA", "AS", "close"} {
		t.Run(mode, func(t *testing.T) {
			before := socketCount(t)
			defer func() {
				if after := socketCount(t); after != before {
					t.Fatal("socket count", before, after)
				}
			}()
			ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
			defer cancel()
			server, client := transportNode(t), transportNode(t)
			cfg := listeningConfig()
			h, err := OpenSIGTRAN(ctx, server, cfg)
			if err != nil {
				t.Fatal(err)
			}
			defer h.Close()
			dial := endpointConfig()
			dial.Remote = boundEndpoint(t, ctx, h)
			dial.Outbound, dial.Inbound = cfg.Inbound, cfg.Outbound
			dial.SetupTimeout = cfg.SetupTimeout
			if mode == "AS" {
				scopes, err := dial.dataScopes(Optional[uint32]{})
				if err != nil {
					t.Fatal(err)
				}
				driver, err := newNativeEndpoint(ctx, dial, &linkEvidence{routes: &bindingTable{scopes: scopes}})
				if err != nil {
					t.Fatal(err)
				}
				defer driver.Close()
				asp := driver.(*nativeEndpoint)
				if _, err = asp.connect(func(netip.AddrPort) {}); err != nil {
					t.Fatal(err)
				}
				p := readyPeer(t, ctx, h)
				call := startFaultCall(t, p, syntheticQuery, true)
				if _, err = asp.assoc.ReadData(ctx); err != nil {
					t.Fatal(err)
				}
				// The SGP may retire before the acknowledgement arrives.
				ack := asp.assoc.ASPInactive(ctx, asp.key)
				requireRetired(t, server, h, p)
				checkOutcome(t, call.Done(), SRISMOutcome{Err: ErrTransport})
				if h.Err() != ErrTransport || h.Status().BlockedBy != SIGTRANBlockedAS {
					t.Fatal(h.Status(), h.Err(), ack)
				}
				return
			}
			g, err := OpenSIGTRAN(ctx, client, dial)
			if err != nil {
				t.Fatal(err)
			}
			defer g.Close()
			hp, p := readyPeer(t, ctx, h), readyPeer(t, ctx, g)
			server.mu.Lock()
			sgp := h.driver.(*nativeEndpoint)
			server.mu.Unlock()
			max, err := sigtran.MaxPayload(dial.Outbound.Called, dial.Outbound.Calling)
			if err != nil {
				t.Fatal(err)
			}
			q := queryAtLimit(t, max)
			call := startFaultCall(t, p, q, true)
			req, err := server.Receive(ctx)
			if err != nil {
				t.Fatal(err)
			}
			in := req.(*SRISMInbound)
			if in.Request() != q || in.Info().TransactionID != call.Info().TransactionID {
				t.Fatal("wrong Begin")
			}
			switch mode {
			case "route":
				over := startFaultCall(t, p, queryAtLimit(t, max+1), false)
				checkOutcome(t, over.Done(), SRISMOutcome{Err: ErrTransport})
				raw, err := faultAnswer(call).Marshal()
				if err != nil {
					t.Fatal(err)
				}
				wrong := sgp.out.Calling
				wrong.SSN++
				for _, msg := range []sigtran.Message{
					sigtran.UDT{Calling: wrong, Called: sgp.out.Called, Payload: raw},
					sigtran.UDTS{Calling: sgp.out.Calling, Called: sgp.out.Called, Cause: 4, Returned: raw},
				} {
					data, err := msg.Marshal()
					if err != nil {
						t.Fatal(err)
					}
					if n, err := sgp.assoc.WriteDataContext(ctx, sgp.request(data)); err != nil || n != len(data) {
						t.Fatal(n, err)
					}
				}
				for g.Status().RejectedRoutes == 0 || g.Status().Notices == 0 {
					select {
					case <-ctx.Done():
						t.Fatal(ctx.Err(), g.Status())
					case <-time.After(time.Millisecond):
					}
				}
				if s := g.Status(); !s.Ready || s.RejectedRoutes != 1 || s.Notices != 1 || p.TransportStats().Oversized != 1 ||
					client.Stats() != (Stats{Pending: 1, Dialogues: 1, Dropped: 1}) {
					t.Fatal(s, client.Stats())
				}
				if err = in.ReturnError(ctx, UnknownSubscriber{}); err != nil {
					t.Fatal(err)
				}
				if got, ok := <-call.Done(); !ok || got != (SRISMOutcome{Reply: UnknownSubscriber{}}) {
					t.Fatal(got)
				}
				if _, ok := <-call.Done(); ok || client.Stats() != (Stats{Dropped: 1}) {
					t.Fatal(client.Stats())
				}
				requireProcedureDrain(t, server)
				return
			case "DUNA":
				// Send a real scoped report without initiating local Close.
				// Only the remote ASP should initiate retirement.
				if err = sgp.endpoint.ReportDestinationAvailability(destinationReport(sgp.key, sgp.in.DPC, m3ua.DestinationUnavailable)); err != nil {
					t.Fatal(err)
				}
			case "close":
				var wg sync.WaitGroup
				for _, f := range []func(){client.Close, g.Close, p.Close, server.Close, h.Close, hp.Close, cancel} {
					wg.Go(f)
				}
				wg.Wait()
			}
			requireRetired(t, client, g, p)
			requireRetired(t, server, h, hp)
			checkOutcome(t, call.Done(), SRISMOutcome{Err: ErrTransport})
			requireProcedureDecision(t, in, ErrTransport)
			if mode == "DUNA" && (g.Err() != ErrTransport || g.Status().BlockedBy != SIGTRANBlockedDestination) {
				t.Fatal(g.Status(), g.Err())
			}
		})
	}
}
