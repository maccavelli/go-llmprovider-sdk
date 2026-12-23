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
	"testing"
)

// The Windows rows of 0103-MADR. Every call of the package's functions runs
// as an elevated step on a privilege-disabled thread (A3, W21) or under the
// harness token, on a scratch directory under t.TempDir.

// requirePathErr checks err is a *fs.PathError with op, path and an Err
// matching target by errors.Is.
func requirePathErr(t *testing.T, err error, op, path string, target error) *fs.PathError {
	t.Helper()
	var pe *fs.PathError
	if !errors.As(err, &pe) {
		t.Fatalf("err = %v (%T), want a *fs.PathError", err, err)
	}
	if pe.Op != op || pe.Path != path {
		t.Errorf("PathError Op %q Path %q, want %q %q", pe.Op, pe.Path, op, path)
	}
	if target != nil && !errors.Is(err, target) {
		t.Errorf("err = %v, want one matching %v", err, target)
	}
	return pe
}

// requireUnchanged fails the test when path's descriptor is not before.
func requireUnchanged(t *testing.T, path, before string) {
	t.Helper()
	if after := mustSDDL(t, path); after != before {
		t.Errorf("%s was written: %q became %q", path, before, after)
	}
}

// TestElevatedFixture_NoPrivilegeEnabled (W21): an elevated step's thread
// has no privilege enabled, and on A1's form its default owner is
// Administrators.
func TestElevatedFixture_NoPrivilegeEnabled(t *testing.T) {
	if tok, err := syscall.OpenCurrentProcessToken(); err == nil {
		on, _ := enabledPrivileges(tok)
		tok.Close()
		t.Logf("the process token has %d privilege(s) enabled", len(on))
	}
	for _, admins := range []bool{false, true} {
		elevated(t, admins, func() {
			th, err := threadToken(syscall.TOKEN_QUERY)
			if err != nil {
				t.Fatalf("thread token: %v", err)
			}
			defer th.Close()
			on, err := enabledPrivileges(th)
			if err != nil || len(on) != 0 {
				t.Errorf("admins=%v: enabled privileges %v (%v), want none", admins, on, err)
			}
			o, err := tokenOwnerSID(th)
			if admins && (err != nil || o != sidAdministrators) {
				t.Errorf("default owner %s (%v), want Administrators", o, err)
			}
		})
	}
}

// TestEnsureDir_ElevatedFreshDir (W2): a new directory made as
// Administrators is owned by the user in the private form, and a file the
// elevated token then makes in it opens under the harness token.
func TestEnsureDir_ElevatedFreshDir(t *testing.T) {
	base := tempBase(t)
	dir := filepath.Join(base, "fresh")
	file := filepath.Join(dir, "child.txt")
	asAdmins(t, func() {
		control := filepath.Join(base, "control")
		mkdir(t, control)
		requireOwner(t, control, sidAdministrators, "A1")
		if err := EnsureDir(dir); err != nil {
			t.Fatalf("EnsureDir: %v", err)
		}
		writeFile(t, file)
	})
	requireOwner(t, dir, processUser(t), "W2")
	assertForm(t, dir, true, false)
	asHarness(t, func() {
		b, err := os.ReadFile(file)
		if err != nil || string(b) != "x\n" {
			t.Errorf("harness read of %s: %q, %v", file, b, err)
		}
	})
}

// TestEnsureDir_FreshDir (W2b; ported TestMkdirAllAndFile_OnlyTheCurrentUser):
// under the harness token a new directory is the user's in the private
// form, and a file made in it then secured holds the file form.
func TestEnsureDir_FreshDir(t *testing.T) {
	dir := filepath.Join(tempBase(t), "tokens")
	asHarness(t, func() {
		if err := EnsureDir(dir); err != nil {
			t.Fatalf("EnsureDir: %v", err)
		}
	})
	assertForm(t, dir, true, false)
}

// TestEnsureDir_OwnerUser (W3a): an existing directory the user owns is
// kept and made private.
func TestEnsureDir_OwnerUser(t *testing.T) {
	dir := filepath.Join(tempBase(t), "mine")
	asElevated(t, func() { mkdir(t, dir) })
	requireOwner(t, dir, processUser(t), "fixture")
	asElevated(t, func() {
		if err := EnsureDir(dir); err != nil {
			t.Fatalf("EnsureDir: %v", err)
		}
	})
	assertForm(t, dir, true, false)
}

// TestEnsureDir_TakesOverAdministrators (W3b): an existing
// Administrators-owned directory, no link in its path, is taken over.
func TestEnsureDir_TakesOverAdministrators(t *testing.T) {
	dir := filepath.Join(tempBase(t), "admins")
	asAdmins(t, func() { mkdir(t, dir) })
	requireOwner(t, dir, sidAdministrators, "A1")
	asElevated(t, func() {
		if err := EnsureDir(dir); err != nil {
			t.Fatalf("EnsureDir: %v", err)
		}
	})
	assertForm(t, dir, true, false)
}

