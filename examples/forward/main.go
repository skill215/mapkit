// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Synthetic bidirectional MT and MO exchanges with typed application handlers.
// SPDX-AI-Date: 2026-12-16

// Command forward runs two independent ForwardSM dialogues over one
// in-memory link. The application supplies synthetic identities and
// selects both destinations. No routing or retry policy runs in mapkit.
package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/skill215/mapkit"
	"github.com/skill215/mapkit/sms"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	gateway, err := mapkit.NewNode(mapkit.Config{ID: "gateway"})
	if err != nil {
		return err
	}
	defer gateway.Close()
	serving, err := mapkit.NewNode(mapkit.Config{ID: "serving"})
	if err != nil {
		return err
	}
	defer serving.Close()
	toServing, toGateway, err := mapkit.ConnectMemory(gateway, serving, 8)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	exits := make(chan error, 2)
	go func() {
		exits <- serving.Serve(ctx, mapkit.Handlers{OnMTForwardSM: func(ctx context.Context, in *mapkit.MTForwardSMInbound) error {
			req := in.Request()
			segment, err := req.TPDU.Decode()
			if err != nil {
				return err
			}
			if segment.Text != "hello" {
				return in.ReturnError(ctx, mapkit.ForwardSMError{Code: mapkit.UnexpectedDataValue})
			}
			if err = in.Continue(ctx); err != nil {
				return err
			}
			return in.Respond(ctx, mapkit.ForwardSMResult{})
		}})
	}()
	go func() {
		exits <- gateway.Serve(ctx, mapkit.Handlers{OnMOForwardSM: func(ctx context.Context, in *mapkit.MOForwardSMInbound) error {
			// This scenario chooses a simulated congestion response.
			return in.ReturnError(ctx, mapkit.ForwardSMError{Code: mapkit.SMDeliveryFailure,
				Parameter: mapkit.SMDeliveryFailureParam{Cause: mapkit.ServiceCentreCongestion}})
		}})
	}()
	err = exchange(ctx, toServing, toGateway)
	cancel()
	for range 2 {
		if worker := <-exits; worker != nil && !errors.Is(worker, context.Canceled) {
			err = errors.Join(err, worker)
		}
	}
	return err
}

func exchange(ctx context.Context, toServing, toGateway *mapkit.Peer) error {
	const imsi = "001010000000042"
	sc := mapkit.Some(mapkit.Address{Digits: "99900002"})
	origin := mapkit.Some(mapkit.Address{Digits: "99900001"})
	mt := sms.Fields{Direction: sms.MT, Address: sms.Address{TOA: 0xd0, Value: "Lab"},
		Timestamp: time.Date(2026, 12, 16, 12, 34, 56, 0, time.UTC)}
	parts, err := mt.EncodeText("hello")
	if err != nil {
		return err
	}
	reply, err := toServing.MTForwardSM(ctx, mapkit.MTForwardSMRequest{
		SMRPDA: mapkit.SMRPDA{IMSI: mapkit.Some(imsi)}, SMRPOA: mapkit.SMRPOA{ServiceCentre: sc}, TPDU: parts[0],
	})
	if err != nil {
		return err
	}
	if _, ok := reply.(mapkit.ForwardSMResult); !ok {
		return errors.New("unexpected MT response")
	}
	fmt.Println("MT-ForwardSM accepted in Continue and completed in End")

	mo := sms.Fields{Direction: sms.MO, Address: sms.Address{TOA: 0x91, Value: "99900003"}, Reference: 7, DCS: sms.Binary}
	parts, err = mo.EncodeBinary([]byte{0, 1, 255})
	if err != nil {
		return err
	}
	done, err := toGateway.SubmitMOForwardSM(ctx, mapkit.MOForwardSMRequest{
		SMRPDA: mapkit.SMRPDA{ServiceCentre: sc}, SMRPOA: mapkit.SMRPOA{MSISDN: origin}, TPDU: parts[0], IMSI: imsi,
	})
	if err != nil {
		return err
	}
	out := <-done
	if out.Err != nil {
		return out.Err
	}
	failure, ok := out.Reply.(mapkit.ForwardSMError)
	if !ok || failure.Code != mapkit.SMDeliveryFailure {
		return errors.New("expected MO delivery failure")
	}
	info, ok := failure.Parameter.(mapkit.SMDeliveryFailureParam)
	if !ok || info.Cause != mapkit.ServiceCentreCongestion {
		return errors.New("unexpected MO failure cause")
	}
	fmt.Println("MO-ForwardSM returned SM delivery failure (service centre congestion)")
	return nil
}
