package catalog

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/maccavelli/go-llmprovider-sdk/llmprovider"
	"github.com/maccavelli/go-llmprovider-sdk/llmprovider/auth"
	"github.com/maccavelli/go-llmprovider-sdk/llmprovider/internal/chatgpt"
)

// planListedSlugs are the visible slugs of the synthetic plan listing
// (testdata/session-listing-0100/plan-models.json), in its order. Issue #14
// gives only the count, 12 entries with 10 visible, and the first slug.
var planListedSlugs = []string{"gpt-6.2-sol", "gpt-6.2-sol-mini", "gpt-6.1-sol", "gpt-6.2-luna", "codex-sol-mini",
	"gpt-6.1-luna", "gpt-6.2-nova", "gpt-6.1-nova", "gpt-6-astra", "gpt-5.6-sol"}

// planModels is the synthetic plan listing.
func planModels(t *testing.T) []byte {
	t.Helper()
	b, err := os.ReadFile("testdata/session-listing-0100/plan-models.json")
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// planSession is a ChatGPT plan session with access token access and,
// unless empty, account id account. Its resource marks it a plan session.
func planSession(access, account string) *auth.OAuthSession {
	return &auth.OAuthSession{Provider: llmprovider.ProviderOpenAI, Issuer: auth.DefaultOpenAIIssuer, Access: access,
		Expiry: time.Now().Add(time.Hour), AccountID: account, Resource: "https://api.openai.com/v1"}
}

// codexSession is a ChatGPT session for the Codex backend, with account id
// account unless empty.
func codexSession(access, account string) *auth.OAuthSession {
	return &auth.OAuthSession{Provider: llmprovider.ProviderOpenAI, Issuer: auth.DefaultOpenAIIssuer, Access: access,
		Expiry: time.Now().Add(time.Hour), AccountID: account, Kind: auth.SessionChatGPT}
}

// codexModels is a Codex listing: by priority, gpt-top then gpt-low; one
// hidden and one not supported in the API are left out.
const codexModels = `{"models":[{"slug":"gpt-low","priority":9,"visibility":"list"},` +
	`{"slug":"gpt-hidden","priority":1,"visibility":"hide"},{"slug":"gpt-off","priority":2,"supported_in_api":false},` +
	`{"slug":"gpt-top","priority":1}]}`

// switchServer answers each request with its current reply: a status and a
// body. It counts its requests and keeps them.
type switchServer struct {
	*httptest.Server
	mu       sync.Mutex
	status   int
	body     []byte
	requests []*http.Request
}

func newSwitchServer(t *testing.T, status int, body []byte) *switchServer {
	t.Helper()
	s := &switchServer{status: status, body: body}
	s.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.mu.Lock()
		s.requests = append(s.requests, r.Clone(context.Background()))
		status, body := s.status, s.body
		s.mu.Unlock()
		w.WriteHeader(status)
		_, _ = w.Write(body)
	}))
	t.Cleanup(s.Close)
	return s
}

func (s *switchServer) reply(status int, body []byte) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.status, s.body = status, body
}

func (s *switchServer) sent() []*http.Request {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.requests)
}

// moveListingClock moves the listing caches' clock by d for the rest of the
// test, so that a cached listing is no longer fresh.
func moveListingClock(t *testing.T, d time.Duration) {
	t.Helper()
	saved := listingNow
	listingNow = func() time.Time { return saved().Add(d) }
	t.Cleanup(func() { listingNow = saved })
}

// emptyCatalog reports whether cat holds no id in any view.
func emptyCatalog(cat Catalog) bool {
	return len(cat.Recommended) == 0 && len(cat.Usable) == 0 && len(cat.Menu) == 0
}

