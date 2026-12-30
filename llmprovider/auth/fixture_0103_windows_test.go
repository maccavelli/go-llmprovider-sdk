//go:build windows

package auth

// Test-only Windows fixtures for 0103-MADR's token-store rows, the same as
// llmprovider/ownerperm's own (its fixture_windows_test.go), which a test of
// another package cannot reach: the harness token, a restricted copy of the
// session's token with Administrators deny-only at medium integrity (P0.3);
// the elevated step, a locked thread impersonating a copy of the session's
// token with every privilege disabled (A3, W21), its default owner set
// explicitly, BUILTIN\Administrators on A1's form (P0.11) and the user
// otherwise ("Host-independent fixtures"); the process default owner of
// P0.12 (T25); and the descriptor read-backs. They call advapi32 through
// NewProc and never reach the code under test.

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"testing"
	"unsafe"
)

// Well-known SIDs.
const (
	opSIDAdministrators = "S-1-5-32-544"
	opSIDSystem         = "S-1-5-18"
	opSIDLocalService   = "S-1-5-19"
	opSIDMediumLabel    = "S-1-16-8192"
)

// Values from the Windows SDK: winnt.h, sddl.h and accctrl.h.
const (
	opTokenClassOwner          = 4
	opTokenClassPrivileges     = 3
	opTokenClassIntegrityLevel = 25
	opDisableMaxPrivilege      = 0x1
	opSEGroupIntegrity         = 0x20
	opSEPrivilegeEnabled       = 0x2
	opSecurityImpersonation    = 2
	opTokenTypePrimary         = 1
	opTokenTypeImpersonation   = 2
	opCurrentThreadPseudo      = ^uintptr(1) // GetCurrentThread(): (HANDLE)-2
	opSDDLRevision1            = 1
	opSEFileObject             = 1
	opOwnerSecurityInformation = 0x00000001
	opDACLSecurityInformation  = 0x00000004
	opProtectedDACLInformation = 0x80000000
	opUnprotectedDACLInfo      = 0x20000000
)

var (
	opAdvapi32              = syscall.NewLazyDLL("advapi32.dll")
	opCreateRestrictedToken = opAdvapi32.NewProc("CreateRestrictedToken")
	opSetTokenInformation   = opAdvapi32.NewProc("SetTokenInformation")
	opDuplicateTokenEx      = opAdvapi32.NewProc("DuplicateTokenEx")
	opSetThreadToken        = opAdvapi32.NewProc("SetThreadToken")
	opImpersonateSelf       = opAdvapi32.NewProc("ImpersonateSelf")
	opRevertToSelf          = opAdvapi32.NewProc("RevertToSelf")
	opOpenThreadToken       = opAdvapi32.NewProc("OpenThreadToken")
	opCheckTokenMembership  = opAdvapi32.NewProc("CheckTokenMembership")
	opAdjustTokenPrivileges = opAdvapi32.NewProc("AdjustTokenPrivileges")
	opLookupPrivilegeNameW  = opAdvapi32.NewProc("LookupPrivilegeNameW")
	opGetNamedSecurityInfoW = opAdvapi32.NewProc("GetNamedSecurityInfoW")
	opSetNamedSecurityInfoW = opAdvapi32.NewProc("SetNamedSecurityInfoW")
	opSDToString            = opAdvapi32.NewProc("ConvertSecurityDescriptorToStringSecurityDescriptorW")
	opStringToSD            = opAdvapi32.NewProc("ConvertStringSecurityDescriptorToSecurityDescriptorW")
	opGetSDOwner            = opAdvapi32.NewProc("GetSecurityDescriptorOwner")
	opGetSDDacl             = opAdvapi32.NewProc("GetSecurityDescriptorDacl")
)

// opErr is a BOOL-returning procedure's result as an error; a zero return is
// its error. Each caller writes the procedure's Call in its own expression,
// opErr(p.Call(uintptr(unsafe.Pointer(&x)), ...)), so every pointer is
// converted in the call itself: Call is marked uintptrescapes, which moves x
// to the heap for the call. A wrapper taking ...uintptr would receive
// addresses made before its own prologue, which may grow or shrink the stack
// and leave them pointing at the old one (0103-PLAN, the deviation of
// 2026-12-30; TestSyscallPointerArgs_0103).
func opErr(r1, _ uintptr, err error) error {
	if r1 != 0 {
		return nil
	}
	if errno, ok := errors.AsType[syscall.Errno](err); ok && errno == 0 {
		return syscall.EINVAL
	}
	return err
}

