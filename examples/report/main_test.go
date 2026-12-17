// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Output check for three synthetic delivery outcomes and their MAP replies.
// SPDX-AI-Date: 2026-12-16

package main

func Example() {
	if err := run(); err != nil {
		panic(err)
	}
	// Output:
	// Absent subscriber - HLR accepted the report and returned a stored MSISDN
	// Memory capacity exceeded - HLR returned messageWaitingListFull
	// Successful transfer - HLR accepted the report
}
