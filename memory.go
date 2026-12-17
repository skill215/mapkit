// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Generation-scoped, bidirectional in-memory connections and reader shutdown.
// SPDX-AI-Date: 2026-12-16

package mapkit

import (
	"sync"

	"github.com/skill215/mapkit/internal/link/memory"
)

// Lock both endpoint tables in ID order for attachment and retirement.
// Connected nodes always have distinct immutable IDs.
func lockPair(a, b *Node) func() {
	if a.cfg.ID > b.cfg.ID {
		a, b = b, a
	}
	a.mu.Lock()
	b.mu.Lock()
	return func() { b.mu.Unlock(); a.mu.Unlock() }
}

// ConnectMemory attaches two nodes. The first peer sends from a to b and
// the second sends from b to a. Each direction has depth queue slots.
func ConnectMemory(a, b *Node, depth int) (*Peer, *Peer, error) {
	return ConnectMemoryWithCapabilities(a, b, depth, PeerCapabilities{})
}

// ConnectMemoryWithCapabilities attaches two nodes with a fixed, shared
// capability set. Application context versions do not negotiate releases.
func ConnectMemoryWithCapabilities(a, b *Node, depth int, caps PeerCapabilities) (*Peer, *Peer, error) {
	if a == nil || b == nil || a.cfg.ID == b.cfg.ID || depth < 1 || depth > 65536 {
		return nil, nil, ErrConfig
	}
	unlock := lockPair(a, b)
	defer unlock()
	if a.stopped() || b.stopped() {
		return nil, nil, ErrClosed
	}
	if a.peers[b.cfg.ID] != nil || b.peers[a.cfg.ID] != nil {
		return nil, nil, ErrConfig
	}
	left, right, err := memory.Pair(a.cfg.ID, b.cfg.ID, nextGeneration.Add(1), depth)
	if err != nil {
		return nil, nil, ErrConfig
	}
	c := &connection{done: make(chan struct{})}
	l := a.attachLocked(left, c, caps)
	r := b.attachLocked(right, c, caps)
	c.close = sync.OnceFunc(func() {
		unlock := lockPair(a, b)
		close(c.done)
		l.retireLocked()
		r.retireLocked()
		unlock()
		c.workers.Wait()
		a.links.Done()
		b.links.Done()
	})
	c.workers.Go(func() { l.readMemory(left) })
	c.workers.Go(func() { r.readMemory(right) })
	return l, r, nil
}

func (p *Peer) readMemory(port *memory.Port) {
	defer port.Release()
	input := port.Incoming()
	for {
		select {
		case <-p.conn.done:
			return
		case msg := <-input:
			p.deliver(msg)
		}
	}
}
