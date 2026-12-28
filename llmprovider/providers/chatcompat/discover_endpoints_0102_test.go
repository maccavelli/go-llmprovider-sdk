package chatcompat

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/maccavelli/go-llmprovider-sdk/internal/nettest"
	"github.com/maccavelli/go-llmprovider-sdk/internal/probebound"
	"github.com/maccavelli/go-llmprovider-sdk/llmprovider"
	"github.com/maccavelli/go-llmprovider-sdk/llmprovider/providers/ollama"
)

// 0102-PLAN Phase 1: Discover's endpoints (0102-MADR DE1 to DE26, DE34 to
// DE37, DE56, DE58, DE59, DE61, DE62). No test here opens or dials a port of the seven
// defaults: each uses guard0102, which dials nothing, or a listener on
// internal/nettest.Port (DE26).

// reply0102 answers one request: a status and a body.
type reply0102 func(r *http.Request) (int, string)

// guard0102 is a transport that answers by the request's host and port
// ("127.0.0.1:1234", "[::1]:1234") and dials nothing. A host in refuse is
// named and refused; any other host it does not answer is refused too, and
// fails t, naming its port: the test did not name it (0102-MADR DE26). It
// records each request as "host path".
type guard0102 struct {
	t      *testing.T
	answer map[string]reply0102
	refuse map[string]bool
	// hold, when set, is called with each named request before it is
	// answered, on the request's goroutine.
	hold func(*http.Request)
	// location, when it names a host, is the Location header of that
	// host's reply (0102-MADR DE61).
	location map[string]string
	// refuseErr, when set, is the error a refused request ends with, in
	// place of a dial's ECONNREFUSED (0102-MADR DE58).
	refuseErr error

	mu   sync.Mutex
	seen []string
}

func (g *guard0102) RoundTrip(r *http.Request) (*http.Response, error) {
	g.mu.Lock()
	g.seen = append(g.seen, r.URL.Host+" "+r.URL.Path)
	g.mu.Unlock()
	reply, ok := g.answer[r.URL.Host]
	if !ok {
		if !g.refuse[r.URL.Host] {
			g.t.Errorf("guard: a request to port %s (%s), which the test did not name", r.URL.Port(), r.URL.Host)
		}
		if g.refuseErr != nil {
			return nil, g.refuseErr
		}
		return nil, &net.OpError{Op: "dial", Net: "tcp", Err: syscall.ECONNREFUSED}
	}
	if g.hold != nil {
		g.hold(r)
	}
	if err := r.Context().Err(); err != nil {
		return nil, err
	}
	status, body := reply(r)
	header := http.Header{"Content-Type": {"application/json"}}
	if to, ok := g.location[r.URL.Host]; ok {
		header.Set("Location", to)
	}
	return &http.Response{StatusCode: status, Header: header, Body: io.NopCloser(strings.NewReader(body)), Request: r}, nil
}

// requests is each request seen, as "host path", in arrival order.
func (g *guard0102) requests() []string {
	g.mu.Lock()
	defer g.mu.Unlock()
	return slices.Clone(g.seen)
}

// client is an HTTP client over g, as an option.
func (g *guard0102) client() llmprovider.Option {
	return llmprovider.WithHTTPClient(&http.Client{Transport: g})
}

// listing0102 answers GET /v1/models with ids, and 404 to any other path.
func listing0102(ids ...string) reply0102 {
	return func(r *http.Request) (int, string) {
		if r.URL.Path != "/v1/models" {
			return http.StatusNotFound, `{}`
		}
		data := make([]string, len(ids))
		for i, id := range ids {
			data[i] = `{"id":"` + id + `","object":"model"}`
		}
		return http.StatusOK, `{"object":"list","data":[` + strings.Join(data, ",") + `]}`
	}
}

// at is "127.0.0.1:<port>".
func at(port int) string { return net.JoinHostPort("127.0.0.1", strconv.Itoa(port)) }

// defaultHosts0102 are the seven defaults as request hosts, in C1's order.
var defaultHosts0102 = []string{"127.0.0.1:11434", "127.0.0.1:9931", "127.0.0.1:8080", "127.0.0.1:8000",
	"127.0.0.1:1337", "127.0.0.1:5001", "127.0.0.1:1234"}

// refuseDefaults is the seven defaults, named and refused.
func refuseDefaults() map[string]bool {
	m := map[string]bool{}
	for _, h := range defaultHosts0102 {
		m[h] = true
	}
	return m
}

// sortedHosts is the hosts of requests, sorted.
func sortedHosts(requests []string) []string {
	out := make([]string, len(requests))
	for i, r := range requests {
		out[i], _, _ = strings.Cut(r, " ")
	}
	slices.Sort(out)
	return out
}

// baseURLs is each server's BaseURL, in order.
func baseURLs(servers []Server) []string {
	out := make([]string, len(servers))
	for i, s := range servers {
		out[i] = s.BaseURL
	}
	return out
}

// lookup0102 is an environment reader holding only the discovery variable,
// recording each name it is asked for.
type lookup0102 struct {
	value string
	mu    sync.Mutex
	asked []string
}

func (l *lookup0102) get(name string) string {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.asked = append(l.asked, name)
	if name == "LLMPROVIDER_DISCOVERY_ENDPOINTS" {
		return l.value
	}
	return ""
}

// wantRefused checks that err matches ErrInvalidRequest and that g saw no
// request.
func wantRefused(t *testing.T, what string, err error, g *guard0102) {
	t.Helper()
	if !errors.Is(err, llmprovider.ErrInvalidRequest) {
		t.Errorf("%s: %v; want ErrInvalidRequest", what, err)
	}
	if got := g.requests(); len(got) != 0 {
		t.Errorf("%s: requests %q; want none", what, got)
	}
}

