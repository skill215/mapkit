// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: MT and MO relay v3 request contracts, MAP-OPEN and generated argument adapters.
// SPDX-AI-Date: 2026-12-21

package codec

import (
	"encoding/binary"

	"github.com/gomaja/go-asn1-tcap"
	wire "github.com/gomaja/go-asn1/telecom/ss7/gsm_map"
	"github.com/skill215/mapkit/sms"
)

// ForwardSMRequest identifies the first transfer in a relay dialogue.
type ForwardSMRequest interface {
	Procedure() Procedure
	isForwardSMRequest()
}

// MTForwardSMRequest carries a DELIVER. DestinationIMSI belongs to
// MAP-OPEN and is required exactly when SMRPDA selects LMSI.
type MTForwardSMRequest struct {
	SMRPDA                    SMRPDA
	SMRPOA                    SMRPOA
	TPDU                      sms.TPDU
	DestinationIMSI           string
	MoreMessagesToSend        bool
	DeliveryTimer             Optional[uint16] // seconds
	DeliveryStartTime         Optional[uint32] // MAP Time, four network-order octets
	SMSOverIPOnly             bool
	CorrelationID             Optional[CorrelationID]
	MaximumRetransmissionTime Optional[uint32]
	SMSGMSCAddress            Optional[Address]
	SMSGMSCDiameterAddress    Optional[DiameterAddress]
	Extensions                Extensions
}

// MOForwardSMRequest carries a SUBMIT. Supply the originating IMSI on
// send. Empty IMSI denotes an omitted optional field on receive.
type MOForwardSMRequest struct {
	SMRPDA          SMRPDA
	SMRPOA          SMRPOA
	TPDU            sms.TPDU
	IMSI            string
	CorrelationID   Optional[CorrelationID]
	DeliveryOutcome Optional[SMDeliveryOutcome]
	Extensions      Extensions
}

// SMDeliveryOutcome is the MAP delivery status. The MO correlation
// procedure admits only unsuccessful delivery outcomes.
type SMDeliveryOutcome uint8

const (
	DeliveryMemoryCapacityExceeded SMDeliveryOutcome = iota
	DeliveryAbsentSubscriber
	DeliverySuccessfulTransfer
)

func (MTForwardSMRequest) isForwardSMRequest() {}
func (MOForwardSMRequest) isForwardSMRequest() {}

// Procedure returns the MT relay v3 binding.
func (MTForwardSMRequest) Procedure() Procedure { return MTRelayV3 }

// Procedure returns the MO relay v3 binding.
func (MOForwardSMRequest) Procedure() Procedure { return MORelayV3 }

// ForwardSMBegin contains a single MT or MO invoke. Decoding produces
// an MTForwardSMRequest or MOForwardSMRequest value.
type ForwardSMBegin struct {
	OTID     TransactionID
	InvokeID int8
	Request  ForwardSMRequest
}

// Marshal checks the first-transfer rules and preserves the exact TPDU.
func (b ForwardSMBegin) Marshal() ([]byte, error) {
	switch r := b.Request.(type) {
	case *MTForwardSMRequest:
		if r != nil {
			b.Request = *r
			return b.Marshal()
		}
	case *MOForwardSMRequest:
		if r != nil {
			b.Request = *r
			return b.Marshal()
		}
	case MTForwardSMRequest:
		w, err := r.argument()
		if err != nil {
			return nil, err
		}
		param, err := encoded(w.MarshalBER())
		if err != nil {
			return nil, err
		}
		var info []tcap.External
		if r.DestinationIMSI != "" {
			typ, _ := NewAddressType(1, 6)
			ref := encodeAddress(r.DestinationIMSI, typ)
			info, err = mapInformation(wire.NewMAPDialoguePDUMapOpen(wire.MAPOpenInfo{DestinationReference: &ref}))
			if err != nil {
				return nil, err
			}
		}
		return marshalBegin(MTRelayV3, b.OTID, b.InvokeID, param, info...)
	case MOForwardSMRequest:
		w, err := r.argument()
		if err != nil {
			return nil, err
		}
		param, err := encoded(w.MarshalBER())
		if err != nil {
			return nil, err
		}
		return marshalBegin(MORelayV3, b.OTID, b.InvokeID, param)
	}
	return nil, ErrParameter
}

// ParseForwardSMBegin decodes a complete MT or MO Begin.
func ParseForwardSMBegin(data []byte) (ForwardSMBegin, error) {
	e, err := ParseEnvelope(data)
	if err != nil {
		return ForwardSMBegin{}, err
	}
	return e.ForwardSMBegin()
}

