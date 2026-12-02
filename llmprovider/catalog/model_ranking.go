package catalog

import (
	"cmp"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/maccavelli/go-llmprovider-sdk/llmprovider"
	"github.com/maccavelli/go-llmprovider-sdk/llmprovider/internal/listlimit"
)

// Use-case ranking of the recommended models (MADR 0009 §3–§4). Ranking is a
// pure function of the profile, the candidates and the clock; each lister
// builds candidates from the metadata its catalog publishes.

// rankingNow is the ranking clock. Tests pin it.
var rankingNow = time.Now

// Eligibility thresholds (MADR 0009 §3) and ordering weights (§4).
const (
	maxRankAgeDays    = 540   // 18 months of 30 days
	minRankContext    = 32768 // tokens
	minRankExpiryDays = 30
	maxPerRankGroup   = 2
	rankCostWeight    = 0.8
	rankAgeWeight     = 0.2
	rankDaysPerMonth  = 30.0
	rankNormFloor     = 0.01 // smallest normaliser, as in the reference simulation
	perMillionTokens  = 1e6
)

var (
	// smallModelRE is OpenCode's SMALL_MODEL_RE (packages/core/src/catalog.ts).
	smallModelRE = regexp.MustCompile(`\b(nano|flash|lite|mini|haiku|small|fast)\b`)
	// denseSizeRE reads a size such as 9b or 14B standing alone in an id, and
	// moeActiveRE a mixture of experts's active size, such as -a3b (MADR 0009
	// §3 item 11).
	denseSizeRE = regexp.MustCompile(`(?i)(?:^|[^a-z0-9])(\d+(?:\.\d+)?)b(?:[^a-z0-9]|$)`)
	moeActiveRE = regexp.MustCompile(`(?i)-a\d+(?:\.\d+)?b\b`)
	// unstableModelRE marks preview and experimental ids (MADR 0009 §3 item 6).
	unstableModelRE = regexp.MustCompile(`(?i)preview|-exp\b|experimental|alpha`)
	// opencodeGoRegionGated lists the OpenCode Go models served only when the
	// workspace allows region cn (MADR 0009 §3 item 8). They stay searchable.
	opencodeGoRegionGated = []string{
		opencodeDeepSeekV41Flash, opencodeDeepSeekFlash, opencodeDeepSeekV4Flash, opencodeDeepSeekV4Pro,
	}
	// togetherUnserved lists the Together ids a catalog refresh measured not
	// to answer on Together's serverless API, though models.dev lists them
	// (MADR 0009 §3 item 12). Each refresh's measurement adds to it, and
	// removes an id that answers again. They stay searchable.
	togetherUnserved = []string{
		"MiniMaxAI/MiniMax-M2.7", // 2026-10-12: HTTP 400 model_not_available, non-serverless
	}
)

// The OpenCode Go region-gated ids are named because they recur across the
// gate, the static catalogs, the route table and the tests (goconst).
const (
	opencodeDeepSeekV41Flash = "deepseek-v4.1-flash"
	opencodeDeepSeekFlash    = "deepseek-flash"
	opencodeDeepSeekV4Flash  = "deepseek-v4-flash"
	opencodeDeepSeekV4Pro    = "deepseek-v4-pro"
)

// rankCandidate is one usable model with the metadata its catalog publishes.
// Each *Known flag separates "absent" from a zero value; unknown values never
// exclude (MADR 0009 §3).
type rankCandidate struct {
	id    string
	group string
	small bool

	reasoning, reasoningKnown bool
	cost                      float64 // input + output, USD per million tokens
	costKnown                 bool
	ageDays                   int
	ageKnown                  bool
	context                   int // tokens; 0 is unknown
	status                    string
	expiryDays                int
	expiryKnown               bool
	bench                     float64 // Kilo terminalBench.overallScore
	benchKnown                bool
	preferred                 int // Kilo preferredIndex
	preferredKnown            bool
	// unusable is a model that takes no tools, or writes no text: never
	// eligible (0041-MADR D4).
	unusable bool
	// prices are what one cached turn reads, and turn its price at the
	// curation's workload, for ProfileAgent (0041-MADR D5).
	prices    turnPrices
	turn      float64
	turnKnown bool
}

// withTurn is c with its cached turn priced at w.
func (c rankCandidate) withTurn(w workload) rankCandidate {
	c.turn, c.turnKnown = w.turn(c.prices)
	return c
}

// rankQuarterDays is the release bucket ProfileAgent orders by: a quarter,
// so that the cached turn decides between models of one (0041-MADR D5).
const rankQuarterDays = 90

// quarter is c's release quarter, 0 for the newest; an unknown age is the
// oldest.
func (c rankCandidate) quarter() int {
	if c.ageKnown {
		return c.ageDays / rankQuarterDays
	}
	return math.MaxInt
}