// TestList_PlanSession_0100 (0100-MADR D2, SL1, SL13): a plan session lists
// its own catalog, live, in listing order: one GET /models with the bearer
// token alone. A slug holding a control character is dropped.
func TestList_PlanSession_0100(t *testing.T) {
	s := newPagedServer(t, planModels(t))
	cat, err := List(context.Background(), llmprovider.ProviderOpenAI, planSession("p", "acct"),
		llmprovider.WithBaseURL(s.URL), testCache(t))
	if err != nil || !cat.Live || cat.Source != ListLive || cat.Err != nil || !slices.Equal(cat.Usable, planListedSlugs) {
		t.Fatalf("List = %+v, %v; want live, ListLive, no Err, the 10 listed slugs in order", cat, err)
	}
	sent := s.sent()
	if len(sent) != 1 || sent[0].URL.Path != "/models" || sent[0].URL.RawQuery != "" ||
		sent[0].Header.Get("Authorization") != "Bearer p" || sent[0].Header.Get(chatgpt.HeaderOriginator) != "" ||
		sent[0].Header.Get(chatgpt.HeaderAccount) != "" {
		t.Errorf("requests %d: %v; want one GET /models with the bearer token only", len(sent), sent)
	}
	t.Run("control", func(t *testing.T) {
		s := newPagedServer(t, []byte(`{"models":[{"slug":"gpt-6.2-sol","visibility":"list"},`+
			`{"slug":"gpt-\u001bbad","visibility":"list"}]}`))
		cat, err := List(context.Background(), llmprovider.ProviderOpenAI, planSession("p", "acct"),
			llmprovider.WithBaseURL(s.URL), testCache(t))
		if err != nil || !cat.Live || !slices.Equal(cat.Usable, []string{"gpt-6.2-sol"}) {
			t.Errorf("List = %+v, %v; want live with the control-character slug dropped", cat, err)
		}
	})
}

// TestList_ChatGPTSession_0100 (0100-MADR D2, SL2, SL3): a ChatGPT session,
// an OAuth one or the Codex CLI's, lists the Codex backend with the
// session's headers and client_version, by priority.
func TestList_ChatGPTSession_0100(t *testing.T) {
	check := func(t *testing.T, src llmprovider.TokenSource, bearer string) {
		t.Helper()
		s := newPagedServer(t, []byte(codexModels))
		cat, err := List(context.Background(), llmprovider.ProviderOpenAI, src, llmprovider.WithBaseURL(s.URL), testCache(t))
		if err != nil || !cat.Live || cat.Err != nil || !slices.Equal(cat.Usable, []string{"gpt-top", "gpt-low"}) {
			t.Fatalf("List = %+v, %v; want live, [gpt-top gpt-low]", cat, err)
		}
		sent := s.sent()
		if len(sent) != 1 || sent[0].URL.Path != "/models" || !sent[0].URL.Query().Has("client_version") ||
			sent[0].Header.Get(chatgpt.HeaderOriginator) == "" || sent[0].Header.Get(chatgpt.HeaderAccount) != "acct" ||
			sent[0].Header.Get("Authorization") != "Bearer "+bearer {
			t.Errorf("requests %d: %v; want one GET /models?client_version=… with the session's headers", len(sent), sent)
		}
	}
	t.Run("oauth", func(t *testing.T) { check(t, codexSession("a", "acct"), "a") })
	t.Run("vendor", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "auth.json")
		if err := os.WriteFile(path, []byte(`{"tokens":{"access_token":"v","account_id":"acct"}}`), 0o600); err != nil {
			t.Fatal(err)
		}
		check(t, &auth.VendorCLISession{Provider: llmprovider.ProviderOpenAI, Path: path}, "v")
	})
}

// recordingTransport answers every request in-process, dialling nothing,
// and keeps each request's URL.
type recordingTransport struct {
	mu   sync.Mutex
	urls []string
	body string
}

func (r *recordingTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	r.mu.Lock()
	r.urls = append(r.urls, req.URL.Scheme+"://"+req.URL.Host+req.URL.Path)
	r.mu.Unlock()
	return &http.Response{StatusCode: http.StatusOK, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(r.body)),
		Request: req}, nil
}

// TestList_SessionDefaultBase_0100 (0100-MADR D2, SL14): with no base URL, a
// plan session lists the platform and a ChatGPT session the Codex backend.
func TestList_SessionDefaultBase_0100(t *testing.T) {
	for name, c := range map[string]struct {
		src  llmprovider.TokenSource
		want string
	}{
		"plan":    {planSession("p", "acct"), openAIListingBase + "/models"},
		"chatgpt": {codexSession("a", "acct"), chatgpt.BaseURL + "/models"},
	} {
		t.Run(name, func(t *testing.T) {
			rt := &recordingTransport{body: codexModels}
			if _, err := List(context.Background(), llmprovider.ProviderOpenAI, c.src,
				llmprovider.WithHTTPClient(&http.Client{Transport: rt}), testCache(t)); err != nil {
				t.Fatal(err)
			}
			if len(rt.urls) != 1 || rt.urls[0] != c.want {
				t.Errorf("requests %q; want one to %s", rt.urls, c.want)
			}
		})
	}
}

