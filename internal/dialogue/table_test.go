// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Transaction identity, deadline, exhaustion and concurrent terminal event tests.
// SPDX-AI-Date: 2026-12-17

package dialogue

import (
	"context"
	"errors"
	"math"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/skill215/mapkit/codec"
	"github.com/skill215/mapkit/internal/link"
)

var (
	hlr    = link.Peer{Node: "hlr-a", Generation: 1}
	req    = codec.SRISMRequest{MSISDN: "99900001234", ServiceCentreAddress: "99900002"}
	result = codec.SRISMResult{IMSI: "001010000000042", NetworkNodeNumber: "99900003"}
)

func table(t *testing.T, n int) *Table {
	t.Helper()
	d, err := New(n)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func start(t *testing.T, d *Table, peer link.Peer) Call {
	t.Helper()
	c, err := d.Start(context.Background(), peer, req, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestAlertReplyBinding(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		d := table(t, 1)
		request := codec.AlertServiceCentreRequest{MSISDN: req.MSISDN, ServiceCentreAddress: req.ServiceCentreAddress}
		call, err := d.StartAlert(t.Context(), hlr, request, time.Second)
		if err != nil {
			t.Fatal(err)
		}
		reply := FromAlert(codec.AlertServiceCentreResponse{
			Kind: codec.End, DTID: call.OTID, Accept: true, InvokeID: 1, Reply: codec.AlertServiceCentreResult{},
		})
		for _, edit := range []func(*Response){
			func(r *Response) { r.Forward = codec.ForwardSMResult{} },
			func(r *Response) { r.SRISM = result },
			func(r *Response) { r.Report = codec.ReportSMDeliveryStatusResult{} },
			func(r *Response) { r.Ready = codec.ReadyForSMResult{} },
			func(r *Response) { r.Profile = codec.MTRelayV3 },
			func(r *Response) { r.Profile = GatewayV3SRISM },
		} {
			bad := reply
			edit(&bad)
			if _, err := bad.Marshal(); err != codec.ErrComponent {
				t.Fatal("encoded a reply from another procedure", err)
			}
			want := codec.ErrComponent
			if bad.Profile != codec.AlertV2 {
				want = ErrUnmatched
			}
			if err := d.Apply(hlr, bad); err != want {
				t.Fatal("incorrect profile check", err)
			}
		}
		if s := d.Stats(); s != (Stats{Pending: 1, Dialogues: 1, Unmatched: 2}) {
			t.Fatal(s)
		}
		if err := d.Apply(hlr, reply); err != nil {
			t.Fatal(err)
		}
		if out := <-call.Done; out.Err != nil || out.Reply != reply.Alert {
			t.Fatal(out)
		}
		if s := d.Stats(); s != (Stats{Unmatched: 2}) {
			t.Fatal(s)
		}
	})
}

func TestProfileLifetime(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		d := table(t, 1)
		c := start(t, d, hlr)
		check := func() {
			t.Helper()
			if got, ok := d.Resolve(hlr, c.OTID); !ok || got != GatewayV3SRISM {
				t.Fatal("lost operation and context binding")
			}
		}
		check()
		stale := hlr
		stale.Generation++
		if _, ok := d.Resolve(stale, c.OTID); ok {
			t.Fatal("stale peer resolved transaction")
		}
		r := codec.SRISMResponse{Kind: codec.Continue, DTID: c.OTID, OTID: "\x01", Accept: true, InvokeID: 1, Reply: result}
		if err := d.Receive(hlr, r); err != nil {
			t.Fatal(err)
		}
		check()
		if got := d.Stats(); got != (Stats{Dialogues: 1, Unmatched: 1}) {
			t.Fatal(got)
		}
		// The deadline can win between profile lookup and application.
		time.Sleep(2 * time.Second)
		if _, ok := d.Resolve(hlr, c.OTID); ok {
			t.Fatal("profile outlived dialogue")
		}
		if err := d.Receive(hlr, codec.SRISMResponse{Kind: codec.End, DTID: c.OTID}); err != ErrUnmatched {
			t.Fatal(err)
		}
		if got := <-c.Done; got.Err != nil || got.Reply != result {
			t.Fatal("deadline changed published outcome")
		}
	})
}

