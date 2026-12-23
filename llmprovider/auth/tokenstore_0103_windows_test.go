//go:build windows

package auth

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/maccavelli/go-llmprovider-sdk/llmprovider"
	"github.com/maccavelli/go-llmprovider-sdk/llmprovider/internal/filelock"
	"github.com/maccavelli/go-llmprovider-sdk/llmprovider/ownerperm"
)

// 0103-MADR's Windows token-store rows: T1 (T8), T9 to T15, T17, T18, T22,
// T25, T28 and T31, on the public llmprovider/ownerperm (D5). Every call of
// the store runs as an elevated step on a privilege-disabled thread whose
// default owner is set (A1, A3, W21), or under the harness token; the
// fixtures are fixture_0103_windows_test.go's.

func init() {
	authChildRoles["hold-lock"] = holdLockChild
	authChildRoles["admins-owner-check"] = adminsOwnerCheckChild
}

// inStep runs fn as an elevated step whose default owner is the user.
func inStep(t testing.TB, fn func()) { t.Helper(); asElevated(t, fn) }

// scratchBase is a temporary directory a fixture's owner or DACL cannot
// keep from being removed.
func scratchBase(t testing.TB) string { t.Helper(); return opTempBase(t) }

// startStoresChild starts T19's child under the harness token, a normal
// process beside this elevated one.
func startStoresChild(t *testing.T, cmd *exec.Cmd) {
	t.Helper()
	cmd.SysProcAttr = &syscall.SysProcAttr{Token: opRestrictedToken(t, opTokenTypePrimary)}
	if err := cmd.Start(); err != nil {
		t.Fatalf("start the harness child: %v", err)
	}
}

// requirePrivateStore checks a token directory and its session file hold
// the private forms (0103-MADR T19).
func requirePrivateStore(t *testing.T, dir string) {
	t.Helper()
	opAssertForm(t, dir, true)
	opAssertForm(t, sessionPath(dir, llmprovider.ProviderOpenAI), false)
}

// osErrorKindCases: Windows's links are T11's and T12's own tests.
func osErrorKindCases(*testing.T, string) []errorKindCase { return nil }

// TestFileTokenStore_RoundTripPrivate (0103-MADR T1, T8): a token directory
// is the user's with the directory form, and its session, client and
// .oslock files hold the file form, read with ownerperm.Inspect and by
// name; what was saved loads back. Three cases: a new directory from an
// elevated step and from the harness token, and the test's own temporary
// directory, which exists already, owned by the process's default owner
// (Administrators on CI's runner and in T25's child, C8).
func TestFileTokenStore_RoundTripPrivate(t *testing.T) {
	for _, c := range []struct {
		name string
		step func(testing.TB, func())
		dir  func(*testing.T) string
	}{
		{"elevated, a new directory", asElevated, func(t *testing.T) string { return filepath.Join(opTempBase(t), "tokens") }},
		{"harness, a new directory", asHarness, func(t *testing.T) string { return filepath.Join(opTempBase(t), "tokens") }},
		{"elevated, the test's temporary directory", asElevated, func(t *testing.T) string { return t.TempDir() }},
	} {
		t.Run(c.name, func(t *testing.T) {
			dir := c.dir(t)
			var store *FileTokenStore
			var files []string
			c.step(t, func() { store, files = roundTrip(t, dir) })
			opAssertForm(t, dir, true)
			requireInspectForm(t, dir, ownerperm.FormDir)
			for _, f := range files {
				opAssertForm(t, f, false)
				requireInspectForm(t, f, ownerperm.FormFile)
			}
			c.step(t, func() { requireDeleted(t, store) })
		})
	}
}

