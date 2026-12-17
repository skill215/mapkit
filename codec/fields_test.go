// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Independent Gateway v3 optional field fixtures, presence and routing tests.
// SPDX-AI-Date: 2026-12-16

package codec_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/skill215/mapkit/codec"
)

func addressType(t testing.TB, n, p uint8) codec.AddressType {
	t.Helper()
	a, err := codec.NewAddressType(n, p)
	if err != nil || a.Nature() != n || a.Plan() != p {
		t.Fatalf("address type %d %d: %v", n, p, err)
	}
	return a
}

func optionalBegin(t testing.TB) codec.SRISMBegin {
	b := query()
	r := &b.Request
	r.MSISDNType = addressType(t, 2, 1)
	r.ServiceCentreType = addressType(t, 0, 0)
	r.GPRSSupport, r.IPSMGWGuidanceIndicator, r.SMSFSupport = true, true, true
	r.SMRPMTI, r.DeliveryNotIntended = codec.Some(codec.SMSDeliver), codec.Some(codec.OnlyIMSIRequested)
	r.SMRPSMEA = "\x01\x91\xf1"
	r.IMSI = "001010"
	r.T4Trigger, r.SingleAttemptDelivery = true, true
	r.CorrelationID = codec.Some(codec.CorrelationID{HLRID: "001010", SIPURIA: "sip:a", SIPURIB: "sip:b"})
	r.Extensions = codec.Extensions{Container: true, PCS: true}
	return b
}

func optionalResult(t testing.TB) codec.SRISMResult {
	r := success().Reply.(codec.SRISMResult)
	r.LMSI = codec.Some([4]byte{})
	r.Indicator = codec.GPRSNode
	r.AdditionalNumber = codec.Some(codec.AdditionalNumber{Kind: codec.MSCNumber, Address: codec.Address{Digits: "12", Type: addressType(t, 2, 1)}})
	r.ThirdNumber = codec.Some(codec.AdditionalNumber{Kind: codec.SGSNNumber, Address: codec.Address{Digits: "34", Type: addressType(t, 0, 0)}})
	r.IPSMGWGuidance = codec.Some(codec.IPSMGWGuidance{Minimum: 30, Recommended: 600})
	return r
}

func TestOptionalFixtures(t *testing.T) {
	b := optionalBegin(t)
	data := fixture(t, "optional-begin")
	got, err := codec.ParseSRISMBegin(data)
	if err != nil || got != b {
		t.Fatalf("optional Begin: %+v %v", got, err)
	}
	if enc, err := b.Marshal(); err != nil || !bytes.Equal(data, enc) {
		t.Fatalf("optional Begin %x %v", enc, err)
	}
	clear(data)
	if got != b {
		t.Fatal("borrowed caller storage")
	}
	if query().Request.SMRPMTI.Present() || !got.Request.SMRPMTI.Present() || !got.Request.DeliveryNotIntended.Present() {
		t.Fatal("lost zero presence")
	}
	for name, v := range map[string]codec.SRISMReply{
		"optional-result": optionalResult(t),
		"diagnostic":      codec.UnknownSubscriber{Parameter: codec.Some(codec.UnknownSubscriberParam{Diagnostic: codec.Some(codec.IMSIUnknown)})},
	} {
		wire := fixture(t, name)
		e, err := codec.ParseSRISMEnd(wire)
		want := success()
		want.Reply = v
		if err != nil || e != want {
			t.Fatalf("%s: %+v %v", name, e, err)
		}
		if enc, err := want.Marshal(); err != nil || !bytes.Equal(wire, enc) {
			t.Fatalf("%s %x %v", name, enc, err)
		}
		clear(wire)
		if e != want {
			t.Fatal("borrowed result")
		}
	}
}

