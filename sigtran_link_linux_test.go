// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Socket-free static profile, alias, setup stage, withdrawal and failure race tests.
// SPDX-AI-Date: 2026-12-19

//go:build linux && mapkit_sctp

package mapkit

import (
	"context"
	"io"
	"net/netip"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	m3ua "github.com/gomaja/go-m3ua"

	"github.com/skill215/mapkit/internal/link"
	"github.com/skill215/mapkit/sigtran"
)

func endpointConfig() SIGTRANConfig {
	in := loopbackConfig().Route
	out := in
	out.OPC, out.DPC = 33, 44
	out.Called, out.Calling = sigtran.Address{SSN: 8, PointCode: Some(uint16(44))}, sigtran.Address{SSN: 6, PointCode: Some(uint16(33))}
	return SIGTRANConfig{PeerID: "remote", Role: SIGTRANASP, Mode: SIGTRANDial, Depth: 4, SetupTimeout: time.Second,
		Local: netip.MustParseAddrPort("127.0.0.1:0"), Remote: netip.MustParseAddrPort("127.0.0.1:2905"), Inbound: in, Outbound: out}
}

// Model the pinned Accept and report calls, which may block until Close
// even after their owning context has been canceled.
type controlledEndpoint struct {
	*stalledTransport
	block                                                         atomic.Uint32
	holdConnect, holdReport, holdWithdrawal, failRead, failReport bool
	release                                                       chan struct{}
	reports                                                       chan bool
}

func controlled(block SIGTRANBlock) *controlledEndpoint {
	d := &controlledEndpoint{stalledTransport: newStalledTransport(), reports: make(chan bool, 2)}
	d.block.Store(uint32(block))
	return d
}

func (d *controlledEndpoint) factory(context.Context, SIGTRANConfig, *linkEvidence) (endpointDriver, error) {
	return d, nil
}

func (d *controlledEndpoint) connect(bound func(netip.AddrPort)) (link.Path, error) {
	bound(netip.MustParseAddrPort("127.0.0.1:3000"))
	if d.holdConnect {
		<-d.closed
		return link.Path{}, io.EOF
	}
	return syntheticPath, nil
}

func (d *controlledEndpoint) observe() (SIGTRANBlock, error) {
	return SIGTRANBlock(d.block.Load()), nil
}

func (d *controlledEndpoint) report(available bool) error {
	d.reports <- available
	if (available && d.holdReport) || (!available && d.holdWithdrawal) {
		<-d.closed
		// A late success must not publish a Peer or hide an interruption.
		return nil
	}
	if d.failReport {
		return io.EOF
	}
	d.block.Store(uint32(SIGTRANUnblocked))
	return nil
}

func (d *controlledEndpoint) Read() (link.Frame, error) {
	if d.failRead {
		return link.Frame{}, io.EOF
	}
	return d.stalledTransport.Read()
}

func (d *controlledEndpoint) Close() error {
	err := d.stalledTransport.Close()
	if d.release != nil {
		<-d.release
	}
	return err
}

func startControlled(t *testing.T, ctx context.Context, n *Node, cfg SIGTRANConfig, d *controlledEndpoint) *SIGTRANLink {
	t.Helper()
	l, err := openSIGTRAN(ctx, n, cfg, d.factory)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(l.Close)
	return l
}