// TestListingKey_SessionBase_0100 (0100-MADR D6, SL25): a ChatGPT session's
// listing is keyed under the base it reads.
func TestListingKey_SessionBase_0100(t *testing.T) {
	cfg, err := listingConfig(llmprovider.ProviderOpenAI, nil)
	if err != nil {
		t.Fatal(err)
	}
	src := codexSession("a", "acct")
	key := listingKeyFor(llmprovider.ProviderOpenAI, withSession(cfg, llmprovider.ProviderOpenAI, src),
		llmprovider.Token{Value: "a"})
	if key.baseURL != chatgpt.BaseURL {
		t.Errorf("key base %q; want %q", key.baseURL, chatgpt.BaseURL)
	}
}

// TestList_SessionCacheKey_0100 (0100-MADR D6, SL15, SL24): a session's
// listing is keyed by its kind and account, else its token; a key's by its
// token.
func TestList_SessionCacheKey_0100(t *testing.T) {
	list := func(t *testing.T, s *switchServer, opt llmprovider.Option, src llmprovider.TokenSource) Catalog {
		t.Helper()
		cat, err := List(context.Background(), llmprovider.ProviderOpenAI, src, llmprovider.WithBaseURL(s.URL), opt)
		if err != nil {
			t.Fatal(err)
		}
		return cat
	}
	for _, c := range []struct {
		name         string
		first, then  llmprovider.TokenSource
		wantRequests int
	}{
		{"key-and-session", planSession("p", ""), llmprovider.NewStaticToken("p"), 2},
		{"same-account", planSession("p1", "acct"), planSession("p2", "acct"), 1},
		{"other-account", planSession("p", "acct-1"), planSession("p", "acct-2"), 2},
		{"no-account", planSession("p1", ""), planSession("p2", ""), 2},
	} {
		t.Run(c.name, func(t *testing.T) {
			s := newSwitchServer(t, http.StatusOK, planModels(t))
			opt := testCache(t)
			list(t, s, opt, c.first)
			list(t, s, opt, c.then)
			if n := len(s.sent()); n != c.wantRequests {
				t.Errorf("%d requests; want %d", n, c.wantRequests)
			}
		})
	}
}

// TestList_APIKeyUnchanged_0100 (0100-MADR D2, SL4): a key's listing reads
// the platform's data array, name-filtered, as before; a models array beside
// it is not read.
func TestList_APIKeyUnchanged_0100(t *testing.T) {
	s := newPagedServer(t, []byte(`{"data":[{"id":"gpt-6.2-sol"},{"id":"dall-e-3"}],`+
		`"models":[{"slug":"gpt-other","visibility":"list"}]}`))
	cat, err := List(context.Background(), llmprovider.ProviderOpenAI, llmprovider.NewStaticToken("k"),
		llmprovider.WithBaseURL(s.URL), testCache(t))
	if err != nil || !cat.Live || !slices.Equal(cat.Usable, []string{"gpt-6.2-sol"}) {
		t.Errorf("List = %+v, %v; want live, [gpt-6.2-sol]", cat, err)
	}
}

