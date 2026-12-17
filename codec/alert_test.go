// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Independent Alert v2 fixtures, conditional fields, version boundaries, benchmarks and fuzzing.
// SPDX-AI-Date: 2026-12-16

package codec_test

import (
	"bytes"
	"testing"

	"github.com/skill215/mapkit/codec"
)

func alertBegin() codec.AlertServiceCentreBegin {
	return codec.AlertServiceCentreBegin{OTID: tid, InvokeID: 7, Request: codec.AlertServiceCentreRequest{
		MSISDN: "99900001", ServiceCentreAddress: "99900002",
	}}
}

func alertEvent() codec.AlertServiceCentreBegin {
	b := alertBegin()
	b.Request.MSISDN = codec.DummyMSISDN
	b.Request.IMSI = "001010000000042"
	b.Request.SMSGMSCAlertEvent = codec.Some(codec.MSAvailableForMTSMS)
	return b
}

func decodeAlert(data []byte) (codec.AlertServiceCentreResponse, error) {
	e, err := codec.ParseEnvelope(data)
	if err != nil {
		return codec.AlertServiceCentreResponse{}, err
	}
	return e.AlertServiceCentreResponse()
}

func TestAlertServiceCentreFixtures(t *testing.T) {
	for file, want := range map[string]codec.AlertServiceCentreBegin{"alert-begin": alertBegin(), "alert-event": alertEvent()} {
		data := fixture(t, file)
		b, err := want.Marshal()
		if err != nil || !bytes.Equal(data, b) {
			t.Fatalf("%s encode %x %v", file, b, err)
		}
		got, err := codec.ParseAlertServiceCentreBegin(data)
		clear(data)
		if err != nil || got != want {
			t.Fatalf("%s decode %+v %v", file, got, err)
		}
	}
	for file, reply := range map[string]codec.AlertServiceCentreReply{
		"alert-result":     codec.AlertServiceCentreResult{},
		"alert-system":     codec.AlertServiceCentreError{Code: codec.SystemFailure, NetworkResource: codec.Some(uint8(0))},
		"alert-missing":    codec.AlertServiceCentreError{Code: codec.DataMissing},
		"alert-unexpected": codec.AlertServiceCentreError{Code: codec.UnexpectedDataValue},
	} {
		data := fixture(t, file)
		want := codec.AlertServiceCentreResponse{Kind: codec.End, DTID: tid, Accept: true, InvokeID: 7, Reply: reply}
		b, err := want.Marshal()
		if err != nil || !bytes.Equal(data, b) {
			t.Fatalf("%s encode %x %v", file, b, err)
		}
		got, err := decodeAlert(data)
		if err != nil || got != want {
			t.Fatalf("%s decode %+v %v", file, got, err)
		}
	}
}

