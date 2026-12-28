package openai

// 0105-MADR's rows on the OpenAI session listings: LB1's openai half (request
// deadlines only, as narrowed on 2026-12-27), LB10 and LB26, and the session
// halves of LB14 and LB15, whose contract (D1) covers every listing. Every
// test waits on events only: the transports answer at once, in memory, and
// open no socket (LB20).

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/maccavelli/go-llmprovider-sdk/llmprovider"
	"github.com/maccavelli/go-llmprovider-sdk/llmprovider/auth"
	"github.com/maccavelli/go-llmprovider-sdk/llmprovider/catalog"
)

// mark0105 is the context key a test's listing function marks its bound with.
type mark0105 struct{}

// markOf is the mark ctx carries, "" for none.
func markOf(ctx context.Context) string {
	m, _ := ctx.Value(mark0105{}).(string)
	return m
}

// bounds0105 is a WithListingContext function that marks each bound it makes
// "s#n", n counting its calls from 1, and records whether each bound's
// CancelFunc has run.
type bounds0105 struct {
	mu    sync.Mutex
	ended []bool
}

func (b *bounds0105) fn(parent context.Context) (context.Context, context.CancelFunc) {
	b.mu.Lock()
	b.ended = append(b.ended, false)
	n := len(b.ended)
	b.mu.Unlock()
	ctx, cancel := context.WithCancel(context.WithValue(parent, mark0105{}, fmt.Sprintf("s#%d", n)))
	return ctx, func() {
		cancel()
		b.mu.Lock()
		b.ended[n-1] = true
		b.mu.Unlock()
	}
}

// calls is how many bounds fn has made.
func (b *bounds0105) calls() int {
	b.mu.Lock()
	defer b.mu.Unlock()
	return len(b.ended)
}

// live is how many bounds fn has made whose CancelFunc has not run.
func (b *bounds0105) live() int {
	b.mu.Lock()
	defer b.mu.Unlock()
	n := 0
	for _, ended := range b.ended {
		if !ended {
			n++
		}
	}
	return n
}

// sessionKind0105 is one of the two session listings: its session, built
// fresh with expiry, and the body its listing answers with.
type sessionKind0105 struct {
	name    string
	session func(client *http.Client, expiry time.Time) *auth.OAuthSession
	listing string
	want    []string
}

// sessionKinds0105 are the ChatGPT and the plan session. Each session
// refreshes at auth.test, so a test tells a listing request from a refresh by
// its host.
var sessionKinds0105 = []sessionKind0105{
	{
		name: "chatgpt",
		session: func(client *http.Client, expiry time.Time) *auth.OAuthSession {
			s := chatGPTListingSession(client)
			s.Expiry = expiry
			return s
		},
		listing: `{"models":[{"slug":"gpt-6-astra","visibility":"list","priority":1}]}`,
		want:    []string{"gpt-6-astra"},
	},
	{
		name: "plan",
		session: func(client *http.Client, expiry time.Time) *auth.OAuthSession {
			s := planSession()
			s.TokenURL, s.HTTPClient, s.Expiry = "https://auth.test/oauth/token", client, expiry
			return s
		},
		listing: `{"models":[{"slug":"gpt-6.1-sol","visibility":"list"}]}`,
		want:    []string{"gpt-6.1-sol"},
	},
}

// refreshReply0105 is the issuer's answer to a refresh.
const refreshReply0105 = `{"access_token":"new-access","refresh_token":"new-refresh","expires_in":3600}`

// listModels0105 lists p's models with ctx.
func listModels0105(t *testing.T, ctx context.Context, p llmprovider.Provider) ([]string, error) {
	t.Helper()
	lister, ok := p.(llmprovider.ModelLister)
	if !ok {
		t.Fatal("the provider is not a ModelLister")
	}
	return lister.ListModels(ctx)
}

