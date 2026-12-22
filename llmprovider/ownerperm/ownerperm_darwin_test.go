//go:build darwin

package ownerperm

import (
	"io/fs"
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

// fallbackProbed is true on macOS: O_SEARCH is the fallback (0103-MADR
// U16c).
const fallbackProbed = true

// TestEnsureDir_ModeClassesDarwin (U16a, U16c, U16d): 0o755 becomes 0o700
// through O_RDONLY and fchmod; 0o300 and 0o100, which the owner cannot
// read, through O_SEARCH and fchmod; 0o000, which the owner can neither
// read nor search, is refused with EACCES and keeps its mode (0103-MADR D8).
func TestEnsureDir_ModeClassesDarwin(t *testing.T) {
	if os.Getuid() == 0 {
		t.Skip("run as root, which opens every mode for reading, so neither the fallback nor the refusal is reached")
	}
	for _, m := range []fs.FileMode{0o755, 0o300, 0o100} {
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
	dir := filepath.Join(t.TempDir(), "tokens")
	dirAt(t, dir, 0o000)
	err := EnsureDir(dir)
	requireDirectPathErr(t, err, dir, syscall.EACCES)
	if !os.IsPermission(err) {
		t.Errorf("os.IsPermission(%v) = false", err)
	}
	if got := mode(t, dir); got != 0o000 {
		t.Errorf("a refused 0o000 directory became %v", got)
	}
}
