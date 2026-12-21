// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Structural component inspection and bounded Begin binding diagnostics.
// SPDX-AI-Date: 2026-12-21

package codec

// ComponentForm describes the complete component portion of a parsed TCAP
// message. A single component may still fail a typed operation decoder.
type ComponentForm uint8

const (
	NoComponents ComponentForm = iota
	SingleComponent
	MultipleComponents
	PartialResult // A single ReturnResultNotLast.
)

// InspectComponents classifies the structure of one message without
// selecting a MAP operation. Ignore the returned form on parse failure.
func InspectComponents(data []byte) (ComponentForm, error) {
	e, err := ParseEnvelope(data)
	if err != nil {
		return NoComponents, err
	}
	return e.componentForm(), nil
}

func (e Envelope) componentForm() ComponentForm {
	switch len(e.components) {
	case 0:
		return NoComponents
	case 1:
		if e.components[0].ReturnResultNotLast != nil {
			return PartialResult
		}
		return SingleComponent
	default:
		return MultipleComponents
	}
}

// EnvelopeInspection contains structural information and definite Begin
// failures. False flags alone do not imply a valid MAP operation.
type EnvelopeInspection struct {
	Components           ComponentForm
	UnsupportedContext   bool
	UnsupportedOperation bool
	MissingArgument      bool // A recognized Invoke lacks its mandatory argument.
}

// Inspect examines an already parsed envelope without decoding its bytes
// again. Backward messages require the original transaction binding.
func (e Envelope) Inspect() EnvelopeInspection {
	return e.inspect(false)
}

// InspectWithLookups classifies structural failures with the same
// version selection as ProcedureWithLookups, without admitting traffic.
func (e Envelope) InspectWithLookups() EnvelopeInspection {
	return e.inspect(true)
}

func (e Envelope) inspect(lookups bool) EnvelopeInspection {
	d := EnvelopeInspection{Components: e.componentForm()}
	if e.kind == Begin {
		if _, err := e.classify(&d, lookups); err == nil {
			// All supported Begin procedures require an argument.
			d.MissingArgument = len(e.components[0].Invoke.Parameter) == 0
		}
	}
	return d
}