// opMustSID is a SID from its string form or an SDDL alias.
func opMustSID(t testing.TB, s string) *syscall.SID {
	t.Helper()
	sid, err := syscall.StringToSid(s)
	if err != nil {
		t.Fatalf("SID %s: %v", s, err)
	}
	return sid
}

// opSIDString is sid's string form, or "<sid: err>".
func opSIDString(sid *syscall.SID) string {
	s, err := sid.String()
	if err != nil {
		return "<sid: " + err.Error() + ">"
	}
	return s
}

// opSIDOf is an SDDL trustee (a SID or a two-letter alias) as a SID string.
func opSIDOf(t testing.TB, trustee string) string {
	t.Helper()
	return opSIDString(opMustSID(t, trustee))
}

// opProcessUser is the process token's user.
func opProcessUser(t testing.TB) string {
	t.Helper()
	tok, err := syscall.OpenCurrentProcessToken()
	if err != nil {
		t.Fatalf("open process token: %v", err)
	}
	defer tok.Close()
	u, err := tok.GetTokenUser()
	if err != nil {
		t.Fatalf("token user: %v", err)
	}
	return opSIDString(u.User.Sid)
}

// opTokenBytes reads a token information class whole.
func opTokenBytes(tok syscall.Token, class uint32) ([]byte, error) {
	var n uint32
	_ = syscall.GetTokenInformation(tok, class, nil, 0, &n)
	if n == 0 {
		return nil, errors.New("zero size")
	}
	buf := make([]byte, n)
	err := syscall.GetTokenInformation(tok, class, &buf[0], n, &n)
	return buf[:n], err
}

// opTokenOwnerSID is a token's default owner (TokenOwner).
func opTokenOwnerSID(tok syscall.Token) (string, error) {
	b, err := opTokenBytes(tok, opTokenClassOwner)
	if err != nil {
		return "", err
	}
	return opSIDString(*(**syscall.SID)(unsafe.Pointer(&b[0]))), nil
}

// opEnabledPrivileges names the privileges enabled in tok.
func opEnabledPrivileges(tok syscall.Token) ([]string, error) {
	b, err := opTokenBytes(tok, opTokenClassPrivileges)
	if err != nil {
		return nil, err
	}
	n := binary.LittleEndian.Uint32(b[0:4])
	var on []string
	for i := range n {
		off := 4 + i*12
		if binary.LittleEndian.Uint32(b[off+8:off+12])&opSEPrivilegeEnabled == 0 {
			continue
		}
		var name [256]uint16
		size := uint32(len(name))
		if err := opErr(opLookupPrivilegeNameW.Call(0, uintptr(unsafe.Pointer(&b[off])), uintptr(unsafe.Pointer(&name[0])),
			uintptr(unsafe.Pointer(&size)))); err != nil {
			on = append(on, fmt.Sprintf("<luid at %d: %v>", off, err))
			continue
		}
		on = append(on, syscall.UTF16ToString(name[:size]))
	}
	return on, nil
}

// opIsMember reports whether sid is enabled in the calling thread's
// effective token.
func opIsMember(sid *syscall.SID) (bool, error) {
	var m int32
	err := opErr(opCheckTokenMembership.Call(0, uintptr(unsafe.Pointer(sid)), uintptr(unsafe.Pointer(&m))))
	return m != 0, err
}

// opThreadToken opens the calling thread's impersonation token.
func opThreadToken(access uint32) (syscall.Token, error) {
	var th syscall.Token
	err := opErr(opOpenThreadToken.Call(opCurrentThreadPseudo, uintptr(access), 0, uintptr(unsafe.Pointer(&th))))
	return th, err
}