func response(t *testing.T, peer link.Peer, id codec.TransactionID, invoke int8) link.Message {
	t.Helper()
	wire, err := (codec.SRISMEnd{DTID: id, InvokeID: invoke, Reply: result}).Marshal()
	if err != nil {
		t.Fatal(err)
	}
	return link.Message{From: peer, Data: wire}
}

func receive(d *Table, msg link.Message) error {
	e, err := codec.ParseEnvelope(msg.Data)
	if err != nil {
		return err
	}
	r, err := e.SRISMResponse()
	if err != nil {
		return err
	}
	return d.Receive(msg.From, r)
}

func completed(t *testing.T, c Call) Outcome {
	t.Helper()
	select {
	case out, ok := <-c.Done:
		if !ok {
			t.Fatal("missing outcome")
		}
		if _, ok := <-c.Done; ok {
			t.Fatal("second outcome")
		}
		return out
	default:
		t.Fatal("still pending")
		return Outcome{}
	}
}

func TestReplyIdentityAndCapacity(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		d := table(t, 1)
		c := start(t, d, hlr)
		b, err := codec.ParseSRISMBegin(c.Begin)
		if err != nil || b.OTID != c.OTID || c.OTID != "\x00\x00\x00\x01" || b.InvokeID != 1 {
			t.Fatalf("Begin %+v, %v", b, err)
		}
		for _, msg := range []link.Message{
			response(t, hlr, "\x01", 1),
			response(t, hlr, c.OTID, 2),
			response(t, link.Peer{Node: "other", Generation: 1}, c.OTID, 1),
			response(t, link.Peer{Node: hlr.Node, Generation: 2}, c.OTID, 1),
		} {
			if err := receive(d, msg); err != ErrUnmatched {
				t.Fatalf("unrelated message: %v", err)
			}
		}
		if err := receive(d, link.Message{From: hlr, Data: c.Begin}); err != codec.ErrTCAP {
			t.Fatalf("wrong direction: %v", err)
		}
		if _, err := d.Start(context.Background(), hlr, req, time.Second); err != ErrCapacity {
			t.Fatalf("capacity: %v", err)
		}
		msg := response(t, hlr, c.OTID, 1)
		if err := receive(d, msg); err != nil {
			t.Fatal(err)
		}
		if err := receive(d, msg); err != ErrUnmatched {
			t.Fatalf("duplicate: %v", err)
		}
		if out := completed(t, c); out != (Outcome{Reply: result}) {
			t.Fatalf("outcome = %+v", out)
		}
		if got := d.Stats(); got != (Stats{Unmatched: 5}) {
			t.Fatalf("stats %+v", got)
		}
	})
}

func TestTimeoutAndLateReply(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		d := table(t, 1)
		first := start(t, d, hlr)
		time.Sleep(time.Second - time.Nanosecond)
		if n := d.Stats().Dialogues; n != 1 {
			t.Fatal("early timeout")
		}
		time.Sleep(time.Nanosecond)
		synctest.Wait()
		if out := completed(t, first); out != (Outcome{Err: ErrTimeout}) {
			t.Fatalf("outcome = %+v", out)
		}
		second := start(t, d, hlr)
		if err := receive(d, response(t, hlr, first.OTID, 1)); err != ErrUnmatched {
			t.Fatalf("late reply: %v", err)
		}
		if err := receive(d, response(t, hlr, second.OTID, 1)); err != nil {
			t.Fatal(err)
		}
		if out := completed(t, second); out.Reply != result {
			t.Fatalf("outcome = %+v", out)
		}
	})
}

