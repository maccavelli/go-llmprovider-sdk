package wire

import (
	"fmt"
	"slices"

	"github.com/maccavelli/go-llmprovider-sdk/llmprovider"
)

// effortOrder is 0062-MADR D3's order of the efforts, lowest first, with
// none and minimal below low (0098-MADR rule 2).
var effortOrder = []llmprovider.Effort{llmprovider.EffortNone, llmprovider.EffortMinimal, llmprovider.EffortLow,
	llmprovider.EffortMedium, llmprovider.EffortHigh, llmprovider.EffortXHigh, llmprovider.EffortMax}

// effortFloor is the lowest effort a higher one steps down to: an effort from
// low to max never steps to minimal or none (0098-MADR rule 4).
var effortFloor = slices.Index(effortOrder, llmprovider.EffortLow)

// Ladder is the efforts a request for want may be sent at, in the order they
// are tried (0062-MADR D3): want itself, then each lower effort down to low,
// highest first, then each higher one, lowest first. none and minimal step
// up only, so minimal never steps to none (0098-MADR rules 3 and 4). An
// effort the facts do not list, when they are known, and an effort refused
// are left out. The first is sent; none left means the effort is left out of
// the request. An unknown want has none.
func Ladder(want llmprovider.Effort, listed []llmprovider.Effort, known bool, refused []llmprovider.Effort) []llmprovider.Effort {
	at := slices.Index(effortOrder, want)
	if at < 0 {
		return nil
	}
	rungs := []llmprovider.Effort{want}
	for i := at - 1; i >= effortFloor; i-- {
		rungs = append(rungs, effortOrder[i])
	}
	rungs = append(rungs, effortOrder[at+1:]...)
	return slices.DeleteFunc(rungs, func(e llmprovider.Effort) bool {
		return (known && !slices.Contains(listed, e)) || slices.Contains(refused, e)
	})
}

// AboveMinimal is the efforts from low up: the list a provider passes as
// known for a request for minimal it must not send as asked, so that the
// ladder sends low (0098-MADR EN34).
func AboveMinimal() []llmprovider.Effort { return slices.Clone(effortOrder[effortFloor:]) }

// Off is the effort to ask for want on a model: "" when want is
// llmprovider.EffortNone and the model's facts say it does not reason, since
// it is already off, else want (0098-MADR rule 5).
func Off(want llmprovider.Effort, notReasoning bool) llmprovider.Effort {
	if want == llmprovider.EffortNone && notReasoning {
		return ""
	}
	return want
}

// BudgetOverridesOff reports that a request's Reasoning, req, names a budget
// and no effort while WithReasoning's, option, is EffortNone: the request's
// budget then does not take the option's none, the one exception to the
// field-by-field fallback (0098-MADR EN5, the owner's ruling "A request's
// budget overrides a default 'off' (Recommended)").
func BudgetOverridesOff(req, option *llmprovider.Reasoning) bool {
	return req != nil && option != nil && req.Effort == "" && req.Budget > 0 && option.Effort == llmprovider.EffortNone
}

// CannotTurnOff reports that a model's facts say its thinking cannot be
// turned off: they state the toggle option as absent (toggleKnown, not
// toggle) and list efforts. On the Messages wire, EffortNone then sends the
// lowest listed effort; otherwise it sends no thinking (0098-MADR EN21).
func CannotTurnOff(toggleKnown, toggle bool, efforts int) bool {
	return toggleKnown && !toggle && efforts > 0
}

// DegradedWarning is the warning that a request for want on model was sent
// at sent, "" being none (0061-MADR D3; 0062-MADR D3).
func DegradedWarning(model string, want, sent llmprovider.Effort) llmprovider.Warning {
	shown := string(sent)
	if shown == "" {
		shown = "none"
	}
	return llmprovider.Warning{Kind: llmprovider.WarningEffortDegraded, Model: model,
		Detail: fmt.Sprintf("reasoning effort %s is not offered for %s; sent %s", want, model, shown)}
}
