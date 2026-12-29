package auth

import (
	"context"
	"net/http"
	"testing"
	"testing/synctest"
	"time"

	"github.com/maccavelli/go-llmprovider-sdk/llmprovider"
)

// The deadline tests of 0107-MADR (VB28, VB29, VB38). Each runs in a synctest
// bubble, where the bubble's clock reaches a bound that nothing else ends, so
// the request's deadline is read exactly and no real clock is waited on.

// TestKiloProfile_RequestBoundKept_0107 (VB28): without the option, KiloProfile
// sends its request under doBounded's 30 s, as before; an unrelated shared
// option changes nothing.
func TestKiloProfile_RequestBoundKept_0107(t *testing.T) {
	for name, opts := range map[string][]llmprovider.Option{
		"no_option":        nil,
		"unrelated_option": {llmprovider.SharedOption("test.Unrelated0107", 1)},
	} {
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				start := time.Now()
				tr := newTr0107("stall", 0)
				_, err := KiloProfile(context.Background(), kiloTestToken, append([]llmprovider.Option{tr.client()}, opts...)...)
				s := <-tr.seen
				if err == nil {
					t.Error("KiloProfile = nil; want the 30 s bound to end the stalled request")
				}
				if got := s.deadline.Sub(start); !s.has || got != 30*time.Second {
					t.Errorf("request deadline start+%v (set %t); want start+30s", got, s.has)
				}
			})
		})
	}
}

// TestRequestContext_NilIsTheDefault_0107 (VB29): WithRequestContext(nil) is
// the default, as absent.
func TestRequestContext_NilIsTheDefault_0107(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		start := time.Now()
		tr := newTr0107("stall", 0)
		_, err := KiloProfile(context.Background(), kiloTestToken, tr.client(), WithRequestContext(nil))
		s := <-tr.seen
		if err == nil {
			t.Error("KiloProfile = nil; want the 30 s bound to end the stalled request")
		}
		if got := s.deadline.Sub(start); !s.has || got != 30*time.Second {
			t.Errorf("request deadline start+%v (set %t); want start+30s", got, s.has)
		}
	})
}

// TestRequestBound_OtherCallersKept_0107 (VB38): the other auth requests keep
// doBounded's 30 s whatever options the caller holds elsewhere: the Kilo
// device authorisation request's deadline is start plus exactly 30 s, with the
// option present in an option list of the same program.
func TestRequestBound_OtherCallersKept_0107(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		start := time.Now()
		r := &rec0107{name: "a"}
		_ = r.option() // the option exists; no function but KiloProfile reads it
		tr := newTr0107("stall", 0)
		resp, err := kiloDeviceRequest(context.Background(), oauthFlowConfig{httpClient: &http.Client{Transport: tr}},
			http.MethodPost, "https://kilo.example.test/api/device-auth/codes")
		if resp != nil {
			_ = resp.Body.Close()
		}
		s := <-tr.seen
		if err == nil {
			t.Error("kiloDeviceRequest = nil; want the 30 s bound to end the stalled request")
		}
		if got := s.deadline.Sub(start); !s.has || got != 30*time.Second {
			t.Errorf("request deadline start+%v (set %t); want start+30s", got, s.has)
		}
		if r.calls.Load() != 0 {
			t.Errorf("the option's function was called %d times by another caller; want none", r.calls.Load())
		}
	})
}
