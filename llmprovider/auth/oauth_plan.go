package auth

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/maccavelli/go-llmprovider-sdk/llmprovider"
	"github.com/maccavelli/go-llmprovider-sdk/llmprovider/internal/transport"
)

// OpenAI's Sign in with ChatGPT for agents (0043-MADR): a plan session's
// constants, its issuer's endpoints and its login.
const (
	// planResource is the resource a plan session's tokens are granted for:
	// the platform's API, where they are used.
	planResource = "https://api.openai.com/v1"
	// planParamResource names it in the authorize, token and refresh requests.
	planParamResource = "resource"
	// planDynamicClientID is the first sign-in's client: registration's entry
	// point, never the client a session keeps.
	planDynamicClientID = "dynamic_agent_client"
	// planDirectScope grants ChatGPT plan usage; a valid ID token alone does
	// not.
	planDirectScope = "chatgpt.tokens.use.direct"
	planScopes      = "openid profile email offline_access resource.invoke " + planDirectScope
)

// planBuiltinEndpoints are OpenAI's, read from its discovery document on
// 2026-10-18 (0043-MADR M9). They fill in for the built-in issuer only, when
// its discovery fails or leaves one out, as the built-in values do for the
// other logins (0016-MADR D7).
var planBuiltinEndpoints = oauthEndpoints{
	Authorization: DefaultOpenAIIssuer + "/api/accounts/authorize",
	Token:         DefaultOpenAIIssuer + "/api/accounts/oauth/token",
	Revocation:    DefaultOpenAIIssuer + "/api/accounts/oauth/revoke",
	JWKS:          defaultOpenAIJWKSURL,
	SigningAlgs:   []string{algRS256},
}

// ChatGPTPlanOptions configures LoginChatGPTPlan (0043-MADR D4). It is safe
// for concurrent use only while no goroutine changes it.
type ChatGPTPlanOptions struct {
	// AgentName is the app's own name, shown to the user at sign-in and kept
	// the same across installations. It is required: OpenAI's terms ask an
	// app to sign in under its own name, never another app's.
	AgentName string
	// HostID identifies this host to OpenAI, as ext_agent_host_id: a
	// urn:uuid, urn:ietf:params:oauth:jwk-thumbprint or did:key value kept
	// for the host's life, never an email or a user id. Empty takes
	// Previous's, else a new random urn:uuid, which the session keeps.
	HostID string
	// Previous is a plan session to sign in to again: its issued client id,
	// host id and ID token are reused, and no client is registered.
	Previous *OAuthSession
	// ClientID is an issued client to sign in to again with no Previous
	// session, such as the one a ClientStore kept after a sign-out: the
	// authorize request names it, sends no agent name hint and, having no ID
	// token, no ID token hint, and a callback naming another client is
	// refused. With a Previous, its client is used and ClientID is ignored.
	ClientID string
	// HTTPClient, OpenURL and InputCode are as OAuthFlowOptions's. InputCode
	// takes the callback URL pasted when the browser cannot reach the
	// loopback listener; a first sign-in needs the whole URL, which names the
	// issued client.
	HTTPClient *http.Client
	OpenURL    func(string) error
	InputCode  func(context.Context) (string, error)
	// Identity names the app in the User-Agent of the sign-in's requests;
	// the zero value names this module (0076-MADR D3). It is not the name
	// OpenAI shows and registers, which is AgentName.
	Identity Identity
	// NoLoopback binds no callback listener: the redirect URI names the
	// first registered port, and only a callback URL InputCode returns
	// completes the sign-in, so InputCode is required (an error matching
	// llmprovider.ErrInvalidRequest otherwise) (0074-MADR D4).
	NoLoopback bool

	// issuer is a test's fake issuer; empty is DefaultOpenAIIssuer.
	issuer string
	now    func() time.Time
	// listen binds a callback listener in place of net.Listen: a test's seam
	// (0083-PLAN).
	listen listenFunc
}

