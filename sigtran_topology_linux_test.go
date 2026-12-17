// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Public five-node routing, consumer authorization and per-link failure isolation.
// SPDX-AI-Date: 2026-12-17

//go:build linux && mapkit_sctp

package mapkit_test

import (
	"context"
	"net/netip"
	"testing"
	"testing/synctest"
	"time"

	"github.com/skill215/mapkit"
	"github.com/skill215/mapkit/sigtran"
)

var roles = []string{"G", "H", "M", "I", "V"}
var pairs = []string{"GH", "GM", "MI", "VH", "HI"}

// Each association has its own policy even when RC, NA and labels match.
// The return route has independently provisioned point codes and parties.
func dedicatedConfig(id, pair string) mapkit.SIGTRANConfig {
	ssn := map[byte]uint8{'G': 8, 'H': 6, 'M': 8, 'I': 8, 'V': 7}
	title := map[byte]string{'G': "99900005", 'H': "99900006", 'M': "99900003", 'I': "99900008", 'V': "99900007"}
	direction := func(src, dst byte, opc, dpc uint16) sigtran.Route {
		return sigtran.Route{OPC: opc, DPC: dpc, NI: 2, Scope: sigtran.Scope{RoutingContext: mapkit.Some(uint32(1)), NetworkAppearance: mapkit.Some(uint32(0))},
			Calling: sigtran.Address{SSN: ssn[src], PointCode: mapkit.Some(opc)},
			Called:  sigtran.Address{SSN: ssn[dst], RouteOnGT: true, GlobalTitle: mapkit.Some(sigtran.GlobalTitle{Digits: title[dst], NumberingPlan: 1, NatureOfAddress: 4})}}
	}
	local := netip.MustParseAddrPort("127.0.0.1:0")
	cfg := mapkit.SIGTRANConfig{Mode: mapkit.SIGTRANListen, Local: local, Remote: local, Depth: 32, SetupTimeout: 20 * time.Second}
	if id == pair[:1] {
		cfg.Role, cfg.PeerID = mapkit.SIGTRANASP, pair[1:]
		cfg.Outbound, cfg.Inbound = direction(pair[0], pair[1], 11, 22), direction(pair[1], pair[0], 33, 44)
	} else {
		cfg.Role, cfg.PeerID = mapkit.SIGTRANSGP, pair[:1]
		cfg.Outbound, cfg.Inbound = direction(pair[1], pair[0], 33, 44), direction(pair[0], pair[1], 11, 22)
	}
	return cfg
}

// The application issues and checks this synthetic grant. No MAP field
// creates a Peer, changes an SCCP address or confers permission.
type mtGrant struct {
	ref        string
	generation uint64
	expires    time.Time
	allowed    bool
}

func (a mtGrant) resolve(now time.Time, result mapkit.SRISMResult, p *mapkit.Peer) *mapkit.Peer {
	if a.ref != "GM" || !a.allowed || !now.Before(a.expires) || result != route || p.ID() != "M" {
		return nil
	}
	if s := p.TransportStats(); s.Retired || s.Generation != a.generation {
		return nil
	}
	return p
}

func checkDenied(t *testing.T, a mtGrant, result mapkit.SRISMResult, gm, gh *mapkit.Peer) {
	t.Helper()
	now := time.Now()
	for reason, change := range map[string]func(*mtGrant, *mapkit.SRISMResult){
		"unknown":      func(g *mtGrant, _ *mapkit.SRISMResult) { g.ref = "unknown" },
		"expired":      func(g *mtGrant, _ *mapkit.SRISMResult) { g.expires = now },
		"unauthorized": func(g *mtGrant, _ *mapkit.SRISMResult) { g.allowed = false },
		"generation":   func(g *mtGrant, _ *mapkit.SRISMResult) { g.generation++ },
		"MSC":          func(_ *mtGrant, r *mapkit.SRISMResult) { r.NetworkNodeNumber = "99900009" },
		"IMSI":         func(_ *mtGrant, r *mapkit.SRISMResult) { r.IMSI = "001010000000043" },
	} {
		g, r := a, result
		change(&g, &r)
		if g.resolve(now, r, gm) != nil {
			t.Fatal("allowed invalid reference", reason)
		}
	}
	if a.resolve(now, result, gh) != nil {
		t.Fatal("allowed GH for MT")
	}
}

