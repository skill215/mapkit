// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: External K11 API contract, immutable identities, exact binding snapshots and unbound adapters.
// SPDX-AI-Date: 2026-12-18

//go:build linux && mapkit_sctp

package mapkit_test

import (
	"context"
	"slices"
	"testing"
	"time"

	"github.com/skill215/mapkit"
	"github.com/skill215/mapkit/sigtran"
)

var _ interface {
	BindingStatus(string) (mapkit.BindingStatus, error)
	Rejections() mapkit.AssociationRejections
} = (*mapkit.Association)(nil)
var _ func(mapkit.Inbound) (mapkit.BindingInfo, bool) = mapkit.BindingOf
var _ func(*mapkit.SRISMCall) (mapkit.BindingInfo, bool) = (*mapkit.SRISMCall).Binding

func TestSIGTRANBindingContract(t *testing.T) {
	if mapkit.BindingOutbound != 1 || mapkit.BindingInbound != 2 {
		t.Fatal("direction numbering changed")
	}
	none := func(info mapkit.BindingInfo, ok bool) {
		t.Helper()
		if ok || info != (mapkit.BindingInfo{}) {
			t.Fatal("unexpected attribution", info)
		}
	}
	none(mapkit.BindingOf(nil))
	none(mapkit.BindingOf((*mapkit.SRISMInbound)(nil)))
	none(mapkit.BindingOf(&mapkit.SRISMInbound{}))
	none(new(mapkit.SRISMCall).Binding())
	a := node(t, mapkit.Config{ID: "A"})
	b := node(t, mapkit.Config{ID: "B"})
	p, _, err := mapkit.ConnectMemory(a, b, 2)
	if err != nil {
		t.Fatal(err)
	}
	call, err := p.StartSRISM(t.Context(), query)
	if err != nil {
		t.Fatal(err)
	}
	none(call.Binding())
	in, err := b.Receive(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	none(mapkit.BindingOf(in))
	if err := in.(*mapkit.SRISMInbound).Respond(t.Context(), route); err != nil {
		t.Fatal(err)
	}
	if out, ok := <-call.Done(); !ok || out.Err != nil || out.Reply != route {
		t.Fatal(out)
	}
	if _, ok := <-call.Done(); ok {
		t.Fatal("repeated result")
	}
	p.Close()
	none(call.Binding())
	none(mapkit.BindingOf(in))
}

// Exercise all six procedures via the same two aliases. In particular,
// neither the shared Gateway context nor a ForwardSMCall identifies the
// operation without the saved procedure.
func TestSIGTRANLoopbackSharedProcedures(t *testing.T) {
	reports := runProcesses(t, []string{"G", "H"}, func(ctx context.Context, id, dir string) {
		other := "H"
		if id == "H" {
			other = "G"
		}
		n := node(t, mapkit.Config{ID: id, RequestTimeout: 15 * time.Second, InboundTimeout: 15 * time.Second})
		defer n.Close()
		e := serviceSide{processSide: processSide{t: t, ctx: ctx, id: id, dir: dir, node: n, dialer: "G"}}
		c := services(id, true)
		c.Bindings = c.Bindings[:1]
		b := &c.Bindings[0]
		b.ID = other
		b.Originate, b.Receive = nil, nil
		a := e.openIPSP("all", &c)
		base := fixtureStatus(t, *b, a.Status().Instance, e.generation)
		e.initial = map[string]mapkit.BindingStatus{other: base}
		wantStatus(t, a, base)
		for _, op := range wireOperations(t) {
			for _, origin := range []string{"G", "H"} {
				x := e.begin("all", wireCase{op, origin, directEnd, origin == "H"})
				e.remember(x, other)
				x.finish(t, ctx, nil)
				e.barrier(op.name + "." + origin)
			}
		}
		wantStatus(t, a, base)
		e.barrier("checked")
		a.Close()
		for _, check := range e.retained {
			check()
		}
		base.Eligible = false
		wantStatus(t, a, base)
		publishRecords(t, dir, id, e.records)
	})
	if reports != nil && (len(reports["G"]) != 12 || !slices.Equal(reports["G"], reports["H"])) {
		t.Fatal("procedure identity mismatch", reports)
	}
}

func statusOf(t *testing.T, a *mapkit.Association, id string) mapkit.BindingStatus {
	t.Helper()
	s, err := a.BindingStatus(id)
	if err != nil {
		t.Fatal(id, err)
	}
	return s
}

func wantStatus(t *testing.T, a *mapkit.Association, want mapkit.BindingStatus) {
	t.Helper()
	if got := statusOf(t, a, want.ID); got != want {
		t.Fatalf("binding %s\ngot  %+v\nwant %+v", want.ID, got, want)
	}
}

func fixtureStatus(t *testing.T, b mapkit.BindingConfig, instance, generation uint64) mapkit.BindingStatus {
	t.Helper()
	budget := func(r sigtran.Route) int {
		n, err := sigtran.MaxPayload(r.Called, r.Calling)
		if err != nil {
			t.Fatal(err)
		}
		return n
	}
	mask := func(list []mapkit.Procedure) (out [6]bool) {
		if list == nil {
			return [6]bool{true, true, true, true, true, true}
		}
		for _, p := range list {
			out[p-1] = true
		}
		return out
	}
	return mapkit.BindingStatus{ID: b.ID, LocalService: b.LocalService, RemotePeer: b.RemotePeer,
		Instance: instance, Generation: generation, Eligible: generation != 0,
		Inbound: b.Inbound, Outbound: b.Outbound, Originate: mask(b.Originate), Receive: mask(b.Receive),
		InboundBudget: budget(b.Inbound), OutboundBudget: budget(b.Outbound),
		Depth: b.Depth, MaxInbound: b.MaxInbound, MaxPending: b.MaxPending}
}

func fixtureInfo(s mapkit.BindingStatus, dir mapkit.BindingDirection, proc mapkit.Procedure) mapkit.BindingInfo {
	return mapkit.BindingInfo{ID: s.ID, LocalService: s.LocalService, RemotePeer: s.RemotePeer,
		Instance: s.Instance, Generation: s.Generation, Direction: dir, Procedure: proc, Inbound: s.Inbound, Outbound: s.Outbound}
}

// Compare against the original fixture independently on each side.
// Repeat the very same observation after closure and reuse of the aliases.
func (e *serviceSide) remember(x wireExchange, id string) {
	e.t.Helper()
	base := e.initial[id]
	get := x.call.binding
	direction := mapkit.BindingOutbound
	if x.in != nil {
		direction = mapkit.BindingInbound
		get = func() (mapkit.BindingInfo, bool) { return mapkit.BindingOf(x.in) }
	}
	want := fixtureInfo(base, direction, x.op.procedure)
	check := func() {
		got, ok := get()
		if !ok || got != want {
			e.t.Fatal("binding identity", got, ok, want)
		}
	}
	check()
	e.retained = append(e.retained, check)
}

func (e *serviceSide) checkShared(a *mapkit.Association, round int, retired bool) {
	e.t.Helper()
	if a.Rejections() != (mapkit.AssociationRejections{}) {
		e.t.Fatal(a.Rejections())
	}
	for _, id := range []string{"home", "serving", "alternate"} {
		want := e.initial[id]
		switch id {
		case "home":
			if e.id == "G" {
				want.Rejections.Capacity = uint64(round)
				want.Pending, want.Dialogues = 2, 2
			} else {
				want.InboundActive = 2
			}
		case "serving":
			want.Pending, want.Dialogues, want.InboundActive = 1, 1, 1
			want.Rejections.Procedure = 1
		}
		if retired {
			want.Eligible = false
			want.Pending, want.Dialogues, want.InboundActive = 0, 0, 0
		}
		wantStatus(e.t, a, want)
	}
}
