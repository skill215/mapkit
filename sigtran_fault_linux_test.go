// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Single-ended DATA route rejection, real SCCP bounds and deterministic transport failure tests.
// SPDX-AI-Date: 2026-12-19

//go:build linux && mapkit_sctp

package mapkit

import (
	"context"
	"strings"
	"sync/atomic"
	"syscall"
	"testing"
	"testing/synctest"

	m3ua "github.com/gomaja/go-m3ua"
	"github.com/gomaja/go-m3ua/messages/params"

	"github.com/skill215/mapkit/codec"
	"github.com/skill215/mapkit/internal/link"
	"github.com/skill215/mapkit/sigtran"
)

// Keep the real admission, workers, DATA builder, SCCP and TCAP dispatch.
// Control only the upstream write and the local readiness observation.
type faultEndpoint struct {
	*controlledEndpoint
	wire      sigtranDriver
	epoch     atomic.Uint64
	gate      chan struct{}
	sent      chan m3ua.DataRequest
	short     bool
	submitErr error
}

func (d *faultEndpoint) observe() (SIGTRANBlock, error) {
	if !d.wire.sameAssociation(m3ua.AssociationID(syntheticPath.Association), d.epoch.Load()) {
		return SIGTRANBlockedRoute, ErrTransport
	}
	return d.controlledEndpoint.observe()
}

func (d *faultEndpoint) Write(f link.Frame) error {
	select {
	case <-d.gate:
	case <-d.closed:
		return ErrTransport
	}
	return d.wire.writeFrame(f, func(ctx context.Context, req m3ua.DataRequest) (int, error) {
		select {
		case d.sent <- req:
		case <-ctx.Done():
			return 0, ctx.Err()
		}
		if d.submitErr != nil {
			return 0, d.submitErr
		}
		n := len(req.ProtocolData.Data)
		if d.short {
			return n - 1, nil
		}
		return n, nil
	})
}

