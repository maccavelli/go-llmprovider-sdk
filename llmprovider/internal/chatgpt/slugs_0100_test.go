package chatgpt

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/maccavelli/go-llmprovider-sdk/llmprovider"
)

// TestPlanSlugs_0100 (0100-MADR D2, SL6, SL16): a plan session's catalog is
// its "list" entries, in order, once each; a nil array, a reply with no
// "models", is an error naming it; an empty array, or one that lists none,
// an empty visibility included, is ErrPlanListedNone, whose text is the
// openai provider's.
func TestPlanSlugs_0100(t *testing.T) {
	got, err := PlanSlugs([]CatalogModel{
		{Slug: "gpt-b", Visibility: "list"}, {Slug: "gpt-hidden", Visibility: "hide"}, {Slug: " gpt-a ", Visibility: "LIST"},
		{Slug: "gpt-b", Visibility: "list"}, {Slug: "gpt-blank", Visibility: ""}, {Slug: "  ", Visibility: "list"},
	})
	if err != nil || !slices.Equal(got, []string{"gpt-b", "gpt-a"}) {
		t.Errorf("PlanSlugs = %q, %v; want [gpt-b gpt-a], in order, once each, the empty visibility left out", got, err)
	}
	if _, err := PlanSlugs(nil); !errors.Is(err, llmprovider.ErrIncomplete) || errors.Is(err, ErrPlanListedNone) ||
		!strings.Contains(err.Error(), `no "models" array`) {
		t.Errorf("PlanSlugs(nil) = %v; want ErrIncomplete naming the missing models array", err)
	}
	const want = "llmprovider: incomplete response: model listing: the plan catalog listed no models"
	for name, models := range map[string][]CatalogModel{
		"empty":       {},
		"none listed": {{Slug: "gpt-hidden", Visibility: "hide"}, {Slug: "gpt-blank"}},
	} {
		if _, err := PlanSlugs(models); !errors.Is(err, ErrPlanListedNone) || !errors.Is(err, llmprovider.ErrIncomplete) ||
			err.Error() != want {
			t.Errorf("%s: PlanSlugs = %v; want ErrPlanListedNone, %q", name, err, want)
		}
	}
}

// TestCodexSlugs_0100 (0100-MADR D2, SL6b, SL16): a ChatGPT session's
// catalog keeps the "list" and empty visibilities, drops supported_in_api
// false, orders by priority then listing order, once each; one that keeps
// none is ErrCodexListedNone.
func TestCodexSlugs_0100(t *testing.T) {
	off := false
	got, err := CodexSlugs([]CatalogModel{
		{Slug: "gpt-low", Priority: 9, Visibility: "list"}, {Slug: "gpt-hidden", Priority: 1, Visibility: "hide"},
		{Slug: "gpt-off", Priority: 0, Supported: &off}, {Slug: "gpt-top", Priority: 2},
		{Slug: "gpt-tie", Priority: 2, Visibility: "list"}, {Slug: "gpt-low", Priority: 3}, {Slug: " gpt-low ", Priority: 4},
	})
	if err != nil || !slices.Equal(got, []string{"gpt-top", "gpt-tie", "gpt-low"}) {
		t.Errorf("CodexSlugs = %q, %v; want [gpt-top gpt-tie gpt-low]: by priority, then order, once each, trimmed as its facts are (FS1)", got, err)
	}
	const want = "llmprovider: incomplete response: model listing: chatgpt catalog listed no models"
	for name, models := range map[string][]CatalogModel{
		"nil":         nil,
		"none listed": {{Slug: "gpt-hidden", Visibility: "hide"}, {Slug: "gpt-off", Supported: &off}},
	} {
		if _, err := CodexSlugs(models); !errors.Is(err, ErrCodexListedNone) || err.Error() != want {
			t.Errorf("%s: CodexSlugs = %v; want ErrCodexListedNone, %q", name, err, want)
		}
	}
}
