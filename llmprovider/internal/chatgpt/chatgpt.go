// Package chatgpt is what a ChatGPT session's requests share between
// providers/openai and catalog's ListRaw (0041-MADR D9): the session check,
// the headers Codex sends, and the listing request. Moved from
// providers/openai in 0041-PLAN Phase 8, unchanged. A ChatGPT plan session's
// check and listing request are here too (0043-MADR D5), and both listings'
// parsing (0100-MADR D2).
package chatgpt

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strings"

	"github.com/maccavelli/go-llmprovider-sdk/llmprovider"
	"github.com/maccavelli/go-llmprovider-sdk/llmprovider/auth"
	"github.com/maccavelli/go-llmprovider-sdk/llmprovider/internal/transport"
)

// BaseURL is the ChatGPT subscription endpoint, the Codex backend.
const BaseURL = "https://chatgpt.com/backend-api/codex"

// ChatGPT session headers, as Codex sends them.
const (
	// HeaderAccount carries a ChatGPT session's account id.
	HeaderAccount = "ChatGPT-Account-Id"
	// HeaderOriginator names the client to the ChatGPT backend.
	HeaderOriginator = "originator"
	// OriginatorValue is this module's originator (0002-MADR §5).
	OriginatorValue = "go-llmprovider-sdk"
	// HeaderFedRAMP marks a FedRAMP account's requests, as Codex's bearer auth
	// does (model-provider/src/bearer_auth_provider.rs:43-45).
	HeaderFedRAMP = "X-OpenAI-Fedramp"
)

// accountSource is a session that knows its ChatGPT account:
// *auth.OAuthSession and *auth.VendorCLISession.
type accountSource interface {
	Account() (id string, fedRAMP bool)
}

// IsSession reports whether src is a ChatGPT login: an OpenAI OAuth session,
// or the Codex CLI's.
func IsSession(src llmprovider.TokenSource) bool {
	if vendor, ok := src.(*auth.VendorCLISession); ok {
		return vendor.Provider == llmprovider.ProviderOpenAI
	}
	session, ok := src.(*auth.OAuthSession)
	return ok && session.ChatGPT()
}

// IsPlanSession reports whether src is a Sign in with ChatGPT plan session
// (auth.OAuthSession.PlanUsage): its requests go to the platform's Responses
// API, never to this backend (0043-MADR D1, D5).
func IsPlanSession(src llmprovider.TokenSource) bool {
	session, ok := src.(*auth.OAuthSession)
	return ok && session.PlanUsage()
}

// RequestSession is a request's session and the token the request was sent
// with. The openai provider hands it to catalog.CachedFacts, which reads the
// session's listing under its key with that token, never asking the source
// again (0100-MADR FS6; 0041-MADR D1).
type RequestSession struct {
	Src   llmprovider.TokenSource
	Token llmprovider.Token
}

// WithRequestSession is RequestSession as an option catalog reads.
func WithRequestSession(src llmprovider.TokenSource, token llmprovider.Token) llmprovider.Option {
	return llmprovider.SharedOption("chatgpt.WithRequestSession", RequestSession{Src: src, Token: token})
}

// PlanModelsRequest is a plan session's listing request: GET baseURL/models
// with the user agent and the bearer token, and none of this backend's
// headers or its client_version (0043-MADR D5, M6).
func PlanModelsRequest(ctx context.Context, baseURL, userAgent string, token llmprovider.Token) (*http.Request, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, strings.TrimRight(baseURL, "/")+"/models", http.NoBody)
	if err != nil {
		return nil, fmt.Errorf("model listing: create plan models request: %w", err)
	}
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Accept", "application/json")
	token.Apply(req, "Authorization", "Bearer")
	return req, nil
}

// SetHeaders sets the originator, and the account id and FedRAMP flag of src
// when it knows them. The originator is this module's: SetHeadersAs names
// another (0079-MADR D1).
func SetHeaders(req *http.Request, src llmprovider.TokenSource) {
	SetHeadersAs(req, src, OriginatorValue)
}

// SetHeadersAs is SetHeaders with the originator name: the application
// WithClientInfo named. An empty name sends OriginatorValue (0079-MADR D1).
func SetHeadersAs(req *http.Request, src llmprovider.TokenSource, name string) {
	req.Header.Set(HeaderOriginator, cmp.Or(name, OriginatorValue))
	account, ok := src.(accountSource)
	if !ok {
		return
	}
	id, fedRAMP := account.Account()
	if id != "" {
		req.Header.Set(HeaderAccount, id)
	}
	if fedRAMP {
		req.Header.Set(HeaderFedRAMP, "true")
	}
}

// ModelsClientVersion is the client_version a build with no release version
// sends. The ChatGPT backend's /models endpoint requires the parameter; 0.0.0
// is accepted but hides models whose minimal_client_version is higher
// (gpt-6-sol and gpt-6-luna on 2026-09-27).
const ModelsClientVersion = "0.0.0"

// versionRE reads X.Y.Z from a module version: the only form the backend
// accepts ("v1.5.0", "1.5" and "(devel)" answer 400, as does anything over 32
// characters; measured 2026-09-27). A pseudo-version names the release it
// precedes.
var versionRE = regexp.MustCompile(`^v?(\d{1,9}\.\d{1,9}\.\d{1,9})(?:[-+].*)?$`)

