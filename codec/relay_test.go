// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Independent relay CHOICE and SignalInfo fixtures, ownership and fuzz checks.
// SPDX-AI-Date: 2026-12-16

package codec_test

import (
	"bytes"
	"testing"

	"github.com/skill215/mapkit/codec"
	"github.com/skill215/mapkit/sms"
)

func TestRelayAddressChoices(t *testing.T) {
	// TS 29.002 V17.3.0 section 17.7.6. Hand-built IMPLICIT tags
	// and low-nibble-first TBCD. A zero LMSI is present in this fixture.
	sc := codec.Some(codec.Address{Digits: "12345"})
	national, err := codec.NewAddressType(2, 1)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		d   codec.SMRPDA
		raw []byte
	}{
		{codec.SMRPDA{IMSI: codec.Some("001010123456789")}, []byte{0x80, 8, 0, 1, 1, 0x21, 0x43, 0x65, 0x87, 0xf9}},
		{codec.SMRPDA{LMSI: codec.Some([4]byte{})}, []byte{0x81, 4, 0, 0, 0, 0}},
		{codec.SMRPDA{ServiceCentre: sc}, []byte{0x84, 4, 0x91, 0x21, 0x43, 0xf5}},
		{codec.SMRPDA{NoAddress: true}, []byte{0x85, 0}},
	} {
		d, err := codec.ParseSMRPDA(tc.raw)
		if err != nil || d != tc.d || !d.Present() {
			t.Fatalf("destination %x: %+v %v", tc.raw, d, err)
		}
		b, err := tc.d.MarshalBER()
		if err != nil || !bytes.Equal(b, tc.raw) {
			t.Fatalf("destination %x %v", b, err)
		}
	}
	for _, tc := range []struct {
		o   codec.SMRPOA
		raw []byte
	}{
		{codec.SMRPOA{MSISDN: codec.Some(codec.Address{Digits: "1234", Type: national})}, []byte{0x82, 3, 0xa1, 0x21, 0x43}},
		{codec.SMRPOA{ServiceCentre: sc}, []byte{0x84, 4, 0x91, 0x21, 0x43, 0xf5}},
		{codec.SMRPOA{NoAddress: true}, []byte{0x85, 0}},
	} {
		o, err := codec.ParseSMRPOA(tc.raw)
		if err != nil || o != tc.o || !o.Present() {
			t.Fatalf("originator %x: %+v %v", tc.raw, o, err)
		}
		b, err := tc.o.MarshalBER()
		if err != nil || !bytes.Equal(b, tc.raw) {
			t.Fatalf("originator %x %v", b, err)
		}
	}
}

func TestRelayRejects(t *testing.T) {
	if (codec.SMRPDA{}).Present() || (codec.SMRPOA{}).Present() || (codec.SMRPUI{}).Present() {
		t.Fatal("absent fields")
	}
	for _, d := range []codec.SMRPDA{
		{}, {IMSI: codec.Some("123")}, {IMSI: codec.Some("001010"), NoAddress: true},
		{ServiceCentre: codec.Some(codec.Address{})}, {LMSI: codec.Some([4]byte{}), NoAddress: true},
	} {
		if _, err := d.MarshalBER(); err != codec.ErrParameter {
			t.Fatal("invalid DA", err)
		}
	}
	for _, o := range []codec.SMRPOA{
		{}, {MSISDN: codec.Some(codec.Address{})}, {ServiceCentre: codec.Some(codec.Address{Digits: "123"}), NoAddress: true},
	} {
		if _, err := o.MarshalBER(); err != codec.ErrParameter {
			t.Fatal("invalid OA", err)
		}
	}
	for _, raw := range [][]byte{nil, {0x85, 1, 0}, {0x85, 0, 0x85, 0}, {0x83, 0}, {0x84, 2, 0x11, 0x21}, {0x84, 2, 0x91, 0xea}, {0x81, 3, 0, 0, 0}, {0x80, 3, 0x21, 0x43, 0x5f}} {
		if _, err := codec.ParseSMRPDA(raw); err != codec.ErrParameter {
			t.Errorf("accepted DA %x", raw)
		}
		if _, err := codec.ParseSMRPOA(raw); err != codec.ErrParameter {
			t.Errorf("accepted OA %x", raw)
		}
	}
	if _, err := codec.ParseSMRPDA([]byte{0x82, 2, 0x91, 0x21}); err == nil {
		t.Fatal("MSISDN in DA")
	}
	if _, err := codec.ParseSMRPOA([]byte{0x81, 4, 1, 2, 3, 4}); err == nil {
		t.Fatal("LMSI in OA")
	}
}

func TestSignalInfo(t *testing.T) {
	for _, n := range []int{0, 1, 127, 128, 200, 201} {
		v, err := codec.NewSMRPUI(make([]byte, n))
		if n == 0 || n > 200 {
			if err != codec.ErrParameter || v.Present() {
				t.Fatal("signal length", n)
			}
			continue
		}
		b, enc := v.MarshalBER()
		got, dec := codec.ParseSMRPUI(b)
		if err != nil || enc != nil || dec != nil || got != v || !got.Present() {
			t.Fatal(n, err, enc, dec)
		}
	}
	if _, err := (codec.SMRPUI{}).MarshalBER(); err != codec.ErrParameter {
		t.Fatal(err)
	}
	for _, b := range [][]byte{{4, 0}, {4, 1, 0, 0}, {4, 1}, {5, 0}} {
		if _, err := codec.ParseSMRPUI(b); err != codec.ErrParameter {
			t.Fatal("bad signal", err)
		}
	}
	raw := []byte{4, 12, 1, 0, 4, 0x91, 0x21, 0x43, 0, 4, 3, 0, 0xff, 1}
	original := bytes.Clone(raw)
	v, err := codec.ParseSMRPUI(raw)
	if err != nil {
		t.Fatal(err)
	}
	raw[2] = 0
	v.Bytes()[0] = 0
	p, err := v.TPDU(sms.MO)
	if err != nil || !bytes.Equal(p.Bytes(), original[2:]) {
		t.Fatal("TPDU ownership", err)
	}
	if _, err := v.TPDU(sms.MT); err != sms.ErrDirection {
		t.Fatal(err)
	}
	encoded, err := v.MarshalBER()
	if err != nil || !bytes.Equal(encoded, original) {
		t.Fatal("SignalInfo changed", err)
	}
}

func FuzzRelay(f *testing.F) {
	for _, v := range [][]byte{{0x80, 3, 0x21, 0x43, 0x65}, {0x81, 4, 0, 0, 0, 0}, {0x82, 2, 0x91, 0x12}, {0x84, 2, 0x91, 0x21}, {0x85, 0}, {4, 1, 1}} {
		f.Add(v)
	}
	f.Fuzz(func(t *testing.T, b []byte) {
		checkRelay(t, b, codec.ParseSMRPDA)
		checkRelay(t, b, codec.ParseSMRPOA)
		checkRelay(t, b, codec.ParseSMRPUI)
	})
}

func checkRelay[T interface {
	comparable
	MarshalBER() ([]byte, error)
}](t *testing.T, b []byte, parse func([]byte) (T, error)) {
	value, err := parse(b)
	if err != nil {
		return
	}
	wire, err := value.MarshalBER()
	if err != nil {
		t.Fatal(err)
	}
	got, err := parse(wire)
	if err != nil || got != value {
		t.Fatal("unstable relay field", err)
	}
}
