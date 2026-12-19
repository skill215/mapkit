// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Typed public MAP fixtures and distinct-case accounting for the two-process orientation matrix.
// SPDX-AI-Date: 2026-12-18

//go:build linux && mapkit_sctp

package mapkit_test

import (
	"context"
	"fmt"
	"slices"
	"testing"
	"testing/synctest"

	"github.com/skill215/mapkit"
)

// Keep the K4.4 fixture values independent of the transport and use only
// exported APIs so the same tests compile in a separate consumer module.
type wireOperation struct {
	name      string
	procedure mapkit.Procedure
	start     func(*testing.T, context.Context, *mapkit.Peer, bool) wireCall
	matches   func(mapkit.Inbound) bool
	reply     func(context.Context, mapkit.Inbound, bool, bool) error
}

type wireCall struct {
	info     mapkit.CallInfo
	binding  func() (mapkit.BindingInfo, bool)
	accepted <-chan struct{}
	complete func(*testing.T, context.Context, error) any
}

type wireInbound[Q, R any] interface {
	mapkit.Inbound
	Request() Q
	RespondInContinue(context.Context, R) error
}

func wireFixture[Q comparable, R any](name string, proc mapkit.Procedure,
	start func(*mapkit.Peer, context.Context, Q) (*mapkit.Call[R], error), req Q, result, failure R) wireOperation {
	answer := func(negative bool) R {
		if negative {
			return failure
		}
		return result
	}
	op := wireOperation{name: name, procedure: proc}
	op.matches = func(raw mapkit.Inbound) bool {
		in, ok := raw.(wireInbound[Q, R])
		return ok && in.Request() == req
	}
	op.reply = func(ctx context.Context, raw mapkit.Inbound, negative, terminal bool) error {
		r := answer(negative)
		if terminal {
			return raw.(wireInbound[Q, R]).RespondInContinue(ctx, r)
		}
		return wireEnd(ctx, raw, r)
	}
	op.start = func(t *testing.T, ctx context.Context, p *mapkit.Peer, negative bool) wireCall {
		t.Helper()
		c, err := start(p, ctx, req)
		if err != nil {
			t.Fatalf("%s Start failed with %v", name, err)
		}
		info := c.Info()
		return wireCall{info: info, binding: c.Binding, accepted: c.Accepted(), complete: func(t *testing.T, ctx context.Context, wantErr error) any {
			t.Helper()
			var want, reply R
			if wantErr == nil {
				want = answer(negative)
			}
			select {
			case got, ok := <-c.Done():
				reply = got.Reply
				if !ok || got.Err != wantErr || any(got.Reply) != any(want) {
					t.Fatalf("%s outcome (%T, %v, open=%v), want exact %T and %v", name, got.Reply, got.Err, ok, want, wantErr)
				}
			case <-ctx.Done():
				t.Fatal(name, ctx.Err())
			}
			select {
			case _, ok := <-c.Done():
				if ok || c.Info() != info {
					t.Fatalf("%s duplicated outcome or changed identity", name)
				}
			case <-ctx.Done():
				t.Fatal(name, "outcome channel left open")
			}
			return reply
		}}
	}
	return op
}

func wireEnd(ctx context.Context, raw mapkit.Inbound, reply any) error {
	switch in := raw.(type) {
	case *mapkit.SRISMInbound:
		if r, ok := reply.(mapkit.SRISMResult); ok {
			return in.Respond(ctx, r)
		}
		return in.ReturnError(ctx, reply.(mapkit.SRISMError))
	case interface {
		Respond(context.Context, mapkit.ForwardSMResult) error
		ReturnError(context.Context, mapkit.ForwardSMError) error
	}:
		if r, ok := reply.(mapkit.ForwardSMResult); ok {
			return in.Respond(ctx, r)
		}
		return in.ReturnError(ctx, reply.(mapkit.ForwardSMError))
	case *mapkit.AlertServiceCentreInbound:
		if _, ok := reply.(mapkit.AlertServiceCentreResult); ok {
			return in.Respond(ctx)
		}
		return in.ReturnError(ctx, reply.(mapkit.AlertServiceCentreError))
	case *mapkit.ReportSMDeliveryStatusInbound:
		if r, ok := reply.(mapkit.ReportSMDeliveryStatusResult); ok {
			return in.Respond(ctx, r)
		}
		return in.ReturnError(ctx, reply.(mapkit.ReportSMDeliveryStatusError))
	case *mapkit.ReadyForSMInbound:
		if r, ok := reply.(mapkit.ReadyForSMResult); ok {
			return in.Respond(ctx, r)
		}
		return in.ReturnError(ctx, reply.(mapkit.ReadyForSMError))
	}
	return fmt.Errorf("unexpected inbound type %T", raw)
}

