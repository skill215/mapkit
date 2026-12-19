// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Typed SRI-SM values and TCAP Begin, Continue and End adapters.
// SPDX-AI-Date: 2026-12-18

// Package codec encodes and decodes SRI-SM, MT and MO ForwardSM,
// AlertServiceCentre, ReportSM-DeliveryStatus, ReadyForSM and
// standalone MAP relay fields.
package codec

import (
	"errors"

	"github.com/gomaja/go-asn1-tcap"
	"github.com/gomaja/go-asn1-tcap/gsmmap"
)

// SRISMReply is SRISMResult or UnknownSubscriber, plus
// SRISMAbsentSubscriberSM on explicitly enabled paths.
type SRISMReply interface {
	isSRISMReply()
}

// SRISMError is a protocol response that can be returned by an SRI-SM responder.
type SRISMError interface {
	SRISMReply
	isSRISMError()
}

func (UnknownSubscriber) isSRISMError() {}
func (SRISMResult) isSRISMReply()       {}
func (UnknownSubscriber) isSRISMReply() {}

// SRISMBegin contains a single SendRoutingInfoForSM invoke in a TC-Begin.
type SRISMBegin struct {
	OTID     TransactionID
	InvokeID int8
	Request  SRISMRequest
}

// SRISMEnd is the first and final reply to a Begin in this profile.
type SRISMEnd struct {
	DTID     TransactionID
	InvokeID int8
	Reply    SRISMReply
}

// Public errors describe the failing layer and omit the input bytes.
var (
	ErrTCAP      = errors.New("invalid or unsupported TCAP message")
	ErrDialogue  = errors.New("invalid MAP dialogue")
	ErrComponent = errors.New("invalid MAP component")
	ErrParameter = errors.New("invalid or unsupported MAP parameter")
)

const (
	gatewayV3          = gsmmap.ShortMsgGatewayContextV3
	sriSM              = gsmmap.OpCodeSendRoutingInfoForSM
	unknownSubscriber  = gsmmap.ErrorCodeUnknownSubscriber
	absentSubscriberSM = gsmmap.ErrorCodeAbsentSubscriberSM
)

// Marshal returns an owned encoding of the Begin with an AARQ.
func (b SRISMBegin) Marshal() ([]byte, error) {
	param, err := marshalRequest(b.Request)
	if err != nil {
		return nil, err
	}
	return marshalBegin(GatewayV3SRISM, b.OTID, b.InvokeID, param)
}

// ParseSRISMBegin decodes a single Gateway v3 request without borrowing the input.
func ParseSRISMBegin(data []byte) (SRISMBegin, error) {
	env, err := ParseEnvelope(data)
	if err != nil {
		return SRISMBegin{}, err
	}
	return env.SRISMBegin()
}

// SRISMBegin validates a Begin using the Gateway v3 SRI-SM schema.
func (b Envelope) SRISMBegin() (SRISMBegin, error) {
	return b.srismBegin(nil)
}

func (b Envelope) srismBegin(diag *Diagnostics) (SRISMBegin, error) {
	if b.kind != Begin {
		return SRISMBegin{}, ErrTCAP
	}
	if b.dialogue == nil || b.dialogue.Request == nil {
		return SRISMBegin{}, ErrDialogue
	}
	d := b.dialogue.Request
	if d.ApplicationContextName != gatewayV3 || !tcap.OffersVersion1(d.ProtocolVersion) || len(d.UserInformation) != 0 {
		return SRISMBegin{}, ErrDialogue
	}
	if len(b.components) != 1 {
		return SRISMBegin{}, ErrComponent
	}
	i := b.components[0].Invoke
	if i == nil || i.LinkedID != nil || i.OpCode != sriSM {
		return SRISMBegin{}, ErrComponent
	}
	request, err := parseRequest(i.Parameter, diag)
	if err != nil {
		return SRISMBegin{}, err
	}
	// Strict TCAP parsing enforces the signed one-octet Invoke ID range.
	return SRISMBegin{OTID: b.otid, InvokeID: int8(i.InvokeID), Request: request}, nil
}
