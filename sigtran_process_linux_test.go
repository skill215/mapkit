// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Isolated public endpoint processes, SCTP orientations, identity and shutdown checks.
// SPDX-AI-Date: 2026-12-18

//go:build linux && mapkit_sctp

package mapkit_test

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/netip"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/skill215/mapkit"
	"github.com/skill215/mapkit/sigtran"
)

// L4 keeps a short smoke test for one ASP dialing an SGP.
func TestSIGTRANLoopbackEndpointProcesses(t *testing.T) {
	runProcessPair(t, "G", false)
}

// G is always the ASP and H is always the SGP. Only SCTP initiation changes.
func TestSIGTRANLoopbackOrientations(t *testing.T) {
	t.Run("ASPDial", func(t *testing.T) { runProcessPair(t, "G", true) })
	t.Run("SGPDial", func(t *testing.T) { runProcessPair(t, "H", true) })
}

// The coordinator has no Node. Files carry the port, test barriers and
// observed identities. Only the association carries requests and replies.
func runProcessPair(t *testing.T, dialer string, full bool) {
	plan := orientationPlan(t, full)
	reports := runProcesses(t, []string{"H", "G"}, func(ctx context.Context, id, dir string) {
		runEndpoint(t, ctx, id, dir, dialer, plan)
	})
	if reports == nil {
		return
	}
	if err := plan.check(reports["G"], reports["H"]); err != nil {
		t.Fatal(err)
	}
	t.Logf("matched both processes, dialer=%s matrix=%d reverse=%d lists=%d loss=%d recovery=%d", dialer, len(plan.matrix), len(plan.reverse), len(plan.lists), len(plan.loss), len(plan.recovery))
}

func runProcesses(t *testing.T, roles []string, child func(context.Context, string, string)) map[string][]wireRecord {
	t.Helper()
	if os.Getenv("MAPKIT_SCTP_LOOPBACK") != "1" {
		t.Skip("requires an explicitly enabled isolated Linux kernel")
	}
	if _, err := os.Stat("/proc/net/sctp/assocs"); err != nil {
		t.Skip("native SCTP unavailable")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 90*time.Second)
	defer cancel()
	if role := os.Getenv("MAPKIT_TEST_PROCESS"); role != "" {
		dir := os.Getenv("MAPKIT_TEST_DIRECTORY")
		if !slices.Contains(roles, role) || dir == "" {
			t.Fatal("invalid child arguments")
		}
		child(ctx, role, dir)
		return nil
	}
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	done := make(chan error, len(roles))
	for _, role := range roles {
		pattern := "^" + strings.ReplaceAll(t.Name(), "/", "$/^") + "$"
		cmd := exec.CommandContext(ctx, exe, "-test.run="+pattern, "-test.v")
		cmd.Env = append(os.Environ(), "MAPKIT_TEST_PROCESS="+role, "MAPKIT_TEST_DIRECTORY="+dir)
		go func() {
			log, err := cmd.CombinedOutput()
			if err != nil || !bytes.Contains(log, []byte("--- PASS: "+t.Name()+" (")) {
				err = fmt.Errorf("%s process (%v) %s", role, err, log)
			}
			done <- err
		}()
	}
	for range roles {
		if err := <-done; err != nil {
			cancel()
			t.Error(err)
		}
	}
	if t.Failed() {
		return nil
	}
	reports := make(map[string][]wireRecord)
	for _, id := range roles {
		var records []wireRecord
		if err := json.Unmarshal([]byte(endpointFile(t, ctx, dir, id)), &records); err != nil {
			t.Fatal(err)
		}
		reports[id] = records
	}
	return reports
}

func endpointFile(t *testing.T, ctx context.Context, dir, name string) string {
	t.Helper()
	for {
		b, err := os.ReadFile(filepath.Join(dir, name))
		if err == nil {
			return string(b)
		}
		if !os.IsNotExist(err) {
			t.Fatal(err)
		}
		select {
		case <-ctx.Done():
			t.Fatal(ctx.Err())
		case <-time.After(time.Millisecond):
		}
	}
}

func endpointPublish(t *testing.T, dir, name, value string) {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path+".tmp", []byte(value), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(path+".tmp", path); err != nil {
		t.Fatal(err)
	}
}

// wireRecord intentionally excludes process-local generations. OTID is hex
// so leading zeroes and arbitrary octets survive the report encoding.
type wireRecord struct {
	Case, OTID string
	Invoke     int8
}

func (r wireRecord) checkIdentity(from string, ids map[string]bool) error {
	tid, err := hex.DecodeString(r.OTID)
	id := from + "/" + r.OTID
	if err != nil || len(tid) == 0 || len(tid) > 4 || r.Invoke != 1 || ids[id] {
		return fmt.Errorf("invalid or repeated wire identity at %s", r.Case)
	}
	ids[id] = true
	return nil
}