// TestDiscoverEndpoints_Option_0102 (DE1): WithDiscoveryEndpoints and
// DiscoveryEndpointsFromEnv each make Discover ask the endpoint they name,
// and nothing else.
func TestDiscoverEndpoints_Option_0102(t *testing.T) {
	t.Cleanup(probebound.Lengthen())
	for name, opt := range map[string]llmprovider.Option{
		"WithDiscoveryEndpoints":    WithDiscoveryEndpoints("24101"),
		"DiscoveryEndpointsFromEnv": DiscoveryEndpointsFromEnv((&lookup0102{value: "24101"}).get),
	} {
		g := &guard0102{t: t, answer: map[string]reply0102{at(24101): listing0102("m1")}}
		got, err := Discover(context.Background(), g.client(), opt)
		if err != nil || len(got) != 1 || got[0].BaseURL != "http://127.0.0.1:24101/v1" {
			t.Errorf("%s: Discover = %+v, %v; want the server on 24101", name, got, err)
		}
		if reqs := g.requests(); !slices.Equal(reqs, []string{"127.0.0.1:24101 /v1/models"}) {
			t.Errorf("%s: requests %q; want 24101's listing alone", name, reqs)
		}
	}
}

// TestDiscoverEndpoints_DefaultUnchanged_0102 (DE2): with nothing set,
// Discover asks the seven defaults on 127.0.0.1, each with one GET
// /v1/models, and nothing else; answered by all seven, its result is in
// C1's order. No socket is opened.
func TestDiscoverEndpoints_DefaultUnchanged_0102(t *testing.T) {
	g := &guard0102{t: t, refuse: refuseDefaults()}
	got, err := Discover(context.Background(), g.client())
	if err != nil || len(got) != 0 {
		t.Errorf("all refused: Discover = %+v, %v; want no server, no error", got, err)
	}
	want := slices.Clone(defaultHosts0102)
	slices.Sort(want)
	reqs := g.requests()
	if hosts := sortedHosts(reqs); !slices.Equal(hosts, want) {
		t.Errorf("requests %q; want the seven defaults once each", reqs)
	}
	for _, r := range reqs {
		if !strings.HasSuffix(r, " /v1/models") {
			t.Errorf("request %q; want GET /v1/models", r)
		}
	}

	t.Cleanup(probebound.Lengthen())
	answered := &guard0102{t: t, answer: map[string]reply0102{}}
	for _, h := range defaultHosts0102 {
		answered.answer[h] = listing0102("m")
	}
	got, err = Discover(context.Background(), answered.client())
	wantBases := make([]string, len(defaultHosts0102))
	for i, h := range defaultHosts0102 {
		wantBases[i] = "http://" + h + "/v1"
	}
	if err != nil || !slices.Equal(baseURLs(got), wantBases) {
		t.Errorf("all answered: Discover = %q, %v; want %q", baseURLs(got), err, wantBases)
	}
}

// TestDiscoverEndpoints_EmptyOption_0102 (DE3): WithDiscoveryEndpoints()
// with no entry is ErrInvalidRequest, and nothing is asked.
func TestDiscoverEndpoints_EmptyOption_0102(t *testing.T) {
	g := &guard0102{t: t, refuse: refuseDefaults()}
	_, err := Discover(context.Background(), g.client(), WithDiscoveryEndpoints())
	wantRefused(t, "WithDiscoveryEndpoints()", err, g)
}

// TestDiscoveryEndpointsFromEnv_Unset_0102 (DE5): the variable unset, empty
// or only blanks is the default; the reader is asked for
// LLMPROVIDER_DISCOVERY_ENDPOINTS.
func TestDiscoveryEndpointsFromEnv_Unset_0102(t *testing.T) {
	for _, value := range []string{"", "   ", "\t \t"} {
		l := &lookup0102{value: value}
		g := &guard0102{t: t, refuse: refuseDefaults()}
		got, err := Discover(context.Background(), g.client(), DiscoveryEndpointsFromEnv(l.get))
		if err != nil || len(got) != 0 {
			t.Errorf("%q: Discover = %+v, %v; want no server, no error", value, got, err)
		}
		if n := len(g.requests()); n != len(defaultHosts0102) {
			t.Errorf("%q: %d requests; want the seven defaults", value, n)
		}
		if !slices.Equal(l.asked, []string{"LLMPROVIDER_DISCOVERY_ENDPOINTS"}) {
			t.Errorf("%q: the reader was asked for %q; want LLMPROVIDER_DISCOVERY_ENDPOINTS once", value, l.asked)
		}
	}
}

// TestDiscoveryEndpointsFromEnv_Malformed_0102 (DE6): a set, not blank
// variable with an empty item, a bad item or no valid item is
// ErrInvalidRequest, never the default, and nothing is asked.
func TestDiscoveryEndpointsFromEnv_Malformed_0102(t *testing.T) {
	for _, value := range []string{",", "1234,", ",1234", "abc", " , ", "1234,,1235", "127.0.0.1:1234,example"} {
		g := &guard0102{t: t, refuse: refuseDefaults()}
		_, err := Discover(context.Background(), g.client(), DiscoveryEndpointsFromEnv((&lookup0102{value: value}).get))
		wantRefused(t, fmt.Sprintf("%q", value), err, g)
	}
}

