// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Public delivery report types, calls, capability checks and inbound actions.
// SPDX-AI-Date: 2026-12-18

package mapkit

import (
	"context"

	"github.com/skill215/mapkit/codec"
	"github.com/skill215/mapkit/internal/dialogue"
)

// Report types use the standalone codec's delivery and address values.
type (
	ReportSMDeliveryStatusRequest     = codec.ReportSMDeliveryStatusRequest
	ReportSMDeliveryStatusReply       = codec.ReportSMDeliveryStatusReply
	ReportSMDeliveryStatusResult      = codec.ReportSMDeliveryStatusResult
	ReportSMDeliveryStatusResultParam = codec.ReportSMDeliveryStatusResultParam
	ReportSMDeliveryStatusError       = codec.ReportSMDeliveryStatusError
	ReportSMDeliveryStatusErrorParam  = codec.ReportSMDeliveryStatusErrorParam
	ReportSMDeliveryStatusOutcome     = codec.Outcome[ReportSMDeliveryStatusReply]
	ReportSMDeliveryStatusCall        = Call[ReportSMDeliveryStatusReply]
	SMDeliveryStatus                  = codec.SMDeliveryStatus
	SMServingNodeAddress              = codec.SMServingNodeAddress
	SMServingNodeList                 = codec.SMServingNodeList
)

// Gateway report profile and additional report error codes.
const (
	GatewayV3ReportSMDeliveryStatus = codec.GatewayV3ReportSMDeliveryStatus
	UnknownSubscriberCode           = codec.UnknownSubscriberCode
	MessageWaitingListFull          = codec.MessageWaitingListFull
)

// NewSMServingNodeList copies one to five Release 19 node addresses.
func NewSMServingNodeList(nodes ...SMServingNodeAddress) (SMServingNodeList, error) {
	return codec.NewSMServingNodeList(nodes...)
}

// StartReportSMDeliveryStatus starts a confirmed report with explicit Abort control.
func (p *Peer) StartReportSMDeliveryStatus(ctx context.Context, req ReportSMDeliveryStatusRequest) (*ReportSMDeliveryStatusCall, error) {
	return startCall(p, GatewayV3ReportSMDeliveryStatus, func(n *Node) (dialogue.CallOf[ReportSMDeliveryStatusReply], error) {
		if req.FailedSMServingNodes.Present() && !p.capabilities.SMServingNodeLists {
			return dialogue.CallOf[ReportSMDeliveryStatusReply]{}, ErrParameter
		}
		return n.calls.StartReport(ctx, p.port.Remote(), req, n.cfg.RequestTimeout)
	})
}

// SubmitReportSMDeliveryStatus returns one buffered outcome followed by closure.
func (p *Peer) SubmitReportSMDeliveryStatus(ctx context.Context, req ReportSMDeliveryStatusRequest) (<-chan ReportSMDeliveryStatusOutcome, error) {
	c, err := p.StartReportSMDeliveryStatus(ctx, req)
	if err != nil {
		return nil, err
	}
	return c.Done(), nil
}

// ReportSMDeliveryStatus waits for a successful report acknowledgement or MAP ReturnError.
// Local and TCAP failures are returned as Go errors.
func (p *Peer) ReportSMDeliveryStatus(ctx context.Context, req ReportSMDeliveryStatusRequest) (ReportSMDeliveryStatusReply, error) {
	done, err := p.SubmitReportSMDeliveryStatus(ctx, req)
	if err != nil {
		return nil, err
	}
	out := <-done
	return out.Reply, out.Err
}

// ReportSMDeliveryStatusInbound owns one decision on a confirmed report.
type ReportSMDeliveryStatusInbound struct {
	*inbound
	request ReportSMDeliveryStatusRequest
}

// Request returns an owned value.
func (in *ReportSMDeliveryStatusInbound) Request() ReportSMDeliveryStatusRequest { return in.request }

// Respond sends a successful report result in End.
func (in *ReportSMDeliveryStatusInbound) Respond(ctx context.Context, result ReportSMDeliveryStatusResult) error {
	return in.send(ctx, dialogue.Response{Kind: codec.End, Report: result})
}

// ReturnError sends a report-specific MAP error in End.
func (in *ReportSMDeliveryStatusInbound) ReturnError(ctx context.Context, reason ReportSMDeliveryStatusError) error {
	return in.send(ctx, dialogue.Response{Kind: codec.End, Report: reason})
}

// RespondInContinue sends an acknowledgement or error in Continue and a bare End.
func (in *ReportSMDeliveryStatusInbound) RespondInContinue(ctx context.Context, reply ReportSMDeliveryStatusReply) error {
	if reply == nil {
		return codec.ErrComponent
	}
	return in.send(ctx, dialogue.Response{Kind: codec.Continue, Report: reply})
}
