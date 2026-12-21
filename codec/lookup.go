// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Explicit direct-only v2 sendIMSI and phase 1 SRI-SM exchanges.
// SPDX-AI-Date: 2026-12-21

package codec

import (
	"github.com/gomaja/go-asn1-tcap"
	"github.com/gomaja/go-asn1-tcap/gsmmap"
)

// Do not retry a malformed proposal as a dialogue-less request.
func (e Envelope) lookupInvoke(p Procedure) (*tcap.Invoke, error) {
	got, err := e.ProcedureWithLookups()
	if err != nil {
		return nil, err
	}
	if got != p {
		return nil, ErrDialogue
	}
	return e.components[0].Invoke, nil
}

func parseLookupEnd[R any](e Envelope, p Procedure, unknown R, result func([]byte) (R, error)) (int8, R, *ComponentReject, error) {
	var zero R
	if e.kind != End {
		return 0, zero, nil, ErrTCAP
	}
	needsDP := p == IMSIRetrievalV2SendIMSI
	if (e.dialogue != nil) != needsDP {
		return 0, zero, nil, ErrDialogue
	}
	if d := e.dialogue; d != nil && (d.Response == nil || !tcap.OffersVersion1(d.Response.ProtocolVersion) || d.Response.Result.BigInt().Sign() != 0) {
		return 0, zero, nil, ErrDialogue
	}
	return parseBackward(e, p, func(c tcap.Component) (int8, R, error) {
		if r := c.ReturnError; r != nil {
			if r.ErrorCode != gsmmap.ErrorCodeUnknownSubscriber {
				return 0, zero, ErrComponent
			}
			if len(r.Parameter) != 0 {
				return 0, zero, ErrParameter
			}
			return int8(r.InvokeID), unknown, nil
		}
		r := c.ReturnResultLast
		if r == nil || r.Result == nil || r.Result.OpCode != p.operation() {
			return 0, zero, ErrComponent
		}
		reply, err := result(r.Result.Parameter)
		return int8(r.InvokeID), reply, err
	})
}

func lookupComponent(id int8, p Procedure, reply any) (tcap.Component, error) {
	var result interface{ parameter() ([]byte, error) }
	switch v := reply.(type) {
	case SendIMSIResult:
		result = v
	case Phase1SRISMResult:
		result = v
	case SendIMSIUnknownSubscriber, Phase1SRISMUnknownSubscriber:
		return tcap.Component{ReturnError: &tcap.ReturnError{InvokeID: int64(id), ErrorCode: gsmmap.ErrorCodeUnknownSubscriber}}, nil
	case *SendIMSIResult:
		if v != nil {
			return lookupComponent(id, p, *v)
		}
	case *Phase1SRISMResult:
		if v != nil {
			return lookupComponent(id, p, *v)
		}
	case *SendIMSIUnknownSubscriber:
		if v != nil {
			return lookupComponent(id, p, *v)
		}
	case *Phase1SRISMUnknownSubscriber:
		if v != nil {
			return lookupComponent(id, p, *v)
		}
	}
	if result == nil {
		return tcap.Component{}, ErrComponent
	}
	param, err := result.parameter()
	if err != nil {
		return tcap.Component{}, err
	}
	return tcap.Component{ReturnResultLast: &tcap.ReturnResult{InvokeID: int64(id), Result: &tcap.Result{OpCode: p.operation(), Parameter: param}}}, nil
}

// SendIMSIReply is a typed result or MAP error.
type SendIMSIReply interface{ isSendIMSIReply() }

// SendIMSIError is restricted to the errors supported for this operation.
type SendIMSIError interface {
	SendIMSIReply
	isSendIMSIError()
}

// SendIMSIUnknownSubscriber encodes local 1 without any parameter.
type SendIMSIUnknownSubscriber struct{}

func (SendIMSIResult) isSendIMSIReply()            {}
func (SendIMSIUnknownSubscriber) isSendIMSIReply() {}
func (SendIMSIUnknownSubscriber) isSendIMSIError() {}

// SendIMSIBegin carries one unlinked Invoke.
type SendIMSIBegin struct {
	OTID     TransactionID
	InvokeID int8
	Request  SendIMSIRequest
}

// Marshal encodes the exact SendIMSI request profile.
func (b SendIMSIBegin) Marshal() ([]byte, error) {
	param, err := b.Request.argument()
	if err != nil {
		return nil, err
	}
	return marshalBegin(IMSIRetrievalV2SendIMSI, b.OTID, b.InvokeID, param)
}

// ParseSendIMSIBegin parses one complete TCAP Begin.
func ParseSendIMSIBegin(data []byte) (SendIMSIBegin, error) {
	e, err := ParseEnvelope(data)
	if err != nil {
		return SendIMSIBegin{}, err
	}
	return e.SendIMSIBegin()
}

// SendIMSIBegin checks the version, operation and request parameter.
func (e Envelope) SendIMSIBegin() (SendIMSIBegin, error) {
	i, err := e.lookupInvoke(IMSIRetrievalV2SendIMSI)
	if err != nil {
		return SendIMSIBegin{}, err
	}
	req, err := parseSendIMSIArgument(i.Parameter)
	if err != nil {
		return SendIMSIBegin{}, err
	}
	return SendIMSIBegin{OTID: e.otid, InvokeID: int8(i.InvokeID), Request: req}, nil
}

