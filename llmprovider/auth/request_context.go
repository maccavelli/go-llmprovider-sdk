package auth

import (
	"context"
	"fmt"

	"github.com/maccavelli/go-llmprovider-sdk/llmprovider"
)

// requestContextFunc makes the context one request runs under, from parent
// (0107-MADR D1b).
type requestContextFunc = func(parent context.Context) (context.Context, context.CancelFunc)

// requestContext is WithRequestContext's option value, held by pointer so
// that an option value compares by address and never by its function
// (0107-MADR D1b).
type requestContext struct {
	fn requestContextFunc
}

// WithRequestContext sets the function that makes the context KiloProfile's
// request runs under, from parent, the request's own context: the caller's
// ctx for a direct KiloProfile call, the verify context under
// signin.VerifyKilo (0107-MADR D1b). It replaces the 30 s bound each auth
// request carries, context.WithTimeout(parent, 30*time.Second), for that call.
// Without it, or with a nil fn, the request is bound by 30 s, as before. It is
// a shared option, as catalog.WithListingContext is: a provider's New and a
// catalog function ignore it, and so does every reader but KiloProfile (R17,
// R18). The last WithRequestContext given wins;
// llmprovider.For(llmprovider.ProviderKilo, ...) scopes one to Kilo, and one
// scoped to another provider is skipped.
//
// The returned context must derive from parent, so that the caller's
// cancellation, and under signin.VerifyKilo the verify bound, still end the
// request. A deadline-free fn, context.WithCancel(parent), holds the request
// until the profile answers, fn's context ends or the caller cancels; a caller
// that also passes signin.WithVerifyContext, each returning
// context.WithCancel of its parent, has no real-clock bound in the check.
//
// fn is called once per KiloProfile call whose options resolve, before the
// request is made. A nil context fails the call with an error matching
// llmprovider.ErrInvalidRequest that names auth.WithRequestContext, before
// any request; a CancelFunc returned with it is called, and signin.VerifyKilo
// returns that error too: it is the caller's mistake, not a profile that cannot
// say. A context that has already ended fails the call with its error,
// wrapped, and no request is sent. The returned CancelFunc is called once: when the reply's body is
// closed, or when the send fails; a nil one is skipped.
//
// The end of fn's context reaches the caller as that context's error, wrapped
// by "kilo: profile: ", and never as llmprovider.ErrOffline; under
// signin.VerifyKilo it is "the profile cannot say". The caller's cancel is the
// caller's error.
//
// fn may be called concurrently, from concurrent KiloProfile calls: it must be
// safe for concurrent use and return promptly (R51).
//
// Only KiloProfile reads it; every other auth request keeps its own bound.
func WithRequestContext(fn func(parent context.Context) (context.Context, context.CancelFunc)) llmprovider.Option {
	return llmprovider.SharedOption("auth.WithRequestContext", &requestContext{fn: fn})
}

// errNilRequestContext refuses a request whose WithRequestContext function
// returned a nil context (0107-MADR VB31).
var errNilRequestContext = fmt.Errorf("%w: auth.WithRequestContext: the function returned a nil context",
	llmprovider.ErrInvalidRequest)

// requestContextOf is the function the last *requestContext among values
// gives, or nil, the default 30 s bound, when values give none or the last
// gives a nil function (0107-MADR VB28, VB29, VB37).
func requestContextOf(values []any) requestContextFunc {
	var fn requestContextFunc
	for _, v := range values {
		if rc, ok := v.(*requestContext); ok && rc != nil {
			fn = rc.fn
		}
	}
	return fn
}
