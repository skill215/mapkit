// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Linux SIGTRAN bidirectional procedure matrix and link resource checks.
// SPDX-AI-Date: 2026-12-17

//go:build linux && mapkit_sctp

package mapkit

import (
	"context"
	"testing"
	"time"
)

func TestSIGTRANLoopbackMixedLoad(t *testing.T) {
	a, b := loopbackNodes(t)
	rounds := loadRounds(t)
	before := socketCount(t)
	loadSample(t, "before")
	cfg := loopbackConfig()
	cfg.Depth = 32
	for phase := range 2 {
		pair := loopback(t, t.Context(), a, b, cfg)
		asp, sgp := pair.Peers()
		mixedLoad(t, rounds, phase, asp, sgp)
		requireLoopbackReady(t, pair)
		if phase == 0 {
			overlappingProcedures(t, asp, sgp, func() {
				if err := pair.pair.sgp.assoc.Abort(); err != nil {
					t.Fatal(err)
				}
			})
		}
		closeProcedurePair(t, pair, before)
		loadSample(t, "pair closed")
	}
}

func TestSIGTRANLoopbackProcedures(t *testing.T) {
	a, b := loopbackNodes(t)
	before := socketCount(t)
	ctx, cancel := context.WithTimeout(t.Context(), 45*time.Second)
	defer cancel()
	pair := loopback(t, ctx, a, b, loopbackConfig())
	asp, sgp := pair.Peers()
	procedureMatrix(t, asp, sgp, procedureCases(t))
	requireLoopbackReady(t, pair)
	closeProcedurePair(t, pair, before)
}

func TestSIGTRANLoopbackOverlap(t *testing.T) {
	a, b := loopbackNodes(t)
	before := socketCount(t)
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	defer cancel()
	pair := loopback(t, ctx, a, b, loopbackConfig())
	asp, sgp := pair.Peers()
	t.Run("ReverseCompletion", func(t *testing.T) {
		overlappingProcedures(t, asp, sgp, nil)
		requireLoopbackReady(t, pair)
	})
	t.Run("Disconnect", func(t *testing.T) {
		overlappingProcedures(t, asp, sgp, func() {
			if err := pair.pair.sgp.assoc.Abort(); err != nil {
				t.Fatal(err)
			}
		})
	})
	closeProcedurePair(t, pair, before)
}

func TestSIGTRANLoopbackReportLists(t *testing.T) {
	a, b := loopbackNodes(t)
	before := socketCount(t)
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	defer cancel()
	failed, err := NewSMServingNodeList(SMServingNodeAddress{Number: Some(Address{Digits: "99900003"})})
	if err != nil {
		t.Fatal(err)
	}
	registered, err := NewSMServingNodeList(SMServingNodeAddress{
		Diameter: Some(DiameterAddress{Name: "node.example", Realm: "realm.example"}),
	})
	if err != nil {
		t.Fatal(err)
	}
	cfg := loopbackConfig()
	cfg.Capabilities.SMServingNodeLists = true
	pair := loopback(t, ctx, a, b, cfg)
	asp, sgp := pair.Peers()
	procedureMatrix(t, asp, sgp, []procedureCase{deliveryReportCase(failed, registered)})
	requireLoopbackReady(t, pair)
	closeProcedurePair(t, pair, before)

	// A reconnect cannot inherit a capability from the previous pair.
	baseline := loopback(t, ctx, a, b, loopbackConfig())
	asp, sgp = baseline.Peers()
	for _, p := range []*Peer{asp, sgp} {
		if call, err := p.StartReportSMDeliveryStatus(ctx, deliveryReportRequest(failed)); call != nil || err != ErrParameter {
			t.Fatalf("baseline allowed a list: call=%v, err=%v", call != nil, err)
		}
	}
	requireProcedureDrain(t, a, b)
	requireLoopbackReady(t, baseline)
	closeProcedurePair(t, baseline, before)
}

func requireLoopbackReady(t *testing.T, pair *SIGTRANLoopback) {
	t.Helper()
	if s := pair.Status(); !s.SCTPEstablished || !s.ASActive || !s.DestinationAvailable || s.Notices != 0 {
		t.Fatalf("lost readiness or received notice: %+v", s)
	}
}

func closeProcedurePair(t *testing.T, pair *SIGTRANLoopback, before int) {
	t.Helper()
	pair.Close()
	asp, sgp := pair.Peers()
	requireProcedureDrain(t, asp.node, sgp.node)
	for _, peer := range []*Peer{asp, sgp} {
		n := peer.node
		n.mu.Lock()
		peers := len(n.peers)
		n.mu.Unlock()
		if peers != 0 || peer.port.(*transportPort).out != nil {
			t.Fatalf("%s retained peer or outbound queue", n.cfg.ID)
		}
	}
	for _, d := range []*sigtranDriver{&pair.pair.asp, &pair.pair.sgp} {
		if q := d.assoc.DataQueueStats(); q.Queued != 0 || q.Discarded != 0 || q.Congested || q.ScopeTrackingLosses != 0 {
			t.Fatalf("M3UA DATA queue not clean: %+v", q)
		}
		select {
		case <-d.endpoint.Done():
		default:
			t.Fatal("M3UA endpoint still running")
		}
		if len(d.endpoint.AssociationStatuses()) != 0 {
			t.Fatal("M3UA endpoint retained association")
		}
	}
	if after := socketCount(t); after != before {
		t.Fatalf("socket count changed from %d to %d", before, after)
	}
}
