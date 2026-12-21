// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Typed application callbacks over the shared inbound stream.
// SPDX-AI-Date: 2026-12-21

package mapkit

import "context"

// Handlers supplies the application decisions for a Serve loop.
type Handlers struct {
	OnSRISM                  func(context.Context, *SRISMInbound) error
	OnMTForwardSM            func(context.Context, *MTForwardSMInbound) error
	OnMOForwardSM            func(context.Context, *MOForwardSMInbound) error
	OnAlertServiceCentre     func(context.Context, *AlertServiceCentreInbound) error
	OnReportSMDeliveryStatus func(context.Context, *ReportSMDeliveryStatusInbound) error
	OnReadyForSM             func(context.Context, *ReadyForSMInbound) error
}

// Serve dispatches the same inbound stream as Receive. One loop runs one
// handler at a time, outside protocol locks. Run a fixed number of loops
// for parallelism. All consumers compete for requests, with no fan-out.
//
// An unconfigured operation receives an unrecognized-operation Reject.
// Register the same handler set on all workers sharing the stream.
// Each handler must decide before returning and honor cancellation. An
// application error or missing decision stops this loop and releases the
// current handle without synthesizing a MAP error. Return nil after a
// disconnect or inbound expiry to keep the worker serving other peers.
// Returning the callback context's error in those cases stops the worker.
// A failed local submission remains an error. A remote Abort cancels
// its own callback. Returning that cause or context.Canceled in response
// allows the worker to continue while the Serve context remains live.
func (n *Node) Serve(ctx context.Context, h Handlers) error {
	if h.OnSRISM == nil && h.OnMTForwardSM == nil && h.OnMOForwardSM == nil &&
		h.OnAlertServiceCentre == nil && h.OnReportSMDeliveryStatus == nil && h.OnReadyForSM == nil {
		return ErrConfig
	}
	for {
		in, err := n.Receive(ctx)
		if err != nil {
			return err
		}
		if err := dispatch(ctx, h, in); err != nil {
			// A remote Abort cancels just this handler. Keep the worker
			// available unless the application reported a separate error.
			if cause, ok := in.Err().(AbortCause); ok && (err == cause || err == context.Canceled) && ctx.Err() == nil {
				continue
			}
			return err
		}
	}
}

func dispatch(ctx context.Context, h Handlers, in Inbound) error {
	state := in.state()
	// Retirement may win after Receive has transferred ownership.
	select {
	case <-in.Done():
		return nil
	default:
	}
	call, cancel := context.WithDeadline(ctx, in.Info().Deadline)
	defer cancel()
	stop := context.AfterFunc(state.life, cancel)
	defer stop()
	defer in.Ignore() // Release any unused handle on failure or panic.
	missing := func() error {
		err := state.Reject(call, Problem{Class: InvokeProblem, Code: 1})
		if err == nil {
			return nil
		}
		// No application callback ran. Retirement can race the Reject.
		return state.dispatchResult(ctx, err)
	}
	var err error
	switch req := in.(type) {
	case *SendIMSIInbound, *Phase1SRISMInbound:
		return missing()
	case *ReadyForSMInbound:
		if h.OnReadyForSM == nil {
			return missing()
		}
		err = h.OnReadyForSM(call, req)
	case *ReportSMDeliveryStatusInbound:
		if h.OnReportSMDeliveryStatus == nil {
			return missing()
		}
		err = h.OnReportSMDeliveryStatus(call, req)
	case *AlertServiceCentreInbound:
		if h.OnAlertServiceCentre == nil {
			return missing()
		}
		err = h.OnAlertServiceCentre(call, req)
	case *SRISMInbound:
		if h.OnSRISM == nil {
			return missing()
		}
		err = h.OnSRISM(call, req)
	case *MTForwardSMInbound:
		if h.OnMTForwardSM == nil {
			return missing()
		}
		err = h.OnMTForwardSM(call, req)
	case *MOForwardSMInbound:
		if h.OnMOForwardSM == nil {
			return missing()
		}
		err = h.OnMOForwardSM(call, req)
	default:
		return ErrConfig
	}
	if err != nil {
		// An explicit application error can equal the handle's own error.
		return err
	}
	return state.dispatchResult(ctx, ErrUndecided)
}

// Only a live handle still requires a decision. Check the absolute deadline
// under the same lock as retirement, even if the timer has not run yet.
func (in *inbound) dispatchResult(ctx context.Context, liveErr error) error {
	n := in.key.peer.node
	n.mu.Lock()
	defer n.mu.Unlock()
	if in.sendFailed {
		return in.err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if n.stopped() {
		return ErrClosed
	}
	if in.availableLocked() == nil {
		return liveErr
	}
	return nil
}
