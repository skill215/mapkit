// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Complete and unambiguous procedure binding checks.
// SPDX-AI-Date: 2026-12-21

package codec

import "testing"

func TestProcedureBindings(t *testing.T) {
	seen := make(map[procedureBinding]Procedure)
	for p := Procedure(1); p < procedureLimit; p++ {
		b := p.binding()
		if (b.context == "") != (p == GatewayV1SRISM) || b.operation < 0 || seen[b] != 0 {
			t.Fatalf("procedure %d has missing or duplicate binding %+v (previous %d)", p, b, seen[b])
		}
		seen[b] = p
		// Exercise the envelope alone. Each operation validates its own
		// parameter schema separately in the fixed wire fixtures.
		raw, err := marshalBegin(p, "\x01", 1, []byte{0x30, 0})
		if err != nil {
			t.Fatal(p, err)
		}
		env, err := ParseEnvelope(raw)
		if err != nil {
			t.Fatal(p, err)
		}
		if got, err := env.Procedure(); p <= MWDManagementV3 && (got != p || err != nil) || p > MWDManagementV3 && (got != 0 || err != ErrDialogue) {
			t.Fatalf("strict procedure %d resolved as %d: %v", p, got, err)
		}
		if got, err := env.ProcedureWithLookups(); err != nil || got != p {
			t.Fatalf("procedure %d resolved as %d: %v", p, got, err)
		}
	}
	for _, p := range []Procedure{0, procedureLimit, 255} {
		if p.context() != "" || p.operation() != -1 {
			t.Fatalf("unknown procedure %d has a binding", p)
		}
	}
}
