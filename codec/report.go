// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: ReportSM-DeliveryStatus Gateway v3 requests, domain indicators and outcome rules.
// SPDX-AI-Date: 2026-12-16

package codec

import wire "github.com/gomaja/go-asn1/telecom/ss7/gsm_map"

// SMDeliveryStatus is an additional delivery outcome for one domain.
// Only an absent subscriber can have a diagnostic, including zero.
type SMDeliveryStatus struct {
	Outcome    SMDeliveryOutcome
	Diagnostic Optional[uint8]
}

// ReportSMDeliveryStatusRequest reports one mandatory delivery outcome.
// Indicator selects the domain of that outcome. The optional statuses
// report other domains. A zero DeliveryOutcome means memory capacity exceeded.
type ReportSMDeliveryStatusRequest struct {
	MSISDN, ServiceCentreAddress  string
	MSISDNType, ServiceCentreType AddressType
	DeliveryOutcome               SMDeliveryOutcome
	Diagnostic                    Optional[uint8]
	Indicator                     NodeIndicator
	GPRSSupport                   bool
	AdditionalGPRS, IPSMGW        Optional[SMDeliveryStatus]
	SMSF3GPP, SMSFNon3GPP         Optional[SMDeliveryStatus]
	IMSI                          string
	SingleAttemptDelivery         bool
	CorrelationID                 Optional[CorrelationID]
	FailedSMServingNodes          SMServingNodeList
	Extensions                    Extensions
}

// ReportSMDeliveryStatusBegin carries one operation 47 Invoke.
type ReportSMDeliveryStatusBegin struct {
	OTID     TransactionID
	InvokeID int8
	Request  ReportSMDeliveryStatusRequest
}

func (s SMDeliveryStatus) valid() bool {
	return s.Outcome <= DeliverySuccessfulTransfer && (!s.Diagnostic.Present() || s.Outcome == DeliveryAbsentSubscriber)
}

func (r *ReportSMDeliveryStatusRequest) validate(domains [4]reportDomain) error {
	if !decimal(r.MSISDN, 1) || r.MSISDNType.Plan() != 1 || !decimal(r.ServiceCentreAddress, 1) || r.ServiceCentreType.Plan() != 1 {
		return ErrParameter
	}
	if r.IMSI != "" && !decimal(r.IMSI, 6) {
		return ErrParameter
	}
	id, hasID := r.CorrelationID.Get()
	if id.HLRID != "" || id.SIPURIA != "" {
		return ErrParameter
	}
	if r.MSISDN == DummyMSISDN {
		// In an IMS retry the IMSI field can carry the HLR-ID.
		if r.MSISDNType.Nature() != 1 || r.IMSI == "" && !hasID {
			return ErrParameter
		}
	} else if hasID {
		return ErrParameter
	}

	primary := SMDeliveryStatus{Outcome: r.DeliveryOutcome, Diagnostic: r.Diagnostic}
	if !primary.valid() || r.Indicator > SMSFNon3GPPNode || r.AdditionalGPRS.Present() && !r.GPRSSupport {
		return ErrParameter
	}
	success := primary.Outcome == DeliverySuccessfulTransfer
	for _, d := range domains {
		if s, ok := d.status.Get(); ok {
			if r.Indicator == d.domain || !s.valid() {
				return ErrParameter
			}
			success = success || s.Outcome == DeliverySuccessfulTransfer
		}
	}
	if success && (r.SingleAttemptDelivery || r.FailedSMServingNodes.Present()) {
		return ErrParameter
	}
	return nil
}

// Each domain has a NULL flag for the primary outcome and a separate
// optional outcome/diagnostic pair when another domain is primary.
type reportDomain struct {
	domain     NodeIndicator
	status     *Optional[SMDeliveryStatus]
	flag       **struct{}
	outcome    **wire.SMDeliveryOutcome
	diagnostic **wire.AbsentSubscriberDiagnosticSM
}

func reportDomains(r *ReportSMDeliveryStatusRequest, w *wire.ReportSMDeliveryStatusArg) [4]reportDomain {
	return [4]reportDomain{
		{GPRSNode, &r.AdditionalGPRS, &w.DeliveryOutcomeIndicator, &w.AdditionalSMDeliveryOutcome, &w.AdditionalAbsentSubscriberDiagnosticSM},
		{IMSNode, &r.IPSMGW, &w.IpSmGwIndicator, &w.IpSmGwSmDeliveryOutcome, &w.IpSmGwAbsentSubscriberDiagnosticSM},
		{SMSF3GPPNode, &r.SMSF3GPP, &w.Smsf3gppDeliveryOutcomeIndicator, &w.Smsf3gppDeliveryOutcome, &w.Smsf3gppAbsentSubscriberDiagSM},
		{SMSFNon3GPPNode, &r.SMSFNon3GPP, &w.SmsfNon3gppDeliveryOutcomeIndicator, &w.SmsfNon3gppDeliveryOutcome, &w.SmsfNon3gppAbsentSubscriberDiagSM},
	}
}

func reportDiagnostic(d Optional[uint8]) *wire.AbsentSubscriberDiagnosticSM {
	if n, ok := d.Get(); ok {
		return new(wire.AbsentSubscriberDiagnosticSM(n))
	}
	return nil
}

