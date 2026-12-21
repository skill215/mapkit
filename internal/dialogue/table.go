// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Outbound dialogue ownership, procedure binding and one-shot MAP completion.
// SPDX-AI-Date: 2026-12-21

// Package dialogue owns TCAP transaction lifetimes for one local endpoint.
package dialogue

import (
	"context"
	"encoding/binary"
	"errors"
	"math"
	"sync"
	"time"

	"github.com/skill215/mapkit/codec"
	"github.com/skill215/mapkit/internal/link"
)

var (
	ErrAborted      = errors.New("mapkit: call aborted locally")
	ErrInvalid      = errors.New("invalid dialogue settings")
	ErrCapacity     = errors.New("dialogue limit reached")
	ErrExhausted    = errors.New("transaction ID space exhausted")
	ErrUnmatched    = errors.New("no matching transaction or invoke")
	ErrTimeout      = errors.New("dialogue deadline expired")
	ErrTransport    = errors.New("link failed")
	ErrMissingReply = errors.New("dialogue ended without an invoke reply")
)

// Call holds the outbound wire message and a single buffered completion.
// Done receives one outcome and closes even if the caller stops reading.
type Call = CallOf[codec.SRISMReply]
type CallOf[R any] struct {
	OTID     codec.TransactionID
	InvokeID int8
	Profile  Profile
	Begin    []byte
	Done     <-chan codec.Outcome[R]
	Accepted <-chan struct{}
}

// Outcome contains either a MAP reply (including a MAP error) or a TCAP or local failure.
type Outcome = codec.Outcome[codec.SRISMReply]

type completion struct {
	sendIMSI    codec.SendIMSIReply
	phase1SRISM codec.Phase1SRISMReply
	srism       codec.SRISMReply
	forward     codec.ForwardSMReply
	alert       codec.AlertServiceCentreReply
	report      codec.ReportSMDeliveryStatusReply
	ready       codec.ReadyForSMReply
	Err         error
}

type invoke struct {
	constraints Constraints
	id          int8
	ctx         context.Context
	stopCancel  func() bool
	publish     func(completion)
	accepted    chan struct{}
}

// Profile identifies both the MAP operation and the application context.
// It remains bound after completion in Continue until the transaction closes.
type Profile = codec.Procedure

const GatewayV3SRISM = codec.GatewayV3SRISM

type transaction struct {
	profile  Profile
	peer     link.Peer
	remote   codec.TransactionID // Empty until acceptance in Continue.
	deadline time.Time
	timer    *time.Timer
	call     *invoke // Nil after publishing a component in Continue.
}

type remoteKey struct {
	peer link.Peer
	id   codec.TransactionID
}

// PeerUsage separates pending invokes from open dialogues and records
// lookup failures for known, live transactions on this receiving peer.
type PeerUsage struct {
	Dialogues, Pending int
	Owner, Duplicate   uint64
}

// PeerQuota survives removal from the live table for retired snapshots.
type PeerQuota struct {
	mu    *sync.Mutex
	limit int
	usage PeerUsage
}

func (q *PeerQuota) Usage() PeerUsage {
	q.mu.Lock()
	defer q.mu.Unlock()
	return q.usage
}

type Table struct {
	quotas    map[link.Peer]*PeerQuota
	mu        sync.Mutex
	limit     int
	last      uint32
	active    map[codec.TransactionID]*transaction
	remote    map[remoteKey]codec.TransactionID
	pending   int
	unmatched uint64
}

func New(limit int) (*Table, error) {
	if limit < 1 {
		return nil, ErrInvalid
	}
	return &Table{
		limit: limit, active: make(map[codec.TransactionID]*transaction),
		remote: make(map[remoteKey]codec.TransactionID),
	}, nil
}

// LimitPeer is called once before publishing a new generation. Like the
// Node limit, the quota is held through the final End, even after Done.
func (t *Table) LimitPeer(peer link.Peer, limit int) *PeerQuota {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.quotas == nil {
		t.quotas = make(map[link.Peer]*PeerQuota)
	}
	q := &PeerQuota{mu: &t.mu, limit: limit}
	t.quotas[peer] = q
	return q
}