// LoginChatGPTPlan signs a user in with their ChatGPT plan, under the app's
// own name, by OpenAI's Sign in with ChatGPT for agents (0043-MADR D4). The
// first sign-in registers a client for the app under the user's account;
// with opts.Previous it signs in to that client again. The session it returns
// is a plan session (PlanUsage): the openai provider sends its requests to
// the platform's Responses API, billed to the plan.
//
// The flow is a browser authorization-code flow with PKCE and a nonce, on a
// loopback redirect at 127.0.0.1. Every endpoint comes from the issuer's
// discovery document and must be on its origin. The ID token is verified,
// and a grant without plan usage (chatgpt.tokens.use.direct) is refused,
// matching llmprovider.ErrNotPermitted. A grant refused after the code
// exchange, for its scope or its ID token, is revoked before the error
// returns, as RevokeOAuthSession revokes a plan session, since the caller
// holds nothing to revoke it with. If that revocation fails, the error still
// matches the refusal's kind, and its text says the grant could not be
// revoked. The revocation outlasts a cancelled context, for at most 10 s
// more (0100-MADR PB1 to PB4). On a re-sign-in with opts.Previous, that
// revocation may also end the Previous session, if OpenAI revokes by client
// and user rather than by grant: a failed re-sign-in may sign the user out of
// the old session too, and the user signs in again (0100-MADR PB6). There is
// no device flow.
//
// The sign-in binds one of OpenAI's two registered ports, 1455 and 1457. When
// neither can be bound the error begins "oauth: registered callback ports
// unavailable": it advises freeing the two ports and trying again, when a port
// was in use, and otherwise the sign-in with no listener; it names no
// device-code login, which the plan does not have. Setting opts.NoLoopback is
// the caller's way past busy ports: it binds none and the callback URL
// InputCode returns completes the sign-in. An address that InputCode returns
// with no scheme is taken as a bare code, not as an address (0083-MADR D8,
// ST88).
//
// What OpenAI's terms ask of the app itself, the SDK cannot do for it:
// requests from the user's own runtime, consent before any background use,
// the plan used only for the app the user connected, no pooling or sharing,
// and no charge.
func LoginChatGPTPlan(ctx context.Context, opts ChatGPTPlanOptions) (*OAuthSession, error) {
	config, err := resolvePlanConfig(opts)
	if err != nil {
		return nil, err
	}
	if err := requireNoLoopbackInput(config); err != nil {
		return nil, err
	}
	hostID, err := planHostID(opts)
	if err != nil {
		return nil, err
	}
	endpoints, err := planEndpointsFor(ctx, config)
	if err != nil {
		return nil, err
	}
	if err := requireEndpoints(config.issuer, endpoints.Authorization, endpoints.Token); err != nil {
		return nil, err
	}
	pkce, err := newPKCE()
	if err != nil {
		return nil, err
	}
	state, err := randomBase64URL()
	if err != nil {
		return nil, fmt.Errorf("oauth: generate state: %w", err)
	}
	nonce, err := randomBase64URL()
	if err != nil {
		return nil, fmt.Errorf("oauth: generate nonce: %w", err)
	}

	return runBrowserLogin(ctx, browserLogin{
		config:     config,
		state:      state,
		corsOrigin: "",
		parse:      func(input string) oauthCallbackResult { return parseOAuthCallback(input, state) },
		authorizeURL: func(redirectURI string) (string, error) {
			return planAuthorizeURL(endpoints.Authorization, opts, hostID, redirectURI, pkce.challenge, state, nonce)
		},
		exchange: func(ctx context.Context, callback oauthCallbackResult, redirectURI string) (*OAuthSession, error) {
			var clientErr error
			if config.clientID, clientErr = planIssuedClient(knownPlanClient(opts), callback.clientID); clientErr != nil {
				return nil, clientErr
			}
			payload, exchangeErr := planExchange(ctx, config, endpoints.Token, callback.code, redirectURI, pkce.verifier)
			if exchangeErr != nil {
				return nil, exchangeErr
			}
			// A check that fails after the exchange revokes the grant it
			// leaves, which the caller would hold nothing to revoke
			// (0100-MADR PB1, PB2).
			if !slices.Contains(strings.Fields(payload.Scope), planDirectScope) {
				return nil, revokeUnreturned(ctx, config, payload, fmt.Errorf("oauth: %w: the grant does not include ChatGPT plan usage (%s)",
					llmprovider.ErrNotPermitted, planDirectScope))
			}
			session, sessionErr := verifiedSession(ctx, config, endpoints, payload, nonce)
			if sessionErr != nil {
				return nil, revokeUnreturned(ctx, config, payload, sessionErr)
			}
			session.Resource, session.Scope, session.IDToken, session.HostID = planResource, payload.Scope, payload.IDToken, hostID
			session.Kind = SessionChatGPTPlan
			return session, nil
		},
	})
}

// revokeUnreturnedLimit bounds the revocation of a grant a sign-in does not
// return (0100-MADR PB4). A variable, so that a test can shorten it.
var revokeUnreturnedLimit = 10 * time.Second

