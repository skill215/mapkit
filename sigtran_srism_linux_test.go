// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Per-binding SRI reply policy and two-process ASP/SGP and IPSP exchanges.
// SPDX-AI-Date: 2026-12-18

//go:build linux && mapkit_sctp

package mapkit_test

import (
	"context"
	"fmt"
	"net/netip"
	"slices"
	"testing"
	"time"

	"github.com/skill215/mapkit"
	"github.com/skill215/mapkit/codec"
)

func TestSIGTRANSRISMProfiles(t *testing.T) {
	n := node(t, mapkit.Config{ID: "H"})
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	for _, profiles := range []map[string]mapkit.SRISMProfile{
		{"typo": mapkit.SRISMLegacy}, {"alternate": 255}, {"home": mapkit.SRISMWithAbsentSubscriberSM, "serving": 3},
	} {
		if a, err := mapkit.OpenAssociationWithSRISMProfiles(ctx, n, services("H", true), profiles); err != mapkit.ErrConfig || a != nil {
			t.Fatal(a, err)
		}
	}
	if a, err := mapkit.OpenAssociationWithSRISMProfiles(ctx, n, services("H", true), map[string]mapkit.SRISMProfile{"home": mapkit.SRISMRequireAbsentIMSI}); err != context.Canceled || a != nil {
		t.Fatal(a, err)
	}
}

func TestSIGTRANLoopbackSRISMAbsent(t *testing.T) {
	for _, ipsp := range []bool{false, true} {
		name := "ASPSGP"
		if ipsp {
			name = "IPSP"
		}
		t.Run(name, func(t *testing.T) {
			reports := runProcesses(t, []string{"G", "H"}, func(ctx context.Context, id, dir string) {
				n := node(t, mapkit.Config{ID: id, RequestTimeout: 10 * time.Second, InboundTimeout: 10 * time.Second})
				defer n.Close()
				other := "G"
				if id == "G" {
					other = "H"
				}
				e := serviceSide{processSide: processSide{t: t, ctx: ctx, id: id, dir: dir, node: n}, other: other, ipsp: ipsp}
				a := e.openSRISM()
				defer a.Close()
				for _, origin := range []string{"G", "H"} {
					for _, tc := range absentCases() {
						binding := map[mapkit.SRISMProfile]string{
							mapkit.SRISMLegacy: "alternate", mapkit.SRISMWithAbsentSubscriberSM: "home", mapkit.SRISMRequireAbsentIMSI: "strict",
						}[tc.profile]
						var tid codec.TransactionID
						var err error
						if id == origin {
							p, err := a.Peer(binding)
							if err != nil {
								t.Fatal(err)
							}
							tid = tc.call(t, ctx, p)
						} else {
							tid, err = tc.answer(ctx, n, binding)
							if err != nil {
								t.Fatal(tc.name, err)
							}
						}
						label := origin + "-" + tc.name
						if tc.client == "start" {
							e.records = append(e.records, wireRecord{Case: label, OTID: fmt.Sprintf("%x", tid), Invoke: 1})
						}
						e.drain(a)
						e.sync(label)
					}
				}
				publishRecords(t, dir, id, e.records)
			})
			if reports == nil {
				return
			}
			if len(reports["G"]) != 12 || !slices.Equal(reports["G"], reports["H"]) {
				t.Fatal("SRI transaction mismatch", reports)
			}
			seen := map[string]bool{}
			for _, r := range reports["G"] {
				if err := r.checkIdentity(r.Case[:1], seen); err != nil {
					t.Fatal(err)
				}
			}
			t.Logf("matched %d SRI exchanges including %d Start identities", 2*len(absentCases()), len(reports["G"]))
		})
	}
}

func (e *serviceSide) openSRISM() *mapkit.Association {
	t := e.t
	c := services(e.id, e.ipsp)
	c.Bindings[1].ID = "strict"
	for i := range c.Bindings {
		c.Bindings[i].Originate = []mapkit.Procedure{mapkit.GatewayV3SRISM}
		c.Bindings[i].Receive = []mapkit.Procedure{mapkit.GatewayV3SRISM}
	}
	if e.id == "G" {
		c.Remote = netip.MustParseAddrPort(endpointFile(t, e.ctx, e.dir, "port"))
		if c.Remote.Addr() != c.Local.Addr() {
			t.Fatal(c.Remote)
		}
	}
	profiles := map[string]mapkit.SRISMProfile{"home": mapkit.SRISMWithAbsentSubscriberSM, "strict": mapkit.SRISMRequireAbsentIMSI}
	a, err := mapkit.OpenAssociationWithSRISMProfiles(e.ctx, e.node, c, profiles)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(a.Close)
	clear(profiles)
	profiles["alternate"] = mapkit.SRISMWithAbsentSubscriberSM
	if e.id == "H" {
		for {
			if addr, ok := a.LocalAddr(); ok {
				endpointPublish(t, e.dir, "port", addr.String())
				break
			}
			select {
			case <-a.Done():
				t.Fatal(a.Err(), a.Status())
			case <-time.After(time.Millisecond):
			}
		}
	}
	if err = a.WaitReady(e.ctx); err != nil {
		t.Fatal(err, a.Status())
	}
	e.sync("ready")
	return a
}