func openFault(t *testing.T, n *Node, cfg SIGTRANConfig, short bool) (*SIGTRANLink, *Peer, *faultEndpoint) {
	t.Helper()
	d := &faultEndpoint{controlledEndpoint: controlled(SIGTRANUnblocked), gate: make(chan struct{}), sent: make(chan m3ua.DataRequest, 8), short: short}
	d.epoch.Store(syntheticPath.Epoch)
	l, err := openSIGTRAN(t.Context(), n, cfg, func(ctx context.Context, c SIGTRANConfig, e *linkEvidence) (endpointDriver, error) {
		d.wire = sigtranDriver{ctx: ctx, path: syntheticPath, key: sigtranKey(c.Outbound.Scope), out: c.Outbound, in: c.Inbound,
			inStreams: 3, notices: &e.notices, usable: func() bool { return e.usable(d.observe()) }}
		return d, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(l.Close)
	if err = l.WaitReady(t.Context()); err != nil {
		t.Fatal(err)
	}
	p, err := l.Peer()
	if err != nil {
		t.Fatal(err)
	}
	return l, p, d
}

func startFaultCall(t *testing.T, p *Peer, q SRISMRequest, queued bool) *SRISMCall {
	t.Helper()
	c, err := p.StartSRISM(t.Context(), q)
	if err != nil || c.Info().BeginEnqueued != queued {
		t.Fatal("unexpected Begin submission", err)
	}
	return c
}

func faultAnswer(c *SRISMCall) codec.SRISMResponse {
	k := c.Info()
	return codec.SRISMResponse{Kind: codec.End, DTID: k.TransactionID, InvokeID: k.InvokeID, Accept: true, Reply: UnknownSubscriber{}}
}

func (d *faultEndpoint) deliver(p *Peer, m *m3ua.DataMessage) {
	if f, pass := d.wire.ingress(m); pass {
		p.receiveFrame(d.wire.path, f)
	}
}

// R1. Every injected message carries the exact result for the live Invoke.
// A contract violation would complete it, bind an OTID or enter TCAP accounting.
func TestSIGTRANEndpointRouteBeforeLookup(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		n := transportNode(t)
		cfg := endpointConfig()
		r := &cfg.Inbound
		r.Scope.NetworkAppearance = Some(uint32(0))
		cfg.Outbound.Scope = r.Scope
		r.Calling.GlobalTitle = Some(sigtran.GlobalTitle{Digits: "99912345", NumberingPlan: 1, NatureOfAddress: 4})
		l, p, d := openFault(t, n, cfg, false)
		c := startFaultCall(t, p, syntheticQuery, true)
		d.gate <- struct{}{}
		<-d.sent
		k := c.Info()
		raw, err := faultAnswer(c).Marshal()
		if err != nil {
			t.Fatal(err)
		}
		data := func(msg sigtran.Message) []byte {
			b, err := msg.Marshal()
			if err != nil {
				t.Fatal(err)
			}
			return b
		}
		u := sigtran.UDT{Called: r.Called, Calling: r.Calling, Payload: raw}
		base := func() *m3ua.DataMessage {
			return &m3ua.DataMessage{AS: d.wire.key, Scope: destinationReport(d.wire.key, r.DPC, m3ua.DestinationAvailable).Scope,
				Stream: 1, Association: m3ua.AssociationID(syntheticPath.Association), Epoch: syntheticPath.Epoch,
				ProtocolData: &params.ProtocolDataPayload{OriginatingPointCode: uint32(r.OPC), DestinationPointCode: uint32(r.DPC),
					ServiceIndicator: params.ServiceIndSCCP, NetworkIndicator: 2, Data: data(u)}}
		}
		notice := base()
		notice.ProtocolData.Data = data(sigtran.UDTS{Called: r.Called, Calling: r.Calling, Cause: 4, Returned: raw})
		d.deliver(p, notice)
		if l.Status().Notices != 1 || n.Stats() != (Stats{Pending: 1, Dialogues: 1}) {
			t.Fatal(l.Status(), n.Stats())
		}
		var rejected uint64
		reject := func(name string, m *m3ua.DataMessage) {
			t.Helper()
			d.deliver(p, m)
			rejected++
			s := l.Status()
			if !s.Ready || s.RejectedRoutes != rejected || s.Notices != 1 || c.Info() != k ||
				p.IngressStats() != (IngressStats{Generation: k.Generation, RouteMismatch: rejected}) ||
				p.DiscardStats() != (DiscardStats{Generation: k.Generation}) ||
				n.Stats() != (Stats{Pending: 1, Dialogues: 1, Dropped: rejected}) {
				t.Fatal(name, s, n.Stats(), p.IngressStats(), p.DiscardStats())
			}
			select {
			case <-c.Done():
				t.Fatal(name, "completed")
			case <-c.Accepted():
				t.Fatal(name, "accepted")
			default:
			}
		}
		for name, change := range map[string]func(*m3ua.DataMessage){
			"association":    func(m *m3ua.DataMessage) { m.Association++ },
			"epoch":          func(m *m3ua.DataMessage) { m.Epoch++ },
			"control stream": func(m *m3ua.DataMessage) { m.Stream = 0 },
			"stream range":   func(m *m3ua.DataMessage) { m.Stream = 3 },
			"AS":             func(m *m3ua.DataMessage) { m.AS.RoutingContext++ },
			"RC":             func(m *m3ua.DataMessage) { m.Scope.RoutingContexts[0]++ },
			"absent RC":      func(m *m3ua.DataMessage) { m.Scope.RoutingContextSet = false; m.Scope.RoutingContexts = nil },
			"multiple RCs":   func(m *m3ua.DataMessage) { m.Scope.RoutingContexts = []uint32{1, 2} },
			"wrong NA":       func(m *m3ua.DataMessage) { m.Scope.NetworkAppearance++ },
			"NA presence":    func(m *m3ua.DataMessage) { m.Scope.NetworkAppearanceSet = false },
			"OPC":            func(m *m3ua.DataMessage) { m.ProtocolData.OriginatingPointCode++ },
			"DPC":            func(m *m3ua.DataMessage) { m.ProtocolData.DestinationPointCode++ },
			"NI":             func(m *m3ua.DataMessage) { m.ProtocolData.NetworkIndicator++ },
			"SI":             func(m *m3ua.DataMessage) { m.ProtocolData.ServiceIndicator++ },
			"MP":             func(m *m3ua.DataMessage) { m.ProtocolData.MessagePriority = 4 },
			"SLS":            func(m *m3ua.DataMessage) { m.ProtocolData.SignallingLinkSelection = 16 },
		} {
			m := base()
			change(m)
			reject(name, m)
		}
		for _, party := range []string{"called", "calling"} {
			for _, field := range []string{"SSN", "routing", "point code", "digits", "translation", "plan", "nature"} {
				v := u
				a := &v.Called
				if party == "calling" {
					a = &v.Calling
				}
				gt, _ := a.GlobalTitle.Get()
				switch field {
				case "SSN":
					a.SSN++
				case "routing":
					a.RouteOnGT = !a.RouteOnGT
				case "point code":
					a.PointCode = Some(uint16(27))
				case "digits":
					gt.Digits = "99988888"
				case "translation":
					gt.TranslationType++
				case "plan":
					gt.NumberingPlan = 6
				case "nature":
					gt.NatureOfAddress = 3
				}
				a.GlobalTitle = Some(gt)
				m := base()
				m.ProtocolData.Data = data(v)
				reject(party+" "+field, m)
			}
		}
		valid := base()
		valid.Stream = 2
		valid.ProtocolData.MessagePriority, valid.ProtocolData.SignallingLinkSelection = 3, 15
		d.deliver(p, valid)
		checkOutcome(t, c.Done(), SRISMOutcome{Reply: UnknownSubscriber{}})
		l.Close()
		if n.Stats() != (Stats{Dropped: rejected}) || l.Status().RejectedRoutes != rejected || l.Status().Notices != 1 {
			t.Fatal(n.Stats(), l.Status())
		}
	})
}

