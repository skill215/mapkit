// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Shared bidirectional MAP procedure fixtures, dialogue paths and resource checks.
// SPDX-AI-Date: 2026-12-17

package mapkit

import (
	"context"
	"fmt"
	"reflect"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/skill215/mapkit/codec"
	"github.com/skill215/mapkit/internal/link"
	"github.com/skill215/mapkit/sms"
)

// Exercise the same typed requests and decisions on memory and Linux links.
// Only the link constructor and final transport checks differ.
type procedureCase struct {
	name            string
	result, failure any
	start           func(*testing.T, context.Context, *Peer) pendingProcedure
	matches         func(Inbound) bool
	exchange        func(context.Context, *Peer, any) error
}

type pendingProcedure struct {
	id               codec.TransactionID
	info             func() CallInfo
	accepted         <-chan struct{}
	receive          func(*testing.T, context.Context, *Peer) Inbound
	complete         func(*testing.T, context.Context, any, error)
	terminalContinue func(context.Context, Inbound, any) error
}

type procedureInbound[Q, R any] interface {
	Inbound
	Request() Q
	RespondInContinue(context.Context, R) error
}

func checkProcedureOutcome[R any](ctx context.Context, call *Call[R], want any, wantErr error) error {
	select {
	case got, ok := <-call.Done():
		if !ok || got.Err != wantErr || any(got.Reply) != want {
			return fmt.Errorf("outcome = %+v, open = %t, want %+v and %v", got, ok, want, wantErr)
		}
	case <-ctx.Done():
		return ctx.Err()
	}
	select {
	case _, ok := <-call.Done():
		if ok {
			return fmt.Errorf("duplicate outcome")
		}
		return nil
	case <-ctx.Done():
		return fmt.Errorf("outcome channel left open: %w", ctx.Err())
	}
}

// Bind the request type and result channel before collecting heterogeneous
// operations in one table. MT and MO share a reply type but not a request.
func procedure[Q comparable, R any](name string, start func(*Peer, context.Context, Q) (*Call[R], error),
	request Q, result, failure R) procedureCase {
	op := procedureCase{name: name, result: result, failure: failure}
	op.matches = func(raw Inbound) bool {
		in, ok := raw.(procedureInbound[Q, R])
		return ok && in.Request() == request
	}
	// Load workers return errors to the test goroutine. They cannot use Fatal.
	op.exchange = func(ctx context.Context, p *Peer, want any) error {
		call, err := start(p, ctx, request)
		if err != nil {
			return err
		}
		return checkProcedureOutcome(ctx, call, want, nil)
	}
	op.start = func(t *testing.T, ctx context.Context, from *Peer) pendingProcedure {
		t.Helper()
		call, err := start(from, ctx, request)
		if err != nil {
			t.Fatalf("%s start: %v", name, err)
		}
		snapshot := call.Info()
		if snapshot.LocalID != from.node.cfg.ID || snapshot.PeerID != from.ID() ||
			snapshot.Generation != from.TransportStats().Generation || !snapshot.BeginEnqueued {
			t.Fatalf("%s wrong outbound binding: %+v", name, snapshot)
		}
		return pendingProcedure{
			id: snapshot.TransactionID, info: call.Info, accepted: call.Accepted(),
			receive: func(t *testing.T, ctx context.Context, to *Peer) Inbound {
				t.Helper()
				raw, err := to.node.Receive(ctx)
				if err != nil {
					t.Fatalf("%s receive: %v", name, err)
				}
				if !op.matches(raw) {
					t.Fatalf("%s request mismatch (%T)", name, raw)
				}
				info := raw.Info()
				if info.LocalID != to.node.cfg.ID || info.PeerID != from.node.cfg.ID ||
					info.Generation != to.port.Remote().Generation || info.TransactionID != snapshot.TransactionID ||
					info.InvokeID != 1 || snapshot.InvokeID != info.InvokeID || snapshot.Procedure != raw.state().profile {
					t.Fatalf("%s wrong dialogue binding: %+v", name, info)
				}
				return raw
			},
			terminalContinue: func(ctx context.Context, in Inbound, want any) error {
				return in.(procedureInbound[Q, R]).RespondInContinue(ctx, want.(R))
			},
			complete: func(t *testing.T, ctx context.Context, want any, wantErr error) {
				t.Helper()
				if err := checkProcedureOutcome(ctx, call, want, wantErr); err != nil {
					t.Fatalf("%s: %v", name, err)
				}
				if call.Info() != snapshot {
					t.Fatalf("%s snapshot changed after completion", name)
				}
			},
		}
	}
	return op
}

