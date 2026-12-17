// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Typed report results, per-request serving node checks and four permitted MAP errors.
// SPDX-AI-Date: 2026-12-16

package codec

import (
	"github.com/gomaja/go-asn1-tcap"
	wire "github.com/gomaja/go-asn1/telecom/ss7/gsm_map"
)

// ReportSMDeliveryStatusReply describes processing of the report by the
// HLR. A positive reply is possible for any reported delivery outcome.
type ReportSMDeliveryStatusReply interface{ isReportSMDeliveryStatusReply() }

func (ReportSMDeliveryStatusResult) isReportSMDeliveryStatusReply() {}
func (ReportSMDeliveryStatusError) isReportSMDeliveryStatusReply()  {}

// ReportSMDeliveryStatusResult omits the result sequence by default.
// Some(ReportSMDeliveryStatusResultParam{}) sends an empty MAP SEQUENCE.
type ReportSMDeliveryStatusResult struct {
	Parameter Optional[ReportSMDeliveryStatusResultParam]
}

// ReportSMDeliveryStatusResultParam contains the HLR's optional response fields.
type ReportSMDeliveryStatusResultParam struct {
	StoredMSISDN             Optional[Address]
	Extensions               Extensions
	RegisteredSMServingNodes SMServingNodeList
}

// ReportSMDeliveryStatusResponse represents one backward Gateway v3 frame
// on a transaction bound to operation 47.
type ReportSMDeliveryStatusResponse struct {
	Kind       MessageKind
	OTID, DTID TransactionID
	Accept     bool
	InvokeID   int8
	Reply      ReportSMDeliveryStatusReply
	Reject     *ComponentReject
}

// CheckServingNodes checks the original request's failed list presence.
// The runtime checks this before sending and before consuming a reply.
func (r ReportSMDeliveryStatusResponse) CheckServingNodes(failedPresent bool) error {
	var result ReportSMDeliveryStatusResult
	switch v := r.Reply.(type) {
	case ReportSMDeliveryStatusResult:
		result = v
	case *ReportSMDeliveryStatusResult:
		if v == nil {
			return ErrComponent
		}
		result = *v
	default:
		return nil
	}
	if p, ok := result.Parameter.Get(); ok && p.RegisteredSMServingNodes.Present() && !failedPresent {
		return ErrParameter
	}
	return nil
}

// Marshal encodes a standalone response. Use CheckServingNodes when
// validating a response against a particular report.
func (r ReportSMDeliveryStatusResponse) Marshal() ([]byte, error) {
	return marshalBackward(GatewayV3ReportSMDeliveryStatus, r.Kind, r.OTID, r.DTID, r.Accept, r.InvokeID, r.Reply, r.Reject, reportComponent)
}

func reportComponent(id int8, reply ReportSMDeliveryStatusReply) (tcap.Component, error) {
	switch v := reply.(type) {
	case *ReportSMDeliveryStatusResult:
		if v != nil {
			return reportComponent(id, *v)
		}
	case *ReportSMDeliveryStatusError:
		if v != nil {
			return reportComponent(id, *v)
		}
	case ReportSMDeliveryStatusResult:
		r := &tcap.ReturnResult{InvokeID: int64(id)}
		if p, ok := v.Parameter.Get(); ok {
			c, err := p.Extensions.encode()
			if err != nil {
				return tcap.Component{}, err
			}
			w := wire.ReportSMDeliveryStatusRes{ExtensionContainer: c, RegisteredSMServingNodes: p.RegisteredSMServingNodes.encode()}
			if a, ok := p.StoredMSISDN.Get(); ok {
				b := encodeAddress(a.Digits, a.Type)
				if b == nil || a.Type.Plan() != 1 {
					return tcap.Component{}, ErrParameter
				}
				w.StoredMSISDN = &b
			}
			param, err := encoded(w.MarshalBER())
			if err != nil {
				return tcap.Component{}, err
			}
			r.Result = &tcap.Result{OpCode: GatewayV3ReportSMDeliveryStatus.operation(), Parameter: param}
		}
		return tcap.Component{ReturnResultLast: r}, nil
	case ReportSMDeliveryStatusError:
		param, err := marshalSMError(GatewayV3ReportSMDeliveryStatus, v.Code, v.Parameter)
		if err != nil {
			return tcap.Component{}, err
		}
		return tcap.Component{ReturnError: &tcap.ReturnError{InvokeID: int64(id), ErrorCode: tcap.LocalCode(v.Code), Parameter: param}}, nil
	}
	return tcap.Component{}, ErrComponent
}

