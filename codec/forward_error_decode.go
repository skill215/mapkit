// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Strict ForwardSM ReturnError decoding with bounded extension handling.
// SPDX-AI-Date: 2026-12-18

package codec

import (
	wire "github.com/gomaja/go-asn1/telecom/ss7/gsm_map"
	"github.com/gomaja/go-asn1/telecom/ss7/gsm_map/runtime/ber"
	"github.com/gomaja/go-asn1/telecom/ss7/gsm_map/runtime/tag"
)

func parseForwardError(p Procedure, code ForwardSMErrorCode, b []byte) (ForwardSMError, error) {
	e := ForwardSMError{Code: code}
	if !code.allowedForward(p) {
		return ForwardSMError{}, ErrComponent
	}
	if len(b) == 0 {
		if code == SMDeliveryFailure {
			return ForwardSMError{}, ErrParameter
		}
		return e, nil
	}
	var err error
	e.Parameter, err = decodeErrorParameter(p, code, b)
	if err != nil {
		return ForwardSMError{}, err
	}
	return e, nil
}

func parseAbsentSMParam(b []byte, p Procedure, d *Diagnostics) (AbsentSubscriberSMParam, error) {
	var w wire.AbsentSubscriberSMParam
	if w.UnmarshalBER(b) != nil {
		return AbsentSubscriberSMParam{}, ErrParameter
	}
	if p == GatewayV3SRISM {
		// An ENUMERATED UnknownSubscriber diagnostic is not an
		// extension of the SRI absent parameter. Only admit unknown
		// context-specific additions beyond the known fields.
		for _, raw := range w.ExtData_ {
			t, err := ber.PeekTag(raw)
			if err != nil || t.Class != tag.ClassContextSpecific {
				return AbsentSubscriberSMParam{}, ErrParameter
			}
		}
	}
	x, err := d.extensions("absentSM", w.ExtensionContainer, w.ExtData_)
	if err != nil {
		return AbsentSubscriberSMParam{}, err
	}
	value := AbsentSubscriberSMParam{Extensions: x, RequestedRetransmissionTime: readTime(w.RequestedRetransmissionTime)}
	if n := w.AbsentSubscriberDiagnosticSM; n != nil {
		if *n < 0 || *n > 255 {
			return AbsentSubscriberSMParam{}, ErrParameter
		}
		value.Diagnostic = Some(uint8(*n))
	}
	if n := w.AdditionalAbsentSubscriberDiagnosticSM; n != nil {
		if *n < 0 || *n > 255 {
			return AbsentSubscriberSMParam{}, ErrParameter
		}
		value.AdditionalDiagnostic = Some(uint8(*n))
	}
	if w.Imsi != nil {
		value.IMSI = parseDigits(*w.Imsi, 6)
		if value.IMSI == "" {
			return AbsentSubscriberSMParam{}, ErrParameter
		}
	}
	if w.UserIdentifierAlert != nil {
		value.UserIdentifierAlert = parseDigits(*w.UserIdentifierAlert, 6)
		if value.UserIdentifierAlert == "" {
			return AbsentSubscriberSMParam{}, ErrParameter
		}
	}
	return value, nil
}

