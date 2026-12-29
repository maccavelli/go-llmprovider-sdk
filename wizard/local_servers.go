package wizard

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"sync"

	"github.com/maccavelli/go-llmprovider-sdk/internal/probebound"
	"github.com/maccavelli/go-llmprovider-sdk/llmprovider"
	"github.com/maccavelli/go-llmprovider-sdk/llmprovider/providers/chatcompat"
)

// The reasons a found server is listed unavailable (0102-MADR DE44, DE67).
const (
	reasonOllama = "this application cannot use Ollama"
	reasonChat   = "this application cannot use a Chat Completions server"
	// reasonOllamaOff is an identified Ollama's when Options.Providers
	// leaves ollama out (DE67).
	reasonOllamaOff = "Ollama is not enabled in this application"
)

// versionShape is the start of a version Ollama's GET /api/version gives:
// digits, a dot, digits, a dot and digits, as 0.13.1 or 0.5.7-rc1 (0102-MADR
// DE42).
var versionShape = regexp.MustCompile(`^\d+\.\d+\.\d+`)

// versionLimit is the most of an /api/version reply the probe reads: a
// larger body is not Ollama's (DE42).
const versionLimit = 4 << 10

// foundServers is what a run that looked for the servers learned about the
// ones it found, besides the local-<port> descriptors it registered: the
// Ollama rows, the rows that cannot be chosen, the registered ids the menu
// hides, and why an id has no descriptor. It is built once, before the menu,
// and never written after (0102-MADR DE43, DE44, DE50, DE52).
type foundServers struct {
	// ollama are the identified Ollamas offered as provider ollama at their
	// own endpoint, in list order.
	ollama []foundRow
	// unavailable are the servers the consumer cannot run, in list order.
	unavailable []foundRow
	// hidden are the registered local-<port> ids the menu does not list, since
	// the server is offered as an ollama row: ResolveCredential still finds
	// them (DE52).
	hidden map[llmprovider.ProviderID]bool
	// reasons is, for each found server's local-<port> id with no registered
	// descriptor, why: ResolveCredential says so (DE52).
	reasons map[llmprovider.ProviderID]string
}

// foundRow is one found server's menu row that is not a registered
// descriptor.
type foundRow struct {
	// descriptor is an ollama row's: the Registry's Ollama descriptor with
	// the row's label, notes and endpoint.
	descriptor llmprovider.Descriptor
	// id is the server's local-<port> id.
	id llmprovider.ProviderID
	// label, detail and reason are an unavailable row's.
	label, detail, reason string
}

// listed reports a found row the menu holds besides the registered ones.
func (f *foundServers) listed() bool { return f != nil && len(f.ollama)+len(f.unavailable) > 0 }

