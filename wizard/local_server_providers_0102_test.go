package wizard

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/maccavelli/go-llmprovider-sdk/internal/probebound"
	"github.com/maccavelli/go-llmprovider-sdk/llmprovider"
	"github.com/maccavelli/go-llmprovider-sdk/llmprovider/auth"
	"github.com/maccavelli/go-llmprovider-sdk/llmprovider/providers"
	"github.com/maccavelli/go-llmprovider-sdk/llmprovider/providers/chatcompat"
)

// 0102-PLAN Phase 1b: the servers a consumer cannot run (0102-MADR DE40 to
// DE53, DE57, DE59, DE60, DE64). No test dials a port: hosts0102 answers by
// host and port and refuses the rest, failing the test on a request to a
// host the test did not name (DE26).

const (
	reasonChat0102   = "this application cannot use a Chat Completions server"
	reasonOllama0102 = "this application cannot use Ollama"
	reasonOff0102    = "Ollama is not enabled in this application"
)

// version0102 answers GET /api/version with the version string v.
func version0102(v string) portReply0066 {
	return func(*http.Request) (int, string) { return http.StatusOK, `{"version":"` + v + `"}` }
}

// body0102 answers with a fixed status and body.
func body0102(status int, body string) portReply0066 {
	return func(*http.Request) (int, string) { return status, body }
}

// server0102 answers /v1/models with models and /api/version with version (a
// server with none answers 404), and anything else with 404.
func server0102(models, version portReply0066) portReply0066 {
	return func(r *http.Request) (int, string) {
		switch r.URL.Path {
		case "/v1/models":
			return models(r)
		case "/api/version":
			if version != nil {
				return version(r)
			}
		}
		return http.StatusNotFound, `{}`
	}
}

// ollama0102 is a server that lists ids and answers /api/version as Ollama
// does; plain0102 lists ids and has no /api/version.
func ollama0102(ids ...string) portReply0066 {
	return server0102(listing0066("", ids...), version0102("0.13.1"))
}

func plain0102(ids ...string) portReply0066 { return server0102(listing0066("", ids...), nil) }

// declared0102 is a LocalServers run over h, looking at endpoints only, that
// declares the providers decl.
func declared0102(t *testing.T, h *hosts0102, endpoints []string, decl ...llmprovider.ProviderID) Options {
	t.Helper()
	o := endpointOptions0102(t, h)
	o.LocalServerEndpoints = endpoints
	o.LocalServerProviders = decl
	return o
}

// menu0102 runs ConfigureLLM over o until its first menu, which it returns
// with the fake that saw it.
func menu0102(t *testing.T, o Options) ([]Choice, *fakePrompter) {
	t.Helper()
	f := newFake(t, fakePrompter{})
	_, _ = ConfigureLLM(context.Background(), f, o)
	if len(f.seenSelectItems) == 0 {
		t.Fatalf("no menu was shown; notices %q", f.seenNotify)
	}
	return f.seenSelectItems[0], f
}

// row0102 is the choice labelled label, and its index.
func row0102(t *testing.T, menu []Choice, label string) (Choice, int) {
	t.Helper()
	for i, c := range menu {
		if c.Label == label {
			return c, i
		}
	}
	t.Fatalf("menu %q holds no row %q", labelsOf0102(menu), label)
	return Choice{}, -1
}

func labelsOf0102(menu []Choice) []string {
	out := make([]string, len(menu))
	for i, c := range menu {
		out[i] = c.Label
	}
	return out
}

// hasRow0102 reports a row labelled label.
func hasRow0102(menu []Choice, label string) bool {
	return slices.ContainsFunc(menu, func(c Choice) bool { return c.Label == label })
}

// versionRequests0102 is each request h saw for /api/version, as "host path".
func versionRequests0102(requests []string) []string {
	var out []string
	for _, r := range requests {
		if strings.HasSuffix(r, " /api/version") {
			out = append(out, r)
		}
	}
	return out
}

// wrapped0102 is a transport that lets before see, and fail, each request
// before inner answers it.
type wrapped0102 struct {
	inner  http.RoundTripper
	before func(*http.Request) error
}

func (w wrapped0102) RoundTrip(r *http.Request) (*http.Response, error) {
	if err := w.before(r); err != nil {
		return nil, err
	}
	return w.inner.RoundTrip(r)
}

// TestLocalServerProviders_API_0102 (DE1): the three names of this phase.
func TestLocalServerProviders_API_0102(t *testing.T) {
	if _, ok := any(chatcompat.Family).(llmprovider.ProviderID); !ok || chatcompat.Family != "chatcompat" {
		t.Errorf("chatcompat.Family = %#v; want the ProviderID chatcompat", chatcompat.Family)
	}
	c := Choice{Label: "x", Unavailable: "reason"}
	o := Options{LocalServerProviders: []llmprovider.ProviderID{chatcompat.Family, llmprovider.ProviderOllama}}
	if c.Unavailable != "reason" || len(o.LocalServerProviders) != 2 {
		t.Errorf("Choice %+v, Options %+v; want the fields kept", c, o.LocalServerProviders)
	}
}

// TestLocalServerProviders_NilIsToday_0102 (DE41): with no declaration, nil
// or empty, no probe is sent, every found server is a local-<port> row, and
// no choice is unavailable.
func TestLocalServerProviders_NilIsToday_0102(t *testing.T) {
	t.Cleanup(probebound.Lengthen())
	for name, decl := range map[string][]llmprovider.ProviderID{"nil": nil, "empty": {}} {
		t.Run(name, func(t *testing.T) {
			h := strictHosts(t, map[string]portReply0066{
				"127.0.0.1:24501": ollama0102("qwen3:8b"), "127.0.0.1:24502": plain0102("m")})
			o := declared0102(t, h, []string{"24501", "24502"}, decl...)
			menu, _ := menu0102(t, o)
			if got := versionRequests0102(h.requests()); len(got) != 0 {
				t.Errorf("probes %q; want none without a declaration", got)
			}
			if len(menu) != builtins0102()+2 {
				t.Errorf("menu %q; want the built-ins and the two servers", labelsOf0102(menu))
			}
			for _, c := range menu {
				if c.Unavailable != "" {
					t.Errorf("row %q is unavailable (%q); want none", c.Label, c.Unavailable)
				}
			}
			// The first found row is local-24501, as 0066-MADR V5 has it.
			h2 := strictHosts(t, map[string]portReply0066{"127.0.0.1:24501": ollama0102("qwen3:8b")})
			o2 := declared0102(t, h2, []string{"24501"}, decl...)
			f := newFake(t, fakePrompter{selects: []int{builtins0102(), 0}, inputs: []string{acceptDefault}, blankSearches: true})
			res, err := ConfigureLLM(context.Background(), f, o2)
			if err != nil || res.Provider != "local-24501" || res.BaseURL != "http://127.0.0.1:24501/v1" {
				t.Errorf("Result %q %q, %v; want local-24501 at its BaseURL", res.Provider, res.BaseURL, err)
			}
		})
	}
}

