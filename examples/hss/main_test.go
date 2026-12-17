// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Two-dialogue ownership, byte preservation, direct replies and HSS lookup tests.
// SPDX-AI-Date: 2026-12-16

package main

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"
	"testing/synctest"

	"github.com/skill215/mapkit"
	"github.com/skill215/mapkit/codec"
)

func TestExample(t *testing.T) {
	var out bytes.Buffer
	if err := run(&out); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 4 {
		t.Fatal("missing trace")
	}
	for i, prefix := range []string{"3a  A", "3b  B", "3b  B", "3c  A"} {
		if !strings.HasPrefix(lines[i], prefix) {
			t.Fatal("wrong dialogue order")
		}
	}
}

func node(t *testing.T, id string) *mapkit.Node {
	t.Helper()
	n, err := mapkit.NewNode(mapkit.Config{ID: id})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(n.Close)
	return n
}

func serve(t *testing.T, server *mapkit.Node, h mapkit.Handlers) {
	t.Helper()
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan error, 1)
	go func() { done <- server.Serve(ctx, h) }()
	t.Cleanup(func() {
		cancel()
		if err := <-done; !errors.Is(err, context.Canceled) {
			t.Errorf("HSS worker: %v", err)
		}
	})
}

func TestTwoDialogues(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		client, server := node(t, gatewayID), node(t, "hss")
		p, _, err := mapkit.ConnectMemory(client, server, 4)
		if err != nil {
			t.Fatal(err)
		}
		g := &gateway{hss: p}
		s := &smsGMSC{query: originalQuery(), approved: g}
		h := &hss{subscribers: map[string]subscriber{msisdn: {imsi: "001010000000042", msc: "99900003"}}}

		// Use a valid noncanonical TRUE octet. Re-encoding A would change it.
		begin, err := s.query.Marshal()
		if err != nil {
			t.Fatal(err)
		}
		wire := bytes.Replace(begin, []byte{0x81, 1, 0xff}, []byte{0x81, 1, 1}, 1)
		if bytes.Equal(wire, begin) {
			t.Fatal("missing BER TRUE")
		}
		var forwards int
		h.assignments = map[string]forwardTo{msisdn: func(ctx context.Context, b []byte, reply returnPath) error {
			forwards++
			if !bytes.Equal(b, wire) || &b[0] == &wire[0] {
				t.Fatal("expected an owned exact Begin")
			}
			return g.receive(ctx, b, reply)
		}}
		lookups := 0
		serve(t, server, mapkit.Handlers{OnSRISM: func(ctx context.Context, in *mapkit.SRISMInbound) error {
			lookups++
			info := in.Info()
			// These identifiers differ in this fixture. Their scopes are
			// independent even when another peer chooses identical numbers.
			if info.PeerID != gatewayID || in.Request() != s.query.Request ||
				info.TransactionID == s.query.OTID || info.InvokeID == s.query.InvokeID {
				return errors.New("unexpected B in the fixed test topology")
			}
			return h.onSRISM(ctx, in)
		}})
		if err := h.forward(t.Context(), wire, s.receive); err != nil {
			t.Fatal(err)
		}
		synctest.Wait()
		if forwards != 1 || lookups != 1 {
			t.Fatal("expected exactly one handoff and one lookup")
		}
		want := mapkit.SRISMResult{IMSI: "001010000000042", NetworkNodeNumber: "99900003"}
		if len(g.byMTID) != 1 || g.byMTID[mtID] != want {
			t.Fatal("wrong underlying route")
		}
		if s.reply != (mapkit.SRISMResult{IMSI: mtID, NetworkNodeNumber: gatewayNumber}) ||
			mtID == want.IMSI || gatewayNumber == want.NetworkNodeNumber {
			t.Fatal("wrong substituted route")
		}
		if err := g.receive(t.Context(), wire, s.receive); err == nil || g.byMTID[mtID] != want {
			t.Fatal("gateway reused its single correlation slot")
		}
		if server.Stats() != (mapkit.Stats{}) || client.Stats() != (mapkit.Stats{}) {
			t.Fatal("unreleased dialogue B")
		}
	})
}

