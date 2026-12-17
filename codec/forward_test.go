// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Independent relay v3 TCAP vectors, TS 29.002 field checks and malformed inputs.
// SPDX-AI-Date: 2026-12-16

package codec_test

import (
	"bytes"
	"testing"

	"github.com/skill215/mapkit/codec"
	"github.com/skill215/mapkit/sms"
)

func forwardRequests(t testing.TB) (codec.MTForwardSMRequest, codec.MOForwardSMRequest) {
	t.Helper()
	parse := func(d sms.Direction, raw string) sms.TPDU {
		p, err := sms.Parse(d, unhex(t, raw))
		if err != nil {
			t.Fatal(err)
		}
		return p
	}
	sc := codec.Some(codec.Address{Digits: "99900002"})
	imsi := "001010000000042"
	mt := codec.MTForwardSMRequest{SMRPDA: codec.SMRPDA{IMSI: codec.Some(imsi)}, SMRPOA: codec.SMRPOA{ServiceCentre: sc}, TPDU: parse(sms.MT, "040491214300006221612143650005e8329bfd06")}
	mo := codec.MOForwardSMRequest{SMRPDA: codec.SMRPDA{ServiceCentre: sc}, SMRPOA: codec.SMRPOA{MSISDN: codec.Some(codec.Address{Digits: "99900001"})}, IMSI: imsi, TPDU: parse(sms.MO, "01000491214300040300ff01")}
	return mt, mo
}

func forwardFrame(p codec.Procedure, reply codec.ForwardSMReply) codec.ForwardSMResponse {
	return codec.ForwardSMResponse{Procedure: p, Kind: codec.End, DTID: tid, Accept: true, InvokeID: 7, Reply: reply}
}

func decodeForward(p codec.Procedure) func([]byte) (codec.ForwardSMResponse, error) {
	return func(data []byte) (codec.ForwardSMResponse, error) {
		e, err := codec.ParseEnvelope(data)
		if err != nil {
			return codec.ForwardSMResponse{}, err
		}
		return e.ForwardSMResponse(p)
	}
}

func TestForwardFixtures(t *testing.T) {
	mt, mo := forwardRequests(t)
	for _, tc := range []struct {
		name    string
		req     codec.ForwardSMRequest
		result  codec.ForwardSMResult
		failure codec.ForwardSMError
	}{
		{"mt", mt, codec.ForwardSMResult{}, codec.ForwardSMError{Code: codec.AbsentSubscriberSM, Parameter: codec.AbsentSubscriberSMParam{Diagnostic: codec.Some(uint8(0))}}},
		{"mo", mo, codec.ForwardSMResult{Parameter: codec.Some(codec.ForwardSMResultParam{})}, codec.ForwardSMError{Code: codec.SMDeliveryFailure, Parameter: codec.SMDeliveryFailureParam{Cause: codec.ServiceCentreCongestion}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			want := codec.ForwardSMBegin{OTID: tid, InvokeID: 7, Request: tc.req}
			raw := fixture(t, tc.name+"-begin")
			in := bytes.Clone(raw)
			got, err := codec.ParseForwardSMBegin(in)
			clear(in)
			if err != nil || got != want {
				t.Fatalf("decoded %+v %v", got, err)
			}
			out, err := want.Marshal()
			if err != nil || !bytes.Equal(out, raw) {
				t.Fatalf("Begin %x %v", out, err)
			}
			if _, err := codec.ParseSRISMBegin(raw); err == nil {
				t.Fatal("wrong decoder")
			}
			for name, reply := range map[string]codec.ForwardSMReply{"result": tc.result, "error": tc.failure} {
				raw := fixture(t, tc.name+"-"+name)
				want := forwardFrame(tc.req.Procedure(), reply)
				got, err := decodeForward(want.Procedure)(raw)
				if err != nil || got != want {
					t.Fatalf("%s decoded %+v %v", name, got, err)
				}
				out, err := want.Marshal()
				if err != nil || !bytes.Equal(out, raw) {
					t.Fatalf("%s %x %v", name, out, err)
				}
				wrong := codec.MTRelayV3
				if want.Procedure == wrong {
					wrong = codec.MORelayV3
				}
				if _, err := decodeForward(wrong)(raw); err != codec.ErrDialogue {
					t.Fatal("accepted wrong context", err)
				}
			}
		})
	}
}