// TestList_SessionUnusableReply_0100 (0100-MADR D3, SL5, SL5b, SL8, SL13b): a
// session's reply that cannot be used, or a refusal, is an empty catalog
// with its reason in Err, never the static catalog.
func TestList_SessionUnusableReply_0100(t *testing.T) {
	const noArray = `llmprovider: incomplete response: model listing: the plan catalog has no "models" array`
	const noCodexArray = `llmprovider: incomplete response: model listing: the chatgpt catalog has no "models" array`
	const allControl = "llmprovider: incomplete response: model listing: every listed slug holds a control character"
	// A valid models array past the page bound, so only the bound refuses it.
	entry := []byte(`{"slug":"gpt-6.2-sol","visibility":"list"},`)
	big := append(append([]byte(`{"models":[`), bytes.Repeat(entry, listingPageLimit/len(entry)+1)...),
		`{"slug":"gpt-last","visibility":"list"}]}`...)
	// part is a part of the Err text a case's cause names, where the
	// whole text is the decoder's.
	part := map[string]string{"oversized": "the reply is larger than", "not-json": "decode"}
	for _, c := range []struct {
		name   string
		src    llmprovider.TokenSource
		status int
		body   []byte
		kind   error
		text   string // the exact Err text, or "" for the kind alone
	}{
		{"data", planSession("p", "acct"), 200, []byte(`{"object":"list","data":[{"id":"gpt-5.5"}]}`), llmprovider.ErrIncomplete, noArray},
		{"null", planSession("p", "acct"), 200, []byte(`{"models":null}`), llmprovider.ErrIncomplete, noArray},
		{"oversized", planSession("p", "acct"), 200, big, llmprovider.ErrIncomplete, ""},
		{"not-json", planSession("p", "acct"), 200, []byte(`{"models":[`), llmprovider.ErrIncomplete, ""},
		{"all-control", planSession("p", "acct"), 200, []byte(`{"models":[{"slug":"gpt-\u001ba","visibility":"list"},` +
			`{"slug":"gpt-\u0007b","visibility":"list"}]}`), llmprovider.ErrIncomplete, allControl},
		{"not-eligible", planSession("p", "acct"), 403, []byte(`{"error":{"type":"invalid_request_error",` +
			`"code":"subscription_sharing_user_not_eligible","message":"not eligible"}}`), llmprovider.ErrNotPermitted, ""},
		{"chatgpt-data", codexSession("a", "acct"), 200, []byte(`{"object":"list","data":[{"id":"gpt-5.5"}]}`), llmprovider.ErrIncomplete, noCodexArray},
		{"chatgpt-null", codexSession("a", "acct"), 200, []byte(`{"models":null}`), llmprovider.ErrIncomplete, noCodexArray},
		{"chatgpt-missing", codexSession("a", "acct"), 200, []byte(`{}`), llmprovider.ErrIncomplete, noCodexArray},
	} {
		t.Run(c.name, func(t *testing.T) {
			s := newSwitchServer(t, c.status, c.body)
			cat, err := List(context.Background(), llmprovider.ProviderOpenAI, c.src, llmprovider.WithBaseURL(s.URL), testCache(t))
			if err != nil || cat.Live || cat.Source != ListStatic || !emptyCatalog(cat) || !errors.Is(cat.Err, c.kind) ||
				c.text != "" && cat.Err.Error() != c.text || part[c.name] != "" && !strings.Contains(cat.Err.Error(), part[c.name]) {
				t.Errorf("List = %+v, %v; want an empty catalog, not live, ListStatic, Err %v %q %q", cat, err, c.kind,
					c.text, part[c.name])
			}
		})
	}
}

// TestList_SessionListsNothing_0100 (0100-MADR D3, SL6, SL6b): a valid
// listing that keeps no entry is a live, empty catalog with no error. The
// same body is what PlanSlugs reports as listing none, with the provider's
// text.
func TestList_SessionListsNothing_0100(t *testing.T) {
	const want = "llmprovider: incomplete response: model listing: the plan catalog listed no models"
	for name, body := range map[string]string{
		"none visible": `{"models":[{"slug":"gpt-hidden","visibility":"hide"}]}`,
		"empty":        `{"models":[]}`,
	} {
		t.Run(name, func(t *testing.T) {
			s := newPagedServer(t, []byte(body))
			cat, err := List(context.Background(), llmprovider.ProviderOpenAI, planSession("p", "acct"),
				llmprovider.WithBaseURL(s.URL), testCache(t))
			if err != nil || !cat.Live || cat.Source != ListLive || cat.Err != nil || !emptyCatalog(cat) || cat.FetchedAt.IsZero() {
				t.Errorf("List = %+v, %v; want a live, empty catalog with no Err, read now", cat, err)
			}
			var page struct {
				Models []chatgpt.CatalogModel `json:"models"`
			}
			if err := json.Unmarshal([]byte(body), &page); err != nil {
				t.Fatal(err)
			}
			if _, err := chatgpt.PlanSlugs(page.Models); !errors.Is(err, chatgpt.ErrPlanListedNone) || err.Error() != want {
				t.Errorf("PlanSlugs = %v; want ErrPlanListedNone, %q", err, want)
			}
		})
	}
	t.Run("chatgpt", func(t *testing.T) {
		s := newPagedServer(t, []byte(`{"models":[{"slug":"gpt-hidden","visibility":"hide"},`+
			`{"slug":"gpt-off","supported_in_api":false}]}`))
		cat, err := List(context.Background(), llmprovider.ProviderOpenAI, codexSession("a", "acct"),
			llmprovider.WithBaseURL(s.URL), testCache(t))
		if err != nil || !cat.Live || cat.Source != ListLive || cat.Err != nil || !emptyCatalog(cat) || cat.FetchedAt.IsZero() {
			t.Errorf("List = %+v, %v; want a live, empty catalog with no Err, read now", cat, err)
		}
	})
}