// revokeUnreturned revokes the grant payload holds, which the sign-in will
// not return, as RevokeOAuthSession revokes a plan session's, and returns
// cause. It runs on a context detached from ctx's cancellation and bounded by
// revokeUnreturnedLimit, so a sign-in cancelled just after the exchange still
// revokes. A revocation that fails leaves cause in charge: its kind, as a
// word, is added to cause's text, never its error, and errors.Is matches
// cause alone. Nothing is logged: the plan sign-in has no logger (0100-MADR
// PB3). On a re-sign-in, the revocation may also end the Previous session,
// if the issuer revokes by client and user rather than by grant; that is
// accepted (0100-MADR PB6).
func revokeUnreturned(ctx context.Context, config oauthFlowConfig, payload oauthTokenResponse, cause error) error {
	if payload.RefreshToken == "" && payload.AccessToken == "" {
		return cause
	}
	session := &OAuthSession{Provider: llmprovider.ProviderOpenAI, Issuer: config.issuer, ClientID: config.clientID,
		Access: payload.AccessToken, Refresh: payload.RefreshToken, Resource: planResource, Kind: SessionChatGPTPlan,
		HTTPClient: config.httpClient}
	session.UseIdentity(config.identity)
	rctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), revokeUnreturnedLimit)
	defer cancel()
	err := RevokeOAuthSession(rctx, session)
	if err == nil {
		return cause
	}
	kind := "failed"
	switch {
	case errors.Is(err, llmprovider.ErrUnsupported):
		kind = "no revocation endpoint"
	case errors.Is(err, context.DeadlineExceeded):
		kind = "timed out"
	}
	return fmt.Errorf("%w; the grant it issued could not be revoked (%s), and lasts until it expires", cause, kind)
}

// resolvePlanConfig checks opts and fills in the defaults.
func resolvePlanConfig(opts ChatGPTPlanOptions) (oauthFlowConfig, error) {
	if strings.TrimSpace(opts.AgentName) == "" {
		return oauthFlowConfig{}, fmt.Errorf("oauth: %w: LoginChatGPTPlan needs the app's own name (AgentName)", llmprovider.ErrInvalidRequest)
	}
	if opts.Previous != nil && (!opts.Previous.PlanUsage() || opts.Previous.ClientID == "") {
		return oauthFlowConfig{}, fmt.Errorf("oauth: %w: Previous is not a plan session with an issued client", llmprovider.ErrInvalidRequest)
	}
	client := opts.HTTPClient
	if client == nil {
		client = transport.DefaultClient()
	}
	now := opts.now
	if now == nil {
		now = time.Now
	}
	issuer := strings.TrimRight(opts.issuer, "/")
	if issuer == "" {
		issuer = DefaultOpenAIIssuer
	}
	return oauthFlowConfig{
		provider:     llmprovider.ProviderOpenAI,
		issuer:       issuer,
		httpClient:   client,
		callerClient: opts.HTTPClient,
		openURL:      opts.OpenURL,
		inputCode:    opts.InputCode,
		now:          now,
		identity:     opts.Identity,
		noLoopback:   opts.NoLoopback,
		plan:         true,
		listen:       opts.listen,
	}, nil
}

// planHostID is opts.HostID, else Previous's, else a new random urn:uuid.
func planHostID(opts ChatGPTPlanOptions) (string, error) {
	switch {
	case strings.TrimSpace(opts.HostID) != "":
		return strings.TrimSpace(opts.HostID), nil
	case opts.Previous != nil && opts.Previous.HostID != "":
		return opts.Previous.HostID, nil
	}
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("oauth: generate host id: %w", err)
	}
	b[6] = b[6]&0x0f | 0x40 // version 4
	b[8] = b[8]&0x3f | 0x80 // RFC 4122 variant
	return fmt.Sprintf("urn:uuid:%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16]), nil
}

// knownPlanClient is the issued client a sign-in signs in to again: Previous's,
// else ClientID's, else none.
func knownPlanClient(opts ChatGPTPlanOptions) string {
	if opts.Previous != nil {
		return opts.Previous.ClientID
	}
	return strings.TrimSpace(opts.ClientID)
}

// planAuthorizeURL is the authorize request: a first sign-in names the app
// and registers through dynamic_agent_client; a re-sign-in names its issued
// client and, with Previous, hints its last ID token, without the app's
// name.
func planAuthorizeURL(endpoint string, opts ChatGPTPlanOptions, hostID, redirectURI, challenge, state, nonce string) (string, error) {
	authorizeURL, err := url.Parse(endpoint)
	if err != nil {
		return "", fmt.Errorf("oauth: parse authorization endpoint: %w", err)
	}
	query := authorizeURL.Query()
	query.Set("response_type", "code")
	query.Set("redirect_uri", redirectURI)
	query.Set("scope", planScopes)
	query.Set(planParamResource, planResource)
	query.Set("code_challenge", challenge)
	query.Set("code_challenge_method", "S256")
	query.Set("state", state)
	query.Set("nonce", nonce)
	query.Set("ext_agent_host_id", hostID)
	if previous := opts.Previous; previous != nil {
		query.Set(oauthParamClientID, previous.ClientID)
		if previous.IDToken != "" {
			query.Set("id_token_hint", previous.IDToken)
		}
	} else if client := knownPlanClient(opts); client != "" {
		query.Set(oauthParamClientID, client)
	} else {
		query.Set(oauthParamClientID, planDynamicClientID)
		query.Set("agent_name_hint", strings.TrimSpace(opts.AgentName))
	}
	authorizeURL.RawQuery = query.Encode()
	return authorizeURL.String(), nil
}