// withLocalServers is o for a run under Options.LocalServers: a Registry of
// the caller's descriptors, each built by the caller's Registry, then each
// server chatcompat.Discover finds on this machine, and Providers, when set,
// with the found ids. o is a copy, and Providers is cloned before it grows,
// so the caller's Options are not changed (0066-MADR V5, Q2 (a); its
// amendment "Q2 (a)'s details"). Discover asks where discoveryOption says
// (0102-MADR DE13). An ended ctx gives its error, wrapped; so does a
// discovery-endpoints value Discover refuses, naming
// Options.LocalServerEndpoints when it was the source (DE16, DE25), and a
// blank Options.LocalServerProviders entry (DE40).
//
// With Options.LocalServerProviders set, each server found is also sent one
// GET /api/version, all at once, and offered as the declaration says: an
// identified Ollama as provider ollama when Providers allow it, a server that
// can be run as a local-<port> row, any other as a row that cannot be chosen
// (DE42 to DE44, DE53, DE57, DE66, DE67). Without it no probe is sent and every server is a local-<port>
// row, as before (DE41).
func withLocalServers(ctx context.Context, o Options) (Options, error) {
	declared, err := declaration(o)
	if err != nil {
		return Options{}, fmt.Errorf("wizard: look for the servers on this machine (Options.LocalServerProviders): %w", err)
	}
	var probe probeClient
	if len(declared) > 0 {
		if probe, err = newProbeClient(o); err != nil {
			return Options{}, fmt.Errorf("wizard: look for the servers on this machine: %w", err)
		}
	}
	var opts []llmprovider.Option
	if o.HTTPClient != nil {
		// Discover is given the client and the endpoints only:
		// ProviderOptions may hold an option it refuses (the amendment, C45).
		opts = append(opts, llmprovider.WithHTTPClient(o.HTTPClient))
	}
	endpoints, fromField := discoveryOption(o)
	servers, err := chatcompat.Discover(ctx, append(opts, endpoints)...)
	if err != nil {
		if fromField && errors.Is(err, llmprovider.ErrInvalidRequest) {
			return Options{}, fmt.Errorf("wizard: look for the servers on this machine (Options.LocalServerEndpoints): %w", err)
		}
		return Options{}, fmt.Errorf("wizard: look for the servers on this machine: %w", err)
	}
	callers, reg := o.registry(), llmprovider.NewRegistry()
	// offered holds each port a local provider of the Registry has, true when
	// that provider is not Ollama's: such a port's server is never probed or
	// listed again (DE66), while Ollama's port is probed under a declaration
	// (DE57).
	offered := map[string]bool{}
	for _, d := range callers.Descriptors() {
		if err := reg.Register(d, func(opts ...llmprovider.Option) (llmprovider.Provider, error) {
			return callers.New(d.ID, opts...)
		}); err != nil {
			return Options{}, err
		}
		if port, ok := localPort(d); ok {
			offered[port] = offered[port] || d.ID != llmprovider.ProviderOllama
		}
	}
	found := candidates(servers, reg, offered, len(declared) > 0)
	if len(declared) > 0 && len(found) > 0 {
		identify(ctx, probe, found)
		// The run's end is told by ctx itself, never by a probe's own error:
		// a probe's bound ends it with context.DeadlineExceeded too (DE59).
		if err := ctx.Err(); err != nil {
			return Options{}, fmt.Errorf("wizard: look for the servers on this machine: %w", err)
		}
	}
	allow := slices.Clone(o.Providers)
	run := &foundServers{hidden: map[llmprovider.ProviderID]bool{}, reasons: map[llmprovider.ProviderID]string{}}
	ollamaBase, haveOllama := callers.Descriptor(llmprovider.ProviderOllama)
	// A found server is offered as provider ollama only when the run's
	// Providers allow it (DE67).
	enabled := len(o.Providers) == 0 || slices.Contains(o.Providers, llmprovider.ProviderOllama)
	haveOllama = haveOllama && enabled
	for _, c := range found {
		d := chatcompat.Descriptor(c.id, serverLabel(c.server, c.u.Host))
		d.DefaultBaseURL, d.Notes = c.server.BaseURL, serverNotes(c.server)
		if len(declared) == 0 {
			register(reg, d, &allow)
			continue
		}
		if c.onRegistryPort && c.ollama {
			// An Ollama on the Registry's own port: its row offers it (DE57).
			continue
		}
		asOllama := c.ollama && slices.Contains(declared, llmprovider.ProviderOllama) && haveOllama
		asChat := slices.Contains(declared, chatcompat.Family)
		if asChat {
			register(reg, d, &allow)
		} else {
			run.reasons[c.id] = reasonChat
		}
		switch {
		case asOllama:
			if asChat {
				run.hidden[c.id] = true
			}
			od := ollamaBase
			od.Label, od.DefaultBaseURL, od.Notes = "Ollama ("+c.u.Host+")", "http://"+c.u.Host, serverNotes(c.server)
			run.ollama = append(run.ollama, foundRow{descriptor: od, id: c.id})
		case !asChat:
			row := foundRow{id: c.id, label: d.Label, reason: reasonChat}
			if c.ollama {
				row.label, row.reason = "Ollama ("+c.u.Host+")", reasonOllama
				if !enabled {
					row.reason = reasonOllamaOff
				}
			}
			row.detail = d.Notes + "; unsupported: " + row.reason
			run.unavailable = append(run.unavailable, row)
		}
	}
	o.Registry, o.Providers, o.found = reg, allow, run
	return o, nil
}

