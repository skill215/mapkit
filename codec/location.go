// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: SRI-SM result, LocationInfoWithLMSI and IP-SM-GW guidance conversion.
// SPDX-AI-Date: 2026-12-16

package codec

import wire "github.com/gomaja/go-asn1/telecom/ss7/gsm_map"

func validTimer(v int64) bool { return v >= 30 && v <= 600 }

func validIdentity(s string) bool {
	if len(s) < 9 || len(s) > 255 {
		return false
	}
	for i := range len(s) {
		if s[i] > 127 {
			return false
		}
	}
	return true
}

// Pair each Diameter position with its wire field for both directions.
type diameterField struct {
	public *Optional[DiameterAddress]
	wire   **wire.NetworkNodeDiameterAddress
}

func diameterFields(r *SRISMResult, l *wire.LocationInfoWithLMSI) []diameterField {
	return []diameterField{
		{&r.NetworkNodeDiameter, &l.NetworkNodeDiameterAddress},
		{&r.AdditionalDiameter, &l.AdditionalNetworkNodeDiameterAddress},
		{&r.ThirdDiameter, &l.ThirdNetworkNodeDiameterAddress},
		{&r.SMSF3GPPDiameter, &l.Smsf3gppDiameterAddress},
		{&r.SMSFNon3GPPDiameter, &l.SmsfNon3gppDiameterAddress},
	}
}

func encodeNumber(o Optional[AdditionalNumber]) (*wire.AdditionalNumber, error) {
	v, ok := o.Get()
	if !ok {
		return nil, nil
	}
	b := encodeAddress(v.Address.Digits, v.Address.Type)
	if b == nil {
		return nil, ErrParameter
	}
	switch v.Kind {
	case MSCNumber:
		return new(wire.NewAdditionalNumberMscNumber(b)), nil
	case SGSNNumber:
		return new(wire.NewAdditionalNumberSgsnNumber(b)), nil
	default:
		return nil, ErrParameter
	}
}

func decodeNumber(n *wire.AdditionalNumber) (Optional[AdditionalNumber], error) {
	if n == nil {
		return Optional[AdditionalNumber]{}, nil
	}
	var v AdditionalNumber
	switch {
	case n.MscNumber != nil:
		v = AdditionalNumber{MSCNumber, parseAddress(*n.MscNumber)}
	case n.SgsnNumber != nil:
		v = AdditionalNumber{SGSNNumber, parseAddress(*n.SgsnNumber)}
	}
	if v.Address.Digits == "" {
		return Optional[AdditionalNumber]{}, ErrParameter
	}
	return Some(v), nil
}

func (r SRISMResult) sameNumberKind() bool {
	a, hasA := r.AdditionalNumber.Get()
	b, hasB := r.ThirdNumber.Get()
	return hasA && hasB && a.Kind == b.Kind
}

func marshalResult(r SRISMResult) ([]byte, error) {
	w := wire.RoutingInfoForSMRes{Imsi: digits(r.IMSI, 6)}
	l := &w.LocationInfoWithLMSI
	l.NetworkNodeNumber = encodeAddress(r.NetworkNodeNumber, r.NetworkNodeType)
	if w.Imsi == nil || l.NetworkNodeNumber == nil || r.Indicator > SMSFNon3GPPNode || r.sameNumberKind() {
		return nil, ErrParameter
	}
	var err error
	if w.ExtensionContainer, err = r.Extensions.encode(); err != nil {
		return nil, err
	}
	if l.ExtensionContainer, err = r.LocationExtensions.encode(); err != nil {
		return nil, err
	}
	if b, ok := r.LMSI.Get(); ok {
		l.Lmsi = new(b[:])
	}
	l.GprsNodeIndicator = null(r.Indicator == GPRSNode)
	l.ImsNodeIndicator = null(r.Indicator == IMSNode)
	l.Smsf3gppAddressIndicator = null(r.Indicator == SMSF3GPPNode)
	l.SmsfNon3gppAddressIndicator = null(r.Indicator == SMSFNon3GPPNode)
	if l.AdditionalNumber, err = encodeNumber(r.AdditionalNumber); err != nil {
		return nil, err
	}
	if l.ThirdNumber, err = encodeNumber(r.ThirdNumber); err != nil {
		return nil, err
	}
	if v, ok := r.SMSF3GPPNumber.Get(); ok {
		b := encodeAddress(v.Digits, v.Type)
		if b == nil {
			return nil, ErrParameter
		}
		l.Smsf3gppNumber = &b
	}
	if v, ok := r.SMSFNon3GPPNumber.Get(); ok {
		b := encodeAddress(v.Digits, v.Type)
		if b == nil {
			return nil, ErrParameter
		}
		l.SmsfNon3gppNumber = &b
	}
	if err := encodeDiameters(diameterFields(&r, l)); err != nil {
		return nil, err
	}
	if v, ok := r.IPSMGWGuidance.Get(); ok {
		minimum, recommended := int64(v.Minimum), int64(v.Recommended)
		if !validTimer(minimum) || !validTimer(recommended) {
			return nil, ErrParameter
		}
		c, err := v.Extensions.encode()
		if err != nil {
			return nil, err
		}
		w.IpSmGwGuidance = &wire.IPSMGWGuidance{
			MinimumDeliveryTimeValue: minimum, RecommendedDeliveryTimeValue: recommended, ExtensionContainer: c,
		}
	}
	return encoded(w.MarshalBER())
}