// opSetTokenOwner sets tok's default owner.
func opSetTokenOwner(tok syscall.Token, owner *syscall.SID) error {
	own := struct{ Owner *syscall.SID }{owner}
	return opErr(opSetTokenInformation.Call(uintptr(tok), opTokenClassOwner, uintptr(unsafe.Pointer(&own)), unsafe.Sizeof(own)))
}

// opRestrictedToken is the harness token as a token of tokenType: the
// session's token with every privilege but SeChangeNotify removed,
// Administrators deny-only, at medium integrity, the user its default owner
// (0103-MADR, the state table's preamble; P0.3).
func opRestrictedToken(t testing.TB, tokenType uint32) syscall.Token {
	t.Helper()
	var full syscall.Token
	cur, err := syscall.GetCurrentProcess()
	if err != nil {
		t.Fatalf("harness: current process: %v", err)
	}
	if err := syscall.OpenProcessToken(cur, syscall.TOKEN_ALL_ACCESS, &full); err != nil {
		t.Fatalf("harness: open process token for duplication: %v", err)
	}
	defer full.Close()
	disable := syscall.SIDAndAttributes{Sid: opMustSID(t, opSIDAdministrators)}
	var restricted syscall.Token
	if err := opErr(opCreateRestrictedToken.Call(uintptr(full), opDisableMaxPrivilege, 1, uintptr(unsafe.Pointer(&disable)),
		0, 0, 0, 0, uintptr(unsafe.Pointer(&restricted)))); err != nil {
		t.Fatalf("harness: CreateRestrictedToken: %v", err)
	}
	defer restricted.Close()
	medium := opMustSID(t, opSIDMediumLabel)
	label := struct{ Label syscall.SIDAndAttributes }{syscall.SIDAndAttributes{Sid: medium, Attributes: opSEGroupIntegrity}}
	if err := opErr(opSetTokenInformation.Call(uintptr(restricted), opTokenClassIntegrityLevel, uintptr(unsafe.Pointer(&label)),
		unsafe.Sizeof(label)+uintptr(medium.Len()))); err != nil {
		t.Fatalf("harness: medium integrity: %v", err)
	}
	if err := opSetTokenOwner(restricted, opMustSID(t, opProcessUser(t))); err != nil {
		t.Fatalf("harness: default owner the user: %v", err)
	}
	var dup syscall.Token
	if err := opErr(opDuplicateTokenEx.Call(uintptr(restricted), syscall.TOKEN_ALL_ACCESS, 0, opSecurityImpersonation,
		uintptr(tokenType), uintptr(unsafe.Pointer(&dup)))); err != nil {
		t.Fatalf("harness: DuplicateTokenEx: %v", err)
	}
	t.Cleanup(func() { _ = dup.Close() })
	return dup
}

// asHarness runs fn on a locked OS thread impersonating the harness token,
// checking first that the thread's token has Administrators not enabled.
func asHarness(t testing.TB, fn func()) {
	t.Helper()
	h := opRestrictedToken(t, opTokenTypeImpersonation)
	runtime.LockOSThread()
	if err := opErr(opSetThreadToken.Call(0, uintptr(h))); err != nil {
		runtime.UnlockOSThread()
		t.Fatalf("harness: SetThreadToken: %v", err)
	}
	defer opRevert(t)
	if m, err := opIsMember(opMustSID(t, opSIDAdministrators)); err != nil || m {
		t.Fatalf("harness: the thread's token has Administrators enabled (%v, %v)", m, err)
	}
	fn()
}

// opRevert ends the thread's impersonation; a thread that cannot revert
// stays locked, so no other goroutine runs on it.
func opRevert(t testing.TB) {
	if err := opErr(opRevertToSelf.Call()); err != nil {
		t.Errorf("RevertToSelf: %v (thread left locked)", err)
		return
	}
	runtime.UnlockOSThread()
}

// opRequireNoPrivilege fails the test when the calling thread's token has
// any privilege enabled (0103-MADR W21).
func opRequireNoPrivilege(t testing.TB, when string) {
	t.Helper()
	th, err := opThreadToken(syscall.TOKEN_QUERY)
	if err != nil {
		t.Fatalf("W21: %s an elevated step: open the thread token: %v", when, err)
	}
	defer th.Close()
	on, err := opEnabledPrivileges(th)
	if err != nil {
		t.Fatalf("W21: %s an elevated step: read the privileges: %v", when, err)
	}
	if len(on) > 0 {
		t.Fatalf("W21: %s an elevated step, %d privilege(s) enabled: %s", when, len(on), strings.Join(on, " "))
	}
}