type topologyStep struct {
	stage, pair string
	wireCase
}

func topologyPlan(t *testing.T) []topologyStep {
	ops := make(map[mapkit.Procedure]wireOperation)
	for _, op := range wireOperations(t) {
		ops[op.procedure] = op
	}
	step := func(name, pair, path string, proc mapkit.Procedure) topologyStep {
		return topologyStep{name, pair, wireCase{op: ops[proc], from: pair[:1], path: path}}
	}
	return []topologyStep{
		step("lookup", "GH", directEnd, mapkit.GatewayV3SRISM),
		step("deliver", "GM", directEnd, mapkit.MTRelayV3),
		step("submit", "MI", directEnd, mapkit.MORelayV3),
		step("report", "GH", directEnd, mapkit.GatewayV3ReportSMDeliveryStatus),
		step("ready", "VH", directEnd, mapkit.MWDManagementV3),
		step("alert", "HI", directEnd, mapkit.AlertV2),
		step("heldGH", "GH", acceptEnd, mapkit.GatewayV3SRISM),
		step("heldVH", "VH", acceptEnd, mapkit.MWDManagementV3),
		step("heldGM", "GM", acceptEnd, mapkit.MTRelayV3),
		step("afterLoss", "GH", directEnd, mapkit.GatewayV3SRISM),
	}
}

// Memory runs all roles here. Each Linux process owns only one Node
// and the local halves of its links. Barriers carry no MAP payloads.
type topology struct {
	t       *testing.T
	ctx     context.Context
	nodes   map[string]*mapkit.Node
	sides   map[string]*processSide
	records map[string][]wireRecord
	sync    func(string)
}

func newTopology(t *testing.T, ctx context.Context, ids []string) *topology {
	s := &topology{t: t, ctx: ctx, nodes: make(map[string]*mapkit.Node), sides: make(map[string]*processSide), records: make(map[string][]wireRecord)}
	for _, id := range ids {
		s.nodes[id] = node(t, mapkit.Config{ID: id, MaxPending: 32, MaxInbound: 32, RequestTimeout: 30 * time.Second, InboundTimeout: 30 * time.Second})
	}
	return s
}

func (s *topology) side(pair, id string) *processSide {
	e := &processSide{t: s.t, ctx: s.ctx, id: id, node: s.nodes[id], dialer: pair[:1]}
	key := pair
	if id != e.dialer {
		key = pair[1:] + pair[:1]
	}
	s.sides[key] = e
	return e
}

func (s *topology) dropGM(held []wireExchange, grant mtGrant, lookup mapkit.SRISMResult) {
	t, ctx := s.t, s.ctx
	if h := s.nodes["H"]; h != nil && h.Stats() != (mapkit.Stats{Inbound: 2}) {
		t.Fatal(h.Stats())
	}
	gm := s.sides["GM"]
	if gm != nil {
		if gm.node.Stats() != (mapkit.Stats{Pending: 2, Dialogues: 2}) {
			t.Fatal(gm.node.Stats())
		}
		gm.peer.Close()
	}
	if m := s.sides["MG"]; m != nil && m.link != nil {
		select {
		case <-m.link.Done():
		case <-ctx.Done():
			t.Fatal(ctx.Err())
		}
		if m.link.Err() != mapkit.ErrTransport {
			t.Fatal(m.link.Err())
		}
	}
	for _, x := range held {
		x.finish(t, ctx, mapkit.ErrTransport)
	}
	if gm != nil && (grant.resolve(time.Now(), lookup, gm.peer) != nil || gm.node.Stats() != (mapkit.Stats{Pending: 1, Dialogues: 1})) {
		t.Fatal("GM retirement crossed links", gm.node.Stats())
	}
	s.sync("droppedGM")
}

