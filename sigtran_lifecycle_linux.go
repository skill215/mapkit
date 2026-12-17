// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Single owner for setup deadlines, local eligibility, withdrawal and generation cleanup.
// SPDX-AI-Date: 2026-12-17

//go:build linux && mapkit_sctp

package mapkit

import (
	"context"
	"net/netip"
	"sync/atomic"
	"time"

	"github.com/skill215/mapkit/internal/link"
)

// The endpoint owns all upstream resources from construction. Close must
// interrupt connect, report and DATA operations without waiting for mapkit.
type endpointDriver interface {
	link.Transport
	connect(bound func(netip.AddrPort)) (link.Path, error)
	observe() (SIGTRANBlock, error)
	report(available bool) error
}

type endpointFactory func(context.Context, SIGTRANConfig, *linkEvidence) (endpointDriver, error)

// The native reader and writer never acquire the node lock.
type linkEvidence struct {
	retired atomic.Bool
	notices atomic.Uint64
	failure atomic.Uint32
}

func (e *linkEvidence) usable(block SIGTRANBlock, err error) bool {
	if err != nil || block != SIGTRANUnblocked {
		if block == SIGTRANUnblocked {
			block = SIGTRANBlockedSCTP
		}
		e.failure.CompareAndSwap(0, uint32(block))
		return false
	}
	return e.eligible()
}

func (e *linkEvidence) eligible() bool {
	// A DATA worker may have observed a loss but still be waiting
	// for node.mu to retire the Peer. Never reopen this generation.
	return !e.retired.Load() && e.failure.Load() == 0
}

// serve remains independent of every potentially blocking driver call.
// In particular, canceling Accept's context alone cannot wake the listener.
func (l *SIGTRANLink) serve(factory endpointFactory) {
	n := l.node
	defer n.links.Done()
	timer := time.NewTimer(time.Until(l.deadline))
	defer timer.Stop()
	d, err := factory(l.ctx, l.cfg, &l.evidence)
	if err != nil {
		l.stop(ErrTransport, SIGTRANBlockedSCTP)
	} else {
		l.driver = d
		l.work.Go(l.establish)
	}
	select {
	case <-l.published:
		timer.Stop()
	case <-timer.C:
		n.mu.Lock()
		// The ready transition may have won just before timer delivery.
		if l.peer == nil {
			l.stopLocked(ErrTimeout, l.status.BlockedBy)
		}
		n.mu.Unlock()
	case <-l.ctx.Done():
	case <-l.stopping:
	}
	select {
	case <-l.ctx.Done():
		l.stop(l.ctx.Err(), SIGTRANClosed)
	case <-l.stopping:
	}
	l.cancel()
	if d != nil {
		_ = d.Close()
	}
	l.work.Wait()
	if l.peer != nil {
		l.peer.conn.workers.Wait()
		l.peer.port.(*transportPort).out = nil
		n.links.Done()
	}
	n.mu.Lock()
	l.driver = nil
	delete(n.reservations, l.cfg.PeerID)
	close(l.done)
	n.mu.Unlock()
}

func (l *SIGTRANLink) establish() {
	path, err := l.driver.connect(func(addr netip.AddrPort) {
		l.node.mu.Lock()
		if !l.stopped {
			l.local = addr
		}
		l.node.mu.Unlock()
	})
	if err != nil {
		l.stop(ErrTransport, SIGTRANBlockedSCTP)
		return
	}
	ticker := time.NewTicker(10 * time.Millisecond)
	defer ticker.Stop()
	for {
		block, err := l.driver.observe()
		if !l.advance(path, block, err) {
			return
		}
		if block == SIGTRANBlockedDestination && l.cfg.Role == SIGTRANSGP {
			if err := l.driver.report(true); err != nil {
				l.stop(ErrTransport, SIGTRANBlockedDestination)
				return
			}
			// Recheck the association and AS after the synchronous report.
			continue
		}
		select {
		case <-l.stopping:
			return
		case <-ticker.C:
		}
	}
}

