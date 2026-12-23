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

// TestRepair_DirModeClassesDarwin (U8b): Repair(FormDir) changes a
// directory as EnsureDir does on macOS: 0o755, 0o700 and 0o500 through
// O_RDONLY, 0o300 and 0o100 through O_SEARCH, and 0o000 is refused with
// EACCES, unchanged (0103-MADR D8, D9).
func TestRepair_DirModeClassesDarwin(t *testing.T) {
	repairModeClasses(t, FormDir, 0o700, []fs.FileMode{0o755, 0o700, 0o500, 0o300, 0o100}, []fs.FileMode{0o000})
}

// TestRepair_FileModeClassesDarwin (U8c, U8e): Repair(FormFile) sets 0o600
// on a file the owner can read, through an O_RDONLY handle and fchmod, and
// refuses a file the owner cannot read (0o200, 0o100, 0o000) with EACCES,
// its mode unchanged: macOS has no handle that can change it (0103-MADR
// D9).
func TestRepair_FileModeClassesDarwin(t *testing.T) {
	repairModeClasses(t, FormFile, 0o600, []fs.FileMode{0o644, 0o604, 0o600, 0o400}, []fs.FileMode{0o200, 0o100, 0o000})
}