func TestAlertServiceCentreFields(t *testing.T) {
	normal := alertBegin().Request
	gmsc := alertEvent().Request
	moved := gmsc
	moved.SMSGMSCAlertEvent = codec.Some(codec.MSUnderNewServingNode)
	d := codec.Some(codec.DiameterAddress{Name: "node.example", Realm: "realm.example"})
	n := codec.Some(codec.Address{Digits: "99900003"})
	round := func(r codec.AlertServiceCentreRequest) {
		t.Helper()
		b := codec.AlertServiceCentreBegin{OTID: tid, InvokeID: -128, Request: r}
		data, err := b.Marshal()
		if err != nil {
			t.Fatal(err)
		}
		got, err := codec.ParseAlertServiceCentreBegin(data)
		clear(data)
		if err != nil || got != b {
			t.Fatalf("%+v %v want %+v", got, err, b)
		}
	}
	normal.MaximumUEAvailabilityTime = codec.Some(uint32(0))
	round(normal)
	normal.MSISDN = codec.DummyMSISDN
	normal.IMSI = gmsc.IMSI
	round(normal)
	normal.IMSI = ""
	normal.CorrelationID = codec.Some(codec.CorrelationID{SIPURIB: "sip:sms@example.invalid"})
	round(normal)
	gmsc.SMSGMSCDiameterAddress = d
	round(gmsc)
	moved.SMSGMSCDiameterAddress = d
	round(moved)
	for i := range 5 {
		r := moved
		switch i {
		case 0:
			r.NewSGSNNumber, r.NewSGSNDiameterAddress = n, d
		case 1:
			r.NewMMENumber, r.NewMMEDiameterAddress = n, d
		case 2:
			r.NewMSCNumber = n
		case 3:
			r.NewSGSNDiameterAddress = d
		case 4:
			r.NewMMENumber = n
		}
		round(r)
	}
	normal = alertBegin().Request
	bad := func(r codec.AlertServiceCentreRequest, edit func(*codec.AlertServiceCentreRequest)) {
		t.Helper()
		edit(&r)
		if _, err := (codec.AlertServiceCentreBegin{OTID: tid, Request: r}).Marshal(); err != codec.ErrParameter {
			t.Fatalf("accepted %+v, %v", r, err)
		}
	}
	bad(normal, func(r *codec.AlertServiceCentreRequest) { r.MSISDN = "" })
	bad(normal, func(r *codec.AlertServiceCentreRequest) { r.ServiceCentreAddress = "x" })
	bad(normal, func(r *codec.AlertServiceCentreRequest) { r.ServiceCentreType, _ = codec.NewAddressType(1, 6) })
	bad(normal, func(r *codec.AlertServiceCentreRequest) { r.MSISDN = codec.DummyMSISDN })
	bad(normal, func(r *codec.AlertServiceCentreRequest) { r.IMSI = gmsc.IMSI })
	bad(normal, func(r *codec.AlertServiceCentreRequest) { r.NewMMEDiameterAddress = d })
	bad(normal, func(r *codec.AlertServiceCentreRequest) { r.SMSGMSCDiameterAddress = d })
	bad(normal, func(r *codec.AlertServiceCentreRequest) {
		r.MSISDN = codec.DummyMSISDN
		r.CorrelationID = codec.Some(codec.CorrelationID{SIPURIB: "b", SIPURIA: "a"})
	})
	bad(gmsc, func(r *codec.AlertServiceCentreRequest) { r.IMSI = "" })
	bad(gmsc, func(r *codec.AlertServiceCentreRequest) { r.MSISDN = normal.MSISDN })
	bad(gmsc, func(r *codec.AlertServiceCentreRequest) { r.MaximumUEAvailabilityTime = codec.Some(uint32(0)) })
	bad(gmsc, func(r *codec.AlertServiceCentreRequest) {
		r.CorrelationID = codec.Some(codec.CorrelationID{SIPURIB: "b"})
	})
	bad(gmsc, func(r *codec.AlertServiceCentreRequest) { r.NewMSCNumber = n })
	bad(gmsc, func(r *codec.AlertServiceCentreRequest) { r.SMSGMSCAlertEvent = codec.Some(codec.AlertEvent(2)) })
	bad(moved, func(r *codec.AlertServiceCentreRequest) { r.NewSGSNNumber = n; r.NewMSCNumber = n })
	bad(moved, func(r *codec.AlertServiceCentreRequest) { r.NewMMENumber = codec.Some(codec.Address{}) })
	bad(moved, func(r *codec.AlertServiceCentreRequest) {
		r.NewMMEDiameterAddress = codec.Some(codec.DiameterAddress{})
	})
}

// All edited lengths in these short, synthetic fixtures fit one octet.
func editFixture(t *testing.T, file, old, next string, lengths ...int) []byte {
	t.Helper()
	b, x, y := fixture(t, file), unhex(t, old), unhex(t, next)
	if bytes.Count(b, x) != 1 {
		t.Fatal("ambiguous fixture edit", old)
	}
	b = bytes.Replace(b, x, y, 1)
	for _, i := range lengths {
		b[i] += byte(len(y) - len(x))
	}
	return b
}

