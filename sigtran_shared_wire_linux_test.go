// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Controlled external M3UA peer for live shared binding identity collisions and path refusal.
// SPDX-AI-Date: 2026-12-18

//go:build linux && mapkit_sctp

package mapkit_test

import (
	"context"
	"fmt"
	"net/netip"
	"slices"
	"strings"
	"testing"
	"time"

	m3ua "github.com/gomaja/go-m3ua"
	"github.com/gomaja/go-m3ua/messages/params"
	"github.com/gomaja/go-sctp"

	"github.com/skill215/mapkit"
	"github.com/skill215/mapkit/codec"
	"github.com/skill215/mapkit/sigtran"
)

// The wire peer chooses exact OTID octets and deliberately misroutes an
// otherwise valid result. The application process uses only public mapkit.
func TestSIGTRANLoopbackSharedWire(t *testing.T) {
	for _, profile := range []string{"ASP-SGP", "IPSP"} {
		t.Run(profile, func(t *testing.T) {
			reports := runProcesses(t, []string{"G", "H"}, func(ctx context.Context, id, dir string) {
				before := processSockets(t)
				var records []wireRecord
				if id == "G" {
					records = runWirePartner(t, ctx, dir, profile == "IPSP")
				} else {
					records = runWireApplication(t, ctx, dir, profile == "IPSP")
				}
				if after := processSockets(t); after != before {
					t.Fatal(before, after)
				}
				publishRecords(t, dir, id, records)
			})
			if reports == nil {
				return
			}
			if len(reports["H"]) != 3 || !slices.Equal(reports["G"], reports["H"]) {
				t.Fatal(reports)
			}
		})
	}
}

// All local OTIDs use four octets. Size the Begin independently of
// the transport and use the same request on two different return legs.
func boundaryQuery(t *testing.T, budget int) mapkit.SRISMRequest {
	t.Helper()
	for n := 1; n <= 220; n++ {
		q := query
		q.CorrelationID = mapkit.Some(mapkit.CorrelationID{SIPURIB: "sip:" + strings.Repeat("a", n) + "@example.invalid"})
		raw, err := (codec.SRISMBegin{OTID: "\x00\x00\x00\x01", InvokeID: 1, Request: q}).Marshal()
		if err != nil {
			t.Fatal(err)
		}
		if len(raw) == budget {
			return q
		}
	}
	t.Fatal("no request at UDT limit", budget)
	return mapkit.SRISMRequest{}
}