// ClientVersion is the client_version for this module at version v: its own
// release, never a Codex version string (MADR 0012 §4.3), else
// ModelsClientVersion.
func ClientVersion(v string) string {
	if m := versionRE.FindStringSubmatch(v); m != nil {
		return m[1]
	}
	return ModelsClientVersion
}

// ModelsRequest is a ChatGPT session's listing request: GET
// baseURL/models?client_version=…, with the user agent, the bearer token and
// the session's headers.
func ModelsRequest(ctx context.Context, baseURL, userAgent string, token llmprovider.Token,
	src llmprovider.TokenSource) (*http.Request, error) {
	return ModelsRequestAs(ctx, baseURL, userAgent, OriginatorValue, token, src)
}

// ModelsRequestAs is ModelsRequest with the originator name; an empty name
// sends OriginatorValue (0079-MADR D1).
func ModelsRequestAs(ctx context.Context, baseURL, userAgent, originator string, token llmprovider.Token,
	src llmprovider.TokenSource) (*http.Request, error) {
	endpoint, err := url.Parse(strings.TrimRight(baseURL, "/") + "/models")
	if err != nil {
		return nil, fmt.Errorf("model listing: parse chatgpt models URL: %w", err)
	}
	query := endpoint.Query()
	sdk, _ := transport.BuildVersions()
	query.Set("client_version", ClientVersion(sdk))
	endpoint.RawQuery = query.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint.String(), http.NoBody)
	if err != nil {
		return nil, fmt.Errorf("model listing: create chatgpt models request: %w", err)
	}
	req.Header.Set("User-Agent", userAgent)
	token.Apply(req, "Authorization", "Bearer")
	SetHeadersAs(req, src, originator)
	return req, nil
}

// CatalogModel is one entry of a session's listing: the "models" array of
// the Codex backend's GET /models, or of the platform's for a plan session.
type CatalogModel struct {
	Slug       string `json:"slug"`
	Visibility string `json:"visibility"`
	Priority   int    `json:"priority"`
	Supported  *bool  `json:"supported_in_api"`
	// The facts catalog's List emits for the entry, kept raw so that a value
	// of an unexpected shape stays unknown and never fails the listing
	// (0100-MADR FS1, FS2).
	DisplayName      json.RawMessage `json:"display_name"`
	ContextWindow    json.RawMessage `json:"context_window"`
	MaxContextWindow json.RawMessage `json:"max_context_window"`
	InputModalities  json.RawMessage `json:"input_modalities"`
	ReasoningLevels  json.RawMessage `json:"supported_reasoning_levels"`
}

// ErrPlanListedNone and ErrCodexListedNone are a listing whose "models" array
// keeps no entry: PlanSlugs' and CodexSlugs' errors, with the texts the
// openai provider's listing has always given, named so that a caller can
// tell a valid listing of nothing from an unreadable reply (0100-MADR D2,
// D3).
var (
	ErrPlanListedNone  = fmt.Errorf("%w: model listing: the plan catalog listed no models", llmprovider.ErrIncomplete)
	ErrCodexListedNone = fmt.Errorf("%w: model listing: chatgpt catalog listed no models", llmprovider.ErrIncomplete)
)

// PlanSlugs is a plan session's catalog: the entries with visibility "list",
// in the listing's order, once each (0043-MADR D5, M6). nil models, a reply
// with no "models" array, is an error: the platform's "data" array is a
// key's listing, not the account's. A listing that keeps none is
// ErrPlanListedNone.
func PlanSlugs(models []CatalogModel) ([]string, error) {
	if models == nil {
		return nil, fmt.Errorf(`%w: model listing: the plan catalog has no "models" array`, llmprovider.ErrIncomplete)
	}
	var out []string
	for _, model := range models {
		slug := strings.TrimSpace(model.Slug)
		if slug != "" && strings.EqualFold(strings.TrimSpace(model.Visibility), "list") && !slices.Contains(out, slug) {
			out = append(out, slug)
		}
	}
	if len(out) == 0 {
		return nil, ErrPlanListedNone
	}
	return out, nil
}

// CodexSlugs is a ChatGPT session's Codex catalog: the listed entries, by
// priority then listing order, once each (MADR 0008 D11). A listing that
// keeps none is ErrCodexListedNone.
func CodexSlugs(models []CatalogModel) ([]string, error) {
	type ranked struct {
		slug     string
		priority int
		order    int
	}
	var listed []ranked
	for i, model := range models {
		if codexListed(model) {
			listed = append(listed, ranked{slug: strings.TrimSpace(model.Slug), priority: model.Priority, order: i})
		}
	}
	slices.SortStableFunc(listed, func(a, b ranked) int {
		if a.priority != b.priority {
			return a.priority - b.priority
		}
		return a.order - b.order
	})
	out := make([]string, 0, len(listed))
	seen := make(map[string]struct{}, len(listed))
	for _, model := range listed {
		if _, duplicate := seen[model.slug]; duplicate {
			continue
		}
		seen[model.slug] = struct{}{}
		out = append(out, model.slug)
	}
	if len(out) == 0 {
		return nil, ErrCodexListedNone
	}
	return out, nil
}

// codexListed keeps a model with a slug, usable in the API, that the catalog
// lists.
func codexListed(model CatalogModel) bool {
	if strings.TrimSpace(model.Slug) == "" {
		return false
	}
	if model.Supported != nil && !*model.Supported {
		return false
	}
	switch strings.ToLower(strings.TrimSpace(model.Visibility)) {
	case "", "list":
		return true
	default:
		return false
	}
}
