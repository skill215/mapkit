// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Offline MT-ForwardSM payload boundaries across SMS, TCAP and SCCP.
// SPDX-AI-Date: 2026-12-17

package sigtran_test

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/skill215/mapkit/codec"
	"github.com/skill215/mapkit/sigtran"
	"github.com/skill215/mapkit/sms"
)

func TestMTForwardSMUDTBudget(t *testing.T) {
	fields := sms.Fields{
		Direction: sms.MT, DCS: sms.GSM7, Address: sms.Address{TOA: 0xd0, Value: "Lab"},
		Timestamp: time.Date(2026, 12, 17, 1, 1, 1, 0, time.UTC),
	}
	parts, err := fields.EncodeText(strings.Repeat("A", 160))
	if err != nil || len(parts) != 1 {
		t.Fatalf("want one SMS-DELIVER, got %d parts, error %v", len(parts), err)
	}
	if size := len(parts[0].Bytes()); size != 156 {
		t.Fatalf("TPDU size = %d, want 156", size)
	}

	// Keep the TPDU and both global titles fixed. The service centre is
	// inside MAP, while each optional SCCP point code costs two octets.
	for _, tc := range []struct {
		name                string
		centreDigits        int
		calledPC, callingPC bool
		beginSize, budget   int
	}{
		{"spare", 8, false, false, 232, 234},
		{"called exact", 8, true, false, 232, 232},
		{"calling exact", 8, false, true, 232, 232},
		{"both over", 8, true, true, 232, 230},
		{"longer centre over", 10, true, false, 233, 232},
		{"GT exact", 12, false, false, 234, 234},
		{"GT over", 14, false, false, 235, 234},
	} {
		t.Run(tc.name, func(t *testing.T) {
			begin := codec.ForwardSMBegin{
				OTID: "\x00\x00\x00\x01", InvokeID: 1,
				Request: codec.MTForwardSMRequest{
					SMRPDA: codec.SMRPDA{IMSI: codec.Some("001010000000042")},
					SMRPOA: codec.SMRPOA{ServiceCentre: codec.Some(codec.Address{Digits: strings.Repeat("9", tc.centreDigits)})},
					TPDU:   parts[0],
				},
			}
			payload, err := begin.Marshal()
			if err != nil || len(payload) != tc.beginSize {
				t.Fatalf("TCAP size = %d, want %d, error %v", len(payload), tc.beginSize, err)
			}
			called, calling := gt(8, 0, "999000000000008"), gt(6, 0, "999000000000006")
			if tc.calledPC {
				called.PointCode = codec.Some(uint16(0x3011))
			}
			if tc.callingPC {
				calling.PointCode = codec.Some(uint16(0x3122))
			}
			limit, err := sigtran.MaxPayload(called, calling)
			if err != nil || limit != tc.budget {
				t.Fatalf("UDT budget = %d, want %d, error %v", limit, tc.budget, err)
			}
			wire, err := (sigtran.UDT{Called: called, Calling: calling, ReturnOnError: true, Payload: payload}).Marshal()
			if tc.beginSize > tc.budget {
				if err != sigtran.ErrTooLarge || wire != nil {
					t.Fatalf("oversize UDT returned %d bytes and %v", len(wire), err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			msg, err := sigtran.ParseSCCP(wire)
			if err != nil {
				t.Fatal(err)
			}
			got, ok := msg.(sigtran.UDT)
			if !ok || got.Called != called || got.Calling != calling || !bytes.Equal(got.Payload, payload) {
				t.Fatal("UDT round trip changed the route or the MT-ForwardSM Begin")
			}
		})
	}
}
