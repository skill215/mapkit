// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Isolated IPSP DATA pressure, writer cancellation, deadline ownership and transport loss.
// SPDX-AI-Date: 2026-12-19

//go:build linux && mapkit_sctp

package mapkit

import (
	"context"
	"errors"
	"net"
	"os"
	"syscall"
	"testing"
	"time"

	m3ua "github.com/gomaja/go-m3ua"
	"github.com/gomaja/go-m3ua/messages"

	"github.com/skill215/mapkit/sigtran"
)

type signalResult struct {
	n   int
	err error
}

func pendingWrite(t *testing.T, write func() (int, error)) <-chan signalResult {
	t.Helper()
	started := make(chan struct{})
	ch := make(chan signalResult, 1)
	go func() {
		close(started)
		n, err := write()
		ch <- signalResult{n, err}
	}()
	<-started
	select {
	case r := <-ch:
		t.Fatal("expected blocked write", r.n, r.err)
	case <-time.After(40 * time.Millisecond):
	}
	return ch
}

func joinWrite(t *testing.T, ch <-chan signalResult) signalResult {
	t.Helper()
	select {
	case r := <-ch:
		return r
	case <-time.After(2 * time.Second):
		t.Fatal("writer did not exit before the safety deadline")
		return signalResult{}
	}
}

func (p scopeProbe) deadline(d time.Time) {
	p.t.Helper()
	if err := p.a.SetWriteDeadline(d); err != nil {
		p.t.Fatal(err)
	}
}

// Keep the AS explicit even when the entire DATA exchange omits RC.
func (p scopeProbe) omitted(marker byte) *messages.Data {
	return p.data(endpointConfig().Outbound, sigtran.Scope{NetworkAppearance: p.scope.NetworkAppearance}, marker)
}

// Stop peer reads. First exercise the no-deadline socket refusal, then
// wait through any late ACKs until a timed submission really expires.
// Record only accepted markers for independent, ordered peer comparison.
func saturatedIPSP(t *testing.T) (scopeProbe, []byte) {
	t.Helper()
	p := startScopeProbe(t, sigtran.Scope{RoutingContext: Some(uint32(0)), NetworkAppearance: Some(uint32(8))})
	p.deadline(time.Time{})
	p.signal(sigtran.Scope{NetworkAppearance: p.scope.NetworkAppearance}, 0, nil)
	if err := p.conn.SetReadBuffer(16384); err != nil {
		t.Fatal(err)
	}
	var accepted []byte
	for stage, want := range []error{syscall.EAGAIN, os.ErrDeadlineExceeded} {
		for {
			if len(accepted) >= 32768 || p.ctx.Err() != nil {
				t.Fatal("failed to saturate", len(accepted), p.ctx.Err())
			}
			marker := byte(1 + stage)
			data := p.omitted(marker)
			size := data.MarshalLen()
			if stage == 1 {
				p.deadline(time.Now().Add(200 * time.Millisecond))
			}
			n, err := p.a.WriteSignal(data)
			if err == nil && n == size {
				accepted = append(accepted, marker)
				continue
			}
			p.checkWrite(n, err, want, size, data)
			t.Logf("after %d accepted frames: %v", len(accepted), err)
			break
		}
	}
	return p, accepted
}

func (p scopeProbe) recoverWrites(accepted []byte) {
	p.t.Helper()
	p.deadline(time.Time{})
	for _, marker := range accepted {
		p.checkPeerDATA(p.omitted(marker))
	}
	// A leaked refused DATA would precede this distinct marker on stream 1.
	p.signal(sigtran.Scope{NetworkAppearance: p.scope.NetworkAppearance}, 9, nil)
	p.typed(p.scope, 10, nil)
}

func (p scopeProbe) ended(want error) {
	p.t.Helper()
	select {
	case <-p.a.Done():
	case <-time.After(2 * time.Second):
		p.t.Fatal("association still live", want)
	}
	if !errors.Is(p.a.Err(), want) {
		p.t.Fatal("terminal cause", p.a.Err(), want)
	}
	p.signal(sigtran.Scope{NetworkAppearance: p.scope.NetworkAppearance}, 8, m3ua.ErrNotEstablished)
}

// A zero deadline keeps the SCTP application send nonblocking, but it
// does not bypass the serialization gate held by a blocked BEAT ACK.
// Observe contention through a typed call with a real context deadline.
func (p scopeProbe) blockControl() {
	p.t.Helper()
	p.deadline(time.Time{})
	p.send(0, messages.NewHeartbeat(nil))
	pd, err := p.data(endpointConfig().Outbound, p.scope, 7).ProtocolData.ProtocolData()
	if err != nil {
		p.t.Fatal(err)
	}
	until := time.Now().Add(time.Second)
	for time.Now().Before(until) {
		ctx, cancel := context.WithTimeout(p.ctx, 75*time.Millisecond)
		n, err := p.a.WriteDataContext(ctx, m3ua.DataRequest{AS: sigtranKey(p.scope), ProtocolData: *pd})
		cancel()
		if errors.Is(err, context.DeadlineExceeded) {
			p.checkWrite(n, err, context.DeadlineExceeded, 0, nil)
			return
		}
		p.checkWrite(n, err, syscall.EAGAIN, 0, nil)
		time.Sleep(time.Millisecond)
	}
	p.t.Fatal("no control contention observed")
}