// advance publishes only local observations. Any lost prerequisite after
// admission retires this generation permanently.
func (l *SIGTRANLink) advance(path link.Path, block SIGTRANBlock, err error) bool {
	n := l.node
	n.mu.Lock()
	defer n.mu.Unlock()
	if l.status.Retired {
		return false
	}
	if cause := l.ctx.Err(); cause != nil {
		l.stopLocked(cause, SIGTRANClosed)
		return false
	}
	if l.status.Ready && !l.evidence.usable(block, err) {
		l.stopLocked(ErrTransport, SIGTRANBlock(l.evidence.failure.Load()))
		return false
	}
	if err != nil {
		l.stopLocked(ErrTransport, block)
		return false
	}
	if l.status.Ready {
		return true
	}
	if !time.Now().Before(l.deadline) {
		l.stopLocked(ErrTimeout, l.status.BlockedBy)
		return false
	}
	l.status = SIGTRANLinkStatus{
		BlockedBy:            block,
		SCTPEstablished:      block != SIGTRANBlockedSCTP,
		ASActive:             block == SIGTRANBlockedDestination || block == SIGTRANUnblocked,
		DestinationAvailable: block == SIGTRANUnblocked,
		RouteBound:           block != SIGTRANBlockedSCTP && block != SIGTRANBlockedRoute,
	}
	if block != SIGTRANUnblocked {
		return true
	}
	// Only serve releases this reservation, after this worker exits.
	if n.stopped() || n.reservations[l.cfg.PeerID] == nil || n.peers[l.cfg.PeerID] != nil || path.Remote != l.cfg.PeerID || path.Route == "" {
		l.stopLocked(ErrTransport, SIGTRANBlockedRoute)
		return false
	}
	generation, err := generations.reserve(1)
	if err != nil {
		l.stopLocked(err, SIGTRANBlockedRoute)
		return false
	}
	p, port := n.newTransportLocked(path, l.cfg.Depth, l.cfg.Capabilities, l.limit, generation)
	port.eligible = l.evidence.eligible
	l.peer = p
	p.conn.close = l.Close
	p.startTransportLocked(l.driver, path, port, l.workerFailed)
	l.status.Ready, l.status.Generation = true, generation
	close(l.published)
	return true
}

func (l *SIGTRANLink) workerFailed() {
	if !l.evidence.retired.Load() {
		l.evidence.failure.CompareAndSwap(0, uint32(SIGTRANBlockedSCTP))
	}
	l.node.mu.Lock()
	defer l.node.mu.Unlock()
	if l.status.Ready {
		l.peer.transport.DriverFailed = true
		l.stopLocked(ErrTransport, SIGTRANBlock(l.evidence.failure.Load()))
	}
}

// Withdraw stops admission on a ready SGP, attempts a scoped DUNA and
// joins the link. The setup budget also bounds this one report. Success
// indicates local submission only. Close interrupts an outstanding report.
func (l *SIGTRANLink) Withdraw(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, l.cfg.SetupTimeout)
	defer cancel()
	n := l.node
	n.mu.Lock()
	if l.cfg.Role != SIGTRANSGP || !l.status.Ready {
		n.mu.Unlock()
		return ErrConfig
	}
	if err := ctx.Err(); err != nil {
		n.mu.Unlock()
		return err
	}
	l.retireLocked(SIGTRANBlockedDestination)
	result := make(chan error, 1)
	l.work.Go(func() { result <- l.driver.report(false) })
	n.mu.Unlock()

	var err error
	select {
	case err = <-result:
		if cause := ctx.Err(); cause != nil {
			err = cause
		} else if err != nil {
			err = ErrTransport
		}
	case <-ctx.Done():
		err = ctx.Err()
	case <-l.stopping:
		err = ErrClosed
	}
	n.mu.Lock()
	if l.stopped {
		err = ErrClosed
	} else if err != nil {
		l.stopLocked(err, SIGTRANBlockedDestination)
	} else {
		l.stopLocked(nil, SIGTRANClosed)
	}
	n.mu.Unlock()
	<-l.done
	if cause := l.Err(); cause != nil {
		return cause
	}
	return err
}
