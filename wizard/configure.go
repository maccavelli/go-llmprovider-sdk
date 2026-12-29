package wizard

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"
	"unicode"

	"github.com/maccavelli/go-llmprovider-sdk/internal/redact"
	"github.com/maccavelli/go-llmprovider-sdk/internal/signinflow"
	"github.com/maccavelli/go-llmprovider-sdk/llmprovider"
	"github.com/maccavelli/go-llmprovider-sdk/llmprovider/auth"
	"github.com/maccavelli/go-llmprovider-sdk/llmprovider/catalog"
	"github.com/maccavelli/go-llmprovider-sdk/llmprovider/providers"
)

// defaultDiscoverLimit bounds a live model listing so a slow or unreachable
// provider cannot stall a wizard indefinitely. It equals the lister's own
// 10 s bound, which no caller deadline extends (MADR 0013 Q4). It is
// signinflow.DefaultCheckLimit, the one constant that signin.VerifyKilo's own
// bound is too (0080-MADR Q5, D10).
const defaultDiscoverLimit = signinflow.DefaultCheckLimit

// Result is what ConfigureLLM produces. It is deliberately data, not config:
// each consumer persists it in its own schema. Unifying configuration storage
// across the three wizards is a separate decision (MADR 0005, Out of scope).
//
// A CredOAuth Result holds no token: the session is in Options.TokenStore,
// its only copy, and the consumer loads it from there (0016-MADR D11, A7).
// Its String, GoString and LogValue never show APIKey; json.Marshal keeps it,
// for the consumer to persist (0016-MADR D5, A9). It is safe for
// concurrent use only while no goroutine changes it.
type Result struct {
	Provider llmprovider.ProviderID
	Kind     CredentialKind
	APIKey   string
	// TokenExpiry, Issuer, ClientID, AccountID and FedRAMP describe a
	// CredOAuth session without its tokens.
	TokenExpiry time.Time
	Issuer      string
	ClientID    string
	AccountID   string
	FedRAMP     bool
	Model       string
	BaseURL     string
	Fallbacks   []string
	// VendorAuthPath is the vendor CLI auth file a CredVendorCLI result reads
	// through; consumers persist it and build auth.VendorCLISession.
	VendorAuthPath string
	// Organization is the Kilo organization chosen after a Kilo device login;
	// pass it to the provider with kilo.WithOrganization, and to a listing
	// with catalog.WithKiloOrganization. Empty is the personal account
	// (0017-MADR D2).
	Organization string
	// Workspace is the Anthropic workspace a Claude key not scoped to one
	// runs in; pass it to the provider with claude.WithWorkspace, and to a
	// listing with catalog.WithClaudeWorkspace. Empty is a key scoped to its
	// workspace, and every other provider (0064-MADR D4).
	Workspace string
}

