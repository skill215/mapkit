// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Public multi-binding traffic, per-service pressure, shared loss and dedicated controls across two processes.
// SPDX-AI-Date: 2026-12-18

//go:build linux && mapkit_sctp

package mapkit_test

import (
	"context"
	"fmt"
	"net/netip"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/skill215/mapkit"
	"github.com/skill215/mapkit/sigtran"
)

func serviceAddress(digits string, ssn uint8) sigtran.Address {
	return sigtran.Address{RouteOnGT: true, SSN: ssn, GlobalTitle: mapkit.Some(sigtran.GlobalTitle{Digits: digits, NumberingPlan: 1, NatureOfAddress: 4})}
}

// G is the SMSC. H presents two HLR titles (same SSN) and an MSC.
// The second HLR's return calling title is translated independently.
func services(id string, ipsp bool) mapkit.AssociationConfig {
	c := singleConfig()
	c.Bindings = nil
	c.Up, c.Active = mapkit.InitiateLocally, mapkit.InitiateLocally
	if id == "G" {
		c.Mode = mapkit.SIGTRANDial
		c.Up, c.Active = mapkit.InitiateRemotely, mapkit.InitiateRemotely
	}
	if !ipsp {
		c.Up, c.Active = 0, 0
		c.Profile = mapkit.AssociationSGP
		if id == "G" {
			c.Profile = mapkit.AssociationASP
		}
	}
	scope := sigtran.Scope{RoutingContext: mapkit.Some(uint32(1)), NetworkAppearance: mapkit.Some(uint32(0))}
	smsc := serviceAddress("99900001", 8)
	for _, service := range []struct {
		id, called, reply string
		ssn               uint8
	}{
		{"home", "99900002", "99900002", 6}, {"serving", "99900003", "99900003", 8}, {"alternate", "99900004", "99900005", 6},
	} {
		b := mapkit.BindingConfig{ID: service.id, LocalService: service.id, RemotePeer: "smsc", Depth: 8, MaxInbound: 2, MaxPending: 2,
			Inbound:   sigtran.Route{Scope: scope, OPC: 11, DPC: 22, NI: 2, Calling: smsc, Called: serviceAddress(service.called, service.ssn)},
			Outbound:  sigtran.Route{Scope: scope, OPC: 22, DPC: 11, NI: 2, Calling: serviceAddress(service.reply, service.ssn), Called: smsc},
			Originate: []mapkit.Procedure{}, Receive: []mapkit.Procedure{mapkit.GatewayV3SRISM}}
		if service.id == "serving" {
			b.Receive = []mapkit.Procedure{mapkit.MTRelayV3}
			b.Originate = []mapkit.Procedure{mapkit.MORelayV3}
		}
		if id == "G" {
			b.LocalService, b.RemotePeer = b.RemotePeer, b.LocalService
			b.Inbound, b.Outbound = b.Outbound, b.Inbound
			b.Originate, b.Receive = b.Receive, b.Originate
		}
		c.Bindings = append(c.Bindings, b)
	}
	return c
}

func TestSIGTRANSharedProvisioning(t *testing.T) {
	n := node(t, mapkit.Config{ID: "H"})
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	for name, mutate := range map[string]func([]mapkit.BindingConfig){
		"valid":           func([]mapkit.BindingConfig) {},
		"disjointInbound": func(b []mapkit.BindingConfig) { b[1].Inbound = b[0].Inbound },
		"sameOutbound":    func(b []mapkit.BindingConfig) { b[1].Outbound = b[0].Outbound },
		"alias":           func(b []mapkit.BindingConfig) { b[2].ID = b[0].ID },
		"route":           func(b []mapkit.BindingConfig) { b[1].Outbound = sigtran.Route{} },
		"label":           func(b []mapkit.BindingConfig) { b[2].Inbound.DPC++ },
		"scope": func(b []mapkit.BindingConfig) {
			b[2].Inbound.Scope.RoutingContext = mapkit.Some(uint32(0))
			b[2].Outbound.Scope = b[2].Inbound.Scope
		},
		"depth":     func(b []mapkit.BindingConfig) { b[0].Depth = 65521 },
		"limit":     func(b []mapkit.BindingConfig) { b[2].MaxPending = 65 },
		"deniedAll": func(b []mapkit.BindingConfig) { b[1].Receive = []mapkit.Procedure{}; b[0].Depth = 65520 },
		"profile":   func(b []mapkit.BindingConfig) { b[1].Receive = []mapkit.Procedure{7} },
	} {
		t.Run(name, func(t *testing.T) {
			c := services("H", true)
			mutate(c.Bindings)
			want := mapkit.ErrConfig
			if name == "valid" || name == "deniedAll" {
				want = context.Canceled
			}
			if a, err := mapkit.OpenAssociation(ctx, n, c); a != nil || err != want {
				t.Fatal(a, err, want)
			}
		})
	}
}

