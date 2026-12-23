//go:build windows

package ownerperm

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"
)

// tokenUserSID reads the process token's user; a seam for tests (0103-MADR
// W17).
var tokenUserSID = processUserSID

// setSecurity writes a descriptor through a handle; a seam that counts
// writes in tests (0103-MADR W5a).
var setSecurity = setSecurityInfo

// beforeWrite, when set, runs between the check and the write, before the
// second open; a seam for tests (0103-MADR W16).
var beforeWrite func(path string)

// beforeMkdir and beforeFirstOpen, when set, run in EnsureDir between the
// leaf's Lstat and os.MkdirAll, and between os.MkdirAll and the first open;
// seams for tests (0103-MADR W4i).
var beforeMkdir, beforeFirstOpen func(dir string)

// target is one call's path and what it may do there.
type target struct {
	op      string
	path    string
	dir     bool
	anyKind bool    // Repair(FormNone): a directory or a file
	walk    bool    // EnsureDir, Repair: walk the path before a takeover (0103-MADR D6)
	held    *fileID // SecureFile: the identity of the file the caller holds
}

// inspectHeld, when set, runs in Inspect while its handle is open; a seam
// for tests (0103-MADR W7d).
var inspectHeld func(path string)

// fileID is a file's identity: its volume and its index there.
type fileID struct {
	volume, high, low uint32
}

func idOf(fi *syscall.ByHandleFileInformation) fileID {
	return fileID{fi.VolumeSerialNumber, fi.FileIndexHigh, fi.FileIndexLow}
}

// entry is one ACE, compared structurally (0103-MADR D3).
type entry struct {
	aceType, flags byte
	mask           uint32
	sid            string
}

// descriptor is what a handle's descriptor holds that the checks compare.
type descriptor struct {
	owner     string
	protected bool
	entries   []entry
}

func makeDirPrivate(dir string, o options) error {
	if _, err := os.Lstat(dir); errors.Is(err, fs.ErrNotExist) {
		if beforeMkdir != nil {
			beforeMkdir(dir)
		}
		if err := mkdirAll(dir, 0o700); err != nil {
			return err
		}
	} else if err != nil {
		return pathErr(opEnsureDir, dir, osErr(err))
	}
	if beforeFirstOpen != nil {
		beforeFirstOpen(dir)
	}
	// os.MkdirAll's nil does not show that this call made the leaf: it
	// returns nil for a directory that exists, reached through any parent
	// link. So the leaf is checked as an existing one (0103-MADR D6, W4i).
	return secure(target{op: opEnsureDir, path: dir, dir: true, walk: true}, o)
}

func makeFilePrivate(f *os.File, o options) error {
	var fi syscall.ByHandleFileInformation
	if err := syscall.GetFileInformationByHandle(syscall.Handle(f.Fd()), &fi); err != nil {
		return pathErr(opSecureFile, f.Name(), err)
	}
	id := idOf(&fi)
	return secure(target{op: opSecureFile, path: f.Name(), held: &id}, o)
}

// secure makes t's path private: the leaf is opened without following it,
// checked, compared, and, when not converged, opened again for the write,
// checked again against the first handle's identity, and written through
// that second handle (0103-MADR D3).
func secure(t target, o options) (err error) {
	user, err := tokenUserSID()
	if err != nil {
		return pathErr(t.op, t.path, err)
	}
	want := wanted(user, o.system, t.dir)
	h1, err := openNoFollow(t.path, readControl|fileReadAttributes)
	if err != nil {
		return pathErr(t.op, t.path, err)
	}
	defer func() { err = t.closed(h1, err) }()
	fi1, err := t.check(h1, nil)
	if err != nil {
		return err
	}
	d1, err := readDescriptor(h1)
	if err != nil {
		return pathErr(t.op, t.path, err)
	}
	if err := t.ownerRule(d1.owner, user, fi1); err != nil {
		return err
	}
	if converged(d1, user, want) {
		return nil
	}
	if beforeWrite != nil {
		beforeWrite(t.path)
	}
	access := uint32(readControl | fileReadAttributes | writeDAC)
	if d1.owner != user {
		access |= writeOwner
	}
	h2, err := openNoFollow(t.path, access)
	if err != nil {
		return pathErr(t.op, t.path, err)
	}
	defer func() { err = t.closed(h2, err) }()
	first := idOf(fi1)
	fi2, err := t.check(h2, &first)
	if err != nil {
		return err
	}
	d2, err := readDescriptor(h2)
	if err != nil {
		return pathErr(t.op, t.path, err)
	}
	if d2.owner != d1.owner {
		if err := t.ownerRule(d2.owner, user, fi2); err != nil {
			return err
		}
	}
	return t.write(h2, user, d2.owner != user, want)
}