// Options controls the flow. The zero value runs a full interactive
// configuration over every known provider with no discovery. It is safe for
// concurrent use only while no goroutine changes it.
type Options struct {
	// Registry is where the menu's providers come from. Nil uses
	// providers.Default(), every built-in provider (0015-PLAN S8).
	Registry *llmprovider.Registry
	// Providers restricts the menu to these ids. Empty offers every
	// descriptor, which is the behaviour that keeps a wizard current when
	// this module adds a provider. An id the Registry lacks is named in a
	// notice and left out of the menu; when it lacks every one, ConfigureLLM
	// returns an error (0066-MADR V11, Q6 (a)).
	Providers []llmprovider.ProviderID
	// Existing pre-fills the flow, enabling "keep existing key?" and
	// defaulting the model selection.
	Existing Result
	// AllowEnv offers a credential found in the provider's environment
	// variable. A value that is not blank is offered and, kept, used as it is
	// (0085-MADR ST39); one that holds a control character, such as a line
	// feed at its end, is offered after a notice naming the variable, since
	// the provider refuses it (0095-MADR FU08).
	AllowEnv bool
	// Discover queries the provider's live model listing. When false, or when
	// the listing fails or is empty, the static catalog is used. A ChatGPT
	// session has no static catalog, so the user is asked for a model id.
	// ResolveCredential's doc says what the catalog's Live and Err then tell.
	// It is also what checks a credential, and it is the one switch of every
	// check: Kilo's public listing answers every credential, so for a Kilo
	// credential used with no organization the check is a read of Kilo's
	// profile before the listing, whose 401 refuses the credential as a
	// listing's does (0080-MADR D1, D8).
	Discover bool
	// DiscoverLimit bounds the listing call, and Kilo's profile read under
	// Discover, each on its own. Zero uses defaultDiscoverLimit. The lister
	// caps every listing at 10 s, so a larger value has no effect on it; the
	// profile read is capped at 30 s, the auth requests' own bound (0080-MADR
	// D6).
	DiscoverLimit time.Duration
	// NeedFallbacks collects additional models after the primary.
	NeedFallbacks bool
	// Profile selects how the open catalogs (Kilo, OpenCode Zen and Go,
	// Hugging Face, Together) rank the recommended models. The zero value,
	// catalog.ProfileUtility, suits short frequent tasks such as commit
	// messages; catalog.ProfileCapable suits reasoning-heavy tiers.
	Profile catalog.Profile
	// ModelLimit is the most models the menu recommends, on every listing
	// path and the built-in catalog alike (the descriptor's curated model
	// ids, which carry no facts since 0093-MADR). Zero recommends the whole curated
	// list, with the best six first; catalog.MaxListed keeps the menu to
	// those six. Search still covers the whole listing. The wizard passes it
	// to catalog.List as catalog.WithLimit: pass it here, not in
	// ProviderOptions, which a third-party provider would refuse (0038-MADR
	// D5, A2).
	ModelLimit int
	// LookupEnv reads an environment variable, for AllowEnv, the vendor CLI
	// homes and the home directory under which a vendor CLI's auth file is
	// found by default (HOME, or USERPROFILE on Windows). Nil reads nothing,
	// so that default is not found: pass os.Getenv for the process
	// environment, or a map for a deterministic test (0015-MADR D9;
	// 0020-MADR F25).
	LookupEnv func(string) string
	// ProviderOptions are added, after the wizard's own, to every model
	// listing, to each read of Kilo's profile and to the provider it builds
	// for a ChatGPT session. Pass catalog.WithMetadata here to rank the
	// listings by a models.dev document; the wizard fetches none (0093-MADR
	// D2, D6).
	ProviderOptions []llmprovider.Option
	// TokenStore persists sessions created by the browser, device-code and
	// token-paste flows. Supplying it opts in to every sign-in method; when it
	// is nil, only those that save no session are offered: the API key, the
	// vendor CLI read-through, and a pasted Grok key. It is written only when
	// a run returns a Result: ConfigureLLM saves a new session as its last
	// step, after the model and fallback questions, and ResolveCredential
	// right after its check, and a run that ends by an error, a context's end
	// included, leaves the session the store held (0081-MADR D5), except when
	// the store's own Save fails after it has written: that error comes back
	// with the new session in the store (S53). Two runs
	// saving to one store leave the session of the last to commit. A new
	// session is saved
	// under the store's refresh lock when the store is an auth.RefreshLocker.
	// The save tries the lock once; if another process's refresh holds it (the
	// try's error wraps context.Canceled, see auth.RefreshLocker), the Prompter
	// is told the save is waiting, and the save waits, for up to the store's own
	// bound (60 s for auth.FileTokenStore). At the bound the new sign-in is kept
	// and the Prompter is asked whether to try the save again; a refusal, an
	// answer it cannot give, or no answer returns the store's error and saves
	// nothing. The sign-in's context ends a wait at any point, saving nothing;
	// whatever else ends a wait leads to that question. A try that fails for
	// another reason is not called another process: there is no wait, and the
	// Prompter is asked in neutral words, showing the error, whether to try
	// again. A plan
	// session already in the store is signed in to again only when it is
	// OpenAI's own plan session and, when the store is an auth.ClientStore
	// with an issued client, that client's: another application's plan session
	// is not reused. A client record that exists but cannot be decoded is no
	// record: the Prompter is told once, no plan session is signed in to again,
	// and the new sign-in's client replaces the record; so does a record file
	// over 64 KiB, which is corruption. Any other error reading
	// the record, a permission refused or an input or output error, fails the
	// sign-in naming the file, with no notice, no registration and the record
	// as it was; the record is read once per sign-in. Keep every field a
	// session names its sign-in by (see auth.TokenStore).
	TokenStore auth.TokenStore
	// HTTPClient is used for live model listing, the Ollama endpoint check,
	// the sign-in flows and the Kilo profile; a session a sign-in creates
	// keeps it. Nil uses the package default. A client that adds request
	// headers to those requests is built as llmprovider.WithHTTPClient's doc
	// says, by wrapping llmprovider.NewHTTPClient's Transport (0066-MADR D2).
	HTTPClient *http.Client
	// OpenURL opens an OAuth authorization URL. Nil reports the URL through
	// Prompter. An error from it is shown as a warning notice and the
	// sign-in goes on, since the URL is on screen (0074-MADR D4). It is not
	// called after the person answers that the browser is on another device
	// (see NoLoopback), where opening one here would open it on a screen
	// nobody watches; under Options.NoLoopback, which the caller chose, it is
	// called as before, since it may be how the caller delivers the URL
	// (0083-MADR D6).
	OpenURL func(string) error
	// AgentName is the consumer's own app name, which OpenAI's Sign in with
	// ChatGPT for agents shows the user and registers the app under
	// (auth.ChatGPTPlanOptions). Keep it the same across installations.
	// Without it, that method (llmprovider.AuthChatGPTPlan) is not offered:
	// OpenAI's terms ask an app to sign in under its own name, and this
	// module's is not the consumer's (0043-MADR D7).
	AgentName string
	// Identity names the consumer's application to the identity providers
	// on every sign-in the wizard runs: the browser, device-code and ChatGPT
	// plan sign-ins, Kilo's included, as auth.Identity says. The zero value
	// names this module. The wizard sets no OAuth client id and no issuer
	// on a sign-in, so auth.GrokFlowFromEnv's values do not reach one
	// (0076-MADR D4). With a Name, the wizard also names the application on
	// the requests it makes itself, as llmprovider.WithClientInfo(Name,
	// Version) put before ProviderOptions, so that a WithClientInfo there
	// wins: the model listing, the Kilo profile and the Ollama endpoint
	// check. Logout gives a stored session this identity before it revokes
	// it, so the revocation, and the discovery before it, name the
	// application (0079-MADR D5).
	Identity auth.Identity
	// KiloDeviceKey takes Kilo's device sign-in as a key, for a consumer that
	// stores keys rather than sessions: the sign-in returns CredAPIKey with the
	// device token in APIKey and saves no session, so no organization is asked
	// and Organization is empty. Under Discover the token is checked as any
	// Kilo key is, by one read of Kilo's profile, whose 401 ends the run
	// ("refused the device sign-in; sign in again"); that read asks no
	// organization question and saves nothing. Without Discover no profile is
	// read. The method is then offered without a TokenStore. The token has no
	// refresh and no expiry, as a key (0056-MADR D2; 0017-MADR D2; 0080-MADR
	// D2).
	KiloDeviceKey bool
	// ShowDeviceCode, when set, is given each device sign-in's code, in place
	// of the notice "Open <URL> and enter code <code>": Grok's, OpenAI's and
	// Kilo's, Kilo's as a key included. It is called once, on the flow's
	// goroutine, before the wait for approval. An error from it ends the
	// sign-in before any poll and is returned as it is. The code's Expiry is
	// never zero; for OpenAI it is this module's own wait (0057-MADR D1).
	ShowDeviceCode func(DeviceCode) error
	// Driver, when set, is given each step of a browser, ChatGPT plan or
	// device sign-in, for a caller with no terminal that shows them itself,
	// such as one that prints each as a line of JSON. With it, the
	// Prompter is not used for the sign-in's notices, prompts and paste, and
	// ShowDeviceCode and OpenURL are not called: the steps replace them.
	// NoPastePrompt still decides whether a paste is asked, and the menus,
	// confirmations and every other question still use the Prompter, but for
	// the question where the browser is, which a Driver never gets: the
	// callback listener binds unless NoLoopback is set, which the Driver's
	// paste then completes (0083-MADR D3, D7). An
	// error from the Driver ends the sign-in and is returned as it is. It
	// speaks the contract's types only; see StepDriver (0074-MADR D6).
	Driver StepDriver
	// HostID is the app's host-lifetime id for the ChatGPT plan sign-in, as
	// OpenAI's guide asks one kept for the host's life; the app persists it.
	// Without it the id is the saved plan session's, else the one the
	// TokenStore's client record holds, else a new one the record then keeps
	// (0075-MADR D6).
	HostID string
	// ConsentText maps a consent id, such as openai.ConsentBackgroundUse, to
	// the app's own wording for it, which the sign-in's question shows in
	// place of the method's default; a consent with no entry uses the
	// default (0075-MADR D4).
	ConsentText map[string]string
	// SkipMethods leaves these sign-in methods out of every provider's menu,
	// after TokenStore and AgentName filter it. A provider it leaves with no
	// method, its API key included, is an error (0056-MADR D4).
	SkipMethods []llmprovider.AuthMethodID
	// NoEndpointPrompt asks no endpoint: the base URL is Existing's for that
	// provider, else the descriptor's default. A remote URL is checked as a
	// typed one is, a local one for reachability, and a failure is returned,
	// not asked again (0056-MADR D4). A plain-http URL to a remote host is
	// used without a question, since the caller holds it, with a warning
	// notice (0059-MADR W9). A provider with no default endpoint, such as a
	// Chat Completions server, needs Existing's: without it the run is an
	// error, "needs an endpoint", and nothing is asked (0066-MADR V3). A run
	// whose context ends during a local endpoint's check returns "wizard:
	// endpoint check ended: " and the context's error, never "cannot reach"
	// (0090-MADR S78; 0095-MADR FU17).
	NoEndpointPrompt bool
	// NoPastePrompt starts no paste prompt in a browser sign-in, for a caller
	// with no terminal: no paste instruction is shown and the Prompter is not
	// read. The authorize URL is still shown and given to OpenURL, and the
	// browser's return to the loopback alone completes the sign-in, the
	// ChatGPT plan's included (0057-MADR D2). It asks no question about where
	// the browser is, since with no paste only the loopback can complete the
	// sign-in, and NoLoopback with it is an error (0083-MADR D4).
	NoPastePrompt bool
	// NoLoopback binds no callback listener in a browser sign-in, the ChatGPT
	// plan's included, and asks the person no question about it: the redirect
	// URI names OpenAI's first registered port, or for Grok a port nothing
	// listens on, and only a pasted callback URL or code completes the sign-in
	// (auth.OAuthFlowOptions.NoLoopback; 0074-MADR D4). It suits a caller that
	// knows the browser is elsewhere, a host whose ports 1455 and 1457 must stay
	// free, and a test that binds no port. A device sign-in ignores it. With
	// NoPastePrompt it is an error matching llmprovider.ErrInvalidRequest,
	// before any question (0083-MADR).
	NoLoopback bool
	// NoBrowserQuestion asks the person no question about where the browser
	// is: a browser sign-in binds its callback listener, as before
	// 0083-MADR, unless NoLoopback is set. For a caller that knows the
	// browser is on this machine, or whose tests script every question.
	NoBrowserQuestion bool
	// LocalServers adds to the provider menu, after the Registry's, each
	// Chat Completions server running on this machine that
	// chatcompat.Discover finds, given HTTPClient and the endpoints below
	// only: id local-<port>, its
	// label the server's and its address, its endpoint default its
	// BaseURL, its notes its model count or that it wants a key. A server
	// on the port of a local provider the Registry holds, Ollama's, is not
	// added: it is offered already, though LocalServerProviders changes this
	// for a server on Ollama's port that is not Ollama. Found ids are added to Providers, when
	// set, for the run; the caller's Options are not changed. The servers
	// are looked for once, before the menu, and by ResolveCredential only
	// when its id is empty or not in the Registry (0066-MADR V5, Q2 (a)).
	//
	// A Result whose Provider the caller's Registry lacks is a found
	// server. Build it with chatcompat.New(chatcompat.WithID(res.Provider),
	// llmprovider.WithBaseURL(res.BaseURL)), adding
	// llmprovider.WithAPIKey(res.APIKey) when res.Kind is CredAPIKey.
	LocalServers bool
	// LocalServerEndpoints are where LocalServers looks, in place of
	// chatcompat.Discover's seven default ports: loopback endpoints, "port"
	// or "host:port", as chatcompat.WithDiscoveryEndpoints takes them, asked
	// in this order. Nil or empty is unset. Per run the first that is set
	// wins, as a whole list: this field, else LLMPROVIDER_DISCOVERY_ENDPOINTS
	// read through LookupEnv (chatcompat.DiscoveryEndpointsFromEnv), else the
	// default ports; with this field set the variable is not read. Neither is
	// read or checked unless the run looks for the servers: with LocalServers
	// off, or by ResolveCredential with an id the Registry holds. A value
	// chatcompat.Discover does not take ends ConfigureLLM and
	// ResolveCredential with an error matching llmprovider.ErrInvalidRequest,
	// naming this field when it was the source, before any question and any
	// request (0102-MADR DE4, DE13, DE15, DE16, DE35).
	//
	// A found server is keyed by its port: of two endpoints with one port on
	// two hosts, the first found in list order is offered and the second is
	// not (DE21). A local-<port> id saved from an override names a server
	// only a run with the same override finds: ResolveCredential without it
	// gives llmprovider.ErrInvalidProvider (DE38). The run copies the list,
	// and the caller's Options are not written (DE17).
	LocalServerEndpoints []string
	// LocalServerProviders are the providers this consumer can build a Result
	// of a found server as: llmprovider.ProviderOllama covers a server that
	// answers GET /api/version as Ollama does, which the run sends each found
	// server once, with no key, the caller's HTTPClient and Identity, bounded
	// to 300 ms; chatcompat.Family covers any found server as a Chat
	// Completions server, a local-<port> row. Under LocalServers, with this
	// field set, an identified Ollama on a port other than the Registry's
	// Ollama endpoint is offered as provider "ollama" at its own endpoint,
	// labelled "Ollama (host:port)", when the field holds "ollama", the
	// Registry holds it and Providers is empty or holds it. A server on the
	// Ollama endpoint's port that is not Ollama is a found server too; a
	// server on the port of any other local provider of the Registry is not
	// probed or listed. A found server the field does not cover is listed after the Registry's rows with a Choice.Unavailable reason,
	// and the wizard refuses it whatever the Prompter returns. Nil or empty
	// is unset: no probe is sent, every found server is a local-<port> row,
	// and no choice is unavailable, as before. A blank entry is an error
	// matching llmprovider.ErrInvalidRequest, before any question and any
	// request; a repeated entry counts once, and an id no found server can be,
	// such as llmprovider.ProviderClaude, is harmless, so a consumer may pass
	// its whole list. Like LocalServerEndpoints it is read and checked only by
	// a run that looks for the servers. The run copies the list and the
	// caller's Options are not written (0102-MADR DE40 to DE44, DE15, DE17).
	LocalServerProviders []llmprovider.ProviderID

	// found is what a run that looked for the servers learned about the ones
	// it found, set by withLocalServers on the run's own copy of Options.
	found *foundServers

	// browser holds the person's answer to the question where the browser is
	// for one run: ConfigureLLM and ResolveCredential set it on their own copy
	// of Options, so a later run with the same Options asks again and nothing
	// is stored (0083-MADR D3).
	browser *browserAnswer
}