type serviceSide struct {
	processSide
	ipsp     bool
	other    string
	peers    map[string]*mapkit.Peer
	ops      []wireOperation
	initial  map[string]mapkit.BindingStatus
	retained []func()
}

func (e *serviceSide) sync(stage string) {
	endpointPublish(e.t, e.dir, stage+e.id, "ok")
	endpointFile(e.t, e.ctx, e.dir, stage+e.other)
}

func (e *serviceSide) open(stage string, ids ...string) *mapkit.Association {
	t := e.t
	c := services(e.id, e.ipsp)
	full := c.Bindings
	c.Bindings = nil
	for _, b := range full {
		if slices.Contains(ids, b.ID) {
			c.Bindings = append(c.Bindings, b)
		}
	}
	if e.id == "G" {
		c.Remote = netip.MustParseAddrPort(endpointFile(t, e.ctx, e.dir, stage+".port"))
		if c.Remote.Addr() != c.Local.Addr() {
			t.Fatal(c.Remote)
		}
	}
	a, err := mapkit.OpenAssociation(e.ctx, e.node, c)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(a.Close)
	if s, err := a.BindingStatus("unknown"); s != (mapkit.BindingStatus{}) || err != mapkit.ErrConfig {
		t.Fatal(s, err)
	}
	// The asynchronous driver must use a private copy, including permissions.
	for i, b := range c.Bindings {
		clear(b.Originate)
		clear(b.Receive)
		c.Bindings[i] = mapkit.BindingConfig{}
	}
	if e.id == "H" {
		for {
			if addr, ok := a.LocalAddr(); ok {
				for _, id := range ids {
					if p, err := a.Peer(id); p != nil || err != mapkit.ErrNotReady {
						t.Fatal("partial publication", id, p, err)
					}
				}
				for _, b := range services(e.id, e.ipsp).Bindings {
					if slices.Contains(ids, b.ID) {
						wantStatus(t, a, fixtureStatus(t, b, 0, 0))
					}
				}
				endpointPublish(t, e.dir, stage+".port", addr.String())
				break
			}
			select {
			case <-a.Done():
				t.Fatal(a.Status(), a.Err())
			case <-time.After(time.Millisecond):
			}
		}
	}
	if err = a.WaitReady(e.ctx); err != nil {
		t.Fatal(err, a.Status())
	}
	if !a.Status().Ready || a.Status().Instance == 0 || !a.Status().RouteEligible {
		t.Fatal(a.Status())
	}
	used := map[uint64]bool{}
	for _, id := range ids {
		p, err := a.Peer(id)
		if err != nil || p.ID() != id {
			t.Fatal(id, err)
		}
		generation := p.TransportStats().Generation
		if generation == 0 || used[generation] {
			t.Fatal("generation", generation)
		}
		used[generation] = true
		if old := e.peers[id]; old != nil {
			if !old.TransportStats().Retired || generation <= old.TransportStats().Generation {
				t.Fatal("stale", id)
			}
			if call, err := old.StartSRISM(e.ctx, query); call != nil || err != mapkit.ErrClosed {
				t.Fatal(err)
			}
		}
		e.peers[id] = p
	}
	for _, b := range services(e.id, e.ipsp).Bindings {
		if !slices.Contains(ids, b.ID) {
			continue
		}
		want := fixtureStatus(t, b, a.Status().Instance, e.peers[b.ID].TransportStats().Generation)
		wantStatus(t, a, want)
		e.initial[b.ID] = want
	}
	if slices.Contains(ids, "serving") {
		if call, err := e.peers["serving"].StartSRISM(e.ctx, query); call != nil || err != mapkit.ErrConfig {
			t.Fatal("procedure crossed binding", call, err)
		}
	}
	e.sync(stage + "-ready")
	return a
}

