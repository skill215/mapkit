// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Public directional SMS fields, segment metadata and immutable TPDU bytes.
// SPDX-AI-Date: 2026-12-16

// Package sms encodes and parses SMS-DELIVER and SMS-SUBMIT TPDUs.
// Inputs and outputs exclude the SMSC address prefix used by some modems.
// The package keeps no global counters or multipart assembly state.
package sms

import (
	"errors"
	"time"
)

var (
	// ErrDirection indicates a missing direction or mismatched TP-MTI.
	ErrDirection = errors.New("sms: incompatible direction or message type")
	// ErrField indicates an invalid or inapplicable TPDU field.
	ErrField = errors.New("sms: invalid field")
	// ErrCoding indicates an unsupported coding or unrepresentable payload.
	ErrCoding = errors.New("sms: unsupported coding or payload")
	// ErrSize indicates that the TPDU, header or message exceeds a size limit.
	ErrSize = errors.New("sms: size limit exceeded")
	// ErrMalformed indicates an invalid wire layout.
	ErrMalformed = errors.New("sms: malformed TPDU")
)

// Direction identifies the transfer relative to the mobile station.
type Direction uint8

const (
	MT Direction = iota + 1 // SMS-DELIVER
	MO                      // SMS-SUBMIT
)

// Address is the TP originator (MT) or destination (MO). TOA is the
// complete type-of-address octet, e.g. 0x91 for international ISDN or
// 0xd0 for an alphanumeric sender. Numeric values omit the leading '+'.
type Address struct {
	TOA   byte
	Value string
}

// DCS is the complete TP-Data-Coding-Scheme octet. The uncompressed
// general group is supported, including explicit message classes.
type DCS byte

const (
	GSM7   DCS = 0x00
	Binary DCS = 0x04
	UCS2   DCS = 0x08
)

// Element is one UDH information element without the length octet.
// The adapter supplies concatenation elements and retains other IEs in order.
type Element struct {
	ID   byte
	Data []byte
}

// ValidityFormat selects the TP-VPF bits in a SUBMIT.
type ValidityFormat uint8

const (
	NoValidity ValidityFormat = iota
	Enhanced
	Relative
	Absolute
)

// Validity is absent by default. Relative uses Duration, Absolute uses
// Time. Enhanced uses the functionality Indicator and its Duration.
// Durations must be exactly representable. Indicator extensions are unsupported.
type Validity struct {
	Format    ValidityFormat
	Duration  time.Duration
	Time      time.Time
	Indicator byte
}

// Fields describes one message. Encoding segments the payload as needed.
// ConcatRef is supplied by the application, including zero. Set Concat16
// to use a 16-bit reference even when the value fits in eight bits.
type Fields struct {
	Direction    Direction
	Address      Address
	PID          byte
	DCS          DCS
	Header       []Element
	ConcatRef    uint16
	Concat16     bool
	ReplyPath    bool
	StatusReport bool // TP-SRI on MT, TP-SRR on MO

	// DELIVER only. Timestamp is required, with whole-second precision.
	Timestamp      time.Time
	MoreMessages   bool // true when the inverted TP-MMS bit is zero
	LoopPrevention bool

	// SUBMIT only. Reference is the first TP-MR and wraps modulo 256.
	Reference        byte
	RejectDuplicates bool
	Validity         Validity
}

// Segment describes one decoded TPDU. Part and Total are both zero
// without a concatenation IE. Otherwise Part is one-based. DCS selects
// Text or Binary even when the payload is empty.
type Segment struct {
	Fields
	Part, Total uint8
	Text        string
	Binary      []byte
}

// TPDU owns an immutable copy of one encoded segment. Its zero value
// is invalid. Use Parse, Fields.EncodeText or Fields.EncodeBinary.
type TPDU struct {
	dir Direction
	raw string
}

// Direction returns the direction validated at construction.
func (p TPDU) Direction() Direction { return p.dir }

// Bytes returns an independent copy of the original octets.
func (p TPDU) Bytes() []byte { return []byte(p.raw) }

// Decode returns a fresh copy of the fields and user data.
func (p TPDU) Decode() (Segment, error) { return decode(p.dir, p.Bytes()) }

// Parse validates a single TPDU in the specified direction and retains
// its exact bytes. It does not attempt the opposite direction on failure.
func Parse(d Direction, raw []byte) (TPDU, error) {
	if _, err := decode(d, raw); err != nil {
		return TPDU{}, err
	}
	return TPDU{dir: d, raw: string(raw)}, nil
}
