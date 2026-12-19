// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Deterministic multi-binding driver, atomic provisioning, wire rejection and ownership checks.
// SPDX-AI-Date: 2026-12-19

//go:build linux && mapkit_sctp

package mapkit

import (
	"context"
	"fmt"
	"io"
	"math"
	"net/netip"
	"testing"
	"testing/synctest"
	"time"

	m3ua "github.com/gomaja/go-m3ua"
	"github.com/gomaja/go-m3ua/messages/params"

	"github.com/skill215/mapkit/codec"
	"github.com/skill215/mapkit/internal/link"
	"github.com/skill215/mapkit/sigtran"
)

// Same SSN, distinct titles, different return legs. One extra packed
// digit octet makes the second UDT budget smaller by exactly one.
func sharedConfig(profile AssociationProfile) AssociationConfig {
	c := ipspConfig()
	c.Profile = profile
	if profile != AssociationIPSPSingle {
		c.Up, c.Active = 0, 0
	}
	title := func(digits string) sigtran.Address {
		return sigtran.Address{SSN: 6, RouteOnGT: true, GlobalTitle: Some(sigtran.GlobalTitle{Digits: digits, NumberingPlan: 1, NatureOfAddress: 4})}
	}
	first := &c.Bindings[0]
	first.ID = "home"
	first.Inbound.Calling = title("99900001")
	first.Outbound.Calling = title("99900004")
	second := *first
	second.ID = "other"
	second.Inbound.Called = title("99900006")
	second.Outbound.Calling = title("9990000555")
	c.Bindings = append(c.Bindings, second)
	return c
}

type sharedEndpoint struct {
	*controlledEndpoint
	wire sigtranDriver
	sent chan link.Frame
	gate chan struct{}
}

func (d *sharedEndpoint) factory(ctx context.Context, c SIGTRANConfig, e *linkEvidence) (endpointDriver, error) {
	path := syntheticPath
	path.Remote = c.PeerID
	e.streams.Store(&streamCounts{3, 3})
	d.wire = sigtranDriver{ctx: ctx, routes: e.routes, in: c.Inbound, out: c.Outbound, key: sigtranKey(e.routes.scopes.as), path: path, inStreams: 3, notices: &e.notices, usable: func() bool { return e.usable(d.observe()) }}
	return d, nil
}
func (d *sharedEndpoint) connect(bound func(netip.AddrPort)) (link.Path, error) {
	bound(netip.MustParseAddrPort("127.0.0.1:3000"))
	return d.wire.path, nil
}
func (d *sharedEndpoint) Write(f link.Frame) error {
	return d.wire.writeFrame(f, func(_ context.Context, req m3ua.DataRequest) (int, error) {
		// Expose only the actual SCCP output and selected local path.
		select {
		case d.sent <- link.Frame{Path: f.Path, Data: req.ProtocolData.Data}:
		case <-d.closed:
			return 0, io.EOF
		}
		if d.gate != nil {
			select {
			case <-d.gate:
			case <-d.closed:
				return 0, io.EOF
			}
		}
		return len(req.ProtocolData.Data), nil
	})
}

type sharedFixture struct {
	*testing.T
	*Association
	n    *Node
	d    *sharedEndpoint
	a, b *Peer
}

func openShared(t *testing.T, n *Node, c AssociationConfig, blocked bool) *sharedFixture {
	t.Helper()
	d := &sharedEndpoint{controlledEndpoint: controlled(SIGTRANUnblocked), sent: make(chan link.Frame, 32)}
	if blocked {
		d.gate = make(chan struct{})
	}
	a, err := openAssociation(t.Context(), n, c, d.factory)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(a.Close)
	if err := a.WaitReady(t.Context()); err != nil {
		t.Fatal(err)
	}
	p, err := a.Peer("home")
	if err != nil {
		t.Fatal(err)
	}
	q, err := a.Peer("other")
	if err != nil {
		t.Fatal(err)
	}
	if p.conn != q.conn || p.TransportStats().Generation == q.TransportStats().Generation {
		t.Fatal("incorrect generation or connection")
	}
	return &sharedFixture{t, a, n, d, p, q}
}

