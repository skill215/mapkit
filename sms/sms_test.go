// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Hand-assembled DELIVER and SUBMIT vectors, validity and alphabet boundaries.
// SPDX-AI-Date: 2026-12-16

package sms_test

import (
	"bytes"
	"encoding/hex"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/skill215/mapkit/sms"
)

var stamp = time.Date(2026, 12, 16, 12, 34, 56, 0, time.UTC)
var number = sms.Address{TOA: 0x91, Value: "1234"}

// These wire values were assembled independently of go-sms. The address
// occupies two semi-octet pairs. The packed septets for "hello" use 35 bits.
const submitHello = "010004912143000005e8329bfd06"
const deliverHello = "040491214300006221612143650005e8329bfd06"
const binarySubmit = "01000491214300040300ff01"
const ucsDeliver = "040491214300086221612143650004004103a9"

func unhex(t testing.TB, s string) []byte {
	t.Helper()
	b, err := hex.DecodeString(s)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestWireVectors(t *testing.T) {
	for _, tc := range []struct {
		raw  string
		dir  sms.Direction
		dcs  sms.DCS
		text string
		data []byte
	}{
		{submitHello, sms.MO, sms.GSM7, "hello", nil},
		{deliverHello, sms.MT, sms.GSM7, "hello", nil},
		{binarySubmit, sms.MO, sms.Binary, "", []byte{0, 255, 1}},
		{ucsDeliver, sms.MT, sms.UCS2, "AΩ", nil},
	} {
		raw := unhex(t, tc.raw)
		b := bytes.Clone(raw)
		p, err := sms.Parse(tc.dir, b)
		if err != nil {
			t.Fatal(tc.raw, err)
		}
		b[0] ^= 0xff
		p.Bytes()[0] ^= 0xff
		s, err := p.Decode()
		if err != nil || s.DCS != tc.dcs || s.Direction != tc.dir || s.Address != number || s.Text != tc.text || !bytes.Equal(s.Binary, tc.data) || s.Total != 0 || s.Part != 0 {
			t.Fatalf("%s decoded %+v %v", tc.raw, s, err)
		}
		if p.Direction() != tc.dir || !bytes.Equal(p.Bytes(), raw) {
			t.Fatal("alias or wrong direction")
		}
		f := sms.Fields{Direction: tc.dir, Address: number, DCS: tc.dcs}
		if tc.dir == sms.MT {
			f.Timestamp = stamp
			if !s.Timestamp.Equal(stamp) || s.MoreMessages {
				t.Fatal("SCTS or TP-MMS")
			}
		}
		var parts []sms.TPDU
		if tc.dcs == sms.Binary {
			parts, err = f.EncodeBinary(tc.data)
		} else {
			parts, err = f.EncodeText(tc.text)
		}
		if err != nil || len(parts) != 1 || !bytes.Equal(parts[0].Bytes(), raw) {
			t.Fatalf("%s encode %x %v", tc.raw, parts, err)
		}
		opposite := sms.MO
		if tc.dir == sms.MO {
			opposite = sms.MT
		}
		if _, err = sms.Parse(opposite, raw); !errors.Is(err, sms.ErrDirection) {
			t.Fatalf("wrong direction: %v", err)
		}
		for i := range raw {
			if _, err = sms.Parse(tc.dir, raw[:i]); err == nil {
				t.Fatalf("accepted prefix %d", i)
			}
		}
	}
}

func TestValidity(t *testing.T) {
	for _, tc := range []struct {
		vp            sms.Validity
		first, octets string
	}{
		{sms.Validity{}, "01", ""},
		{sms.Validity{Format: sms.Relative, Duration: 5 * time.Minute}, "11", "00"},
		{sms.Validity{Format: sms.Relative, Duration: 12 * time.Hour}, "11", "8f"},
		{sms.Validity{Format: sms.Relative, Duration: 24 * time.Hour}, "11", "a7"},
		{sms.Validity{Format: sms.Relative, Duration: 63 * 7 * 24 * time.Hour}, "11", "ff"},
		{sms.Validity{Format: sms.Absolute, Time: stamp}, "19", "62216121436500"},
		{sms.Validity{Format: sms.Enhanced, Indicator: 0x42, Duration: 90 * time.Second}, "09", "425a0000000000"},
	} {
		f := sms.Fields{Direction: sms.MO, Address: number, Validity: tc.vp, Reference: 0xaa}
		p, err := f.EncodeText("")
		if err != nil || len(p) != 1 {
			t.Fatal(tc.vp, err)
		}
		want := unhex(t, tc.first+"aa049121430000"+tc.octets+"00")
		if !bytes.Equal(p[0].Bytes(), want) {
			t.Fatalf("got %x want %x", p[0].Bytes(), want)
		}
		s, err := p[0].Decode()
		if err != nil || s.Validity != tc.vp || s.Reference != 0xaa {
			t.Fatalf("%+v %v", s, err)
		}
	}
}

func TestAlphanumericAndFlags(t *testing.T) {
	f := sms.Fields{Direction: sms.MT, Address: sms.Address{TOA: 0xd0, Value: "Lab€"}, PID: 0x41, DCS: 0x11,
		Timestamp: stamp.In(time.FixedZone("", -7*3600-1800)), ReplyPath: true, StatusReport: true, LoopPrevention: true, MoreMessages: true}
	p, err := f.EncodeText("a€{}")
	if err != nil {
		t.Fatal(err)
	}
	s, err := p[0].Decode()
	_, offset := s.Timestamp.Zone()
	if err != nil || !s.Timestamp.Equal(stamp) || offset != -27000 || s.Address != f.Address || s.PID != f.PID || s.DCS != f.DCS || !s.ReplyPath || !s.StatusReport || !s.MoreMessages || !s.LoopPrevention || s.Text != "a€{}" {
		t.Fatalf("%+v %v", s, err)
	}
}

func TestSegmentBoundaries(t *testing.T) {
	for _, tc := range []struct {
		dcs                 sms.DCS
		char                string
		single, short, wide int
	}{
		{sms.GSM7, "a", 160, 153, 152},
		{sms.UCS2, "\u754c", 70, 67, 66},
		{sms.Binary, "\xff", 140, 134, 133},
	} {
		for _, wide := range []bool{false, true} {
			f := sms.Fields{Direction: sms.MO, Address: number, DCS: tc.dcs, Reference: 255, Concat16: wide, StatusReport: true, RejectDuplicates: true}
			limit := tc.short
			if wide {
				f.ConcatRef = 0x1234
				limit = tc.wide
			}
			for _, n := range []int{0, tc.single, tc.single + 1, limit * 2, limit*2 + 1} {
				payload := strings.Repeat(tc.char, n)
				var parts []sms.TPDU
				var err error
				if tc.dcs == sms.Binary {
					parts, err = f.EncodeBinary([]byte(payload))
				} else {
					parts, err = f.EncodeText(payload)
				}
				want := 1
				if n > tc.single {
					want = (n + limit - 1) / limit
				}
				if err != nil || len(parts) != want {
					t.Fatalf("dcs=%d wide=%t n=%d got %d: %v", tc.dcs, wide, n, len(parts), err)
				}
				var result strings.Builder
				for i, p := range parts {
					s, err := p.Decode()
					if err != nil || s.Reference != byte(255+i) || !s.RejectDuplicates || !s.StatusReport {
						t.Fatalf("part %d: %+v %v", i, s, err)
					}
					if want == 1 {
						if s.Total != 0 || s.Part != 0 || p.Bytes()[0]&0x40 != 0 {
							t.Fatal("unwanted concatenation")
						}
					} else if s.Part != byte(i+1) || s.Total != byte(want) || s.Concat16 != wide || s.ConcatRef != f.ConcatRef {
						t.Fatal("bad concatenation metadata")
					}
					result.WriteString(s.Text)
					result.Write(s.Binary)
				}
				if result.String() != payload {
					t.Fatal("segment payload changed")
				}
			}
		}
	}
}

func TestHeaderOnlySeptetLength(t *testing.T) {
	// A six-octet concatenation header takes seven septets including
	// its fill bit, even with no text following it.
	raw := unhex(t, "41000491214300000705000301020100")
	p, err := sms.Parse(sms.MO, raw)
	if err != nil {
		t.Fatal(err)
	}
	s, err := p.Decode()
	if err != nil || s.Text != "" || s.Part != 1 || s.Total != 2 || s.ConcatRef != 1 {
		t.Fatal("header-only segment", err)
	}
}

func TestEscapeAndUDH(t *testing.T) {
	f := sms.Fields{Direction: sms.MT, Address: number, Timestamp: stamp, ConcatRef: 7}
	body := strings.Repeat("a", 152) + "€" + strings.Repeat("b", 7)
	p, err := f.EncodeText(body)
	if err != nil || len(p) != 2 {
		t.Fatal(err)
	}
	a, err := p[0].Decode()
	if err != nil || len(a.Text) != 152 || a.ConcatRef != 7 {
		t.Fatal("split escape", err)
	}
	b, err := p[1].Decode()
	if err != nil || a.Text+b.Text != body {
		t.Fatal("escape changed", err)
	}
	f.Header = []sms.Element{{ID: 0x05, Data: []byte{0x12, 0x34, 0xab, 0xcd}}, {ID: 0x80, Data: []byte{1}}}
	f.DCS = sms.Binary
	data := bytes.Repeat([]byte{9}, 131)
	p, err = f.EncodeBinary(data)
	if err != nil || len(p) != 2 {
		t.Fatal(err)
	}
	f.Header[0].Data[0] = 0
	data[0] = 0
	for _, part := range p {
		for range 2 {
			s, err := part.Decode()
			if err != nil || len(s.Header) != 2 || s.Header[0].Data[0] != 0x12 || s.Header[1].ID != 0x80 || s.Binary[0] != 9 {
				t.Fatal("UDH or data alias", err)
			}
			s.Header[0].Data[0] = 0
			s.Binary[0] = 0
		}
	}
}
