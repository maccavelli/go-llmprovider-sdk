package chatcompat

import (
	"fmt"
	"net"
	"slices"
	"strconv"
	"strings"

	"github.com/maccavelli/go-llmprovider-sdk/llmprovider"
)

// Discovery endpoints (0102-MADR DE1 to DE26, DE34 to DE37).

const (
	// envDiscoveryEndpoints names the variable DiscoveryEndpointsFromEnv
	// reads.
	envDiscoveryEndpoints = "LLMPROVIDER_DISCOVERY_ENDPOINTS"
	// sourceOption names WithDiscoveryEndpoints in an error.
	sourceOption = "WithDiscoveryEndpoints"
	// maxEndpoints bounds a list after duplicates are dropped: every entry
	// is asked at once, one socket and goroutine each. Chosen, unmeasured
	// (DE12).
	maxEndpoints = 32
)

// Family names, in wizard.Options.LocalServerProviders, every Chat
// Completions server the wizard could offer as a local-<port> row: a consumer
// that builds a found server with New(WithID(id), WithBaseURL(url)) lists it
// to say so. It is not the id of a provider a Registry holds, and New is not
// changed by it: a value to compare and to declare, safe for concurrent use
// (0102-MADR DE1, DE40).
const Family llmprovider.ProviderID = "chatcompat"

// endpoint is one loopback address Discover asks: host is the canonical
// text of a loopback IP literal, such as "127.0.0.1" or "::1".
type endpoint struct {
	host string
	port int
}

// address is e as a request's host, built by net.JoinHostPort, so an IPv6
// literal keeps its brackets (DE20).
func (e endpoint) address() string { return net.JoinHostPort(e.host, strconv.Itoa(e.port)) }

// endpointsValue is the value of WithDiscoveryEndpoints and
// DiscoveryEndpointsFromEnv: a copy of the entries as given, the source an
// error names, and whether each entry is trimmed first. Discover parses only
// the value that decides, the last (DE34); chatcompat.New refuses it by its
// type (DE18).
type endpointsValue struct {
	source  string
	entries []string
	trim    bool
}

// WithDiscoveryEndpoints makes Discover ask these endpoints, in this order,
// in place of the seven default ports: each "port", meaning 127.0.0.1:port,
// or "host:port", with host a loopback IP literal: 127.0.0.1, any
// 127.0.0.0/8 address, or [::1] in brackets. No scheme, path, query,
// fragment, user name, zone or host name is taken, nor an IPv4-mapped IPv6
// address, nor an IPv4 address in brackets, and no blank around an entry. A
// port is a decimal number from 1 to 65535, with no sign and no leading zero.
// Two spellings of one address are asked once, the first kept in its place,
// and at most 32 are taken. Discover returns an error matching
// llmprovider.ErrInvalidRequest, before any request, for no entry, for any
// entry it does not take, naming the entry's position and never the entry,
// and for a 33rd address (0102-MADR DE3, DE7 to DE12, DE25, DE36, DE62).
//
// It is a scoped option of this package, read by Discover alone: every
// provider's New refuses it, this package's New for any id, bare or inside
// llmprovider.For (DE18). Options apply in order, and the last
// discovery-endpoints option decides, as a whole list: an earlier one is
// replaced, unchecked (DE13, DE34). The option keeps a copy of endpoints, so
// a later change to the caller's slice changes nothing (DE17); it is safe for
// concurrent use.
func WithDiscoveryEndpoints(endpoints ...string) llmprovider.Option {
	return llmprovider.ScopedOption(scope, "chatcompat.WithDiscoveryEndpoints",
		endpointsValue{source: sourceOption, entries: slices.Clone(endpoints)})
}

// DiscoveryEndpointsFromEnv returns the discovery-endpoints option that
// LLMPROVIDER_DISCOVERY_ENDPOINTS sets, read through lookup: a
// comma-separated list of endpoints, as WithDiscoveryEndpoints takes them,
// each trimmed of blanks. A nil lookup, or the variable unset, empty or only
// blanks, gives an option that changes nothing and replaces no earlier
// discovery-endpoints option (DE5, DE34, DE37). A value with an empty item or
// an entry WithDiscoveryEndpoints would not take is never the default:
// Discover returns an error matching llmprovider.ErrInvalidRequest, naming
// the variable and the entry's position, before any request (DE6, DE25).
//
// It reads no process environment itself: the caller passes its reader, such
// as os.Getenv or the wizard's Options.LookupEnv. Options apply in order, so
// pass it before a WithDiscoveryEndpoints that should win (DE13). It is safe
// for concurrent use when lookup is.
func DiscoveryEndpointsFromEnv(lookup func(string) string) llmprovider.Option {
	var value string
	if lookup != nil {
		value = lookup(envDiscoveryEndpoints)
	}
	if strings.TrimSpace(value) == "" {
		// Unset: no value, which replaces nothing (DE5, DE34, DE37).
		return llmprovider.Option{}
	}
	return llmprovider.ScopedOption(scope, "chatcompat.DiscoveryEndpointsFromEnv",
		endpointsValue{source: envDiscoveryEndpoints, entries: strings.Split(value, ","), trim: true})
}

