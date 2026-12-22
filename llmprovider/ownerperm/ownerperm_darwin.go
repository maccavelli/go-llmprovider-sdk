//go:build darwin

package ownerperm

import "syscall"

// oSearch is macOS's O_SEARCH, O_EXEC|O_DIRECTORY (sys/fcntl.h;
// 0103-MADR D8).
const oSearch = 0x40100000

// chmodFallback, on macOS, opens dir with O_SEARCH, which needs the owner's
// search bit rather than its read bit, and changes it with fchmod; a
// directory the owner can neither read nor search, such as 0o000, is
// refused with the open's EACCES (0103-MADR D8, U16c, U16d).
func chmodFallback(dir string, mode uint32) error {
	fd, err := syscall.Open(dir, oSearch|openFlags, 0)
	if err != nil {
		return err
	}
	return closeAfter(fd, syscall.Fchmod(fd, mode))
}
