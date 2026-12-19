// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Two-process public IPSP matrix, exact call identities, loss and same-port recovery.
// SPDX-AI-Date: 2026-12-18

//go:build linux && mapkit_sctp

package mapkit_test

import (
	"context"
	"net/netip"
	"strings"
	"testing"
	"time"

	"github.com/skill215/mapkit"
)

// Each child owns one endpoint. Only the port, barriers and observations
// cross the filesystem. G and H both originate success and typed failure.
func TestSIGTRANLoopbackIPSPProcesses(t *testing.T) {
	for _, tc := range []struct {
		dialer, up, active string
		rc                 uint32
		na                 int // -1 omits Network Appearance.
	}{
		{"G", "H", "H", 0, -1}, {"G", "G", "G", 1, 0},
		{"G", "H", "G", 0, 7}, {"G", "G", "H", 1, -1},
		{"H", "G", "G", 0, 0}, {"H", "H", "H", 1, 7},
		{"H", "G", "H", 0, -1}, {"H", "H", "G", 1, 0},
	} {
		dialer, up, active := tc.dialer, tc.up, tc.active
		t.Run("dial"+dialer+"_up"+up+"_active"+active, func(t *testing.T) {
			plan := orientationPlan(t, false)
			for _, c := range plan.matrix {
				c.from = "H"
				plan.matrix = append(plan.matrix, c)
			}
			plan.loss = plan.matrix[:1]
			plan.recovery = plan.matrix[2:3]
			reports := runProcesses(t, []string{"G", "H"}, func(ctx context.Context, id, dir string) {
				n := node(t, mapkit.Config{ID: id, RequestTimeout: 15 * time.Second, InboundTimeout: 15 * time.Second})
				e := processSide{t: t, ctx: ctx, id: id, dir: dir, dialer: dialer, node: n}
				before := processSockets(t)
				cfg := singleConfig()
				b := &cfg.Bindings[0]
				b.LocalService, b.RemotePeer = id, "H"
				if id == "H" {
					b.RemotePeer = "G"
					b.Inbound, b.Outbound = b.Outbound, b.Inbound
				}
				b.ID = b.RemotePeer
				b.Inbound.Scope.RoutingContext = mapkit.Some(tc.rc)
				if tc.na >= 0 {
					b.Inbound.Scope.NetworkAppearance = mapkit.Some(uint32(tc.na))
				}
				b.Outbound.Scope = b.Inbound.Scope
				initiator := func(sender string) mapkit.Initiator {
					if id == sender {
						return mapkit.InitiateLocally
					}
					return mapkit.InitiateRemotely
				}
				cfg.Up, cfg.Active = initiator(up), initiator(active)
				a := e.openIPSP("matrix", &cfg)
				for _, c := range plan.matrix {
					e.begin("matrix", c).finish(t, ctx, nil)
					e.barrier("done." + strings.ReplaceAll(c.name(), "/", "."))
				}
				e.checkIPSP(a)
				held := e.begin("loss", plan.loss[0])
				e.barrier("held")
				// G closes while H still holds the Begin. H observes remote loss.
				if id == "G" {
					e.peer.Close()
					if a.Err() != nil {
						t.Fatal(a.Err())
					}
				} else {
					select {
					case <-a.Done():
					case <-ctx.Done():
						t.Fatal(ctx.Err())
					}
					if a.Err() != mapkit.ErrTransport {
						t.Fatal(a.Err(), a.Status())
					}
				}
				a.Close()
				held.finish(t, ctx, mapkit.ErrTransport)
				e.closedIPSP(a, b.ID)
				e.barrier("joined")
				fresh := e.openIPSP("recovery", &cfg)
				e.begin("recovery", plan.recovery[0]).finish(t, ctx, nil)
				e.checkIPSP(fresh)
				e.barrier("recovered")
				fresh.Close()
				e.closedIPSP(fresh, b.ID)
				n.Close()
				if after := processSockets(t); after != before {
					t.Fatal("socket count", before, after)
				}
				publishRecords(t, dir, id, e.records)
			})
			if reports != nil {
				if err := plan.check(reports["G"], reports["H"]); err != nil {
					t.Fatal(err)
				}
				t.Logf("matched %d calls, including loss and recovery", len(reports["G"]))
			}
		})
	}
}

