// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Bounded inbound queue, original request identity and direct and continued MAP response handles.
// SPDX-AI-Date: 2026-12-21

package mapkit

import (
	"container/list"
	"context"
	"sync"
	"time"

	"github.com/skill215/mapkit/codec"
	"github.com/skill215/mapkit/internal/dialogue"
)

// InboundInfo describes an admitted invoke. The transaction ID contains
// raw octets. A peer label is local metadata for this link generation.
type InboundInfo struct {
	LocalID       string
	PeerID        string
	Generation    uint64
	TransactionID codec.TransactionID
	InvokeID      int8
	Deadline      time.Time
}

// Inbound carries a single decision right. Inspect its concrete type for
// the request and the permitted replies. Done closes on any final decision,
// deadline or disconnect. An intentional Ignore sends no TCAP message.
type Inbound interface {
	Info() InboundInfo
	Done() <-chan struct{}
	Err() error
	Ignore() error
	state() *inbound
}

// SRISMInbound is a locally terminated Gateway v3 invoke. Copies share
// one decision right and the same private reply envelope.
type SRISMInbound struct {
	*inbound
	request SRISMRequest
}

// Request returns an owned copy. Its fields do not control correlation.
func (in *SRISMInbound) Request() SRISMRequest { return in.request }

// Continue confirms the dialogue once, without deciding the invoke.
// Respond or ReturnError can complete it later within the original deadline.
func (in *inbound) Continue(ctx context.Context) error {
	return in.send(ctx, dialogue.Response{Kind: codec.Continue})
}

// RespondInContinue sends the terminal result or MAP error in Continue,
// then immediately submits an empty End. A write failure consumes the
// handle even when the peer may already have received the reply.
func (in *SRISMInbound) RespondInContinue(ctx context.Context, reply SRISMReply) error {
	if reply == nil {
		return codec.ErrComponent
	}
	return in.send(ctx, dialogue.Response{Kind: codec.Continue, SRISM: reply})
}

// Respond sends a ReturnResultLast in End, accepting if necessary.
func (in *SRISMInbound) Respond(ctx context.Context, result SRISMResult) error {
	return in.send(ctx, dialogue.Response{Kind: codec.End, SRISM: result})
}

// ReturnError sends a permitted MAP ReturnError in End, accepting if necessary.
func (in *SRISMInbound) ReturnError(ctx context.Context, reason SRISMError) error {
	if reason == nil {
		return codec.ErrComponent
	}
	return in.send(ctx, dialogue.Response{Kind: codec.End, SRISM: reason})
}

type requestKey struct {
	peer *Peer
	tid  codec.TransactionID
}

type inbound struct {
	key         requestKey
	info        InboundInfo
	profile     codec.Procedure
	constraints dialogue.Constraints
	queued      *list.Element
	timer       *time.Timer
	life        context.Context
	end         context.CancelFunc
	writes      sync.Mutex
	localID     codec.TransactionID
	accepted    bool
	finished    bool
	sendFailed  bool // Distinguish failed local submission from peer retirement.
	err         error
}

func (in *inbound) state() *inbound       { return in }
func (in *inbound) Info() InboundInfo     { return in.info }
func (in *inbound) Done() <-chan struct{} { return in.life.Done() }

// Err reports local failure or an incoming Abort after Done closes.
// Sending an error or Abort successfully leaves Err nil.
func (in *inbound) Err() error {
	n := in.key.peer.node
	n.mu.Lock()
	defer n.mu.Unlock()
	return in.err
}

func (n *Node) admitLocked(p *Peer, tid codec.TransactionID, id int8, request any) {
	key := requestKey{p, tid}
	if n.active[key] != nil {
		p.duplicateLocked()
		return
	}
	if len(n.active) >= n.cfg.MaxInbound || (p.admission != nil && p.admission.inbound >= p.admission.maxInbound) {
		if p.admission != nil {
			increment(&p.admission.capacity)
		}
		n.dropLocked(&p.discards.InboundCapacity)
		return
	}
	life, end := context.WithCancel(context.Background())
	in := &inbound{key: key, life: life, end: end, info: InboundInfo{
		LocalID: n.cfg.ID, PeerID: p.ID(), Generation: p.port.Remote().Generation,
		TransactionID: tid, InvokeID: id, Deadline: time.Now().Add(n.cfg.InboundTimeout),
	}}
	var handle Inbound
	switch r := request.(type) {
	case SendIMSIRequest:
		in.profile = codec.IMSIRetrievalV2SendIMSI
		handle = &SendIMSIInbound{directHandle{in}, r}
	case Phase1SRISMRequest:
		in.profile = codec.GatewayV1SRISM
		handle = &Phase1SRISMInbound{directHandle{in}, r}
	case ReadyForSMRequest:
		in.profile = codec.MWDManagementV3
		handle = &ReadyForSMInbound{in, r}
	case ReportSMDeliveryStatusRequest:
		in.profile = codec.GatewayV3ReportSMDeliveryStatus
		in.constraints.FailedSMServingNodes = r.FailedSMServingNodes.Present()
		handle = &ReportSMDeliveryStatusInbound{in, r}
	case AlertServiceCentreRequest:
		in.profile = codec.AlertV2
		handle = &AlertServiceCentreInbound{in, r}
	case SRISMRequest:
		in.profile = codec.GatewayV3SRISM
		in.constraints.SMSFSupport = r.SMSFSupport
		handle = &SRISMInbound{in, r}
	case MTForwardSMRequest:
		in.profile = codec.MTRelayV3
		in.constraints.MaximumRetransmissionTime = r.MaximumRetransmissionTime
		handle = &MTForwardSMInbound{in, r}
	case MOForwardSMRequest:
		in.profile = codec.MORelayV3
		handle = &MOForwardSMInbound{in, r}
	default:
		end()
		n.dropLocked(&p.discards.Other)
		return
	}
	if p.admission != nil {
		p.admission.inbound++
	}
	n.active[key] = in
	in.queued = n.queue.PushBack(handle)
	in.timer = time.AfterFunc(time.Until(in.info.Deadline), func() {
		n.mu.Lock()
		defer n.mu.Unlock()
		if !in.finished {
			in.finishLocked(ErrTimeout)
		}
	})
	n.wakeLocked()
}

