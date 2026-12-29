package wizard

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"slices"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/maccavelli/go-llmprovider-sdk/internal/probebound"
	"github.com/maccavelli/go-llmprovider-sdk/llmprovider"
	"github.com/maccavelli/go-llmprovider-sdk/llmprovider/providers"
	"github.com/maccavelli/go-llmprovider-sdk/llmprovider/providers/chatcompat"
)

// 0102-PLAN Phase 1: the wizard's Options.LocalServerEndpoints (0102-MADR
// DE2, DE4, DE13 to DE16, DE21, DE22, DE25, DE34, DE35, DE38, DE56). No test
// here dials a port: hosts0102 answers by host and port (DE26).

// envDiscovery0102 is the variable DiscoveryEndpointsFromEnv reads.
const envDiscovery0102 = "LLMPROVIDER_DISCOVERY_ENDPOINTS"

// hosts0102 is a transport that answers by the request's host and port
// ("127.0.0.1:1234", "[::1]:1234") and dials nothing. A host in refuse is
// named and refused; any other host it does not answer is refused, and,
// when strict, fails t, naming its port (0102-MADR DE26). It records each
// request as "host path".
type hosts0102 struct {
	t      *testing.T
	strict bool
	answer map[string]portReply0066
	refuse map[string]bool
	// check, when set, sees each answered request first.
	check func(*http.Request)

	mu   sync.Mutex
	seen []string
}

func (h *hosts0102) RoundTrip(r *http.Request) (*http.Response, error) {
	h.mu.Lock()
	h.seen = append(h.seen, r.URL.Host+" "+r.URL.Path)
	h.mu.Unlock()
	reply, ok := h.answer[r.URL.Host]
	if !ok {
		if h.strict && !h.refuse[r.URL.Host] {
			h.t.Errorf("guard: a request to port %s (%s), which the test did not name", r.URL.Port(), r.URL.Host)
		}
		return nil, &net.OpError{Op: "dial", Net: "tcp", Err: syscall.ECONNREFUSED}
	}
	if h.check != nil {
		h.check(r)
	}
	if err := r.Context().Err(); err != nil {
		return nil, err
	}
	status, body := reply(r)
	return &http.Response{StatusCode: status, Header: http.Header{"Content-Type": {"application/json"}},
		Body: io.NopCloser(strings.NewReader(body)), Request: r}, nil
}

func (h *hosts0102) requests() []string {
	h.mu.Lock()
	defer h.mu.Unlock()
	return slices.Clone(h.seen)
}

// defaults0102 are the seven default request hosts, in C1's order.
var defaults0102 = []string{"127.0.0.1:11434", "127.0.0.1:9931", "127.0.0.1:8080", "127.0.0.1:8000",
	"127.0.0.1:1337", "127.0.0.1:5001", "127.0.0.1:1234"}

// strictHosts is a strict hosts0102 that answers answer and refuses the
// seven defaults, named.
func strictHosts(t *testing.T, answer map[string]portReply0066) *hosts0102 {
	refuse := map[string]bool{}
	for _, h := range defaults0102 {
		refuse[h] = true
	}
	return &hosts0102{t: t, strict: true, answer: answer, refuse: refuse}
}

// endpointOptions0102 is a LocalServers run over h, off models.dev, in t's
// own cache.
func endpointOptions0102(t *testing.T, h *hosts0102) Options {
	return Options{LocalServers: true, Discover: true, HTTPClient: &http.Client{Transport: h},
		ProviderOptions: []llmprovider.Option{testCache(t)}}
}

// reader0102 is a LookupEnv holding only the discovery variable. With
// refuse set, it fails t when asked for that variable.
type reader0102 struct {
	t      *testing.T
	value  string
	refuse bool
	mu     sync.Mutex
	asked  int
}

func (r *reader0102) get(name string) string {
	if name != envDiscovery0102 {
		return ""
	}
	r.mu.Lock()
	r.asked++
	r.mu.Unlock()
	if r.refuse {
		r.t.Errorf("LookupEnv(%s) was called; want the variable never read", envDiscovery0102)
	}
	return r.value
}

