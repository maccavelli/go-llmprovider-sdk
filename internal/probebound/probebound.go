// Package probebound holds the bounds of the loopback probes this module
// sends without a question: each ask of chatcompat.Discover, and each
// identification the wizard sends a found server (0102-MADR DE19, DE48,
// DE56). Production code only reads them; a test lengthens both with
// Lengthen, so that a test that expects a server found never has the
// production bound in its path, and no wall-clock deadline decides a test.
package probebound

import (
	"sync/atomic"
	"time"
)

// Production is each bound's value outside a test: 300 ms (chosen,
// unmeasured; 0061-MADR E5, 0102-MADR DE48).
const Production = 300 * time.Millisecond

// Lengthened is the bound Lengthen sets: 30 s (0102-MADR DE19, DE56).
const Lengthened = 30 * time.Second

// lengthened reports that a test has called Lengthen and not yet restored
// the bounds. It is atomic, so a probe still running from an earlier test
// reads it without a race.
var lengthened atomic.Bool

// Discover is the bound of each chatcompat.Discover ask: Production, or
// Lengthened while a test holds Lengthen. It is safe for concurrent use.
func Discover() time.Duration { return bound() }

// Identify is the bound of each identification probe the wizard sends a
// found server: Production, or Lengthened while a test holds Lengthen. It
// is safe for concurrent use.
func Identify() time.Duration { return bound() }

// bound is both bounds' current value.
func bound() time.Duration {
	if lengthened.Load() {
		return Lengthened
	}
	return Production
}

// Lengthen sets both bounds to Lengthened and returns the function that
// restores them to Production, for a test's Cleanup. A test that calls it
// is never parallel (0102-MADR DE24, DE56). It is safe for concurrent use.
func Lengthen() (restore func()) {
	lengthened.Store(true)
	return func() { lengthened.Store(false) }
}
