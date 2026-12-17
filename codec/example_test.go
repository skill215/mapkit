// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Standalone Gateway v3 SRI-SM frame example for Go package documentation.
// SPDX-AI-Date: 2026-12-16

package codec_test

import (
	"fmt"

	"github.com/skill215/mapkit/codec"
)

func ExampleParseSRISMBegin() {
	begin := codec.SRISMBegin{
		OTID: "\x00\x01", InvokeID: 7,
		Request: codec.SRISMRequest{
			MSISDN: "99900001234", ServiceCentreAddress: "99900002",
			SMRPMTI: codec.Some(codec.SMSDeliver),
		},
	}
	frame, err := begin.Marshal()
	if err != nil {
		panic(err)
	}
	got, err := codec.ParseSRISMBegin(frame)
	if err != nil {
		panic(err)
	}
	mti, present := got.Request.SMRPMTI.Get()
	fmt.Println(got.OTID == begin.OTID, got.InvokeID, present, mti)
	// Output: true 7 true 0
}
