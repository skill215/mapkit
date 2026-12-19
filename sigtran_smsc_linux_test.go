// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Submission units and outcomes, SMSC retirement, late writes and alias reuse.
// SPDX-AI-Date: 2026-12-19

//go:build linux && mapkit_sctp

package mapkit

import (
	"context"
	"errors"
	"sync"
	"syscall"
	"testing"
	"testing/synctest"
	"time"

	m3ua "github.com/gomaja/go-m3ua"
	"github.com/gomaja/go-m3ua/messages"
	"github.com/gomaja/go-m3ua/messages/params"

	"github.com/skill215/mapkit/internal/link"
	"github.com/skill215/mapkit/sigtran"
)

func TestSIGTRANSMSCScopes(t *testing.T) {
	// Exercise absence, zero, the supported NA and unrelated values.
	rcs := []Optional[uint32]{{}, Some(uint32(0)), Some(uint32(1)), Some(^uint32(0))}
	var scopes []sigtran.Scope
	for _, rc := range rcs {
		for _, na := range []Optional[uint32]{{}, Some(uint32(0)), Some(uint32(8)), Some(uint32(9))} {
			scopes = append(scopes, sigtran.Scope{RoutingContext: rc, NetworkAppearance: na})
		}
	}
	omitted := sigtran.Scope{NetworkAppearance: Some(uint32(8))}
	explicit := sigtran.Scope{RoutingContext: Some(uint32(0)), NetworkAppearance: Some(uint32(8))}
	for _, role := range []SIGTRANRole{SIGTRANASP, SIGTRANSGP, sigtranIPSP} {
		for _, activation := range rcs {
			for _, in := range scopes {
				for _, out := range scopes {
					cfg := SIGTRANConfig{Role: role, Inbound: sigtran.Route{Scope: in}, Outbound: sigtran.Route{Scope: out}}
					got, err := cfg.dataScopes(activation)
					strict := in == out && in.RoutingContext.Present() &&
						(!activation.Present() || (role == sigtranIPSP && activation == in.RoutingContext))
					switch {
					case strict:
						if err != nil || got != (dataScopes{as: in, inbound: in, outbound: out}) {
							t.Fatal("strict", role, activation, in, out, got, err)
						}
					case role == sigtranIPSP && activation == explicit.RoutingContext && in == omitted && (out == omitted || out == explicit):
						if err != nil || got != (dataScopes{as: explicit, inbound: in, outbound: out}) {
							t.Fatal("directional", role, activation, in, out, got, err)
						}
					default:
						if err != ErrConfig {
							t.Fatal("unexpected scope", role, activation, in, out, got, err)
						}
					}
				}
			}
		}
	}
}

