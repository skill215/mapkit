// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Isolated Linux IPSP control peer, DATA scope inspection, rejection and shutdown tests.
// SPDX-AI-Date: 2026-12-19

//go:build linux && mapkit_sctp

package mapkit

import (
	"context"
	"net/netip"
	"slices"
	"testing"
	"time"

	m3ua "github.com/gomaja/go-m3ua"
	"github.com/gomaja/go-m3ua/messages"
	"github.com/gomaja/go-m3ua/messages/params"
	"github.com/gomaja/go-sctp"

	"github.com/skill215/mapkit/codec"
	"github.com/skill215/mapkit/sigtran"
	"github.com/skill215/mapkit/sms"
)

func ipspConfig() AssociationConfig {
	c := listeningConfig()
	return AssociationConfig{Profile: AssociationIPSPSingle, Mode: c.Mode, Up: InitiateLocally, Active: InitiateLocally,
		TrafficMode: TrafficLoadshare, Local: c.Local, Remote: c.Remote, SetupTimeout: c.SetupTimeout,
		Bindings: []BindingConfig{{ID: c.PeerID, LocalService: "local", RemotePeer: "remote", Inbound: c.Inbound, Outbound: c.Outbound, Depth: c.Depth}}}
}

type controlPeer struct {
	t    *testing.T
	conn *sctp.Conn
}

func (p controlPeer) send(stream uint16, msg messages.M3UA) {
	p.t.Helper()
	b, err := messages.MarshalBinary(msg)
	if err != nil {
		p.t.Fatal(err)
	}
	n, err := p.conn.SendMsg(b, sctp.SendOptions{Info: &sctp.SndInfo{PPID: m3ua.M3UAPPID, Stream: stream}})
	if err != nil || n != len(b) {
		p.t.Fatal(n, err)
	}
}

func (p controlPeer) read(stream uint16) messages.M3UA {
	p.t.Helper()
	for {
		msg, actual := p.readMessage()
		if _, ok := msg.(*messages.Notify); ok && actual == 0 {
			continue
		}
		if actual != stream {
			p.t.Fatalf("%T stream %d, want %d", msg, actual, stream)
		}
		return msg
	}
}

func startControl(t *testing.T, c AssociationConfig, init sctp.InitMsg) (*Node, *Association, controlPeer) {
	t.Helper()
	return startControlWith(t, c, init, OpenAssociation)
}

func startControlWith(t *testing.T, c AssociationConfig, init sctp.InitMsg, open func(context.Context, *Node, AssociationConfig) (*Association, error)) (*Node, *Association, controlPeer) {
	t.Helper()
	before := socketCount(t)
	t.Cleanup(func() {
		if after := socketCount(t); after != before {
			t.Fatal("socket count", before, after)
		}
	})
	n := transportNode(t)
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	t.Cleanup(cancel)
	if !c.Local.Addr().IsLoopback() || !c.Remote.Addr().IsLoopback() {
		t.Fatal("non-loopback address")
	}
	sc := sctp.Config{InitMsg: init}
	var listener *sctp.Listener
	if c.Mode == SIGTRANDial {
		ln, err := sc.Listen("sctp4", sctpAddr(c.Remote))
		if err != nil {
			t.Fatal(err)
		}
		listener = ln
		t.Cleanup(func() { _ = ln.Close() })
		var ok bool
		c.Remote, ok = authorizedAddr(ln.Addr(), c.Remote)
		if !ok {
			t.Fatal(ln.Addr())
		}
		if err := ln.SetDeadline(time.Now().Add(5 * time.Second)); err != nil {
			t.Fatal(err)
		}
	}
	a, err := open(ctx, n, c)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(a.Close)
	var conn *sctp.Conn
	if listener != nil {
		conn, err = listener.AcceptSCTP()
	} else {
		addr := boundEndpoint(t, ctx, a.link)
		if !addr.Addr().IsLoopback() {
			t.Fatal(addr)
		}
		conn, err = sc.Dial(ctx, "sctp4", sctpAddr(c.Local), sctpAddr(addr))
	}
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	if err := conn.SetDeadline(time.Now().Add(5 * time.Second)); err != nil {
		t.Fatal(err)
	}
	return n, a, controlPeer{t, conn}
}