// TestDiscoverEndpoints_NonLoopbackRefused_0102 (DE7): a host that is not a
// loopback IP literal is refused, whatever the source, and nothing is asked.
func TestDiscoverEndpoints_NonLoopbackRefused_0102(t *testing.T) {
	for _, entry := range []string{"192.0.2.1:1234", "10.0.0.1:1234", "0.0.0.0:1234", "[::]:1234",
		"[::ffff:192.0.2.1]:1234", "localhost:1234", "example.com:1234", "[::1%lo0]:1234", "user:pw@127.0.0.1:1234"} {
		g := &guard0102{t: t, refuse: refuseDefaults()}
		_, err := Discover(context.Background(), g.client(), WithDiscoveryEndpoints(entry))
		wantRefused(t, "option "+entry, err, g)
		g = &guard0102{t: t, refuse: refuseDefaults()}
		_, err = Discover(context.Background(), g.client(), DiscoveryEndpointsFromEnv((&lookup0102{value: entry}).get))
		wantRefused(t, "variable "+entry, err, g)
	}
}

// TestDiscoverEndpoints_Forms_0102 (DE8): a bare port is 127.0.0.1; any
// 127.0.0.0/8 address and [::1] are taken; an IPv6 literal without brackets
// is refused; the variable's items are trimmed and the option's are not.
func TestDiscoverEndpoints_Forms_0102(t *testing.T) {
	g := &guard0102{t: t, refuse: map[string]bool{
		"127.0.0.1:24111": true, "127.0.0.1:24112": true, "127.0.0.2:24113": true, "[::1]:24114": true}}
	if _, err := Discover(context.Background(), g.client(),
		WithDiscoveryEndpoints("24111", "127.0.0.1:24112", "127.0.0.2:24113", "[::1]:24114")); err != nil {
		t.Fatal(err)
	}
	want := []string{"127.0.0.1:24111", "127.0.0.1:24112", "127.0.0.2:24113", "[::1]:24114"}
	slices.Sort(want)
	if got := sortedHosts(g.requests()); !slices.Equal(got, want) {
		t.Errorf("asked %q; want %q", got, want)
	}

	g = &guard0102{t: t, refuse: refuseDefaults()}
	_, err := Discover(context.Background(), g.client(), WithDiscoveryEndpoints("::1:24114"))
	wantRefused(t, "::1:24114", err, g)

	g = &guard0102{t: t, refuse: map[string]bool{"127.0.0.1:24111": true, "127.0.0.1:24112": true}}
	if _, err := Discover(context.Background(), g.client(),
		DiscoveryEndpointsFromEnv((&lookup0102{value: " 24111 ,\t127.0.0.1:24112 "}).get)); err != nil {
		t.Errorf("the variable, items with blanks: %v; want them trimmed", err)
	}
	if got := sortedHosts(g.requests()); !slices.Equal(got, []string{"127.0.0.1:24111", "127.0.0.1:24112"}) {
		t.Errorf("the variable asked %q; want 24111 and 24112", got)
	}

	g = &guard0102{t: t, refuse: refuseDefaults()}
	_, err = Discover(context.Background(), g.client(), WithDiscoveryEndpoints(" 24111"))
	wantRefused(t, "the option, an item with a blank", err, g)
}

// TestDiscoverEndpoints_URLRefused_0102 (DE9): a scheme, a path, a query or a
// fragment is refused with a text that says to give host:port.
func TestDiscoverEndpoints_URLRefused_0102(t *testing.T) {
	for _, entry := range []string{"http://127.0.0.1:1234", "https://127.0.0.1:1234", "127.0.0.1:1234/v1",
		"127.0.0.1:1234/", "127.0.0.1:1234?x=1", "127.0.0.1:1234#top"} {
		g := &guard0102{t: t, refuse: refuseDefaults()}
		_, err := Discover(context.Background(), g.client(), WithDiscoveryEndpoints(entry))
		wantRefused(t, entry, err, g)
		if err != nil && !strings.Contains(err.Error(), "host:port") {
			t.Errorf("%s: %q; want it to say to give host:port", entry, err)
		}
	}
}

// TestDiscoverEndpoints_BadPort_0102 (DE10): a port is a decimal number from
// 1 to 65535, digits only, no sign, no leading zero.
func TestDiscoverEndpoints_BadPort_0102(t *testing.T) {
	for _, entry := range []string{"127.0.0.1:", "abc", "127.0.0.1:abc", "+80", "127.0.0.1:+80", "-1", "0",
		"127.0.0.1:0", "65536", "99999", "01234", "127.0.0.1:01234", "12 34"} {
		g := &guard0102{t: t, refuse: refuseDefaults()}
		_, err := Discover(context.Background(), g.client(), WithDiscoveryEndpoints(entry))
		wantRefused(t, entry, err, g)
	}
	g := &guard0102{t: t, refuse: map[string]bool{"127.0.0.1:1": true, "127.0.0.1:65535": true}}
	if _, err := Discover(context.Background(), g.client(), WithDiscoveryEndpoints("1", "65535")); err != nil {
		t.Errorf("ports 1 and 65535: %v; want both taken", err)
	}
}