func eachShared(t *testing.T, run func(*testing.T, AssociationConfig)) {
	t.Helper()
	for _, profile := range []AssociationProfile{AssociationASP, AssociationSGP, AssociationIPSPSingle} {
		t.Run(fmt.Sprint(profile), func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) { run(t, sharedConfig(profile)) })
		})
	}
}

func (f *sharedFixture) frame(route sigtran.Route, data []byte) *m3ua.DataMessage {
	body, err := (sigtran.UDT{Calling: route.Calling, Called: route.Called, Payload: data}).Marshal()
	if err != nil {
		f.Fatal(err)
	}
	w := &f.d.wire
	return &m3ua.DataMessage{AS: w.key, Scope: destinationReport(w.key, route.DPC, m3ua.DestinationAvailable).Scope, Stream: 1, Association: m3ua.AssociationID(w.path.Association), Epoch: w.path.Epoch,
		ProtocolData: params.NewProtocolDataPayload(uint32(route.OPC), uint32(route.DPC), params.ServiceIndSCCP, 2, 0, 0, body)}
}
func (f *sharedFixture) inject(m *m3ua.DataMessage) {
	if frame, ok := f.d.wire.ingress(m); ok {
		f.link.receiveBinding(frame)
	}
}

type wireMarshaler interface{ Marshal() ([]byte, error) }

func (f *sharedFixture) deliver(i int, msg wireMarshaler) {
	f.Helper()
	data, err := msg.Marshal()
	if err != nil {
		f.Fatal(err)
	}
	f.inject(f.frame(f.d.wire.routes.entries[i].cfg.Inbound, data))
}

func (f *sharedFixture) written(i int) []byte {
	f.Helper()
	var sent link.Frame
	select {
	case sent = <-f.d.sent:
	case <-time.After(time.Second):
		f.Fatal("missing write")
	}
	b := f.d.wire.routes.entries[i].cfg
	msg, err := sigtran.ParseSCCP(sent.Data)
	u, ok := msg.(sigtran.UDT)
	if err != nil || !ok || sent.Path != f.link.ports[i].path || u.Called != b.Outbound.Called || u.Calling != b.Outbound.Calling {
		f.Fatal("incorrect reply leg", b.ID, sent.Path, err)
	}
	return u.Payload
}

func (f *sharedFixture) status(id string) BindingStatus {
	f.Helper()
	s, err := f.BindingStatus(id)
	if err != nil {
		f.Fatal(err)
	}
	return s
}

func (f *sharedFixture) receive(id string) *SRISMInbound {
	f.Helper()
	in, err := f.n.Receive(f.Context())
	if err != nil || in.Info().PeerID != id {
		f.Fatal(in, err)
	}
	return in.(*SRISMInbound)
}