// inspectPath reads path's attributes and descriptor through one handle,
// opened without following a reparse point and asking no data access, and
// writes nothing (0103-MADR W7a to W7d). When READ_CONTROL is refused, the
// Info is Unreadable and its kind comes from the parent's listing of path,
// which needs no right on path itself (W7b).
func inspectPath(path string, o options) (info Info, err error) {
	info = Info{UID: -1}
	user, err := tokenUserSID()
	if err != nil {
		return info, pathErr(opInspect, path, err)
	}
	h, err := openNoFollow(path, readControl|fileReadAttributes)
	if errors.Is(err, syscall.ERROR_ACCESS_DENIED) {
		attrs, lerr := listedAttributes(path)
		if lerr != nil {
			return info, pathErr(opInspect, path, err)
		}
		info.IsDir = attrs&syscall.FILE_ATTRIBUTE_DIRECTORY != 0
		info.Link = attrs&syscall.FILE_ATTRIBUTE_REPARSE_POINT != 0
		info.Unreadable = true
		return info, nil
	}
	if err != nil {
		return info, pathErr(opInspect, path, err)
	}
	t := target{op: opInspect, path: path}
	defer func() { err = t.closed(h, err) }()
	var fi syscall.ByHandleFileInformation
	if err := syscall.GetFileInformationByHandle(h, &fi); err != nil {
		return info, pathErr(opInspect, path, err)
	}
	info.IsDir = fi.FileAttributes&syscall.FILE_ATTRIBUTE_DIRECTORY != 0
	info.Link = fi.FileAttributes&syscall.FILE_ATTRIBUTE_REPARSE_POINT != 0
	if inspectHeld != nil {
		inspectHeld(path)
	}
	d, err := readDescriptor(h)
	if err != nil {
		return info, pathErr(opInspect, path, err)
	}
	info.OwnerSID = d.owner
	if d.owner != "" {
		info.OwnerName = accountName(d.owner)
	}
	switch {
	case info.Link:
	case info.IsDir && converged(d, user, wanted(user, o.system, true)):
		info.Private = FormDir
	case !info.IsDir && converged(d, user, wanted(user, o.system, false)):
		info.Private = FormFile
	}
	return info, nil
}

// listedAttributes is path's attributes as its parent directory lists them
// (FindFirstFileW): a reparse point is described, not followed, and no
// right on path itself is needed (0103-MADR W7b).
func listedAttributes(path string) (uint32, error) {
	p, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return 0, err
	}
	var fd syscall.Win32finddata
	h, err := syscall.FindFirstFile(p, &fd)
	if err != nil {
		return 0, err
	}
	return fd.FileAttributes, syscall.FindClose(h)
}

