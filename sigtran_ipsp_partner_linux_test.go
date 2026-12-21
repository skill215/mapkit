// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Separate SCTP peer for external IPSP management, scope, identity and SRI policy checks.
// SPDX-AI-Date: 2026-12-21

//go:build linux && mapkit_sctp

package mapkit_test

import (
	"fmt"
	"net/netip"
	"slices"

	m3ua "github.com/gomaja/go-m3ua"
	"github.com/gomaja/go-m3ua/messages"
	"github.com/gomaja/go-m3ua/messages/params"
	"github.com/gomaja/go-sctp"

	"github.com/skill215/mapkit"
	"github.com/skill215/mapkit/codec"
	"github.com/skill215/mapkit/sigtran"
)

// This process uses a raw SCTP socket. In particular the HLR/CS peer
// receives RC 0 and sends no RC, a pair the constructor must reject.
type ipspPartner struct {
	*ipspTrial
	conn  *sctp.Conn
	paths []mapkit.BindingConfig // relative to the tested client
}

func (x *ipspTrial) partner() {
	first := x.connect("first")
	defer first.conn.Close()
	first.relay()
	for i, tc := range ipspReplies() {
		first.request(tc, i)
		first.respond(tc, i)
	}
	rc := params.NewRoutingContext(0)
	ia, ok := first.read(0).(*messages.AspInactive)
	if !ok || ia.RoutingContext == nil || !slices.Equal(ia.RoutingContext.RoutingContexts(), []uint32{0}) {
		x.t.Fatal("expected ASPIA with RC 0", ia)
	}
	first.control(messages.NewAspInactiveAck(rc, nil))
	if _, ok = first.read(0).(*messages.AspDown); !ok {
		x.t.Fatal("expected ASPDN")
	}
	first.control(messages.NewAspDownAck(nil))
	first.conn.Close()

	next := x.connect("again")
	defer next.conn.Close()
	next.begin("cancel", 2)
	endpointPublish(x.t, x.dir, "submitted", "ok")
	next.respond(ipspReply{"fresh", 0, codec.End, mapkit.UnknownSubscriber{}, codec.ErrComponent}, 0)
	next.begin("loss", 0)
	if x.dial {
		endpointPublish(x.t, x.dir, "pending", "ok")
		endpointFile(x.t, x.ctx, x.dir, "retired")
		return
	}
	if err := next.conn.Abort(); err != nil {
		x.t.Fatal(err)
	}
}

func (x *ipspTrial) connect(round string) *ipspPartner {
	t := x.t
	sc := sctp.Config{}
	lo := &sctp.Addr{IPs: []netip.Addr{netip.MustParseAddr("127.0.0.1")}}
	var conn *sctp.Conn
	var err error
	deadline, _ := x.ctx.Deadline()
	if x.dial {
		ln, e := sc.Listen("sctp4", lo)
		if e != nil {
			t.Fatal(e)
		}
		defer ln.Close()
		if e = ln.SetDeadline(deadline); e != nil {
			t.Fatal(e)
		}
		addr := ln.Addr().(*sctp.Addr)
		endpointPublish(t, x.dir, round, netip.AddrPortFrom(lo.IPs[0], addr.Port).String())
		conn, err = ln.AcceptSCTP()
	} else {
		addr := x.address(round)
		conn, err = sc.Dial(x.ctx, "sctp4", lo, &sctp.Addr{IPs: lo.IPs, Port: addr.Port()})
	}
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	if err = conn.SetDeadline(deadline); err != nil {
		t.Fatal(err)
	}
	p := &ipspPartner{x, conn, x.config().Bindings}
	up, ok := p.read(0).(*messages.AspUp)
	if !ok || up.AspIdentifier != nil || len(up.Others) != 0 {
		t.Fatal("unexpected ASPUP", up)
	}
	p.control(messages.NewAspUpAck(nil, nil))
	ac, ok := p.read(0).(*messages.AspActive)
	if !ok || ac.TrafficModeType == nil || ac.TrafficModeType.TrafficModeType() != params.TrafficModeLoadshare ||
		ac.RoutingContext == nil || !slices.Equal(ac.RoutingContext.RoutingContexts(), []uint32{0}) || len(ac.Others) != 0 {
		t.Fatal("expected Loadshare ASPAC with RC 0", ac)
	}
	p.control(messages.NewAspActiveAck(params.NewTrafficModeType(params.TrafficModeLoadshare), params.NewRoutingContext(0), nil))
	endpointFile(t, x.ctx, x.dir, round+"-ready")
	return p
}