func (p wirePlan) check(g, h []wireRecord) error {
	seen := make(map[string]bool)
	ids := make(map[string]bool)
	i := 0
	for _, batch := range []struct {
		phase string
		cases []wireCase
	}{
		{"matrix", p.matrix}, {"reverse", p.reverse}, {"lists", p.lists}, {"loss", p.loss}, {"recovery", p.recovery},
	} {
		for _, c := range batch.cases {
			name := batch.phase + "/" + c.name()
			if i >= len(g) || i >= len(h) || g[i] != h[i] || g[i].Case != name || seen[name] {
				return fmt.Errorf("missing, duplicated or mismatched evidence at %s", name)
			}
			if err := g[i].checkIdentity(c.from, ids); err != nil {
				return err
			}
			seen[name] = true
			i++
		}
	}
	if i != len(g) || i != len(h) {
		return fmt.Errorf("unexpected extra observations")
	}
	return nil
}

type processSide struct {
	t               *testing.T
	ctx             context.Context
	id, dir, dialer string
	node            *mapkit.Node
	link            *mapkit.SIGTRANLink
	peer            *mapkit.Peer
	generation      uint64
	records         []wireRecord
}

func runEndpoint(t *testing.T, ctx context.Context, id, dir, dialer string, plan wirePlan) {
	n := node(t, mapkit.Config{ID: id, RequestTimeout: 15 * time.Second, InboundTimeout: 15 * time.Second})
	side := &processSide{t: t, ctx: ctx, id: id, dir: dir, dialer: dialer, node: n}
	before := processSockets(t)
	side.open("matrix", false)
	side.serial("matrix", plan.matrix, plan)
	if len(plan.reverse) != 0 {
		side.overlap("reverse", plan.reverse, false)
	}
	side.shutdown("matrix", false)
	if len(plan.lists) != 0 {
		side.open("lists", true)
		side.serial("lists", plan.lists, plan)
		side.overlap("loss", plan.loss, true)
		side.open("recovery", false)
		if call, err := side.peer.StartReportSMDeliveryStatus(ctx, plan.offered); call != nil || err != mapkit.ErrParameter {
			t.Fatal("baseline accepted a Release 19 list", err)
		}
		side.drain()
		side.barrier("baseline")
		side.serial("recovery", plan.recovery, plan)
		side.shutdown("recovery", false)
	}
	n.Close()
	if after := processSockets(t); after != before {
		t.Fatalf("socket count changed from %d to %d", before, after)
	}
	publishRecords(t, dir, id, side.records)
}

func publishRecords(t *testing.T, dir, id string, records []wireRecord) {
	data, err := json.Marshal(records)
	if err != nil {
		t.Fatal(err)
	}
	endpointPublish(t, dir, id, string(data))
}

func processSockets(t *testing.T) int {
	return len(processSocketTargets(t))
}

func processSocketTargets(t *testing.T) []string {
	t.Helper()
	entries, err := os.ReadDir("/proc/self/fd")
	if err != nil {
		t.Fatal(err)
	}
	var targets []string
	for _, entry := range entries {
		target, _ := os.Readlink("/proc/self/fd/" + entry.Name())
		if strings.HasPrefix(target, "socket:") {
			targets = append(targets, target)
		}
	}
	return targets
}

func (e *processSide) open(stage string, lists bool) {
	scope := sigtran.Scope{RoutingContext: mapkit.Some(uint32(1)), NetworkAppearance: mapkit.Some(uint32(0))}
	gh := sigtran.Route{Scope: scope, OPC: 11, DPC: 22, NI: 2, Calling: sigtran.Address{SSN: 8, PointCode: mapkit.Some(uint16(11))},
		Called: sigtran.Address{SSN: 6, RouteOnGT: true, GlobalTitle: mapkit.Some(sigtran.GlobalTitle{Digits: "99900003", NumberingPlan: 1, NatureOfAddress: 4})}}
	hg := sigtran.Route{Scope: scope, OPC: 33, DPC: 44, NI: 2, Calling: sigtran.Address{SSN: 6, PointCode: mapkit.Some(uint16(33))},
		Called: sigtran.Address{SSN: 8, PointCode: mapkit.Some(uint16(44))}}
	local := netip.MustParseAddrPort("127.0.0.1:0")
	cfg := mapkit.SIGTRANConfig{Mode: mapkit.SIGTRANListen, Role: mapkit.SIGTRANSGP, PeerID: "G",
		Local: local, Remote: local, Inbound: gh, Outbound: hg, Depth: 32, Capabilities: mapkit.PeerCapabilities{SMServingNodeLists: lists}, SetupTimeout: 20 * time.Second}
	if e.id == "G" {
		cfg.Role, cfg.PeerID = mapkit.SIGTRANASP, "H"
		cfg.Inbound, cfg.Outbound = hg, gh
	}
	e.openProfile(stage, cfg)
}

