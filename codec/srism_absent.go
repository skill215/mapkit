// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Opt-in Gateway v3 absentSubscriberSM and procedure-specific parameter rules.
// SPDX-AI-Date: 2026-12-18

package codec

// SRISMProfile selects the backward Gateway v3 reply set. It is a local
// policy, never negotiated by the dialogue or inferred from an IMSI.
type SRISMProfile uint8

const (
	// SRISMLegacy accepts SRISMResult and UnknownSubscriber.
	SRISMLegacy SRISMProfile = iota
	// SRISMWithAbsentSubscriberSM also accepts local error 6.
	SRISMWithAbsentSubscriberSM
	// SRISMRequireAbsentIMSI is for HLR to IP-SM-GW with UNRI clear.
	// It requires IMSI on local error 6 only.
	SRISMRequireAbsentIMSI
)

// Valid reports whether p is a supported profile.
func (p SRISMProfile) Valid() bool { return p <= SRISMRequireAbsentIMSI }

// SRISMAbsentSubscriberSM is a Gateway v3 ReturnError with local code 6.
// A missing parameter, an empty SEQUENCE and a present zero diagnostic
// are distinct. RequestedRetransmissionTime and UserIdentifierAlert are
// not valid in this procedure.
type SRISMAbsentSubscriberSM struct {
	Parameter Optional[AbsentSubscriberSMParam]
}

func (SRISMAbsentSubscriberSM) isSRISMError() {}
func (SRISMAbsentSubscriberSM) isSRISMReply() {}

// CheckProfile checks the reply set and procedure-specific field policy.
// It does not encode the frame or check dialogue sequencing. Applications
// with per-subscriber UNRI state can apply a stricter policy per reply.
func (r SRISMResponse) CheckProfile(p SRISMProfile) error {
	if !p.Valid() {
		return ErrParameter
	}
	switch v := r.Reply.(type) {
	case nil, SRISMResult, UnknownSubscriber:
		return nil
	case *SRISMResult:
		if v != nil {
			return nil
		}
	case *UnknownSubscriber:
		if v != nil {
			return nil
		}
	case *SRISMAbsentSubscriberSM:
		if v != nil {
			return v.check(p)
		}
	case SRISMAbsentSubscriberSM:
		return v.check(p)
	}
	return ErrComponent
}

func (e SRISMAbsentSubscriberSM) check(p SRISMProfile) error {
	if p == SRISMLegacy {
		return ErrComponent
	}
	v, _ := e.Parameter.Get()
	if v.RequestedRetransmissionTime.Present() || v.UserIdentifierAlert != "" ||
		p == SRISMRequireAbsentIMSI && !decimal(v.IMSI, 6) {
		return ErrParameter
	}
	return nil
}

func (e SRISMAbsentSubscriberSM) marshal() ([]byte, error) {
	if err := e.check(SRISMWithAbsentSubscriberSM); err != nil {
		return nil, err
	}
	if v, ok := e.Parameter.Get(); ok {
		return marshalAbsentSMParam(v)
	}
	return nil, nil
}

func parseSRISMAbsent(b []byte, p SRISMProfile, d *Diagnostics) (SRISMAbsentSubscriberSM, error) {
	var e SRISMAbsentSubscriberSM
	if len(b) != 0 {
		param, err := parseAbsentSMParam(b, GatewayV3SRISM, d)
		if err != nil {
			return e, err
		}
		e.Parameter = Some(param)
	}
	return e, e.check(p)
}
