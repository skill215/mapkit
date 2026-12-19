// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Opt-in Linux SCTP loopback, static ASP and SGP ownership and peer attachment.
// SPDX-AI-Date: 2026-12-19

//go:build linux && mapkit_sctp

package mapkit

import (
	"context"
	"fmt"
	"net/netip"
	"os"
	"sync"
	"sync/atomic"
	"time"

	m3ua "github.com/gomaja/go-m3ua"
	"github.com/gomaja/go-m3ua/messages/params"
	"github.com/gomaja/go-sctp"

	"github.com/skill215/mapkit/internal/link"
	"github.com/skill215/mapkit/sigtran"
)

// SIGTRANLoopbackConfig provisions one static AS on an isolated Linux host.
// Route is the ASP-to-SGP direction. The reverse swaps both point codes
// and both SCCP addresses. An explicit routing context is required.
type SIGTRANLoopbackConfig struct {
	Route        sigtran.Route
	Depth        int // Outbound queue slots per direction, 1 to 65536.
	Capabilities PeerCapabilities
}

// SIGTRANLoopback owns one local ASP/SGP pair. Its peers use the normal
// MAP API. Close it before reconnecting, including after a link failure.
type SIGTRANLoopback struct {
	pair     *sigtranPair
	asp, sgp *Peer
}

// Peers returns the peer at the ASP followed by the peer at the SGP.
func (l *SIGTRANLoopback) Peers() (asp, sgp *Peer) { return l.asp, l.sgp }

// Close retires both generations and waits for the transport workers.
func (l *SIGTRANLoopback) Close() {
	l.asp.Close()
	l.sgp.Close()
}

// SIGTRANStatus separates transport, AS and destination observations.
// Notices counts matching UDTS in either direction, including after close.
type SIGTRANStatus struct {
	SCTPEstablished      bool
	ASActive             bool
	DestinationAvailable bool
	Notices              uint64
}

// Status reports a diagnostic snapshot. It cannot guarantee delivery.
func (l *SIGTRANLoopback) Status() SIGTRANStatus { return l.pair.status() }

// ConnectSIGTRANLoopback creates one static pair on 127.0.0.1 with
// ephemeral ports. It requires Linux, the mapkit_sctp build tag and an
// already registered kernel SCTP stack. Use on an isolated kernel only.
// ctx owns the association for its entire lifetime. Cancellation or
// loss of readiness retires the pair. No traffic is retried.
func ConnectSIGTRANLoopback(ctx context.Context, asp, sgp *Node, cfg SIGTRANLoopbackConfig) (*SIGTRANLoopback, error) {
	if asp == nil || sgp == nil || asp.cfg.ID == sgp.cfg.ID || cfg.Depth < 1 || cfg.Depth > 65536 {
		return nil, ErrConfig
	}
	r := cfg.Route
	if !r.Scope.RoutingContext.Present() || r.OPC > 0x3fff || r.DPC > 0x3fff || r.OPC == r.DPC || r.NI > 3 {
		return nil, ErrConfig
	}
	limit, err := sigtran.MaxPayload(r.Called, r.Calling)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrConfig, err)
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	unlock := lockPair(asp, sgp)
	err = checkLoopbackNodes(asp, sgp)
	unlock()
	if err != nil {
		return nil, err
	}
	// Avoid triggering module autoload by opening a probe socket.
	if _, err := os.Stat("/proc/net/sctp/assocs"); err != nil {
		return nil, fmt.Errorf("%w: Linux SCTP not registered or procfs unavailable: %w", ErrTransport, err)
	}
	p, err := openSIGTRANPair(ctx, r, asp.cfg.ID, sgp.cfg.ID)
	if err != nil {
		return nil, err
	}
	unlock = lockPair(asp, sgp)
	err = checkLoopbackNodes(asp, sgp)
	if err == nil {
		err = p.ctx.Err()
	}
	var first uint64
	if err == nil {
		first, err = generations.reserve(2)
	}
	if err != nil {
		unlock()
		p.close()
		return nil, err
	}
	l := &SIGTRANLoopback{pair: p}
	// Monitor only an admitted generation. Register it before either
	// worker can initiate shutdown and wait for it.
	p.monitor.Go(p.watch)
	l.asp = asp.attachTransportLocked(p.asp.path, cfg.Depth, cfg.Capabilities, &p.asp, limit, first)
	l.sgp = sgp.attachTransportLocked(p.sgp.path, cfg.Depth, cfg.Capabilities, &p.sgp, limit, first+1)
	unlock()
	return l, nil
}

func checkLoopbackNodes(asp, sgp *Node) error {
	if asp.stopped() || sgp.stopped() {
		return ErrClosed
	}
	if asp.aliasInUseLocked(sgp.cfg.ID) || sgp.aliasInUseLocked(asp.cfg.ID) {
		return ErrConfig
	}
	return nil
}

type sigtranPair struct {
	ctx      context.Context
	cancel   context.CancelFunc
	close    func()
	monitor  sync.WaitGroup
	key      m3ua.ASKey
	asp, sgp sigtranDriver
	notices  atomic.Uint64
}

func openSIGTRANPair(ctx context.Context, route sigtran.Route, aspID, sgpID string) (*sigtranPair, error) {
	p := &sigtranPair{}
	p.ctx, p.cancel = context.WithCancel(ctx)
	p.key = sigtranKey(route.Scope)
	p.close = sync.OnceFunc(func() {
		p.cancel()
		p.monitor.Wait()
		// Endpoint.Close owns its listeners and associations, including
		// partially established ones. Neither endpoint waits on mapkit.
		if p.asp.endpoint != nil {
			_ = p.asp.endpoint.Close()
		}
		if p.sgp.endpoint != nil {
			_ = p.sgp.endpoint.Close()
		}
	})
	if err := p.establish(route, aspID, sgpID); err != nil {
		p.close()
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, fmt.Errorf("%w: SIGTRAN loopback: %w", ErrTransport, err)
	}
	return p, nil
}

