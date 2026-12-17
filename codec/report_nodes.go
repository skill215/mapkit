// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Owned Release 19 serving node address lists and generated CHOICE conversion.
// SPDX-AI-Date: 2026-12-16

package codec

import wire "github.com/gomaja/go-asn1/telecom/ss7/gsm_map"

// SMServingNodeAddress selects exactly one serving node identifier.
type SMServingNodeAddress struct {
	Number   Optional[Address]
	Diameter Optional[DiameterAddress]
}

// SMServingNodeList stores at most five addresses. The zero value means
// absent. Use NewSMServingNodeList to supply a nonempty ordered list.
type SMServingNodeList struct {
	entries [5]SMServingNodeAddress
	count   uint8
}

// NewSMServingNodeList validates and copies a Release 19 list.
func NewSMServingNodeList(nodes ...SMServingNodeAddress) (SMServingNodeList, error) {
	var l SMServingNodeList
	if len(nodes) == 0 || len(nodes) > len(l.entries) {
		return l, ErrParameter
	}
	for _, v := range nodes {
		n, number := v.Number.Get()
		d, diameter := v.Diameter.Get()
		if number == diameter || number && (!decimal(n.Digits, 1) || n.Type.Plan() != 1) ||
			diameter && (!validIdentity(d.Name) || !validIdentity(d.Realm)) {
			return l, ErrParameter
		}
	}
	l.count = uint8(copy(l.entries[:], nodes))
	return l, nil
}

// Present reports whether the list was supplied.
func (l SMServingNodeList) Present() bool { return l.count != 0 }

// Addresses returns a caller-owned copy in wire order.
func (l SMServingNodeList) Addresses() []SMServingNodeAddress {
	return append([]SMServingNodeAddress(nil), l.entries[:l.count]...)
}

func (l *SMServingNodeList) encode() *wire.SMServingNodeAddressList {
	if !l.Present() {
		return nil
	}
	w := &wire.SMServingNodeAddressList{Values: make([]wire.SMServingNodeAddress, l.count)}
	for i, v := range l.entries[:l.count] {
		if a, ok := v.Number.Get(); ok {
			w.Values[i] = wire.NewSMServingNodeAddressNetworkNodeNumber(encodeAddress(a.Digits, a.Type))
		} else {
			d, _ := v.Diameter.Get()
			w.Values[i] = wire.NewSMServingNodeAddressDiameterAddress(wire.NetworkNodeDiameterAddress{DiameterName: []byte(d.Name), DiameterRealm: []byte(d.Realm)})
		}
	}
	return w
}

func decodeServingNodes(w *wire.SMServingNodeAddressList) (SMServingNodeList, error) {
	if w == nil {
		return SMServingNodeList{}, nil
	}
	var entries [5]SMServingNodeAddress
	if len(w.Values) > len(entries) {
		return SMServingNodeList{}, ErrParameter
	}
	for i, v := range w.Values {
		if v.NetworkNodeNumber != nil {
			entries[i].Number = Some(parseAddress(*v.NetworkNodeNumber))
		}
		if d := v.DiameterAddress; d != nil {
			entries[i].Diameter = Some(DiameterAddress{Name: string(d.DiameterName), Realm: string(d.DiameterRealm)})
		}
	}
	return NewSMServingNodeList(entries[:len(w.Values)]...)
}