// TestList_SessionTransient_0100 (0100-MADR D3, D6, SL9, SL9b): a transient
// failure serves the last good listing, the cache's under the session's key
// (across a token refresh too) or WithLastGood's; with none, the catalog is
// empty with the failure in Err.
func TestList_SessionTransient_0100(t *testing.T) {
	const unavailable = `{"error":{"message":"unavailable"}}`
	stale := func(t *testing.T, cat Catalog, err error) {
		t.Helper()
		if err != nil || cat.Source != ListStale || !cat.Live || !errors.Is(cat.Err, llmprovider.ErrProviderUnavailable) ||
			!slices.Equal(cat.Usable, planListedSlugs) {
			t.Errorf("List = %+v, %v; want ListStale, live, ErrProviderUnavailable, the last good slugs", cat, err)
		}
	}
	for name, then := range map[string]*auth.OAuthSession{
		"cache":   planSession("p1", "acct"),
		"rotated": planSession("p2", "acct"),
	} {
		t.Run(name, func(t *testing.T) {
			s := newSwitchServer(t, http.StatusOK, planModels(t))
			opt := testCache(t)
			if _, err := List(context.Background(), llmprovider.ProviderOpenAI, planSession("p1", "acct"),
				llmprovider.WithBaseURL(s.URL), opt); err != nil {
				t.Fatal(err)
			}
			s.reply(http.StatusServiceUnavailable, []byte(unavailable))
			moveListingClock(t, 11*time.Minute)
			cat, err := List(context.Background(), llmprovider.ProviderOpenAI, then, llmprovider.WithBaseURL(s.URL), opt)
			stale(t, cat, err)
		})
	}
	t.Run("last-good", func(t *testing.T) {
		s := newSwitchServer(t, http.StatusServiceUnavailable, []byte(unavailable))
		cat, err := List(context.Background(), llmprovider.ProviderOpenAI, planSession("p", "acct"),
			llmprovider.WithBaseURL(s.URL), testCache(t), WithLastGood(planListedSlugs, time.Now().Add(-time.Hour)))
		stale(t, cat, err)
	})
	t.Run("none", func(t *testing.T) {
		s := newSwitchServer(t, http.StatusServiceUnavailable, []byte(unavailable))
		cat, err := List(context.Background(), llmprovider.ProviderOpenAI, planSession("p", "acct"),
			llmprovider.WithBaseURL(s.URL), testCache(t))
		if err != nil || cat.Live || cat.Source != ListStatic || !emptyCatalog(cat) ||
			!errors.Is(cat.Err, llmprovider.ErrProviderUnavailable) {
			t.Errorf("List = %+v, %v; want an empty catalog with ErrProviderUnavailable", cat, err)
		}
	})
}