func TestSIGTRANSharedAtomicOpen(t *testing.T) {
	eachShared(t, func(t *testing.T, c AssociationConfig) {
		n := transportNode(t)
		conflict := endpointConfig()
		conflict.PeerID = "other"
		existing := startControlled(t, t.Context(), n, conflict, controlled(SIGTRANBlockedAS))
		synctest.Wait()
		if a, err := OpenAssociation(t.Context(), n, c); a != nil || err != ErrConfig {
			t.Fatal(a, err)
		}
		n.mu.Lock()
		leaked := n.aliasInUseLocked("home")
		n.mu.Unlock()
		if leaked {
			t.Fatal("partial reservation")
		}
		existing.Close()
		c.Bindings[1].Originate = []Procedure{GatewayV3SRISM}
		c.Bindings[1].Receive = []Procedure{}
		d := &sharedEndpoint{controlledEndpoint: controlled(SIGTRANBlockedAS), sent: make(chan link.Frame, 4)}
		a, err := openAssociation(t.Context(), n, c, d.factory)
		if err != nil {
			t.Fatal(err)
		}
		defer a.Close()
		clear(c.Bindings[1].Originate)
		clear(c.Bindings)
		synctest.Wait()
		for _, id := range []string{"home", "other"} {
			if p, err := a.Peer(id); p != nil || err != ErrNotReady {
				t.Fatal(err)
			}
			conflict.PeerID = id
			if l, err := OpenSIGTRAN(t.Context(), n, conflict); l != nil || err != ErrConfig {
				t.Fatal("lost reservation", id, err)
			}
		}
		d.block.Store(uint32(SIGTRANUnblocked))
		if err := a.WaitReady(t.Context()); err != nil {
			t.Fatal(err)
		}
		p, err := a.Peer("other")
		if err != nil {
			t.Fatal(err)
		}
		call := startFaultCall(t, p, syntheticQuery, true)
		a.Close()
		checkOutcome(t, call.Done(), SRISMOutcome{Err: ErrTransport})
		requireRetired(t, n, a.link, p)
	})
}

func TestSIGTRANSharedGenerationExhaustion(t *testing.T) {
	// Exhaust a private allocator with the full table size.
	c := sharedConfig(AssociationIPSPSingle)
	for len(c.Bindings) < 256 {
		b := c.Bindings[0]
		b.ID = fmt.Sprint(len(c.Bindings))
		b.Inbound.Called.SSN = uint8(len(c.Bindings) - 2)
		b.Outbound.Calling.SSN = b.Inbound.Called.SSN
		b.Inbound.Called.PointCode = Some(uint16(0))
		b.Outbound.Calling.PointCode = Some(uint16(0))
		c.Bindings = append(c.Bindings, b)
	}
	n := transportNode(t)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if a, err := OpenAssociation(ctx, n, c); a != nil || err != context.Canceled {
		t.Fatal(err)
	}
	var src generationSource
	src.last.Store(math.MaxUint64 - 255)
	if id, err := src.reserve(uint64(len(c.Bindings))); id != 0 || err != ErrExhausted || src.last.Load() != math.MaxUint64-255 {
		t.Fatal(id, err)
	}
	c.Bindings = append(c.Bindings, BindingConfig{})
	if a, err := OpenAssociation(ctx, n, c); a != nil || err != ErrConfig {
		t.Fatal(err)
	}
}