// smallBlendMax is the most a small model's 3:1 blended price may be, in USD
// per million tokens: Artificial Analysis's middle band (0041-MADR D4).
const smallBlendMax = 1.0

// smallByPrice reports whether input and output prices, per million tokens,
// make a small model, (3 × input + output) / 4 ≤ smallBlendMax, and false
// for ok when the blend is not positive, so that the name decides.
func smallByPrice(input, output float64) (small, ok bool) {
	blend := (3*input + output) / 4
	if !(blend > 0) || math.IsInf(blend, 0) {
		return false, false
	}
	return blend <= smallBlendMax, true
}

// signal reports a provider quality signal (MADR 0009 §4).
func (c rankCandidate) signal() bool { return c.benchKnown || c.preferredKnown }

func (c rankCandidate) ageMonths() float64 { return float64(c.ageDays) / rankDaysPerMonth }

func (c rankCandidate) benchOrZero() float64 {
	if c.benchKnown {
		return c.bench
	}
	return 0
}

func (c rankCandidate) preferredOrInf() float64 {
	if c.preferredKnown {
		return float64(c.preferred)
	}
	return math.Inf(1)
}

func (c rankCandidate) costOrZero() float64 {
	if c.costKnown {
		return c.cost
	}
	return 0
}

// eligible applies MADR 0009 §3 for one provider.
func (c rankCandidate) eligible(provider llmprovider.ProviderID) bool {
	switch {
	case c.unusable,
		c.reasoningKnown && !c.reasoning,
		c.costKnown && c.cost == 0,
		c.ageKnown && c.ageDays > maxRankAgeDays,
		c.context > 0 && c.context < minRankContext,
		c.status == "deprecated", c.status == "alpha",
		c.expiryKnown && c.expiryDays <= minRankExpiryDays,
		unstableModelRE.MatchString(c.id),
		excludedAtRequest(provider, c.id):
		return false
	}
	return true
}

// excludedAtRequest reports the ids a request would fail on: the
// -contributor models, on OpenCode Go the region-gated ones, and on Together
// the ones measured not to serve (MADR 0009 §3 items 7, 8 and 12). The
// ranking, the fill and Go's fallback curation all leave them out; they stay
// searchable (0021-MADR D3).
func excludedAtRequest(provider llmprovider.ProviderID, id string) bool {
	return strings.Contains(id, "-contributor") ||
		provider == llmprovider.ProviderOpencodeGo && slices.Contains(opencodeGoRegionGated, id) ||
		provider == llmprovider.ProviderTogether && slices.Contains(togetherUnserved, id)
}

// rankNorm holds the blend normalisers over the eligible set: the largest
// known cost and age, never below rankNormFloor. An unknown cost or age counts
// as the maximum (MADR 0009 §4).
type rankNorm struct{ maxCost, maxAge float64 }

func newRankNorm(cands []rankCandidate) rankNorm {
	n := rankNorm{maxCost: rankNormFloor, maxAge: rankNormFloor}
	for _, c := range cands {
		if c.costKnown {
			n.maxCost = max(n.maxCost, c.cost)
		}
		if c.ageKnown {
			n.maxAge = max(n.maxAge, c.ageMonths())
		}
	}
	return n
}

func (n rankNorm) cost(c rankCandidate) float64 {
	if c.costKnown {
		return c.cost
	}
	return n.maxCost
}

func (n rankNorm) age(c rankCandidate) float64 {
	if c.ageKnown {
		return c.ageMonths()
	}
	return n.maxAge
}

// blend is OpenCode's 0.8 × cost + 0.2 × age, each normalised by the set's
// maximum.
func (n rankNorm) blend(c rankCandidate) float64 {
	return rankCostWeight*n.cost(c)/n.maxCost + rankAgeWeight*n.age(c)/n.maxAge
}

// utilityOrder: a quality signal first, then small, then lower blend, then id.
func (n rankNorm) utilityOrder(a, b rankCandidate) int {
	return cmp.Or(
		boolFirst(a.signal(), b.signal()),
		boolFirst(a.small, b.small),
		cmp.Compare(n.blend(a), n.blend(b)),
		strings.Compare(a.id, b.id),
	)
}

// capableOrder: a quality signal first, then higher terminalBench, lower
// preferredIndex, not-small, newer, costlier, then id. Unknown bench and cost
// count as 0, unknown preferredIndex as +Inf, unknown age as the maximum.
func (n rankNorm) capableOrder(a, b rankCandidate) int {
	return cmp.Or(
		boolFirst(a.signal(), b.signal()),
		cmp.Compare(b.benchOrZero(), a.benchOrZero()),
		cmp.Compare(a.preferredOrInf(), b.preferredOrInf()),
		boolFirst(!a.small, !b.small),
		cmp.Compare(n.age(a), n.age(b)),
		cmp.Compare(b.costOrZero(), a.costOrZero()),
		strings.Compare(a.id, b.id),
	)
}

