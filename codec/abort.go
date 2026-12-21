// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: TCAP Abort sources, Gateway and relay refusal and bounded MAP diagnostics.
// SPDX-AI-Date: 2026-12-21

package codec

import (
	"github.com/gomaja/go-asn1-tcap"
	"github.com/gomaja/go-asn1-tcap/gsmmap"
	wire "github.com/gomaja/go-asn1/telecom/ss7/gsm_map"
)

// AbortCause is a typed failure carried by a TC-Abort. Decoders return
// values, so callers can retain diagnostics independently of the frame.
type AbortCause interface {
	error
	isAbortCause()
}

type UserAbortReason uint8

const (
	NoUserInformation UserAbortReason = iota
	UserSpecificReason
	UserResourceLimitation
	ResourceUnavailable
	ProcedureCancellation
)

// UserAbort reports TC-user ABRT, optionally with MAP-UserAbortInfo.
// Detail holds the resource (0..1) or cancellation (0..6) subreason.
type UserAbort struct {
	Reason UserAbortReason
	Detail uint8
}

type ProviderSource uint8

const (
	DialogueProvider ProviderSource = iota
	TransactionProvider
	MAPProvider
	MissingDialogue
)

// ProviderAbort distinguishes a dialogue-provider ABRT, a transaction
// P-Abort cause (0..4), MAP-ProviderAbortInfo (0..1), and a bare Abort
// lacking the expected dialogue portion. Only the middle two carry Cause.
type ProviderAbort struct {
	Source ProviderSource
	Cause  uint8
}

// DialogueRefusal represents a reject-permanent AARE. Diagnostic is a
// service-user or service-provider code. AlternativeVersion records a
// proposed Gateway v1 or v2 context. Zero retains the original context.
// HasReason distinguishes MAP-RefuseInfo reason zero from absence.
type DialogueRefusal struct {
	Procedure          Procedure // Zero defaults to Gateway v3.
	Provider           bool
	Diagnostic         uint8
	AlternativeVersion uint8
	HasReason          bool
	Reason             uint8
}

func (UserAbort) isAbortCause()       {}
func (ProviderAbort) isAbortCause()   {}
func (DialogueRefusal) isAbortCause() {}

func (UserAbort) Error() string       { return "mapkit: user abort" }
func (ProviderAbort) Error() string   { return "mapkit: provider abort" }
func (DialogueRefusal) Error() string { return "mapkit: dialogue refused" }

// AbortMessage identifies the receiver's transaction. An Abort has no
// component portion and carries no Invoke ID.
type AbortMessage struct {
	DTID  TransactionID
	Cause AbortCause
}

// Marshal encodes a single Abort. Nil or unsupported causes fail closed.
func (m AbortMessage) Marshal() ([]byte, error) {
	a := &tcap.Abort{DTID: tcap.TransactionID(m.DTID)}
	var err error
	switch v := m.Cause.(type) {
	case UserAbort:
		a.Dialogue, err = v.dialogue()
	case ProviderAbort:
		switch v.Source {
		case TransactionProvider:
			if v.Cause > 4 {
				return nil, ErrDialogue
			}
			c := tcap.NewPAbortCause(int64(v.Cause))
			a.PAbortCause = &c
		case DialogueProvider:
			if v.Cause != 0 {
				return nil, ErrDialogue
			}
			a.Dialogue = tcap.NewProviderAbortDialogue()
		case MAPProvider:
			if v.Cause > 1 {
				return nil, ErrDialogue
			}
			info := wire.NewMAPDialoguePDUMapProviderAbort(wire.MAPProviderAbortInfo{
				MapProviderAbortReason: wire.MAPProviderAbortReason(v.Cause),
			})
			a.Dialogue, err = userDialogue(info)
		case MissingDialogue:
			if v.Cause != 0 {
				return nil, ErrDialogue
			}
		default:
			return nil, ErrDialogue
		}
	case DialogueRefusal:
		a.Dialogue, err = v.dialogue()
	case *UserAbort:
		if v == nil {
			return nil, ErrDialogue
		}
		m.Cause = *v
		return m.Marshal()
	case *ProviderAbort:
		if v == nil {
			return nil, ErrDialogue
		}
		m.Cause = *v
		return m.Marshal()
	case *DialogueRefusal:
		if v == nil {
			return nil, ErrDialogue
		}
		m.Cause = *v
		return m.Marshal()
	default:
		return nil, ErrDialogue
	}
	if err != nil {
		return nil, err
	}
	return marshalTCAP(a)
}

// Validate checks the selected reason and its optional detail.
func (v UserAbort) Validate() error {
	switch v.Reason {
	case NoUserInformation, UserSpecificReason, UserResourceLimitation:
		if v.Detail == 0 {
			return nil
		}
	case ResourceUnavailable:
		if v.Detail <= 1 {
			return nil
		}
	case ProcedureCancellation:
		if v.Detail <= 6 {
			return nil
		}
	}
	return ErrDialogue
}

