// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Single-invoke starts and direct reply owners for lookup profiles and lab MO.
// SPDX-AI-Date: 2026-12-21

package dialogue

import (
	"context"
	"time"

	"github.com/skill215/mapkit/codec"
	"github.com/skill215/mapkit/internal/link"
)

func (t *Table) StartLabMO(ctx context.Context, peer link.Peer, req codec.LabMOWithoutIMSIRequest, timeout time.Duration) (CallOf[codec.ForwardSMReply], error) {
	return startTransaction(t, ctx, peer, timeout, codec.MORelayV3, Constraints{}, func(tid codec.TransactionID, id int8) ([]byte, error) {
		return (codec.LabMOWithoutIMSIBegin{OTID: tid, InvokeID: id, Request: req}).Marshal()
	}, func(out completion) codec.ForwardSMReply { return out.forward })
}

func (t *Table) StartSendIMSI(ctx context.Context, peer link.Peer, req codec.SendIMSIRequest, timeout time.Duration) (CallOf[codec.SendIMSIReply], error) {
	return startTransaction(t, ctx, peer, timeout, codec.IMSIRetrievalV2SendIMSI, Constraints{}, func(tid codec.TransactionID, id int8) ([]byte, error) {
		return (codec.SendIMSIBegin{OTID: tid, InvokeID: id, Request: req}).Marshal()
	}, func(out completion) codec.SendIMSIReply { return out.sendIMSI })
}

func FromSendIMSI(v codec.SendIMSIEnd) Response {
	return Response{Profile: codec.IMSIRetrievalV2SendIMSI, Kind: codec.End, DTID: v.DTID, Accept: true, InvokeID: v.InvokeID, SendIMSI: v.Reply, Reject: v.Reject}
}

func (t *Table) StartPhase1SRISM(ctx context.Context, peer link.Peer, req codec.Phase1SRISMRequest, timeout time.Duration) (CallOf[codec.Phase1SRISMReply], error) {
	return startTransaction(t, ctx, peer, timeout, codec.GatewayV1SRISM, Constraints{}, func(tid codec.TransactionID, id int8) ([]byte, error) {
		return (codec.Phase1SRISMBegin{OTID: tid, InvokeID: id, Request: req}).Marshal()
	}, func(out completion) codec.Phase1SRISMReply { return out.phase1SRISM })
}

func FromPhase1SRISM(v codec.Phase1SRISMEnd) Response {
	return Response{Profile: codec.GatewayV1SRISM, Kind: codec.End, DTID: v.DTID, Accept: false, InvokeID: v.InvokeID, Phase1SRISM: v.Reply, Reject: v.Reject}
}
