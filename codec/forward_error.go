// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: ForwardSM error sets, typed parameters and request-dependent retransmission checks.
// SPDX-AI-Date: 2026-12-18

package codec

import (
	"github.com/gomaja/go-asn1-tcap/gsmmap"
	wire "github.com/gomaja/go-asn1/telecom/ss7/gsm_map"
)

// MAPErrorCode is a local MAP error code. Each procedure checks its own set.
type MAPErrorCode uint8

// ForwardSMErrorCode preserves the original relay API.
type ForwardSMErrorCode = MAPErrorCode

const (
	UnidentifiedSubscriber MAPErrorCode = MAPErrorCode(gsmmap.ErrorCodeUnidentifiedSubscriber)
	AbsentSubscriberSM     MAPErrorCode = MAPErrorCode(gsmmap.ErrorCodeAbsentSubscriberSM)
	IllegalSubscriber      MAPErrorCode = MAPErrorCode(gsmmap.ErrorCodeIllegalSubscriber)
	IllegalEquipment       MAPErrorCode = MAPErrorCode(gsmmap.ErrorCodeIllegalEquipment)
	FacilityNotSupported   MAPErrorCode = MAPErrorCode(gsmmap.ErrorCodeFacilityNotSupported)
	SubscriberBusyForMTSMS MAPErrorCode = MAPErrorCode(gsmmap.ErrorCodeSubscriberBusyForMTSMS)
	SMDeliveryFailure      MAPErrorCode = MAPErrorCode(gsmmap.ErrorCodeSMDeliveryFailure)
	SystemFailure          MAPErrorCode = MAPErrorCode(gsmmap.ErrorCodeSystemFailure)
	DataMissing            MAPErrorCode = MAPErrorCode(gsmmap.ErrorCodeDataMissing)
	UnexpectedDataValue    MAPErrorCode = MAPErrorCode(gsmmap.ErrorCodeUnexpectedDataValue)
)

func (c MAPErrorCode) allowedForward(p Procedure) bool {
	switch c {
	case SystemFailure, UnexpectedDataValue, FacilityNotSupported, SMDeliveryFailure:
		return p == MTRelayV3 || p == MORelayV3
	case DataMissing, UnidentifiedSubscriber, IllegalSubscriber, IllegalEquipment, SubscriberBusyForMTSMS, AbsentSubscriberSM:
		return p == MTRelayV3
	}
	return false
}

// SMFailureCause is the enumerated cause within sm-DeliveryFailure.
type SMFailureCause uint8

const (
	MemoryCapacityExceeded SMFailureCause = iota
	EquipmentProtocolError
	EquipmentNotSMEquipped
	UnknownServiceCentre
	ServiceCentreCongestion
	InvalidSMEAddress
	SubscriberNotSCSubscriber
)

func (c SMFailureCause) allowed(p Procedure) bool {
	if p == MTRelayV3 {
		return c <= EquipmentNotSMEquipped
	}
	return p == MORelayV3 && (c == EquipmentProtocolError || c >= UnknownServiceCentre && c <= SubscriberNotSCSubscriber)
}

// ForwardSMError is a MAP ReturnError. A nil parameter denotes absence.
// SMDeliveryFailure always requires SMDeliveryFailureParam.
type ForwardSMError struct {
	Code      ForwardSMErrorCode
	Parameter ForwardSMErrorParameter
}

// ForwardSMErrorParameter is one of the four parameter types below.
type ForwardSMErrorParameter interface{ isForwardSMErrorParameter() }

// SMDeliveryFailureParam includes a direction-specific cause.
type SMDeliveryFailureParam struct {
	Cause          SMFailureCause
	DiagnosticInfo SMRPUI
	Extensions     Extensions
}

// AbsentSubscriberSMParam is shared by MT and SRI. Only MT permits the
// requested retransmission time and user identifier.
type AbsentSubscriberSMParam struct {
	Diagnostic, AdditionalDiagnostic Optional[uint8]
	IMSI, UserIdentifierAlert        string
	RequestedRetransmissionTime      Optional[uint32]
	Extensions                       Extensions
}

// SystemFailureParam is the v3 SEQUENCE. Extensible must be true,
// including when sending an empty SEQUENCE. Alert v2 uses its own
// NetworkResource parameter instead.
type SystemFailureParam struct {
	Extensible                                 bool
	NetworkResource, AdditionalNetworkResource Optional[uint8]
	FailureCause                               Optional[uint8]
	Extensions                                 Extensions
}

// ForwardSMErrorParam represents the remaining optional SEQUENCE types.
// Only SubscriberBusyForMTSMS permits GPRSConnectionSuspended and only
// MO UnexpectedDataValue permits UnexpectedSubscriber. MT has a
// separate UnidentifiedSubscriber error (TS 29.002 clause 17.7.7).
type ForwardSMErrorParam struct {
	GPRSConnectionSuspended bool
	UnexpectedSubscriber    bool
	Extensions              Extensions
}

func (SMDeliveryFailureParam) isForwardSMErrorParameter()  {}
func (AbsentSubscriberSMParam) isForwardSMErrorParameter() {}
func (SystemFailureParam) isForwardSMErrorParameter()      {}
func (ForwardSMErrorParam) isForwardSMErrorParameter()     {}

