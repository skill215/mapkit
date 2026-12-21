// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: TCAP classification, transaction-bound response decoding and generation-scoped admission.
// SPDX-AI-Date: 2026-12-21

package mapkit

import (
	"github.com/skill215/mapkit/codec"
	"github.com/skill215/mapkit/internal/dialogue"
	"github.com/skill215/mapkit/internal/link"
)

// A backward message can omit the context and operation. Resolve the
// outbound profile by exact peer generation and TID before decoding.
// An accepted inbound transaction permits a bare End or a non-refusal Abort.
func (p *Peer) resolveBackward(from link.Peer, env codec.Envelope) (dialogue.Profile, bool) {
	n := p.node
	n.mu.Lock()
	defer n.mu.Unlock()
	if n.stopped() || n.peers[p.ID()] != p {
		return 0, false
	}
	if from != p.port.Remote() {
		n.dropLocked(&p.ingress.RouteMismatch)
		return 0, false
	}
	if in := n.accepted[env.DTID()]; in != nil {
		if in.key.peer != p {
			p.wrongOwnerLocked()
		} else if env.Kind() == codec.Abort {
			// Only the original procedures can accept a Continue.
			return 0, true
		} else if !env.IsEmptyEnd() {
			n.dropLocked(&p.discards.Other)
		} else if in.availableLocked() == nil {
			in.finishLocked(ErrMissingReply)
		}
		return 0, false
	}
	return n.calls.Resolve(from, env.DTID())
}

// Accepted inbound dialogues belong to the Node. The outbound table
// checks ownership under its own lock, including expiry races.
func (p *Peer) wrongOwnerLocked() {
	if p.admission != nil {
		increment(&p.admission.owner)
	}
	p.node.dropLocked(&p.discards.Other)
}

func (p *Peer) duplicateLocked() {
	if p.admission != nil {
		increment(&p.admission.duplicate)
	}
	p.node.dropLocked(&p.discards.DuplicateBegin)
}

