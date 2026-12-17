// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Application-owned MSC route selection after a synthetic SRI-SM exchange.
// SPDX-AI-Date: 2026-12-16

// Command routing illustrates a conservative mapsim-style policy.
// It issues no MT operation.
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/skill215/mapkit"
)

// This application has independently established a peer's SMSF capability
// and configured the MSC address for peers using explicit SMSF fields.
type mscRoute struct {
	hlr *mapkit.Peer
	msc mapkit.Address
}

func (route mscRoute) permits(peer *mapkit.Peer, req mapkit.SRISMRequest, result mapkit.SRISMResult) bool {
	return peer != nil && route.hlr == peer && req.SMSFSupport &&
		!req.DeliveryNotIntended.Present() && !req.Extensions.Ignored &&
		result.RoutingForm() == mapkit.RoutingUnqualified &&
		route.msc.Digits == result.NetworkNodeNumber && route.msc.Type == result.NetworkNodeType
}

func run(w io.Writer) error {
	client, err := mapkit.NewNode(mapkit.Config{ID: "gmsc"})
	if err != nil {
		return err
	}
	defer client.Close()
	hlr, err := mapkit.NewNode(mapkit.Config{ID: "hlr"})
	if err != nil {
		return err
	}
	defer hlr.Close()
	peer, _, err := mapkit.ConnectMemory(client, hlr, 4)
	if err != nil {
		return err
	}
	route := mscRoute{hlr: peer, msc: mapkit.Address{Digits: "99900003"}}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	for _, offer := range []bool{false, true} {
		req := mapkit.SRISMRequest{
			MSISDN: "99900001234", ServiceCentreAddress: "99900002",
			SMRPMTI: mapkit.Some(mapkit.SMSDeliver), SMSFSupport: offer,
		}
		done, err := peer.SubmitSRISM(ctx, req)
		if err != nil {
			return err
		}
		raw, err := hlr.Receive(ctx)
		if err != nil {
			return err
		}
		in, ok := raw.(*mapkit.SRISMInbound)
		if !ok {
			return errors.New("unexpected operation")
		}
		// Without explicit SMSF support the scenario returns a legacy
		// SMSF in the primary slot. The MAP result parameters are identical.
		if err := in.Respond(ctx, mapkit.SRISMResult{
			IMSI: "001010000000042", NetworkNodeNumber: "99900003",
			LMSI: mapkit.Some([4]byte{}),
		}); err != nil {
			return err
		}
		out := <-done
		if out.Err != nil {
			return out.Err
		}
		result, ok := out.Reply.(mapkit.SRISMResult)
		if !ok {
			return errors.New("expected a routing result")
		}
		label := "unresolved"
		if route.permits(peer, req, result) {
			label = "configured MSC"
		}
		if _, err := fmt.Fprintln(w, label); err != nil {
			return err
		}
	}
	return nil
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