func (s *topology) run(plan []topologyStep) {
	t, ctx := s.t, s.ctx
	var grant mtGrant
	var lookup mapkit.SRISMResult
	gm, gh := s.sides["GM"], s.sides["GH"]
	if gm != nil {
		grant = mtGrant{"GM", gm.generation, time.Now().Add(time.Minute), true}
	}
	held := make(map[string][]wireExchange)
	s.sync("readyAll")
	for _, step := range plan {
		if step.op.procedure == mapkit.MTRelayV3 && gm != nil && grant.resolve(time.Now(), lookup, gm.peer) != gm.peer {
			t.Fatal("no approved GM route")
		}
		var active []wireExchange
		for _, e := range []*processSide{s.sides[step.pair], s.sides[step.pair[1:]+step.from]} {
			if e == nil {
				continue
			}
			x := e.begin(step.stage, step.wireCase)
			s.records[e.id] = append(s.records[e.id], e.records[len(e.records)-1])
			active = append(active, x)
		}
		// In memory the responder must send before the originator waits.
		for i := len(active) - 1; i >= 0; i-- {
			x := active[i]
			if step.path == acceptEnd {
				x.accept(t, ctx)
				held[step.pair] = append(held[step.pair], x)
			} else if reply := x.finish(t, ctx, nil); step.stage == "lookup" && x.in == nil {
				lookup = reply.(mapkit.SRISMResult)
				checkDenied(t, grant, lookup, gm.peer, gh.peer)
			}
		}
		s.sync(step.stage)
		if step.stage == "heldGM" {
			s.dropGM(held["GM"], grant, lookup)
		}
	}
	for _, pair := range []string{"VH", "GH"} {
		for _, x := range held[pair] {
			x.finish(t, ctx, nil)
		}
		s.sync("end" + pair)
	}
	for direction, e := range s.sides {
		if stats := e.peer.TransportStats(); stats.Generation != e.generation || stats.Retired != (direction == "GM" || direction == "MG") {
			t.Fatal(e.id, stats)
		}
		if e.link != nil {
			e.drain()
		}
	}
	for id, n := range s.nodes {
		if n.Stats() != (mapkit.Stats{}) {
			t.Fatal(id, n.Stats())
		}
	}
	s.sync("drained")
	for _, n := range s.nodes {
		n.Close()
	}
}

func checkTopology(t *testing.T, plan []topologyStep, reports map[string][]wireRecord) {
	t.Helper()
	seen := make(map[string]bool)
	for _, step := range plan {
		from, to := step.from, step.pair[1:]
		a, b := reports[from], reports[to]
		if len(a) == 0 || len(b) == 0 || a[0] != b[0] || a[0].Case != step.stage+"/"+step.name() {
			t.Fatal("unmatched observations", step.stage)
		}
		if err := a[0].checkIdentity(from, seen); err != nil {
			t.Fatal(err)
		}
		reports[from], reports[to] = a[1:], b[1:]
	}
	for id, left := range reports {
		if len(left) != 0 {
			t.Fatal("extra observations", id)
		}
	}
}

func TestSIGTRANDedicatedTopology(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		plan := topologyPlan(t)
		s := newTopology(t, t.Context(), roles)
		s.sync = func(string) { synctest.Wait() }
		for _, pair := range pairs {
			a, b := s.side(pair, pair[:1]), s.side(pair, pair[1:])
			a.peer, b.peer = connect(t, a.node, b.node)
			a.generation, b.generation = a.peer.TransportStats().Generation, b.peer.TransportStats().Generation
		}
		s.run(plan)
		checkTopology(t, plan, s.records)
	})
}

func TestSIGTRANLoopbackDedicatedTopology(t *testing.T) {
	plan := topologyPlan(t)
	reports := runProcesses(t, roles, func(ctx context.Context, id, dir string) {
		before := processSockets(t)
		s := newTopology(t, ctx, []string{id})
		s.sync = func(stage string) {
			endpointPublish(t, dir, stage+"."+id, "ok")
			for _, other := range roles {
				endpointFile(t, ctx, dir, stage+"."+other)
			}
		}
		for _, pair := range pairs {
			if pair[:1] != id && pair[1:] != id {
				continue
			}
			e := s.side(pair, id)
			e.dir = dir
			e.openProfile(pair, dedicatedConfig(id, pair))
		}
		s.run(plan)
		if after := processSockets(t); after != before {
			t.Fatal("socket count", before, after)
		}
		publishRecords(t, dir, id, s.records[id])
	})
	if reports != nil {
		checkTopology(t, plan, reports)
		t.Logf("matched %d processes, %d dedicated links, %d dialogues", len(roles), len(pairs), len(plan))
	}
}
