// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Internal SMSC profile and live loopback writer interruption behind M3UA control.
// SPDX-AI-Date: 2026-12-19

//go:build linux && mapkit_sctp

package mapkit

import (
	"context"
	"errors"
	"syscall"
	"testing"
	"time"

	m3ua "github.com/gomaja/go-m3ua"
	"github.com/gomaja/go-m3ua/messages"
	"github.com/gomaja/go-m3ua/messages/params"
	"github.com/gomaja/go-sctp"

	"github.com/skill215/mapkit/sigtran"
)

// Use the same two synthetic services to isolate just the DATA RC change.
func smscConfig() AssociationConfig {
	c := hlrCSConfig()
	for i := range c.Bindings {
		b := &c.Bindings[i]
		b.Outbound.Scope = b.Inbound.Scope
	}
	return c
}

// Prime the real SCTP buffer before the first Call. Require a second
// full-buffer refusal after any late acknowledgements. No write deadline
// is installed, so these are nonblocking raw application sends.
func (p scopeProbe) fillSocket() {
	p.t.Helper()
	if err := p.conn.SetReadBuffer(16384); err != nil {
		p.t.Fatal(err)
	}
	full := false
	for i := 0; i < 32768 && p.ctx.Err() == nil; i++ {
		data := p.omitted(1)
		n, err := p.a.WriteSignal(data)
		if err == nil && n == data.MarshalLen() {
			full = false
			continue
		}
		p.checkWrite(n, err, syscall.EAGAIN, 0, nil)
		if full {
			return
		}
		full = true
		time.Sleep(180 * time.Millisecond)
	}
	p.t.Fatal("failed to fill SCTP buffer")
}

func TestSIGTRANLoopbackIPSPSMSCPressure(t *testing.T) {
	requireLoopback(t)
	for _, mode := range []string{"full", "watchdog", "cancel", "close", "abort"} {
		t.Run(mode, func(t *testing.T) {
			c := ipspConfig()
			b := &c.Bindings[0]
			b.Inbound.Scope = sigtran.Scope{NetworkAppearance: Some(uint32(8))}
			b.Outbound.Scope = b.Inbound.Scope
			ctx, cancel := context.WithTimeout(t.Context(), 9*time.Second)
			defer cancel()
			var endpoint *nativeEndpoint
			var stop context.CancelFunc
			entered := make(chan struct{}, 4)
			returned := make(chan signalResult, 4)
			expired := make(chan struct{}, 1)
			// Instrument before publication. Always submit to the real
			// association and keep the actual retirement callback.
			factory := func(ctx context.Context, cfg SIGTRANConfig, e *linkEvidence) (endpointDriver, error) {
				driver, err := newNativeEndpoint(ctx, cfg, e)
				if err != nil {
					return nil, err
				}
				endpoint = driver.(*nativeEndpoint)
				w := endpoint.smsc
				if w == nil || w.timeout != m3ua.DefaultControlWriteTimeout {
					t.Error("missing guarded SMSC writer")
					return driver, nil
				}
				send, expire := w.send, w.expire
				if mode == "watchdog" {
					// The control watchdog normally has a head start.
					// Trigger the adapter first for this test only.
					w.timeout = 400 * time.Millisecond
				}
				w.send = func(m messages.M3UA) (int, error) {
					entered <- struct{}{}
					n, err := send(m)
					returned <- signalResult{n, err}
					return n, err
				}
				w.expire = func() { expired <- struct{}{}; expire() }
				return driver, nil
			}
			n, a, p := startControlWith(t, c, sctp.InitMsg{}, func(owner context.Context, n *Node, c AssociationConfig) (*Association, error) {
				owner, stop = context.WithCancel(owner)
				return openAssociationWithDataRC(owner, n, c, Some(uint32(0)), nil, factory)
			})
			defer stop()
			p.up()
			p.activation(0)
			p.send(0, messages.NewAspActiveAck(params.NewTrafficModeType(params.TrafficModeLoadshare), params.NewRoutingContext(0), nil))
			peer := readyPeer(t, ctx, a.link)
			probe := scopeProbe{controlPeer: p, ctx: ctx, a: endpoint.assoc, scope: a.link.evidence.routes.scopes.as}
			probe.fillSocket()
			if mode != "full" {
				probe.blockControl()
			}
			first := startFaultCall(t, peer, syntheticQuery, true)
			select {
			case <-entered:
			case <-time.After(time.Second):
				t.Fatal("writer did not enter", a.Status())
			}
			var next *SRISMCall
			if mode != "full" {
				select {
				case result := <-returned:
					t.Fatal("write did not block", result.n, result.err)
				case <-time.After(40 * time.Millisecond):
				}
				next = startFaultCall(t, peer, syntheticQuery, true)
			}
			want := ErrTransport
			switch mode {
			case "cancel":
				want = context.Canceled
				stop()
			case "close":
				want = nil
				go a.Close()
			case "abort":
				if err := p.conn.Abort(); err != nil {
					t.Fatal(err)
				}
			}
			// Allow one second for orderly withdrawal and another second
			// for the writer to exit. SCTP cleanup has a separate grace.
			r := joinWrite(t, returned)
			select {
			case <-a.Done():
			case <-time.After(5 * time.Second):
				t.Fatal("retirement did not finish", a.Status(), ctx.Err())
			}
			if a.Err() != want || !a.Status().Retired || !peer.TransportStats().Retired || len(entered) != 0 || len(returned) != 0 ||
				(len(expired) == 1) != (mode == "watchdog") {
				t.Fatal(mode, a.Err(), a.Status(), len(entered), len(returned), len(expired))
			}
			if mode == "full" {
				probe.checkWrite(r.n, r.err, syscall.EAGAIN, 0, nil)
			} else {
				var failure *m3ua.DataWriteError
				if r.n != 0 || !errors.As(r.err, &failure) || (failure.Outcome != m3ua.DataNotSent && failure.Outcome != m3ua.DataSendIndeterminate) {
					t.Fatal("unexpected submission", r.n, r.err)
				}
				t.Logf("raw send ended with %v", r.err)
			}
			checkOutcome(t, first.Done(), SRISMOutcome{Err: ErrTransport})
			if next != nil {
				checkOutcome(t, next.Done(), SRISMOutcome{Err: ErrTransport})
			}
			requireProcedureDrain(t, n)
		})
	}
}
