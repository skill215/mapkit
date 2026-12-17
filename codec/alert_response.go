// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Confirmed AlertServiceCentre acknowledgements and v2 return errors.
// SPDX-AI-Date: 2026-12-16

package codec

import (
	"github.com/gomaja/go-asn1-tcap"
	wire "github.com/gomaja/go-asn1/telecom/ss7/gsm_map"
)

// AlertServiceCentreReply is an acknowledgement or a MAP ReturnError.
type AlertServiceCentreReply interface{ isAlertServiceCentreReply() }

func (AlertServiceCentreResult) isAlertServiceCentreReply() {}
func (AlertServiceCentreError) isAlertServiceCentreReply()  {}

// AlertServiceCentreResult carries only the invoke ID on the wire.
type AlertServiceCentreResult struct{}

// AlertServiceCentreError permits SystemFailure, DataMissing or
// UnexpectedDataValue. Only SystemFailure can carry NetworkResource.
type AlertServiceCentreError struct {
	Code            MAPErrorCode
	NetworkResource Optional[uint8]
}

// AlertServiceCentreResponse represents a v2 Continue or End. A nil
// Reply and nil Reject omit the component portion entirely.
type AlertServiceCentreResponse struct {
	Kind       MessageKind
	OTID, DTID TransactionID
	Accept     bool
	InvokeID   int8
	Reply      AlertServiceCentreReply
	Reject     *ComponentReject
}

// Marshal includes the accepting AARE when Accept is true.
func (r AlertServiceCentreResponse) Marshal() ([]byte, error) {
	return marshalBackward(AlertV2, r.Kind, r.OTID, r.DTID, r.Accept, r.InvokeID, r.Reply, r.Reject, alertComponent)
}

func (v AlertServiceCentreError) validate() error {
	switch v.Code {
	case SystemFailure, DataMissing, UnexpectedDataValue:
	default:
		return ErrComponent
	}
	if n, ok := v.NetworkResource.Get(); ok && (v.Code != SystemFailure || n > 7) {
		return ErrParameter
	}
	return nil
}

func alertComponent(id int8, reply AlertServiceCentreReply) (tcap.Component, error) {
	switch v := reply.(type) {
	case *AlertServiceCentreResult:
		if v != nil {
			return alertComponent(id, *v)
		}
	case *AlertServiceCentreError:
		if v != nil {
			return alertComponent(id, *v)
		}
	case AlertServiceCentreResult:
		return tcap.Component{ReturnResultLast: &tcap.ReturnResult{InvokeID: int64(id)}}, nil
	case AlertServiceCentreError:
		if err := v.validate(); err != nil {
			return tcap.Component{}, err
		}
		r := &tcap.ReturnError{InvokeID: int64(id), ErrorCode: tcap.LocalCode(v.Code)}
		if n, ok := v.NetworkResource.Get(); ok {
			w := wire.NewSystemFailureParamNetworkResource(wire.NetworkResource(n))
			param, err := encoded(w.MarshalBER())
			if err != nil {
				return tcap.Component{}, err
			}
			r.Parameter = param
		}
		return tcap.Component{ReturnError: r}, nil
	}
	return tcap.Component{}, ErrComponent
}

// AlertServiceCentreResponse decodes a backward frame for a transaction
// already bound to AlertV2. The caller checks the acceptance sequence.
func (e Envelope) AlertServiceCentreResponse() (AlertServiceCentreResponse, error) {
	id, reply, reject, err := parseBackward(e, AlertV2, parseAlertReply)
	if err != nil {
		return AlertServiceCentreResponse{}, err
	}
	return AlertServiceCentreResponse{Kind: e.kind, OTID: e.otid, DTID: e.dtid, Accept: e.dialogue != nil, InvokeID: id, Reply: reply, Reject: reject}, nil
}

func parseAlertReply(c tcap.Component) (int8, AlertServiceCentreReply, error) {
	if r := c.ReturnResultLast; r != nil && r.Result == nil {
		return int8(r.InvokeID), AlertServiceCentreResult{}, nil
	}
	r := c.ReturnError
	if r == nil {
		return 0, nil, ErrComponent
	}
	code, err := localErrorCode(r)
	if err != nil {
		return 0, nil, err
	}
	v := AlertServiceCentreError{Code: code}
	if len(r.Parameter) != 0 {
		var w wire.SystemFailureParam
		if w.UnmarshalBER(r.Parameter) != nil || w.NetworkResource == nil || *w.NetworkResource < 0 || *w.NetworkResource > 7 {
			return 0, nil, ErrParameter
		}
		v.NetworkResource = Some(uint8(*w.NetworkResource))
	}
	return int8(r.InvokeID), v, v.validate()
}
