// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: M3UA activation, destination and epoch checks, SCCP transport and return notice isolation.
// SPDX-AI-Date: 2026-12-19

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
	return destinationAvailable(s, p.key, p.asp.path, uint32(p.asp.out.DPC))
}

func destinationAvailable(s m3ua.SSNMSnapshot, key m3ua.ASKey, path link.Path, pc uint32) bool {
	id := m3ua.AssociationID(path.Association)
	partition := m3ua.SSNMPartition{Kind: m3ua.SSNMCanonicalPartition, SignallingGateway: "sg", ApplicationServer: "map"}
	seen, found := false, false
	for _, k := range s.Partitions {
		if k.Partition != partition {
			continue
		}
		if seen || !k.TrafficAuthorized || len(k.Bindings) != 1 || k.Bindings[0] != (m3ua.SSNMBinding{Association: id}) {
			return false
		}
		seen = true
		for _, d := range k.Destinations {
			if !d.AvailabilitySet || pc>>d.Destination.Mask != d.Destination.PointCode>>d.Destination.Mask {
				continue
			}
			a := d.Availability
			if found || d.Destination.Mask != 0 || len(d.AvailabilitySources) > 1 ||
				(a.AS != (m3ua.ASKey{}) && a.AS != key) ||
				a.State != m3ua.DestinationAvailable || a.Kind != m3ua.SSNMDestinationAvailableReport ||
				a.Source != m3ua.SSNMPeerReport || a.Association != id || a.Epoch != path.Epoch || !matchesScope(key, a.Scope) {
				return false
			}
			found = true
		}
	}
	return found
}

func matchesScope(key m3ua.ASKey, s m3ua.WireScope) bool {
	return s.NetworkAppearanceSet == key.NetworkAppearanceSet && s.NetworkAppearance == key.NetworkAppearance &&
		s.RoutingContextSet && len(s.RoutingContexts) == 1 && s.RoutingContexts[0] == key.RoutingContext
}

// The pin can resolve an omitted RC to an explicit AS. Check the wire
// independently, without weakening SSNM or the strict pair driver.
func (d *sigtranDriver) matchesDataScope(s m3ua.WireScope) bool {
	if d.routes != nil && !d.routes.scopes.inbound.RoutingContext.Present() {
		na, present := d.routes.scopes.inbound.NetworkAppearance.Get()
		return present && s.NetworkAppearanceSet && s.NetworkAppearance == na &&
			!s.RoutingContextSet && len(s.RoutingContexts) == 0
	}
	return matchesScope(d.key, s)
}

func (p *sigtranPair) report(state m3ua.DestinationAvailability) error {
	return p.sgp.endpoint.ReportDestinationAvailability(destinationReport(p.key, p.sgp.in.DPC, state))
}

func destinationReport(key m3ua.ASKey, pc uint16, state m3ua.DestinationAvailability) m3ua.DestinationAvailabilityRequest {
	return m3ua.DestinationAvailabilityRequest{
		Scope: m3ua.WireScope{NetworkAppearance: key.NetworkAppearance, NetworkAppearanceSet: key.NetworkAppearanceSet,
			RoutingContexts: []uint32{key.RoutingContext}, RoutingContextSet: true},
		Destinations: []m3ua.PointCodeRange{{PointCode: uint32(pc)}}, Availability: state,
	}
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
	if d.routes != nil && !d.routes.scopes.outbound.RoutingContext.Present() {
		if d.smsc == nil {
			return ErrTransport
		}
		return d.writeFrame(f, d.smsc.write)
	}
	return d.writeFrame(f, d.assoc.WriteDataContext)
}

// Keep the complete DATA write contract at the adapter boundary. Only
// the final upstream submission depends on the socket.
func (d *sigtranDriver) writeFrame(f link.Frame, send func(context.Context, m3ua.DataRequest) (int, error)) error {
	path, out := d.path, d.out
	if d.routes != nil {
		i, ok := d.routes.ids[f.Path.Remote]
		if !ok {
			return sigtran.ErrRoute
		}
		entry := d.routes.entries[i]
		path.Remote, out = entry.cfg.ID, entry.cfg.Outbound
		if len(f.Data) > entry.outboundBudget {
			return sigtran.ErrData
		}
	}
	if f.Path != path {
		return sigtran.ErrRoute
	}
	b, err := (sigtran.UDT{Called: out.Called, Calling: out.Calling, ReturnOnError: true, Payload: f.Data}).Marshal()
	if err != nil {
		return err
	}
	if !d.usable() {
		return ErrTransport
	}
	n, err := send(d.ctx, d.request(b))
	if err != nil {
		return err
	}
	if n != len(b) {
		return ErrTransport
	}
	return nil
}

