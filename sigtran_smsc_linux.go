// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Internal SMSC DATA with omitted RC, bounded association retirement and submission accounting.
// SPDX-AI-Date: 2026-12-19

//go:build linux && mapkit_sctp

package mapkit

import (
	"context"
	"errors"
	"time"

	m3ua "github.com/gomaja/go-m3ua"
	"github.com/gomaja/go-m3ua/messages"
	"github.com/gomaja/go-m3ua/messages/params"
)

// One instance per SMSC association. The link's only writer owns send.
// expire asks the independent lifetime owner to interrupt the association.
type smscWriter struct {
	send    func(messages.M3UA) (int, error)
	timeout time.Duration
	expire  func()
}

func (w *smscWriter) write(ctx context.Context, req m3ua.DataRequest) (int, error) {
	key := req.AS
	if !key.RoutingContextSet || key.RoutingContext != 0 || !key.NetworkAppearanceSet || key.NetworkAppearance != 8 ||
		w.send == nil || w.expire == nil || w.timeout <= 0 {
		return 0, ErrConfig
	}
	p := req.ProtocolData
	pd := params.NewProtocolData(p.OriginatingPointCode, p.DestinationPointCode, p.ServiceIndicator,
		p.NetworkIndicator, p.MessagePriority, p.SignallingLinkSelection, p.Data)
	data := messages.NewData(params.NewNetworkAppearance(key.NetworkAppearance), nil, pd, nil)
	size := data.MarshalLen()
	if err := ctx.Err(); err != nil {
		return 0, &m3ua.DataWriteError{Outcome: m3ua.DataNotSent, AS: key, Err: err}
	}

	// WriteSignal has no context. Socket deadlines also affect control
	// traffic. Keep the call synchronous and join a winning watchdog before
	// the writer can leave this frame, even if the send reports late success.
	stopped := make(chan struct{})
	timer := time.AfterFunc(w.timeout, func() {
		defer close(stopped)
		w.expire()
	})
	n, err := w.send(data)
	if !timer.Stop() {
		<-stopped
		err = errors.Join(err, context.DeadlineExceeded)
	}

	// The raw API counts the whole M3UA message. writeFrame counts UDT
	// octets. A zero return alone says nothing about delivery.
	if err == nil && n == size {
		return len(p.Data), nil
	}
	var failure *m3ua.DataWriteError
	if n == 0 && errors.As(err, &failure) &&
		(failure.Outcome == m3ua.DataNotSent || failure.Outcome == m3ua.DataSendIndeterminate) {
		return 0, err
	}
	if err == nil {
		err = m3ua.ErrPartialDataWrite
	}
	return 0, &m3ua.DataWriteError{Outcome: m3ua.DataSendIndeterminate, AS: key, Err: err}
}