func TestForwardOptions(t *testing.T) {
	mt, mo := forwardRequests(t)
	mt.MoreMessagesToSend = true
	mt.DeliveryTimer = codec.Some(uint16(600))
	mt.DeliveryStartTime = codec.Some(uint32(0))
	mt.SMSOverIPOnly = true
	mt.MaximumRetransmissionTime = codec.Some(uint32(0xffffffff))
	mt.SMSGMSCAddress = mo.SMRPOA.MSISDN
	mt.SMSGMSCDiameterAddress = codec.Some(codec.DiameterAddress{Name: "gmsc.example", Realm: "net.example"})
	mt.Extensions = codec.Extensions{Container: true, PCS: true}
	id := codec.CorrelationID{SIPURIA: "sip:a@example.invalid", SIPURIB: "sip:b@example.invalid"}
	mt.CorrelationID = codec.Some(id)
	id.HLRID = mo.IMSI
	mo.CorrelationID = codec.Some(id)
	mo.DeliveryOutcome = codec.Some(codec.DeliveryMemoryCapacityExceeded)
	mo.Extensions = codec.Extensions{Container: true}
	lmsi, _ := forwardRequests(t)
	lmsi.SMRPDA = codec.SMRPDA{LMSI: codec.Some([4]byte{})}
	lmsi.DestinationIMSI = mo.IMSI
	for _, r := range []codec.ForwardSMRequest{mt, mo, lmsi} {
		want := codec.ForwardSMBegin{OTID: tid, InvokeID: -128, Request: r}
		b, err := want.Marshal()
		if err != nil {
			t.Fatalf("encode %T: %v", r, err)
		}
		got, err := codec.ParseForwardSMBegin(b)
		if err != nil || got != want {
			t.Fatalf("decode %T: %+v %v", r, got, err)
		}
	}
}