// opElevated runs fn as an elevated step: on a locked OS thread
// impersonating a copy of the session's token with every privilege disabled
// (0103-MADR A3), its default owner BUILTIN\Administrators when adminsOwner
// (A1) and the user otherwise, set explicitly either way. The thread's
// privileges are checked before and after fn (W21).
func opElevated(t testing.TB, adminsOwner bool, fn func()) {
	t.Helper()
	runtime.LockOSThread()
	if err := opErr(opImpersonateSelf.Call(opSecurityImpersonation)); err != nil {
		runtime.UnlockOSThread()
		t.Fatalf("elevated: ImpersonateSelf: %v", err)
	}
	defer opRevert(t)
	th, err := opThreadToken(syscall.TOKEN_ADJUST_DEFAULT | syscall.TOKEN_ADJUST_PRIVILEGES | syscall.TOKEN_QUERY)
	if err != nil {
		t.Fatalf("elevated: OpenThreadToken: %v", err)
	}
	defer th.Close()
	if err := opErr(opAdjustTokenPrivileges.Call(uintptr(th), 1, 0, 0, 0, 0)); err != nil {
		t.Fatalf("elevated: disable every privilege: %v", err)
	}
	owner, why := opProcessUser(t), "A1: default owner the user"
	if adminsOwner {
		owner, why = opSIDAdministrators, "A1: default owner Administrators"
	}
	if err := opSetTokenOwner(th, opMustSID(t, owner)); err != nil {
		t.Fatalf("%s: %v", why, err)
	}
	if o, err := opTokenOwnerSID(th); err != nil || o != owner {
		t.Fatalf("%s: the thread's default owner is %s (%v), not %s", why, o, err, owner)
	}
	opRequireNoPrivilege(t, "before")
	fn()
	opRequireNoPrivilege(t, "after")
}

// asElevated is an elevated step whose default owner is the user, set
// explicitly: what fn creates is owned by the user on every host.
func asElevated(t testing.TB, fn func()) { t.Helper(); opElevated(t, false, fn) }

// asAdmins is an elevated step whose default owner is Administrators: what
// fn creates is owned by Administrators (A1).
func asAdmins(t testing.TB, fn func()) { t.Helper(); opElevated(t, true, fn) }

// opLocalFree releases memory the security functions allocate.
func opLocalFree(p uintptr) { _, _ = syscall.LocalFree(syscall.Handle(p)) }

// opLocalFreeUTF16 releases a string the security functions allocate; the
// pointer is system memory, converted in the LocalFree call.
func opLocalFreeUTF16(s *uint16) {
	_, _ = syscall.LocalFree(syscall.Handle(uintptr(unsafe.Pointer(s))))
}

// opSDDLOfPath is path's owner and DACL as SDDL, read by name.
func opSDDLOfPath(path string) (string, error) {
	p, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return "", err
	}
	const info = opOwnerSecurityInformation | opDACLSecurityInformation
	var sd uintptr
	r0, _, _ := syscall.SyscallN(opGetNamedSecurityInfoW.Addr(), uintptr(unsafe.Pointer(p)), opSEFileObject, info,
		0, 0, 0, 0, uintptr(unsafe.Pointer(&sd)))
	if r0 != 0 {
		return "", syscall.Errno(r0)
	}
	defer opLocalFree(sd)
	var s *uint16
	if err := opErr(opSDToString.Call(sd, opSDDLRevision1, info, uintptr(unsafe.Pointer(&s)), 0)); err != nil {
		return "", err
	}
	defer opLocalFreeUTF16(s)
	n := 0
	for *(*uint16)(unsafe.Add(unsafe.Pointer(s), 2*n)) != 0 {
		n++
	}
	return syscall.UTF16ToString(unsafe.Slice(s, n)), nil
}

