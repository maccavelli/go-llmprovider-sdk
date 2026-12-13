---
status: proposed
date: 2026-12-13
decision-makers: repository owner
consulted: "the owner's ruling of 2026-12-13, relayed by the coordinator (quoted below); this repository at 2f6982c, read only (wizard/local_servers.go, wizard/configure.go, wizard/base_url.go, wizard/localservers_0066_test.go, llmprovider/providers/chatcompat/discover.go and its tests, llmprovider/options.go, llmprovider/settings.go, internal/nettest, docs/guides/api-standards.md, CHANGELOG.md, 0061-MADR, 0066-MADR, 0090-MADR, 0101-MADR and 0101-PLAN); mcp-server-magictools at 26f2a04, read only (cmd/mcp-server-magictools/config.go, go.mod, and its 0045-MADR with its amendment of 2026-12-11 and rows E14, I5 and L20)"
informed: "mcp-server-magictools, whose configure smokes the question came from; gobble-cli and every other caller of chatcompat.Discover, wizard.ConfigureLLM and wizard.ResolveCredential"
---

<!-- markdownlint-disable MD013 MD024 -->

# Make the Wizard's Local-Server Discovery Configurable: a Discovery-Endpoints Option on `chatcompat.Discover` and `wizard.Options`, and an Opt-In Environment Variable, with the Default Unchanged

## Context and Problem Statement

`chatcompat.Discover` asks seven ports on `127.0.0.1`, in a fixed order,
each with one `GET /v1/models` bounded by 300 ms, and the wizard calls it,
under `Options.LocalServers`, to add each server it finds to the provider
menu (0061-MADR E5; 0066-MADR V5, Q2 (a)). The ports are a package variable
a caller cannot change (`discoverPorts`, C1), the host is a constant (C2) and
the bound is a constant (C3). A caller that must see a different result, a
test that needs the same answer on every host, or a person whose server runs on a
port the list lacks, has no way to say so.

The question arrived from mcp-server-magictools. Its configure smokes give
different results on a host where a live Ollama answers on port 11434. Its
own record, 0045-MADR, names the case: "11434 is in use on this macOS
machine" (E14), so its check I5 prints `FAIL discover-ports` and no wizard
case runs there, and its row L20 is open on it.

### The owner's ruling of 2026-12-13

Relayed by the coordinator. The owner's words before the choice, verbatim:

> "it is in fact ollama running on this host. we need to fix this in a flexible and dynamic way that allows full functionality moving forward. provide 3 options with solutions not just workarounds. also, if ollama is running why would that not be a good thing? it would allow us to actually test the wizard against a live ollama instance?"

The question offered three options. The owner chose **"Configurable discovery + live family (Recommended)"**, whose text reads, verbatim:

> "go-llmprovider-sdk gains a discovery-endpoints option (its own record and release); magictools passes it through. The harness gets two families: deterministic cases point discovery at the test stub (same result on every host), and a live-provider family runs wherever a real Ollama is found, proving discover, model list, config and a real call end to end."

This record is the SDK's part of that ruling: "a discovery-endpoints option (its own record and release)". The harness's two families, and the way magictools passes the option through, are magictools' own record (C14, DE27).

### What the code does at `2f6982c`

* **C1.** The ports are one package variable, `var discoverPorts = []int{11434, 9931, 8080, 8000, 1337, 5001, 1234}` (`discover.go:30`), in the order of the result.
* **C2.** The host is one constant, `discoverHost = "127.0.0.1"` (`discover.go:23`).
* **C3.** Each ask is bounded by `discoverBound = 300 * time.Millisecond` (`discover.go:33`), inside the caller's context.
* **C4.** `Discover` asks every port at once, one goroutine each (`discover.go:74`), sends no key, and returns the servers that answer in the ports' order. A listing is a server, 401 or 403 a server that needs a key, anything else none (`askPort`).
* **C5.** The wizard calls it only under `Options.LocalServers` (`configure.go:423`; `ResolveCredential`'s own call, `configure.go:558`), with the HTTP client alone (`local_servers.go:26`; the amendment's C45).
* **C6.** A found server on the port of a local provider the Registry holds, Ollama's 11434, is not added, since it is offered already: the rule compares ports only (`local_servers.go:45`, `localPort`). A found server's id is `local-<port>`.
* **C7.** The wizard reads no environment variable itself. A caller passes `Options.LookupEnv` (`configure.go:323`), and R30 lets a library read the environment only inside an exported function whose name ends `FromEnv`, as `llmprovider.ModelProbesFromEnv` does (`options.go:111`).
* **C8.** The tests make `Discover` ask ports of their choosing by overwriting the package variable (`withPorts`, `discover_0061_test.go:66`), and the wizard's tests answer by port through a transport that refuses every other (`ports0066`, `localservers_0066_test.go:27`).
* **C9.** `internal/nettest.Port(t)` gives a loopback port that binds on every loopback address the host has, never handed to two tests of one process (`nettest.go:65`).