func procedureCases(t *testing.T) []procedureCase {
	t.Helper()
	const imsi = "001010000000042"
	q := syntheticQuery
	q.SMRPMTI = Some(SMSDeliver)
	sc := Some(Address{Digits: q.ServiceCentreAddress})
	addr := sms.Address{TOA: 0x91, Value: "1234"}
	mt, err := (sms.Fields{Direction: sms.MT, Address: addr, Timestamp: time.Unix(1700000000, 0).UTC()}).EncodeText("hello")
	if err != nil {
		t.Fatal(err)
	}
	mo, err := (sms.Fields{Direction: sms.MO, Address: addr, DCS: sms.Binary}).EncodeBinary([]byte{0, 1, 255})
	if err != nil {
		t.Fatal(err)
	}
	ui, err := NewSMRPUI([]byte{1, 2, 3})
	if err != nil {
		t.Fatal(err)
	}
	return []procedureCase{
		procedure[SRISMRequest, SRISMReply]("SendRoutingInfoForSM", (*Peer).StartSRISM, q,
			SRISMResult{IMSI: imsi, NetworkNodeNumber: "99900003"},
			UnknownSubscriber{Parameter: Some(UnknownSubscriberParam{Diagnostic: Some(IMSIUnknown)})}),
		procedure[MTForwardSMRequest, ForwardSMReply]("MT-ForwardSM", (*Peer).StartMTForwardSM, MTForwardSMRequest{
			SMRPDA: SMRPDA{IMSI: Some(imsi)}, SMRPOA: SMRPOA{ServiceCentre: sc}, TPDU: mt[0],
			MaximumRetransmissionTime: Some(uint32(100)), SMSGMSCAddress: Some(Address{Digits: "99900005"}),
		}, ForwardSMResult{}, ForwardSMError{Code: AbsentSubscriberSM,
			Parameter: AbsentSubscriberSMParam{RequestedRetransmissionTime: Some(uint32(100))}}),
		procedure[MOForwardSMRequest, ForwardSMReply]("MO-ForwardSM", (*Peer).StartMOForwardSM, MOForwardSMRequest{
			SMRPDA: SMRPDA{ServiceCentre: sc}, SMRPOA: SMRPOA{MSISDN: Some(Address{Digits: q.MSISDN})},
			IMSI: imsi, TPDU: mo[0],
		}, ForwardSMResult{Parameter: Some(ForwardSMResultParam{SMRPUI: ui})},
			ForwardSMError{Code: SMDeliveryFailure, Parameter: SMDeliveryFailureParam{Cause: ServiceCentreCongestion}}),
		procedure[AlertServiceCentreRequest, AlertServiceCentreReply]("AlertServiceCentre", (*Peer).StartAlertServiceCentre,
			AlertServiceCentreRequest{
				MSISDN: DummyMSISDN, IMSI: imsi, ServiceCentreAddress: q.ServiceCentreAddress,
				SMSGMSCAlertEvent: Some(MSAvailableForMTSMS),
			}, AlertServiceCentreResult{}, AlertServiceCentreError{Code: SystemFailure, NetworkResource: Some(uint8(0))}),
		deliveryReportCase(SMServingNodeList{}, SMServingNodeList{}),
		procedure[ReadyForSMRequest, ReadyForSMReply]("ReadyForSM", (*Peer).StartReadyForSM, ReadyForSMRequest{
			IMSI: imsi, AlertReason: MSPresent, MaximumUEAvailabilityTime: Some(uint32(0)),
		}, ReadyForSMResult{Parameter: Some(ReadyForSMResultParam{})},
			ReadyForSMError{Code: UnknownSubscriberCode, Parameter: Some(ReadyForSMErrorParam{Diagnostic: Some(IMSIUnknown)})}),
	}
}

func deliveryReportRequest(failed SMServingNodeList) ReportSMDeliveryStatusRequest {
	return ReportSMDeliveryStatusRequest{
		MSISDN: syntheticQuery.MSISDN, ServiceCentreAddress: syntheticQuery.ServiceCentreAddress,
		DeliveryOutcome: DeliveryAbsentSubscriber, FailedSMServingNodes: failed,
	}
}

