// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Independent ReadyForSM wire vectors, parameter validation, fuzz checks and codec benchmarks.
// SPDX-AI-Date: 2026-12-16

package codec_test

import (
	"bytes"
	"reflect"
	"testing"

	"github.com/skill215/mapkit/codec"
)

func readyBegin() codec.ReadyForSMBegin {
	return codec.ReadyForSMBegin{OTID: tid, InvokeID: 7, Request: codec.ReadyForSMRequest{IMSI: "001010000000042", AlertReason: codec.MSPresent}}
}

func readyFrame(reply codec.ReadyForSMReply) codec.ReadyForSMResponse {
	return codec.ReadyForSMResponse{Kind: codec.End, DTID: tid, InvokeID: 7, Accept: true, Reply: reply}
}

func decodeReady(b []byte) (codec.ReadyForSMResponse, error) {
	e, err := codec.ParseEnvelope(b)
	if err != nil {
		return codec.ReadyForSMResponse{}, err
	}
	return e.ReadyForSMResponse()
}

func TestReadyForSMFixtures(t *testing.T) {
	present := readyBegin()
	memory, gprs, ims := present, present, present
	memory.Request.IMSI, memory.Request.AlertReason = "001010", codec.MemoryAvailable
	gprs.Request.Indicator, gprs.Request.MaximumUEAvailabilityTime = codec.GPRSNode, codec.Some(uint32(0))
	ims.Request.Indicator, ims.Request.Extensions.Container = codec.IMSNode, true
	for file, want := range map[string]codec.ReadyForSMBegin{"present": present, "memory": memory, "gprs": gprs, "ims": ims} {
		data := fixture(t, "ready-"+file)
		b, err := want.Marshal()
		if err != nil || !bytes.Equal(data, b) {
			t.Fatalf("%s encode %x %v", file, b, err)
		}
		got, err := codec.ParseReadyForSMBegin(data)
		clear(data)
		if err != nil || got != want {
			t.Fatalf("%s decode %+v %v", file, got, err)
		}
	}
	for file, reply := range map[string]codec.ReadyForSMReply{
		"bare":       codec.ReadyForSMResult{},
		"continue":   codec.ReadyForSMResult{},
		"empty":      codec.ReadyForSMResult{Parameter: codec.Some(codec.ReadyForSMResultParam{})},
		"container":  codec.ReadyForSMResult{Parameter: codec.Some(codec.ReadyForSMResultParam{Extensions: codec.Extensions{Container: true}})},
		"unknown":    codec.ReadyForSMError{Code: codec.UnknownSubscriberCode, Parameter: codec.Some(codec.ReadyForSMErrorParam{Diagnostic: codec.Some(codec.IMSIUnknown)})},
		"facility":   codec.ReadyForSMError{Code: codec.FacilityNotSupported, Parameter: codec.Some(codec.ReadyForSMErrorParam{})},
		"missing":    codec.ReadyForSMError{Code: codec.DataMissing},
		"unexpected": codec.ReadyForSMError{Code: codec.UnexpectedDataValue, Parameter: codec.Some(codec.ReadyForSMErrorParam{UnexpectedSubscriber: true})},
	} {
		want := readyFrame(reply)
		if file == "continue" {
			want.Kind, want.OTID = codec.Continue, "\x00\xbe\x01"
		}
		data := fixture(t, "ready-"+file)
		b, err := want.Marshal()
		if err != nil || !bytes.Equal(data, b) {
			t.Fatalf("%s encode %x %v", file, b, err)
		}
		got, err := decodeReady(data)
		clear(data)
		if err != nil || got != want {
			t.Fatalf("%s decode %+v %v", file, got, err)
		}
	}
}

func TestReadyForSMErrorTypes(t *testing.T) {
	report := reflect.TypeFor[codec.ReportSMDeliveryStatusErrorParam]()
	ready := reflect.TypeFor[codec.ReadyForSMErrorParam]()
	if report.Name() != "ReportSMDeliveryStatusErrorParam" || ready.Name() != "ReadyForSMErrorParam" || report == ready {
		t.Fatalf("unexpected public MAP error types %v and %v", report, ready)
	}
}

