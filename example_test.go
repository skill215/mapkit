// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Runnable asynchronous SRI-SM and per-generation transport examples.
// SPDX-AI-Date: 2026-12-17

package mapkit_test

import (
	"context"
	"fmt"
	"time"

	"github.com/skill215/mapkit"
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
