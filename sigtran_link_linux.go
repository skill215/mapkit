// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Public single-ended SIGTRAN configuration, reservations, observation and shutdown.
// SPDX-AI-Date: 2026-12-21

//go:build linux && mapkit_sctp

package mapkit

import (
	"context"
	"errors"
	"net/netip"
	"strings"
	"sync"
	"time"

	"github.com/skill215/mapkit/sigtran"
)

// ErrNotReady indicates that the link has not yet published a Peer.
var ErrNotReady = errors.New("mapkit: SIGTRAN link not ready")

// SIGTRANRole selects the local M3UA function independently of SCTP initiation.
type SIGTRANRole uint8

const (
	SIGTRANASP SIGTRANRole = iota + 1
	SIGTRANSGP
)

// SIGTRANMode selects the local SCTP initiation direction.
type SIGTRANMode uint8

const (
	SIGTRANDial SIGTRANMode = iota + 1
	SIGTRANListen
)

// SIGTRANConfig provisions one association to an authorized IPv4 peer.
// Local port zero requests an ephemeral port. Remote port zero permits any
// source port on the configured IP when listening. Supply both routes in
// their actual wire directions with the same explicit routing context.
type SIGTRANConfig struct {
	PeerID       string
	Role         SIGTRANRole
	Mode         SIGTRANMode
	Local        netip.AddrPort
	Remote       netip.AddrPort
	Inbound      sigtran.Route
	Outbound     sigtran.Route
	Depth        int           // Outbound queue slots, 1 to 65536.
	SetupTimeout time.Duration // Positive budget through readiness.
	Capabilities PeerCapabilities
}

// SIGTRANBlock identifies an unmet local prerequisite or the retirement cause.
type SIGTRANBlock uint8

const (
	SIGTRANUnblocked SIGTRANBlock = iota
	SIGTRANBlockedSCTP
	SIGTRANBlockedAS
	SIGTRANBlockedDestination
	SIGTRANBlockedRoute
	SIGTRANClosed
)

// SIGTRANLinkStatus contains local evidence. Generation is zero until
// attachment. RejectedRoutes mirrors the attached Peer's route mismatches.
type SIGTRANLinkStatus struct {
	Generation           uint64
	SCTPEstablished      bool
	ASActive             bool
	DestinationAvailable bool
	RouteBound           bool
	Ready                bool
	Retired              bool
	BlockedBy            SIGTRANBlock
	Notices              uint64
	RejectedRoutes       uint64
}

// SIGTRANLink owns one local endpoint. Use OpenSIGTRAN to construct it.
// Its methods are safe for concurrent use. A retired link never reconnects.
type SIGTRANLink struct {
	node      *Node
	cfg       SIGTRANConfig
	ctx       context.Context
	cancel    context.CancelFunc
	deadline  time.Time
	work      sync.WaitGroup
	evidence  linkEvidence
	published chan struct{}
	stopping  chan struct{}
	done      chan struct{}

	// All transitions and admission share node.mu. Never wait for I/O here.
	driver     endpointDriver
	local      netip.AddrPort
	status     SIGTRANLinkStatus
	conn       *connection
	ports      []bindingPort
	rejected   uint64
	rejections AssociationRejections
	attributed bool
	err        error
	stopped    bool
}

func (cfg SIGTRANConfig) validate(id string, scopes dataScopes) (inbound, outbound int, err error) {
	if strings.TrimSpace(cfg.PeerID) == "" || cfg.PeerID == id ||
		(cfg.Mode != SIGTRANDial && cfg.Mode != SIGTRANListen) ||
		cfg.Depth < 1 || cfg.Depth > 65536 || cfg.SetupTimeout <= 0 ||
		(cfg.Mode == SIGTRANDial && cfg.Remote.Port() == 0) ||
		cfg.Inbound.Scope != scopes.inbound || cfg.Outbound.Scope != scopes.outbound {
		return 0, 0, ErrConfig
	}
	for _, addr := range []netip.Addr{cfg.Local.Addr(), cfg.Remote.Addr()} {
		if !addr.Is4() || !(addr.IsLoopback() || addr.IsGlobalUnicast() || addr.IsLinkLocalUnicast()) {
			return 0, 0, ErrConfig
		}
	}
	if inbound, err = routeBudget(cfg.Inbound); err != nil {
		return 0, 0, err
	}
	outbound, err = routeBudget(cfg.Outbound)
	return inbound, outbound, err
}

