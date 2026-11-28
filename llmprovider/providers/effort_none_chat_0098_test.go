package providers

import (
	"context"
	"strings"
	"testing"

	"github.com/maccavelli/go-llmprovider-sdk/internal/wiretest"
	"github.com/maccavelli/go-llmprovider-sdk/llmprovider"
	"github.com/maccavelli/go-llmprovider-sdk/llmprovider/catalog"
	"github.com/maccavelli/go-llmprovider-sdk/llmprovider/internal/wirecase"
	"github.com/maccavelli/go-llmprovider-sdk/llmprovider/providers/opencode"
)

// chatNullDoc is a models.dev document whose OpenCode model lists its
// efforts with a null first, which is models.dev's none.
const chatNullDoc = `{"opencode":{"id":"opencode","models":{"glm-0098":{"id":"glm-0098","reasoning":true,` +
	`"reasoning_options":[{"type":"effort","values":[null,"low","medium"]}]}}}}`

// TestEffortNone_Chat_0098 (0098-MADR EN19, amendment 4): on OpenCode's chat
// route, whose efforts come from the handed-in document, a null in the list
// is none, so EffortNone is sent as none, unwarned, as on the facts path.
func TestEffortNone_Chat_0098(t *testing.T) {
	doc, err := catalog.ParseMetadata(strings.NewReader(chatNullDoc))
	if err != nil {
		t.Fatal(err)
	}
	srv := wiretest.NewServer(t, wirecase.Case{}.Reply)
	p, err := New(llmprovider.ProviderOpencodeZen, llmprovider.WithAPIKey("k"), llmprovider.WithModel("glm-0098"),
		llmprovider.WithBaseURL(srv.URL), llmprovider.WithModelProbes(false), catalog.WithMetadata(doc),
		opencode.WithRoute(opencode.RouteChatCompletions))
	if err != nil {
		t.Fatal(err)
	}
	resp, err := p.Generate(context.Background(), noneReq(llmprovider.EffortNone))
	if err != nil {
		t.Fatal(err)
	}
	if got := lastBody(srv)["reasoning_effort"]; got != "none" {
		t.Errorf("reasoning_effort %v; want none", got)
	}
	if w := degraded(resp.Warnings); len(w) != 0 {
		t.Errorf("warnings %v; want none", w)
	}
}