// The raw API returns zero even when submission is indeterminate.
// A peer ABORT can race with local socket release.
func (p scopeProbe) interrupted(r signalResult) {
	p.t.Helper()
	var failure *m3ua.DataWriteError
	if r.n != 0 || !errors.As(r.err, &failure) || failure.AS != sigtranKey(p.scope) || failure.Stream != 1 {
		p.t.Fatal("interrupted submission", r.n, r.err)
	}
	switch {
	case errors.Is(r.err, syscall.ECONNRESET):
		if failure.Outcome != m3ua.DataSendIndeterminate {
			p.t.Fatal("reset lost uncertainty", r.err)
		}
	case errors.Is(r.err, syscall.ESHUTDOWN), errors.Is(r.err, syscall.EPIPE), errors.Is(r.err, net.ErrClosed):
		if failure.Outcome != m3ua.DataNotSent {
			p.t.Fatal("expected whole refusal", r.err)
		}
	default:
		p.t.Fatal("unexpected interruption", r.err)
	}
	p.t.Logf("interrupted submission: %v", r.err)
}

func TestSIGTRANLoopbackIPSPWriteSignal(t *testing.T) {
	requireLoopback(t)
	t.Run("sharedDeadline", func(t *testing.T) {
		p, accepted := saturatedIPSP(t)
		// The expired deadline also covers future typed DATA.
		p.typed(p.scope, 3, os.ErrDeadlineExceeded)
		p.deadline(time.Now().Add(6 * time.Second))
		data := p.omitted(4)
		ch := pendingWrite(t, func() (int, error) { return p.a.WriteSignal(data) })
		pd, err := p.data(endpointConfig().Outbound, p.scope, 5).ProtocolData.ProtocolData()
		if err != nil {
			t.Fatal(err)
		}
		ctx, cancel := context.WithCancel(p.ctx)
		defer cancel()
		typed := pendingWrite(t, func() (int, error) {
			return p.a.WriteDataContext(ctx, m3ua.DataRequest{AS: sigtranKey(p.scope), ProtocolData: *pd})
		})
		cancel()
		r := joinWrite(t, typed)
		p.checkWrite(r.n, r.err, context.Canceled, 0, nil)
		select {
		case r := <-ch:
			t.Fatal("raw write ended with typed cancellation", r.n, r.err)
		default:
		}
		p.deadline(time.Now().Add(-time.Second))
		r = joinWrite(t, ch)
		p.checkWrite(r.n, r.err, os.ErrDeadlineExceeded, 0, nil)
		p.recoverWrites(accepted)
	})
	t.Run("controlDeadline", func(t *testing.T) {
		p, _ := saturatedIPSP(t)
		p.send(0, messages.NewHeartbeat(nil))
		p.ended(os.ErrDeadlineExceeded)
	})
	t.Run("cancelBehindControl", func(t *testing.T) {
		p, _ := saturatedIPSP(t)
		p.blockControl()
		data := p.omitted(6)
		ch := pendingWrite(t, func() (int, error) { return p.a.WriteSignal(data) })
		p.cancel()
		p.interrupted(joinWrite(t, ch))
		p.ended(context.Canceled)
	})
	for _, tc := range []struct {
		name  string
		stop  func(scopeProbe) error
		cause error
	}{
		{"ownerCancel", func(p scopeProbe) error { p.cancel(); return nil }, context.Canceled},
		{"localClose", func(p scopeProbe) error { return p.a.Close() }, m3ua.ErrAssociationClosed},
		{"peerAbort", func(p scopeProbe) error { return p.conn.Abort() }, m3ua.ErrSCTPNotAlive},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p, _ := saturatedIPSP(t)
			p.deadline(time.Now().Add(6 * time.Second))
			data := p.omitted(6)
			ch := pendingWrite(t, func() (int, error) { return p.a.WriteSignal(data) })
			stop := make(chan error, 1)
			go func() { stop <- tc.stop(p) }()
			p.interrupted(joinWrite(t, ch))
			p.ended(tc.cause)
			// Close may consume the full three-second SCTP grace period
			// even after both the writer and Association.Done have returned.
			select {
			case err := <-stop:
				if err != nil {
					t.Fatal(err)
				}
			case <-time.After(5 * time.Second):
				t.Fatal("stop did not finish")
			}
		})
	}
}
