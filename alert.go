// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Public AlertServiceCentre peer calls and typed inbound decisions.
// SPDX-AI-Date: 2026-12-18

package mapkit

import (
	"context"

	"github.com/skill215/mapkit/codec"
	"github.com/skill215/mapkit/internal/dialogue"
)

// AlertServiceCentre types share the standalone codec's wire model.
type (
	AlertServiceCentreRequest = codec.AlertServiceCentreRequest
	AlertServiceCentreReply   = codec.AlertServiceCentreReply
	AlertServiceCentreResult  = codec.AlertServiceCentreResult
	AlertServiceCentreError   = codec.AlertServiceCentreError
	AlertServiceCentreOutcome = codec.Outcome[AlertServiceCentreReply]
	AlertServiceCentreCall    = Call[AlertServiceCentreReply]
	AlertEvent                = codec.AlertEvent
	MAPErrorCode              = codec.MAPErrorCode
)

// Alert v2 profile, placeholder and SMS-GMSC event values.
const (
	AlertV2               = codec.AlertV2
	DummyMSISDN           = codec.DummyMSISDN
	MSAvailableForMTSMS   = codec.MSAvailableForMTSMS
	MSUnderNewServingNode = codec.MSUnderNewServingNode
)

// StartAlertServiceCentre starts a confirmed alert with explicit Abort control.
func (p *Peer) StartAlertServiceCentre(ctx context.Context, req AlertServiceCentreRequest) (*AlertServiceCentreCall, error) {
	return startCall(p, AlertV2, func(n *Node) (dialogue.CallOf[AlertServiceCentreReply], error) {
		return n.calls.StartAlert(ctx, p.port.Remote(), req, n.cfg.RequestTimeout)
	})
}

// SubmitAlertServiceCentre returns one buffered outcome followed by closure.
func (p *Peer) SubmitAlertServiceCentre(ctx context.Context, req AlertServiceCentreRequest) (<-chan AlertServiceCentreOutcome, error) {
	c, err := p.StartAlertServiceCentre(ctx, req)
	if err != nil {
		return nil, err
	}
	return c.Done(), nil
}

// AlertServiceCentre waits for a confirmed acknowledgement or MAP ReturnError.
// Local and TCAP failures are returned as Go errors.
func (p *Peer) AlertServiceCentre(ctx context.Context, req AlertServiceCentreRequest) (AlertServiceCentreReply, error) {
	done, err := p.SubmitAlertServiceCentre(ctx, req)
	if err != nil {
		return nil, err
	}
	out := <-done
	return out.Reply, out.Err
}

// AlertServiceCentreInbound owns one decision on a confirmed alert.
type AlertServiceCentreInbound struct {
	*inbound
	request AlertServiceCentreRequest
}

// Request returns an owned value.
func (in *AlertServiceCentreInbound) Request() AlertServiceCentreRequest { return in.request }

// Respond acknowledges this invoke with a parameterless ReturnResultLast in End.
func (in *AlertServiceCentreInbound) Respond(ctx context.Context) error {
	return in.send(ctx, dialogue.Response{Kind: codec.End, Alert: AlertServiceCentreResult{}})
}

// ReturnError sends a v2 MAP error in End.
func (in *AlertServiceCentreInbound) ReturnError(ctx context.Context, reason AlertServiceCentreError) error {
	return in.send(ctx, dialogue.Response{Kind: codec.End, Alert: reason})
}

// RespondInContinue sends an acknowledgement or error in Continue and a bare End.
func (in *AlertServiceCentreInbound) RespondInContinue(ctx context.Context, reply AlertServiceCentreReply) error {
	if reply == nil {
		return codec.ErrComponent
	}
	return in.send(ctx, dialogue.Response{Kind: codec.Continue, Alert: reply})
}
