// Package ownerperm keeps a directory, and the files written in it, private
// to the user running the process, on Unix and Windows (0103-MADR).
//
// [EnsureDir] creates and secures a directory; [SecureFile] secures a file
// the caller created and holds, before the first byte is written to it;
// [Inspect] reads a path's owner and private form without writing;
// [Repair] writes a chosen form to a path on every call, for a doctor's
// fix; [CurrentUser] names the user. On Unix the private forms are modes 0o700
// and 0o600, and an existing directory must be the user's own and not a
// symbolic link. On Windows the user becomes the owner, and the DACL is
// protected with one entry, full access for the user, inherited by what a
// directory holds; [WithSystem] adds the same entry for NT AUTHORITY\SYSTEM.
// Every call on one path must pass the same options, or each call rewrites
// what the other wrote.
//
// The functions read before they write: a path already in the private form
// is not written, a link is refused rather than followed, and an owner
// other than the user, or on Windows BUILTIN\Administrators (the owner of
// what an elevated run creates), is refused with a [*ForeignOwnerError]. On
// Windows the checks and the write use handles to the path itself, opened
// without following a reparse point, and the write goes through a handle
// whose file identity is checked against the first. The caller chooses the
// path: a function secures whatever directory or file it is given, so a
// caller must not pass a volume root or a profile directory.
//
// Errors are *fs.PathError values naming the function and the path, with
// the operating system's error, [ErrLink], [ErrWrongKind] or a
// [*ForeignOwnerError] inside, for errors.Is and errors.As. A Windows
// account name comes from LookupAccountSid, which may wait for a domain
// controller; the name is best-effort and empty when the SID does not
// resolve. The package enables no privilege; a caller whose token already
// has one enabled, such as SeTakeOwnershipPrivilege, can write what its
// rights alone would not.
//
// Two races are accepted, not closed (0103-MADR D6). On Windows, before an
// Administrators-owned directory is taken over, each component of its path
// is checked not to be a link; a component replaced with a junction after
// its check and before the leaf's open is not seen. And [SecureFile] walks
// no path, so a file opened without exclusive create, such as a lock file,
// in a directory checked only earlier, is secured wherever that directory
// now leads: a directory replaced with a junction after its check could
// lead it to an Administrators-owned file elsewhere (one with a second hard
// link is refused). Each needs a process already running as the user.
//
// # Renaming over a path while a call runs
//
// Each function holds a handle to its path for the length of the call. On
// Windows, while any handle to a file is open, a classic rename over that
// file (os.Rename, MoveFileEx, cmd's move) fails with ERROR_ACCESS_DENIED:
// an *os.LinkError matching fs.ErrPermission. A rename with POSIX semantics
// (FILE_RENAME_FLAG_POSIX_SEMANTICS) and ReplaceFileW are not refused, and
// no open is. A caller that replaces a file with os.Rename while another
// goroutine or process may be securing it retries only that error, at most
// 5 attempts, pausing 10, 20, 40 and 80 ms between them (150 ms in all),
// then returns the last error:
//
//	var err error
//	for attempt, pause := 1, 10*time.Millisecond; ; attempt, pause = attempt+1, 2*pause {
//		err = os.Rename(tmp, name)
//		if err == nil || !errors.Is(err, fs.ErrPermission) || attempt == 5 {
//			break
//		}
//		time.Sleep(pause)
//	}
//
// On Unix a rename is never refused by these calls (0103-MADR A4, W7e).
//
// The package uses only the standard library. The Windows calls are
// declared in syscall_windows.go and generated into zsyscall_windows.go by
// mkwinsyscall with -systemdll=false, so the output uses syscall alone and
// advapi32.dll, a DLL Go itself uses, loads from System32 only. The
// generator runs at development time and is not a module requirement.
package ownerperm

//go:generate go run golang.org/x/sys/windows/mkwinsyscall@v0.47.0 -systemdll=false -output zsyscall_windows.go syscall_windows.go