// TestLocalServerProviders_Declared_0102 (DE40, DE15, DE17): each declaration
// against an identified Ollama and a plain server; a blank entry; a repeated
// and a harmless one; the slice copied.
func TestLocalServerProviders_Declared_0102(t *testing.T) {
	t.Cleanup(probebound.Lengthen())
	servers := func(t *testing.T) *hosts0102 {
		return strictHosts(t, map[string]portReply0066{
			"127.0.0.1:24511": ollama0102("qwen3:8b"), "127.0.0.1:24512": plain0102("m")})
	}
	endpoints := []string{"24511", "24512"}
	const olla, plain = "Ollama (127.0.0.1:24511)", "Chat Completions server (127.0.0.1:24512)"
	t.Run("ollama", func(t *testing.T) {
		menu, _ := menu0102(t, declared0102(t, servers(t), endpoints, llmprovider.ProviderOllama))
		if c, _ := row0102(t, menu, olla); c.Unavailable != "" {
			t.Errorf("the Ollama is unavailable (%q); want selectable", c.Unavailable)
		}
		if c, _ := row0102(t, menu, plain); c.Unavailable != reasonChat0102 {
			t.Errorf("the plain server's Unavailable is %q; want %q", c.Unavailable, reasonChat0102)
		}
	})
	t.Run("family", func(t *testing.T) {
		menu, _ := menu0102(t, declared0102(t, servers(t), endpoints, chatcompat.Family))
		for _, label := range []string{"Chat Completions server (127.0.0.1:24511)", plain} {
			if c, _ := row0102(t, menu, label); c.Unavailable != "" {
				t.Errorf("%q is unavailable (%q); want a selectable local row", label, c.Unavailable)
			}
		}
		if hasRow0102(menu, olla) {
			t.Errorf("menu %q; the Ollama is no row of its own when ollama is not declared", labelsOf0102(menu))
		}
	})
	t.Run("both", func(t *testing.T) {
		menu, _ := menu0102(t, declared0102(t, servers(t), endpoints, llmprovider.ProviderOllama, chatcompat.Family))
		if c, _ := row0102(t, menu, olla); c.Unavailable != "" {
			t.Errorf("the Ollama is unavailable (%q)", c.Unavailable)
		}
		if hasRow0102(menu, "Chat Completions server (127.0.0.1:24511)") {
			t.Errorf("menu %q; the Ollama is the ollama row, not also a local row", labelsOf0102(menu))
		}
		if c, _ := row0102(t, menu, plain); c.Unavailable != "" {
			t.Errorf("the plain server is unavailable (%q); want a local row", c.Unavailable)
		}
	})
	t.Run("repeated and harmless", func(t *testing.T) {
		menu, _ := menu0102(t, declared0102(t, servers(t), endpoints,
			llmprovider.ProviderOllama, llmprovider.ProviderOllama, llmprovider.ProviderClaude))
		if c, _ := row0102(t, menu, olla); c.Unavailable != "" {
			t.Errorf("the Ollama is unavailable (%q); want the declaration read as {ollama}", c.Unavailable)
		}
		if c, _ := row0102(t, menu, plain); c.Unavailable != reasonChat0102 {
			t.Errorf("the plain server's Unavailable is %q", c.Unavailable)
		}
	})
	t.Run("blank entry", func(t *testing.T) {
		const wrapped = "wizard: look for the servers on this machine (Options.LocalServerProviders)"
		for _, decl := range [][]llmprovider.ProviderID{{""}, {llmprovider.ProviderOllama, "  "}} {
			h := strictHosts(t, nil)
			o := declared0102(t, h, endpoints, decl...)
			f := newFake(t, fakePrompter{})
			_, err := ConfigureLLM(context.Background(), f, o)
			if !errors.Is(err, llmprovider.ErrInvalidRequest) || err == nil || !strings.HasPrefix(err.Error(), wrapped) {
				t.Errorf("ConfigureLLM %q: %v; want ErrInvalidRequest wrapped by %q", decl, err, wrapped)
			}
			g := newFake(t, fakePrompter{})
			_, _, err = ResolveCredential(context.Background(), g, o, "")
			if !errors.Is(err, llmprovider.ErrInvalidRequest) {
				t.Errorf("ResolveCredential %q: %v; want ErrInvalidRequest", decl, err)
			}
			if len(h.requests()) != 0 || len(f.seenSelect) != 0 || len(g.seenSelect) != 0 {
				t.Errorf("%q: requests %q, selects %q %q; want none", decl, h.requests(), f.seenSelect, g.seenSelect)
			}
		}
	})
	t.Run("blank entry, endpoints from the variable", func(t *testing.T) {
		const wrapped = "wizard: look for the servers on this machine (Options.LocalServerProviders)"
		h := strictHosts(t, nil)
		o := declared0102(t, h, nil, "")
		r := &reader0102{t: t, value: ",", refuse: true}
		o.LookupEnv = r.get
		f := newFake(t, fakePrompter{})
		_, err := ConfigureLLM(context.Background(), f, o)
		if !errors.Is(err, llmprovider.ErrInvalidRequest) || err == nil || !strings.HasPrefix(err.Error(), wrapped) {
			t.Errorf("ConfigureLLM: %v; want ErrInvalidRequest wrapped by %q", err, wrapped)
		}
		_, _, err = ResolveCredential(context.Background(), newFake(t, fakePrompter{}), o, "")
		if !errors.Is(err, llmprovider.ErrInvalidRequest) || err == nil || !strings.HasPrefix(err.Error(), wrapped) {
			t.Errorf("ResolveCredential: %v; want ErrInvalidRequest wrapped by %q", err, wrapped)
		}
		if r.asked != 0 || len(h.requests()) != 0 || len(f.seenSelect) != 0 {
			t.Errorf("variable read %d time(s), requests %q, selects %q; want none", r.asked, h.requests(), f.seenSelect)
		}
	})
	t.Run("slice copied", func(t *testing.T) {
		h := servers(t)
		decl := []llmprovider.ProviderID{llmprovider.ProviderOllama}
		var once sync.Once
		h.check = func(*http.Request) { once.Do(func() { decl[0] = llmprovider.ProviderClaude }) }
		menu, _ := menu0102(t, declared0102(t, h, endpoints, decl...))
		if c, _ := row0102(t, menu, olla); c.Unavailable != "" {
			t.Errorf("the Ollama is unavailable (%q) after the caller edited its slice; want the declaration as passed", c.Unavailable)
		}
	})
}

// TestLocalServerProviders_Identify_0102 (DE42): the shape that is Ollama,
// and each that is not; the probe carries no key and the caller's identity.
func TestLocalServerProviders_Identify_0102(t *testing.T) {
	t.Cleanup(probebound.Lengthen())
	big := `{"version":"0.1.2","padding":"` + strings.Repeat("a", 5<<10) + `"}`
	cases := []struct {
		name  string
		reply portReply0066
		fail  bool
		want  bool
	}{
		{"release", version0102("0.13.1"), false, true},
		{"release candidate", version0102("0.5.7-rc1"), false, true},
		{"zero", version0102("0.0.0"), false, true},
		{"not digits", version0102("x"), false, false},
		{"two parts", version0102("0.13"), false, false},
		{"a number", body0102(http.StatusOK, `{"version":1}`), false, false},
		{"an array", body0102(http.StatusOK, `[]`), false, false},
		{"html", body0102(http.StatusOK, `<html>0.13.1</html>`), false, false},
		{"not found", body0102(http.StatusNotFound, `{"version":"0.13.1"}`), false, false},
		{"over 4 KiB", body0102(http.StatusOK, big), false, false},
		// A body whose first 4 KiB is a whole Ollama answer: only the size rule
		// refuses it, since what is read of it parses.
		{"over 4 KiB, a whole answer first", body0102(http.StatusOK, `{"version":"0.1.2"}`+strings.Repeat(" ", 5<<10)), false, false},
		{"refused", nil, true, false},
	}
	want := mustUserAgent0102(t, "acme-0102", "9.9")
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			h := strictHosts(t, map[string]portReply0066{"127.0.0.1:24521": server0102(listing0066("", "m"), c.reply)})
			var agents, auths []string
			var mu sync.Mutex
			inner := &http.Client{Transport: wrapped0102{inner: h, before: func(r *http.Request) error {
				if r.URL.Path == "/api/version" {
					mu.Lock()
					agents, auths = append(agents, r.Header.Get("User-Agent")), append(auths, r.Header.Get("Authorization"))
					mu.Unlock()
					if c.fail {
						return errors.New("connection refused")
					}
				}
				return nil
			}}}
			o := declared0102(t, h, []string{"24521"}, llmprovider.ProviderOllama)
			o.HTTPClient = inner
			o.Identity = auth.Identity{Name: "acme-0102", Version: "9.9"}
			menu, _ := menu0102(t, o)
			gotOllama := hasRow0102(menu, "Ollama (127.0.0.1:24521)")
			if gotOllama != c.want {
				t.Errorf("identified as Ollama: %v; want %v (menu %q)", gotOllama, c.want, labelsOf0102(menu))
			}
			if !gotOllama && !hasRow0102(menu, "Chat Completions server (127.0.0.1:24521)") {
				t.Errorf("menu %q; want the plain server's row", labelsOf0102(menu))
			}
			mu.Lock()
			defer mu.Unlock()
			if len(agents) != 1 || agents[0] != want || auths[0] != "" {
				t.Errorf("probes: User-Agent %q, Authorization %q; want one with %q and no key", agents, auths, want)
			}
		})
	}
}