func deliveryReportCase(failed, registered SMServingNodeList) procedureCase {
	result := ReportSMDeliveryStatusResult{Parameter: Some(ReportSMDeliveryStatusResultParam{
		StoredMSISDN: Some(Address{Digits: "99900004"}), RegisteredSMServingNodes: registered,
	})}
	return procedure[ReportSMDeliveryStatusRequest, ReportSMDeliveryStatusReply]("ReportSM-DeliveryStatus",
		(*Peer).StartReportSMDeliveryStatus, deliveryReportRequest(failed), result, ReportSMDeliveryStatusError{Code: MessageWaitingListFull})
}

// Use each operation's public End API. ReturnError sends a MAP reply,
// so the caller must receive the exact typed value with a nil Go error.
func procedureEnd(ctx context.Context, in Inbound, reply any) error {
	switch h := in.(type) {
	case *SRISMInbound:
		if r, ok := reply.(SRISMResult); ok {
			return h.Respond(ctx, r)
		}
		return h.ReturnError(ctx, reply.(SRISMError))
	case interface {
		Respond(context.Context, ForwardSMResult) error
		ReturnError(context.Context, ForwardSMError) error
	}:
		if r, ok := reply.(ForwardSMResult); ok {
			return h.Respond(ctx, r)
		}
		return h.ReturnError(ctx, reply.(ForwardSMError))
	case *AlertServiceCentreInbound:
		if _, ok := reply.(AlertServiceCentreResult); ok {
			return h.Respond(ctx)
		}
		return h.ReturnError(ctx, reply.(AlertServiceCentreError))
	case *ReportSMDeliveryStatusInbound:
		if r, ok := reply.(ReportSMDeliveryStatusResult); ok {
			return h.Respond(ctx, r)
		}
		return h.ReturnError(ctx, reply.(ReportSMDeliveryStatusError))
	case *ReadyForSMInbound:
		if r, ok := reply.(ReadyForSMResult); ok {
			return h.Respond(ctx, r)
		}
		return h.ReturnError(ctx, reply.(ReadyForSMError))
	default:
		panic("unhandled MAP operation")
	}
}

// A terminal Continue can complete the Invoke before the empty End
// arrives. Require cleanup well before the five-second request timeout.
func requireProcedureDrain(t *testing.T, nodes ...*Node) {
	t.Helper()
	deadline := time.Now().Add(time.Second)
	for _, n := range nodes {
		for {
			stats := n.Stats()
			if stats == (Stats{}) {
				break
			}
			if stats != (Stats{Dialogues: 1}) || time.Now().After(deadline) {
				t.Fatalf("%s did not drain: %+v", n.cfg.ID, stats)
			}
			time.Sleep(time.Millisecond)
		}
		n.mu.Lock()
		accepted, queued := len(n.accepted), n.queue.Len()
		n.mu.Unlock()
		if accepted != 0 || queued != 0 {
			t.Fatalf("%s retained %d accepted, %d queued", n.cfg.ID, accepted, queued)
		}
	}
}

func requireProcedureDecision(t *testing.T, in Inbound, wantErr error) {
	t.Helper()
	select {
	case <-in.Done():
		if in.Err() != wantErr {
			t.Fatalf("inbound error = %v, want %v", in.Err(), wantErr)
		}
	default:
		t.Fatal("inbound handle still open")
	}
	wantRetry := wantErr
	if wantRetry == nil {
		wantRetry = ErrDecided
	}
	if err := in.Ignore(); err != wantRetry {
		t.Fatalf("reused handle returned %v, want %v", err, wantRetry)
	}
}

func runProcedure(t *testing.T, op procedureCase, from, to *Peer, path string, reply any) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 4*time.Second)
	defer cancel()
	pending := op.start(t, ctx, from)
	in := pending.receive(t, ctx, to)
	if from.node.Stats() != (Stats{Pending: 1, Dialogues: 1}) || to.node.Stats() != (Stats{Inbound: 1}) {
		t.Fatal("admission", from.node.Stats(), to.node.Stats())
	}
	if path == "ContinueEnd" {
		pending.accept(t, ctx, in)
	}
	var err error
	if path == "TerminalContinue" {
		err = pending.terminalContinue(ctx, in, reply)
	} else {
		err = procedureEnd(ctx, in, reply)
	}
	if err != nil {
		t.Fatal(err)
	}
	requireProcedureDecision(t, in, nil)
	pending.complete(t, ctx, reply, nil)
	select {
	case <-pending.accepted:
		if path == "DirectEnd" {
			t.Fatal("unexpected Continue")
		}
	default:
		if path != "DirectEnd" {
			t.Fatal("missing Continue")
		}
	}
	requireProcedureDrain(t, from.node, to.node)
	requireRemoteReleased(t, from, in)
}

