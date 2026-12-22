//go:build unix && !linux && !darwin

package ownerperm

import (
	"io/fs"
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

// fallbackProbed is false on a Unix system other than Linux and macOS: no
// fallback is probed there (0103-MADR U16f).
const fallbackProbed = false

// TestEnsureDir_ModeClassesOtherUnix (U16f): on a Unix system other than
// Linux and macOS, 0o755 and 0o500 become 0o700 through O_RDONLY and
// fchmod, and a directory the owner cannot read, 0o300 included, is refused
// with EACCES and keeps its mode: nothing is changed by path (0103-MADR D8).
//
// No host of such a system exists to run it (U16f); `GOOS=freebsd go vet`
// compiles it and the package, and the test is the pin for a maintainer who
// has one.
func TestEnsureDir_ModeClassesOtherUnix(t *testing.T) {
	if os.Getuid() == 0 {
		t.Skip("run as root, which opens every mode for reading, so the refusal is not reached")
	}
	for _, m := range []fs.FileMode{0o755, 0o500} {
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
	for _, m := range []fs.FileMode{0o300, 0o100, 0o000} {
		dir := filepath.Join(t.TempDir(), "tokens")
		dirAt(t, dir, m)
		err := EnsureDir(dir)
		requireDirectPathErr(t, err, dir, syscall.EACCES)
		if !os.IsPermission(err) {
			t.Errorf("%v: os.IsPermission(%v) = false", m, err)
		}
		if got := mode(t, dir); got != m {
			t.Errorf("a refused %v directory became %v", m, got)
		}
	}
}
