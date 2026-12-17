// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Memory-only early ingress, call correlation, cancellation and reverse responses.
// SPDX-AI-Date: 2026-12-17

// Command correlation matches three identical in-memory queries without
// using request values, arrival positions or a shared transaction counter.
package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/skill215/mapkit"
	"github.com/skill215/mapkit/codec"
)

type key struct {
	local, peer string
	generation  uint64
	tid         codec.TransactionID
	invoke      int8
}

type operation struct {
	number int
	call   *mapkit.SRISMCall
}

func run(ctx context.Context, w io.Writer) error {
	a, err := mapkit.NewNode(mapkit.Config{ID: "caller"})
	if err != nil {
		return err
	}
	defer a.Close()
	b, err := mapkit.NewNode(mapkit.Config{ID: "responder"})
	if err != nil {
		return err
	}
	defer b.Close()
	p, _, err := mapkit.ConnectMemory(a, b, 4)
	if err != nil {
		return err
	}

	// Receive can win the race with Start. Hand handles to a single
	// registry owner. Only that owner looks up or removes operations.
	ctx, stop := context.WithCancel(ctx)
	const count = 3
	inbox := make(chan mapkit.Inbound, count)
	joined := make(chan struct{})
	var receiveErr error // Read only after inbox closes.
	go func() {
		defer close(joined)
		defer close(inbox)
		for range count {
			in, err := b.Receive(ctx)
			if err != nil {
				receiveErr = err
				return
			}
			inbox <- in
		}
	}()
	live := make(map[key]operation)
	defer func() {
		stop()
		for _, op := range live {
			<-op.call.Done()
		}
		<-joined
	}()

	middle, cancel := context.WithCancel(ctx)
	defer cancel()
	q := mapkit.SRISMRequest{MSISDN: "99900001234", ServiceCentreAddress: "99900002"}
	for i := 1; i <= count; i++ {
		lifetime := ctx
		if i == 2 {
			lifetime = middle
		}
		c, err := p.StartSRISM(lifetime, q)
		if err != nil {
			return err
		}
		info := c.Info()
		if !info.BeginEnqueued {
			return fmt.Errorf("local refusal: %w", (<-c.Done()).Err)
		}
		k := key{info.LocalID, info.PeerID, info.Generation, info.TransactionID, info.InvokeID}
		live[k] = operation{i, c}
	}

	// This batch deliberately delays decisions until all requests arrive.
	var batch [count]mapkit.Inbound
	for i := range batch {
		var ok bool
		if batch[i], ok = <-inbox; !ok {
			return receiveErr
		}
	}
	cancel()
	for i := len(batch) - 1; i >= 0; i-- {
		in, ok := batch[i].(*mapkit.SRISMInbound)
		if !ok || in.Request() != q {
			return fmt.Errorf("unexpected inbound request")
		}
		h := in.Info()
		// A memory pair shares its generation. Separate SIGTRAN processes
		// have independent generations and cannot use this local key.
		k := key{h.PeerID, h.LocalID, h.Generation, h.TransactionID, h.InvokeID}
		op, ok := live[k]
		if !ok || op.call.Info().Procedure != mapkit.GatewayV3SRISM {
			return fmt.Errorf("unmatched invoke")
		}
		if op.number == 2 {
			if err := in.Ignore(); err != nil {
				return err
			}
		} else {
			result := mapkit.SRISMResult{IMSI: "001010000000042", NetworkNodeNumber: fmt.Sprintf("9990000%d", op.number)}
			if err := in.Respond(ctx, result); err != nil {
				return err
			}
		}
		out := <-op.call.Done()
		delete(live, k)
		if op.number == 2 && out.Err == context.Canceled {
			fmt.Fprintln(w, "2 canceled")
			continue
		}
		r, ok := out.Reply.(mapkit.SRISMResult)
		if !ok || out.Err != nil || op.number == 2 {
			return fmt.Errorf("unexpected outcome for %d: %v", op.number, out.Err)
		}
		fmt.Fprintf(w, "%d served by %s\n", op.number, r.NetworkNodeNumber)
	}
	return nil
}

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := run(ctx, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
