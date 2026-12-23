package ownerperm

import (
	"errors"
	"io/fs"
	"os"
	"strconv"
)

// The function names a *fs.PathError carries as its Op (0103-MADR X1).
const (
	opEnsureDir  = "EnsureDir"
	opSecureFile = "SecureFile"
	opInspect    = "Inspect"
	opRepair     = "Repair"
)

// Form is a private form: the one [Inspect] reports a path holds, or the
// one [Repair] writes. A Form is a value, safe for concurrent use.
type Form int

// The forms. FormNone is the zero value: in [Info] it means the path holds
// neither private form; in [Repair] it means "change the owner only".
const (
	// FormNone is no private form, or, for Repair, the owner only.
	FormNone Form = iota
	// FormDir is a directory's private form: on Unix mode 0o700; on
	// Windows the user as owner and a protected DACL whose entries are
	// inherited by what the directory holds.
	FormDir
	// FormFile is a file's private form: on Unix mode 0o600; on Windows the
	// user as owner and a protected DACL whose entries are not inherited.
	FormFile
)

// valid reports whether f is one of the three forms (0103-MADR X2).
func (f Form) valid() bool {
	return f == FormNone || f == FormDir || f == FormFile
}

// Info is what [Inspect] reads of one path, without following it. Owner
// fields: on Windows OwnerSID is the owner's security identifier, empty
// when the descriptor cannot be read, and OwnerName its DOMAIN\account,
// empty when it does not resolve; UID is -1 and Mode is zero. On Unix UID
// is the owner's uid, -1 when it cannot be read, Mode the Lstat mode, and
// OwnerSID and OwnerName are empty. IsDir and Link describe the path itself:
// Link is a symbolic link, or on Windows a junction or other reparse point.
// Unreadable is true, on Windows only, when the descriptor cannot be read;
// IsDir and Link are then read from the attributes and Private is
// FormNone. Private is the form the path holds for the options of the
// call, FormNone when it holds neither or is a link. An Info is a value,
// safe for concurrent use while no goroutine changes it.
type Info struct {
	OwnerSID   string
	OwnerName  string
	UID        int
	Mode       fs.FileMode
	IsDir      bool
	Link       bool
	Unreadable bool
	Private    Form
}

// ErrLink is the error inside a *fs.PathError when a path, or a component of
// it where the call checks one, is a symbolic link, a junction or another
// reparse point, or when a file the call would take over from Administrators
// has more than one hard link (0103-MADR W4a, W4c, W4f, U4). Match it with
// errors.Is.
var ErrLink = errors.New("ownerperm: a link, junction or reparse point")

// ErrWrongKind is the error inside a *fs.PathError when a path is not of the
// kind the call is for: a file where a directory is wanted, a directory
// where a file is, or, for [SecureFile], a name that no longer names the
// file the caller holds (0103-MADR W4b, W12c, U4). Match it with errors.Is.
var ErrWrongKind = errors.New("ownerperm: not the kind of file the call is for")

// User is the user the process runs as. On Windows SID is the token user's
// security identifier and Name its account, DOMAIN\user, or empty when the
// SID does not resolve; UID is -1. On Unix UID is the real user id and SID
// and Name are empty. A User is a value, safe for concurrent use while no
// goroutine changes it.
type User struct {
	SID  string
	Name string
	UID  int
}

// String is Name, else SID, else the uid.
func (u User) String() string {
	switch {
	case u.Name != "":
		return u.Name
	case u.SID != "":
		return u.SID
	default:
		return "uid " + strconv.Itoa(u.UID)
	}
}

// ForeignOwnerError is the error inside a *fs.PathError when a path's owner
// is neither the current user nor, on Windows, BUILTIN\Administrators, or
// when no owner can be read. Owner is the owner read: on Unix its UID, -1
// when unreadable; on Windows its SID and Name, SID empty when unreadable.
// Nothing is written to a path so refused (0103-MADR W3c, W12d, U3). Find it
// with errors.As. A ForeignOwnerError is a value, safe for concurrent use
// while no goroutine changes it.
type ForeignOwnerError struct {
	Owner User
}

func (e *ForeignOwnerError) Error() string {
	if e.Owner.SID == "" && e.Owner.UID < 0 {
		return "ownerperm: the owner cannot be read"
	}
	return "ownerperm: owned by " + e.Owner.String() + ", not the current user"
}

// Option changes what a call writes and compares. Every call on one path
// must pass the same options, or each call rewrites what the other wrote
// (0103-MADR D4). An Option is a value, safe for concurrent use: applying
// one changes only the call's own settings.
type Option func(*options)

