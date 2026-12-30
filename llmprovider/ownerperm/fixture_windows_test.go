//go:build windows

package ownerperm

// Test-only Windows fixtures (0103-MADR, the state table's preamble,
// amendments A1 and A3): the harness token, a restricted copy of the
// session's token with Administrators deny-only at medium integrity (P0.3);
// the elevated step, a locked thread impersonating a copy of the session's
// token with every privilege disabled (A3, W21), whose default owner is
// BUILTIN\Administrators on A1's form (P0.11); and the descriptor
// read-backs. They call advapi32 through NewProc, so nothing here is
// generated and nothing here reaches the package's own code.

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

// Well-known SIDs the tests use beyond the package's.
const (
	sidLocalService = "S-1-5-19"
	sidMediumLabel  = "S-1-16-8192"
	sidEveryone     = "S-1-1-0"
)

// Values from the Windows SDK: winnt.h.
const (
	tokenClassOwner          = 4
	tokenClassPrivileges     = 3
	tokenClassIntegrityLevel = 25
	disableMaxPrivilege      = 0x1
	seGroupIntegrity         = 0x20
	sePrivilegeEnabled       = 0x2
	securityImpersonation    = 2
	tokenTypePrimary         = 1
	tokenTypeImpersonation   = 2
	currentThreadPseudo      = ^uintptr(1) // GetCurrentThread(): (HANDLE)-2
)

var (
	tpCreateRestrictedToken = modadvapi32.NewProc("CreateRestrictedToken")
	tpSetTokenInformation   = modadvapi32.NewProc("SetTokenInformation")
	tpDuplicateTokenEx      = modadvapi32.NewProc("DuplicateTokenEx")
	tpSetThreadToken        = modadvapi32.NewProc("SetThreadToken")
	tpImpersonateSelf       = modadvapi32.NewProc("ImpersonateSelf")
	tpRevertToSelf          = modadvapi32.NewProc("RevertToSelf")
	tpOpenThreadToken       = modadvapi32.NewProc("OpenThreadToken")
	tpCheckTokenMembership  = modadvapi32.NewProc("CheckTokenMembership")
	tpAdjustTokenPrivileges = modadvapi32.NewProc("AdjustTokenPrivileges")
	tpLookupPrivilegeNameW  = modadvapi32.NewProc("LookupPrivilegeNameW")
	tpGetNamedSecurityInfoW = modadvapi32.NewProc("GetNamedSecurityInfoW")
	tpSetNamedSecurityInfoW = modadvapi32.NewProc("SetNamedSecurityInfoW")
	tpSDToString            = modadvapi32.NewProc("ConvertSecurityDescriptorToStringSecurityDescriptorW")
	tpGetSDOwner            = modadvapi32.NewProc("GetSecurityDescriptorOwner")
)

// callErr is a BOOL-returning advapi32 procedure's result as an error; a
// zero return is its error. Each caller writes the procedure's Call in its
// own expression, callErr(p.Call(uintptr(unsafe.Pointer(&x)), ...)), so every
// pointer is converted in the call itself: Call is marked uintptrescapes,
// which moves x to the heap for the call. A wrapper taking ...uintptr would
// receive addresses made before its own prologue, which may grow or shrink
// the stack and leave them pointing at the old one (0103-PLAN, the deviation
// of 2026-12-30; auth's TestSyscallPointerArgs_0103).
func callErr(r1, _ uintptr, err error) error {
	if r1 != 0 {
		return nil
	}
	if errno, ok := errors.AsType[syscall.Errno](err); ok && errno == 0 {
		return syscall.EINVAL
	}
	return err
}

// mustSID is a SID from its string form or an SDDL alias.
func mustSID(t testing.TB, s string) *syscall.SID {
	t.Helper()
	sid, err := syscall.StringToSid(s)
	if err != nil {
		t.Fatalf("SID %s: %v", s, err)
	}
	return sid
}

// sidString is sid's string form, or "<sid: err>".
func sidString(sid *syscall.SID) string {
	s, err := sid.String()
	if err != nil {
		return "<sid: " + err.Error() + ">"
	}
	return s
}

// sidOf is an SDDL trustee (a SID or a two-letter alias) as a SID string.
func sidOf(t testing.TB, trustee string) string {
	t.Helper()
	return sidString(mustSID(t, trustee))
}

// processUser is the process token's user, read by the test's own call.
func processUser(t testing.TB) string {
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
	return sidString(u.User.Sid)
}