// Decode outside the node lock. Recheck the link generation at admission
// because retirement may have raced decoding.
func (p *Peer) deliver(msg link.Message) {
	env, err := codec.ParseEnvelope(msg.Data)
	parseFailed := err != nil
	lookups := p.admission != nil && p.admission.interop.Receive != (LookupAccess{})
	var request any
	var procedure codec.Procedure
	var id int8
	var r dialogue.Response
	var abort codec.AbortMessage
	if err == nil {
		switch env.Kind() {
		case codec.Abort:
			// A receive grant cannot select a decoder for an outbound call.
			// Preserve the original decode order on all other peers.
			if p.admission.permits(codec.IMSIRetrievalV2SendIMSI, true) {
				profile, ok := p.resolveBackward(msg.From, env)
				if !ok {
					return
				}
				if profile == codec.IMSIRetrievalV2SendIMSI {
					abort, err = env.SendIMSIAbort()
					break
				}
			}
			abort, err = env.Abort()
		case codec.Begin:
			if lookups {
				procedure, err = env.ProcedureWithLookups()
			} else {
				procedure, err = env.Procedure()
			}
			if err == nil {
				switch procedure {
				case codec.IMSIRetrievalV2SendIMSI:
					var b codec.SendIMSIBegin
					b, err = env.SendIMSIBegin()
					request, id = b.Request, b.InvokeID
				case codec.GatewayV1SRISM:
					var b codec.Phase1SRISMBegin
					b, err = env.Phase1SRISMBegin()
					request, id = b.Request, b.InvokeID
				case codec.MWDManagementV3:
					var b codec.ReadyForSMBegin
					b, err = env.ReadyForSMBegin()
					request, id = b.Request, b.InvokeID
				case codec.GatewayV3ReportSMDeliveryStatus:
					var b codec.ReportSMDeliveryStatusBegin
					b, err = env.ReportSMDeliveryStatusBegin()
					if err == nil && b.Request.FailedSMServingNodes.Present() && !p.capabilities.SMServingNodeLists {
						err = codec.ErrParameter
					}
					request, id = b.Request, b.InvokeID
				case codec.AlertV2:
					var b codec.AlertServiceCentreBegin
					b, err = env.AlertServiceCentreBegin()
					request, id = b.Request, b.InvokeID
				case codec.GatewayV3SRISM:
					var b codec.SRISMBegin
					b, err = env.SRISMBegin()
					request, id = b.Request, b.InvokeID
				case codec.MTRelayV3, codec.MORelayV3:
					var b codec.ForwardSMBegin
					b, err = env.ForwardSMBegin()
					request, id = b.Request, b.InvokeID
				default:
					err = codec.ErrDialogue
				}
			}
		case codec.Continue, codec.End:
			profile, ok := p.resolveBackward(msg.From, env)
			if !ok {
				return
			}
			switch profile {
			case codec.IMSIRetrievalV2SendIMSI:
				var v codec.SendIMSIEnd
				v, err = env.SendIMSIEnd()
				r = dialogue.FromSendIMSI(v)
			case codec.GatewayV1SRISM:
				var v codec.Phase1SRISMEnd
				v, err = env.Phase1SRISMEnd()
				r = dialogue.FromPhase1SRISM(v)
			case codec.MWDManagementV3:
				var v codec.ReadyForSMResponse
				v, err = env.ReadyForSMResponse()
				r = dialogue.FromReady(v)
			case codec.GatewayV3ReportSMDeliveryStatus:
				var v codec.ReportSMDeliveryStatusResponse
				v, err = env.ReportSMDeliveryStatusResponse()
				r = dialogue.FromReport(v)
			case codec.AlertV2:
				var v codec.AlertServiceCentreResponse
				v, err = env.AlertServiceCentreResponse()
				r = dialogue.FromAlert(v)
			case dialogue.GatewayV3SRISM:
				var v codec.SRISMResponse
				v, err = env.SRISMResponseWithProfile(p.srismProfile)
				r = dialogue.FromSRISM(v)
			case codec.MTRelayV3, codec.MORelayV3:
				var v codec.ForwardSMResponse
				v, err = env.ForwardSMResponse(profile)
				r = dialogue.FromForward(v)
			default:
				err = codec.ErrDialogue
			}
		default:
			err = codec.ErrTCAP
		}
	}
	var inspection codec.EnvelopeInspection
	if err != nil && !parseFailed {
		if lookups {
			inspection = env.InspectWithLookups()
		} else {
			inspection = env.Inspect()
		}
	}
	n := p.node
	n.mu.Lock()
	defer n.mu.Unlock()
	if n.stopped() || n.peers[p.ID()] != p {
		return
	}
	if msg.From != p.port.Remote() {
		n.dropLocked(&p.ingress.RouteMismatch)
		return
	}
	if err != nil {
		p.dropDecodeLocked(parseFailed, inspection)
		return
	}
	switch env.Kind() {
	case codec.Begin:
		if !p.admission.permits(procedure, false) {
			if p.admission != nil {
				increment(&p.admission.procedure)
			}
			n.dropLocked(&p.discards.Other)
			return
		}
		if n.calls.HasRemote(msg.From, env.OTID()) {
			p.duplicateLocked()
			return
		}
		n.admitLocked(p, env.OTID(), id, request)
		return
	case codec.Abort:
		if in := n.accepted[abort.DTID]; in != nil {
			_, refused := abort.Cause.(DialogueRefusal)
			if in.key.peer != p {
				p.wrongOwnerLocked()
				return
			}
			if refused {
				n.dropLocked(&p.discards.Other)
				return
			}
			if in.availableLocked() == nil {
				in.finishLocked(abort.Cause)
			}
			return
		}
		err = n.calls.ReceiveAbort(msg.From, abort)
	case codec.Continue, codec.End:
		if r.Kind == codec.Continue && n.active[requestKey{p, r.OTID}] != nil {
			if p.admission != nil {
				increment(&p.admission.duplicate)
			}
			n.dropLocked(&p.discards.Other)
			return
		}
		err = n.calls.Apply(msg.From, r)
	}
	// Peer failures are delivered outcomes. The table counts unmatched
	// identities and resolves races with local cancellation or expiry.
	if err == codec.ErrDialogue || err == codec.ErrComponent || err == codec.ErrTCAP || err == codec.ErrParameter {
		n.dropLocked(&p.discards.Other)
	}
}
