package transport

import (
	"context"
	"time"
)

// listingTimeout bounds one model listing when the caller gives no function
// of its own (MADR 0009 §2; 0013-MADR A5; 0105-MADR D2).
const listingTimeout = 10 * time.Second

// ListingContextFunc makes the context one model-listing bound runs under,
// from parent (0105-MADR D1).
type ListingContextFunc func(parent context.Context) (context.Context, context.CancelFunc)

// ListingContext is catalog.WithListingContext's option value, held by
// pointer so that an option value compares by address and never by its
// function (0105-MADR D2). The catalog and the openai provider read it.
type ListingContext struct {
	// Fn makes each bound; nil is the default.
	Fn ListingContextFunc
}

// DefaultListingContext is the listing bound without the option: parent with
// a 10 s timeout, as every listing applied before 0105-MADR.
func DefaultListingContext(parent context.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(parent, listingTimeout)
}

// ListingContextOf is the function the last *ListingContext among values
// gives, or DefaultListingContext when values give none or the last gives a
// nil function (0105-MADR D1: the last given wins; a nil function is the
// default).
func ListingContextOf(values []any) ListingContextFunc {
	var fn ListingContextFunc
	for _, v := range values {
		if lc, ok := v.(*ListingContext); ok && lc != nil {
			fn = lc.Fn
		}
	}
	if fn == nil {
		return DefaultListingContext
	}
	return fn
}