func (n *Node) wakeLocked() {
	if n.queue.Len() > 0 {
		select {
		case n.ready <- struct{}{}:
		default:
		}
	}
}

// Receive takes one request from any connected peer. The context bounds
// waiting only. Once received, an invoke retains its own deadline.
func (n *Node) Receive(ctx context.Context) (Inbound, error) {
	for {
		n.mu.Lock()
		if err := ctx.Err(); err != nil {
			// Pass a consumed wakeup to the next waiter if cancellation won.
			n.wakeLocked()
			n.mu.Unlock()
			return nil, err
		}
		if n.stopped() {
			n.mu.Unlock()
			return nil, ErrClosed
		}
		if first := n.queue.Front(); first != nil {
			handle := n.queue.Remove(first).(Inbound)
			in := handle.state()
			in.queued = nil
			n.wakeLocked()
			err := in.availableLocked()
			n.mu.Unlock()
			if err != nil {
				continue
			}
			return handle, nil
		}
		n.mu.Unlock()
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-n.closed:
			return nil, ErrClosed
		case <-n.ready:
		}
	}
}

// availableLocked enforces the deadline even if the timer is waiting
// for the lock. Old handles cannot commit against a reused identity.
func (in *inbound) availableLocked() error {
	if in.finished {
		if in.err != nil {
			return in.err
		}
		return ErrDecided
	}
	if in.key.peer.node.stopped() {
		in.finishLocked(ErrTransport)
		return ErrTransport
	}
	if !time.Now().Before(in.info.Deadline) {
		in.finishLocked(ErrTimeout)
		return ErrTimeout
	}
	return nil
}

func (in *inbound) finishLocked(err error) {
	n := in.key.peer.node
	in.finished = true
	in.err = err
	delete(n.active, in.key)
	if limit := in.key.peer.admission; limit != nil {
		limit.inbound--
	}
	if in.accepted {
		delete(n.accepted, in.localID)
	}
	if in.queued != nil {
		n.queue.Remove(in.queued)
		in.queued = nil
	}
	in.timer.Stop()
	in.end()
}

// Ignore consumes the decision right without sending a response.
func (in *inbound) Ignore() error {
	n := in.key.peer.node
	n.mu.Lock()
	defer n.mu.Unlock()
	if err := in.availableLocked(); err != nil {
		return err
	}
	in.finishLocked(nil)
	return nil
}

func (in *inbound) prepare(r dialogue.Response) (dialogue.Response, error) {
	n := in.key.peer.node
	n.mu.Lock()
	defer n.mu.Unlock()
	if err := in.availableLocked(); err != nil {
		return dialogue.Response{}, err
	}
	r.Profile = in.profile
	if r.SRISM != nil {
		if err := (codec.SRISMResponse{Reply: r.SRISM}).CheckProfile(in.key.peer.srismProfile); err != nil {
			return dialogue.Response{}, err
		}
	}
	if err := r.Check(in.constraints); err != nil {
		return dialogue.Response{}, err
	}
	r.DTID, r.Accept = in.key.tid, !in.accepted && in.profile != codec.GatewayV1SRISM
	if r.HasReply() {
		r.InvokeID = in.info.InvokeID
	}
	if r.Kind == codec.Continue {
		if in.accepted && !r.HasReply() && r.Reject == nil {
			return dialogue.Response{}, ErrAlreadyContinued
		}
		// Keep a reserved ID through validation retries. Only a successful
		// write commits the AARE.
		if in.localID == "" {
			id, err := n.calls.AllocateResponderID()
			if err != nil {
				return dialogue.Response{}, err
			}
			in.localID = id
		}
		r.OTID = in.localID
	}
	return r, nil
}

// Serialize writers across handle copies without holding the node lock
// during encoding. Expiry, Ignore and link retirement can still win.
func (in *inbound) send(ctx context.Context, response dialogue.Response) error {
	in.writes.Lock()
	defer in.writes.Unlock()
	if err := ctx.Err(); err != nil {
		return err
	}
	r, err := in.prepare(response)
	if err != nil {
		return err
	}
	wire, err := r.Marshal()
	if err != nil {
		return err
	}
	var end []byte
	if r.Kind == codec.Continue && (r.HasReply() || r.Reject != nil) {
		end, err = (dialogue.Response{Profile: in.profile, Kind: codec.End, DTID: in.key.tid}).Marshal()
		if err != nil {
			return err
		}
	}
	return in.commit(ctx, wire, end, r.Kind == codec.Continue && end == nil)
}

func (in *inbound) commit(ctx context.Context, wire, end []byte, keepOpen bool) error {
	p := in.key.peer
	n := p.node
	n.mu.Lock()
	defer n.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := in.availableLocked(); err != nil {
		return err
	}
	// After commitment attempt both writes in order, even if the
	// application cancels its context between them.
	err := p.sender().Send(wire)
	if err == nil && end != nil {
		err = p.sender().Send(end)
		if err != nil {
			p.transport.Partial++
		}
	}
	if err != nil {
		in.sendFailed = true
		in.finishLocked(ErrTransport)
		return ErrTransport
	}
	if keepOpen {
		in.accepted = true
		n.accepted[in.localID] = in
		return nil
	}
	in.finishLocked(nil)
	return nil
}
