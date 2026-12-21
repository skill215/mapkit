// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Static associations, binding selection, IPSP initiation, directional DATA RC opt-in and readiness.
// SPDX-AI-Date: 2026-12-21

//go:build linux && mapkit_sctp

package mapkit

import (
	"context"
	"net/netip"
	"time"

	"github.com/skill215/mapkit/sigtran"
)

// AssociationProfile identifies the local M3UA function and exchange model.
type AssociationProfile uint8

const (
	AssociationASP AssociationProfile = iota + 1
	AssociationSGP
	AssociationIPSPSingle
)

// Initiator selects the sender of one IPSP management request.
type Initiator uint8

const (
	InitiateLocally Initiator = iota + 1
	InitiateRemotely
)

// TrafficMode is the agreed mode for the static application server.
type TrafficMode uint8

const TrafficLoadshare TrafficMode = 1

// AssociationConfig provisions one endpoint with 1 to 256 bindings. Mode controls SCTP only.
// Set Up and Active for IPSP Single Exchange and leave both zero otherwise.
// Use TrafficLoadshare and a positive setup timeout for every profile.
type AssociationConfig struct {
	Profile       AssociationProfile
	Mode          SIGTRANMode
	Up, Active    Initiator
	TrafficMode   TrafficMode
	Local, Remote netip.AddrPort
	SetupTimeout  time.Duration
	Bindings      []BindingConfig
}

// BindingConfig identifies a fixed pair of wire routes. ID becomes Peer.ID().
// All three aliases are required. Each Depth is positive and their sum
// cannot exceed 65536. Nil lists permit all procedures, empty lists none.
// Zero limits inherit Node limits. MaxPending includes waits for End.
type BindingConfig struct {
	ID, LocalService, RemotePeer  string
	Inbound, Outbound             sigtran.Route
	Capabilities                  PeerCapabilities
	Originate, Receive            []Procedure
	Depth, MaxInbound, MaxPending int
}

// AssociationStatus is a local snapshot. Instance is assigned at publication
// and survives retirement. DataReady describes AS and stream availability.
// RouteEligible includes any required destination evidence.
type AssociationStatus struct {
	Instance                                 uint64
	Profile                                  AssociationProfile
	SCTPEstablished, ASActive                bool
	InboundStreams, OutboundStreams          uint16
	DataReady, RouteEligible, Ready, Retired bool
	BlockedBy                                SIGTRANBlock
	Notices, RejectedRoutes                  uint64
}

// Association owns an endpoint and its Peers. Closing any retires all.
// Use OpenAssociation, OpenAssociationWithSRISMProfiles or OpenIPSPWithDataRC.
// Methods are safe for concurrent use.
type Association struct {
	link    *SIGTRANLink
	profile AssociationProfile
}

// OpenAssociation validates and copies all bindings, reserves their IDs
// and starts asynchronous setup. ctx owns the entire lifetime. Address and
// scope rules follow OpenSIGTRAN. IPSP does not wait for an SG report.
func OpenAssociation(ctx context.Context, n *Node, cfg AssociationConfig) (*Association, error) {
	return openAssociation(ctx, n, cfg, newNativeEndpoint)
}

// OpenAssociationWithSRISMProfiles selects the Gateway v3 reply policy
// by binding ID, for both sending and receiving. Omitted IDs use SRISMLegacy.
// Unknown IDs and unsupported profiles fail before any ID is reserved.
// The association retains no reference to profiles.
func OpenAssociationWithSRISMProfiles(ctx context.Context, n *Node, cfg AssociationConfig, profiles map[string]SRISMProfile) (*Association, error) {
	return openAssociationWithProfiles(ctx, n, cfg, profiles, newNativeEndpoint)
}

// OpenIPSPWithDataRC opens a single IPSP AS with exact DATA routes.
// Only AssociationIPSPSingle is valid. An unset activationRC requires
// equal scopes with explicit RC, as in OpenAssociation. On those routes
// a supplied activationRC must equal the route RC.
//
// With Some(uint32(0)) and explicit NA 8 both ways, every binding may
// instead omit inbound RC and either send explicit RC 0 or omit outbound
// RC. All bindings must use the same pair. The routes describe actual
// DATA parameters, including replies. Profiles follow
// OpenAssociationWithSRISMProfiles. Nil keeps legacy SRI-SM replies.
//
// ctx owns the association. Canceling a Call cannot retract queued
// DATA. With outbound RC omitted, a stalled submission triggers
// association retirement after five seconds. Cleanup can take longer.
// No frame is replayed. Wait for Done before reusing binding IDs.
func OpenIPSPWithDataRC(ctx context.Context, n *Node, cfg AssociationConfig, activationRC Optional[uint32], profiles map[string]SRISMProfile) (*Association, error) {
	if cfg.Profile != AssociationIPSPSingle {
		return nil, ErrConfig
	}
	return openAssociationWithDataRC(ctx, n, cfg, activationRC, profiles, newNativeEndpoint)
}

