// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Socket-free IPSP policy, state transitions, cancellation, admission and shutdown budgets.
// SPDX-AI-Date: 2026-12-19

//go:build linux && mapkit_sctp

package mapkit

import (
	"context"
	"testing"
	"testing/synctest"
	"time"

	m3ua "github.com/gomaja/go-m3ua"
	"github.com/gomaja/go-m3ua/messages/params"
)

func TestSIGTRANAssociationPolicy(t *testing.T) {
	for up, u := range map[Initiator]m3ua.ASPProcedureMode{InitiateLocally: m3ua.ASPProcedureAutomatic, InitiateRemotely: m3ua.ASPProcedureExplicit} {
		for active, v := range map[Initiator]m3ua.ASPProcedureMode{InitiateLocally: m3ua.ASPProcedureAutomatic, InitiateRemotely: m3ua.ASPProcedureExplicit} {
			d := nativeEndpoint{cfg: SIGTRANConfig{Role: sigtranIPSP}, evidence: &linkEvidence{policy: ipspPolicy{up: up, active: active}}}
			d.key = sigtranKey(loopbackConfig().Route.Scope)
			c := d.associationConfig()
			if c.IPSP == nil || c.IPSP.ExchangeModel != m3ua.IPSPExchangeSingle || c.PeerSGP != nil ||
				c.ASPProcedures == nil || *c.ASPProcedures != (m3ua.ASPProcedurePolicy{ASPUp: u, ASPActive: v, ASPInactive: m3ua.ASPProcedureAutomatic, ASPDown: m3ua.ASPProcedureAutomatic}) ||
				len(c.ApplicationServers) != 1 || c.ApplicationServers[0].ASKey != d.key || c.ApplicationServers[0].TrafficMode != params.TrafficModeLoadshare ||
				c.Subscribe == nil || d.report(true) != ErrConfig || d.report(false) != ErrConfig {
				t.Fatal(c)
			}
		}
	}
}

func TestSIGTRANAssociationStateEdges(t *testing.T) {
	states := make(chan m3ua.State, 4)
	e := &linkEvidence{}
	d := nativeEndpoint{states: states, evidence: e}
	states <- m3ua.StateASPInactive
	states <- m3ua.StateASPActive
	if d.lostActivation() || !e.eligible() {
		t.Fatal("startup treated as loss")
	}
	states <- m3ua.StateASPInactive
	states <- m3ua.StateASPActive
	if !d.lostActivation() || e.usable(SIGTRANUnblocked, nil) || SIGTRANBlock(e.failure.Load()) != SIGTRANBlockedAS {
		t.Fatal("revived AS")
	}
}

type shutdownEndpoint struct {
	*controlledEndpoint
	called chan struct{}
}

func (d *shutdownEndpoint) shutdown(ctx context.Context) {
	close(d.called)
	<-ctx.Done()
}

func TestSIGTRANAssociationLifecycle(t *testing.T) {
	for _, tc := range []string{"accept", "activation", "loss", "shortBudget", "close"} {
		t.Run(tc, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				ctx, cancel := context.WithCancel(t.Context())
				defer cancel()
				n, c := transportNode(t), ipspConfig()
				if tc == "shortBudget" {
					c.SetupTimeout = 200 * time.Millisecond
				}
				d := &shutdownEndpoint{controlled(SIGTRANBlockedAS), make(chan struct{})}
				d.holdConnect = tc == "accept"
				a, err := openAssociation(ctx, n, c, func(_ context.Context, cfg SIGTRANConfig, e *linkEvidence) (endpointDriver, error) {
					if cfg.Role != sigtranIPSP || e.policy != (ipspPolicy{up: InitiateLocally, active: InitiateLocally}) {
						t.Error("lost policy")
					}
					if !d.holdConnect {
						e.streams.Store(&streamCounts{3, 5})
					}
					return d, nil
				})
				if err != nil {
					t.Fatal(err)
				}
				if l, err := OpenSIGTRAN(ctx, n, endpointConfig()); l != nil || err != ErrConfig {
					t.Fatal("alias unreserved", err)
				}
				c.Bindings[0] = BindingConfig{ID: "changed"}
				synctest.Wait()
				if p, err := a.Peer("changed"); p != nil || err != ErrConfig {
					t.Fatal("binding mutated", err)
				}
				if p, err := a.Peer("remote"); p != nil || err != ErrNotReady {
					t.Fatal("early admission", err)
				}
				if tc == "accept" {
					cancel()
					<-a.Done()
					if a.Err() != context.Canceled || a.Status().Instance != 0 || len(n.reservations) != 0 {
						t.Fatal(a.Err(), a.Status())
					}
					return
				}
				s := a.Status()
				if !s.SCTPEstablished || s.ASActive || s.BlockedBy != SIGTRANBlockedAS || s.DataReady || s.Ready || s.InboundStreams != 3 || s.OutboundStreams != 5 {
					t.Fatal(s)
				}
				if tc == "activation" {
					<-a.Done()
					if a.Err() != ErrTimeout || a.Status().BlockedBy != SIGTRANBlockedAS || a.Status().Instance != 0 {
						t.Fatal(a.Err(), a.Status())
					}
					return
				}
				d.block.Store(uint32(SIGTRANUnblocked))
				if err = a.WaitReady(ctx); err != nil {
					t.Fatal(err)
				}
				p, err := a.Peer("remote")
				if err != nil || !a.Status().RouteEligible || !a.Status().DataReady || len(d.reports) != 0 {
					t.Fatal(a.Status(), err)
				}
				instance := a.Status().Instance
				if tc == "loss" {
					d.block.Store(uint32(SIGTRANBlockedAS))
					<-a.Done()
					if a.Err() != ErrTransport || a.Status().BlockedBy != SIGTRANBlockedAS || len(d.reports) != 0 {
						t.Fatal(a.Status(), a.Err())
					}
					select {
					case <-d.called:
						t.Fatal("tried graceful shutdown on failure")
					default:
					}
				} else {
					start := time.Now()
					a.Close()
					select {
					case <-d.called:
					default:
						t.Fatal("missing orderly shutdown")
					}
					if time.Since(start) != min(c.SetupTimeout, time.Second) || a.Err() != nil {
						t.Fatal(time.Since(start), a.Err())
					}
				}
				requireRetired(t, n, a.link, p)
				s = a.Status()
				if s.Instance == 0 || s.Instance != instance || s.InboundStreams != 0 || s.OutboundStreams != 0 || s.Ready || s.DataReady || s.RouteEligible {
					t.Fatal(s)
				}
			})
		})
	}
}
