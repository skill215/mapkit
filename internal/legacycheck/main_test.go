// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Synthetic profile controls, correlation failures and bounded offline input.
// SPDX-AI-Date: 2026-12-18

package main

import (
	"bytes"
	"encoding/hex"
	"os"
	"strings"
	"testing"

	"github.com/gomaja/go-asn1-tcap"
	"github.com/gomaja/go-asn1-tcap/gsmmap"
	mapasn "github.com/gomaja/go-asn1/telecom/ss7/gsm_map"
	phase1 "github.com/gomaja/go-asn1/telecom/ss7/gsm_map/gsm0902_v3_11_0"
)

const base = "../../codec/testdata/k13-"

func TestLegacySamples(t *testing.T) {
	for _, tc := range []struct{ profile, stem, reply, fields string }{
		{"sri-v1", "sri", "result", `{"origin":"99900001","serviceCentre":"99900002","outcome":"result","imsi":"001010000000042","msc":"99900003"}`},
		{"sri-v1", "sri", "unknown", `{"origin":"99900001","serviceCentre":"99900002","outcome":"unknownSubscriber"}`},
		{"send-imsi-v2", "imsi", "result", `{"origin":"99900001","outcome":"result","imsi":"001010000000042"}`},
		{"send-imsi-v2", "imsi", "unknown", `{"origin":"99900001","outcome":"unknownSubscriber"}`},
	} {
		prefix := base + tc.stem + "-"
		args := []string{tc.profile, prefix + "begin.hex", prefix + tc.reply + ".hex"}
		if err := run(args, strings.NewReader(tc.fields)); err != nil {
			t.Fatal(tc.profile, tc.reply, err)
		}
		for _, bad := range []string{
			tc.fields + "{}", strings.Repeat(" ", 4097) + tc.fields,
			strings.Replace(tc.fields, "origin", "unknown", 1), strings.Replace(tc.fields, "99900001", "99900009", 1),
			strings.Replace(tc.fields, "99900001", "9990000a", 1),
		} {
			if err := run(args, strings.NewReader(bad)); err == nil || strings.Contains(err.Error(), "999000") {
				t.Fatal("invalid sample accepted or subscriber data exposed")
			}
		}
		for _, bad := range [][]string{
			{"auto", args[1], args[2]},
			{tc.profile, args[2], args[1]},
			{tc.profile, args[1], "missing"},
			{tc.profile, "../../codec/testdata/begin.hex", args[2]},
		} {
			if err := run(bad, strings.NewReader(tc.fields)); err == nil {
				t.Fatal("invalid operation or frame accepted")
			}
		}
	}
}

func TestLegacyIsolation(t *testing.T) {
	for _, tc := range []struct{ profile, stem string }{{"sri-v1", "sri"}, {"send-imsi-v2", "imsi"}} {
		t.Run(tc.profile, func(t *testing.T) {
			prefix := base + tc.stem + "-"
			want := expectation{Origin: "99900001", Outcome: "result", IMSI: "001010000000042"}
			if tc.profile == "sri-v1" {
				want.ServiceCentre = "99900002"
				want.MSC = "99900003"
			}
			for name, modify := range map[string]func(*tcap.Begin, *tcap.End, *expectation){
				"DTID":        func(_ *tcap.Begin, e *tcap.End, _ *expectation) { e.DTID = e.DTID[1:] },
				"invoke":      func(_ *tcap.Begin, e *tcap.End, _ *expectation) { e.Components[0].ReturnResultLast.InvokeID++ },
				"linked":      func(b *tcap.Begin, _ *tcap.End, _ *expectation) { b.Components[0].Invoke.LinkedID = new(int64(3)) },
				"extraInvoke": func(b *tcap.Begin, _ *tcap.End, _ *expectation) { b.Components = append(b.Components, b.Components[0]) },
				"extraResult": func(_ *tcap.Begin, e *tcap.End, _ *expectation) { e.Components = append(e.Components, e.Components[0]) },
				"wrongOp":     func(b *tcap.Begin, _ *tcap.End, _ *expectation) { b.Components[0].Invoke.OpCode = tcap.LocalCode(55) },
				"resultOp": func(_ *tcap.Begin, e *tcap.End, _ *expectation) {
					e.Components[0].ReturnResultLast.Result.OpCode = tcap.LocalCode(60)
				},
				"missingArg": func(b *tcap.Begin, _ *tcap.End, _ *expectation) { b.Components[0].Invoke.Parameter = nil },
				"missingResult": func(_ *tcap.Begin, e *tcap.End, _ *expectation) {
					e.Components[0].ReturnResultLast.Result.Parameter = nil
				},
				"badTBCD": func(_ *tcap.Begin, e *tcap.End, _ *expectation) {
					p := e.Components[0].ReturnResultLast.Result.Parameter
					p[len(p)-1] = 0xfa
				},
				"explicitV1": func(b *tcap.Begin, _ *tcap.End, _ *expectation) {
					b.Dialogue = &tcap.Dialogue{Request: &tcap.AARQ{ApplicationContextName: gsmmap.ShortMsgGatewayContextV1}}
				},
				"v3AARE": func(_ *tcap.Begin, e *tcap.End, _ *expectation) {
					e.Dialogue = tcap.NewAcceptDialogue(gsmmap.ShortMsgGatewayContextV3, nil)
				},
				"wrongMSC":    func(_ *tcap.Begin, _ *tcap.End, w *expectation) { w.MSC = "99900004" },
				"wrongCentre": func(_ *tcap.Begin, _ *tcap.End, w *expectation) { w.ServiceCentre = "99900004" },
				"wrongIMSI":   func(_ *tcap.Begin, _ *tcap.End, w *expectation) { w.IMSI = "001010000000043" },
			} {
				b := readFrame(prefix + "begin.hex").(*tcap.Begin)
				e := readFrame(prefix + "result.hex").(*tcap.End)
				w := want
				modify(b, e, &w)
				if check(tc.profile, b, e, w) == nil {
					t.Error("accepted", name)
				}
			}
			b := readFrame(prefix + "begin.hex").(*tcap.Begin)
			e := readFrame(prefix + "unknown.hex").(*tcap.End)
			want.Outcome, want.IMSI, want.MSC = "unknownSubscriber", "", ""
			r := e.Components[0].ReturnError
			r.Parameter = []byte{0x30, 0}
			if check(tc.profile, b, e, want) == nil {
				t.Error("unexpected parameter")
			}
			r.Parameter = nil
			r.ErrorCode = gsmmap.ErrorCodeAbsentSubscriberSM
			if check(tc.profile, b, e, want) == nil {
				t.Error("wrong error")
			}
		})
	}
}

