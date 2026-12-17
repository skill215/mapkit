// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Abort and Reject fixtures, reason bounds, optional identifier and diagnostic validation.
// SPDX-AI-Date: 2026-12-16

package codec_test

import (
	"bytes"
	"reflect"
	"testing"

	"github.com/gomaja/go-asn1-tcap"
	"github.com/skill215/mapkit/codec"
)

var aborts = map[string]codec.AbortCause{
	"user-abort":         codec.UserAbort{},
	"provider-abort":     codec.ProviderAbort{Source: codec.DialogueProvider},
	"p-abort":            codec.ProviderAbort{Source: codec.TransactionProvider, Cause: 4},
	"map-user-abort":     codec.UserAbort{Reason: codec.UserResourceLimitation},
	"map-provider-abort": codec.ProviderAbort{Source: codec.MAPProvider, Cause: 1},
	"refusal":            codec.DialogueRefusal{Diagnostic: 2, AlternativeVersion: 2},
}

var rejects = map[string]codec.SRISMResponse{
	"reject": {Kind: codec.End, DTID: tid, Accept: true, Reject: &codec.ComponentReject{
		HasInvokeID: true, InvokeID: 7, Problem: codec.Problem{Class: codec.InvokeProblem, Code: 1}}},
	"reject-null": {Kind: codec.Continue, DTID: tid, OTID: peerID, Accept: true, Reject: &codec.ComponentReject{
		Problem: codec.Problem{Class: codec.GeneralProblem}}},
}

func decodeAbort(data []byte) (codec.AbortMessage, error) {
	env, err := codec.ParseEnvelope(data)
	if err != nil {
		return codec.AbortMessage{}, err
	}
	return env.Abort()
}

func TestFailureFixtures(t *testing.T) {
	check := func(name string, encoded []byte, err error) []byte {
		t.Helper()
		data := fixture(t, name)
		if err != nil || !bytes.Equal(encoded, data) {
			t.Fatalf("%s encoded %x, %v", name, encoded, err)
		}
		for i := range data {
			if _, err := codec.ParseEnvelope(data[:i]); err == nil {
				t.Fatalf("%s prefix %d", name, i)
			}
		}
		if _, err := codec.ParseSRISMEnd(data); err == nil {
			t.Fatalf("%s accepted as a direct MAP reply", name)
		}
		return data
	}
	for name, cause := range aborts {
		want := codec.AbortMessage{DTID: tid, Cause: cause}
		b, err := want.Marshal()
		data := check(name, b, err)
		env, err := codec.ParseEnvelope(data)
		clear(data)
		if err != nil || env.Kind() != codec.Abort || env.DTID() != tid || env.OTID() != "" {
			t.Fatal(name, err)
		}
		got, err := env.Abort()
		if err != nil || got != want {
			t.Fatalf("%s: %#v %v", name, got, err)
		}
		if _, err := env.SRISMResponse(); err != codec.ErrTCAP {
			t.Fatal("Abort parsed as component")
		}
	}
	for name, want := range rejects {
		b, err := want.Marshal()
		got, err := decodeResponse(check(name, b, err))
		if err != nil || !reflect.DeepEqual(got, want) {
			t.Fatalf("%s: %+v %v", name, got, err)
		}
	}
}

func TestAbortVariants(t *testing.T) {
	for _, c := range []codec.AbortCause{
		codec.UserAbort{Reason: codec.UserSpecificReason},
		codec.UserAbort{Reason: codec.ResourceUnavailable, Detail: 1},
		codec.UserAbort{Reason: codec.ProcedureCancellation, Detail: 6},
		codec.ProviderAbort{Source: codec.TransactionProvider},
		codec.ProviderAbort{Source: codec.MissingDialogue},
		codec.ProviderAbort{Source: codec.MAPProvider},
		codec.DialogueRefusal{Provider: true, Diagnostic: 2},
		codec.DialogueRefusal{Diagnostic: 2, AlternativeVersion: 1},
		codec.DialogueRefusal{Diagnostic: 1, HasReason: true, Reason: 2},
		codec.DialogueRefusal{HasReason: true},
		codec.DialogueRefusal{},
	} {
		want := codec.AbortMessage{DTID: "\x00", Cause: c}
		b, err := want.Marshal()
		if err != nil {
			t.Fatalf("encode %#v: %v", c, err)
		}
		got, err := decodeAbort(b)
		if err != nil || got != want {
			t.Fatalf("decode %#v: %#v %v", c, got, err)
		}
	}
	for _, c := range []codec.AbortCause{
		nil, (*codec.UserAbort)(nil), (*codec.ProviderAbort)(nil), (*codec.DialogueRefusal)(nil),
		codec.UserAbort{Detail: 1}, codec.UserAbort{Reason: codec.ProcedureCancellation, Detail: 7},
		codec.UserAbort{Reason: codec.ResourceUnavailable, Detail: 2}, codec.UserAbort{Reason: 100},
		codec.ProviderAbort{Source: codec.TransactionProvider, Cause: 5}, codec.ProviderAbort{Cause: 1},
		codec.ProviderAbort{Source: codec.MAPProvider, Cause: 2}, codec.ProviderAbort{Source: 99},
		codec.DialogueRefusal{Diagnostic: 3}, codec.DialogueRefusal{Provider: true, Diagnostic: 1},
		codec.DialogueRefusal{AlternativeVersion: 2}, codec.DialogueRefusal{Diagnostic: 2, AlternativeVersion: 3},
		codec.DialogueRefusal{Reason: 1}, codec.DialogueRefusal{HasReason: true, Reason: 3},
	} {
		if _, err := (codec.AbortMessage{DTID: tid, Cause: c}).Marshal(); err != codec.ErrDialogue {
			t.Fatalf("accepted %#v: %v", c, err)
		}
	}
}

