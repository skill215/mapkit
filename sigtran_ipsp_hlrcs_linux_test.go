// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Directional IPSP configuration, shared bindings and isolated SRI-SM and relay DATA.
// SPDX-AI-Date: 2026-12-19

//go:build linux && mapkit_sctp

package mapkit

import (
	"context"
	"testing"
	"testing/synctest"
	"time"

	m3ua "github.com/gomaja/go-m3ua"
	"github.com/gomaja/go-m3ua/messages"
	"github.com/gomaja/go-m3ua/messages/params"
	"github.com/gomaja/go-sctp"

	"github.com/skill215/mapkit/codec"
	"github.com/skill215/mapkit/internal/link"
	"github.com/skill215/mapkit/sigtran"
)

func hlrCSConfig() AssociationConfig {
	c := sharedConfig(AssociationIPSPSingle)
	for i := range c.Bindings {
		b := &c.Bindings[i]
		b.Inbound.Scope = sigtran.Scope{NetworkAppearance: Some(uint32(8))}
		b.Outbound.Scope = sigtran.Scope{RoutingContext: Some(uint32(0)), NetworkAppearance: Some(uint32(8))}
	}
	home, cs := &c.Bindings[0], &c.Bindings[1]
	home.Receive, home.Originate = []Procedure{GatewayV3SRISM}, []Procedure{}
	cs.Receive, cs.Originate = []Procedure{MORelayV3}, []Procedure{MTRelayV3}
	home.LocalService, cs.LocalService = "hlr", "msc"
	// The same local GT uses SSN 8 as the MT origin and SSN 6
	// on the return leg. Do not infer either route by reversing it.
	cs.Outbound.Calling = cs.Inbound.Called
	cs.Outbound.Calling.SSN = 8
	return c
}

func TestSIGTRANHLRCSConfig(t *testing.T) {
	n := transportNode(t)
	zero, one := Some(uint32(0)), Some(uint32(1))
	reject := func(name string, c AssociationConfig, rc Optional[uint32], profiles map[string]SRISMProfile) {
		t.Run(name, func(t *testing.T) {
			factory := func(context.Context, SIGTRANConfig, *linkEvidence) (endpointDriver, error) {
				t.Error("invalid configuration reached the driver")
				return nil, ErrTransport
			}
			a, err := openAssociationWithDataRC(t.Context(), n, c, rc, profiles, factory)
			if a != nil {
				a.Close()
			}
			if a != nil || err != ErrConfig || len(n.reservations)+len(n.peers) != 0 || n.Stats() != (Stats{}) {
				t.Fatal("invalid configuration leaked work", a, err, n.Stats())
			}
		})
	}
	reject("noOverride", hlrCSConfig(), Optional[uint32]{}, nil)
	reject("differentActivation", hlrCSConfig(), one, nil)
	reject("unknownProfileID", hlrCSConfig(), zero, map[string]SRISMProfile{"unknown": SRISMLegacy})
	reject("badProfile", hlrCSConfig(), zero, map[string]SRISMProfile{"other": 255})
	for name, change := range map[string]func(*AssociationConfig){
		"asp":           func(c *AssociationConfig) { c.Profile, c.Active, c.Up = AssociationASP, 0, 0 },
		"sgp":           func(c *AssociationConfig) { c.Profile, c.Active, c.Up = AssociationSGP, 0, 0 },
		"laterStrict":   func(c *AssociationConfig) { c.Bindings[1].Inbound.Scope = c.Bindings[1].Outbound.Scope },
		"laterSMSC":     func(c *AssociationConfig) { c.Bindings[1].Outbound.Scope = c.Bindings[1].Inbound.Scope },
		"laterNA":       func(c *AssociationConfig) { c.Bindings[1].Inbound.Scope.NetworkAppearance = zero },
		"laterLabel":    func(c *AssociationConfig) { c.Bindings[1].Outbound.DPC++ },
		"duplicatePair": func(c *AssociationConfig) { c.Bindings[1].Inbound = c.Bindings[0].Inbound },
	} {
		c := hlrCSConfig()
		change(&c)
		reject(name, c, zero, nil)
	}
	for _, na := range []Optional[uint32]{{}, zero, one} {
		c := hlrCSConfig()
		for i := range c.Bindings {
			c.Bindings[i].Inbound.Scope.NetworkAppearance = na
			c.Bindings[i].Outbound.Scope.NetworkAppearance = na
		}
		reject("unsupportedNA", c, zero, nil)
	}
	c := hlrCSConfig()
	for i := range c.Bindings {
		c.Bindings[i].Outbound.Scope.RoutingContext = one
	}
	reject("nonzeroRC", c, one, nil)
}