func TestSIGTRANEndpointProfile(t *testing.T) {
	n := transportNode(t)
	for name, change := range map[string]func(*SIGTRANConfig){
		"blank":       func(c *SIGTRANConfig) { c.PeerID = " " },
		"self":        func(c *SIGTRANConfig) { c.PeerID = "local" },
		"mode":        func(c *SIGTRANConfig) { c.Mode = 0 },
		"role":        func(c *SIGTRANConfig) { c.Role = 3 },
		"unspecified": func(c *SIGTRANConfig) { c.Local = netip.MustParseAddrPort("0.0.0.0:1") },
		"empty":       func(c *SIGTRANConfig) { c.Remote = netip.AddrPort{} },
		"IPv6":        func(c *SIGTRANConfig) { c.Local = netip.MustParseAddrPort("[::1]:1") },
		"multicast":   func(c *SIGTRANConfig) { c.Remote = netip.MustParseAddrPort("224.0.0.1:1") },
		"broadcast":   func(c *SIGTRANConfig) { c.Remote = netip.MustParseAddrPort("255.255.255.255:1") },
		"dial port":   func(c *SIGTRANConfig) { c.Remote = c.Local },
		"depth":       func(c *SIGTRANConfig) { c.Depth = 0 },
		"capacity":    func(c *SIGTRANConfig) { c.Depth = 65537 },
		"budget":      func(c *SIGTRANConfig) { c.SetupTimeout = 0 },
		"context":     func(c *SIGTRANConfig) { c.Inbound.Scope, c.Outbound.Scope = sigtran.Scope{}, sigtran.Scope{} },
		"scope":       func(c *SIGTRANConfig) { c.Outbound.Scope.RoutingContext = Some(uint32(2)) },
		"zero vs absent": func(c *SIGTRANConfig) {
			c.Inbound.Scope = sigtran.Scope{RoutingContext: Some(uint32(1))}
			c.Outbound.Scope.NetworkAppearance = Some(uint32(0))
		},
		"called":  func(c *SIGTRANConfig) { c.Inbound.Called = sigtran.Address{} },
		"calling": func(c *SIGTRANConfig) { c.Outbound.Calling = sigtran.Address{} },
		"NI":      func(c *SIGTRANConfig) { c.Outbound.NI = 4 },
		"OPC":     func(c *SIGTRANConfig) { c.Inbound.OPC = 1 << 14 },
		"DPC":     func(c *SIGTRANConfig) { c.Outbound.DPC = 1 << 14 },
		"same PC": func(c *SIGTRANConfig) { c.Inbound.OPC = c.Inbound.DPC },
	} {
		c := endpointConfig()
		change(&c)
		if l, err := OpenSIGTRAN(t.Context(), n, c); l != nil || err != ErrConfig {
			t.Fatal(name, l, err)
		}
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if l, err := OpenSIGTRAN(ctx, n, endpointConfig()); l != nil || err != context.Canceled {
		t.Fatal(l, err)
	}
	if len(n.reservations)+len(n.peers) != 0 {
		t.Fatal("leaked reservation")
	}
	c := endpointConfig()
	c.Inbound.Scope = sigtran.Scope{RoutingContext: Some(uint32(0)), NetworkAppearance: Some(uint32(0))}
	c.Outbound.Scope = c.Inbound.Scope
	c.Mode, c.Remote, c.Depth = SIGTRANListen, c.Local, 65536
	want, _ := sigtran.MaxPayload(c.Outbound.Called, c.Outbound.Calling)
	inbound, _ := sigtran.MaxPayload(c.Inbound.Called, c.Inbound.Calling)
	scopes, err := c.dataScopes(Optional[uint32]{})
	if err != nil {
		t.Fatal(err)
	}
	if in, limit, err := c.validate("local", scopes); err != nil || in != inbound || limit != want {
		t.Fatal(limit, err)
	}
	key := sigtranKey(c.Inbound.Scope)
	for _, state := range []m3ua.DestinationAvailability{m3ua.DestinationAvailable, m3ua.DestinationUnavailable} {
		r := destinationReport(key, c.Inbound.DPC, state)
		if !matchesScope(key, r.Scope) || !r.Scope.NetworkAppearanceSet || r.Scope.NetworkAppearance != 0 ||
			r.Scope.RoutingContexts[0] != 0 || r.Availability != state || len(r.Destinations) != 1 || r.Destinations[0] != (m3ua.PointCodeRange{PointCode: 22}) {
			t.Fatal(r)
		}
		r.Scope.NetworkAppearanceSet = false
		if matchesScope(key, r.Scope) {
			t.Fatal("absent matched zero")
		}
	}
	actual := sctpAddr(netip.MustParseAddrPort("127.0.0.1:3010"))
	if _, ok := authorizedAddr(actual, c.Remote); !ok {
		t.Fatal("ephemeral port refused")
	}
	for _, want := range []string{"127.0.0.1:3011", "127.0.0.2:0"} {
		if _, ok := authorizedAddr(actual, netip.MustParseAddrPort(want)); ok {
			t.Fatal(want)
		}
	}
	actual.IPs = append(actual.IPs, c.Local.Addr())
	if _, ok := authorizedAddr(actual, c.Remote); ok {
		t.Fatal("extra address accepted")
	}
}

func TestSIGTRANEndpointAlias(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		n := transportNode(t)
		other, err := NewNode(Config{ID: "remote"})
		if err != nil {
			t.Fatal(err)
		}
		defer other.Close()
		cfg := endpointConfig()
		d := controlled(SIGTRANBlockedAS)
		d.release = make(chan struct{})
		var group sync.WaitGroup
		winners := make(chan *SIGTRANLink, 16)
		for range cap(winners) {
			group.Go(func() {
				l, err := openSIGTRAN(t.Context(), n, cfg, d.factory)
				if err == nil {
					winners <- l
				} else if err != ErrConfig {
					t.Error(err)
				}
			})
		}
		group.Wait()
		if len(winners) != 1 {
			t.Fatal(len(winners))
		}
		l := <-winners
		check := func() {
			t.Helper()
			if _, _, err := ConnectMemory(other, n, 1); err != ErrConfig {
				t.Fatal(err)
			}
			if _, err := ConnectSIGTRANLoopback(t.Context(), n, other, loopbackConfig()); err != ErrConfig {
				t.Fatal(err)
			}
			if _, err := n.attachTransport(syntheticPath, 1, PeerCapabilities{}, newStalledTransport()); err != ErrConfig {
				t.Fatal(err)
			}
			if _, err := OpenSIGTRAN(t.Context(), n, cfg); err != ErrConfig {
				t.Fatal(err)
			}
		}
		check()
		d.block.Store(0)
		if err := l.WaitReady(t.Context()); err != nil {
			t.Fatal(err)
		}
		check()
		go l.Close()
		<-d.closed
		check()
		close(d.release)
		<-l.Done()
		p, _, err := ConnectMemory(n, other, 1)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := OpenSIGTRAN(t.Context(), n, cfg); err != ErrConfig {
			t.Fatal(err)
		}
		p.Close()
		n.Close()
		if _, err := OpenSIGTRAN(t.Context(), n, cfg); err != ErrClosed {
			t.Fatal(err)
		}
	})
}

