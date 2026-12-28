package transport

import (
	"context"
	"testing"
	"testing/synctest"
	"time"
)

// The listing bound's value type and default (0105-MADR D2, LB1, LB2, LB16).
// The deadlines are read in a synctest bubble, so they are exact and no clock
// decides the test (LB20).

type mark0105 struct{}

// marking0105 is a ListingContextFunc whose contexts carry name.
func marking0105(name string) ListingContextFunc {
	return func(parent context.Context) (context.Context, context.CancelFunc) {
		return context.WithCancel(context.WithValue(parent, mark0105{}, name))
	}
}

// TestDefaultListingContext_0105 (LB1, LB2, LB16): the default is the parent
// with a deadline exactly 10 s on; a reader given no value, or a nil
// function, returns the default; the last value given wins.
func TestDefaultListingContext_0105(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		start := time.Now()
		for name, fn := range map[string]ListingContextFunc{
			"default":  DefaultListingContext,
			"absent":   ListingContextOf(nil),
			"nil_func": ListingContextOf([]any{&ListingContext{}}),
			"nil_last": ListingContextOf([]any{&ListingContext{Fn: marking0105("first")}, &ListingContext{}}),
			"nil_ptr":  ListingContextOf([]any{(*ListingContext)(nil)}),
		} {
			ctx, cancel := fn(context.Background())
			d, ok := ctx.Deadline()
			cancel()
			if !ok || d.Sub(start) != 10*time.Second {
				t.Errorf("%s: deadline = start + %v (set %t); want exactly 10s", name, d.Sub(start), ok)
			}
			if m := ctx.Value(mark0105{}); m != nil {
				t.Errorf("%s: the context carries %v; want the default's, unmarked", name, m)
			}
		}
	})
	t.Run("last_wins", func(t *testing.T) {
		fn := ListingContextOf([]any{"other", &ListingContext{Fn: marking0105("first")}, &ListingContext{Fn: marking0105("second")}})
		ctx, cancel := fn(context.Background())
		defer cancel()
		if got := ctx.Value(mark0105{}); got != "second" {
			t.Errorf("the reader's function marks %v; want the last given, second", got)
		}
		if _, ok := ctx.Deadline(); ok {
			t.Error("the given function's context has a deadline; want the function's own, none")
		}
	})
}