// repairPath writes form to path on every call, a converged path included
// (0103-MADR D2, W8i): the leaf is opened without following it, checked
// for a link, the form's kind and the owner rule (a takeover from
// Administrators walks the path and refuses a hard-linked file, D6, W4c,
// W4h), opened again for the write, checked against the first handle's
// identity, and written through that second handle. FormNone writes the
// owner alone (W8h); FormDir and FormFile the owner, when it is not the
// user, and the form's protected DACL.
func repairPath(path string, form Form, o options) (err error) {
	t := target{op: opRepair, path: path, dir: form == FormDir, anyKind: form == FormNone, walk: true}
	user, err := tokenUserSID()
	if err != nil {
		return pathErr(t.op, t.path, err)
	}
	h1, err := openNoFollow(path, readControl|fileReadAttributes)
	if err != nil {
		return pathErr(t.op, t.path, err)
	}
	defer func() { err = t.closed(h1, err) }()
	fi1, err := t.check(h1, nil)
	if err != nil {
		return err
	}
	d1, err := readDescriptor(h1)
	if err != nil {
		return pathErr(t.op, t.path, err)
	}
	if err := t.ownerRule(d1.owner, user, fi1); err != nil {
		return err
	}
	if beforeWrite != nil {
		beforeWrite(path)
	}
	access := uint32(readControl | fileReadAttributes)
	if form == FormNone || d1.owner != user {
		access |= writeOwner
	}
	if form != FormNone {
		access |= writeDAC
	}
	h2, err := openNoFollow(path, access)
	if err != nil {
		return pathErr(t.op, t.path, err)
	}
	defer func() { err = t.closed(h2, err) }()
	first := idOf(fi1)
	fi2, err := t.check(h2, &first)
	if err != nil {
		return err
	}
	d2, err := readDescriptor(h2)
	if err != nil {
		return pathErr(t.op, t.path, err)
	}
	if d2.owner != d1.owner {
		if err := t.ownerRule(d2.owner, user, fi2); err != nil {
			return err
		}
	}
	if form == FormNone {
		return t.writeOwner(h2, user)
	}
	isDir := fi2.FileAttributes&syscall.FILE_ATTRIBUTE_DIRECTORY != 0
	return t.write(h2, user, d2.owner != user, wanted(user, o.system, isDir))
}

// writeOwner sets the user as owner through h, and nothing else
// (0103-MADR W8h).
func (t target) writeOwner(h syscall.Handle, user string) error {
	owner, err := syscall.StringToSid(user)
	if err != nil {
		return pathErr(t.op, t.path, err)
	}
	if err := setSecurity(h, seFileObject, ownerSecurityInformation, owner, nil, nil, nil); err != nil {
		return pathErr(t.op, t.path, err)
	}
	return nil
}

// closed closes h and returns err, or, when err is nil, the close's error
// wrapped by pathErr, so a returned error is the *fs.PathError itself, never
// one inside an errors.Join (0103-MADR X1c).
func (t target) closed(h syscall.Handle, err error) error {
	if cerr := syscall.CloseHandle(h); cerr != nil && err == nil {
		return pathErr(t.op, t.path, cerr)
	}
	return err
}

// check reads h's attributes and refuses a link, a kind the call is not
// for, and a file other than the one held or first opened.
func (t target) check(h syscall.Handle, first *fileID) (*syscall.ByHandleFileInformation, error) {
	var fi syscall.ByHandleFileInformation
	if err := syscall.GetFileInformationByHandle(h, &fi); err != nil {
		return nil, pathErr(t.op, t.path, err)
	}
	isDir := fi.FileAttributes&syscall.FILE_ATTRIBUTE_DIRECTORY != 0
	switch {
	case fi.FileAttributes&syscall.FILE_ATTRIBUTE_REPARSE_POINT != 0:
		return nil, pathErr(t.op, t.path, ErrLink)
	case !t.anyKind && isDir != t.dir:
		return nil, pathErr(t.op, t.path, ErrWrongKind)
	case t.held != nil && idOf(&fi) != *t.held:
		return nil, pathErr(t.op, t.path, ErrWrongKind)
	case first != nil && idOf(&fi) != *first:
		return nil, pathErr(t.op, t.path, ErrWrongKind)
	}
	return &fi, nil
}

// ownerRule allows the user and BUILTIN\Administrators as owners. Taking
// over from Administrators needs, for a file, one hard link (0103-MADR W4f,
// W4h), and, for EnsureDir and Repair, no link in the path, whether or not
// this call created the leaf (D6, W4c, W4i); SecureFile does not walk
// (W4e). Any other owner is a *ForeignOwnerError (W3c, W12d, W8d).
func (t target) ownerRule(owner, user string, fi *syscall.ByHandleFileInformation) error {
	switch owner {
	case user:
		return nil
	case sidAdministrators:
		if fi.FileAttributes&syscall.FILE_ATTRIBUTE_DIRECTORY == 0 && fi.NumberOfLinks > 1 {
			return pathErr(t.op, t.path, ErrLink)
		}
		if t.walk {
			return walkNoLink(t.op, t.path)
		}
		return nil
	case "":
		return pathErr(t.op, t.path, &ForeignOwnerError{Owner: User{UID: -1}})
	default:
		return pathErr(t.op, t.path, &ForeignOwnerError{Owner: User{SID: owner, Name: accountName(owner), UID: -1}})
	}
}

