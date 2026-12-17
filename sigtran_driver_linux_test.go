// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Socket-free readiness, ingress, configuration and payload boundary checks for the Linux driver.
// SPDX-AI-Date: 2026-12-17

//go:build linux && mapkit_sctp

package mapkit

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"

	m3ua "github.com/gomaja/go-m3ua"
	"github.com/gomaja/go-m3ua/messages/params"

	"github.com/skill215/mapkit/internal/link"
	"github.com/skill215/mapkit/sigtran"
)

func TestSIGTRANAdmission(t *testing.T) {
	a := transportNode(t)
	b, err := NewNode(Config{ID: "remote"})
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()
	for _, mutate := range []func(*SIGTRANLoopbackConfig){
		func(c *SIGTRANLoopbackConfig) { c.Depth = 0 },
		func(c *SIGTRANLoopbackConfig) { c.Depth = 65537 },
		func(c *SIGTRANLoopbackConfig) { c.Route.Scope = sigtran.Scope{} },
		func(c *SIGTRANLoopbackConfig) { c.Route.OPC = c.Route.DPC },
		func(c *SIGTRANLoopbackConfig) { c.Route.DPC = 1 << 14 },
		func(c *SIGTRANLoopbackConfig) { c.Route.OPC = 1 << 14 },
		func(c *SIGTRANLoopbackConfig) { c.Route.NI = 4 },
		func(c *SIGTRANLoopbackConfig) { c.Route.Called = sigtran.Address{} },
	} {
		c := loopbackConfig()
		mutate(&c)
		if l, err := ConnectSIGTRANLoopback(t.Context(), a, b, c); l != nil || !errors.Is(err, ErrConfig) {
			t.Fatal(c, err)
		}
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err = ConnectSIGTRANLoopback(ctx, a, b, loopbackConfig()); err != context.Canceled {
		t.Fatal(err)
	}
	if _, _, err = ConnectMemory(a, b, 1); err != nil {
		t.Fatal(err)
	}
	if _, err = ConnectSIGTRANLoopback(t.Context(), a, b, loopbackConfig()); err != ErrConfig {
		t.Fatal(err)
	}
	a.Close()
	if _, err = ConnectSIGTRANLoopback(t.Context(), a, b, loopbackConfig()); err != ErrClosed {
		t.Fatal(err)
	}
}

func TestSIGTRANPayloadBudget(t *testing.T) {
	r := loopbackConfig().Route
	max, err := sigtran.MaxPayload(r.Called, r.Calling)
	if err != nil {
		t.Fatal(err)
	}
	p := transportPort{maxPayload: max, out: make(chan []byte, 1)}
	if p.Send(make([]byte, max+1)) != link.ErrOversized || len(p.out) != 0 {
		t.Fatal("enqueued oversize frame")
	}
	if err = p.Send(make([]byte, max)); err != nil {
		t.Fatal(err)
	}
}

func driverFixture() (*sigtranPair, m3ua.WireScope) {
	p := &sigtranPair{key: m3ua.ASKey{NetworkAppearance: 7, NetworkAppearanceSet: true, RoutingContext: 1, RoutingContextSet: true}}
	p.asp.path = syntheticPath
	p.asp.out = loopbackConfig().Route
	p.sgp = sigtranDriver{key: p.key, notices: &p.notices, path: syntheticPath, in: p.asp.out}
	return p, m3ua.WireScope{NetworkAppearance: 7, NetworkAppearanceSet: true, RoutingContexts: []uint32{1}, RoutingContextSet: true}
}

func TestSIGTRANDestination(t *testing.T) {
	p, scope := driverFixture()
	id := m3ua.AssociationID(p.asp.path.Association)
	availability := m3ua.SSNMAvailability{
		Scope: scope, Association: id, Epoch: p.asp.path.Epoch,
		State: m3ua.DestinationAvailable, Kind: m3ua.SSNMDestinationAvailableReport,
		Source: m3ua.SSNMPeerReport,
	}
	snapshot := func() m3ua.SSNMSnapshot {
		return m3ua.SSNMSnapshot{Partitions: []m3ua.SSNMPartitionKnowledge{{
			Partition:         m3ua.SSNMPartition{Kind: m3ua.SSNMCanonicalPartition, SignallingGateway: "sg", ApplicationServer: "map"},
			TrafficAuthorized: true, Bindings: []m3ua.SSNMBinding{{Association: id}},
			Destinations: []m3ua.SSNMDestinationKnowledge{{
				AvailabilitySet: true, Availability: availability,
				Destination: m3ua.PointCodeRange{PointCode: uint32(p.asp.out.DPC)},
			}},
		}}}
	}
	if p.available(m3ua.SSNMSnapshot{}) || !p.available(snapshot()) {
		t.Fatal("unknown or explicit availability")
	}
	duplicate := snapshot()
	duplicate.Partitions = append(duplicate.Partitions, duplicate.Partitions[0])
	if p.available(duplicate) {
		t.Fatal("ambiguous canonical partition")
	}
	for name, change := range map[string]func(*m3ua.SSNMPartitionKnowledge){
		"duplicate destination": func(k *m3ua.SSNMPartitionKnowledge) {
			k.Destinations = append(k.Destinations, k.Destinations[0])
		},
		"covering range": func(k *m3ua.SSNMPartitionKnowledge) {
			r := k.Destinations[0]
			r.Destination.Mask = 2
			k.Destinations = append(k.Destinations, r)
		},
		"multiple members": func(k *m3ua.SSNMPartitionKnowledge) {
			k.Bindings = append(k.Bindings, k.Bindings[0])
		},
		"local report": func(k *m3ua.SSNMPartitionKnowledge) { k.Destinations[0].Availability.Source = m3ua.SSNMLocalReport },
		"other AS":     func(k *m3ua.SSNMPartitionKnowledge) { k.Destinations[0].Availability.AS.RoutingContext = 42 },
		"ambiguous source": func(k *m3ua.SSNMPartitionKnowledge) {
			k.Destinations[0].AvailabilitySources = []m3ua.SSNMAvailability{availability, availability}
		},
		"gateway":  func(k *m3ua.SSNMPartitionKnowledge) { k.Partition.SignallingGateway = "other" },
		"inactive": func(k *m3ua.SSNMPartitionKnowledge) { k.TrafficAuthorized = false },
		"pending":  func(k *m3ua.SSNMPartitionKnowledge) { k.Bindings[0].Pending = true },
		"unbound":  func(k *m3ua.SSNMPartitionKnowledge) { k.Bindings = nil },
		"unknown":  func(k *m3ua.SSNMPartitionKnowledge) { k.Destinations[0].AvailabilitySet = false },
		"range":    func(k *m3ua.SSNMPartitionKnowledge) { k.Destinations[0].Destination.Mask = 1 },
		"other PC": func(k *m3ua.SSNMPartitionKnowledge) { k.Destinations[0].Destination.PointCode++ },
		"unavailable": func(k *m3ua.SSNMPartitionKnowledge) {
			k.Destinations[0].Availability.State = m3ua.DestinationUnavailable
		},
		"stale":             func(k *m3ua.SSNMPartitionKnowledge) { k.Destinations[0].Availability.Epoch++ },
		"other association": func(k *m3ua.SSNMPartitionKnowledge) { k.Destinations[0].Availability.Association++ },
		"other scope":       func(k *m3ua.SSNMPartitionKnowledge) { k.Destinations[0].Availability.Scope.RoutingContexts = nil },
	} {
		s := snapshot()
		change(&s.Partitions[0])
		if p.available(s) {
			t.Errorf("authorized %s", name)
		}
	}
}

func TestSIGTRANIngressStats(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		pair, scope := driverFixture()
		d := &pair.sgp
		n := transportNode(t)
		p, _ := attachStalled(t, n, 2)
		g := p.TransportStats().Generation
		pd := params.ProtocolDataPayload{
			OriginatingPointCode: 11, DestinationPointCode: 22, NetworkIndicator: 2,
			ServiceIndicator: params.ServiceIndSCCP, Data: []byte{9},
		}
		m := &m3ua.DataMessage{
			AS: pair.key, Scope: scope, Stream: 1, Association: m3ua.AssociationID(d.path.Association),
			Epoch: d.path.Epoch, ProtocolData: &pd,
		}
		deliver := func() {
			if frame, report := d.ingress(m); report {
				p.receiveFrame(d.path, frame)
			}
		}
		deliver() // Truncated SCCP.
		set := func(msg sigtran.Message) {
			t.Helper()
			data, err := msg.Marshal()
			if err != nil {
				t.Fatal(err)
			}
			pd.Data = data
		}
		u := sigtran.UDT{Called: d.in.Called, Calling: d.in.Calling, Payload: []byte{0x62}}
		set(sigtran.UDTS{Called: u.Called, Calling: u.Calling, Returned: u.Payload, Cause: 4})
		deliver() // Notice only. Returned data must not reach TCAP.
		set(u)
		deliver() // Verified addresses, truncated TCAP.
		u.Calling.SSN++
		set(u)
		deliver() // A wrong calling identity takes precedence over the payload.
		if pair.notices.Load() != 1 || n.Stats() != (Stats{Dropped: 3}) ||
			p.IngressStats() != (IngressStats{Generation: g, RouteMismatch: 1, MalformedFrame: 1}) ||
			p.DiscardStats() != (DiscardStats{Generation: g, MalformedFrame: 1}) {
			t.Fatal(pair.notices.Load(), n.Stats(), p.IngressStats(), p.DiscardStats())
		}
	})
}

