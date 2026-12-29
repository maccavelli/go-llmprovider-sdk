package auth_test

import (
	"context"
	"net/http"
	"sync/atomic"
	"testing"

	"github.com/maccavelli/go-llmprovider-sdk/llmprovider"
	"github.com/maccavelli/go-llmprovider-sdk/llmprovider/auth"
	"github.com/maccavelli/go-llmprovider-sdk/llmprovider/catalog"
	"github.com/maccavelli/go-llmprovider-sdk/llmprovider/providers/kilo"
)

// listAnswer0107 answers a model listing at once with an empty model list.
type listAnswer0107 struct{ n atomic.Int32 }

func (l *listAnswer0107) RoundTrip(r *http.Request) (*http.Response, error) {
	l.n.Add(1)
	return &http.Response{StatusCode: http.StatusOK, Status: "200 OK", Header: http.Header{"Content-Type": {"application/json"}},
		Body: http.NoBody, Request: r}, nil
}

// TestRequestContext_IgnoredElsewhere_0107 (VB19, auth half): a provider's
// New and a catalog listing take auth.WithRequestContext and ignore it: no
// error from the option, and its function is never called. It is an external
// test, since catalog and the providers import auth.
func TestRequestContext_IgnoredElsewhere_0107(t *testing.T) {
	var calls atomic.Int32
	opt := auth.WithRequestContext(func(parent context.Context) (context.Context, context.CancelFunc) {
		calls.Add(1)
		return context.WithCancel(parent)
	})
	if _, err := kilo.New(llmprovider.WithAPIKey("k-0107"), opt); err != nil {
		t.Errorf("kilo.New with the option = %v; want it ignored", err)
	}
	cat, err := catalog.List(context.Background(), llmprovider.ProviderKilo, llmprovider.NewStaticToken("k-0107"),
		llmprovider.WithHTTPClient(&http.Client{Transport: &listAnswer0107{}}), opt)
	if err != nil {
		t.Errorf("catalog.List with the option = %v; want it ignored", err)
	}
	_ = cat
	if calls.Load() != 0 {
		t.Errorf("fn called %d times by New and List; want none", calls.Load())
	}
}