// TestListingContext_DefaultIsTenSeconds_0105 (LB1, the openai half, narrowed
// 2026-12-27): with no WithListingContext, each listing request of a ChatGPT
// and of a plan session runs under the bubble's start plus exactly 10 s. The
// token reads run under the caller's context, outside the bound, and are not
// asserted here.
func TestListingContext_DefaultIsTenSeconds_0105(t *testing.T) {
	for _, kind := range sessionKinds0105 {
		t.Run(kind.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				start := time.Now()
				var mu sync.Mutex
				var deadlines []string
				client := &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
					if r.URL.Host == "auth.test" {
						return httpResponse(r, http.StatusOK, refreshReply0105), nil
					}
					dl, ok := r.Context().Deadline()
					mu.Lock()
					deadlines = append(deadlines, fmt.Sprintf("start + %v (set %t)", dl.Sub(start), ok))
					mu.Unlock()
					return httpResponse(r, http.StatusOK, kind.listing), nil
				})}
				p := sessionProvider(t, kind.session(client, start.Add(time.Hour)), "m", llmprovider.WithHTTPClient(client))
				models, err := listModels0105(t, context.Background(), p)
				if err != nil || !slices.Equal(models, kind.want) {
					t.Fatalf("ListModels = %v, %v; want %v", models, err, kind.want)
				}
				mu.Lock()
				defer mu.Unlock()
				if want := []string{"start + 10s (set true)"}; !slices.Equal(deadlines, want) {
					t.Errorf("listing request deadlines = %q; want exactly %q", deadlines, want)
				}
			})
		})
	}
}

// TestListingContext_SessionListings_0105 (LB10; with the session halves of
// LB14 and LB15): listChatGPT and listPlan bound their listing request with
// WithListingContext's function in place of their own 10 s. A nil context
// fails the listing with ErrInvalidRequest naming the option, before any
// listing request, after calling the CancelFunc returned with it; a nil
// CancelFunc is skipped and the listing completes (D1).
func TestListingContext_SessionListings_0105(t *testing.T) {
	for _, kind := range sessionKinds0105 {
		t.Run(kind.name, func(t *testing.T) {
			var mu sync.Mutex
			var marks []string
			client := &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
				if r.URL.Host == "auth.test" {
					return httpResponse(r, http.StatusOK, refreshReply0105), nil
				}
				mu.Lock()
				marks = append(marks, markOf(r.Context()))
				mu.Unlock()
				return httpResponse(r, http.StatusOK, kind.listing), nil
			})}
			sent := func() []string {
				mu.Lock()
				defer mu.Unlock()
				out := slices.Clone(marks)
				marks = nil
				return out
			}

			t.Run("marker", func(t *testing.T) {
				b := &bounds0105{}
				p := sessionProvider(t, kind.session(client, time.Now().Add(time.Hour)), "m",
					llmprovider.WithHTTPClient(client), catalog.WithListingContext(b.fn))
				models, err := listModels0105(t, context.Background(), p)
				if err != nil || !slices.Equal(models, kind.want) {
					t.Fatalf("ListModels = %v, %v; want %v", models, err, kind.want)
				}
				if got := sent(); !slices.Equal(got, []string{"s#1"}) {
					t.Errorf("the listing requests carry %q; want [\"s#1\"]", got)
				}
				if b.calls() != 1 || b.live() != 0 {
					t.Errorf("fn called %d times, %d bound(s) not ended; want once, ended", b.calls(), b.live())
				}
			})

			t.Run("nil_context", func(t *testing.T) {
				cancels := 0
				fn := func(context.Context) (context.Context, context.CancelFunc) {
					return nil, func() { cancels++ }
				}
				p := sessionProvider(t, kind.session(client, time.Now().Add(time.Hour)), "m",
					llmprovider.WithHTTPClient(client), catalog.WithListingContext(fn))
				_, err := listModels0105(t, context.Background(), p)
				got := sent()
				if !errors.Is(err, llmprovider.ErrInvalidRequest) || !strings.Contains(fmt.Sprint(err), "catalog.WithListingContext") ||
					len(got) != 0 || cancels != 1 {
					t.Errorf("ListModels = %v, %d listing request(s), cancel called %d times; "+
						"want ErrInvalidRequest naming catalog.WithListingContext, none, once", err, len(got), cancels)
				}
			})

			t.Run("nil_cancel", func(t *testing.T) {
				fn := func(parent context.Context) (context.Context, context.CancelFunc) {
					ctx, cancel := context.WithCancel(parent)
					t.Cleanup(cancel)
					return ctx, nil
				}
				p := sessionProvider(t, kind.session(client, time.Now().Add(time.Hour)), "m",
					llmprovider.WithHTTPClient(client), catalog.WithListingContext(fn))
				models, err := listModels0105(t, context.Background(), p)
				if err != nil || !slices.Equal(models, kind.want) {
					t.Errorf("ListModels = %v, %v; want %v with the nil CancelFunc skipped", models, err, kind.want)
				}
				if got := sent(); len(got) != 1 {
					t.Errorf("%d listing request(s); want 1", len(got))
				}
			})
		})
	}
}