// requestHosts is each request's host, sorted.
func requestHosts(requests []string) []string {
	out := make([]string, len(requests))
	for i, r := range requests {
		out[i], _, _ = strings.Cut(r, " ")
	}
	slices.Sort(out)
	return out
}

// menuRows is the first menu's labels, from f.
func menuRows(f *fakePrompter) []string { return menuLabels0066(f) }

// builtins0102 is the number of the default Registry's rows.
func builtins0102() int { return len(providers.Default().Descriptors()) }

// TestLocalServerEndpoints_DefaultMenu_0102 (DE2): with nothing set, the
// wizard asks the seven defaults, and a listing on 127.0.0.1:1234 is one
// row, as TestLocalServers_Offered_0066 has it.
func TestLocalServerEndpoints_DefaultMenu_0102(t *testing.T) {
	t.Cleanup(probebound.Lengthen())
	h := strictHosts(t, map[string]portReply0066{"127.0.0.1:1234": listing0066("", "model-a", "model-b")})
	f := newFake(t, fakePrompter{})
	_, _ = ConfigureLLM(context.Background(), f, endpointOptions0102(t, h))
	want := slices.Clone(defaults0102)
	slices.Sort(want)
	if got := requestHosts(h.requests()); !slices.Equal(got, want) {
		t.Errorf("asked %q; want the seven defaults once each", got)
	}
	rows := menuRows(f)
	if len(rows) != builtins0102()+1 || rows[len(rows)-1] != "Chat Completions server (127.0.0.1:1234)" {
		t.Errorf("menu %q; want the built-ins, then Chat Completions server (127.0.0.1:1234)", rows)
	}
}

// TestLocalServerEndpoints_NilIsUnset_0102 (DE4): a nil or empty field is
// unset: the variable, read through LookupEnv, applies.
func TestLocalServerEndpoints_NilIsUnset_0102(t *testing.T) {
	t.Cleanup(probebound.Lengthen())
	for name, field := range map[string][]string{"nil": nil, "empty": {}} {
		h := strictHosts(t, map[string]portReply0066{"127.0.0.1:24401": listing0066("", "m")})
		o := endpointOptions0102(t, h)
		o.LocalServerEndpoints = field
		o.LookupEnv = (&reader0102{t: t, value: "24401"}).get
		f := newFake(t, fakePrompter{})
		_, _ = ConfigureLLM(context.Background(), f, o)
		if got := h.requests(); !slices.Equal(got, []string{"127.0.0.1:24401 /v1/models"}) {
			t.Errorf("%s: requests %q; want the variable's 24401 alone", name, got)
		}
		if !slices.Contains(menuRows(f), "Chat Completions server (127.0.0.1:24401)") {
			t.Errorf("%s: menu %q; want the server on 24401", name, menuRows(f))
		}
	}
}