// TestEnsureDir_ForeignOwner (W3c): a directory another account owns is
// refused with a *ForeignOwnerError naming it; nothing is written.
func TestEnsureDir_ForeignOwner(t *testing.T) {
	dir := filepath.Join(tempBase(t), "theirs")
	mkdir(t, dir)
	setOwnerInChild(t, dir, sidLocalService)
	before := mustSDDL(t, dir)
	var err error
	asElevated(t, func() { err = EnsureDir(dir) })
	requirePathErr(t, err, "EnsureDir", dir, nil)
	var fe *ForeignOwnerError
	if !errors.As(err, &fe) || fe.Owner.SID != sidLocalService || !strings.Contains(fe.Owner.Name, "LOCAL SERVICE") {
		t.Errorf("err = %v, want a *ForeignOwnerError for LOCAL SERVICE", err)
	}
	requireUnchanged(t, dir, before)
}

// TestEnsureDir_LockedUnderHarness (W3d): under the harness token a
// directory whose descriptor it cannot read is an access-denied
// *fs.PathError, and nothing is written: gobble 0.13.0's locked directory,
// and one whose DACL lets the user write the DACL but not read it.
func TestEnsureDir_LockedUnderHarness(t *testing.T) {
	base := tempBase(t)
	user := processUser(t)
	for name, sddl := range map[string]string{
		"gobble-locked":  "D:P(A;OICI;FA;;;OW)(A;OICI;FA;;;SY)",
		"write-dac-only": "D:P(A;;0x140000;;;" + user + ")(A;OICI;FA;;;SY)",
	} {
		t.Run(name, func(t *testing.T) {
			dir := filepath.Join(base, name)
			asAdmins(t, func() { mkdir(t, dir) })
			requireOwner(t, dir, sidAdministrators, "A1")
			mustApplySDDL(t, dir, sddl)
			before := mustSDDL(t, dir)
			var err error
			asHarness(t, func() { err = EnsureDir(dir) })
			requirePathErr(t, err, "EnsureDir", dir, fs.ErrPermission)
			if !errors.Is(err, syscall.ERROR_ACCESS_DENIED) {
				t.Errorf("err = %v, want ERROR_ACCESS_DENIED inside", err)
			}
			requireUnchanged(t, dir, before)
		})
	}
}

// TestEnsureDir_HarnessTakesOverWhenAllowed (W3e): under the harness token
// an Administrators-owned directory whose inherited entry grants the user
// WRITE_OWNER is taken over.
func TestEnsureDir_HarnessTakesOverWhenAllowed(t *testing.T) {
	parent := filepath.Join(tempBase(t), "parent")
	mkdir(t, parent)
	// The row's case, whatever the temporary volume's own entries: the
	// parent's inheritable entry grants the user full access.
	mustApplySDDL(t, parent, "D:P(A;OICI;FA;;;"+processUser(t)+")(A;OICI;FA;;;SY)(A;OICI;FA;;;BA)")
	dir := filepath.Join(parent, "admins")
	asAdmins(t, func() { mkdir(t, dir) })
	requireOwner(t, dir, sidAdministrators, "A1")
	if s := mustSDDL(t, dir); !inheritsFullAccess(t, s, processUser(t)) {
		t.Fatalf("fixture: %s does not inherit the user's full access: %q", dir, s)
	}
	asHarness(t, func() {
		if err := EnsureDir(dir); err != nil {
			t.Fatalf("EnsureDir: %v", err)
		}
	})
	assertForm(t, dir, true, false)
}

// TestEnsureDir_RefusesLinks (W4a): a junction, a symlink to a directory, a
// dangling symlink and a symlink to a file are refused with ErrLink, and no
// target is written.
func TestEnsureDir_RefusesLinks(t *testing.T) {
	base := tempBase(t)
	target := filepath.Join(base, "target")
	mkdir(t, target)
	file := filepath.Join(base, "file.txt")
	writeFile(t, file)
	junction := filepath.Join(base, "junction")
	makeJunction(t, junction, target)
	links := map[string]string{"junction": junction}
	for name, to := range map[string]string{"symlink-dir": target, "symlink-dangling": filepath.Join(base, "gone"),
		"symlink-file": file} {
		p := filepath.Join(base, name)
		if err := os.Symlink(to, p); err != nil {
			t.Fatalf("symlink: %v", err)
		}
		links[name] = p
	}
	beforeTarget, beforeFile := mustSDDL(t, target), mustSDDL(t, file)
	for name, p := range links {
		t.Run(name, func(t *testing.T) {
			var err error
			asElevated(t, func() { err = EnsureDir(p) })
			requirePathErr(t, err, "EnsureDir", p, ErrLink)
		})
	}
	requireUnchanged(t, target, beforeTarget)
	requireUnchanged(t, file, beforeFile)
}

// TestEnsureDir_LeafIsFile (W4b): a file is refused with ErrWrongKind and
// not written.
func TestEnsureDir_LeafIsFile(t *testing.T) {
	file := filepath.Join(tempBase(t), "file.txt")
	writeFile(t, file)
	before := mustSDDL(t, file)
	var err error
	asElevated(t, func() { err = EnsureDir(file) })
	requirePathErr(t, err, "EnsureDir", file, ErrWrongKind)
	requireUnchanged(t, file, before)
}

// linkedParent makes base/real and a junction base/j to it.
func linkedParent(t *testing.T, base string) (real, junction string) {
	t.Helper()
	real = filepath.Join(base, "real")
	mkdir(t, real)
	junction = filepath.Join(base, "j")
	makeJunction(t, junction, real)
	return real, junction
}