### What magictools does, which the ruling's premise leaves open (C10 to C14)

* **C10.** magictools requires `go-llmprovider-sdk v1.35.0` (its `go.mod:17`) and its `go` line is 1.27.5.
* **C11.** Its `configureTier` builds `wizard.Options` with `Discover: true`, `LookupEnv: os.Getenv`, `Existing` and a `Registry`, and **does not set `LocalServers`** (`config.go:657-671`). Its 0045-MADR amendment of 2026-12-11 records that `Discover: true` turns on the live model listing only, and that the seven-port probe is off in that module.
* **C12.** What differs on a host with a live Ollama is therefore, by that record, the endpoint the wizard pre-fills: Ollama's descriptor default, `http://127.0.0.1:11434`. 0045-MADR's I5 guards "against a stray server on those ports, such as an Ollama on 11434, the endpoint the wizard pre-fills", and its L20 option 1 has each wizard case type the stub's endpoint.
* **C13.** A discovery-endpoints option changes what `LocalServers` asks. It does not change the pre-fill of a provider the Registry holds. Whether the ruling's "deterministic cases point discovery at the test stub" can be met without more than this record adds depends on how magictools uses it (Q1).
* **C14.** The magictools-side change, its record and its harness families are that module's, not this record's work.

The problem this record decides: how a caller says where the wizard and `Discover` look for local servers, so that the default stays what it is and a test, a harness or a person can say something else, without the SDK reading the environment on its own and without turning a loopback probe into a network scan.

## Decision Drivers

* The default, with nothing set, is the same seven ports in the same order, byte for byte (the ruling's constraint; R45's spirit, though R45 is about the wire).
* A change to the exported API is additive (R48), each new name is listed with its call site (R55), and library code reads no environment variable (R30).
* `Discover` is loopback-only and sends no key: that is what lets it run without a question (0061-MADR E5), and the menu says "running on this machine".
* A caller with a harness it cannot recompile, a binary driven through a terminal, needs a way that is not a Go call: an environment variable the caller's own `LookupEnv` passes on.
* A test must not depend on what the host runs: no fixed port, free ports only, and a recording transport where a port need not be real.
* The SDK stays the SDK: it does not learn what a consumer's test harness is.

## Considered Options

* **A.** `chatcompat.WithDiscoveryEndpoints(...string)`, a `Discover`-only option; `wizard.Options.LocalServerEndpoints []string`; and `chatcompat.DiscoveryEndpointsFromEnv(lookup)`, which the wizard calls with `Options.LookupEnv`, reading `LLMPROVIDER_DISCOVERY_ENDPOINTS`. Endpoints are loopback only, `[host:]port`.
* **B.** The same, with `WithDiscoveryPorts(...int)` and `Options.LocalServerPorts []int` instead: ports on `127.0.0.1` alone.
* **C.** Only an environment variable, read by `Discover` itself.
* **D.** As A, with any host allowed, so that a server on another machine can be discovered.
* **E.** Change nothing in the SDK: a consumer replaces `Options.LocalServers` with its own call of an unexported-port `Discover` look-alike, or points its harness at a stub through the Registry.

## Decision Outcome

Chosen option: **"A"**, because it is the one that meets the ruling's words ("a discovery-endpoints option"), keeps the loopback-only rule by a check rather than by a type, covers a server bound to `::1` only, which B cannot say, and gives a caller that cannot change code a variable it reads through its own `LookupEnv`, which is R30's shape (C7). Options C, D and E are refused in "Pros and Cons".

The owner can overrule any row below that this record marks decided by its own judgement; the owner ruled the two questions the draft left open, Q1 and Q2, on 2026-12-13, and DE31 and DE32 record the rulings. No row is open.

### The API (DE1)

Three exported names, each with its call site (R55):

