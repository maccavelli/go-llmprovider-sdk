package signin

import (
	"context"

	"github.com/maccavelli/go-llmprovider-sdk/llmprovider"
)

// verifyContextFunc makes the context VerifyKilo's check runs under, from
// parent (0107-MADR D1).
type verifyContextFunc = func(parent context.Context) (context.Context, context.CancelFunc)

// verifyContext is WithVerifyContext's option value, held by pointer so that
// an option value compares by address and never by its function (0107-MADR
// D1).
type verifyContext struct {
	fn verifyContextFunc
}

// WithVerifyContext sets the function that makes the context VerifyKilo's
// check runs under, from parent, which is the caller's ctx (0107-MADR D1).
// Without it, or with a nil fn, the bound is
// context.WithTimeout(parent, 10*time.Second), as before. It is a shared
// option, as catalog.WithListingContext is: a provider's New, a catalog
// function and auth.KiloProfile called directly ignore it (R17, R18). The last
// WithVerifyContext given wins; llmprovider.For(llmprovider.ProviderKilo, ...)
// scopes one to Kilo, and one scoped to another provider is skipped.
//
// The returned context must derive from parent, so that the caller's
// cancellation still ends the check. VerifyKilo calls the returned CancelFunc
// before it returns; a nil CancelFunc is skipped. A nil context fails the
// check with an error matching llmprovider.ErrInvalidRequest that names
// signin.WithVerifyContext, before any request; a CancelFunc returned with it
// is called.
//
// fn is called once per VerifyKilo call whose options pass the check for a
// mistaken option set, whether or not a request follows: a credential with an
// organization sends none. It is not called when the options are refused.
//
// The end of fn's context, whatever its Err, is "the profile cannot say":
// VerifyKilo returns nil, unless the caller's ctx has ended by the time the
// read returns, in which case it returns that error, wrapped.
//
// This option does not lift the 30 s bound each auth request carries: that is
// auth.WithRequestContext's. A caller who wants no real-clock bound in the
// check passes both, each returning context.WithCancel of its parent; one
// alone leaves the other bound in place. A deadline-free context against a
// profile that never answers holds the check until the caller cancels.
//
// fn may be called concurrently, from concurrent VerifyKilo calls: it must be
// safe for concurrent use and return promptly (R51).
//
// Only VerifyKilo reads it. Like the package, it is experimental: outside the
// v1 promise (R4).
func WithVerifyContext(fn func(parent context.Context) (context.Context, context.CancelFunc)) llmprovider.Option {
	return llmprovider.SharedOption("signin.WithVerifyContext", &verifyContext{fn: fn})
}

// defaultVerifyContext is the check's bound without the option: parent with a
// timeout of verifyLimit, read at call time, 10 s unless a test shortened it.
func defaultVerifyContext(parent context.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(parent, verifyLimit)
}

// verifyContextOf is the function the last *verifyContext among values gives,
// or defaultVerifyContext when values give none or the last gives a nil
// function (0107-MADR VB2, VB15).
func verifyContextOf(values []any) verifyContextFunc {
	var fn verifyContextFunc
	for _, v := range values {
		if vc, ok := v.(*verifyContext); ok && vc != nil {
			fn = vc.fn
		}
	}
	if fn == nil {
		return defaultVerifyContext
	}
	return fn
}
