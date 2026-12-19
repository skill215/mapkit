// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Single-association gomaja adapter, socket authorization and role-local readiness evidence.
// SPDX-AI-Date: 2026-12-19

//go:build linux && mapkit_sctp

package mapkit

import (
	"context"
	"net"
	"net/netip"
	"os"
	"sync"
	"sync/atomic"

	m3ua "github.com/gomaja/go-m3ua"
	"github.com/gomaja/go-m3ua/messages"
	"github.com/gomaja/go-sctp"

	"github.com/skill215/mapkit/internal/link"
	"github.com/skill215/mapkit/sigtran"
)

type nativeEndpoint struct {
	sigtranDriver
	cfg           SIGTRANConfig
	evidence      *linkEvidence
	local, remote netip.AddrPort
	advertised    atomic.Bool
	outStreams    uint16
	stateMu       sync.Mutex
	states        <-chan m3ua.State
	activeSeen    bool
}

func newNativeEndpoint(ctx context.Context, cfg SIGTRANConfig, evidence *linkEvidence) (endpointDriver, error) {
	// A socket probe can autoload a kernel module on the host.
	if _, err := os.Stat("/proc/net/sctp/assocs"); err != nil {
		return nil, err
	}
	key := sigtranKey(evidence.routes.scopes.as)
	ep, err := newM3UAEndpoint(cfg.Role, key)
	if err != nil {
		return nil, err
	}
	d := &nativeEndpoint{cfg: cfg, evidence: evidence, sigtranDriver: sigtranDriver{
		ctx: ctx, key: key, endpoint: ep, notices: &evidence.notices, routes: evidence.routes,
		in: cfg.Inbound, out: cfg.Outbound,
		// Endpoint.Close closes the tracked listener, pending accepts and
		// associations, including a concurrent Listen that loses the race.
		close: func() { _ = ep.Close() },
	}}
	d.usable = func() bool {
		return evidence.usable(d.observe())
	}
	if !evidence.routes.scopes.outbound.RoutingContext.Present() {
		d.smsc = &smscWriter{
			send:    func(m messages.M3UA) (int, error) { return d.assoc.WriteSignal(m) },
			timeout: m3ua.DefaultControlWriteTimeout,
			expire:  evidence.writeStalled,
		}
	}
	return d, nil
}

func sctpAddr(a netip.AddrPort) *sctp.Addr {
	return &sctp.Addr{IPs: []netip.Addr{a.Addr()}, Port: a.Port()}
}

func authorizedAddr(addr net.Addr, want netip.AddrPort) (netip.AddrPort, bool) {
	a, ok := addr.(*sctp.Addr)
	if !ok || a == nil || len(a.IPs) != 1 || a.IPs[0] != want.Addr() ||
		a.Port == 0 || (want.Port() != 0 && want.Port() != a.Port) {
		return netip.AddrPort{}, false
	}
	return netip.AddrPortFrom(a.IPs[0], a.Port), true
}

func (d *nativeEndpoint) associationConfig() *m3ua.AssociationConfig {
	cfg := sigtranAssociation(d.cfg.Role, d.key)
	if d.cfg.Role == sigtranIPSP {
		mode := func(i Initiator) m3ua.ASPProcedureMode {
			if i == InitiateLocally {
				return m3ua.ASPProcedureAutomatic
			}
			return m3ua.ASPProcedureExplicit
		}
		// Subscribe runs after socket setup, before the management handshake.
		// Use the ordered edges to catch a loss and recovery between samples.
		cfg.Subscribe = func(a *m3ua.Association) {
			d.states = a.StateChanges()
			d.path.Association, d.path.Epoch = uint64(a.ID()), a.Epoch()
			if s, err := a.AssociationStatus(); err == nil && s.State == "ESTABLISHED" && s.InboundStreams >= 2 && s.OutboundStreams >= 2 {
				d.evidence.streams.Store(&streamCounts{s.InboundStreams, s.OutboundStreams})
			}
		}
		cfg.IPSP = &m3ua.IPSPConfig{ExchangeModel: m3ua.IPSPExchangeSingle}
		cfg.ASPProcedures = &m3ua.ASPProcedurePolicy{
			ASPUp: mode(d.evidence.policy.up), ASPActive: mode(d.evidence.policy.active),
			ASPInactive: m3ua.ASPProcedureAutomatic, ASPDown: m3ua.ASPProcedureAutomatic,
		}
	}
	return cfg
}

func (d *nativeEndpoint) shutdown(ctx context.Context) {
	if d.smsc != nil {
		// Withdrawal can queue behind a blocked control writer before
		// ShutdownContext reaches its cancellable ACK wait. Enforce the
		// withdrawal budget even there, then join SCTP cleanup.
		closed := make(chan struct{})
		stop := context.AfterFunc(ctx, func() {
			defer close(closed)
			_ = d.assoc.Close()
		})
		defer func() {
			if !stop() {
				<-closed
			}
		}()
	}
	_ = d.assoc.ShutdownContext(ctx)
}

func (d *nativeEndpoint) accept(bound func(netip.AddrPort)) (*m3ua.Association, error) {
	cfg := m3ua.NewListenerConfig(d.associationConfig())
	cfg.SelectAssociationConfig = func(info m3ua.AcceptInfo) (*m3ua.AssociationConfig, error) {
		// Reject an unauthorized socket before the M3UA handshake.
		_, local := authorizedAddr(info.LocalAddr, d.local)
		_, remote := authorizedAddr(info.RemoteAddr, d.cfg.Remote)
		if !local || !remote {
			return nil, sigtran.ErrRoute
		}
		return d.associationConfig(), nil
	}
	ln, err := d.endpoint.Listen("m3ua4", sctpAddr(d.cfg.Local), cfg)
	if err != nil {
		return nil, err
	}
	var ok bool
	d.local, ok = authorizedAddr(ln.Addr(), d.cfg.Local)
	if !ok {
		return nil, sigtran.ErrRoute
	}
	bound(d.local)
	return ln.Accept(d.ctx)
}