func (e *processSide) openIPSP(stage string, c *mapkit.AssociationConfig) *mapkit.Association {
	t, ctx := e.t, e.ctx
	if e.id == e.dialer {
		c.Mode = mapkit.SIGTRANDial
		c.Remote = netip.MustParseAddrPort(endpointFile(t, ctx, e.dir, stage+".listen"))
		if c.Remote.Addr() != c.Local.Addr() {
			t.Fatal(c.Remote)
		}
	}
	a, err := mapkit.OpenAssociation(ctx, e.node, *c)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(a.Close)
	id := c.Bindings[0].ID
	if c.Mode == mapkit.SIGTRANListen {
		for {
			if addr, ok := a.LocalAddr(); ok {
				if c.Local.Port() != 0 && c.Local != addr {
					t.Fatal("port changed", addr)
				}
				c.Local = addr
				if p, err := a.Peer(id); p != nil || err != mapkit.ErrNotReady {
					t.Fatal(p, err)
				}
				endpointPublish(t, e.dir, stage+".listen", addr.String())
				break
			}
			select {
			case <-a.Done():
				t.Fatal(a.Err(), a.Status())
			case <-time.After(5 * time.Millisecond):
			}
		}
	}
	if err := a.WaitReady(ctx); err != nil {
		t.Fatal(err, a.Status())
	}
	p, err := a.Peer(id)
	if err != nil || p.ID() != id || p.TransportStats().Generation <= e.generation {
		t.Fatal(err, a.Status())
	}
	if old := e.peer; old != nil {
		if call, err := old.StartSRISM(ctx, query); call != nil || err != mapkit.ErrClosed {
			t.Fatal("stale peer", err)
		}
	}
	if a.Withdraw(ctx) != mapkit.ErrConfig {
		t.Fatal("IPSP sent DUNA")
	}
	e.peer, e.generation = p, p.TransportStats().Generation
	e.checkIPSP(a)
	e.barrier(stage + ".up")
	return a
}

func (e *processSide) checkIPSP(a *mapkit.Association) {
	s := a.Status()
	if !s.Ready || s.Retired || !s.SCTPEstablished || !s.ASActive || !s.DataReady || !s.RouteEligible ||
		s.BlockedBy != mapkit.SIGTRANUnblocked || s.InboundStreams < 2 || s.OutboundStreams < 2 || s.Instance != e.generation ||
		s.Profile != mapkit.AssociationIPSPSingle || s.Notices != 0 || s.RejectedRoutes != 0 ||
		e.node.Stats() != (mapkit.Stats{}) || e.peer.IngressStats() != (mapkit.IngressStats{Generation: e.generation}) ||
		e.peer.DiscardStats() != (mapkit.DiscardStats{Generation: e.generation}) {
		e.t.Fatal(s, e.node.Stats(), e.peer.IngressStats(), e.peer.DiscardStats())
	}
}

func (e *processSide) closedIPSP(a *mapkit.Association, id string) {
	a.Close()
	select {
	case <-a.Done():
	default:
		e.t.Fatal("close did not join")
	}
	s := a.Status()
	want := mapkit.AssociationStatus{Instance: e.generation, Profile: mapkit.AssociationIPSPSingle, Retired: true, BlockedBy: s.BlockedBy}
	if p, err := a.Peer(id); p != nil || err == nil || s != want || s.BlockedBy == mapkit.SIGTRANUnblocked || !e.peer.TransportStats().Retired || e.node.Stats() != (mapkit.Stats{}) {
		e.t.Fatal(s, err, e.node.Stats())
	}
}
