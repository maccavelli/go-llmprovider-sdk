package providers

// 0105-MADR LB9: catalog.WithListingContext given to a provider's New reaches
// its ListModels, for every provider that lists through catalog.List (C4).
// The transport is in memory and answers at once; no socket is opened (LB20).

import (
	"context"
	"io"
	"net/http"
	"strings"
	"sync"
	"testing"

	"github.com/maccavelli/go-llmprovider-sdk/llmprovider"
	"github.com/maccavelli/go-llmprovider-sdk/llmprovider/catalog"
	"github.com/maccavelli/go-llmprovider-sdk/llmprovider/providers/chatcompat"
)

// mark0105 is the context key the test's listing function marks a bound with.
type mark0105 struct{}

// marks0105 records the mark each request carries, and answers every request
// 404, so that a listing fails at once.
type marks0105 struct {
	mu    sync.Mutex
	marks []string
}

func (m *marks0105) RoundTrip(r *http.Request) (*http.Response, error) {
	mark, _ := r.Context().Value(mark0105{}).(string)
	m.mu.Lock()
	m.marks = append(m.marks, r.Method+" "+r.URL.Path+" "+mark)
	m.mu.Unlock()
	return &http.Response{StatusCode: http.StatusNotFound, Status: "404 Not Found", Header: http.Header{},
		Body: io.NopCloser(strings.NewReader(`{}`)), Request: r}, nil
}

func (m *marks0105) sent() []string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return append([]string(nil), m.marks...)
}

// TestListingContext_EveryProvider_0105 (LB9): for each built-in provider and
// chatcompat, New with WithListingContext and a recording transport; every
// request ListModels makes carries the function's mark.
func TestListingContext_EveryProvider_0105(t *testing.T) {
	fn := func(parent context.Context) (context.Context, context.CancelFunc) {
		return context.WithCancel(context.WithValue(parent, mark0105{}, "lb9"))
	}
	type built struct {
		id  string
		new func(opts ...llmprovider.Option) (llmprovider.Provider, error)
	}
	var cases []built
	for _, d := range Default().Descriptors() {
		cases = append(cases, built{string(d.ID), func(opts ...llmprovider.Option) (llmprovider.Provider, error) {
			return New(d.ID, append([]llmprovider.Option{llmprovider.WithAPIKey("k"), llmprovider.WithModel(firstModel(d))},
				opts...)...)
		}})
	}
	cases = append(cases, built{"chatcompat", func(opts ...llmprovider.Option) (llmprovider.Provider, error) {
		return chatcompat.New(append([]llmprovider.Option{chatcompat.WithID("acme-0105"),
			llmprovider.WithBaseURL("http://127.0.0.1:1/v1"), llmprovider.WithModel("m")}, opts...)...)
	}})
	for _, c := range cases {
		t.Run(c.id, func(t *testing.T) {
			rec := &marks0105{}
			p, err := c.new(llmprovider.WithHTTPClient(&http.Client{Transport: rec}), llmprovider.WithModelProbes(false),
				testCache(t), catalog.WithListingContext(fn))
			if err != nil {
				t.Fatalf("%s: New: %v", c.id, err)
			}
			lister, ok := p.(llmprovider.ModelLister)
			if !ok {
				t.Fatalf("%s: not a ModelLister", c.id)
			}
			_, _ = lister.ListModels(context.Background())
			sent := rec.sent()
			if len(sent) == 0 {
				t.Fatalf("%s: ListModels sent no request", c.id)
			}
			for _, s := range sent {
				if !strings.HasSuffix(s, " lb9") {
					t.Errorf("%s: the listing request %q carries no mark from WithListingContext's function", c.id, s)
				}
			}
		})
	}
}
