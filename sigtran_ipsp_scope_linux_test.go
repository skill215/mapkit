// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Isolated IPSP management, directional DATA TLVs, AS resolution and admission controls.
// SPDX-AI-Date: 2026-12-19

//go:build linux && mapkit_sctp

package mapkit

import (
	"bytes"
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	m3ua "github.com/gomaja/go-m3ua"
	"github.com/gomaja/go-m3ua/messages"
	"github.com/gomaja/go-m3ua/messages/params"
	"github.com/gomaja/go-pointcode"
	"github.com/gomaja/go-sctp"

	"github.com/skill215/mapkit/internal/link"
	"github.com/skill215/mapkit/sigtran"
)

// The AS controls ASPAC. In and out are the DATA TLVs at the listener.
// The pin can resolve an omitted TLV without changing the received wire scope.
type ipspScopeCase struct {
	name        string
	as, in, out sigtran.Scope
	typedErr    error
	routesValid bool // validation of in/out alone, without the test AS
}

func ipspScopes() []ipspScopeCase {
	zero, eight := Some(uint32(0)), Some(uint32(8))
	explicit := sigtran.Scope{RoutingContext: zero, NetworkAppearance: eight}
	noRC := sigtran.Scope{NetworkAppearance: eight}
	noNA := sigtran.Scope{RoutingContext: zero}
	zeros := sigtran.Scope{RoutingContext: zero, NetworkAppearance: zero}
	absent := sigtran.Scope{}
	return []ipspScopeCase{
		{"explicit", explicit, explicit, explicit, nil, true},
		{"SMSC", explicit, noRC, noRC, m3ua.ErrMissingRoutingContext, false},
		{"HLR-CS", explicit, noRC, explicit, nil, false},
		{"reverse", explicit, explicit, noRC, m3ua.ErrMissingRoutingContext, false},
		{"omitNA", explicit, noNA, noNA, m3ua.ErrUnknownApplicationServerScope, true},
		{"omitBoth", explicit, absent, absent, m3ua.ErrMissingRoutingContext, false},
		{"explicitZeros", zeros, zeros, zeros, nil, true},
		{"inboundMissingZeroNA", zeros, noNA, zeros, nil, false},
		{"outboundMissingZeroNA", zeros, zeros, noNA, m3ua.ErrUnknownApplicationServerScope, false},
		{"explicitNoNA", noNA, noNA, noNA, nil, true},
		// Independent hypotheses for the merged trace. No activation was captured.
		{"mergedExplicitActivation", noNA, absent, absent, m3ua.ErrMissingRoutingContext, false},
		{"mergedContextless", absent, absent, absent, nil, false},
		{"contextlessNA8", noRC, noRC, noRC, nil, false},
	}
}

// Open validates both provisioned DATA directions before cancellation.
// Only the IPSP-specific constructor accepts an independent activation RC.
func TestSIGTRANDirectionalScopeConfig(t *testing.T) {
	n := transportNode(t)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	for _, tc := range ipspScopes() {
		t.Run(tc.name, func(t *testing.T) {
			c := ipspConfig()
			c.Bindings[0].Inbound.Scope = tc.in
			c.Bindings[0].Outbound.Scope = tc.out
			want := ErrConfig
			if tc.routesValid {
				want = context.Canceled
			}
			if a, err := OpenAssociation(ctx, n, c); a != nil || err != want || n.Stats() != (Stats{}) {
				t.Fatal(a, err, n.Stats())
			}
			if a, err := OpenAssociationWithSRISMProfiles(ctx, n, c, nil); a != nil || err != want {
				t.Fatal("profile constructor", a, err)
			}
			// Only the activation RC is supplied independently. NA still
			// comes from both routes, including the two strict no-NA rows.
			if tc.name == "HLR-CS" || tc.name == "SMSC" {
				want = context.Canceled
			}
			if a, err := OpenIPSPWithDataRC(ctx, n, c, tc.as.RoutingContext, nil); a != nil || err != want {
				t.Fatal("IPSP activation RC", a, err)
			}
		})
	}
}