// checkNoLoopback refuses Options.NoLoopback with NoPastePrompt, before any
// question: with no listener and no paste nothing could complete a browser
// sign-in, which the engine would refuse at the sign-in, after the person had
// answered the menus (0083-MADR D4).
func (o Options) checkNoLoopback() error {
	if o.NoLoopback && o.NoPastePrompt {
		return fmt.Errorf(noListenerNoPasteText, llmprovider.ErrInvalidRequest)
	}
	return nil
}

// lookupEnv is the run's environment reader: the caller's, else one that
// finds nothing. The wizard reads no environment variable unless the caller
// passes one (0015-MADR D9, amendment "no ambient state, in detail").
func (o Options) lookupEnv() func(string) string {
	if o.LookupEnv != nil {
		return o.LookupEnv
	}
	return func(string) string { return "" }
}

// ConfigureLLM runs the canonical provider configuration flow: choose a
// provider, resolve a base URL, resolve a credential, choose a model, and
// optionally choose fallbacks. ResolveCredential runs the steps before the
// model alone.
//
// It renders nothing itself — every interaction goes through p — so a consumer
// keeps its own look and feel, and the flow is testable with a scripted
// Prompter and no TTY.
//
// A provider with no default endpoint, such as a Chat Completions server
// (chatcompat.Descriptor), takes no blank one. A remote provider whose key
// is optional is offered Existing's key, else listed with none, and when
// the listing refuses that, its key is asked for as a typed key is, up to
// three (0066-MADR V2, V3). A provider that is a catalog.Lister is listed
// through it, so its menu and facts reach the model choice (Q1). A saved
// session the user keeps and the listing then refuses gives a notice and the
// sign-in menu, once, without it; the store keeps it until a new session is
// saved (V7, Q4 (a)).
//
// It never writes configuration and never logs a credential: an API key
// appears only in the returned Result, a session only in Options.TokenStore,
// and anything shown to the user is masked with redact.MaskSecret. A
// service's error is shown as its class and HTTP status, never its text; the
// error returned keeps its text, for errors.Is (0056-MADR D3).
//
// A Prompter's error ends the flow and is returned, wrapped or as it is, so
// errors.Is matches it; so is a failed sign-in's, browser, device-code or
// ChatGPT plan, as the login gave it, and Options.ShowDeviceCode's, as it is.
// An ended ctx, ended by cancel or by its deadline before the save, gives an
// error matching ctx's and saves nothing, before any question when it has
// ended already (0059-MADR W8), and a
// credential the provider refuses while its models are listed, or, for Kilo
// with no organization, while its profile is read, one matching
// llmprovider.ErrAuthFailure (for a kept session, the one signed in after
// it), and a Claude workspace refused after the third
// one entered, one matching llmprovider.ErrWorkspaceRequired or
// llmprovider.ErrWorkspaceNotFound. Options.Providers naming no provider
// of the Registry, a Prompter's choice out of range, or, three times, of a
// choice with a Choice.Unavailable reason, a provider menu with no choice that
// can be chosen, and no model chosen are plain errors, as are Options.SkipMethods leaving the provider no sign-in
// method and, under Options.NoEndpointPrompt, an endpoint refused, not
// reached, or missing for a provider with no default. A listing that fails
// otherwise is not an error: the flow warns and offers the provider's
// static catalog. Nor is a Kilo profile that cannot say whether the key is
// good, a 403, a 5xx, a failed connection or a stall: the flow warns, by
// class and status, and goes on (0080-MADR D6); for a Kilo device session it
// first says that the organizations could not be read and the personal
// account is used.
//
// Before a browser sign-in, OpenAI's, Grok's or the ChatGPT plan's, the person
// is asked once per run where the browser is, through p's Select, unless
// Options.NoLoopback, NoBrowserQuestion, NoPastePrompt or Driver is set; after
// the method menu and, in a plan sign-in, after the reads of the saved session
// and client and before the plan's consent. "On this machine", an empty line and
// an input that ends at the question (the first read at its end) keep the
// callback listener and the paste race; an input already exhausted is an error
// that ends the run (0083-MADR ST3, ST4);
// "On another device" runs the sign-in with no listener, which only a pasted
// address or code completes, and does not call Options.OpenURL. Options.NoLoopback
// with Options.NoPastePrompt is an error matching llmprovider.ErrInvalidRequest,
// returned before any question (0083-MADR D3, D4, D7).
//
// A typed or pasted key that is empty once trimmed, for any provider, is not
// returned as a key: the person is asked again, up to three asks in all for
// each prompt, and the third blank is a plain error that matches no sentinel,
// llmprovider.ErrAuthFailure included, even after a key the provider refused
// (0085-MADR D3). An ended ctx stops a repeat ask with an error matching
// ctx's (D10). An environment value or an Options.Existing key that is
// empty once trimmed is not offered.
//
// A new sign-in's session is saved to Options.TokenStore as the last thing the
// run does, after the model and fallback questions, so an error, a context's
// end included, saved nothing and the store keeps the session it held; a
// sign-in abandoned at a model or fallback question is not kept (0081-MADR
// D5). An error from the run therefore means nothing was saved, except when
// the store's own Save fails after it has written (FileTokenStore's directory
// sync after the rename): that error comes back with the new session in the
// store (0081-MADR S53). A Result means the session is saved, and a context
// that ends after the write does not take it back. A context that has ended by the end of the credential step, by
// cancel or by its deadline, stops the run there, before any model question.
// Nothing the provider issued is revoked: a session not saved stays valid at
// the provider until it expires or the person removes it, and a Kilo device
// sign-in's token never expires and the SDK cannot revoke it, so an abandoned
// Kilo sign-in leaves a token on the account, which the person removes in the
// Kilo account's settings. Two runs saving to one store leave the session of
// the last to commit.
func ConfigureLLM(ctx context.Context, p Prompter, o Options) (Result, error) {
	if err := ctx.Err(); err != nil {
		return Result{}, fmt.Errorf("wizard: %w", err)
	}
	if err := o.checkNoLoopback(); err != nil {
		return Result{}, err
	}
	o.browser = &browserAnswer{}
	if o.LocalServers {
		var err error
		if o, err = withLocalServers(ctx, o); err != nil {
			return Result{}, err
		}
	}
	d, err := chooseProvider(p, o)
	if err != nil {
		return Result{}, err
	}
	res, cat, credential, err := unsavedStep(ctx, p, d, o)
	if err != nil {
		return Result{}, err
	}
	// A context that has ended by the end of the step stops the run here, before
	// any model question, with the context's error (0081-MADR N3).
	if err := ctx.Err(); err != nil {
		return Result{}, fmt.Errorf("wizard: %w", err)
	}
	if len(cat.Recommended) == 0 && len(cat.Usable) == 0 {
		// Ollama with nothing installed, or a provider whose listing failed
		// and which has no static catalog. Let the user type an id rather
		// than dead-ending the wizard.
		manual, inputErr := p.Input("No models found; enter a model id", existingModel(o, d.ID))
		if inputErr != nil {
			return Result{}, fmt.Errorf("enter model: %w", inputErr)
		}
		manual = strings.TrimSpace(manual)
		if manual == "" {
			// Returning Result{Model: ""} would hand the caller a
			// configuration that cannot generate anything.
			return Result{}, fmt.Errorf("wizard: no model available for %s and none entered", d.Label)
		}
		res.Model = manual
		// The new session is saved here, the last thing the run does, so any
		// error above, a context's end included, saved nothing (0081-MADR D5, N2).
		if err := commitCredential(ctx, p, d, credential); err != nil {
			return Result{}, err
		}
		return res, nil
	}

	if res.Model, err = selectModel(ctx, p, d, cat, o); err != nil {
		return Result{}, err
	}
	if o.NeedFallbacks {
		if res.Fallbacks, err = selectFallbacks(ctx, p, d, cat, res.Model, existingFallbacks(o, d.ID)); err != nil {
			return Result{}, err
		}
	}
	if err := commitCredential(ctx, p, d, credential); err != nil {
		return Result{}, err
	}
	return res, nil
}