func TestSIGTRANSharedOwner(t *testing.T) {
	eachShared(t, func(t *testing.T, c AssociationConfig) {
		f := openShared(t, transportNode(t), c, false)
		call := startFaultCall(t, f.a, syntheticQuery, true)
		f.written(0)
		good := faultAnswer(call)
		data, err := good.Marshal()
		if err != nil {
			t.Fatal(err)
		}
		route := c.Bindings[0].Inbound
		var drops uint64
		reject := func(m *m3ua.DataMessage) {
			t.Helper()
			f.inject(m)
			drops++
			if f.Status().RejectedRoutes != drops || f.n.Stats() != (Stats{Pending: 1, Dialogues: 1, Dropped: drops}) {
				t.Fatal("untrusted frame reached TCAP", f.Status(), f.n.Stats())
			}
		}
		for _, party := range []string{"calling", "called"} {
			for _, field := range []string{"ssn", "pc", "digits", "tt", "np", "nai", "ri"} {
				r := route
				addr := &r.Calling
				if party == "called" {
					addr = &r.Called
				}
				gt, _ := addr.GlobalTitle.Get()
				switch field {
				case "ssn":
					addr.SSN++
				case "pc":
					addr.PointCode = Some(uint16(0))
				case "digits":
					gt.Digits = "99900009"
				case "tt":
					gt.TranslationType++
				case "np":
					gt.NumberingPlan = 6
				case "nai":
					gt.NatureOfAddress = 3
				case "ri":
					addr.RouteOnGT = false
				}
				addr.GlobalTitle = Some(gt)
				reject(f.frame(r, data))
			}
		}
		for _, bad := range []func(*m3ua.DataMessage){
			func(m *m3ua.DataMessage) { m.AS.RoutingContext++ },
			func(m *m3ua.DataMessage) { m.Scope.RoutingContextSet = false; m.Scope.RoutingContexts = nil },
			func(m *m3ua.DataMessage) { m.Scope.RoutingContexts[0]++ },
			func(m *m3ua.DataMessage) { m.Scope.RoutingContexts = []uint32{1, 2} },
			func(m *m3ua.DataMessage) { m.Scope.NetworkAppearanceSet = false; m.Scope.NetworkAppearance = 0 },
			func(m *m3ua.DataMessage) { m.Scope.NetworkAppearance++ },
			func(m *m3ua.DataMessage) { m.Stream = 0 },
			func(m *m3ua.DataMessage) { m.Stream = 3 },
			func(m *m3ua.DataMessage) { m.Epoch++ },
			func(m *m3ua.DataMessage) { m.Association++ },
			func(m *m3ua.DataMessage) { m.ProtocolData.DestinationPointCode++ },
			func(m *m3ua.DataMessage) { m.ProtocolData.OriginatingPointCode++ },
			func(m *m3ua.DataMessage) { m.ProtocolData.NetworkIndicator++ },
			func(m *m3ua.DataMessage) { m.ProtocolData.ServiceIndicator++ },
			func(m *m3ua.DataMessage) { m.ProtocolData.MessagePriority = 4 },
			func(m *m3ua.DataMessage) { m.ProtocolData.SignallingLinkSelection = 16 },
		} {
			m := f.frame(route, data)
			bad(m)
			reject(m)
		}
		if got := f.Rejections(); got != (AssociationRejections{Endpoint: 2, Stream: 2, Scope: 6, Label: 6, Party: 14}) {
			t.Fatal("incorrect primary reasons", got)
		}
		if f.a.IngressStats().RouteMismatch != 0 || f.b.IngressStats().RouteMismatch != 0 {
			t.Fatal("unassigned traffic attributed")
		}
		wrong := []wireMarshaler{
			good,
			codec.SRISMResponse{Kind: codec.Continue, Accept: true, DTID: good.DTID, OTID: "x"},
			codec.SRISMResponse{Kind: codec.End, DTID: good.DTID},
			codec.SRISMResponse{Kind: codec.End, Accept: true, DTID: good.DTID, Reject: &ComponentReject{Problem: Problem{Class: GeneralProblem}}},
			codec.AbortMessage{DTID: good.DTID, Cause: ProviderAbort{Source: TransactionProvider, Cause: 1}},
			codec.AbortMessage{DTID: good.DTID, Cause: DialogueRefusal{Diagnostic: 2}},
		}
		for i, msg := range wrong {
			f.deliver(1, msg)
			if f.n.Stats() != (Stats{Dialogues: 1, Pending: 1, Dropped: drops, Unmatched: uint64(i + 1)}) {
				t.Fatal("owner changed", i, f.n.Stats())
			}
			select {
			case <-call.Accepted():
				t.Fatal("wrong owner accepted")
			case <-call.Done():
				t.Fatal("wrong owner decided")
			default:
			}
		}
		badID := good
		badID.InvokeID = -1
		f.deliver(0, badID)
		if f.n.Stats().Pending != 1 || f.n.Stats().Unmatched != uint64(len(wrong)+1) {
			t.Fatal(f.n.Stats())
		}
		if s := f.status("other"); s.Rejections != (BindingRejections{Owner: uint64(len(wrong))}) {
			t.Fatal(s)
		}
		if s := f.status("home"); s.Rejections != (BindingRejections{Owner: 1}) {
			t.Fatal(s)
		}
		f.deliver(0, good)
		checkOutcome(t, call.Done(), SRISMOutcome{Reply: UnknownSubscriber{}})
	})
}
