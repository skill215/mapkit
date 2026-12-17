// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: AlertServiceCentre v2 addressing, conditional fields and Begin conversion.
// SPDX-AI-Date: 2026-12-16

package codec

import wire "github.com/gomaja/go-asn1/telecom/ss7/gsm_map"

// DummyMSISDN is the international ISDN placeholder in TS 23.003 clause 3.
const DummyMSISDN = "000000000000000"

// AlertEvent identifies a notification to the SMS-GMSC.
type AlertEvent uint8

const (
	MSAvailableForMTSMS AlertEvent = iota
	MSUnderNewServingNode
)

// AlertServiceCentreRequest represents the two uses of TS 29.002 clause
// 12.5.3. The SMS-GMSC path requires an event, including event zero.
// On the HLR path a dummy MSISDN requires either IMSI or SIP-URI-B.
// Ignored marks a decoded value with discarded extension additions.
type AlertServiceCentreRequest struct {
	MSISDN, ServiceCentreAddress                  string
	MSISDNType, ServiceCentreType                 AddressType
	IMSI                                          string
	CorrelationID                                 Optional[CorrelationID]
	MaximumUEAvailabilityTime                     Optional[uint32]
	SMSGMSCAlertEvent                             Optional[AlertEvent]
	SMSGMSCDiameterAddress                        Optional[DiameterAddress]
	NewSGSNNumber, NewMMENumber, NewMSCNumber     Optional[Address]
	NewSGSNDiameterAddress, NewMMEDiameterAddress Optional[DiameterAddress]
	Ignored                                       bool
}

// AlertServiceCentreBegin carries one confirmed invoke in shortMsgAlertContext-v2.
type AlertServiceCentreBegin struct {
	OTID     TransactionID
	InvokeID int8
	Request  AlertServiceCentreRequest
}

func (r AlertServiceCentreRequest) validate() error {
	if !decimal(r.MSISDN, 1) || !decimal(r.ServiceCentreAddress, 1) || r.MSISDNType.Plan() != 1 || r.ServiceCentreType.Plan() != 1 {
		return ErrParameter
	}
	dummy := r.MSISDN == DummyMSISDN
	if dummy && r.MSISDNType.Nature() != 1 || r.IMSI != "" && !decimal(r.IMSI, 6) {
		return ErrParameter
	}
	for _, o := range [...]Optional[Address]{r.NewSGSNNumber, r.NewMMENumber, r.NewMSCNumber} {
		if a, ok := o.Get(); ok && (a.Type.Plan() != 1 || !decimal(a.Digits, 1)) {
			return ErrParameter
		}
	}
	nodes := 0
	if r.NewSGSNNumber.Present() || r.NewSGSNDiameterAddress.Present() {
		nodes++
	}
	if r.NewMMENumber.Present() || r.NewMMEDiameterAddress.Present() {
		nodes++
	}
	if r.NewMSCNumber.Present() {
		nodes++
	}
	if event, ok := r.SMSGMSCAlertEvent.Get(); ok {
		if !dummy || r.IMSI == "" || r.CorrelationID.Present() || r.MaximumUEAvailabilityTime.Present() ||
			event > MSUnderNewServingNode || nodes > 1 || nodes != 0 && event != MSUnderNewServingNode {
			return ErrParameter
		}
		return nil
	}
	if nodes != 0 || r.SMSGMSCDiameterAddress.Present() {
		return ErrParameter
	}
	id, hasID := r.CorrelationID.Get()
	if id.HLRID != "" || id.SIPURIA != "" {
		return ErrParameter
	}
	// A stored MSISDN stands alone. A placeholder needs exactly one
	// alternative identifier for the supported HLR use cases.
	if dummy {
		if hasID == (r.IMSI != "") {
			return ErrParameter
		}
	} else if hasID || r.IMSI != "" {
		return ErrParameter
	}
	return nil
}

func alertDiameters(r *AlertServiceCentreRequest, w *wire.AlertServiceCentreArg) []diameterField {
	return []diameterField{
		{&r.SMSGMSCDiameterAddress, &w.SmsGmscDiameterAddress},
		{&r.NewSGSNDiameterAddress, &w.NewSGSNDiameterAddress},
		{&r.NewMMEDiameterAddress, &w.NewMMEDiameterAddress},
	}
}

func alertNumber(o Optional[Address]) *[]byte {
	if a, ok := o.Get(); ok {
		return new(encodeAddress(a.Digits, a.Type))
	}
	return nil
}

