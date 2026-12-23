//go:build unix

package ownerperm

import (
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

// fullMode is path's permission, setgid and sticky bits.
func fullMode(t *testing.T, path string) fs.FileMode {
	t.Helper()
	fi, err := os.Lstat(path)
	if err != nil {
		t.Fatal(err)
	}
	return fi.Mode() & (fs.ModePerm | kept)
}

// TestEnsureDir_KeepsSpecialBitsUnix (0103-MADR T29): a directory with
// setgid or sticky converges on its permission bits alone, so a 0o700 one
// is not changed, and a chmod of one that is not 0o700 keeps the bit (Linux
// passes a parent's setgid on to a new directory, which NewFileTokenStore
// then meets). A file system that will not keep the bit for this user skips
// that case, with the reason.
func TestEnsureDir_KeepsSpecialBitsUnix(t *testing.T) {
	for _, bit := range []fs.FileMode{fs.ModeSetgid, fs.ModeSticky} {
		t.Run(bit.String(), func(t *testing.T) {
			converged := filepath.Join(t.TempDir(), "converged")
			dirAt(t, converged, 0o700|bit)
			if fullMode(t, converged)&bit == 0 {
				t.Skipf("the file system did not keep %v on a directory of this user's", bit)
			}
			loose := filepath.Join(t.TempDir(), "loose")
			dirAt(t, loose, 0o755|bit)
			n := countChmods(t)
			if err := EnsureDir(converged); err != nil {
				t.Fatal(err)
			}
			if *n != 0 {
				t.Errorf("a 0o700 directory with %v was changed %d time(s), want 0", bit, *n)
			}
			if err := EnsureDir(loose); err != nil {
				t.Fatal(err)
			}
			for _, c := range []struct {
				dir  string
				want fs.FileMode
			}{{converged, 0o700 | bit}, {loose, 0o700 | bit}} {
				if got := fullMode(t, c.dir); got != c.want {
					t.Errorf("%s: mode %v, want %v", filepath.Base(c.dir), got, c.want)
				}
			}
		})
	}
}