func TestSIGTRANDataBinding(t *testing.T) {
	p, scope := driverFixture()
	d := &p.sgp
	d.inStreams = 2
	u := sigtran.UDT{Called: d.in.Called, Calling: d.in.Calling, Payload: []byte("payload")}
	b, err := u.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	pd := params.ProtocolDataPayload{
		OriginatingPointCode: 11, DestinationPointCode: 22, NetworkIndicator: 2,
		ServiceIndicator: params.ServiceIndSCCP, Data: b,
	}
	message := m3ua.DataMessage{
		AS: p.key, Scope: scope, Stream: 1, Association: m3ua.AssociationID(d.path.Association),
		Epoch: d.path.Epoch, ProtocolData: &pd,
	}
	if f, err := d.decode(&message); err != nil || f.Path != d.path || string(f.Data) != "payload" {
		t.Fatal(f, err)
	}
	for name, change := range map[string]func(*m3ua.DataMessage){
		"stale":               func(m *m3ua.DataMessage) { m.Epoch-- },
		"association":         func(m *m3ua.DataMessage) { m.Association++ },
		"AS":                  func(m *m3ua.DataMessage) { m.AS.RoutingContext++ },
		"stream":              func(m *m3ua.DataMessage) { m.Stream = 0 },
		"unnegotiated stream": func(m *m3ua.DataMessage) { m.Stream = 2 },
		"missing NA":          func(m *m3ua.DataMessage) { m.Scope.NetworkAppearanceSet = false },
		"missing RC":          func(m *m3ua.DataMessage) { m.Scope.RoutingContextSet = false },
		"multiple RC":         func(m *m3ua.DataMessage) { m.Scope.RoutingContexts = []uint32{1, 1} },
		"SI":                  func(m *m3ua.DataMessage) { m.ProtocolData.ServiceIndicator++ },
		"SLS":                 func(m *m3ua.DataMessage) { m.ProtocolData.SignallingLinkSelection = 16 },
		"priority":            func(m *m3ua.DataMessage) { m.ProtocolData.MessagePriority = 4 },
		"NI":                  func(m *m3ua.DataMessage) { m.ProtocolData.NetworkIndicator++ },
		"OPC":                 func(m *m3ua.DataMessage) { m.ProtocolData.OriginatingPointCode += 1 << 16 },
		"DPC":                 func(m *m3ua.DataMessage) { m.ProtocolData.DestinationPointCode++ },
		"malformed":           func(m *m3ua.DataMessage) { m.ProtocolData.Data = []byte{9} },
	} {
		v, copyPD := message, pd
		v.ProtocolData = &copyPD
		change(&v)
		if f, err := d.decode(&v); err == nil || f.Data != nil || f.Path != (link.Path{}) {
			t.Errorf("delivered %s", name)
		}
	}
	if err = d.Write(link.Frame{}); err != sigtran.ErrRoute {
		t.Fatal(err)
	}
}
