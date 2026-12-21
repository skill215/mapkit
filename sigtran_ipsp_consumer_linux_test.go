// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: External IPSP DATA consumer, retained attribution, mixed SRI policies and relay outcomes.
// SPDX-AI-Date: 2026-12-21

//go:build linux && mapkit_sctp

package mapkit_test

import (
	"context"
	"fmt"
	"net/netip"
	"slices"
	"testing"
	"time"

	"github.com/skill215/mapkit"
	"github.com/skill215/mapkit/codec"
	"github.com/skill215/mapkit/sigtran"
)

// Only the two processes' observed identities are compared. No TCAP
// bytes, Invoke IDs or transaction IDs travel over the barrier files.
func TestSIGTRANLoopbackIPSPConsumer(t *testing.T) {
	for _, profile := range []string{"HLR-CS", "SMSC"} {
		for _, side := range []string{"listen", "dial"} {
			t.Run(profile+"/"+side, func(t *testing.T) {
				reports := runProcesses(t, []string{"client", "socket"}, func(ctx context.Context, id, dir string) {
					before := processSockets(t)
					ctx, cancel := context.WithTimeout(ctx, 40*time.Second)
					defer cancel()
					x := &ipspTrial{t: t, ctx: ctx, dir: dir, dial: side == "dial", smsc: profile == "SMSC"}
					if id == "client" {
						x.client()
					} else {
						x.partner()
					}
					if after := processSockets(t); after != before {
						t.Fatal("socket leak", before, after)
					}
					publishRecords(t, dir, id, x.records)
				})
				if reports == nil {
					return
				}
				got := reports["client"]
				if len(got) != 2*len(ipspReplies())+5 || !slices.Equal(got, reports["socket"]) {
					t.Fatal("unmatched IPSP traffic", reports)
				}
				t.Logf("matched %d transactions including MO, MT, both SRI directions and alias reuse", len(got))
			})
		}
	}
}

type ipspTrial struct {
	lookup     *lookupLayout
	t          *testing.T
	ctx        context.Context
	dir        string
	dial, smsc bool
	records    []wireRecord
}

func (x *ipspTrial) record(name string, tid codec.TransactionID, invoke int8) {
	if len(tid) == 0 || len(tid) > 4 {
		x.t.Fatal("invalid TID", name)
	}
	x.records = append(x.records, wireRecord{name, fmt.Sprintf("%x", tid), invoke})
}

func (x *ipspTrial) config() mapkit.AssociationConfig {
	if x.lookup != nil {
		return x.lookup.config(x.dial, x.smsc)
	}
	c := services("H", true)
	if x.dial {
		c.Mode = mapkit.SIGTRANDial
	}
	// Independent reply addresses, including MSC SSN 8 to SSN 6.
	cs := &c.Bindings[1]
	cs.Inbound.Called.SSN = 6
	cs.Outbound.Calling.SSN = 8
	cs.Receive = []mapkit.Procedure{mapkit.MORelayV3}
	cs.Originate = []mapkit.Procedure{mapkit.MTRelayV3}
	legacy := c.Bindings[0]
	legacy.ID, legacy.LocalService = "legacy", "legacy"
	legacy.Inbound.Called = serviceAddress("99900006", 6)
	legacy.Outbound.Calling = serviceAddress("99900007", 6)
	c.Bindings = append(c.Bindings, legacy)
	for i := range c.Bindings {
		b := &c.Bindings[i]
		if b.ID != "serving" {
			b.Originate = []mapkit.Procedure{mapkit.GatewayV3SRISM}
			b.Receive = []mapkit.Procedure{mapkit.GatewayV3SRISM}
		}
		b.Inbound.Scope = sigtran.Scope{NetworkAppearance: mapkit.Some(uint32(8))}
		b.Outbound.Scope = b.Inbound.Scope
		if !x.smsc {
			b.Outbound.Scope.RoutingContext = mapkit.Some(uint32(0))
		}
	}
	return c
}

type ipspReply struct {
	name    string
	index   int
	kind    codec.MessageKind
	reply   mapkit.SRISMReply
	refusal error
}