// Inject only the decoded M3UA input. The native pin can reject some
// malformed scopes before mapkit sees them on a socket.
func TestSIGTRANHLRCSAdmission(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		n, c := transportNode(t), hlrCSConfig()
		c.Bindings[0].Originate = []Procedure{GatewayV3SRISM}
		profiles := map[string]SRISMProfile{"home": SRISMWithAbsentSubscriberSM}
		d := &sharedEndpoint{controlledEndpoint: controlled(SIGTRANUnblocked), sent: make(chan link.Frame, 4)}
		a, err := openAssociationWithDataRC(t.Context(), n, c, Some(uint32(0)), profiles, d.factory)
		if err != nil {
			t.Fatal(err)
		}
		defer a.Close()
		clear(profiles)
		if err := a.WaitReady(t.Context()); err != nil {
			t.Fatal(err)
		}
		peer, err := a.Peer("home")
		if err != nil || peer.srismProfile != SRISMWithAbsentSubscriberSM || d.wire.key != sigtranKey(c.Bindings[0].Outbound.Scope) {
			t.Fatal("lost activation or SRI-SM policy", err, d.wire.key)
		}
		f := &sharedFixture{T: t, Association: a, n: n, d: d}
		raw, err := sharedBegin("\x00\x22", 6).Marshal()
		if err != nil {
			t.Fatal(err)
		}
		frame := func() *m3ua.DataMessage {
			m := f.frame(c.Bindings[0].Inbound, raw)
			m.Scope = m3ua.WireScope{NetworkAppearanceSet: true, NetworkAppearance: 8}
			return m
		}
		for _, change := range []func(*m3ua.DataMessage){
			func(m *m3ua.DataMessage) { m.AS.RoutingContextSet = false },
			func(m *m3ua.DataMessage) { m.AS.RoutingContext++ },
			func(m *m3ua.DataMessage) { m.AS.NetworkAppearance++ },
			func(m *m3ua.DataMessage) { m.Scope.RoutingContextSet = true },
			func(m *m3ua.DataMessage) { m.Scope.RoutingContexts = []uint32{0} },
			func(m *m3ua.DataMessage) { m.Scope.RoutingContextSet = true; m.Scope.RoutingContexts = []uint32{0, 1} },
			func(m *m3ua.DataMessage) { m.Scope.NetworkAppearanceSet = false },
			func(m *m3ua.DataMessage) { m.Scope.NetworkAppearance = 0 },
			func(m *m3ua.DataMessage) { m.Association++ },
			func(m *m3ua.DataMessage) { m.Epoch++ },
			func(m *m3ua.DataMessage) { m.Stream = 0 },
			func(m *m3ua.DataMessage) { m.Stream = 3 },
			func(m *m3ua.DataMessage) { m.ProtocolData.DestinationPointCode++ },
			func(m *m3ua.DataMessage) { m.ProtocolData.MessagePriority = 4 },
		} {
			m := frame()
			change(m)
			f.inject(m)
		}
		if a.Rejections() != (AssociationRejections{Scope: 8, Endpoint: 2, Stream: 2, Label: 2}) ||
			n.Stats() != (Stats{Dropped: 14}) || f.status("home").Rejections != (BindingRejections{}) {
			t.Fatal(a.Rejections(), n.Stats())
		}
		m := frame()
		if matchesScope(d.wire.key, m.Scope) {
			t.Fatal("DATA omission leaked into SSNM")
		}
		f.inject(m)
		if err := f.receive("home").Ignore(); err != nil {
			t.Fatal(err)
		}

		// The exact same End must leave the Call pending on the wrong
		// binding, even though both routes now accept the same DATA scope.
		call := startFaultCall(t, peer, syntheticQuery, true)
		f.written(0)
		end, err := faultAnswer(call).Marshal()
		if err != nil {
			t.Fatal(err)
		}
		reply := func(b BindingConfig) {
			r := f.frame(b.Inbound, end)
			r.Scope = m.Scope
			f.inject(r)
		}
		reply(c.Bindings[1])
		if n.Stats().Pending != 1 || f.status("other").Rejections != (BindingRejections{Owner: 1}) {
			t.Fatal(n.Stats(), f.status("other"))
		}
		reply(c.Bindings[0])
		checkOutcome(t, call.Done(), SRISMOutcome{Reply: UnknownSubscriber{}})
		a.Close()
		if !peer.TransportStats().Retired || len(n.reservations) != 0 || n.Stats() != (Stats{Dropped: 14, Unmatched: 1}) {
			t.Fatal(a.Status(), n.Stats())
		}
	})
}

