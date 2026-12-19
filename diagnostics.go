// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Generation-scoped discard counters and local port observations.
// SPDX-AI-Date: 2026-12-18

package mapkit

import (
	"math"

	"github.com/skill215/mapkit/codec"
)

// DiscardStats counts drops after verifying the receiving peer generation.
// Counts saturate at MaxUint64. None of these counts identifies a Call.
type DiscardStats struct {
	Generation           uint64
	MalformedFrame       uint64 // Invalid TCAP framing or missing required Invoke argument.
	UnsupportedContext   uint64 // Unsupported Begin context or version.
	UnsupportedOperation uint64 // Unrecognized operation in a supported Begin context.
	MultipleComponents   uint64
	PartialResult        uint64 // A single ReturnResultNotLast.
	DuplicateBegin       uint64 // Active remote transaction ID.
	InboundCapacity      uint64 // No inbound slot for a fresh Begin.
	Other                uint64 // Remaining profile, capability and state failures.
}

// IngressStats counts drops before the sender is verified. Generation
// identifies the local receiving port only. Counts saturate at MaxUint64.
type IngressStats struct {
	Generation     uint64
	RouteMismatch  uint64
	MalformedFrame uint64 // Lower-layer framing failed.
}

// DiscardStats returns the verified discard counts for this peer generation.
// Closing the peer freezes the values. A reconnect starts fresh counters.
func (p *Peer) DiscardStats() DiscardStats {
	p.node.mu.Lock()
	defer p.node.mu.Unlock()
	return p.discards
}

// IngressStats returns local port counts, including after Close. Do not
// attribute these observations to the expected remote peer.
func (p *Peer) IngressStats() IngressStats {
	p.node.mu.Lock()
	defer p.node.mu.Unlock()
	return p.ingress
}

// A single drop updates the aggregate and exactly one bounded counter
// under the same lock. Unmatched replies are owned by the dialogue table.
func (n *Node) dropLocked(counter *uint64) {
	increment(&n.dropped)
	increment(counter)
}

func increment(counter *uint64) {
	if *counter < math.MaxUint64 {
		*counter++
	}
}

// Typed decoders share error sentinels across distinct causes, so only
// count facts established by parsing and structural inspection.
func (p *Peer) dropDecodeLocked(parseFailed bool, inspection codec.EnvelopeInspection) {
	d := &p.discards
	switch {
	case parseFailed || inspection.MissingArgument:
		p.node.dropLocked(&d.MalformedFrame)
	case inspection.Components == codec.MultipleComponents:
		p.node.dropLocked(&d.MultipleComponents)
	case inspection.Components == codec.PartialResult:
		p.node.dropLocked(&d.PartialResult)
	case inspection.UnsupportedContext:
		p.node.dropLocked(&d.UnsupportedContext)
	case inspection.UnsupportedOperation:
		p.node.dropLocked(&d.UnsupportedOperation)
	default:
		p.node.dropLocked(&d.Other)
	}
}
