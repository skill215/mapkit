// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Shared backward framing and direct and continued SRI-SM replies.
// SPDX-AI-Date: 2026-12-18

package codec

import "github.com/gomaja/go-asn1-tcap"

// SRISMResponse represents one backward Continue or End. Accept includes
// the Gateway v3 AARE and must be set exactly on the first response.
// Only Continue carries OTID. Reply and Reject are mutually exclusive.
// InvokeID applies only to Reply and must otherwise be zero. Reject
// carries its own optional ID. Omitting both omits the component portion.
type SRISMResponse struct {
	Kind     MessageKind
	OTID     TransactionID
	DTID     TransactionID
	Accept   bool
	InvokeID int8
	Reply    SRISMReply
	Reject   *ComponentReject
}

// Marshal encodes a standalone frame. The dialogue owner is responsible
// for sequencing, including when to send an accepting AARE.
func (r SRISMResponse) Marshal() ([]byte, error) {
	return marshalBackward(GatewayV3SRISM, r.Kind, r.OTID, r.DTID, r.Accept, r.InvokeID, r.Reply, r.Reject, replyComponent)
}

func marshalBackward[R comparable](p Procedure, kind MessageKind, otid, dtid TransactionID, accept bool, id int8, reply R, reject *ComponentReject, component func(int8, R) (tcap.Component, error)) ([]byte, error) {
	var d *tcap.Dialogue
	if accept {
		d = tcap.NewAcceptDialogue(p.context(), nil)
	}
	var zero R
	var components []tcap.Component
	if reject != nil {
		if reply != zero || id != 0 {
			return nil, ErrComponent
		}
		c, err := reject.component()
		if err != nil {
			return nil, err
		}
		components = []tcap.Component{c}
	} else if reply != zero {
		c, err := component(id, reply)
		if err != nil {
			return nil, err
		}
		components = []tcap.Component{c}
	} else if id != 0 {
		return nil, ErrComponent
	}
	switch kind {
	case Continue:
		return marshalTCAP(&tcap.Continue{OTID: tcap.TransactionID(otid), DTID: tcap.TransactionID(dtid), Dialogue: d, Components: components})
	case End:
		if otid != "" {
			return nil, ErrTCAP
		}
		return marshalTCAP(&tcap.End{DTID: tcap.TransactionID(dtid), Dialogue: d, Components: components})
	default:
		return nil, ErrTCAP
	}
}

func replyComponent(id int8, value SRISMReply) (tcap.Component, error) {
	switch reply := value.(type) {
	case *SRISMResult:
		if reply != nil {
			return replyComponent(id, *reply)
		}
	case *SRISMAbsentSubscriberSM:
		if reply != nil {
			return replyComponent(id, *reply)
		}
	case SRISMAbsentSubscriberSM:
		param, err := reply.marshal()
		if err != nil {
			return tcap.Component{}, err
		}
		return tcap.Component{ReturnError: &tcap.ReturnError{
			InvokeID: int64(id), ErrorCode: absentSubscriberSM, Parameter: param,
		}}, nil
	case *UnknownSubscriber:
		if reply != nil {
			return replyComponent(id, *reply)
		}
	case SRISMResult:
		param, err := marshalResult(reply)
		if err != nil {
			return tcap.Component{}, err
		}
		return tcap.Component{ReturnResultLast: &tcap.ReturnResult{
			InvokeID: int64(id), Result: &tcap.Result{OpCode: sriSM, Parameter: param},
		}}, nil
	case UnknownSubscriber:
		param, err := marshalUnknownSubscriber(reply)
		if err != nil {
			return tcap.Component{}, err
		}
		return tcap.Component{ReturnError: &tcap.ReturnError{
			InvokeID: int64(id), ErrorCode: unknownSubscriber, Parameter: param,
		}}, nil
	}
	return tcap.Component{}, ErrComponent
}

// Go beyond TCAP's accepted result and version checks. Each profile
// requires the proposed context and a null service-user diagnostic here.
func checkAcceptance(d *tcap.Dialogue, p Procedure) error {
	if d.Response == nil {
		return ErrDialogue
	}
	a := d.Response
	user := a.ResultSourceDiagnostic.DialogueServiceUser
	if a.ApplicationContextName != p.context() || len(a.UserInformation) != 0 || user == nil || user.BigInt().Sign() != 0 {
		return ErrDialogue
	}
	return nil
}