func TestForwardRejectedRequests(t *testing.T) {
	mt, mo := forwardRequests(t)
	for _, edit := range []func(*codec.MTForwardSMRequest){
		func(r *codec.MTForwardSMRequest) { r.SMRPDA = mo.SMRPDA },
		func(r *codec.MTForwardSMRequest) { r.SMRPOA = mo.SMRPOA },
		func(r *codec.MTForwardSMRequest) { r.SMRPDA = codec.SMRPDA{NoAddress: true} },
		func(r *codec.MTForwardSMRequest) { r.SMRPDA = codec.SMRPDA{LMSI: codec.Some([4]byte{})} },
		func(r *codec.MTForwardSMRequest) { r.DestinationIMSI = mo.IMSI },
		func(r *codec.MTForwardSMRequest) { r.TPDU = mo.TPDU },
		func(r *codec.MTForwardSMRequest) { r.MaximumRetransmissionTime = codec.Some(uint32(99)) },
		func(r *codec.MTForwardSMRequest) { r.DeliveryTimer = codec.Some(uint16(29)) },
		func(r *codec.MTForwardSMRequest) { r.DeliveryTimer = codec.Some(uint16(601)) },
		func(r *codec.MTForwardSMRequest) {
			r.CorrelationID = codec.Some(codec.CorrelationID{HLRID: mo.IMSI, SIPURIA: "a", SIPURIB: "b"})
		},
	} {
		r := mt
		edit(&r)
		if _, err := (codec.ForwardSMBegin{OTID: tid, Request: r}).Marshal(); err != codec.ErrParameter {
			t.Fatalf("invalid MT %v", err)
		}
	}
	for _, edit := range []func(*codec.MOForwardSMRequest){
		func(r *codec.MOForwardSMRequest) { r.SMRPDA = mt.SMRPDA },
		func(r *codec.MOForwardSMRequest) { r.SMRPOA = mt.SMRPOA },
		func(r *codec.MOForwardSMRequest) { r.TPDU = mt.TPDU },
		func(r *codec.MOForwardSMRequest) { r.IMSI = "" },
		func(r *codec.MOForwardSMRequest) { r.DeliveryOutcome = codec.Some(codec.DeliveryAbsentSubscriber) },
		func(r *codec.MOForwardSMRequest) {
			r.CorrelationID = codec.Some(codec.CorrelationID{HLRID: r.IMSI, SIPURIA: "a", SIPURIB: "b"})
		},
		func(r *codec.MOForwardSMRequest) {
			r.CorrelationID = codec.Some(codec.CorrelationID{HLRID: r.IMSI, SIPURIA: "a", SIPURIB: "b"})
			r.DeliveryOutcome = codec.Some(codec.DeliverySuccessfulTransfer)
		},
	} {
		r := mo
		edit(&r)
		if _, err := (codec.ForwardSMBegin{OTID: tid, Request: r}).Marshal(); err != codec.ErrParameter {
			t.Fatalf("invalid MO %v", err)
		}
	}
	for _, tc := range []struct{ file, old, new string }{
		{"mt-begin", "001903", "001503"}, {"mt-begin", "02012c", "02012e"}, {"mt-begin", "04140404", "04140104"},
		{"mo-begin", "040c0100", "040c0400"}, {"mo-begin", "820591", "840591"}, {"mo-begin", "001503", "001502"},
	} {
		raw := fixture(t, tc.file)
		bad := bytes.Replace(raw, unhex(t, tc.old), unhex(t, tc.new), 1)
		if _, err := codec.ParseForwardSMBegin(bad); err == nil {
			t.Fatal("accepted", tc)
		}
	}
	raw := fixture(t, "mo-begin")
	legacy := raw[:len(raw)-10]
	for _, i := range []int{1, 41, 43, 51} {
		legacy[i] -= 10
	}
	got, err := codec.ParseForwardSMBegin(legacy)
	if err != nil || got.Request.(codec.MOForwardSMRequest).IMSI != "" {
		t.Fatal("OMITTED IMSI", err)
	}
}

func BenchmarkForwardSMCodec(b *testing.B) {
	for _, tc := range []struct {
		name string
		p    codec.Procedure
	}{{"mt", codec.MTRelayV3}, {"mo", codec.MORelayV3}} {
		benchmarkFrame(b, tc.name+"-begin", tc.name+"-begin", codec.ParseForwardSMBegin)
		for _, kind := range []string{"result", "error"} {
			benchmarkFrame(b, tc.name+"-"+kind, tc.name+"-"+kind, decodeForward(tc.p))
		}
	}
}

func FuzzForwardSM(f *testing.F) {
	for _, name := range []string{"mt-begin", "mt-result", "mt-error", "mo-begin", "mo-result", "mo-error"} {
		f.Add(fixture(f, name))
	}
	f.Fuzz(func(t *testing.T, b []byte) {
		e, err := codec.ParseEnvelope(b)
		if err != nil {
			return
		}
		if e.Kind() == codec.Begin {
			v, err := e.ForwardSMBegin()
			if err != nil {
				return
			}
			out, err := v.Marshal()
			if err != nil {
				return
			} // Receive-only additions or omitted MO IMSI.
			if again, err := codec.ParseForwardSMBegin(out); err != nil || again != v {
				t.Fatal("unstable Begin", err)
			}
			return
		}
		for _, p := range []codec.Procedure{codec.MTRelayV3, codec.MORelayV3} {
			v, err := e.ForwardSMResponse(p)
			if err != nil {
				continue
			}
			out, err := v.Marshal()
			if err == codec.ErrIgnoredFields {
				continue
			}
			if err != nil {
				t.Fatal("response encoding", err)
			}
			if _, err := decodeForward(p)(out); err != nil {
				t.Fatal("response decoding", err)
			}
		}
	})
}
