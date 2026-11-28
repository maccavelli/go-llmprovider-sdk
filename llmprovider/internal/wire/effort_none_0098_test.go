package wire

import (
	"errors"
	"slices"
	"testing"

	"github.com/maccavelli/go-llmprovider-sdk/llmprovider"
)

// TestLadder_NoneMinimal_0098 (0098-MADR EN6 to EN8): none and minimal step
// up only, none to the lowest effort the facts list, minimal never to none;
// an effort from low up never steps below low.
func TestLadder_NoneMinimal_0098(t *testing.T) {
	type e = llmprovider.Effort
	none, minimal, low, medium, high, xhigh, maxE := llmprovider.EffortNone, llmprovider.EffortMinimal,
		llmprovider.EffortLow, llmprovider.EffortMedium, llmprovider.EffortHigh, llmprovider.EffortXHigh, llmprovider.EffortMax
	for _, tc := range []struct {
		name    string
		want    e
		listed  []e
		known   bool
		refused []e
		rungs   []e
	}{
		{"none, no facts", none, nil, false, nil, []e{none, minimal, low, medium, high, xhigh, maxE}},
		{"none, listed", none, []e{none, low, medium}, true, nil, []e{none, low, medium}},
		{"none, lowest minimal", none, []e{minimal, low, medium, high}, true, nil, []e{minimal, low, medium, high}},
		{"none, lowest low", none, []e{low, medium, high}, true, nil, []e{low, medium, high}},
		{"none, lowest medium", none, []e{medium, high, xhigh}, true, nil, []e{medium, high, xhigh}},
		{"none refused", none, nil, false, []e{none}, []e{minimal, low, medium, high, xhigh, maxE}},
		{"minimal, no facts", minimal, nil, false, nil, []e{minimal, low, medium, high, xhigh, maxE}},
		{"minimal, none listed", minimal, []e{none, low, medium}, true, nil, []e{low, medium}},
		{"low, none listed: never down to none", low, []e{none, medium, high}, true, nil, []e{medium, high}},
		{"medium, no facts: down to low only", medium, nil, false, nil, []e{medium, low, high, xhigh, maxE}},
	} {
		if got := Ladder(tc.want, tc.listed, tc.known, tc.refused); !slices.Equal(got, tc.rungs) {
			t.Errorf("%s: %v; want %v", tc.name, got, tc.rungs)
		}
	}
	if got := AboveMinimal(); !slices.Equal(got, []e{low, medium, high, xhigh, maxE}) {
		t.Errorf("AboveMinimal: %v; want low to max", got)
	}
}

// TestLearner_NoneMinimal_0098 (0098-MADR EN9, EN10, EN14, EN15): none sent
// lower is warned as any effort; none on a model that does not reason asks
// nothing; none whose field is refused is sent as nothing, learned, and not
// warned as degraded.
func TestLearner_NoneMinimal_0098(t *testing.T) {
	none, minimal, low := llmprovider.EffortNone, llmprovider.EffortMinimal, llmprovider.EffortLow
	l := NewLearner(NewLearned(), "p", "u", "gpt-5-mini", nil, nil)
	got, warnings := l.Effort(none, []llmprovider.Effort{minimal, low}, true)
	if got != minimal || len(warnings) != 1 || warnings[0].Kind != llmprovider.WarningEffortDegraded ||
		warnings[0].Detail != "reasoning effort none is not offered for gpt-5-mini; sent minimal" {
		t.Errorf("none, lowest minimal: %s, %+v; want minimal, degraded", got, warnings)
	}
	if got := Off(none, true); got != "" {
		t.Errorf("Off(none, not reasoning) = %q; want nothing", got)
	}
	if got := Off(none, false); got != none {
		t.Errorf("Off(none, reasoning) = %q; want none", got)
	}
	if got := Off(low, true); got != low {
		t.Errorf("Off(low, not reasoning) = %q; want low", got)
	}

	refused := errors.New("refused")
	field := NewLearner(NewLearned(), "p", "u", "gpt-4.1", nil, refusing(Refusal{Field: true}))
	if got, _ := field.Effort(none, nil, false); got != none {
		t.Fatalf("none, no facts: %s; want none", got)
	}
	if resend, err := field.Check(refused); !resend || err != nil {
		t.Fatalf("the field refused: %t, %v; want a resend", resend, err)
	}
	got, warnings = field.Effort(none, nil, false)
	if got != "" || len(warnings) != 1 || warnings[0].Kind != llmprovider.WarningReasoningLearned {
		t.Errorf("none, the field refused: %q, %+v; want nothing, learned only", got, warnings)
	}
}

// TestCannotTurnOff_0098 (0098-MADR EN21): the facts say thinking cannot be
// turned off only when they state no toggle and list efforts.
func TestCannotTurnOff_0098(t *testing.T) {
	for _, tc := range []struct {
		name                string
		toggleKnown, toggle bool
		efforts             int
		want                bool
	}{
		{"no toggle, efforts", true, false, 5, true},
		{"a toggle, efforts", true, true, 5, false},
		{"toggle unknown", false, false, 5, false},
		{"no toggle, no efforts", true, false, 0, false},
	} {
		if got := CannotTurnOff(tc.toggleKnown, tc.toggle, tc.efforts); got != tc.want {
			t.Errorf("%s: %t; want %t", tc.name, got, tc.want)
		}
	}
	l := NewLearner(NewLearned(), "p", "u", "m", nil, nil)
	if !l.Thinking(true) || l.Thinking(false) {
		t.Errorf("nothing recorded: want the fallback")
	}
	l.SetThinking(false)
	if l.Thinking(true) {
		t.Errorf("recorded off: want off over the fallback")
	}
}