// TestLocalServerEndpoints_Precedence_0102 (DE13, DE14, DE34): per run the
// field wins, else the variable, else the default, each as a whole list; and
// only the value that decides is checked.
func TestLocalServerEndpoints_Precedence_0102(t *testing.T) {
	t.Cleanup(probebound.Lengthen())
	run := func(t *testing.T, field []string, r *reader0102) (*hosts0102, error) {
		t.Helper()
		h := strictHosts(t, map[string]portReply0066{"127.0.0.1:24411": listing0066("", "m"),
			"127.0.0.1:24412": listing0066("", "m"), "127.0.0.1:24414": listing0066("", "m")})
		o := endpointOptions0102(t, h)
		o.LocalServerEndpoints = field
		if r != nil {
			o.LookupEnv = r.get
		}
		_, err := ConfigureLLM(context.Background(), newFake(t, fakePrompter{}), o)
		return h, err
	}
	t.Run("precedence", func(t *testing.T) {
		r := &reader0102{t: t, value: "24412", refuse: true}
		if h, _ := run(t, []string{"24411"}, r); !slices.Equal(h.requests(), []string{"127.0.0.1:24411 /v1/models"}) {
			t.Errorf("field and variable: requests %q; want the field's 24411 alone", h.requests())
		}
		if h, _ := run(t, nil, &reader0102{t: t, value: "24412"}); !slices.Equal(h.requests(), []string{"127.0.0.1:24412 /v1/models"}) {
			t.Errorf("variable only: requests %q; want the variable's 24412 alone", h.requests())
		}
		want := slices.Clone(defaults0102)
		slices.Sort(want)
		if h, _ := run(t, nil, nil); !slices.Equal(requestHosts(h.requests()), want) {
			t.Errorf("neither: requests %q; want the seven defaults", h.requests())
		}
	})
	t.Run("replace_not_merge", func(t *testing.T) {
		if h, _ := run(t, []string{"24411"}, nil); !slices.Equal(h.requests(), []string{"127.0.0.1:24411 /v1/models"}) {
			t.Errorf("requests %q; want the field's list alone, no default", h.requests())
		}
	})
	t.Run("replaced_value", func(t *testing.T) {
		for name, opts := range map[string][]llmprovider.Option{
			"a malformed variable, then a valid option": {
				chatcompat.DiscoveryEndpointsFromEnv((&reader0102{t: t, value: ","}).get), chatcompat.WithDiscoveryEndpoints("24414")},
			"a bad option, then a good one": {chatcompat.WithDiscoveryEndpoints("bad"), chatcompat.WithDiscoveryEndpoints("24414")},
			"a valid option, then the variable unset": {
				chatcompat.WithDiscoveryEndpoints("24414"), chatcompat.DiscoveryEndpointsFromEnv((&reader0102{t: t}).get)},
		} {
			h := strictHosts(t, map[string]portReply0066{"127.0.0.1:24414": listing0066("", "m")})
			got, err := chatcompat.Discover(context.Background(),
				append([]llmprovider.Option{llmprovider.WithHTTPClient(&http.Client{Transport: h})}, opts...)...)
			if err != nil || len(got) != 1 || !slices.Equal(h.requests(), []string{"127.0.0.1:24414 /v1/models"}) {
				t.Errorf("%s: %d servers, %v, requests %q; want 24414's alone, no error", name, len(got), err, h.requests())
			}
		}
		r := &reader0102{t: t, value: ",", refuse: true}
		if h, err := run(t, []string{"24414"}, r); errors.Is(err, llmprovider.ErrInvalidRequest) ||
			!slices.Equal(h.requests(), []string{"127.0.0.1:24414 /v1/models"}) {
			t.Errorf("a valid field, a malformed variable: %v, requests %q; want no error and the field's list", err, h.requests())
		}
		h, err := run(t, []string{"bad"}, &reader0102{t: t, value: "24414"})
		if !errors.Is(err, llmprovider.ErrInvalidRequest) || len(h.requests()) != 0 {
			t.Errorf("a bad field, a valid variable: %v, requests %q; want ErrInvalidRequest and none", err, h.requests())
		}
	})
}

// outcome0102 is a run's outcome, to compare two runs: the error's text, the
// menus' sizes and the requests.
func outcome0102(err error, f *fakePrompter, h *hosts0102) string {
	sizes := make([]int, len(f.seenSelectItems))
	for i, items := range f.seenSelectItems {
		sizes[i] = len(items)
	}
	return fmt.Sprintf("err %v; selects %q of %v; inputs %q; requests %q", err, f.seenSelect, sizes, f.seenInput, h.requests())
}

