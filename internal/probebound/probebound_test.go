package probebound

import "testing"

// 0102-PLAN Phase 1 (0102-MADR DE56): the hook's own test.

// TestProbeBound_Lengthen_0102: both bounds are the production 300 ms until
// Lengthen, 30 s after it, and the production value again once its restore
// runs.
func TestProbeBound_Lengthen_0102(t *testing.T) {
	if Discover() != Production || Identify() != Production {
		t.Fatalf("before Lengthen: Discover %v, Identify %v; want %v each", Discover(), Identify(), Production)
	}
	restore := Lengthen()
	if Discover() != Lengthened || Identify() != Lengthened {
		t.Errorf("after Lengthen: Discover %v, Identify %v; want %v each", Discover(), Identify(), Lengthened)
	}
	restore()
	if Discover() != Production || Identify() != Production {
		t.Errorf("after the restore: Discover %v, Identify %v; want %v each", Discover(), Identify(), Production)
	}
}
