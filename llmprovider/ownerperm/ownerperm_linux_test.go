//go:build linux

package ownerperm

import (
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

// fallbackProbed is true on Linux: O_PATH is the fallback (0103-MADR U16b).
const fallbackProbed = true

// TestEnsureDir_ModeClassesLinux (U16a, U16b): every owner mode becomes
// 0o700 through a handle: 0o755 through O_RDONLY and fchmod; 0o300, 0o100
// and 0o000, which the owner cannot read, through O_PATH and
// /proc/self/fd/<n> (0103-MADR D8).
func TestEnsureDir_ModeClassesLinux(t *testing.T) {
	if os.Getuid() == 0 {
		t.Skip("run as root, which opens every mode for reading, so the O_PATH fallback is not reached")
	}
	for _, m := range []fs.FileMode{0o755, 0o300, 0o100, 0o000} {
		dir := filepath.Join(t.TempDir(), "tokens")
		dirAt(t, dir, m)
		if err := EnsureDir(dir); err != nil {
			t.Errorf("%v: EnsureDir: %v", m, err)
			continue
		}
		if got := mode(t, dir); got != 0o700 {
			t.Errorf("%v became %v, want 0700", m, got)
		}
	}
}
