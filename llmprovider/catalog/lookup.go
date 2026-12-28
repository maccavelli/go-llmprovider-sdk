package catalog

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/maccavelli/go-llmprovider-sdk/llmprovider"
	"github.com/maccavelli/go-llmprovider-sdk/llmprovider/internal/nilsource"
)

// Layer is a source of model metadata a caller adds, such as a models.json of
// its own, or a document it persisted (0033-MADR D2, as amended). Model
// returns what the layer says of one model, with the fields it knows marked
// by ModelInfo.Known, and whether it knows the model at all. Model must not
// block or reach the network. Metadata is a Layer. Implementations must be
// safe for concurrent use: every request of a provider given WithModelLayer
// asks the layer, so concurrent requests call Model at once.
type Layer interface {
	// Name is the layer's source name, as SourceOf reports it.
	Name() string
	// Model returns what the layer says of the model id of provider.
	Model(provider llmprovider.ProviderID, id string) (ModelInfo, bool)
}

// WithModelLayer adds l to LookupModel's and CachedModel's layers. A layer
// added later ranks above one added earlier, and every caller layer ranks
// above the provider's listing and models.dev. It is a shared option, as
// WithCache is: the built-in providers and chatcompat read it, and a
// provider outside this module ignores it (R17, R18; 0061-MADR, amendment
// "E2 and E4's menu, made exact before Phase 4c", X8).
func WithModelLayer(l Layer) llmprovider.Option {
	return llmprovider.SharedOption("catalog.WithModelLayer", modelLayerOption{l})
}

// listingLayers are the providers whose listing is a layer: those amended D2
// gives fields.
var listingLayers = map[llmprovider.ProviderID]bool{
	llmprovider.ProviderHuggingFace: true, // its release dates (0041-PLAN Phase 2)
	llmprovider.ProviderClaude:      true, llmprovider.ProviderGemini: true, llmprovider.ProviderGrok: true,
	llmprovider.ProviderKilo: true, llmprovider.ProviderTogether: true, llmprovider.ProviderOpenAI: true,
	llmprovider.ProviderOllama: true,
}

// lookupConfig checks provider, matched without case, and resolves opts for
// it: a built-in, or a chatcompat provider whose options name it with
// chatcompat.WithID (0061-MADR, amendment "chatcompat, provider-agnostic",
// E1). Any other id is ErrInvalidProvider, whatever its options.
func lookupConfig(provider llmprovider.ProviderID, opts []llmprovider.Option) (llmprovider.ProviderID, config, error) {
	id := llmprovider.ProviderID(strings.ToLower(string(provider)))
	unknown := fmt.Errorf("model metadata: %w: %q", llmprovider.ErrInvalidProvider, provider)
	if slices.Contains(builtinIDs, id) {
		cfg, err := configFor(id, opts)
		return id, cfg, err
	}
	cfg, err := configFor(id, opts)
	if err != nil || !cfg.compat {
		return "", config{}, unknown
	}
	return id, cfg, nil
}

// hasListingLayer reports whether id's listing is one of its layers: a
// built-in's that amended D2 gives fields, or a chatcompat provider's.
func hasListingLayer(id llmprovider.ProviderID, cfg config) bool {
	return listingLayers[id] || cfg.compat
}

// LookupModel returns what is known of model, merged field by field from its
// layers: the caller's (WithModelLayer), the provider's listing when src is
// not nil, and the models.dev document WithMetadata hands in, when one is
// (0033-MADR D2, D3; 0093-MADR D2, D5). It fetches the listing it needs,
// bounded as a listing is (R40), at 10 s or by WithListingContext's function
// (0105-MADR D1), and never a document.
// provider is a built-in's id, or a chatcompat provider's that opts name with
// chatcompat.WithID, whose listing is its one layer besides the caller's
// (0061-MADR, amendment "chatcompat, provider-agnostic", E1); any other is
// ErrInvalidProvider. CachedModel and CachedFacts take the same ids.
//
// A model no layer knows is not an error: its fields are all unset, as Has
// reports. A source that fails is reported in the error, beside what the
// other layers set, which the caller may use either way. A typed-nil src,
// such as a nil *llmprovider.CommandToken held in a non-nil TokenSource,
// gives no listing layer, as a nil one does, and is reported so, matching
// llmprovider.ErrInvalidRequest (0050-MADR D4).
// Before it asks src for its token, it gives a session WithClientInfo's name, as List does (0079-MADR D4).
func LookupModel(ctx context.Context, provider llmprovider.ProviderID, src llmprovider.TokenSource, model string,
	opts ...llmprovider.Option) (ModelInfo, error) {
	id, cfg, err := lookupConfig(provider, opts)
	if err != nil {
		return ModelInfo{}, err
	}
	if err := cfg.store.refuseClosed(); err != nil {
		return ModelInfo{}, err
	}
	ctx, cancel, err := cfg.listingContext(ctx)
	if err != nil {
		return ModelInfo{}, err
	}
	defer cancel()
	var errs []error
	var dev, lst ModelInfo
	var devOK, lstOK bool
	if m, ok := cfg.document(); ok {
		dev, devOK = m.modelFor(cfg, id, model)
	}
	if nilsource.Is(src) {
		errs = append(errs, fmt.Errorf("model metadata: listing %s: %w: a nil %T is not a TokenSource", id,
			llmprovider.ErrInvalidRequest, src))
	} else if src != nil && hasListingLayer(id, cfg) {
		lst, lstOK, err = listingModel(ctx, id, src, model, cfg)
		if err != nil {
			errs = append(errs, fmt.Errorf("model metadata: listing %s: %w", id, err))
		}
	}
	return mergeLayers(id, model, cfg.layers, dev, devOK, lst, lstOK), errors.Join(errs...)
}