// write sets the protected DACL of want, and the user as owner when
// setOwner, through h, in one call.
func (t target) write(h syscall.Handle, user string, setOwner bool, want []entry) (err error) {
	sd, dacl, err := buildDACL(want)
	if err != nil {
		return pathErr(t.op, t.path, err)
	}
	defer func() {
		if ferr := freeSD(sd); ferr != nil && err == nil {
			err = pathErr(t.op, t.path, ferr)
		}
	}()
	info := uint32(daclSecurityInformation | protectedDACLSecurityInformation)
	var owner *syscall.SID
	if setOwner {
		if owner, err = syscall.StringToSid(user); err != nil {
			return pathErr(t.op, t.path, err)
		}
		info |= ownerSecurityInformation
	}
	if err := setSecurity(h, seFileObject, info, owner, nil, dacl, nil); err != nil {
		return pathErr(t.op, t.path, err)
	}
	return nil
}

// wanted is the private form's entries: the user's, and SYSTEM's with
// WithSystem unless the user is SYSTEM (0103-MADR D4, W17).
func wanted(user string, system, dir bool) []entry {
	var flags byte
	if dir {
		flags = objectInheritACE | containerInheritACE
	}
	want := []entry{{accessAllowedACEType, flags, fileAllAccess, user}}
	if system && user != sidSystem {
		want = append(want, entry{accessAllowedACEType, flags, fileAllAccess, sidSystem})
	}
	return want
}

// converged reports whether d is the private form: the user as owner, a
// protected DACL, exactly want's entries (0103-MADR S5, W5a).
func converged(d descriptor, user string, want []entry) bool {
	return d.owner == user && d.protected && sameSet(d.entries, want)
}

// sameSet reports whether got holds exactly want's entries, as a set.
func sameSet(got, want []entry) bool {
	set := make(map[entry]bool, len(got))
	for _, e := range got {
		set[e] = true
	}
	if len(set) != len(want) {
		return false
	}
	for _, e := range want {
		if !set[e] {
			return false
		}
	}
	return true
}

// buildDACL is want as a protected DACL, inside a descriptor the caller
// frees with LocalFree.
func buildDACL(want []entry) (*securityDescriptor, *acl, error) {
	var b strings.Builder
	b.WriteString("D:P")
	for _, e := range want {
		inherit := ""
		if e.flags != 0 {
			inherit = "OICI"
		}
		fmt.Fprintf(&b, "(A;%s;FA;;;%s)", inherit, e.sid)
	}
	var sd *securityDescriptor
	if err := convertStringSecurityDescriptorToSecurityDescriptor(b.String(), sddlRevision1, &sd, nil); err != nil {
		return nil, nil, err
	}
	var dacl *acl
	var present, defaulted int32
	if err := getSecurityDescriptorDacl(sd, &present, &dacl, &defaulted); err != nil {
		return nil, nil, freeAfter(sd, err)
	}
	return sd, dacl, nil
}

// readDescriptor reads h's owner and DACL.
func readDescriptor(h syscall.Handle) (d descriptor, err error) {
	var owner *syscall.SID
	var dacl *acl
	var sd *securityDescriptor
	if err := getSecurityInfo(h, seFileObject, ownerSecurityInformation|daclSecurityInformation,
		&owner, nil, &dacl, nil, &sd); err != nil {
		return d, err
	}
	defer func() {
		if ferr := freeSD(sd); ferr != nil && err == nil {
			err = ferr
		}
	}()
	if owner != nil {
		if d.owner, err = owner.String(); err != nil {
			return d, err
		}
	}
	var control uint16
	var revision uint32
	if err := getSecurityDescriptorControl(sd, &control, &revision); err != nil {
		return d, err
	}
	d.protected = control&seDACLProtected != 0
	if dacl == nil {
		return d, nil
	}
	for i := range uint32(dacl.aceCount) {
		var ace *aceHeader
		if err := getAce(dacl, i, &ace); err != nil {
			return d, err
		}
		d.entries = append(d.entries, readEntry(ace))
	}
	return d, nil
}