func TestGenerationAndSendFailure(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		d := table(t, 3)
		old := start(t, d, hlr)
		next := link.Peer{Node: hlr.Node, Generation: hlr.Generation + 1}
		current, failed := start(t, d, next), start(t, d, next)
		d.Disconnect(hlr)
		d.SendFailed(hlr, current.OTID)
		d.SendFailed(next, failed.OTID)
		for _, c := range []Call{old, failed} {
			if out := completed(t, c); out != (Outcome{Err: ErrTransport}) {
				t.Fatalf("outcome = %+v", out)
			}
		}
		if n := d.Stats().Dialogues; n != 1 {
			t.Fatalf("%d still active", n)
		}
		if err := receive(d, response(t, next, current.OTID, 1)); err != nil {
			t.Fatal(err)
		}
		if out := completed(t, current); out.Reply != result {
			t.Fatalf("outcome = %+v", out)
		}
	})
}

func TestReplyRacingDisconnect(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		d := table(t, 1)
		for range 100 {
			c := start(t, d, hlr)
			msg := response(t, hlr, c.OTID, 1)
			var wg sync.WaitGroup
			var receiveErr error
			wg.Go(func() { receiveErr = receive(d, msg) })
			wg.Go(func() { d.Disconnect(hlr) })
			wg.Wait()
			out := completed(t, c)
			switch receiveErr {
			case nil:
				if out != (Outcome{Reply: result}) {
					t.Fatalf("reply won: %+v", out)
				}
			case ErrUnmatched:
				if out != (Outcome{Err: ErrTransport}) {
					t.Fatalf("disconnect won: %+v", out)
				}
			default:
				t.Fatal(receiveErr)
			}
			if n := d.Stats().Dialogues; n != 0 {
				t.Fatal("leaked dialogue")
			}
		}
	})
}

func TestAdmissionFailures(t *testing.T) {
	if _, err := New(0); err != ErrInvalid {
		t.Fatalf("limit: %v", err)
	}
	d := table(t, 1)
	if _, err := d.Start(context.Background(), hlr, req, 0); err != ErrInvalid {
		t.Fatalf("timeout: %v", err)
	}
	if _, err := d.Start(context.Background(), link.Peer{}, req, time.Second); err != ErrInvalid {
		t.Fatalf("peer: %v", err)
	}
	if _, err := d.Start(context.Background(), hlr, codec.SRISMRequest{}, time.Second); !errors.Is(err, codec.ErrParameter) {
		t.Fatalf("request: %v", err)
	}
	if n := d.Stats().Dialogues; n != 0 {
		t.Fatal("rejected work consumed capacity")
	}
	d.last = math.MaxUint32 - 1
	c := start(t, d, hlr)
	if c.OTID != "\xff\xff\xff\xff" {
		t.Fatalf("last TID: %x", c.OTID)
	}
	d.Disconnect(hlr)
	if _, err := d.Start(context.Background(), hlr, req, time.Second); err != ErrExhausted {
		t.Fatalf("ID wrap: %v", err)
	}
	// Reconnecting a peer cannot reset an exhausted node-wide allocator.
	next := link.Peer{Node: hlr.Node, Generation: hlr.Generation + 1}
	if _, err := d.Start(t.Context(), next, req, time.Second); err != ErrExhausted {
		t.Fatalf("reconnect after exhaustion: %v", err)
	}
	fresh := table(t, 1)
	replacement := start(t, fresh, next)
	if replacement.OTID != "\x00\x00\x00\x01" {
		t.Fatal("fresh allocator did not restart at one")
	}
	if err := fresh.Receive(hlr, codec.SRISMResponse{DTID: replacement.OTID}); err != ErrUnmatched {
		t.Fatalf("stale generation: %v", err)
	}
	if err := receive(fresh, response(t, next, replacement.OTID, 1)); err != nil || completed(t, replacement).Reply != result {
		t.Fatalf("replacement failed: %v", err)
	}
}

