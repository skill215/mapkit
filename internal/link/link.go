// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Peer identity and addressed TCAP payload ownership.
// SPDX-AI-Date: 2026-12-18

// Package link defines the identity of a peer on a local endpoint.
package link

import "errors"

// Local refusals happen before handoff to a writer.
var (
	ErrFull      = errors.New("link queue full")
	ErrOversized = errors.New("payload exceeds link budget")
)

// Peer binds a configured remote node alias to one link generation.
// A reconnect must use a new generation.
type Peer struct {
	Node       string
	Generation uint64
}

// Message is an inbound TCAP message. The receiver owns Data.
type Message struct {
	From Peer
	Data []byte
}

// Sender is bound to a single remote peer and generation. Send runs under
// protocol locks. It must enqueue an owned copy without waiting for space
// or I/O. Remote stays immutable and usable after retirement.
type Sender interface {
	Remote() Peer
	Send(data []byte) error
}

// Path identifies a provisioned peer and route on a single transport
// association. The adapter derives these labels from validated transport
// metadata. Association and Epoch are exact values, including zero.
// Neither replaces the node's independently allocated peer generation.
type Path struct {
	Remote      string
	Route       string
	Association uint64
	Epoch       uint64
}

// Mismatch identifies the first routing check that failed before TCAP.
type Mismatch uint8

const (
	EndpointMismatch Mismatch = iota + 1
	StreamMismatch
	ScopeMismatch
	LabelMismatch
	PartyMismatch
)

// Frame carries one TCAP payload and its observed or required path.
type Frame struct {
	Path Path
	Data []byte
	// Malformed marks a rejected lower-layer message. It carries no
	// trusted path or payload and does not terminate the transport.
	Malformed bool
	Mismatch  Mismatch
}

// Transport owns one full-duplex TCAP path for a fixed route and epoch.
// Read returns an owned frame after validating the source and route. An
// epoch change requires a new transport. Write submits one entire frame.
// Either method may block. Any error terminates the generation.
//
// One reader and one writer run concurrently. Close is called once and
// must unblock both, including operations racing shutdown. A transport
// must never wait for a mapkit worker to exit or call back into a Node.
type Transport interface {
	Read() (Frame, error)
	Write(Frame) error
	Close() error
}
