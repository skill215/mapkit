// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Generation-scoped, bidirectional in-memory connections and reader shutdown.
// SPDX-AI-Date: 2026-12-21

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
	return connectMemory(a, b, depth, caps, SRISMLegacy)
}

// ConnectMemoryWithSRISMProfile applies the same Gateway v3 reply policy
// at both ends. Other capabilities retain their ConnectMemory defaults.
func ConnectMemoryWithSRISMProfile(a, b *Node, depth int, profile SRISMProfile) (*Peer, *Peer, error) {
	return connectMemory(a, b, depth, PeerCapabilities{}, profile)
}

func connectMemory(a, b *Node, depth int, caps PeerCapabilities, profile SRISMProfile) (*Peer, *Peer, error) {
	e := MemoryEndpoint{Capabilities: caps, SRISM: profile}
	return ConnectMemoryWithInterop(a, b, depth, e, e)
}

// ConnectMemoryWithInterop installs immutable, independent grants on each end.
// Granting a lookup on one end does not authorize the opposite end.
func ConnectMemoryWithInterop(a, b *Node, depth int, lcfg, rcfg MemoryEndpoint) (*Peer, *Peer, error) {
	if !lcfg.SRISM.Valid() || !rcfg.SRISM.Valid() || a == nil || b == nil || a.cfg.ID == b.cfg.ID || depth < 1 || depth > 65536 {
		return nil, nil, ErrConfig
	}
	la, err := compileAdmission(lcfg.Originate, lcfg.Receive, lcfg.Interop, a.cfg.MaxInbound)
	if err != nil {
		return nil, nil, err
	}
	ra, err := compileAdmission(rcfg.Originate, rcfg.Receive, rcfg.Interop, b.cfg.MaxInbound)
	if err != nil {
		return nil, nil, err
	}
	unlock := lockPair(a, b)
	defer unlock()
	if a.stopped() || b.stopped() {
		return nil, nil, ErrClosed
	}
	if a.aliasInUseLocked(b.cfg.ID) || b.aliasInUseLocked(a.cfg.ID) {
		return nil, nil, ErrConfig
	}
	generation, err := generations.reserve(1)
	if err != nil {
		return nil, nil, err
	}
	left, right, err := memory.Pair(a.cfg.ID, b.cfg.ID, generation, depth)
	if err != nil {
		return nil, nil, ErrConfig
	}
	c := &connection{done: make(chan struct{})}
	l := a.attachLocked(left, c, lcfg.Capabilities)
	r := b.attachLocked(right, c, rcfg.Capabilities)
	l.srismProfile, r.srismProfile = lcfg.SRISM, rcfg.SRISM
	l.admission, r.admission = &la, &ra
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
