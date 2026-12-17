// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Synthetic HSS forwarding, independent IP-SM-GW lookup and direct SMS-GMSC reply.
// SPDX-AI-Date: 2026-12-16

// Command hss models the MSISDN path in 3GPP TS 23.204 V19.1.0,
// clause 6.4, Figure 6.4, steps 3a–3c and Note 1. See README.md.
package main

import (
	"bytes"
	"context"
	"errors"
	"sync/atomic"

	"github.com/skill215/mapkit"
	"github.com/skill215/mapkit/codec"
)

const (
	gatewayID     = "ip-sm-gw"
	gatewayNumber = "99900004"
	// One synthetic MT correlation per run. No MT message follows.
	mtID = "001019000000001"
)

type subscriber struct {
	imsi string
	msc  string
}

// A carries the original Begin and a direct path back to its SMS-GMSC.
// The local function call stands in for a signaling transfer before
// the HSS takes ownership of a dialogue.
type returnPath func(from *gateway, end []byte) error
type forwardTo func(context.Context, []byte, returnPath) error

type hss struct {
	assignments map[string]forwardTo
	subscribers map[string]subscriber
}

// Step 3a. Only the simulated SMS-GMSC uses this entrance. Forward the
// original octets, including the OTID and Invoke ID. Do not answer A here.
func (h *hss) forward(ctx context.Context, frame []byte, respond returnPath) error {
	a, err := codec.ParseSRISMBegin(frame)
	if err != nil {
		return err
	}
	req := a.Request
	if req.T4Trigger || req.CorrelationID.Present() || req.DeliveryNotIntended.Present() {
		return errors.New("expected a delivery query by MSISDN")
	}
	send := h.assignments[req.MSISDN]
	if send == nil {
		return errors.New("no gateway assigned in this scenario")
	}
	return send(ctx, bytes.Clone(frame), respond)
}

// Step 3b and Note 1. This HSS endpoint terminates the gateway's own
// SRI-SM on dialogue B. It never consults the forwarding table.
func (h *hss) onSRISM(ctx context.Context, in *mapkit.SRISMInbound) error {
	if in.Info().PeerID != gatewayID {
		return in.Ignore()
	}
	sub, ok := h.subscribers[in.Request().MSISDN]
	if !ok {
		return in.ReturnError(ctx, mapkit.UnknownSubscriber{})
	}
	return in.Respond(ctx, mapkit.SRISMResult{
		IMSI:              sub.imsi,
		NetworkNodeNumber: sub.msc,
	})
}

// A single gateway instance handles one original query in this example.
type gateway struct {
	hss     *mapkit.Peer
	started atomic.Bool
	// The gateway alone keeps the underlying route for a subsequent MT.
	byMTID map[string]mapkit.SRISMResult
}

func (g *gateway) receive(ctx context.Context, frame []byte, respond returnPath) error {
	a, err := codec.ParseSRISMBegin(frame)
	if err != nil {
		return err
	}

	// The fixture owns exactly one MT identifier. Never reuse its slot.
	if !g.started.CompareAndSwap(false, true) {
		return errors.New("gateway scenario already started")
	}

	// Step 3b. Start B for the same MSISDN. The peer allocates its own
	// transaction. This demo uses the same request fields on both legs.
	reply, err := g.hss.SendRoutingInfoForSM(ctx, a.Request)
	if err != nil {
		return err
	}

	// Step 3c. Answer A directly. Keep the underlying IMSI, MSC number
	// and optional location data out of the result sent to the SMS-GMSC.
	end := codec.SRISMEnd{DTID: a.OTID, InvokeID: a.InvokeID}
	switch v := reply.(type) {
	case mapkit.SRISMResult:
		if v.RoutingForm() != mapkit.RoutingUnqualified {
			return errors.New("unexpected serving-node information")
		}
		end.Reply = mapkit.SRISMResult{IMSI: mtID, NetworkNodeNumber: gatewayNumber}
	case mapkit.UnknownSubscriber:
		end.Reply = v
	default:
		return errors.New("unexpected gateway lookup reply")
	}
	data, err := end.Marshal()
	if err != nil {
		return err
	}
	if route, ok := reply.(mapkit.SRISMResult); ok {
		g.byMTID = map[string]mapkit.SRISMResult{mtID: route}
	}
	if err := respond(g, data); err != nil {
		g.byMTID = nil
		return err
	}
	return nil
}

// The SMSC plays the SMS-GMSC role for the MAP exchange.
type smsGMSC struct {
	query    codec.SRISMBegin
	approved *gateway
	reply    mapkit.SRISMReply
}

func (s *smsGMSC) receive(from *gateway, frame []byte) error {
	if from == nil || from != s.approved || s.reply != nil {
		return errors.New("unexpected responder or duplicate answer")
	}
	end, err := codec.ParseSRISMEnd(frame)
	if err != nil {
		return err
	}
	if end.DTID != s.query.OTID || end.InvokeID != s.query.InvokeID {
		return errors.New("answer does not match dialogue A")
	}
	s.reply = end.Reply
	return nil
}