// Size the encoded Begin, including BER length fields and the four-octet OTID.
func queryAtLimit(t *testing.T, size int) SRISMRequest {
	t.Helper()
	for n := 1; n <= 220; n++ {
		q := syntheticQuery
		q.CorrelationID = Some(CorrelationID{SIPURIB: "sip:" + strings.Repeat("a", n) + "@example.invalid"})
		raw, err := (codec.SRISMBegin{OTID: "\x00\x00\x00\x01", InvokeID: 1, Request: q}).Marshal()
		if err != nil {
			t.Fatal(err)
		}
		if len(raw) == size {
			return q
		}
	}
	t.Fatalf("no Begin of length %d", size)
	return SRISMRequest{}
}

func TestSIGTRANEndpointUDTBudget(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		n := transportNode(t)
		cfg := endpointConfig()
		r := &cfg.Outbound
		for _, a := range []*sigtran.Address{&r.Calling, &r.Called} {
			a.GlobalTitle = Some(sigtran.GlobalTitle{Digits: "999123456789012", NumberingPlan: 1, NatureOfAddress: 4})
		}
		max, err := sigtran.MaxPayload(r.Called, r.Calling)
		if err != nil {
			t.Fatal(err)
		}
		l, p, d := openFault(t, n, cfg, false)
		c := startFaultCall(t, p, queryAtLimit(t, max), true)
		d.gate <- struct{}{}
		req := <-d.sent
		msg, err := sigtran.ParseSCCP(req.ProtocolData.Data)
		if err != nil {
			t.Fatal(err)
		}
		u := msg.(sigtran.UDT)
		if len(u.Payload) != max || u.Called != r.Called || u.Calling != r.Calling || !u.ReturnOnError ||
			req.AS != d.wire.key || req.ProtocolData.DestinationPointCode != uint32(r.DPC) || req.ProtocolData.OriginatingPointCode != uint32(r.OPC) {
			t.Fatal("incorrect outbound route or size", len(u.Payload), max)
		}
		over := startFaultCall(t, p, queryAtLimit(t, max+1), false)
		checkOutcome(t, over.Done(), SRISMOutcome{Err: ErrTransport})
		if p.TransportStats() != (TransportStats{Generation: c.Info().Generation, Oversized: 1}) ||
			n.Stats() != (Stats{Pending: 1, Dialogues: 1}) || !l.Status().Ready {
			t.Fatal(p.TransportStats(), n.Stats())
		}
		d.inject(t, faultAnswer(c))
		checkOutcome(t, c.Done(), SRISMOutcome{Reply: UnknownSubscriber{}})
		requireProcedureDrain(t, n)
	})
}

func TestSIGTRANEndpointWriteFailure(t *testing.T) {
	for _, block := range []SIGTRANBlock{SIGTRANBlockedSCTP, SIGTRANBlockedAS, SIGTRANBlockedDestination} {
		synctest.Test(t, func(t *testing.T) {
			n := transportNode(t)
			short := block == SIGTRANBlockedSCTP
			l, p, d := openFault(t, n, endpointConfig(), short)
			c := startFaultCall(t, p, syntheticQuery, true)
			synctest.Wait()
			if !short {
				d.block.Store(uint32(block))
			}
			// The writer was stopped between local enqueue and its live check.
			d.gate <- struct{}{}
			<-l.Done()
			checkOutcome(t, c.Done(), SRISMOutcome{Err: ErrTransport})
			if (len(d.sent) == 1) != short || !c.Info().BeginEnqueued || !p.TransportStats().DriverFailed ||
				l.Status() != (SIGTRANLinkStatus{Generation: c.Info().Generation, BlockedBy: block, Retired: true}) || l.Err() != ErrTransport {
				t.Fatal(block, l.Status(), p.TransportStats(), len(d.sent))
			}
			requireProcedureDrain(t, n)
		})
	}
}

