//go:build linux

package ownerperm

import (
	"strconv"
	"syscall"
)

// oPath is Linux's O_PATH: 0x200000 on every Linux port Go supports
// (0103-MADR D8).
const oPath = 0x200000

// chmodFallback, on Linux, opens dir with O_PATH, which needs no permission
// on dir itself, and changes it through /proc/self/fd/<n>, because an O_PATH
// descriptor refuses fchmod with EBADF (0103-MADR D8, U16b).
func chmodFallback(dir string, mode uint32) error {
	fd, err := syscall.Open(dir, oPath|openFlags, 0)
	if err != nil {
		return err
	}
	return closeAfter(fd, syscall.Chmod("/proc/self/fd/"+strconv.Itoa(fd), mode))
}