func (p *ipspPartner) send(stream uint16, b []byte) {
	p.t.Helper()
	n, err := p.conn.SendMsg(b, sctp.SendOptions{Info: &sctp.SndInfo{PPID: m3ua.M3UAPPID, Stream: stream}})
	if err != nil || n != len(b) {
		p.t.Fatal(n, err)
	}
}

func (p *ipspPartner) control(m messages.M3UA) {
	b, err := messages.MarshalBinary(m)
	if err != nil {
		p.t.Fatal(err)
	}
	p.send(0, b)
}

func (p *ipspPartner) read(stream uint16) messages.M3UA {
	p.t.Helper()
	for {
		b, info, err := p.conn.ReadMsg(65536)
		if err != nil || info.PPID != m3ua.M3UAPPID {
			p.t.Fatal(info, err)
		}
		m, err := messages.Parse(b)
		if err != nil {
			p.t.Fatal(err)
		}
		if _, notify := m.(*messages.Notify); notify && info.Stream == 0 {
			continue
		}
		if info.Stream != stream {
			p.t.Fatalf("%T on stream %d, want %d", m, info.Stream, stream)
		}
		return m
	}
}

func (p *ipspPartner) payload(index int) []byte {
	p.t.Helper()
	m, ok := p.read(1).(*messages.Data)
	if !ok || m.NetworkAppearance == nil || m.NetworkAppearance.NetworkAppearance() != 8 ||
		m.CorrelationID != nil || len(m.Others) != 0 || (m.RoutingContext == nil) != p.smsc ||
		(!p.smsc && !slices.Equal(m.RoutingContext.RoutingContexts(), []uint32{0})) {
		p.t.Fatal("unexpected DATA parameters", m)
	}
	pd, err := m.ProtocolData.ProtocolData()
	if err != nil || pd.MessagePriority != 0 || pd.SignallingLinkSelection != 0 {
		p.t.Fatal(pd, err)
	}
	b, err := m.MarshalBinary()
	if err != nil {
		p.t.Fatal(err)
	}
	u, err := p.paths[index].Outbound.ParseUDT(b)
	if err != nil || !u.ReturnOnError {
		p.t.Fatal("wrong wire route", index, err)
	}
	return u.Payload
}
func (p *ipspPartner) data(index int) codec.Envelope {
	env, err := codec.ParseEnvelope(p.payload(index))
	if err != nil {
		p.t.Fatal(err)
	}
	return env
}

type ipspFrame interface{ Marshal() ([]byte, error) }

func (p *ipspPartner) write(r sigtran.Route, v ipspFrame) {
	p.t.Helper()
	payload, err := v.Marshal()
	if err != nil {
		p.t.Fatal(err)
	}
	msg := sigtran.Data{Label: sigtran.Label{OPC: r.OPC, DPC: r.DPC, NI: r.NI}, Scope: r.Scope,
		Message: sigtran.UDT{Calling: r.Calling, Called: r.Called, Payload: payload}}
	b, err := msg.Marshal()
	if err != nil {
		p.t.Fatal(err)
	}
	p.send(1, b)
}

func (p *ipspPartner) wrongScopes(name string, v ipspFrame) {
	r := p.paths[1].Inbound
	r.Scope.RoutingContext = mapkit.Some(uint32(0))
	p.write(r, v)
	r.Scope = sigtran.Scope{}
	p.write(r, v)
	endpointFile(p.t, p.ctx, p.dir, name)
}