// TestListingContext_SessionPerRequest_0105 (LB26): the bound is per request.
// The listing refuses the first request with 401 and answers the second; the
// session, expired at the start, refreshes for each token read. fn is called
// exactly twice, each listing request carries its own call's mark, and each
// token read runs outside every listing bound: its refresh request carries no
// mark, and when it is sent every bound fn has made has already ended, so no
// listing deadline can apply to it.
func TestListingContext_SessionPerRequest_0105(t *testing.T) {
	for _, kind := range sessionKinds0105 {
		t.Run(kind.name, func(t *testing.T) {
			b := &bounds0105{}
			var mu sync.Mutex
			var listings, refreshes []string
			client := &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
				mu.Lock()
				defer mu.Unlock()
				if r.URL.Host == "auth.test" {
					refreshes = append(refreshes, fmt.Sprintf("mark %q, %d live bound(s)", markOf(r.Context()), b.live()))
					// Each refresh rotates to a pair of its own.
					return httpResponse(r, http.StatusOK, fmt.Sprintf(
						`{"access_token":"new-access-%d","refresh_token":"new-refresh-%d","expires_in":3600}`,
						len(refreshes), len(refreshes))), nil
				}
				listings = append(listings, markOf(r.Context()))
				if len(listings) == 1 {
					return httpResponse(r, http.StatusUnauthorized, `{"detail":"token expired"}`), nil
				}
				return httpResponse(r, http.StatusOK, kind.listing), nil
			})}
			session := kind.session(client, time.Now().Add(-time.Minute))
			p := sessionProvider(t, session, "m", llmprovider.WithHTTPClient(client), catalog.WithListingContext(b.fn))
			models, err := listModels0105(t, context.Background(), p)
			if waitErr := session.Wait(context.Background()); waitErr != nil {
				t.Errorf("session.Wait = %v", waitErr)
			}
			if err != nil || !slices.Equal(models, kind.want) {
				t.Fatalf("ListModels = %v, %v; want %v after one renewal", models, err, kind.want)
			}
			mu.Lock()
			defer mu.Unlock()
			if b.calls() != 2 || b.live() != 0 {
				t.Errorf("fn called %d times, %d bound(s) not ended; want exactly twice, both ended", b.calls(), b.live())
			}
			if want := []string{"s#1", "s#2"}; !slices.Equal(listings, want) {
				t.Errorf("the listing requests carry %q; want %q, each its own call's", listings, want)
			}
			if want := []string{`mark "", 0 live bound(s)`, `mark "", 0 live bound(s)`}; !slices.Equal(refreshes, want) {
				t.Errorf("the token reads' refreshes saw %q; want %q: no mark and no listing bound", refreshes, want)
			}
		})
	}
}