// TestLocalServerEndpoints_OffReadsNothing_0102 (DE15): with LocalServers
// off, a bad field and a variable are neither read nor checked, and the run
// is as without them; turned on, the bad field is found.
func TestLocalServerEndpoints_OffReadsNothing_0102(t *testing.T) {
	clean := &hosts0102{t: t}
	o := endpointOptions0102(t, clean)
	o.LocalServers = false
	f := newFake(t, fakePrompter{})
	_, err := ConfigureLLM(context.Background(), f, o)
	want := outcome0102(err, f, clean)

	h := &hosts0102{t: t}
	o = endpointOptions0102(t, h)
	o.LocalServers = false
	o.LocalServerEndpoints = []string{"user:pw@192.0.2.1:1234"}
	o.LookupEnv = (&reader0102{t: t, value: ",", refuse: true}).get
	f = newFake(t, fakePrompter{})
	_, err = ConfigureLLM(context.Background(), f, o)
	if got := outcome0102(err, f, h); got != want {
		t.Errorf("off, with a bad field:\n got %s\nwant %s", got, want)
	}
	if len(h.requests()) != 0 {
		t.Errorf("requests %q; want none", h.requests())
	}

	// With no field, a run that looked would read the variable.
	h2 := &hosts0102{t: t}
	o2 := endpointOptions0102(t, h2)
	o2.LocalServers = false
	o2.LookupEnv = (&reader0102{t: t, value: ",", refuse: true}).get
	f = newFake(t, fakePrompter{})
	_, err = ConfigureLLM(context.Background(), f, o2)
	if got := outcome0102(err, f, h2); got != want {
		t.Errorf("off, with a malformed variable:\n got %s\nwant %s", got, want)
	}

	o.LocalServers = true
	if _, err := ConfigureLLM(context.Background(), newFake(t, fakePrompter{}), o); !errors.Is(err, llmprovider.ErrInvalidRequest) {
		t.Errorf("on, with the bad field: %v; want ErrInvalidRequest", err)
	}

	// Phase 1b: a blank LocalServerProviders entry is neither read nor
	// checked by a run that does not look (DE15, DE40), and is found by one
	// that does. With the endpoints from the variable, the entry is found
	// first and the variable is never read.
	h3 := &hosts0102{t: t}
	o3 := endpointOptions0102(t, h3)
	o3.LocalServers = false
	o3.LocalServerProviders = []llmprovider.ProviderID{" "}
	r3 := &reader0102{t: t, value: ",", refuse: true}
	o3.LookupEnv = r3.get
	f = newFake(t, fakePrompter{})
	_, err = ConfigureLLM(context.Background(), f, o3)
	if got := outcome0102(err, f, h3); got != want {
		t.Errorf("off, with a blank declaration entry:\n got %s\nwant %s", got, want)
	}
	o3.LocalServers = true
	if _, err := ConfigureLLM(context.Background(), newFake(t, fakePrompter{}), o3); !errors.Is(err, llmprovider.ErrInvalidRequest) {
		t.Errorf("on, with a blank declaration entry: %v; want ErrInvalidRequest", err)
	}
}

// TestLocalServerEndpoints_BadValueEndsRun_0102 (DE16): a bad field or
// variable under LocalServers ends ConfigureLLM and ResolveCredential with
// ErrInvalidRequest, wrapped, before any question and any request.
func TestLocalServerEndpoints_BadValueEndsRun_0102(t *testing.T) {
	const fieldPrefix = "wizard: look for the servers on this machine (Options.LocalServerEndpoints): " +
		"chatcompat: WithDiscoveryEndpoints: endpoint 1: "
	const envPrefix = "wizard: look for the servers on this machine: chatcompat: LLMPROVIDER_DISCOVERY_ENDPOINTS: endpoint 1: "
	runs := map[string]func(context.Context, Prompter, Options) error{
		"ConfigureLLM": func(ctx context.Context, p Prompter, o Options) error {
			_, err := ConfigureLLM(ctx, p, o)
			return err
		},
		"ResolveCredential, no id": func(ctx context.Context, p Prompter, o Options) error {
			_, _, err := ResolveCredential(ctx, p, o, "")
			return err
		},
		"ResolveCredential, local-1234": func(ctx context.Context, p Prompter, o Options) error {
			_, _, err := ResolveCredential(ctx, p, o, "local-1234")
			return err
		},
	}
	for name, run := range runs {
		for source, set := range map[string]func(*Options){
			"field":    func(o *Options) { o.LocalServerEndpoints = []string{"127.0.0.1:1234/v1"} },
			"variable": func(o *Options) { o.LookupEnv = (&reader0102{t: t, value: "abc"}).get },
		} {
			h := strictHosts(t, nil)
			o := endpointOptions0102(t, h)
			set(&o)
			f := newFake(t, fakePrompter{})
			err := run(context.Background(), f, o)
			prefix := fieldPrefix
			if source == "variable" {
				prefix = envPrefix
			}
			if !errors.Is(err, llmprovider.ErrInvalidRequest) || err != nil && !strings.HasPrefix(err.Error(), prefix) {
				t.Errorf("%s, a bad %s: %v; want ErrInvalidRequest, beginning %q", name, source, err, prefix)
			}
			if len(f.seenSelect) != 0 || len(f.seenInput) != 0 || len(h.requests()) != 0 {
				t.Errorf("%s, a bad %s: selects %q, inputs %q, requests %q; want none", name, source, f.seenSelect,
					f.seenInput, h.requests())
			}
		}
	}
}

