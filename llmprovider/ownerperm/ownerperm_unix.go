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

// chmodDir is Repair's change of a directory's mode: chmod's, with the
// handle checked against the Lstat (0103-MADR D9, U8g); a seam that counts
// calls in tests (U8).
var chmodDir = chmodDirNoFollow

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
	return chmodDirNoFollow(dir, nil, mode)
}

// chmodDirNoFollow is chmodNoFollow that, when want is not nil, first
// checks that the handle, the O_RDONLY one or the fallback's, is the
// directory want describes, by device and inode: ErrWrongKind for another
// directory swapped in since the Lstat (0103-MADR D9, U8g). EnsureDir
// passes nil: U8g decides Repair's change only.
func chmodDirNoFollow(dir string, want fs.FileInfo, mode fs.FileMode) error {
	fd, err := syscall.Open(dir, syscall.O_RDONLY|openFlags, 0)
	switch {
	case errors.Is(err, syscall.EACCES):
		return linkErr(chmodFallback(dir, want, sysMode(mode)))
	case err != nil:
		return linkErr(err)
	}
	if err := sameDir(fd, want); err != nil {
		return closeAfter(fd, err)
	}
	return closeAfter(fd, syscall.Fchmod(fd, sysMode(mode)))
}

// sameDir checks that fd has the device and inode of the directory want
// describes: ErrWrongKind for another (0103-MADR U8g). A nil want checks
// nothing.
func sameDir(fd int, want fs.FileInfo) error {
	if want == nil {
		return nil
	}
	var st syscall.Stat_t
	if err := syscall.Fstat(fd, &st); err != nil {
		return err
	}
	w, ok := want.Sys().(*syscall.Stat_t)
	if !ok || st.Dev != w.Dev || st.Ino != w.Ino {
		return ErrWrongKind
	}
	return nil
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

// fileFlags are the flags of Repair's open of a file: the leaf itself,
// never a link's target, and never blocking on a FIFO swapped in
// (0103-MADR D9, U8c).
const fileFlags = syscall.O_RDONLY | syscall.O_NOFOLLOW | syscall.O_NONBLOCK | syscall.O_CLOEXEC

// chmodFile changes a file's mode through a handle (0103-MADR D9); a seam
// for tests.
var chmodFile = chmodFileNoFollow

// inspectPath reads path's Lstat, never following it (0103-MADR U7).
func inspectPath(path string, _ options) (Info, error) {
	fi, err := os.Lstat(path)
	if err != nil {
		return Info{UID: -1}, pathErr(opInspect, path, osErr(err))
	}
	info := Info{UID: -1, Mode: fi.Mode(), IsDir: fi.IsDir(), Link: fi.Mode()&fs.ModeSymlink != 0}
	uid, ok := ownerOf(fi)
	if ok {
		info.UID = uid
	}
	if ok && uid == os.Getuid() {
		switch {
		case fi.IsDir() && fi.Mode().Perm() == dirMode:
			info.Private = FormDir
		case fi.Mode().IsRegular() && fi.Mode().Perm() == fileMode:
			info.Private = FormFile
		}
	}
	return info, nil
}

// repairPath checks path's kind and owner from its Lstat and, for FormDir
// and FormFile, changes its mode through a handle on every call
// (0103-MADR U8, U8b to U8f, D2).
func repairPath(path string, form Form, _ options) error {
	fi, err := os.Lstat(path)
	if err != nil {
		return pathErr(opRepair, path, osErr(err))
	}
	if err := formKindErr(fi, form); err != nil {
		return pathErr(opRepair, path, err)
	}
	if uid, ok := ownerOf(fi); !ok || uid != os.Getuid() {
		if !ok {
			uid = -1
		}
		return pathErr(opRepair, path, &ForeignOwnerError{Owner: User{UID: uid}})
	}
	if form == FormNone {
		return nil
	}
	if beforeChmod != nil {
		beforeChmod(path)
	}
	if form == FormDir {
		err = chmodDir(path, fi, dirMode|fi.Mode()&kept)
	} else {
		err = chmodFile(path, fi, fileMode)
	}
	if err != nil {
		return pathErr(opRepair, path, osErr(err))
	}
	return nil
}

// formKindErr is ErrLink for a symbolic link, and ErrWrongKind for a path
// not of form's kind: a directory for FormDir, a regular file for FormFile,
// anything for FormNone (0103-MADR U8, W8d).
func formKindErr(fi fs.FileInfo, form Form) error {
	switch {
	case fi.Mode()&fs.ModeSymlink != 0:
		return ErrLink
	case form == FormDir && !fi.IsDir(), form == FormFile && !fi.Mode().IsRegular():
		return ErrWrongKind
	}
	return nil
}

// chmodFileNoFollow sets a file's mode through a handle to the file
// itself, opened without following a link, after checking that the handle
// is the regular file the Lstat saw; when the owner cannot read the file
// (EACCES), the operating system's fallback, chmodFileFallback. ELOOP at
// the open, a link in the file's place since the Lstat, is ErrLink
// (0103-MADR D9, U8c to U8f). It never changes a mode by path.
func chmodFileNoFollow(path string, fi fs.FileInfo, mode fs.FileMode) error {
	fd, err := syscall.Open(path, fileFlags, 0)
	switch {
	case errors.Is(err, syscall.EACCES):
		return chmodFileFallback(path, fi, sysMode(mode))
	case errors.Is(err, syscall.ELOOP):
		return ErrLink
	case err != nil:
		return err
	}
	if err := sameFile(fd, fi); err != nil {
		return closeAfter(fd, err)
	}
	return closeAfter(fd, syscall.Fchmod(fd, sysMode(mode)))
}

// sameFile checks that fd is a regular file with fi's device and inode:
// ErrLink for a symbolic link, ErrWrongKind for anything else not the
// file fi describes (0103-MADR U8f).
func sameFile(fd int, fi fs.FileInfo) error {
	var st syscall.Stat_t
	if err := syscall.Fstat(fd, &st); err != nil {
		return err
	}
	want, ok := fi.Sys().(*syscall.Stat_t)
	switch {
	case st.Mode&syscall.S_IFMT == syscall.S_IFLNK:
		return ErrLink
	case st.Mode&syscall.S_IFMT != syscall.S_IFREG, !ok, st.Dev != want.Dev, st.Ino != want.Ino:
		return ErrWrongKind
	}
	return nil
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