func sigtranKey(scope sigtran.Scope) (key m3ua.ASKey) {
	key.NetworkAppearance, key.NetworkAppearanceSet = scope.NetworkAppearance.Get()
	key.RoutingContext, key.RoutingContextSet = scope.RoutingContext.Get()
	return key
}

func newM3UAEndpoint(role SIGTRANRole, key m3ua.ASKey) (*m3ua.Endpoint, error) {
	congestion := m3ua.CongestionConfig{Default: m3ua.CongestionProfile{
		Method: m3ua.CongestionNationalWithoutPriorities, MaxLevel: 3,
	}}
	if role == sigtranIPSP {
		return m3ua.NewEndpoint(m3ua.EndpointConfig{Role: m3ua.RoleIPSP, Congestion: &congestion})
	}
	if role == SIGTRANSGP {
		return m3ua.NewEndpoint(m3ua.EndpointConfig{Role: m3ua.RoleSGP, Congestion: &congestion})
	}
	inventory := &m3ua.ASPConfig{SignallingGateways: []m3ua.SignallingGatewayConfig{{
		ID: "sg", SGPs: []m3ua.SignallingGatewayProcessConfig{{
			ID: "sgp", ApplicationServers: []m3ua.RemoteASConfig{{ID: "map", ASKey: &key}},
		}},
	}}}
	return m3ua.NewEndpoint(m3ua.EndpointConfig{Role: m3ua.RoleASP, ASP: inventory, Congestion: &congestion})
}

func sigtranAssociation(role SIGTRANRole, key m3ua.ASKey) *m3ua.AssociationConfig {
	cfg := m3ua.NewAssociationConfig().SetApplicationServers(m3ua.ASConfig{ASKey: key, TrafficMode: params.TrafficModeLoadshare})
	if role == SIGTRANASP {
		cfg.SetASPIdentifier(1)
		cfg.PeerSGP = &m3ua.SGPIdentity{SignallingGateway: "sg", SignallingGatewayProcess: "sgp"}
	}
	return cfg
}

func (p *sigtranPair) establish(route sigtran.Route, aspID, sgpID string) error {
	var err error
	p.sgp.endpoint, err = newM3UAEndpoint(SIGTRANSGP, p.key)
	if err != nil {
		return err
	}
	p.asp.endpoint, err = newM3UAEndpoint(SIGTRANASP, p.key)
	if err != nil {
		return err
	}
	local := &sctp.Addr{IPs: []netip.Addr{netip.MustParseAddr("127.0.0.1")}}
	listen := m3ua.NewListenerConfig(sigtranAssociation(SIGTRANSGP, p.key))
	listener, err := p.sgp.endpoint.Listen("m3ua4", local, listen)
	if err != nil {
		return fmt.Errorf("listen: %w", err)
	}
	// Accept can block before it starts observing the lifetime context.
	// Close the listener on a failed dial and always join this goroutine.
	accepted := make(chan error, 1)
	go func() {
		var acceptErr error
		p.sgp.assoc, acceptErr = listener.Accept(p.ctx)
		accepted <- acceptErr
	}()
	dial := sigtranAssociation(SIGTRANASP, p.key)
	p.asp.assoc, err = p.asp.endpoint.Dial(p.ctx, "m3ua4", local, listener.Addr().(*sctp.Addr), dial)
	if err != nil {
		_ = listener.Close()
		<-accepted
		return fmt.Errorf("dial: %w", err)
	}
	if err = <-accepted; err != nil {
		return fmt.Errorf("accept: %w", err)
	}
	// Check the ephemeral port pair too. Another local process must
	// never become the peer of a successfully returned loopback link.
	if p.asp.assoc.LocalAddr().String() != p.sgp.assoc.RemoteAddr().String() ||
		p.sgp.assoc.LocalAddr().String() != p.asp.assoc.RemoteAddr().String() {
		return sigtran.ErrRoute
	}
	reverse := route
	reverse.OPC, reverse.DPC = route.DPC, route.OPC
	reverse.Called, reverse.Calling = route.Calling, route.Called
	p.asp.bind(p, sgpID, route, reverse)
	p.sgp.bind(p, aspID, reverse, route)
	return p.activate()
}

type sigtranDriver struct {
	routes    *bindingTable
	smsc      *smscWriter
	ctx       context.Context
	key       m3ua.ASKey
	usable    func() bool
	close     func()
	notices   *atomic.Uint64
	inStreams uint16
	endpoint  *m3ua.Endpoint
	assoc     *m3ua.Association
	path      link.Path
	out, in   sigtran.Route
}

func (d *sigtranDriver) bind(pair *sigtranPair, remote string, out, in sigtran.Route) {
	d.ctx, d.key, d.out, d.in = pair.ctx, pair.key, out, in
	d.usable, d.close, d.notices = pair.usable, pair.close, &pair.notices
	d.path = link.Path{Remote: remote, Route: "map", Association: uint64(d.assoc.ID()), Epoch: d.assoc.Epoch()}
}

func (d *sigtranDriver) Close() error { d.close(); return nil }

func (p *sigtranPair) watch() {
	defer p.cancel()
	ticker := time.NewTicker(20 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-p.ctx.Done():
			return
		case <-p.asp.assoc.Done():
			return
		case <-p.sgp.assoc.Done():
			return
		case <-ticker.C:
			if !p.usable() {
				return
			}
		}
	}
}