type scopeProbe struct {
	controlPeer
	ctx    context.Context
	cancel context.CancelFunc // lifetime of the accepted association
	a      *m3ua.Association
	scope  sigtran.Scope
}

// Exercise the pin directly so a rejected public configuration cannot be
// mistaken for evidence about the driver's ability to send or receive.
func startScopeProbe(t *testing.T, scope sigtran.Scope, additional ...uint32) scopeProbe {
	t.Helper()
	before := socketCount(t)
	t.Cleanup(func() {
		if after := socketCount(t); after != before {
			t.Fatal("socket count", before, after)
		}
	})
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	t.Cleanup(cancel)
	key := sigtranKey(scope)
	endpoint, err := newM3UAEndpoint(sigtranIPSP, key)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = endpoint.Close() })
	servers := []m3ua.ASConfig{{ASKey: key, TrafficMode: params.TrafficModeLoadshare}}
	var rcs []uint32
	if key.RoutingContextSet {
		rcs = append(rcs, key.RoutingContext)
	}
	for _, rc := range additional {
		other := key
		other.RoutingContext = rc
		servers = append(servers, m3ua.ASConfig{ASKey: other, TrafficMode: params.TrafficModeLoadshare})
		rcs = append(rcs, rc)
	}
	cfg := m3ua.NewAssociationConfig().SetApplicationServers(servers...)
	cfg.IPSP = &m3ua.IPSPConfig{ExchangeModel: m3ua.IPSPExchangeSingle}
	cfg.ASPProcedures = &m3ua.ASPProcedurePolicy{
		ASPUp: m3ua.ASPProcedureAutomatic, ASPActive: m3ua.ASPProcedureAutomatic,
		ASPInactive: m3ua.ASPProcedureAutomatic, ASPDown: m3ua.ASPProcedureAutomatic,
	}
	local := ipspConfig().Local
	if !local.Addr().IsLoopback() {
		t.Fatal(local)
	}
	listener, err := endpoint.Listen("m3ua4", sctpAddr(local), m3ua.NewListenerConfig(cfg))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = listener.Close() })
	addr := listener.Addr().(*sctp.Addr)
	if _, ok := authorizedAddr(addr, local); !ok {
		t.Fatal(addr)
	}
	type result struct {
		a   *m3ua.Association
		err error
	}
	accepted := make(chan result, 1)
	go func() {
		a, err := listener.Accept(ctx)
		accepted <- result{a, err}
	}()
	sc := sctp.Config{}
	conn, err := sc.Dial(ctx, "sctp4", sctpAddr(local), addr)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	deadline, _ := ctx.Deadline()
	if err = conn.SetDeadline(deadline); err != nil {
		t.Fatal(err)
	}
	p := controlPeer{t, conn}
	p.up()
	ac, ok := p.read(0).(*messages.AspActive)
	if !ok || ac.TrafficModeType == nil || ac.TrafficModeType.TrafficModeType() != params.TrafficModeLoadshare ||
		len(ac.Others) != 0 || (ac.RoutingContext == nil) != (len(rcs) == 0) ||
		(ac.RoutingContext != nil && !slices.Equal(ac.RoutingContext.RoutingContexts(), rcs)) {
		t.Fatal("ASPAC", ac, rcs)
	}
	p.send(0, messages.NewAspActiveAck(ac.TrafficModeType, ac.RoutingContext, nil))
	var r result
	select {
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	case r = <-accepted:
	}
	if r.err != nil {
		t.Fatal(r.err)
	}
	if err = r.a.SetWriteDeadline(deadline); err != nil {
		t.Fatal(err)
	}
	for _, as := range servers {
		for r.a.State() != m3ua.StateASPActive || r.a.ApplicationServerStateForAS(as.ASKey) != m3ua.ASActive {
			if ctx.Err() != nil {
				t.Fatal(ctx.Err(), r.a.State(), as)
			}
			time.Sleep(time.Millisecond)
		}
	}
	return scopeProbe{p, ctx, cancel, r.a, scope}
}

// The route supplies the label and parties. Only the two scope TLVs vary.
func (p scopeProbe) data(r sigtran.Route, s sigtran.Scope, marker byte) *messages.Data {
	p.t.Helper()
	return p.udtData(r, s, []byte{marker})
}

