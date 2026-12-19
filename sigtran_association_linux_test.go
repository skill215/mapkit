// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Public contract for K9, configuration rejection and compatibility.
// SPDX-AI-Date: 2026-12-18

//go:build linux && mapkit_sctp

package mapkit_test

import (
	"context"
	"fmt"
	"net/netip"
	"testing"
	"time"

	"github.com/skill215/mapkit"
	"github.com/skill215/mapkit/sigtran"
)

var _ func(context.Context, *mapkit.Node, mapkit.AssociationConfig) (*mapkit.Association, error) = mapkit.OpenAssociation
var _ interface {
	LocalAddr() (netip.AddrPort, bool)
	WaitReady(context.Context) error
	Peer(string) (*mapkit.Peer, error)
	Status() mapkit.AssociationStatus
	Withdraw(context.Context) error
	Close()
	Done() <-chan struct{}
	Err() error
} = (*mapkit.Association)(nil)

func singleConfig() mapkit.AssociationConfig {
	addr := netip.MustParseAddrPort("127.0.0.1:0")
	a, b := sigtran.Address{SSN: 8, PointCode: mapkit.Some(uint16(11))}, sigtran.Address{SSN: 6, PointCode: mapkit.Some(uint16(22))}
	scope := sigtran.Scope{RoutingContext: mapkit.Some(uint32(0))}
	return mapkit.AssociationConfig{
		Profile: mapkit.AssociationIPSPSingle, Mode: mapkit.SIGTRANListen,
		Up: mapkit.InitiateLocally, Active: mapkit.InitiateRemotely, TrafficMode: mapkit.TrafficLoadshare,
		Local: addr, Remote: addr, SetupTimeout: 15 * time.Second,
		Bindings: []mapkit.BindingConfig{{ID: "route", LocalService: "A", RemotePeer: "B", Depth: 4,
			Inbound:  sigtran.Route{Scope: scope, OPC: 22, DPC: 11, NI: 2, Calling: b, Called: a},
			Outbound: sigtran.Route{Scope: scope, OPC: 11, DPC: 22, NI: 2, Calling: a, Called: b},
		}},
	}
}

