// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: IMSI retrieval v2 and GSM 09.02 phase 1 address and result adapters.
// SPDX-AI-Date: 2026-12-21

package codec

import (
	wire "github.com/gomaja/go-asn1/telecom/ss7/gsm_map"
	phase1 "github.com/gomaja/go-asn1/telecom/ss7/gsm_map/gsm0902_v3_11_0"
)

// SendIMSIRequest contains the originating ISDN address.
type SendIMSIRequest struct{ MSISDN Address }

// SendIMSIResult is a bare IMSI.
type SendIMSIResult struct{ IMSI string }

// Phase1SRISMRequest is the three-field phase 1 SRI-SM argument.
type Phase1SRISMRequest struct {
	MSISDN               Address
	Priority             bool
	ServiceCentreAddress Address
}

// Phase1LocationInfoWithLMSI supports the MSC branch without an LMSI.
type Phase1LocationInfoWithLMSI struct{ MSCNumber Address }

// Phase1SRISMResult carries a serving MSC independent of the signaling route.
type Phase1SRISMResult struct {
	IMSI     string
	Location Phase1LocationInfoWithLMSI
}

func validISDN(a Address) bool { return a.Type.Plan() == 1 && decimal(a.Digits, 1) }
func (r SendIMSIRequest) argument() ([]byte, error) {
	if !validISDN(r.MSISDN) {
		return nil, ErrParameter
	}
	return encoded(wire.MarshalBERISDNAddressString(&wire.BERValue[wire.ISDNAddressString]{Value: encodeAddress(r.MSISDN.Digits, r.MSISDN.Type)}))
}
func parseSendIMSIArgument(b []byte) (SendIMSIRequest, error) {
	v, err := wire.UnmarshalBERISDNAddressString(b)
	if err != nil {
		return SendIMSIRequest{}, ErrParameter
	}
	a := parseAddress(v.Value)
	if !validISDN(a) {
		return SendIMSIRequest{}, ErrParameter
	}
	return SendIMSIRequest{MSISDN: a}, nil
}
func (r SendIMSIResult) parameter() ([]byte, error) {
	imsi := digits(r.IMSI, 6)
	if imsi == nil {
		return nil, ErrParameter
	}
	return encoded(wire.MarshalBERIMSI(&wire.BERValue[wire.IMSI]{Value: imsi}))
}
func parseSendIMSIResult(b []byte) (SendIMSIReply, error) {
	v, err := wire.UnmarshalBERIMSI(b)
	if err != nil {
		return nil, ErrParameter
	}
	s := parseDigits(v.Value, 6)
	if s == "" {
		return nil, ErrParameter
	}
	return SendIMSIResult{IMSI: s}, nil
}

func (r Phase1SRISMRequest) argument() ([]byte, error) {
	if !validISDN(r.MSISDN) || !validISDN(r.ServiceCentreAddress) {
		return nil, ErrParameter
	}
	a := phase1.SendRoutingInfoForSMArgument{MsIsdn: encodeAddress(r.MSISDN.Digits, r.MSISDN.Type), SmRPPRI: r.Priority, ServiceCentreAddress: encodeAddress(r.ServiceCentreAddress.Digits, r.ServiceCentreAddress.Type)}
	return encoded(a.MarshalBER())
}
func parsePhase1SRISMArgument(b []byte) (Phase1SRISMRequest, error) {
	a, err := phase1.SendRoutingInfoForSMArgumentCodec().DecodeBER(b)
	if err != nil || a.CugInterlock != nil || a.TeleserviceCode != nil {
		return Phase1SRISMRequest{}, ErrParameter
	}
	r := Phase1SRISMRequest{MSISDN: parseAddress(a.MsIsdn), Priority: a.SmRPPRI, ServiceCentreAddress: parseAddress(a.ServiceCentreAddress)}
	if !validISDN(r.MSISDN) || !validISDN(r.ServiceCentreAddress) {
		return Phase1SRISMRequest{}, ErrParameter
	}
	return r, nil
}
func (r Phase1SRISMResult) parameter() ([]byte, error) {
	a := r.Location.MSCNumber
	imsi := digits(r.IMSI, 6)
	if !validISDN(a) || imsi == nil {
		return nil, ErrParameter
	}
	loc := phase1.NewLocationInfoMscNumber(encodeAddress(a.Digits, a.Type))
	res := phase1.SendRoutingInfoForSMResult{Imsi: imsi, Component1: phase1.NewSendRoutingInfoForSMResultComponent1Alternative0(phase1.SendRoutingInfoForSMResultComponent1Alternative0{LocationInfo: loc})}
	return encoded(res.MarshalBER())
}
func parsePhase1SRISMResult(b []byte) (Phase1SRISMReply, error) {
	v, err := phase1.SendRoutingInfoForSMResultCodec().DecodeBER(b)
	if err != nil || v.MwdSet != nil {
		return nil, ErrParameter
	}
	loc := v.Component1.Alternative0
	if loc == nil || loc.LMsId != nil || loc.LocationInfo.MscNumber == nil {
		return nil, ErrParameter
	}
	a := parseAddress(*loc.LocationInfo.MscNumber)
	s := parseDigits(v.Imsi, 6)
	if s == "" || !validISDN(a) {
		return nil, ErrParameter
	}
	return Phase1SRISMResult{IMSI: s, Location: Phase1LocationInfoWithLMSI{MSCNumber: a}}, nil
}
