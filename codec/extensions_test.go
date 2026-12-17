// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Receive rules for unknown MAP additions, syntax errors and bounded diagnostics.
// SPDX-AI-Date: 2026-12-16

package codec_test

import (
	"bytes"
	"testing"

	"github.com/gomaja/go-asn1-tcap"
	"github.com/skill215/mapkit/codec"
)

// Extend a short synthetic parameter without using a MAP serializer.
func added(t testing.TB, scope, tail string) []byte {
	t.Helper()
	name := scope
	if scope == "location" {
		name = "result"
	}
	m, err := tcap.Parse(fixture(t, name))
	if err != nil {
		t.Fatal(err)
	}
	var data *[]byte
	switch v := m.(type) {
	case *tcap.Begin:
		data = &v.Components[0].Invoke.Parameter
	case *tcap.End:
		if scope == "unknown" {
			data = &v.Components[0].ReturnError.Parameter
			*data = []byte{0x30, 0}
		} else {
			data = &v.Components[0].ReturnResultLast.Result.Parameter
		}
	case *tcap.Abort:
		data = &v.Dialogue.Abort.UserInformation[0].SingleASN1Type
	}
	b := unhex(t, tail)
	(*data)[1] += byte(len(b))
	if scope == "location" {
		(*data)[13] += byte(len(b))
	}
	*data = append(*data, b...)
	frame, err := m.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	return frame
}

func TestFutureLocationAndResult(t *testing.T) {
	data := fixture(t, "extended-result")
	want := optionalResult(t)
	want.AdditionalNumber, want.ThirdNumber = codec.Optional[codec.AdditionalNumber]{}, codec.Optional[codec.AdditionalNumber]{}
	want.LocationExtensions.Ignored, want.Extensions.Ignored = true, true
	e, err := codec.ParseSRISMEnd(data)
	if err != nil || e.Reply != want || e.Reply.(codec.SRISMResult).RoutingForm() != codec.RoutingIncomplete {
		t.Fatalf("unknown fields %+v %v", e, err)
	}
	if _, err := e.Marshal(); err != codec.ErrIgnoredFields {
		t.Fatal("lost future semantics")
	}
	d, err := codec.InspectSRISM(data)
	if err != nil || d.Kind != codec.End || d.Count != 2 ||
		d.Entries[0] != (codec.Diagnostic{Scope: "result", Field: "result", Class: 2, Tag: 32, Size: 4}) ||
		d.Entries[1] != (codec.Diagnostic{Scope: "location", Field: "location", Class: 2, Tag: 18, Size: 3}) {
		t.Fatalf("diagnostics %+v %v", d, err)
	}
}

func TestIgnoredValues(t *testing.T) {
	for _, tc := range []struct{ tail, field string }{
		{"880102", "sm-RP-MTI"}, {"88010a", "sm-RP-MTI"},
		{"8a020100", "sm-deliveryNotIntended"}, {"8a017f", "sm-deliveryNotIntended"},
		{"910155", "argument"}, {"b103020101", "argument"},
		{"a60ba009300706022a03c101ff", "privateExtension"},
		{"a605a1038201ff", "pcs"}, {"a6028200", "container"},
	} {
		tail := "8700" + tc.tail
		if tc.tail[:2] == "a6" {
			tail = tc.tail + "8700"
		}
		data := added(t, "begin", tail)
		b, err := codec.ParseSRISMBegin(data)
		want := query()
		want.Request.GPRSSupport = true
		want.Request.Extensions = codec.Extensions{Container: tc.tail[:2] == "a6", PCS: tc.field == "pcs", Ignored: true}
		if err != nil || b != want {
			t.Fatalf("%s: %+v %v", tc.field, b, err)
		}
		d, err := codec.InspectSRISM(data)
		if err != nil || d.Count != 1 || d.Entries[0].Field != tc.field {
			t.Fatalf("%s: %+v %v", tc.field, d, err)
		}
		if _, err := b.Marshal(); err != codec.ErrIgnoredFields {
			t.Fatal("partial request encoded")
		}
	}
	e, err := codec.ParseSRISMEnd(added(t, "unknown", "0a0201008200"))
	if err != nil {
		t.Fatal(err)
	}
	v, ok := e.Reply.(codec.UnknownSubscriber).Parameter.Get()
	if !ok || v.Diagnostic.Present() || !v.Extensions.Ignored {
		t.Fatal("diagnostic narrowed")
	}
	if _, err := e.Marshal(); err != codec.ErrIgnoredFields {
		t.Fatal("partial error encoded")
	}
	e, err = codec.ParseSRISMEnd(added(t, "result", "a50802011e02013c8100"))
	if err != nil {
		t.Fatal(err)
	}
	r := e.Reply.(codec.SRISMResult)
	g, ok := r.IPSMGWGuidance.Get()
	if !ok || g.Recommended != 60 || !g.Extensions.Ignored || r.RoutingForm() != codec.RoutingIncomplete {
		t.Fatal("partial guidance")
	}
	if _, err := e.Marshal(); err != codec.ErrIgnoredFields {
		t.Fatal("partial guidance encoded")
	}
}