// opMustSDDL is opSDDLOfPath or a fatal error.
func opMustSDDL(t testing.TB, path string) string {
	t.Helper()
	s, err := opSDDLOfPath(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return s
}

// opOwnerOf is path's owner as a SID string.
func opOwnerOf(t testing.TB, path string) string {
	t.Helper()
	owner, _, _ := strings.Cut(strings.TrimPrefix(opMustSDDL(t, path), "O:"), "D:")
	return opSIDOf(t, owner)
}

// opRequireOwner fails the test unless path's owner is sid.
func opRequireOwner(t testing.TB, path, sid, why string) {
	t.Helper()
	if got := opOwnerOf(t, path); got != sid {
		t.Fatalf("%s: %s is owned by %s, want %s", why, path, got, sid)
	}
}

// opApplySDDL writes sddl's owner (when info has the owner bit) and DACL to
// path by name, with info's flags: a fixture's setup, never the code under
// test.
func opApplySDDL(path, sddl string, info uint32) error {
	s, err := syscall.UTF16PtrFromString(sddl)
	if err != nil {
		return err
	}
	var sd uintptr
	if err := opErr(opStringToSD.Call(uintptr(unsafe.Pointer(s)), opSDDLRevision1, uintptr(unsafe.Pointer(&sd)), 0)); err != nil {
		return fmt.Errorf("parse %q: %w", sddl, err)
	}
	defer opLocalFree(sd)
	var owner, dacl uintptr
	var present, defaulted int32
	if info&opOwnerSecurityInformation != 0 {
		if err := opErr(opGetSDOwner.Call(sd, uintptr(unsafe.Pointer(&owner)), uintptr(unsafe.Pointer(&defaulted)))); err != nil {
			return err
		}
	}
	if info&opDACLSecurityInformation != 0 {
		if err := opErr(opGetSDDacl.Call(sd, uintptr(unsafe.Pointer(&present)), uintptr(unsafe.Pointer(&dacl)),
			uintptr(unsafe.Pointer(&defaulted)))); err != nil {
			return err
		}
	}
	p, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return err
	}
	r0, _, _ := syscall.SyscallN(opSetNamedSecurityInfoW.Addr(), uintptr(unsafe.Pointer(p)), opSEFileObject, uintptr(info),
		owner, 0, dacl, 0)
	if r0 != 0 {
		return syscall.Errno(r0)
	}
	return nil
}

// opMakeJunction makes link a junction to target with cmd's mklink /J.
func opMakeJunction(t testing.TB, link, target string) {
	t.Helper()
	out, err := exec.Command("cmd", "/c", "mklink", "/J", link, target).CombinedOutput()
	if err != nil {
		t.Fatalf("mklink /J %s: %v: %s", link, err, out)
	}
}

// opSetOwnerInChild sets path's owner to sid from a child process, icacls,
// which enables the privilege the change needs in its own token, so no
// privilege reaches the code under test (W3c's fixture).
func opSetOwnerInChild(t testing.TB, path, sid string) {
	t.Helper()
	out, err := exec.Command("icacls", path, "/setowner", "*"+sid).CombinedOutput()
	if err != nil {
		t.Fatalf("icacls /setowner %s: %v: %s", sid, err, out)
	}
	opRequireOwner(t, path, sid, "fixture")
}

// opTempBase is a t.TempDir whose contents are given back to the user,
// owner and full access, before it is removed, so a fixture's foreign owner
// or locked DACL does not fail the removal.
func opTempBase(t testing.TB) string {
	t.Helper()
	base := t.TempDir()
	user := opProcessUser(t)
	t.Cleanup(func() {
		_ = filepath.WalkDir(base, func(p string, _ fs.DirEntry, _ error) error {
			_ = exec.Command("icacls", p, "/setowner", "*"+user, "/L").Run()
			_ = opApplySDDL(p, "D:(A;OICI;FA;;;"+user+")", opDACLSecurityInformation|opUnprotectedDACLInfo)
			return nil
		})
	})
	return base
}

// opMkdir makes the directory p.
func opMkdir(t testing.TB, p string) {
	t.Helper()
	if err := os.Mkdir(p, 0o700); err != nil {
		t.Fatalf("mkdir %s: %v", p, err)
	}
}