func TestGatewayLookupWithoutPriorForward(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		server := node(t, "hss")
		p, _, err := mapkit.ConnectMemory(node(t, gatewayID), server, 8)
		if err != nil {
			t.Fatal(err)
		}
		h := &hss{
			subscribers: map[string]subscriber{msisdn: {imsi: "001010000000042", msc: "99900003"}},
			assignments: map[string]forwardTo{msisdn: func(context.Context, []byte, returnPath) error {
				return errors.New("gateway lookup was forwarded recursively")
			}},
		}
		serve(t, server, mapkit.Handlers{OnSRISM: h.onSRISM})
		req := originalQuery().Request
		other, _, err := mapkit.ConnectMemory(node(t, "other"), server, 4)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := other.SendRoutingInfoForSM(t.Context(), req); err != mapkit.ErrTimeout {
			t.Fatalf("unexpected origin: %v", err)
		}
		want := mapkit.SRISMResult{IMSI: "001010000000042", NetworkNodeNumber: "99900003"}
		calls := make([]<-chan mapkit.SRISMOutcome, 4)
		for i := range calls {
			calls[i], err = p.SubmitSRISM(t.Context(), req)
			if err != nil {
				t.Fatal(err)
			}
		}
		for _, call := range calls {
			if out := <-call; out.Err != nil || out.Reply != want {
				t.Fatal("expected underlying route")
			}
		}
	})
}

func TestUnknownSubscriber(t *testing.T) {
	server := node(t, "hss")
	p, _, err := mapkit.ConnectMemory(node(t, gatewayID), server, 4)
	if err != nil {
		t.Fatal(err)
	}
	g := &gateway{hss: p}
	s := &smsGMSC{query: originalQuery(), approved: g}
	h := &hss{assignments: map[string]forwardTo{msisdn: g.receive}}
	serve(t, server, mapkit.Handlers{OnSRISM: h.onSRISM})
	b, err := s.query.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	if err = h.forward(t.Context(), b, s.receive); err != nil {
		t.Fatal(err)
	}
	if s.reply != (mapkit.UnknownSubscriber{}) || len(g.byMTID) != 0 {
		t.Fatal("invented a route")
	}
}

func TestDirectReplyChecks(t *testing.T) {
	g := &gateway{}
	s := &smsGMSC{query: originalQuery(), approved: g}
	receive := func(from *gateway, id codec.TransactionID, invoke int8) error {
		frame, err := (codec.SRISMEnd{
			DTID: id, InvokeID: invoke,
			Reply: mapkit.SRISMResult{IMSI: mtID, NetworkNodeNumber: gatewayNumber},
		}).Marshal()
		if err != nil {
			t.Fatal(err)
		}
		return s.receive(from, frame)
	}
	id, i := s.query.OTID, s.query.InvokeID
	if receive(&gateway{}, id, i) == nil || receive(g, id[1:], i) == nil || receive(g, id, i+1) == nil || s.reply != nil {
		t.Fatal("accepted mismatched reply")
	}
	if receive(g, id, i) != nil || receive(g, id, i) == nil {
		t.Fatal("expected exactly one direct answer")
	}
}

func TestForwardingScope(t *testing.T) {
	h := &hss{assignments: map[string]forwardTo{msisdn: func(context.Context, []byte, returnPath) error {
		t.Fatal("unexpected forwarding")
		return nil
	}}}
	for _, edit := range []func(*mapkit.SRISMRequest){
		func(q *mapkit.SRISMRequest) { q.MSISDN = "99900001235" },
		func(q *mapkit.SRISMRequest) { q.T4Trigger = true },
		func(q *mapkit.SRISMRequest) { q.CorrelationID = mapkit.Some(mapkit.CorrelationID{SIPURIB: "sip:b"}) },
		func(q *mapkit.SRISMRequest) { q.DeliveryNotIntended = mapkit.Some(mapkit.OnlyIMSIRequested) },
	} {
		q := originalQuery()
		edit(&q.Request)
		b, err := q.Marshal()
		if err != nil {
			t.Fatal(err)
		}
		if h.forward(t.Context(), b, nil) == nil {
			t.Fatal("expected unsupported scenario")
		}
	}
}