// Both initiators and responders draw from one non-wrapping local TID space.
// A fresh table needs a fresh link generation.
func (t *Table) nextID() (codec.TransactionID, error) {
	if t.last == math.MaxUint32 {
		return "", ErrExhausted
	}
	return codec.TransactionID(binary.BigEndian.AppendUint32(nil, t.last+1)), nil
}

// AllocateResponderID assigns the local OTID for a first backward Continue.
// The inbound handle owns this ID until it ends or expires.
func (t *Table) AllocateResponderID() (codec.TransactionID, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	id, err := t.nextID()
	if err == nil {
		t.last++
	}
	return id, err
}

// HasRemote prevents a new inbound Begin from reusing a live peer OTID.
func (t *Table) HasRemote(peer link.Peer, id codec.TransactionID) bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	_, ok := t.remote[remoteKey{peer, id}]
	return ok
}

// Start admits one SRI-SM. The link owner admits only current generations
// and must report a failed send or a disconnect.
func (t *Table) Start(ctx context.Context, peer link.Peer, request codec.SRISMRequest, timeout time.Duration) (Call, error) {
	return startTransaction(t, ctx, peer, timeout, GatewayV3SRISM, Constraints{SMSFSupport: request.SMSFSupport}, func(id codec.TransactionID, invokeID int8) ([]byte, error) {
		return (codec.SRISMBegin{OTID: id, InvokeID: invokeID, Request: request}).Marshal()
	}, func(out completion) codec.SRISMReply { return out.srism })
}

// StartReady reserves a single ReadyForSM Invoke under mwdMngtContext-v3.
func (t *Table) StartReady(ctx context.Context, peer link.Peer, request codec.ReadyForSMRequest, timeout time.Duration) (CallOf[codec.ReadyForSMReply], error) {
	return startTransaction(t, ctx, peer, timeout, codec.MWDManagementV3, Constraints{}, func(id codec.TransactionID, invokeID int8) ([]byte, error) {
		return (codec.ReadyForSMBegin{OTID: id, InvokeID: invokeID, Request: request}).Marshal()
	}, func(out completion) codec.ReadyForSMReply { return out.ready })
}

// StartReport binds operation 47 independently of operation 45.
func (t *Table) StartReport(ctx context.Context, peer link.Peer, request codec.ReportSMDeliveryStatusRequest, timeout time.Duration) (CallOf[codec.ReportSMDeliveryStatusReply], error) {
	limits := Constraints{FailedSMServingNodes: request.FailedSMServingNodes.Present()}
	return startTransaction(t, ctx, peer, timeout, codec.GatewayV3ReportSMDeliveryStatus, limits, func(id codec.TransactionID, invokeID int8) ([]byte, error) {
		return (codec.ReportSMDeliveryStatusBegin{OTID: id, InvokeID: invokeID, Request: request}).Marshal()
	}, func(out completion) codec.ReportSMDeliveryStatusReply { return out.report })
}

// StartAlert binds an alert to its v2 context before sending the Begin.
func (t *Table) StartAlert(ctx context.Context, peer link.Peer, request codec.AlertServiceCentreRequest, timeout time.Duration) (CallOf[codec.AlertServiceCentreReply], error) {
	return startTransaction(t, ctx, peer, timeout, codec.AlertV2, Constraints{}, func(id codec.TransactionID, invokeID int8) ([]byte, error) {
		return (codec.AlertServiceCentreBegin{OTID: id, InvokeID: invokeID, Request: request}).Marshal()
	}, func(out completion) codec.AlertServiceCentreReply { return out.alert })
}

