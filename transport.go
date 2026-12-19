// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Single-peer transport attachment, bounded submission and worker shutdown.
// SPDX-AI-Date: 2026-12-18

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
	wake       chan<- struct{} // Shared writers coalesce wakeups across queues.
	maxPayload int             // Zero leaves the TCAP codec's own limit in effect.
	eligible   func() bool     // Optional nonblocking check of cached link evidence.
}

func (p *transportPort) Remote() link.Peer { return p.remote }

func (p *transportPort) Send(data []byte) error {
	if p.eligible != nil && !p.eligible() {
		return ErrTransport
	}
	// Reject a single oversize message before it reaches the writer.
	// A driver error would retire unrelated dialogues on this peer.
	if p.maxPayload > 0 && len(data) > p.maxPayload {
		return link.ErrOversized
	}
	select {
	case p.out <- bytes.Clone(data):
		if p.wake != nil {
			select {
			case p.wake <- struct{}{}:
			default:
			}
		}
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
	if n.aliasInUseLocked(path.Remote) {
		return nil, ErrConfig
	}
	generation, err := generations.reserve(1)
	if err != nil {
		return nil, err
	}
	return n.attachTransportLocked(path, depth, caps, t, 0, generation), nil
}

func newTransportPort(path link.Path, depth, maxPayload int, generation uint64) *transportPort {
	return &transportPort{
		remote:     link.Peer{Node: path.Remote, Generation: generation},
		out:        make(chan []byte, depth),
		maxPayload: maxPayload,
	}
}

// The caller holds the node lock and has checked all admission rules.
// A loopback pair can therefore publish both directions atomically.
func (n *Node) newTransportLocked(path link.Path, depth int, caps PeerCapabilities, maxPayload int, generation uint64) (*Peer, *transportPort) {
	port := newTransportPort(path, depth, maxPayload, generation)
	c := &connection{done: make(chan struct{})}
	return n.attachLocked(port, c, caps), port
}

func (n *Node) attachTransportLocked(path link.Path, depth int, caps PeerCapabilities, t link.Transport, maxPayload int, generation uint64) *Peer {
	p, port := n.newTransportLocked(path, depth, caps, maxPayload, generation)
	c := p.conn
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

	p.startTransportLocked(t, path, port, func() { stop(true) })
	return p
}

// The owner registers both workers under the node lock. Even an immediate
// read failure cannot retire a partially published generation.
func (p *Peer) startTransportLocked(t link.Transport, path link.Path, port *transportPort, failed func()) {
	c := p.conn
	c.workers.Go(func() {
		defer failed()
		p.readTransport(t, path)
	})
	c.workers.Go(func() {
		defer failed()
		port.writeTransport(t, path, c.done)
	})
}

func (p *Peer) readTransport(t link.Transport, path link.Path) {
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
		p.receiveFrame(path, frame)
	}
}

// Never attribute traffic from another route or association epoch to the
// configured peer, even if its TCAP identifiers match.
func (p *Peer) receiveFrame(path link.Path, frame link.Frame) {
	if !frame.Malformed && frame.Mismatch == 0 && frame.Path == path {
		p.deliver(link.Message{From: p.port.Remote(), Data: frame.Data})
		return
	}
	n := p.node
	n.mu.Lock()
	defer n.mu.Unlock()
	if n.stopped() || n.peers[p.ID()] != p {
		return
	}
	if frame.Malformed {
		n.dropLocked(&p.ingress.MalformedFrame)
	} else {
		n.dropLocked(&p.ingress.RouteMismatch)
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