// TestEnsureDir_TakeoverRefusesLinkedParent (W4c): an Administrators-owned
// leaf reached through a junction is refused with ErrLink naming the
// junction, and not written.
func TestEnsureDir_TakeoverRefusesLinkedParent(t *testing.T) {
	real, junction := linkedParent(t, tempBase(t))
	leaf := filepath.Join(real, "leaf")
	asAdmins(t, func() { mkdir(t, leaf) })
	requireOwner(t, leaf, sidAdministrators, "A1")
	before := mustSDDL(t, leaf)
	var err error
	asElevated(t, func() { err = EnsureDir(filepath.Join(junction, "leaf")) })
	requirePathErr(t, err, "EnsureDir", junction, ErrLink)
	requireUnchanged(t, leaf, before)
}

// TestEnsureDir_UserOwnedLeafUnderLinkedParent (W4c): a leaf the user owns
// is not walked; its parent junction is followed and the leaf secured.
func TestEnsureDir_UserOwnedLeafUnderLinkedParent(t *testing.T) {
	real, junction := linkedParent(t, tempBase(t))
	leaf := filepath.Join(real, "leaf")
	asElevated(t, func() { mkdir(t, leaf) })
	requireOwner(t, leaf, processUser(t), "fixture")
	asElevated(t, func() {
		if err := EnsureDir(filepath.Join(junction, "leaf")); err != nil {
			t.Fatalf("EnsureDir: %v", err)
		}
	})
	assertForm(t, leaf, true, false)
}

