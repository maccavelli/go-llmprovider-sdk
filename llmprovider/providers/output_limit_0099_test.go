package providers

import (
	"context"
	"testing"

	"github.com/maccavelli/go-llmprovider-sdk/llmprovider"
	"github.com/maccavelli/go-llmprovider-sdk/llmprovider/catalog"
	"github.com/maccavelli/go-llmprovider-sdk/llmprovider/internal/wirecase"
)

// TestOutputLimit_HuggingFaceLiveBeatsDocument_0099 (0099-MADR F06; 0096-MADR
// HF4): the handed-in document states a window of 1,000,000, larger than the
// cached listing's live windows, 1,048,576 and 262,144. The live window, the
// smaller of the two, holds the stated 384,000, not the document's.
func TestOutputLimit_HuggingFaceLiveBeatsDocument_0099(t *testing.T) {
	const model = "org/hf-live-0099"
	srv := newLimitServer(t, `{"data":[{"id":"`+model+`","architecture":{"input_modalities":["text"],"output_modalities":["text"]},`+
		`"providers":[{"provider":"a","status":"live","context_length":1048576},{"provider":"b","status":"live","context_length":262144}]}]}`,
		canned(wirecase.ChatReply))
	p, err := New(llmprovider.ProviderHuggingFace, llmprovider.WithAPIKey("k"), llmprovider.WithModelProbes(false), testCache(t),
		llmprovider.WithBaseURL(srv.URL), llmprovider.WithModel(model),
		catalog.WithMetadata(docMeta(t, "huggingface", model, 384000, 1000000)))
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if _, err := p.(llmprovider.ModelLister).ListModels(ctx); err != nil {
		t.Fatalf("ListModels: %v", err)
	}
	if _, err := p.Generate(ctx, hiRequest()); err != nil {
		t.Fatal(err)
	}
	if got, _ := sentLimit(lastPost(srv)); int(got) != room(262144, hiRequest()) {
		t.Errorf("document window 1,000,000, live windows 1,048,576 and 262,144: sent %v; want %d", got, room(262144, hiRequest()))
	}
}