func requireRemoteReleased(t *testing.T, from *Peer, in Inbound) {
	t.Helper()
	if id := in.state().localID; id != "" && from.node.calls.HasRemote(from.port.Remote(), id) {
		t.Fatal("retained responder transaction ID")
	}
}

func (pending pendingProcedure) accept(t *testing.T, ctx context.Context, in Inbound) {
	t.Helper()
	if err := in.state().Continue(ctx); err != nil {
		t.Fatal(err)
	}
	select {
	case <-pending.accepted:
	case <-ctx.Done():
		t.Fatal("missing acceptance")
	}
}

func procedureMatrix(t *testing.T, left, right *Peer, cases []procedureCase) {
	t.Helper()
	directions := []struct {
		name     string
		from, to *Peer
	}{{"Forward", left, right}, {"Reverse", right, left}}
	for _, op := range cases {
		answers := []struct {
			name  string
			reply any
		}{{"Success", op.result}, {"MAPError", op.failure}}
		for _, d := range directions {
			for _, answer := range answers {
				for _, path := range []string{"DirectEnd", "ContinueEnd", "TerminalContinue"} {
					t.Run(op.name+"/"+d.name+"/"+answer.name+"/"+path, func(t *testing.T) {
						runProcedure(t, op, d.from, d.to, path, answer.reply)
					})
				}
			}
		}
	}
}

// Keep all twelve dialogues open together. Both nodes allocate the same
// originating IDs on fresh links, so an ID alone cannot identify a call.
func overlappingProcedures(t *testing.T, left, right *Peer, disconnect func()) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 4*time.Second)
	defer cancel()
	type exchange struct {
		from, to *Peer
		pending  pendingProcedure
		in       Inbound
		reply    any
	}
	var calls []exchange
	cases := procedureCases(t)
	for i, op := range cases {
		a, b := op.start(t, ctx, left), op.start(t, ctx, right)
		if a.id != b.id {
			t.Fatal("expected matching TIDs in opposite directions")
		}
		x, y := op.result, op.failure
		if i%2 == 1 {
			x, y = y, x
		}
		calls = append(calls, exchange{from: left, to: right, pending: a, reply: x},
			exchange{from: right, to: left, pending: b, reply: y})
	}
	for i := range calls {
		c := &calls[i]
		c.in = c.pending.receive(t, ctx, c.to)
		c.pending.accept(t, ctx, c.in)
		if !c.from.node.calls.HasRemote(c.from.port.Remote(), c.in.state().localID) {
			t.Fatal("missing responder transaction ID")
		}
	}
	want := Stats{Pending: len(cases), Dialogues: len(cases), Inbound: len(cases)}
	for _, p := range []*Peer{left, right} {
		if got := p.node.Stats(); got != want {
			t.Fatalf("overlap %+v, want %+v", got, want)
		}
	}
	var wantErr error
	if disconnect != nil {
		disconnect()
		wantErr = ErrTransport
		for _, p := range []*Peer{left, right} {
			select {
			case <-p.conn.done:
			case <-ctx.Done():
				t.Fatal("peer did not retire")
			}
		}
	} else {
		for i := len(calls) - 1; i >= 0; i-- {
			c := calls[i]
			if err := procedureEnd(ctx, c.in, c.reply); err != nil {
				t.Fatal(err)
			}
		}
	}
	for _, c := range calls {
		if disconnect != nil {
			c.reply = nil
		}
		c.pending.complete(t, ctx, c.reply, wantErr)
		select {
		case <-c.in.Done():
		case <-ctx.Done():
			t.Fatal("inbound did not finish")
		}
		requireProcedureDecision(t, c.in, wantErr)
		requireRemoteReleased(t, c.from, c.in)
	}
	requireProcedureDrain(t, left.node, right.node)
}