// StartForward shares capacity, deadlines and the TID allocator with SRI-SM.
func (t *Table) StartForward(ctx context.Context, peer link.Peer, request codec.ForwardSMRequest, timeout time.Duration) (CallOf[codec.ForwardSMReply], error) {
	var limits Constraints
	switch r := request.(type) {
	case codec.MTForwardSMRequest:
		limits.MaximumRetransmissionTime = r.MaximumRetransmissionTime
	case codec.MOForwardSMRequest:
	default:
		return CallOf[codec.ForwardSMReply]{}, codec.ErrParameter
	}
	return startTransaction(t, ctx, peer, timeout, request.Procedure(), limits, func(id codec.TransactionID, invokeID int8) ([]byte, error) {
		return (codec.ForwardSMBegin{OTID: id, InvokeID: invokeID, Request: request}).Marshal()
	}, func(out completion) codec.ForwardSMReply { return out.forward })
}

func startTransaction[R any](t *Table, ctx context.Context, peer link.Peer, timeout time.Duration, profile Profile, limits Constraints, marshal func(codec.TransactionID, int8) ([]byte, error), reply func(completion) R) (CallOf[R], error) {
	if peer.Node == "" || peer.Generation == 0 || timeout <= 0 {
		return CallOf[R]{}, ErrInvalid
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return CallOf[R]{}, err
	}
	q := t.quotas[peer]
	if len(t.active) >= t.limit || (q != nil && q.usage.Dialogues >= q.limit) {
		return CallOf[R]{}, ErrCapacity
	}
	id, err := t.nextID()
	if err != nil {
		return CallOf[R]{}, err
	}
	const invokeID int8 = 1 // One Invoke per dialogue.
	wire, err := marshal(id, invokeID)
	if err != nil {
		return CallOf[R]{}, err
	}
	t.last++
	done := make(chan codec.Outcome[R], 1)
	call := &invoke{id: invokeID, ctx: ctx, constraints: limits, accepted: make(chan struct{}), publish: func(out completion) {
		done <- codec.Outcome[R]{Reply: reply(out), Err: out.Err}
		close(done)
	}}
	p := &transaction{profile: profile, peer: peer, deadline: time.Now().Add(timeout), call: call}
	t.active[id] = p
	if q != nil {
		q.usage.Dialogues++
		q.usage.Pending++
	}
	t.pending++
	// Continue never extends this deadline, even after the caller leaves.
	p.timer = time.AfterFunc(time.Until(p.deadline), func() {
		t.mu.Lock()
		defer t.mu.Unlock()
		if t.active[id] == p {
			t.close(id, p, completion{Err: ErrTimeout})
		}
	})
	call.stopCancel = context.AfterFunc(ctx, func() { t.failInvoke(peer, id, ctx.Err()) })
	return CallOf[R]{OTID: id, InvokeID: invokeID, Profile: profile, Begin: wire, Done: done, Accepted: call.accepted}, nil
}

// Preserve Unmatched for every failed lookup. An unknown DTID cannot
// establish a wrong owner. Decide this before releasing the table lock.
func (t *Table) unmatchedLocked(from link.Peer, p *transaction, collision bool) {
	if t.unmatched < math.MaxUint64 {
		t.unmatched++
	}
	if q := t.quotas[from]; p != nil && q != nil {
		count := &q.usage.Owner
		if collision {
			count = &q.usage.Duplicate
		}
		if *count < math.MaxUint64 {
			*count++
		}
	}
}

// Resolve selects the decoder for a backward envelope and counts unmatched
// identities once. It does not pin the transaction while decoding. Receive
// must recheck the binding because expiry and cancellation can still win.
func (t *Table) Resolve(from link.Peer, id codec.TransactionID) (Profile, bool) {
	t.mu.Lock()
	defer t.mu.Unlock()
	p := t.active[id]
	if p == nil || p.peer != from {
		t.unmatchedLocked(from, p, false)
		return 0, false
	}
	return p.profile, true
}

// Receive applies a decoded backward message. Verify every identity before
// binding the first peer OTID or changing the invoke's state.
func (t *Table) Receive(from link.Peer, r codec.SRISMResponse) error {
	return t.Apply(from, FromSRISM(r))
}