func (p controlPeer) up() {
	msg := p.read(0)
	up, ok := msg.(*messages.AspUp)
	if !ok || up.AspIdentifier != nil || len(up.Others) != 0 {
		p.t.Fatalf("expected ASPUP, got %T", msg)
	}
	p.send(0, messages.NewAspUpAck(nil, nil))
}
func (p controlPeer) activation(rc uint32) {
	msg := p.read(0)
	ac, ok := msg.(*messages.AspActive)
	if !ok || ac.TrafficModeType == nil || ac.TrafficModeType.TrafficModeType() != params.TrafficModeLoadshare ||
		ac.RoutingContext == nil || !slices.Equal(ac.RoutingContext.RoutingContexts(), []uint32{rc}) || len(ac.Others) != 0 {
		p.t.Fatal("expected scoped Loadshare ASPAC", msg)
	}
}

// The pin resolves an omitted NA against its AS inventory. Observe a valid
// DTID with that missing field before sending the exactly scoped response.
func TestSIGTRANLoopbackIPSPWire(t *testing.T) {
	requireLoopback(t)
	for _, end := range []string{"orderly", "inactive"} {
		t.Run(end, func(t *testing.T) {
			c := ipspConfig()
			n, a, p := startControl(t, c, sctp.InitMsg{})
			p.up()
			p.activation(1)
			if s := a.Status(); !s.SCTPEstablished || s.BlockedBy != SIGTRANBlockedAS || s.Ready || s.DataReady || s.RouteEligible {
				t.Fatal(s)
			}
			if peer, err := a.Peer("remote"); peer != nil || err != ErrNotReady {
				t.Fatal(peer, err)
			}
			rc := params.NewRoutingContext(1)
			p.send(0, messages.NewAspActiveAck(params.NewTrafficModeType(params.TrafficModeLoadshare), rc, nil))
			peer := readyPeer(t, t.Context(), a.link)
			call := startFaultCall(t, peer, syntheticQuery, true)
			data, ok := p.read(1).(*messages.Data)
			if !ok || data.NetworkAppearance == nil || data.NetworkAppearance.NetworkAppearance() != 7 || data.RoutingContext == nil ||
				!slices.Equal(data.RoutingContext.RoutingContexts(), []uint32{1}) {
				t.Fatal(data)
			}
			raw, err := data.MarshalBinary()
			if err != nil {
				t.Fatal(err)
			}
			if _, err := c.Bindings[0].Outbound.ParseUDT(raw); err != nil {
				t.Fatal(err)
			}
			if end == "inactive" {
				p.send(0, messages.NewAspInactive(rc, nil))
				requireRetired(t, n, a.link, peer)
				checkOutcome(t, call.Done(), SRISMOutcome{Err: ErrTransport})
				if a.Err() != ErrTransport || a.Status().BlockedBy != SIGTRANBlockedAS {
					t.Fatal(a.Status(), a.Err())
				}
				return
			}
			reply, err := faultAnswer(call).Marshal()
			if err != nil {
				t.Fatal(err)
			}
			r := c.Bindings[0].Inbound
			body, err := (sigtran.UDT{Calling: r.Calling, Called: r.Called, Payload: reply}).Marshal()
			if err != nil {
				t.Fatal(err)
			}
			pd := params.NewProtocolData(11, 22, params.ServiceIndSCCP, 2, 0, 0, body)
			p.send(1, messages.NewData(nil, rc, pd, nil))
			deadline := time.Now().Add(time.Second)
			for a.Status().RejectedRoutes == 0 && time.Now().Before(deadline) {
				time.Sleep(time.Millisecond)
			}
			if a.Status().RejectedRoutes != 1 || n.Stats().Pending != 1 || !a.Status().Ready {
				t.Fatal(a.Status(), n.Stats())
			}
			p.send(1, messages.NewData(params.NewNetworkAppearance(7), rc, pd, nil))
			select {
			case got, ok := <-call.Done():
				if !ok || got != (SRISMOutcome{Reply: UnknownSubscriber{}}) {
					t.Fatal(got, ok)
				}
			case <-time.After(2 * time.Second):
				t.Fatal("missing outcome", a.Status(), n.Stats())
			}
			if _, ok := <-call.Done(); ok {
				t.Fatal("second outcome")
			}
			go a.Close()
			if _, ok := p.read(0).(*messages.AspInactive); !ok {
				t.Fatal("missing ASPIA")
			}
			p.send(0, messages.NewAspInactiveAck(rc, nil))
			if _, ok := p.read(0).(*messages.AspDown); !ok {
				t.Fatal("missing ASPDN")
			}
			p.send(0, messages.NewAspDownAck(nil))
			a.Close()
			if a.Err() != nil || a.Status().RejectedRoutes != 1 {
				t.Fatal(a.Err(), a.Status())
			}
		})
	}
}

