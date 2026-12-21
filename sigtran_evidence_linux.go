// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Immutable association attribution, per-binding status and bounded rejection diagnostics.
// SPDX-AI-Date: 2026-12-21

//go:build linux && mapkit_sctp

package mapkit

import (
	"math"
	"reflect"

	"github.com/skill215/mapkit/sigtran"
)

// BindingDirection describes the original Begin at this Node.
type BindingDirection uint8

const (
	BindingOutbound BindingDirection = iota + 1
	BindingInbound
)

// BindingInfo pins the selected generation and both configured wire paths.
// Instance and Generation are local to this process. Directions of the
// routes are always relative to this Node, including on responses.
type BindingInfo struct {
	ID, LocalService, RemotePeer string
	Instance, Generation         uint64
	Direction                    BindingDirection
	Procedure                    Procedure
	Inbound, Outbound            sigtran.Route
}

// AssociationRejections counts unassigned frames by the first failed
// check. Malformed covers missing protocol data and broken SCCP framing.
// Matching UDTS notices remain separate. All counts saturate.
type AssociationRejections struct {
	Endpoint, Stream, Scope, Label, Party, Malformed uint64
}

// BindingRejections counts denied procedures, live identity mismatches,
// busy remote OTIDs, admission limits and local send refusals. Counters
// saturate and can overlap legacy diagnostics. Unknown DTIDs are excluded.
type BindingRejections struct {
	Procedure, Owner, Duplicate, Capacity, Oversized, Queue uint64
}

// BindingStatus is a value snapshot. The six permission slots use
// Procedure-1 for IDs 1 through 6. Use BindingInterop for lookup rights.
// Queued excludes the frame currently in the writer. Dialogues includes
// outbound waits for End after a completed Invoke. Budgets are TCAP bytes.
type BindingStatus struct {
	ID, LocalService, RemotePeer  string
	Instance, Generation          uint64
	Inbound, Outbound             sigtran.Route
	Originate, Receive            [6]bool
	Eligible                      bool
	InboundBudget, OutboundBudget int

	Queued, Depth                  int
	InboundActive, MaxInbound      int
	Pending, MaxPending, Dialogues int
	Rejections                     BindingRejections
}

// Only association constructors install this sender. Its identity is immutable
// before publication, even if a fast reply wins the race with Start.
type associationSender struct {
	*transportPort
	info BindingInfo
}

func (p *Peer) binding(direction BindingDirection, procedure Procedure) (BindingInfo, bool) {
	if p != nil {
		if port, ok := p.port.(*associationSender); ok {
			info := port.info
			info.Direction, info.Procedure = direction, procedure
			return info, true
		}
	}
	return BindingInfo{}, false
}

// Binding returns the original outbound binding, including after a failed
// handoff or retirement. Other adapters return a zero value and false.
func (c *Call[R]) Binding() (BindingInfo, bool) {
	if c == nil {
		return BindingInfo{}, false
	}
	return c.peer.binding(BindingOutbound, c.info.Procedure)
}

// BindingOf returns the inbound binding and its pinned outbound reply
// path, including after a decision or Close. Other adapters return false.
func BindingOf(in Inbound) (BindingInfo, bool) {
	if in == nil {
		return BindingInfo{}, false
	}
	// A typed nil would panic in the promoted state method.
	if v := reflect.ValueOf(in); v.Kind() == reflect.Pointer && v.IsNil() {
		return BindingInfo{}, false
	}
	state := in.state()
	if state == nil {
		return BindingInfo{}, false
	}
	return state.key.peer.binding(BindingInbound, state.profile)
}

// Rejections returns a snapshot retained on this association after Close.
func (a *Association) Rejections() AssociationRejections {
	l := a.link
	l.node.mu.Lock()
	defer l.node.mu.Unlock()
	return l.rejections
}

func saturatingSum(x, y uint64) uint64 {
	if math.MaxUint64-x < y {
		return math.MaxUint64
	}
	return x + y
}

// BindingInterop returns the configured rights on this specific association,
// including after retirement and alias reuse. An unknown ID returns ErrConfig.
func (a *Association) BindingInterop(id string) (InteropPolicy, error) {
	table := a.link.evidence.routes
	i, ok := table.ids[id]
	if !ok {
		return InteropPolicy{}, ErrConfig
	}
	return table.entries[i].admission.interop, nil
}

// BindingStatus reports provisioning during setup, then live activity
// and finally the retired generation. Unknown IDs return ErrConfig.
func (a *Association) BindingStatus(id string) (BindingStatus, error) {
	l := a.link
	table := l.evidence.routes
	i, ok := table.ids[id]
	if !ok {
		return BindingStatus{}, ErrConfig
	}
	spec := &table.entries[i]
	b := &spec.cfg
	s := BindingStatus{
		ID: b.ID, LocalService: b.LocalService, RemotePeer: b.RemotePeer,
		Inbound: b.Inbound, Outbound: b.Outbound,
		Originate: spec.admission.originate, Receive: spec.admission.receive,
		InboundBudget: spec.inboundBudget, OutboundBudget: spec.outboundBudget,
		Depth: b.Depth, MaxInbound: b.MaxInbound, MaxPending: b.MaxPending,
	}
	l.node.mu.Lock()
	defer l.node.mu.Unlock()
	if len(l.ports) == 0 {
		return s, nil
	}
	port := &l.ports[i]
	p := port.peer
	s.Instance, s.Generation = l.status.Generation, p.transport.Generation
	if l.status.Ready {
		s.Eligible = l.evidence.eligible() && l.ctx.Err() == nil
		s.Queued = len(port.port.out)
	}
	usage := port.quota.Usage()
	limits := p.admission
	s.InboundActive, s.Pending, s.Dialogues = limits.inbound, usage.Pending, usage.Dialogues
	s.Rejections = BindingRejections{
		Procedure: limits.procedure, Capacity: limits.capacity,
		Owner:     saturatingSum(limits.owner, usage.Owner),
		Duplicate: saturatingSum(limits.duplicate, usage.Duplicate),
		Oversized: p.transport.Oversized, Queue: p.transport.QueueFull,
	}
	return s, nil
}