func TestRejectClassesAndPresence(t *testing.T) {
	for class, max := range map[codec.ProblemClass]uint8{
		codec.GeneralProblem: 2, codec.InvokeProblem: 7, codec.ReturnResultProblem: 2, codec.ReturnErrorProblem: 4,
	} {
		for code := uint8(0); code <= max; code++ {
			for _, id := range []int8{-128, 0, 127} {
				r := codec.ComponentReject{Problem: codec.Problem{Class: class, Code: code}, HasInvokeID: true, InvokeID: id}
				want := codec.SRISMResponse{Kind: codec.End, DTID: tid, Reject: &r}
				b, err := want.Marshal()
				if err != nil {
					t.Fatal(err)
				}
				got, err := decodeResponse(b)
				if err != nil || !reflect.DeepEqual(got, want) {
					t.Fatalf("%+v: %+v %v", r, got, err)
				}
			}
		}
		r := codec.ComponentReject{Problem: codec.Problem{Class: class, Code: max + 1}}
		if _, err := (codec.SRISMResponse{Kind: codec.End, DTID: tid, Reject: &r}).Marshal(); err != codec.ErrComponent {
			t.Fatal("invalid code")
		}
	}
	for _, r := range []codec.SRISMResponse{
		{Kind: codec.End, DTID: tid, Reject: &codec.ComponentReject{}},
		{Kind: codec.End, DTID: tid, Reply: codec.UnknownSubscriber{}, Reject: rejects["reject"].Reject},
		{Kind: codec.End, DTID: tid, InvokeID: 7, Reject: rejects["reject"].Reject},
		{Kind: codec.End, DTID: tid, Reject: &codec.ComponentReject{InvokeID: 7, Problem: codec.Problem{Class: codec.GeneralProblem}}},
	} {
		if _, err := r.Marshal(); err != codec.ErrComponent {
			t.Fatal("ambiguous component")
		}
	}
}

func TestInvalidFailureDiagnostics(t *testing.T) {
	for _, tc := range []struct{ name, from, to string }{
		{"user-abort", "800100", "800102"},
		{"provider-abort", "800101", "8001ff"},
		{"p-abort", "4a0104", "4a0105"},
		{"map-user-abort", "04000001010101", "04000001010102"},
		{"map-user-abort", "a4028100", "a4028500"},
		{"map-provider-abort", "a5030a0101", "a5030a0102"},
		{"refusal", "a203020101", "a203020100"},
		{"refusal", "001402", "001502"},
		{"refusal", "a305a103020102", "a305a103020101"},
	} {
		b := fixture(t, tc.name)
		b = bytes.Replace(b, unhex(t, tc.from), unhex(t, tc.to), 1)
		if _, err := decodeAbort(b); err == nil {
			t.Fatalf("accepted %s %s", tc.name, tc.to)
		}
	}
	for _, s := range []string{
		"670a49040012a0074a020104",
		"671149040012a0074a09010000000000000004",
	} {
		if _, err := decodeAbort(unhex(t, s)); err == nil {
			t.Fatal("narrowed P-Abort")
		}
	}
	for _, s := range []string{
		"641149040012a0076c09a40702010781020101",
		"641849040012a0076c10a40e0201078109010000000000000001",
	} {
		if _, err := decodeResponse(unhex(t, s)); err == nil {
			t.Fatal("narrowed problem")
		}
	}
	msg, err := tcap.Parse(fixture(t, "reject"))
	if err != nil {
		t.Fatal(err)
	}
	e := msg.(*tcap.End)
	e.Components = append(e.Components, e.Components[0])
	b, err := e.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := decodeResponse(b); err != codec.ErrComponent {
		t.Fatal("multiple Rejects accepted")
	}
}

// Strip only the operation TLV, preserving the argument or result and
// all outer lengths. An absent operation must never default to SRI-SM.
func TestMissingOperationCode(t *testing.T) {
	for _, tc := range []struct {
		frame, component, shorter string
	}{
		{"begin", "6c1da11b02010702012d", "6c1aa118020107"},
		{"result", "6c1fa21d020107301802012d", "6c1ca21a0201073015"},
	} {
		b := fixture(t, tc.frame)
		b = bytes.Replace(b, unhex(t, tc.component), unhex(t, tc.shorter), 1)
		b[1] -= 3
		if len(b) != int(b[1])+2 {
			t.Fatal("bad fixture length")
		}
		if _, err := codec.ParseEnvelope(b); err != codec.ErrTCAP {
			t.Fatalf("%s: %v", tc.frame, err)
		}
	}
}