func parseResult(data []byte, d *Diagnostics) (SRISMResult, error) {
	var w wire.RoutingInfoForSMRes
	if w.UnmarshalBER(data) != nil {
		return SRISMResult{}, ErrParameter
	}
	l := &w.LocationInfoWithLMSI
	node := parseAddress(l.NetworkNodeNumber)
	r := SRISMResult{IMSI: parseDigits(w.Imsi, 6), NetworkNodeNumber: node.Digits, NetworkNodeType: node.Type}
	if r.IMSI == "" || r.NetworkNodeNumber == "" {
		return SRISMResult{}, ErrParameter
	}
	var err error
	if r.Extensions, err = d.extensions("result", w.ExtensionContainer, w.ExtData_); err != nil {
		return SRISMResult{}, err
	}
	if r.LocationExtensions, err = d.extensions("location", l.ExtensionContainer, l.ExtData_); err != nil {
		return SRISMResult{}, err
	}
	if l.Lmsi != nil {
		if len(*l.Lmsi) != 4 {
			return SRISMResult{}, ErrParameter
		}
		r.LMSI = Some([4]byte(*l.Lmsi))
	}
	indicators := [...]*struct{}{
		GPRSNode: l.GprsNodeIndicator, IMSNode: l.ImsNodeIndicator,
		SMSF3GPPNode: l.Smsf3gppAddressIndicator, SMSFNon3GPPNode: l.SmsfNon3gppAddressIndicator,
	}
	for i, p := range indicators {
		if p != nil {
			if r.Indicator != NoNodeIndicator {
				return SRISMResult{}, ErrParameter
			}
			r.Indicator = NodeIndicator(i)
		}
	}
	if r.AdditionalNumber, err = decodeNumber(l.AdditionalNumber); err != nil {
		return SRISMResult{}, err
	}
	if r.ThirdNumber, err = decodeNumber(l.ThirdNumber); err != nil || r.sameNumberKind() {
		return SRISMResult{}, ErrParameter
	}
	if p := l.Smsf3gppNumber; p != nil {
		v := parseAddress(*p)
		if v.Digits == "" {
			return SRISMResult{}, ErrParameter
		}
		r.SMSF3GPPNumber = Some(v)
	}
	if p := l.SmsfNon3gppNumber; p != nil {
		v := parseAddress(*p)
		if v.Digits == "" {
			return SRISMResult{}, ErrParameter
		}
		r.SMSFNon3GPPNumber = Some(v)
	}
	if err := decodeDiameters(diameterFields(&r, l)); err != nil {
		return SRISMResult{}, err
	}
	if g := w.IpSmGwGuidance; g != nil {
		minimum, recommended := g.MinimumDeliveryTimeValue, g.RecommendedDeliveryTimeValue
		if !validTimer(minimum) || !validTimer(recommended) {
			return SRISMResult{}, ErrParameter
		}
		x, err := d.extensions("guidance", g.ExtensionContainer, g.ExtData_)
		if err != nil {
			return SRISMResult{}, err
		}
		r.IPSMGWGuidance = Some(IPSMGWGuidance{Minimum: uint16(minimum), Recommended: uint16(recommended), Extensions: x})
	}
	return r, nil
}

func encodeDiameters(fields []diameterField) error {
	for _, f := range fields {
		if v, ok := f.public.Get(); ok {
			if !validIdentity(v.Name) || !validIdentity(v.Realm) {
				return ErrParameter
			}
			*f.wire = &wire.NetworkNodeDiameterAddress{DiameterName: []byte(v.Name), DiameterRealm: []byte(v.Realm)}
		}
	}
	return nil
}

func decodeDiameters(fields []diameterField) error {
	for _, f := range fields {
		if p := *f.wire; p != nil {
			v := DiameterAddress{string(p.DiameterName), string(p.DiameterRealm)}
			if !validIdentity(v.Name) || !validIdentity(v.Realm) {
				return ErrParameter
			}
			*f.public = Some(v)
		}
	}
	return nil
}
