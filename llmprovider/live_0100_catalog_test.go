//go:build live_gateways

package llmprovider_test

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/maccavelli/go-llmprovider-sdk/llmprovider"
	"github.com/maccavelli/go-llmprovider-sdk/llmprovider/auth"
	"github.com/maccavelli/go-llmprovider-sdk/llmprovider/catalog"
)

// TestLive_SessionCatalogList_0100 is 0100-MADR D7's live check of a session's
// catalog.List, the owner's run before v1.35.2 is tagged. It is switched on by
// LLMPROVIDER_LIVE_0100: "chatgpt" borrows the Codex CLI's login read-only, as
// liveChatGPTSession does, and so also needs LLMPROVIDER_LIVE_CHATGPT=1;
// "plan" signs in with auth.LoginChatGPTPlan, logging the sign-in URL alone,
// and revokes the session at the end. Any other value skips. It writes
// checkCatalogList's allowlisted lines to tmp/live-0100/<kind>.txt and, for a
// plan session, writePlanFields' field names and types to
// tmp/live-0100/plan-fields.txt (amendment 7): no token, id, URL, model id or
// value. Listing spends no generation.
func TestLive_SessionCatalogList_0100(t *testing.T) {
	kind := os.Getenv("LLMPROVIDER_LIVE_0100")
	if kind != "plan" && kind != "chatgpt" {
		t.Skip("LLMPROVIDER_LIVE_0100 is not plan or chatgpt: this lists a ChatGPT session's models and needs the owner")
	}
	// go test's own deadline skips every cleanup, the plan session's
	// revocation included, so it must outlast the run's.
	const runLimit = 12 * time.Minute
	if deadline, ok := t.Deadline(); ok && time.Until(deadline) < runLimit+time.Minute {
		t.Fatal("go test's -timeout must be at least 13m: run the PLAN's command, which sets 15m")
	}
	ctx, cancel := context.WithTimeout(context.Background(), runLimit)
	defer cancel()
	dir := filepath.Join("..", "tmp", "live-0100")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatalf("tmp/live-0100: %v", err)
	}
	// An earlier run's files are removed first, so that a run that skips or
	// fails before it lists leaves no verdict or capture to be read as its own.
	for _, name := range []string{kind + ".txt", "plan-fields.txt"} {
		if err := os.Remove(filepath.Join(dir, name)); err != nil && !errors.Is(err, fs.ErrNotExist) {
			t.Fatalf("tmp/live-0100/%s: %v", name, err)
		}
	}
	var src llmprovider.TokenSource
	if kind == "chatgpt" {
		src = liveChatGPTSession(t)
	} else {
		signedIn, err := auth.LoginChatGPTPlan(ctx, auth.ChatGPTPlanOptions{
			AgentName: planAgentName,
			OpenURL: func(raw string) error {
				t.Logf("open this URL and sign in: %s", raw)
				return nil
			},
		})
		// Only an error's kind is logged: its text can name the issuer's
		// endpoints and hold a redacted reply.
		if err != nil {
			t.Fatalf("LoginChatGPTPlan failed: %s", errorKindWord(err))
		}
		t.Cleanup(func() {
			if err := auth.RevokeOAuthSession(context.Background(), signedIn); err != nil {
				t.Errorf("RevokeOAuthSession at cleanup failed: %s", errorKindWord(err))
			}
		})
		src = signedIn
	}
	out, err := os.Create(filepath.Join(dir, kind+".txt"))
	if err != nil {
		t.Fatalf("tmp/live-0100/%s.txt: %v", kind, err)
	}
	checkErr := checkCatalogList(ctx, kind, src, out)
	if err := out.Close(); err != nil {
		t.Errorf("tmp/live-0100/%s.txt: %v", kind, err)
	}
	if kind == "plan" {
		raw, err := catalog.ListRaw(ctx, llmprovider.ProviderOpenAI, src)
		if err != nil {
			t.Errorf("ListRaw for the plan capture failed: %s", errorKindWord(err))
		} else {
			fields, err := os.Create(filepath.Join(dir, "plan-fields.txt"))
			if err != nil {
				t.Fatalf("tmp/live-0100/plan-fields.txt: %v", err)
			}
			werr := writePlanFields(fields, raw)
			if cerr := fields.Close(); werr == nil {
				werr = cerr
			}
			if werr != nil {
				t.Errorf("tmp/live-0100/plan-fields.txt: %v", werr)
			}
		}
	}
	if checkErr != nil {
		t.Fatal(checkErr)
	}
}
