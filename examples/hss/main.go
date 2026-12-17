// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Local two-dialogue SRI-SM scenario and handler lifecycle.
// SPDX-AI-Date: 2026-12-16

package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/skill215/mapkit"
	"github.com/skill215/mapkit/codec"
)

const msisdn = "99900001234"

func originalQuery() codec.SRISMBegin {
	return codec.SRISMBegin{
		OTID: "\x00\x12\xa0\x07", InvokeID: 7,
		Request: mapkit.SRISMRequest{
			MSISDN: msisdn, Priority: true, ServiceCentreAddress: "99900002",
		},
	}
}

func run(w io.Writer) error {
	server, err := mapkit.NewNode(mapkit.Config{ID: "hss"})
	if err != nil {
		return err
	}
	defer server.Close()
	client, err := mapkit.NewNode(mapkit.Config{ID: gatewayID})
	if err != nil {
		return err
	}
	defer client.Close()
	peer, _, err := mapkit.ConnectMemory(client, server, 8)
	if err != nil {
		return err
	}

	gw := &gateway{hss: peer}
	sub := subscriber{imsi: "001010000000042", msc: "99900003"}
	h := &hss{
		assignments: map[string]forwardTo{msisdn: gw.receive},
		subscribers: map[string]subscriber{msisdn: sub},
	}
	smsc := smsGMSC{query: originalQuery(), approved: gw}
	begin, err := smsc.query.Marshal()
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	finished := make(chan error, 1)
	go func() {
		finished <- server.Serve(ctx, mapkit.Handlers{OnSRISM: h.onSRISM})
	}()

	err = h.forward(ctx, begin, smsc.receive)
	cancel()
	if workerErr := <-finished; workerErr != nil && !errors.Is(workerErr, context.Canceled) {
		return workerErr
	}
	if err != nil {
		return err
	}

	// Verify both observations before printing the trace. All values
	// are local fixtures. No external subscriber or network is accessed.
	route, ok := gw.byMTID[mtID]
	if !ok || route.IMSI != sub.imsi || route.NetworkNodeNumber != sub.msc {
		return errors.New("gateway did not obtain the provisioned route")
	}
	if smsc.reply != (mapkit.SRISMResult{IMSI: mtID, NetworkNodeNumber: gatewayNumber}) {
		return errors.New("SMS-GMSC did not receive the substituted route")
	}
	_, err = fmt.Fprintln(w, `3a  A  SMSC (SMS-GMSC) -> HSS -> IP-SM-GW    Original SRI-SM
3b  B  IP-SM-GW -> HSS                       New SRI-SM for the same MSISDN
3b  B  HSS -> IP-SM-GW                       Subscriber IMSI and MSC address verified
3c  A  IP-SM-GW -> SMSC (SMS-GMSC)           MT Correlation ID and gateway address verified`)
	return err
}

func main() {
	if err := run(os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