// ResolveCredential runs ConfigureLLM's credential step alone, for a consumer
// with its own model picker: the provider (asked when id is empty, as
// ConfigureLLM asks it), its endpoint, the sign-in method and credential,
// every method included, the ChatGPT plan sign-in among them, and the listing
// that checks it, which asks again for a typed key it refuses (0056-MADR D1),
// and asks for an optional key it wants, as ConfigureLLM does (0066-MADR V2).
// It asks no model question, no fallback question and no model id, and ignores
// Options.Existing.Model and Options.NeedFallbacks.
//
// It returns the Result, with no Model and no Fallbacks, and the catalog the
// check listed, so the consumer need not list again. The credential is
// checked only with Options.Discover, by the listing and, for a Kilo
// credential used with no organization, first by a read of Kilo's profile,
// since Kilo's public listing answers every credential: a typed, environment
// or saved key, a device key, a device session and a kept session are each
// read once, and the profile's 401 is a refusal, handled as the listing's is.
// A profile that cannot say is a warning, and the credential goes on
// (0080-MADR D1 to D6). A credential with an organization, as the listing is
// given it, is checked by that organization's listing alone and the profile is
// not read (D4): the last catalog.WithKiloOrganization applied, an empty one
// included, where the options outside a For apply first, then those inside
// For(Kilo, ...), the wizard's own For with the Result's organization before
// any For in Options.ProviderOptions (listingOptions); else a token's embedded
// URL's; else the endpoint's path's. The
// catalog's Live is true for a
// listing from the provider: one it answered with this credential now, or
// within 10 minutes, from the listing cache; or, after a passing failure such
// as an HTTP 503, the last good one from within 24 hours, or the one
// Options.ProviderOptions hands in with catalog.WithLastGood, with Source
// catalog.ListStale and Err the failure. Live false is the provider's static
// catalog, which may be empty: without Discover, Err nil; after a listing
// that failed, Err saying why; after one that listed no usable model, Err
// nil (0066-MADR V6, Q5 (a), and its amendment "what Live says"). A listing
// that needs no credential, such as Hugging Face's, says nothing of the key.
//
// A new sign-in's session is saved right after its check has not refused it,
// before ResolveCredential returns: its Result means the session is saved, and
// its error that nothing was saved, except when the store's own Save fails
// after it has written: that error comes back with the new session in the
// store (0081-MADR D5, S53). An ended ctx, by cancel or
// by its deadline, before the save, gives an error matching ctx's and saves
// nothing, whatever the credential; one that ends after the write returns the
// Result. Nothing the provider issued is revoked, and a Kilo device sign-in's
// token, which never expires, is left on the account (see ConfigureLLM).
//
// A Prompter's error is returned, wrapped or as it is, so errors.Is matches
// it; so is a failed sign-in's, and Options.ShowDeviceCode's, as it is. An
// ended ctx gives an error matching ctx's,
// and a credential the provider refuses, one matching
// llmprovider.ErrAuthFailure, which for Kilo is the profile's 401; a Claude
// workspace refused after the third one entered, one matching
// llmprovider.ErrWorkspaceRequired or
// llmprovider.ErrWorkspaceNotFound. An id the Registry lacks, or that
// Options.Providers leaves out, gives an error matching
// llmprovider.ErrInvalidProvider; under Options.LocalServers, so does an id
// that is neither the Registry's nor a found server's, and, under
// Options.LocalServerProviders without chatcompat.Family, a found server's. A
// Prompter's choice out of range, or, three times, of a choice with a
// Choice.Unavailable reason, and a provider menu with no choice that can be
// chosen are plain errors, as are Options.SkipMethods leaving the provider no sign-in method
// and, under Options.NoEndpointPrompt, an endpoint refused, not reached, or
// missing for a provider with no default.
//
// Before a browser sign-in the person is asked where the browser is, once, and
// Options.NoLoopback with Options.NoPastePrompt is an error matching
// llmprovider.ErrInvalidRequest, returned before any question, as ConfigureLLM's
// doc says (0083-MADR D3, D4).
//
// A typed or pasted key that is empty once trimmed is asked for again, up to
// three asks in all for each prompt, and the third blank is a plain error
// that matches no sentinel, not llmprovider.ErrAuthFailure, even after a key
// the provider refused; an ended ctx stops a repeat ask with an error matching
// ctx's (0085-MADR D3, D10).
func ResolveCredential(ctx context.Context, p Prompter, o Options, id llmprovider.ProviderID) (Result, catalog.Catalog, error) {
	if err := ctx.Err(); err != nil {
		return Result{}, catalog.Catalog{}, fmt.Errorf("wizard: %w", err)
	}
	if err := o.checkNoLoopback(); err != nil {
		return Result{}, catalog.Catalog{}, err
	}
	o.browser = &browserAnswer{}
	if _, known := o.registry().Descriptor(id); o.LocalServers && (id == "" || !known) {
		var err error
		if o, err = withLocalServers(ctx, o); err != nil {
			return Result{}, catalog.Catalog{}, err
		}
	}
	d, err := credentialProvider(p, o, id)
	if err != nil {
		return Result{}, catalog.Catalog{}, err
	}
	// The step checks the context and saves a new session in one place,
	// commitCredential, so its Result means the session is saved and its error
	// that nothing was saved, but for a store's Save that fails after it has
	// written (0081-MADR D5, S53).
	return credentialStep(ctx, p, d, o)
}

// credentialProvider is ResolveCredential's provider: the one the user
// chooses when id is empty, else id's, which the run must be able to offer.
func credentialProvider(p Prompter, o Options, id llmprovider.ProviderID) (llmprovider.Descriptor, error) {
	if id == "" {
		return chooseProvider(p, o)
	}
	d, ok := o.registry().Descriptor(id)
	if !ok {
		if o.found.explains(id) {
			// A server this run found, which the consumer's declaration does
			// not say it can run as a Chat Completions server (0102-MADR DE52).
			return llmprovider.Descriptor{}, fmt.Errorf("wizard: provider %s is unavailable: %s: %w", id, o.found.reasons[id], llmprovider.ErrInvalidProvider)
		}
		return llmprovider.Descriptor{}, fmt.Errorf("wizard: no provider %q in the registry: %w", id, llmprovider.ErrInvalidProvider)
	}
	if len(o.Providers) > 0 && !slices.Contains(o.Providers, id) {
		return llmprovider.Descriptor{}, fmt.Errorf("wizard: provider %q is not in Options.Providers: %w", id, llmprovider.ErrInvalidProvider)
	}
	return d, nil
}

// chooseProvider asks which provider to configure, from the run's Registry as
// Options.Providers restricts it; Existing's provider is the default.
//
// A run under Options.LocalServers adds the servers it found after the
// Registry's rows, in this order: the registered local-<port> rows, the
// identified Ollamas offered as provider ollama, and the servers the consumer
// cannot run, each with a Choice.Unavailable reason; the default is never an
// unavailable choice, and a menu with none that can be chosen is a plain
// error before any question (0102-MADR DE43 to DE45, DE50, DE60).
func chooseProvider(p Prompter, o Options) (llmprovider.Descriptor, error) {
	descriptors, missing, err := selectableDescriptors(o.registry(), o.Providers)
	if err != nil {
		if !o.found.listed() {
			return llmprovider.Descriptor{}, err
		}
		// Providers names found servers alone, none of which the Registry
		// holds: the menu is the found rows (DE50).
		descriptors, missing = nil, slices.Clone(o.Providers)
	}
	descriptors = slices.DeleteFunc(descriptors, func(d llmprovider.Descriptor) bool { return o.found.hides(d.ID) })
	for _, id := range missing {
		if o.found.explains(id) {
			continue
		}
		p.Notify(LevelWarn, "no provider %q here; it is left out of the menu", id)
	}

	choices := make([]Choice, 0, len(descriptors))
	defaultIdx := -1
	for i, d := range descriptors {
		choices = append(choices, Choice{Label: d.Label, Detail: d.Notes})
		if d.ID == o.Existing.Provider {
			defaultIdx = i
		}
	}
	ollamas := o.found.ollamaRows()
	for _, row := range ollamas {
		if o.Existing.Provider == row.id || o.Existing.Provider == llmprovider.ProviderOllama &&
			sameEndpoint(o.Existing.BaseURL, row.descriptor.DefaultBaseURL) {
			defaultIdx = len(choices)
		}
		choices = append(choices, Choice{Label: row.descriptor.Label, Detail: row.descriptor.Notes})
	}
	var saved *foundRow
	for _, row := range o.found.unavailableRows() {
		if defaultIdx < 0 && o.Existing.Provider == row.id {
			saved = &row
		}
		choices = append(choices, Choice{Label: row.label, Detail: row.detail, Unavailable: row.reason})
	}
	first := slices.IndexFunc(choices, func(c Choice) bool { return c.Unavailable == "" })
	if first < 0 && len(choices) > 0 {
		// Every row is a found server the consumer cannot run. An empty
		// menu is the Prompter's to refuse, as before (0048-MADR).
		return llmprovider.Descriptor{}, errors.New("wizard: no provider in the menu can be chosen")
	}
	first = max(first, 0)
	if saved != nil {
		p.Notify(LevelWarn, "%s (saved) cannot be chosen: %s; the default is %s", saved.label, saved.reason, choices[first].Label)
	}
	if defaultIdx < 0 {
		defaultIdx = first
	}

	idx, err := choose(p, "Choose an LLM provider:", choices, defaultIdx)
	if err != nil {
		return llmprovider.Descriptor{}, fmt.Errorf("select provider: %w", err)
	}
	if idx >= len(descriptors) {
		return ollamas[idx-len(descriptors)].descriptor, nil
	}
	return descriptors[idx], nil
}