func ipspReplies() []ipspReply {
	absent := mapkit.SRISMAbsentSubscriberSM{}
	imsi := mapkit.SRISMAbsentSubscriberSM{Parameter: mapkit.Some(mapkit.AbsentSubscriberSMParam{IMSI: route.IMSI, Diagnostic: mapkit.Some(uint8(0))})}
	return []ipspReply{
		{"optional-end", 0, codec.End, absent, nil},
		{"optional-continue", 0, codec.Continue, absent, nil},
		{"required-end", 2, codec.End, imsi, codec.ErrParameter},
		{"required-continue", 2, codec.Continue, imsi, codec.ErrParameter},
		{"legacy-end", 3, codec.End, mapkit.UnknownSubscriber{}, codec.ErrComponent},
		{"legacy-continue", 3, codec.Continue, mapkit.UnknownSubscriber{}, codec.ErrComponent},
		{"success", 0, codec.End, route, nil},
	}
}

func (x *ipspTrial) wait(ready func() bool) {
	x.t.Helper()
	for !ready() {
		select {
		case <-x.ctx.Done():
			x.t.Fatal(x.ctx.Err())
		case <-time.After(time.Millisecond):
		}
	}
}

func (x *ipspTrial) address(name string) netip.AddrPort {
	addr := netip.MustParseAddrPort(endpointFile(x.t, x.ctx, x.dir, name))
	if addr.Addr() != netip.MustParseAddr("127.0.0.1") || addr.Port() == 0 {
		x.t.Fatal("unexpected peer address", addr)
	}
	return addr
}

type ipspClient struct {
	*ipspTrial
	stop     context.CancelFunc
	n        *mapkit.Node
	a        *mapkit.Association
	peers    []*mapkit.Peer
	status   []mapkit.BindingStatus
	retained []func()
	stats    mapkit.Stats
	rejected mapkit.AssociationRejections
}

func (x *ipspTrial) client() {
	t := x.t
	n := node(t, mapkit.Config{ID: "H", RequestTimeout: 15 * time.Second, InboundTimeout: 15 * time.Second})
	defer n.Close()
	first := x.open(n, "first", map[string]mapkit.SRISMProfile{"home": mapkit.SRISMWithAbsentSubscriberSM, "alternate": mapkit.SRISMRequireAbsentIMSI})
	defer first.a.Close()
	first.relay()
	for _, tc := range ipspReplies() {
		first.answer(tc)
		first.query(tc)
	}
	first.a.Close()
	first.retired(nil)

	// Same Node and aliases, fresh generations. Nil and empty maps must
	// restore legacy behavior even on the previously optional binding.
	var reset map[string]mapkit.SRISMProfile
	if x.dial {
		reset = map[string]mapkit.SRISMProfile{}
	}
	next := x.open(n, "again", reset)
	defer next.a.Close()
	first.retired(nil)
	for i, s := range next.status {
		if s.Instance == first.status[i].Instance || s.Generation == first.status[i].Generation {
			t.Fatal("stale generation", s)
		}
	}
	// A locally canceled Call still reached the socket. Its sibling
	// must remain usable, with no retry or cancellation on the wire.
	ctx, cancel := context.WithCancel(x.ctx)
	defer cancel()
	prior, err := next.peers[2].StartSRISM(ctx, query)
	if err != nil {
		t.Fatal(err)
	}
	next.outbound("cancel", 2, mapkit.GatewayV3SRISM, prior)
	endpointFile(t, x.ctx, x.dir, "submitted")
	cancel()
	expect(t, prior.Done(), nil, context.Canceled)
	next.query(ipspReply{"fresh", 0, codec.End, mapkit.UnknownSubscriber{}, codec.ErrComponent})
	call, err := next.peers[0].StartSRISM(x.ctx, query)
	if err != nil {
		t.Fatal(err)
	}
	next.outbound("loss", 0, mapkit.GatewayV3SRISM, call)
	// Lose a different Call with the association. The lifetime context
	// determines Association.Err, while unresolved peer work disconnects.
	cause := mapkit.ErrTransport
	if x.dial {
		endpointFile(t, x.ctx, x.dir, "pending")
		next.stop()
		cause = context.Canceled
	}
	expect(t, call.Done(), nil, mapkit.ErrTransport)
	next.retired(cause)
	endpointPublish(t, x.dir, "retired", "ok")
	if n.Stats() != next.stats {
		t.Fatal("unreleased work", n.Stats(), next.stats)
	}
	first.retired(nil)
}

