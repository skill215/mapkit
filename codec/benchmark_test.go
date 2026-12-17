// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Offline SRI-SM encoding, decoding, diagnostic and invalid-frame benchmarks.
// SPDX-AI-Date: 2026-12-16

package codec_test

import (
	"bytes"
	"testing"

	"github.com/skill215/mapkit/codec"
)

// Each operation consumes or produces one complete TCAP frame. Prepare
// the input and verify the encoder against independent bytes before timing.
func benchmarkFrame[T interface{ Marshal() ([]byte, error) }](
	b *testing.B, name, file string, decode func([]byte) (T, error),
) {
	b.Run(name, func(b *testing.B) {
		frame := fixture(b, file)
		value, err := decode(frame)
		if err != nil {
			b.Fatal(err)
		}
		got, err := value.Marshal()
		if err != nil || !bytes.Equal(got, frame) {
			b.Fatalf("fixture mismatch for %s: %v", file, err)
		}

		b.Run("Encode", func(b *testing.B) {
			b.ReportAllocs()
			b.SetBytes(int64(len(frame)))
			for b.Loop() {
				if _, err := value.Marshal(); err != nil {
					b.Fatal(err)
				}
			}
		})
		b.Run("Decode", func(b *testing.B) {
			b.ReportAllocs()
			b.SetBytes(int64(len(frame)))
			for b.Loop() {
				if _, err := decode(frame); err != nil {
					b.Fatal(err)
				}
			}
		})
	})
}

func BenchmarkSRISMCodec(b *testing.B) {
	benchmarkFrame(b, "Begin", "begin", codec.ParseSRISMBegin)
	benchmarkFrame(b, "OptionalBegin", "optional-begin", codec.ParseSRISMBegin)
	benchmarkFrame(b, "Result", "result", codec.ParseSRISMEnd)
	benchmarkFrame(b, "OptionalResult", "optional-result", codec.ParseSRISMEnd)
	benchmarkFrame(b, "ReturnError", "unknown", codec.ParseSRISMEnd)
	benchmarkFrame(b, "ContinueResult", "continue-result", decodeResponse)
	benchmarkFrame(b, "Reject", "reject", decodeResponse)
	benchmarkFrame(b, "Abort", "map-provider-abort", decodeAbort)

	// The extended result is deliberately receive-only.
	b.Run("ExtendedResult", func(b *testing.B) {
		frame := fixture(b, "extended-result")
		b.Run("Decode", func(b *testing.B) {
			b.ReportAllocs()
			b.SetBytes(int64(len(frame)))
			for b.Loop() {
				if _, err := codec.ParseSRISMEnd(frame); err != nil {
					b.Fatal(err)
				}
			}
		})
		b.Run("Inspect", func(b *testing.B) {
			b.ReportAllocs()
			b.SetBytes(int64(len(frame)))
			for b.Loop() {
				if d, err := codec.InspectSRISM(frame); err != nil || d.Count != 2 {
					b.Fatalf("unexpected omissions %d: %v", d.Count, err)
				}
			}
		})
	})
	b.Run("TruncatedBegin", func(b *testing.B) {
		frame := fixture(b, "begin")
		frame = frame[:len(frame)-1]
		b.ReportAllocs()
		for b.Loop() {
			if _, err := codec.ParseSRISMBegin(frame); err != codec.ErrTCAP {
				b.Fatalf("unexpected truncation result: %v", err)
			}
		}
	})
}