// mustUserAgent0102 is the User-Agent llmprovider.WithClientInfo gives.
func mustUserAgent0102(t *testing.T, name, version string) string {
	t.Helper()
	st, err := llmprovider.ResolveOptions(llmprovider.ProviderOllama, []llmprovider.Option{llmprovider.WithClientInfo(name, version)})
	if err != nil {
		t.Fatal(err)
	}
	return st.UserAgent()
}

// TestLocalServerProviders_IdentifyRedirectNotFollowed_0102 (DE64): a probe
// answered with a redirect is not Ollama, and the Location is never asked.
func TestLocalServerProviders_IdentifyRedirectNotFollowed_0102(t *testing.T) {
	t.Cleanup(probebound.Lengthen())
	locations := []string{"http://192.0.2.1:24522/api/version", "http://127.0.0.1:24522/api/version",
		"/api/version/other", "http://127.0.0.1:24521/api/version"}
	for _, status := range []int{http.StatusFound, http.StatusTemporaryRedirect} {
		for _, loc := range locations {
			t.Run(fmt.Sprintf("%d %s", status, loc), func(t *testing.T) {
				h := strictHosts(t, map[string]portReply0066{
					"127.0.0.1:24521": server0102(listing0066("", "m"), version0102("0.13.1")),
					"127.0.0.1:24522": ollama0102("m")})
				var mu sync.Mutex
				var probes []string
				client := &http.Client{Transport: redirectTransport0102{inner: h, status: status, location: loc,
					record: func(r *http.Request) {
						// Every request but the listing: a followed redirect shows here.
						if r.URL.Path != "/v1/models" {
							mu.Lock()
							probes = append(probes, r.URL.Host+" "+r.URL.Path)
							mu.Unlock()
						}
					}}}
				o := declared0102(t, h, []string{"24521"}, llmprovider.ProviderOllama)
				o.HTTPClient = client
				menu, _ := menu0102(t, o)
				if !hasRow0102(menu, "Chat Completions server (127.0.0.1:24521)") || hasRow0102(menu, "Ollama (127.0.0.1:24521)") {
					t.Errorf("menu %q; want the server as a plain one, not identified through its redirect", labelsOf0102(menu))
				}
				mu.Lock()
				defer mu.Unlock()
				if !slices.Equal(probes, []string{"127.0.0.1:24521 /api/version"}) {
					t.Errorf("probes %q; want the one ask and no follow-up", probes)
				}
				if client.CheckRedirect != nil {
					t.Error("the caller's client was changed: CheckRedirect set")
				}
			})
		}
	}
}

// redirectTransport0102 answers GET /api/version at 127.0.0.1:24521 with a
// redirect, records each request, and leaves every other request to inner.
type redirectTransport0102 struct {
	inner    http.RoundTripper
	status   int
	location string
	record   func(*http.Request)
}

func (rt redirectTransport0102) RoundTrip(r *http.Request) (*http.Response, error) {
	rt.record(r)
	if r.URL.Host == "127.0.0.1:24521" && r.URL.Path == "/api/version" {
		return &http.Response{StatusCode: rt.status, Header: http.Header{"Location": {rt.location}},
			Body: http.NoBody, Request: r}, nil
	}
	return rt.inner.RoundTrip(r)
}

// TestLocalServerProviders_ProbeTimeout_0102 (DE48): a probe is bounded by
// probebound.Identify's value, read when the request arrives; one that ends
// on its bound identifies nothing.
func TestLocalServerProviders_ProbeTimeout_0102(t *testing.T) {
	t.Cleanup(probebound.Lengthen())
	h := strictHosts(t, map[string]portReply0066{"127.0.0.1:24531": ollama0102("m")})
	var mu sync.Mutex
	var deadlines []time.Duration
	var missing int
	o := declared0102(t, h, []string{"24531"}, llmprovider.ProviderOllama)
	o.HTTPClient = &http.Client{Transport: wrapped0102{inner: h, before: func(r *http.Request) error {
		if r.URL.Path != "/api/version" {
			return nil
		}
		dl, ok := r.Context().Deadline()
		mu.Lock()
		defer mu.Unlock()
		if !ok {
			missing++
		} else {
			deadlines = append(deadlines, time.Until(dl))
		}
		// The ask ends on its bound: the probe is told so at once, never
		// waited on (0102-MADR DE56).
		return context.DeadlineExceeded
	}}}
	menu, _ := menu0102(t, o)
	if !hasRow0102(menu, "Chat Completions server (127.0.0.1:24531)") || hasRow0102(menu, "Ollama (127.0.0.1:24531)") {
		t.Errorf("menu %q; want a plain server's row when the probe fails", labelsOf0102(menu))
	}
	mu.Lock()
	defer mu.Unlock()
	if missing != 0 || len(deadlines) != 1 {
		t.Fatalf("probes without a deadline %d, with %d; want one, bounded", missing, len(deadlines))
	}
	// The bound is probebound's, not a constant of the wizard's: under
	// Lengthen it is Lengthened, never the production 300 ms. A stall before
	// the request arrives brings the deadline closer, so the test asks only
	// that it is further than the production bound.
	if deadlines[0] > probebound.Lengthened || deadlines[0] <= probebound.Production {
		t.Errorf("the probe's deadline is %v away; want more than %v and at most %v (probebound.Identify)",
			deadlines[0], probebound.Production, probebound.Lengthened)
	}
}

// TestLocalServerProviders_LookAlike_0102 (DE49): a server with Ollama's
// /api/version and no other Ollama route is an ollama row, and choosing it
// warns as an unreachable listing does; {"version":"ollama"} is a plain server.
func TestLocalServerProviders_LookAlike_0102(t *testing.T) {
	t.Cleanup(probebound.Lengthen())
	h := strictHosts(t, map[string]portReply0066{
		"127.0.0.1:24541": server0102(listing0066("", "m"), version0102("0.13.1")),
		"127.0.0.1:24542": server0102(listing0066("", "m"), body0102(http.StatusOK, `{"version":"ollama"}`))})
	o := declared0102(t, h, []string{"24541", "24542"}, llmprovider.ProviderOllama)
	menu, _ := menu0102(t, o)
	if !hasRow0102(menu, "Ollama (127.0.0.1:24541)") || !hasRow0102(menu, "Chat Completions server (127.0.0.1:24542)") {
		t.Fatalf("menu %q; want the look-alike an ollama row and the other plain", labelsOf0102(menu))
	}
	// The ollama row, after the Registry's rows, is first of the found rows
	// (the plain server is unavailable and comes after it).
	f := newFake(t, fakePrompter{selects: []int{builtins0102()}, inputs: []string{acceptDefault, "llama3"}})
	res, err := ConfigureLLM(context.Background(), f, o)
	if err != nil || res.Provider != llmprovider.ProviderOllama || res.BaseURL != "http://127.0.0.1:24541" {
		t.Fatalf("Result %q %q, %v; want ollama at the server's root", res.Provider, res.BaseURL, err)
	}
	if countContaining(f.seenNotify, "could not list models for Ollama") == 0 {
		t.Errorf("notices %q; want the listing's warning, as for any Ollama that cannot list", f.seenNotify)
	}
}

// recordedInputs0102 is a Prompter that also records each Input's default.
type recordedInputs0102 struct {
	*fakePrompter
	defaults []string
}

