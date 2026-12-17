// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Synthetic backward sequences, invalid envelopes and strict direct compatibility.
// SPDX-AI-Date: 2026-12-16

package codec_test

import (
	"bytes"
	"testing"

	"github.com/skill215/mapkit/codec"
)

const peerID codec.TransactionID = "\x00\xbe\x01"

var backward = map[string]codec.SRISMResponse{
	"continue":        {Kind: codec.Continue, OTID: peerID, DTID: tid, Accept: true},
	"continue-result": {Kind: codec.Continue, OTID: peerID, DTID: tid, Accept: true, InvokeID: 7, Reply: success().Reply},
	"continue-error":  {Kind: codec.Continue, OTID: peerID, DTID: tid, Accept: true, InvokeID: 7, Reply: unknown().Reply},
	"followup-result": {Kind: codec.Continue, OTID: peerID, DTID: tid, InvokeID: 7, Reply: success().Reply},
	"continued-end":   {Kind: codec.End, DTID: tid, InvokeID: 7, Reply: success().Reply},
	"empty-end":       {Kind: codec.End, DTID: tid},
}

func decodeResponse(data []byte) (codec.SRISMResponse, error) {
	e, err := codec.ParseEnvelope(data)
	if err != nil {
		return codec.SRISMResponse{}, err
	}
	return e.SRISMResponse()
}

func TestContinuedFixtures(t *testing.T) {
	for name, want := range backward {
		t.Run(name, func(t *testing.T) {
			wire := fixture(t, name)
			encoded, err := want.Marshal()
			if err != nil || !bytes.Equal(encoded, wire) {
				t.Fatalf("encode %x, %v", encoded, err)
			}
			if _, err := codec.ParseSRISMEnd(wire); err == nil {
				t.Fatal("accepted as a direct reply")
			}
			for i := range wire {
				if _, err := codec.ParseEnvelope(wire[:i]); err == nil {
					t.Fatalf("accepted prefix %d", i)
				}
			}
			if _, err := codec.ParseEnvelope(append(wire, 0)); err == nil {
				t.Fatal("accepted trailing byte")
			}
			env, err := codec.ParseEnvelope(wire)
			clear(wire)
			if err != nil || env.Kind() != want.Kind || env.OTID() != want.OTID || env.DTID() != want.DTID {
				t.Fatalf("envelope %v, %v", env.Kind(), err)
			}
			if _, err := env.SRISMBegin(); err != codec.ErrTCAP {
				t.Fatal("accepted a backward message as Begin")
			}
			if got, err := env.SRISMResponse(); err != nil || got != want {
				t.Fatalf("decode %+v, %v", got, err)
			}
		})
	}
}

func TestInvalidContinue(t *testing.T) {
	for _, tc := range []struct {
		name, from, to string
		want           error
	}{
		{"wrong context", "001403", "001503", codec.ErrDialogue},
		{"user diagnostic", "a305a103020100", "a305a103020101", codec.ErrDialogue},
		{"provider diagnostic", "a305a103020100", "a305a203020100", codec.ErrDialogue},
		{"rejected", "a203020100", "a203020101", codec.ErrTCAP},
		{"version", "80020780", "80020700", codec.ErrTCAP},
		{"wrong operation", "02012d", "02012e", codec.ErrComponent},
		{"partial result", "a21d02", "a71d02", codec.ErrComponent},
		{"invalid parameter", "810591", "810592", codec.ErrParameter},
		{"missing OTID", "480300", "490300", codec.ErrTCAP},
		{"missing DTID", "490400", "480400", codec.ErrTCAP},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b := bytes.Replace(fixture(t, "continue-result"), unhex(t, tc.from), unhex(t, tc.to), 1)
			if _, err := decodeResponse(b); err != tc.want {
				t.Fatalf("got %v, want %v", err, tc.want)
			}
		})
	}
	for _, v := range []codec.SRISMResponse{
		{Kind: codec.Begin, DTID: tid},
		{Kind: codec.End, OTID: peerID, DTID: tid},
		{Kind: codec.Continue, DTID: tid},
		{Kind: codec.Continue, OTID: "12345", DTID: tid},
		{Kind: codec.Continue, OTID: peerID},
		{Kind: codec.Continue, OTID: peerID, DTID: tid, InvokeID: 1},
		{Kind: codec.Continue, OTID: peerID, DTID: tid, Reply: (*codec.SRISMResult)(nil)},
	} {
		if _, err := v.Marshal(); err == nil {
			t.Fatalf("encoded %+v", v)
		}
	}
}

func TestContinueInvokeID(t *testing.T) {
	for _, id := range []int8{-128, 0, 127} {
		v := backward["continue-error"]
		v.InvokeID = id
		wire, err := v.Marshal()
		if err != nil {
			t.Fatal(err)
		}
		if got, err := decodeResponse(wire); err != nil || got != v {
			t.Fatalf("decode %+v, %v", got, err)
		}
	}
}