// SRISMResponse decodes a backward frame under the Gateway v3 profile.
// When Accept is false, the caller must check for prior acceptance on
// the same transaction before using the component.
func (e Envelope) SRISMResponse() (SRISMResponse, error) {
	return e.SRISMResponseWithProfile(SRISMLegacy)
}

// SRISMResponseWithProfile decodes a backward frame with an explicit
// local reply policy. The caller still owns the transaction binding.
func (e Envelope) SRISMResponseWithProfile(p SRISMProfile) (SRISMResponse, error) {
	return e.srismResponse(p, nil)
}

func (e Envelope) srismResponse(p SRISMProfile, diag *Diagnostics) (SRISMResponse, error) {
	if !p.Valid() {
		return SRISMResponse{}, ErrParameter
	}
	id, reply, reject, err := parseBackward(e, GatewayV3SRISM, func(c tcap.Component) (int8, SRISMReply, error) { return parseReply(c, p, diag) })
	if err != nil {
		return SRISMResponse{}, err
	}
	return SRISMResponse{Kind: e.kind, OTID: e.otid, DTID: e.dtid, Accept: e.dialogue != nil, InvokeID: id, Reply: reply, Reject: reject}, nil
}

// A component-free frame is distinct from a bare ReturnResultLast.
// The dialogue owner decides whether a component is still required.
func parseBackward[R any](e Envelope, p Procedure, parse func(tcap.Component) (int8, R, error)) (int8, R, *ComponentReject, error) {
	var zero R
	if e.kind != Continue && e.kind != End {
		return 0, zero, nil, ErrTCAP
	}
	if e.dialogue != nil && checkAcceptance(e.dialogue, p) != nil {
		return 0, zero, nil, ErrDialogue
	}
	switch len(e.components) {
	case 0:
		return 0, zero, nil, nil
	case 1:
		c := e.components[0]
		if c.Reject != nil {
			v, err := parseReject(c.Reject)
			return 0, zero, v, err
		}
		id, reply, err := parse(c)
		return id, reply, nil, err
	default:
		return 0, zero, nil, ErrComponent
	}
}

func localErrorCode(r *tcap.ReturnError) (MAPErrorCode, error) {
	code, ok := r.ErrorCode.(tcap.LocalCode)
	if !ok || code < 0 || code > 255 {
		return 0, ErrComponent
	}
	return MAPErrorCode(code), nil
}

func parseReply(c tcap.Component, p SRISMProfile, diag *Diagnostics) (int8, SRISMReply, error) {
	if r := c.ReturnResultLast; r != nil && r.Result != nil && r.Result.OpCode == sriSM {
		v, err := parseResult(r.Result.Parameter, diag)
		return int8(r.InvokeID), v, err
	}
	if r := c.ReturnError; r != nil && r.ErrorCode == absentSubscriberSM && p != SRISMLegacy {
		v, err := parseSRISMAbsent(r.Parameter, p, diag)
		return int8(r.InvokeID), v, err
	}
	if r := c.ReturnError; r != nil && r.ErrorCode == unknownSubscriber {
		v, err := parseUnknownSubscriber(r.Parameter, diag)
		return int8(r.InvokeID), v, err
	}
	return 0, nil, ErrComponent
}

// Marshal returns an owned encoding of a direct End with an accepting AARE.
func (e SRISMEnd) Marshal() ([]byte, error) {
	if e.Reply == nil {
		return nil, ErrComponent
	}
	return (SRISMResponse{Kind: End, DTID: e.DTID, Accept: true, InvokeID: e.InvokeID, Reply: e.Reply}).Marshal()
}

// ParseSRISMEnd requires an accepting AARE and one terminal reply.
// Use ParseEnvelope and Envelope.SRISMResponse for continued dialogues.
func ParseSRISMEnd(data []byte) (SRISMEnd, error) {
	return ParseSRISMEndWithProfile(data, SRISMLegacy)
}

// ParseSRISMEndWithProfile decodes an accepting direct End with the
// selected Gateway v3 reply policy.
func ParseSRISMEndWithProfile(data []byte, p SRISMProfile) (SRISMEnd, error) {
	e, err := ParseEnvelope(data)
	if err != nil || e.kind != End {
		return SRISMEnd{}, ErrTCAP
	}
	if e.dialogue == nil {
		return SRISMEnd{}, ErrDialogue
	}
	r, err := e.SRISMResponseWithProfile(p)
	if err != nil {
		return SRISMEnd{}, err
	}
	if r.Reply == nil {
		return SRISMEnd{}, ErrComponent
	}
	return SRISMEnd{DTID: r.DTID, InvokeID: r.InvokeID, Reply: r.Reply}, nil
}
