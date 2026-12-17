// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Typed nil and pointer response checks.
// SPDX-AI-Date: 2026-12-16

package codec_test

import (
	"testing"

	"github.com/skill215/mapkit/codec"
)

func TestReplyPointers(t *testing.T) {
	for _, reply := range []codec.SRISMReply{&codec.SRISMResult{IMSI: "001010000000042", NetworkNodeNumber: "99900003"}, &codec.UnknownSubscriber{}, (*codec.SRISMResult)(nil), (*codec.UnknownSubscriber)(nil)} {
		e := success()
		e.Reply = reply
		data, err := e.Marshal()
		if reply == (*codec.SRISMResult)(nil) || reply == (*codec.UnknownSubscriber)(nil) {
			if err != codec.ErrComponent {
				t.Fatal("accepted nil pointer")
			}
			continue
		}
		if err != nil {
			t.Fatal(err)
		}
		got, err := codec.ParseSRISMEnd(data)
		if err != nil || got != success() && got != unknown() {
			t.Fatalf("unexpected reply %v, %v", got, err)
		}
	}
}