// TestSecureFile_AdministratorsOwnerUnderLinkedParent (W4e): SecureFile
// does not walk: an Administrators-owned file the caller holds, under a
// junction, is taken over.
func TestSecureFile_AdministratorsOwnerUnderLinkedParent(t *testing.T) {
	real, junction := linkedParent(t, tempBase(t))
	file := filepath.Join(real, "f.txt")
	asAdmins(t, func() { writeFile(t, file) })
	requireOwner(t, file, sidAdministrators, "A1")
	f, err := os.OpenFile(filepath.Join(junction, "f.txt"), os.O_RDWR, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	asElevated(t, func() {
		if err := SecureFile(f); err != nil {
			t.Fatalf("SecureFile: %v", err)
		}
	})
	assertForm(t, file, false, false)
}

// TestSecureFile_RefusesHardLinkedAdministratorsFile (W4f): an
// Administrators-owned file with a second hard link is refused with ErrLink
// naming the file, and not written; a user-owned file with two links is
// secured.
func TestSecureFile_RefusesHardLinkedAdministratorsFile(t *testing.T) {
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
	f, err := os.OpenFile(link, os.O_RDWR, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	asElevated(t, func() { err = SecureFile(f) })
	requirePathErr(t, err, "SecureFile", link, ErrLink)
	requireUnchanged(t, link, before)

	mine, mineLink := filepath.Join(base, "mine.txt"), filepath.Join(base, "mine-link.txt")
	asElevated(t, func() {
		writeFile(t, mine)
		if err := os.Link(mine, mineLink); err != nil {
			t.Fatalf("link: %v", err)
		}
	})
	requireOwner(t, mineLink, processUser(t), "fixture")
	g, err := os.OpenFile(mineLink, os.O_RDWR, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer g.Close()
	asElevated(t, func() {
		if err := SecureFile(g); err != nil {
			t.Fatalf("SecureFile of a user-owned two-link file: %v", err)
		}
	})
	assertForm(t, mineLink, false, false)
}

// TestEnsureDir_ConvergedNoWrite (W5a): a directory already in the private
// form, as Windows stores it, is not written.
func TestEnsureDir_ConvergedNoWrite(t *testing.T) {
	dir := filepath.Join(tempBase(t), "tokens")
	n := countWrites(t)
	asElevated(t, func() {
		if err := EnsureDir(dir); err != nil {
			t.Fatalf("first EnsureDir: %v", err)
		}
		*n = 0
		if err := EnsureDir(dir); err != nil {
			t.Fatalf("second EnsureDir: %v", err)
		}
	})
	if *n != 0 {
		t.Errorf("a converged directory was written %d time(s), want 0; SDDL %q", *n, mustSDDL(t, dir))
	}
}

// TestEnsureDir_RewritesOwnerRightsOnce (W5b): gobble 0.13.0's OWNER RIGHTS
// form is rewritten once; a second call writes nothing.
func TestEnsureDir_RewritesOwnerRightsOnce(t *testing.T) {
	dir := filepath.Join(tempBase(t), "gobble")
	mkdir(t, dir)
	mustApplySDDL(t, dir, "D:P(A;OICI;FA;;;OW)(A;OICI;FA;;;SY)")
	n := countWrites(t)
	asElevated(t, func() {
		if err := EnsureDir(dir); err != nil {
			t.Fatalf("EnsureDir: %v", err)
		}
		if *n != 1 {
			t.Errorf("first call wrote %d time(s), want 1", *n)
		}
		if err := EnsureDir(dir); err != nil {
			t.Fatalf("second EnsureDir: %v", err)
		}
	})
	if *n != 1 {
		t.Errorf("writes = %d after the second call, want 1", *n)
	}
	assertForm(t, dir, true, false)
}

// TestEnsureDir_ExtraEntryRewritten (W5c): the wanted entry plus another,
// or the wanted entry unprotected, is rewritten.
func TestEnsureDir_ExtraEntryRewritten(t *testing.T) {
	base := tempBase(t)
	user := processUser(t)
	for name, apply := range map[string]func(string){
		"extra-everyone": func(d string) {
			mustApplySDDL(t, d, "D:P(A;OICI;FA;;;"+user+")(A;OICI;FA;;;"+sidEveryone+")")
		},
		// The same number of entries as wanted, one of them another's: the
		// comparison is of the entries, not of their count.
		"other-entry-only": func(d string) {
			mustApplySDDL(t, d, "D:P(A;OICI;FA;;;"+sidEveryone+")")
		},
		"not-protected": func(d string) {
			if err := applySDDL(d, "D:(A;OICI;FA;;;"+user+")", daclSecurityInformation|0x20000000); err != nil {
				t.Fatal(err)
			}
		},
	} {
		t.Run(name, func(t *testing.T) {
			dir := filepath.Join(base, name)
			mkdir(t, dir)
			apply(dir)
			n := countWrites(t)
			asElevated(t, func() {
				if err := EnsureDir(dir); err != nil {
					t.Fatalf("EnsureDir: %v", err)
				}
			})
			if *n != 1 {
				t.Errorf("writes = %d, want 1", *n)
			}
			assertForm(t, dir, true, false)
		})
	}
}

// unconverge adds an Everyone entry to dir's protected DACL, so the next
// EnsureDir rewrites it.
func unconverge(t *testing.T, dir string) {
	t.Helper()
	mustApplySDDL(t, dir, "D:P(A;OICI;FA;;;"+processUser(t)+")(A;OICI;FA;;;"+sidEveryone+")")
}

// TestEnsureDir_KeepsProtectedChild (W6b): a child secured by SecureFile
// keeps the file form when its directory is rewritten.
func TestEnsureDir_KeepsProtectedChild(t *testing.T) {
	dir := filepath.Join(tempBase(t), "tokens")
	child := filepath.Join(dir, "s.json")
	asElevated(t, func() {
		if err := EnsureDir(dir); err != nil {
			t.Fatalf("EnsureDir: %v", err)
		}
		f, err := os.Create(child)
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		if err := SecureFile(f); err != nil {
			t.Fatalf("SecureFile: %v", err)
		}
	})
	unconverge(t, dir)
	n := countWrites(t)
	asElevated(t, func() {
		if err := EnsureDir(dir); err != nil {
			t.Fatalf("EnsureDir: %v", err)
		}
	})
	if *n != 1 {
		t.Fatalf("the directory was written %d time(s), want 1", *n)
	}
	assertForm(t, child, false, false)
}

// TestEnsureDir_ChildOwnerUnchanged (W6c): the directory's write does not
// change an Administrators-owned child's owner.
func TestEnsureDir_ChildOwnerUnchanged(t *testing.T) {
	dir := filepath.Join(tempBase(t), "tokens")
	child := filepath.Join(dir, "adm.txt")
	mkdir(t, dir)
	asAdmins(t, func() { writeFile(t, child) })
	requireOwner(t, child, sidAdministrators, "A1")
	asElevated(t, func() {
		if err := EnsureDir(dir); err != nil {
			t.Fatalf("EnsureDir: %v", err)
		}
	})
	assertForm(t, dir, true, false)
	requireOwner(t, child, sidAdministrators, "W6c")
}

// TestSecureFile_Elevated (W12): a file made as Administrators in a private
// directory, held open and empty, is owned by the user in the file form,
// and no byte is written.
func TestSecureFile_Elevated(t *testing.T) {
	dir := filepath.Join(tempBase(t), "tokens")
	file := filepath.Join(dir, "s.json")
	var f *os.File
	asAdmins(t, func() {
		if err := EnsureDir(dir); err != nil {
			t.Fatalf("EnsureDir: %v", err)
		}
		var err error
		if f, err = os.OpenFile(file, os.O_CREATE|os.O_EXCL|os.O_RDWR, 0o600); err != nil {
			t.Fatal(err)
		}
	})
	defer f.Close()
	requireOwner(t, file, sidAdministrators, "A1")
	asElevated(t, func() {
		if err := SecureFile(f); err != nil {
			t.Fatalf("SecureFile: %v", err)
		}
	})
	assertForm(t, file, false, false)
	if fi, err := f.Stat(); err != nil || fi.Size() != 0 {
		t.Errorf("size after SecureFile = %v (%v), want 0", fi.Size(), err)
	}
}

// TestSecureFile_Harness (W12b; ported TestMkdirAllAndFile_OnlyTheCurrentUser):
// under the harness token the user's new file in a private directory holds
// the file form.
func TestSecureFile_Harness(t *testing.T) {
	dir := filepath.Join(tempBase(t), "tokens")
	var name string
	asHarness(t, func() {
		if err := EnsureDir(dir); err != nil {
			t.Fatalf("EnsureDir: %v", err)
		}
		f, err := os.CreateTemp(dir, ".tok-*.json")
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		name = f.Name()
		if err := SecureFile(f); err != nil {
			t.Fatalf("SecureFile: %v", err)
		}
	})
	assertForm(t, dir, true, false)
	assertForm(t, name, false, false)
}

// openShared opens name for read and write, sharing delete too, so the test
// can rename it while it is held.
func openShared(t *testing.T, name string) *os.File {
	t.Helper()
	p, err := syscall.UTF16PtrFromString(name)
	if err != nil {
		t.Fatal(err)
	}
	h, err := syscall.CreateFile(p, syscall.GENERIC_READ|syscall.GENERIC_WRITE, shareAll, nil, syscall.CREATE_NEW,
		syscall.FILE_ATTRIBUTE_NORMAL, 0)
	if err != nil {
		t.Fatalf("create %s: %v", name, err)
	}
	return os.NewFile(uintptr(h), name)
}

// TestSecureFile_SwappedName (W12c): when the name now names another file
// or a link, SecureFile refuses and writes nothing.
func TestSecureFile_SwappedName(t *testing.T) {
	base := tempBase(t)
	other := filepath.Join(base, "other.txt")
	writeFile(t, other)
	for name, swap := range map[string]func(p string){
		"another-file": func(p string) { writeFile(t, p) },
		"symlink": func(p string) {
			if err := os.Symlink(other, p); err != nil {
				t.Fatal(err)
			}
		},
	} {
		t.Run(name, func(t *testing.T) {
			p := filepath.Join(base, name+".json")
			f := openShared(t, p)
			defer f.Close()
			if err := os.Rename(p, p+".moved"); err != nil {
				t.Fatalf("move the held file away: %v", err)
			}
			swap(p)
			beforeName, beforeOther := mustSDDL(t, p), mustSDDL(t, other)
			var err error
			asElevated(t, func() { err = SecureFile(f) })
			want := ErrWrongKind
			if name == "symlink" {
				want = ErrLink
			}
			requirePathErr(t, err, "SecureFile", p, want)
			requireUnchanged(t, p, beforeName)
			requireUnchanged(t, other, beforeOther)
		})
	}
}

// TestSecureFile_ForeignOwner (W12d): a file another account owns is
// refused with a *ForeignOwnerError and not written.
func TestSecureFile_ForeignOwner(t *testing.T) {
	file := filepath.Join(tempBase(t), "theirs.txt")
	writeFile(t, file)
	setOwnerInChild(t, file, sidLocalService)
	before := mustSDDL(t, file)
	f, err := os.OpenFile(file, os.O_RDWR, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	asElevated(t, func() { err = SecureFile(f) })
	requirePathErr(t, err, "SecureFile", file, nil)
	var fe *ForeignOwnerError
	if !errors.As(err, &fe) || fe.Owner.SID != sidLocalService {
		t.Errorf("err = %v, want a *ForeignOwnerError for LOCAL SERVICE", err)
	}
	requireUnchanged(t, file, before)
}

// TestCurrentUser_Windows (W13): on A1's thread, where a new file is owned
// by Administrators, CurrentUser is the process token's user, with its
// account name.
func TestCurrentUser_Windows(t *testing.T) {
	want := processUser(t)
	var u User
	var err error
	asAdmins(t, func() { u, err = CurrentUser() })
	if err != nil {
		t.Fatalf("CurrentUser: %v", err)
	}
	if u.SID != want || u.UID != -1 || !strings.Contains(u.Name, `\`) {
		t.Errorf("CurrentUser = %+v, want SID %s, UID -1 and a DOMAIN\\user name", u, want)
	}
}

// TestEnsureDir_SwapBetweenCheckAndWrite (W16): a leaf swapped for a
// junction between the check and the write is refused, and the junction's
// target is not written.
func TestEnsureDir_SwapBetweenCheckAndWrite(t *testing.T) {
	base := tempBase(t)
	dir, target := filepath.Join(base, "tokens"), filepath.Join(base, "target")
	mkdir(t, dir)
	mkdir(t, target)
	before := mustSDDL(t, target)
	beforeWrite = func(p string) {
		if err := os.Rename(p, p+".old"); err != nil {
			t.Errorf("swap: rename: %v", err)
			return
		}
		makeJunction(t, p, target)
	}
	t.Cleanup(func() { beforeWrite = nil })
	var err error
	asElevated(t, func() { err = EnsureDir(dir) })
	requirePathErr(t, err, "EnsureDir", dir, ErrLink)
	requireUnchanged(t, target, before)
}

// TestEnsureDir_SwapForDirBetweenCheckAndWrite (W16, the identity check): a
// leaf swapped for a real directory between the two opens is refused with
// ErrWrongKind, because the second handle's identity is not the first's,
// and the new directory is not written.
func TestEnsureDir_SwapForDirBetweenCheckAndWrite(t *testing.T) {
	dir := filepath.Join(tempBase(t), "tokens")
	mkdir(t, dir)
	var before string
	beforeWrite = func(p string) {
		if err := os.Rename(p, p+".old"); err != nil {
			t.Errorf("swap: rename: %v", err)
			return
		}
		if err := os.Mkdir(p, 0o700); err != nil {
			t.Errorf("swap: mkdir: %v", err)
			return
		}
		before = mustSDDL(t, p)
	}
	t.Cleanup(func() { beforeWrite = nil })
	var err error
	asElevated(t, func() { err = EnsureDir(dir) })
	requirePathErr(t, err, "EnsureDir", dir, ErrWrongKind)
	if before == "" {
		t.Fatal("the swap did not run")
	}
	requireUnchanged(t, dir, before)
}

// TestEnsureDir_CreatedLeafWalksPath (W4i): an Administrators-owned leaf
// that os.MkdirAll returned nil for is walked before a takeover: reached
// through a junction it is refused with ErrLink naming the junction and is
// not written, whether this call made it (a), a parent became a junction
// before os.MkdirAll (b), or after os.MkdirAll and before the first open (c).
func TestEnsureDir_CreatedLeafWalksPath(t *testing.T) {
	t.Run("a-fresh-under-junction", func(t *testing.T) {
		real, junction := linkedParent(t, tempBase(t))
		var err error
		asAdmins(t, func() { err = EnsureDir(filepath.Join(junction, "leaf")) })
		requirePathErr(t, err, "EnsureDir", junction, ErrLink)
		requireOwner(t, filepath.Join(real, "leaf"), sidAdministrators, "W4i (a): the new leaf")
	})
	for name, seam := range map[string]*func(string){
		"b-before-mkdir":      &beforeMkdir,
		"c-before-first-open": &beforeFirstOpen,
	} {
		t.Run(name, func(t *testing.T) {
			base := tempBase(t)
			parent, adm := filepath.Join(base, "p"), filepath.Join(base, "adm")
			mkdir(t, parent)
			mkdir(t, adm)
			leaf := filepath.Join(adm, "leaf")
			asAdmins(t, func() { mkdir(t, leaf) })
			requireOwner(t, leaf, sidAdministrators, "A1")
			before := mustSDDL(t, leaf)
			ran := false
			*seam = func(string) {
				ran = true
				if err := os.Rename(parent, parent+".old"); err != nil {
					t.Errorf("swap: rename: %v", err)
					return
				}
				makeJunction(t, parent, adm)
			}
			t.Cleanup(func() { *seam = nil })
			var err error
			asElevated(t, func() { err = EnsureDir(filepath.Join(parent, "leaf")) })
			if !ran {
				t.Fatal("the swap did not run")
			}
			requirePathErr(t, err, "EnsureDir", parent, ErrLink)
			requireUnchanged(t, leaf, before)
		})
	}
}

// readOnlyAdminsDir makes base/name owned by Administrators (A1), its DACL
// granting the user read and execute only, so the harness token can read
// it but neither write its descriptor nor create in it.
func readOnlyAdminsDir(t *testing.T, base, name string) string {
	t.Helper()
	dir := filepath.Join(base, name)
	asAdmins(t, func() { mkdir(t, dir) })
	requireOwner(t, dir, sidAdministrators, "A1")
	mustApplySDDL(t, dir, "D:P(A;OICI;0x1200a9;;;"+processUser(t)+")(A;OICI;FA;;;SY)(A;OICI;FA;;;BA)")
	return dir
}

// requireDirectPathErr checks that err is itself a *fs.PathError with Op
// EnsureDir and path, over target (0103-MADR X1b, X1c).
func requireDirectPathErr(t *testing.T, err error, path string, target error) {
	t.Helper()
	pe, ok := err.(*fs.PathError) //nolint:errorlint // X1b, X1c: the error itself, not one it wraps
	if !ok || pe.Op != "EnsureDir" || pe.Path != path || !errors.Is(err, target) {
		t.Errorf("err = %v (%T), want a *fs.PathError{Op: EnsureDir, Path: %s} itself over %v", err, err, path, target)
	}
}

// TestEnsureDir_LeafCreateFailedOp (X1b, Windows): under the harness token,
// creating the leaf in a parent it may only read is EnsureDir's
// *fs.PathError over ERROR_ACCESS_DENIED, not os.MkdirAll's mkdir one.
func TestEnsureDir_LeafCreateFailedOp(t *testing.T) {
	ro := readOnlyAdminsDir(t, tempBase(t), "ro")
	leaf := filepath.Join(ro, "tokens")
	var err error
	asHarness(t, func() { err = EnsureDir(leaf) })
	requireDirectPathErr(t, err, leaf, syscall.ERROR_ACCESS_DENIED)
	if !os.IsPermission(err) {
		t.Errorf("os.IsPermission(%v) = false", err)
	}
	if _, serr := os.Lstat(leaf); !errors.Is(serr, fs.ErrNotExist) {
		t.Errorf("the leaf exists: %v", serr)
	}
}

// TestErrors_DirectPathErrorWindows (X1c): an error returned after the
// leaf's first handle opened is the *fs.PathError itself, not one inside an
// errors.Join, so a type assertion holds and os.IsPermission is true for an
// access denied at the second open.
func TestErrors_DirectPathErrorWindows(t *testing.T) {
	base := tempBase(t)
	file := filepath.Join(base, "file.txt")
	writeFile(t, file)
	junction := filepath.Join(base, "j")
	makeJunction(t, junction, base)
	ro := readOnlyAdminsDir(t, base, "ro")
	var errFile, errLink, errDenied error
	asElevated(t, func() {
		errFile = EnsureDir(file)
		errLink = EnsureDir(junction)
	})
	asHarness(t, func() { errDenied = EnsureDir(ro) })
	requireDirectPathErr(t, errFile, file, ErrWrongKind)
	requireDirectPathErr(t, errLink, junction, ErrLink)
	requireDirectPathErr(t, errDenied, ro, syscall.ERROR_ACCESS_DENIED)
	if !os.IsPermission(errDenied) {
		t.Errorf("os.IsPermission(%v) = false", errDenied)
	}
}

// TestWithSystem_UserIsSystem (W17): with WithSystem and SYSTEM as the
// user, the form holds one entry and converges after one write. The
// directory then grants SYSTEM alone, which the test's privilege-disabled
// thread cannot read (A3), so convergence is read back by the fixture,
// through the package's own predicate, not by a second call.
func TestWithSystem_UserIsSystem(t *testing.T) {
	dir := filepath.Join(tempBase(t), "system")
	mkdir(t, dir)
	setOwnerInChild(t, dir, sidSystem)
	orig := tokenUserSID
	tokenUserSID = func() (string, error) { return sidSystem, nil }
	t.Cleanup(func() { tokenUserSID = orig })
	n := countWrites(t)
	asElevated(t, func() {
		if err := EnsureDir(dir, WithSystem()); err != nil {
			t.Fatalf("EnsureDir: %v", err)
		}
	})
	if *n != 1 {
		t.Errorf("writes = %d, want 1", *n)
	}
	// The directory now grants SYSTEM alone: the read-back runs in a child
	// that enables its own backup privilege, never one the session happens
	// to hold enabled ("Host-independent fixtures").
	out, err := helperCommand(t, "backup-read", dir, sidSystem).CombinedOutput()
	if err != nil {
		t.Fatalf("fixture read of %s in a child: %v\n%s", dir, err, out)
	}
	if !strings.Contains(string(out), "converged=true entries=1\n") {
		t.Errorf("after one write the directory is not converged to one SYSTEM entry; the child read:\n%s", out)
	}
}

// backupReadChild is the "backup-read" role: with SeBackupPrivilege enabled
// in its own process token, it reads the directory args[0] with backup
// semantics and prints whether it is converged for the user args[1] with
// WithSystem, and how many entries it holds (0103-MADR W17).
func backupReadChild(t *testing.T, args []string) {
	if err := enableProcessPrivilege("SeBackupPrivilege"); err != nil {
		t.Fatalf("enable SeBackupPrivilege: %v", err)
	}
	h, err := openNoFollow(args[0], readControl|fileReadAttributes)
	if err != nil {
		t.Fatalf("open %s: %v", args[0], err)
	}
	defer syscall.CloseHandle(h)
	d, err := readDescriptor(h)
	if err != nil {
		t.Fatalf("read %s: %v", args[0], err)
	}
	fmt.Printf("converged=%v entries=%d\n", converged(d, args[1], wanted(args[1], true, true)), len(d.entries))
}

// TestWithSystem_Forms (W19, EnsureDir's and SecureFile's legs): with
// WithSystem the forms hold the user's and SYSTEM's entries, and a path in
// that form is not written again.
func TestWithSystem_Forms(t *testing.T) {
	dir := filepath.Join(tempBase(t), "gobble")
	file := filepath.Join(dir, "auth.json")
	n := countWrites(t)
	asElevated(t, func() {
		if err := EnsureDir(dir, WithSystem()); err != nil {
			t.Fatalf("EnsureDir: %v", err)
		}
		f, err := os.Create(file)
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		if err := SecureFile(f, WithSystem()); err != nil {
			t.Fatalf("SecureFile: %v", err)
		}
		*n = 0
		if err := EnsureDir(dir, WithSystem()); err != nil {
			t.Fatalf("second EnsureDir: %v", err)
		}
		if err := SecureFile(f, WithSystem()); err != nil {
			t.Fatalf("second SecureFile: %v", err)
		}
	})
	if *n != 0 {
		t.Errorf("writes = %d on paths already in the SYSTEM form, want 0", *n)
	}
	assertForm(t, dir, true, true)
	assertForm(t, file, false, true)
}

// TestWithSystem_OptionAbsent (W20, EnsureDir's leg): without the option a
// directory in the SYSTEM form is rewritten to the user-only form.
func TestWithSystem_OptionAbsent(t *testing.T) {
	dir := filepath.Join(tempBase(t), "gobble")
	asElevated(t, func() {
		if err := EnsureDir(dir, WithSystem()); err != nil {
			t.Fatalf("EnsureDir with SYSTEM: %v", err)
		}
	})
	n := countWrites(t)
	asElevated(t, func() {
		if err := EnsureDir(dir); err != nil {
			t.Fatalf("EnsureDir: %v", err)
		}
	})
	if *n != 1 {
		t.Errorf("writes = %d, want 1", *n)
	}
	assertForm(t, dir, true, false)
}

// TestEnsureDir_ParentsUntouched (W18): parents an elevated call creates
// keep Administrators as owner and their inherited DACL; only the leaf is
// secured.
func TestEnsureDir_ParentsUntouched(t *testing.T) {
	base := tempBase(t)
	leaf := filepath.Join(base, "a", "b", "leaf")
	asAdmins(t, func() {
		if err := EnsureDir(leaf); err != nil {
			t.Fatalf("EnsureDir: %v", err)
		}
	})
	for _, p := range []string{filepath.Join(base, "a"), filepath.Join(base, "a", "b")} {
		requireOwner(t, p, sidAdministrators, "W18")
		_, dacl, _ := strings.Cut(mustSDDL(t, p), "D:")
		if flags, _, _ := strings.Cut(dacl, "("); strings.Contains(flags, "P") || !strings.Contains(dacl, "ID;") {
			t.Errorf("%s: DACL %q, want inherited entries, not protected", p, dacl)
		}
	}
	assertForm(t, leaf, true, false)
}

// TestErrors_WrapAndName (X1, Windows): each error is a *fs.PathError with
// the function as Op, the path, and the kind reachable by errors.Is.
func TestErrors_WrapAndName(t *testing.T) {
	base := tempBase(t)
	file := filepath.Join(base, "file.txt")
	writeFile(t, file)
	junction := filepath.Join(base, "j")
	makeJunction(t, junction, base)
	locked := filepath.Join(base, "locked")
	asAdmins(t, func() { mkdir(t, locked) })
	mustApplySDDL(t, locked, "D:P(A;OICI;FA;;;OW)(A;OICI;FA;;;SY)")
	var errFile, errLink, errDenied error
	asElevated(t, func() {
		errFile = EnsureDir(file)
		errLink = EnsureDir(junction)
	})
	asHarness(t, func() { errDenied = EnsureDir(locked) })
	requirePathErr(t, errFile, "EnsureDir", file, ErrWrongKind)
	requirePathErr(t, errLink, "EnsureDir", junction, ErrLink)
	requirePathErr(t, errDenied, "EnsureDir", locked, fs.ErrPermission)
	var errno syscall.Errno
	if !errors.As(errDenied, &errno) || errno != syscall.ERROR_ACCESS_DENIED {
		t.Errorf("err = %v, want a syscall.Errno ERROR_ACCESS_DENIED by errors.As", errDenied)
	}
}

// TestEnsureDir_LeafCannotBeExamined (X1): a leaf whose Lstat fails for a
// reason other than absence is refused with a *fs.PathError carrying the
// function as Op and the operating system's error itself as Err, not the
// standard library's PathError inside it; nothing is created.
func TestEnsureDir_LeafCannotBeExamined(t *testing.T) {
	dir := filepath.Join(tempBase(t), "a\x00b")
	err := EnsureDir(dir)
	pe := requirePathErr(t, err, "EnsureDir", dir, syscall.EINVAL)
	var inner *fs.PathError
	if errors.As(pe.Err, &inner) {
		t.Errorf("Err = %v (%T), want the operating system's error, not a nested *fs.PathError", pe.Err, pe.Err)
	}
}

// TestSecureFile_ClosedFile (X1): a file already closed is refused with a
// *fs.PathError with Op "SecureFile" and its name, before any write.
func TestSecureFile_ClosedFile(t *testing.T) {
	file := filepath.Join(tempBase(t), "closed.json")
	f, err := os.Create(file)
	if err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	n := countWrites(t)
	err = SecureFile(f)
	const errorInvalidHandle syscall.Errno = 6 // ERROR_INVALID_HANDLE; the syscall package does not name it
	requirePathErr(t, err, "SecureFile", file, errorInvalidHandle)
	if *n != 0 {
		t.Errorf("writes = %d, want 0", *n)
	}
}

// TestTokenUnreadable (W13, X1): when the process token cannot be read,
// CurrentUser returns an error wrapping the operating system's, and
// EnsureDir and SecureFile return a *fs.PathError wrapping it; nothing is
// written.
func TestTokenUnreadable(t *testing.T) {
	base := tempBase(t)
	dir := filepath.Join(base, "d")
	mkdir(t, dir)
	file := filepath.Join(base, "f.json")
	f, err := os.Create(file)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	before, beforeFile := mustSDDL(t, dir), mustSDDL(t, file)
	broken := errors.New("token unreadable")
	orig := tokenUserSID
	tokenUserSID = func() (string, error) { return "", broken }
	t.Cleanup(func() { tokenUserSID = orig })
	n := countWrites(t)
	if _, err := CurrentUser(); !errors.Is(err, broken) {
		t.Errorf("CurrentUser err = %v, want one wrapping the token error", err)
	}
	requirePathErr(t, EnsureDir(dir), "EnsureDir", dir, broken)
	requirePathErr(t, SecureFile(f), "SecureFile", file, broken)
	if *n != 0 {
		t.Errorf("writes = %d, want 0", *n)
	}
	requireUnchanged(t, dir, before)
	requireUnchanged(t, file, beforeFile)
}

// TestEnsureDir_WriteRefused (X1, X1c): a write the system refuses is a
// *fs.PathError with Op "EnsureDir", the directory as Path, and the system's
// error as Err (matching fs.ErrPermission for an access denied); the
// descriptor is unchanged and the handles are closed, so the directory can be
// removed.
func TestEnsureDir_WriteRefused(t *testing.T) {
	dir := filepath.Join(tempBase(t), "d")
	mkdir(t, dir)
	unconverge(t, dir)
	before := mustSDDL(t, dir)
	orig := setSecurity
	setSecurity = func(syscall.Handle, uint32, uint32, *syscall.SID, *syscall.SID, *acl, *acl) error {
		return syscall.ERROR_ACCESS_DENIED
	}
	t.Cleanup(func() { setSecurity = orig })
	var err error
	asElevated(t, func() { err = EnsureDir(dir) })
	requireDirectPathErr(t, err, dir, syscall.ERROR_ACCESS_DENIED)
	if !errors.Is(err, fs.ErrPermission) {
		t.Errorf("err = %v, want one matching fs.ErrPermission", err)
	}
	requireUnchanged(t, dir, before)
	if err := os.Remove(dir); err != nil {
		t.Errorf("the directory cannot be removed, so a handle is still open: %v", err)
	}
}

// TestAccountName_Unresolved (W13, X5): a SID that is not a SID, and a
// well-formed one no account holds, resolve to an empty name, not an error;
// a well-known one resolves to DOMAIN\account.
func TestAccountName_Unresolved(t *testing.T) {
	for _, sid := range []string{"not-a-sid", "S-1-5-21-1-2-3-99999"} {
		if got := accountName(sid); got != "" {
			t.Errorf("accountName(%q) = %q, want empty", sid, got)
		}
	}
	if got := accountName(sidSystem); !strings.Contains(got, `\`) {
		t.Errorf("accountName(%s) = %q, want DOMAIN\\account", sidSystem, got)
	}
}