// opWriteFile makes a small file at p.
func opWriteFile(t testing.TB, p string, data string) {
	t.Helper()
	if err := os.WriteFile(p, []byte(data), 0o600); err != nil {
		t.Fatalf("write %s: %v", p, err)
	}
}

// opAssertForm checks that path holds the token store's private form: owned
// by the user, a protected DACL holding exactly the user's full-access
// entry, inherited (OICI) on a directory and not on a file (0103-MADR D4:
// auth passes no WithSystem).
func opAssertForm(t testing.TB, path string, dir bool) {
	t.Helper()
	user := opProcessUser(t)
	got := opMustSDDL(t, path)
	owner, dacl, ok := strings.Cut(strings.TrimPrefix(got, "O:"), "D:")
	if !ok || opSIDOf(t, owner) != user {
		t.Fatalf("%s: SDDL %q, want owner %s", path, got, user)
	}
	flags, aces, _ := strings.Cut(dacl, "(")
	inherit := ""
	if dir {
		inherit = "OICI"
	}
	entries := strings.Split(strings.TrimSuffix(aces, ")"), ")(")
	f := strings.Split(entries[0], ";")
	if !strings.Contains(flags, "P") || len(entries) != 1 || len(f) < 6 || f[0] != "A" || f[1] != inherit ||
		(f[2] != "FA" && f[2] != "0x1f01ff") || opSIDOf(t, f[5]) != user {
		t.Errorf("%s: SDDL %q, want a protected DACL holding the user's full access alone, flags %q", path, got, inherit)
	}
}

// opSetProcessOwner sets the process token's default owner, returning the
// one it replaced (P0.12's setup).
func opSetProcessOwner(t testing.TB, sid string) string {
	t.Helper()
	cur, err := syscall.GetCurrentProcess()
	if err != nil {
		t.Fatal(err)
	}
	var tok syscall.Token
	if err := syscall.OpenProcessToken(cur, syscall.TOKEN_ADJUST_DEFAULT|syscall.TOKEN_QUERY, &tok); err != nil {
		t.Fatalf("open the process token: %v", err)
	}
	defer tok.Close()
	old, err := opTokenOwnerSID(tok)
	if err != nil {
		t.Fatalf("read the process default owner: %v", err)
	}
	if err := opSetTokenOwner(tok, opMustSID(t, sid)); err != nil {
		t.Fatalf("set the process default owner to %s: %v", sid, err)
	}
	return old
}

// opDisableProcessPrivileges disables every privilege of the process token,
// as CI's runner holds them, and returns what restores them; for the moment
// a child is started, which copies the token (0103-MADR W21, T25).
func opDisableProcessPrivileges(t testing.TB) (restore func()) {
	t.Helper()
	cur, err := syscall.GetCurrentProcess()
	if err != nil {
		t.Fatal(err)
	}
	var tok syscall.Token
	if err := syscall.OpenProcessToken(cur, syscall.TOKEN_ADJUST_PRIVILEGES|syscall.TOKEN_QUERY, &tok); err != nil {
		t.Fatalf("open the process token: %v", err)
	}
	prev := make([]byte, 4096)
	var n uint32
	if err := opErr(opAdjustTokenPrivileges.Call(uintptr(tok), 1, 0, uintptr(len(prev)), uintptr(unsafe.Pointer(&prev[0])),
		uintptr(unsafe.Pointer(&n)))); err != nil {
		tok.Close()
		t.Fatalf("disable the process token's privileges: %v", err)
	}
	return func() {
		if err := opErr(opAdjustTokenPrivileges.Call(uintptr(tok), 0, uintptr(unsafe.Pointer(&prev[0])), 0, 0, 0)); err != nil {
			t.Errorf("restore the process token's privileges: %v", err)
		}
		tok.Close()
	}
}

// opProcessOwner is the process token's default owner.
func opProcessOwner(t testing.TB) string {
	t.Helper()
	tok, err := syscall.OpenCurrentProcessToken()
	if err != nil {
		t.Fatal(err)
	}
	defer tok.Close()
	o, err := opTokenOwnerSID(tok)
	if err != nil {
		t.Fatal(err)
	}
	return o
}