// v1352Dir makes base/name, owned by the user with v1.35.2's directory form,
// O:<user>D:P(A;OICI;FA;;;<user>), holding a session.
func v1352Dir(t *testing.T, base, name string) (string, *OAuthSession) {
	t.Helper()
	dir := filepath.Join(base, name)
	user := opProcessUser(t)
	var s *OAuthSession
	asElevated(t, func() {
		opMkdir(t, dir)
		if err := opApplySDDL(dir, "O:"+user+"D:P(A;OICI;FA;;;"+user+")",
			opOwnerSecurityInformation|opDACLSecurityInformation|opProtectedDACLInformation); err != nil {
			t.Fatal(err)
		}
		s = savedIn(t, dir, llmprovider.ProviderOpenAI)
	})
	return dir, s
}

// TestNewFileTokenStore_V1352DirConverged (0103-MADR T9): a directory in
// v1.35.2's form is converged: its descriptor reads the same after
// NewFileTokenStore, and the session in it loads. (W5a holds "no write"
// with its write-counting seam, which is ownerperm's.)
func TestNewFileTokenStore_V1352DirConverged(t *testing.T) {
	dir, want := v1352Dir(t, opTempBase(t), "tokens")
	before := opMustSDDL(t, dir)
	asElevated(t, func() {
		store, err := NewFileTokenStore(dir)
		if err != nil {
			t.Fatalf("NewFileTokenStore: %v", err)
		}
		requireLoads(t, store, llmprovider.ProviderOpenAI, want)
	})
	if after := opMustSDDL(t, dir); after != before {
		t.Errorf("the v1.35.2-form directory was changed: %q became %q", before, after)
	}
}

// TestNewFileTokenStore_RewritesExtraEntries (0103-MADR T10): a token
// directory with an extra entry (SYSTEM's, Everyone's), OWNER RIGHTS alone,
// or a DACL that is not protected is rewritten to the user-only form, and
// the session in it loads; auth passes no WithSystem (D4).
func TestNewFileTokenStore_RewritesExtraEntries(t *testing.T) {
	base := opTempBase(t)
	user := opProcessUser(t)
	for name, c := range map[string]struct {
		sddl string
		info uint32
	}{
		"system":       {"D:P(A;OICI;FA;;;" + user + ")(A;OICI;FA;;;SY)", opDACLSecurityInformation | opProtectedDACLInformation},
		"everyone":     {"D:P(A;OICI;FA;;;" + user + ")(A;OICI;FA;;;WD)", opDACLSecurityInformation | opProtectedDACLInformation},
		"owner-rights": {"D:P(A;OICI;FA;;;OW)", opDACLSecurityInformation | opProtectedDACLInformation},
		"unprotected":  {"D:(A;OICI;FA;;;" + user + ")", opDACLSecurityInformation | opUnprotectedDACLInfo},
	} {
		t.Run(name, func(t *testing.T) {
			dir := filepath.Join(base, name)
			var want *OAuthSession
			asElevated(t, func() {
				opMkdir(t, dir)
				want = savedIn(t, dir, llmprovider.ProviderOpenAI)
			})
			if err := opApplySDDL(dir, c.sddl, c.info); err != nil {
				t.Fatal(err)
			}
			asElevated(t, func() {
				store, err := NewFileTokenStore(dir)
				if err != nil {
					t.Fatalf("NewFileTokenStore: %v", err)
				}
				requireLoads(t, store, llmprovider.ProviderOpenAI, want)
			})
			opAssertForm(t, dir, true)
		})
	}
}

// TestNewFileTokenStore_RefusesLinkWindows (0103-MADR T11): a token
// directory that is a junction or a symbolic link is refused with
// ownerperm.ErrLink naming it; nothing is written and the target is
// untouched.
func TestNewFileTokenStore_RefusesLinkWindows(t *testing.T) {
	base := opTempBase(t)
	target := filepath.Join(base, "target")
	asElevated(t, func() { opMkdir(t, target) })
	junction, symlink := filepath.Join(base, "junction"), filepath.Join(base, "symlink")
	opMakeJunction(t, junction, target)
	if err := os.Symlink(target, symlink); err != nil {
		t.Fatalf("symlink: %v", err)
	}
	before := opMustSDDL(t, target)
	for _, link := range []string{junction, symlink} {
		t.Run(filepath.Base(link), func(t *testing.T) {
			var store *FileTokenStore
			var err error
			asElevated(t, func() { store, err = NewFileTokenStore(link) })
			if store != nil {
				t.Errorf("NewFileTokenStore(%s) returned a store", link)
			}
			requireMkdirKind(t, err, link, ownerperm.ErrLink)
			if after := opMustSDDL(t, target); after != before {
				t.Errorf("the link's target was written: %q became %q", before, after)
			}
		})
	}
}