func wireReport(req mapkit.ReportSMDeliveryStatusRequest, registered mapkit.SMServingNodeList) wireOperation {
	return wireFixture[mapkit.ReportSMDeliveryStatusRequest, mapkit.ReportSMDeliveryStatusReply](
		"ReportSM-DeliveryStatus", mapkit.GatewayV3ReportSMDeliveryStatus, (*mapkit.Peer).StartReportSMDeliveryStatus, req,
		mapkit.ReportSMDeliveryStatusResult{Parameter: mapkit.Some(mapkit.ReportSMDeliveryStatusResultParam{
			StoredMSISDN: mapkit.Some(mapkit.Address{Digits: "99900004"}), RegisteredSMServingNodes: registered,
		})}, mapkit.ReportSMDeliveryStatusError{Code: mapkit.MessageWaitingListFull})
}

func wireOperations(t *testing.T) []wireOperation {
	t.Helper()
	sri := query
	sri.Priority = false
	sri.SMRPMTI = mapkit.Some(mapkit.SMSDeliver)
	mt, mo := relayRequests(t)
	mt.MaximumRetransmissionTime = mapkit.Some(uint32(100))
	mt.SMSGMSCAddress = mapkit.Some(mapkit.Address{Digits: "99900005"})
	ui, err := mapkit.NewSMRPUI([]byte{1, 2, 3})
	if err != nil {
		t.Fatal(err)
	}
	alert := alertRequest()
	alert.MSISDN, alert.IMSI = mapkit.DummyMSISDN, route.IMSI
	alert.SMSGMSCAlertEvent = mapkit.Some(mapkit.MSAvailableForMTSMS)
	ready := readyRequest(mapkit.MSPresent)
	ready.MaximumUEAvailabilityTime = mapkit.Some(uint32(0))
	return []wireOperation{
		wireFixture[mapkit.SRISMRequest, mapkit.SRISMReply]("SendRoutingInfoForSM", mapkit.GatewayV3SRISM, (*mapkit.Peer).StartSRISM, sri, route,
			mapkit.UnknownSubscriber{Parameter: mapkit.Some(mapkit.UnknownSubscriberParam{Diagnostic: mapkit.Some(mapkit.IMSIUnknown)})}),
		wireFixture[mapkit.MTForwardSMRequest, mapkit.ForwardSMReply]("MT-ForwardSM", mapkit.MTRelayV3, (*mapkit.Peer).StartMTForwardSM, mt,
			mapkit.ForwardSMResult{}, mapkit.ForwardSMError{Code: mapkit.AbsentSubscriberSM,
				Parameter: mapkit.AbsentSubscriberSMParam{RequestedRetransmissionTime: mapkit.Some(uint32(100))}}),
		wireFixture[mapkit.MOForwardSMRequest, mapkit.ForwardSMReply]("MO-ForwardSM", mapkit.MORelayV3, (*mapkit.Peer).StartMOForwardSM, mo,
			mapkit.ForwardSMResult{Parameter: mapkit.Some(mapkit.ForwardSMResultParam{SMRPUI: ui})},
			mapkit.ForwardSMError{Code: mapkit.SMDeliveryFailure, Parameter: mapkit.SMDeliveryFailureParam{Cause: mapkit.ServiceCentreCongestion}}),
		wireFixture[mapkit.AlertServiceCentreRequest, mapkit.AlertServiceCentreReply]("AlertServiceCentre", mapkit.AlertV2, (*mapkit.Peer).StartAlertServiceCentre, alert,
			mapkit.AlertServiceCentreResult{}, mapkit.AlertServiceCentreError{Code: mapkit.SystemFailure, NetworkResource: mapkit.Some(uint8(0))}),
		wireReport(reportRequest(mapkit.DeliveryAbsentSubscriber), mapkit.SMServingNodeList{}),
		wireFixture[mapkit.ReadyForSMRequest, mapkit.ReadyForSMReply]("ReadyForSM", mapkit.MWDManagementV3, (*mapkit.Peer).StartReadyForSM, ready,
			mapkit.ReadyForSMResult{Parameter: mapkit.Some(mapkit.ReadyForSMResultParam{})},
			mapkit.ReadyForSMError{Code: mapkit.UnknownSubscriberCode, Parameter: mapkit.Some(mapkit.ReadyForSMErrorParam{Diagnostic: mapkit.Some(mapkit.IMSIUnknown)})}),
	}
}

const (
	directEnd        = "DirectEnd"
	acceptEnd        = "ContinueEnd"
	terminalContinue = "TerminalContinue"
)

type wireCase struct {
	op         wireOperation
	from, path string
	negative   bool
}

func (c wireCase) name() string {
	outcome := "Success"
	if c.negative {
		outcome = "MAPError"
	}
	return c.from + "/" + c.op.name + "/" + c.path + "/" + outcome
}

func wireMatrix(ops []wireOperation) []wireCase {
	var cases []wireCase
	for _, op := range ops {
		for _, from := range []string{"G", "H"} {
			for _, path := range []string{directEnd, acceptEnd, terminalContinue} {
				for _, negative := range []bool{false, true} {
					cases = append(cases, wireCase{op, from, path, negative})
				}
			}
		}
	}
	return cases
}

type wirePlan struct {
	matrix, reverse, lists, loss, recovery []wireCase
	offered                                mapkit.ReportSMDeliveryStatusRequest
	registered                             mapkit.SMServingNodeList
}

