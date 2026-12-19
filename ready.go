// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Public ReadyForSM calls and typed responder actions.
// SPDX-AI-Date: 2026-12-18

package mapkit

import (
	"context"

	"github.com/skill215/mapkit/codec"
	"github.com/skill215/mapkit/internal/dialogue"
)

// ReadyForSM uses the same field types as the standalone codec.
type (
	ReadyForSMRequest     = codec.ReadyForSMRequest
	ReadyForSMReply       = codec.ReadyForSMReply
	ReadyForSMResult      = codec.ReadyForSMResult
	ReadyForSMResultParam = codec.ReadyForSMResultParam
	ReadyForSMError       = codec.ReadyForSMError
	ReadyForSMErrorParam  = codec.ReadyForSMErrorParam
	ReadyForSMOutcome     = codec.Outcome[ReadyForSMReply]
	ReadyForSMCall        = Call[ReadyForSMReply]
	AlertReason           = codec.AlertReason
)

// MWDManagementV3 identifies ReadyForSM. MSPresent is the zero reason.
const (
	MWDManagementV3 = codec.MWDManagementV3
	MSPresent       = codec.MSPresent
	MemoryAvailable = codec.MemoryAvailable
)

// StartReadyForSM starts a confirmed readiness notification with explicit Abort control.
func (p *Peer) StartReadyForSM(ctx context.Context, req ReadyForSMRequest) (*ReadyForSMCall, error) {
	return startCall(p, MWDManagementV3, func(n *Node) (dialogue.CallOf[ReadyForSMReply], error) {
		return n.calls.StartReady(ctx, p.port.Remote(), req, n.cfg.RequestTimeout)
	})
}

// SubmitReadyForSM returns one buffered outcome followed by closure.
func (p *Peer) SubmitReadyForSM(ctx context.Context, req ReadyForSMRequest) (<-chan ReadyForSMOutcome, error) {
	c, err := p.StartReadyForSM(ctx, req)
	if err != nil {
		return nil, err
	}
	return c.Done(), nil
}

// ReadyForSM waits for a readiness acknowledgement or MAP ReturnError.
// Local and TCAP failures are returned as Go errors.
func (p *Peer) ReadyForSM(ctx context.Context, req ReadyForSMRequest) (ReadyForSMReply, error) {
	done, err := p.SubmitReadyForSM(ctx, req)
	if err != nil {
		return nil, err
	}
	out := <-done
	return out.Reply, out.Err
}

// ReadyForSMInbound owns one decision on a confirmed readiness notification.
type ReadyForSMInbound struct {
	*inbound
	request ReadyForSMRequest
}

// Request returns an owned value.
func (in *ReadyForSMInbound) Request() ReadyForSMRequest { return in.request }

// Respond sends a successful ReadyForSM result in End.
func (in *ReadyForSMInbound) Respond(ctx context.Context, result ReadyForSMResult) error {
	return in.send(ctx, dialogue.Response{Kind: codec.End, Ready: result})
}

// ReturnError sends a ReadyForSM MAP error in End.
func (in *ReadyForSMInbound) ReturnError(ctx context.Context, reason ReadyForSMError) error {
	return in.send(ctx, dialogue.Response{Kind: codec.End, Ready: reason})
}

// RespondInContinue sends an acknowledgement or error in Continue and a bare End.
func (in *ReadyForSMInbound) RespondInContinue(ctx context.Context, reply ReadyForSMReply) error {
	if reply == nil {
		return codec.ErrComponent
	}
	return in.send(ctx, dialogue.Response{Kind: codec.Continue, Ready: reply})
}
