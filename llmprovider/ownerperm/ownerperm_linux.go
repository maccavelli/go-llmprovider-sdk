//go:build linux

package ownerperm

import (
	"io/fs"
	"strconv"
	"syscall"
)

// oPath is Linux's O_PATH: 0x200000 on every Linux port Go supports
// (0103-MADR D8).
const oPath = 0x200000

// chmodFallback, on Linux, opens dir with O_PATH, which needs no permission
// on dir itself, and changes it through /proc/self/fd/<n>, because an O_PATH
// descriptor refuses fchmod with EBADF (0103-MADR D8, U16b); for Repair,
// after checking that the handle is the directory want describes (U8g).
func chmodFallback(dir string, want fs.FileInfo, mode uint32) error {
	fd, err := syscall.Open(dir, oPath|openFlags, 0)
	if err != nil {
		return err
	}
	if err := sameDir(fd, want); err != nil {
		return closeAfter(fd, err)
	}
	return closeAfter(fd, syscall.Chmod("/proc/self/fd/"+strconv.Itoa(fd), mode))
}

// chmodFileFallback, on Linux, opens a file the owner cannot read with
// O_PATH, which needs no permission on the file itself and opens a symbolic
// link itself, checks that the handle is the regular file fi describes,
// and changes it through /proc/self/fd/<n> (0103-MADR D9, U8d).
func chmodFileFallback(path string, fi fs.FileInfo, mode uint32) error {
	fd, err := syscall.Open(path, oPath|syscall.O_NOFOLLOW|syscall.O_CLOEXEC, 0)
	if err != nil {
		return err
	}
	if err := sameFile(fd, fi); err != nil {
		return closeAfter(fd, err)
	}
	return closeAfter(fd, syscall.Chmod("/proc/self/fd/"+strconv.Itoa(fd), mode))
}