func TestAddressTypes(t *testing.T) {
	if addressType(t, 1, 1) != (codec.AddressType{}) {
		t.Fatal("default header changed")
	}
	for _, n := range []uint8{0, 1, 2, 3, 4, 6} {
		for _, p := range []uint8{0, 1, 3, 4, 6, 8, 9} {
			b := query()
			b.Request.MSISDNType = addressType(t, n, p)
			data, err := b.Marshal()
			if err != nil {
				t.Fatal(err)
			}
			if got, err := codec.ParseSRISMBegin(data); err != nil || got != b {
				t.Fatal("type mismatch")
			}
		}
	}
	for _, pair := range [][2]uint8{{5, 1}, {7, 1}, {17, 1}, {1, 15}, {1, 17}, {1, 2}} {
		if _, err := codec.NewAddressType(pair[0], pair[1]); err != codec.ErrParameter {
			t.Fatal(pair)
		}
	}
}

func TestLocationFields(t *testing.T) {
	v := success().Reply.(codec.SRISMResult)
	if v.RoutingForm() != codec.RoutingUnqualified || v.LMSI.Present() {
		t.Fatal("baseline")
	}
	check := func(v codec.SRISMResult, want codec.RoutingForm) {
		t.Helper()
		e := success()
		e.Reply = v
		data, err := e.Marshal()
		if err != nil {
			t.Fatal(err)
		}
		got, err := codec.ParseSRISMEnd(data)
		if err != nil || got != e || got.Reply.(codec.SRISMResult).RoutingForm() != want {
			t.Fatalf("location %+v %v", got, err)
		}
	}
	v.NetworkNodeType = addressType(t, 4, 9)
	v.LMSI = codec.Some([4]byte{255, 0, 1, 2})
	v.LocationExtensions = codec.Extensions{Container: true}
	v.Extensions = codec.Extensions{Container: true, PCS: true}
	check(v, codec.RoutingUnqualified)
	for _, i := range []codec.NodeIndicator{codec.GPRSNode, codec.IMSNode, codec.SMSF3GPPNode, codec.SMSFNon3GPPNode} {
		v.Indicator = i
		check(v, codec.RoutingIndicated)
	}
	v.Indicator = codec.NoNodeIndicator
	d := func(s string) codec.Optional[codec.DiameterAddress] {
		return codec.Some(codec.DiameterAddress{Name: s + ".example.org", Realm: "example.org"})
	}
	v.NetworkNodeDiameter = d("a")
	check(v, codec.RoutingIndicated)
	v.SMSF3GPPNumber = codec.Some(codec.Address{Digits: "123"})
	v.SMSFNon3GPPNumber = codec.Some(codec.Address{Digits: "456", Type: addressType(t, 0, 1)})
	v.AdditionalDiameter, v.ThirdDiameter = d("b"), d("c")
	v.SMSF3GPPDiameter, v.SMSFNon3GPPDiameter = d("d"), d("e")
	v.IPSMGWGuidance = codec.Some(codec.IPSMGWGuidance{Minimum: 30, Recommended: 30, Extensions: codec.Extensions{Container: true}})
	check(v, codec.RoutingAlternatives)
}

func TestInvalidOptionalInput(t *testing.T) {
	for _, edit := range []func(*codec.SRISMRequest){
		func(v *codec.SRISMRequest) { v.SMRPMTI = codec.Some(codec.SMRPMTI(2)) },
		func(v *codec.SRISMRequest) { v.DeliveryNotIntended = codec.Some(codec.DeliveryNotIntended(2)) },
		func(v *codec.SRISMRequest) { v.SMRPSMEA = strings.Repeat("a", 13) },
		func(v *codec.SRISMRequest) { v.IMSI = "12345" },
		func(v *codec.SRISMRequest) { v.CorrelationID = codec.Some(codec.CorrelationID{}) },
		func(v *codec.SRISMRequest) {
			v.CorrelationID = codec.Some(codec.CorrelationID{HLRID: "!", SIPURIB: "sip:b"})
		},
		func(v *codec.SRISMRequest) { v.Extensions = codec.Extensions{PCS: true} },
	} {
		b := query()
		edit(&b.Request)
		if _, err := b.Marshal(); err != codec.ErrParameter {
			t.Fatalf("invalid request %v", err)
		}
	}
	b := query()
	b.Request.CorrelationID = codec.Some(codec.CorrelationID{SIPURIB: strings.Repeat("a", 4096)})
	if _, err := b.Marshal(); err != codec.ErrTCAP {
		t.Fatal("oversize frame")
	}
	for _, edit := range []func(*codec.SRISMResult){
		func(v *codec.SRISMResult) { v.Indicator = 123 },
		func(v *codec.SRISMResult) { v.AdditionalNumber = v.ThirdNumber },
		func(v *codec.SRISMResult) {
			v.ThirdNumber = codec.Some(codec.AdditionalNumber{Address: codec.Address{Digits: "123"}})
		},
		func(v *codec.SRISMResult) { v.SMSF3GPPNumber = codec.Some(codec.Address{}) },
		func(v *codec.SRISMResult) {
			v.NetworkNodeDiameter = codec.Some(codec.DiameterAddress{Name: "a.example", Realm: "\xff.example"})
		},
		func(v *codec.SRISMResult) {
			v.IPSMGWGuidance = codec.Some(codec.IPSMGWGuidance{Minimum: 29, Recommended: 600})
		},
		func(v *codec.SRISMResult) {
			v.IPSMGWGuidance = codec.Some(codec.IPSMGWGuidance{Minimum: 30, Recommended: 601})
		},
	} {
		e, v := success(), optionalResult(t)
		edit(&v)
		e.Reply = v
		if _, err := e.Marshal(); err != codec.ErrParameter {
			t.Fatalf("invalid result %v", err)
		}
	}
}