// hides reports a registered local-<port> id the menu does not list.
func (f *foundServers) hides(id llmprovider.ProviderID) bool { return f != nil && f.hidden[id] }

// explains reports a found server's id that the run has no registered
// descriptor for, which is not "left out" of a menu that lists its row.
func (f *foundServers) explains(id llmprovider.ProviderID) bool {
	if f == nil {
		return false
	}
	_, ok := f.reasons[id]
	return ok
}

// ollamaRows are the identified Ollamas offered as provider ollama.
func (f *foundServers) ollamaRows() []foundRow {
	if f == nil {
		return nil
	}
	return f.ollama
}

// unavailableRows are the found servers the consumer cannot run.
func (f *foundServers) unavailableRows() []foundRow {
	if f == nil {
		return nil
	}
	return f.unavailable
}

// unsavedStep resolves d's endpoint and credential, then checks it
// (checkCredential): Kilo's profile, for a Kilo credential used with no
// organization, then the model listing. A typed key the check refuses is asked
// for again, up to maxTypedKeys (0028-MADR D-H10). Each refusal of a typed key
// without the provider's confirmed shape names the shape (0059-MADR S1). It
// saves nothing: the credential is returned unsaved, for commitCredential to
// save once the check has not refused it, so a refused sign-in leaves the
// store as it was (0059-MADR W2; 0080-MADR D3; 0081-MADR D5). A check that ctx
// ended returns ctx's error (0080-MADR D6). A Claude key's existing
// workspace is listed with first; a workspace the listing refuses is asked
// for, up to maxTypedKeys, and a refusal after that saves nothing
// (0064-MADR D4, amendment "D4's pre-fill"). An optional key the listing
// wants is asked for as a typed key, the first asked being the first typed
// (0066-MADR V2). The Result names no model; the catalog is the listing, or
// the static one (0056-MADR D1).
func unsavedStep(ctx context.Context, p Prompter, d llmprovider.Descriptor, o Options) (Result, catalog.Catalog, resolvedCredential, error) {
	res := Result{Provider: d.ID}
	var err error
	if res.BaseURL, err = resolveBaseURL(ctx, p, d, o); err != nil {
		return Result{}, catalog.Catalog{}, resolvedCredential{}, err
	}
	credential, err := signIn(ctx, p, d, res.BaseURL, o, true)
	if err != nil {
		return Result{}, catalog.Catalog{}, resolvedCredential{}, err
	}
	res = credentialResult(res, credential)

	if d.ID == llmprovider.ProviderClaude && o.Existing.Provider == d.ID {
		res.Workspace = o.Existing.Workspace
	}

	cat, listErr := checkCredential(ctx, p, d, res, credential, o)
	for keys, workspaces := 1, 0; stepRefusal(listErr); {
		if refusedWorkspace(listErr) {
			if workspaces == maxTypedKeys {
				return Result{}, catalog.Catalog{}, resolvedCredential{}, fmt.Errorf("wizard: %s refused %d workspaces entered: %w",
					d.Label, workspaces, listErr)
			}
			p.Notify(LevelWarn, "%s needs a workspace for this key (%s)", d.Label, describe(listErr))
			workspace, wsErr := p.Input(workspacePrompt, workspaceDefault(o, d, workspaces))
			if wsErr != nil {
				return Result{}, catalog.Catalog{}, resolvedCredential{}, fmt.Errorf("enter workspace: %w", wsErr)
			}
			workspaces++
			if workspace = strings.TrimSpace(workspace); strings.ContainsFunc(workspace, unicode.IsControl) {
				p.Notify(LevelWarn, "a workspace ID holds no control character")
				continue
			}
			res.Workspace = workspace
			cat, listErr = checkCredential(ctx, p, d, res, credential, o)
			continue
		}
		if credential.kept {
			// The kept session is refused: the sign-in menu, once, with the
			// store as it was until a new session is saved (0066-MADR V7,
			// Q4 (a); 0059-MADR W2).
			p.Notify(LevelWarn, "the saved %s session was refused (%s); sign in again", d.Label, describe(listErr))
			if credential, err = signIn(ctx, p, d, res.BaseURL, o, false); err != nil {
				return Result{}, catalog.Catalog{}, resolvedCredential{}, err
			}
			res = credentialResult(res, credential)
			cat, listErr = checkCredential(ctx, p, d, res, credential, o)
			continue
		}
		if credential.keyFrom == keyAbsent {
			// The server wants the optional key: the first one asked is
			// the first typed (0066-MADR V2).
			p.Notify(LevelWarn, "%s refused the request without a key (%s); enter its key", d.Label, describe(listErr))
			keys = 0
		} else {
			typed := credential.keyFrom == keyTyped
			if !typed || keys == maxTypedKeys {
				if typed {
					notifyShape(p, d, credential.apiKey)
				}
				return Result{}, catalog.Catalog{}, resolvedCredential{}, refusalError(d, credential, keys, listErr)
			}
			p.Notify(LevelWarn, "%s refused this key (%s); enter another", d.Label, describe(listErr))
			notifyShape(p, d, credential.apiKey)
		}
		key, keyErr := promptAPIKey(ctx, p, d, o)
		if keyErr != nil {
			return Result{}, catalog.Catalog{}, resolvedCredential{}, keyErr
		}
		credential = staticCredential(CredAPIKey, key)
		credential.keyFrom = keyTyped
		res.Kind, res.APIKey = credential.kind, key
		keys++
		cat, listErr = checkCredential(ctx, p, d, res, credential, o)
	}
	// A check that ctx ended is neither a refusal nor a warning: the run stops
	// here with ctx's error (0080-MADR D6).
	if err := endedCheck(listErr); err != nil {
		return Result{}, catalog.Catalog{}, resolvedCredential{}, err
	}
	return res, cat, credential, nil
}

// commitCredential is the one place a credential is saved: ctx's error if ctx
// has ended, saving nothing, else c's save. The context is checked first, for
// every credential a run ends with, a typed key and a kept session included:
// the wizard never writes a key, but the run returns none after its context
// ended (0081-MADR D3, D5). A session passes a second check inside save, after
// the refresh lock is held (0082-MADR N-6).
func commitCredential(ctx context.Context, p Prompter, d llmprovider.Descriptor, c resolvedCredential) error {
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("wizard: %w", err)
	}
	return c.save(ctx, p, d)
}

// credentialStep is ResolveCredential's step: unsavedStep, then
// commitCredential right after it, so the session is saved as soon as its
// check has not refused it, and the error of a context that has ended means
// nothing was saved (0081-MADR D5). ConfigureLLM calls the two apart and
// commits as its last act.
func credentialStep(ctx context.Context, p Prompter, d llmprovider.Descriptor, o Options) (Result, catalog.Catalog, error) {
	res, cat, credential, err := unsavedStep(ctx, p, d, o)
	if err != nil {
		return Result{}, catalog.Catalog{}, err
	}
	if err := commitCredential(ctx, p, d, credential); err != nil {
		return Result{}, catalog.Catalog{}, err
	}
	return res, cat, nil
}

// credentialResult is res with c's credential in place of any earlier one's;
// the provider, endpoint and workspace stay.
func credentialResult(res Result, c resolvedCredential) Result {
	out := Result{Provider: res.Provider, BaseURL: res.BaseURL, Workspace: res.Workspace,
		Kind: c.kind, APIKey: c.apiKey, VendorAuthPath: c.vendorPath, Organization: c.organization}
	if c.session != nil {
		out.TokenExpiry = c.session.Expiry
		out.Issuer = c.session.Issuer
		out.ClientID = c.session.ClientID
		out.AccountID = c.session.AccountID
		out.FedRAMP = c.session.FedRAMP
	}
	return out
}

