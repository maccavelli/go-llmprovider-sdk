//go:build live_gateways

package chatcompat

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/maccavelli/go-llmprovider-sdk/internal/probebound"
)

// ollamaVersion0102 is the shape 0102-MADR DE42 identifies an Ollama by: a
// version string that begins with digits, a dot, digits, a dot and digits.
var ollamaVersion0102 = regexp.MustCompile(`^[0-9]+\.[0-9]+\.[0-9]+`)

// TestLive_DiscoverEndpoints_0102 (0102-MADR DE28) asks the endpoint
// LLMPROVIDER_LIVE_0102_ENDPOINT names (default 127.0.0.1:11434) through
// Discover, and requires one server labelled "Ollama" with at least one
// model; then asks that server's GET /api/version and requires the reply
// DE42 identifies as Ollama: a 200 whose body, at most 4 KiB, is a JSON
// object whose version begins with digits, a dot, digits, a dot and digits.
// It runs only with LLMPROVIDER_LIVE_0102 set, and skips when nothing
// answers. Nothing is generated or billed.
func TestLive_DiscoverEndpoints_0102(t *testing.T) {
	if os.Getenv("LLMPROVIDER_LIVE_0102") == "" {
		t.Skip("set LLMPROVIDER_LIVE_0102 to ask a local Ollama through Discover (0102-MADR DE28)")
	}
	endpoint := os.Getenv("LLMPROVIDER_LIVE_0102_ENDPOINT")
	if endpoint == "" {
		endpoint = "127.0.0.1:11434"
	}
	checkLiveOllama0102(t, endpoint)
}

// checkLiveOllama0102 is TestLive_DiscoverEndpoints_0102's check of the
// server at endpoint.
func checkLiveOllama0102(t *testing.T, endpoint string) {
	t.Helper()
	// The ask's bound is lengthened, so a slow server fails the checks
	// below rather than skipping as one that never answered (0102-MADR DE56).
	t.Cleanup(probebound.Lengthen())
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	servers, err := Discover(ctx, WithDiscoveryEndpoints(endpoint))
	if err != nil {
		t.Fatalf("Discover(%s): %v", endpoint, err)
	}
	if len(servers) == 0 {
		t.Skipf("no server answered at %s", endpoint)
	}
	s := servers[0]
	if len(servers) != 1 || s.Label != "Ollama" || len(s.Models) == 0 {
		t.Fatalf("Discover(%s) = %+v; want one server labelled Ollama, with a model", endpoint, servers)
	}
	// The server's root is its BaseURL less "/v1": the canonical address
	// Discover asked, so a bare port such as "11434" is 127.0.0.1:11434,
	// never a host name to look up.
	root, ok := strings.CutSuffix(s.BaseURL, "/v1")
	if !ok {
		t.Fatalf("Discover(%s): BaseURL %q; want it to end /v1", endpoint, s.BaseURL)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, root+"/api/version", http.NoBody)
	if err != nil {
		t.Fatal(err)
	}
	// DE64: the probe follows no redirect, so a 3xx reply is the answer.
	client := &http.Client{
		Transport:     &http.Transport{},
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("GET /api/version: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<10+1))
	if err != nil {
		t.Fatalf("GET /api/version: reading the body: %v", err)
	}
	var reply map[string]any
	if resp.StatusCode != http.StatusOK || len(body) > 4<<10 || json.Unmarshal(body, &reply) != nil {
		t.Fatalf("GET /api/version: %d, %d bytes; want a 200 JSON object of at most 4 KiB", resp.StatusCode, len(body))
	}
	version, ok := reply["version"].(string)
	if !ok || !ollamaVersion0102.MatchString(version) {
		t.Fatalf("GET /api/version: version %v; want a string such as 0.13.1 (DE42)", reply["version"])
	}
	t.Logf("live: %s (%s) is Ollama %s, %d models", endpoint, root, version, len(s.Models))
}
