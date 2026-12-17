// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Offline single and concatenated TPDU encoding, parsing and decoding benchmarks.
// SPDX-AI-Date: 2026-12-16

package sms_test

import (
	"strings"
	"testing"

	"github.com/skill215/mapkit/sms"
)

func BenchmarkTPDU(b *testing.B) {
	mt := sms.Fields{Direction: sms.MT, Address: number, Timestamp: stamp, ConcatRef: 42}
	for _, n := range []int{160, 161} {
		text := strings.Repeat("a", n)
		count := 1
		name := "Deliver160"
		if n == 161 {
			count = 2
			name = "Deliver161"
		}
		b.Run(name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				parts, err := mt.EncodeText(text)
				if err != nil || len(parts) != count {
					b.Fatal("encoding failed", err)
				}
			}
		})
	}
	b.Run("ParseSubmit", func(b *testing.B) {
		raw := unhex(b, submitHello)
		b.ReportAllocs()
		for b.Loop() {
			p, err := sms.Parse(sms.MO, raw)
			if err != nil || p.Direction() != sms.MO {
				b.Fatal("parsing failed", err)
			}
		}
	})
	b.Run("DecodeDeliver", func(b *testing.B) {
		p, err := sms.Parse(sms.MT, unhex(b, ucsDeliver))
		if err != nil {
			b.Fatal(err)
		}
		b.ReportAllocs()
		for b.Loop() {
			s, err := p.Decode()
			if err != nil || s.Text != "AΩ" {
				b.Fatal("decoding failed", err)
			}
		}
	})
}
