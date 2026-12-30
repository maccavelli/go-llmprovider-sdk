// Package kiloendpoint derives Kilo's endpoints from a credential (MADR 0012
// §3.3). The listing (catalog), the kilo provider and the Kilo device login
// (llmprovider) all need it, and it uses only the standard library, so it is
// internal to this module rather than any one of them (0015-MADR, amendment
// "`catalog` before the old API's removal"). It is in the module's own
// internal directory, not llmprovider's, so that the wizard and
// internal/signinflow, which Go's internal rule keeps out of
// llmprovider/internal, decide whether a credential has an organization by the
// same rule the listing uses (0080-MADR D4).
package kiloendpoint

import (
	"errors"
	"net/url"
	"regexp"
	"strings"
	"unicode"
)

// BaseURL is Kilo Gateway's generation base.
const BaseURL = "https://api.kilo.ai/api/gateway"

// OrganizationHeader scopes a request to a Kilo organization.
const OrganizationHeader = "X-KILOCODE-ORGANIZATIONID"

// tokenURLRE matches Kilo's URL-prefixed token, "{backend URL}:{secret}"
// (kilocode auth/token.ts:9). The whole token is still the bearer.
var tokenURLRE = regexp.MustCompile(`^(https?://[^:]+(?::\d+)?(?:/[^:]*)?):`)

// urlFormRE marks a key that begins as a URL, "{scheme}://": the form of the
// URL-prefixed token, whatever the scheme and whether it can be read.
var urlFormRE = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9+.-]*://`)

// ErrEmbeddedURL says that a key begins as a URL and embeds none a request can
// go to, or may go to (VB48). It carries no part of the key. A caller sends no request for it, to
// any origin: the secret would reach one its holder did not name (0107-MADR
// VB47).
var ErrEmbeddedURL = errors.New("the key begins as a URL that cannot be read, so it is not sent")

// embeddedURL is the URL the token names its backend by, or nil for a plain
// key. A token is in the URL-prefixed form when, after any leading space,
// control character or byte-order mark, it begins with "{scheme}://". One in
// that form is ErrEmbeddedURL unless it matches tokenURLRE as it stands, holds
// no "@" after the first colon that follows "://" (atPastColon), and its URL
// has a host, names no user and gives a gateway URL that parses (0107-MADR
// VB47, VB48).
func embeddedURL(token string) (*url.URL, error) {
	trimmed := strings.TrimLeftFunc(token, func(r rune) bool {
		return unicode.IsSpace(r) || unicode.IsControl(r) || r == '\ufeff'
	})
	if !urlFormRE.MatchString(trimmed) {
		return nil, nil
	}
	m := tokenURLRE.FindStringSubmatch(token)
	if m == nil || atPastColon(trimmed) {
		return nil, ErrEmbeddedURL
	}
	u, err := url.Parse(m[1])
	if err != nil || u.Host == "" || u.User != nil {
		return nil, ErrEmbeddedURL
	}
	// Route joins the host and path decoded, so what parsed can still give a
	// URL that does not.
	if _, err := url.Parse(Route(u, "gateway")); err != nil {
		return nil, ErrEmbeddedURL
	}
	return u, nil
}

// atPastColon reports an "@" after the first colon that follows "://". tokenURLRE
// ends the URL at that colon, so a "user:password@host" there would be read as
// the host "user", and the key sent to it (0107-MADR VB48).
func atPastColon(token string) bool {
	_, rest, _ := strings.Cut(token, "://")
	_, after, _ := strings.Cut(rest, ":")
	return strings.Contains(after, "@")
}

// CheckToken is ErrEmbeddedURL for a token Resolve refuses, else nil.
func CheckToken(token string) error {
	_, err := embeddedURL(token)
	return err
}

// OrganizationOption is the value catalog.WithKiloOrganization carries in a
// provider option. It is a type of this package, not of catalog, so that
// internal/signinflow can read the organization a caller gave in the options
// the listing is given, which it could not read in catalog's own unexported
// type (0080-MADR D4).
type OrganizationOption string