// An ASPAC ACK with RC zero does not imply that the remote DATA will
// include the tag. Change only that tag between each refusal and control.
func TestSIGTRANLoopbackIPSPRelayScope(t *testing.T) {
	requireLoopback(t)
	ctx, cancel := context.WithTimeout(t.Context(), 8*time.Second)
	defer cancel()
	c := ipspConfig()
	b := &c.Bindings[0]
	b.Inbound.Scope = sigtran.Scope{RoutingContext: Some(uint32(0)), NetworkAppearance: Some(uint32(8))}
	b.Outbound.Scope = b.Inbound.Scope
	b.Inbound.Called.SSN, b.Outbound.Calling.SSN = 8, 8
	b.Receive, b.Originate = []Procedure{MORelayV3}, []Procedure{MTRelayV3}
	n, a, p := startControl(t, c, sctp.InitMsg{})
	p.up()
	p.activation(0)
	rc := params.NewRoutingContext(0)
	p.send(0, messages.NewAspActiveAck(params.NewTrafficModeType(params.TrafficModeLoadshare), rc, nil))
	peer := readyPeer(t, ctx, a.link)
	exerciseRelayScope(t, ctx, n, a, p, peer, *b, 0)
}

func (p controlPeer) readRelay(r sigtran.Route) []byte {
	p.t.Helper()
	var rc *params.Param
	if r.Scope.RoutingContext.Present() {
		rc = params.NewRoutingContext(0)
	}
	data, ok := p.read(1).(*messages.Data)
	if !ok || !sameTLV(data.NetworkAppearance, params.NewNetworkAppearance(8)) ||
		!sameTLV(data.RoutingContext, rc) || data.CorrelationID != nil || len(data.Others) != 0 {
		p.t.Fatal("unexpected DATA scope", r.Scope, data)
	}
	pd, err := data.ProtocolData.ProtocolData()
	if err != nil || pd.MessagePriority != 0 || pd.SignallingLinkSelection != 0 {
		p.t.Fatal(pd, err)
	}
	raw, err := data.MarshalBinary()
	if err != nil {
		p.t.Fatal(err)
	}
	udt, err := r.ParseUDT(raw)
	if err != nil || !udt.ReturnOnError {
		p.t.Fatal(udt, err)
	}
	return udt.Payload
}

// Strict and omitted-RC paths must reject each other's inbound RC.
// Change only scope, leaving the real transaction and Invoke intact.
func (p controlPeer) checkRelayScope(n *Node, a *Association, r sigtran.Route, payload []byte, want Stats) uint64 {
	p.t.Helper()
	bad := []sigtran.Scope{{NetworkAppearance: Some(uint32(8))}}
	if !r.Scope.RoutingContext.Present() {
		bad = []sigtran.Scope{{RoutingContext: Some(uint32(0)), NetworkAppearance: Some(uint32(8))}, {}}
	}
	for _, s := range bad {
		want.Dropped++
		p.send(1, p.udtData(r, s, payload))
		deadline := time.Now().Add(2 * time.Second)
		for a.Rejections().Scope < want.Dropped && time.Now().Before(deadline) {
			time.Sleep(time.Millisecond)
		}
		if a.Rejections() != (AssociationRejections{Scope: want.Dropped}) ||
			a.Status().RejectedRoutes != want.Dropped || !a.Status().Ready || n.Stats() != want {
			p.t.Fatal("unexpected scope admitted", s, a.Rejections(), a.Status(), n.Stats())
		}
	}
	p.send(1, p.udtData(r, r.Scope, payload))
	return want.Dropped
}