func TestSIGTRANEndpointSetup(t *testing.T) {
	for _, stage := range []string{"accept", "dial", "activation", "DAVA", "destination"} {
		for _, stop := range []string{"node", "link", "cancel", "timeout"} {
			t.Run(stage+"/"+stop, func(t *testing.T) {
				synctest.Test(t, func(t *testing.T) {
					ctx, cancel := context.WithCancel(t.Context())
					defer cancel()
					n := transportNode(t)
					cfg := endpointConfig()
					want := SIGTRANBlockedDestination
					switch stage {
					case "accept":
						cfg.Mode = SIGTRANListen
						want = SIGTRANBlockedSCTP
					case "dial":
						want = SIGTRANBlockedSCTP
					case "activation":
						want = SIGTRANBlockedAS
					case "DAVA":
						cfg.Role = SIGTRANSGP
					}
					d := controlled(want)
					d.holdConnect = want == SIGTRANBlockedSCTP
					d.holdReport = stage == "DAVA"
					l := startControlled(t, ctx, n, cfg, d)
					synctest.Wait()
					addr, ok := l.LocalAddr()
					if !ok || addr.Port() != 3000 || l.Status().BlockedBy != want || l.Status().Generation != 0 {
						t.Fatal(addr, l.Status())
					}
					if p, err := l.Peer(); p != nil || err != ErrNotReady {
						t.Fatal(p, err)
					}
					if (len(d.reports) == 1) != d.holdReport {
						t.Fatal("unexpected DAVA state")
					}
					wait, end := context.WithTimeout(ctx, time.Millisecond)
					defer end()
					if err := l.WaitReady(wait); err != context.DeadlineExceeded || l.Err() != nil {
						t.Fatal(err, l.Err())
					}
					cause, layer := error(nil), SIGTRANClosed
					switch stop {
					case "node":
						n.Close()
					case "link":
						l.Close()
					case "cancel":
						cancel()
						cause = context.Canceled
					case "timeout":
						time.Sleep(cfg.SetupTimeout)
						cause, layer = ErrTimeout, want
					}
					<-l.Done()
					l.Close()
					if l.Err() != cause || l.Status() != (SIGTRANLinkStatus{Retired: true, BlockedBy: layer}) ||
						len(n.reservations)+len(n.peers) != 0 || n.Stats() != (Stats{}) {
						t.Fatal(l.Err(), l.Status(), n.Stats())
					}
					if cause == nil {
						cause = ErrClosed
					}
					if err := l.WaitReady(t.Context()); err != cause {
						t.Fatal(err)
					}
					select {
					case <-d.closed:
					default:
						t.Fatal("driver not closed")
					}
				})
			})
		}
	}
}