func decodeErrorParameter(p Procedure, code ForwardSMErrorCode, b []byte) (ForwardSMErrorParameter, error) {
	var d *Diagnostics
	var c *wire.ExtensionContainer
	var raw [][]byte
	var v ForwardSMErrorParam
	scope := "forwardError"
	switch code {
	case SMDeliveryFailure:
		var w wire.SMDeliveryFailureCause
		if w.UnmarshalBER(b) != nil {
			return nil, ErrParameter
		}
		n := w.SmEnumeratedDeliveryFailureCause
		if n < 0 || n > 6 || !SMFailureCause(n).allowed(p) {
			return nil, ErrParameter
		}
		x, err := d.extensions("deliveryFailure", w.ExtensionContainer, w.ExtData_)
		if err != nil {
			return nil, err
		}
		value := SMDeliveryFailureParam{Cause: SMFailureCause(n), Extensions: x}
		if w.DiagnosticInfo != nil {
			value.DiagnosticInfo, err = NewSMRPUI(*w.DiagnosticInfo)
		}
		return value, err
	case AbsentSubscriberSM:
		return parseAbsentSMParam(b, p, d)
	case SystemFailure:
		var w wire.SystemFailureParam
		if w.UnmarshalBER(b) != nil {
			return nil, ErrParameter
		}
		// TS 29.002 SystemFailureParam restricts the simple CHOICE
		// alternative to pre-v3 contexts.
		s := w.ExtensibleSystemFailureParam
		if s == nil {
			return nil, ErrParameter
		}
		x, err := d.extensions("systemFailure", s.ExtensionContainer, s.ExtData_)
		if err != nil {
			return nil, err
		}
		value := SystemFailureParam{Extensible: true}
		if n := s.NetworkResource; n != nil {
			value.NetworkResource = smallValue(d, "systemFailure", "resource", int64(*n), uint8(7), &x)
		}
		if n := s.AdditionalNetworkResource; n != nil {
			value.AdditionalNetworkResource = smallValue(d, "systemFailure", "additional", int64(*n), uint8(7), &x)
		}
		if n := s.FailureCauseParam; n != nil {
			value.FailureCause = smallValue(d, "systemFailure", "cause", int64(*n), uint8(0), &x)
		}
		value.Extensions = x
		return value, nil
	case FacilityNotSupported:
		var w wire.FacilityNotSupParam
		if w.UnmarshalBER(b) != nil {
			return nil, ErrParameter
		}
		v.Extensions.Ignored = w.ShapeOfLocationEstimateNotSupported != nil || w.NeededLcsCapabilityNotSupportedInServingNode != nil
		c, raw, scope = w.ExtensionContainer, w.ExtData_, "facility"
	case SubscriberBusyForMTSMS:
		var w wire.SubBusyForMTSMSParam
		if w.UnmarshalBER(b) != nil {
			return nil, ErrParameter
		}
		v.GPRSConnectionSuspended = w.GprsConnectionSuspended != nil
		c, raw, scope = w.ExtensionContainer, w.ExtData_, "mtBusy"
	case UnexpectedDataValue:
		var w wire.UnexpectedDataParam
		if w.UnmarshalBER(b) != nil || p == MTRelayV3 && w.UnexpectedSubscriber != nil {
			return nil, ErrParameter
		}
		v.UnexpectedSubscriber = w.UnexpectedSubscriber != nil
		c, raw, scope = w.ExtensionContainer, w.ExtData_, "unexpectedData"
	case DataMissing:
		var w wire.DataMissingParam
		if w.UnmarshalBER(b) != nil {
			return nil, ErrParameter
		}
		c, raw = w.ExtensionContainer, w.ExtData_
	case IllegalSubscriber:
		var w wire.IllegalSubscriberParam
		if w.UnmarshalBER(b) != nil {
			return nil, ErrParameter
		}
		c, raw = w.ExtensionContainer, w.ExtData_
	case IllegalEquipment:
		var w wire.IllegalEquipmentParam
		if w.UnmarshalBER(b) != nil {
			return nil, ErrParameter
		}
		c, raw = w.ExtensionContainer, w.ExtData_
	case UnidentifiedSubscriber:
		var w wire.UnidentifiedSubParam
		if w.UnmarshalBER(b) != nil {
			return nil, ErrParameter
		}
		c, raw = w.ExtensionContainer, w.ExtData_
	default:
		return nil, ErrComponent
	}
	x, err := d.extensions(scope, c, raw)
	if err != nil {
		return nil, err
	}
	x.Ignored = x.Ignored || v.Extensions.Ignored
	v.Extensions = x
	return v, nil
}
