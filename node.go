// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Node limits, peer API and typed synchronous and asynchronous MAP requests.
// SPDX-AI-Date: 2026-12-17

// Package mapkit provides typed GSM MAP exchanges. The current runtime
// supports SRI-SM, MT/MO ForwardSM, AlertServiceCentre,
// ReportSM-DeliveryStatus and ReadyForSM over bounded in-memory links.
// On Linux the mapkit_sctp build tag also enables an isolated SIGTRAN
// loopback pair for protocol testing.
package mapkit

import (
	"container/list"
	"context"
	"errors"
	"strings"
	"sync"
	"time"

	"github.com/skill215/mapkit/codec"
	"github.com/skill215/mapkit/internal/dialogue"
	"github.com/skill215/mapkit/internal/link"
)

var (
	ErrAborted          = dialogue.ErrAborted
	ErrAlreadyContinued = errors.New("mapkit: dialogue already accepted")
	ErrConfig           = errors.New("mapkit: invalid configuration")
	ErrClosed           = errors.New("mapkit: node or peer closed")
	ErrDecided          = errors.New("mapkit: inbound decision already committed")
	ErrUndecided        = errors.New("mapkit: handler returned without a decision")
	ErrCapacity         = dialogue.ErrCapacity
	ErrExhausted        = dialogue.ErrExhausted
	ErrMissingReply     = dialogue.ErrMissingReply
	ErrTimeout          = dialogue.ErrTimeout
	ErrTransport        = dialogue.ErrTransport
)

// Config sets node-wide limits. ID is a local endpoint label. Zero limits
// default to 64 calls per direction and five seconds per request.
type Config struct {
	ID             string
	MaxPending     int // Outbound dialogues, including those awaiting End.
	MaxInbound     int
	RequestTimeout time.Duration // Absolute budget from Begin through End.
	InboundTimeout time.Duration
}

// Node owns independent inbound and outbound work for one local endpoint.
// Construct it with NewNode and close it when all peers are done.
type Node struct {
	cfg       Config
	calls     *dialogue.Table
	mu        sync.Mutex
	peers     map[string]*Peer
	active    map[requestKey]*inbound
	accepted  map[codec.TransactionID]*inbound
	queue     list.List
	ready     chan struct{}
	closed    chan struct{}
	closeOnce sync.Once
	links     sync.WaitGroup
	dropped   uint64
}

// NewNode creates an endpoint without starting a listener or worker.
func NewNode(c Config) (*Node, error) {
	if c.MaxPending == 0 {
		c.MaxPending = 64
	}
	if c.MaxInbound == 0 {
		c.MaxInbound = 64
	}
	if c.RequestTimeout == 0 {
		c.RequestTimeout = 5 * time.Second
	}
	if c.InboundTimeout == 0 {
		c.InboundTimeout = 5 * time.Second
	}
	if strings.TrimSpace(c.ID) == "" || c.MaxPending < 1 || c.MaxPending > 65536 ||
		c.MaxInbound < 1 || c.MaxInbound > 65536 || c.RequestTimeout < 0 || c.InboundTimeout < 0 {
		return nil, ErrConfig
	}
	calls, err := dialogue.New(c.MaxPending)
	if err != nil {
		return nil, ErrConfig
	}
	return &Node{
		cfg: c, calls: calls, peers: make(map[string]*Peer),
		active: make(map[requestKey]*inbound), accepted: make(map[codec.TransactionID]*inbound),
		ready: make(chan struct{}, 1), closed: make(chan struct{}),
	}, nil
}

// Stats counts local resource use and discarded messages. Dropped includes
// invalid input, duplicate active Begins and inbound capacity refusals.
type Stats struct {
	Pending   int // Outbound invokes awaiting a result or error.
	Dialogues int // Outbound transactions, including those awaiting only End.
	Inbound   int
	Dropped   uint64
	Unmatched uint64
}

// Stats returns a snapshot across all peers.
func (n *Node) Stats() Stats {
	n.mu.Lock()
	defer n.mu.Unlock()
	calls := n.calls.Stats()
	return Stats{
		Pending: calls.Pending, Dialogues: calls.Dialogues, Inbound: len(n.active),
		Dropped: n.dropped, Unmatched: calls.Unmatched,
	}
}

// Close stops admission, disconnects all peers and joins the link workers.
// Application-owned Serve and Receive loops must be joined by their caller.
func (n *Node) Close() {
	n.closeOnce.Do(func() {
		n.mu.Lock()
		close(n.closed)
		peers := make([]*Peer, 0, len(n.peers))
		for _, p := range n.peers {
			peers = append(peers, p)
		}
		n.mu.Unlock()
		for _, p := range peers {
			p.Close()
		}
		n.links.Wait()
	})
}