// ForwardSMBegin validates context, operation, relay choices and direction.
func (e Envelope) ForwardSMBegin() (ForwardSMBegin, error) {
	p, err := e.Procedure()
	if err != nil {
		return ForwardSMBegin{}, err
	}
	i := e.components[0].Invoke
	var req ForwardSMRequest
	switch p {
	case MTRelayV3:
		req, err = parseMT(i.Parameter, e.dialogue.Request.UserInformation)
	case MORelayV3:
		req, err = parseMO(i.Parameter)
	default:
		return ForwardSMBegin{}, ErrDialogue
	}
	if err != nil {
		return ForwardSMBegin{}, err
	}
	return ForwardSMBegin{OTID: e.otid, InvokeID: int8(i.InvokeID), Request: req}, nil
}

func timeBytes(t Optional[uint32]) *[]byte {
	if n, ok := t.Get(); ok {
		b := binary.BigEndian.AppendUint32(nil, n)
		return &b
	}
	return nil
}

func readTime(b *[]byte) Optional[uint32] {
	// Generated MAP Time fields have a fixed SIZE (4) constraint.
	if b == nil {
		return Optional[uint32]{}
	}
	return Some(binary.BigEndian.Uint32(*b))
}

func (r MTForwardSMRequest) validate() error {
	if !r.SMRPOA.ServiceCentre.Present() || !(r.SMRPDA.IMSI.Present() || r.SMRPDA.LMSI.Present()) {
		return ErrParameter
	}
	if r.SMRPDA.LMSI.Present() {
		if !decimal(r.DestinationIMSI, 6) {
			return ErrParameter
		}
	} else if r.DestinationIMSI != "" {
		return ErrParameter
	}
	if id, ok := r.CorrelationID.Get(); ok && (!r.SMRPDA.IMSI.Present() || id.HLRID != "" || id.SIPURIA == "") {
		return ErrParameter
	}
	if n, ok := r.DeliveryTimer.Get(); ok && !validTimer(int64(n)) {
		return ErrParameter
	}
	if r.MaximumRetransmissionTime.Present() && !r.SMSGMSCAddress.Present() {
		return ErrParameter
	}
	if v, ok := r.SMSGMSCAddress.Get(); ok && (!decimal(v.Digits, 1) || v.Type.Plan() != 1) {
		return ErrParameter
	}
	if v, ok := r.SMSGMSCDiameterAddress.Get(); ok && (!validIdentity(v.Name) || !validIdentity(v.Realm)) {
		return ErrParameter
	}
	if r.TPDU.Direction() != sms.MT {
		return ErrParameter
	}
	return nil
}

func (r MTForwardSMRequest) argument() (wire.MTForwardSMArg, error) {
	var a wire.MTForwardSMArg
	if err := r.validate(); err != nil {
		return a, err
	}
	var err error
	if a.SmRPDA, err = r.SMRPDA.wire(); err != nil {
		return a, err
	}
	if a.SmRPOA, err = r.SMRPOA.wire(); err != nil {
		return a, err
	}
	if a.CorrelationID, err = encodeCorrelation(r.CorrelationID); err != nil {
		return a, err
	}
	if a.ExtensionContainer, err = r.Extensions.encode(); err != nil {
		return a, err
	}
	a.SmRPUI = r.TPDU.Bytes()
	a.MoreMessagesToSend = null(r.MoreMessagesToSend)
	a.SmsOverIPOnlyIndicator = null(r.SMSOverIPOnly)
	if n, ok := r.DeliveryTimer.Get(); ok {
		a.SmDeliveryTimer = new(int64(n))
	}
	a.SmDeliveryStartTime = timeBytes(r.DeliveryStartTime)
	a.MaximumRetransmissionTime = timeBytes(r.MaximumRetransmissionTime)
	if v, ok := r.SMSGMSCAddress.Get(); ok {
		a.SmsGmscAddress = new(encodeAddress(v.Digits, v.Type))
	}
	if v, ok := r.SMSGMSCDiameterAddress.Get(); ok {
		a.SmsGmscDiameterAddress = &wire.NetworkNodeDiameterAddress{DiameterName: []byte(v.Name), DiameterRealm: []byte(v.Realm)}
	}
	return a, nil
}

