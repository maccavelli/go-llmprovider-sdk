//go:build race

package responses

// allocBound0097 is TestItemKey_NoAllocPerDelta_0097's bound with the race
// detector, which allocates about once a delta of its own: between the
// build's 975 to 1,017 and a key made on every delta, 1,963 to 1,992
// (0097-MADR Amendment 2).
const allocBound0097 = 1500
