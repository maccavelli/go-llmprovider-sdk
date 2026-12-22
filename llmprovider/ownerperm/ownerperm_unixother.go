//go:build unix && !linux && !darwin

package ownerperm

import "syscall"

// chmodFallback, on a Unix system other than Linux and macOS, where no
// fallback is probed, refuses: a directory the owner cannot read is not
// changed by path (0103-MADR U16f).
func chmodFallback(string, uint32) error {
	return syscall.EACCES
}