// Apply performs the shared state transition after profile-specific decoding.
func (t *Table) Apply(from link.Peer, r Response) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	p := t.active[r.DTID]
	out := completion{sendIMSI: r.SendIMSI, phase1SRISM: r.Phase1SRISM, srism: r.SRISM, forward: r.Forward, alert: r.Alert, report: r.Report, ready: r.Ready}
	hasComponent := r.HasReply() || r.Reject != nil
	hasID, id := r.HasReply(), r.InvokeID
	if v := r.Reject; v != nil {
		// There is no reverse invoke or prior result sent in this direction.
		if r.HasReply() || (v.Problem.Class != codec.GeneralProblem && v.Problem.Class != codec.InvokeProblem) {
			return codec.ErrComponent
		}
		hasID, id = v.HasInvokeID, v.InvokeID
		out.Err = *v
	}
	// A NULL Reject applies to this transaction's sole outstanding call.
	// Never invent an ID or use this rule for multiple invokes.
	if p == nil || p.peer != from || p.profile != r.Profile || hasComponent && (p.call == nil || hasID && p.call.id != id) {
		t.unmatchedLocked(from, p, false)
		return ErrUnmatched
	}
	if r.HasReply() {
		if err := r.Check(p.call.constraints); err != nil {
			return err
		}
	}
	if p.profile == codec.IMSIRetrievalV2SendIMSI || p.profile == codec.GatewayV1SRISM {
		// No Continue, accepted state or remote TID in either direct profile.
		if r.Kind != codec.End || r.OTID != "" || r.Accept != (p.profile == codec.IMSIRetrievalV2SendIMSI) {
			return codec.ErrDialogue
		}
	} else if r.Accept != (p.remote == "") {
		return codec.ErrDialogue
	}
	if r.Kind == codec.Continue {
		key := remoteKey{from, r.OTID}
		owner := t.remote[key]
		collision := owner != "" && owner != r.DTID
		if (p.remote != "" && p.remote != r.OTID) || collision {
			t.unmatchedLocked(from, p, collision)
			return ErrUnmatched
		}
		if p.remote != "" && !hasComponent {
			return codec.ErrComponent
		}
		if err := p.expired(); err != nil {
			return t.close(r.DTID, p, completion{Err: err})
		}
		if p.remote == "" {
			close(p.call.accepted)
		}
		p.remote = r.OTID
		t.remote[key] = r.DTID
		if hasComponent {
			t.complete(p, out)
		}
		return nil
	}
	if r.Kind != codec.End {
		return codec.ErrTCAP
	}
	if !hasComponent && p.call != nil {
		return t.close(r.DTID, p, completion{Err: ErrMissingReply})
	}
	return t.close(r.DTID, p, out)
}

// ReceiveAbort closes the transaction even when the invoke was already
// delivered. Refusal cannot renegotiate an accepted application context.
func (t *Table) ReceiveAbort(from link.Peer, m codec.AbortMessage) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	p := t.active[m.DTID]
	if p == nil || p.peer != from {
		t.unmatchedLocked(from, p, false)
		return ErrUnmatched
	}
	if m.Cause == nil {
		return codec.ErrDialogue
	}
	// Phase 1 never negotiated a dialogue. An AARE refusal or a
	// dialogue-layer ABRT cannot end this bare transaction.
	if p.profile == codec.GatewayV1SRISM {
		v, ok := m.Cause.(codec.ProviderAbort)
		if !ok || v.Source != codec.TransactionProvider && v.Source != codec.MissingDialogue {
			return codec.ErrDialogue
		}
	}
	if refusal, refused := m.Cause.(codec.DialogueRefusal); refused {
		if p.remote != "" || !refusal.Matches(p.profile) {
			return codec.ErrDialogue
		}
		// The rejected Gateway AARE carries no operation. Keep the legacy
		// zero value for SRI-SM and recover a report from its transaction.
		if p.profile == codec.GatewayV3ReportSMDeliveryStatus {
			refusal.Procedure = p.profile
			m.Cause = refusal
		}
	}
	return t.close(m.DTID, p, completion{Err: m.Cause})
}

