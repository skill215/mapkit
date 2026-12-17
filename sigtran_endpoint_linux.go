// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Single-association gomaja adapter, socket authorization and role-local readiness evidence.
// SPDX-AI-Date: 2026-12-17

//go:build linux && mapkit_sctp

package mapkit

import (
	"context"
	"net"
	"net/netip"
	"os"
	"sync/atomic"

	m3ua "github.com/gomaja/go-m3ua"
	"github.com/gomaja/go-sctp"

	"github.com/skill215/mapkit/internal/link"
	"github.com/skill215/mapkit/sigtran"
)

type nativeEndpoint struct {
	sigtranDriver
	cfg           SIGTRANConfig
	local, remote netip.AddrPort
	advertised    atomic.Bool
}

func newNativeEndpoint(ctx context.Context, cfg SIGTRANConfig, evidence *linkEvidence) (endpointDriver, error) {
	// A socket probe can autoload a kernel module on the host.
	if _, err := os.Stat("/proc/net/sctp/assocs"); err != nil {
		return nil, err
	}
	key := sigtranKey(cfg.Outbound.Scope)
	ep, err := newM3UAEndpoint(cfg.Role, key)
	if err != nil {
		return nil, err
	}
	d := &nativeEndpoint{cfg: cfg, sigtranDriver: sigtranDriver{
		ctx: ctx, key: key, endpoint: ep, notices: &evidence.notices,
		in: cfg.Inbound, out: cfg.Outbound,
		// Endpoint.Close closes the tracked listener, pending accepts and
		// associations, including a concurrent Listen that loses the race.
		close: func() { _ = ep.Close() },
	}}
	d.usable = func() bool {
		return evidence.usable(d.observe())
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

func (d *nativeEndpoint) accept(bound func(netip.AddrPort)) (*m3ua.Association, error) {
	cfg := m3ua.NewListenerConfig(sigtranAssociation(d.cfg.Role, d.key))
	cfg.SelectAssociationConfig = func(info m3ua.AcceptInfo) (*m3ua.AssociationConfig, error) {
		// Reject an unauthorized socket before the M3UA handshake.
		_, local := authorizedAddr(info.LocalAddr, d.local)
		_, remote := authorizedAddr(info.RemoteAddr, d.cfg.Remote)
		if !local || !remote {
			return nil, sigtran.ErrRoute
		}
		return sigtranAssociation(d.cfg.Role, d.key), nil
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
		d.assoc, err = d.endpoint.Dial(d.ctx, "m3ua4", sctpAddr(d.cfg.Local), sctpAddr(d.cfg.Remote), sigtranAssociation(d.cfg.Role, d.key))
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
	d.path = link.Path{Remote: d.cfg.PeerID, Route: "map", Association: uint64(d.assoc.ID()), Epoch: d.assoc.Epoch()}
	s, err := d.assoc.AssociationStatus()
	if err != nil || s.InboundStreams < 2 || s.OutboundStreams < 2 {
		return link.Path{}, ErrTransport
	}
	d.inStreams = s.InboundStreams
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
	if err != nil || s.State != "ESTABLISHED" || s.InboundStreams != d.inStreams || s.OutboundStreams < 2 {
		return SIGTRANBlockedSCTP, ErrTransport
	}
	if _, ok := authorizedAddr(s.LocalAddrs, d.local); !ok || len(s.Paths) != 1 || s.Paths[0].Addr != d.remote ||
		!d.sameAssociation(d.assoc.ID(), d.assoc.Epoch()) {
		return SIGTRANBlockedRoute, ErrTransport
	}
	if d.assoc.State() != m3ua.StateASPActive {
		return SIGTRANBlockedAS, nil
	}
	if d.cfg.Role == SIGTRANSGP {
		if d.assoc.ApplicationServerStateForAS(d.key) != m3ua.ASActive {
			return SIGTRANBlockedAS, nil
		}
		if !d.advertised.Load() {
			return SIGTRANBlockedDestination, nil
		}
	} else if !destinationAvailable(d.endpoint.SSNMKnowledge(), d.key, d.path, uint32(d.out.DPC)) {
		return SIGTRANBlockedDestination, nil
	}
	return SIGTRANUnblocked, nil
}

func (d *nativeEndpoint) report(available bool) error {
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
