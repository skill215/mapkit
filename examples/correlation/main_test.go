// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Reverse response ordering, cancellation and receiver cleanup.
// SPDX-AI-Date: 2026-12-17

package main

import (
	"bytes"
	"context"
	"testing"
	"testing/synctest"
)

func TestCorrelation(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var out bytes.Buffer
		if err := run(t.Context(), &out); err != nil || out.String() != "3 served by 99900003\n2 canceled\n1 served by 99900001\n" {
			t.Fatal(out.String(), err)
		}
		ctx, cancel := context.WithCancel(t.Context())
		cancel()
		out.Reset()
		if err := run(ctx, &out); err != context.Canceled || out.Len() != 0 {
			t.Fatal(out.String(), err)
		}
	})
}