// TestList_SessionRenewsOnce_0100 (0100-MADR D2, SL7): a session listing
// refused with 401 renews the session once and lists live.
func TestList_SessionRenewsOnce_0100(t *testing.T) {
	for name, c := range map[string]struct {
		kind auth.SessionKind
		body string
		want []string
	}{
		"plan":    {auth.SessionChatGPTPlan, string(planModels(t)), planListedSlugs},
		"chatgpt": {auth.SessionChatGPT, codexModels, []string{"gpt-top", "gpt-low"}},
	} {
		t.Run(name, func(t *testing.T) {
			var listings atomic.Int32
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/oauth/token" {
					w.Header().Set("Content-Type", "application/json")
					_, _ = io.WriteString(w, `{"access_token":"s1","refresh_token":"r1","expires_in":3600,"token_type":"Bearer"}`)
					return
				}
				listings.Add(1)
				if r.Header.Get("Authorization") != "Bearer s1" {
					w.WriteHeader(http.StatusUnauthorized)
					_, _ = io.WriteString(w, `{"error":{"message":"expired"}}`)
					return
				}
				_, _ = io.WriteString(w, c.body)
			}))
			defer srv.Close()
			session := &auth.OAuthSession{Provider: llmprovider.ProviderOpenAI, Issuer: auth.DefaultOpenAIIssuer,
				TokenURL: srv.URL + "/oauth/token", Access: "s0", Refresh: "r0", Expiry: time.Now().Add(time.Hour),
				ClientID: auth.DefaultOpenAIClientID, AccountID: "acct", Kind: c.kind, HTTPClient: srv.Client()}
			if c.kind == auth.SessionChatGPTPlan {
				session.Resource = "https://api.openai.com/v1"
			}
			cat, err := List(context.Background(), llmprovider.ProviderOpenAI, session, llmprovider.WithBaseURL(srv.URL), testCache(t))
			if err != nil || !cat.Live || cat.Err != nil || !slices.Equal(cat.Usable, c.want) || listings.Load() != 2 {
				t.Errorf("List = %+v, %v after %d listings; want live, %q, after 2", cat, err, listings.Load(), c.want)
			}
		})
	}
}

// sessionRankDoc is a document whose OpenAI section covers none of the plan
// listing's slugs.
const sessionRankDoc = `{"openai":{"models":{"zz-other":{"name":"Z","reasoning":true,"tool_call":true,` +
	`"cost":{"input":1,"output":2},"limit":{"context":400000}}}}}`

// sessionPartialDoc covers two slugs late in the plan listing, with facts that
// make both eligible; gpt-6-astra costs more, so it ranks first.
const sessionPartialDoc = `{"openai":{"models":{` +
	`"gpt-6-astra":{"name":"Astra","reasoning":true,"tool_call":true,"release_date":"2026-10-01",` +
	`"cost":{"input":10,"output":10},"limit":{"context":400000}},` +
	`"gpt-6.1-nova":{"name":"Nova","reasoning":true,"tool_call":true,"release_date":"2026-10-01",` +
	`"cost":{"input":5,"output":5},"limit":{"context":400000}}}}}`

// TestList_SessionRanking_0100 (0100-MADR D4, SL10, SL11, SL12): no listed
// slug is dropped. With no slug covered, the band is the first six in
// listing order under every profile; with some covered, they rank first and
// the uncovered follow in listing order. A slug the key listing's name
// filter refuses is kept.
func TestList_SessionRanking_0100(t *testing.T) {
	list := func(t *testing.T, doc string, opts ...llmprovider.Option) Catalog {
		t.Helper()
		meta, err := ParseMetadata(strings.NewReader(doc))
		if err != nil {
			t.Fatal(err)
		}
		s := newPagedServer(t, planModels(t))
		cat, err := List(context.Background(), llmprovider.ProviderOpenAI, planSession("p", "acct"),
			append([]llmprovider.Option{llmprovider.WithBaseURL(s.URL), testCache(t), WithMetadata(meta)}, opts...)...)
		if err != nil || !cat.Live || !slices.Equal(cat.Usable, planListedSlugs) {
			t.Fatalf("List = %+v, %v; want live with every listed slug", cat, err)
		}
		return cat
	}
	for name, profile := range map[string]Profile{"capable": ProfileCapable, "utility": ProfileUtility, "agent": ProfileAgent} {
		t.Run(name, func(t *testing.T) {
			cat := list(t, sessionRankDoc, WithProfile(profile))
			if len(cat.Recommended) != len(planListedSlugs) || !slices.Equal(cat.Recommended[:MaxListed], planListedSlugs[:MaxListed]) {
				t.Errorf("Recommended %q; want all 10, the first six in listing order %q", cat.Recommended, planListedSlugs[:MaxListed])
			}
			cut := list(t, sessionRankDoc, WithProfile(profile), WithLimit(MaxListed))
			if !slices.Equal(cut.Recommended, planListedSlugs[:MaxListed]) {
				t.Errorf("WithLimit(6): Recommended %q; want %q", cut.Recommended, planListedSlugs[:MaxListed])
			}
		})
	}
	t.Run("partial", func(t *testing.T) {
		cat := list(t, sessionPartialDoc, WithProfile(ProfileCapable))
		want := []string{"gpt-6-astra", "gpt-6.1-nova", "gpt-6.2-sol", "gpt-6.2-sol-mini", "gpt-6.1-sol", "gpt-6.2-luna"}
		if len(cat.Recommended) < MaxListed || !slices.Equal(cat.Recommended[:MaxListed], want) {
			t.Errorf("Recommended %q; want the two covered first, then the uncovered in listing order: %q", cat.Recommended, want)
		}
	})
	t.Run("unfiltered", func(t *testing.T) {
		cat := list(t, sessionRankDoc, WithProfile(ProfileCapable))
		if !slices.Contains(cat.Recommended, "codex-sol-mini") {
			t.Errorf("Recommended %q; want codex-sol-mini kept", cat.Recommended)
		}
	})
}