// SendIMSIEnd is a direct End. With no Reply or Reject the peer
// terminates without answering. Reject carries its own Invoke ID.
type SendIMSIEnd struct {
	DTID     TransactionID
	InvokeID int8
	Reply    SendIMSIReply
	Reject   *ComponentReject
}

// Marshal encodes the required dialogue form for this operation.
func (v SendIMSIEnd) Marshal() ([]byte, error) {
	return marshalBackward(IMSIRetrievalV2SendIMSI, End, "", v.DTID, true, v.InvokeID, v.Reply, v.Reject, func(id int8, r SendIMSIReply) (tcap.Component, error) {
		return lookupComponent(id, IMSIRetrievalV2SendIMSI, r)
	})
}

// ParseSendIMSIEnd parses a direct End for an already selected procedure.
func ParseSendIMSIEnd(data []byte) (SendIMSIEnd, error) {
	e, err := ParseEnvelope(data)
	if err != nil {
		return SendIMSIEnd{}, err
	}
	return e.SendIMSIEnd()
}

// SendIMSIEnd checks the direct response. Ownership is checked by the caller.
func (e Envelope) SendIMSIEnd() (SendIMSIEnd, error) {
	id, r, reject, err := parseLookupEnd[SendIMSIReply](e, IMSIRetrievalV2SendIMSI, SendIMSIUnknownSubscriber{}, parseSendIMSIResult)
	if err != nil {
		return SendIMSIEnd{}, err
	}
	return SendIMSIEnd{DTID: e.dtid, InvokeID: id, Reply: r, Reject: reject}, nil
}

// Phase1SRISMReply is a typed result or MAP error.
type Phase1SRISMReply interface{ isPhase1SRISMReply() }

// Phase1SRISMError is restricted to the errors supported for this operation.
type Phase1SRISMError interface {
	Phase1SRISMReply
	isPhase1SRISMError()
}

// Phase1SRISMUnknownSubscriber encodes local 1 without any parameter.
type Phase1SRISMUnknownSubscriber struct{}

func (Phase1SRISMResult) isPhase1SRISMReply()            {}
func (Phase1SRISMUnknownSubscriber) isPhase1SRISMReply() {}
func (Phase1SRISMUnknownSubscriber) isPhase1SRISMError() {}

// Phase1SRISMBegin carries one unlinked Invoke.
type Phase1SRISMBegin struct {
	OTID     TransactionID
	InvokeID int8
	Request  Phase1SRISMRequest
}

// Marshal encodes the exact Phase1SRISM request profile.
func (b Phase1SRISMBegin) Marshal() ([]byte, error) {
	param, err := b.Request.argument()
	if err != nil {
		return nil, err
	}
	return marshalBegin(GatewayV1SRISM, b.OTID, b.InvokeID, param)
}

// ParsePhase1SRISMBegin parses one complete TCAP Begin.
func ParsePhase1SRISMBegin(data []byte) (Phase1SRISMBegin, error) {
	e, err := ParseEnvelope(data)
	if err != nil {
		return Phase1SRISMBegin{}, err
	}
	return e.Phase1SRISMBegin()
}

// Phase1SRISMBegin checks the version, operation and request parameter.
func (e Envelope) Phase1SRISMBegin() (Phase1SRISMBegin, error) {
	i, err := e.lookupInvoke(GatewayV1SRISM)
	if err != nil {
		return Phase1SRISMBegin{}, err
	}
	req, err := parsePhase1SRISMArgument(i.Parameter)
	if err != nil {
		return Phase1SRISMBegin{}, err
	}
	return Phase1SRISMBegin{OTID: e.otid, InvokeID: int8(i.InvokeID), Request: req}, nil
}

// Phase1SRISMEnd is a direct End. With no Reply or Reject the peer
// terminates without answering. Reject carries its own Invoke ID.
type Phase1SRISMEnd struct {
	DTID     TransactionID
	InvokeID int8
	Reply    Phase1SRISMReply
	Reject   *ComponentReject
}

// Marshal encodes the required dialogue form for this operation.
func (v Phase1SRISMEnd) Marshal() ([]byte, error) {
	return marshalBackward(GatewayV1SRISM, End, "", v.DTID, false, v.InvokeID, v.Reply, v.Reject, func(id int8, r Phase1SRISMReply) (tcap.Component, error) {
		return lookupComponent(id, GatewayV1SRISM, r)
	})
}

// ParsePhase1SRISMEnd parses a direct End for an already selected procedure.
func ParsePhase1SRISMEnd(data []byte) (Phase1SRISMEnd, error) {
	e, err := ParseEnvelope(data)
	if err != nil {
		return Phase1SRISMEnd{}, err
	}
	return e.Phase1SRISMEnd()
}

// Phase1SRISMEnd checks the direct response. Ownership is checked by the caller.
func (e Envelope) Phase1SRISMEnd() (Phase1SRISMEnd, error) {
	id, r, reject, err := parseLookupEnd[Phase1SRISMReply](e, GatewayV1SRISM, Phase1SRISMUnknownSubscriber{}, parsePhase1SRISMResult)
	if err != nil {
		return Phase1SRISMEnd{}, err
	}
	return Phase1SRISMEnd{DTID: e.dtid, InvokeID: id, Reply: r, Reject: reject}, nil
}
