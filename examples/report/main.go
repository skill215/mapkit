// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Synthetic SMS-GMSC to HLR delivery reports and application-selected responses.
// SPDX-AI-Date: 2026-12-16

// Command report demonstrates MAP-REPORT-SM-DELIVERY-STATUS under
// 3GPP TS 29.002 clauses 12.3 and 17.6.5. The SMS-GMSC reports an
// earlier delivery attempt. The HLR decides how to process that report.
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
	gateway, err := mapkit.NewNode(mapkit.Config{ID: "sms-gmsc"})
	if err != nil {
		return err
	}
	defer gateway.Close()
	hlr, err := mapkit.NewNode(mapkit.Config{ID: "hlr"})
	if err != nil {
		return err
	}
	defer hlr.Close()
	peer, _, err := mapkit.ConnectMemory(gateway, hlr, 8)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	worker := make(chan error, 1)
	go func() { worker <- hlr.Serve(ctx, mapkit.Handlers{OnReportSMDeliveryStatus: handleReport}) }()
	err = sendReports(ctx, peer)
	cancel()
	if stopped := <-worker; stopped != nil && !errors.Is(stopped, context.Canceled) {
		return errors.Join(err, stopped)
	}
	return err
}

func handleReport(ctx context.Context, in *mapkit.ReportSMDeliveryStatusInbound) error {
	r := in.Request()
	// The scenario gives one synthetic subscriber a full waiting list.
	if r.MSISDN == "99900005" {
		return in.ReturnError(ctx, mapkit.ReportSMDeliveryStatusError{Code: mapkit.MessageWaitingListFull})
	}
	if r.DeliveryOutcome == mapkit.DeliveryAbsentSubscriber {
		return in.Respond(ctx, mapkit.ReportSMDeliveryStatusResult{Parameter: mapkit.Some(mapkit.ReportSMDeliveryStatusResultParam{
			StoredMSISDN: mapkit.Some(mapkit.Address{Digits: "99900004"}),
		})})
	}
	return in.Respond(ctx, mapkit.ReportSMDeliveryStatusResult{})
}

func sendReports(ctx context.Context, p *mapkit.Peer) error {
	for _, attempt := range []struct {
		label, msisdn string
		outcome       mapkit.SMDeliveryOutcome
	}{
		{"Absent subscriber", "99900001", mapkit.DeliveryAbsentSubscriber},
		{"Memory capacity exceeded", "99900005", mapkit.DeliveryMemoryCapacityExceeded},
		{"Successful transfer", "99900001", mapkit.DeliverySuccessfulTransfer},
	} {
		reply, err := p.ReportSMDeliveryStatus(ctx, mapkit.ReportSMDeliveryStatusRequest{
			MSISDN: attempt.msisdn, ServiceCentreAddress: "99900002", DeliveryOutcome: attempt.outcome,
		})
		if err != nil {
			return err
		}
		switch v := reply.(type) {
		case mapkit.ReportSMDeliveryStatusResult:
			param, _ := v.Parameter.Get()
			if stored, ok := param.StoredMSISDN.Get(); ok {
				if stored.Digits != "99900004" {
					return errors.New("unexpected stored MSISDN")
				}
				fmt.Println(attempt.label, "- HLR accepted the report and returned a stored MSISDN")
			} else {
				fmt.Println(attempt.label, "- HLR accepted the report")
			}
		case mapkit.ReportSMDeliveryStatusError:
			if v.Code != mapkit.MessageWaitingListFull {
				return fmt.Errorf("unexpected MAP error %d", v.Code)
			}
			fmt.Println(attempt.label, "- HLR returned messageWaitingListFull")
		default:
			return errors.New("unexpected report reply")
		}
	}
	return nil
}
