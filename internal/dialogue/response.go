// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Shared response metadata and operation-specific constraints for the dialogue owner.
// SPDX-AI-Date: 2026-12-21

package dialogue

import "github.com/skill215/mapkit/codec"

// Response is internal to the runtime. Each decoder supplies only its
// own typed reply. The table checks the bound profile before completion.
type Response struct {
	SendIMSI    codec.SendIMSIReply
	Phase1SRISM codec.Phase1SRISMReply
	Profile     Profile
	Kind        codec.MessageKind
	OTID, DTID  codec.TransactionID
	Accept      bool
	InvokeID    int8
	SRISM       codec.SRISMReply
	Forward     codec.ForwardSMReply
	Alert       codec.AlertServiceCentreReply
	Report      codec.ReportSMDeliveryStatusReply
	Ready       codec.ReadyForSMReply
	Reject      *codec.ComponentReject
}

func FromSRISM(r codec.SRISMResponse) Response {
	return Response{Profile: GatewayV3SRISM, Kind: r.Kind, OTID: r.OTID, DTID: r.DTID, Accept: r.Accept, InvokeID: r.InvokeID, SRISM: r.Reply, Reject: r.Reject}
}

func FromForward(r codec.ForwardSMResponse) Response {
	return Response{Profile: r.Procedure, Kind: r.Kind, OTID: r.OTID, DTID: r.DTID, Accept: r.Accept, InvokeID: r.InvokeID, Forward: r.Reply, Reject: r.Reject}
}

func FromAlert(r codec.AlertServiceCentreResponse) Response {
	return Response{Profile: codec.AlertV2, Kind: r.Kind, OTID: r.OTID, DTID: r.DTID, Accept: r.Accept, InvokeID: r.InvokeID, Alert: r.Reply, Reject: r.Reject}
}

func FromReport(r codec.ReportSMDeliveryStatusResponse) Response {
	return Response{Profile: codec.GatewayV3ReportSMDeliveryStatus, Kind: r.Kind, OTID: r.OTID, DTID: r.DTID, Accept: r.Accept, InvokeID: r.InvokeID, Report: r.Reply, Reject: r.Reject}
}

func FromReady(r codec.ReadyForSMResponse) Response {
	return Response{Profile: codec.MWDManagementV3, Kind: r.Kind, OTID: r.OTID, DTID: r.DTID, Accept: r.Accept, InvokeID: r.InvokeID, Ready: r.Reply, Reject: r.Reject}
}

func (r Response) HasReply() bool {
	return r.SendIMSI != nil || r.Phase1SRISM != nil || r.SRISM != nil || r.Forward != nil || r.Alert != nil || r.Report != nil || r.Ready != nil
}

func (r Response) checkFamily() error {
	if r.SendIMSI != nil && r.Profile != codec.IMSIRetrievalV2SendIMSI || r.Phase1SRISM != nil && r.Profile != codec.GatewayV1SRISM || r.SRISM != nil && r.Profile != GatewayV3SRISM ||
		r.Ready != nil && r.Profile != codec.MWDManagementV3 ||
		r.Report != nil && r.Profile != codec.GatewayV3ReportSMDeliveryStatus ||
		r.Forward != nil && r.Profile != codec.MTRelayV3 && r.Profile != codec.MORelayV3 ||
		r.Alert != nil && r.Profile != codec.AlertV2 {
		return codec.ErrComponent
	}
	return nil
}

func (r Response) Marshal() ([]byte, error) {
	if err := r.checkFamily(); err != nil {
		return nil, err
	}
	switch r.Profile {
	case codec.IMSIRetrievalV2SendIMSI:
		if r.Kind != codec.End || r.OTID != "" || !r.Accept {
			return nil, codec.ErrDialogue
		}
		return (codec.SendIMSIEnd{DTID: r.DTID, InvokeID: r.InvokeID, Reply: r.SendIMSI, Reject: r.Reject}).Marshal()
	case codec.GatewayV1SRISM:
		if r.Kind != codec.End || r.OTID != "" || r.Accept {
			return nil, codec.ErrDialogue
		}
		return (codec.Phase1SRISMEnd{DTID: r.DTID, InvokeID: r.InvokeID, Reply: r.Phase1SRISM, Reject: r.Reject}).Marshal()
	case codec.MWDManagementV3:
		return (codec.ReadyForSMResponse{Kind: r.Kind, OTID: r.OTID, DTID: r.DTID, Accept: r.Accept, InvokeID: r.InvokeID, Reply: r.Ready, Reject: r.Reject}).Marshal()
	case codec.GatewayV3ReportSMDeliveryStatus:
		return (codec.ReportSMDeliveryStatusResponse{Kind: r.Kind, OTID: r.OTID, DTID: r.DTID, Accept: r.Accept, InvokeID: r.InvokeID, Reply: r.Report, Reject: r.Reject}).Marshal()
	case codec.AlertV2:
		return (codec.AlertServiceCentreResponse{Kind: r.Kind, OTID: r.OTID, DTID: r.DTID, Accept: r.Accept, InvokeID: r.InvokeID, Reply: r.Alert, Reject: r.Reject}).Marshal()
	case GatewayV3SRISM:
		return (codec.SRISMResponse{Kind: r.Kind, OTID: r.OTID, DTID: r.DTID, Accept: r.Accept, InvokeID: r.InvokeID, Reply: r.SRISM, Reject: r.Reject}).Marshal()
	case codec.MTRelayV3, codec.MORelayV3:
		return (codec.ForwardSMResponse{Procedure: r.Profile, Kind: r.Kind, OTID: r.OTID, DTID: r.DTID, Accept: r.Accept, InvokeID: r.InvokeID, Reply: r.Forward, Reject: r.Reject}).Marshal()
	}
	return nil, codec.ErrDialogue
}

// Constraints retains only fields needed for reply validation.
type Constraints struct {
	FailedSMServingNodes      bool
	SMSFSupport               bool
	MaximumRetransmissionTime codec.Optional[uint32]
}

func (r Response) Check(c Constraints) error {
	if err := r.checkFamily(); err != nil {
		return err
	}
	switch r.Profile {
	case codec.GatewayV3ReportSMDeliveryStatus:
		return (codec.ReportSMDeliveryStatusResponse{Reply: r.Report}).CheckServingNodes(c.FailedSMServingNodes)
	case codec.AlertV2, codec.MWDManagementV3, codec.IMSIRetrievalV2SendIMSI, codec.GatewayV1SRISM:
		return nil
	case GatewayV3SRISM:
		return (codec.SRISMResponse{Reply: r.SRISM}).CheckSMSFSupport(c.SMSFSupport)
	case codec.MTRelayV3, codec.MORelayV3:
		switch v := r.Forward.(type) {
		case codec.ForwardSMError:
			return v.CheckRetransmission(c.MaximumRetransmissionTime)
		case *codec.ForwardSMError:
			if v != nil {
				return v.CheckRetransmission(c.MaximumRetransmissionTime)
			}
		}
		return nil
	}
	return codec.ErrDialogue
}
