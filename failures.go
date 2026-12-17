// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Application-facing TCAP failure values and typed inbound actions.
// SPDX-AI-Date: 2026-12-16

package mapkit

import (
	"context"

	"github.com/skill215/mapkit/codec"
	"github.com/skill215/mapkit/internal/dialogue"
)

// Remote TCAP failures populate the typed outcome's Err field.
// A MAP ReturnError remains a protocol reply.
type (
	AbortCause      = codec.AbortCause
	UserAbort       = codec.UserAbort
	UserAbortReason = codec.UserAbortReason
	ProviderAbort   = codec.ProviderAbort
	ProviderSource  = codec.ProviderSource
	DialogueRefusal = codec.DialogueRefusal
	ComponentReject = codec.ComponentReject
	Problem         = codec.Problem
	ProblemClass    = codec.ProblemClass
)

const (
	NoUserInformation      = codec.NoUserInformation
	UserSpecificReason     = codec.UserSpecificReason
	UserResourceLimitation = codec.UserResourceLimitation
	ResourceUnavailable    = codec.ResourceUnavailable
	ProcedureCancellation  = codec.ProcedureCancellation

	TransactionProvider = codec.TransactionProvider
	DialogueProvider    = codec.DialogueProvider
	MAPProvider         = codec.MAPProvider
	MissingDialogue     = codec.MissingDialogue

	GeneralProblem      = codec.GeneralProblem
	InvokeProblem       = codec.InvokeProblem
	ReturnResultProblem = codec.ReturnResultProblem
	ReturnErrorProblem  = codec.ReturnErrorProblem
)

// Abort terminates an inbound dialogue. A DialogueRefusal is only valid
// before acceptance. ProviderAbort is available for protocol simulation.
func (in *inbound) Abort(ctx context.Context, cause AbortCause) error {
	in.writes.Lock()
	defer in.writes.Unlock()
	if err := ctx.Err(); err != nil {
		return err
	}
	n := in.key.peer.node
	n.mu.Lock()
	err := in.availableLocked()
	accepted := in.accepted
	n.mu.Unlock()
	if err != nil {
		return err
	}
	if p, ok := cause.(*DialogueRefusal); ok && p != nil {
		cause = *p
	}
	switch v := cause.(type) {
	case DialogueRefusal:
		if accepted {
			return ErrAlreadyContinued
		}
		if v.Procedure != 0 && !v.Matches(in.profile) {
			return codec.ErrDialogue
		}
		if in.profile != codec.GatewayV3SRISM {
			v.Procedure = in.profile
		}
		cause = v
	case ProviderAbort:
		if v.Source == MissingDialogue {
			return codec.ErrDialogue
		}
	case *ProviderAbort:
		if v != nil && v.Source == MissingDialogue {
			return codec.ErrDialogue
		}
	}
	wire, err := (codec.AbortMessage{DTID: in.key.tid, Cause: cause}).Marshal()
	if err != nil {
		return err
	}
	return in.commit(ctx, wire, nil, false)
}

// Reject returns a general or invoke problem in End. The original
// Invoke ID is always available to an admitted handler and is reflected.
func (in *inbound) Reject(ctx context.Context, problem Problem) error {
	return in.reject(ctx, codec.End, problem)
}

// RejectInContinue sends a Reject in Continue followed by empty End.
func (in *inbound) RejectInContinue(ctx context.Context, problem Problem) error {
	return in.reject(ctx, codec.Continue, problem)
}

func (in *inbound) reject(ctx context.Context, kind codec.MessageKind, problem Problem) error {
	if problem.Class != GeneralProblem && problem.Class != InvokeProblem {
		return codec.ErrComponent
	}
	reject := &ComponentReject{Problem: problem, HasInvokeID: true, InvokeID: in.info.InvokeID}
	return in.send(ctx, dialogue.Response{Kind: kind, Reject: reject})
}
