// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: External contract for the IPSP-only constructor and directional DATA RC.
// SPDX-AI-Date: 2026-12-21

//go:build linux && mapkit_sctp

package mapkit_test

import (
	"context"
	"testing"

	"github.com/skill215/mapkit"
	"github.com/skill215/mapkit/sigtran"
)

var _ func(context.Context, *mapkit.Node, mapkit.AssociationConfig, mapkit.Optional[uint32],
	map[string]mapkit.SRISMProfile) (*mapkit.Association, error) = mapkit.OpenIPSPWithDataRC

func TestSIGTRANIPSPOptIn(t *testing.T) {
	zero := mapkit.Some(uint32(0))
	omit := sigtran.Scope{NetworkAppearance: mapkit.Some(uint32(8))}
	explicit := sigtran.Scope{RoutingContext: zero, NetworkAppearance: omit.NetworkAppearance}
	profiles := map[string]mapkit.SRISMProfile{"home": mapkit.SRISMWithAbsentSubscriberSM, "alternate": mapkit.SRISMRequireAbsentIMSI}
	var total, valid int
	checkDATAScopes(t, func(ctx context.Context, n *mapkit.Node, c mapkit.AssociationConfig, rcs []mapkit.Optional[uint32]) {
		in, out := c.Bindings[0].Inbound.Scope, c.Bindings[0].Outbound.Scope
		for _, rc := range rcs {
			want := mapkit.ErrConfig
			if c.Profile == mapkit.AssociationIPSPSingle {
				switch {
				case in == out && in.RoutingContext.Present() && (!rc.Present() || rc == in.RoutingContext):
					want = context.Canceled
				case rc == zero && in == omit && out == explicit:
					want = context.Canceled
				case rc == zero && in == omit && out == omit:
					want = context.Canceled
				}
			}
			a, err := mapkit.OpenIPSPWithDataRC(ctx, n, c, rc, profiles)
			if a != nil || err != want {
				t.Fatalf("profile=%d in=%v out=%v activation=%v got (%v, %v), want (nil, %v)", c.Profile, in, out, rc, a, err, want)
			}
			if a, err := mapkit.OpenIPSPWithInterop(ctx, n, c, rc, profiles, nil); a != nil || err != want {
				t.Fatalf("interop changed RC admission: %v, want %v", err, want)
			}
			total++
			if err == context.Canceled {
				valid++
			}
		}
	})
	if total != 3072 || valid != 26 { // 12 strict pairs with derived or matching RC, plus two omissions
		t.Fatal(total, valid)
	}

	n := node(t, mapkit.Config{ID: "H"})
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	for name, out := range map[string]sigtran.Scope{"HLR-CS": explicit, "SMSC": omit} {
		t.Run(name, func(t *testing.T) {
			c := services("H", true)
			for i := range c.Bindings {
				c.Bindings[i].Inbound.Scope, c.Bindings[i].Outbound.Scope = omit, out
			}
			check := func(p map[string]mapkit.SRISMProfile, want error) {
				t.Helper()
				if a, err := mapkit.OpenIPSPWithDataRC(ctx, n, c, zero, p); a != nil || err != want {
					t.Fatal(p, a, err, want)
				}
			}
			check(nil, context.Canceled)
			check(map[string]mapkit.SRISMProfile{}, context.Canceled)
			check(map[string]mapkit.SRISMProfile{"home": mapkit.SRISMLegacy}, context.Canceled)
			check(map[string]mapkit.SRISMProfile{"unknown": mapkit.SRISMLegacy}, mapkit.ErrConfig)
			check(map[string]mapkit.SRISMProfile{"alternate": 255}, mapkit.ErrConfig)
			// Occupy only the last ID. An unsuccessful Open must leave
			// the first alias available on a live, uncanceled Node.
			occupied, _, err := mapkit.ConnectMemory(n, node(t, mapkit.Config{ID: "alternate"}), 1)
			if err != nil {
				t.Fatal(err)
			}
			defer occupied.Close()
			if a, err := mapkit.OpenIPSPWithDataRC(t.Context(), n, c, zero, profiles); err != mapkit.ErrConfig || a != nil {
				if a != nil {
					a.Close()
				}
				t.Fatal("late alias conflict", a, err)
			}
			free, _, err := mapkit.ConnectMemory(n, node(t, mapkit.Config{ID: "home"}), 1)
			if err != nil {
				t.Fatal("partial reservation", err)
			}
			free.Close()
			occupied.Close()
			last := &c.Bindings[len(c.Bindings)-1]
			last.Outbound.Scope = omit
			if out == omit {
				last.Outbound.Scope = explicit
			}
			check(profiles, mapkit.ErrConfig)
			last.Outbound.Scope = out
			last.Inbound.Scope = explicit
			check(profiles, mapkit.ErrConfig)
			last.Inbound.Scope = omit
			last.Originate = []mapkit.Procedure{0}
			check(profiles, mapkit.ErrConfig)
		})
	}
}