func (x *ipspTrial) open(n *mapkit.Node, round string, profiles map[string]mapkit.SRISMProfile) *ipspClient {
	t := x.t
	c := x.config()
	if x.dial {
		c.Remote = x.address(round)
	}
	owner, stop := context.WithCancel(x.ctx)
	t.Cleanup(stop)
	var a *mapkit.Association
	var err error
	if x.lookup == nil {
		a, err = mapkit.OpenIPSPWithDataRC(owner, n, c, mapkit.Some(uint32(0)), profiles)
	} else {
		policies := x.lookup.policies()
		a, err = mapkit.OpenIPSPWithInterop(owner, n, c, mapkit.Some(uint32(0)), profiles, policies)
		clear(policies)
	}
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(a.Close)
	wait, cancel := context.WithCancel(x.ctx)
	cancel()
	if a.WaitReady(wait) != context.Canceled {
		t.Fatal("canceled wait")
	}
	for _, b := range c.Bindings {
		clear(b.Originate)
		clear(b.Receive)
	}
	clear(c.Bindings)
	clear(profiles)
	if !x.dial {
		x.wait(func() bool {
			if addr, ok := a.LocalAddr(); ok {
				endpointPublish(t, x.dir, round, addr.String())
				return true
			}
			if a.Status().Retired {
				t.Fatal(a.Err())
			}
			return false
		})
	}
	if err = a.WaitReady(x.ctx); err != nil {
		t.Fatal(err, a.Status())
	}
	s := a.Status()
	if !s.Ready || !s.DataReady || !s.RouteEligible || s.Profile != mapkit.AssociationIPSPSingle || s.Instance == 0 {
		t.Fatal(s)
	}
	cl := &ipspClient{ipspTrial: x, n: n, a: a, stop: stop, stats: n.Stats()}
	seen := map[uint64]bool{}
	for _, b := range x.config().Bindings {
		p, err := a.Peer(b.ID)
		if err != nil {
			t.Fatal(err)
		}
		g := p.TransportStats().Generation
		if g == 0 || seen[g] {
			t.Fatal("invalid peer generation", g)
		}
		seen[g] = true
		want := fixtureStatus(t, b, s.Instance, g)
		wantStatus(t, a, want)
		cl.status = append(cl.status, want)
		cl.peers = append(cl.peers, p)
	}
	endpointPublish(t, x.dir, round+"-ready", "ok")
	return cl
}

func (c *ipspClient) retired(cause error) {
	c.t.Helper()
	select {
	case <-c.a.Done():
	case <-c.ctx.Done():
		c.t.Fatal(c.ctx.Err())
	}
	c.a.Close()
	if c.a.Err() != cause || !c.a.Status().Retired || c.a.Rejections() != c.rejected {
		c.t.Fatal(c.a.Err(), c.a.Status(), c.a.Rejections())
	}
	for i, s := range c.status {
		s.Eligible = false
		wantStatus(c.t, c.a, s)
		if !c.peers[i].TransportStats().Retired {
			c.t.Fatal("peer still live", s.ID)
		}
	}
	for _, check := range c.retained {
		check()
	}
}

func (c *ipspClient) pin(want mapkit.BindingInfo, read func() (mapkit.BindingInfo, bool)) {
	check := func() {
		if got, ok := read(); !ok || got != want {
			c.t.Fatal("attribution", got, want)
		}
	}
	check()
	c.retained = append(c.retained, check)
}

func (c *ipspClient) inbound(name string, index int, proc mapkit.Procedure) mapkit.Inbound {
	in, err := c.n.Receive(c.ctx)
	if err != nil {
		c.t.Fatal(err)
	}
	c.pin(fixtureInfo(c.status[index], mapkit.BindingInbound, proc), func() (mapkit.BindingInfo, bool) { return mapkit.BindingOf(in) })
	i := in.Info()
	c.record(name, i.TransactionID, i.InvokeID)
	return in
}

func (c *ipspClient) outbound(name string, index int, proc mapkit.Procedure, call interface {
	Info() mapkit.CallInfo
	Binding() (mapkit.BindingInfo, bool)
}) {
	c.pin(fixtureInfo(c.status[index], mapkit.BindingOutbound, proc), call.Binding)
	i := call.Info()
	if !i.BeginEnqueued || i.Generation != c.status[index].Generation || i.Procedure != proc {
		c.t.Fatal(i)
	}
	c.record(name, i.TransactionID, i.InvokeID)
}