func (e *processSide) openProfile(stage string, cfg mapkit.SIGTRANConfig) {
	t, ctx, n, id, dir, dialer := e.t, e.ctx, e.node, e.id, e.dir, e.dialer
	if id == dialer {
		cfg.Mode = mapkit.SIGTRANDial
		cfg.Remote = netip.MustParseAddrPort(endpointFile(t, ctx, dir, stage+".listen"))
		if cfg.Remote.Addr() != cfg.Local.Addr() {
			t.Fatal("non-loopback address")
		}
	}
	l, err := mapkit.OpenSIGTRAN(ctx, n, cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(l.Close)
	if cfg.Mode == mapkit.SIGTRANListen {
		for {
			if addr, ok := l.LocalAddr(); ok {
				if p, err := l.Peer(); p != nil || err != mapkit.ErrNotReady {
					t.Fatal(p, err)
				}
				endpointPublish(t, dir, stage+".listen", addr.String())
				break
			}
			select {
			case <-l.Done():
				t.Fatal(l.Err(), l.Status())
			case <-time.After(10 * time.Millisecond):
			}
		}
	}
	if err := l.WaitReady(ctx); err != nil {
		t.Fatal(err, l.Status())
	}
	p, err := l.Peer()
	if err != nil {
		t.Fatal(err)
	}
	s := l.Status()
	if !s.Ready || !s.ASActive || !s.DestinationAvailable || !s.SCTPEstablished || !s.RouteBound ||
		s.Generation == 0 || s.Generation != p.TransportStats().Generation || p.ID() != cfg.PeerID {
		t.Fatal(s)
	}

	if old := e.peer; old != nil {
		if s.Generation <= e.generation {
			t.Fatal("reused generation", stage)
		}
		old.Close()
		if c, err := old.StartSRISM(ctx, query); c != nil || err != mapkit.ErrClosed {
			t.Fatal("old peer started a call", err)
		}
	}
	e.link, e.peer, e.generation = l, p, s.Generation
	e.drain()
	e.barrier(stage + ".start")
}

func (e *processSide) barrier(name string) {
	endpointPublish(e.t, e.dir, name+"."+e.id, "ok")
	endpointFile(e.t, e.ctx, e.dir, name+"."+e.peer.ID())
}

func (e *processSide) drain() {
	t := e.t
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for {
		s := e.node.Stats()
		if s == (mapkit.Stats{}) {
			break
		}
		// A terminal Continue completes the Invoke before its empty End.
		if s != (mapkit.Stats{Dialogues: 1}) || time.Now().After(deadline) {
			t.Fatal("retained or discarded traffic", s, e.link.Status())
		}
		time.Sleep(time.Millisecond)
	}
	if e.peer.IngressStats() != (mapkit.IngressStats{Generation: e.generation}) ||
		e.peer.DiscardStats() != (mapkit.DiscardStats{Generation: e.generation}) ||
		e.link.Status().Notices != 0 || e.link.Status().RejectedRoutes != 0 {
		t.Fatal(e.peer.IngressStats(), e.peer.DiscardStats(), e.link.Status())
	}
}

func (e *processSide) shutdown(stage string, loss bool) {
	t, l := e.t, e.link
	if !l.Status().Ready {
		t.Fatal(stage, "early retirement", l.Err(), l.Status())
	}
	e.barrier(stage + ".close")
	if loss && e.id == e.dialer {
		// Interrupt the association with every Invoke still accepted.
		l.Close()
	} else if !loss && e.id == "H" {
		if err := l.Withdraw(e.ctx); err != nil {
			t.Fatal(stage, err, l.Status())
		}
	} else {
		select {
		case <-l.Done():
			if l.Err() != mapkit.ErrTransport {
				t.Fatal(stage, l.Err())
			}
		case <-e.ctx.Done():
			t.Fatal(stage, e.ctx.Err())
		}
	}
	l.Close()
	e.peer.Close()
	select {
	case <-l.Done():
	default:
		t.Fatal("close returned before join")
	}
	s := l.Status()
	if !s.Retired || s.Ready || s.Generation != e.generation || !e.peer.TransportStats().Retired {
		t.Fatal(stage, s, e.peer.TransportStats())
	}
	e.drain()
	e.barrier(stage + ".joined")
}