// TestCachedLimits_Session_0100 (0100-MADR D6, SL25): the backend read
// LookupLimits keeps for a plan session is found by CachedLimits under the
// session's key, with the token refreshed in between.
func TestCachedLimits_Session_0100(t *testing.T) {
	s := newPagedServer(t, []byte(`{"models":[{"slug":"gpt-6.2-sol","visibility":"list","context_window":272000}]}`))
	opts := []llmprovider.Option{llmprovider.WithBaseURL(s.URL), testCache(t)}
	if _, err := LookupLimits(context.Background(), llmprovider.ProviderOpenAI, planSession("p1", "acct"), "gpt-6.2-sol",
		opts...); err != nil {
		t.Fatal(err)
	}
	l := CachedLimits(context.Background(), llmprovider.ProviderOpenAI, "gpt-6.2-sol",
		append(opts, llmprovider.WithTokenSource(planSession("p2", "acct")))...)
	if !l.Window.Known || l.Window.Tokens != 272000 {
		t.Errorf("CachedLimits window = %+v; want 272000, the backend read kept under the session's key", l.Window)
	}
}

// TestLookupModel_Session_0100 (0100-MADR D2, D6, SL23): LookupModel reads a
// plan session's own catalog, one plan request, with the document's facts;
// CachedModel finds the listing under the session's key the second time.
func TestLookupModel_Session_0100(t *testing.T) {
	meta, err := ParseMetadata(strings.NewReader(`{"openai":{"models":{"gpt-6.2-sol":{"name":"Sol"}}}}`))
	if err != nil {
		t.Fatal(err)
	}
	s := newPagedServer(t, planModels(t))
	info, err := LookupModel(context.Background(), llmprovider.ProviderOpenAI, planSession("p", "acct"), "gpt-6.2-sol",
		llmprovider.WithBaseURL(s.URL), testCache(t), WithMetadata(meta))
	sent := s.sent()
	if err != nil || info.Name != "Sol" || len(sent) != 1 || sent[0].URL.RawQuery != "" || sent[0].URL.Path != "/models" {
		t.Errorf("LookupModel = %+v, %v after %d requests; want Sol, no error, one plan request", info, err, len(sent))
	}
	// The listing it reads is the session's: a key's "data" reply is one
	// the session cannot use, and LookupModel says so.
	data := newPagedServer(t, []byte(`{"object":"list","data":[{"id":"gpt-6.2-sol"}]}`))
	if _, err := LookupModel(context.Background(), llmprovider.ProviderOpenAI, planSession("p", "acct"), "gpt-6.2-sol",
		llmprovider.WithBaseURL(data.URL), testCache(t), WithMetadata(meta)); !errors.Is(err, llmprovider.ErrIncomplete) {
		t.Errorf("LookupModel on a data reply: err = %v; want ErrIncomplete, the session's unreadable reply", err)
	}
	t.Run("cached", func(t *testing.T) {
		s := newPagedServer(t, planModels(t))
		c := new(Cache)
		opts := []llmprovider.Option{llmprovider.WithBaseURL(s.URL), WithCache(c)}
		CachedModel(context.Background(), llmprovider.ProviderOpenAI, planSession("p", "acct"), "gpt-6.2-sol", opts...)
		c.value()
		c.st.listingFetching.Wait()
		// The token has been refreshed; the account is the same.
		CachedModel(context.Background(), llmprovider.ProviderOpenAI, planSession("p2", "acct"), "gpt-6.2-sol", opts...)
		c.st.listingFetching.Wait()
		sent := s.sent()
		if len(sent) != 1 || sent[0].URL.RawQuery != "" {
			t.Errorf("%d listing requests; want 1 plan request, the second call served from the session's key", len(sent))
		}
	})
}
