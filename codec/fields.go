// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: SRI-SM presence, address types, correlation and serving-node information.
// SPDX-AI-Date: 2026-12-16

package codec

import "github.com/gomaja/go-asn1-gsmmap/address"

// Optional distinguishes a missing field (the zero value) from a present
// zero. All MAP field types used here are immutable or copied by value.
type Optional[T comparable] struct {
	value   T
	present bool
}

// Some marks v as present.
func Some[T comparable](v T) Optional[T] { return Optional[T]{v, true} }

// Get returns the field and its presence.
func (o Optional[T]) Get() (T, bool) { return o.value, o.present }

// Present reports whether the field was supplied.
func (o Optional[T]) Present() bool { return o.present }

// AddressType holds the nature and numbering plan. Its zero value is
// international ISDN. Explicit unknown/unknown is a distinct value.
type AddressType struct{ header byte }

// NewAddressType takes unshifted nature and plan codes.
func NewAddressType(nature, plan uint8) (AddressType, error) {
	switch nature {
	case 0, 1, 2, 3, 4, 6:
	default:
		return AddressType{}, ErrParameter
	}
	switch plan {
	case 0, 1, 3, 4, 6, 8, 9:
	default:
		return AddressType{}, ErrParameter
	}
	if nature == 1 && plan == 1 {
		return AddressType{}, nil
	}
	return AddressType{address.ExtensionNo | nature<<4 | plan}, nil
}

func (a AddressType) octet() byte {
	if a.header == 0 {
		return address.ExtensionNo | address.NatureInternational | address.PlanISDN
	}
	return a.header
}

// Nature returns the unshifted nature of address.
func (a AddressType) Nature() uint8 { return (a.octet() >> 4) & 7 }

// Plan returns the numbering plan.
func (a AddressType) Plan() uint8 { return a.octet() & 15 }

// Address carries decimal digits and the MAP address header.
type Address struct {
	Digits string
	Type   AddressType
}

// CorrelationID carries SIP URI octets verbatim. An empty HLRID or
// SIPURIA means absent. SIPURIB is required.
type CorrelationID struct{ HLRID, SIPURIA, SIPURIB string }

// SMRPMTI identifies the SMS type in a routing request.
type SMRPMTI uint8

const (
	SMSDeliver SMRPMTI = iota
	SMSStatusReport
)

// DeliveryNotIntended selects an information-only request.
type DeliveryNotIntended uint8

const (
	OnlyIMSIRequested DeliveryNotIntended = iota
	OnlyMCCMNCRequested
)

// SubscriberDiagnostic qualifies the unknownSubscriber error.
type SubscriberDiagnostic uint8

const (
	IMSIUnknown SubscriberDiagnostic = iota
	GPRSEPSSubscriptionUnknown
	NPDBMismatch
)

// SRISMRequest is a Gateway v3 RoutingInfoForSM-Arg. NULL flags are
// present when true. Empty SMRPSMEA (opaque octets) and IMSI mean absent.
type SRISMRequest struct {
	MSISDN                           string
	Priority                         bool
	ServiceCentreAddress             string
	MSISDNType, ServiceCentreType    AddressType
	GPRSSupport                      bool
	SMRPMTI                          Optional[SMRPMTI]
	SMRPSMEA                         string
	DeliveryNotIntended              Optional[DeliveryNotIntended]
	IPSMGWGuidanceIndicator          bool
	IMSI                             string
	T4Trigger, SingleAttemptDelivery bool
	CorrelationID                    Optional[CorrelationID]
	SMSFSupport                      bool
	Extensions                       Extensions
}

// NodeIndicator records the indicator on the primary number. No
// indicator does not establish a particular serving-node role.
type NodeIndicator uint8

const (
	NoNodeIndicator NodeIndicator = iota
	GPRSNode
	IMSNode
	SMSF3GPPNode
	SMSFNon3GPPNode
)

// NumberKind identifies an ASN.1 Additional-Number CHOICE arm.
// Even MSCNumber can carry another node's address.
type NumberKind uint8

