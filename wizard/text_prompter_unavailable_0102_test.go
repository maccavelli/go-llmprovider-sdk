package wizard

import (
	"bytes"
	"slices"
	"strings"
	"testing"
)

// 0102-PLAN Phase 1b (0102-MADR DE46): how TextPrompter shows a choice that
// cannot be chosen, and refuses it.

// unavailableMenu0102 is a menu whose second row is unavailable with a
// reason and whose third is unavailable with a reason holding an escape
// sequence a terminal would act on.
func unavailableMenu0102() []Choice {
	return []Choice{
		{Label: "One", Detail: "first"},
		{Label: "Two", Detail: "second; unsupported: gone", Unavailable: "gone"},
		{Label: "Three", Unavailable: "bad\x1b[31mred"},
	}
}

// text0102 is a TextPrompter over in, with its output.
func text0102(in string) (*TextPrompter, *bytes.Buffer) {
	var out bytes.Buffer
	return &TextPrompter{In: strings.NewReader(in), Out: &out}, &out
}

// TestTextPrompter_Unavailable_0102 (DE46): the marker, the refusal and the
// second ask, the moved default, the all-unavailable error, and MultiSelect.
func TestTextPrompter_Unavailable_0102(t *testing.T) {
	t.Run("marker keeps the number and prints no escape", func(t *testing.T) {
		p, out := text0102("1\n")
		idx, err := p.Select("Pick:", unavailableMenu0102(), 0)
		if err != nil || idx != 0 {
			t.Fatalf("Select = %d, %v; want 0", idx, err)
		}
		got := out.String()
		for _, want := range []string{"2) Two — second; unsupported: gone (unavailable)", "3) Three (unavailable)", "1) One — first\n"} {
			if !strings.Contains(got, want) {
				t.Errorf("output %q; want it to hold %q", got, want)
			}
		}
		if strings.ContainsRune(got, 0x1b) {
			t.Errorf("output %q holds an escape byte", got)
		}
	})
	t.Run("refusal and the second ask", func(t *testing.T) {
		p, out := text0102("2\n3\n1\n")
		idx, err := p.Select("Pick:", unavailableMenu0102(), 0)
		if err != nil || idx != 0 {
			t.Fatalf("Select = %d, %v; want 0 after two refusals", idx, err)
		}
		got := out.String()
		if !strings.Contains(got, "warning: choice 2 is unavailable: gone") ||
			!strings.Contains(got, "warning: choice 3 is unavailable: bad[31mred") {
			t.Errorf("output %q; want both refusals, the reason stripped of its escape", got)
		}
		if n := strings.Count(got, "Select [1-3]"); n != 3 {
			t.Errorf("%d asks; want three", n)
		}
		if strings.ContainsRune(got, 0x1b) {
			t.Errorf("output %q holds an escape byte", got)
		}
	})
	t.Run("refusal on the last line is an error", func(t *testing.T) {
		p, _ := text0102("2")
		if idx, err := p.Select("Pick:", unavailableMenu0102(), 0); err == nil {
			t.Errorf("Select = %d, nil; want a plain error on the input's last line", idx)
		}
	})
	t.Run("a default that is unavailable moves", func(t *testing.T) {
		p, out := text0102("\n")
		idx, err := p.Select("Pick:", unavailableMenu0102(), 1)
		if err != nil || idx != 0 || !strings.Contains(out.String(), "(default 1)") {
			t.Errorf("Select = %d, %v, output %q; want 0 and (default 1)", idx, err, out.String())
		}
		p, _ = text0102("\n")
		menu := []Choice{{Label: "A", Unavailable: "x"}, {Label: "B"}}
		if idx, err := p.Select("Pick:", menu, 0); err != nil || idx != 1 {
			t.Errorf("Select = %d, %v; want the first available, 1", idx, err)
		}
	})
	t.Run("none available is an error before anything is printed", func(t *testing.T) {
		p, out := text0102("1\n")
		menu := []Choice{{Label: "A", Unavailable: "x"}, {Label: "B", Unavailable: "y"}}
		if _, err := p.Select("Pick:", menu, 0); err == nil || out.Len() != 0 {
			t.Errorf("err = %v, output %q; want an error and nothing printed", err, out.String())
		}
	})
	t.Run("MultiSelect marks and refuses alike", func(t *testing.T) {
		p, out := text0102("1,2\n1\n")
		got, err := p.MultiSelect("Pick:", unavailableMenu0102(), nil)
		if err != nil || !slices.Equal(got, []int{0}) {
			t.Fatalf("MultiSelect = %v, %v; want [0] after the refusal", got, err)
		}
		text := out.String()
		if !strings.Contains(text, "(unavailable)") || !strings.Contains(text, "warning: choice 2 is unavailable: gone") {
			t.Errorf("output %q; want the marker and the refusal", text)
		}
	})
	t.Run("MultiSelect drops a preselected unavailable index", func(t *testing.T) {
		p, out := text0102("\n")
		got, err := p.MultiSelect("Pick:", unavailableMenu0102(), []int{0, 1})
		if err != nil || !slices.Equal(got, []int{0}) {
			t.Fatalf("MultiSelect = %v, %v; want [0]", got, err)
		}
		if n := strings.Count(out.String(), "(selected)"); n != 1 {
			t.Errorf("output %q; want the one available row marked selected", out.String())
		}
		if !strings.Contains(out.String(), "blank keeps 1;") {
			t.Errorf("output %q; want the hint to name the available row alone", out.String())
		}
	})
}
