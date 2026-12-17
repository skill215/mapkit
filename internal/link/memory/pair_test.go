// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: In-memory routing, ownership and bounded queue tests.
// SPDX-AI-Date: 2026-12-16

package memory_test

import (
	"testing"

	"github.com/skill215/mapkit/internal/link"
	"github.com/skill215/mapkit/internal/link/memory"
)

func TestPair(t *testing.T) {
	if _, _, err := memory.Pair("a", "a", 1, 1); err != memory.ErrConfig {
		t.Fatalf("invalid pair: %v", err)
	}
	a, b, err := memory.Pair("a", "b", 3, 1)
	if err != nil {
		t.Fatal(err)
	}
	payload := []byte{1}
	if err := a.Send(payload); err != nil {
		t.Fatal(err)
	}
	payload[0] = 2
	if err := a.Send(payload); err != memory.ErrFull {
		t.Fatalf("full queue: %v", err)
	}
	if err := b.Send(payload); err != nil {
		t.Fatal(err)
	}
	for p, want := range map[*memory.Port]link.Peer{a: {Node: "b", Generation: 3}, b: {Node: "a", Generation: 3}} {
		select {
		case msg := <-p.Incoming():
			if msg.From != want || p.Remote() != want {
				t.Fatalf("peer = %+v", msg.From)
			}
			if p == a && msg.Data[0] != 2 || p == b && msg.Data[0] != 1 {
				t.Fatalf("payload changed: %x", msg.Data)
			}
		default:
			t.Fatal("missing message")
		}
	}
	a.Release()
	b.Release()
	if a.Incoming() != nil || b.Incoming() != nil || a.Send(payload) != memory.ErrFull || a.Remote().Node != "b" {
		t.Fatal("retired port retained a queue or lost its identity")
	}
}