// options is what the Options set.
type options struct {
	system bool
}

// WithSystem adds, on Windows, a full-access entry for NT AUTHORITY\SYSTEM
// (S-1-5-18) beside the current user's: inherited by what a directory holds,
// not inherited on a file. The private form then holds both entries, and a
// path holding only the user's is rewritten. On Unix it changes nothing
// (0103-MADR D4, W19, W20, U15).
func WithSystem() Option {
	return func(o *options) { o.system = true }
}

// collect applies opts in order.
func collect(opts []Option) options {
	var o options
	for _, opt := range opts {
		if opt != nil {
			opt(&o)
		}
	}
	return o
}

// EnsureDir creates dir, and any parent it needs, then makes dir private to
// the current user, strictly.
//
// The leaf is examined first, without following it: a link of any kind,
// dangling or not, is ErrLink; a file is ErrWrongKind; an absent leaf is
// created with os.MkdirAll, whose own *fs.PathError for a parent it cannot
// create is returned as it is. An existing directory owned by another
// account is refused with a *ForeignOwnerError. On Unix the private form is
// mode 0o700, setgid and sticky kept; a directory already in it is not
// changed, and any other is changed through a handle to dir itself, opened
// without following a link, never by path. On Linux and macOS a link put in
// dir's place after it was examined is ErrLink; on another Unix it is not
// followed either, but the error may be the operating system's own (EMLINK,
// EFTYPE, ELOOP), not ErrLink, which only Linux and macOS were probed for. A
// directory the owner cannot read is opened for search instead on macOS and
// with O_PATH on Linux; one that cannot be opened at all, on macOS an owner
// with neither read nor search such as mode 0o000, is refused with EACCES.
// On a Unix other than Linux and macOS, where no such fallback is probed, a
// directory the owner cannot read, 0o300 included, is refused with EACCES
// and nothing is changed by path. On Windows the private form is the
// user as owner and a protected DACL whose one entry, full access for the
// user ([WithSystem] adds SYSTEM's), is inherited by what dir holds; a
// directory already in it is not written. A directory owned by
// BUILTIN\Administrators, as one an elevated run made, is taken over only
// when no component of its absolute path is a link (ErrLink names the
// linked component), even when this call created it: so an elevated run
// whose new directories are owned by Administrators cannot make one below a
// junction. Parents it creates are left as os.MkdirAll leaves them.
// EnsureDir does not walk what dir holds: a child the write cannot reach is
// not reported (0103-MADR W6).
//
// Every other error is a *fs.PathError with Op "EnsureDir", dir as Path, and
// the operating system's error as Err, so errors.Is matches fs.ErrPermission
// for an access denied, and os.IsPermission holds; a failure creating dir
// itself is EnsureDir's too. An empty dir is fs.ErrInvalid. It is safe for
// concurrent use.
func EnsureDir(dir string, opts ...Option) error {
	if dir == "" {
		return pathErr(opEnsureDir, dir, fs.ErrInvalid)
	}
	return makeDirPrivate(dir, collect(opts))
}

// SecureFile makes f, a file the caller created and holds open, private to
// the current user, before the caller writes anything secret to it. On Unix
// it sets mode 0o600 through f. On Windows it opens f's name again without
// following a link, checks that the name still names the file f holds
// (ErrLink for a link, ErrWrongKind for another file or a directory), and
// writes the user as owner and a protected DACL whose one entry, full access
// for the user ([WithSystem] adds SYSTEM's), is not inherited; a file
// already in that form is not written. An owner other than the user or
// BUILTIN\Administrators is refused with a *ForeignOwnerError; an
// Administrators-owned file with more than one hard link is refused with
// ErrLink. SecureFile walks no path: the caller chose and opened f.
//
// Every error is a *fs.PathError with Op "SecureFile" and f's name as Path;
// a nil f is fs.ErrInvalid. It is safe for concurrent use on different
// files.
func SecureFile(f *os.File, opts ...Option) error {
	if f == nil {
		return pathErr(opSecureFile, "", fs.ErrInvalid)
	}
	return makeFilePrivate(f, collect(opts))
}

// CurrentUser returns the user the process runs as: on Windows the process
// token's user, its SID and, when it resolves, its account name (a lookup
// that may wait for a domain controller); on Unix the real uid only. The
// error, which wraps the operating system's, is returned only when the
// process token cannot be read. It is safe for concurrent use.
func CurrentUser() (User, error) {
	return readCurrentUser()
}