func TestProcedureMatrixMemory(t *testing.T) {
	a := transportNode(t)
	b, err := NewNode(Config{ID: "remote"})
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()
	left, right, err := ConnectMemory(a, b, 16)
	if err != nil {
		t.Fatal(err)
	}
	procedureMatrix(t, left, right, procedureCases(t))
	t.Run("ReverseCompletion", func(t *testing.T) { overlappingProcedures(t, left, right, nil) })
	t.Run("Disconnect", func(t *testing.T) { overlappingProcedures(t, left, right, left.Close) })
}

// Register one callback at a time. Every other operation must receive
// the same correlated Reject without invoking the registered callback.
func TestProcedureDispatch(t *testing.T) {
	cases := procedureCases(t)
	for i, op := range cases {
		t.Run(op.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				p, q := memoryPeers(t)
				ctx, cancel := context.WithCancel(t.Context())
				defer cancel()
				var count atomic.Int64
				all := loadHandlers(cases, func(j int, _ string) any {
					if count.Load() == 0 {
						return cases[j].result
					}
					return cases[j].failure
				}, &count)
				single := [...]Handlers{
					{OnSRISM: all.OnSRISM},
					{OnMTForwardSM: all.OnMTForwardSM},
					{OnMOForwardSM: all.OnMOForwardSM},
					{OnAlertServiceCentre: all.OnAlertServiceCentre},
					{OnReportSMDeliveryStatus: all.OnReportSMDeliveryStatus},
					{OnReadyForSM: all.OnReadyForSM},
				}
				if len(single) != len(cases) || len(single) != reflect.TypeFor[Handlers]().NumField() {
					t.Fatal("every handler needs a procedure fixture and isolated registration")
				}
				exit := make(chan error, 1)
				go func() { exit <- q.node.Serve(ctx, single[i]) }()
				for j, other := range cases {
					if i == j {
						continue
					}
					call := other.start(t, ctx, p)
					call.complete(t, ctx, nil, ComponentReject{HasInvokeID: true, InvokeID: 1, Problem: Problem{Class: InvokeProblem, Code: 1}})
				}
				for _, want := range []any{op.result, op.failure} {
					if err := op.exchange(ctx, p, want); err != nil {
						t.Fatal(err)
					}
				}
				cancel()
				if err := <-exit; err != context.Canceled || count.Load() != 2 {
					t.Fatal(err, count.Load())
				}
				for _, peer := range []*Peer{p, q} {
					if d := peer.DiscardStats(); d != (DiscardStats{Generation: peer.TransportStats().Generation}) {
						t.Fatal("missing handler counted as discarded ingress", d)
					}
				}
				requireProcedureDrain(t, p.node, q.node)
			})
		})
	}
}

func TestProcedureMismatchedResponse(t *testing.T) {
	for _, op := range procedureCases(t) {
		t.Run(op.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				p, q := memoryPeers(t)
				call := op.start(t, t.Context(), p)
				in := call.receive(t, t.Context(), q)
				// Match TID and Invoke ID. Swap the two Gateway v3 opcodes
				// even though the accepting dialogue is identical.
				var wrong interface{ Marshal() ([]byte, error) } = codec.SRISMResponse{
					Kind: codec.End, Accept: true, DTID: call.id, InvokeID: 1,
					Reply: SRISMResult{IMSI: "001010000000042", NetworkNodeNumber: "99900003"},
				}
				if in.state().profile == codec.GatewayV3SRISM {
					wrong = codec.ReportSMDeliveryStatusResponse{
						Kind: codec.End, Accept: true, DTID: call.id, InvokeID: 1,
						Reply: ReportSMDeliveryStatusResult{Parameter: Some(ReportSMDeliveryStatusResultParam{})},
					}
				}
				raw, err := wrong.Marshal()
				if err != nil {
					t.Fatal(err)
				}
				p.deliver(link.Message{From: p.port.Remote(), Data: raw})
				if got := p.node.Stats(); got != (Stats{Pending: 1, Dialogues: 1, Dropped: 1}) {
					t.Fatal(got)
				}
				if err := procedureEnd(t.Context(), in, op.result); err != nil {
					t.Fatal(err)
				}
				call.complete(t, t.Context(), op.result, nil)
				if got := p.node.Stats(); got != (Stats{Dropped: 1}) {
					t.Fatal(got)
				}
				requireProcedureDrain(t, q.node)
			})
		})
	}
}
