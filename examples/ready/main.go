// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Synthetic VLR readiness and an application-triggered HLR alert.
// SPDX-AI-Date: 2026-12-16

// Command ready demonstrates the VLR to HLR ReadyForSM service and a
// separate HLR to SMS-IWMSC AlertServiceCentre dialogue under 3GPP
// TS 29.002 clauses 12.4, 12.5 and 17.6.5.
package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/skill215/mapkit"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

const subscriber = "001010000000042"

func run() error {
	vlr, err := mapkit.NewNode(mapkit.Config{ID: "vlr"})
	if err != nil {
		return err
	}
	defer vlr.Close()
	hlr, err := mapkit.NewNode(mapkit.Config{ID: "hlr"})
	if err != nil {
		return err
	}
	defer hlr.Close()
	iwmsc, err := mapkit.NewNode(mapkit.Config{ID: "sms-iwmsc"})
	if err != nil {
		return err
	}
	defer iwmsc.Close()
	toHLR, _, err := mapkit.ConnectMemory(vlr, hlr, 8)
	if err != nil {
		return err
	}
	toIWMSC, _, err := mapkit.ConnectMemory(hlr, iwmsc, 8)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	// One HLR worker owns a single synthetic message waiting for memory.
	waiting := true
	alerts := make(chan mapkit.AlertServiceCentreRequest, 1)
	onReady := func(call context.Context, in *mapkit.ReadyForSMInbound) error {
		req := in.Request()
		if req.IMSI != subscriber {
			return in.ReturnError(call, mapkit.ReadyForSMError{Code: mapkit.UnknownSubscriberCode})
		}
		if err := in.Respond(call, mapkit.ReadyForSMResult{}); err != nil {
			return err
		}
		if waiting && req.AlertReason == mapkit.MemoryAvailable {
			waiting = false
			alerts <- mapkit.AlertServiceCentreRequest{
				MSISDN: "99900001", ServiceCentreAddress: "99900002",
			}
		}
		return nil
	}
	onAlert := func(call context.Context, in *mapkit.AlertServiceCentreInbound) error {
		return in.Respond(call)
	}
	workers := make(chan error, 2)
	go func() { workers <- hlr.Serve(ctx, mapkit.Handlers{OnReadyForSM: onReady}) }()
	go func() { workers <- iwmsc.Serve(ctx, mapkit.Handlers{OnAlertServiceCentre: onAlert}) }()
	err = notify(ctx, toHLR, toIWMSC, alerts)
	cancel()
	for range 2 {
		if stopped := <-workers; stopped != nil && !errors.Is(stopped, context.Canceled) {
			err = errors.Join(err, stopped)
		}
	}
	return err
}

func notify(ctx context.Context, toHLR, toIWMSC *mapkit.Peer, alerts <-chan mapkit.AlertServiceCentreRequest) error {
	for _, event := range []struct {
		label  string
		reason mapkit.AlertReason
	}{
		{"MS present", mapkit.MSPresent},
		{"Memory available", mapkit.MemoryAvailable},
	} {
		reply, err := toHLR.ReadyForSM(ctx, mapkit.ReadyForSMRequest{
			IMSI: subscriber, AlertReason: event.reason,
		})
		if err != nil {
			return err
		}
		if failure, ok := reply.(mapkit.ReadyForSMError); ok {
			return fmt.Errorf("readiness failed with MAP error %d", failure.Code)
		}
		fmt.Println(event.label, "- HLR acknowledged readiness")
	}
	// The application context outlives the completed ReadyForSM handler.
	select {
	case alert := <-alerts:
		reply, err := toIWMSC.AlertServiceCentre(ctx, alert)
		if err != nil {
			return err
		}
		if failure, ok := reply.(mapkit.AlertServiceCentreError); ok {
			return fmt.Errorf("alert failed with MAP error %d", failure.Code)
		}
		fmt.Println("SMS-IWMSC acknowledged the separate HLR alert")
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
