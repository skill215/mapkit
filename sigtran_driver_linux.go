// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: M3UA activation, destination and epoch checks, SCCP transport and return notice isolation.
// SPDX-AI-Date: 2026-12-17

//go:build linux && mapkit_sctp

package mapkit

import (
	"context"
	"fmt"
	"time"

	m3ua "github.com/gomaja/go-m3ua"
	"github.com/gomaja/go-m3ua/messages/params"
	"github.com/gomaja/go-pointcode"

	"github.com/skill215/mapkit/internal/link"
	"github.com/skill215/mapkit/sigtran"
)

func (p *sigtranPair) status() SIGTRANStatus {
	s := SIGTRANStatus{Notices: p.notices.Load()}
	if p.ctx.Err() != nil {
		return s
	}
	a, ae := p.asp.assoc.AssociationStatus()
	b, be := p.sgp.assoc.AssociationStatus()
	s.SCTPEstablished = ae == nil && be == nil && a.State == "ESTABLISHED" && b.State == "ESTABLISHED"
	s.ASActive = p.active()
	s.DestinationAvailable = p.available(p.asp.endpoint.SSNMKnowledge())
	return s
}

func (p *sigtranPair) active() bool {
	return p.asp.assoc.Epoch() == p.asp.path.Epoch && p.sgp.assoc.Epoch() == p.sgp.path.Epoch &&
		p.asp.assoc.State() == m3ua.StateASPActive && p.sgp.assoc.State() == m3ua.StateASPActive &&
		p.sgp.assoc.ApplicationServerStateForAS(p.key) == m3ua.ASActive
}

func (p *sigtranPair) usable() bool {
	return p.ctx.Err() == nil && p.active() && p.available(p.asp.endpoint.SSNMKnowledge())
}

// Require an explicit, current DAVA for the exact point code. An empty
// upstream destination store would otherwise imply available by default.
func (p *sigtranPair) available(s m3ua.SSNMSnapshot) bool {
	id := m3ua.AssociationID(p.asp.path.Association)
	partition := m3ua.SSNMPartition{Kind: m3ua.SSNMCanonicalPartition, SignallingGateway: "sg", ApplicationServer: "map"}
	for _, k := range s.Partitions {
		if k.Partition != partition || !k.TrafficAuthorized || len(k.Bindings) != 1 || k.Bindings[0] != (m3ua.SSNMBinding{Association: id}) {
			continue
		}
		for _, d := range k.Destinations {
			if d.Destination != (m3ua.PointCodeRange{PointCode: uint32(p.asp.out.DPC)}) {
				continue
			}
			a := d.Availability
			return d.AvailabilitySet && a.State == m3ua.DestinationAvailable && a.Kind == m3ua.SSNMDestinationAvailableReport &&
				a.Source == m3ua.SSNMPeerReport && a.Association == id && a.Epoch == p.asp.path.Epoch && p.matchesScope(a.Scope)
		}
	}
	return false
}

func (p *sigtranPair) matchesScope(s m3ua.WireScope) bool {
	return s.NetworkAppearanceSet == p.key.NetworkAppearanceSet && s.NetworkAppearance == p.key.NetworkAppearance &&
		s.RoutingContextSet && len(s.RoutingContexts) == 1 && s.RoutingContexts[0] == p.key.RoutingContext
}

func (p *sigtranPair) report(state m3ua.DestinationAvailability) error {
	return p.sgp.endpoint.ReportDestinationAvailability(m3ua.DestinationAvailabilityRequest{
		Scope: m3ua.WireScope{NetworkAppearance: p.key.NetworkAppearance, NetworkAppearanceSet: p.key.NetworkAppearanceSet,
			RoutingContexts: []uint32{p.key.RoutingContext}, RoutingContextSet: true},
		Destinations: []m3ua.PointCodeRange{{PointCode: uint32(p.asp.out.DPC)}}, Availability: state,
	})
}

