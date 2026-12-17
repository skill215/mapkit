// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Independent report vectors, optional fields, malformed wire forms, benchmarks and fuzz properties.
// SPDX-AI-Date: 2026-12-16

package codec_test

import (
	"bytes"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/skill215/mapkit/codec"
)

func reportBegin(o codec.SMDeliveryOutcome) codec.ReportSMDeliveryStatusBegin {
	return codec.ReportSMDeliveryStatusBegin{OTID: tid, InvokeID: 7, Request: codec.ReportSMDeliveryStatusRequest{
		MSISDN: "99900001", ServiceCentreAddress: "99900002", DeliveryOutcome: o,
	}}
}

func reportFrame(reply codec.ReportSMDeliveryStatusReply) codec.ReportSMDeliveryStatusResponse {
	return codec.ReportSMDeliveryStatusResponse{Kind: codec.End, Accept: true, DTID: tid, InvokeID: 7, Reply: reply}
}

func decodeReport(b []byte) (codec.ReportSMDeliveryStatusResponse, error) {
	e, err := codec.ParseEnvelope(b)
	if err != nil {
		return codec.ReportSMDeliveryStatusResponse{}, err
	}
	return e.ReportSMDeliveryStatusResponse()
}

func reportNodes(t testing.TB, nodes ...codec.SMServingNodeAddress) codec.SMServingNodeList {
	t.Helper()
	list, err := codec.NewSMServingNodeList(nodes...)
	if err != nil {
		t.Fatal(err)
	}
	return list
}

var reportNumber = codec.SMServingNodeAddress{Number: codec.Some(codec.Address{Digits: "99900003"})}
var reportDiameter = codec.SMServingNodeAddress{Diameter: codec.Some(codec.DiameterAddress{Name: "node.example", Realm: "realm.example"})}

func TestReportSMDeliveryStatusFixtures(t *testing.T) {
	absent := reportBegin(codec.DeliveryAbsentSubscriber)
	absent.Request.Diagnostic = codec.Some(uint8(0))
	failed := absent
	failed.Request.FailedSMServingNodes = reportNodes(t, reportNumber)
	for file, want := range map[string]codec.ReportSMDeliveryStatusBegin{
		"memory": reportBegin(codec.DeliveryMemoryCapacityExceeded), "absent": absent,
		"success": reportBegin(codec.DeliverySuccessfulTransfer), "failed": failed,
	} {
		b := fixture(t, "report-"+file)
		data, err := want.Marshal()
		if err != nil || !bytes.Equal(data, b) {
			t.Fatalf("%s encode %x %v", file, data, err)
		}
		if _, err := codec.ParseSRISMBegin(b); err != codec.ErrComponent {
			t.Fatal("report accepted as SRI-SM", err)
		}
		got, err := codec.ParseReportSMDeliveryStatusBegin(b)
		clear(b)
		if err != nil || got != want {
			t.Fatalf("%s decode %+v %v", file, got, err)
		}
	}
	if _, err := codec.ParseReportSMDeliveryStatusBegin(fixture(t, "begin")); err != codec.ErrComponent {
		t.Fatal("SRI-SM as report", err)
	}
	for file, reply := range map[string]codec.ReportSMDeliveryStatusReply{
		"bare":       codec.ReportSMDeliveryStatusResult{},
		"empty":      codec.ReportSMDeliveryStatusResult{Parameter: codec.Some(codec.ReportSMDeliveryStatusResultParam{})},
		"stored":     codec.ReportSMDeliveryStatusResult{Parameter: codec.Some(codec.ReportSMDeliveryStatusResultParam{StoredMSISDN: codec.Some(codec.Address{Digits: "99900004"})})},
		"registered": codec.ReportSMDeliveryStatusResult{Parameter: codec.Some(codec.ReportSMDeliveryStatusResultParam{RegisteredSMServingNodes: reportNodes(t, reportDiameter)})},
		"full":       codec.ReportSMDeliveryStatusError{Code: codec.MessageWaitingListFull},
		"missing":    codec.ReportSMDeliveryStatusError{Code: codec.DataMissing},
		"unexpected": codec.ReportSMDeliveryStatusError{Code: codec.UnexpectedDataValue, Parameter: codec.Some(codec.ReportSMDeliveryStatusErrorParam{UnexpectedSubscriber: true})},
		"unknown":    codec.ReportSMDeliveryStatusError{Code: codec.UnknownSubscriberCode, Parameter: codec.Some(codec.ReportSMDeliveryStatusErrorParam{Diagnostic: codec.Some(codec.IMSIUnknown)})},
	} {
		b := fixture(t, "report-"+file)
		want := reportFrame(reply)
		data, err := want.Marshal()
		if err != nil || !bytes.Equal(data, b) {
			t.Fatalf("%s encode %x %v", file, data, err)
		}
		got, err := decodeReport(b)
		clear(b)
		if err != nil || got != want {
			t.Fatalf("%s decode %+v %v", file, got, err)
		}
		if err = got.CheckServingNodes(true); err != nil {
			t.Fatal(err)
		}
		if err = got.CheckServingNodes(false); (file == "registered") != (err == codec.ErrParameter) {
			t.Fatal(file, err)
		}
	}
}

