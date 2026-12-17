// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Active duplicate Begin, invalid ingress and exact deadline checks.
// SPDX-AI-Date: 2026-12-16

package mapkit

import (
	"testing"
	"testing/synctest"
	"time"

	"github.com/skill215/mapkit/codec"
	"github.com/skill215/mapkit/internal/link"
)

func TestDuplicateAndInvalidIngress(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		a, err := NewNode(Config{ID: "a"})
		if err != nil {
			t.Fatal(err)
		}
		defer a.Close()
		b, err := NewNode(Config{ID: "b"})
		if err != nil {
			t.Fatal(err)
		}
		defer b.Close()
		p, _, err := ConnectMemory(a, b, 1)
		if err != nil {
			t.Fatal(err)
		}
		data, err := (codec.SRISMBegin{OTID: "\x00\x01", InvokeID: -1, Request: SRISMRequest{MSISDN: "99900001", ServiceCentreAddress: "99900002"}}).Marshal()
		if err != nil {
			t.Fatal(err)
		}
		msg := link.Message{From: p.port.Remote(), Data: data}
		p.deliver(msg)
		p.deliver(msg)
		p.deliver(link.Message{From: link.Peer{Node: "other", Generation: 1}, Data: data})
		for _, bad := range [][]byte{nil, {0x62}, {0x64}, {0x65}} {
			p.deliver(link.Message{From: msg.From, Data: bad})
		}
		if got := a.Stats(); got.Inbound != 1 || got.Dropped != 6 {
			t.Fatalf("counts %+v", got)
		}
		in, err := a.Receive(t.Context())
		if err != nil || in.Info().InvokeID != -1 {
			t.Fatal("missing original")
		}
		// Hold the lock through the exact deadline so the timer cannot win.
		a.mu.Lock()
		time.Sleep(5 * time.Second)
		err = in.state().availableLocked()
		a.mu.Unlock()
		if err != ErrTimeout || a.Stats().Inbound != 0 {
			t.Fatal("late decision accepted")
		}
	})
}