// registry is the run's Registry: the caller's, else every built-in provider.
func (o Options) registry() *llmprovider.Registry {
	if o.Registry != nil {
		return o.Registry
	}
	return providers.Default()
}

// selectableDescriptors returns the descriptors a run may offer, preserving
// the registry's menu order, and each id of allow the registry lacks, once,
// in allow's order (0066-MADR V11).
func selectableDescriptors(reg *llmprovider.Registry, allow []llmprovider.ProviderID) ([]llmprovider.Descriptor, []llmprovider.ProviderID, error) {
	all := reg.Descriptors()
	if len(allow) == 0 {
		return all, nil, nil
	}
	wanted := make(map[llmprovider.ProviderID]struct{}, len(allow))
	for _, id := range allow {
		wanted[id] = struct{}{}
	}
	var out []llmprovider.Descriptor
	for _, d := range all {
		if _, ok := wanted[d.ID]; ok {
			out = append(out, d)
		}
	}
	if len(out) == 0 {
		return nil, nil, fmt.Errorf("wizard: none of the requested providers exist: %v", allow)
	}
	var missing []llmprovider.ProviderID
	for _, id := range allow {
		if _, ok := reg.Descriptor(id); !ok && !slices.Contains(missing, id) {
			missing = append(missing, id)
		}
	}
	return out, missing, nil
}

// identityOptions is llmprovider.WithClientInfo for Options.Identity when it
// has a Name, else none: the first of the options for a request the wizard
// makes itself, so a WithClientInfo in ProviderOptions, which comes later,
// wins (0079-MADR D5).
func (o Options) identityOptions() []llmprovider.Option {
	if o.Identity.Name == "" {
		return nil
	}
	return []llmprovider.Option{llmprovider.WithClientInfo(o.Identity.Name, o.Identity.Version)}
}

// resolveBaseURL prompts for an endpoint when the provider supports one. A
// local provider is validated for reachability, with the caller's client
// and identity, and re-prompted on failure until ctx ends (0020-MADR F6). A
// remote provider with no default endpoint takes no blank one: it is asked
// again, and under NoEndpointPrompt it is an error (0066-MADR V3).
func resolveBaseURL(ctx context.Context, p Prompter, d llmprovider.Descriptor, o Options) (string, error) {
	if !d.SupportsBaseURL {
		return "", nil
	}
	def := d.DefaultBaseURL
	if o.Existing.Provider == d.ID && o.Existing.BaseURL != "" && o.existingFits(d) {
		def = o.Existing.BaseURL
	}
	needsURL := d.DefaultBaseURL == "" && !d.IsLocal
	check := o.identityOptions()
	if o.HTTPClient != nil {
		check = append(check, llmprovider.WithHTTPClient(o.HTTPClient))
	}
	check = append(check, o.ProviderOptions...)
	if o.NoEndpointPrompt {
		// Nothing to ask again with: a refusal or an unreachable endpoint is
		// the caller's to fix (0056-MADR D4).
		if !d.IsLocal {
			checked, vErr := validateBaseURL(p, def, false)
			if vErr == nil && checked == "" && needsURL {
				return "", fmt.Errorf("wizard: %s needs an endpoint: pass Options.Existing.BaseURL", d.Label)
			}
			return checked, vErr
		}
		if vErr := catalog.ValidateOllamaURLWith(ctx, def, check...); vErr != nil {
			// A run that ended during the check reached nothing worth naming:
			// the run's context decides, never the check's own bound
			// (0090-MADR S78; 0081-MADR D4).
			if err := ctx.Err(); err != nil {
				return "", fmt.Errorf("wizard: endpoint check ended: %w", err)
			}
			return "", fmt.Errorf("wizard: cannot reach %s: %w", def, vErr)
		}
		return def, nil
	}
	for {
		if err := ctx.Err(); err != nil {
			return "", fmt.Errorf("enter base URL: %w", err)
		}
		url, err := p.Input(fmt.Sprintf("%s endpoint", d.Label), def)
		if err != nil {
			return "", fmt.Errorf("enter base URL: %w", err)
		}
		if !d.IsLocal {
			checked, vErr := validateBaseURL(p, url, true)
			if errors.Is(vErr, errBaseURLRefused) {
				p.Notify(LevelWarn, "%v", vErr)
				continue
			}
			if vErr == nil && checked == "" && needsURL {
				p.Notify(LevelWarn, "%s needs an endpoint", d.Label)
				continue
			}
			return checked, vErr
		}
		vErr := catalog.ValidateOllamaURLWith(ctx, url, check...)
		if vErr == nil {
			return url, nil
		}
		// A run that ended during the check is told nothing and asked
		// nothing, whether the check failed to connect or was answered: the
		// run's context decides, never the check's own bound, as for the
		// listing's warnings (0090-MADR S78; 0081-MADR D4).
		if err := ctx.Err(); err != nil {
			return "", fmt.Errorf("enter base URL: %w", err)
		}
		// By class and status, never the server's text (0066-MADR V8;
		// 0056-MADR D3).
		var answered *llmprovider.APIError
		if errors.As(vErr, &answered) {
			p.Notify(LevelWarn, "%s answered: %s", url, describe(vErr))
		} else {
			p.Notify(LevelWarn, "cannot reach %s (%s)", url, describe(vErr))
		}
		again, err := p.Confirm("Try a different endpoint?", true)
		if err != nil {
			return "", err
		}
		if !again {
			return url, nil
		}
	}
}

// existingFits reports whether Existing's endpoint pre-fills d's question:
// always for a Registry row, and, for an Ollama row of a found server, whose
// endpoint is its own, only when Existing names the same host and port
// (0102-MADR DE43).
func (o Options) existingFits(d llmprovider.Descriptor) bool {
	held, ok := o.registry().Descriptor(d.ID)
	return !ok || held.DefaultBaseURL == d.DefaultBaseURL || sameEndpoint(o.Existing.BaseURL, d.DefaultBaseURL)
}

// maxTypedKeys is how many typed keys a run tries before it stops on a
// refusal (0028-MADR D-H10).
const maxTypedKeys = 3

// refusedCredential reports whether the listing's failure is the service
// refusing the credential: an authentication failure that is not a refusal
// to permit something (0028-MADR D-H2).
func refusedCredential(err error) bool { return signinflow.Refused(err) }

// refusedWorkspace reports whether the listing's failure is Anthropic
// refusing the workspace a key runs in, or asking for one (0064-MADR D3,
// D4).
func refusedWorkspace(err error) bool {
	return errors.Is(err, llmprovider.ErrWorkspaceRequired) || errors.Is(err, llmprovider.ErrWorkspaceNotFound)
}

// stepRefusal reports a listing failure unsavedStep answers itself, by
// asking again or by returning it: a refused credential or workspace.
func stepRefusal(err error) bool { return refusedCredential(err) || refusedWorkspace(err) }

// workspacePrompt asks for a Claude key's workspace (0064-MADR D4.1), and
// envWorkspace names the variable whose value AllowEnv offers as its
// default (D4.3, Q2).
const (
	workspacePrompt = "Enter the workspace ID (wrkspc_…) from Console → Settings → Workspaces"
	envWorkspace    = "ANTHROPIC_WORKSPACE_ID"
)

// workspaceDefault is the default of the workspace prompt after asked
// earlier ones: for the first, the existing Claude workspace, else
// envWorkspace's value under AllowEnv; for a later one, none (0064-MADR
// D4.3, amendment "D4's pre-fill").
func workspaceDefault(o Options, d llmprovider.Descriptor, asked int) string {
	switch {
	case asked > 0:
		return ""
	case o.Existing.Provider == d.ID && o.Existing.Workspace != "":
		return o.Existing.Workspace
	case o.AllowEnv:
		return o.lookupEnv()(envWorkspace)
	}
	return ""
}

// refusalError names the refused credential's source, so the user knows what
// to replace; keys is how many typed keys were tried. It wraps err, whose
// text can hold the service's message: a notice shows describe(err) instead
// (0056-MADR D3).
func refusalError(d llmprovider.Descriptor, c resolvedCredential, keys int, err error) error {
	switch {
	case c.keyFrom == keyTyped:
		return fmt.Errorf("wizard: %s refused %d keys: %w", d.Label, keys, err)
	case c.keyFrom == keyEnvironment:
		return fmt.Errorf("wizard: %s refused the key in %s: %w", d.Label, d.EnvVar, err)
	case c.keyFrom == keySaved:
		return fmt.Errorf("wizard: %s refused the saved key: %w", d.Label, err)
	case c.keyFrom == keyDevice:
		return fmt.Errorf("wizard: %s refused the device sign-in; sign in again: %w", d.Label, err)
	case c.kind == CredVendorCLI:
		return fmt.Errorf("wizard: %s refused the %s CLI login in %s; sign in there again: %w",
			d.Label, d.Label, c.vendorPath, err)
	case c.kind == CredOAuth:
		return fmt.Errorf("wizard: %s refused the sign-in; sign in again: %w", d.Label, err)
	case c.kind == CredNone:
		// A local provider's, which sends no key (0066-MADR V2).
		return fmt.Errorf("wizard: %s refused a request that carried no key: %w", d.Label, err)
	default:
		return fmt.Errorf("wizard: %s refused the pasted credential: %w", d.Label, err)
	}
}

