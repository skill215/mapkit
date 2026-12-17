// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Bounded in-memory delivery between two addressed TCAP endpoints.
// SPDX-AI-Date: 2026-12-17

// Package memory delivers TCAP messages between two local test endpoints.
package memory

import (
	"bytes"
	"errors"

	"github.com/skill215/mapkit/internal/link"
)

var (
	ErrConfig = errors.New("invalid memory link configuration")
	ErrFull   = link.ErrFull
)

type Port struct {
	local, remote      link.Peer
	incoming, outgoing chan link.Message
}

// Pair connects two aliases for one generation. Each direction has its
// own bounded queue. The test driver controls when to consume each frame.
func Pair(a, b string, generation uint64, depth int) (*Port, *Port, error) {
	if a == "" || b == "" || a == b || generation == 0 || depth < 1 {
		return nil, nil, ErrConfig
	}
	left := link.Peer{Node: a, Generation: generation}
	right := link.Peer{Node: b, Generation: generation}
	ab, ba := make(chan link.Message, depth), make(chan link.Message, depth)
	return &Port{local: left, remote: right, incoming: ba, outgoing: ab},
		&Port{local: right, remote: left, incoming: ab, outgoing: ba}, nil
}

func (p *Port) Remote() link.Peer             { return p.remote }
func (p *Port) Incoming() <-chan link.Message { return p.incoming }

func (p *Port) Send(data []byte) error {
	select {
	case p.outgoing <- link.Message{From: p.local, Data: bytes.Clone(data)}:
		return nil
	default:
		return ErrFull
	}
}

// Release drops both queue references when the owner has stopped all
// sends and reads on this port. Remote remains valid on stale handles.
func (p *Port) Release() {
	p.incoming, p.outgoing = nil, nil
}