// TestNewFileTokenStore_LinkedParentWindows (0103-MADR T12): below a
// junctioned parent, a token directory the user owns is used, the parent
// followed; one owned by Administrators is refused with ownerperm.ErrLink
// naming the junction, and not written (W4c).
func TestNewFileTokenStore_LinkedParentWindows(t *testing.T) {
	base := opTempBase(t)
	real, junction := filepath.Join(base, "real"), filepath.Join(base, "j")
	asElevated(t, func() { opMkdir(t, real) })
	opMakeJunction(t, junction, real)

	t.Run("user-owned", func(t *testing.T) {
		leaf := filepath.Join(real, "mine")
		asElevated(t, func() { opMkdir(t, leaf) })
		opRequireOwner(t, leaf, opProcessUser(t), "fixture")
		asElevated(t, func() {
			if _, err := NewFileTokenStore(filepath.Join(junction, "mine")); err != nil {
				t.Fatalf("NewFileTokenStore below a junction, a user-owned directory: %v", err)
			}
		})
		opAssertForm(t, leaf, true)
	})
	t.Run("administrators-owned", func(t *testing.T) {
		leaf := filepath.Join(real, "admins")
		asAdmins(t, func() { opMkdir(t, leaf) })
		opRequireOwner(t, leaf, opSIDAdministrators, "A1")
		before := opMustSDDL(t, leaf)
		var err error
		asElevated(t, func() { _, err = NewFileTokenStore(filepath.Join(junction, "admins")) })
		requireMkdirKind(t, err, junction, ownerperm.ErrLink)
		if after := opMustSDDL(t, leaf); after != before {
			t.Errorf("the Administrators-owned directory was written: %q became %q", before, after)
		}
	})
}

// requireForeign checks err wraps a *ownerperm.ForeignOwnerError naming
// LOCAL SERVICE.
func requireForeign(t *testing.T, err error) {
	t.Helper()
	var fe *ownerperm.ForeignOwnerError
	if !errors.As(err, &fe) || fe.Owner.SID != opSIDLocalService {
		t.Errorf("err = %v, want a *ownerperm.ForeignOwnerError naming %s", err, opSIDLocalService)
	}
}

// TestNewFileTokenStore_ForeignOwnerWindows (0103-MADR T13, T27): a token
// directory owned by another account is refused with a
// *ownerperm.ForeignOwnerError naming it; nothing is written (W3c's
// child-process fixture sets the owner).
func TestNewFileTokenStore_ForeignOwnerWindows(t *testing.T) {
	dir := filepath.Join(opTempBase(t), "theirs")
	asElevated(t, func() { opMkdir(t, dir) })
	opSetOwnerInChild(t, dir, opSIDLocalService)
	before := opMustSDDL(t, dir)
	var err error
	asElevated(t, func() { _, err = NewFileTokenStore(dir) })
	if err == nil || !strings.HasPrefix(err.Error(), "FileTokenStore mkdir: ") {
		t.Fatalf("err = %v, want the FileTokenStore mkdir: error", err)
	}
	requireForeign(t, err)
	if after := opMustSDDL(t, dir); after != before {
		t.Errorf("the foreign-owned directory was written: %q became %q", before, after)
	}
}

