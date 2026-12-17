// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Component multiplicity, binding evidence, sentinel compatibility and bounded inspection fuzzing.
// SPDX-AI-Date: 2026-12-17

package codec_test

import (
	"bytes"
	"fmt"
	"testing"

	"github.com/gomaja/go-asn1-tcap"
	"github.com/skill215/mapkit/codec"
)

func ExampleInspectComponents() {
	// A bare TC-End has a destination TID and no component portion.
	data := []byte{0x64, 0x03, 0x49, 0x01, 0x01}
	form, err := codec.InspectComponents(data)
	if err != nil {
		panic(err)
	}
	fmt.Println("empty component portion:", form == codec.NoComponents)
	// Output: empty component portion: true
}

// TCAP rebuilds the component portion around an independent result vector.
func inspectionVectors(t testing.TB) map[codec.ComponentForm][][]byte {
	t.Helper()
	result := fixture(t, "result")
	msg, err := tcap.Parse(result)
	if err != nil {
		t.Fatal(err)
	}
	end := msg.(*tcap.End)
	last := end.Components[0]
	partial := tcap.Component{ReturnResultNotLast: last.ReturnResultLast}
	wire := func(parts ...tcap.Component) []byte {
		end.Components = parts
		b, err := end.Marshal()
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	return map[codec.ComponentForm][][]byte{
		codec.NoComponents:       {wire(), fixture(t, "map-user-abort")},
		codec.SingleComponent:    {result, fixture(t, "begin"), fixture(t, "unknown")},
		codec.PartialResult:      {wire(partial)},
		codec.MultipleComponents: {wire(last, last), wire(partial, last), wire(last, partial)},
	}
}

func TestInspectComponents(t *testing.T) {
	for want, frames := range inspectionVectors(t) {
		for _, data := range frames {
			got, err := codec.InspectComponents(data)
			if err != nil || got != want {
				t.Fatalf("form %v, want %v, error %v", got, want, err)
			}
			env, err := codec.ParseEnvelope(data)
			if err != nil || env.Inspect() != (codec.EnvelopeInspection{Components: want}) {
				t.Fatal(env.Inspect(), err)
			}
			if want == codec.PartialResult || want == codec.MultipleComponents {
				if _, err := env.SRISMResponse(); err != codec.ErrComponent {
					t.Fatalf("typed sentinel: %v", err)
				}
				if _, err := codec.ParseSRISMEnd(data); err != codec.ErrComponent {
					t.Fatalf("standalone sentinel: %v", err)
				}
			}
		}
	}
	for _, data := range [][]byte{nil, {0x62, 1}, make([]byte, 4097)} {
		if got, err := codec.InspectComponents(data); err != codec.ErrTCAP || got != codec.NoComponents {
			t.Fatal(got, err)
		}
	}
}

func TestInspectProposal(t *testing.T) {
	// The pinned encoder refuses to emit version 2 alone. Change only
	// the BIT STRING in a syntactically valid independent Begin.
	b := bytes.Replace(fixture(t, "begin"), []byte{0x80, 2, 7, 0x80}, []byte{0x80, 2, 6, 0x40}, 1)
	env, err := codec.ParseEnvelope(b)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := env.Procedure(); err != codec.ErrDialogue || env.Inspect() != (codec.EnvelopeInspection{Components: codec.SingleComponent, UnsupportedContext: true}) {
		t.Fatal(env.Inspect(), err)
	}
}

func FuzzInspectComponents(f *testing.F) {
	for _, frames := range inspectionVectors(f) {
		for _, wire := range frames {
			f.Add(wire)
		}
	}
	f.Add([]byte{0x62})
	f.Add(make([]byte, 4097))
	f.Fuzz(func(t *testing.T, data []byte) {
		form, err := codec.InspectComponents(data)
		env, parseErr := codec.ParseEnvelope(data)
		if err != parseErr || form > codec.PartialResult {
			t.Fatal("inconsistent parse", form, err, parseErr)
		}
		if err != nil {
			if form != codec.NoComponents {
				t.Fatal("partial inspection on malformed input")
			}
			return
		}
		d := env.Inspect()
		if d.Components != form || d.UnsupportedContext && d.UnsupportedOperation {
			t.Fatal("inconsistent evidence", d)
		}
		if d.MissingArgument {
			if _, err := env.Procedure(); err != nil || form != codec.SingleComponent {
				t.Fatal("missing argument without a recognized Invoke", d, err)
			}
		}
		if d.UnsupportedContext || d.UnsupportedOperation {
			_, err := env.Procedure()
			if env.Kind() != codec.Begin || d.UnsupportedContext && err != codec.ErrDialogue || d.UnsupportedOperation && err != codec.ErrComponent {
				t.Fatal(d, err)
			}
		}
	})
}