func TestSIGTRANSMSCWriter(t *testing.T) {
	key := sigtranKey(sigtran.Scope{RoutingContext: Some(uint32(0)), NetworkAppearance: Some(uint32(8))})
	d := sigtranDriver{key: key, out: endpointConfig().Outbound}
	payload := []byte{1, 2, 3}
	req := d.request(payload)
	pd := req.ProtocolData
	expected := params.NewProtocolData(pd.OriginatingPointCode, pd.DestinationPointCode, pd.ServiceIndicator, pd.NetworkIndicator, 0, 0, payload)
	refused := &m3ua.DataWriteError{Outcome: m3ua.DataNotSent, AS: key, Stream: 1, Err: syscall.EAGAIN}
	uncertain := &m3ua.DataWriteError{Outcome: m3ua.DataSendIndeterminate, AS: key, Stream: 1, Err: syscall.ECONNRESET}
	for _, tc := range []struct {
		name    string
		count   int // -1 selects the exact M3UA length
		err     error
		outcome m3ua.DataSendOutcome
	}{
		{"complete", -1, nil, 0},
		{"onlyUDT", len(payload), nil, m3ua.DataSendIndeterminate},
		{"zero", 0, nil, m3ua.DataSendIndeterminate},
		{"unknown", 0, syscall.EIO, m3ua.DataSendIndeterminate},
		{"refused", 0, refused, m3ua.DataNotSent},
		{"reset", 0, uncertain, m3ua.DataSendIndeterminate},
		{"partialWithError", 1, refused, m3ua.DataSendIndeterminate},
		{"fullWithError", -1, syscall.EIO, m3ua.DataSendIndeterminate},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			w := smscWriter{timeout: m3ua.DefaultControlWriteTimeout, expire: func() { t.Error("spurious expiry") }}
			w.send = func(m messages.M3UA) (int, error) {
				calls++
				data := m.(*messages.Data)
				if data.RoutingContext != nil || !sameTLV(data.NetworkAppearance, params.NewNetworkAppearance(8)) ||
					!sameTLV(data.ProtocolData, expected) || data.CorrelationID != nil || len(data.Others) != 0 {
					t.Fatal("unexpected DATA", m)
				}
				raw, err := data.MarshalBinary()
				if err != nil || len(raw) == len(payload) {
					t.Fatal(err, len(raw))
				}
				if tc.count < 0 {
					return len(raw), tc.err
				}
				return tc.count, tc.err
			}
			n, err := w.write(t.Context(), req)
			if calls != 1 {
				t.Fatal("unexpected send count", calls)
			}
			if tc.outcome == 0 {
				if n != len(payload) || err != nil {
					t.Fatal(n, err)
				}
				return
			}
			var failure *m3ua.DataWriteError
			cause := tc.err
			if cause == nil {
				cause = m3ua.ErrPartialDataWrite
			}
			if n != 0 || !errors.As(err, &failure) || failure.Outcome != tc.outcome || failure.AS != key || !errors.Is(err, cause) {
				t.Fatal(n, err)
			}
		})
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	w := smscWriter{send: func(messages.M3UA) (int, error) { t.Fatal("preflight sent"); return 0, nil }, timeout: time.Second, expire: func() { t.Error("preflight expiry") }}
	var failure *m3ua.DataWriteError
	if n, err := w.write(ctx, req); n != 0 || !errors.Is(err, context.Canceled) || !errors.As(err, &failure) || failure.Outcome != m3ua.DataNotSent {
		t.Fatal(n, err)
	}
	req.AS.RoutingContextSet = false
	if _, err := w.write(t.Context(), req); err != ErrConfig {
		t.Fatal(err)
	}
}

// The callback may win while the submitter reports success. Hold it
// after expiry and require a join before returning to the write loop.
func TestSIGTRANSMSCExpiry(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		expired, release := make(chan struct{}), make(chan struct{})
		w := smscWriter{timeout: m3ua.DefaultControlWriteTimeout, expire: func() { close(expired); <-release }}
		w.send = func(m messages.M3UA) (int, error) { <-expired; return m.(*messages.Data).MarshalLen(), nil }
		d := sigtranDriver{key: sigtranKey(hlrCSConfig().Bindings[0].Outbound.Scope), out: endpointConfig().Outbound}
		done := make(chan signalResult, 1)
		go func() { n, err := w.write(t.Context(), d.request([]byte{1})); done <- signalResult{n, err} }()
		time.Sleep(m3ua.DefaultControlWriteTimeout)
		synctest.Wait()
		if len(done) != 0 {
			t.Fatal("writer did not join its callback")
		}
		close(release)
		r := <-done
		var failure *m3ua.DataWriteError
		if r.n != 0 || !errors.Is(r.err, context.DeadlineExceeded) || !errors.As(r.err, &failure) || failure.Outcome != m3ua.DataSendIndeterminate {
			t.Fatal("late success", r)
		}
	})
}

type smscTestEndpoint struct {
	*controlledEndpoint
	wire sigtranDriver
}

func (d *smscTestEndpoint) Write(f link.Frame) error { return d.wire.Write(f) }

func (d *smscTestEndpoint) factory(ctx context.Context, cfg SIGTRANConfig, e *linkEvidence) (endpointDriver, error) {
	d.wire.ctx, d.wire.path, d.wire.routes = ctx, syntheticPath, e.routes
	d.wire.key, d.wire.out = sigtranKey(e.routes.scopes.as), cfg.Outbound
	d.wire.usable = e.eligible
	d.wire.smsc.expire = e.writeStalled
	return d, nil
}

