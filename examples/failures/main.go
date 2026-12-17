// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Synthetic application scenario with typed TCAP failures and MAP outcomes.
// SPDX-AI-Date: 2026-12-16

// Command failures runs an application-owned script over a memory link.
// Each case uses a new dialogue. No transaction IDs enter the script.
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/skill215/mapkit"
)

type action func(context.Context, *mapkit.SRISMInbound) error

// The application chooses actions and assigns its own result labels.
var script = []action{
	func(ctx context.Context, in *mapkit.SRISMInbound) error {
		return in.Abort(ctx, mapkit.UserAbort{Reason: mapkit.UserResourceLimitation})
	},
	func(ctx context.Context, in *mapkit.SRISMInbound) error {
		if err := in.Continue(ctx); err != nil {
			return err
		}
		return in.Abort(ctx, mapkit.ProviderAbort{Source: mapkit.TransactionProvider, Cause: 4})
	},
	func(ctx context.Context, in *mapkit.SRISMInbound) error {
		return in.Abort(ctx, mapkit.DialogueRefusal{Diagnostic: 2, AlternativeVersion: 2})
	},
	func(ctx context.Context, in *mapkit.SRISMInbound) error {
		return in.Reject(ctx, mapkit.Problem{Class: mapkit.InvokeProblem, Code: 1})
	},
	func(ctx context.Context, in *mapkit.SRISMInbound) error {
		return in.ReturnError(ctx, mapkit.UnknownSubscriber{})
	},
}

func label(out mapkit.SRISMOutcome) (string, error) {
	var user mapkit.UserAbort
	var provider mapkit.ProviderAbort
	var refusal mapkit.DialogueRefusal
	var reject mapkit.ComponentReject
	switch {
	case errors.As(out.Err, &user):
		return "user_abort", nil
	case errors.As(out.Err, &provider):
		return "provider_abort", nil
	case errors.As(out.Err, &refusal):
		return "dialogue_refusal", nil
	case errors.As(out.Err, &reject):
		return "component_reject", nil
	case out.Err != nil:
		return "", out.Err
	}
	switch out.Reply.(type) {
	case mapkit.UnknownSubscriber:
		return "map_error", nil
	case mapkit.SRISMResult:
		return "result", nil
	}
	return "", errors.New("unexpected outcome")
}

func run(w io.Writer) error {
	client, err := mapkit.NewNode(mapkit.Config{ID: "gmsc"})
	if err != nil {
		return err
	}
	defer client.Close()
	server, err := mapkit.NewNode(mapkit.Config{ID: "hlr"})
	if err != nil {
		return err
	}
	defer server.Close()
	peer, _, err := mapkit.ConnectMemory(client, server, 8)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	exit := make(chan error, 1)
	go func() {
		// One worker and one request at a time make this script deterministic.
		i := 0
		exit <- server.Serve(ctx, mapkit.Handlers{OnSRISM: func(ctx context.Context, in *mapkit.SRISMInbound) error {
			if i >= len(script) {
				return errors.New("unexpected request")
			}
			act := script[i]
			i++
			return act(ctx, in)
		}})
	}()
	query := mapkit.SRISMRequest{MSISDN: "99900001234", ServiceCentreAddress: "99900002"}
	for range script {
		var done <-chan mapkit.SRISMOutcome
		done, err = peer.SubmitSRISM(ctx, query)
		if err != nil {
			break
		}
		var name string
		name, err = label(<-done)
		if err != nil {
			break
		}
		if _, err = fmt.Fprintln(w, name); err != nil {
			break
		}
	}
	cancel()
	if workerErr := <-exit; workerErr != context.Canceled {
		return workerErr
	}
	return err
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