func readAlertNumber(b *[]byte) Optional[Address] {
	if b == nil {
		return Optional[Address]{}
	}
	return Some(parseAddress(*b))
}

// Marshal encodes an owned TCAP Begin with the v2 application context.
func (b AlertServiceCentreBegin) Marshal() ([]byte, error) {
	r := b.Request
	if r.Ignored {
		return nil, ErrIgnoredFields
	}
	if err := r.validate(); err != nil {
		return nil, err
	}
	id, err := encodeCorrelation(r.CorrelationID)
	if err != nil {
		return nil, err
	}
	w := wire.AlertServiceCentreArg{
		Msisdn:               encodeAddress(r.MSISDN, r.MSISDNType),
		ServiceCentreAddress: encodeAddress(r.ServiceCentreAddress, r.ServiceCentreType),
		CorrelationID:        id, MaximumUeAvailabilityTime: timeBytes(r.MaximumUEAvailabilityTime),
		NewSGSNNumber: alertNumber(r.NewSGSNNumber), NewMMENumber: alertNumber(r.NewMMENumber), NewMSCNumber: alertNumber(r.NewMSCNumber),
	}
	if r.IMSI != "" {
		w.Imsi = new(digits(r.IMSI, 6))
	}
	if v, ok := r.SMSGMSCAlertEvent.Get(); ok {
		w.SmsGmscAlertEvent = new(wire.SmsGmscAlertEvent(v))
	}
	if err := encodeDiameters(alertDiameters(&r, &w)); err != nil {
		return nil, err
	}
	param, err := encoded(w.MarshalBER())
	if err != nil {
		return nil, err
	}
	return marshalBegin(AlertV2, b.OTID, b.InvokeID, param)
}

// ParseAlertServiceCentreBegin checks the context, operation and argument.
func ParseAlertServiceCentreBegin(data []byte) (AlertServiceCentreBegin, error) {
	e, err := ParseEnvelope(data)
	if err != nil {
		return AlertServiceCentreBegin{}, err
	}
	return e.AlertServiceCentreBegin()
}

// AlertServiceCentreBegin extracts the invoke from a parsed envelope.
func (e Envelope) AlertServiceCentreBegin() (AlertServiceCentreBegin, error) {
	p, err := e.Procedure()
	if err != nil {
		return AlertServiceCentreBegin{}, err
	}
	if p != AlertV2 {
		return AlertServiceCentreBegin{}, ErrDialogue
	}
	i := e.components[0].Invoke
	r, err := parseAlert(i.Parameter)
	if err != nil {
		return AlertServiceCentreBegin{}, err
	}
	return AlertServiceCentreBegin{OTID: e.otid, InvokeID: int8(i.InvokeID), Request: r}, nil
}

func parseAlert(data []byte) (AlertServiceCentreRequest, error) {
	var w wire.AlertServiceCentreArg
	if w.UnmarshalBER(data) != nil || !(*Diagnostics)(nil).additions("alertArgument", "alertArgument", w.ExtData_) {
		return AlertServiceCentreRequest{}, ErrParameter
	}
	ms, sc := parseAddress(w.Msisdn), parseAddress(w.ServiceCentreAddress)
	id, err := decodeCorrelation(w.CorrelationID)
	if err != nil {
		return AlertServiceCentreRequest{}, err
	}
	r := AlertServiceCentreRequest{
		MSISDN: ms.Digits, MSISDNType: ms.Type, ServiceCentreAddress: sc.Digits, ServiceCentreType: sc.Type,
		CorrelationID: id, MaximumUEAvailabilityTime: readTime(w.MaximumUeAvailabilityTime),
		NewSGSNNumber: readAlertNumber(w.NewSGSNNumber), NewMMENumber: readAlertNumber(w.NewMMENumber), NewMSCNumber: readAlertNumber(w.NewMSCNumber),
		Ignored: len(w.ExtData_) != 0,
	}
	if w.Imsi != nil {
		r.IMSI = parseDigits(*w.Imsi, 6)
		if r.IMSI == "" {
			return AlertServiceCentreRequest{}, ErrParameter
		}
	}
	if v := w.SmsGmscAlertEvent; v != nil {
		if *v < 0 || *v > wire.SmsGmscAlertEventMsUnderNewServingNode {
			return AlertServiceCentreRequest{}, ErrParameter
		}
		r.SMSGMSCAlertEvent = Some(AlertEvent(*v))
	}
	if err := decodeDiameters(alertDiameters(&r, &w)); err != nil {
		return AlertServiceCentreRequest{}, err
	}
	return r, r.validate()
}
