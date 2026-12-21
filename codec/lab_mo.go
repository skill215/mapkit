// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Explicit test-only MO omission and exact preflight sizing.
// SPDX-AI-Date: 2026-12-21

package codec

import "github.com/skill215/mapkit/sms"

// LabMOWithoutIMSIRequest is a negative test stimulus. An ordinary MO
// sender must supply IMSI. This type cannot be used as a ForwardSMRequest.
type LabMOWithoutIMSIRequest struct {
	ServiceCentre Address
	Origin        Address
	TPDU          sms.TPDU
}

// LabMOWithoutIMSIBegin carries only the mandatory RP fields.
type LabMOWithoutIMSIBegin struct {
	OTID     TransactionID
	InvokeID int8
	Request  LabMOWithoutIMSIRequest
}

// Marshal with any four-octet OTID and Invoke 1 has exactly the same length
// as StartLabMOWithoutIMSI for this request. It reserves no transaction.
func (b LabMOWithoutIMSIBegin) Marshal() ([]byte, error) {
	r := MOForwardSMRequest{SMRPDA: SMRPDA{ServiceCentre: Some(b.Request.ServiceCentre)}, SMRPOA: SMRPOA{MSISDN: Some(b.Request.Origin)}, TPDU: b.Request.TPDU}
	a, err := r.relayArgument()
	if err != nil {
		return nil, err
	}
	param, err := encoded(a.MarshalBER())
	if err != nil {
		return nil, err
	}
	return marshalBegin(MORelayV3, b.OTID, b.InvokeID, param)
}