func runWireApplication(t *testing.T, ctx context.Context, dir string, ipsp bool) []wireRecord {
	c := services("H", ipsp)
	c.Bindings[0].Originate = []mapkit.Procedure{mapkit.GatewayV3SRISM}
	c.Bindings[2].Originate = c.Bindings[0].Originate
	c.Bindings[2].Outbound.Calling = serviceAddress("9990000500", 6)
	n := node(t, mapkit.Config{ID: "H", RequestTimeout: 15 * time.Second, InboundTimeout: 15 * time.Second})
	defer n.Close()
	a, err := mapkit.OpenAssociation(ctx, n, c)
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	for {
		if addr, ok := a.LocalAddr(); ok {
			endpointPublish(t, dir, "wire-port", addr.String())
			break
		}
		select {
		case <-a.Done():
			t.Fatal(a.Err())
		case <-time.After(5 * time.Millisecond):
		}
	}
	if err = a.WaitReady(ctx); err != nil {
		t.Fatal(err, a.Status())
	}
	home, err := a.Peer("home")
	if err != nil {
		t.Fatal(err)
	}
	serving, err := a.Peer("serving")
	if err != nil {
		t.Fatal(err)
	}
	alt, err := a.Peer("alternate")
	if err != nil {
		t.Fatal(err)
	}
	instance := a.Status().Instance
	h := fixtureStatus(t, c.Bindings[0], instance, home.TransportStats().Generation)
	srv := fixtureStatus(t, c.Bindings[1], instance, serving.TransportStats().Generation)
	other := fixtureStatus(t, c.Bindings[2], instance, alt.TransportStats().Generation)
	if h.OutboundBudget != other.OutboundBudget+1 {
		t.Fatal(h, other)
	}
	boundary := boundaryQuery(t, h.OutboundBudget)
	over, err := alt.StartSRISM(ctx, boundary)
	if err != nil || over.Info().BeginEnqueued {
		t.Fatal("oversize handoff", err)
	}
	if b, ok := over.Binding(); !ok || b != fixtureInfo(other, mapkit.BindingOutbound, mapkit.GatewayV3SRISM) {
		t.Fatal(b)
	}
	if out, ok := <-over.Done(); !ok || out.Err != mapkit.ErrTransport {
		t.Fatal(out)
	}
	if _, ok := <-over.Done(); ok {
		t.Fatal("oversize repeated")
	}
	other.Rejections.Oversized = 1
	wantStatus(t, a, other)
	call, err := home.StartSRISM(ctx, query)
	if err != nil {
		t.Fatal(err)
	}
	if b, ok := call.Binding(); !ok || b != fixtureInfo(h, mapkit.BindingOutbound, mapkit.GatewayV3SRISM) || !call.Info().BeginEnqueued {
		t.Fatal(b)
	}
	// The last denied Begin follows every crafted frame on the same stream.
	deadline := time.Now().Add(5 * time.Second)
	for n.Stats().Dropped < 8 && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	if s := n.Stats(); s != (mapkit.Stats{Pending: 1, Dialogues: 1, Inbound: 3, Dropped: 8, Unmatched: 8}) ||
		a.Status().RejectedRoutes != 3 || a.Status().Notices != 1 || home.DiscardStats().DuplicateBegin != 2 ||
		home.DiscardStats().InboundCapacity != 1 || serving.DiscardStats().Other != 1 {
		t.Fatal(s, a.Status(), home.DiscardStats(), serving.DiscardStats())
	}
	rejections := mapkit.AssociationRejections{Label: 1, Party: 2, Malformed: 1}
	if a.Rejections() != rejections {
		t.Fatal(a.Rejections())
	}
	h.InboundActive, h.Pending, h.Dialogues = 2, 1, 1
	h.Rejections = mapkit.BindingRejections{Owner: 1, Duplicate: 2, Capacity: 1}
	srv.Rejections.Procedure = 1
	other.InboundActive, other.Rejections.Owner = 1, 6
	wantStatus(t, a, h)
	wantStatus(t, a, srv)
	wantStatus(t, a, other)
	endpointPublish(t, dir, "observed", "yes")
	if got, ok := <-call.Done(); !ok || got.Err != nil || got.Reply != route {
		t.Fatal(got)
	}
	if _, ok := <-call.Done(); ok {
		t.Fatal("two outcomes")
	}
	var records []wireRecord
	for i, id := range []string{"home", "alternate", "home"} {
		in, err := n.Receive(ctx)
		if err != nil {
			t.Fatal(err)
		}
		info := in.Info()
		want := h
		if id == "alternate" {
			want = other
		}
		if b, ok := mapkit.BindingOf(in); !ok || b != fixtureInfo(want, mapkit.BindingInbound, mapkit.GatewayV3SRISM) {
			t.Fatal(b)
		}
		if info.PeerID != id || in.(*mapkit.SRISMInbound).Request() != query {
			t.Fatal(info)
		}
		if i == 2 {
			if info.TransactionID != "\x01" || info.InvokeID != -128 {
				t.Fatal(info)
			}
			if err = in.Ignore(); err != nil {
				t.Fatal(err)
			}
			continue
		}
		if info.TransactionID != "\x00\x01" || info.InvokeID != -7 {
			t.Fatal(info)
		}
		records = append(records, wireRecord{id, fmt.Sprintf("%x", info.TransactionID), info.InvokeID})
		if err = in.(*mapkit.SRISMInbound).ReturnError(ctx, mapkit.UnknownSubscriber{}); err != nil {
			t.Fatal(err)
		}
	}
	// Wait for the peer to confirm both independently addressed replies.
	endpointFile(t, ctx, dir, "replies")
	again, err := home.StartSRISM(ctx, boundary)
	if err != nil {
		t.Fatal(err)
	}
	if got, ok := <-again.Done(); !ok || got.Err != nil || got.Reply != route {
		t.Fatal(got)
	}
	if _, ok := <-again.Done(); ok {
		t.Fatal("duplicate outcome")
	}
	// The terminal Continue finished the Invoke. Delay the empty End
	// until both clean completion and the remaining slot are observable.
	h.Pending, h.InboundActive, other.InboundActive = 0, 0, 0
	wantStatus(t, a, h)
	wantStatus(t, a, other)
	endpointPublish(t, dir, "awaiting-end", "yes")
	deadline = time.Now().Add(5 * time.Second)
	for n.Stats().Dialogues > 0 && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	h.Dialogues = 0
	wantStatus(t, a, h)
	if n.Stats() != (mapkit.Stats{Dropped: 8, Unmatched: 8}) {
		t.Fatal(n.Stats())
	}
	records = append(records, wireRecord{"recovered", fmt.Sprintf("%x", again.Info().TransactionID), again.Info().InvokeID})
	a.Close()
	h.Eligible, srv.Eligible, other.Eligible = false, false, false
	wantStatus(t, a, h)
	wantStatus(t, a, srv)
	wantStatus(t, a, other)
	if a.Rejections() != rejections {
		t.Fatal(a.Rejections())
	}
	endpointPublish(t, dir, "complete", "yes")
	return records
}