func (p controlPeer) udtData(r sigtran.Route, s sigtran.Scope, payload []byte) *messages.Data {
	p.t.Helper()
	body, err := (sigtran.UDT{Calling: r.Calling, Called: r.Called, Payload: payload}).Marshal()
	if err != nil {
		p.t.Fatal(err)
	}
	var rc, na *params.Param
	if v, ok := s.RoutingContext.Get(); ok {
		rc = params.NewRoutingContext(v)
	}
	if v, ok := s.NetworkAppearance.Get(); ok {
		na = params.NewNetworkAppearance(v)
	}
	pd := params.NewProtocolData(uint32(r.OPC), uint32(r.DPC), params.ServiceIndSCCP, pointcode.NetworkIndicator(r.NI), 0, 0, body)
	return messages.NewData(na, rc, pd, nil)
}

func (p scopeProbe) receive(s sigtran.Scope, marker byte) {
	p.t.Helper()
	r := endpointConfig().Inbound
	r.Scope = p.scope
	data := p.data(r, s, marker)
	pd, err := data.ProtocolData.ProtocolData()
	if err != nil {
		p.t.Fatal(err)
	}
	p.send(1, data)
	m, err := p.a.ReadData(p.ctx)
	if err != nil {
		p.t.Fatal(err)
	}
	key := sigtranKey(s)
	wire := m.Scope
	if m.AS != sigtranKey(p.scope) || m.Association != p.a.ID() || m.Epoch != p.a.Epoch() || m.Stream != 1 ||
		wire.RoutingContextSet != key.RoutingContextSet || wire.NetworkAppearanceSet != key.NetworkAppearanceSet ||
		wire.NetworkAppearance != key.NetworkAppearance || (!key.RoutingContextSet && len(wire.RoutingContexts) != 0) ||
		(key.RoutingContextSet && !slices.Equal(wire.RoutingContexts, []uint32{key.RoutingContext})) ||
		m.ProtocolData == nil || !bytes.Equal(m.ProtocolData.Data, pd.Data) {
		p.t.Fatal("ReadData", m)
	}
	// Compare the actual pinned reader with mapkit's strict ingress check.
	d := sigtranDriver{key: sigtranKey(p.scope), in: r, path: link.Path{Association: uint64(p.a.ID()), Epoch: p.a.Epoch()}}
	frame, err := d.decode(m)
	if s == p.scope && s.RoutingContext.Present() {
		if err != nil || !bytes.Equal(frame.Data, []byte{marker}) {
			p.t.Fatal("exact scope", frame, err)
		}
	} else if err != sigtran.ErrRoute || frame.Mismatch != link.ScopeMismatch || frame.Data != nil {
		p.t.Fatal("unexpected admission", frame, err)
	}
}

func (p scopeProbe) checkWrite(n int, err error, want error, size int, data *messages.Data) {
	p.t.Helper()
	if want != nil {
		var rejected *m3ua.DataWriteError
		if n != 0 || !errors.Is(err, want) || !errors.As(err, &rejected) || rejected.Outcome != m3ua.DataNotSent {
			p.t.Fatal("expected refusal", want, n, err)
		}
		return
	}
	if err != nil || n != size {
		p.t.Fatal("write", n, size, err)
	}
	// Read the independent socket. A refused write that leaked onto stream 1
	// would precede the next successful marker on that ordered stream.
	p.checkPeerDATA(data)
}

func (p scopeProbe) checkPeerDATA(data *messages.Data) {
	p.t.Helper()
	got, ok := p.read(1).(*messages.Data)
	if !ok || !sameTLV(got.RoutingContext, data.RoutingContext) || !sameTLV(got.NetworkAppearance, data.NetworkAppearance) ||
		!sameTLV(got.ProtocolData, data.ProtocolData) || got.CorrelationID != nil || len(got.Others) != 0 {
		p.t.Fatal("peer DATA", got, data)
	}
}

func sameTLV(a, b *params.Param) bool {
	if a == nil || b == nil {
		return a == b
	}
	return a.Tag == b.Tag && bytes.Equal(a.Data, b.Data)
}

