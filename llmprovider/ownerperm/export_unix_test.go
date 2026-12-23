//go:build unix

package ownerperm

import "io/fs"

// SetChmodForTest replaces EnsureDir's change of a directory's mode for one
// test of the external test package, which reaches EnsureDir through
// llmprovider/auth's token store (0103-MADR T26), and returns what restores
// it. It is compiled only into this package's tests: no caller sees it.
func SetChmodForTest(f func(dir string, mode fs.FileMode) error) (restore func()) {
	orig := chmod
	chmod = f
	return func() { chmod = orig }
}