func parseMT(data []byte, info []tcap.External) (MTForwardSMRequest, error) {
	var a wire.MTForwardSMArg
	var r MTForwardSMRequest
	if a.UnmarshalBER(data) != nil {
		return r, ErrParameter
	}
	if len(info) != 0 {
		p, err := parseInformation(info)
		if err != nil || p.MapOpen == nil || p.MapOpen.DestinationReference == nil || p.MapOpen.OriginationReference != nil || p.MapOpen.ExtensionContainer != nil || len(p.MapOpen.ExtData_) != 0 {
			return r, ErrDialogue
		}
		ref := parseAddress(*p.MapOpen.DestinationReference)
		if ref.Type.Plan() != 6 || ref.Type.Nature() != 1 || !decimal(ref.Digits, 6) {
			return r, ErrDialogue
		}
		r.DestinationIMSI = ref.Digits
	}
	var err error
	if r.SMRPDA, err = destinationFromWire(a.SmRPDA); err != nil {
		return r, err
	}
	if r.SMRPOA, err = originatorFromWire(a.SmRPOA); err != nil {
		return r, err
	}
	if r.TPDU, err = sms.Parse(sms.MT, a.SmRPUI); err != nil {
		return r, ErrParameter
	}
	if r.Extensions, err = (*Diagnostics)(nil).extensions("mtArgument", a.ExtensionContainer, a.ExtData_); err != nil {
		return r, err
	}
	if r.CorrelationID, err = decodeCorrelation(a.CorrelationID); err != nil {
		return r, err
	}
	if n := a.SmDeliveryTimer; n != nil {
		if !validTimer(*n) {
			return r, ErrParameter
		}
		r.DeliveryTimer = Some(uint16(*n))
	}
	r.MoreMessagesToSend = a.MoreMessagesToSend != nil
	r.SMSOverIPOnly = a.SmsOverIPOnlyIndicator != nil
	r.DeliveryStartTime = readTime(a.SmDeliveryStartTime)
	r.MaximumRetransmissionTime = readTime(a.MaximumRetransmissionTime)
	if v := a.SmsGmscAddress; v != nil {
		r.SMSGMSCAddress = Some(parseAddress(*v))
	}
	if v := a.SmsGmscDiameterAddress; v != nil {
		r.SMSGMSCDiameterAddress = Some(DiameterAddress{Name: string(v.DiameterName), Realm: string(v.DiameterRealm)})
	}
	return r, r.validate()
}

func (r MOForwardSMRequest) validate() error {
	if !r.SMRPDA.ServiceCentre.Present() || !r.SMRPOA.MSISDN.Present() || r.TPDU.Direction() != sms.MO {
		return ErrParameter
	}
	if id, ok := r.CorrelationID.Get(); ok {
		outcome, present := r.DeliveryOutcome.Get()
		if !present || outcome > DeliveryAbsentSubscriber || id.HLRID == "" || id.SIPURIA == "" {
			return ErrParameter
		}
	} else if r.DeliveryOutcome.Present() {
		return ErrParameter
	}
	return nil
}

func (r MOForwardSMRequest) argument() (wire.MOForwardSMArg, error) {
	a, err := r.relayArgument()
	if err != nil {
		return a, err
	}
	imsi := digits(r.IMSI, 6)
	if imsi == nil {
		return a, ErrParameter
	}
	a.Imsi = &imsi
	return a, nil
}
func (r MOForwardSMRequest) relayArgument() (wire.MOForwardSMArg, error) {
	var a wire.MOForwardSMArg
	if err := r.validate(); err != nil {
		return a, err
	}
	var err error
	if a.SmRPDA, err = r.SMRPDA.wire(); err != nil {
		return a, err
	}
	if a.SmRPOA, err = r.SMRPOA.wire(); err != nil {
		return a, err
	}
	if a.CorrelationID, err = encodeCorrelation(r.CorrelationID); err != nil {
		return a, err
	}
	if a.ExtensionContainer, err = r.Extensions.encode(); err != nil {
		return a, err
	}
	a.SmRPUI = r.TPDU.Bytes()
	if v, ok := r.DeliveryOutcome.Get(); ok {
		a.SmDeliveryOutcome = new(wire.SMDeliveryOutcome(v))
	}
	return a, nil
}

func parseMO(data []byte) (MOForwardSMRequest, error) {
	var a wire.MOForwardSMArg
	var r MOForwardSMRequest
	if a.UnmarshalBER(data) != nil {
		return r, ErrParameter
	}
	var err error
	if r.SMRPDA, err = destinationFromWire(a.SmRPDA); err != nil {
		return r, err
	}
	if r.SMRPOA, err = originatorFromWire(a.SmRPOA); err != nil {
		return r, err
	}
	if r.TPDU, err = sms.Parse(sms.MO, a.SmRPUI); err != nil {
		return r, ErrParameter
	}
	if r.Extensions, err = (*Diagnostics)(nil).extensions("moArgument", a.ExtensionContainer, a.ExtData_); err != nil {
		return r, err
	}
	if r.CorrelationID, err = decodeCorrelation(a.CorrelationID); err != nil {
		return r, err
	}
	if a.Imsi != nil {
		r.IMSI = parseDigits(*a.Imsi, 6)
		if r.IMSI == "" {
			return r, ErrParameter
		}
	}
	if v := a.SmDeliveryOutcome; v != nil {
		r.DeliveryOutcome = smallValue(nil, "moArgument", "deliveryOutcome", int64(*v), DeliverySuccessfulTransfer, &r.Extensions)
	}
	return r, r.validate()
}