// TestDiscoverEndpoints_Duplicates_0102 (DE11): one address given twice, in
// two spellings, is asked once, the first kept in its place: with another
// address between the two, the result's order is the first's.
func TestDiscoverEndpoints_Duplicates_0102(t *testing.T) {
	t.Cleanup(probebound.Lengthen())
	for _, pair := range [][]string{{"24121", "127.0.0.1:24121"}, {"[::1]:24121", "[0:0:0:0:0:0:0:1]:24121"}} {
		g := &guard0102{t: t, answer: map[string]reply0102{"127.0.0.1:24121": listing0102("m"),
			"[::1]:24121": listing0102("m")}}
		got, err := Discover(context.Background(), g.client(), WithDiscoveryEndpoints(pair...))
		if reqs := g.requests(); err != nil || len(reqs) != 1 || len(got) != 1 {
			t.Errorf("%q: Discover = %q, %v, requests %q; want one request, one server", pair, baseURLs(got), err, reqs)
		}
	}

	list := []string{"24121", "24122", "127.0.0.1:24121"}
	g := &guard0102{t: t, answer: map[string]reply0102{at(24121): listing0102("m"), at(24122): listing0102("m")}}
	got, err := Discover(context.Background(), g.client(), WithDiscoveryEndpoints(list...))
	want := []string{"http://127.0.0.1:24121/v1", "http://127.0.0.1:24122/v1"}
	if err != nil || !slices.Equal(baseURLs(got), want) {
		t.Errorf("%q: Discover = %q, %v; want %q, the first copy kept in its place", list, baseURLs(got), err, want)
	}
	if hosts := sortedHosts(g.requests()); !slices.Equal(hosts, []string{at(24121), at(24122)}) {
		t.Errorf("%q: asked %q; want 24121 and 24122 once each", list, hosts)
	}
}

// TestDiscoverEndpoints_Cap_0102 (DE12): 32 endpoints after dedupe are taken;
// 33 are refused, with nothing asked.
func TestDiscoverEndpoints_Cap_0102(t *testing.T) {
	list := func(n int) []string {
		out := make([]string, n)
		for i := range out {
			out[i] = strconv.Itoa(24200 + i)
		}
		return out
	}
	refuse := map[string]bool{}
	for _, e := range list(33) {
		refuse["127.0.0.1:"+e] = true
	}
	g := &guard0102{t: t, refuse: refuse}
	if _, err := Discover(context.Background(), g.client(), WithDiscoveryEndpoints(list(32)...)); err != nil ||
		len(g.requests()) != 32 {
		t.Errorf("32 endpoints: %v, %d requests; want all 32 asked", err, len(g.requests()))
	}
	g = &guard0102{t: t, refuse: refuse}
	if _, err := Discover(context.Background(), g.client(), WithDiscoveryEndpoints(append(list(32), "24200")...)); err != nil ||
		len(g.requests()) != 32 {
		t.Errorf("32 endpoints and a duplicate: %v, %d requests; want the 32 asked", err, len(g.requests()))
	}
	g = &guard0102{t: t, refuse: refuse}
	_, err := Discover(context.Background(), g.client(), WithDiscoveryEndpoints(list(33)...))
	wantRefused(t, "33 endpoints", err, g)

	// The 33rd address ends the parse: an entry after it is never read, so
	// the error is the cap's, not that entry's (the 2026-12-26 Phase 1 code
	// review: the list compared against never grows past the cap).
	g = &guard0102{t: t, refuse: refuse}
	_, err = Discover(context.Background(), g.client(), WithDiscoveryEndpoints(append(list(33), "abc")...))
	wantRefused(t, "33 endpoints, then a bad entry", err, g)
	if err != nil && (!strings.Contains(err.Error(), "more than 32 endpoints") || strings.Contains(err.Error(), "endpoint 34")) {
		t.Errorf("33 endpoints, then a bad entry: %q; want the cap's error, not the 34th entry's", err)
	}
}

// TestDiscoverEndpoints_LaterOptionWins_0102 (DE13): for Discover called
// directly, a later discovery-endpoints option replaces an earlier one, as a
// whole list.
func TestDiscoverEndpoints_LaterOptionWins_0102(t *testing.T) {
	for name, opts := range map[string][]llmprovider.Option{
		"two options":  {WithDiscoveryEndpoints("24131"), WithDiscoveryEndpoints("24132")},
		"env, option":  {DiscoveryEndpointsFromEnv((&lookup0102{value: "24131"}).get), WithDiscoveryEndpoints("24132")},
		"option, env ": {WithDiscoveryEndpoints("24131"), DiscoveryEndpointsFromEnv((&lookup0102{value: "24132"}).get)},
	} {
		g := &guard0102{t: t, refuse: map[string]bool{at(24132): true}}
		if _, err := Discover(context.Background(), append([]llmprovider.Option{g.client()}, opts...)...); err != nil {
			t.Errorf("%s: %v", name, err)
		}
		if got := g.requests(); !slices.Equal(got, []string{"127.0.0.1:24132 /v1/models"}) {
			t.Errorf("%s: requests %q; want the later list alone", name, got)
		}
	}
}

// TestDiscoverEndpoints_SliceCopied_0102 (DE17): the option copies the
// caller's list: an edit after WithDiscoveryEndpoints changes nothing, and
// one made while Discover runs is no race (run under -race).
func TestDiscoverEndpoints_SliceCopied_0102(t *testing.T) {
	list := []string{"24141"}
	opt := WithDiscoveryEndpoints(list...)
	list[0] = "24142"
	g := &guard0102{t: t, refuse: map[string]bool{at(24141): true}}
	if _, err := Discover(context.Background(), g.client(), opt); err != nil {
		t.Error(err)
	}
	if got := g.requests(); !slices.Equal(got, []string{"127.0.0.1:24141 /v1/models"}) {
		t.Errorf("after an edit: requests %q; want 24141's, as the option was given", got)
	}

	done := make(chan struct{})
	go func() {
		defer close(done)
		list[0] = "24143"
	}()
	g = &guard0102{t: t, refuse: map[string]bool{at(24141): true}}
	if _, err := Discover(context.Background(), g.client(), opt); err != nil {
		t.Error(err)
	}
	<-done
	if got := g.requests(); !slices.Equal(got, []string{"127.0.0.1:24141 /v1/models"}) {
		t.Errorf("during an edit: requests %q; want 24141's, as the option was given", got)
	}
}

