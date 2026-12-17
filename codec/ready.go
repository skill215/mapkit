// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: ReadyForSM v3 arguments, IMSI conversion and reachability fields.
// SPDX-AI-Date: 2026-12-16

package codec

import wire "github.com/gomaja/go-asn1/telecom/ss7/gsm_map"

// AlertReason identifies the change reported to the HLR by ReadyForSM.
type AlertReason uint8

const (
	MSPresent AlertReason = iota
	MemoryAvailable
)

// ReadyForSMRequest is the IMSI form of ReadyForSM under mwdMngtContext-v3.
// Indicator selects NoNodeIndicator, GPRSNode or IMSNode. The unmarked
// form covers the VLR path. An explicit zero time is different from absence.
type ReadyForSMRequest struct {
	IMSI                      string
	AlertReason               AlertReason
	Indicator                 NodeIndicator
	MaximumUEAvailabilityTime Optional[uint32]
	Extensions                Extensions
}

// ReadyForSMBegin carries one confirmed operation 66 Invoke.
type ReadyForSMBegin struct {
	OTID     TransactionID
	InvokeID int8
	Request  ReadyForSMRequest
}

func (r ReadyForSMRequest) validate() error {
	if !decimal(r.IMSI, 6) || r.AlertReason > MemoryAvailable {
		return ErrParameter
	}
	switch r.Indicator {
	case NoNodeIndicator, GPRSNode, IMSNode:
	default:
		return ErrParameter
	}
	// TS 29.002 clause 12.4.3 associates this time with reachability
	// notifications from an SGSN or MSC.
	if r.MaximumUEAvailabilityTime.Present() && (r.AlertReason != MSPresent || r.Indicator == IMSNode) {
		return ErrParameter
	}
	return nil
}

// Marshal encodes a TC-Begin with a v3 message waiting data management AARQ.
func (b ReadyForSMBegin) Marshal() ([]byte, error) {
	r := b.Request
	if err := r.validate(); err != nil {
		return nil, err
	}
	c, err := r.Extensions.encode()
	if err != nil {
		return nil, err
	}
	w := wire.ReadyForSMArg{
		Imsi:                           digits(r.IMSI, 6),
		AlertReason:                    wire.AlertReason(r.AlertReason),
		AlertReasonIndicator:           null(r.Indicator == GPRSNode),
		AdditionalAlertReasonIndicator: null(r.Indicator == IMSNode),
		ExtensionContainer:             c,
		MaximumUeAvailabilityTime:      timeBytes(r.MaximumUEAvailabilityTime),
	}
	param, err := encoded(w.MarshalBER())
	if err != nil {
		return nil, err
	}
	return marshalBegin(MWDManagementV3, b.OTID, b.InvokeID, param)
}

// ParseReadyForSMBegin decodes one complete ReadyForSM Begin.
func ParseReadyForSMBegin(data []byte) (ReadyForSMBegin, error) {
	e, err := ParseEnvelope(data)
	if err != nil {
		return ReadyForSMBegin{}, err
	}
	return e.ReadyForSMBegin()
}

// ReadyForSMBegin checks the original context, opcode and argument.
func (e Envelope) ReadyForSMBegin() (ReadyForSMBegin, error) {
	p, err := e.Procedure()
	if err != nil {
		return ReadyForSMBegin{}, err
	}
	if p != MWDManagementV3 {
		return ReadyForSMBegin{}, ErrDialogue
	}
	i := e.components[0].Invoke
	var w wire.ReadyForSMArg
	if w.UnmarshalBER(i.Parameter) != nil || w.AlertReason < 0 || w.AlertReason > wire.AlertReasonMemoryAvailable {
		return ReadyForSMBegin{}, ErrParameter
	}
	r := ReadyForSMRequest{
		IMSI: parseDigits(w.Imsi, 6), AlertReason: AlertReason(w.AlertReason),
		MaximumUEAvailabilityTime: readTime(w.MaximumUeAvailabilityTime),
	}
	switch {
	case w.AlertReasonIndicator != nil && w.AdditionalAlertReasonIndicator != nil:
		return ReadyForSMBegin{}, ErrParameter
	case w.AlertReasonIndicator != nil:
		r.Indicator = GPRSNode
	case w.AdditionalAlertReasonIndicator != nil:
		r.Indicator = IMSNode
	}
	if err = r.validate(); err != nil {
		return ReadyForSMBegin{}, err
	}
	r.Extensions, err = (*Diagnostics)(nil).extensions("readyArgument", w.ExtensionContainer, w.ExtData_)
	if err != nil {
		return ReadyForSMBegin{}, err
	}
	return ReadyForSMBegin{OTID: e.otid, InvokeID: int8(i.InvokeID), Request: r}, nil
}
