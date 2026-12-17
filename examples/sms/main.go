// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Synthetic MT and MO payload construction and exact MAP relay field checks.
// SPDX-AI-Date: 2026-12-16

// Command sms demonstrates offline payload preparation for an application
// such as mapsim. It performs no MAP operation or network transmission.
package main

import (
	"bytes"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/skill215/mapkit/codec"
	"github.com/skill215/mapkit/sms"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	centre := codec.Some(codec.Address{Digits: "99900002"})
	mt := sms.Fields{
		Direction: sms.MT, Address: sms.Address{TOA: 0xd0, Value: "Lab"},
		Timestamp: time.Date(2026, 12, 16, 12, 34, 56, 0, time.UTC),
		DCS:       sms.GSM7, ConcatRef: 42,
	}
	delivery, err := mt.EncodeText(strings.Repeat("a", 159) + "€")
	if err != nil {
		return err
	}
	if err = check(codec.SMRPDA{IMSI: codec.Some("001010000000042")}, codec.SMRPOA{ServiceCentre: centre}, sms.MT, delivery); err != nil {
		return err
	}
	fmt.Printf("MT SMS-DELIVER verified (%d segments)\n", len(delivery))

	mo := sms.Fields{
		Direction: sms.MO, Address: sms.Address{TOA: 0x91, Value: "99900003"},
		DCS: sms.Binary, Reference: 7,
		Validity: sms.Validity{Format: sms.Relative, Duration: time.Hour},
	}
	submission, err := mo.EncodeBinary([]byte{0, 1, 0xff})
	if err != nil {
		return err
	}
	if err = check(codec.SMRPDA{ServiceCentre: centre}, codec.SMRPOA{MSISDN: codec.Some(codec.Address{Digits: "99900001"})}, sms.MO, submission); err != nil {
		return err
	}
	fmt.Printf("MO SMS-SUBMIT verified (%d segment)\n", len(submission))
	return nil
}

// Check the three separate BER fields. A complete ForwardSM argument
// also needs the operation's context and address-choice rules.
func check(da codec.SMRPDA, oa codec.SMRPOA, d sms.Direction, parts []sms.TPDU) error {
	dest, err := da.MarshalBER()
	if err != nil {
		return err
	}
	if got, err := codec.ParseSMRPDA(dest); err != nil || got != da {
		return fmt.Errorf("destination mismatch")
	}
	origin, err := oa.MarshalBER()
	if err != nil {
		return err
	}
	if got, err := codec.ParseSMRPOA(origin); err != nil || got != oa {
		return fmt.Errorf("originator mismatch")
	}
	for i, p := range parts {
		ui, err := codec.NewSMRPUI(p.Bytes())
		if err != nil {
			return err
		}
		b, err := ui.MarshalBER()
		if err != nil {
			return err
		}
		received, err := codec.ParseSMRPUI(b)
		if err != nil {
			return err
		}
		tp, err := received.TPDU(d)
		if err != nil {
			return err
		}
		if !bytes.Equal(tp.Bytes(), p.Bytes()) {
			return fmt.Errorf("TPDU changed")
		}
		s, err := tp.Decode()
		if err != nil {
			return err
		}
		if len(parts) > 1 && (int(s.Part) != i+1 || int(s.Total) != len(parts)) {
			return fmt.Errorf("invalid segment numbering")
		}
	}
	return nil
}