func runWirePartner(t *testing.T, ctx context.Context, dir string, ipsp bool) []wireRecord {
	addr := netip.MustParseAddrPort(endpointFile(t, ctx, dir, "wire-port"))
	if !addr.Addr().IsLoopback() {
		t.Fatal(addr)
	}
	key := m3ua.ASKey{RoutingContextSet: true, RoutingContext: 1, NetworkAppearanceSet: true}
	cc := m3ua.CongestionProfile{Method: m3ua.CongestionNationalWithoutPriorities, MaxLevel: 3}
	endpoint := m3ua.EndpointConfig{Role: m3ua.RoleASP, Congestion: &m3ua.CongestionConfig{Default: cc}}
	cfg := m3ua.NewAssociationConfig().SetApplicationServers(m3ua.ASConfig{ASKey: key, TrafficMode: params.TrafficModeLoadshare})
	if ipsp {
		endpoint.Role = m3ua.RoleIPSP
		cfg.IPSP = &m3ua.IPSPConfig{ExchangeModel: m3ua.IPSPExchangeSingle}
		cfg.ASPProcedures = &m3ua.ASPProcedurePolicy{ASPUp: m3ua.ASPProcedureExplicit, ASPActive: m3ua.ASPProcedureExplicit, ASPInactive: m3ua.ASPProcedureAutomatic, ASPDown: m3ua.ASPProcedureAutomatic}
	} else {
		endpoint.ASP = &m3ua.ASPConfig{SignallingGateways: []m3ua.SignallingGatewayConfig{{
			ID: "sg", SGPs: []m3ua.SignallingGatewayProcessConfig{{ID: "sgp", ApplicationServers: []m3ua.RemoteASConfig{{ID: "map", ASKey: &key}}}},
		}}}
		cfg.SetASPIdentifier(1)
		cfg.PeerSGP = &m3ua.SGPIdentity{SignallingGateway: "sg", SignallingGatewayProcess: "sgp"}
	}
	ep, err := m3ua.NewEndpoint(endpoint)
	if err != nil {
		t.Fatal(err)
	}
	defer ep.Close()
	lo := &sctp.Addr{IPs: []netip.Addr{addr.Addr()}}
	a, err := ep.Dial(ctx, "m3ua4", lo, &sctp.Addr{IPs: lo.IPs, Port: addr.Port()}, cfg)
	if err != nil {
		t.Fatal(err)
	}
	// The remote IPSP starts both exchanges. Dial can return before
	// activation, when ReadData would still report ErrNotEstablished.
	for a.State() != m3ua.StateASPActive || (ipsp && a.ApplicationServerStateForAS(key) != m3ua.ASActive) {
		select {
		case <-a.Done():
			t.Fatal("closed during activation")
		case <-ctx.Done():
			t.Fatal(ctx.Err())
		case <-time.After(5 * time.Millisecond):
		}
	}
	read := func() sigtran.UDT {
		t.Helper()
		m, err := a.ReadData(ctx)
		if err != nil {
			t.Fatal(err)
		}
		pd := m.ProtocolData
		if m.Stream != 1 || m.AS != key || m.Association != a.ID() || m.Epoch != a.Epoch() ||
			!m.Scope.NetworkAppearanceSet || m.Scope.NetworkAppearance != 0 || !m.Scope.RoutingContextSet || !slices.Equal(m.Scope.RoutingContexts, []uint32{1}) ||
			pd.OriginatingPointCode != 22 || pd.DestinationPointCode != 11 || pd.NetworkIndicator != 2 || pd.ServiceIndicator != params.ServiceIndSCCP {
			t.Fatal("wrong wire path")
		}
		msg, err := sigtran.ParseSCCP(pd.Data)
		if err != nil {
			t.Fatal(err)
		}
		return msg.(sigtran.UDT)
	}
	sendRaw := func(opc uint32, raw []byte) {
		t.Helper()
		n, err := a.WriteDataContext(ctx, m3ua.DataRequest{AS: key, ProtocolData: *params.NewProtocolDataPayload(opc, 22, params.ServiceIndSCCP, 2, 0, 0, raw)})
		if err != nil || n != len(raw) {
			t.Fatal(n, err)
		}
	}
	send := func(r sigtran.Route, msg interface{ Marshal() ([]byte, error) }) {
		t.Helper()
		payload, err := msg.Marshal()
		if err != nil {
			t.Fatal(err)
		}
		raw, err := (sigtran.UDT{Calling: r.Calling, Called: r.Called, Payload: payload}).Marshal()
		if err != nil {
			t.Fatal(err)
		}
		sendRaw(11, raw)
	}
	routes := services("G", ipsp).Bindings
	home, serving, alt := routes[0], routes[1], routes[2]
	alt.Inbound.Calling = serviceAddress("9990000500", 6)
	begin := func(want mapkit.SRISMRequest) codec.SRISMBegin {
		t.Helper()
		u := read()
		b, err := codec.ParseSRISMBegin(u.Payload)
		if err != nil || b.Request != want || u.Calling != home.Inbound.Calling || u.Called != home.Inbound.Called {
			t.Fatal(err, b)
		}
		return b
	}
	first := begin(query)
	result := codec.SRISMResponse{Kind: codec.End, Accept: true, DTID: first.OTID, InvokeID: first.InvokeID, Reply: mapkit.UnknownSubscriber{}}
	// A matching UDTS is only a notice. Invalid SCCP counts as
	// malformed except when an earlier routing label check already failed.
	notice, err := (sigtran.UDTS{Calling: home.Outbound.Calling, Called: home.Outbound.Called, Returned: []byte{1}, Cause: 4}).Marshal()
	if err != nil {
		t.Fatal(err)
	}
	sendRaw(11, notice)
	sendRaw(12, []byte{9})
	sendRaw(11, []byte{9})
	wrong := home.Outbound
	wrong.Calling = serviceAddress("99900009", 8)
	send(wrong, result)
	wrong = home.Outbound
	wrong.Called.SSN++
	send(wrong, result)
	send(alt.Outbound, result)
	send(alt.Outbound, codec.SRISMResponse{Kind: codec.Continue, DTID: first.OTID, OTID: "z", Accept: true})
	send(alt.Outbound, codec.SRISMResponse{Kind: codec.End, DTID: first.OTID})
	send(alt.Outbound, codec.SRISMResponse{Kind: codec.End, DTID: first.OTID, Accept: true, Reject: &mapkit.ComponentReject{Problem: mapkit.Problem{Class: mapkit.GeneralProblem}}})
	send(alt.Outbound, codec.AbortMessage{DTID: first.OTID, Cause: mapkit.ProviderAbort{Source: mapkit.TransactionProvider, Cause: 1}})
	send(alt.Outbound, codec.AbortMessage{DTID: first.OTID, Cause: mapkit.DialogueRefusal{Diagnostic: 2}})
	miss := result
	miss.DTID = "miss"
	send(home.Outbound, miss)
	miss = result
	miss.InvokeID = -2
	send(home.Outbound, miss)
	b := codec.SRISMBegin{OTID: "\x00\x01", InvokeID: -7, Request: query}
	send(home.Outbound, b)
	send(alt.Outbound, b)
	send(home.Outbound, b)
	b.InvokeID = 9
	send(home.Outbound, b)
	b.OTID, b.InvokeID = "\x01", -128
	send(home.Outbound, b)
	b.OTID = "q"
	send(home.Outbound, b)
	send(serving.Outbound, b)
	endpointFile(t, ctx, dir, "observed")
	result.Reply = route
	send(home.Outbound, result)
	seen := map[string]wireRecord{}
	for range 2 {
		u := read()
		id := ""
		for _, binding := range []mapkit.BindingConfig{home, alt} {
			if u.Calling == binding.Inbound.Calling && u.Called == binding.Inbound.Called {
				id = binding.ID
			}
		}
		env, err := codec.ParseEnvelope(u.Payload)
		if err != nil {
			t.Fatal(err)
		}
		r, err := env.SRISMResponse()
		if err != nil || id == "" || r.Reply != (mapkit.UnknownSubscriber{}) || r.Kind != codec.End {
			t.Fatal(err, id, r)
		}
		seen[id] = wireRecord{id, fmt.Sprintf("%x", r.DTID), r.InvokeID}
	}
	if len(seen) != 2 {
		t.Fatal("missing reply path", seen)
	}
	endpointPublish(t, dir, "replies", "yes")
	limit, err := sigtran.MaxPayload(home.Inbound.Called, home.Inbound.Calling)
	if err != nil {
		t.Fatal(err)
	}
	last := begin(boundaryQuery(t, limit))
	if last.OTID == first.OTID {
		t.Fatal("replayed Begin")
	}
	result.DTID, result.InvokeID = last.OTID, last.InvokeID
	result.Kind, result.OTID = codec.Continue, "z"
	send(home.Outbound, result)
	endpointFile(t, ctx, dir, "awaiting-end")
	send(home.Outbound, codec.SRISMResponse{Kind: codec.End, DTID: last.OTID})
	endpointFile(t, ctx, dir, "complete")
	return []wireRecord{seen["home"], seen["alternate"], {"recovered", fmt.Sprintf("%x", last.OTID), last.InvokeID}}
}