| Name | Package | Call site that needs it |
| :--- | :--- | :--- |
| `WithDiscoveryEndpoints(endpoints ...string) llmprovider.Option` | `providers/chatcompat` | `wizard`'s `withLocalServers`; a caller's own configure step that calls `Discover`, gobble-cli's |
| `DiscoveryEndpointsFromEnv(lookup func(string) string) llmprovider.Option` | `providers/chatcompat` | `wizard`'s `withLocalServers`, with `Options.LookupEnv`; a caller that calls `Discover` itself, with `os.Getenv` |
| `LocalServerEndpoints []string` | `wizard.Options` (a field) | mcp-server-magictools' `configureTier`, and any caller of the wizard |

* An endpoint is `port`, such as `1234`, meaning `127.0.0.1:1234`, or `host:port`, with `host` a loopback IP literal: `127.0.0.1`, any `127.0.0.0/8` address, or `[::1]`. No scheme, no path, no name (DE7 to DE10).
* `Discover` asks `http://<host>:<port>/v1/models` for each, as it asks the default ports now (C4).
* `DiscoveryEndpointsFromEnv` takes the reader as a parameter, so it reads nothing ambient; its name ends `FromEnv`, as R30 asks, and it follows `ModelProbesFromEnv`'s shape for an unset variable. The variable is `LLMPROVIDER_DISCOVERY_ENDPOINTS`, a comma-separated list.
* The wizard resolves the list for a run as DE13 decides and gives `Discover` one option, alongside the HTTP client.
* `WithDiscoveryEndpoints` is a scoped option of `chatcompat`, as `kilo.WithOrganization` is of Kilo: every `New` refuses it (R18, DE18). It is not a shared option, because no provider reads it.

### The state table

Each row is `decided` with its outcome and the test that pins it and, where a check is involved, the plant that proves it fails, `out of scope`, or `open`. Test names are the PLAN's; each is `Test<Subject>_<Case>_0102`. A plant is a deliberate breach, run by `tools/plant.py` on a scratch clone, never in the tree (the global rule on new checks).

