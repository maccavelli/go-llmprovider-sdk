package catalog

import (
	"context"
	"os"
	"slices"
	"testing"
	"time"

	"github.com/maccavelli/go-llmprovider-sdk/llmprovider"
	"github.com/maccavelli/go-llmprovider-sdk/llmprovider/internal/chatgpt"
)

// planFacts is the synthetic plan listing with facts
// (testdata/session-listing-0100/plan-facts.json), in the shape the owner's
// plan capture shows (0100-MADR amendment 11): a full entry, one with only
// max_context_window and an empty name, a bare one, a hidden one, and one
// whose fact fields hold values of other shapes.
func planFacts(t *testing.T) []byte {
	t.Helper()
	b, err := os.ReadFile("testdata/session-listing-0100/plan-facts.json")
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// menuInfo is the facts cat's menu holds for id, or a test failure.
func menuInfo(t *testing.T, cat Catalog, id string) ModelInfo {
	t.Helper()
	for _, e := range cat.Menu {
		if e.ID == id {
			return e.Info
		}
	}
	t.Fatalf("%s is not in the menu %v", id, cat.Usable)
	return ModelInfo{}
}

// unstated fails t when info states any fact no session listing carries
// (0100-MADR FS3).
func unstated(t *testing.T, id string, info ModelInfo) {
	t.Helper()
	for _, f := range []Field{FieldMaxOutputTokens, FieldMaxInputTokens, FieldTools, FieldReleased, FieldCostInput, FieldCostOutput} {
		if info.Has(f) {
			t.Errorf("%s states field %v, which no session listing carries", id, f)
		}
	}
}

// TestList_SessionFacts_0100 (0100-MADR FS1 to FS3): a plan session's listing
// states each entry's name, window, input and the efforts the SDK defines;
// an absent field, or one of another shape, stays unknown; nothing the
// listing does not carry is stated.
func TestList_SessionFacts_0100(t *testing.T) {
	s := newPagedServer(t, planFacts(t))
	cat, err := List(context.Background(), llmprovider.ProviderOpenAI, planSession("p", "acct"),
		llmprovider.WithBaseURL(s.URL), testCache(t))
	if err != nil || !cat.Live {
		t.Fatalf("List = %+v, %v; want live", cat, err)
	}
	full := menuInfo(t, cat, "gpt-6.2-sol")
	if full.Name != "GPT-6.2-Sol" || full.ContextWindow != 272000 || !full.Has(FieldContextWindow) ||
		!slices.Equal(full.Input, []Modality{ModalityText, ModalityImage}) || !full.Has(FieldInput) ||
		!full.Reasoning.Supported || !slices.Equal(full.Reasoning.Efforts, []llmprovider.Effort{llmprovider.EffortLow, llmprovider.EffortHigh}) {
		t.Errorf("gpt-6.2-sol: %+v; want its name, its window 272000, text and image, and efforts low and high (ultra skipped)", full)
	}
	unstated(t, "gpt-6.2-sol", full)

	maxOnly := menuInfo(t, cat, "gpt-6.2-max-only")
	if maxOnly.ContextWindow != 400000 || maxOnly.Has(FieldName) || maxOnly.Has(FieldInput) || maxOnly.Has(FieldReasoningEfforts) {
		t.Errorf("gpt-6.2-max-only: %+v; want the window from max_context_window and nothing else", maxOnly)
	}
	if null := menuInfo(t, cat, "gpt-6.2-null"); null.ContextWindow != 300000 || !null.Has(FieldContextWindow) {
		t.Errorf("gpt-6.2-null: %+v; want the window from max_context_window, context_window being null", null)
	}
	dup := menuInfo(t, cat, "gpt-6.2-dup")
	if dup.Has(FieldContextWindow) || !slices.Equal(dup.Reasoning.Efforts, []llmprovider.Effort{llmprovider.EffortLow}) {
		t.Errorf("gpt-6.2-dup: %+v; want no window (context_window 0 is present, so max_context_window is not read) and efforts low once", dup)
	}
	for _, id := range []string{"gpt-6.2-bare", "gpt-6.2-odd"} {
		info := menuInfo(t, cat, id)
		if info.Has(FieldName) || info.Has(FieldContextWindow) || info.Has(FieldInput) || info.Has(FieldReasoning) ||
			info.Has(FieldReasoningEfforts) {
			t.Errorf("%s: %+v; want no fact, the field absent or of another shape", id, info)
		}
		unstated(t, id, info)
	}
}

// TestList_CodexSessionFacts_0100 (0100-MADR FS1): a ChatGPT session's Codex
// listing, the recorded one, states the same facts.
func TestList_CodexSessionFacts_0100(t *testing.T) {
	raw, err := os.ReadFile("testdata/rawlistings-2026-10-15/chatgpt.json")
	if err != nil {
		t.Fatal(err)
	}
	s := newPagedServer(t, raw)
	cat, err := List(context.Background(), llmprovider.ProviderOpenAI, codexSession("a", "acct"),
		llmprovider.WithBaseURL(s.URL), testCache(t))
	if err != nil || !cat.Live {
		t.Fatalf("List = %+v, %v; want live", cat, err)
	}
	info := menuInfo(t, cat, "gpt-6-astra")
	want := []llmprovider.Effort{llmprovider.EffortLow, llmprovider.EffortMedium, llmprovider.EffortHigh, llmprovider.EffortXHigh, llmprovider.EffortMax}
	if info.Name != "GPT-6-Astra" || info.ContextWindow != 272000 || !slices.Equal(info.Input, []Modality{ModalityText, ModalityImage}) ||
		!slices.Equal(info.Reasoning.Efforts, want) {
		t.Errorf("gpt-6-astra: %+v; want its name, 272000, text and image, and low to max (ultra skipped)", info)
	}
	unstated(t, "gpt-6-astra", info)
}

// TestCachedFacts_Session_0100 (0100-MADR FS4, FS5, SL23): after a List, the
// listing's facts are found by CachedFacts and CachedModel under the
// session's key, with the token refreshed, for a hidden entry too, and
// CachedModel then sends no request.
func TestCachedFacts_Session_0100(t *testing.T) {
	s := newPagedServer(t, planFacts(t))
	c := new(Cache)
	opts := []llmprovider.Option{llmprovider.WithBaseURL(s.URL), WithCache(c)}
	if _, err := List(context.Background(), llmprovider.ProviderOpenAI, planSession("p1", "acct"), opts...); err != nil {
		t.Fatal(err)
	}
	refreshed := planSession("p2", "acct")
	info, ok := CachedFacts(context.Background(), llmprovider.ProviderOpenAI, "gpt-6.2-sol",
		append(opts, llmprovider.WithTokenSource(refreshed))...)
	if !ok || info.Name != "GPT-6.2-Sol" || info.ContextWindow != 272000 {
		t.Errorf("CachedFacts = %+v, %t; want the listing's name and window under the session's key", info, ok)
	}
	hidden, ok := CachedFacts(context.Background(), llmprovider.ProviderOpenAI, "gpt-6-hidden",
		append(opts, llmprovider.WithTokenSource(refreshed))...)
	if !ok || hidden.Name != "Hidden" || hidden.ContextWindow != 128000 {
		t.Errorf("CachedFacts(gpt-6-hidden) = %+v, %t; want a hidden entry's facts too", hidden, ok)
	}
	model, ok := CachedModel(context.Background(), llmprovider.ProviderOpenAI, refreshed, "gpt-6.2-sol", opts...)
	c.value()
	c.st.listingFetching.Wait()
	if !ok || model.Name != "GPT-6.2-Sol" || len(s.sent()) != 1 {
		t.Errorf("CachedModel = %+v, %t after %d requests; want the listing's facts and no new request", model, ok, len(s.sent()))
	}
}

// TestCachedFacts_RequestSession_0100 (0100-MADR FS6; 0041-MADR D1): a
// session's request finds its listing's facts by the request's own token,
// and the source is not asked again: here it could not answer, being
// expired with no refresh token.
func TestCachedFacts_RequestSession_0100(t *testing.T) {
	s := newPagedServer(t, planFacts(t))
	opts := []llmprovider.Option{llmprovider.WithBaseURL(s.URL), testCache(t)}
	if _, err := List(context.Background(), llmprovider.ProviderOpenAI, planSession("p1", "acct"), opts...); err != nil {
		t.Fatal(err)
	}
	expired := planSession("p1", "acct")
	expired.Expiry = time.Now().Add(-time.Hour)
	info, ok := CachedFacts(context.Background(), llmprovider.ProviderOpenAI, "gpt-6.2-sol",
		append(opts, llmprovider.WithTokenSource(expired),
			chatgpt.WithRequestSession(expired, llmprovider.Token{Value: "p1"}))...)
	if !ok || info.Name != "GPT-6.2-Sol" || len(info.Reasoning.Efforts) != 2 {
		t.Errorf("CachedFacts = %+v, %t; want the listing's facts by the request's token", info, ok)
	}
}

// TestLookupLimits_SessionWindowOnce_0100 (0100-MADR FS1, as amendment 7
// rules it): a session's window has one source of evidence, the backend
// read, though the listing's facts state it too.
func TestLookupLimits_SessionWindowOnce_0100(t *testing.T) {
	// Well-formed entries only: the limits read decodes context_window strictly
	// (0089-MADR D3), which is outside this row.
	s := newPagedServer(t, []byte(`{"models":[{"slug":"gpt-6.2-sol","visibility":"list","display_name":"GPT-6.2-Sol",`+
		`"context_window":272000}]}`))
	opts := []llmprovider.Option{llmprovider.WithBaseURL(s.URL), testCache(t)}
	if _, err := List(context.Background(), llmprovider.ProviderOpenAI, planSession("p", "acct"), opts...); err != nil {
		t.Fatal(err)
	}
	l, err := LookupLimits(context.Background(), llmprovider.ProviderOpenAI, planSession("p", "acct"), "gpt-6.2-sol", opts...)
	if err != nil || !l.Window.Known || l.Window.Tokens != 272000 || len(l.Window.Evidence) != 1 {
		t.Errorf("LookupLimits window = %+v, %v; want 272000 with one piece of evidence", l.Window, err)
	}
}
