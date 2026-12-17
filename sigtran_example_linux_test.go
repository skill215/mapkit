// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Standalone ASP lifecycle and socket-free examples of both SCTP orientations.
// SPDX-AI-Date: 2026-12-17

//go:build linux && mapkit_sctp

package mapkit_test

import (
	"context"
	"fmt"
	"net/netip"
	"time"

	"github.com/skill215/mapkit"
	"github.com/skill215/mapkit/sigtran"
)

// Configure the two processes independently. Here G listens as the ASP
// and H dials as the SGP. Either Peer can initiate a MAP request.
func ExampleSIGTRANConfig() {
	scope := sigtran.Scope{RoutingContext: mapkit.Some(uint32(1))}
	g := sigtran.Address{SSN: 8, PointCode: mapkit.Some(uint16(11))}
	h := sigtran.Address{SSN: 6, PointCode: mapkit.Some(uint16(22))}
	gh := sigtran.Route{Scope: scope, OPC: 11, DPC: 22, NI: 2, Calling: g, Called: h}
	hg := sigtran.Route{Scope: scope, OPC: 22, DPC: 11, NI: 2, Calling: h, Called: g}
	listener := netip.MustParseAddrPort("127.0.0.1:2905")
	ephemeral := netip.MustParseAddrPort("127.0.0.1:0")

	asp := mapkit.SIGTRANConfig{
		PeerID: "H", Role: mapkit.SIGTRANASP, Mode: mapkit.SIGTRANListen,
		Local: listener, Remote: ephemeral, Outbound: gh, Inbound: hg,
		Depth: 32, SetupTimeout: 10 * time.Second,
	}
	sgp := mapkit.SIGTRANConfig{
		PeerID: "G", Role: mapkit.SIGTRANSGP, Mode: mapkit.SIGTRANDial,
		Local: ephemeral, Remote: listener, Outbound: hg, Inbound: gh,
		Depth: 32, SetupTimeout: 10 * time.Second,
	}
	// The SGP advertises its local service even when it dials.
	fmt.Println("SGP advertises", sgp.Inbound.DPC)
	fmt.Println("ASP requires", asp.Outbound.DPC)
	// Output:
	// SGP advertises 22
	// ASP requires 22
}

// This ASP expects a separately configured SGP on isolated Linux loopback.
// The SGP advertises point code 22. Both directions are provisioned.
func ExampleOpenSIGTRAN() {
	service, stop := context.WithCancel(context.Background())
	defer stop()
	n, err := mapkit.NewNode(mapkit.Config{ID: "G"})
	if err != nil {
		panic(err)
	}
	defer n.Close()
	scope := sigtran.Scope{RoutingContext: mapkit.Some(uint32(1))}
	g := sigtran.Address{SSN: 8, PointCode: mapkit.Some(uint16(11))}
	h := sigtran.Address{SSN: 6, PointCode: mapkit.Some(uint16(22))}
	l, err := mapkit.OpenSIGTRAN(service, n, mapkit.SIGTRANConfig{
		PeerID: "H", Role: mapkit.SIGTRANASP, Mode: mapkit.SIGTRANDial,
		Local:    netip.MustParseAddrPort("127.0.0.1:0"),
		Remote:   netip.MustParseAddrPort("127.0.0.1:2905"),
		Outbound: sigtran.Route{Scope: scope, OPC: 11, DPC: 22, NI: 2, Calling: g, Called: h},
		Inbound:  sigtran.Route{Scope: scope, OPC: 22, DPC: 11, NI: 2, Calling: h, Called: g},
		Depth:    32, SetupTimeout: 10 * time.Second,
	})
	if err != nil {
		panic(err)
	}
	defer l.Close()

	wait, cancelWait := context.WithTimeout(service, 5*time.Second)
	err = l.WaitReady(wait)
	cancelWait()
	if err != nil {
		fmt.Println("readiness", l.Status().BlockedBy, err)
		return
	}
	p, err := l.Peer()
	if err != nil {
		fmt.Println(err)
		return
	}
	call, err := p.StartSRISM(service, mapkit.SRISMRequest{
		MSISDN: "99900001234", ServiceCentreAddress: "99900002",
	})
	if err != nil {
		fmt.Println(err)
		return
	}
	info := call.Info()
	fmt.Println("generation", info.Generation, "queued", info.BeginEnqueued)
	out := <-call.Done()
	fmt.Printf("reply %T, error %v\n", out.Reply, out.Err)
}