// tokenBytes reads a token information class whole.
func tokenBytes(tok syscall.Token, class uint32) ([]byte, error) {
	var n uint32
	_ = syscall.GetTokenInformation(tok, class, nil, 0, &n)
	if n == 0 {
		return nil, errors.New("zero size")
	}
	buf := make([]byte, n)
	err := syscall.GetTokenInformation(tok, class, &buf[0], n, &n)
	return buf[:n], err
}

// tokenOwnerSID is a token's default owner (TokenOwner).
func tokenOwnerSID(tok syscall.Token) (string, error) {
	b, err := tokenBytes(tok, tokenClassOwner)
	if err != nil {
		return "", err
	}
	return sidString(*(**syscall.SID)(unsafe.Pointer(&b[0]))), nil
}

// enabledPrivileges names the privileges enabled in tok.
func enabledPrivileges(tok syscall.Token) ([]string, error) {
	b, err := tokenBytes(tok, tokenClassPrivileges)
	if err != nil {
		return nil, err
	}
	n := binary.LittleEndian.Uint32(b[0:4])
	var on []string
	for i := range n {
		off := 4 + i*12
		if binary.LittleEndian.Uint32(b[off+8:off+12])&sePrivilegeEnabled == 0 {
			continue
		}
		var name [256]uint16
		size := uint32(len(name))
		if err := callErr(tpLookupPrivilegeNameW.Call(0, uintptr(unsafe.Pointer(&b[off])), uintptr(unsafe.Pointer(&name[0])),
			uintptr(unsafe.Pointer(&size)))); err != nil {
			on = append(on, fmt.Sprintf("<luid at %d: %v>", off, err))
			continue
		}
		on = append(on, syscall.UTF16ToString(name[:size]))
	}
	return on, nil
}

// isMember reports whether sid is enabled in the calling thread's effective
// token.
func isMember(sid *syscall.SID) (bool, error) {
	var m int32
	err := callErr(tpCheckTokenMembership.Call(0, uintptr(unsafe.Pointer(sid)), uintptr(unsafe.Pointer(&m))))
	return m != 0, err
}

// threadToken opens the calling thread's impersonation token.
func threadToken(access uint32) (syscall.Token, error) {
	var th syscall.Token
	err := callErr(tpOpenThreadToken.Call(currentThreadPseudo, uintptr(access), 0, uintptr(unsafe.Pointer(&th))))
	return th, err
}

// setTokenOwner sets tok's default owner.
func setTokenOwner(tok syscall.Token, owner *syscall.SID) error {
	own := struct{ Owner *syscall.SID }{owner}
	return callErr(tpSetTokenInformation.Call(uintptr(tok), tokenClassOwner, uintptr(unsafe.Pointer(&own)), unsafe.Sizeof(own)))
}