func exerciseRelayScope(t *testing.T, ctx context.Context, n *Node, a *Association, p controlPeer, peer *Peer, b BindingConfig, drops uint64) {
	t.Helper()
	const imsi = "001010000000042"
	sc := Some(Address{Digits: "99900002"})
	addr := sms.Address{TOA: 0x91, Value: "1234"}
	submit, err := (sms.Fields{Direction: sms.MO, Address: addr}).EncodeText("submit")
	if err != nil {
		t.Fatal(err)
	}
	mo := codec.ForwardSMBegin{OTID: "\x00\x19", InvokeID: 7, Request: MOForwardSMRequest{
		SMRPDA: SMRPDA{ServiceCentre: sc}, SMRPOA: SMRPOA{MSISDN: Some(Address{Digits: "99900001"})},
		IMSI: imsi, TPDU: submit[0]}}
	raw, err := mo.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	drops = p.checkRelayScope(n, a, b.Inbound, raw, Stats{Dropped: drops})
	in, err := n.Receive(ctx)
	if err != nil {
		t.Fatal(err)
	}
	inInfo, ok := BindingOf(in)
	if !ok || inInfo.ID != b.ID || inInfo.Direction != BindingInbound || inInfo.Procedure != MORelayV3 ||
		inInfo.Inbound != b.Inbound || inInfo.Outbound != b.Outbound {
		t.Fatal("MO binding", inInfo)
	}
	if err := in.(*MOForwardSMInbound).Respond(ctx, ForwardSMResult{}); err != nil {
		t.Fatal(err)
	}
	env, err := codec.ParseEnvelope(p.readRelay(b.Outbound))
	if err != nil {
		t.Fatal(err)
	}
	resp, err := env.ForwardSMResponse(MORelayV3)
	if err != nil || resp.Kind != codec.End || !resp.Accept || resp.DTID != mo.OTID ||
		resp.InvokeID != mo.InvokeID || resp.Reply != (ForwardSMResult{}) {
		t.Fatal(resp, err)
	}

	deliver, err := (sms.Fields{Direction: sms.MT, Address: addr, Timestamp: time.Unix(1700000000, 0).UTC()}).EncodeText("deliver")
	if err != nil {
		t.Fatal(err)
	}
	call, err := peer.StartMTForwardSM(ctx, MTForwardSMRequest{
		SMRPDA: SMRPDA{IMSI: Some(imsi)}, SMRPOA: SMRPOA{ServiceCentre: sc}, TPDU: deliver[0]})
	if err != nil {
		t.Fatal(err)
	}
	outInfo, ok := call.Binding()
	if !ok || outInfo.ID != b.ID || outInfo.Direction != BindingOutbound || outInfo.Procedure != MTRelayV3 ||
		outInfo.Inbound != b.Inbound || outInfo.Outbound != b.Outbound || outInfo.Generation != inInfo.Generation {
		t.Fatal("MT binding", outInfo)
	}
	mt, err := codec.ParseForwardSMBegin(p.readRelay(b.Outbound))
	if err != nil || mt.Request.Procedure() != MTRelayV3 || mt.OTID != call.Info().TransactionID || mt.InvokeID != call.Info().InvokeID {
		t.Fatal(mt, err)
	}
	raw, err = (codec.ForwardSMResponse{Procedure: MTRelayV3, Kind: codec.End, Accept: true,
		DTID: mt.OTID, InvokeID: mt.InvokeID, Reply: ForwardSMResult{}}).Marshal()
	if err != nil {
		t.Fatal(err)
	}
	drops = p.checkRelayScope(n, a, b.Inbound, raw, Stats{Dropped: drops, Pending: 1, Dialogues: 1})
	if out, ok := <-call.Done(); !ok || out.Err != nil || out.Reply != (ForwardSMResult{}) {
		t.Fatal(out, ok)
	}
	want := Stats{Dropped: drops}
	if _, ok := <-call.Done(); ok || n.Stats() != want || a.Rejections() != (AssociationRejections{Scope: want.Dropped}) {
		t.Fatal("duplicate or leaked work", n.Stats())
	}
	if !b.Outbound.Scope.RoutingContext.Present() {
		// Omitting RC applies only to DATA. Check orderly withdrawal
		// independently of the pressure tests that force interruption.
		go a.Close()
		rc := params.NewRoutingContext(0)
		inactive, ok := p.read(0).(*messages.AspInactive)
		if !ok || !sameTLV(inactive.RoutingContext, rc) {
			t.Fatal("expected ASPIA with explicit RC 0", inactive)
		}
		p.send(0, messages.NewAspInactiveAck(rc, nil))
		if _, ok := p.read(0).(*messages.AspDown); !ok {
			t.Fatal("expected ASPDN")
		}
		p.send(0, messages.NewAspDownAck(nil))
		a.Close()
		if a.Err() != nil {
			t.Fatal(a.Err())
		}
	}
	_ = p.conn.Close()
	select {
	case <-a.Done():
		if !a.Status().Retired || !peer.TransportStats().Retired || n.Stats() != want {
			t.Fatal(a.Status(), peer.TransportStats(), n.Stats())
		}
		s, err := a.BindingStatus(b.ID)
		after, ok := call.Binding()
		if err != nil || s.Eligible || s.Inbound != b.Inbound || s.Outbound != b.Outbound || !ok || after != outInfo {
			t.Fatal("lost wire routes on retirement", s, after, err)
		}
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
}

func TestSIGTRANLoopbackIPSPSetup(t *testing.T) {
	requireLoopback(t)
	for _, tc := range []string{"source", "streams", "noUp", "noActive", "loss", "missingACKScope", "wrongACKScope", "wrongMode", "badRequestMode", "wrongRC"} {
		t.Run(tc, func(t *testing.T) {
			c := ipspConfig()
			c.SetupTimeout = 1200 * time.Millisecond
			var init sctp.InitMsg
			switch tc {
			case "source":
				c.Remote = netip.MustParseAddrPort("127.0.0.2:0")
			case "streams":
				c.Up, c.Active = InitiateRemotely, InitiateRemotely
				init = sctp.InitMsg{OutStreams: 1, MaxInStreams: 1}
			case "noUp":
				c.Up, c.Active = InitiateRemotely, InitiateRemotely
			case "noActive", "badRequestMode", "wrongRC":
				c.Active = InitiateRemotely
			}
			_, a, p := startControl(t, c, init)
			tm, rc := params.NewTrafficModeType(params.TrafficModeLoadshare), params.NewRoutingContext(1)
			switch tc {
			case "source", "streams", "noUp":
			case "noActive":
				p.up()
			case "badRequestMode":
				p.up()
				p.send(0, messages.NewAspActive(params.NewTrafficModeType(params.TrafficModeOverride), rc, nil))
			case "wrongRC":
				p.up()
				p.send(0, messages.NewAspActive(tm, params.NewRoutingContext(2), nil))
			default:
				p.up()
				p.activation(1)
				switch tc {
				case "loss":
					_ = p.conn.Close()
				case "missingACKScope":
					p.send(0, messages.NewAspActiveAck(tm, nil, nil))
				case "wrongACKScope":
					p.send(0, messages.NewAspActiveAck(tm, params.NewRoutingContext(2), nil))
				case "wrongMode":
					p.send(0, messages.NewAspActiveAck(params.NewTrafficModeType(params.TrafficModeOverride), rc, nil))
				}
			}
			err := a.WaitReady(t.Context())
			a.Close()
			s := a.Status()
			if (err != ErrTimeout && err != ErrTransport) || s.Instance != 0 || !s.Retired || s.Ready {
				t.Fatal(tc, err, s)
			}
			layer := SIGTRANBlockedAS
			if tc == "source" || tc == "streams" {
				layer = SIGTRANBlockedSCTP
			}
			if s.BlockedBy != layer {
				t.Fatal(tc, err, s)
			}
			if tc == "streams" && err != ErrTransport {
				t.Fatal("accepted insufficient streams", err, s)
			}
			if (tc == "noUp" || tc == "noActive") && err != ErrTimeout {
				t.Fatal(err, s)
			}
		})
	}
}

// Record the exact boundary of the pin's single-AS resolution. These
// cases can activate the configured AS. None may broaden the DATA scope.
func TestSIGTRANLoopbackIPSPInventory(t *testing.T) {
	requireLoopback(t)
	for _, tc := range []string{"omitted", "mixed", "unsolicited"} {
		t.Run(tc, func(t *testing.T) {
			c := ipspConfig()
			c.Active = InitiateRemotely
			_, a, p := startControl(t, c, sctp.InitMsg{})
			p.up()
			tm := params.NewTrafficModeType(params.TrafficModeLoadshare)
			switch tc {
			case "omitted":
				p.send(0, messages.NewAspActive(tm, nil, nil))
			case "mixed":
				p.send(0, messages.NewAspActive(tm, params.NewRoutingContext(1, 2), nil))
			case "unsolicited":
				p.send(0, messages.NewAspActiveAck(tm, params.NewRoutingContext(1), nil))
			}
			peer := readyPeer(t, t.Context(), a.link)
			call := startFaultCall(t, peer, syntheticQuery, true)
			for {
				msg, stream := p.readMessage()
				if data, ok := msg.(*messages.Data); ok {
					if stream != 1 || data.RoutingContext == nil || !slices.Equal(data.RoutingContext.RoutingContexts(), []uint32{1}) ||
						data.NetworkAppearance == nil || data.NetworkAppearance.NetworkAppearance() != 7 {
						t.Fatal(data)
					}
					break
				}
				switch v := msg.(type) {
				case *messages.AspActiveAck:
					if v.RoutingContext != nil && !slices.Equal(v.RoutingContext.RoutingContexts(), []uint32{1}) {
						t.Fatal(v)
					}
				case *messages.Notify, *messages.Error:
				default:
					t.Fatalf("unexpected message %T", v)
				}
			}
			_ = p.conn.Close()
			<-a.Done()
			checkOutcome(t, call.Done(), SRISMOutcome{Err: ErrTransport})
		})
	}
}

func (p controlPeer) readMessage() (messages.M3UA, uint16) {
	p.t.Helper()
	b, info, err := p.conn.ReadMsg(65536)
	if err != nil || info.PPID != m3ua.M3UAPPID {
		p.t.Fatal(info, err)
	}
	msg, err := messages.Parse(b)
	if err != nil {
		p.t.Fatal(err)
	}
	return msg, info.Stream
}

func TestSIGTRANLoopbackAssociationRebind(t *testing.T) {
	requireLoopback(t)
	ctx, cancel := context.WithTimeout(t.Context(), 12*time.Second)
	defer cancel()
	n := transportNode(t)
	c := ipspConfig()
	accept, stop := context.WithCancel(ctx)
	a, err := OpenAssociation(accept, n, c)
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	c.Local = boundEndpoint(t, ctx, a.link)
	stop()
	<-a.Done()
	if a.Err() != context.Canceled || a.Status().Instance != 0 {
		t.Fatal(a.Err(), a.Status())
	}

	// Reuse the same listener port and alias on the SG profile. Only the
	// SGP may publish DAVA or withdraw it.
	c.Profile, c.Up, c.Active = AssociationSGP, 0, 0
	sg, err := OpenAssociation(ctx, n, c)
	if err != nil {
		t.Fatal(err)
	}
	defer sg.Close()
	remote := boundEndpoint(t, ctx, sg.link)
	if remote != c.Local {
		t.Fatal(remote)
	}
	c.Profile, c.Mode, c.Remote, c.Local = AssociationASP, SIGTRANDial, remote, c.Remote
	b := &c.Bindings[0]
	b.Inbound, b.Outbound = b.Outbound, b.Inbound
	asp, err := OpenAssociation(ctx, transportNode(t), c)
	if err != nil {
		t.Fatal(err)
	}
	defer asp.Close()
	for _, leg := range []*Association{sg, asp} {
		if err := leg.WaitReady(ctx); err != nil || !leg.Status().RouteEligible {
			t.Fatal(err, leg.Status())
		}
	}
	if asp.Withdraw(ctx) != ErrConfig {
		t.Fatal("withdrew ASP")
	}
	if err := sg.Withdraw(ctx); err != nil {
		t.Fatal(err)
	}
	<-asp.Done()
	if asp.Err() != ErrTransport || sg.Err() != nil {
		t.Fatal(asp.Err(), sg.Err())
	}
}
