// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: External two-process mixed IPSP, direct-profile fixtures, policy snapshots and UDT limits.
// SPDX-AI-Date: 2026-12-21

//go:build linux && mapkit_sctp

package mapkit_test

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/hex"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/gomaja/go-asn1-tcap"
	m "github.com/skill215/mapkit"
	"github.com/skill215/mapkit/codec"
	"github.com/skill215/mapkit/sigtran"
	"github.com/skill215/mapkit/sms"
)

// Indices 0 and 3 have the same HLR GT. Only the remote SSN differs.
// With sharing disabled, use the translated alternate route for v3.
type lookupLayout struct{ shared, strict bool }

func (l lookupLayout) v3() int {
	if l.shared {
		return 0
	}
	return 2
}
func (l lookupLayout) config(dial, smsc bool) m.AssociationConfig {
	c := services("H", true)
	if dial {
		c.Mode = m.SIGTRANDial
	}
	b := &c.Bindings[1]
	b.Inbound.Calling = serviceAddress("999720000000001", 8)
	b.Inbound.Called = serviceAddress("999730000000001", 8)
	b.Outbound.Calling, b.Outbound.Called = b.Inbound.Called, b.Inbound.Calling
	c.Bindings[0].Inbound.Called = serviceAddress("99900001", 6)
	c.Bindings[0].Outbound.Calling = c.Bindings[0].Inbound.Called
	seven := c.Bindings[0]
	seven.ID = "hlr7"
	seven.Inbound.Calling.SSN = 7
	seven.Outbound.Called.SSN = 7
	seven.Receive = []m.Procedure{}
	c.Bindings = append(c.Bindings, seven)
	if !l.shared {
		c.Bindings[0].Receive = []m.Procedure{}
	}
	for i := range c.Bindings {
		b := &c.Bindings[i]
		b.Inbound.Scope = sigtran.Scope{NetworkAppearance: m.Some(uint32(8))}
		b.Outbound.Scope = b.Inbound.Scope
		if !smsc {
			b.Outbound.Scope.RoutingContext = m.Some(uint32(0))
		}
		if l.strict {
			b.Inbound.Scope = b.Outbound.Scope
		}
	}
	return c
}
func (l lookupLayout) policies() map[string]m.InteropPolicy {
	imsi := m.LookupAccess{SendIMSIv2: true}
	sri := m.LookupAccess{Phase1SRISM: true}
	return map[string]m.InteropPolicy{
		"home":    {Receive: sri, Originate: sri, AllowSharedSRISM: l.shared},
		"serving": {AllowLabMOWithoutIMSI: true},
		"hlr7":    {Receive: imsi, Originate: imsi},
	}
}

func TestSIGTRANInteropAdmission(t *testing.T) {
	n := node(t, m.Config{ID: "H"})
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	l := lookupLayout{shared: true}
	for i := range 8 {
		c, pol := l.config(false, false), l.policies()
		want := m.ErrConfig
		switch i {
		case 0:
			want = context.Canceled
		case 1:
			pol["missing"] = m.InteropPolicy{}
		case 2:
			c.Bindings[0].Receive = nil
		case 3:
			c.Bindings[3].Inbound = c.Bindings[0].Inbound
		case 4:
			c.Bindings[3].Outbound = c.Bindings[0].Outbound
		case 5:
			c.Bindings[1].Originate = []m.Procedure{}
		case 6:
			c.Bindings[3].Receive = []m.Procedure{m.IMSIRetrievalV2SendIMSI}
		case 7:
			c.Profile = m.AssociationASP
		}
		if a, e := m.OpenIPSPWithInterop(ctx, n, c, m.Some(uint32(0)), nil, pol); a != nil || e != want {
			t.Fatal(i, e, want)
		}
	}

	if n.Stats() != (m.Stats{}) {
		t.Fatal(n.Stats())
	}
}

