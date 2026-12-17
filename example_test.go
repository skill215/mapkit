// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Runnable asynchronous SRI-SM, memory correlation and per-generation transport examples.
// SPDX-AI-Date: 2026-12-17

package mapkit_test

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/skill215/mapkit"
	"github.com/skill215/mapkit/codec"
)

func ExamplePeer_SubmitSRISM() {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	client, err := mapkit.NewNode(mapkit.Config{ID: "gmsc"})
	if err != nil {
		panic(err)
	}
	defer client.Close()
	server, err := mapkit.NewNode(mapkit.Config{ID: "hlr"})
	if err != nil {
		panic(err)
	}
	defer server.Close()
	peer, _, err := mapkit.ConnectMemory(client, server, 8)
	if err != nil {
		panic(err)
	}

	done, err := peer.SubmitSRISM(ctx, mapkit.SRISMRequest{
		MSISDN: "99900001234", ServiceCentreAddress: "99900002",
	})
	if err != nil {
		panic(err)
	}
	// The request is in flight. This example handles it on the same goroutine.
	raw, err := server.Receive(ctx)
	if err != nil {
		panic(err)
	}
	in := raw.(*mapkit.SRISMInbound)
	err = in.Respond(ctx, mapkit.SRISMResult{
		IMSI: "001010000000042", NetworkNodeNumber: "99900003",
	})
	if err != nil {
		panic(err)
	}

	out := <-done
	if out.Err != nil {
		panic(out.Err)
	}
	switch out.Reply.(type) {
	case mapkit.SRISMResult:
		fmt.Println("routing result received")
	case mapkit.UnknownSubscriber:
		fmt.Println("unknown subscriber")
	}
	// Output: routing result received
}

// A local simulator can receive the Begin before Start returns. Hold one
// application lock across admission and publication, then look up the
// original policy revision under the same lock on the receiving side.
func ExampleCall_Info() {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	a, err := mapkit.NewNode(mapkit.Config{ID: "caller"})
	if err != nil {
		panic(err)
	}
	defer a.Close()
	b, err := mapkit.NewNode(mapkit.Config{ID: "responder"})
	if err != nil {
		panic(err)
	}
	defer b.Close()
	p, _, err := mapkit.ConnectMemory(a, b, 8)
	if err != nil {
		panic(err)
	}

	type key struct {
		local, peer string
		generation  uint64
		tid         codec.TransactionID
		invoke      int8
	}
	var mu sync.Mutex
	live := make(map[key]int)
	receiver := make(chan error, 1)
	go func() {
		raw, err := b.Receive(ctx)
		if err != nil {
			receiver <- err
			return
		}
		in, sri := raw.(*mapkit.SRISMInbound)
		h := raw.Info()
		mu.Lock()
		revision, found := live[key{h.PeerID, h.LocalID, h.Generation, h.TransactionID, h.InvokeID}]
		mu.Unlock()
		if !sri || !found || ctx.Err() != nil {
			receiver <- raw.Ignore()
			return
		}
		fmt.Println("matched revision", revision)
		receiver <- in.ReturnError(ctx, mapkit.UnknownSubscriber{})
	}()

	mu.Lock()
	revision := 7
	call, err := p.StartSRISM(ctx, mapkit.SRISMRequest{
		MSISDN: "99900001234", ServiceCentreAddress: "99900002",
	})
	if err != nil {
		mu.Unlock()
		panic(err)
	}
	i := call.Info()
	k := key{i.LocalID, i.PeerID, i.Generation, i.TransactionID, i.InvokeID}
	if i.BeginEnqueued && i.Procedure == mapkit.GatewayV3SRISM {
		live[k] = revision
	}
	mu.Unlock()

	out := <-call.Done()
	mu.Lock()
	delete(live, k)
	mu.Unlock()
	cancel()
	if err := <-receiver; err != nil {
		panic(err)
	}
	fmt.Printf("enqueued %t, reply %T, error %v\n", i.BeginEnqueued, out.Reply, out.Err)
	// Output:
	// matched revision 7
	// enqueued true, reply codec.UnknownSubscriber, error <nil>
}

func ExamplePeer_TransportStats() {
	a, err := mapkit.NewNode(mapkit.Config{ID: "a"})
	if err != nil {
		panic(err)
	}
	defer a.Close()
	b, err := mapkit.NewNode(mapkit.Config{ID: "b"})
	if err != nil {
		panic(err)
	}
	defer b.Close()
	old, _, err := mapkit.ConnectMemory(a, b, 8)
	if err != nil {
		panic(err)
	}
	old.Close()
	current, _, err := mapkit.ConnectMemory(a, b, 8)
	if err != nil {
		panic(err)
	}
	before, after := old.TransportStats(), current.TransportStats()
	fmt.Println(old.ID() == current.ID(), before.Generation != after.Generation)
	fmt.Println(before.Retired, after.Retired)
	// Output:
	// true true
	// true false
}
