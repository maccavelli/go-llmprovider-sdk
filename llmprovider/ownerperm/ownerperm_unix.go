//go:build unix

package ownerperm

import (
	"errors"
	"io/fs"
	"os"
	"syscall"
)

// The private forms on Unix (0103-MADR U2, U12).
const (
	dirMode  fs.FileMode = 0o700
	fileMode fs.FileMode = 0o600
)

// kept are the mode bits a chmod keeps (0103-MADR T29).
const kept = fs.ModeSetgid | fs.ModeSticky

// openFlags are the flags every open of the leaf carries: the leaf itself,
// never a link's target, and only a directory (0103-MADR D8).
const openFlags = syscall.O_NOFOLLOW | syscall.O_DIRECTORY | syscall.O_CLOEXEC

// ownerOf reads the uid that owns a file; a seam for tests.
var ownerOf = statOwner

// chmod changes a directory's mode through a handle to it (0103-MADR D8); a
// seam that counts calls in tests (U5).
var chmod = chmodNoFollow

// beforeChmod, when set, runs between the Lstat and the chmod; a seam for
// tests (0103-MADR U16e).
var beforeChmod func(dir string)

// statOwner is the owner in fi's stat data; false when it has none.
func statOwner(fi fs.FileInfo) (uid int, ok bool) {
	if st, isStat := fi.Sys().(*syscall.Stat_t); isStat {
		return int(st.Uid), true
	}
	return 0, false
}

// kindErr is ErrLink for a symbolic link and ErrWrongKind for anything not
// a directory, else nil.
func kindErr(fi fs.FileInfo) error {
	switch {
	case fi.Mode()&fs.ModeSymlink != 0:
		return ErrLink
	case !fi.IsDir():
		return ErrWrongKind
	}
	return nil
}

func makeDirPrivate(dir string, _ options) error {
	fi, err := os.Lstat(dir)
	switch {
	case err == nil:
	case errors.Is(err, fs.ErrNotExist):
		if err := mkdirAll(dir, dirMode); err != nil {
			return err
		}
		if fi, err = os.Lstat(dir); err != nil {
			return pathErr(opEnsureDir, dir, osErr(err))
		}
	default:
		return pathErr(opEnsureDir, dir, osErr(err))
	}
	if err := kindErr(fi); err != nil {
		return pathErr(opEnsureDir, dir, err)
	}
	if uid, ok := ownerOf(fi); !ok || uid != os.Getuid() {
		if !ok {
			uid = -1
		}
		return pathErr(opEnsureDir, dir, &ForeignOwnerError{Owner: User{UID: uid}})
	}
	if fi.Mode().Perm() == dirMode {
		return nil
	}
	if beforeChmod != nil {
		beforeChmod(dir)
	}
	if err := chmod(dir, dirMode|fi.Mode()&kept); err != nil {
		return pathErr(opEnsureDir, dir, osErr(err))
	}
	return nil
}

// chmodNoFollow sets dir's mode through a handle to dir itself, opened
// without following a link: O_RDONLY and fchmod, or, when the owner cannot
// read dir (EACCES), the operating system's fallback, chmodFallback
// (0103-MADR D8, U16a to U16d). ENOTDIR at an open, a link or a file in
// dir's place since the Lstat, is ErrLink (U16e). It never changes a mode
// by path.
func chmodNoFollow(dir string, mode fs.FileMode) error {
	fd, err := syscall.Open(dir, syscall.O_RDONLY|openFlags, 0)
	switch {
	case errors.Is(err, syscall.EACCES):
		return linkErr(chmodFallback(dir, sysMode(mode)))
	case err != nil:
		return linkErr(err)
	}
	return closeAfter(fd, syscall.Fchmod(fd, sysMode(mode)))
}

// closeAfter closes fd and returns err, or the close's error when err is
// nil.
func closeAfter(fd int, err error) error {
	if cerr := syscall.Close(fd); cerr != nil && err == nil {
		return cerr
	}
	return err
}

// linkErr is ErrLink for ENOTDIR, which an open with O_NOFOLLOW and
// O_DIRECTORY returns for a symbolic link (0103-MADR D8's probe), else err.
func linkErr(err error) error {
	if errors.Is(err, syscall.ENOTDIR) {
		return ErrLink
	}
	return err
}

// sysMode is m as the bits chmod takes: the permissions, setgid and sticky.
func sysMode(m fs.FileMode) uint32 {
	s := uint32(m.Perm())
	if m&fs.ModeSetgid != 0 {
		s |= syscall.S_ISGID
	}
	if m&fs.ModeSticky != 0 {
		s |= syscall.S_ISVTX
	}
	return s
}

func makeFilePrivate(f *os.File, _ options) error {
	if err := f.Chmod(fileMode); err != nil {
		return pathErr(opSecureFile, f.Name(), osErr(err))
	}
	return nil
}

func readCurrentUser() (User, error) {
	return User{UID: os.Getuid()}, nil
}