// CachedModel is LookupModel without the wait: what the caches, the
// caller's layers and its document hold now, and whether anything is known
// of model. It starts any listing fetch that is missing or stale, so a later
// call finds it. It asks src
// for its token as the source gives it.
// Before it asks src for its token, it gives a session WithClientInfo's name, as List does (0079-MADR D4).
// A typed-nil src, such as a nil
// *llmprovider.CommandToken held in a non-nil TokenSource, is no source: no
// listing is read, and no fetch started (0050-MADR D4).
func CachedModel(ctx context.Context, provider llmprovider.ProviderID, src llmprovider.TokenSource, model string,
	opts ...llmprovider.Option) (ModelInfo, bool) {
	id, cfg, err := lookupConfig(provider, opts)
	if err != nil {
		return ModelInfo{}, false
	}
	var dev, lst ModelInfo
	var devOK, lstOK bool
	if m, ok := cfg.document(); ok {
		dev, devOK = m.modelFor(cfg, id, model)
	}
	if src != nil && !nilsource.Is(src) && hasListingLayer(id, cfg) {
		nameSession(src, cfg)
		if token, err := src.Token(ctx); err == nil {
			// A session's listing, and its facts, are keyed as List keys
			// them (0100-MADR D6, FS5).
			cfg = withSession(cfg, id, src)
			key := listingKeyFor(id, cfg, token)
			models, fresh := cfg.store.cachedListing(key)
			lst, lstOK = models[model]
			if !fresh || (id == llmprovider.ProviderOllama && !lstOK) {
				cfg.store.startListingFetch(ctx, id, src, model, cfg, key)
			}
		}
	}
	info := mergeLayers(id, model, cfg.layers, dev, devOK, lst, lstOK)
	return info, info.known != 0
}

// CachedFacts is CachedModel without the listing fetch: what a request may
// read of model at request time (0041-MADR D1). It merges, field by field,
// the caller's layers, a listing a List or ListModels call already read for
// the provider, base URL and credential opts give, where no base URL is the
// provider's default (0041-MADR A8), and the models.dev document opts hand
// in with WithMetadata, and reports whether anything is known of model. It
// starts no fetch: catalog.List, ListModels and LookupModel warm the listing
// it reads (0041-MADR A3). It asks the
// credential opts give for its token, to find the listing: a provider passes
// its request's own token, as WithAPIKey(token.Value) after its options, so
// that its token source is not asked a second time. The openai provider
// passes a ChatGPT or plan session's request with the session and that token
// instead, through an internal option, and the session's listing is read
// under the session's key without asking the source (0100-MADR FS6).
// Before it asks the credential opts give for its token, it gives a session WithClientInfo's name, as List does (0079-MADR D4).
func CachedFacts(ctx context.Context, provider llmprovider.ProviderID, model string, opts ...llmprovider.Option) (ModelInfo,
	bool) {
	id, cfg, err := lookupConfig(provider, opts)
	if err != nil {
		return ModelInfo{}, false
	}
	var dev, lst ModelInfo
	var devOK, lstOK bool
	if m, ok := cfg.document(); ok {
		dev, devOK = m.modelFor(cfg, id, model)
	}
	switch rs := cfg.requestSession; {
	case rs != nil && hasListingLayer(id, cfg):
		// A session's request: its listing, by the request's token (0100-MADR
		// FS6).
		models, _ := cfg.store.cachedListing(listingKeyFor(id, withSession(cfg, id, rs.Src), rs.Token))
		lst, lstOK = models[model]
	case cfg.tokens != nil && hasListingLayer(id, cfg):
		nameSession(cfg.tokens, cfg)
		if token, err := cfg.tokens.Token(ctx); err == nil {
			models, _ := cfg.store.cachedListing(listingKeyFor(id, withSession(cfg, id, cfg.tokens), token))
			lst, lstOK = models[model]
		}
	}
	info := mergeLayers(id, model, cfg.layers, dev, devOK, lst, lstOK)
	return info, info.known != 0
}

