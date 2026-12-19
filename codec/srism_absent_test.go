// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Independent Gateway v3 End and Continue bytes, malformed fields and reply policy.
// SPDX-AI-Date: 2026-12-18

package codec_test

import (
	"bytes"
	"testing"

	"github.com/skill215/mapkit/codec"
)

const absentProfile = codec.SRISMWithAbsentSubscriberSM

func sri6(param codec.AbsentSubscriberSMParam) codec.SRISMAbsentSubscriberSM {
	return codec.SRISMAbsentSubscriberSM{Parameter: codec.Some(param)}
}

// Fixed complete frames assembled independently of both Go codecs.
// See docs/srism-absent.md for lengths, tag choices and OpenSSL checks.
func TestSRISMAbsentVectors(t *testing.T) {
	zero, max := codec.Some(uint8(0)), codec.Some(uint8(255))
	for _, v := range []struct {
		name  string
		reply codec.SRISMReply
	}{
		{"unknown", codec.UnknownSubscriber{}},
		{"absent", codec.SRISMAbsentSubscriberSM{}},
		{"empty", sri6(codec.AbsentSubscriberSMParam{})},
		{"zero", sri6(codec.AbsentSubscriberSMParam{Diagnostic: zero})},
		{"max", sri6(codec.AbsentSubscriberSMParam{Diagnostic: max})},
		{"dual", sri6(codec.AbsentSubscriberSMParam{Diagnostic: zero, AdditionalDiagnostic: max})},
		{"imsi", sri6(codec.AbsentSubscriberSMParam{Diagnostic: max, AdditionalDiagnostic: zero, IMSI: "001010000000042", Extensions: codec.Extensions{Container: true, PCS: true}})},
	} {
		for _, k := range []codec.MessageKind{codec.End, codec.Continue} {
			name := "sri6-" + v.name
			want := codec.SRISMResponse{Kind: k, DTID: tid, Accept: true, InvokeID: 7, Reply: v.reply}
			if k == codec.Continue {
				name = "sri6-continue-" + v.name
				want.OTID = "\x00\xbe\x01"
			}
			if v.name == "unknown" {
				name = "unknown"
				if k == codec.Continue {
					name = "continue-error"
				}
			}
			t.Run(name, func(t *testing.T) {
				b := fixture(t, name)
				enc, err := want.Marshal()
				if err != nil || !bytes.Equal(enc, b) {
					t.Fatalf("encode %x %v", enc, err)
				}
				env, err := codec.ParseEnvelope(b)
				if err != nil {
					t.Fatal(err)
				}
				got, err := env.SRISMResponseWithProfile(absentProfile)
				if err != nil || got != want {
					t.Fatal(got, err)
				}
				var oldErr, strictErr error
				if v.name != "unknown" {
					oldErr = codec.ErrComponent
					if v.name != "imsi" {
						strictErr = codec.ErrParameter
					}
				}
				if _, err = env.SRISMResponse(); err != oldErr {
					t.Fatal("legacy", err)
				}
				if _, err = codec.InspectSRISM(b); err != oldErr {
					t.Fatal("legacy inspection", err)
				}
				if _, err = env.SRISMResponseWithProfile(codec.SRISMRequireAbsentIMSI); err != strictErr {
					t.Fatal("IMSI", err)
				}
				if _, err = codec.InspectSRISMWithProfile(b, codec.SRISMRequireAbsentIMSI); err != strictErr {
					t.Fatal("inspection", err)
				}
				if err = want.CheckProfile(codec.SRISMRequireAbsentIMSI); err != strictErr {
					t.Fatal("check", err)
				}
				if k == codec.End {
					end := codec.SRISMEnd{DTID: tid, InvokeID: 7, Reply: v.reply}
					if got, err := codec.ParseSRISMEndWithProfile(b, absentProfile); err != nil || got != end {
						t.Fatal(got, err)
					}
					if _, err := codec.ParseSRISMEnd(b); err != oldErr {
						t.Fatal("legacy direct", err)
					}
					if enc, err := end.Marshal(); err != nil || !bytes.Equal(enc, b) {
						t.Fatal(enc, err)
					}
				} else if _, err = codec.ParseSRISMEndWithProfile(b, absentProfile); err != codec.ErrTCAP {
					t.Fatal(err)
				}
				for i := range b {
					if _, err = codec.ParseEnvelope(b[:i]); err == nil {
						t.Fatalf("truncated at %d", i)
					}
				}
			})
		}
	}
}

// Replace the tail after Invoke ID 7 in the fixed short-form End.
// Keep TCAP lengths consistent even for malformed MAP data.
func sriErrorFrame(t testing.TB, tail string) []byte {
	b := fixture(t, "sri6-absent")
	last := unhex(t, tail)
	for _, i := range []int{1, 53, 55} {
		b[i] = byte(int(b[i]) + len(last) - 3)
	}
	return append(b[:59], last...)
}