func (d *sigtranDriver) request(b []byte) m3ua.DataRequest {
	return m3ua.DataRequest{AS: d.key, ProtocolData: params.ProtocolDataPayload{
		OriginatingPointCode: uint32(d.out.OPC), DestinationPointCode: uint32(d.out.DPC),
		NetworkIndicator: pointcode.NetworkIndicator(d.out.NI), ServiceIndicator: params.ServiceIndSCCP, Data: b,
	}}
}

func (d *sigtranDriver) Read() (link.Frame, error) {
	for {
		m, err := d.assoc.ReadData(d.ctx)
		if err != nil {
			return link.Frame{}, err
		}
		if !d.usable() {
			return link.Frame{}, ErrTransport
		}
		if frame, report := d.ingress(m); report {
			return frame, nil
		}
	}
}

// Only validated UDT carries a path and payload. Return notices belong
// to the adapter. The transport worker accounts for other rejected frames.
func (d *sigtranDriver) ingress(m *m3ua.DataMessage) (link.Frame, bool) {
	f, err := d.decode(m)
	switch err {
	case nil:
		return f, true
	case sigtran.ErrNotice:
		for v := d.notices.Load(); v != ^uint64(0); v = d.notices.Load() {
			if d.notices.CompareAndSwap(v, v+1) {
				break
			}
		}
		return link.Frame{}, false
	case sigtran.ErrRoute:
		return f, true
	default:
		return link.Frame{Malformed: true}, true
	}
}

func (d *sigtranDriver) sameAssociation(id m3ua.AssociationID, epoch uint64) bool {
	return uint64(id) == d.path.Association && epoch == d.path.Epoch
}

func (d *sigtranDriver) decode(m *m3ua.DataMessage) (link.Frame, error) {
	if m == nil || m.ProtocolData == nil {
		return link.Frame{}, sigtran.ErrData
	}
	switch {
	case !d.sameAssociation(m.Association, m.Epoch):
		return link.Frame{Mismatch: link.EndpointMismatch}, sigtran.ErrRoute
	case m.Stream == 0 || (d.inStreams != 0 && m.Stream >= d.inStreams):
		return link.Frame{Mismatch: link.StreamMismatch}, sigtran.ErrRoute
	case m.AS != d.key || !d.matchesDataScope(m.Scope):
		return link.Frame{Mismatch: link.ScopeMismatch}, sigtran.ErrRoute
	}
	pd := m.ProtocolData
	r := d.in
	if pd.ServiceIndicator != params.ServiceIndSCCP || pd.OriginatingPointCode != uint32(r.OPC) ||
		pd.DestinationPointCode != uint32(r.DPC) || uint8(pd.NetworkIndicator) != r.NI ||
		pd.MessagePriority > 3 || pd.SignallingLinkSelection > 15 {
		return link.Frame{Mismatch: link.LabelMismatch}, sigtran.ErrRoute
	}
	msg, err := sigtran.ParseSCCP(pd.Data)
	if err != nil {
		return link.Frame{}, err
	}
	var parties partyPair
	var payload []byte
	notice := false
	switch v := msg.(type) {
	case sigtran.UDT:
		parties, payload = partyPair{v.Calling, v.Called}, v.Payload
	case sigtran.UDTS:
		parties, notice = partyPair{v.Calling, v.Called}, true
	default:
		return link.Frame{Mismatch: link.PartyMismatch}, sigtran.ErrRoute
	}
	path := d.path
	if d.routes != nil {
		i, ok := d.routes.inbound[parties]
		if !ok {
			return link.Frame{Mismatch: link.PartyMismatch}, sigtran.ErrRoute
		}
		path.Remote = d.routes.entries[i].cfg.ID
	} else if parties != (partyPair{r.Calling, r.Called}) {
		return link.Frame{Mismatch: link.PartyMismatch}, sigtran.ErrRoute
	}
	if notice {
		return link.Frame{}, sigtran.ErrNotice
	}
	return link.Frame{Path: path, Data: payload}, nil
}
