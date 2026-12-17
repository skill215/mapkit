// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Synthetic HLR to SMS-IWMSC notification over a memory link.
// SPDX-AI-Date: 2026-12-16

// Command alert demonstrates the HLR to SMS-IWMSC use of the confirmed
// AlertServiceCentre service in 3GPP TS 29.002 clauses 12.5 and 17.3.2.24.
// The application supplies the stored numbers and decides when to alert.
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

func run() error {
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
	peer, _, err := mapkit.ConnectMemory(hlr, iwmsc, 4)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	worker := make(chan error, 1)
	go func() {
		worker <- iwmsc.Serve(ctx, mapkit.Handlers{OnAlertServiceCentre: acceptAlert})
	}()

	reply, err := peer.AlertServiceCentre(ctx, mapkit.AlertServiceCentreRequest{
		MSISDN: "99900001", ServiceCentreAddress: "99900002",
	})
	cancel()
	if stopped := <-worker; stopped != nil && !errors.Is(stopped, context.Canceled) {
		return errors.Join(err, stopped)
	}
	if err != nil {
		return err
	}
	switch v := reply.(type) {
	case mapkit.AlertServiceCentreResult:
		fmt.Println("SMS-IWMSC acknowledged the HLR alert")
		return nil
	case mapkit.AlertServiceCentreError:
		return fmt.Errorf("alert failed with MAP error %d", v.Code)
	default:
		return errors.New("unexpected alert reply")
	}
}

func acceptAlert(ctx context.Context, in *mapkit.AlertServiceCentreInbound) error {
	// This example serves one synthetic service centre. An application
	// owns the notification to that centre and any message retry.
	r := in.Request()
	if r.Ignored || r.SMSGMSCAlertEvent.Present() || r.ServiceCentreAddress != "99900002" {
		return in.ReturnError(ctx, mapkit.AlertServiceCentreError{Code: mapkit.UnexpectedDataValue})
	}
	return in.Respond(ctx)
}