// agentOrder is ProfileAgent's order within its band (0041-MADR D5): a
// quality signal first, then higher terminalBench, lower preferredIndex, the
// newer release quarter, the cheaper cached turn, an unknown one last, then
// id.
func agentOrder(a, b rankCandidate) int {
	return cmp.Or(
		boolFirst(a.signal(), b.signal()),
		cmp.Compare(b.benchOrZero(), a.benchOrZero()),
		cmp.Compare(a.preferredOrInf(), b.preferredOrInf()),
		cmp.Compare(a.quarter(), b.quarter()),
		boolFirst(a.turnKnown, b.turnKnown),
		cmp.Compare(a.turn, b.turn),
		strings.Compare(a.id, b.id),
	)
}

// agentBand is ProfileAgent's ranking: ProfileCapable's, its first six, the
// band, reordered by agentOrder. The price orders the band and never chooses
// its members (0041-MADR D5). A limit within the six cuts the reordered band.
// A filled id that is no candidate, as an OpenAI session's slug the document
// does not cover is (0100-MADR D4), follows the candidates in the fill's
// order; every other caller makes every id a candidate.
func agentBand(provider llmprovider.ProviderID, cands []rankCandidate, fill []string, limit int) []string {
	n := limit
	if n > 0 && n < MaxListed {
		n = MaxListed
	}
	out := rankRecommended(ProfileCapable, provider, cands, fill, n)
	byID := make(map[string]rankCandidate, len(cands))
	for _, c := range cands {
		byID[c.id] = c
	}
	slices.SortStableFunc(out[:min(len(out), MaxListed)], func(a, b string) int {
		ca, aok := byID[a]
		cb, bok := byID[b]
		switch {
		case aok && bok:
			return agentOrder(ca, cb)
		case aok != bok:
			return boolFirst(aok, bok)
		}
		return 0
	})
	return listlimit.Cut(out, limit)
}

// boolFirst orders true before false.
func boolFirst(a, b bool) int {
	switch {
	case a == b:
		return 0
	case a:
		return -1
	}
	return 1
}

// utilityExcluded reports ids the utility profile never recommends, ranked or
// filled: Kilo's kilo-auto/* managed tiers (MADR 0009 §3 item 9, a maintainer
// decision), and on any provider a dense model of 14B or less (§3 item 11).
// They stay searchable and eligible under ProfileCapable; ProfileAgent ranks as
// ProfileCapable does (agentBand), so it never reaches here.
func utilityExcluded(profile Profile, provider llmprovider.ProviderID, id string) bool {
	if profile == ProfileCapable {
		return false
	}
	return provider == llmprovider.ProviderKilo && strings.HasPrefix(id, "kilo-auto/") || smallDense(id)
}

// smallDenseMax is the largest dense size, in billions of parameters, that
// MADR 0009 §3 item 11 leaves out of the utility six.
const smallDenseMax = 14

// smallDense reports whether id names a dense model of smallDenseMax or less:
// a size standing alone in the id, where the id names no mixture of experts's
// active size (MADR 0009 §3 item 11).
func smallDense(id string) bool {
	if moeActiveRE.MatchString(id) {
		return false
	}
	for _, m := range denseSizeRE.FindAllStringSubmatch(id, -1) {
		if size, err := strconv.ParseFloat(m[1], 64); err == nil && size <= smallDenseMax {
			return true
		}
	}
	return false
}

// rankRecommended returns at most limit distinct ids, or every one when limit
// is zero or less: the eligible candidates in profile order, at most
// maxPerRankGroup per group, then fill in order, skipping ids already chosen
// or excluded (MADR 0009 §4, MADR 0013 A1, 0038-MADR D1).
func rankRecommended(profile Profile, provider llmprovider.ProviderID, cands []rankCandidate, fill []string, limit int) []string {
	if profile == ProfileAgent {
		return agentBand(provider, cands, fill, limit)
	}
	var eligible []rankCandidate
	for _, c := range cands {
		if c.eligible(provider) && !utilityExcluded(profile, provider, c.id) {
			eligible = append(eligible, c)
		}
	}
	norm := newRankNorm(eligible)
	if profile == ProfileCapable {
		slices.SortFunc(eligible, norm.capableOrder)
	} else {
		slices.SortFunc(eligible, norm.utilityOrder)
	}
	out := make([]string, 0, MaxListed)
	perGroup := map[string]int{}
	for _, c := range eligible {
		if limit > 0 && len(out) == limit {
			break
		}
		if perGroup[c.group] >= maxPerRankGroup || slices.Contains(out, c.id) {
			continue
		}
		perGroup[c.group]++
		out = append(out, c.id)
	}
	for _, id := range fill {
		if limit > 0 && len(out) == limit {
			break
		}
		if !slices.Contains(out, id) && !utilityExcluded(profile, provider, id) && !excludedAtRequest(provider, id) {
			out = append(out, id)
		}
	}
	return out
}