func (r *recordedInputs0102) Input(prompt, def string) (string, error) {
	r.defaults = append(r.defaults, def)
	return r.fakePrompter.Input(prompt, def)
}

// TestLocalServerProviders_OllamaRow_0102 (DE43): the row's label, notes,
// place, endpoint and pre-fill, its default, two of them, [::1], and a
// Registry with no ollama.
func TestLocalServerProviders_OllamaRow_0102(t *testing.T) {
	t.Cleanup(probebound.Lengthen())
	b := builtins0102()
	run := func(t *testing.T, h *hosts0102, endpoints []string, existing Result, selects ...int) (Result, *recordedInputs0102, error) {
		t.Helper()
		o := declared0102(t, h, endpoints, llmprovider.ProviderOllama)
		o.Discover, o.Existing = false, existing
		f := &recordedInputs0102{fakePrompter: newFake(t, fakePrompter{selects: selects, inputs: []string{acceptDefault, "llama3"}})}
		res, err := ConfigureLLM(context.Background(), f, o)
		return res, f, err
	}
	t.Run("row and endpoint", func(t *testing.T) {
		h := strictHosts(t, map[string]portReply0066{"127.0.0.1:24551": ollama0102("qwen3:8b")})
		res, f, err := run(t, h, []string{"24551"}, Result{}, b)
		if err != nil || res.Provider != llmprovider.ProviderOllama || res.BaseURL != "http://127.0.0.1:24551" {
			t.Fatalf("Result %q %q, %v; want ollama at http://127.0.0.1:24551", res.Provider, res.BaseURL, err)
		}
		menu := f.seenSelectItems[0]
		if len(menu) != b+1 || menu[b].Label != "Ollama (127.0.0.1:24551)" || menu[b].Detail != "running on this machine, 1 model" {
			t.Errorf("menu tail %+v; want the Ollama row with its notes after the %d built-ins", menu[b:], b)
		}
		if f.defaults[0] != "http://127.0.0.1:24551" {
			t.Errorf("endpoint question default %q; want the server's root", f.defaults[0])
		}
		// Built from the Result as the wizard's doc says.
		if _, err := llmprovider.ResolveOptions(llmprovider.ProviderOllama, []llmprovider.Option{llmprovider.WithBaseURL(res.BaseURL)}); err != nil {
			t.Errorf("WithBaseURL(%q): %v", res.BaseURL, err)
		}
	})
	t.Run("pre-fill", func(t *testing.T) {
		h := strictHosts(t, map[string]portReply0066{"127.0.0.1:24551": ollama0102("m")})
		// Another port's saved endpoint is not the row's.
		_, f, _ := run(t, h, []string{"24551"}, Result{Provider: llmprovider.ProviderOllama, BaseURL: "http://127.0.0.1:24559"}, b)
		if f.defaults[0] != "http://127.0.0.1:24551" {
			t.Errorf("default %q; want the row's endpoint, not another port's saved one", f.defaults[0])
		}
		// The same host and port is.
		h = strictHosts(t, map[string]portReply0066{"127.0.0.1:24551": ollama0102("m")})
		_, f, _ = run(t, h, []string{"24551"}, Result{Provider: llmprovider.ProviderOllama, BaseURL: "http://127.0.0.1:24551/"}, b)
		if f.defaults[0] != "http://127.0.0.1:24551/" {
			t.Errorf("default %q; want the saved endpoint of the same host and port", f.defaults[0])
		}
	})
	t.Run("default row", func(t *testing.T) {
		for name, existing := range map[string]Result{
			"saved ollama at the row": {Provider: llmprovider.ProviderOllama, BaseURL: "http://127.0.0.1:24551"},
			"saved local-<port>":      {Provider: "local-24551"},
		} {
			h := strictHosts(t, map[string]portReply0066{"127.0.0.1:24551": ollama0102("m")})
			_, f, _ := run(t, h, []string{"24551"}, existing, b)
			if f.seenSelectDefault[0] != b {
				t.Errorf("%s: default index %d; want the Ollama row, %d", name, f.seenSelectDefault[0], b)
			}
		}
	})
	t.Run("two rows in list order", func(t *testing.T) {
		h := strictHosts(t, map[string]portReply0066{"127.0.0.1:24552": ollama0102("m"), "127.0.0.1:24553": ollama0102("m")})
		menu, _ := menu0102(t, declared0102(t, h, []string{"24553", "24552"}, llmprovider.ProviderOllama))
		got := labelsOf0102(menu[b:])
		if want := []string{"Ollama (127.0.0.1:24553)", "Ollama (127.0.0.1:24552)"}; !slices.Equal(got, want) {
			t.Errorf("rows after the built-ins %q; want %q", got, want)
		}
	})
	t.Run("ipv6", func(t *testing.T) {
		h := strictHosts(t, map[string]portReply0066{"[::1]:24554": ollama0102("m")})
		res, f, err := run(t, h, []string{"[::1]:24554"}, Result{}, b)
		if err != nil || res.BaseURL != "http://[::1]:24554" || f.defaults[0] != "http://[::1]:24554" {
			t.Errorf("Result %q, default %q, %v; want http://[::1]:24554", res.BaseURL, f.defaults, err)
		}
	})
	t.Run("no ollama in the Registry", func(t *testing.T) {
		reg := llmprovider.NewRegistry()
		for _, d := range providers.Default().Descriptors() {
			if d.ID == llmprovider.ProviderOllama {
				continue
			}
			if err := reg.Register(d, func(opts ...llmprovider.Option) (llmprovider.Provider, error) {
				return providers.Default().New(d.ID, opts...)
			}); err != nil {
				t.Fatal(err)
			}
		}
		h := strictHosts(t, map[string]portReply0066{"127.0.0.1:24555": ollama0102("m")})
		o := declared0102(t, h, []string{"24555"}, llmprovider.ProviderOllama, chatcompat.Family)
		o.Registry = reg
		menu, _ := menu0102(t, o)
		c, _ := row0102(t, menu, "Chat Completions server (127.0.0.1:24555)")
		if c.Unavailable != "" || hasRow0102(menu, "Ollama (127.0.0.1:24555)") {
			t.Errorf("menu %q; want a local row, since ollama cannot be built here", labelsOf0102(menu))
		}
	})
}

// TestLocalServerProviders_Candidates_0102 (DE44): each declaration against
// an identified Ollama and a plain server: the row, or the reason.
func TestLocalServerProviders_Candidates_0102(t *testing.T) {
	t.Cleanup(probebound.Lengthen())
	const olla, plain = "127.0.0.1:24561", "127.0.0.1:24562"
	cases := []struct {
		name       string
		decl       []llmprovider.ProviderID
		ollamaRow  string // the label of the identified Ollama's row
		ollamaWhy  string // its Unavailable
		plainWhy   string
		plainLabel string
	}{
		{"ollama", []llmprovider.ProviderID{llmprovider.ProviderOllama}, "Ollama (" + olla + ")", "", reasonChat0102, "Chat Completions server (" + plain + ")"},
		{"family", []llmprovider.ProviderID{chatcompat.Family}, "Chat Completions server (" + olla + ")", "", "", "Chat Completions server (" + plain + ")"},
		{"both", []llmprovider.ProviderID{llmprovider.ProviderOllama, chatcompat.Family}, "Ollama (" + olla + ")", "", "", "Chat Completions server (" + plain + ")"},
		{"neither", []llmprovider.ProviderID{llmprovider.ProviderClaude}, "Ollama (" + olla + ")", reasonOllama0102, reasonChat0102, "Chat Completions server (" + plain + ")"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			h := strictHosts(t, map[string]portReply0066{"127.0.0.1:24561": ollama0102("qwen3:8b"), "127.0.0.1:24562": plain0102("m", "n")})
			menu, _ := menu0102(t, declared0102(t, h, []string{"24561", "24562"}, c.decl...))
			o, _ := row0102(t, menu, c.ollamaRow)
			p, _ := row0102(t, menu, c.plainLabel)
			if o.Unavailable != c.ollamaWhy || p.Unavailable != c.plainWhy {
				t.Errorf("Unavailable: Ollama %q, plain %q; want %q and %q", o.Unavailable, p.Unavailable, c.ollamaWhy, c.plainWhy)
			}
			if c.plainWhy != "" {
				if want := "running on this machine, 2 models; unsupported: " + c.plainWhy; p.Detail != want {
					t.Errorf("plain Detail %q; want %q", p.Detail, want)
				}
			}
			if c.ollamaWhy != "" {
				if want := "running on this machine, 1 model; unsupported: " + c.ollamaWhy; o.Detail != want {
					t.Errorf("Ollama Detail %q; want %q", o.Detail, want)
				}
			}
		})
	}
}