func TestReadyForSMFields(t *testing.T) {
	ext := codec.Extensions{Container: true, PCS: true}
	for _, reason := range []codec.AlertReason{codec.MSPresent, codec.MemoryAvailable} {
		for _, indicator := range []codec.NodeIndicator{codec.NoNodeIndicator, codec.GPRSNode, codec.IMSNode} {
			b := readyBegin()
			b.InvokeID = -128
			b.Request.AlertReason, b.Request.Indicator, b.Request.Extensions = reason, indicator, ext
			if reason == codec.MSPresent && indicator != codec.IMSNode {
				b.Request.MaximumUEAvailabilityTime = codec.Some(^uint32(0))
			}
			data, err := b.Marshal()
			if err != nil {
				t.Fatal(err)
			}
			if got, err := codec.ParseReadyForSMBegin(data); err != nil || got != b {
				t.Fatal(got, err)
			}
		}
	}
	check := func(reply codec.ReadyForSMReply) {
		t.Helper()
		want := readyFrame(reply)
		want.Accept, want.InvokeID = false, -1
		b, err := want.Marshal()
		if err != nil {
			t.Fatal(err)
		}
		if got, err := decodeReady(b); err != nil || got != want {
			t.Fatal(got, err)
		}
	}
	check(codec.ReadyForSMResult{Parameter: codec.Some(codec.ReadyForSMResultParam{Extensions: ext})})
	for _, code := range []codec.MAPErrorCode{codec.DataMissing, codec.FacilityNotSupported, codec.UnknownSubscriberCode, codec.UnexpectedDataValue} {
		e := codec.ReadyForSMError{Code: code}
		check(e)
		e.Parameter = codec.Some(codec.ReadyForSMErrorParam{})
		check(e)
		e.Parameter = codec.Some(codec.ReadyForSMErrorParam{Extensions: ext})
		check(e)
	}
	if _, err := reportFrame(codec.ReportSMDeliveryStatusError{Code: codec.FacilityNotSupported}).Marshal(); err != codec.ErrComponent {
		t.Fatal("ReadyForSM error escaped into report", err)
	}
}

func TestReadyForSMInvalid(t *testing.T) {
	const imsi = "001010000000042"
	for _, req := range []codec.ReadyForSMRequest{
		{}, {IMSI: "00101"}, {IMSI: imsi + "1"}, {IMSI: "00101a"}, {IMSI: imsi, AlertReason: 2},
		{IMSI: imsi, Indicator: codec.SMSF3GPPNode},
		{IMSI: imsi, AlertReason: codec.MemoryAvailable, MaximumUEAvailabilityTime: codec.Some(uint32(0))},
		{IMSI: imsi, Indicator: codec.IMSNode, MaximumUEAvailabilityTime: codec.Some(uint32(0))},
		{IMSI: imsi, Extensions: codec.Extensions{PCS: true}},
	} {
		if _, err := (codec.ReadyForSMBegin{OTID: tid, Request: req}).Marshal(); err != codec.ErrParameter {
			t.Fatal(req, err)
		}
	}
	for _, reply := range []codec.ReadyForSMReply{
		(*codec.ReadyForSMResult)(nil), (*codec.ReadyForSMError)(nil),
		codec.ReadyForSMError{Code: codec.SystemFailure},
		codec.ReadyForSMError{Code: codec.MessageWaitingListFull},
		codec.ReadyForSMError{Code: codec.FacilityNotSupported, Parameter: codec.Some(codec.ReadyForSMErrorParam{Diagnostic: codec.Some(codec.IMSIUnknown)})},
		codec.ReadyForSMError{Code: codec.DataMissing, Parameter: codec.Some(codec.ReadyForSMErrorParam{UnexpectedSubscriber: true})},
		codec.ReadyForSMResult{Parameter: codec.Some(codec.ReadyForSMResultParam{Extensions: codec.Extensions{PCS: true}})},
	} {
		if _, err := readyFrame(reply).Marshal(); err == nil {
			t.Fatalf("accepted %+v", reply)
		}
	}
}