// OptionOrganization is the organization the options give the listing: the last
// OrganizationOption among values, an empty one included, as the listing's own
// configuration applies them (catalog, in order). values are
// llmprovider.Settings.Values, in the order llmprovider.ResolveOptions gives
// them: every option outside a For first, in order, then those of the For for
// the provider, in order. So an option outside a For is replaced by any inside
// one, and the wizard's own For, which carries the Result's organization,
// replaces the caller's options outside a For and is replaced by the caller's
// For options.
func OptionOrganization(values []any) string {
	org := ""
	for _, v := range values {
		if o, ok := v.(OrganizationOption); ok {
			org = string(o)
		}
	}
	return org
}

// Endpoints are the URLs and organization one Kilo credential uses.
type Endpoints struct {
	Gateway string // generation base, {origin}{prefix}/api/gateway by default
	Models  string // listing URL
	Org     string // organization id, or ""
}

// Resolve derives the endpoints from the configured base (else BaseURL), the
// token and an explicit organization. A URL-prefixed token replaces the base
// with its origin and path prefix, as Kilo's client does (api/url.ts:9-30),
// and an /api/organizations/{id} path in it names the organization when none
// is given. An organization lists {origin}{prefix}/api/organizations/{id}/models
// (api/models.ts:219). A token that begins as a URL and embeds none a request
// can go to is ErrEmbeddedURL, with no endpoints.
func Resolve(baseURL, token, org string) (Endpoints, error) {
	base := BaseURL
	if baseURL != "" {
		base = strings.TrimRight(baseURL, "/")
	}
	u, err := embeddedURL(token)
	if err != nil {
		return Endpoints{}, err
	}
	if u != nil {
		base = Route(u, "gateway")
		if org == "" {
			org = pathOrganization(u)
		}
	}
	e := Endpoints{Gateway: base, Models: base + "/models", Org: org}
	if u, err := url.Parse(base); err == nil && org != "" {
		e.Models = Route(u, "organizations/"+url.PathEscape(org)) + "/models"
	}
	return e, nil
}

// Organization is the organization a listing made with these inputs is for,
// in this order of precedence: the explicit one (OptionOrganization), else the one a
// token's embedded URL names (Resolve), else the one the base URL's own path
// names, which makes the listing's URL an organization's; "" when there is
// none. A listing for an organization
// authenticates, and Kilo's public one does not, so this is what decides
// whether a credential is checked by its listing or needs the profile
// (0080-MADR D4). A token Resolve refuses has none: check it with CheckToken
// first.
func Organization(baseURL, token, org string) string {
	e, err := Resolve(baseURL, token, org)
	if err != nil {
		return ""
	}
	if e.Org != "" {
		return e.Org
	}
	if u, err := url.Parse(e.Gateway); err == nil {
		return pathOrganization(u)
	}
	return ""
}

// pathSegments splits a URL path into its non-empty segments and returns them
// with the index of the last "api" segment, or -1.
func pathSegments(u *url.URL) (parts []string, api int) {
	parts = strings.FieldsFunc(u.Path, func(r rune) bool { return r == '/' })
	// A forward scan that keeps the last match: go fix's slices.Backward
	// rewrite of a backward loop drops the index this returns (0019-MADR).
	api = -1
	for i, part := range parts {
		if part == "api" {
			api = i
		}
	}
	return parts, api
}

// Route is Kilo's route() (api/url.ts:9-18): the path before the last "api"
// segment, then /api/{name}, without query, fragment or trailing slash.
func Route(u *url.URL, name string) string {
	parts, api := pathSegments(u)
	if api >= 0 {
		parts = parts[:api]
	}
	return u.Scheme + "://" + u.Host + "/" + strings.Join(append(parts, "api", name), "/")
}

// pathOrganization returns {id} from a path ending .../api/organizations/{id},
// or "".
func pathOrganization(u *url.URL) string {
	parts, api := pathSegments(u)
	if api >= 0 && len(parts) == api+3 && parts[api+1] == "organizations" {
		return parts[api+2]
	}
	return ""
}
