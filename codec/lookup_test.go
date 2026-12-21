// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Typed direct pairs, invalid DP and component isolation, lab omission lengths and malformed identities.
// SPDX-AI-Date: 2026-12-21

package codec_test

import (
	"bytes"
	"encoding/hex"
	"testing"

	"github.com/gomaja/go-asn1-tcap"
	"github.com/gomaja/go-asn1-tcap/gsmmap"
	"github.com/skill215/mapkit/codec"
	"github.com/skill215/mapkit/sms"
)

func TestLookupWire(t *testing.T) {
	for _, tc := range []struct {
		name  string
		value interface{ Marshal() ([]byte, error) }
	}{
		{"imsi-begin", codec.SendIMSIBegin{OTID: tid, InvokeID: 7, Request: codec.SendIMSIRequest{MSISDN: codec.Address{Digits: "99900001"}}}},
		{"imsi-result", codec.SendIMSIEnd{DTID: tid, InvokeID: 7, Reply: codec.SendIMSIResult{IMSI: "001010000000042"}}},
		{"imsi-unknown", codec.SendIMSIEnd{DTID: tid, InvokeID: 7, Reply: codec.SendIMSIUnknownSubscriber{}}},
		{"sri-begin", codec.Phase1SRISMBegin{OTID: tid, InvokeID: 7, Request: codec.Phase1SRISMRequest{MSISDN: codec.Address{Digits: "99900001"}, Priority: true, ServiceCentreAddress: codec.Address{Digits: "99900002"}}}},
		{"sri-result", codec.Phase1SRISMEnd{DTID: tid, InvokeID: 7, Reply: codec.Phase1SRISMResult{IMSI: "001010000000042", Location: codec.Phase1LocationInfoWithLMSI{MSCNumber: codec.Address{Digits: "99900003"}}}}},
		{"sri-unknown", codec.Phase1SRISMEnd{DTID: tid, InvokeID: 7, Reply: codec.Phase1SRISMUnknownSubscriber{}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			raw := fixture(t, "k13-"+tc.name)
			got, err := tc.value.Marshal()
			if err != nil || !bytes.Equal(got, raw) {
				t.Fatalf("encode: %x %v", got, err)
			}
			var v any
			switch tc.value.(type) {
			case codec.SendIMSIBegin:
				v, err = codec.ParseSendIMSIBegin(raw)
			case codec.SendIMSIEnd:
				v, err = codec.ParseSendIMSIEnd(raw)
			case codec.Phase1SRISMBegin:
				v, err = codec.ParsePhase1SRISMBegin(raw)
			case codec.Phase1SRISMEnd:
				v, err = codec.ParsePhase1SRISMEnd(raw)
			}
			if v != tc.value || err != nil {
				t.Fatal(v, err)
			}
			for i := range raw {
				rejectLookup(t, raw[:i])
			}
			rejectLookup(t, append(raw, 0))
		})
	}
	for _, id := range []int8{-128, -1, 0, 7, 55, 60, 127} {
		for width := 1; width <= 4; width++ {
			b := codec.Phase1SRISMBegin{OTID: codec.TransactionID(string(make([]byte, width))), InvokeID: id, Request: codec.Phase1SRISMRequest{MSISDN: codec.Address{Digits: "12345"}, ServiceCentreAddress: codec.Address{Digits: "123456"}}}
			raw, err := b.Marshal()
			if err != nil {
				t.Fatal(err)
			}
			if got, err := codec.ParsePhase1SRISMBegin(raw); err != nil || got != b {
				t.Fatal(id, width, got, err)
			}
		}
	}
}
func rejectLookup(t *testing.T, b []byte) {
	t.Helper()
	_, a := codec.ParseSendIMSIBegin(b)
	_, c := codec.ParsePhase1SRISMBegin(b)
	_, d := codec.ParseSendIMSIEnd(b)
	_, e := codec.ParsePhase1SRISMEnd(b)
	if a == nil || c == nil || d == nil || e == nil {
		t.Fatalf("accepted %x", b)
	}
}
func TestLookupReject(t *testing.T) {
	check := func(m tcap.Message) {
		t.Helper()
		raw, err := m.Marshal()
		if err != nil {
			t.Fatal(err)
		}
		rejectLookup(t, raw)
	}
	for _, stem := range []string{"k13-imsi-", "k13-sri-"} {
		read := func(name string) tcap.Message {
			m, err := tcap.Parse(fixture(t, stem+name))
			if err != nil {
				t.Fatal(err)
			}
			return m
		}
		for _, op := range []tcap.LocalCode{46, 99} {
			b := read("begin").(*tcap.Begin)
			b.Components[0].Invoke.OpCode = op
			check(b)
			e := read("result").(*tcap.End)
			e.Components[0].ReturnResultLast.Result.OpCode = op
			check(e)
		}
		for _, p := range [][]byte{nil, {5, 0}, {4, 2, 0x91, 0xff}, {4, 2, 0x91, 0xea}, {4, 2, 0x96, 0x21}} {
			b := read("begin").(*tcap.Begin)
			b.Components[0].Invoke.Parameter = p
			check(b)
			if len(p) == 0 {
				continue
			}
			e := read("result").(*tcap.End)
			e.Components[0].ReturnResultLast.Result.Parameter = p
			check(e)
		}
		for _, p := range [][]byte{{5, 0}, {4, 0}, {0x30, 0}} {
			e := read("unknown").(*tcap.End)
			e.Components[0].ReturnError.Parameter = p
			check(e)
		}
		e := read("unknown").(*tcap.End)
		e.Components[0].ReturnError.ErrorCode = tcap.LocalCode(6)
		check(e)
		b := read("begin").(*tcap.Begin)
		b.Components = append(b.Components, b.Components[0])
		check(b)
		b = read("begin").(*tcap.Begin)
		b.Components[0].Invoke.LinkedID = new(int64(2))
		check(b)
		for _, ac := range []tcap.OID{gsmmap.ShortMsgGatewayContextV1, gsmmap.ShortMsgGatewayContextV2, gsmmap.ShortMsgGatewayContextV3} {
			b = read("begin").(*tcap.Begin)
			b.Dialogue = &tcap.Dialogue{Request: &tcap.AARQ{ProtocolVersion: tcap.ProtocolVersion1(), ApplicationContextName: ac}}
			check(b)
			e = read("result").(*tcap.End)
			e.Dialogue = tcap.NewAcceptDialogue(ac, nil)
			check(e)
		}
		e = read("result").(*tcap.End)
		if e.Dialogue == nil {
			e.Dialogue = tcap.NewAcceptDialogue(gsmmap.ImsiRetrievalContextV2, nil)
		} else {
			e.Dialogue = nil
		}
		check(e)
	}
	b := fixture(t, "k13-sri-begin")
	for _, dp := range [][]byte{{0x6b, 0}, {0x6b, 1, 0}, {0x6b, 0, 0x6b, 0}} {
		raw := append(bytes.Clone(b[:8]), dp...)
		raw[1] += byte(len(dp))
		rejectLookup(t, append(raw, b[8:]...))
	}
	for _, idx := range []int{7, 8} {
		raw := fixture(t, "k13-sri-result")
		raw[len(raw)-idx] ^= 1
		rejectLookup(t, raw)
	}
	if _, err := (codec.SendIMSIEnd{DTID: tid, Reply: (*codec.SendIMSIUnknownSubscriber)(nil)}).Marshal(); err == nil {
		t.Fatal("nil error")
	}
}