// TestNewFileTokenStore_TakesOverAdministrators (0103-MADR T14): a token
// directory owned by Administrators, no link in its path, is taken over:
// the user's, with the directory form (W3b, through the store).
func TestNewFileTokenStore_TakesOverAdministrators(t *testing.T) {
	dir := filepath.Join(opTempBase(t), "admins")
	asAdmins(t, func() { opMkdir(t, dir) })
	opRequireOwner(t, dir, opSIDAdministrators, "A1")
	asElevated(t, func() {
		if _, err := NewFileTokenStore(dir); err != nil {
			t.Fatalf("NewFileTokenStore: %v", err)
		}
	})
	opAssertForm(t, dir, true)
}

// TestFileTokenStore_ExistingFilesWindows (0103-MADR T15): session files in
// v1.35.2's file form, in the inherited form, and owned by Administrators
// load; after a save each holds the file form.
func TestFileTokenStore_ExistingFilesWindows(t *testing.T) {
	dir := filepath.Join(opTempBase(t), "tokens")
	v1352, inherited, admins := llmprovider.ProviderID("v1352"), llmprovider.ProviderID("inherited"), llmprovider.ProviderID("admins")
	var store *FileTokenStore
	wants := map[llmprovider.ProviderID]*OAuthSession{}
	asElevated(t, func() {
		var err error
		if store, err = NewFileTokenStore(dir); err != nil {
			t.Fatal(err)
		}
		for _, p := range []llmprovider.ProviderID{v1352, inherited, admins} {
			wants[p] = savedIn(t, dir, p)
		}
		// The inherited form: no entry of its own, the directory's inherited.
		if err := opApplySDDL(sessionPath(dir, inherited), "D:", opDACLSecurityInformation|opUnprotectedDACLInfo); err != nil {
			t.Fatal(err)
		}
		if err := opApplySDDL(sessionPath(dir, admins), "O:BA", opOwnerSecurityInformation); err != nil {
			t.Fatal(err)
		}
	})
	opRequireOwner(t, sessionPath(dir, admins), opSIDAdministrators, "fixture")
	if s := opMustSDDL(t, sessionPath(dir, inherited)); strings.Contains(s, "D:P") || !strings.Contains(s, ";ID;") {
		t.Fatalf("fixture: %s is not in the inherited form: %q", sessionPath(dir, inherited), s)
	}
	asElevated(t, func() {
		for p, want := range wants {
			requireLoads(t, store, p, want)
			if err := store.Save(context.Background(), p, want); err != nil {
				t.Errorf("Save(%s): %v", p, err)
			}
		}
	})
	for p := range wants {
		opAssertForm(t, sessionPath(dir, p), false)
	}
}

// lockFile is provider's .oslock in dir.
func lockFile(dir string) string { return filepath.Join(dir, "openai.oslock") }

// requireUnlocked checks that no process holds the .oslock's lock: this
// test takes it and lets it go.
func requireUnlocked(t *testing.T, path string) {
	t.Helper()
	f, err := os.OpenFile(path, os.O_RDWR, 0)
	if err != nil {
		t.Fatalf("open %s: %v", path, err)
	}
	defer f.Close()
	if err := filelock.TryLock(f); err != nil {
		t.Errorf("the refused LockRefresh left %s locked: %v", path, err)
		return
	}
	_ = filelock.Unlock(f)
}

// lockRefreshIn runs LockRefresh on store as an elevated step; a lock it
// takes is released.
func lockRefreshIn(t *testing.T, store *FileTokenStore) error {
	t.Helper()
	var err error
	asElevated(t, func() {
		var unlock func()
		if unlock, err = store.LockRefresh(context.Background(), llmprovider.ProviderOpenAI); err == nil {
			unlock()
		}
	})
	return err
}

// newStoreIn is NewFileTokenStore(dir) as an elevated step, a short lock
// wait.
func newStoreIn(t *testing.T, dir string) *FileTokenStore {
	t.Helper()
	var store *FileTokenStore
	asElevated(t, func() {
		var err error
		if store, err = NewFileTokenStore(dir); err != nil {
			t.Fatal(err)
		}
	})
	store.wait = 300 * time.Millisecond
	return store
}

