// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Direction-specific error sets and result parameter presence for ForwardSM.
// SPDX-AI-Date: 2026-12-16

package codec_test

import (
	"bytes"
	"testing"

	"github.com/skill215/mapkit/codec"
)

func TestForwardReplies(t *testing.T) {
	ui, err := codec.NewSMRPUI([]byte{0, 1, 2})
	if err != nil {
		t.Fatal(err)
	}
	x := codec.Extensions{Container: true}
	for _, p := range []codec.Procedure{codec.MTRelayV3, codec.MORelayV3} {
		round := func(reply codec.ForwardSMReply) {
			t.Helper()
			r := forwardFrame(p, reply)
			r.Kind, r.OTID = codec.Continue, "\x01"
			b, err := r.Marshal()
			if err != nil {
				t.Fatalf("encode %+v: %v", reply, err)
			}
			got, err := decodeForward(p)(b)
			if err != nil || got != r {
				t.Fatalf("decode %x: %+v want %+v (%v)", b, got.Reply, reply, err)
			}
		}
		round(codec.ForwardSMResult{})
		round(codec.ForwardSMResult{Parameter: codec.Some(codec.ForwardSMResultParam{})})
		round(codec.ForwardSMResult{Parameter: codec.Some(codec.ForwardSMResultParam{SMRPUI: ui, Extensions: x})})
		for _, code := range []codec.ForwardSMErrorCode{codec.UnidentifiedSubscriber, codec.AbsentSubscriberSM, codec.IllegalSubscriber, codec.IllegalEquipment, codec.FacilityNotSupported, codec.SubscriberBusyForMTSMS, codec.SystemFailure, codec.DataMissing, codec.UnexpectedDataValue} {
			e := codec.ForwardSMError{Code: code}
			if p == codec.MORelayV3 && code != codec.FacilityNotSupported && code != codec.SystemFailure && code != codec.UnexpectedDataValue {
				if _, err := forwardFrame(p, e).Marshal(); err != codec.ErrComponent {
					t.Fatal("invalid MO error", code, err)
				}
				continue
			}
			round(e)
			switch code {
			case codec.AbsentSubscriberSM:
				e.Parameter = codec.AbsentSubscriberSMParam{Diagnostic: codec.Some(uint8(255)), AdditionalDiagnostic: codec.Some(uint8(0)), IMSI: "001010000000042", UserIdentifierAlert: "001010000000043", RequestedRetransmissionTime: codec.Some(uint32(5)), Extensions: x}
			case codec.SystemFailure:
				e.Parameter = codec.SystemFailureParam{NetworkResource: codec.Some(uint8(0))}
				if _, err := forwardFrame(p, e).Marshal(); err != codec.ErrParameter {
					t.Fatal("accepted v2 systemFailure parameter in relay v3", err)
				}
				e.Parameter = codec.SystemFailureParam{Extensible: true, NetworkResource: codec.Some(uint8(0))}
				round(e)
				e.Parameter = codec.SystemFailureParam{Extensible: true, NetworkResource: codec.Some(uint8(3)), AdditionalNetworkResource: codec.Some(uint8(7)), FailureCause: codec.Some(uint8(0)), Extensions: x}
			default:
				e.Parameter = codec.ForwardSMErrorParam{}
				round(e)
				e.Parameter = codec.ForwardSMErrorParam{Extensions: x, UnexpectedSubscriber: code == codec.UnexpectedDataValue && p == codec.MORelayV3, GPRSConnectionSuspended: code == codec.SubscriberBusyForMTSMS}
			}
			round(e)
		}
		for cause := codec.SMFailureCause(0); cause <= 7; cause++ {
			e := codec.ForwardSMError{Code: codec.SMDeliveryFailure, Parameter: codec.SMDeliveryFailureParam{Cause: cause, DiagnosticInfo: ui, Extensions: x}}
			if p == codec.MTRelayV3 && cause <= 2 || p == codec.MORelayV3 && (cause == 1 || cause >= 3 && cause <= 6) {
				round(e)
			} else if _, err := forwardFrame(p, e).Marshal(); err != codec.ErrParameter {
				t.Fatal("cause", p, cause, err)
			}
		}
		for _, v := range []codec.ForwardSMError{
			{Code: codec.SMDeliveryFailure},
			{Code: codec.SystemFailure, Parameter: codec.SystemFailureParam{}},
			{Code: codec.SystemFailure, Parameter: codec.ForwardSMErrorParam{}},
			{Code: codec.UnexpectedDataValue, Parameter: codec.ForwardSMErrorParam{GPRSConnectionSuspended: true}},
			{Code: codec.SystemFailure, Parameter: (*codec.SystemFailureParam)(nil)},
			{Code: 255},
		} {
			if _, err := forwardFrame(p, v).Marshal(); err == nil {
				t.Fatal("invalid reply", v)
			}
		}
	}
	for _, tc := range []struct {
		name, old, new string
		p              codec.Procedure
	}{
		{"mo-error", "020120", "020106", codec.MORelayV3},
		{"mo-error", "0a0104", "0a0100", codec.MORelayV3},
		{"mo-result", "02012e", "02012c", codec.MORelayV3},
		{"mt-error", "020106", "020120", codec.MTRelayV3},
	} {
		raw := fixture(t, tc.name)
		bad := bytes.Replace(raw, unhex(t, tc.old), unhex(t, tc.new), 1)
		if _, err := decodeForward(tc.p)(bad); err == nil {
			t.Fatal("accepted", tc)
		}
	}
}

func TestUnexpectedSubscriberByOperation(t *testing.T) {
	e := codec.ForwardSMError{Code: codec.UnexpectedDataValue, Parameter: codec.ForwardSMErrorParam{UnexpectedSubscriber: true}}
	if _, err := forwardFrame(codec.MTRelayV3, e).Marshal(); err != codec.ErrParameter {
		t.Fatal(err)
	}
	b, err := forwardFrame(codec.MORelayV3, e).Marshal()
	if err != nil {
		t.Fatal(err)
	}
	b = bytes.Replace(b, unhex(t, "04000001001503"), unhex(t, "04000001001903"), 1)
	if _, err := decodeForward(codec.MTRelayV3)(b); err != codec.ErrParameter {
		t.Fatal(err)
	}
}

func TestForwardExtensions(t *testing.T) {
	for _, name := range []string{"mt-begin", "mo-begin"} {
		raw := fixture(t, name)
		extend := func(ext string) []byte {
			addition := unhex(t, ext)
			b := append(bytes.Clone(raw), addition...)
			for _, i := range []int{1, 41, 43, 51} {
				b[i] += byte(len(addition))
			}
			return b
		}
		got, err := codec.ParseForwardSMBegin(extend("8a0100"))
		if err != nil {
			t.Fatal(err)
		}
		if _, err := got.Marshal(); err != codec.ErrIgnoredFields {
			t.Fatal("replayed unknown addition", err)
		}
		for _, ext := range []string{"8a0100840191", "8a0100040100", "8a0201", "ea028000"} {
			if _, err := codec.ParseForwardSMBegin(extend(ext)); err == nil {
				t.Fatal("accepted addition", name, ext)
			}
		}
	}
}
