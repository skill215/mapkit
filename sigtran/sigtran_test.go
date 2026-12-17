// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Independent SCCP and M3UA DATA vectors, address limits, path filtering and negative cases.
// SPDX-AI-Date: 2026-12-16

package sigtran_test

import (
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/skill215/mapkit/codec"
	"github.com/skill215/mapkit/sigtran"
)

func fixture(t testing.TB, name string) []byte {
	t.Helper()
	b, err := os.ReadFile("testdata/" + name + ".hex")
	if err != nil {
		t.Fatal(err)
	}
	v, err := hex.DecodeString(strings.Join(strings.Fields(string(b)), ""))
	if err != nil {
		t.Fatal(err)
	}
	return v
}

func gt(ssn, tt uint8, digits string) sigtran.Address {
	return sigtran.Address{SSN: ssn, RouteOnGT: true, GlobalTitle: codec.Some(sigtran.GlobalTitle{
		Digits: digits, TranslationType: tt, NumberingPlan: 1, NatureOfAddress: 4,
	})}
}

func expected(t testing.TB, name string) sigtran.Data {
	t.Helper()
	begin := fixture(t, "../../codec/testdata/begin")
	a, b := gt(6, 0, "9990001"), gt(8, 7, "99900002")
	label := sigtran.Label{OPC: 0x123, DPC: 0x2345, NI: 2, SLS: 5}
	scope := sigtran.Scope{NetworkAppearance: codec.Some(uint32(0)), RoutingContext: codec.Some(uint32(17))}
	switch name {
	case "ssn":
		return sigtran.Data{Label: label, Message: sigtran.UDT{
			Called: sigtran.Address{SSN: 6}, Calling: sigtran.Address{SSN: 8}, Payload: begin}}
	case "pc":
		label.OPC, label.DPC, label.SLS = label.DPC, label.OPC, 15
		return sigtran.Data{Label: label, Scope: sigtran.Scope{RoutingContext: codec.Some(uint32(0))},
			Message: sigtran.UDT{
				Called:  sigtran.Address{SSN: 8, PointCode: codec.Some(uint16(0x123))},
				Calling: sigtran.Address{SSN: 6, PointCode: codec.Some(uint16(0x2345))},
				Class:   1, ReturnOnError: true, Payload: fixture(t, "../../codec/testdata/result")}}
	case "gt":
		return sigtran.Data{Label: label, Scope: scope, CorrelationID: codec.Some(uint32(0)),
			Message: sigtran.UDT{Called: a, Calling: b, ReturnOnError: true, Payload: begin}}
	case "notice":
		label.OPC, label.DPC = label.DPC, label.OPC
		return sigtran.Data{Label: label, Scope: scope,
			Message: sigtran.UDTS{Called: b, Calling: a, Cause: 4, Returned: begin}}
	default:
		t.Fatal(name)
		return sigtran.Data{}
	}
}

func TestWireVectors(t *testing.T) {
	for _, name := range []string{"ssn", "pc", "gt", "notice"} {
		t.Run(name, func(t *testing.T) {
			want := expected(t, name)
			sccp, data := fixture(t, "sccp-"+name), fixture(t, "data-"+name)
			b, err := want.Message.Marshal()
			if err != nil || !bytes.Equal(b, sccp) {
				t.Fatalf("SCCP %x %v", b, err)
			}
			m, err := sigtran.ParseSCCP(sccp)
			clear(sccp)
			if err != nil || !reflect.DeepEqual(m, want.Message) {
				t.Fatal(m, err)
			}
			wire, err := want.Marshal()
			if err != nil || !bytes.Equal(wire, data) {
				t.Fatalf("DATA %x %v", wire, err)
			}
			got, err := sigtran.ParseData(data)
			clear(data)
			if err != nil || !reflect.DeepEqual(got, want) {
				t.Fatal(got, err)
			}
		})
	}
}

func TestSingleMessageLimit(t *testing.T) {
	for name, limit := range map[string]int{"ssn": 255, "pc": 252, "gt": 242} {
		d := expected(t, name)
		u := d.Message.(sigtran.UDT)
		n, err := sigtran.MaxPayload(u.Called, u.Calling)
		if err != nil || n != limit {
			t.Fatal(name, n, err)
		}
		for _, size := range []int{1, n, n + 1} {
			u.Payload = bytes.Repeat([]byte{0xa5}, size)
			for _, msg := range []sigtran.Message{u, sigtran.UDTS{Called: u.Called, Calling: u.Calling, Returned: u.Payload}} {
				d.Message = msg
				wire, err := d.Marshal()
				if size > limit {
					if err != sigtran.ErrTooLarge || wire != nil {
						t.Fatal(name, size, err)
					}
					continue
				}
				if err != nil {
					t.Fatal(name, size, err)
				}
				got, err := sigtran.ParseData(wire)
				if err != nil || !reflect.DeepEqual(got, d) {
					t.Fatal(name, size, err)
				}
			}
		}
	}
}