// resolveAPIKey applies the precedence environment → existing → prompt, and
// says which gave the key. Any key shown to the user is masked; the raw value
// only ever reaches Result. A remote provider whose key is optional, such as
// a Chat Completions server, is offered the existing key, else lists with
// none, and is asked for one when the listing refuses that (0066-MADR V2);
// a local one sends none. An environment value or an existing key that is
// empty once trimmed is absent, as an empty one is: it is not offered and the
// typed prompt follows; one that is not blank is offered and used as it is,
// untrimmed (0085-MADR D5). ctx is read before the typed prompt asks again
// (see secretKey).
func resolveAPIKey(ctx context.Context, p Prompter, d llmprovider.Descriptor, o Options) (string, keySource, error) {
	if !d.RequiresAPIKey {
		if d.IsLocal {
			return "", keyOther, nil
		}
		switch key, kept, err := keepExistingKey(p, d, o); {
		case err != nil:
			return "", keyOther, err
		case kept:
			return key, keySaved, nil
		}
		return "", keyAbsent, nil
	}

	if o.AllowEnv && d.EnvVar != "" {
		if envVal := o.lookupEnv()(d.EnvVar); strings.TrimSpace(envVal) != "" {
			// The value is offered and, kept, used as it is (0085-MADR ST39);
			// one that holds a control character, such as a line feed at its
			// end, is refused by the provider, so the person is told first,
			// by the variable's name only (0095-MADR FU08).
			if strings.ContainsFunc(envVal, func(r rune) bool { return r < 0x20 || r == 0x7f }) {
				p.Notify(LevelWarn, "%s holds a control character, such as a line feed at its end; kept as it is, the provider refuses it", d.EnvVar)
			}
			use, err := p.Confirm(
				fmt.Sprintf("Use %s from the environment (%s)?", d.EnvVar, redact.MaskSecret(envVal)), true)
			if err != nil {
				return "", keyOther, err
			}
			if use {
				return envVal, keyEnvironment, nil
			}
		}
	}

	if key, kept, err := keepExistingKey(p, d, o); err != nil {
		return "", keyOther, err
	} else if kept {
		return key, keySaved, nil
	}

	key, err := promptAPIKey(ctx, p, d, o)
	return key, keyTyped, err
}

// keepExistingKey offers Existing's key for d, masked, and reports whether
// the user kept it. A key that is empty once trimmed is absent and not
// offered; one that is not is offered and, kept, returned as it is
// (0085-MADR D5).
func keepExistingKey(p Prompter, d llmprovider.Descriptor, o Options) (string, bool, error) {
	if o.Existing.Provider != d.ID || strings.TrimSpace(o.Existing.APIKey) == "" {
		return "", false, nil
	}
	keep, err := p.Confirm(
		fmt.Sprintf("Keep the existing key (%s)?", redact.MaskSecret(o.Existing.APIKey)), true)
	if err != nil || !keep {
		return "", false, err
	}
	return o.Existing.APIKey, true, nil
}

// promptAPIKey asks for d's API key, and warns when it is plainly another
// provider's (0059-MADR S1). A key's shape is named only once the provider
// refuses it, in unsavedStep. The key is trimmed, and a value that is empty
// once trimmed is asked for again, up to three asks in all, then ends the run
// with an error (secretKey; 0085-MADR D2, D3). Each call has its own three
// asks, so a key the provider refused is followed by three more. ctx is read
// before the second and the third ask, and an ended one ends the prompt with
// an error matching ctx's (D10).
func promptAPIKey(ctx context.Context, p Prompter, d llmprovider.Descriptor, o Options) (string, error) {
	key, err := secretKey(ctx, p, d, fmt.Sprintf("Enter your %s API key", d.Label), "enter API key")
	if err != nil {
		return "", err
	}
	warnForeignKey(p, d, key, o)
	return key, nil
}

// secretKey is the one place the wizard asks a Prompter's Secret for a key,
// for the typed key (promptAPIKey) and the pasted credential
// (resolveTokenStdin). It trims what Secret returns (a paste's spaces,
// 0020-MADR F18) and returns it unless it is empty once trimmed:
// strings.TrimSpace's empty, so a value of spaces, tabs, line breaks or a
// non-breaking space is refused, and inner whitespace, a control character, an
// invisible character Go does not count as space and a value that is not
// UTF-8 are not (0085-MADR D4).
//
// A blank value gives a warning notice and the prompt again, up to
// maxTypedKeys asks; the third blank ends the run with a plain error that
// matches no sentinel, not llmprovider.ErrAuthFailure (D3, D6). A Prompter's
// own error is wrapped as "<wrap>: " and returned at once, whatever value came
// with it. Before the second and the third ask, ctx is read: an ended one
// returns its error wrapped the same way, and Secret is not asked again (D10).
//
// The refusal is the one `value != ""` test below, so a later record can read
// a caller-set option at it (D2, D7).
func secretKey(ctx context.Context, p Prompter, d llmprovider.Descriptor, prompt, wrap string) (string, error) {
	for asked := 1; ; asked++ {
		if asked > 1 {
			if err := ctx.Err(); err != nil {
				return "", fmt.Errorf("%s: %w", wrap, err)
			}
		}
		value, err := p.Secret(prompt)
		if err != nil {
			return "", fmt.Errorf("%s: %w", wrap, err)
		}
		if value = strings.TrimSpace(value); value != "" {
			return value, nil
		}
		if asked == maxTypedKeys {
			return "", fmt.Errorf("wizard: no %s key entered after %d tries", d.Label, asked)
		}
		p.Notify(LevelWarn, "no key was entered; %s needs one", d.Label)
	}
}

// listingOptions are the options of the model listing, whichever provider was
// chosen, and of Kilo's sign-in check, which is given these and no others:
// Kilo's organization and Claude's workspace are in their overlays (0015-MADR
// D5; 0064-MADR D4; an empty one is the personal account, or a key scoped to
// its workspace). It is the one place they are built, so that the check decides
// whether a credential has an organization from exactly what the listing is
// given, in the order it is given (0080-MADR D4). llmprovider.ResolveOptions
// applies every option outside a For first, in order, then each For's, in
// order: so a caller's own option in ProviderOptions outside a For comes before
// the wizard's For with the Result's organization, which comes before any For
// the caller passed.
func (o Options) listingOptions(res Result) []llmprovider.Option {
	opts := append(o.identityOptions(),
		catalog.WithProfile(o.Profile),
		catalog.WithLimit(o.ModelLimit),
		llmprovider.For(llmprovider.ProviderKilo, catalog.WithKiloOrganization(res.Organization)),
		llmprovider.For(llmprovider.ProviderClaude, catalog.WithClaudeWorkspace(res.Workspace)),
	)
	if res.BaseURL != "" {
		opts = append(opts, llmprovider.WithBaseURL(res.BaseURL))
	}
	if o.HTTPClient != nil {
		opts = append(opts, llmprovider.WithHTTPClient(o.HTTPClient))
	}
	return append(opts, o.ProviderOptions...)
}

// notifyListing tells the person a listing's warning, unless the run's context
// has ended, by cancel or by deadline: the run is over, and returns ctx's error
// from the check that follows, so a warning about a built-in catalog (the
// descriptor's curated model ids, with no facts since 0093-MADR) would
// describe an outcome no one will use. It reads the run's ctx, never the
// listing's own bound, so a listing that outlasted Options.DiscoverLimit with
// the run alive is an outage and is told (0081-MADR D4; state-table rows S61,
// S71, S72, S77).
func notifyListing(ctx context.Context, p Prompter, level Level, format string, args ...any) {
	if ctx.Err() != nil {
		return
	}
	p.Notify(level, format, args...)
}