// readEntry is ace as an entry; only an access-allowed or access-denied
// ACE's SID is read, so another kind never equals a wanted entry.
func readEntry(ace *aceHeader) entry {
	e := entry{aceType: ace.aceType, flags: ace.aceFlags}
	if ace.aceType > 1 || ace.aceSize < 8 {
		return e
	}
	p := unsafe.Pointer(ace) //nolint:gosec // G103: an ACCESS_ALLOWED_ACE's mask and SID follow its header (winnt.h).
	e.mask = *(*uint32)(unsafe.Add(p, 4))
	if s, err := (*syscall.SID)(unsafe.Add(p, 8)).String(); err == nil {
		e.sid = s
	}
	return e
}

// walkNoLink opens each existing component of path's absolute form, from
// the volume root to its parent, without following it, and refuses a link
// among them with ErrLink naming the component (0103-MADR D6).
func walkNoLink(op, path string) error {
	abs, err := filepath.Abs(path)
	if err != nil {
		return pathErr(op, path, err)
	}
	var parents []string
	for p := filepath.Dir(abs); ; p = filepath.Dir(p) {
		parents = append(parents, p)
		if filepath.Dir(p) == p {
			break
		}
	}
	for i := len(parents) - 1; i >= 0; i-- {
		if err := notLink(op, parents[i]); err != nil {
			return err
		}
	}
	return nil
}

// notLink refuses a component that is a reparse point, or that cannot be
// opened to read its attributes.
func notLink(op, component string) (err error) {
	h, err := openNoFollow(component, fileReadAttributes)
	if err != nil {
		return pathErr(op, component, err)
	}
	defer func() {
		if cerr := syscall.CloseHandle(h); cerr != nil && err == nil {
			err = pathErr(op, component, cerr)
		}
	}()
	var fi syscall.ByHandleFileInformation
	if err := syscall.GetFileInformationByHandle(h, &fi); err != nil {
		return pathErr(op, component, err)
	}
	if fi.FileAttributes&syscall.FILE_ATTRIBUTE_REPARSE_POINT != 0 {
		return pathErr(op, component, ErrLink)
	}
	return nil
}

// openNoFollow opens path itself, a reparse point not followed, a
// directory too, asking access and sharing everything.
func openNoFollow(path string, access uint32) (syscall.Handle, error) {
	p, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return syscall.InvalidHandle, err
	}
	return syscall.CreateFile(p, access, shareAll, nil, syscall.OPEN_EXISTING,
		fileFlagOpenReparsePoint|syscall.FILE_FLAG_BACKUP_SEMANTICS, 0)
}

// freeAfter frees sd and returns err, or, when err is nil, the free's error
// (0103-MADR X1c).
func freeAfter(sd *securityDescriptor, err error) error {
	if ferr := freeSD(sd); ferr != nil && err == nil {
		return ferr
	}
	return err
}

// freeSD releases a descriptor the security functions allocated.
func freeSD(sd *securityDescriptor) error {
	//nolint:gosec // G103: the pointer the system returned is handed back to LocalFree, once.
	if _, err := syscall.LocalFree(syscall.Handle(uintptr(unsafe.Pointer(sd)))); err != nil {
		return err
	}
	return nil
}

// processUserSID is the process token's user as a SID string.
func processUserSID() (sid string, err error) {
	token, err := syscall.OpenCurrentProcessToken()
	if err != nil {
		return "", err
	}
	defer func() {
		if cerr := token.Close(); cerr != nil && err == nil {
			err = cerr
		}
	}()
	u, err := token.GetTokenUser()
	if err != nil {
		return "", err
	}
	return u.User.Sid.String()
}

// accountName is sid's DOMAIN\account, or empty when it does not resolve
// (0103-MADR X5: the lookup may ask a domain controller).
func accountName(sid string) string {
	s, err := syscall.StringToSid(sid)
	if err != nil {
		return ""
	}
	account, domain, _, err := s.LookupAccount("")
	if err != nil {
		return ""
	}
	if domain == "" {
		return account
	}
	return domain + `\` + account
}

func readCurrentUser() (User, error) {
	sid, err := tokenUserSID()
	if err != nil {
		return User{UID: -1}, fmt.Errorf("ownerperm: current user: %w", err)
	}
	return User{SID: sid, Name: accountName(sid), UID: -1}, nil
}