// isEndpoints reports whether v is a discovery-endpoints option's value.
func isEndpoints(v any) bool {
	_, ok := v.(endpointsValue)
	return ok
}

// endpointsOf is the list Discover asks: the last discovery-endpoints value
// among values, parsed, or the seven default ports on 127.0.0.1 when none is
// set (DE2, DE13, DE34).
func endpointsOf(values []any) ([]endpoint, error) {
	var last *endpointsValue
	for _, v := range values {
		if e, ok := v.(endpointsValue); ok {
			last = &e
		}
	}
	if last == nil {
		list := make([]endpoint, len(discoverPorts))
		for i, port := range discoverPorts {
			list[i] = endpoint{host: discoverHost, port: port}
		}
		return list, nil
	}
	return last.parse()
}

// parse is v's entries as endpoints, duplicates dropped, or the first
// refusal, an entry refused or the 33rd address, an error matching llmprovider.ErrInvalidRequest that names v's
// source, the entry's position and a fixed reason, never the entry (DE25).
func (v endpointsValue) parse() ([]endpoint, error) {
	if len(v.entries) == 0 {
		return nil, fmt.Errorf("chatcompat: %s: no endpoint; to look for no server, leave discovery off: %w",
			v.source, llmprovider.ErrInvalidRequest)
	}
	var list []endpoint
	for i, entry := range v.entries {
		if v.trim {
			entry = strings.TrimSpace(entry)
		}
		e, reason := parseEndpoint(entry)
		if reason != "" {
			return nil, fmt.Errorf("chatcompat: %s: endpoint %d: %s: %w", v.source, i+1, reason, llmprovider.ErrInvalidRequest)
		}
		if slices.Contains(list, e) {
			continue
		}
		list = append(list, e)
		// Refused at the first address past the cap, so the list compared
		// against never grows past it and no entry after it is read
		// (0102-MADR DE12).
		if len(list) > maxEndpoints {
			return nil, fmt.Errorf("chatcompat: %s: more than %d endpoints: %w", v.source, maxEndpoints,
				llmprovider.ErrInvalidRequest)
		}
	}
	return list, nil
}

// The reasons an entry is refused: fixed text, holding no part of it (DE25).
const (
	reasonEmpty    = "an empty entry"
	reasonURL      = "a URL, path, query or fragment; give host:port"
	reasonUserinfo = "a user name or password; give host:port"
	reasonZone     = "an IPv6 zone; give [::1]:port"
	reasonForm     = "not a port or host:port; write an IPv6 address in brackets, as [::1]:port"
	reasonBracket  = "an IPv4 address in brackets; brackets are for an IPv6 address only"
	reasonName     = "a host name; give a loopback IP address, such as 127.0.0.1"
	reasonMapped   = "an IPv4-mapped address; write the IPv4 address"
	reasonRemote   = "a host that is not a loopback address"
	reasonPort     = "a port that is not a decimal number from 1 to 65535"
)

// parseEndpoint is entry as an endpoint, or the reason it is refused
// (DE7 to DE10, DE36, DE62).
func parseEndpoint(entry string) (endpoint, string) {
	switch {
	case entry == "":
		return endpoint{}, reasonEmpty
	case strings.Contains(entry, "@"):
		return endpoint{}, reasonUserinfo
	case strings.ContainsAny(entry, "/?#"):
		return endpoint{}, reasonURL
	case strings.Contains(entry, "%"):
		return endpoint{}, reasonZone
	case !strings.Contains(entry, ":"):
		port, ok := parsePort(entry)
		if !ok {
			return endpoint{}, reasonPort
		}
		return endpoint{host: discoverHost, port: port}, ""
	}
	host, portText, err := net.SplitHostPort(entry)
	if err != nil {
		return endpoint{}, reasonForm
	}
	ip := net.ParseIP(host)
	switch {
	case strings.HasPrefix(entry, "[") && !strings.Contains(host, ":"):
		// SplitHostPort takes "[127.0.0.1]:1234"; brackets are for an IPv6
		// literal only (DE62).
		return endpoint{}, reasonBracket
	case ip == nil:
		return endpoint{}, reasonName
	case strings.Contains(host, ":") && ip.To4() != nil:
		return endpoint{}, reasonMapped
	case !ip.IsLoopback():
		return endpoint{}, reasonRemote
	}
	port, ok := parsePort(portText)
	if !ok {
		return endpoint{}, reasonPort
	}
	// The canonical spelling: what duplicates are compared by, and what the
	// request, BaseURL and label carry (DE36).
	return endpoint{host: ip.String(), port: port}, ""
}

// parsePort is s as a port: a decimal number from 1 to 65535, digits only,
// with no sign and no leading zero (DE10).
func parsePort(s string) (int, bool) {
	if s == "" || len(s) > 5 || s[0] == '0' || strings.ContainsFunc(s, func(r rune) bool { return r < '0' || r > '9' }) {
		return 0, false
	}
	port, err := strconv.Atoi(s)
	if err != nil || port > 65535 {
		return 0, false
	}
	return port, true
}