// Run the production scheduler, guard and retirement owner on a virtual
// clock. Hold the actual writer past retirement and the driver's Close.
func TestSIGTRANSMSCWatchdog(t *testing.T) {
	for _, tc := range []string{"lateFull", "lateShort", "cancelCall"} {
		t.Run(tc, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				n, err := NewNode(Config{ID: "local", RequestTimeout: 30 * time.Second})
				if err != nil {
					t.Fatal(err)
				}
				defer n.Close()
				cfg := ipspConfig()
				scope := sigtran.Scope{NetworkAppearance: Some(uint32(8))}
				cfg.Bindings[0].Inbound.Scope, cfg.Bindings[0].Outbound.Scope = scope, scope
				release := make(chan struct{})
				unblock := sync.OnceFunc(func() { close(release) })
				defer unblock()
				attempts := 0
				d := &smscTestEndpoint{controlledEndpoint: controlled(SIGTRANUnblocked)}
				d.wire.smsc = &smscWriter{timeout: m3ua.DefaultControlWriteTimeout, send: func(m messages.M3UA) (int, error) {
					attempts++
					size := m.(*messages.Data).MarshalLen()
					if attempts == 2 {
						<-release
						if tc == "lateShort" {
							size--
						}
					}
					return size, nil
				}}
				open := func(ep *smscTestEndpoint) (*Association, error) {
					return openAssociationWithDataRC(t.Context(), n, cfg, Some(uint32(0)), nil, ep.factory)
				}
				a, err := open(d)
				if err != nil {
					t.Fatal(err)
				}
				p := readyPeer(t, t.Context(), a.link)
				ctx, cancel := context.WithCancel(t.Context())
				prior, err := p.StartSRISM(ctx, syntheticQuery)
				if err != nil {
					t.Fatal(err)
				}
				synctest.Wait()
				cancel()
				synctest.Wait()
				checkOutcome(t, prior.Done(), SRISMOutcome{Err: context.Canceled})
				time.Sleep(4 * time.Second)
				ctx, stop := context.WithCancel(t.Context())
				defer stop()
				first, err := p.StartSRISM(ctx, syntheticQuery)
				if err != nil {
					t.Fatal(err)
				}
				synctest.Wait()
				next := startFaultCall(t, p, syntheticQuery, true)
				if tc == "cancelCall" {
					stop()
				}
				time.Sleep(m3ua.DefaultControlWriteTimeout - time.Nanosecond)
				synctest.Wait()
				if attempts != 2 || !a.Status().Ready || !first.Info().BeginEnqueued {
					t.Fatal("early retirement", attempts, a.Status())
				}
				time.Sleep(time.Nanosecond)
				synctest.Wait()
				if a.Err() != ErrTransport || !p.TransportStats().DriverFailed || !a.Status().Retired || a.Status().BlockedBy != SIGTRANBlockedSCTP {
					t.Fatal("missed watchdog", a.Status(), a.Err())
				}
				select {
				case <-d.closed:
				default:
					t.Fatal("driver close waited for writer")
				}
				select {
				case <-a.Done():
					t.Fatal("released alias before writer exit")
				default:
				}
				if other, err := open(d); other != nil || err != ErrConfig {
					t.Fatal("alias already available", other, err)
				}
				want := ErrTransport
				if tc == "cancelCall" {
					want = context.Canceled
				}
				checkOutcome(t, first.Done(), SRISMOutcome{Err: want})
				checkOutcome(t, next.Done(), SRISMOutcome{Err: ErrTransport})
				unblock()
				<-a.Done()
				if attempts != 2 || a.Err() != ErrTransport || len(n.reservations) != 0 {
					t.Fatal(attempts, a.Err())
				}
				requireProcedureDrain(t, n)
				fresh := &smscTestEndpoint{controlledEndpoint: controlled(SIGTRANUnblocked)}
				fresh.wire.smsc = &smscWriter{timeout: m3ua.DefaultControlWriteTimeout, send: func(m messages.M3UA) (int, error) { attempts++; return m.(*messages.Data).MarshalLen(), nil }}
				b, err := open(fresh)
				if err != nil {
					t.Fatal(err)
				}
				defer b.Close()
				q := readyPeer(t, t.Context(), b.link)
				time.Sleep(6 * time.Second)
				if attempts != 2 || !b.Status().Ready || b.Status().Instance == a.Status().Instance || !p.TransportStats().Retired || q.TransportStats().Retired {
					t.Fatal("replay or stale expiry", attempts, b.Status())
				}
				live := startFaultCall(t, q, syntheticQuery, true)
				synctest.Wait()
				raw, err := faultAnswer(live).Marshal()
				if err != nil || attempts != 3 {
					t.Fatal("fresh submission", attempts, err)
				}
				b.link.receiveBinding(link.Frame{Path: syntheticPath, Data: raw})
				checkOutcome(t, live.Done(), SRISMOutcome{Reply: UnknownSubscriber{}})
				requireProcedureDrain(t, n)
			})
		})
	}
}