func TestReportSMDeliveryStatusFields(t *testing.T) {
	round := func(b codec.ReportSMDeliveryStatusBegin) {
		t.Helper()
		data, err := b.Marshal()
		if err != nil {
			t.Fatal(err)
		}
		got, err := codec.ParseReportSMDeliveryStatusBegin(data)
		clear(data)
		if err != nil || got != b {
			t.Fatalf("fields %+v %v", got, err)
		}
	}
	b := reportBegin(codec.DeliveryAbsentSubscriber)
	b.InvokeID = -128
	b.Request.Diagnostic = codec.Some(uint8(255))
	b.Request.MSISDN = codec.DummyMSISDN
	b.Request.IMSI = "001010000000042"
	b.Request.SingleAttemptDelivery = true
	b.Request.Extensions = codec.Extensions{Container: true, PCS: true}
	round(b)
	b.Request.CorrelationID = codec.Some(codec.CorrelationID{SIPURIB: "sip:alert@example.invalid"})
	round(b)
	b.Request.IMSI = ""
	round(b)
	for i := codec.GPRSNode; i <= codec.SMSFNon3GPPNode; i++ {
		b.Request.Indicator = i
		round(b)
	}
	b.Request.Indicator = codec.NoNodeIndicator
	b.Request.GPRSSupport = true
	absent := codec.Some(codec.SMDeliveryStatus{Outcome: codec.DeliveryAbsentSubscriber, Diagnostic: codec.Some(uint8(0))})
	b.Request.AdditionalGPRS = absent
	b.Request.IPSMGW = codec.Some(codec.SMDeliveryStatus{})
	b.Request.SMSF3GPP = absent
	b.Request.SMSFNon3GPP = codec.Some(codec.SMDeliveryStatus{Outcome: codec.DeliveryAbsentSubscriber, Diagnostic: codec.Some(uint8(255))})
	round(b)
	nodes := []codec.SMServingNodeAddress{reportNumber, reportDiameter, reportNumber, reportDiameter, reportNumber}
	b.Request.FailedSMServingNodes = reportNodes(t, nodes...)
	nodes[0] = reportDiameter
	b.Request.FailedSMServingNodes.Addresses()[0] = reportDiameter
	if b.Request.FailedSMServingNodes.Addresses()[0] != reportNumber {
		t.Fatal("mutable list")
	}
	round(b)
	for _, invalid := range [][]codec.SMServingNodeAddress{
		nil, append(nodes, reportNumber), {{}},
		{{Number: reportNumber.Number, Diameter: reportDiameter.Diameter}},
		{{Number: codec.Some(codec.Address{})}}, {{Diameter: codec.Some(codec.DiameterAddress{})}},
	} {
		if _, err := codec.NewSMServingNodeList(invalid...); err != codec.ErrParameter {
			t.Fatal("invalid list", invalid, err)
		}
	}
	roundReply := func(reply codec.ReportSMDeliveryStatusReply) {
		t.Helper()
		r := reportFrame(reply)
		r.Kind, r.OTID, r.InvokeID = codec.Continue, "\x00", -1
		wire, err := r.Marshal()
		if err != nil {
			t.Fatal(err)
		}
		got, err := decodeReport(wire)
		if err != nil || got != r {
			t.Fatalf("reply %x %+v %v", wire, got, err)
		}
	}
	roundReply(codec.ReportSMDeliveryStatusResult{Parameter: codec.Some(codec.ReportSMDeliveryStatusResultParam{
		StoredMSISDN: codec.Some(codec.Address{Digits: "99900004"}), RegisteredSMServingNodes: b.Request.FailedSMServingNodes, Extensions: b.Request.Extensions,
	})})
	for _, code := range []codec.MAPErrorCode{codec.UnknownSubscriberCode, codec.MessageWaitingListFull, codec.DataMissing, codec.UnexpectedDataValue} {
		e := codec.ReportSMDeliveryStatusError{Code: code}
		roundReply(e)
		e.Parameter = codec.Some(codec.ReportSMDeliveryStatusErrorParam{})
		roundReply(e)
		e.Parameter = codec.Some(codec.ReportSMDeliveryStatusErrorParam{Extensions: b.Request.Extensions})
		roundReply(e)
	}
}

