// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Optional ForwardSM results, return errors and direction-bound backward frames.
// SPDX-AI-Date: 2026-12-16

package codec

import (
	"github.com/gomaja/go-asn1-tcap"
	wire "github.com/gomaja/go-asn1/telecom/ss7/gsm_map"
)

// ForwardSMReply is a ForwardSMResult or a ForwardSMError.
type ForwardSMReply interface{ isForwardSMReply() }

func (ForwardSMResult) isForwardSMReply() {}
func (ForwardSMError) isForwardSMReply()  {}

// ForwardSMResult with no parameter encodes a bare ReturnResultLast.
// Some(ForwardSMResultParam{}) encodes an explicit empty SEQUENCE.
type ForwardSMResult struct {
	Parameter Optional[ForwardSMResultParam]
}

// ForwardSMResultParam carries optional opaque acknowledgement data.
type ForwardSMResultParam struct {
	SMRPUI     SMRPUI
	Extensions Extensions
}

// ForwardSMResponse represents one End or Continue. Procedure is the
// original MT or MO binding, including when the frame omits its AARE.
type ForwardSMResponse struct {
	Procedure  Procedure
	Kind       MessageKind
	OTID, DTID TransactionID
	Accept     bool
	InvokeID   int8
	Reply      ForwardSMReply
	Reject     *ComponentReject
}

// Marshal encodes a response for the selected operation.
func (r ForwardSMResponse) Marshal() ([]byte, error) {
	if r.Procedure != MTRelayV3 && r.Procedure != MORelayV3 {
		return nil, ErrDialogue
	}
	return marshalBackward(r.Procedure, r.Kind, r.OTID, r.DTID, r.Accept, r.InvokeID, r.Reply, r.Reject, r.Procedure.forwardComponent)
}

func (p Procedure) forwardComponent(id int8, reply ForwardSMReply) (tcap.Component, error) {
	switch v := reply.(type) {
	case *ForwardSMResult:
		if v != nil {
			return p.forwardComponent(id, *v)
		}
	case *ForwardSMError:
		if v != nil {
			return p.forwardComponent(id, *v)
		}
	case ForwardSMError:
		param, err := v.marshal(p)
		if err != nil {
			return tcap.Component{}, err
		}
		return tcap.Component{ReturnError: &tcap.ReturnError{InvokeID: int64(id), ErrorCode: tcap.LocalCode(v.Code), Parameter: param}}, nil
	case ForwardSMResult:
		r := &tcap.ReturnResult{InvokeID: int64(id)}
		if value, ok := v.Parameter.Get(); ok {
			c, err := value.Extensions.encode()
			if err != nil {
				return tcap.Component{}, err
			}
			var ui *[]byte
			if value.SMRPUI.Present() {
				ui = new(value.SMRPUI.Bytes())
			}
			var param []byte
			if p == MTRelayV3 {
				param, err = encoded((&wire.MTForwardSMRes{SmRPUI: ui, ExtensionContainer: c}).MarshalBER())
			} else {
				param, err = encoded((&wire.MOForwardSMRes{SmRPUI: ui, ExtensionContainer: c}).MarshalBER())
			}
			if err != nil {
				return tcap.Component{}, err
			}
			r.Result = &tcap.Result{OpCode: p.operation(), Parameter: param}
		}
		return tcap.Component{ReturnResultLast: r}, nil
	}
	return tcap.Component{}, ErrComponent
}

// ForwardSMResponse decodes one frame under an existing transaction's
// profile. The owner checks when acceptance and closure are allowed.
func (e Envelope) ForwardSMResponse(p Procedure) (ForwardSMResponse, error) {
	if p != MTRelayV3 && p != MORelayV3 {
		return ForwardSMResponse{}, ErrDialogue
	}
	id, reply, reject, err := parseBackward(e, p, p.parseForwardReply)
	if err != nil {
		return ForwardSMResponse{}, err
	}
	return ForwardSMResponse{Procedure: p, Kind: e.kind, OTID: e.otid, DTID: e.dtid, Accept: e.dialogue != nil, InvokeID: id, Reply: reply, Reject: reject}, nil
}

func (p Procedure) parseForwardReply(c tcap.Component) (int8, ForwardSMReply, error) {
	if r := c.ReturnResultLast; r != nil {
		v, err := p.parseForwardResult(r.Result)
		return int8(r.InvokeID), v, err
	}
	if r := c.ReturnError; r != nil {
		code, err := localErrorCode(r)
		if err != nil {
			return 0, nil, err
		}
		v, err := parseForwardError(p, code, r.Parameter)
		return int8(r.InvokeID), v, err
	}
	return 0, nil, ErrComponent
}

func (p Procedure) parseForwardResult(result *tcap.Result) (ForwardSMResult, error) {
	if result == nil {
		return ForwardSMResult{}, nil
	}
	if result.OpCode != p.operation() {
		return ForwardSMResult{}, ErrComponent
	}
	var ui *[]byte
	var c *wire.ExtensionContainer
	var raw [][]byte
	if p == MTRelayV3 {
		var v wire.MTForwardSMRes
		if v.UnmarshalBER(result.Parameter) != nil {
			return ForwardSMResult{}, ErrParameter
		}
		ui, c, raw = v.SmRPUI, v.ExtensionContainer, v.ExtData_
	} else {
		var v wire.MOForwardSMRes
		if v.UnmarshalBER(result.Parameter) != nil {
			return ForwardSMResult{}, ErrParameter
		}
		ui, c, raw = v.SmRPUI, v.ExtensionContainer, v.ExtData_
	}
	x, err := (*Diagnostics)(nil).extensions("forwardResult", c, raw)
	if err != nil {
		return ForwardSMResult{}, err
	}
	v := ForwardSMResultParam{Extensions: x}
	if ui != nil {
		v.SMRPUI, err = NewSMRPUI(*ui)
		if err != nil {
			return ForwardSMResult{}, err
		}
	}
	return ForwardSMResult{Parameter: Some(v)}, nil
}