// Inject the two outcomes observed on the pinned DATA path into the
// existing writer. A canceled Begin can already be owned by the writer.
// Neither submission outcome may replay it or release a queued successor.
func TestSIGTRANDataWriteOutcomes(t *testing.T) {
	for _, tc := range []struct {
		outcome m3ua.DataSendOutcome
		cause   error
	}{
		{m3ua.DataNotSent, syscall.EAGAIN},
		{m3ua.DataSendIndeterminate, syscall.ECONNRESET},
	} {
		t.Run(tc.outcome.String(), func(t *testing.T) {
			for _, canceled := range []bool{false, true} {
				synctest.Test(t, func(t *testing.T) {
					n := transportNode(t)
					l, p, d := openFault(t, n, endpointConfig(), false)
					d.submitErr = &m3ua.DataWriteError{AS: d.wire.key, Stream: 1, Outcome: tc.outcome, Err: tc.cause}
					ctx, cancel := context.WithCancel(t.Context())
					defer cancel()
					first, err := p.StartSRISM(ctx, syntheticQuery)
					if err != nil || !first.Info().BeginEnqueued {
						t.Fatal("first Begin", err)
					}
					synctest.Wait()
					second := startFaultCall(t, p, syntheticQuery, true)
					want := ErrTransport
					if canceled {
						cancel()
						synctest.Wait()
						want = context.Canceled
					}
					close(d.gate) // all subsequent attempts would also be observable
					<-l.Done()
					checkOutcome(t, first.Done(), SRISMOutcome{Err: want})
					checkOutcome(t, second.Done(), SRISMOutcome{Err: ErrTransport})
					if len(d.sent) != 1 || l.Err() != ErrTransport || !p.TransportStats().DriverFailed {
						t.Fatal(canceled, len(d.sent), l.Err(), p.TransportStats())
					}
					msg, err := sigtran.ParseSCCP((<-d.sent).ProtocolData.Data)
					udt, ok := msg.(sigtran.UDT)
					if err != nil || !ok {
						t.Fatal("missing submitted UDT", err)
					}
					begin, err := codec.ParseSRISMBegin(udt.Payload)
					if err != nil || begin.OTID != first.Info().TransactionID || begin.InvokeID != first.Info().InvokeID {
						t.Fatal("wrong submission", begin, err)
					}
					requireProcedureDrain(t, n)
				})
			}
		})
	}
}

// One worker can lose eligibility while the other is about to submit.
// A subsequent healthy sample cannot resurrect this generation.
func TestSIGTRANEndpointFirstLoss(t *testing.T) {
	for _, monitor := range []bool{false, true} {
		synctest.Test(t, func(t *testing.T) {
			n := transportNode(t)
			l, p, d := openFault(t, n, endpointConfig(), false)
			c := startFaultCall(t, p, syntheticQuery, true)
			synctest.Wait()
			// Pause the reader between the live check and workerFailed.
			if l.evidence.usable(SIGTRANBlockedAS, nil) {
				t.Fatal("accepted AS loss")
			}
			refused := startFaultCall(t, p, syntheticQuery, false)
			checkOutcome(t, refused.Done(), SRISMOutcome{Err: ErrTransport})
			if !c.Info().BeginEnqueued || len(p.port.(*transportPort).out) != 0 {
				t.Fatal("submission crossed the observed loss")
			}
			if monitor {
				l.advance(syntheticPath, SIGTRANBlockedDestination, nil)
			} else {
				d.gate <- struct{}{} // The writer samples healthy state.
			}
			<-l.Done()
			checkOutcome(t, c.Done(), SRISMOutcome{Err: ErrTransport})
			if l.Status().BlockedBy != SIGTRANBlockedAS || len(d.sent) != 0 {
				t.Fatal("lost original cause or sent after loss", l.Status(), len(d.sent))
			}
		})
	}
}
