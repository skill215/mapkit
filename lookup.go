// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Direct-only lookup handlers, calls and lab transmit admission.
// SPDX-AI-Date: 2026-12-21

package mapkit

import (
	"context"
	"github.com/skill215/mapkit/codec"
	"github.com/skill215/mapkit/internal/dialogue"
)

const (
	IMSIRetrievalV2SendIMSI = codec.IMSIRetrievalV2SendIMSI
	GatewayV1SRISM          = codec.GatewayV1SRISM
)

type (
	LabMOWithoutIMSIRequest      = codec.LabMOWithoutIMSIRequest
	Phase1LocationInfoWithLMSI   = codec.Phase1LocationInfoWithLMSI
	SendIMSIRequest              = codec.SendIMSIRequest
	SendIMSIResult               = codec.SendIMSIResult
	SendIMSIReply                = codec.SendIMSIReply
	SendIMSIError                = codec.SendIMSIError
	SendIMSIUnknownSubscriber    = codec.SendIMSIUnknownSubscriber
	SendIMSICall                 = Call[SendIMSIReply]
	Phase1SRISMRequest           = codec.Phase1SRISMRequest
	Phase1SRISMResult            = codec.Phase1SRISMResult
	Phase1SRISMReply             = codec.Phase1SRISMReply
	Phase1SRISMError             = codec.Phase1SRISMError
	Phase1SRISMUnknownSubscriber = codec.Phase1SRISMUnknownSubscriber
	Phase1SRISMCall              = Call[Phase1SRISMReply]
)

// StartLabMOWithoutIMSI explicitly selects the lab-only omission profile.
// Both MORelayV3 and the local lab grant are required. It shares ordinary
// MO response handling, transaction ownership and exact UDT checks.
func (p *Peer) StartLabMOWithoutIMSI(ctx context.Context, req LabMOWithoutIMSIRequest) (*ForwardSMCall, error) {
	return startCall(p, MORelayV3, func(n *Node) (dialogue.CallOf[ForwardSMReply], error) {
		if p.admission == nil || !p.admission.interop.AllowLabMOWithoutIMSI {
			if p.admission != nil {
				increment(&p.admission.procedure)
			}
			return dialogue.CallOf[ForwardSMReply]{}, ErrConfig
		}
		return n.calls.StartLabMO(ctx, p.port.Remote(), req, n.cfg.RequestTimeout)
	})
}

// Keep Continue and RespondInContinue off direct-only public handles.
type directHandle struct{ in *inbound }

func (h directHandle) state() *inbound       { return h.in }
func (h directHandle) Info() InboundInfo     { return h.in.Info() }
func (h directHandle) Done() <-chan struct{} { return h.in.Done() }
func (h directHandle) Err() error            { return h.in.Err() }
func (h directHandle) Ignore() error         { return h.in.Ignore() }

// StartSendIMSI begins an independent lookup. Wait for Done directly.
func (p *Peer) StartSendIMSI(ctx context.Context, req SendIMSIRequest) (*SendIMSICall, error) {
	return startCall(p, IMSIRetrievalV2SendIMSI, func(n *Node) (dialogue.CallOf[SendIMSIReply], error) {
		return n.calls.StartSendIMSI(ctx, p.port.Remote(), req, n.cfg.RequestTimeout)
	})
}

// SendIMSIInbound admits a single direct reply or Ignore.
type SendIMSIInbound struct {
	directHandle
	request SendIMSIRequest
}

// Request returns a copy of the received argument.
func (h *SendIMSIInbound) Request() SendIMSIRequest { return h.request }

// Respond returns a successful result in End.
func (h *SendIMSIInbound) Respond(ctx context.Context, r SendIMSIResult) error {
	return h.in.send(ctx, dialogue.Response{Kind: codec.End, SendIMSI: r})
}

// ReturnError sends a typed MAP error in End.
func (h *SendIMSIInbound) ReturnError(ctx context.Context, r SendIMSIError) error {
	if r == nil {
		return codec.ErrComponent
	}
	return h.in.send(ctx, dialogue.Response{Kind: codec.End, SendIMSI: r})
}

// StartPhase1SRISM begins an independent lookup. Wait for Done directly.
func (p *Peer) StartPhase1SRISM(ctx context.Context, req Phase1SRISMRequest) (*Phase1SRISMCall, error) {
	return startCall(p, GatewayV1SRISM, func(n *Node) (dialogue.CallOf[Phase1SRISMReply], error) {
		return n.calls.StartPhase1SRISM(ctx, p.port.Remote(), req, n.cfg.RequestTimeout)
	})
}

// Phase1SRISMInbound admits a single direct reply or Ignore.
type Phase1SRISMInbound struct {
	directHandle
	request Phase1SRISMRequest
}

// Request returns a copy of the received argument.
func (h *Phase1SRISMInbound) Request() Phase1SRISMRequest { return h.request }

// Respond returns a successful result in End.
func (h *Phase1SRISMInbound) Respond(ctx context.Context, r Phase1SRISMResult) error {
	return h.in.send(ctx, dialogue.Response{Kind: codec.End, Phase1SRISM: r})
}

// ReturnError sends a typed MAP error in End.
func (h *Phase1SRISMInbound) ReturnError(ctx context.Context, r Phase1SRISMError) error {
	if r == nil {
		return codec.ErrComponent
	}
	return h.in.send(ctx, dialogue.Response{Kind: codec.End, Phase1SRISM: r})
}