// register adds d, the descriptor of a found server, to reg as a
// local-<port> provider built by chatcompat.New, and to allow when the run
// restricts its providers. A caller's own provider with the id stays: it was
// never a candidate.
func register(reg *llmprovider.Registry, d llmprovider.Descriptor, allow *[]llmprovider.ProviderID) {
	if reg.Register(d, func(opts ...llmprovider.Option) (llmprovider.Provider, error) {
		return chatcompat.New(append(slices.Clone(opts), chatcompat.WithID(d.ID))...)
	}) != nil {
		return
	}
	if len(*allow) > 0 {
		*allow = append(*allow, d.ID)
	}
}

// candidate is one found server the run offers: its parsed address, its
// local-<port> id, whether it is on the port of a local provider the Registry
// holds, and, once identify has run, whether it answered as Ollama.
type candidate struct {
	server         chatcompat.Server
	u              *url.URL
	id             llmprovider.ProviderID
	onRegistryPort bool
	ollama         bool
}

// candidates are the found servers a run offers or probes, in list order: of
// two servers with one port the first (0102-MADR DE21); none whose local-<port>
// id the caller registered itself, which stays (as before); and, with no
// declaration, none on the port of a local provider the Registry holds, which
// is offered already (C6). With a declaration the server on Ollama's port is a
// candidate too, to be probed (DE57), but not one on the port of any other
// local provider (DE66). offered is as withLocalServers builds it.
func candidates(servers []chatcompat.Server, reg *llmprovider.Registry, offered map[string]bool, declared bool) []*candidate {
	var out []*candidate
	seen := map[string]bool{}
	for _, s := range servers {
		u, err := url.Parse(s.BaseURL)
		if err != nil || seen[u.Port()] {
			continue
		}
		other, onRegistry := offered[u.Port()]
		if onRegistry && (!declared || other) {
			continue
		}
		id := llmprovider.ProviderID("local-" + u.Port())
		if _, held := reg.Descriptor(id); held {
			continue
		}
		seen[u.Port()] = true
		out = append(out, &candidate{server: s, u: u, id: id, onRegistryPort: onRegistry})
	}
	return out
}

// declaration is the run's LocalServerProviders, copied, with a repeated
// entry counted once; a blank entry is an error matching
// llmprovider.ErrInvalidRequest, naming its position (0102-MADR DE17, DE40).
func declaration(o Options) ([]llmprovider.ProviderID, error) {
	var out []llmprovider.ProviderID
	for i, id := range o.LocalServerProviders {
		if strings.TrimSpace(string(id)) == "" {
			return nil, fmt.Errorf("%w: entry %d is blank", llmprovider.ErrInvalidRequest, i+1)
		}
		if !slices.Contains(out, id) {
			out = append(out, id)
		}
	}
	return out, nil
}

// probeClient is what identify asks with: the caller's client, or the
// default one, and the User-Agent of the caller's identity.
type probeClient struct {
	client    *http.Client
	userAgent string
}

// newProbeClient resolves the options of the Ollama endpoint check, the
// identity then the client, so that a value no request could carry ends the
// run with an error matching llmprovider.ErrInvalidRequest before any
// request (0102-MADR DE42).
func newProbeClient(o Options) (probeClient, error) {
	opts := o.identityOptions()
	if o.HTTPClient != nil {
		opts = append(opts, llmprovider.WithHTTPClient(o.HTTPClient))
	}
	st, err := llmprovider.ResolveOptions(llmprovider.ProviderOllama, opts)
	if err != nil {
		return probeClient{}, err
	}
	return probeClient{client: noRedirects(st.HTTPClient()), userAgent: st.UserAgent()}, nil
}

// noRedirects is a copy of c that follows no redirect: a 3xx reply is the
// probe's answer, which is not Ollama, so a probe never leaves the checked
// loopback address for the one a Location names (0102-MADR DE64). c is not
// changed.
func noRedirects(c *http.Client) *http.Client {
	probe := *c
	probe.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	return &probe
}

// identify sends each candidate one GET /api/version, all at once, and sets
// ollama on those that answer as Ollama does. It keeps no state between runs
// (0102-MADR DE42, DE53).
func identify(ctx context.Context, p probeClient, found []*candidate) {
	var wg sync.WaitGroup
	for _, c := range found {
		wg.Go(func() { c.ollama = p.isOllama(ctx, c.u.Host) })
	}
	wg.Wait()
}