func TestSIGTRANEndpointRetirement(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		n := transportNode(t)
		cfg := endpointConfig()
		d := controlled(SIGTRANBlockedDestination)
		l := startControlled(t, t.Context(), n, cfg, d)
		synctest.Wait()
		if l.Status().Ready || len(n.peers) != 0 {
			t.Fatal(l.Status())
		}
		d.block.Store(0)
		if err := l.WaitReady(t.Context()); err != nil {
			t.Fatal(err)
		}
		p, err := l.Peer()
		if err != nil {
			t.Fatal(err)
		}
		time.Sleep(2 * cfg.SetupTimeout)
		generation := l.Status().Generation
		if generation == 0 || !l.Status().Ready {
			t.Fatal(l.Status())
		}
		d.input <- link.Frame{Data: []byte{1}}
		synctest.Wait()
		if l.Status().RejectedRoutes != 1 || p.IngressStats().RouteMismatch != 1 || !l.Status().Ready {
			t.Fatal(l.Status())
		}
		pending := submitTransport(t, t.Context(), p)
		<-d.writes
		d.block.Store(uint32(SIGTRANBlockedDestination))
		<-l.Done()
		if out, ok := <-pending; !ok || out.Err != ErrTransport {
			t.Fatal(out)
		}
		if _, ok := <-pending; ok {
			t.Fatal("repeated completion")
		}
		if l.Err() != ErrTransport || l.Status() != (SIGTRANLinkStatus{Retired: true, Generation: generation, BlockedBy: SIGTRANBlockedDestination, RejectedRoutes: 1}) ||
			n.Stats() != (Stats{Dropped: 1}) {
			t.Fatal(l.Err(), l.Status(), n.Stats())
		}
		d = controlled(SIGTRANUnblocked)
		d.failRead = true
		next := startControlled(t, t.Context(), n, cfg, d)
		<-next.Done()
		if next.Status().Generation <= generation || next.Err() != ErrTransport || !next.ports[0].peer.TransportStats().DriverFailed {
			t.Fatal(next.Status(), next.Err())
		}
		fresh := startControlled(t, t.Context(), n, cfg, controlled(SIGTRANUnblocked))
		if err := fresh.WaitReady(t.Context()); err != nil {
			t.Fatal(err)
		}
		l.Close()
		p.Close()
		next.Close()
		q, err := fresh.Peer()
		if err != nil || q == p {
			t.Fatal(q, err)
		}
		q.Close()
		select {
		case <-fresh.Done():
		default:
			t.Fatal("Peer.Close returned before join")
		}
	})
}