// TestLockRefresh_ForeignOwnedLockFileWindows (0103-MADR T17): an .oslock
// owned by another account makes LockRefresh fail with an error matching
// ErrProviderUnavailable that wraps a *ownerperm.ForeignOwnerError; no lock
// is taken and nothing is written.
func TestLockRefresh_ForeignOwnedLockFileWindows(t *testing.T) {
	dir := filepath.Join(opTempBase(t), "tokens")
	store := newStoreIn(t, dir)
	asElevated(t, func() { opWriteFile(t, lockFile(dir), "") })
	opSetOwnerInChild(t, lockFile(dir), opSIDLocalService)
	before := opMustSDDL(t, lockFile(dir))
	err := lockRefreshIn(t, store)
	if !errors.Is(err, llmprovider.ErrProviderUnavailable) {
		t.Errorf("LockRefresh = %v, want an error matching ErrProviderUnavailable", err)
	}
	requireForeign(t, err)
	if after := opMustSDDL(t, lockFile(dir)); after != before {
		t.Errorf("the foreign-owned .oslock was written: %q became %q", before, after)
	}
	requireUnlocked(t, lockFile(dir))
}

// holdLockChild is the "hold-lock" role: it takes the refresh lock of the
// store in args[0], says "held", and keeps it until its standard input
// closes.
func holdLockChild(t *testing.T, args []string) {
	unlock, err := (&FileTokenStore{Dir: args[0]}).LockRefresh(context.Background(), llmprovider.ProviderOpenAI)
	if err != nil {
		t.Fatalf("hold the lock: %v", err)
	}
	fmt.Println("held")
	_, _ = io.Copy(io.Discard, os.Stdin)
	unlock()
}

// TestLockRefresh_SecureWhileHeldWindows (0103-MADR T18): while another
// process holds the .oslock open and locked, LockRefresh secures the file
// (ownerperm's handle asks no data access and shares all, so it opens), then
// waits for the lock as before, giving up with its "another process is
// refreshing" error; once the holder lets go, it takes the lock.
func TestLockRefresh_SecureWhileHeldWindows(t *testing.T) {
	dir := filepath.Join(opTempBase(t), "tokens")
	store := newStoreIn(t, dir)
	// The .oslock exists in the file form first, so the holder's own
	// LockRefresh finds it converged and takes no second handle.
	if err := lockRefreshIn(t, store); err != nil {
		t.Fatalf("fixture: the first LockRefresh: %v", err)
	}
	cmd := authChildCommand(t, "^TestHelperAuthChild$", "hold-lock", dir)
	in, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	var once sync.Once
	release := func() { once.Do(func() { _ = in.Close(); _ = cmd.Wait() }) }
	t.Cleanup(release)
	held := false
	for s := bufio.NewScanner(out); s.Scan(); {
		if strings.TrimSpace(s.Text()) == "held" {
			held = true
			break
		}
	}
	if !held {
		t.Fatal("the child did not hold the lock")
	}
	// The .oslock is then put in the inherited form, not the file form, so
	// this call writes it, through its second handle, while the holder has it
	// open.
	if err := opApplySDDL(lockFile(dir), "D:", opDACLSecurityInformation|opUnprotectedDACLInfo); err != nil {
		t.Fatal(err)
	}
	err = lockRefreshIn(t, store)
	if !errors.Is(err, llmprovider.ErrProviderUnavailable) || !strings.Contains(err.Error(), "another process is refreshing") {
		t.Errorf("LockRefresh while held = %v, want the wait's \"another process is refreshing\" error", err)
	}
	opAssertForm(t, lockFile(dir), false)
	release()
	if err := lockRefreshIn(t, store); err != nil {
		t.Errorf("LockRefresh once the holder let go = %v, want the lock", err)
	}
}

