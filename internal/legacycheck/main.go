// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Offline K13 comparison of sanitized direct SRI v1 and sendIMSI v2 samples.
// SPDX-AI-Date: 2026-12-18

// Command legacycheck checks one sanitized lookup sample against an
// independently selected profile and expected fields. It opens no endpoint.
package main

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/gomaja/go-asn1-tcap"
	"github.com/gomaja/go-asn1-tcap/gsmmap"
	mapasn "github.com/gomaja/go-asn1/telecom/ss7/gsm_map"
	phase1 "github.com/gomaja/go-asn1/telecom/ss7/gsm_map/gsm0902_v3_11_0"
	"github.com/gomaja/go-tbcd"
)

// Keep expected identities off the command line and out of the report.
type expectation struct {
	Origin        string `json:"origin"`
	ServiceCentre string `json:"serviceCentre"`
	Outcome       string `json:"outcome"`
	IMSI          string `json:"imsi"`
	MSC           string `json:"msc"`
}

func main() {
	if err := run(os.Args[1:], os.Stdin); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println("Direct sample matched. Legacy operation remains disabled in mapkit.")
}

func run(args []string, in io.Reader) error {
	if len(args) != 3 || (args[0] != "sri-v1" && args[0] != "send-imsi-v2") {
		return errors.New("usage: legacycheck (sri-v1|send-imsi-v2) begin.hex end.hex < expected.json")
	}
	data, err := io.ReadAll(io.LimitReader(in, 4097))
	var want expectation
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err != nil || len(data) > 4096 || dec.Decode(&want) != nil || dec.Decode(new(any)) != io.EOF {
		return errors.New("invalid expectation")
	}
	first, ok := readFrame(args[1]).(*tcap.Begin)
	if !ok {
		return errors.New("expected one complete Begin")
	}
	last, ok := readFrame(args[2]).(*tcap.End)
	if !ok {
		return errors.New("expected one complete direct End")
	}
	return check(args[0], first, last, want)
}

// Bound both text and BER. Do not pass through paths, input or decoder
// errors because even malformed samples can contain subscriber data.
func readFrame(name string) tcap.Message {
	f, err := os.Open(name)
	if err != nil {
		return nil
	}
	defer f.Close()
	text, err := io.ReadAll(io.LimitReader(f, 16385))
	if err != nil || len(text) > 16384 {
		return nil
	}
	b, err := hex.DecodeString(strings.Join(strings.Fields(string(text)), ""))
	if err != nil || len(b) == 0 || len(b) > 4096 {
		return nil
	}
	m, err := tcap.Parse(b)
	if err != nil {
		return nil
	}
	return m
}

func check(profile string, b *tcap.Begin, e *tcap.End, w expectation) error {
	var op tcap.LocalCode
	switch profile {
	case "sri-v1":
		if b.Dialogue != nil || e.Dialogue != nil {
			return errors.New("phase 1 requires omitted dialogue portions")
		}
		op = gsmmap.OpCodeSendRoutingInfoForSM
	case "send-imsi-v2":
		if !acceptedV2(b.Dialogue, e.Dialogue) || w.ServiceCentre != "" || w.MSC != "" {
			return errors.New("expected IMSI retrieval v2 without SRI fields")
		}
		op = gsmmap.OpCodeSendIMSI
	default:
		return errors.New("unsupported lookup profile")
	}
	if !bytes.Equal(b.OTID, e.DTID) || len(b.Components) != 1 || len(e.Components) != 1 {
		return errors.New("expected matching transaction and one component each way")
	}
	i := b.Components[0].Invoke
	if i == nil || i.LinkedID != nil || i.OpCode != op {
		return errors.New("expected one unlinked Invoke for the selected operation")
	}
	if !w.argument(i.Parameter, op) {
		return errors.New("argument or originator mismatch")
	}
	terminal := e.Components[0]
	switch w.Outcome {
	case "result":
		r := terminal.ReturnResultLast
		if r == nil || r.InvokeID != i.InvokeID || r.Result == nil || r.Result.OpCode != op {
			return errors.New("expected matching ReturnResultLast")
		}
		if !w.result(r.Result.Parameter, op) {
			return errors.New("result mismatch")
		}
	case "unknownSubscriber":
		r := terminal.ReturnError
		if r == nil || r.InvokeID != i.InvokeID || r.ErrorCode != gsmmap.ErrorCodeUnknownSubscriber || len(r.Parameter) != 0 || w.IMSI != "" || w.MSC != "" {
			return errors.New("expected matching parameterless unknownSubscriber")
		}
	default:
		return errors.New("expected result or unknownSubscriber")
	}
	return nil
}

func acceptedV2(first, last *tcap.Dialogue) bool {
	if first == nil || first.Request == nil || last == nil || last.Response == nil {
		return false
	}
	q, r := first.Request, last.Response
	user := r.ResultSourceDiagnostic.DialogueServiceUser
	return q.ApplicationContextName == gsmmap.ImsiRetrievalContextV2 && r.ApplicationContextName == q.ApplicationContextName &&
		tcap.OffersVersion1(q.ProtocolVersion) && tcap.OffersVersion1(r.ProtocolVersion) &&
		len(q.UserInformation) == 0 && len(r.UserInformation) == 0 && r.Result.BigInt().Sign() == 0 &&
		user != nil && user.BigInt().Sign() == 0
}

// This probe covers the priority SRI and international ISDN numbers
// used by the synthetic controls. Other shapes require separate review.
func (w expectation) argument(arg []byte, op tcap.LocalCode) bool {
	if op == gsmmap.OpCodeSendIMSI {
		v, err := mapasn.UnmarshalBERISDNAddressString(arg)
		return err == nil && address(v.Value, w.Origin)
	}
	v, err := phase1.SendRoutingInfoForSMArgumentCodec().DecodeBER(arg)
	return err == nil && v.SmRPPRI && v.CugInterlock == nil && v.TeleserviceCode == nil &&
		address(v.MsIsdn, w.Origin) && address(v.ServiceCentreAddress, w.ServiceCentre)
}

func (w expectation) result(result []byte, op tcap.LocalCode) bool {
	if op == gsmmap.OpCodeSendIMSI {
		v, err := mapasn.UnmarshalBERIMSI(result)
		return err == nil && digits(v.Value, w.IMSI, 6)
	}
	v, err := phase1.SendRoutingInfoForSMResultCodec().DecodeBER(result)
	loc := v.Component1.Alternative0
	return err == nil && digits(v.Imsi, w.IMSI, 6) && v.MwdSet == nil && loc != nil && loc.LMsId == nil &&
		loc.LocationInfo.MscNumber != nil && address(*loc.LocationInfo.MscNumber, w.MSC)
}

func address(b []byte, want string) bool {
	return len(b) > 1 && b[0] == 0x91 && digits(b[1:], want, 1)
}

func digits(b []byte, want string, min int) bool {
	if len(want) < min || len(want) > 15 || strings.Trim(want, "0123456789") != "" {
		return false
	}
	enc, err := tbcd.Encode(want)
	return err == nil && bytes.Equal(b, enc)
}