func (e *serviceSide) start(stage, id string, op int, path string, negative bool) wireExchange {
	e.peer = e.peers[id]
	e.generation = e.peer.TransportStats().Generation
	from := "G"
	if op == 2 {
		from = "H"
	}
	x := e.beginOn(stage+"/"+id, wireCase{e.ops[op], from, path, negative}, id)
	e.remember(x, id)
	e.sync(fmt.Sprintf("start-%d", len(e.records)))
	return x
}

func (e *serviceSide) drain(a *mapkit.Association) {
	deadline := time.Now().Add(3 * time.Second)
	for e.node.Stats() != (mapkit.Stats{}) {
		if time.Now().After(deadline) {
			e.t.Fatal(e.node.Stats(), a.Status())
		}
		time.Sleep(time.Millisecond)
	}
	if s := a.Status(); !s.Ready || s.Notices != 0 || s.RejectedRoutes != 0 {
		e.t.Fatal(s)
	}
}

func (e *serviceSide) lose(a *mapkit.Association, id string) {
	if e.id == "H" {
		e.peers[id].Close()
	} else {
		select {
		case <-a.Done():
		case <-e.ctx.Done():
			e.t.Fatal(e.ctx.Err())
		}
		if a.Err() != mapkit.ErrTransport {
			e.t.Fatal(a.Status(), a.Err())
		}
	}
	a.Close()
	if !a.Status().Retired || a.Status().Ready {
		e.t.Fatal(a.Status())
	}
}

// Match the process's sockets to kernel associations. A listener has its
// own descriptor but contributes no row to the association table.
func checkLiveAssociations(t *testing.T, want int) {
	t.Helper()
	sockets := processSocketTargets(t)
	data, err := os.ReadFile("/proc/net/sctp/assocs")
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	inode := slices.Index(strings.Fields(lines[0]), "INODE")
	if inode < 0 {
		t.Fatal("missing SCTP inode column")
	}
	got := 0
	for _, line := range lines[1:] {
		fields := strings.Fields(line)
		if len(fields) > inode && slices.Contains(sockets, "socket:["+fields[inode]+"]") {
			got++
		}
	}
	if got != want {
		t.Fatalf("process owns %d SCTP associations, want %d", got, want)
	}
}