func TestSRISMAbsentInvalid(t *testing.T) {
	for _, tail := range []string{
		"02011d",   // product cause 29
		"020122",   // systemFailure
		"06022a06", // global error
		"02020106", // no truncation to 6
		"0201060500", "0201063100", "0201063004020100", "0201063003020200",
		"02010630030a0100", // UnknownSubscriber parameter
		"02010630030201ff", "020106300402020100",
		"02010630038001ff", "020106300480020100",
		"0201063006020100020101", "0201063006800100800101",
		"020106300580010084003000",           // second parameter
		"0201063003820100", "02010630028300", // invalid MT lengths
		"0201063006800101020100", // primary after additional
		"02010630058400020100", "02010630058001003000",
		"0201063005810300fa12", "020106300481020001",
		"0201063006820400000000", "02010630058303000101",
		"0201063003a00100", "0201063003420101",
	} {
		t.Run(tail, func(t *testing.T) {
			if got, err := codec.ParseSRISMEndWithProfile(sriErrorFrame(t, tail), absentProfile); err == nil || got.Reply != nil {
				t.Fatal(got, err)
			}
		})
	}
	for _, v := range []codec.AbsentSubscriberSMParam{
		{RequestedRetransmissionTime: codec.Some(uint32(0))}, {UserIdentifierAlert: "001010"},
		{IMSI: "12345"}, {IMSI: "12345A"}, {IMSI: "1234567890123456"},
		{Extensions: codec.Extensions{PCS: true}},
	} {
		e := sri6(v)
		if _, err := (codec.SRISMEnd{DTID: tid, Reply: &e}).Marshal(); err != codec.ErrParameter {
			t.Fatal(v, err)
		}
	}
	if _, err := (codec.SRISMEnd{DTID: tid, Reply: (*codec.SRISMAbsentSubscriberSM)(nil)}).Marshal(); err != codec.ErrComponent {
		t.Fatal(err)
	}
	if _, err := codec.ParseSRISMEndWithProfile(fixture(t, "unknown"), 255); err != codec.ErrParameter {
		t.Fatal(err)
	}
	if _, ok := any(codec.ForwardSMError{Code: codec.AbsentSubscriberSM}).(codec.SRISMError); ok {
		t.Fatal("relay error as SRI")
	}
}

func TestSRISMAbsentBinding(t *testing.T) {
	mt := fixture(t, "mt-error")
	if _, err := codec.ParseSRISMEndWithProfile(mt, absentProfile); err != codec.ErrDialogue {
		t.Fatal(err)
	}
	env, err := codec.ParseEnvelope(mt)
	if err != nil {
		t.Fatal(err)
	}
	got, err := env.ForwardSMResponse(codec.MTRelayV3)
	if err != nil || got.Reply != (codec.ForwardSMError{Code: codec.AbsentSubscriberSM, Parameter: codec.AbsentSubscriberSMParam{Diagnostic: codec.Some(uint8(0))}}) {
		t.Fatal(got, err)
	}
	b := fixture(t, "sri6-zero")
	env, err = codec.ParseEnvelope(b)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = env.ReportSMDeliveryStatusResponse(); err != codec.ErrComponent {
		t.Fatal(err)
	}
	mo := bytes.Replace(b, unhex(t, "04000001001403"), unhex(t, "04000001001503"), 1)
	env, err = codec.ParseEnvelope(mo)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = env.ForwardSMResponse(codec.MORelayV3); err != codec.ErrComponent {
		t.Fatal(err)
	}
	if _, err = env.SRISMResponseWithProfile(absentProfile); err != codec.ErrDialogue {
		t.Fatal(err)
	}
}

func TestSRISMAbsentExtensions(t *testing.T) {
	b := sriErrorFrame(t, "02010630058001008400")
	got, err := codec.ParseSRISMEndWithProfile(b, absentProfile)
	if err != nil || got.Reply != sri6(codec.AbsentSubscriberSMParam{AdditionalDiagnostic: codec.Some(uint8(0)), Extensions: codec.Extensions{Ignored: true}}) {
		t.Fatal(got, err)
	}
	if _, err = got.Marshal(); err != codec.ErrIgnoredFields {
		t.Fatal(err)
	}
	d, err := codec.InspectSRISMWithProfile(b, absentProfile)
	if err != nil || d.Count != 1 || d.Entries[0].Tag != 4 || d.Entries[0].Scope != "absentSM" {
		t.Fatal(d, err)
	}
}

func FuzzAbsentSRISM(f *testing.F) {
	for _, name := range []string{"sri6-absent", "sri6-dual", "sri6-imsi", "sri6-continue-zero", "unknown", "mt-error"} {
		f.Add(fixture(f, name))
	}
	f.Fuzz(func(t *testing.T, b []byte) {
		env, err := codec.ParseEnvelope(b)
		if err != nil {
			return
		}
		r, err := env.SRISMResponseWithProfile(absentProfile)
		if err != nil {
			return
		}
		v, ok := r.Reply.(codec.SRISMAbsentSubscriberSM)
		if !ok {
			return
		}
		if _, err = env.SRISMResponse(); err != codec.ErrComponent {
			t.Fatal("legacy", err)
		}
		param, _ := v.Parameter.Get()
		if param.RequestedRetransmissionTime.Present() || param.UserIdentifierAlert != "" {
			t.Fatal("MT fields")
		}
		if _, err = env.SRISMResponseWithProfile(codec.SRISMRequireAbsentIMSI); (err == nil) != (param.IMSI != "") {
			t.Fatal(err)
		}
		var want error
		if param.Extensions.Ignored {
			want = codec.ErrIgnoredFields
		}
		if _, err = r.Marshal(); err != want {
			t.Fatal(err, want)
		}
	})
}