func routeBudget(r sigtran.Route) (int, error) {
	if r.OPC > 0x3fff || r.DPC > 0x3fff || r.OPC == r.DPC || r.NI > 3 {
		return 0, ErrConfig
	}
	limit, err := sigtran.MaxPayload(r.Called, r.Calling)
	if err != nil {
		return 0, ErrConfig
	}
	return limit, nil
}

// OpenSIGTRAN validates the profile and reserves PeerID before starting
// asynchronous setup. ctx owns the entire lifetime. Use WaitReady before
// Peer and Close to join all work. Requires an already registered Linux
// SCTP stack. No automatic reconnect, replay or kernel module loading.
func OpenSIGTRAN(ctx context.Context, n *Node, cfg SIGTRANConfig) (*SIGTRANLink, error) {
	return openSIGTRAN(ctx, n, cfg, newNativeEndpoint)
}

func openSIGTRAN(ctx context.Context, n *Node, cfg SIGTRANConfig, factory endpointFactory) (*SIGTRANLink, error) {
	if cfg.Role != SIGTRANASP && cfg.Role != SIGTRANSGP {
		return nil, ErrConfig
	}
	return openEndpoint(ctx, n, cfg, ipspPolicy{}, nil, nil, nil, factory)
}

func openEndpoint(ctx context.Context, n *Node, cfg SIGTRANConfig, policy ipspPolicy, bindings []BindingConfig, profiles map[string]SRISMProfile, policies map[string]InteropPolicy, factory endpointFactory) (*SIGTRANLink, error) {
	if n == nil || ctx == nil {
		return nil, ErrConfig
	}
	// Only association constructors supply public aliases. A legacy SIGTRANLink
	// still uses the same route compiler without manufacturing attribution.
	attributed := bindings != nil
	if !attributed {
		bindings = []BindingConfig{{ID: cfg.PeerID, LocalService: cfg.PeerID, RemotePeer: cfg.PeerID,
			Inbound: cfg.Inbound, Outbound: cfg.Outbound, Depth: cfg.Depth, Capabilities: cfg.Capabilities}}
	}
	routes, err := compileBindings(n.cfg, cfg, policy.activationRC, bindings, profiles, policies)
	if err != nil {
		return nil, err
	}
	n.mu.Lock()
	defer n.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if n.stopped() {
		return nil, ErrClosed
	}
	for id := range routes.ids {
		if n.aliasInUseLocked(id) {
			return nil, ErrConfig
		}
	}
	l := &SIGTRANLink{cfg: cfg, node: n, attributed: attributed, deadline: time.Now().Add(cfg.SetupTimeout),
		published: make(chan struct{}), stopping: make(chan struct{}), done: make(chan struct{}),
		status: SIGTRANLinkStatus{BlockedBy: SIGTRANBlockedSCTP}}
	l.evidence.policy = policy
	l.evidence.routes = routes
	if !routes.scopes.outbound.RoutingContext.Present() {
		l.evidence.writeStalled = l.retireDriver
	}
	l.ctx, l.cancel = context.WithCancel(ctx)
	if n.reservations == nil {
		n.reservations = make(map[string]func())
	}
	stop := func() { l.stopLocked(nil, SIGTRANClosed) }
	for id := range routes.ids {
		n.reservations[id] = stop
	}
	n.links.Add(1)
	go l.serve(factory)
	return l, nil
}

