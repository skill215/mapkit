// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Offline M3UA DATA, exact scope and route matching, and return notice isolation.
// SPDX-AI-Date: 2026-12-16

package sigtran

import (
	"errors"

	"github.com/gomaja/go-m3ua/messages"
	"github.com/gomaja/go-m3ua/messages/params"
	"github.com/gomaja/go-pointcode"

	"github.com/skill215/mapkit/codec"
)

var (
	ErrData   = errors.New("sigtran: invalid or unsupported M3UA DATA")
	ErrRoute  = errors.New("sigtran: unexpected scope, label or SCCP addresses")
	ErrNotice = errors.New("sigtran: SCCP return notice")
)

// Label is the MTP3 routing information in Protocol Data. This profile
// uses 14-bit point codes, two-bit NI and MP and four-bit SLS.
// The Service Indicator is always SCCP (3).
type Label struct {
	OPC, DPC    uint16
	NI, MP, SLS uint8
}

func (l Label) valid() bool {
	return l.OPC <= 0x3fff && l.DPC <= 0x3fff && l.NI <= 3 && l.MP <= 3 && l.SLS <= 15
}

// Scope preserves the difference between omitted and present zero values.
// A DATA message can specify one routing context.
type Scope struct {
	NetworkAppearance codec.Optional[uint32]
	RoutingContext    codec.Optional[uint32]
}

// Data carries one SCCP message under RFC 4666 section 3.3.1.
// Ignored marks unknown parameters omitted from this representation.
// Marshal refuses to replay such a partial value.
type Data struct {
	Label         Label
	Scope         Scope
	CorrelationID codec.Optional[uint32]
	Message       Message
	Ignored       bool
}

// Marshal encodes one M3UA DATA frame, including parameter padding.
func (d Data) Marshal() ([]byte, error) {
	if d.Ignored {
		return nil, codec.ErrIgnoredFields
	}
	if !d.Label.valid() {
		return nil, ErrData
	}
	switch m := d.Message.(type) {
	case UDT, UDTS:
	case *UDT:
		if m == nil {
			return nil, ErrSCCP
		}
	case *UDTS:
		if m == nil {
			return nil, ErrSCCP
		}
	default:
		return nil, ErrSCCP
	}
	payload, err := d.Message.Marshal()
	if err != nil {
		return nil, err
	}
	var na, rc, id *params.Param
	if v, ok := d.Scope.NetworkAppearance.Get(); ok {
		na = params.NewNetworkAppearance(v)
	}
	if v, ok := d.Scope.RoutingContext.Get(); ok {
		rc = params.NewRoutingContext(v)
	}
	if v, ok := d.CorrelationID.Get(); ok {
		id = params.NewCorrelationID(v)
	}
	l := d.Label
	pd := params.NewProtocolData(uint32(l.OPC), uint32(l.DPC), params.ServiceIndSCCP,
		pointcode.NetworkIndicator(l.NI), l.MP, l.SLS, payload)
	b, err := messages.NewData(na, rc, pd, id).MarshalBinary()
	if err != nil {
		return nil, ErrData
	}
	return b, nil
}

// ParseData decodes a single M3UA version 1 DATA carrying UDT or UDTS.
// The 4096-octet input bound includes any unknown parameters.
func ParseData(b []byte) (Data, error) {
	if len(b) > 4096 {
		return Data{}, ErrTooLarge
	}
	m, err := messages.ParseData(b)
	if err != nil || m.Version() != 1 {
		return Data{}, ErrData
	}
	pd, err := m.ProtocolData.ProtocolData()
	if err != nil || pd.ServiceIndicator != params.ServiceIndSCCP ||
		pd.OriginatingPointCode > 0x3fff || pd.DestinationPointCode > 0x3fff {
		return Data{}, ErrData
	}
	l := Label{OPC: uint16(pd.OriginatingPointCode), DPC: uint16(pd.DestinationPointCode),
		NI: uint8(pd.NetworkIndicator), MP: pd.MessagePriority, SLS: pd.SignallingLinkSelection}
	if !l.valid() {
		return Data{}, ErrData
	}
	msg, err := ParseSCCP(pd.Data)
	if err != nil {
		return Data{}, err
	}
	d := Data{Label: l, Message: msg, Ignored: len(m.Others) != 0}
	if m.NetworkAppearance != nil {
		d.Scope.NetworkAppearance = codec.Some(m.NetworkAppearance.NetworkAppearance())
	}
	if m.RoutingContext != nil {
		d.Scope.RoutingContext = codec.Some(m.RoutingContext.RoutingContext())
	}
	if m.CorrelationID != nil {
		d.CorrelationID = codec.Some(m.CorrelationID.CorrelationID())
	}
	return d, nil
}

// Route describes one direction of a provisioned path. All fields
// match exactly. MP, SLS and correlation ID can vary per message.
type Route struct {
	OPC, DPC        uint16
	NI              uint8
	Scope           Scope
	Called, Calling Address
}

// ParseUDT checks a complete DATA frame before exposing its user data.
// A UDTS yields ErrNotice. Use ParseData to inspect the return cause.
// Unknown DATA parameters require explicit review through ParseData.
func (r Route) ParseUDT(b []byte) (UDT, error) {
	d, err := ParseData(b)
	if err != nil {
		return UDT{}, err
	}
	if d.Ignored {
		return UDT{}, codec.ErrIgnoredFields
	}
	if r.OPC != d.Label.OPC || r.DPC != d.Label.DPC || r.NI != d.Label.NI || r.Scope != d.Scope {
		return UDT{}, ErrRoute
	}
	switch m := d.Message.(type) {
	case UDT:
		if r.Called != m.Called || r.Calling != m.Calling {
			return UDT{}, ErrRoute
		}
		return m, nil
	case UDTS:
		if r.Called != m.Called || r.Calling != m.Calling {
			return UDT{}, ErrRoute
		}
		return UDT{}, ErrNotice
	default:
		return UDT{}, ErrSCCP
	}
}