func (p *ipspPartner) relay() {
	t := p.t
	mt, mo := relayRequests(t)
	begin := codec.ForwardSMBegin{OTID: "\x00\x19", InvokeID: 7, Request: mo}
	cs := p.paths[1].Inbound
	// These mismatches are rejected by the driver before mapkit.
	for _, bad := range []struct {
		scope sigtran.Scope
		code  uint32
	}{
		{sigtran.Scope{RoutingContext: mapkit.Some(uint32(1)), NetworkAppearance: mapkit.Some(uint32(8))}, params.ErrInvalidRoutingContext},
		{sigtran.Scope{NetworkAppearance: mapkit.Some(uint32(0))}, params.ErrInvalidNetworkAppearance},
	} {
		r := cs
		r.Scope = bad.scope
		p.write(r, begin)
		m, ok := p.read(0).(*messages.Error)
		if !ok || m.ErrorCode == nil || m.ErrorCode.ErrorCode() != bad.code {
			t.Fatal("expected driver ERR", m)
		}
	}
	p.wrongScopes("mo-scope", begin)
	p.write(cs, begin)
	res, err := p.data(1).ForwardSMResponse(mapkit.MORelayV3)
	if err != nil || res.Kind != codec.End || !res.Accept || res.DTID != begin.OTID || res.InvokeID != begin.InvokeID || res.Reply != (mapkit.ForwardSMResult{}) {
		t.Fatal("MO reply", res, err)
	}
	p.record("mo", res.DTID, res.InvokeID)
	req, err := p.data(1).ForwardSMBegin()
	if err != nil || req.Request != mt {
		t.Fatal("MT Begin", req, err)
	}
	p.record("mt", req.OTID, req.InvokeID)
	end := codec.ForwardSMResponse{Procedure: mapkit.MTRelayV3, Kind: codec.End, Accept: true, DTID: req.OTID, InvokeID: req.InvokeID, Reply: mapkit.ForwardSMResult{}}
	p.wrongScopes("mt-scope", end)
	p.write(p.paths[0].Inbound, end)
	endpointFile(t, p.ctx, p.dir, "owner")
	p.write(cs, end)
}

func (p *ipspPartner) request(tc ipspReply, i int) {
	t := p.t
	tid := codec.TransactionID(fmt.Sprintf("\x00%c", i+1))
	p.write(p.paths[tc.index].Inbound, codec.SRISMBegin{OTID: tid, InvokeID: -7, Request: query})
	r, err := p.data(tc.index).SRISMResponseWithProfile(mapkit.SRISMWithAbsentSubscriberSM)
	if err != nil || r.Kind != tc.kind || !r.Accept || r.DTID != tid || r.InvokeID != -7 || r.Reply != tc.reply {
		t.Fatal("wrong SRI reply", tc.name, r, err)
	}
	p.record("in-"+tc.name, r.DTID, r.InvokeID)
	if tc.kind == codec.Continue {
		end, err := p.data(tc.index).SRISMResponse()
		if r.OTID == "" || err != nil || end != (codec.SRISMResponse{Kind: codec.End, DTID: tid}) {
			t.Fatal("missing empty End", end, err)
		}
	}
}

func (p *ipspPartner) begin(name string, index int) codec.SRISMBegin {
	b, err := p.data(index).SRISMBegin()
	if err != nil || b.Request != query {
		p.t.Fatal(name, b, err)
	}
	p.record(name, b.OTID, b.InvokeID)
	return b
}

func (p *ipspPartner) respond(tc ipspReply, i int) {
	b := p.begin("out-"+tc.name, tc.index)
	r := codec.SRISMResponse{Kind: tc.kind, DTID: b.OTID, Accept: true, InvokeID: b.InvokeID, Reply: tc.reply}
	if tc.kind == codec.Continue {
		r.OTID = codec.TransactionID(fmt.Sprintf("r%d", i))
	}
	path := p.paths[tc.index].Inbound
	if tc.refusal != nil {
		bad := r
		bad.Reply = mapkit.SRISMAbsentSubscriberSM{}
		p.write(path, bad)
		endpointFile(p.t, p.ctx, p.dir, tc.name)
	}
	p.write(path, r)
	if tc.kind == codec.Continue {
		p.write(path, codec.SRISMResponse{Kind: codec.End, DTID: b.OTID})
	}
	endpointFile(p.t, p.ctx, p.dir, "done-"+tc.name)
}
