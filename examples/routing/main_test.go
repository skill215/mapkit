// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Application route checks for ambiguous numbers, indications and incomplete data.
// SPDX-AI-Date: 2026-12-16

package main

import (
	"bytes"
	"testing"

	"github.com/skill215/mapkit"
)

func TestRoutingExample(t *testing.T) {
	var out bytes.Buffer
	if err := run(&out); err != nil || out.String() != "unresolved\nconfigured MSC\n" {
		t.Fatal(out.String(), err)
	}
}

func TestUnapprovedRoutes(t *testing.T) {
	p := new(mapkit.Peer)
	route := mscRoute{p, mapkit.Address{Digits: "123"}}
	req := mapkit.SRISMRequest{SMSFSupport: true}
	base := mapkit.SRISMResult{NetworkNodeNumber: "123", IMSI: "001010"}
	if !route.permits(p, req, base) || route.permits(new(mapkit.Peer), req, base) {
		t.Fatal("wrong peer")
	}
	info := req
	info.DeliveryNotIntended = mapkit.Some(mapkit.OnlyIMSIRequested)
	if route.permits(p, info, base) {
		t.Fatal("information only")
	}
	national, err := mapkit.NewAddressType(2, 1)
	if err != nil {
		t.Fatal(err)
	}
	for _, mutate := range []func(*mapkit.SRISMResult){
		func(r *mapkit.SRISMResult) { r.NetworkNodeType = national },
		func(r *mapkit.SRISMResult) { r.NetworkNodeNumber = "124" },
		func(r *mapkit.SRISMResult) { r.Indicator = mapkit.SMSF3GPPNode },
		func(r *mapkit.SRISMResult) { r.Indicator = mapkit.IMSNode },
		func(r *mapkit.SRISMResult) { r.LocationExtensions.Ignored = true },
		func(r *mapkit.SRISMResult) {
			r.AdditionalNumber = mapkit.Some(mapkit.AdditionalNumber{Kind: mapkit.MSCNumber, Address: route.msc})
		},
		func(r *mapkit.SRISMResult) {
			r.NetworkNodeDiameter = mapkit.Some(mapkit.DiameterAddress{Name: "a.example", Realm: "b.example"})
		},
	} {
		r := base
		mutate(&r)
		if route.permits(p, req, r) {
			t.Fatal("ambiguous route approved")
		}
	}
}