// rankGroup is the diversity group: the vendor prefix before "/" with any
// leading "~" removed; else the leading letters of the lower-cased family,
// so gpt-sol and gpt-luna are one group (0021-MADR D3); else the family;
// else the id itself.
func rankGroup(id, family string) string {
	if strings.Contains(id, "/") {
		vendor, _, _ := strings.Cut(strings.TrimLeft(id, "~"), "/")
		return vendor
	}
	if letters := familyLetters.FindString(strings.ToLower(family)); letters != "" {
		return letters
	}
	if family != "" {
		return family
	}
	return id
}

// familyLetters is a family's leading letters.
var familyLetters = regexp.MustCompile(`^[a-z]+`)

// isSmallModel applies smallModelRE to the lower-cased, space-joined parts.
func isSmallModel(parts ...string) bool {
	return smallModelRE.MatchString(strings.ToLower(strings.Join(parts, " ")))
}

// floorDays is the whole days from a to b, rounded down, as Python's
// timedelta.days (the reference simulation).
func floorDays(a, b time.Time) int { return int(math.Floor(b.Sub(a).Hours() / 24)) }

// parseRankDate reads YYYY-MM-DD, YYYY-MM or YYYY at UTC midnight; a missing
// month or day is 1 (models.dev writes "2026-07" for some Hugging Face models).
func parseRankDate(s string) (time.Time, bool) {
	for _, layout := range []string{time.DateOnly, "2006-01", "2006"} {
		if t, err := time.Parse(layout, strings.TrimSpace(s)); err == nil {
			return t, true
		}
	}
	return time.Time{}, false
}

// kiloCandidate reads one Kilo listing entry (MADR 0009 §2). A created of 0
// or less is unknown: Kilo reports 0 for every kilo-auto tier.
func kiloCandidate(e kiloCatalogEntry, now time.Time) rankCandidate {
	c := rankCandidate{
		id:             e.ID,
		group:          rankGroup(e.ID, ""),
		small:          isSmallModel(e.ID, e.Name),
		reasoning:      slices.Contains(e.SupportedParameters, jsonKeyReasoning),
		reasoningKnown: true,
		context:        e.ContextLength,
	}
	prompt, promptOK := kiloPrice(e.Pricing.Prompt)
	completion, completionOK := kiloPrice(e.Pricing.Completion)
	if promptOK && completionOK {
		c.cost, c.costKnown = (prompt+completion)*perMillionTokens, true
		c.prices.input, c.prices.output, c.prices.known = prompt*perMillionTokens, completion*perMillionTokens, true
		if read, ok := kiloPrice(e.Pricing.InputCacheRead); ok && e.Pricing.InputCacheRead != "" {
			c.prices.read, c.prices.readKnown = read*perMillionTokens, true
		}
		if write, ok := kiloPrice(e.Pricing.InputCacheWrite); ok && e.Pricing.InputCacheWrite != "" {
			c.prices.write, c.prices.writeKnown = write*perMillionTokens, true
		}
		if small, ok := smallByPrice(prompt*perMillionTokens, completion*perMillionTokens); ok {
			c.small = small
		}
	}
	if e.Created > 0 {
		c.ageDays, c.ageKnown = floorDays(time.Unix(e.Created, 0), now), true
	}
	if t, ok := parseRankDate(e.ExpirationDate); ok {
		c.expiryDays, c.expiryKnown = floorDays(now, t), true
	}
	if e.TerminalBench != nil && e.TerminalBench.OverallScore != nil {
		c.bench, c.benchKnown = *e.TerminalBench.OverallScore, true
	}
	if e.PreferredIndex != nil {
		c.preferred, c.preferredKnown = *e.PreferredIndex, true
	}
	return c
}

// kiloPrice parses one Kilo per-token price. A blank, negative ("-1", the
// variable-priced kilo-auto tiers), non-finite or unparseable price is unknown
// (MADR 0009 §3; MADR 0013 A2–A3).
func kiloPrice(s string) (float64, bool) {
	v, err := strconv.ParseFloat(strings.TrimSpace(s), 64)
	return v, err == nil && v >= 0 && !math.IsInf(v, 1)
}