func TestReadyForSMWire(t *testing.T) {
	edit := func(tail string) []byte { return editFixture(t, "ready-present", "0a0100", tail, 1, 41, 43, 51) }
	for _, tail := range []string{
		"", "0a0102", "0a01ff", "0a020100", // Missing, unknown, negative and oversized reasons.
		"0a010005008100", "0a0100050100", // Both indicators or invalid NULL.
		"0a01000403000000", "0a0101040400000000", "0a01008100040400000000",
		"0a010082008100", "0a010082000500", "0a010082000a0100",
		"0a010082003000", "0a010082008003000101", "0a0100c100",
	} {
		if _, err := codec.ParseReadyForSMBegin(edit(tail)); err == nil {
			t.Errorf("accepted tail %s", tail)
		}
	}
	for _, data := range [][]byte{
		editFixture(t, "ready-present", "001803", "001802"),
		editFixture(t, "ready-present", "020142", "020140"),
		editFixture(t, "ready-present", "40f2", "40af"),
		editFixture(t, "ready-present", "40f2", "f0f2"),
		editFixture(t, "ready-present", "40f2", "4002"),
		editFixture(t, "ready-memory", "8003000101", "80030001f1"),
		fixture(t, "alert-begin"),
	} {
		if _, err := codec.ParseReadyForSMBegin(data); err == nil {
			t.Errorf("accepted %x", data)
		}
	}
	for _, b := range [][]byte{
		fixture(t, "report-bare"), fixture(t, "ready-present"),
		editFixture(t, "ready-empty", "020142", "02012f"),
		editFixture(t, "ready-empty", "423000", "420500"),
		editFixture(t, "ready-empty", "423000", "42", 1, 53, 55, 60),
		editFixture(t, "ready-missing", "020123", "020122"),
		editFixture(t, "ready-missing", "020123", "020121"),
		editFixture(t, "ready-missing", "020123", "02020123", 1, 53, 55),
	} {
		if _, err := decodeReady(b); err == nil {
			t.Errorf("accepted %x", b)
		}
	}
	partial, err := codec.ParseReadyForSMBegin(edit("0a01008200"))
	if err != nil || !partial.Request.Extensions.Ignored || partial.Request.IMSI != readyBegin().Request.IMSI {
		t.Fatal(partial, err)
	}
	if _, err = partial.Marshal(); err != codec.ErrIgnoredFields {
		t.Fatal(err)
	}
	for _, b := range [][]byte{
		editFixture(t, "ready-empty", "423000", "4230028200", 1, 53, 55, 60),
		editFixture(t, "ready-facility", "153000", "1530028000", 1, 53, 55),
		editFixture(t, "ready-unknown", "0a0100", "0a017f"),
	} {
		got, err := decodeReady(b)
		if err != nil {
			t.Fatal(err)
		}
		if _, err = got.Marshal(); err != codec.ErrIgnoredFields {
			t.Fatal("partial reply", got, err)
		}
	}
}

func BenchmarkReadyForSMCodec(b *testing.B) {
	benchmarkFrame(b, "Begin", "ready-present", codec.ParseReadyForSMBegin)
	benchmarkFrame(b, "GPRS", "ready-gprs", codec.ParseReadyForSMBegin)
	benchmarkFrame(b, "Bare", "ready-bare", decodeReady)
	benchmarkFrame(b, "Empty", "ready-empty", decodeReady)
	benchmarkFrame(b, "UnknownSubscriber", "ready-unknown", decodeReady)
}

func FuzzReadyForSM(f *testing.F) {
	for _, file := range []string{"present", "memory", "gprs", "ims", "bare", "continue", "empty", "container", "unknown", "facility", "missing", "unexpected"} {
		f.Add(fixture(f, "ready-"+file))
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		if b, err := codec.ParseReadyForSMBegin(data); err == nil {
			out, err := b.Marshal()
			if err == codec.ErrIgnoredFields {
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if got, err := codec.ParseReadyForSMBegin(out); err != nil || got != b {
				t.Fatal(got, err)
			}
		}
		if r, err := decodeReady(data); err == nil {
			out, err := r.Marshal()
			if err == codec.ErrIgnoredFields {
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if got, err := decodeReady(out); err != nil || !reflect.DeepEqual(got, r) {
				t.Fatal(got, err)
			}
		}
	})
}