// TestLocalServerEndpoints_PortCollision_0102 (DE21): two endpoints with one
// port on two hosts are both asked; the first in list order is offered and
// the second is not.
func TestLocalServerEndpoints_PortCollision_0102(t *testing.T) {
	t.Cleanup(probebound.Lengthen())
	for _, order := range [][]string{{"127.0.0.1:24421", "[::1]:24421"}, {"[::1]:24421", "127.0.0.1:24421"}} {
		h := strictHosts(t, map[string]portReply0066{"127.0.0.1:24421": listing0066("", "m"), "[::1]:24421": listing0066("", "m")})
		o := endpointOptions0102(t, h)
		o.LocalServerEndpoints = order
		f := newFake(t, fakePrompter{})
		_, _ = ConfigureLLM(context.Background(), f, o)
		if got := requestHosts(h.requests()); !slices.Equal(got, []string{"127.0.0.1:24421", "[::1]:24421"}) {
			t.Errorf("%q: asked %q; want both", order, got)
		}
		first, second := "Chat Completions server ("+order[0]+")", "Chat Completions server ("+order[1]+")"
		if rows := menuRows(f); !slices.Contains(rows, first) || slices.Contains(rows, second) {
			t.Errorf("%q: menu %q; want %q offered and not %q", order, rows, first, second)
		}
	}
}

// TestLocalServerEndpoints_OllamaPortStillSkipped_0102 (DE22): an override
// holding the Registry's Ollama port, 11434, does not add the server there,
// and adds the one on another port.
func TestLocalServerEndpoints_OllamaPortStillSkipped_0102(t *testing.T) {
	t.Cleanup(probebound.Lengthen())
	h := strictHosts(t, map[string]portReply0066{"127.0.0.1:11434": listing0066("", "llama3.2:latest"),
		"127.0.0.1:24431": listing0066("", "m")})
	o := endpointOptions0102(t, h)
	o.LocalServerEndpoints = []string{"11434", "24431"}
	f := newFake(t, fakePrompter{})
	_, _ = ConfigureLLM(context.Background(), f, o)
	rows := menuRows(f)
	if slices.ContainsFunc(rows, func(l string) bool { return strings.Contains(l, ":11434") }) ||
		!slices.Contains(rows, "Chat Completions server (127.0.0.1:24431)") {
		t.Errorf("menu %q; want the server on 24431 and none on 11434", rows)
	}
	if got := requestHosts(h.requests()); !slices.Equal(got, []string{"127.0.0.1:11434", "127.0.0.1:24431"}) {
		t.Errorf("asked %q; want 11434 and 24431", got)
	}
}