// TestFileTokenStore_SaveAsAdministratorsOwner (0103-MADR T22): an elevated
// Save whose default owner is Administrators creates its temp file owned by
// Administrators; SecureFile makes it the user's, in the file form, before
// its first byte, and the saved file holds that form.
func TestFileTokenStore_SaveAsAdministratorsOwner(t *testing.T) {
	dir := filepath.Join(opTempBase(t), "tokens")
	store := newStoreIn(t, dir)
	restrict, before := tokenStoreRestrict, tokenStoreBeforeWrite
	t.Cleanup(func() { tokenStoreRestrict, tokenStoreBeforeWrite = restrict, before })
	var ownerBefore string
	firstByte := false
	tokenStoreRestrict = func(f *os.File) error {
		ownerBefore = opOwnerOf(t, f.Name())
		return restrict(f)
	}
	tokenStoreBeforeWrite = func(name string) {
		firstByte = true
		opAssertForm(t, name, false)
	}
	s := testSession("at-admins", "rt-admins", time.Now().Add(time.Hour))
	asAdmins(t, func() {
		if err := store.Save(context.Background(), llmprovider.ProviderOpenAI, s); err != nil {
			t.Errorf("Save as Administrators: %v", err)
		}
	})
	if ownerBefore != opSIDAdministrators || !firstByte {
		t.Fatalf("fixture: the temp file was owned by %q before SecureFile (first byte reached: %v), want Administrators",
			ownerBefore, firstByte)
	}
	opAssertForm(t, sessionPath(dir, llmprovider.ProviderOpenAI), false)
}

// TestLockRefresh_LinkedLockFileWindows (0103-MADR T28): an .oslock that is
// a symbolic link makes LockRefresh fail with an error matching
// ErrProviderUnavailable (SecureFile's reopen finds the link, not the file
// the open followed to); the target is untouched.
func TestLockRefresh_LinkedLockFileWindows(t *testing.T) {
	base := opTempBase(t)
	dir := filepath.Join(base, "tokens")
	store := newStoreIn(t, dir)
	target := filepath.Join(base, "elsewhere.txt")
	asElevated(t, func() { opWriteFile(t, target, "x\n") })
	if err := os.Symlink(target, lockFile(dir)); err != nil {
		t.Fatalf("symlink: %v", err)
	}
	before := opMustSDDL(t, target)
	err := lockRefreshIn(t, store)
	linked := errors.Is(err, ownerperm.ErrLink) || errors.Is(err, ownerperm.ErrWrongKind)
	if !errors.Is(err, llmprovider.ErrProviderUnavailable) || !linked {
		t.Errorf("LockRefresh on a linked .oslock = %v, want ErrProviderUnavailable over ownerperm.ErrLink or ErrWrongKind", err)
	}
	if after := opMustSDDL(t, target); after != before {
		t.Errorf("the link's target was written: %q became %q", before, after)
	}
}

// TestLockRefresh_HardLinkedLockFileWindows (0103-MADR T31): an .oslock that
// is a hard link to a file owned by Administrators makes LockRefresh fail
// with an error matching ErrProviderUnavailable that wraps ownerperm.ErrLink;
// no lock is taken and the file is untouched (W4f).
func TestLockRefresh_HardLinkedLockFileWindows(t *testing.T) {
	base := opTempBase(t)
	dir := filepath.Join(base, "tokens")
	store := newStoreIn(t, dir)
	adm := filepath.Join(base, "adm.txt")
	asAdmins(t, func() {
		opWriteFile(t, adm, "")
		if err := os.Link(adm, lockFile(dir)); err != nil {
			t.Fatalf("link: %v", err)
		}
	})
	opRequireOwner(t, lockFile(dir), opSIDAdministrators, "A1")
	before := opMustSDDL(t, lockFile(dir))
	err := lockRefreshIn(t, store)
	if !errors.Is(err, llmprovider.ErrProviderUnavailable) || !errors.Is(err, ownerperm.ErrLink) {
		t.Errorf("LockRefresh on a hard-linked Administrators-owned .oslock = %v, want ErrProviderUnavailable over ownerperm.ErrLink", err)
	}
	if after := opMustSDDL(t, lockFile(dir)); after != before {
		t.Errorf("the hard-linked .oslock was written: %q became %q", before, after)
	}
	requireUnlocked(t, lockFile(dir))
}