func (e *serviceSide) run() {
	t, ctx := e.t, e.ctx
	before := processSockets(t)
	e.initial = make(map[string]mapkit.BindingStatus)
	ids := []string{"home", "serving", "alternate"}
	a := e.open("shared", ids...)
	for round, path := range []string{directEnd, acceptEnd, terminalContinue, "loss"} {
		mode := path
		if mode == "loss" {
			mode = acceptEnd
		}
		held := []wireExchange{e.start(path, "home", 0, mode, false), e.start(path, "home", 0, mode, true)}
		if e.id == "G" {
			if c, err := e.peers["home"].StartSRISM(ctx, query); c != nil || err != mapkit.ErrCapacity {
				t.Fatal("HLR quota", err)
			}
		}
		held = append(held, e.start(path, "serving", 1, mode, false), e.start(path, "serving", 2, mode, false))
		if mode == acceptEnd {
			for _, x := range held {
				x.accept(t, ctx)
			}
		}
		want := mapkit.Stats{Pending: 3, Dialogues: 3, Inbound: 1}
		if e.id == "H" {
			want = mapkit.Stats{Pending: 1, Dialogues: 1, Inbound: 3}
		}
		if got := e.node.Stats(); got != want {
			t.Fatal(got, want)
		}
		checkLiveAssociations(t, 1)
		e.sync(path + "-observed")
		e.checkShared(a, round+1, false)
		e.sync(path + "-held")
		var failure error
		if path == "loss" {
			e.lose(a, "serving")
			failure = mapkit.ErrTransport
		}
		for i := len(held) - 1; i >= 0; i-- {
			held[i].finish(t, ctx, failure)
			e.sync(fmt.Sprintf("%s-finish-%d", path, i))
		}
		if failure == nil {
			e.drain(a)
			e.sync(path + "-drain")
		}
	}
	for _, p := range e.peers {
		if !p.TransportStats().Retired {
			t.Fatal(p.ID())
		}
	}
	if e.node.Stats() != (mapkit.Stats{}) {
		t.Fatal(e.node.Stats())
	}
	e.checkShared(a, 4, true)
	retired := statusOf(t, a, "home")
	fresh := e.open("fresh", ids...)
	if fresh.Status().Instance <= a.Status().Instance {
		t.Fatal("instance reused")
	}
	e.start("reopen", "alternate", 0, directEnd, false).finish(t, ctx, nil)
	e.sync("translated")
	e.drain(fresh)
	e.sync("close")
	fresh.Close()
	e.sync("dedicated")
	// Same Node and exact services, now on two independent associations.
	home := e.open("dedicated-HLR", "home")
	serving := e.open("dedicated-MSC", "serving")
	if home.Status().Instance == serving.Status().Instance {
		t.Fatal("dedicated links share instance")
	}
	sri := e.start("dedicated", "home", 0, directEnd, false)
	mt := e.start("dedicated", "serving", 1, directEnd, false)
	checkLiveAssociations(t, 2)
	e.sync("both-dedicated")
	e.lose(home, "home")
	checkLiveAssociations(t, 1)
	sri.finish(t, ctx, mapkit.ErrTransport)
	mt.finish(t, ctx, nil)
	e.sync("survived")
	e.start("unaffected", "serving", 2, directEnd, false).finish(t, ctx, nil)
	e.sync("new-call")
	e.drain(serving)
	e.sync("drained")
	serving.Close()
	e.node.Close()
	wantStatus(t, a, retired)
	for _, check := range e.retained {
		check()
	}
	if s, err := a.BindingStatus("unknown"); s != (mapkit.BindingStatus{}) || err != mapkit.ErrConfig {
		t.Fatal(s, err)
	}
	if after := processSockets(t); after != before {
		t.Fatal("socket count", before, after)
	}
	publishRecords(t, e.dir, e.id, e.records)
}

func TestSIGTRANLoopbackSharedProcesses(t *testing.T) {
	for _, profile := range []string{"ASP-SGP", "IPSP"} {
		t.Run(profile, func(t *testing.T) {
			reports := runProcesses(t, []string{"G", "H"}, func(ctx context.Context, id, dir string) {
				other := "G"
				if id == "G" {
					other = "H"
				}
				n := node(t, mapkit.Config{ID: id, RequestTimeout: 20 * time.Second, InboundTimeout: 20 * time.Second})
				e := serviceSide{processSide: processSide{t: t, ctx: ctx, id: id, dir: dir, node: n}, ipsp: profile == "IPSP", other: other, peers: map[string]*mapkit.Peer{}, ops: wireOperations(t)}
				e.run()
			})
			if reports == nil {
				return
			}
			if len(reports["G"]) != 20 || !slices.Equal(reports["G"], reports["H"]) {
				t.Fatal("identity mismatch", reports)
			}
			ids := map[string]bool{}
			for _, r := range reports["G"] {
				from := strings.Split(r.Case, "/")[2]
				if err := r.checkIdentity(from, ids); err != nil {
					t.Fatal(err)
				}
			}
			t.Log("matched 20 shared and dedicated calls on both processes")
		})
	}
}
