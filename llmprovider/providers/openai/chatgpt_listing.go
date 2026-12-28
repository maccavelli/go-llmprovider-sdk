package openai

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/maccavelli/go-llmprovider-sdk/llmprovider"
	"github.com/maccavelli/go-llmprovider-sdk/llmprovider/internal/chatgpt"
	"github.com/maccavelli/go-llmprovider-sdk/llmprovider/internal/transport"
)

// errNilListingContext refuses a session listing whose
// catalog.WithListingContext function returned a nil context, as catalog
// refuses its own (0105-MADR D1, LB14).
var errNilListingContext = fmt.Errorf("%w: catalog.WithListingContext: the function returned a nil context",
	llmprovider.ErrInvalidRequest)

// listingContext is the bound of one session listing request: the context
// catalog.WithListingContext's function makes from parent, else the 10 s
// default every listing has (MADR 0013 A5), and the function that ends it,
// never nil. A nil context is errNilListingContext, after a CancelFunc
// returned with it is called; a nil CancelFunc is skipped (0105-MADR D1, D2,
// LB10, LB26). The bound is per request: wire.Reauth's token reads run under
// the caller's context, outside it.
func (p *provider) listingContext(parent context.Context) (context.Context, context.CancelFunc, error) {
	fn := p.listingBound
	if fn == nil {
		fn = transport.DefaultListingContext
	}
	ctx, cancel := fn(parent)
	if cancel == nil {
		cancel = func() {}
	}
	if ctx == nil {
		cancel()
		return nil, func() {}, errNilListingContext
	}
	return ctx, cancel, nil
}

// chatgptModelsClientVersion is the client_version a build with no release
// version sends (internal/chatgpt.ModelsClientVersion).
const chatgptModelsClientVersion = chatgpt.ModelsClientVersion

// listChatGPT returns the live Codex catalog for a ChatGPT session, by
// priority. A failure is an error: no static OpenAI catalog stands in, because
// those models may not be available to the account (MADR 0008 D11). The
// parsing is internal/chatgpt's (0100-MADR D2).
func (p *provider) listChatGPT(ctx context.Context, token llmprovider.Token) ([]string, error) {
	ctx, cancel, err := p.listingContext(ctx)
	if err != nil {
		return nil, err
	}
	defer cancel()
	// The request is the one catalog's ListRaw sends (0041-MADR D9).
	req, err := chatgpt.ModelsRequestAs(ctx, p.baseURL, p.userAgent, p.originator, token, p.src)
	if err != nil {
		return nil, err
	}
	models, err := p.fetchCatalog(req, "chatgpt")
	if err != nil {
		return nil, err
	}
	return chatgpt.CodexSlugs(models)
}

// listPlan returns a plan session's catalog: the "models" array of the
// platform's GET /models, the entries with visibility "list", in the
// listing's order, once each (0043-MADR D5, M6). A failure is an error, as
// listChatGPT's is. The parsing is internal/chatgpt's (0100-MADR D2).
func (p *provider) listPlan(ctx context.Context, token llmprovider.Token) ([]string, error) {
	ctx, cancel, err := p.listingContext(ctx)
	if err != nil {
		return nil, err
	}
	defer cancel()
	// The request is the one catalog's ListRaw sends (0041-MADR D9).
	req, err := chatgpt.PlanModelsRequest(ctx, p.baseURL, p.userAgent, token)
	if err != nil {
		return nil, err
	}
	models, err := p.fetchCatalog(req, "plan")
	if err != nil {
		return nil, err
	}
	return chatgpt.PlanSlugs(models)
}

// fetchCatalog sends req and reads its "models" array, nil when the reply
// has none; what names the catalog in errors.
func (p *provider) fetchCatalog(req *http.Request, what string) ([]chatgpt.CatalogModel, error) {
	resp, err := p.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("model listing: %s models: %w", what,
			transport.WrapOffline(req.Context(), err, llmprovider.ErrOffline))
	}
	defer func() {
		if err := resp.Body.Close(); err != nil {
			p.logger.Debug("llmprovider: openai: close listing body", "error", err)
		}
	}()
	// Classified like any answer, so a 401 can renew the token (0020-MADR F38).
	if err := llmprovider.ClassifyHTTPError(string(llmprovider.ProviderOpenAI), resp); err != nil {
		return nil, fmt.Errorf("model listing: %w", err)
	}

	// The catalog's listing cap, and a kind for a reply that cannot be used
	// (0021-MADR C3; 0026-MADR F34).
	raw, err := io.ReadAll(io.LimitReader(resp.Body, chatGPTListingLimit+1))
	if err != nil {
		return nil, fmt.Errorf("%w: model listing: read %s catalog: %w", llmprovider.ErrIncomplete, what, err)
	}
	if len(raw) > chatGPTListingLimit {
		return nil, fmt.Errorf("%w: model listing: the %s catalog is larger than %d MiB", llmprovider.ErrIncomplete,
			what, chatGPTListingLimit>>20)
	}
	var payload struct {
		Models []chatgpt.CatalogModel `json:"models"`
	}
	if err := json.Unmarshal(raw, &payload); err != nil {
		return nil, fmt.Errorf("%w: model listing: decode %s catalog: %w", llmprovider.ErrIncomplete, what, err)
	}
	return payload.Models, nil
}

// chatGPTListingLimit bounds the ChatGPT listing, as catalog bounds one
// listing page (0021-MADR C3).
const chatGPTListingLimit = 8 << 20