func TestDiagnosticBound(t *testing.T) {
	data := added(t, "begin", "9100920093009400950096009700980099009a00")
	d, err := codec.InspectSRISM(data)
	if err != nil || d.Count != 10 || len(d.Entries) != 8 || d.Entries[7].Tag != 24 {
		t.Fatalf("limit %+v %v", d, err)
	}
	for _, name := range []string{"map-user-abort", "map-provider-abort"} {
		wire := added(t, name, "30008700")
		got, err := decodeAbort(wire)
		if err != nil || got.Cause != aborts[name] {
			t.Fatalf("MAP abort %+v %v", got, err)
		}
		d, err := codec.InspectSRISM(wire)
		if err != nil || d.Count != 1 {
			t.Fatal("abort diagnostics")
		}
	}
}

func TestExtensionBoundary(t *testing.T) {
	for _, tc := range []struct{ scope, tail string }{
		{"begin", "88010b"}, {"begin", "88020100"}, {"begin", "8801ff"}, {"begin", "8900"},
		{"begin", "8a09010000000000000000"}, {"begin", "8b008700"},
		{"begin", "af03810161"}, {"begin", "af028200"}, {"begin", "af06820161830100"}, {"begin", "af058100820161"}, {"begin", "af08800300010a820161"},
		{"begin", "8101ff"}, {"begin", "91008700"}, {"begin", "c001ff"},
		{"begin", "a602a000"}, {"begin", "a6048200a100"},
		{"result", "a508020301001e02013c"}, {"result", "a50602011d02013c"},
		{"result", "a50302011e"}, {"result", "8600a000"},
		{"location", "0403000102"}, {"location", "85008b00"}, {"location", "90009100"},
		{"location", "a60482029121"}, {"location", "a60480029121a90480029143"},
		{"location", "a60480029221"}, {"location", "8c029221"}, {"location", "92008b00"}, {"location", "9300040400000000"},
		{"unknown", "0a010083000a0101"}, {"map-user-abort", "87008000"},
	} {
		data := added(t, tc.scope, tc.tail)
		d, err := codec.InspectSRISM(data)
		if err == nil || d != (codec.Diagnostics{}) {
			t.Errorf("accepted %s %s", tc.scope, tc.tail)
		}
	}
	// Break BER after wrapping a valid parameter to exercise the receiver.
	for _, tc := range []struct{ from, to string }{
		{"9201ff", "9202ff"}, {"9201ff", "b201ff"}, {"9201ff", "0501ff"},
		{"810591", "810511"}, {"810591", "810500"}, {"04080001", "84080001"},
	} {
		b := bytes.Replace(fixture(t, "extended-result"), unhex(t, tc.from), unhex(t, tc.to), 1)
		if _, err := codec.ParseSRISMEnd(b); err == nil {
			t.Errorf("accepted damage %s", tc.to)
		}
	}
}

func TestRefusalExtensions(t *testing.T) {
	want := codec.AbortMessage{DTID: tid, Cause: codec.DialogueRefusal{HasReason: true, Reason: 2}}
	b, err := want.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	m, err := tcap.Parse(b)
	if err != nil {
		t.Fatal(err)
	}
	info := &m.(*tcap.Abort).Dialogue.Response.UserInformation[0]
	info.SingleASN1Type[1] += 4
	info.SingleASN1Type = append(info.SingleASN1Type, 0x30, 0, 0x87, 0)
	data, err := m.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	if got, err := decodeAbort(data); err != nil || got != want {
		t.Fatalf("refusal %+v %v", got, err)
	}
	d, err := codec.InspectSRISM(data)
	if err != nil || d.Count != 1 || d.Entries[0].Scope != "refusal" {
		t.Fatal("refusal diagnostics")
	}
}

func TestIgnoredFieldsKeepSupportedSiblings(t *testing.T) {
	data := added(t, "begin", "a60ba009300706022a03c101ff88010a8a0201008b009000")
	b, err := codec.ParseSRISMBegin(data)
	if err != nil {
		t.Fatal(err)
	}
	r := b.Request
	if r.SMRPMTI.Present() || r.DeliveryNotIntended.Present() || !r.IPSMGWGuidanceIndicator || !r.SMSFSupport || !r.Extensions.Ignored {
		t.Fatal("unexpected request fields")
	}
	d, err := codec.InspectSRISM(data)
	if err != nil || d.Count != 3 {
		t.Fatal("omission count")
	}
}
