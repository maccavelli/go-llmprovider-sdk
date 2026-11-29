package wizard

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/maccavelli/go-llmprovider-sdk/llmprovider"
	"github.com/maccavelli/go-llmprovider-sdk/llmprovider/providers"
)

// TestEnvKeyControlNoticeBeforeQuestion_0099 (0099-MADR F15; 0095-MADR FU08):
// the control-character notice comes before the question that offers the
// environment value, so the person reads it before answering. The fake
// prompter's allText records Notify and Confirm in call order.
func TestEnvKeyControlNoticeBeforeQuestion_0099(t *testing.T) {
	d, _ := providers.Default().Descriptor(llmprovider.ProviderTogether)
	o := options0085(t)
	o.AllowEnv, o.LookupEnv = true, func(string) string { return "made-up-key\n" }
	f := newFake(t, fakePrompter{confirms: []bool{true}})
	if _, _, err := ResolveCredential(context.Background(), f, o, d.ID); err != nil {
		t.Fatal(err)
	}
	notice := slices.IndexFunc(f.allText, func(s string) bool { return strings.Contains(s, "control character") })
	question := slices.IndexFunc(f.allText, func(s string) bool {
		return strings.HasPrefix(s, "Use "+d.EnvVar+" from the environment")
	})
	if notice < 0 || question < 0 || notice > question {
		t.Errorf("shown in order %q: the notice at %d, the question at %d; want the notice first", f.allText, notice, question)
	}
}
