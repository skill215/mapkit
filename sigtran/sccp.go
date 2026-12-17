// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Offline ITU SCCP UDT and UDTS adapters, decimal global titles and single-message limits.
// SPDX-AI-Date: 2026-12-16

// Package sigtran provides offline ITU SCCP and M3UA DATA codecs.
// Payloads are opaque octets. No function opens a socket or selects a route.
package sigtran

import (
	"bytes"
	"errors"

	"github.com/gomaja/go-sccp"
	"github.com/gomaja/go-sccp/params"

	"github.com/skill215/mapkit/codec"
)

var (
	ErrAddress  = errors.New("sigtran: invalid or unsupported SCCP address")
	ErrSCCP     = errors.New("sigtran: invalid or unsupported SCCP message")
	ErrTooLarge = errors.New("sigtran: payload exceeds the single-message limit")
)

// GlobalTitle uses Q.713 format 4 with decimal BCD address signals.
// NumberingPlan supports E.164 (1), E.212 (6) and E.214 (7).
// NatureOfAddress supports unknown (0), subscriber (1), national (3)
// and international (4). The digit count determines the BCD scheme.
type GlobalTitle struct {
	Digits          string
	TranslationType uint8
	NumberingPlan   uint8
	NatureOfAddress uint8
}

// Address includes an SSN. RouteOnGT permits SSN zero (unknown).
// PointCode is an optional 14-bit SCCP address element, independent
// of the originating and destination point codes in M3UA.
type Address struct {
	SSN         uint8
	PointCode   codec.Optional[uint16]
	RouteOnGT   bool
	GlobalTitle codec.Optional[GlobalTitle]
}

func (a Address) encode() (params.PartyAddress, error) {
	pc, present := a.PointCode.Get()
	if pc > params.MaxPointCode || a.RouteOnGT && !a.GlobalTitle.Present() || !a.RouteOnGT && a.SSN == 0 {
		return params.PartyAddress{}, ErrAddress
	}
	v := params.PartyAddress{HasSSN: true, SSN: a.SSN, HasPointCode: present, PointCode: pc, RouteOnSSN: !a.RouteOnGT}
	if gt, ok := a.GlobalTitle.Get(); ok {
		if len(gt.Digits) < 1 || len(gt.Digits) > 15 ||
			(gt.NumberingPlan != 1 && gt.NumberingPlan != 6 && gt.NumberingPlan != 7) ||
			gt.NatureOfAddress == 2 || gt.NatureOfAddress > 4 {
			return params.PartyAddress{}, ErrAddress
		}
		for i := range len(gt.Digits) {
			if gt.Digits[i] < '0' || gt.Digits[i] > '9' {
				return params.PartyAddress{}, ErrAddress
			}
		}
		var err error
		v.GlobalTitle, err = params.NewGlobalTitle4(gt.TranslationType, params.NumberingPlan(gt.NumberingPlan),
			params.NatureOfAddressIndicator(gt.NatureOfAddress), gt.Digits)
		if err != nil {
			return params.PartyAddress{}, ErrAddress
		}
	}
	return v, nil
}

func decodeAddress(v params.PartyAddress) (Address, error) {
	if !v.HasSSN || v.NationalUse {
		return Address{}, ErrAddress
	}
	a := Address{SSN: v.SSN, RouteOnGT: !v.RouteOnSSN}
	if v.HasPointCode {
		a.PointCode = codec.Some(v.PointCode)
	}
	if gt := v.GlobalTitle; gt != nil {
		if gt.Indicator != params.GTITTNPESNAI {
			return Address{}, ErrAddress
		}
		digits, err := gt.Digits()
		if err != nil {
			return Address{}, ErrAddress
		}
		a.GlobalTitle = codec.Some(GlobalTitle{
			Digits: digits, TranslationType: gt.TranslationType,
			NumberingPlan: uint8(gt.NumberingPlan), NatureOfAddress: uint8(gt.NatureOfAddress),
		})
	}
	return a, nil
}

// MaxPayload returns the number of user octets that fit in one UDT or
// UDTS with these addresses, without segmentation or truncation.
func MaxPayload(called, calling Address) (int, error) {
	probe, err := (UDT{Called: called, Calling: calling, Payload: []byte{0}}).Marshal()
	if err != nil {
		return 0, err
	}
	// The data length occupies one octet even if more space remains.
	return min(255, sccp.DefaultMaxMessageSize-(len(probe)-1)), nil
}