func TestAddressPresenceAndCauses(t *testing.T) {
	for _, np := range []uint8{1, 6, 7} {
		for _, nai := range []uint8{0, 1, 3, 4} {
			called := sigtran.Address{RouteOnGT: true, GlobalTitle: codec.Some(sigtran.GlobalTitle{
				Digits: "001010000000042", NumberingPlan: np, NatureOfAddress: nai, TranslationType: 255,
			})}
			calling := called
			calling.SSN, calling.PointCode, calling.RouteOnGT = 7, codec.Some(uint16(0)), false
			for _, cause := range []uint8{0, 1, 2, 3, 4, 5, 6, 7, 11, 12, 13, 14} {
				m := sigtran.UDTS{Called: called, Calling: calling, Cause: cause, Returned: []byte{42}}
				wire, err := m.Marshal()
				if err != nil {
					t.Fatal(err)
				}
				got, err := sigtran.ParseSCCP(wire)
				if err != nil || !reflect.DeepEqual(got, m) {
					t.Fatal(got, err)
				}
			}
		}
	}
}

func TestRoute(t *testing.T) {
	d := expected(t, "gt")
	u := d.Message.(sigtran.UDT)
	r := sigtran.Route{OPC: d.Label.OPC, DPC: d.Label.DPC, NI: d.Label.NI, Scope: d.Scope, Called: u.Called, Calling: u.Calling}
	b := fixture(t, "data-gt")
	got, err := r.ParseUDT(b)
	if err != nil || !reflect.DeepEqual(got, u) {
		t.Fatal(got, err)
	}
	if _, err = codec.ParseSRISMBegin(got.Payload); err != nil {
		t.Fatal(err)
	}
	for _, change := range []func(*sigtran.Route){
		func(v *sigtran.Route) { v.OPC++ },
		func(v *sigtran.Route) { v.DPC++ },
		func(v *sigtran.Route) { v.NI-- },
		func(v *sigtran.Route) { v.Scope.NetworkAppearance = codec.Optional[uint32]{} },
		func(v *sigtran.Route) { v.Scope.RoutingContext = codec.Some(uint32(0)) },
		func(v *sigtran.Route) { v.Called.SSN++ },
		func(v *sigtran.Route) { v.Calling.RouteOnGT = false },
		func(v *sigtran.Route) { v.Calling.PointCode = codec.Some(uint16(0)) },
		func(v *sigtran.Route) { v.Called = gt(6, 1, "9990001") },
	} {
		bad := r
		change(&bad)
		if p, err := bad.ParseUDT(b); err != sigtran.ErrRoute || p.Payload != nil {
			t.Fatal(bad, p, err)
		}
	}
	r.OPC, r.DPC, r.Called, r.Calling = r.DPC, r.OPC, r.Calling, r.Called
	if p, err := r.ParseUDT(fixture(t, "data-notice")); err != sigtran.ErrNotice || p.Payload != nil {
		t.Fatal(p, err)
	}
	r.Calling.SSN++
	if p, err := r.ParseUDT(fixture(t, "data-notice")); err != sigtran.ErrRoute || p.Payload != nil {
		t.Fatal(p, err)
	}
}

func TestDataPaddingAndBounds(t *testing.T) {
	// Accept a declared length excluding only the last padding octet.
	raw := fixture(t, "data-ssn")
	b := bytes.Clone(raw)
	binary.BigEndian.PutUint32(b[4:], uint32(len(b)-1))
	d, err := sigtran.ParseData(b)
	if err != nil {
		t.Fatal(err)
	}
	if canonical, err := d.Marshal(); err != nil || !bytes.Equal(canonical, raw) {
		t.Fatal("padding normalization", err)
	}
	d.Label = sigtran.Label{OPC: 0x3fff, DPC: 0x3fff, NI: 3, MP: 3, SLS: 15}
	d.Scope = sigtran.Scope{NetworkAppearance: codec.Some(^uint32(0)), RoutingContext: codec.Some(^uint32(0))}
	d.CorrelationID = codec.Some(^uint32(0))
	for _, msg := range []sigtran.Message{d.Message, &sigtran.UDT{Called: sigtran.Address{SSN: 6}, Calling: sigtran.Address{SSN: 8}, Payload: []byte{1}},
		&sigtran.UDTS{Called: sigtran.Address{SSN: 8}, Calling: sigtran.Address{SSN: 6}, Returned: []byte{1}}} {
		d.Message = msg
		wire, err := d.Marshal()
		if err != nil {
			t.Fatal(err)
		}
		got, err := sigtran.ParseData(wire)
		if err != nil || got.Label != d.Label || got.Scope != d.Scope || got.CorrelationID != d.CorrelationID {
			t.Fatal(got, err)
		}
	}
}