func TestSMSFCapability(t *testing.T) {
	v := success().Reply.(codec.SRISMResult)
	for _, edit := range []func(*codec.SRISMResult){
		func(v *codec.SRISMResult) { v.Indicator = codec.SMSF3GPPNode },
		func(v *codec.SRISMResult) { v.Indicator = codec.SMSFNon3GPPNode },
		func(v *codec.SRISMResult) { v.SMSF3GPPNumber = codec.Some(codec.Address{Digits: "123"}) },
		func(v *codec.SRISMResult) { v.SMSFNon3GPPNumber = codec.Some(codec.Address{Digits: "123"}) },
		func(v *codec.SRISMResult) {
			v.SMSF3GPPDiameter = codec.Some(codec.DiameterAddress{Name: "a.example", Realm: "b.example"})
		},
		func(v *codec.SRISMResult) {
			v.SMSFNon3GPPDiameter = codec.Some(codec.DiameterAddress{Name: "a.example", Realm: "b.example"})
		},
	} {
		r := v
		edit(&r)
		for _, reply := range []codec.SRISMReply{r, &r} {
			frame := codec.SRISMResponse{Reply: reply}
			if frame.CheckSMSFSupport(false) != codec.ErrParameter || frame.CheckSMSFSupport(true) != nil {
				t.Fatal("capability mismatch")
			}
		}
	}
	if (codec.SRISMResponse{Reply: optionalResult(t)}).CheckSMSFSupport(false) != nil {
		t.Fatal("legacy number slots")
	}
}

func TestNonzeroEnums(t *testing.T) {
	b := query()
	b.Request.SMRPMTI = codec.Some(codec.SMSStatusReport)
	b.Request.DeliveryNotIntended = codec.Some(codec.OnlyMCCMNCRequested)
	b.Request.SMRPSMEA = strings.Repeat("a", 12)
	b.Request.CorrelationID = codec.Some(codec.CorrelationID{SIPURIB: "sip:b"})
	data, err := b.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	if got, err := codec.ParseSRISMBegin(data); err != nil || got != b {
		t.Fatal("nonzero enums")
	}
	for _, n := range []codec.SubscriberDiagnostic{codec.GPRSEPSSubscriptionUnknown, codec.NPDBMismatch, 3} {
		e := unknown()
		e.Reply = codec.UnknownSubscriber{Parameter: codec.Some(codec.UnknownSubscriberParam{Diagnostic: codec.Some(n), Extensions: codec.Extensions{Container: true}})}
		data, err := e.Marshal()
		if n == 3 {
			if err != codec.ErrParameter {
				t.Fatal("reserved diagnostic emitted")
			}
			continue
		}
		if err != nil {
			t.Fatal(err)
		}
		if got, err := codec.ParseSRISMEnd(data); err != nil || got != e {
			t.Fatal("diagnostic")
		}
	}
}
