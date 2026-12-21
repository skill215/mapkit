// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Gateway and relay extension handling and bounded SRI-SM diagnostics.
// SPDX-AI-Date: 2026-12-21

package codec

import (
	"errors"

	wire "github.com/gomaja/go-asn1/telecom/ss7/gsm_map"
	"github.com/gomaja/go-asn1/telecom/ss7/gsm_map/runtime/ber"
	"github.com/gomaja/go-asn1/telecom/ss7/gsm_map/runtime/tag"
)

// Extensions preserves empty container presence. Ignored means the
// decoder discarded unsupported additions or reserved values here.
type Extensions struct {
	Container bool
	PCS       bool
	Ignored   bool
}

// ErrIgnoredFields prevents implicit retransmission of a partial value.
var ErrIgnoredFields = errors.New("cannot encode MAP value with ignored fields")

func (x Extensions) encode() (*wire.ExtensionContainer, error) {
	if x.Ignored {
		return nil, ErrIgnoredFields
	}
	if !x.Container {
		if x.PCS {
			return nil, ErrParameter
		}
		return nil, nil
	}
	c := &wire.ExtensionContainer{}
	if x.PCS {
		c.PcsExtensions = &wire.PCSExtensions{}
	}
	return c, nil
}

// Diagnostic describes one discarded field. Tag class and number refer
// to unknown TLVs only. No octets, identifiers or enum values are stored.
type Diagnostic struct {
	Scope, Field     string
	Class, Tag, Size int
}

// Diagnostics lists the first eight omissions from a valid frame.
// Count includes any further omissions.
type Diagnostics struct {
	Kind    MessageKind
	Count   int
	Entries [8]Diagnostic
}

func (d *Diagnostics) add(v Diagnostic) {
	if d == nil {
		return
	}
	if d.Count < len(d.Entries) {
		d.Entries[d.Count] = v
	}
	d.Count++
}

// InspectSRISM runs the same strict frame decoder with diagnostics
// enabled. It does not perform transaction or request-dependent checks.
func InspectSRISM(data []byte) (Diagnostics, error) {
	return InspectSRISMWithProfile(data, SRISMLegacy)
}

// InspectSRISMWithProfile applies the selected reply set during inspection.
func InspectSRISMWithProfile(data []byte, p SRISMProfile) (Diagnostics, error) {
	if !p.Valid() {
		return Diagnostics{}, ErrParameter
	}
	e, err := ParseEnvelope(data)
	if err != nil {
		return Diagnostics{}, err
	}
	d := Diagnostics{Kind: e.kind}
	switch e.kind {
	case Begin:
		_, err = e.srismBegin(&d)
	case Continue, End:
		_, err = e.srismResponse(p, &d)
	case Abort:
		_, err = e.abortCause(&d, false)
	}
	if err != nil {
		return Diagnostics{}, err
	}
	return d, nil
}

// The generated decoder checks trailing optional tags on the first
// unknown addition. Check every addition against the entire schema to
// catch repeats hidden after another extension, including root fields.
func knownTag(scope string, t tag.Tag) bool {
	n := t.Number
	switch t.Class {
	case tag.ClassContextSpecific:
		switch scope {
		case "reportArgument":
			return n <= 18
		case "reportResult":
			return n == 0
		case "alertArgument":
			return n <= 7
		case "mtArgument":
			return n <= 5
		case "moArgument":
			return n <= 2 || n == 4 || n == 5
		case "absentSM":
			return n <= 3
		case "systemFailure", "facility", "readyArgument":
			return n <= 1
		case "unexpectedData":
			return n == 0
		case "argument":
			return n <= 2 || n >= 6 && n <= 16
		case "result":
			return n == 0 || n == 4 || n == 5
		case "location":
			return n == 1 || n >= 5 && n <= 17
		case "container":
			return n <= 1
		case "userAbort":
			return n <= 3
		}
	case tag.ClassUniversal:
		switch scope {
		case "reportArgument":
			return n == tag.TagOctetString || n == tag.TagEnumerated
		case "readyArgument":
			return n == tag.TagEnumerated || n == tag.TagNull || n == tag.TagSequence || n == tag.TagOctetString
		case "reportResult":
			return n == tag.TagOctetString || n == tag.TagSequence
		case "mtArgument":
			return n == tag.TagOctetString || n == tag.TagSequence || n == tag.TagNull || n == tag.TagInteger
		case "moArgument", "forwardResult", "alertArgument":
			return n == tag.TagOctetString || n == tag.TagSequence
		case "absentSM":
			return n == tag.TagInteger || n == tag.TagSequence
		case "deliveryFailure":
			return n == tag.TagEnumerated || n == tag.TagOctetString || n == tag.TagSequence
		case "systemFailure":
			return n == tag.TagEnumerated || n == tag.TagSequence
		case "mtBusy":
			return n == tag.TagNull || n == tag.TagSequence
		case "facility", "unexpectedData", "forwardError", "smError", "readyResult":
			return n == tag.TagSequence
		case "result":
			return n == tag.TagOctetString
		case "location":
			return n == tag.TagOctetString || n == tag.TagSequence
		case "guidance":
			return n == tag.TagInteger || n == tag.TagSequence
		case "unknownSubscriber", "providerAbort":
			return n == tag.TagEnumerated || n == tag.TagSequence
		case "refusal":
			return n == tag.TagEnumerated || n == tag.TagSequence || n == tag.TagObjectID
		case "userAbort":
			return n == tag.TagSequence
		}
	}
	return false
}

func (d *Diagnostics) additions(scope, field string, raw [][]byte) bool {
	for _, b := range raw {
		t, err := ber.PeekTag(b)
		if err != nil || t.Class == tag.ClassPrivate || knownTag(field, t) || ber.ValidateBERElement(b) != nil {
			return false
		}
		d.add(Diagnostic{Scope: scope, Field: field, Class: int(t.Class), Tag: t.Number, Size: len(b)})
	}
	return true
}

// Private extensions are open values confined to the typed list. Skip
// their contents after structural validation, including nested BER.
func (d *Diagnostics) extensions(scope string, c *wire.ExtensionContainer, raw [][]byte) (Extensions, error) {
	x := Extensions{Container: c != nil, Ignored: len(raw) > 0}
	if c != nil {
		if l := c.PrivateExtensionList; l != nil {
			if len(l.Values) < 1 || len(l.Values) > 10 {
				return Extensions{}, ErrParameter
			}
			for _, v := range l.Values {
				if v.ExtType != nil && ber.ValidateBERElement(v.ExtType.Bytes) != nil {
					return Extensions{}, ErrParameter
				}
				d.add(Diagnostic{Scope: scope, Field: "privateExtension"})
				x.Ignored = true
			}
		}
		if p := c.PcsExtensions; p != nil {
			x.PCS = true
			if !d.additions(scope, "pcs", p.ExtData_) {
				return Extensions{}, ErrParameter
			}
			x.Ignored = x.Ignored || len(p.ExtData_) > 0
		}
		if !d.additions(scope, "container", c.ExtData_) {
			return Extensions{}, ErrParameter
		}
		x.Ignored = x.Ignored || len(c.ExtData_) > 0
	}
	if !d.additions(scope, scope, raw) {
		return Extensions{}, ErrParameter
	}
	return x, nil
}

func smallValue[T ~uint8](d *Diagnostics, scope, field string, v int64, max T, x *Extensions) Optional[T] {
	if v < 0 || v > int64(max) {
		x.Ignored = true
		d.add(Diagnostic{Scope: scope, Field: field})
		return Optional[T]{}
	}
	return Some(T(v))
}