const (
	MSCNumber NumberKind = iota + 1
	SGSNNumber
)

// AdditionalNumber represents the additional or third number field.
type AdditionalNumber struct {
	Kind    NumberKind
	Address Address
}

// DiameterAddress preserves both Diameter identities.
type DiameterAddress struct{ Name, Realm string }

// IPSMGWGuidance carries delivery timer values in seconds.
type IPSMGWGuidance struct {
	Minimum, Recommended uint16
	Extensions           Extensions
}

// SRISMResult preserves the wire positions of all serving-node fields.
type SRISMResult struct {
	IMSI                                  string
	NetworkNodeNumber                     string
	NetworkNodeType                       AddressType
	LMSI                                  Optional[[4]byte]
	Indicator                             NodeIndicator
	AdditionalNumber, ThirdNumber         Optional[AdditionalNumber]
	SMSF3GPPNumber, SMSFNon3GPPNumber     Optional[Address]
	NetworkNodeDiameter                   Optional[DiameterAddress]
	AdditionalDiameter                    Optional[DiameterAddress]
	ThirdDiameter                         Optional[DiameterAddress]
	SMSF3GPPDiameter, SMSFNon3GPPDiameter Optional[DiameterAddress]
	IPSMGWGuidance                        Optional[IPSMGWGuidance]
	Extensions, LocationExtensions        Extensions
}

// RoutingForm describes the information in a decoded result. It cannot
// authorize a delivery or determine whether the primary number is an MSC.
type RoutingForm uint8

const (
	RoutingIncomplete   RoutingForm = iota // Unsupported additions or no primary number.
	RoutingAlternatives                    // At least one additional serving-node field.
	RoutingIndicated                       // An explicit indicator, Diameter address or guidance.
	RoutingUnqualified                     // One number without any of those qualifiers.
)

// RoutingForm classifies a decoded result conservatively. Individual
// fields remain available even when several categories apply.
func (r SRISMResult) RoutingForm() RoutingForm {
	g, _ := r.IPSMGWGuidance.Get()
	switch {
	case r.NetworkNodeNumber == "" || r.Extensions.Ignored || r.LocationExtensions.Ignored || g.Extensions.Ignored:
		return RoutingIncomplete
	case r.AdditionalNumber.Present() || r.ThirdNumber.Present() || r.AdditionalDiameter.Present() || r.ThirdDiameter.Present() ||
		r.SMSF3GPPNumber.Present() || r.SMSFNon3GPPNumber.Present() || r.SMSF3GPPDiameter.Present() || r.SMSFNon3GPPDiameter.Present():
		return RoutingAlternatives
	case r.Indicator != NoNodeIndicator || r.NetworkNodeDiameter.Present() || r.IPSMGWGuidance.Present():
		return RoutingIndicated
	default:
		return RoutingUnqualified
	}
}

// CheckSMSFSupport checks the request-dependent rule in TS 29.002 §17.7.6.
// A standalone response cannot establish what the initiator offered.
func (r SRISMResponse) CheckSMSFSupport(offered bool) error {
	if offered {
		return nil
	}
	v, ok := r.Reply.(SRISMResult)
	if p, isPtr := r.Reply.(*SRISMResult); isPtr && p != nil {
		v, ok = *p, true
	}
	if ok && (v.Indicator == SMSF3GPPNode || v.Indicator == SMSFNon3GPPNode ||
		v.SMSF3GPPNumber.Present() || v.SMSFNon3GPPNumber.Present() ||
		v.SMSF3GPPDiameter.Present() || v.SMSFNon3GPPDiameter.Present()) {
		return ErrParameter
	}
	return nil
}

// UnknownSubscriber is a MAP error with an optional parameter SEQUENCE.
type UnknownSubscriber struct {
	Parameter Optional[UnknownSubscriberParam]
}

// UnknownSubscriberParam can be present even with no fields.
type UnknownSubscriberParam struct {
	Diagnostic Optional[SubscriberDiagnostic]
	Extensions Extensions
}
