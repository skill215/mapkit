// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Synthetic SRI-SM caller and typed handler over an opt-in Linux SIGTRAN loopback.
// SPDX-AI-Date: 2026-12-17

//go:build linux && mapkit_sctp

// Command loopback exchanges synthetic SRI-SM traffic on an isolated Linux kernel.
package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/skill215/mapkit"
	"github.com/skill215/mapkit/sigtran"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	if os.Getenv("MAPKIT_SCTP_LOOPBACK") != "1" {
		return errors.New("enable MAPKIT_SCTP_LOOPBACK=1 only on an isolated Linux kernel with SCTP registered")
	}
	gateway, err := mapkit.NewNode(mapkit.Config{ID: "gateway"})
	if err != nil {
		return err
	}
	defer gateway.Close()
	hlr, err := mapkit.NewNode(mapkit.Config{ID: "hlr"})
	if err != nil {
		return err
	}
	defer hlr.Close()
	life, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	route := sigtran.Route{
		OPC: 11, DPC: 22, NI: 2,
		Scope:   sigtran.Scope{RoutingContext: mapkit.Some(uint32(1))},
		Calling: sigtran.Address{SSN: 8, PointCode: mapkit.Some(uint16(11))},
		Called:  sigtran.Address{SSN: 6, PointCode: mapkit.Some(uint16(22))},
	}
	pair, err := mapkit.ConnectSIGTRANLoopback(life, gateway, hlr, mapkit.SIGTRANLoopbackConfig{Route: route, Depth: 8})
	if err != nil {
		return err
	}
	defer pair.Close()
	s := pair.Status()
	fmt.Printf("SCTP established=%t, AS active=%t, destination available=%t\n", s.SCTPEstablished, s.ASActive, s.DestinationAvailable)

	// Subscriber policy belongs to the application on either transport.
	result := mapkit.SRISMResult{IMSI: "001010000000042", NetworkNodeNumber: "99900003"}
	serve, stop := context.WithCancel(life)
	finished := make(chan error, 1)
	go func() {
		finished <- hlr.Serve(serve, mapkit.Handlers{OnSRISM: func(ctx context.Context, in *mapkit.SRISMInbound) error {
			if in.Info().PeerID != "gateway" || in.Request().MSISDN != "99900001234" {
				return in.ReturnError(ctx, mapkit.UnknownSubscriber{})
			}
			if err := in.Continue(ctx); err != nil {
				return err
			}
			return in.Respond(ctx, result)
		}})
	}()
	peer, _ := pair.Peers()
	reply, err := peer.SendRoutingInfoForSM(life, mapkit.SRISMRequest{MSISDN: "99900001234", ServiceCentreAddress: "99900002"})
	stop()
	if serveErr := <-finished; serveErr != nil && !errors.Is(serveErr, context.Canceled) {
		return serveErr
	}
	if err != nil {
		return err
	}
	if reply != result {
		return errors.New("unexpected SRI-SM result")
	}
	fmt.Println("SRI-SM verified over Linux SIGTRAN loopback")
	return nil
}
