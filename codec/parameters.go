// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Gateway v3 request and MAP error parameters with explicit field presence.
// SPDX-AI-Date: 2026-12-16

package codec

import (
	"github.com/gomaja/go-asn1-gsmmap/address"
	wire "github.com/gomaja/go-asn1/telecom/ss7/gsm_map"
	"github.com/gomaja/go-tbcd"
)

func null(present bool) *struct{} {
	if present {
		return &struct{}{}
	}
	return nil
}

func digits(s string, min int) []byte {
	if !decimal(s, min) {
		return nil
	}
	b, err := tbcd.Encode(s)
	if err != nil {
		return nil
	}
	return b
}

func encodeAddress(s string, a AddressType) []byte {
	b := digits(s, 1)
	if b == nil {
		return nil
	}
	return address.Encode(address.ExtensionNo, a.Nature()<<4, a.Plan(), b)
}

func parseAddress(b []byte) Address {
	if len(b) < 2 || b[0]&address.ExtensionNo == 0 {
		return Address{}
	}
	t, err := NewAddressType(b[0]>>4&7, b[0]&15)
	if err != nil {
		return Address{}
	}
	return Address{Digits: parseDigits(b[1:], 1), Type: t}
}

func encoded(b []byte, err error) ([]byte, error) {
	if err != nil {
		return nil, ErrParameter
	}
	return b, nil
}

func marshalRequest(r SRISMRequest) ([]byte, error) {
	c, err := r.Extensions.encode()
	if err != nil {
		return nil, err
	}
	a := wire.RoutingInfoForSMArg{
		Msisdn: encodeAddress(r.MSISDN, r.MSISDNType), SmRPPRI: r.Priority,
		ServiceCentreAddress: encodeAddress(r.ServiceCentreAddress, r.ServiceCentreType),
		ExtensionContainer:   c, GprsSupportIndicator: null(r.GPRSSupport),
		IpSmGwGuidanceIndicator: null(r.IPSMGWGuidanceIndicator),
		T4TriggerIndicator:      null(r.T4Trigger), SingleAttemptDelivery: null(r.SingleAttemptDelivery),
		SmsfSupportIndicator: null(r.SMSFSupport),
	}
	if a.Msisdn == nil || a.ServiceCentreAddress == nil || len(r.SMRPSMEA) > 12 {
		return nil, ErrParameter
	}
	if m, ok := r.SMRPMTI.Get(); ok {
		if m > SMSStatusReport {
			return nil, ErrParameter
		}
		a.SmRPMTI = new(int64(m))
	}
	if r.SMRPSMEA != "" {
		a.SmRPSMEA = new([]byte(r.SMRPSMEA))
	}
	if v, ok := r.DeliveryNotIntended.Get(); ok {
		if v > OnlyMCCMNCRequested {
			return nil, ErrParameter
		}
		a.SmDeliveryNotIntended = new(wire.SMDeliveryNotIntended(v))
	}
	if r.IMSI != "" {
		b := digits(r.IMSI, 6)
		if b == nil {
			return nil, ErrParameter
		}
		a.Imsi = &b
	}
	a.CorrelationID, err = encodeCorrelation(r.CorrelationID)
	if err != nil {
		return nil, err
	}
	return encoded(a.MarshalBER())
}

func parseRequest(data []byte, d *Diagnostics) (SRISMRequest, error) {
	var a wire.RoutingInfoForSMArg
	if a.UnmarshalBER(data) != nil {
		return SRISMRequest{}, ErrParameter
	}
	ms, sc := parseAddress(a.Msisdn), parseAddress(a.ServiceCentreAddress)
	if ms.Digits == "" || sc.Digits == "" {
		return SRISMRequest{}, ErrParameter
	}
	x, err := d.extensions("argument", a.ExtensionContainer, a.ExtData_)
	if err != nil {
		return SRISMRequest{}, err
	}
	r := SRISMRequest{
		MSISDN: ms.Digits, MSISDNType: ms.Type, Priority: a.SmRPPRI,
		ServiceCentreAddress: sc.Digits, ServiceCentreType: sc.Type,
		GPRSSupport: a.GprsSupportIndicator != nil, IPSMGWGuidanceIndicator: a.IpSmGwGuidanceIndicator != nil,
		T4Trigger: a.T4TriggerIndicator != nil, SingleAttemptDelivery: a.SingleAttemptDelivery != nil,
		SMSFSupport: a.SmsfSupportIndicator != nil, Extensions: x,
	}
	if p := a.SmRPMTI; p != nil {
		if *p < 0 || *p > 10 {
			return SRISMRequest{}, ErrParameter
		}
		r.SMRPMTI = smallValue(d, "argument", "sm-RP-MTI", *p, SMSStatusReport, &r.Extensions)
	}
	if p := a.SmRPSMEA; p != nil {
		if len(*p) < 1 || len(*p) > 12 {
			return SRISMRequest{}, ErrParameter
		}
		r.SMRPSMEA = string(*p)
	}
	if p := a.SmDeliveryNotIntended; p != nil {
		r.DeliveryNotIntended = smallValue(d, "argument", "sm-deliveryNotIntended", int64(*p), OnlyMCCMNCRequested, &r.Extensions)
	}
	if a.Imsi != nil {
		r.IMSI = parseDigits(*a.Imsi, 6)
		if r.IMSI == "" {
			return SRISMRequest{}, ErrParameter
		}
	}
	r.CorrelationID, err = decodeCorrelation(a.CorrelationID)
	if err != nil {
		return SRISMRequest{}, err
	}
	return r, nil
}