func TestSIGTRANLoopbackInterop(t *testing.T) {
	for _, profile := range []string{"HLR-CS", "Strict", "SMSC"} {
		for _, side := range []string{"listen", "dial"} {
			t.Run(profile+"/"+side, func(t *testing.T) {
				reports := runProcesses(t, []string{"client", "socket"}, func(ctx context.Context, id, dir string) {
					before := processSockets(t)
					x := &ipspTrial{t: t, ctx: ctx, dir: dir, dial: side == "dial", smsc: profile == "SMSC", lookup: &lookupLayout{shared: true, strict: profile == "Strict"}}
					if id == "client" {
						x.lookupClient()
					} else {
						x.lookupPartner()
					}
					if processSockets(t) != before {
						t.Fatal("socket leak")
					}
					publishRecords(t, dir, id, x.records)
				})
				if reports != nil {
					if len(reports["client"]) != 16 || !slices.Equal(reports["client"], reports["socket"]) {
						t.Fatal(reports)
					}
					t.Log("16 matched calls, mixed and separate routes, two generations")
				}
			})
		}
	}
}

func (x *ipspTrial) lookupClient() {
	n := node(x.t, m.Config{ID: "H", RequestTimeout: 18 * time.Second, InboundTimeout: 18 * time.Second})
	defer n.Close()
	var old *ipspClient
	var history []func()
	for _, round := range []string{"shared", "separate"} {
		x.lookup.shared = round == "shared"
		c := x.open(n, round, map[string]m.SRISMProfile{"home": m.SRISMWithAbsentSubscriberSM, "alternate": m.SRISMRequireAbsentIMSI})
		if old != nil {
			for i, v := range c.status {
				if v.Generation == old.status[i].Generation || v.Instance == old.status[i].Instance {
					x.t.Fatal("reused owner")
				}
			}
			for _, verify := range history {
				verify()
			}
			if call, e := old.peers[3].StartSendIMSI(x.ctx, m.SendIMSIRequest{}); e != m.ErrClosed || call != nil {
				x.t.Fatal("stale peer", e)
			}
		}
		policies := x.lookup.policies()
		history = append(history, func() {
			for _, v := range c.status {
				p, err := c.a.BindingInterop(v.ID)
				if err != nil || p != policies[v.ID] {
					x.t.Fatal("policy drift", v.ID, p, err)
				}
				s := statusOf(x.t, c.a, v.ID)
				if s.Instance != v.Instance || s.Generation != v.Generation || s.InboundActive+s.Pending+s.Dialogues+s.Queued != 0 {
					x.t.Fatal("ownership", s)
				}
			}
			if _, e := c.a.BindingInterop("?"); e != m.ErrConfig {
				x.t.Fatal(e)
			}
			for _, verify := range c.retained {
				verify()
			}
		})
		c.exerciseLookups(round)
		for _, verify := range history {
			verify()
		}
		old = c
	}
}

func sizedLab(t *testing.T, over bool) m.LabMOWithoutIMSIRequest {
	dst := "12345678901234567890"
	origin := "99900001"
	if over {
		origin += "1"
	}
	tp, e := (sms.Fields{Direction: sms.MO, Address: sms.Address{TOA: 0x91, Value: dst}, DCS: sms.Binary}).EncodeBinary(make([]byte, 140))
	if e != nil || len(tp) != 1 {
		t.Fatal(e)
	}
	return m.LabMOWithoutIMSIRequest{ServiceCentre: m.Address{Digits: "999720000000001"}, Origin: m.Address{Digits: origin}, TPDU: tp[0]}
}