// listingModel reads one model's metadata from its provider's listing, from
// the cache while it is fresh.
func listingModel(ctx context.Context, id llmprovider.ProviderID, src llmprovider.TokenSource, model string,
	cfg config) (ModelInfo, bool, error) {
	nameSession(src, cfg)
	token, err := src.Token(ctx)
	if err != nil {
		return ModelInfo{}, false, fmt.Errorf("acquire token: %w", err)
	}
	if models, fresh := cfg.store.cachedListing(listingKeyFor(id, cfg, token)); fresh {
		if info, ok := models[model]; ok || id != llmprovider.ProviderOllama {
			return info, ok, nil
		}
	}
	return fetchListingModel(ctx, id, src, model, cfg)
}

// mergeLayers merges, field by field, models.dev, then the listing, then each
// caller layer in order: a field a later layer sets replaces the earlier
// one's (0033-MADR D2).
func mergeLayers(id llmprovider.ProviderID, model string, layers []Layer, dev ModelInfo, devOK bool,
	lst ModelInfo, lstOK bool) ModelInfo {
	info := ModelInfo{ID: model}
	if devOK {
		overlay(&info, dev, "")
	}
	if lstOK {
		overlay(&info, lst, "")
	}
	for _, l := range layers {
		if v, ok := l.Model(id, model); ok {
			overlay(&info, v, l.Name())
		}
	}
	return info
}

// overlay copies each field src has onto dst, with its source: src's own, or
// name when name is set. Slices are copied, so dst shares nothing with src.
func overlay(dst *ModelInfo, src ModelInfo, name string) {
	for f := range fieldCount {
		if !src.Has(f) {
			continue
		}
		copyField(dst, src, f)
		dst.known |= 1 << f
		dst.sources[f] = src.sources[f]
		if name != "" {
			dst.sources[f] = name
		}
	}
}

// copyField copies field f's value from src to dst.
func copyField(dst *ModelInfo, src ModelInfo, f Field) {
	switch f {
	case FieldName:
		dst.Name = src.Name
	case FieldFamily:
		dst.Family = src.Family
	case FieldContextWindow:
		dst.ContextWindow = src.ContextWindow
	case FieldMaxInputTokens:
		dst.MaxInputTokens = src.MaxInputTokens
	case FieldMaxOutputTokens:
		dst.MaxOutputTokens = src.MaxOutputTokens
	case FieldInput:
		dst.Input = slices.Clone(src.Input)
	case FieldOutput:
		dst.Output = slices.Clone(src.Output)
	case FieldTools:
		dst.Tools = src.Tools
	case FieldTemperature:
		dst.Temperature = src.Temperature
	case FieldStructuredOutput:
		dst.StructuredOutput = src.StructuredOutput
	case FieldReasoning:
		dst.Reasoning.Supported = src.Reasoning.Supported
	case FieldReasoningToggle:
		dst.Reasoning.Toggle = src.Reasoning.Toggle
	case FieldReasoningEfforts:
		dst.Reasoning.Efforts = slices.Clone(src.Reasoning.Efforts)
	case FieldReasoningBudget:
		dst.Reasoning.BudgetMin, dst.Reasoning.BudgetMax = src.Reasoning.BudgetMin, src.Reasoning.BudgetMax
	case FieldCostInput, FieldCostOutput, FieldCostCacheRead, FieldCostCacheWrite, FieldCostReasoning:
		setRate(&dst.Cost.ModelRates, f, rate(src.Cost.ModelRates, f))
	case FieldCostTiers:
		dst.Cost.Tiers = slices.Clone(src.Cost.Tiers)
	case FieldReleased:
		dst.Released = src.Released
	case FieldStatus:
		dst.Status = src.Status
	case FieldRetires:
		dst.Retires = src.Retires
	case FieldReasoningReplay:
		dst.Reasoning.ReplayField = src.Reasoning.ReplayField
	case FieldCanonicalID:
		dst.CanonicalID = src.CanonicalID
	}
}

// rate is the rate f names.
func rate(r ModelRates, f Field) float64 {
	switch f {
	case FieldCostInput:
		return r.Input
	case FieldCostOutput:
		return r.Output
	case FieldCostCacheRead:
		return r.CacheRead
	case FieldCostCacheWrite:
		return r.CacheWrite
	default:
		return r.Reasoning
	}
}
