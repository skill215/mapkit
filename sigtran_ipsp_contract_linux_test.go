// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: External caller checks for strict DATA routes on every existing constructor.
// SPDX-AI-Date: 2026-12-19

//go:build linux && mapkit_sctp

package mapkit_test

import (
	"context"
	"testing"

	"github.com/skill215/mapkit"
	"github.com/skill215/mapkit/sigtran"
)

// A valid configuration reaches the canceled context. Invalid routes must
// fail earlier. Neither outcome requires a socket or reserves an alias.
func checkDATAScopes(t *testing.T, check func(context.Context, *mapkit.Node, mapkit.AssociationConfig, []mapkit.Optional[uint32])) {
	t.Helper()
	n := node(t, mapkit.Config{ID: "H"})
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	rcs := []mapkit.Optional[uint32]{{}, mapkit.Some(uint32(0)), mapkit.Some(uint32(1)), mapkit.Some(^uint32(0))}
	var scopes []sigtran.Scope
	for _, rc := range rcs {
		for _, na := range []mapkit.Optional[uint32]{{}, mapkit.Some(uint32(0)), mapkit.Some(uint32(8)), mapkit.Some(uint32(9))} {
			scopes = append(scopes, sigtran.Scope{RoutingContext: rc, NetworkAppearance: na})
		}
	}
	for _, role := range []mapkit.AssociationProfile{mapkit.AssociationASP, mapkit.AssociationSGP, mapkit.AssociationIPSPSingle} {
		c := services("H", role == mapkit.AssociationIPSPSingle)
		c.Profile = role
		for _, in := range scopes {
			for _, out := range scopes {
				for i := range c.Bindings {
					c.Bindings[i].Inbound.Scope, c.Bindings[i].Outbound.Scope = in, out
				}
				check(ctx, n, c, rcs)
			}
		}
	}
	if n.Stats() != (mapkit.Stats{}) {
		t.Fatal(n.Stats())
	}
	for _, b := range services("H", true).Bindings {
		p, _, err := mapkit.ConnectMemory(n, node(t, mapkit.Config{ID: b.ID}), 1)
		if err != nil {
			t.Fatal("binding ID still reserved", b.ID, err)
		}
		p.Close()
	}
}

func TestSIGTRANStrictDATAScopes(t *testing.T) {
	profiles := map[string]mapkit.SRISMProfile{"home": mapkit.SRISMWithAbsentSubscriberSM, "alternate": mapkit.SRISMRequireAbsentIMSI}
	checkDATAScopes(t, func(ctx context.Context, n *mapkit.Node, c mapkit.AssociationConfig, _ []mapkit.Optional[uint32]) {
		b := c.Bindings[0]
		in, out := b.Inbound.Scope, b.Outbound.Scope
		want := mapkit.ErrConfig
		if in.RoutingContext.Present() && in == out {
			want = context.Canceled
		}
		if a, err := mapkit.OpenAssociation(ctx, n, c); a != nil || err != want {
			t.Fatal("OpenAssociation", c.Profile, in, out, a, err, want)
		}
		if a, err := mapkit.OpenAssociationWithSRISMProfiles(ctx, n, c, profiles); a != nil || err != want {
			t.Fatal("OpenAssociationWithSRISMProfiles", c.Profile, in, out, a, err, want)
		}
		// Role 3 must remain invalid even for otherwise strict routes.
		if c.Profile == mapkit.AssociationIPSPSingle {
			want = mapkit.ErrConfig
		}
		cfg := mapkit.SIGTRANConfig{Role: mapkit.SIGTRANRole(c.Profile), PeerID: b.ID, Depth: b.Depth,
			Mode: c.Mode, Local: c.Local, Remote: c.Remote, SetupTimeout: c.SetupTimeout, Inbound: b.Inbound, Outbound: b.Outbound}
		if l, err := mapkit.OpenSIGTRAN(ctx, n, cfg); l != nil || err != want {
			t.Fatal("OpenSIGTRAN", c.Profile, in, out, l, err, want)
		}
	})
}
