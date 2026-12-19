// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Independent, management-only IPSP listener for one isolated test peer.
// SPDX-AI-Date: 2026-12-19

//go:build linux && mapkit_sctp

// Command hdpeer qualifies one explicitly provisioned IPSP using public APIs.
// It grants no MAP procedure permissions and never retries an association.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/netip"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/skill215/mapkit"
	"github.com/skill215/mapkit/sigtran"
)

type profile struct {
	Local, Remote     netip.AddrPort
	LocalPC, RemotePC *uint16
	NI                *uint8
	RC, NA            *uint32
}

func config(r io.Reader) (mapkit.AssociationConfig, error) {
	var p profile
	d := json.NewDecoder(r)
	d.DisallowUnknownFields()
	if d.Decode(&p) != nil || d.Decode(new(any)) != io.EOF ||
		p.RC == nil || p.NI == nil || *p.NI > 3 ||
		p.LocalPC == nil || p.RemotePC == nil || *p.LocalPC > 16383 || *p.RemotePC > 16383 ||
		*p.LocalPC == *p.RemotePC || p.Local.Addr() == p.Remote.Addr() {
		return mapkit.AssociationConfig{}, mapkit.ErrConfig
	}
	for _, ep := range []netip.AddrPort{p.Local, p.Remote} {
		if !ep.Addr().Is4() || !ep.Addr().IsPrivate() || ep.Port() == 0 {
			return mapkit.AssociationConfig{}, mapkit.ErrConfig
		}
	}
	scope := sigtran.Scope{RoutingContext: mapkit.Some(*p.RC)}
	if p.NA != nil {
		scope.NetworkAppearance = mapkit.Some(*p.NA)
	}
	// These addresses only satisfy the static route contract. Management
	// readiness cannot validate an SCCP translation or authorize a relay.
	route := func(from, to uint16) sigtran.Route {
		return sigtran.Route{Scope: scope, OPC: from, DPC: to, NI: *p.NI,
			Calling: sigtran.Address{PointCode: mapkit.Some(from), SSN: 8},
			Called:  sigtran.Address{PointCode: mapkit.Some(to), SSN: 8}}
	}
	return mapkit.AssociationConfig{
		Profile: mapkit.AssociationIPSPSingle, Mode: mapkit.SIGTRANListen,
		Local: p.Local, Remote: p.Remote, Up: mapkit.InitiateLocally, Active: mapkit.InitiateLocally,
		TrafficMode: mapkit.TrafficLoadshare, SetupTimeout: 45 * time.Second,
		Bindings: []mapkit.BindingConfig{{ID: "control", LocalService: "lab", RemotePeer: "hd",
			Inbound: route(*p.RemotePC, *p.LocalPC), Outbound: route(*p.LocalPC, *p.RemotePC),
			Depth: 1, MaxInbound: 1, MaxPending: 1, Receive: []mapkit.Procedure{}, Originate: []mapkit.Procedure{}}},
	}, nil
}

func run(ctx context.Context, c mapkit.AssociationConfig) error {
	n, err := mapkit.NewNode(mapkit.Config{ID: "observer", MaxPending: 1, MaxInbound: 1})
	if err != nil {
		return err
	}
	defer n.Close()
	a, err := mapkit.OpenAssociation(ctx, n, c)
	if err != nil {
		return err
	}
	defer func() {
		a.Close()
		<-a.Done()
		fmt.Printf("closed stats=%+v rejections=%+v\n", n.Stats(), a.Rejections())
	}()
	show := func() { _, bound := a.LocalAddr(); fmt.Printf("bound=%t status=%+v\n", bound, a.Status()) }
	ready := make(chan error, 1)
	go func() { ready <- a.WaitReady(ctx) }()
	poll := time.NewTicker(250 * time.Millisecond)
	defer poll.Stop()
	var prev mapkit.AssociationStatus
	var bound bool
	for {
		select {
		case err := <-ready:
			show()
			if err != nil {
				return err
			}
			b, err := a.BindingStatus("control")
			if err != nil || !b.Eligible || b.Receive != [6]bool{} || b.Originate != [6]bool{} {
				return errors.New("unexpected binding status")
			}
			fmt.Println("management ready, MAP disabled")
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-a.Done():
				return a.Err()
			case <-time.After(25 * time.Second):
				show()
				if !a.Status().Ready {
					return errors.New("lost readiness")
				}
				return nil
			}
		case <-poll.C:
			_, now := a.LocalAddr()
			s := a.Status()
			if s != prev || now != bound {
				show()
				prev, bound = s, now
			}
		}
	}
}

func main() {
	test := flag.Bool("isolated-peer", false, "enable a single management run on an isolated lab kernel")
	flag.Parse()
	if !*test || flag.NArg() != 0 {
		fmt.Fprintln(os.Stderr, "require -isolated-peer and a private JSON profile on stdin")
		os.Exit(2)
	}
	c, err := config(os.Stdin)
	if err == nil {
		ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
		err = run(ctx, c)
		cancel()
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "qualification failed:", err)
		os.Exit(1)
	}
}
