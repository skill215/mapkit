// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Strict message encoding, per-call numbering and gomaja TPDU segmentation.
// SPDX-AI-Date: 2026-12-16

package sms

import (
	"unicode/utf8"

	"github.com/gomaja/go-sms/encoding/gsm7"
	"github.com/gomaja/go-sms/encoding/tpdu"
	"github.com/gomaja/go-sms/encoding/ucs2"
)

const (
	maxUserOctets = 140
	maxSeptets    = 160
	maxSegments   = 255
)

// Alphabet returns the base coding without the class bits.
func (d DCS) Alphabet() (DCS, error) {
	if d >= 0x20 || (d&0x10 == 0 && d&3 != 0) || d&12 == 12 {
		return 0, ErrCoding
	}
	return d & 12, nil
}

// EncodeText encodes UTF-8 using the selected alphabet, without substitution
// or automatic alphabet changes. The zero DCS selects GSM 7-bit.
func (f Fields) EncodeText(text string) ([]TPDU, error) {
	if len(text) > maxSegments*maxSeptets*utf8.UTFMax {
		return nil, ErrSize
	}
	if !utf8.ValidString(text) {
		return nil, ErrCoding
	}
	a, err := f.DCS.Alphabet()
	if err != nil {
		return nil, err
	}
	var data []byte
	switch a {
	case GSM7:
		data, err = gsm7.Encode([]byte(text))
	case UCS2:
		data, err = ucs2.Encode([]rune(text))
	default:
		return nil, ErrCoding
	}
	if err != nil {
		return nil, ErrCoding
	}
	return f.encode(data)
}

// EncodeBinary requires an 8-bit DCS. Input octets are user data only.
func (f Fields) EncodeBinary(data []byte) ([]TPDU, error) {
	if a, err := f.DCS.Alphabet(); err != nil || a != Binary {
		return nil, ErrCoding
	}
	if len(data) > maxSegments*maxUserOctets {
		return nil, ErrSize
	}
	return f.encode(data)
}

// fixedRef supplies one concatenation reference for this message only.
// Segment increments the template MR independently for each SUBMIT.
type fixedRef uint16

func (r fixedRef) Count() int { return int(r) }

func (f Fields) encode(data []byte) ([]TPDU, error) {
	if len(data) > maxSegments*maxSeptets {
		return nil, ErrSize
	}
	if !f.Concat16 && f.ConcatRef > 255 {
		return nil, ErrField
	}
	p, err := f.template()
	if err != nil {
		return nil, err
	}
	opts := []tpdu.SegmentationOption{tpdu.WithConcatRef(fixedRef(f.ConcatRef))}
	if f.Concat16 {
		opts = append(opts, tpdu.With16BitConcatRef)
	}
	parts, err := p.Segment(data, opts...)
	if err != nil {
		return nil, ErrSize
	}
	out := make([]TPDU, len(parts))
	for i := range parts {
		b, err := parts[i].MarshalBinary()
		if err != nil {
			return nil, ErrField
		}
		out[i] = TPDU{dir: f.Direction, raw: string(b)}
	}
	return out, nil
}

func (a Address) wire() (tpdu.Address, error) {
	v := tpdu.Address{TOA: a.TOA, Addr: a.Value}
	if len(a.Value) == 0 || len(a.Value) > 44 || a.TOA&0x80 == 0 || a.TOA&0x70 == 0x70 {
		return v, ErrField
	}
	if a.TOA&0x70 == 0x50 {
		if a.TOA != 0xd0 {
			return v, ErrField
		}
	} else {
		switch a.TOA & 15 {
		case 0, 1, 3, 4, 5, 6, 8, 9, 10:
		default:
			return v, ErrField
		}
		for _, c := range a.Value {
			if c < '0' || c > '9' {
				return v, ErrField
			}
		}
	}
	return v, nil
}

func (v Validity) wire() (tpdu.ValidityPeriod, error) {
	var w tpdu.ValidityPeriod
	switch v.Format {
	case NoValidity:
		if v != (Validity{}) {
			return w, ErrField
		}
		return w, nil
	case Absolute:
		if v.Time.IsZero() || v.Time.Nanosecond() != 0 || v.Duration != 0 || v.Indicator != 0 {
			return w, ErrField
		}
		w.SetAbsolute(tpdu.Timestamp{Time: v.Time})
	case Relative:
		if !v.Time.IsZero() || v.Indicator != 0 {
			return w, ErrField
		}
		w.SetRelative(v.Duration)
	case Enhanced:
		if !v.Time.IsZero() || v.Indicator&0x80 != 0 {
			return w, ErrField
		}
		w.SetEnhanced(v.Duration, v.Indicator)
	default:
		return w, ErrField
	}
	// The upstream duration encoder can round to a representable interval.
	// Require the caller to choose that interval explicitly.
	b, err := w.MarshalBinary()
	if err != nil {
		return w, ErrField
	}
	var check tpdu.ValidityPeriod
	if _, err = check.UnmarshalBinary(b, w.Format); err != nil || check.Duration != v.Duration {
		return w, ErrField
	}
	return w, nil
}

func (f Fields) template() (tpdu.TPDU, error) {
	var p tpdu.TPDU
	if f.Direction != MT && f.Direction != MO {
		return p, ErrDirection
	}
	addr, err := f.Address.wire()
	if err != nil {
		return p, err
	}
	p.PID, p.DCS = f.PID, tpdu.DCS(f.DCS)
	if f.ReplyPath {
		p.FirstOctet |= tpdu.FoRP
	}
	if f.Direction == MT {
		if f.Reference != 0 || f.RejectDuplicates || f.Validity != (Validity{}) || f.Timestamp.IsZero() || f.Timestamp.Nanosecond() != 0 {
			return p, ErrField
		}
		p.Direction, p.OA, p.SCTS = tpdu.MT, addr, tpdu.Timestamp{Time: f.Timestamp}
		if !f.MoreMessages {
			p.FirstOctet |= tpdu.FoMMS
		}
		if f.LoopPrevention {
			p.FirstOctet |= tpdu.FoLP
		}
		if f.StatusReport {
			p.FirstOctet |= tpdu.FoSRI
		}
	} else {
		if !f.Timestamp.IsZero() || f.MoreMessages || f.LoopPrevention {
			return p, ErrField
		}
		vp, err := f.Validity.wire()
		if err != nil {
			return p, err
		}
		p.Direction, p.DA, p.MR = tpdu.MO, addr, f.Reference
		p.FirstOctet = p.FirstOctet.WithMTI(tpdu.SmsSubmit.MTI())
		if f.RejectDuplicates {
			p.FirstOctet |= tpdu.FoRD
		}
		if f.StatusReport {
			p.FirstOctet |= tpdu.FoSRR
		}
		p.SetVP(vp)
	}
	var h tpdu.UserDataHeader
	size := 1 // UDHL
	for _, ie := range f.Header {
		if len(ie.Data) > maxUserOctets-size-2 {
			return p, ErrSize
		}
		size += 2 + len(ie.Data)
		switch ie.ID {
		case tpdu.IEIConcat8Bit, tpdu.IEIConcat16Bit:
			return p, ErrField
		case tpdu.IEINationalLanguageLockingShift, tpdu.IEINationalLanguageSingleShift:
			return p, ErrCoding
		}
		h = append(h, tpdu.InformationElement{ID: ie.ID, Data: ie.Data})
	}
	p.SetUDH(h)
	return p, nil
}
