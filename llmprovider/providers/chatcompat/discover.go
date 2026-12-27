package chatcompat

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"sync"

	"github.com/maccavelli/go-llmprovider-sdk/internal/probebound"
	"github.com/maccavelli/go-llmprovider-sdk/llmprovider"
	"github.com/maccavelli/go-llmprovider-sdk/llmprovider/internal/compatdialect"
)

// Discovery (0061-MADR E5; its amendment "E5's ports and a keyed server,
// confirmed before Phase 4e").

// discoverHost is the host of the default ports, and of an endpoint given as
// a port alone: loopback, never the network.
const discoverHost = "127.0.0.1"

// discoverPorts are the ports Discover asks when no discovery-endpoints
// option is set, in its result's order, each confirmed in the record from
// its server's documentation: Ollama 11434, llama.cpp's llama-server 9931,
// LocalAI (and llama.cpp's Docker images) 8080, vLLM 8000, Jan 1337,
// KoboldCpp 5001, and LM Studio 1234, the port its documentation's examples
// use. Production code only reads it; a caller's own list lives in its
// call's resolved options, never here (0102-MADR DE24).
var discoverPorts = []int{11434, 9931, 8080, 8000, 1337, 5001, 1234}

// discoverReplyLimit bounds a listing Discover reads.
const discoverReplyLimit = 8 << 20

// Server is a local Chat Completions server Discover found. It is safe for
// concurrent use only while no goroutine changes it.
type Server struct {
	// BaseURL is the server's Chat Completions base, such as
	// "http://127.0.0.1:11434/v1": what WithBaseURL takes.
	BaseURL string
	// Label names the server for a person: its dialect's, such as "Ollama",
	// or its host and port, such as "127.0.0.1:1234".
	Label string
	// Models are the ids its GET /v1/models lists, in its order; none when
	// NeedsKey. An id holding a control character is left out (0066-MADR
	// V1).
	Models []string
	// NeedsKey reports a server that refused the listing, sent with no key,
	// with 401 or 403: it is there, and wants a key.
	NeedsKey bool
}

// Discover asks the documented default ports of local Chat Completions
// servers, on 127.0.0.1 only, each with one GET /v1/models, all at once, each
// bounded by 300 ms within ctx, sending no key whatever opts hold, and returns
// the servers that answer, in the ports' order: Ollama 11434, llama.cpp 9931,
// LocalAI 8080, vLLM 8000, Jan 1337, KoboldCpp 5001, LM Studio 1234. A server
// answers with a listing, its Models, or with 401 or 403, NeedsKey; any other
// reply, or none, a refused connection or an ask its bound ends included, is
// no server. A redirect is never followed: Discover asks through a copy of
// the client that refuses it, so a 3xx reply is no server (0102-MADR DE61).
// An endpoint with no server is logged at Debug, naming the endpoint alone
// (DE58). opts give the HTTP client, the logger and the caller's identity
// (0061-MADR E5).
//
// WithDiscoveryEndpoints, or DiscoveryEndpointsFromEnv, replaces the default
// ports with the caller's loopback endpoints, asked the same way, all at once
// under the same bound, and returned in the list's order; the last such
// option decides (0102-MADR DE13, DE19, DE34). The list lives in this call's
// options, so calls at once with different lists share nothing (DE24).
//
// It returns an error matching llmprovider.ErrInvalidRequest, before any
// request, for an option ResolveOptions refuses and for a discovery-endpoints
// value it does not take; and, when ctx ends, by cancel or by its deadline,
// an error matching ctx's own, context.Canceled or context.DeadlineExceeded,
// with no servers (DE59). It is safe for concurrent use.
func Discover(ctx context.Context, opts ...llmprovider.Option) ([]Server, error) {
	st, err := llmprovider.ResolveOptions(scope, opts)
	if err != nil {
		return nil, err
	}
	list, err := endpointsOf(st.Values())
	if err != nil {
		return nil, err
	}
	client, userAgent, logger := noRedirects(st.HTTPClient()), st.UserAgent(), st.Logger()
	found := make([]*Server, len(list))
	var wg sync.WaitGroup
	for i, e := range list {
		wg.Go(func() { found[i] = askEndpoint(ctx, client, userAgent, logger, e) })
	}
	wg.Wait()
	// The run's end is told by ctx itself, never by an ask's own error: an
	// ask's bound ends it with context.DeadlineExceeded too (DE59).
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	var out []Server
	for i, s := range found {
		if s == nil {
			// A refused or silent endpoint is no server, never an error of
			// Discover (DE58). The line names the endpoint alone: the
			// transport's error is a caller's client's text, which may hold
			// what a log must not (DE58's Debug-line sub-case).
			logger.Debug("llmprovider: chatcompat: no server at a discovery endpoint", "endpoint", list[i].address())
			continue
		}
		out = append(out, *s)
	}
	return out, nil
}