// phase3Windows are the token store's tests that run on Windows, which
// T25's child runs with Administrators as its process default owner.
var phase3Windows = []string{
	"TestFileTokenStore_RoundTripPrivate",
	"TestFileTokenStore_RestrictsDirAndTempBeforeWrite",
	"TestNewFileTokenStore_ErrorKinds",
	"TestNewFileTokenStore_ErrorKinds_0048",
	"TestNewFileTokenStore_V1352DirConverged",
	"TestNewFileTokenStore_RewritesExtraEntries",
	"TestNewFileTokenStore_RefusesLinkWindows",
	"TestNewFileTokenStore_LinkedParentWindows",
	"TestNewFileTokenStore_ForeignOwnerWindows",
	"TestNewFileTokenStore_TakesOverAdministrators",
	"TestFileTokenStore_ExistingFilesWindows",
	"TestLockRefresh_ForeignOwnedLockFileWindows",
	"TestLockRefresh_SecureWhileHeldWindows",
	"TestFileTokenStore_SaveAsAdministratorsOwner",
	"TestLockRefresh_LinkedLockFileWindows",
	"TestLockRefresh_HardLinkedLockFileWindows",
	"TestFileTokenStore_ConcurrentProcesses",
	"TestTokenStoreDocsNameKinds",
}

// adminsOwnerCheckChild is the "admins-owner-check" role: it proves the
// child runs in CI's runner's state, a process default owner of
// Administrators and no privilege enabled, by its own token and by the
// owner of a temporary directory it makes.
func adminsOwnerCheckChild(t *testing.T, _ []string) {
	if o := opProcessOwner(t); o != opSIDAdministrators {
		t.Fatalf("the child's process default owner is %s, not Administrators", o)
	}
	tok, err := syscall.OpenCurrentProcessToken()
	if err != nil {
		t.Fatal(err)
	}
	on, err := opEnabledPrivileges(tok)
	tok.Close()
	if err != nil || len(on) != 0 {
		t.Fatalf("the child's process token has privileges enabled: %v (%v)", on, err)
	}
	opRequireOwner(t, t.TempDir(), opSIDAdministrators, "the child's state")
}

// TestFileTokenStore_AdministratorsDefaultOwnerProcess (0103-MADR T25): in a
// child process whose process token's default owner is Administrators and
// whose privileges are all disabled, CI's windows-2025 runner's state (C8),
// made with P0.12's setup for the moment the child starts, T1's round trip
// (its third case NewFileTokenStore(t.TempDir()) on an Administrators-owned
// leaf, as the module's tests do there) and the token store's other Windows
// tests pass. The default owner's restore is registered before anything
// else can fail (as ownerperm's W21 test).
func TestFileTokenStore_AdministratorsDefaultOwnerProcess(t *testing.T) {
	cmd := authChildCommand(t, "^(TestHelperAuthChild|"+strings.Join(phase3Windows, "|")+")$", "admins-owner-check")
	var out bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &out
	old := opSetProcessOwner(t, opSIDAdministrators)
	var once sync.Once
	restoreOwner := func() { once.Do(func() { opSetProcessOwner(t, old) }) }
	t.Cleanup(restoreOwner)
	restore := opDisableProcessPrivileges(t)
	err := cmd.Start()
	restore()
	restoreOwner()
	if err != nil {
		t.Fatalf("start the child: %v", err)
	}
	werr := cmd.Wait()
	var missing []string
	for _, name := range append([]string{"TestHelperAuthChild"}, phase3Windows...) {
		if !strings.Contains(out.String(), "--- PASS: "+name+" ") {
			missing = append(missing, name)
		}
	}
	if werr != nil || len(missing) > 0 {
		t.Errorf("with Administrators as the process default owner: exit %v; not passed: %v; the child's output:\n%s",
			werr, missing, out.String())
	}
}
