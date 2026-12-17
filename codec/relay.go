// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Typed MAP relay address choices and bounded SM-RP-UI octets.
// SPDX-AI-Date: 2026-12-16

package codec

import (
	wire "github.com/gomaja/go-asn1/telecom/ss7/gsm_map"
	"github.com/gomaja/go-asn1/telecom/ss7/gsm_map/runtime/ber"
	"github.com/skill215/mapkit/sms"
)

// SMRPDA is a MAP SM-RP-DA CHOICE. Select exactly one alternative.
// NoAddress encodes the explicit noSM-RP-DA NULL. The zero value is absent.
type SMRPDA struct {
	IMSI          Optional[string]
	LMSI          Optional[[4]byte]
	ServiceCentre Optional[Address]
	NoAddress     bool
}

// SMRPOA is a MAP SM-RP-OA CHOICE. NoAddress is the explicit
// noSM-RP-OA NULL. The zero value is absent.
type SMRPOA struct {
	MSISDN        Optional[Address]
	ServiceCentre Optional[Address]
	NoAddress     bool
}

// Present reports whether any alternative was supplied.
func (d SMRPDA) Present() bool { return d != (SMRPDA{}) }

// Present reports whether any alternative was supplied.
func (o SMRPOA) Present() bool { return o != (SMRPOA{}) }

func oneChoice(arms ...bool) bool {
	count := 0
	for _, set := range arms {
		if set {
			count++
		}
	}
	return count == 1
}

func (d SMRPDA) wire() (wire.SMRPDA, error) {
	if !oneChoice(d.IMSI.Present(), d.LMSI.Present(), d.ServiceCentre.Present(), d.NoAddress) {
		return wire.SMRPDA{}, ErrParameter
	}
	if v, ok := d.IMSI.Get(); ok {
		b := digits(v, 6)
		if b == nil {
			return wire.SMRPDA{}, ErrParameter
		}
		return wire.NewSMRPDAImsi(b), nil
	}
	if v, ok := d.LMSI.Get(); ok {
		return wire.NewSMRPDALmsi(v[:]), nil
	}
	if v, ok := d.ServiceCentre.Get(); ok {
		b := encodeAddress(v.Digits, v.Type)
		if b == nil {
			return wire.SMRPDA{}, ErrParameter
		}
		return wire.NewSMRPDAServiceCentreAddressDA(b), nil
	}
	return wire.NewSMRPDANoSMRPDA(struct{}{}), nil
}

func (o SMRPOA) wire() (wire.SMRPOA, error) {
	if !oneChoice(o.MSISDN.Present(), o.ServiceCentre.Present(), o.NoAddress) {
		return wire.SMRPOA{}, ErrParameter
	}
	if o.NoAddress {
		return wire.NewSMRPOANoSMRPOA(struct{}{}), nil
	}
	a, msisdn := o.MSISDN.Get()
	if !msisdn {
		a, _ = o.ServiceCentre.Get()
	}
	b := encodeAddress(a.Digits, a.Type)
	if b == nil {
		return wire.SMRPOA{}, ErrParameter
	}
	if msisdn {
		return wire.NewSMRPOAMsisdn(b), nil
	}
	return wire.NewSMRPOAServiceCentreAddressOA(b), nil
}

// MarshalBER encodes a single destination alternative including its tag.
func (d SMRPDA) MarshalBER() ([]byte, error) {
	w, err := d.wire()
	if err != nil {
		return nil, err
	}
	return encoded(w.MarshalBER())
}

// MarshalBER encodes a single originator alternative including its tag.
func (o SMRPOA) MarshalBER() ([]byte, error) {
	w, err := o.wire()
	if err != nil {
		return nil, err
	}
	return encoded(w.MarshalBER())
}

// ParseSMRPDA decodes exactly one destination alternative.
func ParseSMRPDA(b []byte) (SMRPDA, error) {
	var w wire.SMRPDA
	if len(b) > maxMessageBytes || w.UnmarshalBER(b) != nil {
		return SMRPDA{}, ErrParameter
	}
	return destinationFromWire(w)
}

func destinationFromWire(w wire.SMRPDA) (SMRPDA, error) {
	var d SMRPDA
	switch {
	case w.Imsi != nil:
		d.IMSI = Some(parseDigits(*w.Imsi, 6))
	case w.Lmsi != nil && len(*w.Lmsi) == 4:
		d.LMSI = Some([4]byte(*w.Lmsi))
	case w.ServiceCentreAddressDA != nil:
		d.ServiceCentre = Some(parseAddress(*w.ServiceCentreAddressDA))
	case w.NoSMRPDA != nil:
		d.NoAddress = true
	}
	if _, err := d.wire(); err != nil {
		return SMRPDA{}, err
	}
	return d, nil
}

// ParseSMRPOA decodes exactly one originator alternative.
func ParseSMRPOA(b []byte) (SMRPOA, error) {
	var w wire.SMRPOA
	if len(b) > maxMessageBytes || w.UnmarshalBER(b) != nil {
		return SMRPOA{}, ErrParameter
	}
	return originatorFromWire(w)
}

func originatorFromWire(w wire.SMRPOA) (SMRPOA, error) {
	var o SMRPOA
	switch {
	case w.Msisdn != nil:
		o.MSISDN = Some(parseAddress(*w.Msisdn))
	case w.ServiceCentreAddressOA != nil:
		o.ServiceCentre = Some(parseAddress(*w.ServiceCentreAddressOA))
	case w.NoSMRPOA != nil:
		o.NoAddress = true
	}
	if _, err := o.wire(); err != nil {
		return SMRPOA{}, err
	}
	return o, nil
}

// SMRPUI holds the exact SignalInfo octets. Its zero value denotes absence,
// as permitted in some MAP results. It has no implicit TPDU direction.
type SMRPUI struct{ raw string }

// NewSMRPUI copies 1..200 octets without interpreting their contents.
func NewSMRPUI(raw []byte) (SMRPUI, error) {
	if len(raw) == 0 || len(raw) > int(wire.MaxSignalInfoLength) {
		return SMRPUI{}, ErrParameter
	}
	return SMRPUI{raw: string(raw)}, nil
}

// Present distinguishes a received SignalInfo from an omitted field.
func (u SMRPUI) Present() bool { return u.raw != "" }

// Bytes returns a copy of the octets without the BER tag or length.
func (u SMRPUI) Bytes() []byte { return []byte(u.raw) }

// TPDU checks and parses a DELIVER or SUBMIT in the caller's direction.
func (u SMRPUI) TPDU(d sms.Direction) (sms.TPDU, error) {
	if !u.Present() {
		return sms.TPDU{}, ErrParameter
	}
	return sms.Parse(d, u.Bytes())
}

// MarshalBER encodes the standalone SignalInfo OCTET STRING.
func (u SMRPUI) MarshalBER() ([]byte, error) {
	if !u.Present() {
		return nil, ErrParameter
	}
	return encoded(ber.EncodeOctetString(u.Bytes()))
}

// ParseSMRPUI decodes exactly one standalone SignalInfo OCTET STRING.
func ParseSMRPUI(b []byte) (SMRPUI, error) {
	if len(b) > maxMessageBytes {
		return SMRPUI{}, ErrParameter
	}
	raw, n, err := ber.DecodeOctetString(b)
	if err != nil || n != len(b) {
		return SMRPUI{}, ErrParameter
	}
	return NewSMRPUI(raw)
}