func TestSIGTRANLoopbackIPSPHLRCS(t *testing.T) {
	testDirectionalRelay(t, hlrCSConfig)
}

func TestSIGTRANLoopbackIPSPSMSC(t *testing.T) {
	testDirectionalRelay(t, smscConfig)
}

func testDirectionalRelay(t *testing.T, config func() AssociationConfig) {
	t.Helper()
	requireLoopback(t)
	for _, tc := range []struct {
		name string
		mode SIGTRANMode
	}{
		{"listen", SIGTRANListen}, {"dial", SIGTRANDial},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), 8*time.Second)
			defer cancel()
			c := config()
			c.Mode = tc.mode
			home, cs := c.Bindings[0], c.Bindings[1]
			n, a, p := startControlWith(t, c, sctp.InitMsg{}, func(ctx context.Context, n *Node, c AssociationConfig) (*Association, error) {
				return OpenIPSPWithDataRC(ctx, n, c, Some(uint32(0)), nil)
			})
			// Caller mutation must not alter a published or negotiating path.
			c.Bindings[0].Inbound.Scope.RoutingContext = Some(uint32(0))
			c.Bindings[1].Outbound.Scope.NetworkAppearance = Some(uint32(0))
			p.up()
			p.activation(0)
			if _, err := a.Peer(home.ID); err != ErrNotReady || a.Status().Ready {
				t.Fatal("published before activation", a.Status(), err)
			}
			p.send(0, messages.NewAspActiveAck(params.NewTrafficModeType(params.TrafficModeLoadshare), params.NewRoutingContext(0), nil))
			if err := a.WaitReady(ctx); err != nil {
				t.Fatal(err, a.Status())
			}
			peer, err := a.Peer(cs.ID)
			if err != nil {
				t.Fatal(err)
			}

			// Unsupported RC and NA values die at the pin before mapkit.
			begin := sharedBegin("\x01\x34", 3)
			raw, err := begin.Marshal()
			if err != nil {
				t.Fatal(err)
			}
			for _, bad := range []struct {
				scope sigtran.Scope
				code  uint32
			}{
				{sigtran.Scope{RoutingContext: Some(uint32(1)), NetworkAppearance: Some(uint32(8))}, params.ErrInvalidRoutingContext},
				{sigtran.Scope{NetworkAppearance: Some(uint32(0))}, params.ErrInvalidNetworkAppearance},
			} {
				p.send(1, p.udtData(home.Inbound, bad.scope, raw))
				m, ok := p.read(0).(*messages.Error)
				if !ok || m.ErrorCode == nil || m.ErrorCode.ErrorCode() != bad.code || a.Rejections() != (AssociationRejections{}) || n.Stats() != (Stats{}) {
					t.Fatal("expected M3UA rejection", m, a.Rejections(), n.Stats())
				}
			}

			drops := p.checkRelayScope(n, a, home.Inbound, raw, Stats{})
			in, err := n.Receive(ctx)
			if err != nil {
				t.Fatal(err)
			}
			info, ok := BindingOf(in)
			if !ok || info.ID != home.ID || info.Procedure != GatewayV3SRISM || info.Inbound != home.Inbound || info.Outbound != home.Outbound ||
				info.Generation == peer.TransportStats().Generation || info.Instance != a.Status().Instance {
				t.Fatal("HLR binding", info)
			}
			if err := in.(*SRISMInbound).ReturnError(ctx, UnknownSubscriber{}); err != nil {
				t.Fatal(err)
			}
			end, err := codec.ParseSRISMEnd(p.readRelay(home.Outbound))
			if err != nil || end.DTID != begin.OTID || end.InvokeID != begin.InvokeID || end.Reply != (UnknownSubscriber{}) {
				t.Fatal(end, err)
			}
			exerciseRelayScope(t, ctx, n, a, p, peer, cs, drops)
			if a.Rejections() != (AssociationRejections{Scope: 6}) {
				t.Fatal("expected two scope rejections per exchange", a.Rejections())
			}
		})
	}
}
