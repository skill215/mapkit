// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Operation and application context selection for single-invoke MAP exchanges.
// SPDX-AI-Date: 2026-12-21

package codec

import (
	"github.com/gomaja/go-asn1-tcap"
	"github.com/gomaja/go-asn1-tcap/gsmmap"
)

// Procedure identifies an operation together with its negotiated context.
type Procedure uint8

const (
	GatewayV3SRISM Procedure = iota + 1
	MTRelayV3
	MORelayV3
	AlertV2
	GatewayV3ReportSMDeliveryStatus
	MWDManagementV3
	IMSIRetrievalV2SendIMSI
	GatewayV1SRISM
	procedureLimit
)

type procedureBinding struct {
	context   tcap.OID
	operation tcap.LocalCode
}

// Use the same binding for encoding and Begin recognition. Gateway v3
// alone cannot distinguish SRI-SM from a delivery report.
var bindings = [procedureLimit]procedureBinding{
	GatewayV3SRISM:                  {gatewayV3, sriSM},
	MTRelayV3:                       {gsmmap.ShortMsgMTRelayContextV3, gsmmap.OpCodeMTForwardSM},
	MORelayV3:                       {gsmmap.ShortMsgMORelayContextV3, gsmmap.OpCodeMOForwardSM},
	AlertV2:                         {gsmmap.ShortMsgAlertContextV2, gsmmap.OpCodeAlertServiceCentre},
	GatewayV3ReportSMDeliveryStatus: {gatewayV3, gsmmap.OpCodeReportSMDeliveryStatus},
	MWDManagementV3:                 {gsmmap.MwdMngtContextV3, gsmmap.OpCodeReadyForSM},
	IMSIRetrievalV2SendIMSI:         {gsmmap.ImsiRetrievalContextV2, gsmmap.OpCodeSendIMSI},
	GatewayV1SRISM:                  {"", sriSM}, // no Dialogue Portion
}

func (p Procedure) binding() procedureBinding {
	if p == 0 || p >= procedureLimit {
		return procedureBinding{operation: -1}
	}
	return bindings[p]
}

func (p Procedure) context() tcap.OID         { return p.binding().context }
func (p Procedure) operation() tcap.LocalCode { return p.binding().operation }

// Procedure identifies a Begin by both the AARQ context and local
// operation. Backward frames must use the original transaction binding.
func (e Envelope) Procedure() (Procedure, error) {
	return e.procedure(nil)
}

// Record only definite binding failures. The same public errors also
// cover missing proposals, linked Invokes and unsupported user information.
func (e Envelope) procedure(d *EnvelopeInspection) (Procedure, error) {
	return e.classify(d, false)
}

// ProcedureWithLookups also recognizes sendIMSI v2 and bare phase 1 SRI.
// It does not grant receive permission or validate the argument.
func (e Envelope) ProcedureWithLookups() (Procedure, error) {
	return e.classify(nil, true)
}

func (e Envelope) classify(d *EnvelopeInspection, lookups bool) (Procedure, error) {
	if e.kind != Begin {
		return 0, ErrTCAP
	}
	if e.dialogue == nil && lookups {
		if len(e.components) != 1 || e.components[0].Invoke == nil || e.components[0].Invoke.LinkedID != nil {
			return 0, ErrComponent
		}
		if e.components[0].Invoke.OpCode != sriSM {
			if d != nil {
				d.UnsupportedOperation = true
			}
			return 0, ErrComponent
		}
		return GatewayV1SRISM, nil
	}
	if e.dialogue == nil || e.dialogue.Request == nil {
		return 0, ErrDialogue
	}
	a := e.dialogue.Request
	if !tcap.OffersVersion1(a.ProtocolVersion) {
		if d != nil {
			d.UnsupportedContext = true
		}
		return 0, ErrDialogue
	}
	if len(e.components) != 1 || e.components[0].Invoke == nil || e.components[0].Invoke.LinkedID != nil {
		return 0, ErrComponent
	}
	matched := false
	last := MWDManagementV3
	if lookups {
		last = IMSIRetrievalV2SendIMSI
	}
	for p := Procedure(1); p <= last; p++ {
		b := bindings[p]
		if b.context == a.ApplicationContextName {
			matched = true
			if len(a.UserInformation) != 0 && p != MTRelayV3 {
				return 0, ErrDialogue
			}
			if e.components[0].Invoke.OpCode == b.operation {
				return p, nil
			}
		}
	}
	if matched {
		if d != nil {
			d.UnsupportedOperation = true
		}
		return 0, ErrComponent
	}
	if d != nil {
		d.UnsupportedContext = true
	}
	return 0, ErrDialogue
}

func marshalBegin(p Procedure, tid TransactionID, id int8, param []byte, info ...tcap.External) ([]byte, error) {
	var dp *tcap.Dialogue
	if p != GatewayV1SRISM {
		dp = &tcap.Dialogue{Request: &tcap.AARQ{ProtocolVersion: tcap.ProtocolVersion1(), ApplicationContextName: p.context(), UserInformation: info}}
	}
	return marshalTCAP(&tcap.Begin{
		OTID:       tcap.TransactionID(tid),
		Dialogue:   dp,
		Components: []tcap.Component{{Invoke: &tcap.Invoke{InvokeID: int64(id), OpCode: p.operation(), Parameter: param}}},
	})
}

// Outcome pairs one typed MAP reply with a local or TCAP failure.
// A MAP ReturnError is a reply and leaves Err nil.
type Outcome[R any] struct {
	Reply R
	Err   error
}