// AbortInvoke owns the race between an explicit local abort and a
// terminal component. The node holds admission through the nonblocking
// write. Until a Continue binds an OTID the abort is purely local.
func (t *Table) AbortInvoke(ctx context.Context, port link.Sender, id codec.TransactionID, reason codec.UserAbort) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	p := t.active[id]
	if p == nil || p.peer != port.Remote() || p.call == nil {
		return ErrUnmatched
	}
	if err := reason.Validate(); err != nil {
		return err
	}
	var wire []byte
	if p.remote != "" {
		var err error
		wire, err = (codec.AbortMessage{DTID: p.remote, Cause: reason}).Marshal()
		if err != nil {
			return err
		}
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := p.expired(); err != nil {
		return t.close(id, p, completion{Err: err})
	}
	// The pre-write check commits the decision. A later context change
	// must not overwrite an Abort that was already submitted.
	if wire != nil && port.Send(wire) != nil {
		t.release(id, p, completion{Err: ErrTransport})
		return ErrTransport
	}
	t.release(id, p, completion{Err: ErrAborted})
	return nil
}

// SendFailed affects only the failed submission.
func (t *Table) SendFailed(peer link.Peer, id codec.TransactionID) {
	t.failInvoke(peer, id, ErrTransport)
}

func (t *Table) failInvoke(peer link.Peer, id codec.TransactionID, reason error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	// A cancellation callback can already be waiting on mu when a reply
	// wins. It has no authority over a dialogue waiting only for End.
	if p := t.active[id]; p != nil && p.peer == peer && p.call != nil {
		t.close(id, p, completion{Err: reason})
	}
}

// Disconnect retires pending and completed invokes on exactly one generation.
func (t *Table) Disconnect(peer link.Peer) {
	t.mu.Lock()
	defer t.mu.Unlock()
	defer delete(t.quotas, peer)
	for id, p := range t.active {
		if p.peer == peer {
			t.close(id, p, completion{Err: ErrTransport})
		}
	}
}

// Enforce absolute deadlines even when the timer is waiting on mu.
func (p *transaction) expired() error {
	now := time.Now()
	if p.call != nil {
		if d, ok := p.call.ctx.Deadline(); ok && d.Before(p.deadline) && !now.Before(d) {
			return context.DeadlineExceeded
		}
	}
	if !now.Before(p.deadline) {
		return ErrTimeout
	}
	if p.call != nil {
		return p.call.ctx.Err()
	}
	return nil
}

// complete drops all references to the caller while retaining the TIDs,
// generation and absolute deadline if we are still waiting for End.
func (t *Table) complete(p *transaction, out completion) {
	c := p.call
	p.call = nil
	t.pending--
	if q := t.quotas[p.peer]; q != nil {
		q.usage.Pending--
	}
	c.stopCancel()
	c.publish(out)
}

func (t *Table) close(id codec.TransactionID, p *transaction, out completion) error {
	if err := p.expired(); err != nil {
		out = completion{Err: err}
	}
	t.release(id, p, out)
	return out.Err
}

func (t *Table) release(id codec.TransactionID, p *transaction, out completion) {
	delete(t.active, id)
	if q := t.quotas[p.peer]; q != nil {
		q.usage.Dialogues--
	}
	if p.remote != "" {
		delete(t.remote, remoteKey{p.peer, p.remote})
	}
	p.timer.Stop()
	if p.call != nil {
		t.complete(p, out)
	}
}

type Stats struct {
	Dialogues, Pending int
	Unmatched          uint64
}

func (t *Table) Stats() Stats {
	t.mu.Lock()
	defer t.mu.Unlock()
	return Stats{Dialogues: len(t.active), Pending: t.pending, Unmatched: t.unmatched}
}