func (p *sigtranPair) activate() error {
	ctx, cancel := context.WithTimeout(p.ctx, 5*time.Second)
	defer cancel()
	ticker := time.NewTicker(5 * time.Millisecond)
	defer ticker.Stop()
	reported := false
	for {
		s := p.status()
		if s.SCTPEstablished && s.ASActive {
			if !reported {
				if err := p.report(m3ua.DestinationAvailable); err != nil {
					return fmt.Errorf("DAVA: %w", err)
				}
				reported = true
			} else if s.DestinationAvailable {
				return nil
			}
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("readiness (SCTP=%t, AS=%t, DAVA=%t): %w", s.SCTPEstablished, s.ASActive, s.DestinationAvailable, ctx.Err())
		case <-p.asp.assoc.Done():
			return p.asp.assoc.Err()
		case <-p.sgp.assoc.Done():
			return p.sgp.assoc.Err()
		case <-ticker.C:
		}
	}
}

func (d *sigtranDriver) Write(f link.Frame) error {
	if f.Path != d.path {
		return sigtran.ErrRoute
	}
	b, err := (sigtran.UDT{Called: d.out.Called, Calling: d.out.Calling, ReturnOnError: true, Payload: f.Data}).Marshal()
	if err != nil {
		return err
	}
	if !d.pair.usable() {
		return ErrTransport
	}
	n, err := d.assoc.WriteDataContext(d.pair.ctx, d.request(b))
	if err != nil {
		return err
	}
	if n != len(b) {
		return ErrTransport
	}
	return nil
}

func (d *sigtranDriver) request(b []byte) m3ua.DataRequest {
	return m3ua.DataRequest{AS: d.pair.key, ProtocolData: params.ProtocolDataPayload{
		OriginatingPointCode: uint32(d.out.OPC), DestinationPointCode: uint32(d.out.DPC),
		NetworkIndicator: pointcode.NetworkIndicator(d.out.NI), ServiceIndicator: params.ServiceIndSCCP, Data: b,
	}}
}

func (d *sigtranDriver) Read() (link.Frame, error) {
	for {
		m, err := d.assoc.ReadData(d.pair.ctx)
		if err != nil {
			return link.Frame{}, err
		}
		if !d.pair.usable() {
			return link.Frame{}, ErrTransport
		}
		f, err := d.decode(m)
		if err == sigtran.ErrNotice {
			d.pair.notices.Add(1)
			continue
		}
		// An invalid message produces an empty path. The transport worker
		// counts it as dropped without disturbing other dialogues.
		if err != nil {
			return link.Frame{}, nil
		}
		return f, nil
	}
}

func (d *sigtranDriver) decode(m *m3ua.DataMessage) (link.Frame, error) {
	if m == nil || m.ProtocolData == nil || m.Stream == 0 || m.AS != d.pair.key || !d.pair.matchesScope(m.Scope) ||
		uint64(m.Association) != d.path.Association || m.Epoch != d.path.Epoch {
		return link.Frame{}, sigtran.ErrRoute
	}
	pd := m.ProtocolData
	r := d.in
	if pd.ServiceIndicator != params.ServiceIndSCCP || pd.OriginatingPointCode != uint32(r.OPC) ||
		pd.DestinationPointCode != uint32(r.DPC) || uint8(pd.NetworkIndicator) != r.NI ||
		pd.MessagePriority > 3 || pd.SignallingLinkSelection > 15 {
		return link.Frame{}, sigtran.ErrRoute
	}
	msg, err := sigtran.ParseSCCP(pd.Data)
	if err != nil {
		return link.Frame{}, err
	}
	switch v := msg.(type) {
	case sigtran.UDT:
		if v.Called == r.Called && v.Calling == r.Calling {
			return link.Frame{Path: d.path, Data: v.Payload}, nil
		}
	case sigtran.UDTS:
		if v.Called == r.Called && v.Calling == r.Calling {
			return link.Frame{}, sigtran.ErrNotice
		}
	}
	return link.Frame{}, sigtran.ErrRoute
}