// TestLocalServerEndpoints_StubIsAnotherRow_0102 (DE22): a server with
// Ollama's marks on another port is another row, local-<port>, labelled by
// its dialect, and the Registry's Ollama row stays.
func TestLocalServerEndpoints_StubIsAnotherRow_0102(t *testing.T) {
	t.Cleanup(probebound.Lengthen())
	// Ollama's own /v1/models shape: tagged ids, an integer created, an
	// owned_by (compatdialect's marks).
	ollamaShaped := func(r *http.Request) (int, string) {
		if r.URL.Path != "/v1/models" {
			return http.StatusNotFound, `{}`
		}
		return http.StatusOK, `{"object":"list","data":[{"id":"qwen3:8b","object":"model","created":1783878353,"owned_by":"library"},` +
			`{"id":"gemma3:12b","object":"model","created":1783179663,"owned_by":"library"}]}`
	}
	h := strictHosts(t, map[string]portReply0066{"127.0.0.1:24432": ollamaShaped})
	o := endpointOptions0102(t, h)
	o.LocalServerEndpoints = []string{"24432"}
	builtins := builtins0102()
	f := newFake(t, fakePrompter{selects: []int{builtins, 0}, inputs: []string{acceptDefault}, blankSearches: true})
	res, err := ConfigureLLM(context.Background(), f, o)
	if err != nil {
		t.Fatal(err)
	}
	rows := menuRows(f)
	if len(rows) != builtins+1 || rows[builtins] != "Ollama (127.0.0.1:24432)" || !slices.Contains(rows[:builtins], "Ollama (local)") {
		t.Errorf("menu %q; want the Registry's Ollama row, then Ollama (127.0.0.1:24432)", rows)
	}
	if res.Provider != "local-24432" || res.BaseURL != "http://127.0.0.1:24432/v1" {
		t.Errorf("Result %s %q; want local-24432 at http://127.0.0.1:24432/v1", res.Provider, res.BaseURL)
	}
}

// TestDiscoverEndpoints_ErrorNoEcho_0102 (DE25): every refusal names its
// source and the entry's position, never the entry, directly and through
// ConfigureLLM with the field and with the variable.
func TestDiscoverEndpoints_ErrorNoEcho_0102(t *testing.T) {
	// Each entry, and the text it must not echo.
	cases := []struct{ entry, secret string }{
		{"s3cr3t:pw@127.0.0.1:1234", "s3cr3t"},
		{"http://127.0.0.1:1234/s3cr3t", "s3cr3t"},
		{"127.0.0.1:1234/s3cr3t", "s3cr3t"},
		{"127.0.0.1:1234?k=s3cr3t", "s3cr3t"},
		{"127.0.0.1:1234#s3cr3t", "s3cr3t"},
		{"s3cr3t.example:1234", "s3cr3t"},
		{"[::1%s3cr3t]:1234", "s3cr3t"},
		{"[::ffff:127.0.0.9]:1234", "127.0.0.9"},
		{"192.0.2.77:1234", "192.0.2.77"},
		{"127.0.0.1:s3cr3t", "s3cr3t"},
		{"127.0.0.1:+8080", "+8080"},
		{"127.0.0.1:65536", "65536"},
		{"127.0.0.1:04321", "04321"},
		{"98765", "98765"},
	}
	const direct = "chatcompat: WithDiscoveryEndpoints: endpoint 2: "
	for _, c := range cases {
		h := strictHosts(t, nil)
		_, err := chatcompat.Discover(context.Background(), llmprovider.WithHTTPClient(&http.Client{Transport: h}),
			chatcompat.WithDiscoveryEndpoints("1234", c.entry))
		checkNoEcho(t, "Discover", c.entry, c.secret, direct, err)

		h = strictHosts(t, nil)
		o := endpointOptions0102(t, h)
		o.LocalServerEndpoints = []string{"1234", c.entry}
		_, err = ConfigureLLM(context.Background(), newFake(t, fakePrompter{}), o)
		checkNoEcho(t, "the field", c.entry, c.secret, "wizard: look for the servers on this machine (Options.LocalServerEndpoints): "+direct, err)

		h = strictHosts(t, nil)
		o = endpointOptions0102(t, h)
		o.LookupEnv = (&reader0102{t: t, value: "1234," + c.entry}).get
		_, err = ConfigureLLM(context.Background(), newFake(t, fakePrompter{}), o)
		checkNoEcho(t, "the variable", c.entry, c.secret,
			"wizard: look for the servers on this machine: chatcompat: LLMPROVIDER_DISCOVERY_ENDPOINTS: endpoint 2: ", err)
	}
	h := strictHosts(t, nil)
	o := endpointOptions0102(t, h)
	o.LocalServerEndpoints = []string{"1234", "192.0.2.1:1234"}
	_, err := ConfigureLLM(context.Background(), newFake(t, fakePrompter{}), o)
	const madr = "wizard: look for the servers on this machine (Options.LocalServerEndpoints): chatcompat: " +
		"WithDiscoveryEndpoints: endpoint 2: a host that is not a loopback address"
	if err == nil || !strings.HasPrefix(err.Error(), madr) {
		t.Errorf("the MADR's example: %v; want it to begin %q", err, madr)
	}
}