// restrictedToken is the harness token as a token of tokenType: the
// session's token with every privilege but SeChangeNotify removed,
// Administrators deny-only, at medium integrity, the user its default owner
// (0103-MADR, the state table's preamble; P0.3).
func restrictedToken(t testing.TB, tokenType uint32) syscall.Token {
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
	disable := syscall.SIDAndAttributes{Sid: mustSID(t, sidAdministrators)}
	var restricted syscall.Token
	if err := callErr(tpCreateRestrictedToken.Call(uintptr(full), disableMaxPrivilege, 1, uintptr(unsafe.Pointer(&disable)),
		0, 0, 0, 0, uintptr(unsafe.Pointer(&restricted)))); err != nil {
		t.Fatalf("harness: CreateRestrictedToken: %v", err)
	}
	defer restricted.Close()
	medium := mustSID(t, sidMediumLabel)
	label := struct{ Label syscall.SIDAndAttributes }{syscall.SIDAndAttributes{Sid: medium, Attributes: seGroupIntegrity}}
	if err := callErr(tpSetTokenInformation.Call(uintptr(restricted), tokenClassIntegrityLevel, uintptr(unsafe.Pointer(&label)),
		unsafe.Sizeof(label)+uintptr(medium.Len()))); err != nil {
		t.Fatalf("harness: medium integrity: %v", err)
	}
	if err := setTokenOwner(restricted, mustSID(t, processUser(t))); err != nil {
		t.Fatalf("harness: default owner the user: %v", err)
	}
	var dup syscall.Token
	if err := callErr(tpDuplicateTokenEx.Call(uintptr(restricted), syscall.TOKEN_ALL_ACCESS, 0, securityImpersonation,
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
	h := restrictedToken(t, tokenTypeImpersonation)
	runtime.LockOSThread()
	if err := callErr(tpSetThreadToken.Call(0, uintptr(h))); err != nil {
		runtime.UnlockOSThread()
		t.Fatalf("harness: SetThreadToken: %v", err)
	}
	defer revert(t)
	if m, err := isMember(mustSID(t, sidAdministrators)); err != nil || m {
		t.Fatalf("harness: the thread's token has Administrators enabled (%v, %v)", m, err)
	}
	fn()
}

// revert ends the thread's impersonation; a thread that cannot revert stays
// locked, so no other goroutine runs on it.
func revert(t testing.TB) {
	if err := callErr(tpRevertToSelf.Call()); err != nil {
		t.Errorf("RevertToSelf: %v (thread left locked)", err)
		return
	}
	runtime.UnlockOSThread()
}

// requireNoPrivilege fails the test when the calling thread's token has any
// privilege enabled (0103-MADR W21).
func requireNoPrivilege(t testing.TB, when string) {
	t.Helper()
	th, err := threadToken(syscall.TOKEN_QUERY)
	if err != nil {
		t.Fatalf("W21: %s an elevated step: open the thread token: %v", when, err)
	}
	defer th.Close()
	on, err := enabledPrivileges(th)
	if err != nil {
		t.Fatalf("W21: %s an elevated step: read the privileges: %v", when, err)
	}
	if len(on) > 0 {
		t.Fatalf("W21: %s an elevated step, %d privilege(s) enabled: %s", when, len(on), strings.Join(on, " "))
	}
}

// elevated runs fn as an elevated step: on a locked OS thread impersonating
// a copy of the session's token with every privilege disabled (0103-MADR
// A3), its default owner BUILTIN\Administrators when adminsOwner (A1). The
// thread's privileges are checked before and after fn (W21).
func elevated(t testing.TB, adminsOwner bool, fn func()) {
	t.Helper()
	runtime.LockOSThread()
	if err := callErr(tpImpersonateSelf.Call(securityImpersonation)); err != nil {
		runtime.UnlockOSThread()
		t.Fatalf("elevated: ImpersonateSelf: %v", err)
	}
	defer revert(t)
	th, err := threadToken(syscall.TOKEN_ADJUST_DEFAULT | syscall.TOKEN_ADJUST_PRIVILEGES | syscall.TOKEN_QUERY)
	if err != nil {
		t.Fatalf("elevated: OpenThreadToken: %v", err)
	}
	defer th.Close()
	if err := callErr(tpAdjustTokenPrivileges.Call(uintptr(th), 1, 0, 0, 0, 0)); err != nil {
		t.Fatalf("elevated: disable every privilege: %v", err)
	}
	// The default owner is set explicitly either way, so no step takes the
	// host's: Administrators on CI's runner, the user in the laptops'
	// sessions (0103-MADR C8, A1, "Host-independent fixtures").
	owner, why := processUser(t), "A1: default owner the user"
	if adminsOwner {
		owner, why = sidAdministrators, "A1: default owner Administrators"
	}
	if err := setTokenOwner(th, mustSID(t, owner)); err != nil {
		t.Fatalf("%s: %v", why, err)
	}
	if o, err := tokenOwnerSID(th); err != nil || o != owner {
		t.Fatalf("%s: the thread's default owner is %s (%v), not %s", why, o, err, owner)
	}
	requireNoPrivilege(t, "before")
	fn()
	requireNoPrivilege(t, "after")
}

// asElevated is an elevated step whose default owner is the user, set
// explicitly: what fn creates is owned by the user on every host.
func asElevated(t testing.TB, fn func()) { t.Helper(); elevated(t, false, fn) }

// asAdmins is an elevated step whose default owner is Administrators: what
// fn creates is owned by Administrators (A1).
func asAdmins(t testing.TB, fn func()) { t.Helper(); elevated(t, true, fn) }

// localFree releases memory the security functions allocate.
func localFree(p uintptr) { _, _ = syscall.LocalFree(syscall.Handle(p)) }

// localFreeUTF16 releases a string the security functions allocate; the
// pointer is system memory, converted in the LocalFree call.
func localFreeUTF16(s *uint16) { _, _ = syscall.LocalFree(syscall.Handle(uintptr(unsafe.Pointer(s)))) }

// localFreeSD releases a descriptor the security functions allocate; the
// pointer is system memory, converted in the LocalFree call.
func localFreeSD(sd *securityDescriptor) {
	_, _ = syscall.LocalFree(syscall.Handle(uintptr(unsafe.Pointer(sd))))
}

// sddlOfPath is path's owner and DACL as SDDL, read by name.
func sddlOfPath(path string) (string, error) {
	p, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return "", err
	}
	const info = ownerSecurityInformation | daclSecurityInformation
	var sd uintptr
	r0, _, _ := syscall.SyscallN(tpGetNamedSecurityInfoW.Addr(), uintptr(unsafe.Pointer(p)), seFileObject, info,
		0, 0, 0, 0, uintptr(unsafe.Pointer(&sd)))
	if r0 != 0 {
		return "", syscall.Errno(r0)
	}
	defer localFree(sd)
	var s *uint16
	if err := callErr(tpSDToString.Call(sd, sddlRevision1, info, uintptr(unsafe.Pointer(&s)), 0)); err != nil {
		return "", err
	}
	defer localFreeUTF16(s)
	n := 0
	for *(*uint16)(unsafe.Add(unsafe.Pointer(s), 2*n)) != 0 {
		n++
	}
	return syscall.UTF16ToString(unsafe.Slice(s, n)), nil
}

// mustSDDL is sddlOfPath or a fatal error.
func mustSDDL(t testing.TB, path string) string {
	t.Helper()
	s, err := sddlOfPath(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return s
}

// ownerSIDOf is path's owner as a SID string.
func ownerSIDOf(t testing.TB, path string) string {
	t.Helper()
	owner, _, _ := strings.Cut(strings.TrimPrefix(mustSDDL(t, path), "O:"), "D:")
	return sidOf(t, owner)
}

// requireOwner fails the test unless path's owner is sid.
func requireOwner(t testing.TB, path, sid, why string) {
	t.Helper()
	if got := ownerSIDOf(t, path); got != sid {
		t.Fatalf("%s: %s is owned by %s, want %s", why, path, got, sid)
	}
}

// applySDDL writes sddl's owner (when info has the owner bit) and DACL to
// path by name, with info's flags: a fixture's setup, never the code under
// test.
func applySDDL(path, sddl string, info uint32) error {
	var sd *securityDescriptor
	if err := convertStringSecurityDescriptorToSecurityDescriptor(sddl, sddlRevision1, &sd, nil); err != nil {
		return fmt.Errorf("parse %q: %w", sddl, err)
	}
	defer localFreeSD(sd)
	var owner uintptr
	var dacl *acl
	var present, defaulted int32
	if info&ownerSecurityInformation != 0 {
		if err := callErr(tpGetSDOwner.Call(uintptr(unsafe.Pointer(sd)), uintptr(unsafe.Pointer(&owner)),
			uintptr(unsafe.Pointer(&defaulted)))); err != nil {
			return err
		}
	}
	if info&daclSecurityInformation != 0 {
		if err := getSecurityDescriptorDacl(sd, &present, &dacl, &defaulted); err != nil {
			return err
		}
	}
	p, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return err
	}
	r0, _, _ := syscall.SyscallN(tpSetNamedSecurityInfoW.Addr(), uintptr(unsafe.Pointer(p)), seFileObject, uintptr(info),
		owner, 0, uintptr(unsafe.Pointer(dacl)), 0)
	if r0 != 0 {
		return syscall.Errno(r0)
	}
	return nil
}

// mustApplySDDL applies a protected DACL from sddl, or fails the test.
func mustApplySDDL(t testing.TB, path, sddl string) {
	t.Helper()
	if err := applySDDL(path, sddl, daclSecurityInformation|protectedDACLSecurityInformation); err != nil {
		t.Fatalf("set %s on %s: %v", sddl, path, err)
	}
}

// makeJunction makes link a junction to target with cmd's mklink /J.
func makeJunction(t testing.TB, link, target string) {
	t.Helper()
	out, err := exec.Command("cmd", "/c", "mklink", "/J", link, target).CombinedOutput()
	if err != nil {
		t.Fatalf("mklink /J %s: %v: %s", link, err, out)
	}
}

// setOwnerInChild sets path's owner to sid from a child process, icacls,
// which enables the privilege the change needs in its own token, so no
// privilege reaches the code under test (the state table's preamble).
func setOwnerInChild(t testing.TB, path, sid string) {
	t.Helper()
	out, err := exec.Command("icacls", path, "/setowner", "*"+sid).CombinedOutput()
	if err != nil {
		t.Fatalf("icacls /setowner %s: %v: %s", sid, err, out)
	}
	requireOwner(t, path, sid, "fixture")
}

// tempBase is a t.TempDir whose contents are given back to the user, owner
// and full access, before it is removed, so a fixture's foreign owner or
// locked DACL does not fail the removal.
func tempBase(t testing.TB) string {
	t.Helper()
	base := t.TempDir()
	user := processUser(t)
	t.Cleanup(func() {
		_ = filepath.WalkDir(base, func(p string, _ fs.DirEntry, _ error) error {
			_ = exec.Command("icacls", p, "/setowner", "*"+user, "/L").Run()
			_ = applySDDL(p, "D:(A;OICI;FA;;;"+user+")", daclSecurityInformation|0x20000000)
			return nil
		})
	})
	return base
}

// writeFile makes a small file at p.
func writeFile(t testing.TB, p string) {
	t.Helper()
	if err := os.WriteFile(p, []byte("x\n"), 0o600); err != nil {
		t.Fatalf("write %s: %v", p, err)
	}
}

// mkdir makes the directory p.
func mkdir(t testing.TB, p string) {
	t.Helper()
	if err := os.Mkdir(p, 0o700); err != nil {
		t.Fatalf("mkdir %s: %v", p, err)
	}
}

// assertForm checks that path holds the private form: owned by the user, a
// protected DACL holding exactly the user's full-access entry, and
// SYSTEM's when system, inherited (OICI) on a directory and not on a file.
func assertForm(t testing.TB, path string, dir, system bool) {
	t.Helper()
	user := processUser(t)
	got := mustSDDL(t, path)
	owner, dacl, ok := strings.Cut(strings.TrimPrefix(got, "O:"), "D:")
	if !ok || sidOf(t, owner) != user {
		t.Fatalf("%s: SDDL %q, want owner %s", path, got, user)
	}
	flags, aces, _ := strings.Cut(dacl, "(")
	if !strings.Contains(flags, "P") {
		t.Errorf("%s: SDDL %q, want a protected DACL", path, got)
	}
	want := map[string]bool{user: true}
	if system {
		want[sidSystem] = true
	}
	inherit := ""
	if dir {
		inherit = "OICI"
	}
	seen := map[string]bool{}
	for ace := range strings.SplitSeq(strings.TrimSuffix(aces, ")"), ")(") {
		f := strings.Split(ace, ";")
		if len(f) < 6 || f[0] != "A" || f[1] != inherit || (f[2] != "FA" && f[2] != "0x1f01ff") || !want[sidOf(t, f[5])] {
			t.Errorf("%s: entry (%s) is not in the private form; SDDL %q", path, ace, got)
			continue
		}
		seen[sidOf(t, f[5])] = true
	}
	if len(seen) != len(want) {
		t.Errorf("%s: SDDL %q, want exactly the entries for %v", path, got, want)
	}
}

// inheritsFullAccess reports whether sddl's DACL holds an inherited
// full-access entry for sid, comparing each entry's trustee as a SID, so an
// alias Windows writes (LA for the built-in Administrator) matches
// (0103-MADR W3e, "Host-independent fixtures").
func inheritsFullAccess(t testing.TB, sddl, sid string) bool {
	t.Helper()
	_, dacl, ok := strings.Cut(sddl, "D:")
	if !ok {
		return false
	}
	_, aces, _ := strings.Cut(dacl, "(")
	for ace := range strings.SplitSeq(strings.TrimSuffix(aces, ")"), ")(") {
		f := strings.Split(ace, ";")
		if len(f) >= 6 && f[0] == "A" && strings.Contains(f[1], "ID") && (f[2] == "FA" || f[2] == "0x1f01ff") &&
			sidOf(t, f[5]) == sid {
			return true
		}
	}
	return false
}

var (
	tpLookupPrivilegeValueW = modadvapi32.NewProc("LookupPrivilegeValueW")
	tpSetFileSecurityW      = modadvapi32.NewProc("SetFileSecurityW")
)

// enableProcessPrivilege enables name in the process token, for a child
// process's fixture only (0103-MADR A3's note: a child enables the
// privilege it needs itself).
func enableProcessPrivilege(name string) error {
	cur, err := syscall.GetCurrentProcess()
	if err != nil {
		return err
	}
	var tok syscall.Token
	if err := syscall.OpenProcessToken(cur, syscall.TOKEN_ADJUST_PRIVILEGES|syscall.TOKEN_QUERY, &tok); err != nil {
		return err
	}
	defer tok.Close()
	p, err := syscall.UTF16PtrFromString(name)
	if err != nil {
		return err
	}
	var tp struct {
		Count      uint32
		LUID       [8]byte
		Attributes uint32
	}
	if err := callErr(tpLookupPrivilegeValueW.Call(0, uintptr(unsafe.Pointer(p)), uintptr(unsafe.Pointer(&tp.LUID[0])))); err != nil {
		return fmt.Errorf("LookupPrivilegeValue %s: %w", name, err)
	}
	tp.Count, tp.Attributes = 1, sePrivilegeEnabled
	r1, _, e1 := syscall.SyscallN(tpAdjustTokenPrivileges.Addr(), uintptr(tok), 0, uintptr(unsafe.Pointer(&tp)), 0, 0, 0)
	if r1 == 0 {
		return fmt.Errorf("AdjustTokenPrivileges %s: %w", name, e1)
	}
	if e1 == 1300 { // ERROR_NOT_ALL_ASSIGNED: the token does not hold it
		return fmt.Errorf("AdjustTokenPrivileges %s: %w", name, e1)
	}
	return nil
}

// setProcessOwner sets the process token's default owner, returning the
// one it replaced (P0.12's setup).
func setProcessOwner(t testing.TB, sid string) string {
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
	old, err := tokenOwnerSID(tok)
	if err != nil {
		t.Fatalf("read the process default owner: %v", err)
	}
	if err := setTokenOwner(tok, mustSID(t, sid)); err != nil {
		t.Fatalf("set the process default owner to %s: %v", sid, err)
	}
	return old
}

// disableProcessPrivileges disables every privilege of the process token,
// as CI's runner holds them, and returns what restores them; for the moment
// a child is started, which copies the token (0103-MADR W21).
func disableProcessPrivileges(t testing.TB) (restore func()) {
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
	if err := callErr(tpAdjustTokenPrivileges.Call(uintptr(tok), 1, 0, uintptr(len(prev)), uintptr(unsafe.Pointer(&prev[0])),
		uintptr(unsafe.Pointer(&n)))); err != nil {
		tok.Close()
		t.Fatalf("disable the process token's privileges: %v", err)
	}
	return func() {
		if err := callErr(tpAdjustTokenPrivileges.Call(uintptr(tok), 0, uintptr(unsafe.Pointer(&prev[0])), 0, 0, 0)); err != nil {
			t.Errorf("restore the process token's privileges: %v", err)
		}
		tok.Close()
	}
}

// processOwner is the process token's default owner.
func processOwner(t testing.TB) string {
	t.Helper()
	tok, err := syscall.OpenCurrentProcessToken()
	if err != nil {
		t.Fatal(err)
	}
	defer tok.Close()
	o, err := tokenOwnerSID(tok)
	if err != nil {
		t.Fatal(err)
	}
	return o
}

// setDACLNoPropagation writes sddl's protected DACL to path alone, with
// SetFileSecurityW, which does not pass inheritable entries on to existing
// children: a fixture that leaves a child holding entries its directory no
// longer gives (0103-MADR W8i).
func setDACLNoPropagation(t testing.TB, path, sddl string) {
	t.Helper()
	var sd *securityDescriptor
	if err := convertStringSecurityDescriptorToSecurityDescriptor(sddl, sddlRevision1, &sd, nil); err != nil {
		t.Fatalf("parse %q: %v", sddl, err)
	}
	defer localFreeSD(sd)
	p, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := callErr(tpSetFileSecurityW.Call(uintptr(unsafe.Pointer(p)), daclSecurityInformation|protectedDACLSecurityInformation,
		uintptr(unsafe.Pointer(sd)))); err != nil {
		t.Fatalf("SetFileSecurityW %s on %s: %v", sddl, path, err)
	}
}

// countWrites counts the package's descriptor writes until the test ends.
func countWrites(t testing.TB) *int {
	t.Helper()
	n := new(int)
	orig := setSecurity
	setSecurity = func(h syscall.Handle, objectType, info uint32, owner, group *syscall.SID, dacl, sacl *acl) error {
		*n++
		return orig(h, objectType, info, owner, group, dacl, sacl)
	}
	t.Cleanup(func() { setSecurity = orig })
	return n
}