// noRedirects is a copy of c that follows no redirect: a 3xx reply is the
// ask's answer, which is no server, so an ask never leaves the checked
// loopback address for the one a Location names (0102-MADR DE7, DE61). c is
// not changed.
func noRedirects(c *http.Client) *http.Client {
	probe := *c
	probe.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	return &probe
}

// askEndpoint asks e's GET /v1/models, with no key, within
// probebound.Discover's bound, through a client that follows no redirect: a
// listing is a server, labelled by its dialect or its host and port; 401 or
// 403 a server that needs a key; anything else, a redirect and no reply
// included, none. A failed close is logged at Debug, as a listing's is.
func askEndpoint(ctx context.Context, client *http.Client, userAgent string, logger *slog.Logger, e endpoint) *Server {
	ctx, cancel := context.WithTimeout(ctx, probebound.Discover())
	defer cancel()
	host := e.address()
	base := "http://" + host + "/v1"
	// The host is a loopback IP literal, checked by parseEndpoint, or the
	// default 127.0.0.1, and the client follows no redirect: never the
	// network (0102-MADR DE7, DE61). gosec's G704 is excluded for this file
	// in .golangci.yml on that ground (DE63).
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+"/models", http.NoBody)
	if err != nil {
		return nil
	}
	req.Header.Set("User-Agent", userAgent)
	resp, err := client.Do(req)
	if err != nil {
		return nil
	}
	defer func() {
		if err := resp.Body.Close(); err != nil {
			logger.Debug("llmprovider: chatcompat: close discovery body", "error", err)
		}
	}()
	switch resp.StatusCode {
	case http.StatusUnauthorized, http.StatusForbidden:
		return &Server{BaseURL: base, Label: host, NeedsKey: true}
	case http.StatusOK:
	default:
		return nil
	}
	var reply struct {
		Data []compatdialect.Entry `json:"data"`
	}
	if json.NewDecoder(io.LimitReader(resp.Body, discoverReplyLimit)).Decode(&reply) != nil || reply.Data == nil {
		return nil
	}
	s := &Server{BaseURL: base, Label: host}
	if d, ok := compatdialect.Of(reply.Data); ok {
		s.Label = d.Label
	}
	for _, m := range reply.Data {
		if m.ID != "" && !hasControl(m.ID) {
			s.Models = append(s.Models, m.ID)
		}
	}
	return s
}

// hasControl reports whether s holds a character a terminal acts on: a C0
// control but tab, DEL, or a C1 control (U+0080 to U+009F). It is the rule of
// internal/redact, and of catalog's listings, which drop such an id
// (0066-MADR V1, Q3 (a)); no provider package imports internal/redact.
func hasControl(s string) bool {
	return strings.ContainsFunc(s, func(r rune) bool {
		return r < 0x20 && r != '\t' || r == 0x7f || r >= 0x80 && r <= 0x9f
	})
}