func TestInvalidValues(t *testing.T) {
	a := sigtran.Address{SSN: 6}
	for _, bad := range []sigtran.Address{
		{}, {SSN: 6, RouteOnGT: true}, {SSN: 6, PointCode: codec.Some(uint16(16384))},
		gt(6, 0, ""), gt(6, 0, "1234567890123456"), gt(6, 0, "1a"),
		{SSN: 6, GlobalTitle: codec.Some(sigtran.GlobalTitle{Digits: "1", NumberingPlan: 2})},
		{SSN: 6, GlobalTitle: codec.Some(sigtran.GlobalTitle{Digits: "1", NumberingPlan: 1, NatureOfAddress: 2})},
	} {
		if _, err := sigtran.MaxPayload(a, bad); err != sigtran.ErrAddress {
			t.Fatal(bad, err)
		}
		if _, err := sigtran.MaxPayload(bad, a); err != sigtran.ErrAddress {
			t.Fatal(bad, err)
		}
	}
	for _, msg := range []sigtran.Message{nil, (*sigtran.UDT)(nil), (*sigtran.UDTS)(nil),
		sigtran.UDT{Called: a, Calling: a}, sigtran.UDT{Class: 2, Called: a, Calling: a, Payload: []byte{1}},
		sigtran.UDTS{Cause: 8}, sigtran.UDTS{Cause: 10}, sigtran.UDTS{Cause: 15},
	} {
		if b, err := (sigtran.Data{Message: msg}).Marshal(); err != sigtran.ErrSCCP || b != nil {
			t.Fatal(err)
		}
	}
	for _, label := range []sigtran.Label{{OPC: 16384}, {DPC: 16384}, {NI: 4}, {MP: 4}, {SLS: 16}} {
		d := expected(t, "ssn")
		d.Label = label
		if _, err := d.Marshal(); err != sigtran.ErrData {
			t.Fatal(label, err)
		}
	}
}

func TestInvalidSCCP(t *testing.T) {
	for _, name := range []string{"ssn", "pc", "gt", "notice"} {
		raw := fixture(t, "sccp-"+name)
		for i := range raw {
			if _, err := sigtran.ParseSCCP(raw[:i]); err == nil {
				t.Fatalf("accepted %s length %d", name, i)
			}
		}
		if _, err := sigtran.ParseSCCP(append(raw, 0)); err == nil {
			t.Fatal("trailing data")
		}
	}
	for _, c := range []struct {
		name string
		at   int
		v    byte
	}{
		{"gt", 0, 17}, {"gt", 1, 0x10}, {"gt", 1, 0x82}, {"gt", 2, 0}, {"gt", 3, 2}, {"gt", 4, 255},
		{"gt", 6, 0x92}, {"gt", 6, 0x0e}, {"gt", 9, 0x13}, {"gt", 10, 0x84}, {"gt", 11, 0xfa}, {"gt", 14, 0xf1},
		{"pc", 8, 0xc1}, {"ssn", 6, 2}, {"ssn", 7, 0}, {"notice", 1, 9}, {"notice", 1, 255},
	} {
		b := fixture(t, "sccp-"+c.name)
		b[c.at] = c.v
		if _, err := sigtran.ParseSCCP(b); err == nil {
			t.Fatal("accepted", c)
		}
	}
	if _, err := sigtran.ParseSCCP(make([]byte, 269)); err != sigtran.ErrTooLarge {
		t.Fatal(err)
	}
}

func TestInvalidDATA(t *testing.T) {
	raw := fixture(t, "data-gt")
	for i := range raw {
		if _, err := sigtran.ParseData(raw[:i]); err == nil {
			t.Fatal("accepted truncation", i)
		}
	}
	for _, c := range []struct {
		at int
		v  byte
	}{
		{0, 2}, {2, 2}, {3, 2}, {7, 0}, {7, 255}, {11, 1}, {19, 7}, {27, 14},
		{28, 1}, {34, 0x40}, {36, 5}, {37, 4}, {38, 4}, {39, 16}, {40, 11},
	} {
		b := bytes.Clone(raw)
		b[c.at] = c.v
		if _, err := sigtran.ParseData(b); err == nil {
			t.Fatal("accepted", c)
		}
	}
	for _, b := range [][]byte{
		append(bytes.Clone(raw), 0),
		append(bytes.Clone(raw), raw[16:24]...),
		append(bytes.Clone(raw[:8]), raw[8:24]...),
		append(append(bytes.Clone(raw[:8]), raw[16:24]...), raw[8:]...),
	} {
		binary.BigEndian.PutUint32(b[4:], uint32(len(b)))
		if _, err := sigtran.ParseData(b); err == nil {
			t.Fatal("accepted malformed DATA")
		}
	}
	if _, err := sigtran.ParseData(make([]byte, 4097)); err != sigtran.ErrTooLarge {
		t.Fatal(err)
	}
}

func TestUnknownParameter(t *testing.T) {
	raw := append(fixture(t, "data-gt"), 0xfe, 0xed, 0, 5, 1, 0, 0, 0)
	binary.BigEndian.PutUint32(raw[4:], uint32(len(raw)))
	d, err := sigtran.ParseData(raw)
	if err != nil || !d.Ignored || d.Label.OPC != 0x123 {
		t.Fatal(d, err)
	}
	if _, err = d.Marshal(); err != codec.ErrIgnoredFields {
		t.Fatal(err)
	}
	if _, err = (sigtran.Route{}).ParseUDT(raw); err != codec.ErrIgnoredFields {
		t.Fatal(err)
	}
}