func TestConcurrentAdmission(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		const limit = 4
		d := table(t, limit)
		admitted := make(chan Call, 32)
		var wg sync.WaitGroup
		for range cap(admitted) {
			wg.Go(func() {
				c, err := d.Start(context.Background(), hlr, req, time.Second)
				switch err {
				case nil:
					admitted <- c
				case ErrCapacity:
				default:
					t.Errorf("Start: %v", err)
				}
			})
		}
		wg.Wait()
		close(admitted)
		if len(admitted) != limit {
			t.Fatalf("admitted %d, want %d", len(admitted), limit)
		}
		d.Disconnect(hlr)
		seen := make(map[codec.TransactionID]bool)
		for c := range admitted {
			if seen[c.OTID] || completed(t, c).Err != ErrTransport {
				t.Fatalf("bad admission or completion for %x", c.OTID)
			}
			seen[c.OTID] = true
		}
	})
}

func TestDeadlineWinsAtEquality(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		d := table(t, 1)
		c := start(t, d, hlr)
		msg := response(t, hlr, c.OTID, 1)
		time.AfterFunc(time.Second, func() { d.Disconnect(hlr) })
		time.AfterFunc(time.Second, func() {
			if err := receive(d, msg); err != ErrTimeout && err != ErrUnmatched {
				t.Errorf("reply accepted at deadline: %v", err)
			}
		})
		time.Sleep(time.Second)
		synctest.Wait()
		if out := completed(t, c); out != (Outcome{Err: ErrTimeout}) {
			t.Fatalf("outcome = %+v", out)
		}
	})
}

func TestSharedIDSpaceAndPeerBinding(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		d := table(t, 3)
		a := start(t, d, hlr)
		id, err := d.AllocateResponderID()
		if err != nil || id != "\x00\x00\x00\x02" {
			t.Fatal(id, err)
		}
		b := start(t, d, hlr)
		other := link.Peer{Node: hlr.Node, Generation: hlr.Generation + 1}
		c := start(t, d, other)
		r := codec.SRISMResponse{Kind: codec.Continue, Accept: true, DTID: a.OTID, OTID: "\x00\x00"}
		if err := d.Receive(hlr, r); err != nil {
			t.Fatal(err)
		}
		r.DTID = b.OTID
		if err := d.Receive(hlr, r); err != ErrUnmatched {
			t.Fatalf("reused peer ID: %v", err)
		}
		r.DTID = c.OTID
		if err := d.Receive(other, r); err != nil {
			t.Fatalf("other generation: %v", err)
		}
		d.Disconnect(hlr)
		if d.HasRemote(hlr, r.OTID) || !d.HasRemote(other, r.OTID) || completed(t, a).Err != ErrTransport || completed(t, b).Err != ErrTransport {
			t.Fatal("incorrect ownership")
		}
		r.Accept = false
		r.InvokeID, r.Reply = 1, result
		if err := d.Receive(other, r); err != nil || completed(t, c).Reply != result {
			t.Fatal(err)
		}
		d.failInvoke(other, c.OTID, context.Canceled)
		if got := d.Stats(); got != (Stats{Dialogues: 1, Unmatched: 1}) {
			t.Fatal(got)
		}
		d.Disconnect(other)
		if d.Stats().Dialogues != 0 || len(d.remote) != 0 {
			t.Fatal("retained transaction")
		}
		d.last = math.MaxUint32
		if _, err := d.AllocateResponderID(); err != ErrExhausted {
			t.Fatal(err)
		}
	})
}

func TestContinueAtDeadline(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		d := table(t, 1)
		c := start(t, d, hlr)
		r := codec.SRISMResponse{Kind: codec.Continue, Accept: true, OTID: "\x00", DTID: c.OTID, InvokeID: 1, Reply: result}
		time.AfterFunc(time.Second, func() {
			if err := d.Receive(hlr, r); err != ErrUnmatched && err != ErrTimeout {
				t.Errorf("accepted at deadline: %v", err)
			}
		})
		time.Sleep(time.Second)
		synctest.Wait()
		if completed(t, c).Err != ErrTimeout || d.Stats().Dialogues != 0 || d.HasRemote(hlr, r.OTID) {
			t.Fatal("late Continue")
		}
	})
}