func (c *ipspClient) exerciseLookups(round string) {
	t, ctx := c.t, c.ctx
	for _, over := range []bool{true, false} {
		req := sizedLab(t, over)
		wire, e := (codec.LabMOWithoutIMSIBegin{OTID: "size", InvokeID: 1, Request: req}).Marshal()
		want := c.status[1].OutboundBudget
		if over {
			want++
		}
		if e != nil || len(wire) != want {
			t.Fatal("size", len(wire), want, e)
		}
		mo, e := c.peers[1].StartLabMOWithoutIMSI(ctx, req)
		if e != nil {
			t.Fatal(e)
		}
		if over {
			if mo.Info().BeginEnqueued {
				t.Fatal("oversized Begin")
			}
			checkOutcome(t, mo, m.ForwardSMReply(nil), m.ErrTransport)
			if statusOf(t, c.a, "serving").Rejections.Oversized != 1 {
				t.Fatal("oversize counter")
			}
			continue
		}
		c.outbound("mo", 1, m.MORelayV3, mo)
		c.heldMO()
		checkOutcome(t, mo, m.ForwardSMReply(m.ForwardSMResult{}), nil)
	}
	origin := m.Address{Digits: "99900001"}
	yi, e := c.peers[3].StartSendIMSI(ctx, m.SendIMSIRequest{MSISDN: origin})
	if e != nil {
		t.Fatal(e)
	}
	c.outbound("active-y", 3, m.IMSIRetrievalV2SendIMSI, yi)
	phase := m.Phase1SRISMRequest{MSISDN: origin, Priority: true, ServiceCentreAddress: m.Address{Digits: "99900002"}}
	c.wait(func() bool { return statusOf(t, c.a, "home").Rejections.Owner == 1 })
	if statusOf(t, c.a, "hlr7").Pending != 1 {
		t.Fatal("wrong owner completed")
	}
	endpointPublish(t, c.dir, round+"-owner", "ok")
	var iy m.SendIMSIReply = m.SendIMSIUnknownSubscriber{}
	var is m.Phase1SRISMReply = m.Phase1SRISMUnknownSubscriber{}
	if c.lookup.shared {
		iy = m.SendIMSIResult{IMSI: route.IMSI}
		is = phaseResult()
	}
	checkOutcome(t, yi, iy, nil)
	sr, e := c.peers[0].StartPhase1SRISM(ctx, phase)
	if e != nil {
		t.Fatal(e)
	}
	c.outbound("active-s", 0, m.GatewayV1SRISM, sr)
	checkOutcome(t, sr, is, nil)
	lost, e := c.peers[0].StartPhase1SRISM(ctx, phase)
	if e != nil {
		t.Fatal(e)
	}
	c.outbound("loss", 0, m.GatewayV1SRISM, lost)
	checkOutcome(t, lost, m.Phase1SRISMReply(nil), m.ErrTransport)
	select {
	case <-c.a.Done():
	case <-ctx.Done():
		t.Fatal(ctx.Err())
	}
	if c.a.Err() != m.ErrTransport || c.n.Stats().Inbound+c.n.Stats().Dialogues != 0 {
		t.Fatal(c.a.Err(), c.n.Stats())
	}
}

func phaseResult() m.Phase1SRISMResult {
	return m.Phase1SRISMResult{IMSI: route.IMSI, Location: m.Phase1LocationInfoWithLMSI{MSCNumber: m.Address{Digits: "99900003"}}}
}