func TestAlertServiceCentreWireChecks(t *testing.T) {
	for _, data := range [][]byte{
		editFixture(t, "alert-begin", "001702", "001701"),
		editFixture(t, "alert-begin", "020140", "020131"),
		editFixture(t, "alert-begin", "9199090010", "91990900ab"),
		editFixture(t, "alert-event", "810100", "810102"),
		editFixture(t, "alert-event", "810100", "81020100", 1, 41, 43, 51),
		editFixture(t, "alert-event", "810100", "800400000000810100", 1, 41, 43, 51),
		editFixture(t, "alert-event", "810100", "8101008800810101", 1, 41, 43, 51),
		editFixture(t, "alert-event", "810100", "8101008800040100", 1, 41, 43, 51),
		editFixture(t, "alert-event", "810100", "810100c100", 1, 41, 43, 51),
	} {
		if _, err := codec.ParseAlertServiceCentreBegin(data); err == nil {
			t.Fatalf("accepted %x", data)
		}
	}
	extra := editFixture(t, "alert-event", "810100", "8101008800", 1, 41, 43, 51)
	got, err := codec.ParseAlertServiceCentreBegin(extra)
	if err != nil || !got.Request.Ignored {
		t.Fatal(got, err)
	}
	if _, err = got.Marshal(); err != codec.ErrIgnoredFields {
		t.Fatal(err)
	}

	for _, component := range []string{
		"a2080201073003020140",     // Operation without a parameter.
		"a20a02010730050201403000", // Empty SEQUENCE.
		"a20a02010730050201400500", // NULL.
		"a306020107020101",         // unknownSubscriber.
		"a30702010702020122",       // Out-of-range code with low byte 34.
		"a3080201070201223000",     // v3 systemFailure.
		"a3090201070201220a0108",
		"a3080201070201233000",
		"a3090201070201240a0100",
	} {
		b := editFixture(t, "alert-result", "a203020107", component, 1, 53)
		if _, err := decodeAlert(b); err == nil {
			t.Fatalf("accepted %x", b)
		}
	}
	for p, ac := range map[codec.Procedure]string{codec.MTRelayV3: "001903", codec.MORelayV3: "001503"} {
		b := editFixture(t, "alert-system", "001702", ac)
		if _, err := decodeForward(p)(b); err != codec.ErrParameter {
			t.Fatal("v2 parameter under relay v3", err)
		}
		if _, err := decodeAlert(b); err != codec.ErrDialogue {
			t.Fatal("wrong AARE", err)
		}
	}
}

func TestAlertServiceCentreReply(t *testing.T) {
	r := codec.AlertServiceCentreResponse{Kind: codec.Continue, OTID: "\x01", DTID: tid, InvokeID: -1, Accept: true}
	for _, v := range []codec.AlertServiceCentreReply{
		(*codec.AlertServiceCentreResult)(nil), (*codec.AlertServiceCentreError)(nil),
		codec.AlertServiceCentreError{Code: codec.SMDeliveryFailure},
		codec.AlertServiceCentreError{Code: codec.DataMissing, NetworkResource: codec.Some(uint8(1))},
		codec.AlertServiceCentreError{Code: codec.SystemFailure, NetworkResource: codec.Some(uint8(8))},
	} {
		r.Reply = v
		if _, err := r.Marshal(); err == nil {
			t.Fatalf("accepted %+v", r)
		}
	}
	for _, v := range []codec.AlertServiceCentreReply{
		&codec.AlertServiceCentreResult{}, &codec.AlertServiceCentreError{Code: codec.SystemFailure},
		codec.AlertServiceCentreError{Code: codec.SystemFailure, NetworkResource: codec.Some(uint8(7))},
	} {
		r.Reply = v
		b, err := r.Marshal()
		if err != nil {
			t.Fatal(err)
		}
		got, err := decodeAlert(b)
		if err != nil || got.Reply == nil || got.InvokeID != -1 {
			t.Fatal(got, err)
		}
	}
}

func BenchmarkAlertServiceCentreCodec(b *testing.B) {
	benchmarkFrame(b, "Begin", "alert-begin", codec.ParseAlertServiceCentreBegin)
	benchmarkFrame(b, "Event", "alert-event", codec.ParseAlertServiceCentreBegin)
	benchmarkFrame(b, "Result", "alert-result", decodeAlert)
	benchmarkFrame(b, "SystemFailure", "alert-system", decodeAlert)
}

func FuzzAlertServiceCentre(f *testing.F) {
	for _, name := range []string{"alert-begin", "alert-event", "alert-result", "alert-system", "alert-missing", "alert-unexpected"} {
		f.Add(fixture(f, name))
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		if b, err := codec.ParseAlertServiceCentreBegin(data); err == nil && !b.Request.Ignored {
			x, err := b.Marshal()
			if err != nil {
				t.Fatal(err)
			}
			if got, err := codec.ParseAlertServiceCentreBegin(x); err != nil || got != b {
				t.Fatal(got, err)
			}
		}
		if r, err := decodeAlert(data); err == nil {
			x, err := r.Marshal()
			if err != nil {
				t.Fatal(err)
			}
			got, err := decodeAlert(x)
			if err != nil || got.Reply != r.Reply || got.InvokeID != r.InvokeID {
				t.Fatal(got, err)
			}
		}
	})
}
