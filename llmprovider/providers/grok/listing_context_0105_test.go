package grok

// 0105-MADR LB14, the provider half: a WithListingContext function that
// returns a nil context fails the listing, and a provider's ListModels falls
// back to its static list, as on any listing failure. The transport is in
// memory and answers at once; no socket is opened (LB20).

import (
	"context"
	"io"
	"net/http"
	"slices"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/maccavelli/go-llmprovider-sdk/llmprovider"
	"github.com/maccavelli/go-llmprovider-sdk/llmprovider/catalog"
)

// TestListingContext_NilContext_0105 (LB14, grok): the listing is refused
// before any request, the CancelFunc returned with the nil context is called,
// and ListModels returns grok's static list, not the server's.
func TestListingContext_NilContext_0105(t *testing.T) {
	var requests, cancels atomic.Int32
	client := &http.Client{Transport: roundTripFunc0105(func(r *http.Request) (*http.Response, error) {
		requests.Add(1)
		return &http.Response{StatusCode: http.StatusOK, Header: http.Header{},
			Body: io.NopCloser(strings.NewReader(`{"data":[{"id":"grok-served-only-0105"}]}`)), Request: r}, nil
	})}
	fn := func(context.Context) (context.Context, context.CancelFunc) {
		return nil, func() { cancels.Add(1) }
	}
	p := build(t, apiKey("https://grok.test/v1", "grok-4.5", llmprovider.WithHTTPClient(client),
		llmprovider.WithModelProbes(false), catalog.WithListingContext(fn))...)
	models, err := list(t, p)
	want := catalog.Static(llmprovider.ProviderGrok)
	if err != nil || !slices.Equal(models, want) {
		t.Errorf("ListModels = %v, %v; want the static list %v", models, err, want)
	}
	if n, c := requests.Load(), cancels.Load(); n != 0 || c != 1 {
		t.Errorf("%d request(s) sent, cancel called %d times; want none, once", n, c)
	}
}

// roundTripFunc0105 is a function as an http.RoundTripper.
type roundTripFunc0105 func(*http.Request) (*http.Response, error)

func (f roundTripFunc0105) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