func (c *ipspClient) heldMO() {
	t, ctx := c.t, c.ctx
	// Delivery order may differ across SCTP streams.
	held := make(map[m.Procedure]m.Inbound)
	for range 4 {
		v, e := c.n.Receive(ctx)
		if e != nil {
			t.Fatal(e)
		}
		info, ok := m.BindingOf(v)
		if !ok || held[info.Procedure] != nil {
			t.Fatal(info)
		}
		held[info.Procedure] = v
	}
	if r := c.a.Rejections(); r != (m.AssociationRejections{Label: 2}) {
		t.Fatal("SLS / MP", r)
	}
	if c.n.Stats().Pending != 1 || c.n.Stats().Inbound != 4 {
		t.Fatal("not concurrent", c.n.Stats())
	}
	for _, tc := range []struct {
		name  string
		index int
		proc  m.Procedure
	}{
		{"imsi", 3, m.IMSIRetrievalV2SendIMSI}, {"phase1", 0, m.GatewayV1SRISM}, {"gateway", c.lookup.v3(), m.GatewayV3SRISM}, {"mt", 1, m.MTRelayV3},
	} {
		v := held[tc.proc]
		c.pin(fixtureInfo(c.status[tc.index], m.BindingInbound, tc.proc), func() (m.BindingInfo, bool) { return m.BindingOf(v) })
		c.record(tc.name, v.Info().TransactionID, v.Info().InvokeID)
		var err error
		switch in := v.(type) {
		case *m.SendIMSIInbound:
			if in.Request().MSISDN.Digits != "99900001" {
				t.Fatal(in.Request())
			}
			if c.lookup.shared {
				err = in.Respond(ctx, m.SendIMSIResult{IMSI: route.IMSI})
			} else {
				err = in.ReturnError(ctx, m.SendIMSIUnknownSubscriber{})
			}
		case *m.Phase1SRISMInbound:
			if !in.Request().Priority || in.Request().ServiceCentreAddress.Digits != "99900002" {
				t.Fatal(in.Request())
			}
			if c.lookup.shared {
				err = in.Respond(ctx, phaseResult())
			} else {
				err = in.ReturnError(ctx, m.Phase1SRISMUnknownSubscriber{})
			}
		case *m.SRISMInbound:
			err = in.Respond(ctx, route)
		case *m.MTForwardSMInbound:
			err = in.Respond(ctx, m.ForwardSMResult{})
		default:
			t.Fatal("unexpected delivery")
		}
		if err != nil {
			t.Fatal(tc, err)
		}
		// Order the independently captured response records, not the incoming Begins.
		endpointFile(t, ctx, c.dir, tc.name+layoutID(c.lookup))
	}
}
func layoutID(l *lookupLayout) string {
	if l.shared {
		return "-shared"
	}
	return "-separate"
}

// The raw peer uses the independent lookup fixtures. Keep their
// fixture parameter and context bytes, changing only the echoed IDs.
func (p *ipspPartner) vector(which string) []byte {
	t := p.t
	data, e := os.ReadFile("codec/testdata/k13-" + which + ".hex")
	if e != nil {
		t.Fatal(e)
	}
	b, e := hex.DecodeString(strings.Join(strings.Fields(string(data)), ""))
	if e != nil {
		t.Fatal(e)
	}
	return b
}

func (p *ipspPartner) injectLookup(index int, stream uint16, sls byte, raw []byte) {
	r := p.paths[index].Inbound
	msg := sigtran.Data{Label: sigtran.Label{OPC: r.OPC, DPC: r.DPC, NI: r.NI, MP: sls % 4, SLS: sls}, Scope: r.Scope, Message: sigtran.UDT{Calling: r.Calling, Called: r.Called, Payload: raw}}
	b, e := msg.Marshal()
	if e != nil {
		p.t.Fatal(e)
	}
	// Corrupt only the label in the two negative controls. Neither
	// malformed frame may take the remote TID from the valid request.
	if index == 3 && sls == 11 {
		for off := 8; off+4 <= len(b); {
			n := int(binary.BigEndian.Uint16(b[off+2:]))
			if n < 4 || off+n > len(b) {
				p.t.Fatal("bad DATA TLV")
			}
			if binary.BigEndian.Uint16(b[off:]) == 0x0210 {
				if n < 16 {
					p.t.Fatal("short Protocol Data")
				}
				for k, v := range map[int]byte{off + 14: 4, off + 15: 16} {
					bad := bytes.Clone(b)
					bad[k] = v
					p.send(stream, bad)
				}
				break
			}
			off += (n + 3) &^ 3
		}
	}
	p.send(stream, b)
}

func (x *ipspTrial) lookupPartner() {
	for _, round := range []string{"shared", "separate"} {
		x.lookup.shared = round == "shared"
		p := x.connect(round)
		p.lookupResponder()
		p.receiveLookup(3, "imsi", "active-y", round)
		p.receiveLookup(0, "sri", "active-s", round)
		p.receiveLookup(0, "sri", "loss", round)
		if err := p.conn.Abort(); err != nil {
			x.t.Fatal(err)
		}
		p.conn.Close()
	}
}

