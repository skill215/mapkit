// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Immutable directional grants on top of the six original procedure slots.
// SPDX-AI-Date: 2026-12-21

package mapkit

// LookupAccess controls new Begins in one direction, never replies.
type LookupAccess struct{ SendIMSIv2, Phase1SRISM bool }

// InteropPolicy is local to one Peer. Its zero value grants nothing new.
// AllowSharedSRISM acknowledges ambiguous bare SRI on explicitly shared
// directions. AllowLabMOWithoutIMSI also requires base MO permission.
type InteropPolicy struct {
	Originate, Receive    LookupAccess
	AllowSharedSRISM      bool
	AllowLabMOWithoutIMSI bool
}

// MemoryEndpoint contains one side's local permissions and reply profile.
// Nil base lists allow all six original procedures. Empty lists deny all six.
type MemoryEndpoint struct {
	Originate, Receive []Procedure
	Capabilities       PeerCapabilities
	SRISM              SRISMProfile
	Interop            InteropPolicy
}

func compileAdmission(start, receive []Procedure, policy InteropPolicy, maxInbound int) (peerAdmission, error) {
	a := peerAdmission{maxInbound: maxInbound, interop: policy}
	var err error
	if a.originate, err = permissions(start); err != nil {
		return peerAdmission{}, err
	}
	if a.receive, err = permissions(receive); err != nil {
		return peerAdmission{}, err
	}
	out := policy.Originate.Phase1SRISM && a.originate[GatewayV3SRISM-1]
	in := policy.Receive.Phase1SRISM && a.receive[GatewayV3SRISM-1]
	if out && start == nil || in && receive == nil || policy.AllowSharedSRISM != (out || in) ||
		policy.AllowLabMOWithoutIMSI && !a.originate[MORelayV3-1] {
		return peerAdmission{}, ErrConfig
	}
	return a, nil
}

func (a *peerAdmission) permits(p Procedure, originate bool) bool {
	if a == nil {
		return p >= GatewayV3SRISM && p <= MWDManagementV3
	}
	base, lookup := a.receive, a.interop.Receive
	if originate {
		base, lookup = a.originate, a.interop.Originate
	}
	switch p {
	case IMSIRetrievalV2SendIMSI:
		return lookup.SendIMSIv2
	case GatewayV1SRISM:
		return lookup.Phase1SRISM
	default:
		return p >= GatewayV3SRISM && p <= MWDManagementV3 && base[p-1]
	}
}

func permissions(list []Procedure) (allowed [6]bool, err error) {
	if list == nil {
		for i := range allowed {
			allowed[i] = true
		}
		return allowed, nil
	}
	for _, p := range list {
		if p < GatewayV3SRISM || p > MWDManagementV3 || allowed[p-1] {
			return allowed, ErrConfig
		}
		allowed[p-1] = true
	}
	return allowed, nil
}