// Message is either user data (UDT) or a return notice (UDTS).
// Decoders return values that own their byte slices.
type Message interface {
	Marshal() ([]byte, error)
	isSCCP()
}

// UDT carries one SCCP user payload in protocol class 0 or 1.
type UDT struct {
	Called, Calling Address
	Class           uint8
	ReturnOnError   bool
	Payload         []byte
}

// UDTS is a return notice. Returned must never be delivered as a new
// TCAP message, even if it contains a complete Begin.
type UDTS struct {
	Called, Calling Address
	Cause           uint8
	Returned        []byte
}

func (UDT) isSCCP()  {}
func (UDTS) isSCCP() {}

// Marshal encodes one UDT with Q.713 Table 11 pointers.
func (u UDT) Marshal() ([]byte, error) {
	if u.Class > 1 {
		return nil, ErrSCCP
	}
	dst, src, err := encodeParties(u.Called, u.Calling)
	if err != nil {
		return nil, err
	}
	return marshalSCCP(&sccp.UDT{
		CalledPartyAddress: dst, CallingPartyAddress: src, Data: u.Payload,
		ProtocolClass: params.ProtocolClass{Class: u.Class, ReturnOnError: u.ReturnOnError},
	}, len(u.Payload))
}

// Marshal encodes one UDTS with a Q.713 section 3.12 return cause.
func (u UDTS) Marshal() ([]byte, error) {
	if u.Cause > 14 || u.Cause >= 8 && u.Cause <= 10 {
		return nil, ErrSCCP
	}
	dst, src, err := encodeParties(u.Called, u.Calling)
	if err != nil {
		return nil, err
	}
	return marshalSCCP(&sccp.UDTS{
		CalledPartyAddress: dst, CallingPartyAddress: src, Data: u.Returned,
		ReturnCause: params.ReturnCause(u.Cause),
	}, len(u.Returned))
}

func encodeParties(called, calling Address) (params.PartyAddress, params.PartyAddress, error) {
	dst, err := called.encode()
	if err != nil {
		return params.PartyAddress{}, params.PartyAddress{}, err
	}
	src, err := calling.encode()
	return dst, src, err
}

func marshalSCCP(m sccp.Message, size int) ([]byte, error) {
	if size == 0 {
		return nil, ErrSCCP
	}
	if size > 255 {
		return nil, ErrTooLarge
	}
	b, err := m.MarshalBinary()
	if errors.Is(err, sccp.ErrMessageTooLong) {
		return nil, ErrTooLarge
	}
	if err != nil {
		return nil, ErrSCCP
	}
	return b, nil
}

// ParseSCCP accepts one complete, canonical narrowband UDT or UDTS.
func ParseSCCP(b []byte) (Message, error) {
	if len(b) > sccp.DefaultMaxMessageSize {
		return nil, ErrTooLarge
	}
	if len(b) == 0 || b[0] != byte(sccp.MsgTypeUDT) && b[0] != byte(sccp.MsgTypeUDTS) {
		return nil, ErrSCCP
	}
	m, err := sccp.ParseMessage(b)
	if err != nil {
		return nil, ErrSCCP
	}
	var dst, src params.PartyAddress
	switch v := m.(type) {
	case *sccp.UDT:
		dst, src = v.CalledPartyAddress, v.CallingPartyAddress
	case *sccp.UDTS:
		dst, src = v.CalledPartyAddress, v.CallingPartyAddress
	default:
		return nil, ErrSCCP
	}
	called, err := decodeAddress(dst)
	if err != nil {
		return nil, err
	}
	calling, err := decodeAddress(src)
	if err != nil {
		return nil, err
	}
	var out Message
	switch v := m.(type) {
	case *sccp.UDT:
		out = UDT{Called: called, Calling: calling, Payload: v.Data,
			Class: v.ProtocolClass.Class, ReturnOnError: v.ProtocolClass.ReturnOnError}
	case *sccp.UDTS:
		out = UDTS{Called: called, Calling: calling, Returned: v.Data, Cause: uint8(v.ReturnCause)}
	}
	// Upstream deliberately tolerates gaps and normalizes spare bits.
	// Require a lossless interpretation, including BCD filler and pointers.
	canonical, err := out.Marshal()
	if err != nil {
		return nil, err
	}
	if !bytes.Equal(b, canonical) {
		return nil, ErrSCCP
	}
	return out, nil
}
