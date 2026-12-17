// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Public consumer checks for fixed-size, redacted snapshots and typed outcomes.
// SPDX-AI-Date: 2026-12-17

package mapkit_test

import (
	"reflect"
	"testing"

	"github.com/skill215/mapkit"
	"github.com/skill215/mapkit/codec"
)

func TestDiscardSnapshotContract(t *testing.T) {
	// Ordinary diagnostics may expose only these counters and the local
	// generation. Reject hidden fields, identifiers and retained buffers.
	for _, spec := range []struct {
		value  any
		fields []string
	}{
		{mapkit.DiscardStats{}, []string{"Generation", "MalformedFrame", "UnsupportedContext", "UnsupportedOperation", "MultipleComponents", "PartialResult", "DuplicateBegin", "InboundCapacity", "Other"}},
		{mapkit.IngressStats{}, []string{"Generation", "RouteMismatch", "MalformedFrame"}},
	} {
		typ := reflect.TypeOf(spec.value)
		if typ.NumField() != len(spec.fields) {
			t.Fatal("unexpected diagnostic data", typ)
		}
		for i, name := range spec.fields {
			f := typ.Field(i)
			if f.Name != name || f.Type != reflect.TypeFor[uint64]() {
				t.Fatal("unexpected diagnostic field", f)
			}
		}
	}
	_, _, p := pair(t)
	want := p.TransportStats().Generation
	if allocations := testing.AllocsPerRun(100, func() {
		d, i := p.DiscardStats(), p.IngressStats()
		if d.Generation != want || i.Generation != want {
			t.Fatal("wrong observer")
		}
	}); allocations != 0 {
		t.Fatalf("snapshot allocations: %v", allocations)
	}
	d, i := p.DiscardStats(), p.IngressStats()
	d.MalformedFrame++
	i.RouteMismatch++
	if d == p.DiscardStats() || i == p.IngressStats() {
		t.Fatal("mutating a copy affected the peer")
	}
}

func TestDiscardDeliveredFailures(t *testing.T) {
	a, b, p := pair(t)
	g := p.TransportStats().Generation
	for _, cause := range []error{
		mapkit.UserAbort{}, mapkit.ProviderAbort{Source: mapkit.TransactionProvider, Cause: 1},
		mapkit.DialogueRefusal{Diagnostic: 1},
		mapkit.ComponentReject{HasInvokeID: true, InvokeID: 1, Problem: mapkit.Problem{Class: mapkit.InvokeProblem, Code: 1}},
	} {
		c := startQuery(t, t.Context(), p)
		in := take(t, b)
		var err error
		switch v := cause.(type) {
		case mapkit.ComponentReject:
			err = in.Reject(t.Context(), v.Problem)
		case mapkit.AbortCause:
			err = in.Abort(t.Context(), v)
		}
		if err != nil {
			t.Fatal(err)
		}
		expect(t, c.Done(), nil, cause)
	}
	if a.Stats() != (mapkit.Stats{}) || b.Stats() != (mapkit.Stats{}) || p.DiscardStats() != (mapkit.DiscardStats{Generation: g}) || p.IngressStats() != (mapkit.IngressStats{Generation: g}) {
		t.Fatal("typed failure counted as a discard")
	}
}

func TestDiscardOfflineConsumer(t *testing.T) {
	// An offline inspection needs no Node and cannot complete a Call.
	wire, err := (codec.SRISMBegin{OTID: "\x00\x01", InvokeID: -1, Request: query}).Marshal()
	if err != nil {
		t.Fatal(err)
	}
	form, err := codec.InspectComponents(wire)
	if err != nil || form != codec.SingleComponent {
		t.Fatal(form, err)
	}
	env, err := codec.ParseEnvelope(wire)
	if err != nil || env.Inspect() != (codec.EnvelopeInspection{Components: form}) {
		t.Fatal(env.Inspect(), err)
	}
}