func (p scopeProbe) typed(s sigtran.Scope, marker byte, want error) {
	p.t.Helper()
	data := p.data(endpointConfig().Outbound, s, marker)
	pd, err := data.ProtocolData.ProtocolData()
	if err != nil {
		p.t.Fatal(err)
	}
	n, err := p.a.WriteDataContext(p.ctx, m3ua.DataRequest{AS: sigtranKey(s), ProtocolData: *pd})
	p.checkWrite(n, err, want, len(pd.Data), data)
}

func (p scopeProbe) signal(s sigtran.Scope, marker byte, want error) {
	p.t.Helper()
	data := p.data(endpointConfig().Outbound, s, marker)
	size := data.MarshalLen()
	n, err := p.a.WriteSignal(data)
	p.checkWrite(n, err, want, size, p.data(endpointConfig().Outbound, s, marker))
}

func TestSIGTRANLoopbackIPSPDirectionalScope(t *testing.T) {
	requireLoopback(t)
	for _, tc := range ipspScopes() {
		t.Run(tc.name, func(t *testing.T) {
			p := startScopeProbe(t, tc.as)
			p.receive(tc.in, 1)
			p.typed(tc.out, 2, tc.typedErr)
			p.signal(tc.out, 3, nil)
			p.typed(tc.as, 4, nil)
			p.receive(tc.as, 5)
		})
	}
}

func TestSIGTRANLoopbackIPSPInvalidScope(t *testing.T) {
	requireLoopback(t)
	zero, eight := Some(uint32(0)), Some(uint32(8))
	explicit := sigtran.Scope{RoutingContext: zero, NetworkAppearance: eight}
	noNA := sigtran.Scope{RoutingContext: zero}
	noRC := sigtran.Scope{NetworkAppearance: eight}
	zeros := sigtran.Scope{RoutingContext: zero, NetworkAppearance: zero}
	for _, tc := range []struct {
		name       string
		as, bad    sigtran.Scope
		additional []uint32
		err        error
		code       uint32
	}{
		{"wrongRC", explicit, sigtran.Scope{RoutingContext: Some(uint32(1)), NetworkAppearance: eight}, nil, m3ua.ErrInvalidRoutingContext, params.ErrInvalidRoutingContext},
		{"wrongNA", explicit, zeros, nil, m3ua.ErrInvalidNetworkAppearance, params.ErrInvalidNetworkAppearance},
		{"extraNA", noNA, zeros, nil, m3ua.ErrInvalidNetworkAppearance, params.ErrInvalidNetworkAppearance},
		{"extraRC", noRC, explicit, nil, m3ua.ErrInvalidRoutingContext, params.ErrInvalidRoutingContext},
		{"ambiguous", explicit, noRC, []uint32{1}, m3ua.ErrMissingRoutingContext, params.ErrMissingParameter},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := startScopeProbe(t, tc.as, tc.additional...)
			p.typed(tc.bad, 1, tc.err)
			p.signal(tc.bad, 2, tc.err)
			p.send(1, p.data(endpointConfig().Inbound, tc.bad, 1))
			reply, ok := p.read(0).(*messages.Error)
			if !ok || reply.ErrorCode == nil || reply.ErrorCode.ErrorCode() != tc.code {
				t.Fatal("expected ERR", tc.code, reply)
			}
			p.receive(tc.as, 3)
			p.typed(tc.as, 4, nil)
		})
	}
	t.Run("list", func(t *testing.T) {
		p := startScopeProbe(t, explicit)
		data := p.data(endpointConfig().Outbound, explicit, 1)
		// The DATA encoder refuses a list before AS admission. No peer ERR
		// or typed DataWriteError is expected at this earlier boundary.
		list := messages.NewData(data.NetworkAppearance, params.NewRoutingContext(0, 1), data.ProtocolData, nil)
		var writeErr *m3ua.DataWriteError
		if n, err := p.a.WriteSignal(list); n != 0 || !errors.Is(err, params.ErrInvalidLength) || errors.As(err, &writeErr) {
			t.Fatal("expected DATA encoding refusal", n, err)
		}
		p.typed(explicit, 2, nil)
		p.receive(explicit, 3)
	})
}