// Marshal encodes a standalone Begin. Only supply FailedSMServingNodes
// when the destination supports the Release 19 addition.
func (b ReportSMDeliveryStatusBegin) Marshal() ([]byte, error) {
	r := &b.Request
	var w wire.ReportSMDeliveryStatusArg
	domains := reportDomains(r, &w)
	if err := r.validate(domains); err != nil {
		return nil, err
	}
	ext, err := r.Extensions.encode()
	if err != nil {
		return nil, err
	}
	id, err := encodeCorrelation(r.CorrelationID)
	if err != nil {
		return nil, err
	}
	w = wire.ReportSMDeliveryStatusArg{
		Msisdn:                       encodeAddress(r.MSISDN, r.MSISDNType),
		ServiceCentreAddress:         encodeAddress(r.ServiceCentreAddress, r.ServiceCentreType),
		SmDeliveryOutcome:            wire.SMDeliveryOutcome(r.DeliveryOutcome),
		AbsentSubscriberDiagnosticSM: reportDiagnostic(r.Diagnostic),
		ExtensionContainer:           ext, GprsSupportIndicator: null(r.GPRSSupport),
		SingleAttemptDelivery: null(r.SingleAttemptDelivery), CorrelationID: id,
		FailedSMServingNodes: r.FailedSMServingNodes.encode(),
	}
	if r.IMSI != "" {
		w.Imsi = new(digits(r.IMSI, 6))
	}
	for _, d := range domains {
		*d.flag = null(r.Indicator == d.domain)
		if s, ok := d.status.Get(); ok {
			*d.outcome = new(wire.SMDeliveryOutcome(s.Outcome))
			*d.diagnostic = reportDiagnostic(s.Diagnostic)
		}
	}
	param, err := encoded(w.MarshalBER())
	if err != nil {
		return nil, err
	}
	return marshalBegin(GatewayV3ReportSMDeliveryStatus, b.OTID, b.InvokeID, param)
}

// ParseReportSMDeliveryStatusBegin requires Gateway v3 and operation 47.
func ParseReportSMDeliveryStatusBegin(data []byte) (ReportSMDeliveryStatusBegin, error) {
	e, err := ParseEnvelope(data)
	if err != nil {
		return ReportSMDeliveryStatusBegin{}, err
	}
	return e.ReportSMDeliveryStatusBegin()
}

// ReportSMDeliveryStatusBegin extracts a typed report from a parsed frame.
func (e Envelope) ReportSMDeliveryStatusBegin() (ReportSMDeliveryStatusBegin, error) {
	p, err := e.Procedure()
	if err != nil {
		return ReportSMDeliveryStatusBegin{}, err
	}
	if p != GatewayV3ReportSMDeliveryStatus {
		if p == GatewayV3SRISM {
			return ReportSMDeliveryStatusBegin{}, ErrComponent
		}
		return ReportSMDeliveryStatusBegin{}, ErrDialogue
	}
	i := e.components[0].Invoke
	r, err := parseReport(i.Parameter)
	if err != nil {
		return ReportSMDeliveryStatusBegin{}, err
	}
	return ReportSMDeliveryStatusBegin{OTID: e.otid, InvokeID: int8(i.InvokeID), Request: r}, nil
}

func readReportStatus(o wire.SMDeliveryOutcome, d *wire.AbsentSubscriberDiagnosticSM) (SMDeliveryStatus, error) {
	if o < 0 || o > wire.SMDeliveryOutcomeSuccessfulTransfer {
		return SMDeliveryStatus{}, ErrParameter
	}
	s := SMDeliveryStatus{Outcome: SMDeliveryOutcome(o)}
	if d != nil {
		if *d < 0 || *d > 255 {
			return SMDeliveryStatus{}, ErrParameter
		}
		s.Diagnostic = Some(uint8(*d))
	}
	return s, nil
}

func parseReport(data []byte) (ReportSMDeliveryStatusRequest, error) {
	var w wire.ReportSMDeliveryStatusArg
	if w.UnmarshalBER(data) != nil {
		return ReportSMDeliveryStatusRequest{}, ErrParameter
	}
	s, err := readReportStatus(w.SmDeliveryOutcome, w.AbsentSubscriberDiagnosticSM)
	if err != nil {
		return ReportSMDeliveryStatusRequest{}, err
	}
	ms, sc := parseAddress(w.Msisdn), parseAddress(w.ServiceCentreAddress)
	r := ReportSMDeliveryStatusRequest{
		MSISDN: ms.Digits, MSISDNType: ms.Type, ServiceCentreAddress: sc.Digits, ServiceCentreType: sc.Type,
		DeliveryOutcome: s.Outcome, Diagnostic: s.Diagnostic, GPRSSupport: w.GprsSupportIndicator != nil,
		SingleAttemptDelivery: w.SingleAttemptDelivery != nil,
	}
	if w.Imsi != nil {
		r.IMSI = parseDigits(*w.Imsi, 6)
		if r.IMSI == "" {
			return ReportSMDeliveryStatusRequest{}, ErrParameter
		}
	}
	domains := reportDomains(&r, &w)
	for _, d := range domains {
		if *d.flag != nil {
			if r.Indicator != NoNodeIndicator {
				return ReportSMDeliveryStatusRequest{}, ErrParameter
			}
			r.Indicator = d.domain
		}
		if *d.outcome == nil {
			if *d.diagnostic != nil {
				return ReportSMDeliveryStatusRequest{}, ErrParameter
			}
			continue
		}
		status, err := readReportStatus(**d.outcome, *d.diagnostic)
		if err != nil {
			return ReportSMDeliveryStatusRequest{}, err
		}
		*d.status = Some(status)
	}
	if r.CorrelationID, err = decodeCorrelation(w.CorrelationID); err != nil {
		return ReportSMDeliveryStatusRequest{}, err
	}
	if r.FailedSMServingNodes, err = decodeServingNodes(w.FailedSMServingNodes); err != nil {
		return ReportSMDeliveryStatusRequest{}, err
	}
	if r.Extensions, err = (*Diagnostics)(nil).extensions("reportArgument", w.ExtensionContainer, w.ExtData_); err != nil {
		return ReportSMDeliveryStatusRequest{}, err
	}
	return r, r.validate(domains)
}