// isOllama asks host's GET /api/version, with no key, within
// probebound.Identify's bound: it is Ollama when the reply is 200 and its
// body, at most 4 KiB, is a JSON object whose version is a string that
// starts with digits, a dot, digits, a dot and digits. Any other reply, a
// redirect, an ask its bound ends and no reply at all are not (0102-MADR
// DE42, DE48, DE64). host is the canonical address of a found server, an IPv6
// literal bracketed, so it is a loopback address and never the network.
func (p probeClient) isOllama(ctx context.Context, host string) (ollama bool) {
	ctx, cancel := context.WithTimeout(ctx, probebound.Identify())
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://"+host+"/api/version", http.NoBody)
	if err != nil {
		return false
	}
	req.Header.Set("User-Agent", p.userAgent)
	resp, err := p.client.Do(req)
	if err != nil {
		return false
	}
	defer func() {
		// A reply whose body cannot be closed is one the probe cannot vouch
		// for: not Ollama, the answer that leaves the server a plain one.
		if resp.Body.Close() != nil {
			ollama = false
		}
	}()
	if resp.StatusCode != http.StatusOK {
		return false
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, versionLimit+1))
	if err != nil || len(body) > versionLimit {
		return false
	}
	var reply struct {
		Version string `json:"version"`
	}
	return json.Unmarshal(body, &reply) == nil && versionShape.MatchString(reply.Version)
}

// discoveryOption is the run's discovery-endpoints option, and whether
// Options.LocalServerEndpoints is its source: the field when set, as a whole
// list, else LLMPROVIDER_DISCOVERY_ENDPOINTS read through the run's
// LookupEnv, which is an option that changes nothing when the variable is
// unset; the variable is not read when the field is set (0102-MADR DE4,
// DE13, DE34). It is called only by a run that looks for the servers, so
// neither is read otherwise (DE15, DE35). WithDiscoveryEndpoints copies the
// field (DE17).
func discoveryOption(o Options) (llmprovider.Option, bool) {
	if len(o.LocalServerEndpoints) > 0 {
		return chatcompat.WithDiscoveryEndpoints(o.LocalServerEndpoints...), true
	}
	return chatcompat.DiscoveryEndpointsFromEnv(o.lookupEnv()), false
}

// localPort is the port of d's default endpoint when d runs on this machine
// at a loopback host, as Ollama does: a server found there is d.
func localPort(d llmprovider.Descriptor) (string, bool) {
	if !d.IsLocal {
		return "", false
	}
	u, err := url.Parse(d.DefaultBaseURL)
	if err != nil || !loopbackHost(u.Hostname()) || u.Port() == "" {
		return "", false
	}
	return u.Port(), true
}

// sameEndpoint reports whether the two URLs name one host and port, an IP
// literal compared by its address and a name by its lower-cased text.
func sameEndpoint(a, b string) bool {
	ua, errA := url.Parse(a)
	ub, errB := url.Parse(b)
	if errA != nil || errB != nil {
		return false
	}
	return hostKey(ua.Hostname()) == hostKey(ub.Hostname()) && ua.Port() == ub.Port()
}

// hostKey is host in a form two spellings of one address share.
func hostKey(host string) string {
	if ip := net.ParseIP(host); ip != nil {
		return ip.String()
	}
	return strings.ToLower(host)
}

// serverLabel names a found server in the menu: its dialect's name, or
// "Chat Completions server", with its address.
func serverLabel(s chatcompat.Server, host string) string {
	if s.Label == host {
		return fmt.Sprintf("Chat Completions server (%s)", host)
	}
	return fmt.Sprintf("%s (%s)", s.Label, host)
}

// serverNotes is a found server's menu detail.
func serverNotes(s chatcompat.Server) string {
	switch {
	case s.NeedsKey:
		return "running on this machine, wants a key"
	case len(s.Models) == 1:
		return "running on this machine, 1 model"
	}
	return fmt.Sprintf("running on this machine, %d models", len(s.Models))
}
