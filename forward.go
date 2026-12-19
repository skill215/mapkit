// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Public MT and MO peer calls, typed response handles and protocol aliases.
// SPDX-AI-Date: 2026-12-18

package mapkit

import (
	"context"

	"github.com/skill215/mapkit/codec"
	"github.com/skill215/mapkit/internal/dialogue"
)

// Relay fields and MAP replies share the standalone codec's types.
type (
	Procedure               = codec.Procedure
	SMRPDA                  = codec.SMRPDA
	SMRPOA                  = codec.SMRPOA
	SMRPUI                  = codec.SMRPUI
	MTForwardSMRequest      = codec.MTForwardSMRequest
	MOForwardSMRequest      = codec.MOForwardSMRequest
	ForwardSMReply          = codec.ForwardSMReply
	ForwardSMResult         = codec.ForwardSMResult
	ForwardSMResultParam    = codec.ForwardSMResultParam
	ForwardSMError          = codec.ForwardSMError
	ForwardSMErrorParameter = codec.ForwardSMErrorParameter
	ForwardSMErrorParam     = codec.ForwardSMErrorParam
	SMDeliveryFailureParam  = codec.SMDeliveryFailureParam
	SystemFailureParam      = codec.SystemFailureParam
	AbsentSubscriberSMParam = codec.AbsentSubscriberSMParam
	ForwardSMErrorCode      = codec.ForwardSMErrorCode
	SMFailureCause          = codec.SMFailureCause
	SMDeliveryOutcome       = codec.SMDeliveryOutcome
	ForwardSMOutcome        = codec.Outcome[ForwardSMReply]
	ForwardSMCall           = Call[ForwardSMReply]
)

// Relay error codes, delivery failure causes and delivery outcomes.
const (
	GatewayV3SRISM = codec.GatewayV3SRISM
	MTRelayV3      = codec.MTRelayV3
	MORelayV3      = codec.MORelayV3

	UnidentifiedSubscriber         = codec.UnidentifiedSubscriber
	AbsentSubscriberSM             = codec.AbsentSubscriberSM
	IllegalSubscriber              = codec.IllegalSubscriber
	IllegalEquipment               = codec.IllegalEquipment
	FacilityNotSupported           = codec.FacilityNotSupported
	SubscriberBusyForMTSMS         = codec.SubscriberBusyForMTSMS
	SMDeliveryFailure              = codec.SMDeliveryFailure
	SystemFailure                  = codec.SystemFailure
	DataMissing                    = codec.DataMissing
	UnexpectedDataValue            = codec.UnexpectedDataValue
	MemoryCapacityExceeded         = codec.MemoryCapacityExceeded
	EquipmentProtocolError         = codec.EquipmentProtocolError
	EquipmentNotSMEquipped         = codec.EquipmentNotSMEquipped
	UnknownServiceCentre           = codec.UnknownServiceCentre
	ServiceCentreCongestion        = codec.ServiceCentreCongestion
	InvalidSMEAddress              = codec.InvalidSMEAddress
	SubscriberNotSCSubscriber      = codec.SubscriberNotSCSubscriber
	DeliveryMemoryCapacityExceeded = codec.DeliveryMemoryCapacityExceeded
	DeliveryAbsentSubscriber       = codec.DeliveryAbsentSubscriber
	DeliverySuccessfulTransfer     = codec.DeliverySuccessfulTransfer
)

// NewSMRPUI copies an opaque result or diagnostic payload.
func NewSMRPUI(raw []byte) (SMRPUI, error) { return codec.NewSMRPUI(raw) }

func (p *Peer) startForward(ctx context.Context, req codec.ForwardSMRequest) (*ForwardSMCall, error) {
	return startCall(p, req.Procedure(), func(n *Node) (dialogue.CallOf[ForwardSMReply], error) {
		return n.calls.StartForward(ctx, p.port.Remote(), req, n.cfg.RequestTimeout)
	})
}

// StartMTForwardSM starts an MT relay v3 invoke with explicit Abort control.
func (p *Peer) StartMTForwardSM(ctx context.Context, req MTForwardSMRequest) (*ForwardSMCall, error) {
	return p.startForward(ctx, req)
}

// SubmitMTForwardSM returns one buffered outcome followed by channel closure.
func (p *Peer) SubmitMTForwardSM(ctx context.Context, req MTForwardSMRequest) (<-chan ForwardSMOutcome, error) {
	c, err := p.StartMTForwardSM(ctx, req)
	if err != nil {
		return nil, err
	}
	return c.Done(), nil
}

// MTForwardSM waits for a typed MAP success or ReturnError.
// Local and TCAP failures are returned as Go errors.
func (p *Peer) MTForwardSM(ctx context.Context, req MTForwardSMRequest) (ForwardSMReply, error) {
	done, err := p.SubmitMTForwardSM(ctx, req)
	if err != nil {
		return nil, err
	}
	out := <-done
	return out.Reply, out.Err
}

// MTForwardSMInbound is the typed handle delivered for an MT invoke.
type MTForwardSMInbound = ForwardSMInbound[MTForwardSMRequest]

// StartMOForwardSM starts an MO relay v3 invoke with explicit Abort control.
func (p *Peer) StartMOForwardSM(ctx context.Context, req MOForwardSMRequest) (*ForwardSMCall, error) {
	return p.startForward(ctx, req)
}

// SubmitMOForwardSM returns one buffered outcome followed by channel closure.
func (p *Peer) SubmitMOForwardSM(ctx context.Context, req MOForwardSMRequest) (<-chan ForwardSMOutcome, error) {
	c, err := p.StartMOForwardSM(ctx, req)
	if err != nil {
		return nil, err
	}
	return c.Done(), nil
}

// MOForwardSM waits for a typed MAP success or ReturnError.
// Local and TCAP failures are returned as Go errors.
func (p *Peer) MOForwardSM(ctx context.Context, req MOForwardSMRequest) (ForwardSMReply, error) {
	done, err := p.SubmitMOForwardSM(ctx, req)
	if err != nil {
		return nil, err
	}
	out := <-done
	return out.Reply, out.Err
}

// MOForwardSMInbound is the typed handle delivered for an MO invoke.
type MOForwardSMInbound = ForwardSMInbound[MOForwardSMRequest]

// ForwardSMInbound carries one shared decision right for a relay request.
type ForwardSMInbound[R codec.ForwardSMRequest] struct {
	*inbound
	request R
}

// Request returns an owned value with immutable TPDU bytes.
func (in *ForwardSMInbound[R]) Request() R { return in.request }

// Respond sends a successful ReturnResultLast in End.
func (in *ForwardSMInbound[R]) Respond(ctx context.Context, result ForwardSMResult) error {
	return in.send(ctx, dialogue.Response{Kind: codec.End, Forward: result})
}

// ReturnError checks the operation's error set before committing.
func (in *ForwardSMInbound[R]) ReturnError(ctx context.Context, reason ForwardSMError) error {
	return in.send(ctx, dialogue.Response{Kind: codec.End, Forward: reason})
}

// RespondInContinue sends a result or error in Continue and a bare End.
func (in *ForwardSMInbound[R]) RespondInContinue(ctx context.Context, reply ForwardSMReply) error {
	if reply == nil {
		return codec.ErrComponent
	}
	return in.send(ctx, dialogue.Response{Kind: codec.Continue, Forward: reply})
}