func (n *Node) stopped() bool {
	select {
	case <-n.closed:
		return true
	default:
		return false
	}
}

// Peer represents one fixed remote endpoint on one link generation.
type Peer struct {
	capabilities PeerCapabilities
	node         *Node
	port         link.Sender
	conn         *connection
	transport    TransportStats // Protected by node.mu.
}

// ID identifies the adjacent peer on this link.
func (p *Peer) ID() string { return p.port.Remote().Node }

// SubmitSRISM starts a single invoke. The context bounds the invoke.
// After completion, the node owns any remaining wait for TC-End.
// A nil error guarantees exactly one buffered outcome followed by closure.
// Cancellation cannot recall a Begin that has already been sent.
func (p *Peer) SubmitSRISM(ctx context.Context, req SRISMRequest) (<-chan SRISMOutcome, error) {
	call, err := p.StartSRISM(ctx, req)
	if err != nil {
		return nil, err
	}
	return call.Done(), nil
}

// SRISMCall exposes optional explicit abort control without giving an
// application access to mutable transaction state.
type SRISMCall = Call[SRISMReply]

// Call owns one typed completion and the right to abort a live invoke.
type Call[R any] struct {
	peer     *Peer
	id       codec.TransactionID
	done     <-chan codec.Outcome[R]
	accepted <-chan struct{}
}

// Done returns the same one-shot outcome stream as the corresponding Submit method.
func (c *Call[R]) Done() <-chan codec.Outcome[R] { return c.done }

// Accepted closes on the first valid backward Continue. Always select
// on Done as well. A direct End or failure can bypass Continue.
func (c *Call[R]) Accepted() <-chan struct{} { return c.accepted }

// Abort explicitly terminates an outstanding invoke with ErrAborted.
// Before Continue this is local. After Continue it sends a user Abort
// to the bound peer TID. Canceling the original context stays local.
func (c *Call[R]) Abort(ctx context.Context, reason UserAbort) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	p := c.peer
	n := p.node
	n.mu.Lock()
	defer n.mu.Unlock()
	if n.stopped() || n.peers[p.ID()] != p {
		return ErrClosed
	}
	err := n.calls.AbortInvoke(ctx, p.sender(), c.id, reason)
	if err == dialogue.ErrUnmatched {
		return ErrDecided
	}
	return err
}

// StartSRISM starts a call with explicit abort control. The invocation
// context and completion semantics are the same as SubmitSRISM.
func (p *Peer) StartSRISM(ctx context.Context, req SRISMRequest) (*SRISMCall, error) {
	return startCall(p, func(n *Node) (dialogue.Call, error) {
		return n.calls.Start(ctx, p.port.Remote(), req, n.cfg.RequestTimeout)
	})
}

func startCall[R any](p *Peer, start func(*Node) (dialogue.CallOf[R], error)) (*Call[R], error) {
	n := p.node
	n.mu.Lock()
	defer n.mu.Unlock()
	if n.stopped() || n.peers[p.ID()] != p {
		return nil, ErrClosed
	}
	call, err := start(n)
	if err != nil {
		return nil, err
	}
	if err = p.sender().Send(call.Begin); err != nil {
		n.calls.SendFailed(p.port.Remote(), call.OTID)
	}
	return &Call[R]{peer: p, id: call.OTID, done: call.Done, accepted: call.Accepted}, nil
}

// SendRoutingInfoForSM waits for the outcome. A MAP error is a typed reply.
// TCAP failures and local admission, cancellation, timeout or transport
// failures return errors.
func (p *Peer) SendRoutingInfoForSM(ctx context.Context, req SRISMRequest) (SRISMReply, error) {
	done, err := p.SubmitSRISM(ctx, req)
	if err != nil {
		return nil, err
	}
	out := <-done
	return out.Reply, out.Err
}

// The runtime and standalone codec share the same protocol values.
type (
	SRISMRequest      = codec.SRISMRequest
	SRISMReply        = codec.SRISMReply
	SRISMResult       = codec.SRISMResult
	SRISMError        = codec.SRISMError
	UnknownSubscriber = codec.UnknownSubscriber
)

// SRISMOutcome has fields Reply (SRISMReply) and Err (error). A MAP error
// appears in Reply with a nil Err. Each admitted call publishes one outcome.
type SRISMOutcome = codec.Outcome[SRISMReply]