func TestSIGTRANAssociationContract(t *testing.T) {
	n := node(t, mapkit.Config{ID: "A"})
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	check := func(c mapkit.AssociationConfig, want error) {
		t.Helper()
		if a, err := mapkit.OpenAssociation(ctx, n, c); a != nil || err != want {
			t.Fatal(a, err, want)
		}
	}
	for _, profile := range []mapkit.AssociationProfile{mapkit.AssociationIPSPSingle, mapkit.AssociationSGP, mapkit.AssociationASP} {
		c := singleConfig()
		c.Profile = profile
		if profile != mapkit.AssociationIPSPSingle {
			check(c, mapkit.ErrConfig)
			c.Up, c.Active = 0, 0
		}
		check(c, context.Canceled)
	}
	for name, change := range map[string]func(*mapkit.AssociationConfig){
		"profile":    func(c *mapkit.AssociationConfig) { c.Profile = 4 },
		"missing up": func(c *mapkit.AssociationConfig) { c.Up = 0 },
		"active":     func(c *mapkit.AssociationConfig) { c.Active = 3 },
		"mode":       func(c *mapkit.AssociationConfig) { c.Mode = 0 },
		"loadshare":  func(c *mapkit.AssociationConfig) { c.TrafficMode = 0 },
		"traffic":    func(c *mapkit.AssociationConfig) { c.TrafficMode = 2 },
		"empty":      func(c *mapkit.AssociationConfig) { c.Bindings = nil },
		"ambiguous": func(c *mapkit.AssociationConfig) {
			b := c.Bindings[0]
			b.ID = "other"
			c.Bindings = append(c.Bindings, b)
		},
		"local":  func(c *mapkit.AssociationConfig) { c.Bindings[0].LocalService = " " },
		"remote": func(c *mapkit.AssociationConfig) { c.Bindings[0].RemotePeer = "" },
		"alias":  func(c *mapkit.AssociationConfig) { c.Bindings[0].ID = "A" },
		"rc absent": func(c *mapkit.AssociationConfig) {
			b := &c.Bindings[0]
			b.Inbound.Scope, b.Outbound.Scope = sigtran.Scope{}, sigtran.Scope{}
		},
		"rc mismatch": func(c *mapkit.AssociationConfig) {
			c.Bindings[0].Outbound.Scope.RoutingContext = mapkit.Some(uint32(1))
		},
		"na presence": func(c *mapkit.AssociationConfig) {
			c.Bindings[0].Inbound.Scope.NetworkAppearance = mapkit.Some(uint32(0))
		},
		"originate": func(c *mapkit.AssociationConfig) { c.Bindings[0].Originate = []mapkit.Procedure{0} },
		"receive": func(c *mapkit.AssociationConfig) {
			c.Bindings[0].Receive = []mapkit.Procedure{mapkit.GatewayV3SRISM, mapkit.GatewayV3SRISM}
		},
		"inbound quota": func(c *mapkit.AssociationConfig) { c.Bindings[0].MaxInbound = 65 },
		"pending quota": func(c *mapkit.AssociationConfig) { c.Bindings[0].MaxPending = -1 },
	} {
		t.Run(name, func(t *testing.T) {
			c := singleConfig()
			change(&c)
			if a, err := mapkit.OpenAssociation(ctx, n, c); a != nil || err != mapkit.ErrConfig {
				t.Fatal(a, err)
			}
		})
	}
	c := singleConfig()
	b := c.Bindings[0]
	old := mapkit.SIGTRANConfig{Role: 3, Mode: c.Mode, PeerID: b.ID, Local: c.Local, Remote: c.Remote, Depth: b.Depth, Inbound: b.Inbound, Outbound: b.Outbound, SetupTimeout: c.SetupTimeout}
	if l, err := mapkit.OpenSIGTRAN(ctx, n, old); l != nil || err != mapkit.ErrConfig {
		t.Fatal("legacy role widened", l, err)
	}
}

// This listener initiates both management exchanges. Its dialer selects
// InitiateRemotely for both, with the same scope and complementary paths.
// Run only on an isolated Linux kernel with SCTP and that peer present.
func ExampleOpenAssociation() {
	n, err := mapkit.NewNode(mapkit.Config{ID: "gateway"})
	if err != nil {
		panic(err)
	}
	defer n.Close()
	scope := sigtran.Scope{RoutingContext: mapkit.Some(uint32(1)), NetworkAppearance: mapkit.Some(uint32(0))}
	here := sigtran.Address{SSN: 8, PointCode: mapkit.Some(uint16(11))}
	there := sigtran.Address{SSN: 6, PointCode: mapkit.Some(uint16(22))}
	ctx := context.Background()
	a, err := mapkit.OpenAssociation(ctx, n, mapkit.AssociationConfig{
		Profile: mapkit.AssociationIPSPSingle, Mode: mapkit.SIGTRANListen,
		Up: mapkit.InitiateLocally, Active: mapkit.InitiateLocally,
		TrafficMode: mapkit.TrafficLoadshare, SetupTimeout: 10 * time.Second,
		Local: netip.MustParseAddrPort("127.0.0.1:2905"), Remote: netip.MustParseAddrPort("127.0.0.1:0"),
		Bindings: []mapkit.BindingConfig{{
			ID: "home", LocalService: "gmsc", RemotePeer: "hlr", Depth: 32,
			Inbound:  sigtran.Route{Scope: scope, OPC: 22, DPC: 11, NI: 2, Calling: there, Called: here},
			Outbound: sigtran.Route{Scope: scope, OPC: 11, DPC: 22, NI: 2, Calling: here, Called: there},
		}},
	})
	if err != nil {
		panic(err)
	}
	defer a.Close()
	if err := a.WaitReady(ctx); err != nil {
		panic(err)
	}
	peer, err := a.Peer("home")
	if err != nil {
		panic(err)
	}
	fmt.Println(peer.ID(), a.Status().Instance)
}
