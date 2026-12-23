//go:build unix

package ownerperm_test

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"

	"github.com/maccavelli/go-llmprovider-sdk/llmprovider/auth"
	"github.com/maccavelli/go-llmprovider-sdk/llmprovider/ownerperm"
)

// TestNewFileTokenStore_ChmodRefused (0103-MADR T26): on a volume that
// refuses chmod (EROFS here, from EnsureDir's chmod seam, which only this
// package's tests can reach), a token directory that is not 0o700 is
// refused with the chmod's error as EnsureDir's *fs.PathError inside
// NewFileTokenStore's "FileTokenStore mkdir:" error, its mode unchanged; one
// already 0o700 needs no chmod and is used.
func TestNewFileTokenStore_ChmodRefused(t *testing.T) {
	defer ownerperm.SetChmodForTest(func(string, fs.FileMode) error { return syscall.EROFS })()
	base := t.TempDir()
	loose, private := filepath.Join(base, "loose"), filepath.Join(base, "private")
	for _, dir := range []string{loose, private} {
		if err := os.Mkdir(dir, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Chmod(loose, 0o755); err != nil {
		t.Fatal(err)
	}

	store, err := auth.NewFileTokenStore(loose)
	var pe *fs.PathError
	if store != nil || err == nil || !strings.HasPrefix(err.Error(), "FileTokenStore mkdir: ") ||
		!errors.As(err, &pe) || pe.Op != "EnsureDir" || pe.Path != loose || !errors.Is(err, syscall.EROFS) {
		t.Errorf("NewFileTokenStore on a volume refusing chmod = %v, %v; want the FileTokenStore mkdir: error over "+
			"a *fs.PathError{Op: EnsureDir, Path: %s} matching EROFS", store, err, loose)
	}
	if fi, err := os.Lstat(loose); err != nil || fi.Mode().Perm() != 0o755 {
		t.Errorf("the refused directory = %v, %v; want 0755 unchanged", fi.Mode(), err)
	}

	if _, err := auth.NewFileTokenStore(private); err != nil {
		t.Errorf("NewFileTokenStore on a 0700 directory there = %v, want it used with no chmod", err)
	}
}
