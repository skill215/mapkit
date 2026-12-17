// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Strict directional TPDU parsing with owned payloads and concatenation metadata.
// SPDX-AI-Date: 2026-12-16

package sms

import (
	"bytes"

	"github.com/gomaja/go-sms/encoding/gsm7"
	"github.com/gomaja/go-sms/encoding/tpdu"
	"github.com/gomaja/go-sms/encoding/ucs2"
)

func decode(d Direction, raw []byte) (Segment, error) {
	if len(raw) == 0 {
		return Segment{}, ErrMalformed
	}
	if len(raw) > 164 {
		return Segment{}, ErrSize
	}
	p := tpdu.TPDU{}
	switch d {
	case MT:
		if raw[0]&3 != 0 {
			return Segment{}, ErrDirection
		}
		if raw[0]&0x10 != 0 {
			return Segment{}, ErrMalformed
		}
		p.Direction = tpdu.MT
	case MO:
		if raw[0]&3 != 1 {
			return Segment{}, ErrDirection
		}
		p.Direction = tpdu.MO
	default:
		return Segment{}, ErrDirection
	}
	// Inspect also reports recoverable layout errors such as ignored
	// malformed headers and invalid dates. Reject those in this profile.
	if issues, err := p.Inspect(raw); err != nil || len(issues) != 0 {
		return Segment{}, ErrMalformed
	}
	f := Fields{Direction: d, PID: p.PID, DCS: DCS(p.DCS), ReplyPath: p.FirstOctet.RP()}
	a := p.OA
	if d == MT {
		f.MoreMessages = !p.FirstOctet.MMS()
		f.LoopPrevention = p.FirstOctet.LP()
		f.StatusReport = p.FirstOctet.SRI()
		f.Timestamp = p.SCTS.Time
	} else {
		a = p.DA
		f.Reference = p.MR
		f.RejectDuplicates = p.FirstOctet.RD()
		f.StatusReport = p.FirstOctet.SRR()
		if p.VP.EFI&0x80 != 0 {
			return Segment{}, ErrField
		}
		f.Validity = Validity{Format: ValidityFormat(p.VP.Format), Time: p.VP.Time.Time, Duration: p.VP.Duration, Indicator: p.VP.EFI}
	}
	f.Address = Address{TOA: a.TOA, Value: a.Addr}
	if _, err := f.Address.wire(); err != nil {
		return Segment{}, err
	}
	// Inspect accepts some header-only TPDUs whose TP-UDL omits a
	// fill septet, and addresses with skipped fillers. Check that no
	// layout repair was needed. Parse still retains the original bytes.
	encoded, err := p.MarshalBinary()
	if err != nil || !bytes.Equal(raw, encoded) {
		return Segment{}, ErrMalformed
	}
	s := Segment{Fields: f}
	if err := s.readHeader(p.UDH); err != nil {
		return Segment{}, err
	}
	if err := s.readData(p.UD); err != nil {
		return Segment{}, err
	}
	return s, nil
}

func (s *Segment) readHeader(h tpdu.UserDataHeader) error {
	for _, ie := range h {
		switch ie.ID {
		case tpdu.IEIConcat8Bit, tpdu.IEIConcat16Bit:
			c, err := ie.ConcatInfo()
			if err != nil || !c.Valid() || s.Total != 0 {
				return ErrMalformed
			}
			s.ConcatRef, s.Concat16 = uint16(c.Ref), c.Ref16Bit
			s.Part, s.Total = uint8(c.Seqno), uint8(c.Total)
		case tpdu.IEINationalLanguageLockingShift, tpdu.IEINationalLanguageSingleShift:
			return ErrCoding
		default:
			s.Header = append(s.Header, Element{ID: ie.ID, Data: bytes.Clone(ie.Data)})
		}
	}
	return nil
}

func (s *Segment) readData(b []byte) error {
	a, err := s.DCS.Alphabet()
	if err != nil {
		return err
	}
	switch a {
	case GSM7:
		text, err := gsm7.Decode(b, gsm7.Strict)
		if err != nil {
			return ErrCoding
		}
		s.Text = string(text)
	case UCS2:
		// go-sms also accepts UTF-16. UCS-2 excludes every surrogate,
		// including a paired one. Do not replace malformed code units.
		for i := 0; i < len(b); i += 2 {
			if b[i] >= 0xd8 && b[i] <= 0xdf {
				return ErrCoding
			}
		}
		text, err := ucs2.Decode(b)
		if err != nil {
			return ErrCoding
		}
		s.Text = string(text)
	case Binary:
		s.Binary = bytes.Clone(b)
	}
	return nil
}
