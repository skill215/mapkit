// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Malformed TPDUs, limits, concurrent ownership and fuzz properties.
// SPDX-AI-Date: 2026-12-16

package sms_test

import (
	"bytes"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/skill215/mapkit/sms"
)

func TestMalformed(t *testing.T) {
	for _, tc := range []struct {
		dir  sms.Direction
		wire string
	}{
		{0, submitHello}, {sms.MO, "02"}, {sms.MT, "03"},
		{sms.MO, submitHello + "00"}, {sms.MT, deliverHello + "00"},
		{sms.MO, "010004112143000000"},   // missing TOA extension bit
		{sms.MO, "0100049121f3000000"},   // embedded filler
		{sms.MO, "010004912143002000"},   // compressed DCS
		{sms.MO, "0100049121430000011b"}, // dangling escape
		{sms.MO, "010004912143000802dc00"},
		{sms.MO, "010004912143000804d800dc00"},
		{sms.MO, "010004912143000801ff"},
		{sms.MT, "040491214300006231612143650000"}, // month 13
		{sms.MO, "41000491214300040403000301"},     // truncated IE
		{sms.MO, "410004912143000406050003010200"}, // sequence zero
		{sms.MO, "410004912143000406050003010203"},
		{sms.MO, "41000491214300040b0a00030102010003010202"},
		{sms.MO, "41000491214300000403240101"},       // language shift
		{sms.MO, "410004912143000006050003010201"},   // six UDH octets need seven septets
		{sms.MO, "09000491214300000200000000000000"}, // enhanced zero seconds
	} {
		if p, err := sms.Parse(tc.dir, unhex(t, tc.wire)); err == nil || p.Direction() != 0 {
			t.Errorf("accepted %s", tc.wire)
		}
	}
	if _, err := (sms.TPDU{}).Decode(); err == nil {
		t.Fatal("zero TPDU")
	}
	if _, err := sms.Parse(sms.MT, make([]byte, 165)); err != sms.ErrSize {
		t.Fatal(err)
	}
}

func TestRejectedFields(t *testing.T) {
	for _, f := range []sms.Fields{
		{Address: number}, {Direction: sms.MO}, {Direction: sms.MT, Address: number},
		{Direction: sms.MT, Address: number, Timestamp: stamp, Reference: 1},
		{Direction: sms.MT, Address: number, Timestamp: stamp.Add(time.Nanosecond)},
		{Direction: sms.MT, Address: number, Timestamp: stamp.In(time.FixedZone("", 1))},
		{Direction: sms.MO, Address: number, Timestamp: stamp},
		{Direction: sms.MO, Address: number, MoreMessages: true},
		{Direction: sms.MO, Address: number, ConcatRef: 256},
		{Direction: sms.MO, Address: sms.Address{TOA: 0x91, Value: "+123"}},
		{Direction: sms.MO, Address: sms.Address{TOA: 0xd1, Value: "Test"}},
		{Direction: sms.MO, Address: sms.Address{TOA: 0x91, Value: strings.Repeat("1", 21)}},
		{Direction: sms.MO, Address: number, Header: []sms.Element{{ID: 8}}},
		{Direction: sms.MO, Address: number, Header: []sms.Element{{ID: 0x25}}},
		{Direction: sms.MO, Address: number, Header: []sms.Element{{ID: 0x80, Data: make([]byte, 138)}}},
		{Direction: sms.MO, Address: number, Validity: sms.Validity{Format: sms.Absolute}},
		{Direction: sms.MO, Address: number, Validity: sms.Validity{Format: sms.Relative, Duration: 6 * time.Minute}},
		{Direction: sms.MO, Address: number, Validity: sms.Validity{Duration: time.Hour}},
		{Direction: sms.MO, Address: number, Validity: sms.Validity{Format: sms.Enhanced, Indicator: 0x80}},
	} {
		if p, err := f.EncodeText("test"); err == nil || p != nil {
			t.Errorf("accepted %+v", f)
		}
	}
	for _, tc := range []struct {
		coding sms.DCS
		body   string
	}{
		{sms.GSM7, "\xff"}, {sms.GSM7, "☃"}, {sms.UCS2, "😀"}, {sms.Binary, "abc"}, {12, "abc"}, {0x20, "abc"},
	} {
		f := sms.Fields{Direction: sms.MO, Address: number, DCS: tc.coding}
		if _, err := f.EncodeText(tc.body); !errors.Is(err, sms.ErrCoding) {
			t.Fatal(err)
		}
	}
	f := sms.Fields{Direction: sms.MO, Address: number}
	if _, err := f.EncodeBinary(nil); err != sms.ErrCoding {
		t.Fatal(err)
	}
	f.DCS = sms.Binary
	if parts, err := f.EncodeBinary(make([]byte, 255*134)); err != nil || len(parts) != 255 {
		t.Fatal("last permitted part", err)
	}
	if parts, err := f.EncodeBinary(make([]byte, 255*134+1)); err != sms.ErrSize || parts != nil {
		t.Fatal("segment overflow", err)
	}
}

func TestConcurrentEncoding(t *testing.T) {
	f := sms.Fields{Direction: sms.MO, Address: number, Reference: 254, ConcatRef: 12, Header: []sms.Element{{ID: 0x80, Data: []byte{3}}}}
	text := strings.Repeat("a", 300)
	want, err := f.EncodeText(text)
	if err != nil {
		t.Fatal(err)
	}
	var group sync.WaitGroup
	for range 16 {
		group.Go(func() {
			parts, err := f.EncodeText(text)
			if err != nil || len(parts) != len(want) {
				t.Error("inconsistent split", err)
				return
			}
			for i, p := range parts {
				if !bytes.Equal(p.Bytes(), want[i].Bytes()) {
					t.Error("shared counter")
				}
				s, err := want[i].Decode()
				if err != nil || s.Header[0].Data[0] != 3 {
					t.Error("aliased field", err)
					return
				}
				s.Header[0].Data[0] = 0
			}
		})
	}
	group.Wait()
}

func FuzzTPDU(f *testing.F) {
	for _, v := range []string{submitHello, deliverHello, binarySubmit, ucsDeliver, "410004912143000407050003010201aa", "0900049121430000425a000000000000"} {
		f.Add(unhex(f, v))
	}
	f.Fuzz(func(t *testing.T, raw []byte) {
		accepted := 0
		for _, d := range []sms.Direction{sms.MT, sms.MO} {
			p, err := sms.Parse(d, raw)
			if err != nil {
				continue
			}
			accepted++
			s, err := p.Decode()
			if err != nil || s.Direction != d || !bytes.Equal(p.Bytes(), raw) || accepted > 1 {
				t.Fatal("unstable decoding")
			}
		}
	})
}
