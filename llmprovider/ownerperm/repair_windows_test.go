//go:build windows

package ownerperm

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"
	"unsafe"
)

// Phase 2's Windows rows of 0103-MADR: Inspect (W7a to W7d), Repair (W8a to
// W8j, and its share of W4c, W4h, W19), Inspect's share of W19 and W20, two
// processes on one path (W11), and the fixtures' independence of the host's
// default owner (W21, "Host-independent fixtures").

// gobbleForm is gobble 0.13.0's directory DACL: OWNER RIGHTS and SYSTEM.
const gobbleForm = "D:P(A;OICI;FA;;;OW)(A;OICI;FA;;;SY)"

// childRoles are the Windows roles of TestHelperOwnerpermChild.
var childRoles = map[string]func(*testing.T, []string){
	"ensuredir":          func(t *testing.T, a []string) { requireNoErr(t, EnsureDir(a[0])) },
	"backup-read":        backupReadChild,
	"admins-owner-check": adminsOwnerCheckChild,
	"hold":               holdChild,
	"reader":             readerChild,
}

func requireNoErr(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

// fiveOnTheRunner are the tests CI's runner failed at 1798f87 (run
// 51223550778), each a fixture that took the host's default owner or an
// enabled privilege (0103-MADR C8, W21).
var fiveOnTheRunner = []string{
	"TestEnsureDir_OwnerUser",
	"TestEnsureDir_HarnessTakesOverWhenAllowed",
	"TestWithSystem_UserIsSystem",
	"TestEnsureDir_UserOwnedLeafUnderLinkedParent",
	"TestSecureFile_RefusesHardLinkedAdministratorsFile",
}

// phase2Windows are Phase 2's tests that run on Windows, which the same
// child runs too (0103-MADR W21, Phase 2 pass 4): every test of this file
// but TestFixtures_AdministratorsDefaultOwnerProcess, and the Phase 2 rows'
// tests of ownerperm_test.go.
var phase2Windows = []string{
	"TestInspect_Forms",
	"TestInspect_LinkNotFollowed",
	"TestInspect_Unreadable",
	"TestInspect_HeldFile",
	"TestInspect_DoesNotBlockReplace",
	"TestRepair_DirElevated",
	"TestRepair_FileElevated",
	"TestRepair_OwnerOnly",
	"TestRepair_OwnerOnlyWritesOwnerOnly",
	"TestRepair_AlwaysWrites",
	"TestRepair_DocumentedOrder",
	"TestRepair_Refusals",
	"TestRepair_NeedsPrivilegeRefused",
	"TestRepair_HarnessWhenAllowed",
	"TestRepair_UnreadableAndAbsent",
	"TestRepair_TakeoverRefusesLinkedParent",
	"TestRepair_RefusesHardLinkedAdministratorsFile",
	"TestWithSystem_InspectAndRepair",
	"TestEnsureDir_ElevatedAndFilteredConcurrent",
	"TestEmptyArguments",
	"TestRepair_UnknownForm",
	"TestInspect_Absent",
	"TestRepairDocOrder",
}

// adminsOwnerCheckChild is the "admins-owner-check" role: it proves the
// child runs in the runner's state, a process default owner of
// Administrators, by a directory it makes outside any step.
func adminsOwnerCheckChild(t *testing.T, _ []string) {
	if o := processOwner(t); o != sidAdministrators {
		t.Fatalf("the child's process default owner is %s, not Administrators", o)
	}
	tok, err := syscall.OpenCurrentProcessToken()
	requireNoErr(t, err)
	on, err := enabledPrivileges(tok)
	tok.Close()
	if err != nil || len(on) != 0 {
		t.Fatalf("the child's process token has privileges enabled: %v (%v)", on, err)
	}
	dir := filepath.Join(tempBase(t), "plain")
	mkdir(t, dir)
	requireOwner(t, dir, sidAdministrators, "the child's state")
}

// TestFixtures_AdministratorsDefaultOwnerProcess (W21, "Host-independent
// fixtures"): the five tests CI's runner failed, and Phase 2's Windows
// tests, pass in a child process whose process token's default owner is
// Administrators and whose privileges are all disabled, the runner's state,
// made with P0.12's setup on the test's own token for the moment the child
// starts; no host policy is changed. The default owner's restore is
// registered before anything else can fail, so no failure leaves it set
// for the tests after this one (pass 4).
func TestFixtures_AdministratorsDefaultOwnerProcess(t *testing.T) {
	names := append(append([]string{}, fiveOnTheRunner...), phase2Windows...)
	cmd := childCommand(t, "^(TestHelperOwnerpermChild|"+strings.Join(names, "|")+")$", "admins-owner-check")
	var out bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &out
	old := setProcessOwner(t, sidAdministrators)
	var once sync.Once
	restoreOwner := func() { once.Do(func() { setProcessOwner(t, old) }) }
	t.Cleanup(restoreOwner)
	restore := disableProcessPrivileges(t)
	err := cmd.Start()
	restore()
	restoreOwner()
	if err != nil {
		t.Fatalf("start the child: %v", err)
	}
	werr := cmd.Wait()
	var missing []string
	for _, name := range append([]string{"TestHelperOwnerpermChild"}, names...) {
		if !strings.Contains(out.String(), "--- PASS: "+name+" ") {
			missing = append(missing, name)
		}
	}
	if werr != nil || len(missing) > 0 {
		t.Errorf("with Administrators as the process default owner: exit %v; not passed: %v; the child's output:\n%s",
			werr, missing, out.String())
	}
}

// inspectOf is Inspect on an elevated step.
func inspectOf(t *testing.T, path string, opts ...Option) (Info, error) {
	t.Helper()
	var info Info
	var err error
	asElevated(t, func() { info, err = Inspect(path, opts...) })
	return info, err
}

// TestInspect_Forms (W7a): the owner, its name, the kind and the private
// form; nothing is written.
func TestInspect_Forms(t *testing.T) {
	base := tempBase(t)
	user := processUser(t)
	dir, file := filepath.Join(base, "priv"), filepath.Join(base, "priv", "s.json")
	plainDir, plainFile := filepath.Join(base, "plain"), filepath.Join(base, "plain.txt")
	asElevated(t, func() {
		requireNoErr(t, EnsureDir(dir))
		f, err := os.Create(file)
		requireNoErr(t, err)
		defer f.Close()
		requireNoErr(t, SecureFile(f))
		mkdir(t, plainDir)
		writeFile(t, plainFile)
	})
	n := countWrites(t)
	for _, c := range []struct {
		path  string
		isDir bool
		form  Form
	}{{dir, true, FormDir}, {file, false, FormFile}, {plainDir, true, FormNone}, {plainFile, false, FormNone}} {
		before := mustSDDL(t, c.path)
		info, err := inspectOf(t, c.path)
		if err != nil {
			t.Errorf("%s: %v", c.path, err)
			continue
		}
		if info.OwnerSID != user || !strings.Contains(info.OwnerName, `\`) || info.IsDir != c.isDir || info.Link ||
			info.Unreadable || info.Private != c.form || info.UID != -1 || info.Mode != 0 {
			t.Errorf("%s: Inspect = %+v; want owner %s with its name, IsDir %v, Private %d", c.path, info, user, c.isDir, c.form)
		}
		requireUnchanged(t, c.path, before)
	}
	if *n != 0 {
		t.Errorf("Inspect wrote %d time(s)", *n)
	}
}

// TestInspect_LinkNotFollowed (W7a): a junction to a private directory and
// a symlink to a private file are described themselves: Link set, the
// private form not reported.
func TestInspect_LinkNotFollowed(t *testing.T) {
	base := tempBase(t)
	dir, file := filepath.Join(base, "priv"), filepath.Join(base, "priv.json")
	asElevated(t, func() {
		requireNoErr(t, EnsureDir(dir))
		writeFile(t, file)
		f, err := os.OpenFile(file, os.O_RDWR, 0)
		requireNoErr(t, err)
		defer f.Close()
		requireNoErr(t, SecureFile(f))
	})
	junction, symlink := filepath.Join(base, "j"), filepath.Join(base, "l.json")
	makeJunction(t, junction, dir)
	if err := os.Symlink(file, symlink); err != nil {
		t.Fatalf("symlink: %v", err)
	}
	for _, c := range []struct {
		path  string
		isDir bool
	}{{junction, true}, {symlink, false}} {
		info, err := inspectOf(t, c.path)
		if err != nil || !info.Link || info.IsDir != c.isDir || info.Private != FormNone {
			t.Errorf("%s: Inspect = %+v, %v; want Link, IsDir %v, FormNone", c.path, info, err, c.isDir)
		}
	}
}

// mountPoint turns the empty directory link into a junction to target, in
// this process (FSCTL_SET_REPARSE_POINT with a mount point's reparse data),
// so the junction keeps the owner and DACL the directory had; mklink, a
// child process, would make it with the process default owner.
func mountPoint(t testing.TB, link, target string) {
	t.Helper()
	sub, err := syscall.UTF16FromString(`\??\` + target)
	if err != nil {
		t.Fatal(err)
	}
	prn, err := syscall.UTF16FromString(target)
	if err != nil {
		t.Fatal(err)
	}
	// REPARSE_DATA_BUFFER, MountPointReparseBuffer: the tag, the data's
	// length, a reserved word, the two names' offsets and lengths in bytes
	// (without their NULs), then both names, each NUL-terminated.
	names := append(append([]uint16{}, sub...), prn...)
	buf := make([]byte, 16+2*len(names))
	le := binary.LittleEndian
	le.PutUint32(buf[0:], 0xA0000003) // IO_REPARSE_TAG_MOUNT_POINT
	le.PutUint16(buf[4:], uint16(8+2*len(names)))
	le.PutUint16(buf[10:], uint16(2*(len(sub)-1)))
	le.PutUint16(buf[12:], uint16(2*len(sub)))
	le.PutUint16(buf[14:], uint16(2*(len(prn)-1)))
	for i, c := range names {
		le.PutUint16(buf[16+2*i:], c)
	}
	p, err := syscall.UTF16PtrFromString(link)
	if err != nil {
		t.Fatal(err)
	}
	h, err := syscall.CreateFile(p, syscall.GENERIC_WRITE, shareAll, nil, syscall.OPEN_EXISTING,
		fileFlagOpenReparsePoint|syscall.FILE_FLAG_BACKUP_SEMANTICS, 0)
	if err != nil {
		t.Fatalf("open %s to make it a junction: %v", link, err)
	}
	defer syscall.CloseHandle(h)
	const fsctlSetReparsePoint = 0x000900A4
	var n uint32
	if err := syscall.DeviceIoControl(h, fsctlSetReparsePoint, &buf[0], uint32(len(buf)), nil, 0, &n, nil); err != nil {
		t.Fatalf("make %s a junction to %s: %v", link, target, err)
	}
}

// selfOf is path's own owner and attributes, a reparse point not followed.
func selfOf(t testing.TB, path string) (owner string, attrs uint32) {
	t.Helper()
	h, err := openNoFollow(path, readControl|fileReadAttributes)
	if err != nil {
		t.Fatalf("open %s itself: %v", path, err)
	}
	defer syscall.CloseHandle(h)
	var fi syscall.ByHandleFileInformation
	if err := syscall.GetFileInformationByHandle(h, &fi); err != nil {
		t.Fatalf("read %s's attributes: %v", path, err)
	}
	d, err := readDescriptor(h)
	if err != nil {
		t.Fatalf("read %s's own descriptor: %v", path, err)
	}
	return d.owner, fi.FileAttributes
}

// TestInspect_Unreadable (W7b): under the harness token, gobble's locked
// directory, whose descriptor it cannot read, is Unreadable with its kind
// from the attributes, and no error; and a junction locked the same way is
// Unreadable with Link set from the parent's listing (pass 4).
func TestInspect_Unreadable(t *testing.T) {
	base := tempBase(t)
	dir := filepath.Join(base, "locked")
	asAdmins(t, func() { mkdir(t, dir) })
	mustApplySDDL(t, dir, gobbleForm)
	before := mustSDDL(t, dir)
	var info Info
	var err error
	asHarness(t, func() { info, err = Inspect(dir) })
	if err != nil || !info.Unreadable || !info.IsDir || info.Link || info.Private != FormNone || info.OwnerSID != "" {
		t.Errorf("Inspect = %+v, %v; want Unreadable, IsDir, no owner, no error", info, err)
	}
	requireUnchanged(t, dir, before)

	// The junction: a directory made as Administrators, given gobble's form
	// as the directory above, then made a junction in this process, so its
	// own descriptor is that form and the harness token cannot open it at
	// all; the fallback reads its attributes from the parent's listing.
	target, junction := filepath.Join(base, "target"), filepath.Join(base, "j")
	asElevated(t, func() { mkdir(t, target) })
	asAdmins(t, func() { mkdir(t, junction) })
	mustApplySDDL(t, junction, gobbleForm)
	asElevated(t, func() { mountPoint(t, junction, target) })
	var owner string
	var attrs uint32
	asElevated(t, func() { owner, attrs = selfOf(t, junction) })
	if owner != sidAdministrators || attrs&syscall.FILE_ATTRIBUTE_REPARSE_POINT == 0 {
		t.Fatalf("fixture: the junction itself is owned by %s, attributes %#x; want Administrators and a reparse point",
			owner, attrs)
	}
	targetBefore := mustSDDL(t, target)
	n := countWrites(t)
	var openErr error
	asHarness(t, func() {
		h, oerr := openNoFollow(junction, readControl|fileReadAttributes)
		if oerr == nil {
			_ = syscall.CloseHandle(h)
		}
		openErr = oerr
		info, err = Inspect(junction)
	})
	if !errors.Is(openErr, syscall.ERROR_ACCESS_DENIED) {
		t.Fatalf("fixture: the harness token's open of the junction = %v, want access denied, so the listing is read", openErr)
	}
	if err != nil || !info.Unreadable || !info.IsDir || !info.Link || info.Private != FormNone || info.OwnerSID != "" {
		t.Errorf("Inspect(junction) = %+v, %v; want Unreadable, IsDir, Link, no owner, no error", info, err)
	}
	requireUnchanged(t, target, targetBefore)
	if *n != 0 {
		t.Errorf("Inspect wrote %d time(s)", *n)
	}
}

// holdChild is the "hold" role: it opens args[0] sharing nothing, says
// "held", and keeps it open until its standard input closes.
func holdChild(t *testing.T, args []string) {
	p, err := syscall.UTF16PtrFromString(args[0])
	requireNoErr(t, err)
	h, err := syscall.CreateFile(p, syscall.GENERIC_READ|syscall.GENERIC_WRITE, 0, nil, syscall.OPEN_EXISTING,
		syscall.FILE_ATTRIBUTE_NORMAL, 0)
	if err != nil {
		t.Fatalf("hold %s: %v", args[0], err)
	}
	fmt.Println("held")
	_, _ = io.Copy(io.Discard, os.Stdin)
	_ = syscall.CloseHandle(h)
}

// TestInspect_HeldFile (W7d): a file another process holds open sharing
// nothing is inspected: Inspect asks no data access.
func TestInspect_HeldFile(t *testing.T) {
	file := filepath.Join(tempBase(t), "held.json")
	asElevated(t, func() { writeFile(t, file) })
	cmd := helperCommand(t, "hold", file)
	in, err := cmd.StdinPipe()
	requireNoErr(t, err)
	out, err := cmd.StdoutPipe()
	requireNoErr(t, err)
	requireNoErr(t, cmd.Start())
	defer func() { _ = in.Close(); _ = cmd.Wait() }()
	if !waitLine(out, "held") {
		t.Fatal("the child did not hold the file")
	}
	if f, err := os.Open(file); err == nil {
		f.Close()
		t.Fatal("fixture: a plain open succeeded, so the file is not held sharing nothing")
	}
	info, err := inspectOf(t, file)
	if err != nil || info.OwnerSID != processUser(t) || info.IsDir {
		t.Errorf("Inspect of a held file = %+v, %v; want its owner, no error", info, err)
	}
}

// waitLine reads r's lines until one equals want; false at the end.
func waitLine(r io.Reader, want string) bool {
	s := bufio.NewScanner(r)
	for s.Scan() {
		if strings.TrimSpace(s.Text()) == want {
			return true
		}
	}
	return false
}

var (
	tpSetFileInformationByHandle = syscall.NewLazyDLL("kernel32.dll").NewProc("SetFileInformationByHandle")
	tpReplaceFileW               = syscall.NewLazyDLL("kernel32.dll").NewProc("ReplaceFileW")
)

// posixRename renames from over to with FILE_RENAME_FLAG_POSIX_SEMANTICS
// and REPLACE_IF_EXISTS (FileRenameInfoEx).
func posixRename(from, to string) error {
	p, err := syscall.UTF16PtrFromString(from)
	if err != nil {
		return err
	}
	const deleteAccess = 0x00010000
	h, err := syscall.CreateFile(p, deleteAccess|syscall.SYNCHRONIZE, shareAll, nil, syscall.OPEN_EXISTING, 0, 0)
	if err != nil {
		return err
	}
	defer syscall.CloseHandle(h)
	name, err := syscall.UTF16FromString(to)
	if err != nil {
		return err
	}
	name = name[:len(name)-1]
	// FILE_RENAME_INFO: Flags (4), padding (4), RootDirectory (8),
	// FileNameLength (4), FileName.
	buf := make([]byte, 20+2*len(name)+2)
	*(*uint32)(unsafe.Pointer(&buf[0])) = 0x1 | 0x2
	*(*uint32)(unsafe.Pointer(&buf[16])) = uint32(2 * len(name))
	for i, c := range name {
		*(*uint16)(unsafe.Pointer(&buf[20+2*i])) = c
	}
	const fileRenameInfoEx = 22
	return callErr(tpSetFileInformationByHandle.Call(uintptr(h), fileRenameInfoEx, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf))))
}

// replaceFile replaces target with replacement (ReplaceFileW, no backup).
func replaceFile(target, replacement string) error {
	a, err := syscall.UTF16PtrFromString(target)
	if err != nil {
		return err
	}
	b, err := syscall.UTF16PtrFromString(replacement)
	if err != nil {
		return err
	}
	return callErr(tpReplaceFileW.Call(uintptr(unsafe.Pointer(a)), uintptr(unsafe.Pointer(b)), 0, 0, 0, 0))
}

// renameRetry is the package doc's bounded retry for os.Rename (W7e).
func renameRetry(tmp, name string) error {
	var err error
	for attempt, pause := 1, 10*time.Millisecond; ; attempt, pause = attempt+1, 2*pause {
		err = os.Rename(tmp, name)
		if err == nil || !errors.Is(err, fs.ErrPermission) || attempt == 5 {
			break
		}
		time.Sleep(pause)
	}
	return err
}

// TestInspect_DoesNotBlockReplace (W7d, W7e): while Inspect holds its
// handle, a POSIX-semantics rename over the file and ReplaceFileW succeed;
// os.Rename succeeds or matches fs.ErrPermission, and the package doc's
// retry succeeds once Inspect has returned.
func TestInspect_DoesNotBlockReplace(t *testing.T) {
	base := tempBase(t)
	t.Cleanup(func() { inspectHeld = nil })
	for _, leg := range []string{"posix-rename", "replacefile", "os-rename"} {
		t.Run(leg, func(t *testing.T) {
			target, repl := filepath.Join(base, leg+".json"), filepath.Join(base, leg+".new")
			var legErr error
			ran := false
			asElevated(t, func() {
				writeFile(t, target)
				if err := os.WriteFile(repl, []byte("new\n"), 0o600); err != nil {
					t.Fatal(err)
				}
				inspectHeld = func(string) {
					ran = true
					switch leg {
					case "posix-rename":
						legErr = posixRename(repl, target)
					case "replacefile":
						legErr = replaceFile(target, repl)
					default:
						legErr = os.Rename(repl, target)
					}
				}
				_, err := Inspect(target)
				inspectHeld = nil
				requireNoErr(t, err)
			})
			if !ran {
				t.Fatal("the seam did not run")
			}
			t.Logf("%s while Inspect held its handle: %v", leg, legErr)
			switch {
			case leg != "os-rename" && legErr != nil:
				t.Errorf("%s while Inspect held its handle: %v", leg, legErr)
			case leg == "os-rename" && legErr != nil && !errors.Is(legErr, fs.ErrPermission):
				t.Errorf("os.Rename while Inspect held its handle: %v, want success or fs.ErrPermission", legErr)
			case leg == "os-rename" && legErr != nil:
				if err := renameRetry(repl, target); err != nil {
					t.Errorf("the documented retry after Inspect returned: %v", err)
				}
			}
			if b, err := os.ReadFile(target); err != nil || string(b) != "new\n" {
				t.Errorf("%s: the target holds %q (%v), want the replacement", leg, b, err)
			}
		})
	}
}

// repairOf is Repair on an elevated step.
func repairOf(t *testing.T, path string, form Form, opts ...Option) error {
	t.Helper()
	var err error
	asElevated(t, func() { err = Repair(path, form, opts...) })
	return err
}

// TestRepair_DirElevated (W8a): FormDir on gobble's locked directory, owned
// by Administrators, and on a directory the user owns: owner the user, the
// directory form.
func TestRepair_DirElevated(t *testing.T) {
	base := tempBase(t)
	locked, mine := filepath.Join(base, "locked"), filepath.Join(base, "mine")
	asAdmins(t, func() { mkdir(t, locked) })
	mustApplySDDL(t, locked, gobbleForm)
	requireOwner(t, locked, sidAdministrators, "A1")
	asElevated(t, func() { mkdir(t, mine) })
	for _, d := range []string{locked, mine} {
		requireNoErr(t, repairOf(t, d, FormDir))
		assertForm(t, d, true, false)
	}
}

// TestRepair_FileElevated (W8b): FormFile on an Administrators-owned file:
// owner the user, the file form; the harness token then opens it.
func TestRepair_FileElevated(t *testing.T) {
	file := filepath.Join(tempBase(t), "adm.json")
	asAdmins(t, func() { writeFile(t, file) })
	requireOwner(t, file, sidAdministrators, "A1")
	requireNoErr(t, repairOf(t, file, FormFile))
	assertForm(t, file, false, false)
	asHarness(t, func() {
		if b, err := os.ReadFile(file); err != nil || string(b) != "x\n" {
			t.Errorf("harness read: %q, %v", b, err)
		}
	})
}

// privateDirWithAdminsChild makes base/name in the user-only directory form
// and, in it, an Administrators-owned file inheriting the user's entry.
func privateDirWithAdminsChild(t *testing.T, base, name string) (dir, child string) {
	t.Helper()
	dir, child = filepath.Join(base, name), filepath.Join(base, name, "adm.json")
	asElevated(t, func() { requireNoErr(t, EnsureDir(dir)) })
	asAdmins(t, func() { writeFile(t, child) })
	requireOwner(t, child, sidAdministrators, "A1")
	return dir, child
}

// daclOf is the DACL part of path's SDDL.
func daclOf(t *testing.T, path string) string {
	t.Helper()
	_, dacl, _ := strings.Cut(mustSDDL(t, path), "D:")
	return dacl
}

// TestRepair_OwnerOnly (W8c): FormNone on an entry whose DACL holds no
// OWNER RIGHTS entry: owner the user, the DACL unchanged.
func TestRepair_OwnerOnly(t *testing.T) {
	_, child := privateDirWithAdminsChild(t, tempBase(t), "d")
	before := daclOf(t, child)
	requireNoErr(t, repairOf(t, child, FormNone))
	requireOwner(t, child, processUser(t), "W8c")
	if after := daclOf(t, child); after != before {
		t.Errorf("the DACL changed: %q became %q", before, after)
	}
}

// TestRepair_OwnerOnlyWritesOwnerOnly (W8h): FormNone makes one write, of
// the owner only.
func TestRepair_OwnerOnlyWritesOwnerOnly(t *testing.T) {
	_, child := privateDirWithAdminsChild(t, tempBase(t), "d")
	var infos []uint32
	orig := setSecurity
	setSecurity = func(h syscall.Handle, objectType, info uint32, owner, group *syscall.SID, dacl, sacl *acl) error {
		infos = append(infos, info)
		return orig(h, objectType, info, owner, group, dacl, sacl)
	}
	t.Cleanup(func() { setSecurity = orig })
	requireNoErr(t, repairOf(t, child, FormNone))
	if len(infos) != 1 || infos[0] != ownerSecurityInformation {
		t.Errorf("writes' security information = %#x, want exactly one, %#x (the owner)", infos, ownerSecurityInformation)
	}
}

// harnessCanRead reports whether the harness token reads path.
func harnessCanRead(t *testing.T, path string) (ok bool, err error) {
	t.Helper()
	asHarness(t, func() {
		var b []byte
		b, err = os.ReadFile(path)
		ok = err == nil && string(b) == "x\n"
	})
	return ok, err
}

// TestRepair_AlwaysWrites (W8i): Repair writes once per call on a path
// already in its form, in each form; and the directory's write gives a
// child that still holds gobble 0.13.0's inherited OWNER RIGHTS entry the
// directory's entries, so the harness token opens it.
func TestRepair_AlwaysWrites(t *testing.T) {
	base := tempBase(t)
	user := processUser(t)
	dir, child := filepath.Join(base, "gobble"), filepath.Join(base, "gobble", "auth.json")
	asElevated(t, func() { mkdir(t, dir) })
	mustApplySDDL(t, dir, gobbleForm)
	asAdmins(t, func() { writeFile(t, child) })
	if s := mustSDDL(t, child); !strings.Contains(s, "ID;FA;;;OW)") {
		t.Fatalf("fixture: %s does not inherit OWNER RIGHTS: %q", child, s)
	}
	setDACLNoPropagation(t, dir, "D:P(A;OICI;FA;;;"+user+")(A;OICI;FA;;;SY)")
	if s := mustSDDL(t, child); !strings.Contains(s, "ID;FA;;;OW)") {
		t.Fatalf("fixture: the directory's write reached %s: %q", child, s)
	}
	if info, err := inspectOf(t, dir, WithSystem()); err != nil || info.Private != FormDir {
		t.Fatalf("fixture: %s is not converged in the SYSTEM form: %+v, %v; SDDL %q", dir, info, err, mustSDDL(t, dir))
	}
	if ok, _ := harnessCanRead(t, child); ok {
		t.Fatal("fixture: the harness token reads the child before the repair")
	}
	n := countWrites(t)
	requireNoErr(t, repairOf(t, dir, FormDir, WithSystem()))
	if *n != 1 {
		t.Errorf("Repair(FormDir) on a converged directory wrote %d time(s), want 1", *n)
	}
	if ok, err := harnessCanRead(t, child); !ok {
		t.Errorf("after Repair(FormDir) the harness token cannot read the child: %v; SDDL %q", err, mustSDDL(t, child))
	}
	file := filepath.Join(dir, "s.json")
	asElevated(t, func() {
		f, err := os.Create(file)
		requireNoErr(t, err)
		defer f.Close()
		requireNoErr(t, SecureFile(f))
	})
	for _, c := range []struct {
		path string
		form Form
		opts []Option
	}{{dir, FormDir, []Option{WithSystem()}}, {file, FormFile, nil}, {file, FormNone, nil}} {
		*n = 0
		requireNoErr(t, repairOf(t, c.path, c.form, c.opts...))
		if *n != 1 {
			t.Errorf("Repair(%s, %d) on a path in its form wrote %d time(s), want 1", c.path, c.form, *n)
		}
	}
}

// TestRepair_DocumentedOrder (W8j): gobble's case i6 layout, repaired in
// the order Repair's doc names, opens under the harness token; a second
// copy repaired in the reverse order, the control, leaves the child denied.
func TestRepair_DocumentedOrder(t *testing.T) {
	base := tempBase(t)
	dirFirst := docSaysDirFirst(repairDocOrder(t))
	layout := func(name string) (dir, child string) {
		dir, child = filepath.Join(base, name), filepath.Join(base, name, "auth.json")
		asAdmins(t, func() { mkdir(t, dir) })
		mustApplySDDL(t, dir, gobbleForm)
		asAdmins(t, func() { writeFile(t, child) })
		requireOwner(t, child, sidAdministrators, "A1")
		return dir, child
	}
	repairIn := func(dir, child string, dirFirst bool) {
		steps := []func() error{
			func() error { return Repair(dir, FormDir, WithSystem()) },
			func() error { return Repair(child, FormNone, WithSystem()) },
		}
		if !dirFirst {
			steps[0], steps[1] = steps[1], steps[0]
		}
		asElevated(t, func() {
			for _, s := range steps {
				requireNoErr(t, s())
			}
		})
	}
	dir, child := layout("documented")
	repairIn(dir, child, dirFirst)
	cdir, cchild := layout("control")
	repairIn(cdir, cchild, !dirFirst)
	if ok, err := harnessCanRead(t, child); !ok {
		t.Errorf("repaired in the doc's order (directory first: %v), the harness token is denied the child: %v; SDDL %q",
			dirFirst, err, mustSDDL(t, child))
	}
	if ok, _ := harnessCanRead(t, cchild); ok {
		t.Errorf("control: the order opposite the doc's (directory first: %v) left the child readable, so case i6 was not "+
			"made; SDDL %q", !dirFirst, mustSDDL(t, cchild))
	}
}

// TestRepair_Refusals (W8d): a link, a kind the form is not for and another
// owner are refused, and nothing is written.
func TestRepair_Refusals(t *testing.T) {
	base := tempBase(t)
	target, file := filepath.Join(base, "target"), filepath.Join(base, "f.json")
	asElevated(t, func() {
		mkdir(t, target)
		writeFile(t, file)
	})
	junction, symlink := filepath.Join(base, "j"), filepath.Join(base, "l.json")
	makeJunction(t, junction, target)
	if err := os.Symlink(file, symlink); err != nil {
		t.Fatalf("symlink: %v", err)
	}
	theirs := filepath.Join(base, "theirs")
	mkdir(t, theirs)
	setOwnerInChild(t, theirs, sidLocalService)
	beforeTarget, beforeFile, beforeTheirs := mustSDDL(t, target), mustSDDL(t, file), mustSDDL(t, theirs)
	n := countWrites(t)
	for _, c := range []struct {
		path string
		form Form
		want error
	}{
		{junction, FormDir, ErrLink}, {junction, FormNone, ErrLink}, {symlink, FormFile, ErrLink},
		{file, FormDir, ErrWrongKind}, {target, FormFile, ErrWrongKind},
	} {
		requirePathErr(t, repairOf(t, c.path, c.form), "Repair", c.path, c.want)
	}
	for _, f := range []Form{FormDir, FormNone} {
		err := repairOf(t, theirs, f)
		requirePathErr(t, err, "Repair", theirs, nil)
		var fe *ForeignOwnerError
		if !errors.As(err, &fe) || fe.Owner.SID != sidLocalService {
			t.Errorf("Repair(theirs, %d) = %v, want a *ForeignOwnerError for LOCAL SERVICE", f, err)
		}
	}
	if *n != 0 {
		t.Errorf("refusals wrote %d time(s)", *n)
	}
	requireUnchanged(t, target, beforeTarget)
	requireUnchanged(t, file, beforeFile)
	requireUnchanged(t, theirs, beforeTheirs)
}

// TestRepair_NeedsPrivilegeRefused (W8e): an Administrators-owned file whose
// DACL grants only SYSTEM is refused with access denied, elevated with
// every privilege disabled and under the harness token alike.
func TestRepair_NeedsPrivilegeRefused(t *testing.T) {
	file := filepath.Join(tempBase(t), "sys.json")
	asAdmins(t, func() { writeFile(t, file) })
	mustApplySDDL(t, file, "D:P(A;;FA;;;SY)")
	before := mustSDDL(t, file)
	elevErr := repairOf(t, file, FormFile)
	var harnErr error
	asHarness(t, func() { harnErr = Repair(file, FormFile) })
	for who, err := range map[string]error{"elevated": elevErr, "harness": harnErr} {
		requirePathErr(t, err, "Repair", file, fs.ErrPermission)
		if !errors.Is(err, syscall.ERROR_ACCESS_DENIED) {
			t.Errorf("%s: %v, want ERROR_ACCESS_DENIED", who, err)
		}
	}
	requireUnchanged(t, file, before)
}

// TestRepair_HarnessWhenAllowed (W8f): under the harness token an
// Administrators-owned directory whose inherited entry grants the user
// WRITE_OWNER is repaired.
func TestRepair_HarnessWhenAllowed(t *testing.T) {
	parent := filepath.Join(tempBase(t), "parent")
	mkdir(t, parent)
	mustApplySDDL(t, parent, "D:P(A;OICI;FA;;;"+processUser(t)+")(A;OICI;FA;;;SY)(A;OICI;FA;;;BA)")
	dir := filepath.Join(parent, "admins")
	asAdmins(t, func() { mkdir(t, dir) })
	requireOwner(t, dir, sidAdministrators, "A1")
	if s := mustSDDL(t, dir); !inheritsFullAccess(t, s, processUser(t)) {
		t.Fatalf("fixture: %s does not inherit the user's full access: %q", dir, s)
	}
	asHarness(t, func() { requireNoErr(t, Repair(dir, FormDir)) })
	assertForm(t, dir, true, false)
}

// TestRepair_UnreadableAndAbsent (W8g): a descriptor the harness token
// cannot read is access denied, an absent path fs.ErrNotExist; nothing is
// written.
func TestRepair_UnreadableAndAbsent(t *testing.T) {
	base := tempBase(t)
	locked := filepath.Join(base, "locked")
	asAdmins(t, func() { mkdir(t, locked) })
	mustApplySDDL(t, locked, gobbleForm)
	before := mustSDDL(t, locked)
	var err error
	asHarness(t, func() { err = Repair(locked, FormDir) })
	requirePathErr(t, err, "Repair", locked, fs.ErrPermission)
	requireUnchanged(t, locked, before)
	absent := filepath.Join(base, "absent")
	requirePathErr(t, repairOf(t, absent, FormFile), "Repair", absent, fs.ErrNotExist)
}

// TestRepair_TakeoverRefusesLinkedParent (W4c, Repair's share): an
// Administrators-owned directory or file reached through a junction is
// refused with ErrLink naming the junction, and not written.
func TestRepair_TakeoverRefusesLinkedParent(t *testing.T) {
	real, junction := linkedParent(t, tempBase(t))
	leaf, file := filepath.Join(real, "leaf"), filepath.Join(real, "f.json")
	asAdmins(t, func() {
		mkdir(t, leaf)
		writeFile(t, file)
	})
	requireOwner(t, leaf, sidAdministrators, "A1")
	requireOwner(t, file, sidAdministrators, "A1")
	beforeLeaf, beforeFile := mustSDDL(t, leaf), mustSDDL(t, file)
	requirePathErr(t, repairOf(t, filepath.Join(junction, "leaf"), FormDir), "Repair", junction, ErrLink)
	requirePathErr(t, repairOf(t, filepath.Join(junction, "f.json"), FormFile), "Repair", junction, ErrLink)
	requireUnchanged(t, leaf, beforeLeaf)
	requireUnchanged(t, file, beforeFile)
}

// TestRepair_RefusesHardLinkedAdministratorsFile (W4h, every form): an
// Administrators-owned file with a second hard link is refused by every
// form, FormFile and FormNone with ErrLink naming it, FormDir with
// ErrWrongKind, and not written.
func TestRepair_RefusesHardLinkedAdministratorsFile(t *testing.T) {
	base := tempBase(t)
	adm, link := filepath.Join(base, "adm.txt"), filepath.Join(base, "adm-link.txt")
	asAdmins(t, func() {
		writeFile(t, adm)
		if err := os.Link(adm, link); err != nil {
			t.Fatalf("link: %v", err)
		}
	})
	requireOwner(t, link, sidAdministrators, "A1")
	before := mustSDDL(t, link)
	for _, c := range []struct {
		form Form
		want error
	}{{FormFile, ErrLink}, {FormNone, ErrLink}, {FormDir, ErrWrongKind}} {
		requirePathErr(t, repairOf(t, link, c.form), "Repair", link, c.want)
		requireUnchanged(t, link, before)
	}
}

// TestWithSystem_InspectAndRepair (W19, W20: Inspect's and Repair's legs):
// with WithSystem, Inspect reports the SYSTEM forms and Repair writes them;
// without it, Inspect reports FormNone for a path in the SYSTEM form.
func TestWithSystem_InspectAndRepair(t *testing.T) {
	base := tempBase(t)
	dir, file := filepath.Join(base, "gobble"), filepath.Join(base, "gobble", "auth.json")
	asElevated(t, func() {
		mkdir(t, dir)
		writeFile(t, file)
	})
	requireNoErr(t, repairOf(t, dir, FormDir, WithSystem()))
	requireNoErr(t, repairOf(t, file, FormFile, WithSystem()))
	assertForm(t, dir, true, true)
	assertForm(t, file, false, true)
	for _, c := range []struct {
		path string
		form Form
	}{{dir, FormDir}, {file, FormFile}} {
		with, err := inspectOf(t, c.path, WithSystem())
		if err != nil || with.Private != c.form {
			t.Errorf("W19: Inspect(%s, WithSystem()) = %+v, %v; want Private %d", c.path, with, err, c.form)
		}
		without, err := inspectOf(t, c.path)
		if err != nil || without.Private != FormNone {
			t.Errorf("W20: Inspect(%s) without the option = %+v, %v; want FormNone", c.path, without, err)
		}
	}
}

// reader is W11's harness-token child: it reads a path's descriptor by
// name on each request, one at a time.
type reader struct {
	mu  sync.Mutex
	in  io.WriteCloser
	out *bufio.Reader
}

// read asks the child for path's SDDL: "ok <sddl>" or "err <error>".
func (r *reader) read(t *testing.T, path string) string {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, err := fmt.Fprintf(r.in, "r %s\n", path); err != nil {
		t.Errorf("reader: send: %v", err)
		return "err send"
	}
	for {
		line, err := r.out.ReadString('\n')
		if err != nil {
			t.Errorf("reader: receive: %v", err)
			return "err receive"
		}
		if line = strings.TrimRight(line, "\r\n"); strings.HasPrefix(line, "ok ") || strings.HasPrefix(line, "err ") {
			return line
		}
	}
}

// readerChild is the "reader" role: for each "r <path>" line on its input
// it prints the path's SDDL read by name, or the error.
func readerChild(t *testing.T, _ []string) {
	s := bufio.NewScanner(os.Stdin)
	for s.Scan() {
		path, ok := strings.CutPrefix(s.Text(), "r ")
		if !ok {
			continue
		}
		if sddl, err := sddlOfPath(path); err != nil {
			fmt.Printf("err %v\n", err)
		} else {
			fmt.Printf("ok %s\n", sddl)
		}
	}
}

// startReader starts the reader child under the harness token as its
// primary token.
func startReader(t *testing.T) *reader {
	t.Helper()
	cmd := helperCommand(t, "reader")
	cmd.SysProcAttr = &syscall.SysProcAttr{Token: restrictedToken(t, tokenTypePrimary)}
	in, err := cmd.StdinPipe()
	requireNoErr(t, err)
	out, err := cmd.StdoutPipe()
	requireNoErr(t, err)
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		t.Fatalf("start the harness reader: %v", err)
	}
	t.Cleanup(func() { _ = in.Close(); _ = cmd.Wait() })
	return &reader{in: in, out: bufio.NewReader(out)}
}

// TestEnsureDir_ElevatedAndFilteredConcurrent (W11): while an elevated step
// secures a directory and then a file in it, a harness-token child process
// reading their descriptors sees only the form each started from or the
// private one (an access denied is allowed); the end state is the private
// form. After each write the parent asks the child to read before going
// on, so a write in two halves would be seen between them every time.
func TestEnsureDir_ElevatedAndFilteredConcurrent(t *testing.T) {
	base := tempBase(t)
	dir, file := filepath.Join(base, "tokens"), filepath.Join(base, "tokens", "s.json")
	asElevated(t, func() {
		mkdir(t, dir)
		writeFile(t, file)
	})
	r := startReader(t)
	for _, c := range []struct {
		path   string
		isDir  bool
		secure func() error
	}{
		{dir, true, func() error { return EnsureDir(dir) }},
		{file, false, func() error {
			f, err := os.OpenFile(file, os.O_RDWR, 0)
			if err != nil {
				return err
			}
			defer f.Close()
			return SecureFile(f)
		}},
	} {
		start := r.read(t, c.path)
		if !strings.HasPrefix(start, "ok ") {
			t.Fatalf("the harness child cannot read %s before the call: %s", c.path, start)
		}
		var mu sync.Mutex
		var seen []string
		record := func() {
			s := r.read(t, c.path)
			mu.Lock()
			seen = append(seen, s)
			mu.Unlock()
		}
		orig := setSecurity
		setSecurity = func(h syscall.Handle, objectType, info uint32, owner, group *syscall.SID, dacl, sacl *acl) error {
			err := orig(h, objectType, info, owner, group, dacl, sacl)
			record()
			return err
		}
		stop := make(chan struct{})
		var wg sync.WaitGroup
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				select {
				case <-stop:
					return
				default:
					record()
				}
			}
		}()
		var err error
		asElevated(t, func() { err = c.secure() })
		close(stop)
		wg.Wait()
		setSecurity = orig
		if err != nil {
			t.Fatalf("%s: %v", c.path, err)
		}
		assertForm(t, c.path, c.isDir, false)
		final := r.read(t, c.path)
		for _, s := range seen {
			if s != start && s != final && !strings.Contains(s, "Access is denied") {
				t.Errorf("%s: the harness child saw %q, neither the starting form %q nor the private one %q", c.path, s, start, final)
			}
		}
	}
}