// LocalAddr retains the last observed bind address, including after Close.
func (l *SIGTRANLink) LocalAddr() (netip.AddrPort, bool) {
	l.node.mu.Lock()
	defer l.node.mu.Unlock()
	return l.local, l.local.IsValid()
}

// WaitReady waits for admission or retirement. Canceling this wait does
// not stop the link. A successful wait cannot guarantee a later submission.
func (l *SIGTRANLink) WaitReady(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-l.published:
	case <-l.stopping:
	}
	_, err := l.Peer()
	return err
}

// Peer returns the current generation, ErrNotReady during setup, or the
// terminal error (ErrClosed on orderly shutdown).
func (l *SIGTRANLink) Peer() (*Peer, error) { return l.peerAt(0) }

func (l *SIGTRANLink) peerAt(i int) (*Peer, error) {
	l.node.mu.Lock()
	defer l.node.mu.Unlock()
	if l.status.Ready {
		return l.ports[i].peer, nil
	}
	if !l.status.Retired {
		return nil, ErrNotReady
	}
	if l.err != nil {
		return nil, l.err
	}
	return nil, ErrClosed
}

// Status returns a value snapshot without querying the driver.
func (l *SIGTRANLink) Status() SIGTRANLinkStatus {
	l.node.mu.Lock()
	defer l.node.mu.Unlock()
	s := l.status
	if !s.Retired && s.BlockedBy == SIGTRANBlockedSCTP && l.negotiatingIPSP() {
		s.SCTPEstablished = true
		s.BlockedBy = SIGTRANBlockedAS
	}
	s.Notices = l.evidence.notices.Load()
	s.RejectedRoutes = l.rejected
	if !l.attributed && len(l.ports) == 1 {
		s.RejectedRoutes = l.ports[0].peer.ingress.RouteMismatch
	}
	return s
}

// Done closes after all owned work exits and the alias is reusable.
func (l *SIGTRANLink) Done() <-chan struct{} { return l.done }

// Err retains the first terminal failure. It is nil on orderly close.
func (l *SIGTRANLink) Err() error {
	l.node.mu.Lock()
	defer l.node.mu.Unlock()
	return l.err
}

// Close interrupts setup, withdrawal and DATA I/O and joins the link.
func (l *SIGTRANLink) Close() {
	l.stop(nil, SIGTRANClosed)
	<-l.done
}

func (l *SIGTRANLink) stop(err error, layer SIGTRANBlock) {
	l.node.mu.Lock()
	defer l.node.mu.Unlock()
	l.stopLocked(err, layer)
}

// Subscribe can establish the SCTP evidence while Dial or Accept still waits.
func (l *SIGTRANLink) negotiatingIPSP() bool {
	return l.cfg.Role == sigtranIPSP && l.evidence.streams.Load() != nil
}

func (l *SIGTRANLink) stopLocked(err error, layer SIGTRANBlock) {
	if l.stopped {
		return
	}
	if layer == SIGTRANBlockedSCTP && l.conn == nil && !l.status.SCTPEstablished && l.negotiatingIPSP() {
		layer = SIGTRANBlockedAS
	}
	if err == ErrTransport && l.cfg.Role == sigtranIPSP {
		if loss := l.evidence.failure.Load(); loss != 0 {
			layer = SIGTRANBlock(loss)
		}
	}
	if cause := l.ctx.Err(); cause != nil {
		err, layer = cause, SIGTRANClosed
	}
	l.stopped, l.err = true, err
	l.retireLocked(layer)
	close(l.stopping)
}

// Withdrawal detaches the generation before sending DUNA. Keep the
// association and reservation until the report finishes or is interrupted.
func (l *SIGTRANLink) retireLocked(layer SIGTRANBlock) {
	if l.status.Ready {
		l.evidence.retired.Store(true)
		close(l.conn.done)
		for _, binding := range l.ports {
			binding.peer.retireLocked()
		}
	}
	l.status = SIGTRANLinkStatus{Generation: l.status.Generation, Retired: true, BlockedBy: layer}
}