func (d *nativeEndpoint) connect(bound func(netip.AddrPort)) (link.Path, error) {
	var err error
	if d.cfg.Mode == SIGTRANListen {
		d.assoc, err = d.accept(bound)
	} else {
		d.assoc, err = d.endpoint.Dial(d.ctx, "m3ua4", sctpAddr(d.cfg.Local), sctpAddr(d.cfg.Remote), d.associationConfig())
	}
	if err != nil {
		return link.Path{}, err
	}
	local, lok := authorizedAddr(d.assoc.LocalAddr(), d.cfg.Local)
	remote, rok := authorizedAddr(d.assoc.RemoteAddr(), d.cfg.Remote)
	if !lok || !rok || (d.local.IsValid() && local != d.local) {
		return link.Path{}, sigtran.ErrRoute
	}
	d.local, d.remote = local, remote
	bound(local)
	id, epoch := d.assoc.ID(), d.assoc.Epoch()
	if d.cfg.Role == sigtranIPSP && !d.sameAssociation(id, epoch) {
		d.evidence.failure.CompareAndSwap(0, uint32(SIGTRANBlockedRoute))
		return link.Path{}, sigtran.ErrRoute
	}
	d.path = link.Path{Remote: d.cfg.PeerID, Route: "map", Association: uint64(id), Epoch: epoch}
	s, err := d.assoc.AssociationStatus()
	if err != nil || s.InboundStreams < 2 || s.OutboundStreams < 2 {
		return link.Path{}, ErrTransport
	}
	counts := streamCounts{s.InboundStreams, s.OutboundStreams}
	if initial := d.evidence.streams.Load(); initial != nil && *initial != counts {
		d.evidence.failure.CompareAndSwap(0, uint32(SIGTRANBlockedSCTP))
		return link.Path{}, ErrTransport
	}
	d.inStreams, d.outStreams = counts.in, counts.out
	d.evidence.streams.Store(&counts)
	return d.path, nil
}

// Check live socket addresses as well as the initial snapshots. The
// upstream snapshots alone cannot reveal a later multihoming change.
func (d *nativeEndpoint) observe() (SIGTRANBlock, error) {
	if d.ctx.Err() != nil {
		return SIGTRANBlockedSCTP, ErrTransport
	}
	select {
	case <-d.assoc.Done():
		return SIGTRANBlockedSCTP, ErrTransport
	default:
	}
	s, err := d.assoc.AssociationStatus()
	if err != nil || s.State != "ESTABLISHED" || s.InboundStreams != d.inStreams || s.OutboundStreams != d.outStreams {
		return SIGTRANBlockedSCTP, ErrTransport
	}
	if _, ok := authorizedAddr(s.LocalAddrs, d.local); !ok || len(s.Paths) != 1 || s.Paths[0].Addr != d.remote ||
		!d.sameAssociation(d.assoc.ID(), d.assoc.Epoch()) {
		return SIGTRANBlockedRoute, ErrTransport
	}
	if d.states != nil && d.lostActivation() {
		return SIGTRANBlockedAS, ErrTransport
	}
	if d.assoc.State() != m3ua.StateASPActive {
		return SIGTRANBlockedAS, nil
	}
	if d.cfg.Role == SIGTRANSGP || d.cfg.Role == sigtranIPSP {
		if d.assoc.ApplicationServerStateForAS(d.key) != m3ua.ASActive {
			return SIGTRANBlockedAS, nil
		}
		if d.cfg.Role == SIGTRANSGP && !d.advertised.Load() {
			return SIGTRANBlockedDestination, nil
		}
	} else if !destinationAvailable(d.endpoint.SSNMKnowledge(), d.key, d.path, uint32(d.out.DPC)) {
		return SIGTRANBlockedDestination, nil
	}
	return SIGTRANUnblocked, nil
}

// Admission holds node.mu. Inspect only local signals here. The writer
// rechecks the socket, AS and full path immediately before submission.
func (d *nativeEndpoint) admit() bool {
	select {
	case <-d.assoc.Done():
		return d.evidence.usable(SIGTRANBlockedSCTP, ErrTransport)
	default:
	}
	if !d.sameAssociation(d.assoc.ID(), d.assoc.Epoch()) {
		return d.evidence.usable(SIGTRANBlockedRoute, ErrTransport)
	}
	return !d.lostActivation() && d.evidence.eligible()
}

// Access is shared by admission, the monitor, reader and writer. Once active,
// any subsequent transition away retires this generation permanently.
func (d *nativeEndpoint) lostActivation() bool {
	d.stateMu.Lock()
	defer d.stateMu.Unlock()
	for {
		select {
		case state, ok := <-d.states:
			if !ok || (d.activeSeen && state != m3ua.StateASPActive) {
				d.evidence.failure.CompareAndSwap(0, uint32(SIGTRANBlockedAS))
				return true
			}
			d.activeSeen = state == m3ua.StateASPActive
		default:
			return false
		}
	}
}

func (d *nativeEndpoint) report(available bool) error {
	if d.cfg.Role != SIGTRANSGP {
		return ErrConfig
	}
	state := m3ua.DestinationUnavailable
	if available {
		state = m3ua.DestinationAvailable
	}
	err := d.endpoint.ReportDestinationAvailability(destinationReport(d.key, d.in.DPC, state))
	if err == nil {
		d.advertised.Store(available)
	}
	return err
}