// TestLocalServerProviders_DetailCarriesReason_0102 (DE47): a Prompter that
// knows nothing of Choice.Unavailable still shows the reason, in the detail.
func TestLocalServerProviders_DetailCarriesReason_0102(t *testing.T) {
	t.Cleanup(probebound.Lengthen())
	h := strictHosts(t, map[string]portReply0066{"127.0.0.1:24571": plain0102("m")})
	_, f := menu0102(t, declared0102(t, h, []string{"24571"}, llmprovider.ProviderOllama))
	var shown []string
	for _, c := range f.seenSelectItems[0] {
		shown = append(shown, c.Label+" "+c.Detail)
	}
	if !slices.ContainsFunc(shown, func(s string) bool { return strings.Contains(s, "; unsupported: "+reasonChat0102) }) {
		t.Errorf("rows %q; want a detail ending with the reason", shown)
	}
}

// TestLocalServerProviders_Enforced_0102 (DE45): a Prompter that ignores
// Choice.Unavailable cannot make the wizard return an unavailable server.
func TestLocalServerProviders_Enforced_0102(t *testing.T) {
	t.Cleanup(probebound.Lengthen())
	b := builtins0102()
	servers := func(t *testing.T) *hosts0102 {
		// The Ollama is the first found row, the plain server, unavailable, the second.
		return strictHosts(t, map[string]portReply0066{"127.0.0.1:24582": ollama0102("m"), "127.0.0.1:24581": plain0102("m")})
	}
	endpoints := []string{"24581", "24582"}
	t.Run("asks again", func(t *testing.T) {
		o := declared0102(t, servers(t), endpoints, llmprovider.ProviderOllama)
		o.Discover = false
		f := newFake(t, fakePrompter{selects: []int{b + 1, b}, inputs: []string{acceptDefault, "llama3"}})
		res, err := ConfigureLLM(context.Background(), f, o)
		if err != nil || res.Provider != llmprovider.ProviderOllama {
			t.Fatalf("Result %q, %v; want the available row's", res.Provider, err)
		}
		want := "Chat Completions server (127.0.0.1:24581) cannot be chosen: " + reasonChat0102
		if len(f.seenSelect) != 2 || countContaining(f.seenNotify, want) != 1 {
			t.Errorf("selects %d, notices %q; want two Selects and %q once", len(f.seenSelect), f.seenNotify, want)
		}
	})
	t.Run("third answer", func(t *testing.T) {
		o := declared0102(t, servers(t), endpoints, llmprovider.ProviderOllama)
		f := newFake(t, fakePrompter{selects: []int{b + 1, b + 1, b + 1}})
		res, err := ConfigureLLM(context.Background(), f, o)
		if err == nil || res.Provider != "" || !strings.Contains(err.Error(), "Choose an LLM provider:") {
			t.Errorf("Result %q, %v; want a plain error naming the menu and no Result", res.Provider, err)
		}
		if len(f.seenSelect) != 3 || countContaining(f.seenNotify, "cannot be chosen") != 2 {
			t.Errorf("selects %d, notices %q; want three Selects and two notices", len(f.seenSelect), f.seenNotify)
		}
	})
	t.Run("default is never unavailable", func(t *testing.T) {
		o := declared0102(t, servers(t), endpoints, llmprovider.ProviderOllama)
		o.Existing = Result{Provider: "local-24581"}
		f := newFake(t, fakePrompter{})
		_, _ = ConfigureLLM(context.Background(), f, o)
		if len(f.seenSelectDefault) == 0 || f.seenSelectDefault[0] != 0 {
			t.Errorf("defaults %v; want the first available row, 0", f.seenSelectDefault)
		}
	})
}

// TestLocalServerProviders_SavedUnavailableDefault_0102 (DE60): a saved
// server now unavailable is warned of, and the default answer takes the first
// available row.
func TestLocalServerProviders_SavedUnavailableDefault_0102(t *testing.T) {
	t.Cleanup(probebound.Lengthen())
	// A Registry of Ollama alone, so the first available row is the
	// Registry's, at the descriptor's own endpoint.
	reg := llmprovider.NewRegistry()
	d, _ := providers.Default().Descriptor(llmprovider.ProviderOllama)
	if err := reg.Register(d, func(opts ...llmprovider.Option) (llmprovider.Provider, error) {
		return providers.Default().New(llmprovider.ProviderOllama, opts...)
	}); err != nil {
		t.Fatal(err)
	}
	setup := func(t *testing.T) Options {
		h := strictHosts(t, map[string]portReply0066{
			"127.0.0.1:24591": plain0102("m"), "localhost:11434": server0102(body0102(http.StatusNotFound, `{}`), version0102("0.13.1"))})
		o := declared0102(t, h, []string{"24591"}, llmprovider.ProviderOllama)
		o.Registry, o.Discover, o.Existing = reg, false, Result{Provider: "local-24591"}
		return o
	}
	notice := "Chat Completions server (127.0.0.1:24591) (saved) cannot be chosen: " + reasonChat0102 + "; the default is " + d.Label
	t.Run("scripted default", func(t *testing.T) {
		f := newFake(t, fakePrompter{selects: []int{0}, inputs: []string{acceptDefault, "llama3"}})
		res, err := ConfigureLLM(context.Background(), f, setup(t))
		if err != nil || res.Provider != llmprovider.ProviderOllama || f.seenSelectDefault[0] != 0 {
			t.Fatalf("Result %q, default %v, %v; want the first available row", res.Provider, f.seenSelectDefault, err)
		}
		if countContaining(f.seenNotify, notice) != 1 {
			t.Errorf("notices %q; want %q once", f.seenNotify, notice)
		}
	})
	t.Run("text prompter on an empty line", func(t *testing.T) {
		p, out := pipePrompter(t, "\n\nllama3\n")
		res, err := ConfigureLLM(context.Background(), p, setup(t))
		if err != nil || res.Provider != llmprovider.ProviderOllama {
			t.Fatalf("Result %q, %v; want the first available row", res.Provider, err)
		}
		if !strings.Contains(out.String(), "warning: "+notice) {
			t.Errorf("output %q; want the warning %q", out.String(), notice)
		}
	})
}

// TestLocalServerProviders_AllUnsupported_0102 (DE50): every found server is
// listed unavailable and the Registry's rows stay selectable; a menu with no
// selectable row is a plain error before any Select.
func TestLocalServerProviders_AllUnsupported_0102(t *testing.T) {
	t.Cleanup(probebound.Lengthen())
	servers := func(t *testing.T) *hosts0102 {
		return strictHosts(t, map[string]portReply0066{"127.0.0.1:24601": plain0102("m"), "127.0.0.1:24602": plain0102("m")})
	}
	endpoints := []string{"24601", "24602"}
	t.Run("registry rows stay", func(t *testing.T) {
		menu, _ := menu0102(t, declared0102(t, servers(t), endpoints, llmprovider.ProviderOllama))
		if len(menu) != builtins0102()+2 {
			t.Fatalf("menu %q; want the built-ins and the two servers", labelsOf0102(menu))
		}
		for i, c := range menu {
			if (c.Unavailable != "") != (i >= builtins0102()) {
				t.Errorf("row %d %q: Unavailable %q; want only the two found servers' rows unavailable", i, c.Label, c.Unavailable)
			}
		}
	})
	t.Run("none selectable", func(t *testing.T) {
		o := declared0102(t, servers(t), endpoints, llmprovider.ProviderOllama)
		o.Providers = []llmprovider.ProviderID{"local-24601", "local-24602"}
		for name, run := range map[string]func(*fakePrompter) error{
			"ConfigureLLM": func(f *fakePrompter) error { _, err := ConfigureLLM(context.Background(), f, o); return err },
			"ResolveCredential": func(f *fakePrompter) error {
				_, _, err := ResolveCredential(context.Background(), f, o, "")
				return err
			},
		} {
			f := newFake(t, fakePrompter{})
			err := run(f)
			if err == nil || !strings.Contains(err.Error(), "wizard: no provider in the menu can be chosen") || len(f.seenSelect) != 0 {
				t.Errorf("%s: %v, selects %q; want the plain error and no Select", name, err, f.seenSelect)
			}
			if countContaining(f.seenNotify, "left out of the menu") != 0 {
				t.Errorf("%s: notices %q; an unavailable server is not left out of the menu", name, f.seenNotify)
			}
		}
	})
}