func (p *ipspPartner) receiveLookup(index int, stem, name, round string) {
	t := p.t
	raw := p.payload(index)
	msg, e := tcap.Parse(raw)
	if e != nil {
		t.Fatal(e)
	}
	b := msg.(*tcap.Begin)
	tid := codec.TransactionID(b.OTID)
	if len(tid) != 4 || len(b.Components) != 1 || b.Components[0].Invoke.InvokeID != 1 {
		t.Fatal(name)
	}
	p.record(name, tid, 1)
	// All six independent fixtures use a four-octet transaction ID,
	// Invoke 7 and a short-form TCAP length.
	adapt := func(kind string) []byte {
		v := p.vector(stem + "-" + kind)
		copy(v[4:8], tid)
		off := bytes.Index(v[8:], []byte{2, 1, 7})
		if off < 0 {
			t.Fatal("fixture Invoke")
		}
		v[8+off+2] = 1
		return v
	}
	if !bytes.Equal(raw, adapt("begin")) {
		t.Fatalf("lookup wire %x", raw)
	}
	if name == "loss" {
		return
	}
	kind := "result"
	if !p.lookup.shared {
		kind = "unknown"
	}
	reply := adapt(kind)
	if index == 3 {
		p.injectLookup(0, 1, 0, reply)
		endpointFile(t, p.ctx, p.dir, round+"-owner")
	}
	p.injectLookup(index, 2, 15, reply)
}
func (p *ipspPartner) lookupResponder() {
	t := p.t
	raw := p.payload(1)
	msg, e := tcap.Parse(raw)
	if e != nil {
		t.Fatal(e)
	}
	mo := msg.(*tcap.Begin)
	inv := mo.Components[0].Invoke
	expected := sizedLab(t, false)
	if len(raw) != 234 || len(mo.OTID) != 4 || inv.InvokeID != 1 || inv.OpCode != tcap.LocalCode(46) || !bytes.HasSuffix(inv.Parameter, expected.TPDU.Bytes()) {
		t.Fatal("lab MO at budget", len(raw))
	}
	p.record("mo", codec.TransactionID(mo.OTID), 1)
	p.injectLookup(3, 2, 11, p.vector("imsi-begin"))
	p.injectLookup(0, 1, 2, p.vector("sri-begin"))
	p.write(p.paths[p.lookup.v3()].Inbound, codec.SRISMBegin{OTID: "v3", InvokeID: 60, Request: query})
	mt, _ := relayRequests(t)
	p.write(p.paths[1].Inbound, codec.ForwardSMBegin{OTID: "mt", InvokeID: -7, Request: mt})
	ack := func(name string) { endpointPublish(t, p.dir, name+layoutID(p.lookup), "ok") }
	kind := "result"
	if !p.lookup.shared {
		kind = "unknown"
	}
	for _, tc := range []struct {
		stem, name string
		index      int
	}{{"imsi", "imsi", 3}, {"sri", "phase1", 0}} {
		v := p.payload(tc.index)
		if !bytes.Equal(v, p.vector(tc.stem+"-"+kind)) {
			t.Fatalf("legacy reply %x", v)
		}
		p.record(tc.name, codec.TransactionID(v[4:8]), 7)
		ack(tc.name)
	}
	g, e := p.data(p.lookup.v3()).SRISMResponse()
	if e != nil || g.Kind != codec.End || !g.Accept || g.DTID != "v3" || g.InvokeID != 60 || g.Reply != route {
		t.Fatal(g, e)
	}
	p.record("gateway", g.DTID, g.InvokeID)
	ack("gateway")
	r, e := p.data(1).ForwardSMResponse(m.MTRelayV3)
	if e != nil || r.Kind != codec.End || !r.Accept || r.DTID != "mt" || r.InvokeID != -7 || r.Reply != (m.ForwardSMResult{}) {
		t.Fatal(r, e)
	}
	p.record("mt", r.DTID, r.InvokeID)
	ack("mt")
	p.write(p.paths[1].Inbound, codec.ForwardSMResponse{Kind: codec.End, Procedure: m.MORelayV3, Accept: true, DTID: codec.TransactionID(mo.OTID), InvokeID: 1, Reply: m.ForwardSMResult{}})
}
