// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Common report and readiness error parameters with per-operation code checks.
// SPDX-AI-Date: 2026-12-16

package codec

import (
	"github.com/gomaja/go-asn1-tcap/gsmmap"
	wire "github.com/gomaja/go-asn1/telecom/ss7/gsm_map"
)

// Delivery report and ReadyForSM codes supplement DataMissing and UnexpectedDataValue.
const (
	UnknownSubscriberCode  MAPErrorCode = MAPErrorCode(gsmmap.ErrorCodeUnknownSubscriber)
	MessageWaitingListFull MAPErrorCode = MAPErrorCode(gsmmap.ErrorCodeMessageWaitingListFull)
)

// Keep the public parameter types distinct. Converting to and from the
// common fields checks their layout at compile time.
type smErrorParam interface {
	ReportSMDeliveryStatusErrorParam | ReadyForSMErrorParam
}

type smErrorFields ReportSMDeliveryStatusErrorParam

// The ASN.1 operation in TS 29.002 clause 17.6.5 omits systemFailure
// for ReadyForSM even though it appears in the service text in 12.4.3.
func (c MAPErrorCode) allowedForSM(p Procedure) bool {
	switch p {
	case GatewayV3ReportSMDeliveryStatus:
		return c == UnknownSubscriberCode || c == MessageWaitingListFull || c == DataMissing || c == UnexpectedDataValue
	case MWDManagementV3:
		return c == UnknownSubscriberCode || c == FacilityNotSupported || c == DataMissing || c == UnexpectedDataValue
	}
	return false
}

func marshalSMError[P smErrorParam](profile Procedure, code MAPErrorCode, param Optional[P]) ([]byte, error) {
	if !code.allowedForSM(profile) {
		return nil, ErrComponent
	}
	value, ok := param.Get()
	if !ok {
		return nil, nil
	}
	p := smErrorFields(value)
	if p.Diagnostic.Present() && code != UnknownSubscriberCode || p.UnexpectedSubscriber && code != UnexpectedDataValue {
		return nil, ErrParameter
	}
	if code == UnknownSubscriberCode {
		return marshalUnknownSubscriber(UnknownSubscriber{Parameter: Some(UnknownSubscriberParam{Diagnostic: p.Diagnostic, Extensions: p.Extensions})})
	}
	c, err := p.Extensions.encode()
	if err != nil {
		return nil, err
	}
	switch code {
	case FacilityNotSupported:
		return encoded((&wire.FacilityNotSupParam{ExtensionContainer: c}).MarshalBER())
	case MessageWaitingListFull:
		return encoded((&wire.MessageWaitListFullParam{ExtensionContainer: c}).MarshalBER())
	case DataMissing:
		return encoded((&wire.DataMissingParam{ExtensionContainer: c}).MarshalBER())
	case UnexpectedDataValue:
		return encoded((&wire.UnexpectedDataParam{ExtensionContainer: c, UnexpectedSubscriber: null(p.UnexpectedSubscriber)}).MarshalBER())
	}
	return nil, ErrComponent
}

func parseSMError[P smErrorParam](profile Procedure, code MAPErrorCode, b []byte) (Optional[P], error) {
	var absent Optional[P]
	if !code.allowedForSM(profile) {
		return absent, ErrComponent
	}
	if len(b) == 0 {
		return absent, nil
	}
	var p smErrorFields
	var err error
	switch code {
	case UnknownSubscriberCode:
		v, err := parseUnknownSubscriber(b, nil)
		if err != nil {
			return absent, err
		}
		u, _ := v.Parameter.Get()
		p.Diagnostic, p.Extensions = u.Diagnostic, u.Extensions
	case FacilityNotSupported:
		var w wire.FacilityNotSupParam
		if w.UnmarshalBER(b) != nil {
			return absent, ErrParameter
		}
		p.Extensions, err = (*Diagnostics)(nil).extensions("facility", w.ExtensionContainer, w.ExtData_)
		// The two LCS-specific flags have no meaning for SMS. Preserve
		// the fact that fields were omitted and block silent replay.
		if w.ShapeOfLocationEstimateNotSupported != nil || w.NeededLcsCapabilityNotSupportedInServingNode != nil {
			p.Extensions.Ignored = true
		}
	case MessageWaitingListFull:
		var w wire.MessageWaitListFullParam
		if w.UnmarshalBER(b) != nil {
			return absent, ErrParameter
		}
		p.Extensions, err = (*Diagnostics)(nil).extensions("smError", w.ExtensionContainer, w.ExtData_)
	case DataMissing:
		var w wire.DataMissingParam
		if w.UnmarshalBER(b) != nil {
			return absent, ErrParameter
		}
		p.Extensions, err = (*Diagnostics)(nil).extensions("smError", w.ExtensionContainer, w.ExtData_)
	case UnexpectedDataValue:
		var w wire.UnexpectedDataParam
		if w.UnmarshalBER(b) != nil {
			return absent, ErrParameter
		}
		p.UnexpectedSubscriber = w.UnexpectedSubscriber != nil
		p.Extensions, err = (*Diagnostics)(nil).extensions("unexpectedData", w.ExtensionContainer, w.ExtData_)
	}
	if err != nil {
		return absent, err
	}
	return Some(P(p)), nil
}