func TestReportSMDeliveryStatusInvalid(t *testing.T) {
	zero := codec.Some(uint8(0))
	status := codec.Some(codec.SMDeliveryStatus{Outcome: codec.DeliveryAbsentSubscriber, Diagnostic: zero})
	for name, edit := range map[string]func(*codec.ReportSMDeliveryStatusRequest){
		"address": func(r *codec.ReportSMDeliveryStatusRequest) { r.MSISDN = "" },
		"centre":  func(r *codec.ReportSMDeliveryStatusRequest) { r.ServiceCentreAddress = "xx" },
		"outcome": func(r *codec.ReportSMDeliveryStatusRequest) { r.DeliveryOutcome = 3 },
		"reason":  func(r *codec.ReportSMDeliveryStatusRequest) { r.Diagnostic = zero },
		"primary": func(r *codec.ReportSMDeliveryStatusRequest) { r.Indicator = 5 },
		"dummy":   func(r *codec.ReportSMDeliveryStatusRequest) { r.MSISDN = codec.DummyMSISDN },
		"correlation": func(r *codec.ReportSMDeliveryStatusRequest) {
			r.MSISDN = codec.DummyMSISDN
			r.CorrelationID = codec.Some(codec.CorrelationID{SIPURIA: "a", SIPURIB: "b"})
		},
		"success": func(r *codec.ReportSMDeliveryStatusRequest) {
			r.SingleAttemptDelivery = true
			r.DeliveryOutcome = codec.DeliverySuccessfulTransfer
		},
		"nodes": func(r *codec.ReportSMDeliveryStatusRequest) {
			r.FailedSMServingNodes = reportNodes(t, reportNumber)
			r.DeliveryOutcome = codec.DeliverySuccessfulTransfer
		},
		"additional success": func(r *codec.ReportSMDeliveryStatusRequest) {
			r.SingleAttemptDelivery = true
			r.IPSMGW = codec.Some(codec.SMDeliveryStatus{Outcome: codec.DeliverySuccessfulTransfer})
		},
		"gprs": func(r *codec.ReportSMDeliveryStatusRequest) { r.AdditionalGPRS = status },
		"repeat gprs": func(r *codec.ReportSMDeliveryStatusRequest) {
			r.Indicator = codec.GPRSNode
			r.GPRSSupport = true
			r.AdditionalGPRS = status
		},
		"repeat ims":  func(r *codec.ReportSMDeliveryStatusRequest) { r.Indicator = codec.IMSNode; r.IPSMGW = status },
		"repeat 3gpp": func(r *codec.ReportSMDeliveryStatusRequest) { r.Indicator = codec.SMSF3GPPNode; r.SMSF3GPP = status },
		"repeat non3gpp": func(r *codec.ReportSMDeliveryStatusRequest) {
			r.Indicator = codec.SMSFNon3GPPNode
			r.SMSFNon3GPP = status
		},
		"domain diagnostic": func(r *codec.ReportSMDeliveryStatusRequest) {
			r.IPSMGW = codec.Some(codec.SMDeliveryStatus{Diagnostic: zero})
		},
	} {
		b := reportBegin(codec.DeliveryMemoryCapacityExceeded)
		edit(&b.Request)
		if _, err := b.Marshal(); err != codec.ErrParameter {
			t.Fatalf("%s: %v", name, err)
		}
	}
	for _, r := range []codec.ReportSMDeliveryStatusReply{
		(*codec.ReportSMDeliveryStatusResult)(nil), (*codec.ReportSMDeliveryStatusError)(nil),
		codec.ReportSMDeliveryStatusResult{Parameter: codec.Some(codec.ReportSMDeliveryStatusResultParam{StoredMSISDN: codec.Some(codec.Address{})})},
		codec.ReportSMDeliveryStatusError{Code: codec.SystemFailure},
		codec.ReportSMDeliveryStatusError{Code: codec.DataMissing, Parameter: codec.Some(codec.ReportSMDeliveryStatusErrorParam{UnexpectedSubscriber: true})},
		codec.ReportSMDeliveryStatusError{Code: codec.MessageWaitingListFull, Parameter: codec.Some(codec.ReportSMDeliveryStatusErrorParam{Diagnostic: codec.Some(codec.IMSIUnknown)})},
	} {
		if _, err := reportFrame(r).Marshal(); err == nil {
			t.Fatal(r)
		}
	}
}

