// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Bounded Reject diagnostics and optional signed Invoke ID conversion.
// SPDX-AI-Date: 2026-12-16

package codec

import "github.com/gomaja/go-asn1-tcap"

// ProblemClass selects the Q.773 Reject problem alternative.
type ProblemClass uint8

const (
	GeneralProblem ProblemClass = iota + 1
	InvokeProblem
	ReturnResultProblem
	ReturnErrorProblem
)

// Problem holds the class and its class-specific wire code.
type Problem struct {
	Class ProblemClass
	Code  uint8
}

// ComponentReject is a received TCAP Reject. With a NULL identifier,
// HasInvokeID is false. Integer zero is an independent valid ID.
type ComponentReject struct {
	Problem     Problem
	HasInvokeID bool
	InvokeID    int8
}

func (ComponentReject) Error() string { return "mapkit: TCAP component rejected" }

func (p Problem) valid() bool {
	switch p.Class {
	case GeneralProblem, ReturnResultProblem:
		return p.Code <= 2
	case InvokeProblem:
		return p.Code <= 7
	case ReturnErrorProblem:
		return p.Code <= 4
	}
	return false
}

func (r ComponentReject) component() (tcap.Component, error) {
	if !r.Problem.valid() || !r.HasInvokeID && r.InvokeID != 0 {
		return tcap.Component{}, ErrComponent
	}
	v := &tcap.Reject{}
	if r.HasInvokeID {
		id := int64(r.InvokeID)
		v.InvokeID = &id
	}
	code := int64(r.Problem.Code)
	switch r.Problem.Class {
	case GeneralProblem:
		p := tcap.NewGeneralProblem(code)
		v.Problem.General = &p
	case InvokeProblem:
		p := tcap.NewInvokeProblem(code)
		v.Problem.Invoke = &p
	case ReturnResultProblem:
		p := tcap.NewReturnResultProblem(code)
		v.Problem.ReturnResult = &p
	case ReturnErrorProblem:
		p := tcap.NewReturnErrorProblem(code)
		v.Problem.ReturnError = &p
	}
	return tcap.Component{Reject: v}, nil
}

func parseReject(v *tcap.Reject) (*ComponentReject, error) {
	p := v.Problem
	var class ProblemClass
	var code int64
	var ok bool
	switch {
	case p.General != nil:
		class = GeneralProblem
		code, ok = p.General.AsInt64()
	case p.Invoke != nil:
		class = InvokeProblem
		code, ok = p.Invoke.AsInt64()
	case p.ReturnResult != nil:
		class = ReturnResultProblem
		code, ok = p.ReturnResult.AsInt64()
	case p.ReturnError != nil:
		class = ReturnErrorProblem
		code, ok = p.ReturnError.AsInt64()
	}
	if !ok || code < 0 || code > 7 {
		return nil, ErrComponent
	}
	r := &ComponentReject{Problem: Problem{Class: class, Code: uint8(code)}}
	if !r.Problem.valid() {
		return nil, ErrComponent
	}
	if v.InvokeID != nil {
		// Strict TCAP parsing limits present IDs to one signed octet.
		r.HasInvokeID = true
		r.InvokeID = int8(*v.InvokeID)
	}
	return r, nil
}