// TestDiscoverEndpoints_NewRefuses_0102 (DE18): every New refuses the
// option, by its value's type, whatever the id, bare or inside For.
func TestDiscoverEndpoints_NewRefuses_0102(t *testing.T) {
	base := llmprovider.WithBaseURL("http://127.0.0.1:24151")
	opt := WithDiscoveryEndpoints("24151")
	env := DiscoveryEndpointsFromEnv((&lookup0102{value: "24151"}).get)
	for name, opts := range map[string][]llmprovider.Option{
		"WithID(chatcompat)":          {WithID("chatcompat"), base, opt},
		"WithID(acme)":                {WithID("acme"), base, opt},
		"For(chatcompat), acme":       {WithID("acme"), base, llmprovider.For("chatcompat", opt)},
		"For(chatcompat), chatcompat": {WithID("chatcompat"), base, llmprovider.For("chatcompat", opt)},
		"the variable's, chatcompat":  {WithID("chatcompat"), base, env},
	} {
		if _, err := New(opts...); !errors.Is(err, llmprovider.ErrInvalidRequest) {
			t.Errorf("New, %s: %v; want ErrInvalidRequest", name, err)
		}
	}
	for name, build := range map[string]func() (llmprovider.Provider, error){
		"ollama.New":                 func() (llmprovider.Provider, error) { return ollama.New(opt) },
		"ollama.New, the variable's": func() (llmprovider.Provider, error) { return ollama.New(env) },
	} {
		if _, err := build(); !errors.Is(err, llmprovider.ErrInvalidRequest) {
			t.Errorf("%s: %v; want ErrInvalidRequest", name, err)
		}
	}
}

// barrier0102 holds each request until n have arrived, or until release is
// closed; arrived counts them.
type barrier0102 struct {
	n       int
	mu      sync.Mutex
	arrived int
	all     chan struct{}
	release chan struct{}
}

func newBarrier(n int) *barrier0102 {
	return &barrier0102{n: n, all: make(chan struct{}), release: make(chan struct{})}
}

func (b *barrier0102) hold(r *http.Request) {
	b.mu.Lock()
	b.arrived++
	if b.arrived == b.n {
		close(b.all)
	}
	b.mu.Unlock()
	select {
	case <-b.all:
	case <-b.release:
	case <-r.Context().Done():
	}
}

func (b *barrier0102) count() int {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.arrived
}

// await is the barrier's event: all n arrived. The 10 s wait only ends a
// broken run, failing it and releasing every held request; done is Discover
// returning first with the barrier still open, which also fails it; when both
// are ready, the barrier is the outcome (0102-MADR DE19).
func (b *barrier0102) await(t *testing.T, done <-chan struct{}) {
	t.Helper()
	timer := time.NewTimer(10 * time.Second)
	defer timer.Stop()
	select {
	case <-b.all:
	case <-done:
		// The last arrival closes all and Discover then returns at once, so
		// both channels can be ready when this select runs, and select picks
		// among ready cases at random. Only a Discover that returned with all
		// still open is early.
		select {
		case <-b.all:
		default:
			t.Errorf("Discover returned before the barrier: %d of %d", b.count(), b.n)
		}
	case <-timer.C:
		t.Errorf("barrier not met: %d of %d", b.count(), b.n)
	}
	close(b.release)
}

// TestDiscoverEndpoints_AllAtOnce_0102 (DE19): every endpoint is asked at
// once, for N = 1, 7 and 32: each request is held until all N have arrived,
// which only asks made at once can meet.
func TestDiscoverEndpoints_AllAtOnce_0102(t *testing.T) {
	t.Cleanup(probebound.Lengthen())
	for _, n := range []int{1, 7, 32} {
		b := newBarrier(n)
		g := &guard0102{t: t, answer: map[string]reply0102{}, hold: b.hold}
		var list []string
		for i := range n {
			port := 24300 + i
			list = append(list, strconv.Itoa(port))
			g.answer[at(port)] = listing0102("m")
		}
		done := make(chan struct{})
		var got []Server
		var err error
		go func() {
			defer close(done)
			got, err = Discover(context.Background(), g.client(), WithDiscoveryEndpoints(list...))
		}()
		b.await(t, done)
		<-done
		if err != nil || len(got) != n {
			t.Errorf("N = %d: %d servers, %v; want %d", n, len(got), err, n)
		}
	}
}

// TestDiscoverEndpoints_BoundPerAsk_0102 (DE19): each request's context
// carries a deadline no later than its start plus the bound.
func TestDiscoverEndpoints_BoundPerAsk_0102(t *testing.T) {
	var mu sync.Mutex
	var bad []string
	g := &guard0102{t: t, answer: map[string]reply0102{}, hold: func(r *http.Request) {
		dl, ok := r.Context().Deadline()
		left := time.Until(dl)
		if !ok || left > probebound.Discover() {
			mu.Lock()
			bad = append(bad, fmt.Sprintf("%s: deadline %v, %v left", r.URL.Host, ok, left))
			mu.Unlock()
		}
	}}
	g.answer[at(24161)], g.answer[at(24162)] = listing0102("m"), listing0102("m")
	if _, err := Discover(context.Background(), g.client(), WithDiscoveryEndpoints("24161", "24162")); err != nil {
		t.Error(err)
	}
	if n := len(g.requests()); n != 2 {
		t.Errorf("%d requests; want 2", n)
	}
	if len(bad) > 0 {
		t.Errorf("requests past the bound %v: %q", probebound.Discover(), bad)
	}
}