// Inspect reads path's owner, kind and private form without following it
// and without writing anything. A symbolic link, or on Windows a junction
// or other reparse point, is described itself, never its target. Private
// is FormDir for a directory in the directory form, FormFile for a regular
// file in the file form, else FormNone, judged with opts as [EnsureDir] and
// [SecureFile] judge it: on Windows a path holding SYSTEM's entry is in a
// form only with [WithSystem]. On Windows, when the descriptor cannot be
// read (access denied), Inspect returns an Info with Unreadable set and no
// error. On Windows Inspect holds a handle to path for the length of the
// call (see the package comment on renaming).
//
// Every error is a *fs.PathError with Op "Inspect" and path as Path: an
// absent path matches fs.ErrNotExist; an empty path is fs.ErrInvalid. It
// is safe for concurrent use.
func Inspect(path string, opts ...Option) (Info, error) {
	if path == "" {
		return Info{UID: -1}, pathErr(opInspect, path, fs.ErrInvalid)
	}
	return inspectPath(path, collect(opts))
}

// Repair writes form to path, the caller's explicit repair: unlike
// [EnsureDir] and [SecureFile] it writes on every call, even when path
// already holds the form, so that on Windows what a directory holds
// inherits its entries again. FormDir is for a directory and FormFile for
// a regular file; FormNone is for either and changes the owner only.
// Repair never follows a link, never changes a uid (no chown), and refuses
// a link with ErrLink, a kind the form is not for with ErrWrongKind, and an
// owner other than the user or, on Windows, BUILTIN\Administrators with a
// *ForeignOwnerError; nothing is written to a path so refused.
//
// To repair a directory and the entries below it, call Repair on the
// directory with FormDir first, then on each entry below it with FormNone or
// FormFile. The directory's write gives every entry below it the
// directory's inherited entries again, before each entry's own owner is
// written. The reverse order can lock the user out: on Windows, writing the
// owner of an entry that inherits an OWNER RIGHTS entry turns that entry
// inherit-only, and the directory's later write no longer reaches it
// (0103-MADR W8h, W8j).
//
// On Unix FormDir sets mode 0o700 and FormFile 0o600, through a handle to
// path itself, opened without following a link, never by path. A directory
// the owner cannot read is changed as [EnsureDir] changes it (macOS refuses
// one with neither read nor search, mode 0o000, with EACCES). A file the
// owner cannot read, such as mode 0o200 or 0o000, is changed on Linux
// through an O_PATH handle, and refused with EACCES on macOS and other Unix
// systems, its mode unchanged. FormNone changes nothing on Unix, after the
// same checks. On Windows FormDir and FormFile write the user as owner and
// the protected DACL of the form, and FormNone writes the owner alone, which
// may leave an inherited OWNER RIGHTS entry inherit-only (hence the order
// above). Taking a path over from BUILTIN\Administrators needs, as in
// EnsureDir, no link among the components of its absolute path, and, for a
// file, one hard link (ErrLink otherwise). Repair enables no privilege: a
// write the token's rights do not allow is an access-denied error.
//
// Every error is a *fs.PathError with Op "Repair" and path as Path, the
// operating system's error, ErrLink, ErrWrongKind or a *ForeignOwnerError
// inside; an empty path, or a form other than FormNone, FormDir and
// FormFile, is fs.ErrInvalid, before any call. It is safe for concurrent
// use.
func Repair(path string, form Form, opts ...Option) error {
	if path == "" || !form.valid() {
		return pathErr(opRepair, path, fs.ErrInvalid)
	}
	return repairPath(path, form, collect(opts))
}

// mkdirAll is os.MkdirAll(dir, perm) for EnsureDir: a failure creating dir
// itself is EnsureDir's *fs.PathError (0103-MADR X1b); a failure creating
// a parent passes through as os.MkdirAll's (X1).
func mkdirAll(dir string, perm fs.FileMode) error {
	err := os.MkdirAll(dir, perm)
	var pe *fs.PathError
	if errors.As(err, &pe) && pe.Path == dir {
		return pathErr(opEnsureDir, dir, pe.Err)
	}
	return err
}

// pathErr is X1's error: the function as Op, the path, and err as Err.
func pathErr(op, path string, err error) error {
	return &fs.PathError{Op: op, Path: path, Err: err}
}

// osErr is err's own operating-system error when err is a *fs.PathError or
// *os.SyscallError from the standard library, else err.
func osErr(err error) error {
	var pe *fs.PathError
	if errors.As(err, &pe) {
		return pe.Err
	}
	var se *os.SyscallError
	if errors.As(err, &se) {
		return se.Err
	}
	return err
}
