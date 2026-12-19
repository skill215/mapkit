// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Atomic binding attachment, one reader and round-robin transmission on one association.
// SPDX-AI-Date: 2026-12-18

//go:build linux && mapkit_sctp

package mapkit

import (
	"github.com/skill215/mapkit/internal/dialogue"
	"github.com/skill215/mapkit/internal/link"
)

type bindingPort struct {
	path  link.Path
	peer  *Peer
	port  *transportPort
	quota *dialogue.PeerQuota
}

// All validation, reservations and generation allocation precede this
// transition. node.mu prevents observing a partially attached set.
func (l *SIGTRANLink) attachBindingsLocked(path link.Path, first uint64) {
	entries := l.evidence.routes.entries
	l.conn = &connection{done: make(chan struct{}), close: l.Close}
	l.ports = make([]bindingPort, len(entries))
	eligible := l.evidence.eligible
	if guard, ok := l.driver.(interface{ admit() bool }); ok && l.cfg.Role == sigtranIPSP {
		eligible = guard.admit
	}
	var wake chan struct{}
	if l.attributed {
		wake = make(chan struct{}, 1)
	}
	for i, entry := range entries {
		b := entry.cfg
		path.Remote = b.ID
		port := newTransportPort(path, b.Depth, entry.outboundBudget, first+uint64(i))
		port.eligible, port.wake = eligible, wake
		var sender link.Sender = port
		if l.attributed {
			sender = &associationSender{port, BindingInfo{
				ID: b.ID, LocalService: b.LocalService, RemotePeer: b.RemotePeer,
				Instance: first, Generation: port.Remote().Generation, Inbound: b.Inbound, Outbound: b.Outbound,
			}}
		}
		peer := l.node.attachLocked(sender, l.conn, b.Capabilities)
		peer.srismProfile = entry.srismProfile
		l.ports[i] = bindingPort{path: path, peer: peer, port: port}
		if l.attributed {
			admission := entry.admission
			peer.admission = &admission
			l.ports[i].quota = l.node.calls.LimitPeer(port.Remote(), b.MaxPending)
		}
	}
	if !l.attributed {
		b := l.ports[0]
		b.peer.startTransportLocked(l.driver, b.path, b.port, l.workerFailed)
		return
	}
	l.conn.workers.Go(func() { defer l.workerFailed(); l.readBindings() })
	l.conn.workers.Go(func() { defer l.workerFailed(); l.writeBindings(wake) })
}

func (l *SIGTRANLink) readBindings() {
	for {
		select {
		case <-l.conn.done:
			return
		default:
		}
		f, err := l.driver.Read()
		if err != nil {
			return
		}
		l.receiveBinding(f)
	}
}

// An unassigned frame has no trustworthy peer. Never charge it to the
// first provisioned service, even if its DTID would match a live call.
func (l *SIGTRANLink) receiveBinding(f link.Frame) {
	if i, ok := l.evidence.routes.ids[f.Path.Remote]; ok && !f.Malformed && f.Mismatch == 0 && f.Path == l.ports[i].path {
		b := l.ports[i]
		b.peer.deliver(link.Message{From: b.port.Remote(), Data: f.Data})
		return
	}
	l.node.mu.Lock()
	defer l.node.mu.Unlock()
	if !l.status.Ready {
		return
	}
	r := &l.rejections
	if f.Malformed {
		l.node.dropLocked(&r.Malformed)
		if len(l.ports) == 1 {
			increment(&l.ports[0].peer.ingress.MalformedFrame)
		}
		return
	}
	// A driver can also return an obsolete path without a decoded
	// mismatch. Check its association identity before its route label.
	switch f.Mismatch {
	case link.StreamMismatch:
		increment(&r.Stream)
	case link.ScopeMismatch:
		increment(&r.Scope)
	case link.LabelMismatch:
		increment(&r.Label)
	case link.PartyMismatch:
		increment(&r.Party)
	case link.EndpointMismatch:
		increment(&r.Endpoint)
	default:
		path := l.ports[0].path
		if f.Path.Association != path.Association || f.Path.Epoch != path.Epoch {
			increment(&r.Endpoint)
		} else {
			increment(&r.Party)
		}
	}
	l.node.dropLocked(&l.rejected)
	if len(l.ports) == 1 {
		increment(&l.ports[0].peer.ingress.RouteMismatch)
	}
}

// Scan a complete round before serving a busy FIFO again. Every enqueue
// signals after handoff. A buffered signal covers the gap between scanning
// an empty FIFO and sleeping. No worker holds node.mu across driver I/O.
func (l *SIGTRANLink) writeBindings(wake <-chan struct{}) {
	for {
		sent := false
		for _, b := range l.ports {
			select {
			case <-l.conn.done:
				return
			case data := <-b.port.out:
				if !l.evidence.eligible() {
					return
				}
				if err := l.driver.Write(link.Frame{Path: b.path, Data: data}); err != nil {
					return
				}
				sent = true
			default:
			}
		}
		if !sent {
			select {
			case <-l.conn.done:
				return
			case <-wake:
			}
		}
	}
}