// planIssuedClient is the client the session keeps: the callback's issued
// client on a first sign-in, which it must name; the known client on a
// re-sign-in, which a callback naming another client contradicts.
func planIssuedClient(known, fromCallback string) (string, error) {
	if known != "" {
		if fromCallback != "" && fromCallback != known {
			return "", errors.New("oauth: the callback names another client than the one being signed in to again")
		}
		return known, nil
	}
	if fromCallback == "" || fromCallback == planDynamicClientID {
		return "", errors.New("oauth: the callback carries no issued client_id: registration did not complete")
	}
	return fromCallback, nil
}

// planExchange trades the code for tokens with the issued client and the
// resource.
func planExchange(ctx context.Context, config oauthFlowConfig, tokenURL, code, redirectURI, verifier string) (oauthTokenResponse, error) {
	form := url.Values{
		oauthParamGrantType: {oauthGrantAuthorizationCode},
		"code":              {code},
		"redirect_uri":      {redirectURI},
		oauthParamClientID:  {config.clientID},
		"code_verifier":     {verifier},
		planParamResource:   {planResource},
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, tokenURL, strings.NewReader(form.Encode()))
	if err != nil {
		return oauthTokenResponse{}, fmt.Errorf("oauth: create token request: %w", err)
	}
	config.identity.setUserAgent(req)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := doBounded(config.httpClient, req)
	if err != nil {
		return oauthTokenResponse{}, fmt.Errorf("oauth: token request: %w", err)
	}
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return oauthTokenResponse{}, oauthHTTPStatusError("token exchange", resp)
	}
	var payload oauthTokenResponse
	if err := decodeOAuthResponse(resp, &payload); err != nil {
		return oauthTokenResponse{}, fmt.Errorf("oauth: decode token response: %w", err)
	}
	return payload, nil
}

// planOAuthEndpoints is planEndpointsFor at issuer, with client, under this
// module's own identity, as a revocation reads them.
func planOAuthEndpoints(ctx context.Context, client *http.Client, issuer string) (oauthEndpoints, error) {
	return planEndpointsFor(ctx, oauthFlowConfig{provider: llmprovider.ProviderOpenAI, issuer: issuer, httpClient: client})
}

// planEndpointsFor returns a plan session's endpoints from the discovery
// document of config's issuer, as published: unlike the Codex login's, its
// authorize and token endpoints are not replaced. Every endpoint must be on
// the issuer's origin (0043-MADR A2).
func planEndpointsFor(ctx context.Context, config oauthFlowConfig) (oauthEndpoints, error) {
	issuer := config.issuer
	discovered, err := discoverOAuthEndpoints(ctx, config)
	if issuer == DefaultOpenAIIssuer {
		if err != nil {
			discovered, err = planBuiltinEndpoints, nil
		}
		fillOAuthEndpoints(&discovered, planBuiltinEndpoints)
		if discovered.Revocation == "" {
			discovered.Revocation = planBuiltinEndpoints.Revocation
		}
	}
	if err != nil {
		return oauthEndpoints{}, err
	}
	if err := requireSameOrigin(issuer, discovered.Authorization, discovered.Token, discovered.Revocation, discovered.JWKS); err != nil {
		return oauthEndpoints{}, err
	}
	return discovered, nil
}

// requireSameOrigin fails when an endpoint is not on issuer's scheme and
// host, so a code or a refresh token is never posted elsewhere (0043-MADR
// A2). An empty endpoint is left to the caller's presence check.
func requireSameOrigin(issuer string, endpoints ...string) error {
	want, err := url.Parse(issuer)
	if err != nil || want.Scheme == "" || want.Host == "" {
		return fmt.Errorf("oauth: issuer %q is not an absolute URL", issuer)
	}
	for _, endpoint := range endpoints {
		if endpoint == "" {
			continue
		}
		u, err := url.Parse(endpoint)
		if err != nil || !strings.EqualFold(u.Scheme, want.Scheme) || !strings.EqualFold(u.Host, want.Host) {
			return fmt.Errorf("oauth: discovery for %s names an endpoint on another origin: %q", issuer, endpoint)
		}
	}
	return nil
}
