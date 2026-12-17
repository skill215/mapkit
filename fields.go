// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Public MAP optional fields, serving-node indicators and routing forms.
// SPDX-AI-Date: 2026-12-16

package mapkit

import "github.com/skill215/mapkit/codec"

// Field validation errors are shared with the standalone codec.
var (
	ErrParameter     = codec.ErrParameter
	ErrIgnoredFields = codec.ErrIgnoredFields
)

// These aliases let runtime consumers build MAP values without a wire adapter.
type (
	SMRPMTI                = codec.SMRPMTI
	DeliveryNotIntended    = codec.DeliveryNotIntended
	SubscriberDiagnostic   = codec.SubscriberDiagnostic
	Optional[T comparable] = codec.Optional[T]
	Extensions             = codec.Extensions
	Address                = codec.Address
	AddressType            = codec.AddressType
	CorrelationID          = codec.CorrelationID
	NodeIndicator          = codec.NodeIndicator
	NumberKind             = codec.NumberKind
	AdditionalNumber       = codec.AdditionalNumber
	DiameterAddress        = codec.DiameterAddress
	IPSMGWGuidance         = codec.IPSMGWGuidance
	UnknownSubscriberParam = codec.UnknownSubscriberParam
	RoutingForm            = codec.RoutingForm
)

const (
	SMSDeliver                 = codec.SMSDeliver
	SMSStatusReport            = codec.SMSStatusReport
	OnlyIMSIRequested          = codec.OnlyIMSIRequested
	OnlyMCCMNCRequested        = codec.OnlyMCCMNCRequested
	IMSIUnknown                = codec.IMSIUnknown
	GPRSEPSSubscriptionUnknown = codec.GPRSEPSSubscriptionUnknown
	NPDBMismatch               = codec.NPDBMismatch

	NoNodeIndicator     = codec.NoNodeIndicator
	GPRSNode            = codec.GPRSNode
	IMSNode             = codec.IMSNode
	SMSF3GPPNode        = codec.SMSF3GPPNode
	SMSFNon3GPPNode     = codec.SMSFNon3GPPNode
	MSCNumber           = codec.MSCNumber
	SGSNNumber          = codec.SGSNNumber
	RoutingIncomplete   = codec.RoutingIncomplete
	RoutingAlternatives = codec.RoutingAlternatives
	RoutingIndicated    = codec.RoutingIndicated
	RoutingUnqualified  = codec.RoutingUnqualified
)

// Some marks a field as present, including zero values.
func Some[T comparable](v T) Optional[T] { return codec.Some(v) }

// NewAddressType takes unshifted MAP nature and numbering plan codes.
func NewAddressType(nature, plan uint8) (AddressType, error) {
	return codec.NewAddressType(nature, plan)
}
