// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Executable application contract for MAP and TCAP outcome classification.
// SPDX-AI-Date: 2026-12-16

package main

import (
	"strings"
	"testing"
)

func TestFailureScript(t *testing.T) {
	var b strings.Builder
	if err := run(&b); err != nil {
		t.Fatal(err)
	}
	if b.String() != "user_abort\nprovider_abort\ndialogue_refusal\ncomponent_reject\nmap_error\n" {
		t.Fatalf("unexpected script output %q", b.String())
	}
}