func marshalUnknownSubscriber(u UnknownSubscriber) ([]byte, error) {
	v, ok := u.Parameter.Get()
	if !ok {
		return nil, nil
	}
	c, err := v.Extensions.encode()
	if err != nil {
		return nil, err
	}
	p := wire.UnknownSubscriberParam{ExtensionContainer: c}
	if n, ok := v.Diagnostic.Get(); ok {
		if n > NPDBMismatch {
			return nil, ErrParameter
		}
		p.UnknownSubscriberDiagnostic = new(wire.UnknownSubscriberDiagnostic(n))
	}
	return encoded(p.MarshalBER())
}

func parseUnknownSubscriber(data []byte, d *Diagnostics) (UnknownSubscriber, error) {
	if len(data) == 0 {
		return UnknownSubscriber{}, nil
	}
	var p wire.UnknownSubscriberParam
	if p.UnmarshalBER(data) != nil {
		return UnknownSubscriber{}, ErrParameter
	}
	x, err := d.extensions("unknownSubscriber", p.ExtensionContainer, p.ExtData_)
	if err != nil {
		return UnknownSubscriber{}, err
	}
	v := UnknownSubscriberParam{Extensions: x}
	if n := p.UnknownSubscriberDiagnostic; n != nil {
		v.Diagnostic = smallValue(d, "unknownSubscriber", "diagnostic", int64(*n), NPDBMismatch, &v.Extensions)
	}
	return UnknownSubscriber{Parameter: Some(v)}, nil
}

func parseDigits(b []byte, min int) string {
	s, err := tbcd.Decode(b)
	if err != nil || !decimal(s, min) || len(b) != (len(s)+1)/2 {
		return ""
	}
	return s
}

func decimal(s string, min int) bool {
	if len(s) < min || len(s) > 15 {
		return false
	}
	for i := range len(s) {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

func encodeCorrelation(value Optional[CorrelationID]) (*wire.CorrelationID, error) {
	if id, ok := value.Get(); ok {
		if id.SIPURIB == "" || len(id.SIPURIA) > maxMessageBytes || len(id.SIPURIB) > maxMessageBytes {
			return nil, ErrParameter
		}
		v := &wire.CorrelationID{SipUriB: []byte(id.SIPURIB)}
		if id.SIPURIA != "" {
			v.SipUriA = new([]byte(id.SIPURIA))
		}
		if id.HLRID != "" {
			b := digits(id.HLRID, 6)
			if b == nil {
				return nil, ErrParameter
			}
			v.HlrId = &b
		}
		return v, nil
	}

	return nil, nil
}
func decodeCorrelation(v *wire.CorrelationID) (Optional[CorrelationID], error) {
	if v != nil {
		id := CorrelationID{SIPURIB: string(v.SipUriB)}
		if id.SIPURIB == "" {
			return Optional[CorrelationID]{}, ErrParameter
		}
		if v.SipUriA != nil {
			id.SIPURIA = string(*v.SipUriA)
			if id.SIPURIA == "" {
				return Optional[CorrelationID]{}, ErrParameter
			}
		}
		if v.HlrId != nil {
			id.HLRID = parseDigits(*v.HlrId, 6)
			if id.HLRID == "" {
				return Optional[CorrelationID]{}, ErrParameter
			}
		}
		return Some(id), nil
	}

	return Optional[CorrelationID]{}, nil
}
