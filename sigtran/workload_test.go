// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Concurrent route decoding, fuzz invariants and allocation benchmarks for the offline adapters.
// SPDX-AI-Date: 2026-12-16

package sigtran_test

import (
	"bytes"
	"reflect"
	"sync"
	"testing"

	"github.com/skill215/mapkit/codec"
	"github.com/skill215/mapkit/sigtran"
)

func TestConcurrentData(t *testing.T) {
	d := expected(t, "gt")
	raw := fixture(t, "data-gt")
	var wg sync.WaitGroup
	for range 16 {
		wg.Go(func() {
			b, err := d.Marshal()
			if err != nil || !bytes.Equal(b, raw) {
				t.Errorf("concurrent encode: %v", err)
				return
			}
			v, err := sigtran.ParseData(raw)
			if err != nil || !reflect.DeepEqual(v, d) {
				t.Errorf("concurrent decode: %v", err)
				return
			}
			clear(v.Message.(sigtran.UDT).Payload)
			clear(b)
		})
	}
	wg.Wait()
	if !bytes.Equal(raw, fixture(t, "data-gt")) {
		t.Fatal("modified shared input")
	}
}

func FuzzSIGTRAN(f *testing.F) {
	for _, name := range []string{"ssn", "pc", "gt", "notice"} {
		f.Add(fixture(f, "sccp-"+name))
		f.Add(fixture(f, "data-"+name))
	}
	f.Fuzz(func(t *testing.T, b []byte) {
		if m, err := sigtran.ParseSCCP(b); err == nil {
			wire, err := m.Marshal()
			if err != nil || !bytes.Equal(wire, b) {
				t.Fatal("lossy SCCP decode", err)
			}
		}
		if d, err := sigtran.ParseData(b); err == nil {
			wire, err := d.Marshal()
			if d.Ignored && err == codec.ErrIgnoredFields {
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			// M3UA padding and optional parameter order can normalize.
			if got, err := sigtran.ParseData(wire); err != nil || !reflect.DeepEqual(got, d) {
				t.Fatal("DATA round trip", err)
			}
		}
	})
}

func benchmark[T interface{ Marshal() ([]byte, error) }](b *testing.B, file string, parse func([]byte) (T, error)) {
	b.Run(file, func(b *testing.B) {
		wire := fixture(b, file)
		v, err := parse(wire)
		if err != nil {
			b.Fatal(err)
		}
		if raw, err := v.Marshal(); err != nil || !bytes.Equal(raw, wire) {
			b.Fatal("fixture mismatch", err)
		}
		b.Run("Encode", func(b *testing.B) {
			b.ReportAllocs()
			b.SetBytes(int64(len(wire)))
			for b.Loop() {
				if _, err := v.Marshal(); err != nil {
					b.Fatal(err)
				}
			}
		})
		b.Run("Decode", func(b *testing.B) {
			b.ReportAllocs()
			b.SetBytes(int64(len(wire)))
			for b.Loop() {
				if _, err := parse(wire); err != nil {
					b.Fatal(err)
				}
			}
		})
	})
}

func BenchmarkSIGTRAN(b *testing.B) {
	benchmark(b, "sccp-gt", sigtran.ParseSCCP)
	benchmark(b, "data-gt", sigtran.ParseData)
	benchmark(b, "data-notice", sigtran.ParseData)
}