// TestLocalServerProviders_Grammar_0102 (DE51, DE21, DE20, DE36): the probe
// goes to the server's own canonical address; only found servers, and the
// first of a port, are probed; a caller's own local-<port> is neither probed
// nor offered again.
func TestLocalServerProviders_Grammar_0102(t *testing.T) {
	t.Cleanup(probebound.Lengthen())
	t.Run("ipv6", func(t *testing.T) {
		h := strictHosts(t, map[string]portReply0066{"[::1]:24611": ollama0102("m")})
		menu, _ := menu0102(t, declared0102(t, h, []string{"[0:0:0:0:0:0:0:1]:24611"}, llmprovider.ProviderOllama))
		if !hasRow0102(menu, "Ollama ([::1]:24611)") {
			t.Errorf("menu %q; want the Ollama at [::1]", labelsOf0102(menu))
		}
		if got := versionRequests0102(h.requests()); !slices.Equal(got, []string{"[::1]:24611 /api/version"}) {
			t.Errorf("probes %q; want [::1]:24611 once", got)
		}
	})
	t.Run("a refused endpoint is not probed", func(t *testing.T) {
		h := strictHosts(t, map[string]portReply0066{"127.0.0.1:24612": ollama0102("m")})
		h.refuse["127.0.0.1:24613"] = true
		menu0102(t, declared0102(t, h, []string{"24612", "24613"}, llmprovider.ProviderOllama))
		if got := versionRequests0102(h.requests()); !slices.Equal(got, []string{"127.0.0.1:24612 /api/version"}) {
			t.Errorf("probes %q; want the found server's alone", got)
		}
	})
	t.Run("one port twice", func(t *testing.T) {
		h := strictHosts(t, map[string]portReply0066{"127.0.0.1:24614": ollama0102("m"), "[::1]:24614": ollama0102("m")})
		menu, _ := menu0102(t, declared0102(t, h, []string{"127.0.0.1:24614", "[::1]:24614"}, llmprovider.ProviderOllama))
		if got := versionRequests0102(h.requests()); !slices.Equal(got, []string{"127.0.0.1:24614 /api/version"}) {
			t.Errorf("probes %q; want the first in list order alone", got)
		}
		if hasRow0102(menu, "Ollama ([::1]:24614)") || !hasRow0102(menu, "Ollama (127.0.0.1:24614)") {
			t.Errorf("menu %q; want the first offered, not the second", labelsOf0102(menu))
		}
	})
	t.Run("from the variable", func(t *testing.T) {
		h := strictHosts(t, map[string]portReply0066{"127.0.0.1:24615": ollama0102("m")})
		o := declared0102(t, h, nil, llmprovider.ProviderOllama)
		o.LookupEnv = (&reader0102{t: t, value: "24615"}).get
		menu, _ := menu0102(t, o)
		if !hasRow0102(menu, "Ollama (127.0.0.1:24615)") {
			t.Errorf("menu %q; want the server the variable named", labelsOf0102(menu))
		}
	})
	t.Run("the caller's own id", func(t *testing.T) {
		reg := llmprovider.NewRegistry()
		for _, d := range providers.Default().Descriptors() {
			if err := reg.Register(d, func(opts ...llmprovider.Option) (llmprovider.Provider, error) {
				return providers.Default().New(d.ID, opts...)
			}); err != nil {
				t.Fatal(err)
			}
		}
		own := chatcompat.Descriptor("local-24616", "My own server")
		if err := reg.Register(own, func(opts ...llmprovider.Option) (llmprovider.Provider, error) {
			return chatcompat.New(append(opts, chatcompat.WithID("local-24616"))...)
		}); err != nil {
			t.Fatal(err)
		}
		h := strictHosts(t, map[string]portReply0066{"127.0.0.1:24616": ollama0102("m")})
		o := declared0102(t, h, []string{"24616"}, llmprovider.ProviderOllama, chatcompat.Family)
		o.Registry = reg
		menu, _ := menu0102(t, o)
		if got := versionRequests0102(h.requests()); len(got) != 0 {
			t.Errorf("probes %q; want none for a server whose id the caller registered", got)
		}
		if n := len(menu) - len(providers.Default().Descriptors()); n != 1 || !hasRow0102(menu, "My own server") {
			t.Errorf("menu %q; want the caller's row alone", labelsOf0102(menu))
		}
	})
}

// TestLocalServerProviders_RegistryPortNotOllama_0102 (DE57): under a
// declaration the server on the Registry's local port is probed too.
func TestLocalServerProviders_RegistryPortNotOllama_0102(t *testing.T) {
	t.Cleanup(probebound.Lengthen())
	const label = "Chat Completions server (127.0.0.1:11434)"
	t.Run("not Ollama, listed", func(t *testing.T) {
		h := strictHosts(t, map[string]portReply0066{"127.0.0.1:11434": plain0102("m")})
		menu, _ := menu0102(t, declared0102(t, h, []string{"11434"}, llmprovider.ProviderOllama))
		if c, _ := row0102(t, menu, label); c.Unavailable != reasonChat0102 {
			t.Errorf("Unavailable %q; want %q", c.Unavailable, reasonChat0102)
		}
		if !hasRow0102(menu, "Ollama (local)") {
			t.Errorf("menu %q; the Registry's Ollama row stays", labelsOf0102(menu))
		}
		if got := versionRequests0102(h.requests()); !slices.Equal(got, []string{"127.0.0.1:11434 /api/version"}) {
			t.Errorf("probes %q; want the port probed", got)
		}
		h2 := strictHosts(t, map[string]portReply0066{"127.0.0.1:11434": plain0102("m")})
		menu, _ = menu0102(t, declared0102(t, h2, []string{"11434"}, llmprovider.ProviderOllama, chatcompat.Family))
		if c, _ := row0102(t, menu, label); c.Unavailable != "" {
			t.Errorf("with Family declared Unavailable %q; want a selectable local-11434", c.Unavailable)
		}
	})
	t.Run("Ollama, skipped", func(t *testing.T) {
		h := strictHosts(t, map[string]portReply0066{"127.0.0.1:11434": ollama0102("llama3.2:latest")})
		menu, _ := menu0102(t, declared0102(t, h, []string{"11434"}, llmprovider.ProviderOllama, chatcompat.Family))
		if len(menu) != builtins0102() {
			t.Errorf("menu %q; want the Registry's rows alone", labelsOf0102(menu))
		}
		if got := versionRequests0102(h.requests()); !slices.Equal(got, []string{"127.0.0.1:11434 /api/version"}) {
			t.Errorf("probes %q; want the port probed", got)
		}
	})
	t.Run("undeclared, skipped, no probe", func(t *testing.T) {
		h := strictHosts(t, map[string]portReply0066{"127.0.0.1:11434": plain0102("m")})
		menu, _ := menu0102(t, declared0102(t, h, []string{"11434"}))
		if len(menu) != builtins0102() || len(versionRequests0102(h.requests())) != 0 {
			t.Errorf("menu %q, probes %q; want today's skip and no probe", labelsOf0102(menu), versionRequests0102(h.requests()))
		}
	})
}

