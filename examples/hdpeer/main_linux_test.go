// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Socket-free peer and permission checks with synthetic settings.
// SPDX-AI-Date: 2026-12-19

//go:build linux && mapkit_sctp

package main

import (
	"context"
	"strings"
	"testing"

	"github.com/skill215/mapkit"
)

const sample = `{"Local":"10.0.0.1:2905","Remote":"10.0.0.2:2905","LocalPC":11,"RemotePC":22,"NI":2,"RC":0}`

func TestManagementOnly(t *testing.T) {
	n, err := mapkit.NewNode(mapkit.Config{ID: "observer"})
	if err != nil {
		t.Fatal(err)
	}
	defer n.Close()
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	for _, na := range []string{"", `,"NA":0`, `,"NA":7`} {
		c, err := config(strings.NewReader(strings.TrimSuffix(sample, "}") + na + "}"))
		if err != nil {
			t.Fatal(err)
		}
		b := c.Bindings[0]
		if b.Originate == nil || len(b.Originate) != 0 || b.Receive == nil || len(b.Receive) != 0 {
			t.Fatal("procedure enabled")
		}
		if c.Mode != mapkit.SIGTRANListen || c.Profile != mapkit.AssociationIPSPSingle || c.Up != mapkit.InitiateLocally || c.Active != mapkit.InitiateLocally {
			t.Fatal("unexpected role")
		}
		rc, ok := b.Inbound.Scope.RoutingContext.Get()
		if !ok || rc != 0 || b.Inbound.Scope != b.Outbound.Scope || b.Inbound.Scope.NetworkAppearance.Present() != (na != "") {
			t.Fatal("scope changed")
		}
		if a, err := mapkit.OpenAssociation(ctx, n, c); a != nil || err != context.Canceled {
			t.Fatal(a, err)
		}
	}
}

func TestRejectUnpinned(t *testing.T) {
	for _, s := range []string{
		strings.Replace(sample, `,"RC":0`, "", 1),
		strings.Replace(sample, `"RC":0`, `"RC":null`, 1),
		strings.Replace(sample, "10.0.0.2", "10.0.0.1", 1),
		strings.Replace(sample, "10.0.0.2", "192.0.2.1", 1),
		strings.Replace(sample, "10.0.0.2:2905", "10.0.0.2:0", 1),
		strings.Replace(sample, `"NI":2`, `"NI":4`, 1),
		strings.Replace(sample, `"RemotePC":22`, `"RemotePC":16384`, 1),
		strings.Replace(sample, `"LocalPC":11`, `"LocalPC":22`, 1),
		strings.Replace(sample, `"NI":2`, `"NI":2,"send":true`, 1),
		sample + "{}",
	} {
		if _, err := config(strings.NewReader(s)); err != mapkit.ErrConfig {
			t.Fatal("unexpected admission", err)
		}
	}
}