| Row | Input or state | Status | Outcome | Test and plant |
| :--- | :--- | :--- | :--- | :--- |
| DE1 | The API shape | decided | Option A, the three names above | `TestDiscoverEndpoints_Option_0102` calls each; `make api-check` (against v1.35.2) lists three additions and no removal; plant: a name unexported, FAIL `api-check` |
| DE2 | Nothing set | decided | The seven ports, in the order of C1, on `127.0.0.1`, each with one `GET /v1/models`; the result in the same order; the wizard's menu unchanged | `TestDiscoverEndpoints_DefaultUnchanged_0102` records, through a transport that refuses every connection, each request's host, port and path, in order, and the wizard's menu with one server on 1234; every test of `discover_0061_test.go`, `control_0066_test.go` and `localservers_0066_test.go` is unchanged and green; plant: the default list reordered, or 1234 dropped, FAIL |
| DE3 | `WithDiscoveryEndpoints()` with no entry | decided | An empty explicit call is a mistake, not a switch: `Discover` returns `ErrInvalidRequest`, and asks nothing. Discovery is turned off by not setting `Options.LocalServers`, the one way it is turned off today | `TestDiscoverEndpoints_EmptyOption_0102`; plant: empty read as "the default", FAIL |
| DE4 | `Options.LocalServerEndpoints` nil or empty | decided | Unset: the next precedence level applies (DE13), as a zero field is "the default" throughout `Options` | `TestLocalServerEndpoints_NilIsUnset_0102` |
| DE5 | The variable unset, empty, or only blanks | decided | Unset: the default, as a shell's `export X=` commonly leaves it | `TestDiscoveryEndpointsFromEnv_Unset_0102` |
| DE6 | The variable set, not blank, with an empty item (`","`, `"1234,"`), a bad item, or no valid item | decided | `ErrInvalidRequest`; never the default, since a harness that mistypes a stub's port and silently gets the host's real servers is the failure this record exists to prevent | `TestDiscoveryEndpointsFromEnv_Malformed_0102`; plant: a malformed value falls back to the default, FAIL |
| DE7 | A host that is not a loopback IP literal: `192.0.2.1`, `10.0.0.1`, `0.0.0.0`, `::`, `[::ffff:192.0.2.1]`, a name (`localhost` included), a zone (`[::1%lo0]`), userinfo (`user:pw@127.0.0.1:1234`) | decided | Refused with `ErrInvalidRequest`, whatever the source. Why: `Discover`'s contract is loopback, never the network, and a request to a host the caller names is a different act (a scan, a request to a configured host at startup) with a different risk; the menu's "running on this machine" would be false; a remote server is already reachable through `Options.Existing` and the endpoint prompt, with their plain-http warning (0059-MADR W9). A name is refused since resolving it is a DNS read that may return a non-loopback address (`localhost` in a hosts file), and it would be two asks for one entry. The check is `net.ParseIP(host).IsLoopback()` on a literal, after refusing a zone and userinfo | `TestDiscoverEndpoints_NonLoopbackRefused_0102`, one case per input, each also asserting that the transport saw no request; plant: the loopback check removed, so that `192.0.2.1:1234` is asked, FAIL |
| DE8 | Accepted forms | decided | `1234`; `127.0.0.1:1234`; `127.0.0.2:1234`; `[::1]:1234`. A bare port is `127.0.0.1`. Whitespace around an item is trimmed in the variable and not in the option | `TestDiscoverEndpoints_Forms_0102` |
| DE9 | A URL: a scheme (`http://127.0.0.1:1234`), a path (`127.0.0.1:1234/v1`), a query or a fragment | decided | Refused with `ErrInvalidRequest` whose text says to give `host:port`, since `Discover` appends `/v1/models` itself. Why not accept a scheme and strip it: an `https://` entry would be silently asked over http, and a path would suggest a base path on a proxy that `Discover` never keeps (`Server.BaseURL` is `http://host:port/v1`, C4) | `TestDiscoverEndpoints_URLRefused_0102`; plant: a path accepted and dropped, FAIL |
| DE10 | An invalid port: empty, non-numeric, signed (`+80`), `0`, above 65535, or with a leading zero (`01234`) | decided | A port is a decimal number from 1 to 65535, written with digits only, no sign and no leading zero. Anything else is `ErrInvalidRequest` | `TestDiscoverEndpoints_BadPort_0102`; plant: `Atoi` alone, so `+80` passes, FAIL |
| DE11 | Duplicates: the same host and port after DE8's forms are normalised (`1234` and `127.0.0.1:1234`) | decided | Dropped, the first kept in its place; no error. One entry asked once. Why not an error: a list built from two sources repeats an entry harmlessly | `TestDiscoverEndpoints_Duplicates_0102` counts the requests; plant: no dedupe, FAIL (a second request) |
| DE12 | More than 32 endpoints, after dedupe | decided | `ErrInvalidRequest`. All entries are asked at once (C4), one socket and goroutine each, so a bound keeps a typo in a generated list from opening thousands; 32 is more than four times the default's seven. The number is this record's choice and no measurement stands behind it (provenance: "chosen, unmeasured", as R57 asks a number with no source to say) | `TestDiscoverEndpoints_Cap_0102` with 32 accepted and 33 refused; plant: the cap removed, FAIL |
| DE13 | Precedence | decided | Per run, the first that is set wins, as a whole list: `Options.LocalServerEndpoints`, else the variable read through `Options.LookupEnv`, else the default. For `Discover` called directly: the options in order, a later one winning (`DiscoveryEndpointsFromEnv` is passed before `WithDiscoveryEndpoints` for an explicit value to win, as `ModelProbesFromEnv` says), else the default. Lists are replaced, never merged | `TestLocalServerEndpoints_Precedence_0102`: field and variable both set, field wins; variable only; neither; `TestDiscoverEndpoints_LaterOptionWins_0102`; plant: the variable beats the field, FAIL |
| DE14 | Merge or replace | decided | Replace. A merge could not remove a default port, and a deterministic family must be able to ask the stub alone | covered by DE13's test; plant: the list appended to the defaults, FAIL |
| DE15 | `Options.LocalServers` false, with the field or the variable set | decided | Neither is read or checked: discovery is off and asks nothing, as today (`TestLocalServers_OffAsksNothing_0066`). A bad value is found when the option is turned on | `TestLocalServerEndpoints_OffReadsNothing_0102` (a `LookupEnv` that fails the test if called, and a bad field); plant: the variable read before the `LocalServers` test, FAIL |
| DE16 | A bad field or variable under `LocalServers` | decided | `ConfigureLLM` and `ResolveCredential` return an error matching `llmprovider.ErrInvalidRequest`, wrapped by "wizard: look for the servers on this machine", before any question and before any request | `TestLocalServerEndpoints_BadValueEndsRun_0102` for both functions, asserting no `Select` and no request |
| DE17 | The caller's slice, after the call | decided | The option and the wizard copy the list. A caller that edits its slice after `WithDiscoveryEndpoints` or after `ConfigureLLM` starts changes nothing, and the caller's `Options` are not written (`withLocalServers` already works on a copy) | `TestDiscoverEndpoints_SliceCopied_0102` under `-race`; plant: the slice kept, FAIL (the race or the changed ask) |
| DE18 | The option given to a provider's `New` | decided | Every `New`, `chatcompat.New` included, refuses it with `ErrInvalidRequest`, as R18 says of a foreign option. Phase 0 confirms how `chatcompat.New` resolves its scope, since `Discover` resolves with the scope `chatcompat` | `TestDiscoverEndpoints_NewRefuses_0102` for `chatcompat.New` and one built-in; plant: the option made shared, FAIL |
| DE19 | Discovery timing with many endpoints | decided | Unchanged by N: every endpoint is asked at once and each bounded by `discoverBound` within the caller's context, so the whole is the bound plus scheduling, whatever N up to the cap. Pinned by events, not by the clock: the transport holds each request until all N have arrived, so a sequential `Discover` deadlocks against the bound and fails, and it records that every request's context carries a deadline no later than the bound. An ended context is `Discover`'s error, as today | `TestDiscoverEndpoints_AllAtOnce_0102` for N = 1, 7, 32; `TestDiscoverEndpoints_BoundPerAsk_0102`; plant: the asks made one after another, FAIL (the barrier is never met) |
| DE20 | IPv6 loopback | decided | `[::1]:1234` is asked at `http://[::1]:1234/v1/models`, its `Server.BaseURL` is `http://[::1]:1234/v1`, its label `[::1]:1234`, and the wizard's row names `[::1]:1234`; `net.JoinHostPort` builds every address. A host with no IPv6 loopback fails that ask as a refused connection and is no server, as any silent port | `TestDiscoverEndpoints_IPv6_0102` over a recording transport (no socket) and `TestDiscoverEndpoints_IPv6Listener_0102`, which skips when `[::1]` cannot be bound, as `internal/nettest` decides; plant: the host joined as `host + ":" + port`, so `[::1]` loses its brackets, FAIL |
| DE21 | Two endpoints with one port on different hosts (`127.0.0.1:1234`, `[::1]:1234`) | decided | Both are asked and both may be found, but the wizard's id is `local-<port>` (C6) and a second `Register` of one id is refused, so **the first, in list order, is offered and the second is not**; kept so that ids a consumer saved before this record stay valid. Stated in the field's doc | `TestLocalServerEndpoints_PortCollision_0102` |
| DE22 | An override whose port is the Registry's local provider's (`11434`) | decided | Unchanged, port only (C6): it is not added, since it is offered already. A stub on any other port is added as `local-<port>`, labelled by its dialect if its listing carries a dialect's marks (an Ollama-shaped stub reads "Ollama (127.0.0.1:N)"), otherwise by host and port | `TestLocalServerEndpoints_OllamaPortStillSkipped_0102`, `TestLocalServerEndpoints_StubIsAnotherRow_0102` |
| DE23 | A server on an override that is not Ollama, or not a Chat Completions server | decided | The classification is unchanged and does not claim Ollama without its marks: a 200 listing with no dialect marks is "Chat Completions server (host:port)"; 401 or 403 is a server that needs a key; any other status, and a 200 whose body is not a listing, is no server. With overrides the chance of an unrelated service answering rises, so the menu never says more than the reply shows | `TestDiscoverEndpoints_NotOllama_0102`: a 200 listing without marks, an HTML 200, a 404, a 401; plant: any 200 labelled "Ollama", FAIL |
| DE24 | Concurrent use | decided | `Discover` keeps no state between calls: the endpoint list lives in the call's resolved settings, never in `discoverPorts` or any package variable (R29). Two calls at once with different lists get their own results | `TestDiscoverEndpoints_Concurrent_0102` under `-race`, two lists, 50 rounds; plant: the list stored in a package variable, FAIL under `-race` or by the crossed result |
| DE25 | A message that echoes what was refused | decided | An error names the entry's position and the reason, never the whole value: an entry may be `user:pw@host`, and R35 asks an error be redacted. The text says "endpoint 2: a host that is not a loopback address" | `TestDiscoverEndpoints_ErrorNoEcho_0102` with a planted secret in userinfo; plant: the entry echoed, FAIL |
| DE26 | Tests that never depend on what the host runs | decided | No new test names a port of the seven defaults for a real connection. Each uses a recording transport that dials nothing (as `ports0066`), or a listener on `internal/nettest.Port(t)`, with the ports the test chose put in the override. The default list is pinned only through a transport that refuses every connection. A guard transport in the tests fails a test on any request to a port the test did not name | `TestDiscoverEndpoints_HostIndependent_0102`: a listener on one default port held for the run, which the new tests never see; plant: a new test that omits its override and so asks the defaults, FAIL by the guard |
| DE27 | What magictools needs to pass it through | decided as a statement of the consumer's side; the change is its own record's | It takes the SDK at the release of DE30, sets `Options.LocalServerEndpoints` from its own flag or its `LookupEnv` (it already passes `os.Getenv`, so the variable works with no code, once `LocalServers` is on), and sets `Options.LocalServers` where it wants the menu to offer found servers. It decides the harness's two families (the ruling's "deterministic cases point discovery at the test stub" and "a live-provider family"), the `go.mod` bump from v1.35.0, and what it does about the Ollama pre-fill (C12). Not this record's work | none here; the magictools record's own |
| DE28 | A live test against a real Ollama | decided | One live-tagged test, `TestLive_DiscoverEndpoints_0102`, switched on by `LLMPROVIDER_LIVE_0102` (the repository's own switch form), asks the endpoint named by `LLMPROVIDER_LIVE_0102_ENDPOINT` (default `127.0.0.1:11434`) through `Discover` and requires one server labelled "Ollama" with at least one model; it skips with a reason when none answers or the switch is off. It is outside the offline guard, as live tests are, and CI only vets it. It proves the option against a real server, the point of the owner's question; the harness's end-to-end family, with a real call, is magictools' (DE27). Both variables are named in `AGENTS.md`'s live-tests section, as `scripts/check_tables.py` requires | `go vet -tags live_gateways ./...`; run by hand on this Mac, where an Ollama answers; plant: pointed at a stub whose listing carries no Ollama marks, FAIL |
| DE29 | Docs | decided | The field's, option's and helper's doc comments name the kinds each returns (R52), whether each is safe for concurrent use (R51), the variable and its precedence; the README's wizard section, `docs/architecture.md`'s `chatcompat` and `wizard` rows (R43), `api-standards.md`'s R17 and R30 lists (an amendment citing this record), and `AGENTS.md`'s live variables are updated in the same change; `make docs-check parity-check tables-check` exit 0 | the gates named |
| DE30 | Release | decided; DE32 settles its interplay with 0101 | A minor release, `v1.36.0` (additive API only, R48; `python3 -B tools/apidiff.py v1.35.2` lists three additions and no break). `CHANGELOG.md`: `### Added` under `[Unreleased]` with the three names and the default's statement, written before the tag (R53). The tag is the owner's, after CI is green on the pushed commit | `make changelog-check`; `tools/apidiff.py v1.35.2`; the release job after the tag |
| DE31 | The pre-fill of a provider's default endpoint in a consumer (C12): what this record reaches | decided (the owner's ruling of 2026-12-13, Q1, option 1) | The owner's words, verbatim: "Discovery + magictools handles pre-fill (Recommended)". The full option text was: "SDK 0102 adds configurable discovery endpoints (as drafted); magictools, in its own record, turns on wizard discovery (a real feature: it finds local model servers) and passes the endpoints, and supplies the provider endpoint itself via its existing config path in test mode. Each piece has one job." So this record stays discovery-only: it adds the three names of DE1 and no override of a provider's default endpoint, and the pre-fill is mcp-server-magictools' concern. **The consumer record is magictools' own** (C14, DE27): it turns on `Options.LocalServers`, passes the endpoints, and supplies the provider endpoint through its existing configuration path in test mode. Not this record's work | none here; the magictools record's own. This record's DE15 (off reads nothing) and DE22 (a stub on another port is another row) are what that record relies on |
| DE32 | The release as the tag that closes 0101 | decided (the owner's ruling of 2026-12-13, Q2, option 1) | The owner's words, verbatim: "v1.36.0 carries both, closes 0101 (Recommended)". `v1.36.0` carries 0102's feature and 0101's Go 1.27.5 Security entry, and 0101 closes on that tag. 0101-MADR S16 decided that the floor rides the next release; this is that release. `CHANGELOG.md`'s `[Unreleased]` keeps 0101's Security entry beside DE30's Added entry, and the PLAN's Phase 3 sets 0101's PLAN `complete` once the proxy shows `GoVersion` 1.27.5 at `v1.36.0`. 0101's MADR and PLAN carry a dated pointer to this row | `python3 -B tools/claims.py` on 0101's MADR; the proxy's `GoVersion` after the tag (Phase 3, step 4) |

### The two questions the draft put to the owner, and the rulings

Both are ruled (DE31, DE32); the options are kept as put, with the ruled one marked.

**Q1 (DE31). What the option reaches in magictools, given C11 to C13.** The ruling says "magictools passes it through". magictools does not set `LocalServers` today, and the endpoint its wizard pre-fills for Ollama is the descriptor's, which no discovery list changes. Without more, a stub on another port is reached only if the harness types its endpoint, as 0045-MADR's L20 option 1 already has it do.

1. **Discovery only, as ruled (Recommended). RULED, 2026-12-13.** This record adds the three names. magictools' own record sets `LocalServers` behind a knob it owns (a flag or `LLMPROVIDER_DISCOVERY_ENDPOINTS` through its `LookupEnv`), and handles the Ollama pre-fill itself, by `Existing`'s base URL or by the typed endpoint. Cost: the SDK change alone does not make magictools' smokes host independent; its record carries two changes.
2. **Also let a caller replace a provider's default endpoint for a run.** Add `Options.DefaultBaseURLs map[llmprovider.ProviderID]string` to this record. Cost: a fourth exported name and its rows; it duplicates what a caller can already do by registering a descriptor with another `DefaultBaseURL` or by `Existing`'s base URL; the record widens past "a discovery-endpoints option".
3. **Let the override reach the pre-fill: when `LocalServers` is on and an override is set, a found server with an Ollama dialect replaces the Ollama row's default endpoint for the run.** Cost: an implicit coupling between two features, a second reading of C6's port rule, and a behaviour only an override triggers; a surprise for a caller that set the override for another reason.

**Q2 (DE32). `v1.36.0` closes 0101, as a fact to confirm.** 0101-MADR S16 decided "no tag now; the floor rides the next release", and 0101-PLAN stays `in-progress` until a tag carries Go 1.27.5 (its Phase 2, step 2). `CHANGELOG.md`'s `[Unreleased]` already holds its Security entry. The next release, `v1.35.2` being the latest tag, is this record's `v1.36.0`; it would carry both. magictools needs both: its `go` line is already 1.27.5 (C10).

1. **`v1.36.0` carries both and closes 0101 (Recommended). RULED, 2026-12-13.** One tag, one CI release; the 0101 PLAN is set `complete` after the proxy shows `GoVersion` 1.27.5 at `v1.36.0`. Cost: 0101's floor waits for this feature's phases; a slip holds a security floor back.
2. **Tag 0101 alone first, `v1.35.3`, then `v1.36.0` for this record.** Cost: two releases and two CI release jobs; `[Unreleased]` split by hand before the first tag; a second `go.mod` bump for magictools.
3. **`v1.36.0` carries both, with a stop date.** As option 1, and if Phase 1 is not green by a date the owner names, tag `v1.35.3` for 0101 alone then. Cost: the owner names the date, and the split of the changelog is done under pressure if it comes.

### Consequences

* Good, because the default is pinned by a test that sees each request, so the change cannot alter it unseen.
* Good, because a harness or a person can say exactly what to ask, `[::1]` included, with no code, once the caller's `LookupEnv` passes the variable.
* Good, because a typo in the list is an error, never the host's real servers.
* Good, because the loopback rule is a check on a parsed literal, not a convention.
* Bad, because a server on another machine still cannot be discovered; the menu stays "running on this machine".
* Bad, because a caller that passes `LookupEnv: os.Getenv` and has the variable set in its environment now has discovery changed: that is the opt-in, and the field's doc says so.
* Bad, because three names are added to a package set that tries to keep its API small; each has a call site (R55).
* Neutral, because an option that only matters under `LocalServers` is invisible to a caller that never sets it, such as magictools today (C11).

### Confirmation

The PLAN's tests map one to one to the decided rows (DE1 to DE30); each has the plant named in its row. `make api-check`, `make docs-check`, `make parity-check`, `make tables-check`, `make changelog-check`, `make records-check` and `python3 -B tools/gate.py` pass at the end of Phase 2; CI passes on the pushed commit and the release job runs after the tag (Phase 3). The default's test is seen red first by being pointed at a changed default, on a scratch clone.

## Pros and Cons of the Options

### A. Endpoints option, field and a `FromEnv` helper

* Good, because it covers `::1` and the loopback range, and matches the ruling's words.
* Good, because the variable is read through the caller's `LookupEnv`, so the library reads nothing ambient (R30).
* Neutral, because a bare port is accepted as a convenience, so ports-only callers lose nothing.
* Bad, because the endpoint grammar needs its own validation rows (DE7 to DE12).

### B. Ports only

* Good, because loopback holds by construction, with no host to check.
* Bad, because it cannot say `[::1]` or another loopback address, and a server bound to `::1` alone (a documented Ollama setting) cannot be discovered.
* Bad, because adding hosts later is a second option beside it, or a breaking change.

### C. Environment variable only, read by `Discover`

* Bad, because R30 forbids a library reading the environment outside a `FromEnv` helper, and `Discover` is not one.
* Bad, because it is process-global: parallel tests cannot each have their own list, which DE24 and DE26 need.

### D. Any host

* Good, because a server on a LAN machine could be offered.
* Bad, because it breaks `Discover`'s loopback, never-the-network contract (DE7), makes "running on this machine" untrue, and turns a startup probe into a scan of hosts a caller or an environment variable names.
* Bad, because a remote server is already served by `Existing` and the endpoint prompt, with a warning for plain http.

### E. Change nothing in the SDK

* Bad, because the SDK's wizard would stay hard-wired, which is the ruling's complaint; each consumer would copy `Discover`'s code and drift from it.

## More Information

* The first appearances: 0061-MADR E5 and its amendment "E5's ports and a keyed server, confirmed before Phase 4e" (the seven ports and their sources); 0066-MADR V5 and Q2 (a) (the wizard's `LocalServers`); 0090-MADR (the endpoint question a cancelled run does not ask, the neighbouring code in `wizard`).
* Where the default list's ports come from is unchanged and not re-confirmed here.
* No decision here rests on an external CLI's behaviour, so no probe is recorded. DE28's live test is the one check against a real server.
* Not verified: how `chatcompat.New` resolves its scope for DE18 (Phase 0); whether a host with no IPv6 loopback fails `[::1]` asks as a refused connection on every OS CI runs (DE20's test skips where `[::1]` cannot be bound).
* Not this record: the magictools record and its harness (C14, DE27); a remote-server discovery; the Ollama pre-fill (Q1).

### Evidence index

<!-- claims: self=2f6982c -->

| Id | Claim | Location | Text |
| :--- | :--- | :--- | :--- |
| C1 | The ports are a package variable | `llmprovider/providers/chatcompat/discover.go:30` | `var discoverPorts = []int{11434, 9931, 8080, 8000, 1337, 5001, 1234}` |
| C2 | The host is a constant | `llmprovider/providers/chatcompat/discover.go:23` | `const discoverHost = "127.0.0.1"` |
| C3 | The bound is a constant | `llmprovider/providers/chatcompat/discover.go:33` | `const discoverBound = 300 * time.Millisecond` |
| C4 | Every port is asked at once | `llmprovider/providers/chatcompat/discover.go:74` | `wg.Go(func() { found[i] = askPort(` |
| C5 | The wizard calls Discover, with the client alone | `wizard/local_servers.go:26` | `servers, err := chatcompat.Discover(ctx, opts...)` |
| C15 | and only under LocalServers | `wizard/configure.go:423` | `if o.LocalServers {` |
| C6 | A server on the Registry's local port is skipped | `wizard/local_servers.go:45` | `offered[u.Port()]` |
| C7 | The wizard's environment reader is the caller's | `wizard/configure.go:323` | `func (o Options) lookupEnv() func(string) string {` |
| C16 | The one FromEnv precedent | `llmprovider/options.go:111` | `func ModelProbesFromEnv() Option {` |
| C8 | The tests overwrite the package variable | `llmprovider/providers/chatcompat/discover_0061_test.go:66` | `func withPorts(t *testing.T, ports ...int) {` |
| C9 | A free loopback port for a test | `internal/nettest/nettest.go:65` | `func Port(t testing.TB) int {` |
| C17 | The option the field documents | `wizard/configure.go:300` | `LocalServers bool` |
| R30 | The environment rule | `docs/guides/api-standards.md:296` | `R30. Library code reads no environment variable.` |
| R48 | The compatibility rule | `docs/guides/api-standards.md:372` | `R48. From` |
| R55 | The new-export rule | `docs/guides/api-standards.md:439` | `R55. A new export is justified.` |
| S16 | 0101's release decision | `docs/decisions/0101-MADR-go-1-27-5-for-the-december-2026-standard-library-advisories.md:128` | `O2-A: no tag now; the floor rides the next release` |
| P1 | The changelog's open section | `CHANGELOG.md:20` | `## [Unreleased]` |