func (e ForwardSMError) marshal(p Procedure) ([]byte, error) {
	if !e.Code.allowedForward(p) {
		return nil, ErrComponent
	}
	switch v := e.Parameter.(type) {
	case nil:
		if e.Code != SMDeliveryFailure {
			return nil, nil
		}
	case *SMDeliveryFailureParam:
		if v != nil {
			e.Parameter = *v
			return e.marshal(p)
		}
	case *SystemFailureParam:
		if v != nil {
			e.Parameter = *v
			return e.marshal(p)
		}
	case *AbsentSubscriberSMParam:
		if v != nil {
			e.Parameter = *v
			return e.marshal(p)
		}
	case *ForwardSMErrorParam:
		if v != nil {
			e.Parameter = *v
			return e.marshal(p)
		}
	case SMDeliveryFailureParam:
		if e.Code != SMDeliveryFailure || !v.Cause.allowed(p) {
			return nil, ErrParameter
		}
		c, err := v.Extensions.encode()
		if err != nil {
			return nil, err
		}
		w := wire.SMDeliveryFailureCause{SmEnumeratedDeliveryFailureCause: wire.SMEnumeratedDeliveryFailureCause(v.Cause), ExtensionContainer: c}
		if v.DiagnosticInfo.Present() {
			w.DiagnosticInfo = new(v.DiagnosticInfo.Bytes())
		}
		return encoded(w.MarshalBER())
	case AbsentSubscriberSMParam:
		if e.Code != AbsentSubscriberSM {
			return nil, ErrParameter
		}
		return marshalAbsentSMParam(v)
	case SystemFailureParam:
		if e.Code != SystemFailure {
			return nil, ErrParameter
		}
		n, ok := v.NetworkResource.Get()
		add, extra := v.AdditionalNetworkResource.Get()
		cause, hasCause := v.FailureCause.Get()
		if n > 7 || add > 7 || cause != 0 {
			return nil, ErrParameter
		}
		if !v.Extensible {
			return nil, ErrParameter
		}
		c, err := v.Extensions.encode()
		if err != nil {
			return nil, err
		}
		v2 := wire.ExtensibleSystemFailureParam{ExtensionContainer: c}
		if ok {
			v2.NetworkResource = new(wire.NetworkResource(n))
		}
		if extra {
			v2.AdditionalNetworkResource = new(wire.AdditionalNetworkResource(add))
		}
		if hasCause {
			v2.FailureCauseParam = new(wire.FailureCauseParam(cause))
		}
		w := wire.NewSystemFailureParamExtensibleSystemFailureParam(v2)
		return encoded(w.MarshalBER())
	case ForwardSMErrorParam:
		if v.GPRSConnectionSuspended && e.Code != SubscriberBusyForMTSMS ||
			v.UnexpectedSubscriber && (e.Code != UnexpectedDataValue || p == MTRelayV3) {
			return nil, ErrParameter
		}
		c, err := v.Extensions.encode()
		if err != nil {
			return nil, err
		}
		switch e.Code {
		case UnexpectedDataValue:
			return encoded((&wire.UnexpectedDataParam{ExtensionContainer: c, UnexpectedSubscriber: null(v.UnexpectedSubscriber)}).MarshalBER())
		case SubscriberBusyForMTSMS:
			return encoded((&wire.SubBusyForMTSMSParam{ExtensionContainer: c, GprsConnectionSuspended: null(v.GPRSConnectionSuspended)}).MarshalBER())
		case FacilityNotSupported:
			return encoded((&wire.FacilityNotSupParam{ExtensionContainer: c}).MarshalBER())
		case IllegalSubscriber:
			return encoded((&wire.IllegalSubscriberParam{ExtensionContainer: c}).MarshalBER())
		case IllegalEquipment:
			return encoded((&wire.IllegalEquipmentParam{ExtensionContainer: c}).MarshalBER())
		case DataMissing:
			return encoded((&wire.DataMissingParam{ExtensionContainer: c}).MarshalBER())
		case UnidentifiedSubscriber:
			return encoded((&wire.UnidentifiedSubParam{ExtensionContainer: c}).MarshalBER())
		}
	}
	return nil, ErrParameter
}

func marshalAbsentSMParam(v AbsentSubscriberSMParam) ([]byte, error) {
	c, err := v.Extensions.encode()
	if err != nil {
		return nil, err
	}
	w := wire.AbsentSubscriberSMParam{ExtensionContainer: c, RequestedRetransmissionTime: timeBytes(v.RequestedRetransmissionTime)}
	if n, ok := v.Diagnostic.Get(); ok {
		w.AbsentSubscriberDiagnosticSM = new(int64(n))
	}
	if n, ok := v.AdditionalDiagnostic.Get(); ok {
		w.AdditionalAbsentSubscriberDiagnosticSM = new(int64(n))
	}
	if v.IMSI != "" {
		if !decimal(v.IMSI, 6) {
			return nil, ErrParameter
		}
		w.Imsi = new(digits(v.IMSI, 6))
	}
	if v.UserIdentifierAlert != "" {
		if !decimal(v.UserIdentifierAlert, 6) {
			return nil, ErrParameter
		}
		w.UserIdentifierAlert = new(digits(v.UserIdentifierAlert, 6))
	}
	return encoded(w.MarshalBER())
}

// CheckRetransmission checks the MT request budget for an absent-subscriber
// reply. This constraint cannot be checked on a standalone response.
func (e ForwardSMError) CheckRetransmission(limit Optional[uint32]) error {
	var v AbsentSubscriberSMParam
	switch p := e.Parameter.(type) {
	case AbsentSubscriberSMParam:
		v = p
	case *AbsentSubscriberSMParam:
		if p != nil {
			v = *p
		}
	}
	if t, present := v.RequestedRetransmissionTime.Get(); present {
		if maxTime, offered := limit.Get(); !offered || t > maxTime {
			return ErrParameter
		}
	}
	return nil
}