// TestDiscoverEndpoints_EndedContext_0102 (DE19, DE59): a run context
// cancelled while the transport holds the requests, or before the call, is
// Discover's error matching context.Canceled, with no servers; one whose
// deadline has passed matches context.DeadlineExceeded and not
// context.Canceled.
func TestDiscoverEndpoints_EndedContext_0102(t *testing.T) {
	t.Cleanup(probebound.Lengthen())
	t.Run("cancelled_while_held", func(t *testing.T) {
		b := newBarrier(2)
		g := &guard0102{t: t, answer: map[string]reply0102{at(24171): listing0102("m"), at(24172): listing0102("m")},
			hold: func(r *http.Request) {
				b.mu.Lock()
				b.arrived++
				if b.arrived == b.n {
					close(b.all)
				}
				b.mu.Unlock()
				select {
				case <-r.Context().Done():
				case <-b.release:
				}
			}}
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		done := make(chan struct{})
		var got []Server
		var err error
		go func() {
			defer close(done)
			got, err = Discover(ctx, g.client(), WithDiscoveryEndpoints("24171", "24172"))
		}()
		timer := time.NewTimer(10 * time.Second)
		defer timer.Stop()
		select {
		case <-b.all:
			cancel()
		case <-done:
			t.Errorf("Discover returned before both requests were held: %d of 2", b.count())
		case <-timer.C:
			t.Errorf("barrier not met: %d of 2", b.count())
		}
		close(b.release)
		<-done
		if !errors.Is(err, context.Canceled) || got != nil {
			t.Errorf("Discover = %+v, %v; want no servers and context.Canceled", got, err)
		}
	})
	t.Run("ended_before_call", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		g := &guard0102{t: t, refuse: map[string]bool{at(24173): true}}
		got, err := Discover(ctx, g.client(), WithDiscoveryEndpoints("24173"))
		if !errors.Is(err, context.Canceled) || got != nil {
			t.Errorf("Discover = %+v, %v; want no servers and context.Canceled", got, err)
		}
	})
	t.Run("deadline_passed", func(t *testing.T) {
		ctx, cancel := context.WithDeadline(context.Background(), time.Unix(1, 0))
		defer cancel()
		g := &guard0102{t: t, refuse: map[string]bool{at(24174): true}}
		got, err := Discover(ctx, g.client(), WithDiscoveryEndpoints("24174"))
		if !errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) || got != nil {
			t.Errorf("Discover = %+v, %v; want no servers and context.DeadlineExceeded, not context.Canceled", got, err)
		}
	})
}

// TestDiscoverEndpoints_IPv6_0102 (DE20): [::1]:N is asked at
// http://[::1]:N/v1/models, and its server's BaseURL and label keep the
// brackets; no socket is opened.
func TestDiscoverEndpoints_IPv6_0102(t *testing.T) {
	t.Cleanup(probebound.Lengthen())
	g := &guard0102{t: t, answer: map[string]reply0102{"[::1]:24181": listing0102("m")}}
	got, err := Discover(context.Background(), g.client(), WithDiscoveryEndpoints("[::1]:24181"))
	if err != nil || len(got) != 1 || got[0].BaseURL != "http://[::1]:24181/v1" || got[0].Label != "[::1]:24181" {
		t.Errorf("Discover = %+v, %v; want BaseURL http://[::1]:24181/v1, label [::1]:24181", got, err)
	}
	if reqs := g.requests(); !slices.Equal(reqs, []string{"[::1]:24181 /v1/models"}) {
		t.Errorf("requests %q; want [::1]:24181's listing", reqs)
	}
}

// TestDiscoverEndpoints_IPv6Listener_0102 (DE20): a server listening on
// [::1] alone, on a free port, is found there; skipped when the host cannot
// bind [::1].
func TestDiscoverEndpoints_IPv6Listener_0102(t *testing.T) {
	t.Cleanup(probebound.Lengthen())
	port := nettest.Port(t)
	l, err := net.Listen("tcp6", net.JoinHostPort("::1", strconv.Itoa(port)))
	if err != nil {
		t.Skipf("[::1] cannot be bound here: %v", err)
	}
	srv := &http.Server{ReadHeaderTimeout: 10 * time.Second, Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		status, body := listing0102("m")(r)
		w.WriteHeader(status)
		_, _ = io.WriteString(w, body)
	})}
	go func() { _ = srv.Serve(l) }()
	t.Cleanup(func() { _ = srv.Close() })
	entry := net.JoinHostPort("::1", strconv.Itoa(port))
	// The client dials entry alone: any other address fails the test,
	// naming it, and is refused without a dial (DE26).
	var d net.Dialer
	client := &http.Client{Transport: &http.Transport{DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
		if addr != entry {
			t.Errorf("a dial to %s; want %s alone", addr, entry)
			return nil, &net.OpError{Op: "dial", Net: network, Err: syscall.ECONNREFUSED}
		}
		return d.DialContext(ctx, network, addr)
	}}}
	got, err := Discover(context.Background(), llmprovider.WithHTTPClient(client), WithDiscoveryEndpoints(entry))
	if err != nil || len(got) != 1 || got[0].BaseURL != "http://"+entry+"/v1" {
		t.Errorf("Discover = %+v, %v; want the server at http://%s/v1", got, err, entry)
	}
}

