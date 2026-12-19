// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Static association inventory, exact party keys and admission limits.
// SPDX-AI-Date: 2026-12-19

//go:build linux && mapkit_sctp

package mapkit

import (
	"strings"

	"github.com/skill215/mapkit/sigtran"
)

// All entries share the same scope and routing label in each direction.
// Validate those before selecting a pair. In particular neither a TCAP
// identifier nor a MAP procedure can disambiguate an SCCP address.
type partyPair struct{ calling, called sigtran.Address }

type bindingSpec struct {
	cfg                           BindingConfig
	admission                     peerAdmission
	srismProfile                  SRISMProfile
	inboundBudget, outboundBudget int
}

type bindingTable struct {
	scopes  dataScopes
	entries []bindingSpec
	ids     map[string]int
	inbound map[partyPair]int
}

// All bindings share one AS, but DATA admission also checks the exact
// parameters on the wire. The typed writer always emits the AS scope.
type dataScopes struct {
	as, inbound, outbound sigtran.Scope
}

func (cfg SIGTRANConfig) dataScopes(activationRC Optional[uint32]) (dataScopes, error) {
	in, out := cfg.Inbound.Scope, cfg.Outbound.Scope
	as := out
	if activationRC.Present() {
		if cfg.Role != sigtranIPSP {
			return dataScopes{}, ErrConfig
		}
		as.RoutingContext = activationRC
	}
	if !as.RoutingContext.Present() {
		return dataScopes{}, ErrConfig
	}
	if in != as || out != as {
		// The opt-in profiles share exact inbound omission. HLR/CS
		// sends the AS scope and SMSC omits RC both ways.
		if activationRC != Some(uint32(0)) || as.NetworkAppearance != Some(uint32(8)) ||
			in != (sigtran.Scope{NetworkAppearance: as.NetworkAppearance}) || (out != as && out != in) {
			return dataScopes{}, ErrConfig
		}
	}
	return dataScopes{as: as, inbound: in, outbound: out}, nil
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

func sameLabel(a, b sigtran.Route) bool {
	return a.OPC == b.OPC && a.DPC == b.DPC && a.NI == b.NI
}

// compileBindings runs before any reservation or driver call. No caller
// slices survive this conversion, including non-nil empty permission lists.
func compileBindings(node Config, cfg SIGTRANConfig, activationRC Optional[uint32], bindings []BindingConfig, profiles map[string]SRISMProfile) (*bindingTable, error) {
	if len(bindings) < 1 || len(bindings) > 256 {
		return nil, ErrConfig
	}
	scopes, err := cfg.dataScopes(activationRC)
	if err != nil {
		return nil, err
	}
	table := &bindingTable{scopes: scopes, entries: make([]bindingSpec, len(bindings)), ids: make(map[string]int, len(bindings)), inbound: make(map[partyPair]int, len(bindings))}
	outbound := make(map[partyPair]bool, len(bindings))
	slots := 65536
	for i, b := range bindings {
		if strings.TrimSpace(b.LocalService) == "" || strings.TrimSpace(b.RemotePeer) == "" ||
			b.MaxInbound < 0 || b.MaxInbound > node.MaxInbound || b.MaxPending < 0 || b.MaxPending > node.MaxPending ||
			b.Depth > slots || !sameLabel(b.Inbound, cfg.Inbound) || !sameLabel(b.Outbound, cfg.Outbound) {
			return nil, ErrConfig
		}
		candidate := cfg
		candidate.PeerID, candidate.Depth, candidate.Inbound, candidate.Outbound = b.ID, b.Depth, b.Inbound, b.Outbound
		inboundBudget, outboundBudget, err := candidate.validate(node.ID, scopes)
		if err != nil {
			return nil, err
		}
		slots -= b.Depth
		in := partyPair{b.Inbound.Calling, b.Inbound.Called}
		out := partyPair{b.Outbound.Calling, b.Outbound.Called}
		_, idUsed := table.ids[b.ID]
		_, inUsed := table.inbound[in]
		if idUsed || inUsed || outbound[out] {
			return nil, ErrConfig
		}
		originate, err := permissions(b.Originate)
		if err != nil {
			return nil, err
		}
		receive, err := permissions(b.Receive)
		if err != nil {
			return nil, err
		}
		b.Originate, b.Receive = nil, nil
		if b.MaxInbound == 0 {
			b.MaxInbound = node.MaxInbound
		}
		if b.MaxPending == 0 {
			b.MaxPending = node.MaxPending
		}
		table.entries[i] = bindingSpec{cfg: b, inboundBudget: inboundBudget, outboundBudget: outboundBudget,
			admission: peerAdmission{originate: originate, receive: receive, maxInbound: b.MaxInbound}}
		table.ids[b.ID], table.inbound[in], outbound[out] = i, i, true
	}
	for id, profile := range profiles {
		i, ok := table.ids[id]
		if !ok || !profile.Valid() {
			return nil, ErrConfig
		}
		table.entries[i].srismProfile = profile
	}
	return table, nil
}