// An explicit zero and a missing NA are separate mapkit refusals. The
// correct frame is held at the peer until the exact counters are visible.
func (c *ipspClient) refused(name string, pending bool) {
	c.stats.Dropped += 2
	c.rejected.Scope += 2
	want := c.stats
	if pending {
		want.Pending, want.Dialogues = 1, 1
	}
	c.wait(func() bool { return c.n.Stats().Dropped >= want.Dropped })
	if c.n.Stats() != want || c.a.Rejections() != c.rejected || c.a.Status().RejectedRoutes != c.rejected.Scope {
		c.t.Fatal(name, c.n.Stats(), c.a.Rejections(), c.a.Status())
	}
	endpointPublish(c.t, c.dir, name, "ok")
}

func (c *ipspClient) relay() {
	t := c.t
	mt, mo := relayRequests(t)
	c.refused("mo-scope", false)
	in := c.inbound("mo", 1, mapkit.MORelayV3).(*mapkit.MOForwardSMInbound)
	if in.Request() != mo {
		t.Fatal("wrong MO")
	}
	if err := in.Respond(c.ctx, mapkit.ForwardSMResult{}); err != nil {
		t.Fatal(err)
	}
	call, err := c.peers[1].StartMTForwardSM(c.ctx, mt)
	if err != nil {
		t.Fatal(err)
	}
	c.outbound("mt", 1, mapkit.MTRelayV3, call)
	c.refused("mt-scope", true)
	c.wait(func() bool { return statusOf(t, c.a, "home").Rejections.Owner == 1 })
	c.stats.Unmatched++
	c.status[0].Rejections.Owner++
	if c.n.Stats().Pending != 1 || statusOf(t, c.a, "serving").Pending != 1 {
		t.Fatal("wrong End completed MT")
	}
	endpointPublish(t, c.dir, "owner", "ok")
	requireForward(t, call.Done(), mapkit.ForwardSMResult{}, nil)
}

func (c *ipspClient) answer(tc ipspReply) {
	in := c.inbound("in-"+tc.name, tc.index, mapkit.GatewayV3SRISM).(*mapkit.SRISMInbound)
	if in.Request() != query {
		c.t.Fatal(tc.name)
	}
	reply := func(v mapkit.SRISMReply) error {
		if tc.kind == codec.Continue {
			return in.RespondInContinue(c.ctx, v)
		}
		if r, ok := v.(mapkit.SRISMResult); ok {
			return in.Respond(c.ctx, r)
		}
		return in.ReturnError(c.ctx, v.(mapkit.SRISMError))
	}
	if tc.refusal != nil {
		if err := reply(mapkit.SRISMAbsentSubscriberSM{}); err != tc.refusal {
			c.t.Fatal(tc.name, err)
		}
	}
	if err := reply(tc.reply); err != nil || in.Ignore() != mapkit.ErrDecided {
		c.t.Fatal(tc.name, err)
	}
}

func (c *ipspClient) query(tc ipspReply) {
	t := c.t
	call, err := c.peers[tc.index].StartSRISM(c.ctx, query)
	if err != nil {
		t.Fatal(err)
	}
	c.outbound("out-"+tc.name, tc.index, mapkit.GatewayV3SRISM, call)
	if tc.refusal != nil {
		c.stats.Dropped++
		c.wait(func() bool { return c.n.Stats().Dropped >= c.stats.Dropped })
		want := c.stats
		want.Pending, want.Dialogues = 1, 1
		if c.n.Stats() != want || c.a.Rejections() != c.rejected {
			t.Fatal(tc.name, c.n.Stats())
		}
		select {
		case <-call.Accepted():
			t.Fatal("invalid local 6 accepted")
		case <-call.Done():
			t.Fatal("invalid local 6 completed")
		default:
		}
		endpointPublish(t, c.dir, tc.name, "correct")
	}
	expect(t, call.Done(), tc.reply, nil)
	select {
	case <-call.Accepted():
		if tc.kind != codec.Continue {
			t.Fatal(tc.name, "unexpected Continue")
		}
	default:
		if tc.kind == codec.Continue {
			t.Fatal(tc.name, "missing Continue")
		}
	}
	c.wait(func() bool { return c.n.Stats().Dialogues == 0 })
	if c.n.Stats() != c.stats {
		t.Fatal(tc.name, c.n.Stats(), c.stats)
	}
	endpointPublish(t, c.dir, "done-"+tc.name, "ok")
}