// TestLocalServerProviders_ResolveByID_0102 (DE52, DE35): ResolveCredential
// with a found server's id.
func TestLocalServerProviders_ResolveByID_0102(t *testing.T) {
	t.Cleanup(probebound.Lengthen())
	servers := func(t *testing.T) *hosts0102 {
		return strictHosts(t, map[string]portReply0066{"127.0.0.1:24621": ollama0102("m1", "m2")})
	}
	t.Run("an Ollama's id with Family declared", func(t *testing.T) {
		o := declared0102(t, servers(t), []string{"24621"}, llmprovider.ProviderOllama, chatcompat.Family)
		f := newFake(t, fakePrompter{inputs: []string{acceptDefault}})
		res, _, err := ResolveCredential(context.Background(), f, o, "local-24621")
		if err != nil || res.Provider != "local-24621" || res.BaseURL != "http://127.0.0.1:24621/v1" {
			t.Errorf("Result %q %q, %v; want local-24621 as a Chat Completions server, whatever the probe says", res.Provider, res.BaseURL, err)
		}
	})
	t.Run("without Family", func(t *testing.T) {
		o := declared0102(t, servers(t), []string{"24621"}, llmprovider.ProviderOllama)
		_, _, err := ResolveCredential(context.Background(), newFake(t, fakePrompter{}), o, "local-24621")
		const want = "wizard: provider local-24621 is unavailable: " + reasonChat0102
		if !errors.Is(err, llmprovider.ErrInvalidProvider) || err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("err = %v; want ErrInvalidProvider with %q", err, want)
		}
	})
	t.Run("no server found", func(t *testing.T) {
		o := declared0102(t, servers(t), []string{"24621"}, llmprovider.ProviderOllama, chatcompat.Family)
		_, _, err := ResolveCredential(context.Background(), newFake(t, fakePrompter{}), o, "local-24699")
		if !errors.Is(err, llmprovider.ErrInvalidProvider) || strings.Contains(err.Error(), "is unavailable") {
			t.Errorf("err = %v; want DE38's plain ErrInvalidProvider", err)
		}
	})
}

// barrier0102 holds each probe until every one has arrived. The last
// arrival closes all; a held probe also ends on a bounded wait, which only
// ends a broken run (0102-MADR DE19, DE53). The test reads all with one
// non-blocking receive, never in a select against the run's return.
type barrier0102 struct {
	total   int32
	arrived atomic.Int32
	// broken counts the probes that were let go by the bounded wait or by
	// their context, not by the barrier: a probe made while the others had
	// not yet been sent.
	broken atomic.Int32
	all    chan struct{}
}

func newBarrier0102(total int) *barrier0102 {
	return &barrier0102{total: int32(total), all: make(chan struct{})}
}

func (b *barrier0102) arrive(ctx context.Context) {
	if b.arrived.Add(1) == b.total {
		close(b.all)
		return
	}
	timer := time.NewTimer(10 * time.Second)
	defer timer.Stop()
	select {
	case <-b.all:
	case <-ctx.Done():
		b.letGo()
	case <-timer.C:
		b.letGo()
	}
}

// letGo counts a probe let go without the barrier. all is read again first:
// select picks at random when it and the context, or the timer, are both
// ready, and a probe the barrier has released is not broken.
func (b *barrier0102) letGo() {
	select {
	case <-b.all:
	default:
		b.broken.Add(1)
	}
}

// TestLocalServerProviders_ProbesAtOnce_0102 (DE53): the probes of one run
// go at once.
func TestLocalServerProviders_ProbesAtOnce_0102(t *testing.T) {
	t.Cleanup(probebound.Lengthen())
	b := newBarrier0102(3)
	h := strictHosts(t, map[string]portReply0066{
		"127.0.0.1:24631": ollama0102("m"), "127.0.0.1:24632": ollama0102("m"), "127.0.0.1:24633": ollama0102("m")})
	h.check = func(r *http.Request) {
		if r.URL.Path == "/api/version" {
			b.arrive(r.Context())
		}
	}
	menu, _ := menu0102(t, declared0102(t, h, []string{"24631", "24632", "24633"}, llmprovider.ProviderOllama))
	// The barrier is read, never raced against the run's return (the lesson
	// of cfd563c): met means every probe was released by the last arrival.
	select {
	case <-b.all:
		if n := b.broken.Load(); n != 0 {
			t.Errorf("barrier not met: %d of 3 probes were held until the bounded wait ended; the probes were not sent at once", n)
		}
	default:
		t.Errorf("barrier not met: %d of 3", b.arrived.Load())
	}
	if len(menu) != builtins0102()+3 {
		t.Errorf("menu %q; want the three Ollama rows", labelsOf0102(menu))
	}
}

// endable0102 is a context that a test ends, with the one error it names.
type endable0102 struct {
	context.Context
	mu   sync.Mutex
	err  error
	done chan struct{}
}

func newEndable0102() *endable0102 {
	return &endable0102{Context: context.Background(), done: make(chan struct{})}
}

func (c *endable0102) Done() <-chan struct{} { return c.done }

func (c *endable0102) Err() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.err
}

func (c *endable0102) end(err error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.err == nil {
		c.err = err
		close(c.done)
	}
}

// TestLocalServerProviders_EndedContext_0102 (DE53, DE59): a run context
// that ends while the probes are held is the run's error, each kind keeping
// its own, and no menu is shown.
func TestLocalServerProviders_EndedContext_0102(t *testing.T) {
	t.Cleanup(probebound.Lengthen())
	for _, c := range []struct {
		name       string
		end, other error
	}{{"cancel", context.Canceled, context.DeadlineExceeded}, {"deadline_passed", context.DeadlineExceeded, context.Canceled}} {
		t.Run(c.name, func(t *testing.T) {
			ctx := newEndable0102()
			h := strictHosts(t, map[string]portReply0066{"127.0.0.1:24641": ollama0102("m")})
			var once sync.Once
			h.check = func(r *http.Request) {
				if r.URL.Path == "/api/version" {
					once.Do(func() { ctx.end(c.end) })
				}
			}
			f := newFake(t, fakePrompter{})
			_, err := ConfigureLLM(ctx, f, declared0102(t, h, []string{"24641"}, llmprovider.ProviderOllama))
			if !errors.Is(err, c.end) || errors.Is(err, c.other) {
				t.Errorf("err = %v; want %v and not %v", err, c.end, c.other)
			}
			if len(f.seenSelect) != 0 || len(f.seenInput) != 0 {
				t.Errorf("selects %q, inputs %q; want nothing asked", f.seenSelect, f.seenInput)
			}
		})
	}
}

// TestLocalServerProviders_BadIdentity_0102 (DE42, R23): an identity no
// request could carry ends a declared run with ErrInvalidRequest before any
// request, since the probe would send it.
func TestLocalServerProviders_BadIdentity_0102(t *testing.T) {
	h := strictHosts(t, map[string]portReply0066{"127.0.0.1:24661": ollama0102("m")})
	o := declared0102(t, h, []string{"24661"}, llmprovider.ProviderOllama)
	o.Identity = auth.Identity{Name: "bad\nname"}
	f := newFake(t, fakePrompter{})
	_, err := ConfigureLLM(context.Background(), f, o)
	if !errors.Is(err, llmprovider.ErrInvalidRequest) || len(h.requests()) != 0 || len(f.seenSelect) != 0 {
		t.Errorf("err = %v, requests %q, selects %q; want ErrInvalidRequest and nothing asked", err, h.requests(), f.seenSelect)
	}
}

