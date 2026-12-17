// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Negative tests for valid TCAP envelopes outside the direct SRI-SM profile.
// SPDX-AI-Date: 2026-12-16

package codec_test

import (
	"errors"
	"testing"

	"github.com/gomaja/go-asn1-tcap"

	"github.com/skill215/mapkit/codec"
)

// Mutate the enclosing structure and let TCAP update the lengths. Each
// case must reach the profile check, including a malformed MAP parameter.
func TestBeginStructure(t *testing.T) {
	cases := []struct {
		name string
		edit func(*tcap.Begin)
		want error
	}{
		{"missing AARQ", func(b *tcap.Begin) { b.Dialogue = nil }, codec.ErrDialogue},
		{"missing invoke", func(b *tcap.Begin) { b.Components = nil }, codec.ErrComponent},
		{"second invoke", func(b *tcap.Begin) { b.Components = append(b.Components, b.Components[0]) }, codec.ErrComponent},
		{"linked invoke", func(b *tcap.Begin) { id := int64(2); b.Components[0].Invoke.LinkedID = &id }, codec.ErrComponent},
		{"global code", func(b *tcap.Begin) { b.Components[0].Invoke.OpCode = tcap.GlobalCode("1.2.45") }, codec.ErrComponent},
		{"missing argument", func(b *tcap.Begin) { b.Components[0].Invoke.Parameter = nil }, codec.ErrParameter},
		{"nonempty guidance indicator", func(b *tcap.Begin) {
			i := b.Components[0].Invoke
			i.Parameter[1] += 3
			i.Parameter = append(i.Parameter, 0x8b, 1, 0)
		}, codec.ErrParameter},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			m, err := tcap.Parse(fixture(t, "begin"))
			if err != nil {
				t.Fatal(err)
			}
			tc.edit(m.(*tcap.Begin))
			wire, err := m.Marshal()
			if err != nil {
				t.Fatal(err)
			}
			if _, err = codec.ParseSRISMBegin(wire); !errors.Is(err, tc.want) {
				t.Fatalf("got %v, want %v", err, tc.want)
			}
		})
	}
}

func TestEndStructure(t *testing.T) {
	cases := []struct {
		name, frame string
		edit        func(*tcap.End)
		want        error
	}{
		{"missing AARE", "result", func(e *tcap.End) { e.Dialogue = nil }, codec.ErrDialogue},
		{"bare End", "result", func(e *tcap.End) { e.Components = nil }, codec.ErrComponent},
		{"two replies", "result", func(e *tcap.End) { e.Components = append(e.Components, e.Components[0]) }, codec.ErrComponent},
		{"empty acknowledgement", "result", func(e *tcap.End) { e.Components[0].ReturnResultLast.Result = nil }, codec.ErrComponent},
		{"malformed result data", "result", func(e *tcap.End) { e.Components[0].ReturnResultLast.Result.Parameter = []byte{0x30, 0} }, codec.ErrParameter},
		{"conflicting IMS and GPRS", "result", func(e *tcap.End) {
			r := e.Components[0].ReturnResultLast.Result
			r.Parameter[1] += 4
			r.Parameter[13] += 4
			r.Parameter = append(r.Parameter, 0x85, 0, 0x8b, 0)
		}, codec.ErrParameter},
		{"invalid error data", "unknown", func(e *tcap.End) { e.Components[0].ReturnError.Parameter = []byte{5, 0} }, codec.ErrParameter},
		{"duplicate diagnostic", "unknown", func(e *tcap.End) { e.Components[0].ReturnError.Parameter = []byte{0x30, 6, 10, 1, 0, 10, 1, 1} }, codec.ErrParameter},
		{"empty sequence", "unknown", func(e *tcap.End) { e.Components[0].ReturnError.Parameter = []byte{0x30, 0} }, nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			m, err := tcap.Parse(fixture(t, tc.frame))
			if err != nil {
				t.Fatal(err)
			}
			tc.edit(m.(*tcap.End))
			wire, err := m.Marshal()
			if err != nil {
				t.Fatal(err)
			}
			got, err := codec.ParseSRISMEnd(wire)
			if !errors.Is(err, tc.want) {
				t.Fatalf("got %v, want %v", err, tc.want)
			}
			want := unknown()
			want.Reply = codec.UnknownSubscriber{Parameter: codec.Some(codec.UnknownSubscriberParam{})}
			if tc.want == nil && got != want {
				t.Fatalf("got %+v", got)
			}
		})
	}
}