// discoverModels returns the catalog to offer: the live listing when requested
// and available, otherwise the descriptor's static catalog in both views
// (MADR 0007 §4). It also returns the listing's failure, whether the listing
// returned it or the catalog carries it, so the caller can tell a refused
// credential, which it reports itself, from an outage, reported here
// (0028-MADR D-H10).
func discoverModels(
	ctx context.Context,
	p Prompter,
	d llmprovider.Descriptor,
	res Result,
	source llmprovider.TokenSource,
	o Options,
) (catalog.Catalog, error) {
	chatGPT := (res.Kind == CredOAuth || res.Kind == CredVendorCLI) && d.ID == llmprovider.ProviderOpenAI
	// A ChatGPT session lists only from the Codex backend (MADR 0008 D11):
	// the Platform catalog is not available to it, so there is no fallback.
	static := d.StaticModels
	if chatGPT {
		static = nil
	}
	// The static catalog is cut in both views, which stay equal (0038-MADR
	// D3).
	fallback := catalog.Catalog{Recommended: cutModels(static, o.ModelLimit), Usable: cutModels(static, o.ModelLimit)}
	if !o.Discover {
		return fallback, nil
	}
	dCtx, cancel := context.WithTimeout(ctx, o.discoverLimit())
	defer cancel()

	opts := o.listingOptions(res)
	var cat catalog.Catalog
	var err error
	if chatGPT {
		cat, err = chatGPTCatalog(dCtx, o, d, res, source)
	} else {
		cat, err = catalog.List(dCtx, d.ID, source, opts...)
		if errors.Is(err, llmprovider.ErrUnsupported) {
			// An id catalog does not list, such as a third party's: ask
			// the provider (0015-MADR, amendment "the wizard lists a
			// provider through its own ListModels").
			cat, err = providerCatalog(dCtx, o, d, res, source)
		}
	}
	if err == nil && !cat.Live && stepRefusal(cat.Err) {
		err = cat.Err
	}
	if stepRefusal(err) {
		return fallback, err
	}
	// From here, a failed listing's catalog carries the failure, as
	// catalog.Catalog's Err says, whichever path listed (0066-MADR V6, Q5
	// (a)).
	if err != nil {
		fallback.Err = err
		if len(static) == 0 {
			notifyListing(ctx, p, LevelWarn, "could not list models for %s (%s)", d.Label, describe(err))
			return fallback, err
		}
		notifyListing(ctx, p, LevelWarn, "could not list models for %s (%s); using the built-in catalog", d.Label, describe(err))
		return fallback, err
	}
	fallback.Err = cat.Err
	if !cat.Live && cat.Err != nil && len(static) == 0 {
		// A failure a catalog carries, as a catalog.Lister's does, is told as
		// a failed ListModels is (0066-MADR V4).
		notifyListing(ctx, p, LevelWarn, "could not list models for %s (%s)", d.Label, describe(cat.Err))
		return fallback, cat.Err
	}
	// A live listing with nothing recommended is kept for search (0021-MADR
	// C13).
	if len(cat.Recommended) == 0 && (!cat.Live || len(cat.Usable) == 0) {
		if cat.Err != nil {
			// Told as every other failure beside a static catalog is
			// (0066-MADR V17).
			notifyListing(ctx, p, LevelWarn, "could not list models for %s (%s); using the built-in catalog", d.Label, describe(cat.Err))
		}
		return fallback, cat.Err
	}
	switch {
	case cat.Live || chatGPT:
	case cat.Err != nil:
		notifyListing(ctx, p, LevelWarn, "live model listing for %s is unavailable (%s); search covers the built-in catalog only",
			d.Label, describe(cat.Err))
	default:
		notifyListing(ctx, p, LevelInfo, "live model listing for %s is unavailable; search covers the built-in catalog only", d.Label)
	}
	return cat, cat.Err
}

// chatGPTCatalog lists a ChatGPT session through the openai provider's
// ListModels, built from the run's Registry: the catalog does not list ChatGPT
// sessions (0015-MADR amendment "the ChatGPT helpers leave llmprovider"). The
// listing is live; there is no static one to fall back to.
func chatGPTCatalog(
	ctx context.Context,
	o Options,
	d llmprovider.Descriptor,
	res Result,
	source llmprovider.TokenSource,
) (catalog.Catalog, error) {
	built, err := listerFor(o, d, res, source)
	if err != nil {
		return catalog.Catalog{}, err
	}
	lister, err := modelLister(d, built)
	if err != nil {
		return catalog.Catalog{}, err
	}
	models, err := lister.ListModels(ctx)
	if err != nil {
		return catalog.Catalog{}, err
	}
	models = withoutControl(models)
	// At most ModelLimit are recommended, as providerCatalog cuts them; search
	// covers them all (0026-MADR F47; 0038-MADR A2).
	recommended := cutModels(models, o.ModelLimit)
	return catalog.Catalog{Recommended: recommended, Usable: slices.Clone(models), Live: true}, nil
}

// providerCatalog lists a provider catalog does not know, such as a third
// party's: through its catalog.Lister when it has one, whose catalog keeps
// its menu, facts and Source, and with Recommended cut to
// Options.ModelLimit, which List takes only for a built-in (0066-MADR Q1;
// amendment "the Lister's options"); else through its own ListModels
// (0015-MADR, amendment "the wizard lists a provider through its own
// ListModels"). ListModels' ids are recommended in the provider's order, cut
// to Options.ModelLimit, and search covers them all. A provider that cannot
// list, or lists nothing, is an error, so the caller warns and offers the
// static catalog.
func providerCatalog(
	ctx context.Context,
	o Options,
	d llmprovider.Descriptor,
	res Result,
	source llmprovider.TokenSource,
) (catalog.Catalog, error) {
	built, err := listerFor(o, d, res, source)
	if err != nil {
		return catalog.Catalog{}, err
	}
	if l, ok := built.(catalog.Lister); ok {
		cat, err := l.ListCatalog(ctx)
		if err != nil {
			return catalog.Catalog{}, err
		}
		cat.Recommended = cutModels(cat.Recommended, o.ModelLimit)
		return cat, nil
	}
	lister, err := modelLister(d, built)
	if err != nil {
		return catalog.Catalog{}, err
	}
	models, err := lister.ListModels(ctx)
	if err != nil {
		return catalog.Catalog{}, err
	}
	if models = withoutControl(models); len(models) == 0 {
		return catalog.Catalog{}, fmt.Errorf("wizard: %s listed no models", d.Label)
	}
	recommended := cutModels(models, o.ModelLimit)
	return catalog.Catalog{Recommended: recommended, Usable: slices.Clone(models), Live: true}, nil
}

// withoutControl is a copy of models less each id holding a character a
// terminal acts on, which catalog drops from its own listings; a provider's
// ListModels is not catalog's (0066-MADR V1, Q3 (a)).
func withoutControl(models []string) []string {
	return slices.DeleteFunc(slices.Clone(models), func(m string) bool { return redact.StripControl(m) != m })
}

// cutModels is a copy of models, cut to its first limit when limit is
// positive (Options.ModelLimit; 0038-MADR A2).
func cutModels(models []string, limit int) []string {
	if limit > 0 && limit < len(models) {
		models = models[:limit]
	}
	return slices.Clone(models)
}

// listerFor builds d's provider from the run's Registry, with the run's
// credential, base URL, HTTP client and ProviderOptions, for its own listing.
func listerFor(
	o Options,
	d llmprovider.Descriptor,
	res Result,
	source llmprovider.TokenSource,
) (llmprovider.Provider, error) {
	opts := append(o.identityOptions(), llmprovider.WithTokenSource(source))
	if res.BaseURL != "" {
		opts = append(opts, llmprovider.WithBaseURL(res.BaseURL))
	}
	if o.HTTPClient != nil {
		opts = append(opts, llmprovider.WithHTTPClient(o.HTTPClient))
	}
	opts = append(opts, o.ProviderOptions...)
	return o.registry().New(d.ID, opts...)
}

// modelLister is built's llmprovider.ModelLister, or an error saying d cannot
// list.
func modelLister(d llmprovider.Descriptor, built llmprovider.Provider) (llmprovider.ModelLister, error) {
	lister, ok := built.(llmprovider.ModelLister)
	if !ok {
		return nil, fmt.Errorf("wizard: %s cannot list models", d.Label)
	}
	return lister, nil
}

// choose runs p.Select and checks its answer, so a Prompter that returns an
// index outside the menu is an error, not a panic (0020-MADR F49).
//
// A choice with a Choice.Unavailable reason is never returned, whatever the
// Prompter does: its index is refused with a LevelWarn notice and the menu
// asked again, and the third such answer is a plain error naming the menu
// (0102-MADR DE45).
func choose(p Prompter, title string, choices []Choice, defaultIdx int) (int, error) {
	for refused := 1; ; refused++ {
		idx, err := p.Select(title, choices, defaultIdx)
		if err != nil {
			return 0, err
		}
		if idx < 0 || idx >= len(choices) {
			return 0, fmt.Errorf("wizard: %q: the prompter chose %d of %d choices", title, idx, len(choices))
		}
		if choices[idx].Unavailable == "" {
			return idx, nil
		}
		if refused == maxUnavailableAnswers {
			return 0, fmt.Errorf("wizard: %q: the prompter chose a choice that cannot be chosen, %d times", title, refused)
		}
		p.Notify(LevelWarn, "%s cannot be chosen: %s", choices[idx].Label, choices[idx].Unavailable)
	}
}

// maxUnavailableAnswers is how many answers naming an unavailable choice end
// a menu with an error (0102-MADR DE45).
const maxUnavailableAnswers = 3

func modelChoices(provider llmprovider.ProviderID, models []string) []Choice {
	out := make([]Choice, 0, len(models))
	for _, m := range models {
		label := catalog.Label(provider, m)
		if label == m {
			out = append(out, Choice{Label: m})
			continue
		}
		out = append(out, Choice{Label: label})
	}
	return out
}