func (v UserAbort) dialogue() (*tcap.Dialogue, error) {
	if err := v.Validate(); err != nil {
		return nil, err
	}
	var c wire.MAPUserAbortChoice
	switch v.Reason {
	case NoUserInformation:
		return tcap.NewUserAbortDialogue(nil), nil
	case UserSpecificReason:
		c = wire.NewMAPUserAbortChoiceUserSpecificReason(struct{}{})
	case UserResourceLimitation:
		c = wire.NewMAPUserAbortChoiceUserResourceLimitation(struct{}{})
	case ResourceUnavailable:
		c = wire.NewMAPUserAbortChoiceResourceUnavailable(wire.ResourceUnavailableReason(v.Detail))
	case ProcedureCancellation:
		c = wire.NewMAPUserAbortChoiceApplicationProcedureCancellation(wire.ProcedureCancellationReason(v.Detail))
	default:
		return nil, ErrDialogue
	}
	return userDialogue(wire.NewMAPDialoguePDUMapUserAbort(wire.MAPUserAbortInfo{MapUserAbortChoice: c}))
}

func userDialogue(p wire.MAPDialoguePDU) (*tcap.Dialogue, error) {
	info, err := mapInformation(p)
	if err != nil {
		return nil, err
	}
	return tcap.NewUserAbortDialogue(info), nil
}

func mapInformation(p wire.MAPDialoguePDU) ([]tcap.External, error) {
	b, err := p.MarshalBER()
	if err != nil {
		return nil, ErrDialogue
	}
	return []tcap.External{{DirectReference: gsmmap.DialogueAS, Encoding: tcap.ExternalSingleASN1Type, SingleASN1Type: b}}, nil
}

// Matches checks the context family of the rejected request. A rejected
// AARE has no opcode. Both Gateway operations share the same wire form.
func (v DialogueRefusal) Matches(p Procedure) bool {
	ac := gatewayV3
	if v.Procedure != 0 {
		ac = v.Procedure.context()
	}
	return ac != "" && ac == p.context()
}

func (v DialogueRefusal) valid() bool {
	if v.Procedure != 0 && (v.Procedure.context() == "" || v.Procedure.context() != gatewayV3 && v.AlternativeVersion != 0) {
		return false
	}
	if v.Provider {
		return v.Diagnostic == tcap.DialogueServiceProviderNoCommonDialoguePortion && v.AlternativeVersion == 0 && !v.HasReason && v.Reason == 0
	}
	if v.Diagnostic > 2 || v.Reason > 2 || !v.HasReason && v.Reason != 0 {
		return false
	}
	return v.AlternativeVersion == 0 || (v.Diagnostic == tcap.DialogueServiceUserApplicationContextNameNotSupported && v.AlternativeVersion <= 2)
}

func (v DialogueRefusal) dialogue() (*tcap.Dialogue, error) {
	if !v.valid() {
		return nil, ErrDialogue
	}
	var diag tcap.ResultSourceDiagnostic
	if v.Provider {
		d := tcap.NewDialogueServiceProviderDiagnostic(int64(v.Diagnostic))
		diag.DialogueServiceProvider = &d
	} else {
		d := tcap.NewDialogueServiceUserDiagnostic(int64(v.Diagnostic))
		diag.DialogueServiceUser = &d
	}
	ac := gatewayV3
	if v.Procedure != 0 {
		ac = v.Procedure.context()
	}
	switch v.AlternativeVersion {
	case 1:
		ac = gsmmap.ShortMsgGatewayContextV1
	case 2:
		ac = gsmmap.ShortMsgGatewayContextV2
	}
	var info []tcap.External
	if v.HasReason {
		var err error
		info, err = mapInformation(wire.NewMAPDialoguePDUMapRefuse(wire.MAPRefuseInfo{Reason: wire.Reason(v.Reason)}))
		if err != nil {
			return nil, err
		}
	}
	return tcap.NewRejectDialogue(ac, diag, info), nil
}

// Abort decodes an Abort for the original six procedures. For an
// outbound sendIMSI v2 transaction use SendIMSIAbort instead.
func (e Envelope) Abort() (AbortMessage, error) {
	return e.abort(false)
}

// SendIMSIAbort decodes an Abort for sendIMSI v2. An AARE refusal must
// name IMSI retrieval v2. The caller must still match the peer and DTID.
func (e Envelope) SendIMSIAbort() (AbortMessage, error) {
	return e.abort(true)
}

func (e Envelope) abort(sendIMSI bool) (AbortMessage, error) {
	if e.kind != Abort {
		return AbortMessage{}, ErrTCAP
	}
	cause, err := e.abortCause(nil, sendIMSI)
	if err != nil {
		return AbortMessage{}, err
	}
	return AbortMessage{DTID: e.dtid, Cause: cause}, nil
}

