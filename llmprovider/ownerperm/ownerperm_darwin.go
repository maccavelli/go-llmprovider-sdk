//go:build darwin

package ownerperm

import (
	"io/fs"
	"syscall"
)

// oSearch is macOS's O_SEARCH, O_EXEC|O_DIRECTORY (sys/fcntl.h;
// 0103-MADR D8).
const oSearch = 0x40100000

// chmodFallback, on macOS, opens dir with O_SEARCH, which needs the owner's
// search bit rather than its read bit, and changes it with fchmod; a
// directory the owner can neither read nor search, such as 0o000, is
// refused with the open's EACCES (0103-MADR D8, U16c, U16d); for Repair,
// after checking that the handle is the directory want describes (U8g).
func chmodFallback(dir string, want fs.FileInfo, mode uint32) error {
	fd, err := syscall.Open(dir, oSearch|openFlags, 0)
	if err != nil {
		return err
	}
	if err := sameDir(fd, want); err != nil {
		return closeAfter(fd, err)
	}
	return closeAfter(fd, syscall.Fchmod(fd, mode))
}

// chmodFileFallback, on macOS, refuses: no handle to a file the owner
// cannot read can change its mode, and it is never changed by path
// (0103-MADR D9, U8e).
func chmodFileFallback(string, fs.FileInfo, uint32) error {
	return syscall.EACCES
}