func TestReportSMDeliveryStatusWire(t *testing.T) {
	edit := func(replacement string) []byte {
		return editFixture(t, "report-memory", "0a0100", replacement, 1, 41, 43, 51)
	}
	sixNodes := strings.Repeat("80059199090030", 6)
	for _, tail := range []string{
		"0a0103", "0a020100", // Unassigned and truncated-to-zero outcomes.
		"0a01018001ff", "0a010180020100", // Negative and oversized diagnostics.
		"0a010083008600", "0a01008c008f00", // Multiple primary indicators.
		"0a0100850100", "0a0100880100", "0a01008e0100", "0a0100910100", // Orphan diagnostics.
		"0a01008d020100", "0a01028a00", // Invalid additional outcome or single attempt.
		"0a0100b200", "0a0100b203820100", "0a0100b22a" + sixNodes, // Size or CHOICE.
		"0a010093008200", "0a010093000a0100", "0a0100c100", // Hidden repeats or private tags.
	} {
		if _, err := codec.ParseReportSMDeliveryStatusBegin(edit(tail)); err == nil {
			t.Error("accepted", tail)
		}
	}
	got, err := codec.ParseReportSMDeliveryStatusBegin(edit("0a01009300"))
	if err != nil || !got.Request.Extensions.Ignored {
		t.Fatal(got, err)
	}
	if _, err = got.Marshal(); err != codec.ErrIgnoredFields {
		t.Fatal(err)
	}
	for _, b := range [][]byte{
		fixture(t, "result"), fixture(t, "alert-result"),
		editFixture(t, "report-empty", "02012f", "02012d"),
		editFixture(t, "report-empty", "2f3000", "2f0500"),
		editFixture(t, "report-empty", "2f3000", "2f3002a000", 1, 53, 55, 60),
		editFixture(t, "report-empty", "2f3000", "2f302ca02a"+sixNodes, 1, 53, 55, 60),
		editFixture(t, "report-empty", "2f3000", "2f3005a003820100", 1, 53, 55, 60),
		editFixture(t, "report-full", "020121", "020122"),
		editFixture(t, "report-full", "020121", "02020121", 1, 53, 55),
	} {
		if _, err := decodeReport(b); err == nil {
			t.Errorf("accepted %x", b)
		}
	}
	partial, err := decodeReport(editFixture(t, "report-empty", "2f3000", "2f30028100", 1, 53, 55, 60))
	if err != nil {
		t.Fatal(err)
	}
	if _, err = partial.Marshal(); err != codec.ErrIgnoredFields {
		t.Fatal(err)
	}
}

func BenchmarkReportSMDeliveryStatusCodec(b *testing.B) {
	benchmarkFrame(b, "Begin", "report-absent", codec.ParseReportSMDeliveryStatusBegin)
	benchmarkFrame(b, "FailedNodes", "report-failed", codec.ParseReportSMDeliveryStatusBegin)
	benchmarkFrame(b, "Stored", "report-stored", decodeReport)
	benchmarkFrame(b, "RegisteredNodes", "report-registered", decodeReport)
	benchmarkFrame(b, "Full", "report-full", decodeReport)
}

func FuzzReportSMDeliveryStatus(f *testing.F) {
	for _, file := range []string{"absent", "memory", "success", "failed", "bare", "empty", "stored", "registered", "full", "unknown", "unexpected", "missing"} {
		f.Add(fixture(f, "report-"+file))
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		if b, err := codec.ParseReportSMDeliveryStatusBegin(data); err == nil {
			x, err := b.Marshal()
			if errors.Is(err, codec.ErrIgnoredFields) {
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if got, err := codec.ParseReportSMDeliveryStatusBegin(x); err != nil || got != b {
				t.Fatal(got, err)
			}
		}
		if r, err := decodeReport(data); err == nil {
			x, err := r.Marshal()
			if errors.Is(err, codec.ErrIgnoredFields) {
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if got, err := decodeReport(x); err != nil || !reflect.DeepEqual(got, r) {
				t.Fatal(got, err)
			}
		}
	})
}
