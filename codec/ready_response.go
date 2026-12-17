// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: ReadyForSM result presence, operation-specific errors and TCAP backward frames.
// SPDX-AI-Date: 2026-12-16

package codec

import (
	"github.com/gomaja/go-asn1-tcap"
	wire "github.com/gomaja/go-asn1/telecom/ss7/gsm_map"
)

// ReadyForSMReply is a confirmation or a MAP ReturnError.
type ReadyForSMReply interface{ isReadyForSMReply() }

func (ReadyForSMResult) isReadyForSMReply() {}
func (ReadyForSMError) isReadyForSMReply()  {}

// ReadyForSMResult{} sends a bare ReturnResultLast. Set Parameter to
// Some(ReadyForSMResultParam{}) for an explicit empty MAP SEQUENCE.
type ReadyForSMResult struct {
	Parameter Optional[ReadyForSMResultParam]
}

// ReadyForSMResultParam preserves the optional extension container.
type ReadyForSMResultParam struct {
	Extensions Extensions
}

// ReadyForSMError supports UnknownSubscriberCode, FacilityNotSupported,
// DataMissing and UnexpectedDataValue.
type ReadyForSMError struct {
	Code      MAPErrorCode
	Parameter Optional[ReadyForSMErrorParam]
}

// ReadyForSMErrorParam permits Diagnostic only for UnknownSubscriberCode
// and UnexpectedSubscriber only for UnexpectedDataValue.
type ReadyForSMErrorParam struct {
	Diagnostic           Optional[SubscriberDiagnostic]
	UnexpectedSubscriber bool
	Extensions           Extensions
}

// ReadyForSMResponse is a Continue or End on an MWD management v3
// transaction. Only the first backward frame includes an accepting AARE.
type ReadyForSMResponse struct {
	Kind       MessageKind
	OTID, DTID TransactionID
	Accept     bool
	InvokeID   int8
	Reply      ReadyForSMReply
	Reject     *ComponentReject
}

// Marshal encodes a single frame. Omitting both Reply and Reject
// leaves the component portion absent.
func (r ReadyForSMResponse) Marshal() ([]byte, error) {
	return marshalBackward(MWDManagementV3, r.Kind, r.OTID, r.DTID, r.Accept, r.InvokeID, r.Reply, r.Reject, readyComponent)
}

func readyComponent(id int8, reply ReadyForSMReply) (tcap.Component, error) {
	switch v := reply.(type) {
	case *ReadyForSMResult:
		if v != nil {
			return readyComponent(id, *v)
		}
	case *ReadyForSMError:
		if v != nil {
			return readyComponent(id, *v)
		}
	case ReadyForSMResult:
		r := &tcap.ReturnResult{InvokeID: int64(id)}
		if p, ok := v.Parameter.Get(); ok {
			c, err := p.Extensions.encode()
			if err != nil {
				return tcap.Component{}, err
			}
			param, err := encoded((&wire.ReadyForSMRes{ExtensionContainer: c}).MarshalBER())
			if err != nil {
				return tcap.Component{}, err
			}
			r.Result = &tcap.Result{OpCode: MWDManagementV3.operation(), Parameter: param}
		}
		return tcap.Component{ReturnResultLast: r}, nil
	case ReadyForSMError:
		param, err := marshalSMError(MWDManagementV3, v.Code, v.Parameter)
		if err != nil {
			return tcap.Component{}, err
		}
		return tcap.Component{ReturnError: &tcap.ReturnError{
			InvokeID: int64(id), ErrorCode: tcap.LocalCode(v.Code), Parameter: param,
		}}, nil
	}
	return tcap.Component{}, ErrComponent
}

// ReadyForSMResponse decodes one response using the original operation
// binding. A bare ReturnResultLast has no operation code.
func (e Envelope) ReadyForSMResponse() (ReadyForSMResponse, error) {
	id, reply, reject, err := parseBackward(e, MWDManagementV3, parseReadyReply)
	if err != nil {
		return ReadyForSMResponse{}, err
	}
	return ReadyForSMResponse{
		Kind: e.kind, OTID: e.otid, DTID: e.dtid, Accept: e.dialogue != nil,
		InvokeID: id, Reply: reply, Reject: reject,
	}, nil
}

func parseReadyReply(c tcap.Component) (int8, ReadyForSMReply, error) {
	if r := c.ReturnResultLast; r != nil {
		if r.Result == nil {
			return int8(r.InvokeID), ReadyForSMResult{}, nil
		}
		if r.Result.OpCode != MWDManagementV3.operation() {
			return 0, nil, ErrComponent
		}
		var w wire.ReadyForSMRes
		if w.UnmarshalBER(r.Result.Parameter) != nil {
			return 0, nil, ErrParameter
		}
		x, err := (*Diagnostics)(nil).extensions("readyResult", w.ExtensionContainer, w.ExtData_)
		if err != nil {
			return 0, nil, err
		}
		return int8(r.InvokeID), ReadyForSMResult{Parameter: Some(ReadyForSMResultParam{Extensions: x})}, nil
	}
	if r := c.ReturnError; r != nil {
		code, err := localErrorCode(r)
		if err != nil {
			return 0, nil, err
		}
		param, err := parseSMError[ReadyForSMErrorParam](MWDManagementV3, code, r.Parameter)
		return int8(r.InvokeID), ReadyForSMError{Code: code, Parameter: param}, err
	}
	return 0, nil, ErrComponent
}
