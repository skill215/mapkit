// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Synthetic SRI-SM carried by offline SCCP UDT and M3UA DATA with notice separation.
// SPDX-AI-Date: 2026-12-16

// Command sigtran wraps a synthetic SRI-SM Begin in SCCP UDT and
// M3UA DATA, then checks the receiving route. It uses no sockets.
package main

import (
	"errors"
	"fmt"
	"os"

	"github.com/skill215/mapkit/codec"
	"github.com/skill215/mapkit/sigtran"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	begin := codec.SRISMBegin{
		OTID: "\x00\x12\xa0\x07", InvokeID: 7,
		Request: codec.SRISMRequest{MSISDN: "99900001234", ServiceCentreAddress: "99900002"},
	}
	payload, err := begin.Marshal()
	if err != nil {
		return err
	}

	// Applications supply the synthetic addresses and directional routes.
	hlr := sigtran.Address{SSN: 6, RouteOnGT: true, GlobalTitle: codec.Some(sigtran.GlobalTitle{
		Digits: "9990001", NumberingPlan: 1, NatureOfAddress: 4,
	})}
	gateway := sigtran.Address{SSN: 8, PointCode: codec.Some(uint16(0x123))}
	scope := sigtran.Scope{RoutingContext: codec.Some(uint32(17))}
	inbound := sigtran.Route{OPC: 0x123, DPC: 0x2345, NI: 2, Scope: scope, Called: hlr, Calling: gateway}
	room, err := sigtran.MaxPayload(hlr, gateway)
	if err != nil {
		return err
	}
	if len(payload) > room {
		return sigtran.ErrTooLarge
	}
	frame := sigtran.Data{
		Label: sigtran.Label{OPC: 0x123, DPC: 0x2345, NI: 2, SLS: 5}, Scope: scope,
		Message: sigtran.UDT{Called: hlr, Calling: gateway, ReturnOnError: true, Payload: payload},
	}
	wire, err := frame.Marshal()
	if err != nil {
		return err
	}
	u, err := inbound.ParseUDT(wire)
	if err != nil {
		return err
	}
	got, err := codec.ParseSRISMBegin(u.Payload)
	if err != nil {
		return err
	}
	if got != begin {
		return errors.New("SRI-SM changed during encapsulation")
	}
	fmt.Printf("SRI-SM verified using %d of %d UDT user octets\n", len(payload), room)

	// An alternative outcome is a returned message. A UDTS can carry
	// the original Begin. Never dispatch those bytes to a MAP handler.
	back := sigtran.Route{OPC: 0x2345, DPC: 0x123, NI: 2, Scope: scope, Called: gateway, Calling: hlr}
	notice := sigtran.Data{
		Label: sigtran.Label{OPC: 0x2345, DPC: 0x123, NI: 2, SLS: 5}, Scope: scope,
		Message: sigtran.UDTS{Called: gateway, Calling: hlr, Cause: 4, Returned: payload},
	}
	wire, err = notice.Marshal()
	if err != nil {
		return err
	}
	if _, err = back.ParseUDT(wire); !errors.Is(err, sigtran.ErrNotice) {
		return fmt.Errorf("expected a return notice, got %v", err)
	}
	d, err := sigtran.ParseData(wire)
	if err != nil {
		return err
	}
	fmt.Printf("Returned message kept separate from TCAP, cause %d\n", d.Message.(sigtran.UDTS).Cause)
	return nil
}