// OpenIPSPWithInterop opens one IPSP Single Exchange association with
// the directional DATA rules of OpenIPSPWithDataRC. Profiles apply to
// Gateway v3 only. Both ID-keyed maps are copied before registration.
func OpenIPSPWithInterop(ctx context.Context, n *Node, cfg AssociationConfig, activationRC Optional[uint32], profiles map[string]SRISMProfile, policies map[string]InteropPolicy) (*Association, error) {
	if cfg.Profile != AssociationIPSPSingle {
		return nil, ErrConfig
	}
	return openAssociationWithInterop(ctx, n, cfg, activationRC, profiles, policies, newNativeEndpoint)
}

// This role is private to the association constructors. OpenSIGTRAN retains the
// original closed set of roles even for callers using numeric literals.
const sigtranIPSP SIGTRANRole = 3

type ipspPolicy struct {
	up, active   Initiator
	activationRC Optional[uint32]
}

func openAssociation(ctx context.Context, n *Node, c AssociationConfig, factory endpointFactory) (*Association, error) {
	return openAssociationWithProfiles(ctx, n, c, nil, factory)
}

func openAssociationWithProfiles(ctx context.Context, n *Node, c AssociationConfig, profiles map[string]SRISMProfile, factory endpointFactory) (*Association, error) {
	return openAssociationWithDataRC(ctx, n, c, Optional[uint32]{}, profiles, factory)
}

// Only IPSP constructors can supply an independent activation RC.
func openAssociationWithDataRC(ctx context.Context, n *Node, c AssociationConfig, activationRC Optional[uint32], profiles map[string]SRISMProfile, factory endpointFactory) (*Association, error) {
	return openAssociationWithInterop(ctx, n, c, activationRC, profiles, nil, factory)
}

func openAssociationWithInterop(ctx context.Context, n *Node, c AssociationConfig, activationRC Optional[uint32], profiles map[string]SRISMProfile, policies map[string]InteropPolicy, factory endpointFactory) (*Association, error) {
	if len(c.Bindings) == 0 || c.TrafficMode != TrafficLoadshare {
		return nil, ErrConfig
	}
	b := c.Bindings[0]
	cfg := SIGTRANConfig{PeerID: b.ID, Mode: c.Mode, Local: c.Local, Remote: c.Remote,
		Inbound: b.Inbound, Outbound: b.Outbound, Depth: b.Depth, SetupTimeout: c.SetupTimeout, Capabilities: b.Capabilities}
	switch c.Profile {
	case AssociationASP, AssociationSGP:
		if c.Up != 0 || c.Active != 0 {
			return nil, ErrConfig
		}
		cfg.Role = SIGTRANASP
		if c.Profile == AssociationSGP {
			cfg.Role = SIGTRANSGP
		}
	case AssociationIPSPSingle:
		valid := func(i Initiator) bool { return i == InitiateLocally || i == InitiateRemotely }
		if !valid(c.Up) || !valid(c.Active) {
			return nil, ErrConfig
		}
		cfg.Role = sigtranIPSP
	default:
		return nil, ErrConfig
	}
	policy := ipspPolicy{up: c.Up, active: c.Active, activationRC: activationRC}
	l, err := openEndpoint(ctx, n, cfg, policy, c.Bindings, profiles, policies, factory)
	if err != nil {
		return nil, err
	}
	return &Association{link: l, profile: c.Profile}, nil
}

// LocalAddr returns the last observed local address, including after close.
func (a *Association) LocalAddr() (netip.AddrPort, bool) { return a.link.LocalAddr() }

// WaitReady waits for publication or retirement. Canceling the wait leaves the endpoint running.
func (a *Association) WaitReady(ctx context.Context) error { return a.link.WaitReady(ctx) }

// Peer resolves a provisioned ID. An unknown ID returns ErrConfig.
// During setup the known ID returns ErrNotReady.
func (a *Association) Peer(bindingID string) (*Peer, error) {
	i, ok := a.link.evidence.routes.ids[bindingID]
	if !ok {
		return nil, ErrConfig
	}
	return a.link.peerAt(i)
}

// Status returns the latest local evidence without performing I/O.
func (a *Association) Status() AssociationStatus {
	l := a.link
	s := l.Status()
	v := AssociationStatus{Instance: s.Generation, Profile: a.profile, SCTPEstablished: s.SCTPEstablished,
		ASActive: s.ASActive, Ready: s.Ready, Retired: s.Retired, BlockedBy: s.BlockedBy,
		Notices: s.Notices, RejectedRoutes: s.RejectedRoutes}
	if streams := l.evidence.streams.Load(); s.SCTPEstablished && streams != nil {
		v.InboundStreams, v.OutboundStreams = streams.in, streams.out
		v.DataReady = s.ASActive && v.InboundStreams >= 2 && v.OutboundStreams >= 2
		v.RouteEligible = v.DataReady && s.RouteBound && s.BlockedBy == SIGTRANUnblocked
	}
	return v
}

// Withdraw sends a scoped DUNA and closes a ready SGP. Other profiles return ErrConfig.
func (a *Association) Withdraw(ctx context.Context) error { return a.link.Withdraw(ctx) }

// Done closes after workers exit and all binding IDs can be reused.
func (a *Association) Done() <-chan struct{} { return a.link.Done() }

// Err returns the first terminal failure or nil on orderly close.
func (a *Association) Err() error { return a.link.Err() }

// Close stops admission and joins all owned work. A ready IPSP attempts
// orderly shutdown for up to one second within the configured setup budget.
func (a *Association) Close() { a.link.Close() }