// checkNoEcho checks that err matches ErrInvalidRequest, begins prefix, and
// does not hold secret.
func checkNoEcho(t *testing.T, via, entry, secret, prefix string, err error) {
	t.Helper()
	switch {
	case !errors.Is(err, llmprovider.ErrInvalidRequest):
		t.Errorf("%s, %q: %v; want ErrInvalidRequest", via, entry, err)
	case !strings.HasPrefix(err.Error(), prefix):
		t.Errorf("%s, %q: %q; want it to begin %q", via, entry, err, prefix)
	case strings.Contains(err.Error(), secret):
		t.Errorf("%s, %q: %q echoes %q", via, entry, err, secret)
	}
}

// TestLocalServerEndpoints_KnownIDReadsNothing_0102 (DE35): ResolveCredential
// for an id the Registry holds skips discovery and neither reads nor checks
// the field or the variable; with local-1234 it discovers, and the bad field
// ends the run as DE16 says.
func TestLocalServerEndpoints_KnownIDReadsNothing_0102(t *testing.T) {
	clean := &hosts0102{t: t}
	f := newFake(t, fakePrompter{})
	_, _, err := ResolveCredential(context.Background(), f, endpointOptions0102(t, clean), llmprovider.ProviderOllama)
	want := outcome0102(err, f, clean)

	h := &hosts0102{t: t}
	o := endpointOptions0102(t, h)
	o.LocalServerEndpoints = []string{"user:pw@192.0.2.1:1234"}
	r := &reader0102{t: t, value: ",", refuse: true}
	o.LookupEnv = r.get
	f = newFake(t, fakePrompter{})
	_, _, err = ResolveCredential(context.Background(), f, o, llmprovider.ProviderOllama)
	if got := outcome0102(err, f, h); got != want {
		t.Errorf("ollama, with a bad field:\n got %s\nwant %s", got, want)
	}

	o.LookupEnv = nil
	h2 := strictHosts(t, nil)
	o.HTTPClient = &http.Client{Transport: h2}
	_, _, err = ResolveCredential(context.Background(), newFake(t, fakePrompter{}), o, "local-1234")
	if !errors.Is(err, llmprovider.ErrInvalidRequest) || len(h2.requests()) != 0 {
		t.Errorf("local-1234, with the bad field: %v, requests %q; want ErrInvalidRequest and none", err, h2.requests())
	}

	// Phase 1b: a blank LocalServerProviders entry, likewise (DE35, DE40).
	h3 := &hosts0102{t: t}
	o3 := endpointOptions0102(t, h3)
	o3.LocalServerProviders = []llmprovider.ProviderID{""}
	f = newFake(t, fakePrompter{})
	_, _, err = ResolveCredential(context.Background(), f, o3, llmprovider.ProviderOllama)
	if got := outcome0102(err, f, h3); got != want {
		t.Errorf("ollama, with a blank declaration entry:\n got %s\nwant %s", got, want)
	}
	h4 := strictHosts(t, nil)
	o4 := endpointOptions0102(t, h4)
	o4.LocalServerProviders = []llmprovider.ProviderID{""}
	r4 := &reader0102{t: t, value: ",", refuse: true}
	o4.LookupEnv = r4.get
	_, _, err = ResolveCredential(context.Background(), newFake(t, fakePrompter{}), o4, "local-1234")
	if !errors.Is(err, llmprovider.ErrInvalidRequest) || len(h4.requests()) != 0 {
		t.Errorf("local-1234, with a blank declaration entry: %v, requests %q; want ErrInvalidRequest and none", err, h4.requests())
	}
	if r4.asked != 0 {
		t.Errorf("the variable was read %d time(s); want the declaration refused first", r4.asked)
	}
}

