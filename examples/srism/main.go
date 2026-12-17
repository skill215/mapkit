// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Self-contained application showing a direct routing result and a MAP error.
// SPDX-AI-Date: 2026-12-16

// Command srism runs a synthetic, in-memory exchange using only public API.
package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/skill215/mapkit"
)

// lookup is application policy. Only the application knows these fixtures.
func lookup(ctx context.Context, in *mapkit.SRISMInbound) error {
	if in.Info().PeerID != "gmsc" || in.Request().MSISDN != "99900001234" {
		return in.ReturnError(ctx, mapkit.UnknownSubscriber{})
	}
	return in.Respond(ctx, mapkit.SRISMResult{
		IMSI:              "001010000000042",
		NetworkNodeNumber: "99900003",
	})
}

func run() error {
	gmsc, err := mapkit.NewNode(mapkit.Config{ID: "gmsc"})
	if err != nil {
		return err
	}
	defer gmsc.Close()
	hlr, err := mapkit.NewNode(mapkit.Config{ID: "hlr"})
	if err != nil {
		return err
	}
	defer hlr.Close()
	peer, _, err := mapkit.ConnectMemory(gmsc, hlr, 8)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	finished := make(chan error, 1)
	go func() {
		finished <- hlr.Serve(ctx, mapkit.Handlers{OnSRISM: lookup})
	}()
	queryErr := exercise(ctx, peer)
	cancel()
	if err := <-finished; !errors.Is(err, context.Canceled) {
		return err
	}
	return queryErr
}

func exercise(ctx context.Context, peer *mapkit.Peer) error {
	for _, number := range []string{"99900001234", "99900001235"} {
		reply, err := peer.SendRoutingInfoForSM(ctx, mapkit.SRISMRequest{
			MSISDN: number, Priority: true, ServiceCentreAddress: "99900002",
		})
		if err != nil {
			return err
		}
		switch v := reply.(type) {
		case mapkit.SRISMResult:
			if number != "99900001234" || v.IMSI != "001010000000042" || v.NetworkNodeNumber != "99900003" {
				return errors.New("unexpected route")
			}
			fmt.Println("SRI-SM result: IMSI and network node matched")
		case mapkit.UnknownSubscriber:
			if number != "99900001235" {
				return errors.New("unexpected subscriber error")
			}
			fmt.Println("SRI-SM error: unknownSubscriber")
		default:
			return fmt.Errorf("unexpected reply %T", v)
		}
	}
	return nil
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
