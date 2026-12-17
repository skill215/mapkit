// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: TCAP envelope classification and backward message framing.
// SPDX-AI-Date: 2026-12-16

package codec

import "github.com/gomaja/go-asn1-tcap"

const maxMessageBytes = 4096 // Local frame budget, independent of SCCP limits.

// TransactionID is a comparable, immutable string of 1–4 raw octets.
// Leading zeroes are significant. It is never a decimal or hex string.
type TransactionID string

// MessageKind identifies the supported TCAP transaction messages.
type MessageKind uint8

const (
	Begin MessageKind = iota + 1
	Continue
	End
	Abort
)

// Envelope owns one structurally decoded TCAP message. The operation
// decoder checks the application context, component and MAP parameter.
type Envelope struct {
	kind       MessageKind
	otid, dtid TransactionID
	dialogue   *tcap.Dialogue
	components []tcap.Component
	cause      *tcap.PAbortCause
}

// Kind returns the transaction message type.
func (e Envelope) Kind() MessageKind { return e.kind }

// OTID returns the sender's ID, absent on End and Abort.
func (e Envelope) OTID() TransactionID { return e.otid }

// DTID returns the receiver's ID, absent on Begin.
func (e Envelope) DTID() TransactionID { return e.dtid }

// IsEmptyEnd reports a bare TC-End without dialogue or component portions.
func (e Envelope) IsEmptyEnd() bool {
	return e.kind == End && e.dialogue == nil && len(e.components) == 0
}

// ParseEnvelope validates one complete Begin, Continue, End or Abort without
// borrowing data. It does not establish a dialogue or accept a MAP operation.
func ParseEnvelope(data []byte) (Envelope, error) {
	if len(data) > maxMessageBytes {
		return Envelope{}, ErrTCAP
	}
	m, err := tcap.Parse(data)
	if err != nil {
		return Envelope{}, ErrTCAP
	}
	switch v := m.(type) {
	case *tcap.Begin:
		return Envelope{Begin, TransactionID(v.OTID), "", v.Dialogue, v.Components, nil}, nil
	case *tcap.Continue:
		return Envelope{Continue, TransactionID(v.OTID), TransactionID(v.DTID), v.Dialogue, v.Components, nil}, nil
	case *tcap.End:
		return Envelope{End, "", TransactionID(v.DTID), v.Dialogue, v.Components, nil}, nil
	case *tcap.Abort:
		return Envelope{kind: Abort, dtid: TransactionID(v.DTID), dialogue: v.Dialogue, cause: v.PAbortCause}, nil
	default:
		return Envelope{}, ErrTCAP
	}
}

func marshalTCAP(m tcap.Message) ([]byte, error) {
	wire, err := m.Marshal()
	if err != nil || len(wire) > maxMessageBytes {
		return nil, ErrTCAP
	}
	return wire, nil
}