// ReportSMDeliveryStatusResponse decodes a response under the original
// operation binding. The Gateway v3 AARE alone cannot identify a report.
func (e Envelope) ReportSMDeliveryStatusResponse() (ReportSMDeliveryStatusResponse, error) {
	id, reply, reject, err := parseBackward(e, GatewayV3ReportSMDeliveryStatus, parseReportReply)
	if err != nil {
		return ReportSMDeliveryStatusResponse{}, err
	}
	return ReportSMDeliveryStatusResponse{Kind: e.kind, OTID: e.otid, DTID: e.dtid, Accept: e.dialogue != nil, InvokeID: id, Reply: reply, Reject: reject}, nil
}

func parseReportReply(c tcap.Component) (int8, ReportSMDeliveryStatusReply, error) {
	if r := c.ReturnResultLast; r != nil {
		if r.Result == nil {
			return int8(r.InvokeID), ReportSMDeliveryStatusResult{}, nil
		}
		if r.Result.OpCode != GatewayV3ReportSMDeliveryStatus.operation() {
			return 0, nil, ErrComponent
		}
		p, err := parseReportResult(r.Result.Parameter)
		return int8(r.InvokeID), ReportSMDeliveryStatusResult{Parameter: Some(p)}, err
	}
	if r := c.ReturnError; r != nil {
		code, err := localErrorCode(r)
		if err != nil {
			return 0, nil, err
		}
		param, err := parseSMError[ReportSMDeliveryStatusErrorParam](GatewayV3ReportSMDeliveryStatus, code, r.Parameter)
		return int8(r.InvokeID), ReportSMDeliveryStatusError{Code: code, Parameter: param}, err
	}
	return 0, nil, ErrComponent
}

func parseReportResult(b []byte) (ReportSMDeliveryStatusResultParam, error) {
	var w wire.ReportSMDeliveryStatusRes
	if w.UnmarshalBER(b) != nil {
		return ReportSMDeliveryStatusResultParam{}, ErrParameter
	}
	var p ReportSMDeliveryStatusResultParam
	if w.StoredMSISDN != nil {
		a := parseAddress(*w.StoredMSISDN)
		if a.Digits == "" || a.Type.Plan() != 1 {
			return p, ErrParameter
		}
		p.StoredMSISDN = Some(a)
	}
	x, err := (*Diagnostics)(nil).extensions("reportResult", w.ExtensionContainer, w.ExtData_)
	if err != nil {
		return p, err
	}
	p.Extensions = x
	p.RegisteredSMServingNodes, err = decodeServingNodes(w.RegisteredSMServingNodes)
	return p, err
}

// ReportSMDeliveryStatusError preserves absent and empty parameters.
type ReportSMDeliveryStatusError struct {
	Code      MAPErrorCode
	Parameter Optional[ReportSMDeliveryStatusErrorParam]
}

// ReportSMDeliveryStatusErrorParam permits Diagnostic only for
// UnknownSubscriberCode and UnexpectedSubscriber only for UnexpectedDataValue.
type ReportSMDeliveryStatusErrorParam struct {
	Diagnostic           Optional[SubscriberDiagnostic]
	UnexpectedSubscriber bool
	Extensions           Extensions
}
