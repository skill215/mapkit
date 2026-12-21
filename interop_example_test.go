// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Public direct lookup example with one-way grants and owner correlation.
// SPDX-AI-Date: 2026-12-21

package mapkit_test

import (
	"context"
	"fmt"
	"time"

	"github.com/skill215/mapkit"
	"github.com/skill215/mapkit/codec"
	"github.com/skill215/mapkit/sms"
)

func ExampleConnectMemoryWithInterop() {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	client, err := mapkit.NewNode(mapkit.Config{ID: "client"})
	if err != nil {
		panic(err)
	}
	defer client.Close()
	hlr, err := mapkit.NewNode(mapkit.Config{ID: "hlr"})
	if err != nil {
		panic(err)
	}
	defer hlr.Close()

	// Neither end needs any of the six original operations.
	left := mapkit.MemoryEndpoint{Originate: []mapkit.Procedure{}, Receive: []mapkit.Procedure{}}
	right := left
	left.Interop.Originate.SendIMSIv2 = true
	right.Interop.Receive.SendIMSIv2 = true
	peer, _, err := mapkit.ConnectMemoryWithInterop(client, hlr, 4, left, right)
	if err != nil {
		panic(err)
	}
	call, err := peer.StartSendIMSI(ctx, mapkit.SendIMSIRequest{MSISDN: mapkit.Address{Digits: "99900001"}})
	if err != nil {
		panic(err)
	}
	if !call.Info().BeginEnqueued {
		panic((<-call.Done()).Err)
	}
	in, err := hlr.Receive(ctx)
	if err != nil {
		panic(err)
	}
	req := in.(*mapkit.SendIMSIInbound)
	if req.Info().InvokeID != call.Info().InvokeID || req.Info().TransactionID != call.Info().TransactionID {
		panic("unmatched request")
	}
	if err := req.ReturnError(ctx, mapkit.SendIMSIUnknownSubscriber{}); err != nil {
		panic(err)
	}
	// Direct End does not signal Accepted. A MAP error is a typed reply.
	out := <-call.Done()
	if out.Err != nil {
		panic(out.Err)
	}
	_, unknown := out.Reply.(mapkit.SendIMSIUnknownSubscriber)
	fmt.Println(unknown, req.Err())
	// Output: true <nil>
}

// In a lab, the MSC and HLR share a Node. While the MO is pending,
// the gateway makes an independent query about the originator.
func ExamplePeer_StartPhase1SRISM() {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	check := func(err error) {
		if err != nil {
			panic(err)
		}
	}
	lab, err := mapkit.NewNode(mapkit.Config{ID: "lab"})
	check(err)
	defer lab.Close()
	gateway, err := mapkit.NewNode(mapkit.Config{ID: "gateway"})
	check(err)
	defer gateway.Close()

	// Both SRI versions share this path in one direction.
	sri := mapkit.LookupAccess{Phase1SRISM: true}
	left := mapkit.MemoryEndpoint{
		Originate: []mapkit.Procedure{mapkit.MORelayV3},
		Receive:   []mapkit.Procedure{mapkit.GatewayV3SRISM},
		Interop:   mapkit.InteropPolicy{Receive: sri, AllowSharedSRISM: true, AllowLabMOWithoutIMSI: true},
	}
	right := mapkit.MemoryEndpoint{
		Originate: left.Receive, Receive: left.Originate,
		Interop: mapkit.InteropPolicy{Originate: sri, AllowSharedSRISM: true},
	}
	msc, gw, err := mapkit.ConnectMemoryWithInterop(lab, gateway, 4, left, right)
	check(err)
	parts, err := (sms.Fields{Direction: sms.MO, Address: sms.Address{TOA: 0x91, Value: "1234"}}).EncodeText("test")
	check(err)
	req := mapkit.LabMOWithoutIMSIRequest{
		ServiceCentre: mapkit.Address{Digits: "99900002"},
		Origin:        mapkit.Address{Digits: "99900001"}, TPDU: parts[0],
	}
	// On IPSP compare len(wire) to this binding's OutboundBudget before Start.
	wire, err := (codec.LabMOWithoutIMSIBegin{OTID: "\x00\x00\x00\x01", InvokeID: 1, Request: req}).Marshal()
	check(err)
	mo, err := msc.StartLabMOWithoutIMSI(ctx, req)
	check(err)
	if !mo.Info().BeginEnqueued {
		panic((<-mo.Done()).Err)
	}
	in, err := gateway.Receive(ctx)
	check(err)
	submit := in.(*mapkit.MOForwardSMInbound)
	origin, ok := submit.Request().SMRPOA.MSISDN.Get()
	if !ok {
		panic("missing origin")
	}
	fmt.Println(len(wire) > 0, submit.Request().IMSI == "")
	query, err := gw.StartPhase1SRISM(ctx, mapkit.Phase1SRISMRequest{
		MSISDN: origin, Priority: true, ServiceCentreAddress: req.ServiceCentre,
	})
	check(err)
	if !query.Info().BeginEnqueued {
		panic((<-query.Done()).Err)
	}
	in, err = lab.Receive(ctx)
	check(err)
	lookup := in.(*mapkit.Phase1SRISMInbound)
	check(lookup.Respond(ctx, mapkit.Phase1SRISMResult{
		IMSI:     "001010000000042",
		Location: mapkit.Phase1LocationInfoWithLMSI{MSCNumber: mapkit.Address{Digits: "99900003"}},
	}))
	out := <-query.Done()
	check(out.Err)
	result, ok := out.Reply.(mapkit.Phase1SRISMResult)
	fmt.Println(ok, result.Location.MSCNumber.Digits)
	check(submit.Respond(ctx, mapkit.ForwardSMResult{}))
	check((<-mo.Done()).Err)
	// Output:
	// true true
	// true 99900003
}