// TestLocalServerEndpoints_SavedIDNeedsOverride_0102 (DE38): a local-<port>
// id found through an override is ErrInvalidProvider for a run without that
// override, and resolves with it.
func TestLocalServerEndpoints_SavedIDNeedsOverride_0102(t *testing.T) {
	t.Cleanup(probebound.Lengthen())
	answer := map[string]portReply0066{"127.0.0.1:24441": listing0066("", "model-a")}
	builtins := builtins0102()
	o := endpointOptions0102(t, strictHosts(t, answer))
	o.LocalServerEndpoints = []string{"24441"}
	f := newFake(t, fakePrompter{selects: []int{builtins, 0}, inputs: []string{acceptDefault}, blankSearches: true})
	res, err := ConfigureLLM(context.Background(), f, o)
	if err != nil || res.Provider != "local-24441" {
		t.Fatalf("ConfigureLLM with the override: %s, %v; want local-24441", res.Provider, err)
	}

	without := endpointOptions0102(t, strictHosts(t, answer))
	_, _, err = ResolveCredential(context.Background(), newFake(t, fakePrompter{}), without, res.Provider)
	if !errors.Is(err, llmprovider.ErrInvalidProvider) {
		t.Errorf("ResolveCredential without the override: %v; want ErrInvalidProvider", err)
	}

	with := endpointOptions0102(t, strictHosts(t, answer))
	with.LocalServerEndpoints = []string{"24441"}
	got, _, err := ResolveCredential(context.Background(), newFake(t, fakePrompter{inputs: []string{acceptDefault}}), with, res.Provider)
	if err != nil || got.Provider != "local-24441" || got.BaseURL != "http://127.0.0.1:24441/v1" {
		t.Errorf("ResolveCredential with the override: %s %q, %v; want local-24441 at http://127.0.0.1:24441/v1",
			got.Provider, got.BaseURL, err)
	}
}

// TestLocalServerEndpoints_BoundHook_0102 (DE56): with the hook lengthened,
// the wizard's discovery ask carries a deadline at least 20 s away, never
// the production 300 ms, and its server is found.
func TestLocalServerEndpoints_BoundHook_0102(t *testing.T) {
	t.Cleanup(probebound.Lengthen())
	var mu sync.Mutex
	var left []time.Duration
	h := strictHosts(t, map[string]portReply0066{"127.0.0.1:24451": listing0066("", "m")})
	h.check = func(r *http.Request) {
		dl, ok := r.Context().Deadline()
		mu.Lock()
		defer mu.Unlock()
		if !ok {
			left = append(left, 0)
			return
		}
		left = append(left, time.Until(dl))
	}
	o := endpointOptions0102(t, h)
	o.LocalServerEndpoints = []string{"24451"}
	f := newFake(t, fakePrompter{})
	_, _ = ConfigureLLM(context.Background(), f, o)
	mu.Lock()
	defer mu.Unlock()
	if len(left) != 1 || left[0] < probebound.Lengthened-10*time.Second {
		t.Errorf("deadlines left %v; want one, at least %v away", left, probebound.Lengthened-10*time.Second)
	}
	if !slices.Contains(menuRows(f), "Chat Completions server (127.0.0.1:24451)") {
		t.Errorf("menu %q; want the server on 24451", menuRows(f))
	}
}