func TestSIGTRANEndpointNodeShutdown(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		n := transportNode(t)
		cfg := endpointConfig()
		ready := controlled(SIGTRANUnblocked)
		ready.release = make(chan struct{})
		l := startControlled(t, t.Context(), n, cfg, ready)
		if err := l.WaitReady(t.Context()); err != nil {
			t.Fatal(err)
		}
		p, err := l.Peer()
		if err != nil || l.Withdraw(t.Context()) != ErrConfig {
			t.Fatal(err, l.Status())
		}
		pending := submitTransport(t, t.Context(), p)
		<-ready.writes
		cfg.PeerID = "starting"
		starting := controlled(SIGTRANBlockedSCTP)
		starting.holdConnect = true
		second := startControlled(t, t.Context(), n, cfg, starting)
		synctest.Wait()
		closed := make(chan struct{})
		go func() { n.Close(); close(closed) }()
		// Holding the first driver's Close must not delay the other link.
		<-ready.closed
		<-second.Done()
		if out, ok := <-pending; !ok || out.Err != ErrTransport {
			t.Fatal(out)
		}
		if _, ok := <-pending; ok || !l.Status().Retired || !second.Status().Retired {
			t.Fatal(l.Status(), second.Status())
		}
		select {
		case <-closed:
			t.Fatal("Node.Close returned while a driver was still running")
		default:
		}
		close(ready.release)
		<-closed
		if n.Stats() != (Stats{}) || len(n.reservations)+len(n.peers) != 0 {
			t.Fatal(n.Stats())
		}
	})
}

func TestSIGTRANEndpointWithdrawal(t *testing.T) {
	for _, stop := range []string{"success", "report failure", "budget", "caller", "close", "node", "lifetime"} {
		t.Run(stop, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				ctx, cancel := context.WithCancel(t.Context())
				defer cancel()
				n := transportNode(t)
				cfg := endpointConfig()
				cfg.Role = SIGTRANSGP
				d := controlled(SIGTRANBlockedDestination)
				d.holdWithdrawal = stop != "success" && stop != "report failure"
				l := startControlled(t, ctx, n, cfg, d)
				if err := l.WaitReady(ctx); err != nil || !<-d.reports {
					t.Fatal(err)
				}
				p, err := l.Peer()
				if err != nil {
					t.Fatal(err)
				}
				expired, abort := context.WithCancel(t.Context())
				abort()
				if err := l.Withdraw(expired); err != context.Canceled || !l.Status().Ready {
					t.Fatal(err, l.Status())
				}
				d.failReport = stop == "report failure"
				wait, end := context.WithCancel(t.Context())
				defer end()
				done := make(chan error, 1)
				go func() { done <- l.Withdraw(wait) }()
				if <-d.reports {
					t.Fatal("expected DUNA")
				}
				if _, err := p.StartSRISM(ctx, syntheticQuery); err != ErrClosed {
					t.Fatal(err)
				}
				if err := l.Withdraw(wait); err != ErrConfig {
					t.Fatal(err)
				}
				var want error
				switch stop {
				case "report failure":
					want = ErrTransport
				case "budget":
					want = context.DeadlineExceeded
				case "caller":
					end()
					want = context.Canceled
				case "close":
					l.Close()
					want = ErrClosed
				case "node":
					n.Close()
					want = ErrClosed
				case "lifetime":
					cancel()
					want = context.Canceled
				}
				if err := <-done; err != want {
					t.Fatal(err, want)
				}
				if want == ErrClosed {
					want = nil
				}
				if l.Err() != want || !l.Status().Retired || len(n.reservations) != 0 {
					t.Fatal(l.Err(), l.Status())
				}
			})
		})
	}
}
