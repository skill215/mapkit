// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Single-peer transport attachment, bounded submission and worker shutdown.
// SPDX-AI-Date: 2026-12-17

package mapkit

import (
	"bytes"
	"strings"
	"sync"

	"github.com/skill215/mapkit/internal/link"
)

// The port retains only its immutable identity after the workers exit.
// The node lock serializes Send against other sends and retirement.
type transportPort struct {
	remote     link.Peer
	out        chan []byte
	maxPayload int // Zero leaves the TCAP codec's own limit in effect.
}

func (p *transportPort) Remote() link.Peer { return p.remote }

func (p *transportPort) Send(data []byte) error {
	// Reject a single oversize message before it reaches the writer.
	// A driver error would retire unrelated dialogues on this peer.
	if p.maxPayload > 0 && len(data) > p.maxPayload {
		return link.ErrOversized
	}
	select {
	case p.out <- bytes.Clone(data):
		return nil
	default:
		return link.ErrFull
	}
}

// attachTransport takes ownership only on success. The adapter supplies
// an already established path for one configured remote and route.
func (n *Node) attachTransport(path link.Path, depth int, caps PeerCapabilities, t link.Transport) (*Peer, error) {
	if n == nil || t == nil || depth < 1 || depth > 65536 ||
		strings.TrimSpace(path.Remote) == "" || path.Remote == n.cfg.ID || strings.TrimSpace(path.Route) == "" {
		return nil, ErrConfig
	}
	n.mu.Lock()
	defer n.mu.Unlock()
	if n.stopped() {
		return nil, ErrClosed
	}
	if n.peers[path.Remote] != nil {
		return nil, ErrConfig
	}
	return n.attachTransportLocked(path, depth, caps, t, 0), nil
}

// The caller holds the node lock and has checked all admission rules.
// A loopback pair can therefore publish both directions atomically.
func (n *Node) attachTransportLocked(path link.Path, depth int, caps PeerCapabilities, t link.Transport, maxPayload int) *Peer {
	port := &transportPort{
		remote:     link.Peer{Node: path.Remote, Generation: nextGeneration.Add(1)},
		out:        make(chan []byte, depth),
		maxPayload: maxPayload,
	}
	c := &connection{done: make(chan struct{})}
	p := n.attachLocked(port, c, caps)
	joined := make(chan struct{})
	// A failing worker can initiate retirement. Only the owner below
	// joins the workers, so neither worker can wait for itself.
	var once sync.Once
	stop := func(driverFailed bool) {
		once.Do(func() {
			n.mu.Lock()
			close(c.done)
			p.transport.DriverFailed = driverFailed
			p.retireLocked()
			n.mu.Unlock()
			go func() {
				// Disconnect has already resolved all outstanding work.
				// Closing the driver interrupts any blocked read or write.
				_ = t.Close()
				c.workers.Wait()
				port.out = nil
				n.links.Done()
				close(joined)
			}()
		})
	}
	c.close = func() {
		stop(false)
		<-joined
	}

	// Holding n.mu until both workers are registered also covers a
	// driver that fails on its very first read.
	c.workers.Go(func() {
		defer stop(true)
		p.readTransport(t, path)
	})
	c.workers.Go(func() {
		defer stop(true)
		port.writeTransport(t, path, c.done)
	})
	return p
}

func (p *Peer) readTransport(t link.Transport, path link.Path) {
	from := p.port.Remote()
	for {
		select {
		case <-p.conn.done:
			return
		default:
		}
		frame, err := t.Read()
		if err != nil {
			return
		}
		// Never attribute traffic from a different route or association
		// epoch to this peer, even if its TCAP identifiers match.
		if frame.Path != path {
			n := p.node
			n.mu.Lock()
			if !n.stopped() && n.peers[p.ID()] == p {
				n.dropped++
			}
			n.mu.Unlock()
			continue
		}
		p.deliver(link.Message{From: from, Data: frame.Data})
	}
}

func (p *transportPort) writeTransport(t link.Transport, path link.Path, done <-chan struct{}) {
	for {
		select {
		case <-done:
			return
		case data := <-p.out:
			// Both cases can be ready during retirement.
			select {
			case <-done:
				return
			default:
			}
			if err := t.Write(link.Frame{Path: path, Data: data}); err != nil {
				return
			}
		}
	}
}