// TestLocalServerProviders_TextPrompterRun_0102 is the unavailable row
// through a TextPrompter, end to end: its marker is printed and its number
// refused (DE46's rendering is TestTextPrompter_Unavailable_0102).
func TestLocalServerProviders_TextPrompterRun_0102(t *testing.T) {
	t.Cleanup(probebound.Lengthen())
	h := strictHosts(t, map[string]portReply0066{"127.0.0.1:24651": plain0102("m")})
	o := declared0102(t, h, []string{"24651"}, llmprovider.ProviderOllama)
	var out bytes.Buffer
	p := &TextPrompter{In: strings.NewReader(fmt.Sprintf("%d\n", builtins0102()+1)), Out: &out}
	_, _ = ConfigureLLM(context.Background(), p, o)
	if got := out.String(); !strings.Contains(got, "(unavailable)") ||
		!strings.Contains(got, fmt.Sprintf("choice %d is unavailable: %s", builtins0102()+1, reasonChat0102)) {
		t.Errorf("output %q; want the marker and the refusal", got)
	}
}

// registry0102 is the default Registry with a local provider of the caller's
// own, whose default endpoint is base.
func registry0102(t *testing.T, base string, local bool) *llmprovider.Registry {
	t.Helper()
	reg := llmprovider.NewRegistry()
	for _, d := range providers.Default().Descriptors() {
		if err := reg.Register(d, func(opts ...llmprovider.Option) (llmprovider.Provider, error) {
			return providers.Default().New(d.ID, opts...)
		}); err != nil {
			t.Fatal(err)
		}
	}
	own := chatcompat.Descriptor("my-local", "My local provider")
	own.DefaultBaseURL, own.IsLocal = base, local
	if err := reg.Register(own, func(opts ...llmprovider.Option) (llmprovider.Provider, error) {
		return chatcompat.New(append(opts, chatcompat.WithID("my-local"))...)
	}); err != nil {
		t.Fatal(err)
	}
	return reg
}

// TestLocalServerProviders_KnownPort_0102 (DE66): under a declaration a server
// on the port of a local provider the caller registered is neither probed nor
// listed again.
func TestLocalServerProviders_KnownPort_0102(t *testing.T) {
	t.Cleanup(probebound.Lengthen())
	const held, other = "127.0.0.1:24621", "127.0.0.1:24622"
	const otherLabel = "Chat Completions server (127.0.0.1:24622)"
	both := []llmprovider.ProviderID{llmprovider.ProviderOllama, chatcompat.Family}
	for name, reply := range map[string]portReply0066{"ollama": ollama0102("m"), "plain": plain0102("m")} {
		t.Run(name, func(t *testing.T) {
			h := strictHosts(t, map[string]portReply0066{held: reply, other: plain0102("m")})
			o := declared0102(t, h, []string{"24621", "24622"}, both...)
			o.Registry = registry0102(t, "http://localhost:24621/v1", true)
			menu, _ := menu0102(t, o)
			for _, label := range []string{"Chat Completions server (127.0.0.1:24621)", "Ollama (127.0.0.1:24621)"} {
				if hasRow0102(menu, label) {
					t.Errorf("menu %q; %q is the caller's provider, listed twice", labelsOf0102(menu), label)
				}
			}
			if !hasRow0102(menu, "My local provider") || !hasRow0102(menu, otherLabel) {
				t.Errorf("menu %q; want the caller's row and the other server", labelsOf0102(menu))
			}
			if got := versionRequests0102(h.requests()); !slices.Equal(got, []string{other + " /api/version"}) {
				t.Errorf("probes %q; want the other server's alone", got)
			}
		})
	}
	t.Run("left out of Providers", func(t *testing.T) {
		h := strictHosts(t, map[string]portReply0066{held: plain0102("m")})
		o := declared0102(t, h, []string{"24621"}, both...)
		o.Registry = registry0102(t, "http://127.0.0.1:24621/v1", true)
		o.Providers = []llmprovider.ProviderID{llmprovider.ProviderOpenAI}
		menu, _ := menu0102(t, o)
		if len(menu) != 1 || len(versionRequests0102(h.requests())) != 0 {
			t.Errorf("menu %q, probes %q; want the one provider and no probe", labelsOf0102(menu), versionRequests0102(h.requests()))
		}
	})
	t.Run("not local holds no port", func(t *testing.T) {
		h := strictHosts(t, map[string]portReply0066{held: plain0102("m")})
		o := declared0102(t, h, []string{"24621"}, both...)
		o.Registry = registry0102(t, "http://127.0.0.1:24621/v1", false)
		menu, _ := menu0102(t, o)
		if !hasRow0102(menu, "Chat Completions server (127.0.0.1:24621)") {
			t.Errorf("menu %q; want the server listed", labelsOf0102(menu))
		}
	})
	t.Run("shared with ollama", func(t *testing.T) {
		h := strictHosts(t, map[string]portReply0066{"127.0.0.1:11434": plain0102("m")})
		o := declared0102(t, h, []string{"11434"}, both...)
		o.Registry = registry0102(t, "http://127.0.0.1:11434/v1", true)
		menu, _ := menu0102(t, o)
		if hasRow0102(menu, "Chat Completions server (127.0.0.1:11434)") || len(versionRequests0102(h.requests())) != 0 {
			t.Errorf("menu %q, probes %q; want the port held by the caller's provider", labelsOf0102(menu), versionRequests0102(h.requests()))
		}
	})
	t.Run("by id", func(t *testing.T) {
		h := strictHosts(t, map[string]portReply0066{held: plain0102("m")})
		o := declared0102(t, h, []string{"24621"}, both...)
		o.Registry = registry0102(t, "http://127.0.0.1:24621/v1", true)
		f := newFake(t, fakePrompter{})
		_, _, err := ResolveCredential(context.Background(), f, o, "local-24621")
		if !errors.Is(err, llmprovider.ErrInvalidProvider) || len(f.seenSelect) != 0 {
			t.Errorf("ResolveCredential: %v, selects %q; want ErrInvalidProvider and none", err, f.seenSelect)
		}
	})
}

// TestLocalServerProviders_ProvidersWithoutOllama_0102 (DE67): no found server
// is offered as provider ollama when Options.Providers leaves ollama out.
func TestLocalServerProviders_ProvidersWithoutOllama_0102(t *testing.T) {
	t.Cleanup(probebound.Lengthen())
	const olla, local = "Ollama (127.0.0.1:24631)", "Chat Completions server (127.0.0.1:24631)"
	run := func(t *testing.T, allow []llmprovider.ProviderID, decl ...llmprovider.ProviderID) []Choice {
		t.Helper()
		h := strictHosts(t, map[string]portReply0066{"127.0.0.1:24631": ollama0102("m")})
		o := declared0102(t, h, []string{"24631"}, decl...)
		o.Providers = allow
		menu, _ := menu0102(t, o)
		return menu
	}
	without := []llmprovider.ProviderID{llmprovider.ProviderOpenAI}
	t.Run("ollama alone declared", func(t *testing.T) {
		menu := run(t, without, llmprovider.ProviderOllama)
		if c, _ := row0102(t, menu, olla); c.Unavailable != reasonOff0102 {
			t.Errorf("Unavailable %q; want %q, not an ollama row", c.Unavailable, reasonOff0102)
		}
	})
	t.Run("family too", func(t *testing.T) {
		menu := run(t, without, llmprovider.ProviderOllama, chatcompat.Family)
		if hasRow0102(menu, olla) {
			t.Errorf("menu %q; want no ollama row", labelsOf0102(menu))
		}
		if c, _ := row0102(t, menu, local); c.Unavailable != "" {
			t.Errorf("the local row is unavailable (%q)", c.Unavailable)
		}
	})
	for name, allow := range map[string][]llmprovider.ProviderID{
		"ollama allowed": {llmprovider.ProviderOpenAI, llmprovider.ProviderOllama},
		"unset":          nil,
		"empty":          {},
	} {
		t.Run(name, func(t *testing.T) {
			menu := run(t, allow, llmprovider.ProviderOllama, chatcompat.Family)
			if c, _ := row0102(t, menu, olla); c.Unavailable != "" || hasRow0102(menu, local) {
				t.Errorf("menu %q; want the ollama row alone", labelsOf0102(menu))
			}
		})
	}
}
