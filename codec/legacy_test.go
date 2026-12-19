// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Public rejection of legacy lookups and relays with byte-identical v3 controls.
// SPDX-AI-Date: 2026-12-18

package codec_test

import (
	"bytes"
	"testing"

	"github.com/gomaja/go-asn1-tcap"
	"github.com/gomaja/go-asn1-tcap/gsmmap"
	"github.com/skill215/mapkit/codec"
)

func TestLegacyBeginDispatch(t *testing.T) {
	for _, tc := range []struct {
		name, fixture string
		context       tcap.OID
		op            tcap.LocalCode
		want          error
	}{
		{"noDialogue", "k13-sri-begin", "", 45, codec.ErrDialogue},
		{"explicitV1", "k13-sri-begin", gsmmap.ShortMsgGatewayContextV1, 45, codec.ErrDialogue},
		{"gatewayV2", "begin", gsmmap.ShortMsgGatewayContextV2, 45, codec.ErrDialogue},
		{"sendIMSI", "k13-imsi-begin", gsmmap.ImsiRetrievalContextV2, 58, codec.ErrDialogue},
		{"sendIMSIWithoutDialogue", "k13-imsi-begin", "", 58, codec.ErrDialogue},
		{"sendIMSIInGateway", "k13-imsi-begin", gsmmap.ShortMsgGatewayContextV3, 58, codec.ErrComponent},
		{"sriInRetrieval", "begin", gsmmap.ImsiRetrievalContextV2, 45, codec.ErrDialogue},
		{"relayV1", "mo-begin", "", 46, codec.ErrDialogue},
		{"relayV2MO", "mo-begin", gsmmap.ShortMsgMORelayContextV2, 46, codec.ErrDialogue},
		{"relayV2MT", "mt-begin", gsmmap.ShortMsgMTRelayContextV2, 46, codec.ErrDialogue},
		{"forwardInMTv3", "mt-begin", gsmmap.ShortMsgMTRelayContextV3, 46, codec.ErrComponent},
	} {
		t.Run(tc.name, func(t *testing.T) {
			msg, err := tcap.Parse(fixture(t, tc.fixture))
			if err != nil {
				t.Fatal(err)
			}
			b := msg.(*tcap.Begin)
			b.Components[0].Invoke.OpCode = tc.op
			b.Dialogue = nil
			if tc.context != "" {
				b.Dialogue = &tcap.Dialogue{Request: &tcap.AARQ{ProtocolVersion: tcap.ProtocolVersion1(), ApplicationContextName: tc.context}}
			}
			raw, err := b.Marshal()
			if err != nil {
				t.Fatal(err)
			}
			env, err := codec.ParseEnvelope(raw)
			if err != nil {
				t.Fatal(err)
			}
			if p, err := env.Procedure(); p != 0 || err != tc.want {
				t.Fatal(p, err)
			}
			if _, err = env.SRISMBegin(); err == nil {
				t.Fatal("accepted as Gateway v3 SRI")
			}
			if _, err = env.ForwardSMBegin(); err == nil {
				t.Fatal("accepted as relay v3")
			}
			if _, err = codec.InspectSRISMWithProfile(raw, codec.SRISMWithAbsentSubscriberSM); err == nil {
				t.Fatal("reply policy widened Begin")
			}
		})
	}
}

func TestLegacyDirectEndDispatch(t *testing.T) {
	for _, name := range []string{"sri-result", "sri-unknown", "imsi-result", "imsi-unknown"} {
		raw := fixture(t, "k13-"+name)
		for _, p := range []codec.SRISMProfile{codec.SRISMLegacy, codec.SRISMWithAbsentSubscriberSM, codec.SRISMRequireAbsentIMSI} {
			if r, err := codec.ParseSRISMEndWithProfile(raw, p); r.Reply != nil || err != codec.ErrDialogue {
				t.Fatal(name, p, r, err)
			}
		}
	}
	// The same local operation and these exact argument/result octets fit
	// both SRI schemas. The context and transaction state are decisive.
	sri := query()
	sri.Request.MSISDN = "99900001"
	for name, frame := range map[string]interface{ Marshal() ([]byte, error) }{"begin": sri, "result": success(), "unknown": unknown()} {
		wire, err := frame.Marshal()
		if err != nil {
			t.Fatal(err)
		}
		msg, err := tcap.Parse(wire)
		if err != nil {
			t.Fatal(err)
		}
		switch m := msg.(type) {
		case *tcap.Begin:
			got, err := codec.ParseSRISMBegin(wire)
			if err != nil || got != sri {
				t.Fatal(got, err)
			}
			m.Dialogue = nil
		case *tcap.End:
			got, err := codec.ParseSRISMEnd(wire)
			if err != nil || got != frame {
				t.Fatal(got, err)
			}
			m.Dialogue = nil
		}
		bare, err := msg.Marshal()
		if err != nil || !bytes.Equal(bare, fixture(t, "k13-sri-"+name)) {
			t.Fatal(name, err)
		}
	}
}
