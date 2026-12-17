// SPDX-AI-Disclosure: ai-generated
// SPDX-AI-Model: GPT-6
// SPDX-AI-Provider: OpenAI
// SPDX-AI-Scope: Public SRI-SM presence, per-call capabilities and concurrent memory exchanges.
// SPDX-AI-Date: 2026-12-16

package mapkit_test

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"
	"testing/synctest"

	"github.com/skill215/mapkit"
)

func TestSMSFResponderRetry(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		a, b, p := pair(t)
		ctx := t.Context()
		done := submit(t, p)
		in := take(t, b)
		v := route
		v.Indicator = mapkit.SMSF3GPPNode
		if err := in.RespondInContinue(ctx, &v); err != mapkit.ErrParameter {
			t.Fatalf("unexpected indicator %v", err)
		}
		if err := in.Continue(ctx); err != nil {
			t.Fatal(err)
		}
		v.Indicator = mapkit.NoNodeIndicator
		v.SMSFNon3GPPNumber = mapkit.Some(mapkit.Address{Digits: "123"})
		if err := in.Respond(ctx, v); err != mapkit.ErrParameter {
			t.Fatalf("unexpected number %v", err)
		}
		v.SMSFNon3GPPNumber = mapkit.Optional[mapkit.Address]{}
		v.SMSF3GPPDiameter = mapkit.Some(mapkit.DiameterAddress{Name: "s.example", Realm: "r.example"})
		if err := in.Respond(ctx, v); err != mapkit.ErrParameter {
			t.Fatalf("unexpected Diameter address %v", err)
		}
		if a.Stats().Pending != 1 || b.Stats().Inbound != 1 {
			t.Fatal("validation consumed the decision")
		}
		reason := mapkit.UnknownSubscriber{Parameter: mapkit.Some(mapkit.UnknownSubscriberParam{Diagnostic: mapkit.Some(mapkit.IMSIUnknown)})}
		if err := in.ReturnError(ctx, reason); err != nil {
			t.Fatal(err)
		}
		expect(t, done, reason, nil)
		synctest.Wait()
		if a.Stats() != (mapkit.Stats{}) || b.Stats() != (mapkit.Stats{}) {
			t.Fatal("retry leaked state")
		}
	})
}

func TestConcurrentOptionalFields(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		a, b, p := pair(t)
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		h := mapkit.Handlers{OnSRISM: func(ctx context.Context, in *mapkit.SRISMInbound) error {
			req := in.Request()
			id, present := req.CorrelationID.Get()
			m, ok := req.SMRPMTI.Get()
			if !present || !ok || m != mapkit.SMSDeliver || id.SIPURIA != "" || !req.IPSMGWGuidanceIndicator {
				return errors.New("missing request fields")
			}
			v := route
			v.LMSI = mapkit.Some([4]byte{0, 0, 0, id.SIPURIB[len(id.SIPURIB)-1]})
			if req.SMSFSupport {
				v.Indicator = mapkit.SMSFNon3GPPNode
				v.SMSF3GPPNumber = mapkit.Some(mapkit.Address{Digits: "99900004"})
				return in.RespondInContinue(ctx, &v)
			}
			v.IPSMGWGuidance = mapkit.Some(mapkit.IPSMGWGuidance{Minimum: 30, Recommended: 120})
			return in.Respond(ctx, v)
		}}
		var workers sync.WaitGroup
		for range 4 {
			workers.Go(func() {
				if err := b.Serve(ctx, h); err != context.Canceled {
					t.Errorf("handler %v", err)
				}
			})
		}
		var clients sync.WaitGroup
		for i := range 24 {
			clients.Go(func() {
				req := query
				req.SMSFSupport = i%2 == 0
				req.IPSMGWGuidanceIndicator = true
				req.SMRPMTI = mapkit.Some(mapkit.SMSDeliver)
				id := mapkit.CorrelationID{SIPURIB: fmt.Sprintf("sip:user@node-%c", 'a'+i)}
				req.CorrelationID = mapkit.Some(id)
				reply, err := p.SendRoutingInfoForSM(ctx, req)
				v, ok := reply.(mapkit.SRISMResult)
				if err != nil || !ok || v.LMSI != mapkit.Some([4]byte{0, 0, 0, byte('a' + i)}) {
					t.Errorf("call %d mismatch %v", i, err)
					return
				}
				if req.SMSFSupport {
					if v.Indicator != mapkit.SMSFNon3GPPNode || v.RoutingForm() != mapkit.RoutingAlternatives {
						t.Error("lost SMSF fields")
					}
				} else if !v.IPSMGWGuidance.Present() || v.RoutingForm() != mapkit.RoutingIndicated {
					t.Error("lost guidance")
				}
			})
		}
		clients.Wait()
		synctest.Wait()
		cancel()
		workers.Wait()
		if a.Stats() != (mapkit.Stats{}) || b.Stats() != (mapkit.Stats{}) {
			t.Fatal("live calls after completion")
		}
	})
}
