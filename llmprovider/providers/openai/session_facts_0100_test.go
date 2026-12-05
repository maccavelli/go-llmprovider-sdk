package openai

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/maccavelli/go-llmprovider-sdk/llmprovider"
	"github.com/maccavelli/go-llmprovider-sdk/llmprovider/auth"
	"github.com/maccavelli/go-llmprovider-sdk/llmprovider/catalog"
)

// sessionFactsListing is a session listing whose one model takes text alone
// and the efforts low and high, in the shape of the plan capture (0100-MADR
// FS1).
const sessionFactsListing = `{"models":[{"slug":"gpt-6.2-sol","visibility":"list","context_window":272000,` +
	`"input_modalities":["text"],"supported_reasoning_levels":[{"effort":"low"},{"effort":"high"}]}]}`

// factsServer answers a GET with the listing and a POST with the event
// stream, and keeps each POST's body.
type factsServer struct {
	mu      sync.Mutex
	listing string
	stream  string
	bodies  []map[string]any
}

func (s *factsServer) client(t *testing.T) *http.Client {
	return &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		reply := s.listing
		if r.Method == http.MethodPost {
			raw, _ := io.ReadAll(r.Body)
			var body map[string]any
			if err := json.Unmarshal(raw, &body); err != nil {
				t.Errorf("decode request: %v", err)
			}
			s.mu.Lock()
			s.bodies = append(s.bodies, body)
			s.mu.Unlock()
			reply = s.stream
		}
		return &http.Response{StatusCode: http.StatusOK, Header: http.Header{},
			Body: io.NopCloser(strings.NewReader(reply)), Request: r}, nil
	})}
}

func (s *factsServer) posts() []map[string]any {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.bodies)
}

// listedSession is a provider on src for gpt-6.2-sol after a catalog.List of
// src's listing, in t's cache.
func listedSession(t *testing.T, src llmprovider.TokenSource) (llmprovider.Provider, *factsServer) {
	t.Helper()
	s := &factsServer{listing: sessionFactsListing, stream: fixture(t, "chatgpt-text.sse")}
	cat, err := catalog.List(context.Background(), llmprovider.ProviderOpenAI, src,
		llmprovider.WithHTTPClient(s.client(t)), testCache(t))
	if err != nil || !cat.Live {
		t.Fatalf("catalog.List = %+v, %v; want live", cat, err)
	}
	return sessionProvider(t, src, "gpt-6.2-sol", llmprovider.WithHTTPClient(s.client(t))), s
}

func degraded(resp *llmprovider.Response) bool {
	return slices.ContainsFunc(resp.Warnings, func(w llmprovider.Warning) bool {
		return w.Kind == llmprovider.WarningEffortDegraded
	})
}

func sentEffort(body map[string]any) any {
	reasoning, _ := body["reasoning"].(map[string]any)
	return reasoning["effort"]
}

// TestSessionRequest_Efforts_0100 (0100-MADR FS6): after a List, a ChatGPT
// or plan session's request for an effort its listing does not list is sent
// the nearest listed, lower first, and none the lowest listed, each with a
// WarningEffortDegraded, as an API key's is.
func TestSessionRequest_Efforts_0100(t *testing.T) {
	for name, src := range map[string]func() *auth.OAuthSession{"chatgpt": chatGPTSession, "plan": planSession} {
		t.Run(name, func(t *testing.T) {
			p, s := listedSession(t, src())
			for _, want := range []llmprovider.Effort{llmprovider.EffortMedium, llmprovider.EffortNone} {
				req := text("hi")
				req.Reasoning = &llmprovider.Reasoning{Effort: want}
				resp, err := p.Generate(context.Background(), req)
				if err != nil {
					t.Fatalf("%s: Generate: %v", want, err)
				}
				posts := s.posts()
				if got := sentEffort(posts[len(posts)-1]); got != "low" || !degraded(resp) {
					t.Errorf("%s: sent %v, warnings %v; want low, with a WarningEffortDegraded", want, got, resp.Warnings)
				}
			}
		})
	}
}

// TestSessionRequest_TextOnly_0100 (0100-MADR FS7): after a List, a ChatGPT
// session's image input to a model whose listing states text alone is
// refused before the network with ErrUnsupported.
func TestSessionRequest_TextOnly_0100(t *testing.T) {
	p, s := listedSession(t, chatGPTSession())
	req := text("what is this")
	req.Input = append(req.Input, llmprovider.ImageItem{MediaType: "image/png", Data: []byte("\x89PNG")})
	if _, err := p.Generate(context.Background(), req); !errors.Is(err, llmprovider.ErrUnsupported) {
		t.Errorf("Generate = %v; want ErrUnsupported, by the listing's facts", err)
	}
	if posts := s.posts(); len(posts) != 0 {
		t.Errorf("%d request(s) sent; want none", len(posts))
	}
}

// TestKeyRequest_Unchanged_0100 (0100-MADR FS8): an API key's request reads
// its facts as before, a caller layer's here, and a plan session's listing
// for the same model, at the same base and under a token equal to the key,
// never reaches it.
func TestKeyRequest_Unchanged_0100(t *testing.T) {
	plan := planSession()
	listedSession(t, plan)

	var body map[string]any
	keyClient := &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		raw, _ := io.ReadAll(r.Body)
		body = map[string]any{}
		_ = json.Unmarshal(raw, &body)
		return httpResponse(r, http.StatusOK, okResponse), nil
	})}
	// The platform's base, the plan listing's, so only the session part of
	// the key keeps them apart.
	bare := build(t, llmprovider.WithAPIKey(plan.Access), llmprovider.WithHTTPClient(keyClient),
		llmprovider.WithModel("gpt-6.2-sol"))
	req := text("hi")
	req.Reasoning = &llmprovider.Reasoning{Effort: llmprovider.EffortMedium}
	resp, err := bare.Generate(context.Background(), req)
	if err != nil || sentEffort(body) != "medium" || degraded(resp) {
		t.Errorf("a key with no facts: sent %v, warnings %v, %v; want medium as asked, unwarned", sentEffort(body), resp, err)
	}

	layer := catalog.ModelInfo{Reasoning: catalog.ModelReasoning{Supported: true,
		Efforts: []llmprovider.Effort{llmprovider.EffortLow, llmprovider.EffortHigh}}}.
		Known(catalog.FieldReasoning, catalog.FieldReasoningEfforts)
	layered := build(t, llmprovider.WithAPIKey("sk-test"), llmprovider.WithHTTPClient(keyClient),
		llmprovider.WithModel("gpt-6.2-sol"), catalog.WithModelLayer(effortLayer{layer}))
	resp, err = layered.Generate(context.Background(), req)
	if err != nil || sentEffort(body) != "low" || !degraded(resp) {
		t.Errorf("a key with a caller layer: sent %v, %v; want low, with a WarningEffortDegraded", sentEffort(body), err)
	}
}

// effortLayer is a caller layer that states one model's facts.
type effortLayer struct{ info catalog.ModelInfo }

func (effortLayer) Name() string { return "test" }

func (l effortLayer) Model(_ llmprovider.ProviderID, id string) (catalog.ModelInfo, bool) {
	info := l.info
	info.ID = id
	return info, true
}