// TestDiscoverEndpoints_NotOllama_0102 (DE23): a listing with no dialect
// marks is labelled by host and port, never "Ollama"; an HTML 200 and a 404
// are no server; a 401 is a server that needs a key.
func TestDiscoverEndpoints_NotOllama_0102(t *testing.T) {
	t.Cleanup(probebound.Lengthen())
	g := &guard0102{t: t, answer: map[string]reply0102{
		at(24191): listing0102("m1", "m2"),
		at(24192): func(*http.Request) (int, string) { return http.StatusOK, `<html>hello</html>` },
		at(24193): func(*http.Request) (int, string) { return http.StatusNotFound, `{}` },
		at(24194): func(*http.Request) (int, string) { return http.StatusUnauthorized, `{}` },
	}}
	got, err := Discover(context.Background(), g.client(), WithDiscoveryEndpoints("24191", "24192", "24193", "24194"))
	if err != nil || len(got) != 2 {
		t.Fatalf("Discover = %+v, %v; want the listing and the 401", got, err)
	}
	if got[0].Label != "127.0.0.1:24191" || got[0].NeedsKey || !slices.Equal(got[0].Models, []string{"m1", "m2"}) {
		t.Errorf("the listing: %+v; want label 127.0.0.1:24191 and its two models", got[0])
	}
	if got[1].BaseURL != "http://127.0.0.1:24194/v1" || !got[1].NeedsKey || got[1].Label == "Ollama" {
		t.Errorf("the 401: %+v; want a server that needs a key, labelled by host and port", got[1])
	}
}

// TestDiscoverEndpoints_Concurrent_0102 (DE24): two calls at once with
// different lists each get their own result, 50 rounds (run under -race).
func TestDiscoverEndpoints_Concurrent_0102(t *testing.T) {
	t.Cleanup(probebound.Lengthen())
	g := &guard0102{t: t, answer: map[string]reply0102{at(24201): listing0102("a"), at(24202): listing0102("b")}}
	for round := range 50 {
		var wg sync.WaitGroup
		for _, port := range []int{24201, 24202} {
			wg.Go(func() {
				got, err := Discover(context.Background(), g.client(), WithDiscoveryEndpoints(strconv.Itoa(port)))
				if want := []string{"http://" + at(port) + "/v1"}; err != nil || !slices.Equal(baseURLs(got), want) {
					t.Errorf("round %d, list %d: %q, %v; want %q", round, port, baseURLs(got), err, want)
				}
			})
		}
		wg.Wait()
	}
}

// TestDiscoverEndpoints_HostIndependent_0102 (DE26): with an override naming
// one free port, the guard sees that port alone, whatever the host runs on
// the defaults.
func TestDiscoverEndpoints_HostIndependent_0102(t *testing.T) {
	port := nettest.Port(t)
	g := &guard0102{t: t, refuse: map[string]bool{at(port): true}}
	if _, err := Discover(context.Background(), g.client(), WithDiscoveryEndpoints(strconv.Itoa(port))); err != nil {
		t.Error(err)
	}
	if got := g.requests(); !slices.Equal(got, []string{at(port) + " /v1/models"}) {
		t.Errorf("requests %q; want %s's alone", got, at(port))
	}
}

// TestDiscoverEndpoints_Spellings_0102 (DE36): an IPv4-mapped literal is
// refused, saying to write the IPv4 address; other spellings of ::1 are one
// address, asked once in its canonical spelling.
func TestDiscoverEndpoints_Spellings_0102(t *testing.T) {
	t.Cleanup(probebound.Lengthen())
	g := &guard0102{t: t, refuse: map[string]bool{"127.0.0.1:24211": true}}
	_, err := Discover(context.Background(), g.client(), WithDiscoveryEndpoints("[::ffff:127.0.0.1]:24211"))
	wantRefused(t, "[::ffff:127.0.0.1]:24211", err, g)
	if err != nil && !strings.Contains(err.Error(), "an IPv4-mapped address; write the IPv4 address") {
		t.Errorf("the mapped form: %q; want its reason", err)
	}
	g = &guard0102{t: t, answer: map[string]reply0102{"[::1]:24212": listing0102("m")}}
	got, err := Discover(context.Background(), g.client(), WithDiscoveryEndpoints("[0::1]:24212", "[0:0:0:0:0:0:0:1]:24212"))
	if err != nil || len(got) != 1 || got[0].BaseURL != "http://[::1]:24212/v1" || got[0].Label != "[::1]:24212" {
		t.Errorf("Discover = %+v, %v; want one server at http://[::1]:24212/v1, labelled [::1]:24212", got, err)
	}
	if reqs := g.requests(); !slices.Equal(reqs, []string{"[::1]:24212 /v1/models"}) {
		t.Errorf("requests %q; want one, at [::1]:24212", reqs)
	}
}

// TestDiscoveryEndpointsFromEnv_NilReader_0102 (DE37): a nil reader reads
// nothing: Discover asks the defaults and returns no error.
func TestDiscoveryEndpointsFromEnv_NilReader_0102(t *testing.T) {
	g := &guard0102{t: t, refuse: refuseDefaults()}
	got, err := Discover(context.Background(), g.client(), DiscoveryEndpointsFromEnv(nil))
	if err != nil || len(got) != 0 || len(g.requests()) != len(defaultHosts0102) {
		t.Errorf("Discover = %+v, %v, %d requests; want the seven defaults asked, no error", got, err, len(g.requests()))
	}
}

// TestDiscoverEndpoints_SilentIsNoServer_0102 (DE58): an ask refused at
// dial and an ask held until its bound ends are each no server, and neither
// is Discover's error; the fake dialer runs on every OS.
func TestDiscoverEndpoints_SilentIsNoServer_0102(t *testing.T) {
	g := &guard0102{t: t, refuse: map[string]bool{at(24221): true},
		answer: map[string]reply0102{at(24222): listing0102("m")},
		hold:   func(r *http.Request) { <-r.Context().Done() }}
	got, err := Discover(context.Background(), g.client(), WithDiscoveryEndpoints("24221", "24222"))
	if err != nil || len(got) != 0 {
		t.Errorf("Discover = %+v, %v; want no server and no error", got, err)
	}
	if hosts := sortedHosts(g.requests()); !slices.Equal(hosts, []string{at(24221), at(24222)}) {
		t.Errorf("asked %q; want both", hosts)
	}
}