func TestLookupMalformedAndUnknown(t *testing.T) {
	// A syntactically valid extra CHOICE arm or field cannot be ignored.
	for _, in := range []struct {
		name, extra string
		inner       bool
	}{
		{"sri-begin", "830100", false},
		{"sri-result", "820100", false},
		{"sri-result", "040400010203", true},
	} {
		b := fixture(t, "k13-"+in.name)
		tail := unhex(t, in.extra)
		// Synthetic short-form frames with a four-octet TID.
		for _, off := range []int{1, 9, 11} {
			b[off] += byte(len(tail))
		}
		if in.name == "sri-result" {
			b[16] += byte(len(tail))
			b[21] += byte(len(tail))
			if in.inner {
				b[32+1] += byte(len(tail))
			}
		} else {
			b[19] += byte(len(tail))
		}
		rejectLookup(t, append(b, tail...))
	}
	for _, name := range []string{"imsi-begin", "sri-begin", "imsi-result", "sri-result", "imsi-unknown", "sri-unknown"} {
		raw := fixture(t, "k13-"+name)
		// Replace the one-octet Invoke with INTEGER 128 and adjust parent lengths.
		i := bytes.Index(raw, []byte{2, 1, 7})
		if i < 0 {
			t.Fatal(name)
		}
		raw[1]++
		raw[i-3]++
		raw[i-1]++
		raw = append(append(bytes.Clone(raw[:i]), 2, 2, 0, 0x80), raw[i+3:]...)
		rejectLookup(t, raw)
	}
}