func (e Envelope) abortCause(diag *Diagnostics, sendIMSI bool) (AbortCause, error) {
	if e.cause != nil {
		c, ok := e.cause.AsInt64()
		if !ok || c < 0 || c > 4 {
			return nil, ErrDialogue
		}
		return ProviderAbort{Source: TransactionProvider, Cause: uint8(c)}, nil
	}
	if e.dialogue == nil {
		// In the AARQ profile a missing dialogue is abnormal (Q.774 §3.2.2.1).
		return ProviderAbort{Source: MissingDialogue}, nil
	}
	if a := e.dialogue.Response; a != nil {
		if (a.ApplicationContextName == gsmmap.ImsiRetrievalContextV2) != sendIMSI {
			return nil, ErrDialogue
		}
		return parseRefusal(a, diag)
	}
	a := e.dialogue.Abort
	if a == nil {
		return nil, ErrDialogue
	}
	source, ok := a.AbortSource.AsInt64()
	if !ok {
		return nil, ErrDialogue
	}
	switch source {
	case tcap.ABRTSourceDialogueServiceProvider:
		if len(a.UserInformation) != 0 {
			return nil, ErrDialogue
		}
		return ProviderAbort{Source: DialogueProvider}, nil
	case tcap.ABRTSourceDialogueServiceUser:
		if len(a.UserInformation) == 0 {
			return UserAbort{}, nil
		}
		p, err := parseInformation(a.UserInformation)
		if err != nil {
			return nil, err
		}
		if v := p.MapProviderAbort; v != nil {
			if _, err := diag.extensions("providerAbort", v.ExtensionContainer, v.ExtData_); err != nil {
				return nil, ErrDialogue
			}
			c := v.MapProviderAbortReason
			if c < 0 || c > 1 {
				return nil, ErrDialogue
			}
			return ProviderAbort{Source: MAPProvider, Cause: uint8(c)}, nil
		}
		if v := p.MapUserAbort; v != nil {
			if _, err := diag.extensions("userAbort", v.ExtensionContainer, v.ExtData_); err != nil {
				return nil, ErrDialogue
			}
			return parseUserReason(v.MapUserAbortChoice)
		}
	}
	return nil, ErrDialogue
}

func parseInformation(info []tcap.External) (wire.MAPDialoguePDU, error) {
	var p wire.MAPDialoguePDU
	if len(info) != 1 {
		return p, ErrDialogue
	}
	v := info[0]
	if v.DirectReference != gsmmap.DialogueAS || v.IndirectReference != nil || v.DataValueDescriptor != nil ||
		v.Encoding != tcap.ExternalSingleASN1Type || p.UnmarshalBER(v.SingleASN1Type) != nil {
		return wire.MAPDialoguePDU{}, ErrDialogue
	}
	return p, nil
}

func parseUserReason(c wire.MAPUserAbortChoice) (AbortCause, error) {
	switch {
	case c.UserSpecificReason != nil:
		return UserAbort{Reason: UserSpecificReason}, nil
	case c.UserResourceLimitation != nil:
		return UserAbort{Reason: UserResourceLimitation}, nil
	case c.ResourceUnavailable != nil:
		v := *c.ResourceUnavailable
		if v >= 0 && v <= 1 {
			return UserAbort{Reason: ResourceUnavailable, Detail: uint8(v)}, nil
		}
	case c.ApplicationProcedureCancellation != nil:
		v := *c.ApplicationProcedureCancellation
		if v >= 0 && v <= 6 {
			return UserAbort{Reason: ProcedureCancellation, Detail: uint8(v)}, nil
		}
	}
	return nil, ErrDialogue
}

func parseRefusal(a *tcap.AARE, diag *Diagnostics) (AbortCause, error) {
	var v DialogueRefusal
	switch a.ApplicationContextName {
	case gatewayV3:
	case gsmmap.ShortMsgMTRelayContextV3:
		v.Procedure = MTRelayV3
	case gsmmap.ShortMsgMORelayContextV3:
		v.Procedure = MORelayV3
	case gsmmap.ShortMsgAlertContextV2:
		v.Procedure = AlertV2
	case gsmmap.ImsiRetrievalContextV2:
		v.Procedure = IMSIRetrievalV2SendIMSI
	case gsmmap.MwdMngtContextV3:
		v.Procedure = MWDManagementV3
	case gsmmap.ShortMsgGatewayContextV1:
		v.AlternativeVersion = 1
	case gsmmap.ShortMsgGatewayContextV2:
		v.AlternativeVersion = 2
	default:
		return nil, ErrDialogue
	}
	d := a.ResultSourceDiagnostic
	var n int64
	var ok bool
	if d.DialogueServiceUser != nil {
		n, ok = d.DialogueServiceUser.AsInt64()
	} else if d.DialogueServiceProvider != nil {
		v.Provider = true
		n, ok = d.DialogueServiceProvider.AsInt64()
	}
	if !ok || n < 0 || n > 2 {
		return nil, ErrDialogue
	}
	v.Diagnostic = uint8(n)
	if len(a.UserInformation) != 0 {
		p, err := parseInformation(a.UserInformation)
		if err != nil {
			return nil, err
		}
		r := p.MapRefuse
		if r == nil || r.Reason < 0 || r.Reason > 2 || r.AlternativeApplicationContext != nil {
			return nil, ErrDialogue
		}
		if _, err := diag.extensions("refusal", r.ExtensionContainer, r.ExtData_); err != nil {
			return nil, ErrDialogue
		}
		v.HasReason = true
		v.Reason = uint8(r.Reason)
	}
	if !v.valid() {
		return nil, ErrDialogue
	}
	return v, nil
}