// Build all six controls from typed values, without decoding the fixture
// first. This tests pinned dependencies only, never a mapkit send path.
func TestLegacyFreshEncoding(t *testing.T) {
	encoded := func(b []byte, err error) []byte {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	match := func(name string, m tcap.Message) {
		t.Helper()
		text, err := os.ReadFile(base + name + ".hex")
		if err != nil {
			t.Fatal(err)
		}
		want := encoded(hex.DecodeString(strings.Join(strings.Fields(string(text)), "")))
		if !bytes.Equal(encoded(m.Marshal()), want) {
			t.Fatal(name, "fresh encoding differs")
		}
	}
	origin := []byte{0x91, 0x99, 0x09, 0x00, 0x10}
	imsi := []byte{0x00, 0x01, 0x01, 0x00, 0x00, 0x00, 0x40, 0xf2}
	tid := tcap.TransactionID{0, 0x12, 0xa0, 7}
	for _, stem := range []string{"sri", "imsi"} {
		b, e := &tcap.Begin{OTID: tid}, &tcap.End{DTID: tid}
		var arg, result []byte
		var op tcap.LocalCode
		if stem == "sri" {
			op = gsmmap.OpCodeSendRoutingInfoForSM
			req := phase1.SendRoutingInfoForSMArgument{MsIsdn: origin, SmRPPRI: true, ServiceCentreAddress: []byte{0x91, 0x99, 0x09, 0x00, 0x20}}
			loc := phase1.NewLocationInfoMscNumber([]byte{0x91, 0x99, 0x09, 0x00, 0x30})
			res := phase1.SendRoutingInfoForSMResult{Imsi: imsi, Component1: phase1.NewSendRoutingInfoForSMResultComponent1Alternative0(phase1.SendRoutingInfoForSMResultComponent1Alternative0{LocationInfo: loc})}
			arg, result = encoded(req.MarshalBER()), encoded(res.MarshalBER())
		} else {
			op = gsmmap.OpCodeSendIMSI
			ac := gsmmap.ImsiRetrievalContextV2
			b.Dialogue = &tcap.Dialogue{Request: &tcap.AARQ{ProtocolVersion: tcap.ProtocolVersion1(), ApplicationContextName: ac}}
			e.Dialogue = tcap.NewAcceptDialogue(ac, nil)
			arg = encoded(mapasn.MarshalBERISDNAddressString(&mapasn.BERValue[mapasn.ISDNAddressString]{Value: origin}))
			result = encoded(mapasn.MarshalBERIMSI(&mapasn.BERValue[mapasn.IMSI]{Value: imsi}))
		}
		b.Components = []tcap.Component{{Invoke: &tcap.Invoke{InvokeID: 7, OpCode: op, Parameter: arg}}}
		match(stem+"-begin", b)
		e.Components = []tcap.Component{{ReturnResultLast: &tcap.ReturnResult{InvokeID: 7, Result: &tcap.Result{OpCode: op, Parameter: result}}}}
		match(stem+"-result", e)
		e.Components = []tcap.Component{{ReturnError: &tcap.ReturnError{InvokeID: 7, ErrorCode: gsmmap.ErrorCodeUnknownSubscriber}}}
		match(stem+"-unknown", e)
	}
}
