// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Local generation attachment, retirement and shutdown ownership.
// SPDX-AI-Date: 2026-12-18

package mapkit

import (
	"math"
	"sync"
	"sync/atomic"

	"github.com/skill215/mapkit/internal/link"
)

// PeerCapabilities describes features known to be supported at both
// ends of one link generation. The zero value uses baseline fields.
type PeerCapabilities struct {
	SMServingNodeLists bool // Release 19 ReportSM-DeliveryStatus additions.
}

type generationSource struct{ last atomic.Uint64 }

var generations generationSource

// reserve returns the first of count consecutive, nonzero generations.
// A loopback pair needs two local identities or no attachment at all.
func (s *generationSource) reserve(count uint64) (uint64, error) {
	for {
		last := s.last.Load()
		if count == 0 || count > math.MaxUint64-last {
			return 0, ErrExhausted
		}
		if s.last.CompareAndSwap(last, last+count) {
			return last + 1, nil
		}
	}
}

// TransportStats describes one peer generation. Counters describe local
// submissions, not delivery. Partial is also counted by the End refusal.
type TransportStats struct {
	Generation   uint64 // Matches InboundInfo.Generation on this node.
	Retired      bool   // The peer no longer accepts work.
	DriverFailed bool   // A driver worker initiated retirement.
	Oversized    uint64 // Frames over the transport payload limit.
	QueueFull    uint64 // Frames refused by a full outgoing queue.
	Partial      uint64 // Terminal Continues queued without their empty End.
}

// TransportStats returns a snapshot that remains available after Close.
// Reconnecting creates a new peer with independent counters.
func (p *Peer) TransportStats() TransportStats {
	p.node.mu.Lock()
	defer p.node.mu.Unlock()
	return p.transport
}

// All protocol submissions, including caller Abort, pass through this
// adapter with node.mu held. Public errors keep their existing identity.
type peerSender struct {
	link.Sender
	stats *TransportStats
}

func (p *Peer) sender() peerSender { return peerSender{p.port, &p.transport} }

func (s peerSender) Send(data []byte) error {
	err := s.Sender.Send(data)
	switch err {
	case link.ErrFull:
		increment(&s.stats.QueueFull)
	case link.ErrOversized:
		increment(&s.stats.Oversized)
	}
	return err
}

// A connection owns workers and one retirement boundary. Memory shares
// it across two Nodes. An association shares it across all its bindings.
type connection struct {
	done    chan struct{}
	workers sync.WaitGroup
	close   func()
}

// Attach with the node locked, after checking admission. Register the
// workers and close function before publishing the peer outside the lock.
func (n *Node) attachLocked(port link.Sender, c *connection, caps PeerCapabilities) *Peer {
	p := &Peer{node: n, port: port, conn: c, capabilities: caps}
	p.transport.Generation = port.Remote().Generation
	p.discards.Generation = p.transport.Generation
	p.ingress.Generation = p.transport.Generation
	n.peers[p.ID()] = p
	// The generation remains counted after removal until its workers exit.
	n.links.Add(1)
	return p
}

// retireLocked detaches just this local generation. It must never wait
// for workers, call into a driver or acquire another node's lock.
func (p *Peer) retireLocked() {
	n := p.node
	if n.peers[p.ID()] != p {
		return
	}
	delete(n.peers, p.ID())
	p.transport.Retired = true
	n.calls.Disconnect(p.port.Remote())
	for key, in := range n.active {
		if key.peer == p {
			in.finishLocked(ErrTransport)
		}
	}
}

// Close retires all peers on this connection and joins its workers.
// This includes both ends of a memory connection and all bindings of a
// shared association. Repeated calls and closing an old handle are safe.
func (p *Peer) Close() {
	p.conn.close()
}