func TestLabMOSize(t *testing.T) {
	mt, mo := forwardRequests(t)
	sc, _ := mo.SMRPDA.ServiceCentre.Get()
	oa, _ := mo.SMRPOA.MSISDN.Get()
	b := codec.LabMOWithoutIMSIBegin{OTID: tid, InvokeID: 1, Request: codec.LabMOWithoutIMSIRequest{ServiceCentre: sc, Origin: oa}}
	lengths := map[int]bool{}
	for n := 1; n <= 140; n++ {
		tp, err := sms.Parse(sms.MO, append([]byte{1, 0, 4, 0x91, 0x21, 0x43, 0, 4, byte(n)}, make([]byte, n)...))
		if err != nil {
			t.Fatal(n, err)
		}
		b.Request.TPDU = tp
		mo.TPDU = tp
		raw, err := b.Marshal()
		if err != nil {
			t.Fatal(err)
		}
		if raw[1] == 0x81 && int(raw[2])+3 != len(raw) {
			t.Fatal(n, len(raw))
		}
		normal, err := (codec.ForwardSMBegin{OTID: tid, InvokeID: 1, Request: mo}).Marshal()
		if err != nil {
			t.Fatal(err)
		}
		lengths[len(normal)-len(raw)] = true
		expected := mo
		expected.IMSI = ""
		r, err := codec.ParseForwardSMBegin(raw)
		if err != nil || r.Request != expected || !bytes.HasSuffix(raw, tp.Bytes()) {
			t.Fatal(n, r, err)
		}
		if _, err := r.Marshal(); err == nil {
			t.Fatal("missing IMSI accepted on ordinary path")
		}
	}
	if len(lengths) < 2 {
		t.Fatal("no BER boundary", lengths)
	}
	b.Request.TPDU = mt.TPDU
	if _, err := b.Marshal(); err == nil {
		t.Fatal("MT in lab MO")
	}
	b.Request.TPDU = mo.TPDU
	b.Request.Origin = codec.Address{}
	if _, err := b.Marshal(); err == nil {
		t.Fatal("missing origin")
	}
}

func FuzzLookupProfiles(f *testing.F) {
	for _, s := range []string{"imsi-begin", "imsi-result", "imsi-unknown", "sri-begin", "sri-result", "sri-unknown"} {
		f.Add(fixture(f, "k13-"+s))
	}
	f.Fuzz(func(t *testing.T, raw []byte) {
		e, err := codec.ParseEnvelope(raw)
		if err != nil {
			return
		}
		_, a := e.SendIMSIBegin()
		_, b := e.Phase1SRISMBegin()
		_, c := e.SendIMSIEnd()
		_, d := e.Phase1SRISMEnd()
		if a == nil && b == nil || c == nil && d == nil {
			t.Fatal("ambiguous")
		}
		if _, err := e.Procedure(); err == nil && (a == nil || b == nil) {
			t.Fatal("widened")
		}
	})
}

func TestLookupRefusalIsolation(t *testing.T) {
	// Independent AC 26.2 rejection. Keep the v0.3.0 decoder boundary.
	raw, err := hex.DecodeString("67324904000000016b2a2828060700118605010101a01d611b80020780a109060704000001001a02a203020101a305a103020102")
	if err != nil {
		t.Fatal(err)
	}
	env, err := codec.ParseEnvelope(raw)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = env.Abort(); err != codec.ErrDialogue {
		t.Fatal("Abort", err)
	}
	if _, err = codec.InspectSRISM(raw); err != codec.ErrDialogue {
		t.Fatal("InspectSRISM", err)
	}
	for _, p := range []codec.SRISMProfile{codec.SRISMLegacy, codec.SRISMWithAbsentSubscriberSM, codec.SRISMRequireAbsentIMSI} {
		if _, err = codec.InspectSRISMWithProfile(raw, p); err != codec.ErrDialogue {
			t.Fatal(p, err)
		}
	}
	want := codec.AbortMessage{DTID: "\x00\x00\x00\x01", Cause: codec.DialogueRefusal{Procedure: codec.IMSIRetrievalV2SendIMSI, Diagnostic: 2}}
	if got, err := env.SendIMSIAbort(); err != nil || got != want {
		t.Fatal(got, err)
	}
	if b, err := want.Marshal(); err != nil || !bytes.Equal(b, raw) {
		t.Fatal("marshal", err)
	}

	for _, p := range []codec.Procedure{codec.GatewayV3SRISM, codec.MTRelayV3, codec.MORelayV3, codec.AlertV2, codec.GatewayV3ReportSMDeliveryStatus, codec.MWDManagementV3} {
		b, err := (codec.AbortMessage{DTID: want.DTID, Cause: codec.DialogueRefusal{Procedure: p, Diagnostic: 2}}).Marshal()
		if err != nil {
			t.Fatal(p, err)
		}
		e, err := codec.ParseEnvelope(b)
		if err != nil {
			t.Fatal(p, err)
		}
		if _, err := e.Abort(); err != nil {
			t.Fatal(p, err)
		}
		if _, err := e.SendIMSIAbort(); err != codec.ErrDialogue {
			t.Fatal(p, err)
		}
	}
}