func orientationPlan(t *testing.T, full bool) wirePlan {
	t.Helper()
	if !full {
		q := query
		q.Priority = false
		sri := wireFixture[mapkit.SRISMRequest, mapkit.SRISMReply]("SendRoutingInfoForSM", mapkit.GatewayV3SRISM, (*mapkit.Peer).StartSRISM, q, route, mapkit.UnknownSubscriber{})
		return wirePlan{matrix: []wireCase{{sri, "G", directEnd, false}, {sri, "G", directEnd, true}}}
	}
	ops := wireOperations(t)
	plan := wirePlan{matrix: wireMatrix(ops)}
	for i, op := range ops {
		for _, from := range []string{"G", "H"} {
			c := wireCase{op, from, acceptEnd, (i%2 == 0) == (from == "H")}
			plan.reverse = append(plan.reverse, c)
			plan.loss = append(plan.loss, c)
		}
	}
	failed, err := mapkit.NewSMServingNodeList(mapkit.SMServingNodeAddress{Number: mapkit.Some(mapkit.Address{Digits: "99900003"})})
	if err != nil {
		t.Fatal(err)
	}
	plan.registered, err = mapkit.NewSMServingNodeList(mapkit.SMServingNodeAddress{
		Diameter: mapkit.Some(mapkit.DiameterAddress{Name: "node.example", Realm: "realm.example"}),
	})
	if err != nil {
		t.Fatal(err)
	}
	plain := reportRequest(mapkit.DeliveryAbsentSubscriber)
	plan.offered = plain
	plan.offered.FailedSMServingNodes = failed
	plan.lists = wireMatrix([]wireOperation{wireReport(plan.offered, plan.registered)})
	for _, from := range []string{"G", "H"} {
		plan.recovery = append(plan.recovery, wireCase{wireReport(plain, mapkit.SMServingNodeList{}), from, directEnd, false})
	}
	if len(plan.matrix) != 72 || len(plan.reverse) != 12 || len(plan.loss) != 12 || len(plan.lists) != 12 || len(plan.recovery) != 2 {
		t.Fatal("incomplete orientation plan")
	}
	return plan
}

// Exercise both public roles and the coordinator's rejection paths in CI.
// This uses memory only and contributes no SCTP coverage.
func TestSIGTRANProcessMatrix(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		g, h := node(t, mapkit.Config{ID: "G"}), node(t, mapkit.Config{ID: "H"})
		asp, sgp := connect(t, g, h)
		left := &processSide{t: t, ctx: t.Context(), id: "G", node: g, peer: asp, generation: asp.TransportStats().Generation}
		right := &processSide{t: t, ctx: t.Context(), id: "H", node: h, peer: sgp, generation: sgp.TransportStats().Generation}
		plan := wirePlan{matrix: orientationPlan(t, true).matrix}
		counts := make(map[mapkit.Procedure]int)
		for _, c := range plan.matrix {
			counts[c.op.procedure]++
			from, to := left, right
			if c.from == "H" {
				from, to = to, from
			}
			out, in := from.begin("matrix", c), to.begin("matrix", c)
			if c.path == acceptEnd {
				in.accept(t, t.Context())
				out.accept(t, t.Context())
			}
			in.finish(t, t.Context(), nil)
			out.finish(t, t.Context(), nil)
			synctest.Wait()
			if g.Stats() != (mapkit.Stats{}) || h.Stats() != (mapkit.Stats{}) {
				t.Fatal(c.name(), g.Stats(), h.Stats())
			}
		}
		for _, proc := range []mapkit.Procedure{mapkit.GatewayV3SRISM, mapkit.MTRelayV3, mapkit.MORelayV3,
			mapkit.AlertV2, mapkit.GatewayV3ReportSMDeliveryStatus, mapkit.MWDManagementV3} {
			if counts[proc] != 12 {
				t.Fatal("wrong case count", proc, counts[proc])
			}
		}
		a, b := left.records, right.records
		if err := plan.check(a, b); err != nil {
			t.Fatal(err)
		}
		if plan.check(a[:71], b[:71]) == nil || plan.check(append(slices.Clone(a), a[0]), b) == nil {
			t.Fatal("accepted incomplete or extra evidence")
		}
		for name, change := range map[string]func([]wireRecord){
			"duplicate":    func(r []wireRecord) { r[1] = r[0] },
			"swapped":      func(r []wireRecord) { r[0], r[1] = r[1], r[0] },
			"reused OTID":  func(r []wireRecord) { r[1].OTID = r[0].OTID },
			"empty OTID":   func(r []wireRecord) { r[0].OTID = "" },
			"wrong Invoke": func(r []wireRecord) { r[0].Invoke = -1 },
		} {
			bad := slices.Clone(a)
			change(bad)
			if plan.check(bad, bad) == nil {
				t.Fatal("accepted invalid evidence", name)
			}
		}
		wrong := slices.Clone(b)
		wrong[0].OTID = "ff"
		if plan.check(a, wrong) == nil {
			t.Fatal("accepted different wire identities")
		}
	})
}