// records0102 is a slog handler that keeps every record.
type records0102 struct {
	mu   sync.Mutex
	recs []slog.Record
}

func (h *records0102) Enabled(context.Context, slog.Level) bool { return true }

func (h *records0102) Handle(_ context.Context, r slog.Record) error {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.recs = append(h.recs, r.Clone())
	return nil
}

func (h *records0102) WithAttrs([]slog.Attr) slog.Handler { return h }

func (h *records0102) WithGroup(string) slog.Handler { return h }

// TestDiscoverEndpoints_NoServerLogged_0102 (DE58, the Debug-line sub-case
// of the 2026-12-26 Phase 1 code review): an endpoint with no server is
// logged once at Debug, naming the endpoint alone, never the transport's
// error, whose text here holds a planted secret; a found server is not
// logged.
func TestDiscoverEndpoints_NoServerLogged_0102(t *testing.T) {
	t.Cleanup(probebound.Lengthen())
	const secret = "sk-planted-0102"
	g := &guard0102{t: t, refuse: map[string]bool{at(24241): true},
		answer:    map[string]reply0102{at(24242): listing0102("m")},
		refuseErr: errors.New("dial tcp: refused by a proxy holding token " + secret)}
	h := &records0102{}
	got, err := Discover(context.Background(), g.client(), llmprovider.WithLogger(slog.New(h)),
		WithDiscoveryEndpoints("24241", "24242"))
	if err != nil || !slices.Equal(baseURLs(got), []string{"http://" + at(24242) + "/v1"}) {
		t.Errorf("Discover = %q, %v; want the server on 24242 alone", baseURLs(got), err)
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	var lines []string
	for _, r := range h.recs {
		var attrs []string
		r.Attrs(func(a slog.Attr) bool {
			attrs = append(attrs, a.Key+"="+a.Value.String())
			return true
		})
		line := r.Level.String() + " " + r.Message + " " + strings.Join(attrs, " ")
		if strings.Contains(line, secret) {
			t.Errorf("a log line holds the transport's secret: %q", line)
		}
		if r.Message == "llmprovider: chatcompat: no server at a discovery endpoint" {
			lines = append(lines, line)
		}
	}
	want := []string{"DEBUG llmprovider: chatcompat: no server at a discovery endpoint endpoint=" + at(24241)}
	if !slices.Equal(lines, want) {
		t.Errorf("no-server lines %q; want %q", lines, want)
	}
}

// TestDiscoverEndpoints_RedirectNotFollowed_0102 (DE61, tied to DE7): an
// endpoint answering a redirect, to a remote host or to another loopback
// port that would answer a listing, is no server, and the Location is never
// asked; the caller's client is not changed.
func TestDiscoverEndpoints_RedirectNotFollowed_0102(t *testing.T) {
	t.Cleanup(probebound.Lengthen())
	for name, to := range map[string]string{
		"a remote host":           "http://192.0.2.1:24232/v1/models",
		"another loopback port":   "http://" + at(24233) + "/v1/models",
		"a relative path, itself": "/v1/models?again=1",
	} {
		for _, status := range []int{http.StatusFound, http.StatusTemporaryRedirect} {
			g := &guard0102{t: t, answer: map[string]reply0102{
				at(24231): func(*http.Request) (int, string) { return status, `{}` },
				at(24233): listing0102("m"),
			}, location: map[string]string{at(24231): to}}
			client := &http.Client{Transport: g}
			got, err := Discover(context.Background(), llmprovider.WithHTTPClient(client), WithDiscoveryEndpoints("24231"))
			if err != nil || len(got) != 0 {
				t.Errorf("%d to %s: Discover = %+v, %v; want no server, no error", status, name, got, err)
			}
			if reqs := g.requests(); !slices.Equal(reqs, []string{at(24231) + " /v1/models"}) {
				t.Errorf("%d to %s: requests %q; want 24231's listing alone, the redirect not followed", status, name, reqs)
			}
			if client.CheckRedirect != nil {
				t.Errorf("%d to %s: the caller's client was changed: CheckRedirect set", status, name)
			}
		}
	}
}

// TestDiscoverEndpoints_BracketedIPv4Refused_0102 (DE62): an IPv4 address in
// brackets is refused as malformed, whatever the source, saying brackets are
// for IPv6 only, and nothing is asked.
func TestDiscoverEndpoints_BracketedIPv4Refused_0102(t *testing.T) {
	refuse := refuseDefaults()
	refuse["127.0.0.2:24251"] = true
	for _, entry := range []string{"[127.0.0.1]:1234", "[127.0.0.2]:24251"} {
		for source, opt := range map[string]llmprovider.Option{
			"option":   WithDiscoveryEndpoints(entry),
			"variable": DiscoveryEndpointsFromEnv((&lookup0102{value: entry}).get),
		} {
			g := &guard0102{t: t, refuse: refuse}
			_, err := Discover(context.Background(), g.client(), opt)
			wantRefused(t, source+" "+entry, err, g)
			if err != nil && !strings.Contains(err.Error(), "brackets are for an IPv6 address only") {
				t.Errorf("%s %s: %q; want the bracket reason", source, entry, err)
			}
		}
	}
}
