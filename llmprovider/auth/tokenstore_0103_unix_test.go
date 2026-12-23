//go:build unix

package auth

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"testing"

	"github.com/maccavelli/go-llmprovider-sdk/llmprovider"
	"github.com/maccavelli/go-llmprovider-sdk/llmprovider/ownerperm"
)

// 0103-MADR's Unix token-store rows: T1, T3 to T5, T6's links and T7, on
// the public llmprovider/ownerperm (D5).

// inStep runs fn: on Unix a call needs no step.
func inStep(_ testing.TB, fn func()) { fn() }

// scratchBase is a new temporary directory.
func scratchBase(t testing.TB) string { return t.TempDir() }

// startStoresChild starts T19's child as it is.
func startStoresChild(t *testing.T, cmd *exec.Cmd) {
	t.Helper()
	if err := cmd.Start(); err != nil {
		t.Fatalf("start the child: %v", err)
	}
}

// permOf is path's permission bits, not following a link.
func permOf(t *testing.T, path string) fs.FileMode {
	t.Helper()
	fi, err := os.Lstat(path)
	if err != nil {
		t.Fatal(err)
	}
	return fi.Mode().Perm()
}

// requirePrivateStore checks a token directory is 0o700 and its session
// file 0o600 (0103-MADR T19).
func requirePrivateStore(t *testing.T, dir string) {
	t.Helper()
	if got := permOf(t, dir); got != 0o700 {
		t.Errorf("%s: mode %o, want 0700", dir, got)
	}
	if got := permOf(t, sessionPath(dir, llmprovider.ProviderOpenAI)); got != 0o600 {
		t.Errorf("%s's session: mode %o, want 0600", dir, got)
	}
}

// chmodAt sets path's mode, whatever the umask, restoring 0o700 at the
// end so the temporary directory can be removed.
func chmodAt(t *testing.T, path string, mode fs.FileMode) {
	t.Helper()
	if err := os.Chmod(path, mode); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(path, 0o700) })
}

// skipAsRoot skips a case whose refusal root does not meet.
func skipAsRoot(t *testing.T) {
	t.Helper()
	if os.Getuid() == 0 {
		t.Skip("run as root, whose permission checks do not refuse this case")
	}
}

// TestFileTokenStore_RoundTripPrivate (0103-MADR T1, Unix): a new token
// directory is 0o700 and its session, client and .oslock files 0o600, read
// with ownerperm.Inspect; what was saved loads back.
func TestFileTokenStore_RoundTripPrivate(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "tokens")
	store, files := roundTrip(t, dir)
	requireInspectForm(t, dir, ownerperm.FormDir)
	for _, f := range files {
		requireInspectForm(t, f, ownerperm.FormFile)
	}
	requireDeleted(t, store)
}

// TestNewFileTokenStore_TightensLooseDirUnix (0103-MADR T3): an existing
// token directory with any group or other bit becomes 0o700, and the
// sessions in it load.
func TestNewFileTokenStore_TightensLooseDirUnix(t *testing.T) {
	for _, mode := range []fs.FileMode{0o755, 0o750, 0o777, 0o710} {
		t.Run(mode.String(), func(t *testing.T) {
			dir := filepath.Join(t.TempDir(), "tokens")
			if err := os.Mkdir(dir, 0o700); err != nil {
				t.Fatal(err)
			}
			want := savedIn(t, dir, llmprovider.ProviderOpenAI)
			chmodAt(t, dir, mode)
			store, err := NewFileTokenStore(dir)
			if err != nil {
				t.Fatalf("NewFileTokenStore: %v", err)
			}
			if got := permOf(t, dir); got != 0o700 {
				t.Errorf("%o became %o, want 0700", mode, got)
			}
			requireLoads(t, store, llmprovider.ProviderOpenAI, want)
		})
	}
}

// TestNewFileTokenStore_RestoresOwnerBitsUnix (0103-MADR T4): an existing
// token directory at 0o500 becomes 0o700, so Save works.
func TestNewFileTokenStore_RestoresOwnerBitsUnix(t *testing.T) {
	skipAsRoot(t)
	dir := filepath.Join(t.TempDir(), "tokens")
	if err := os.Mkdir(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	want := savedIn(t, dir, llmprovider.ProviderOpenAI)
	chmodAt(t, dir, 0o500)
	store, err := NewFileTokenStore(dir)
	if err != nil {
		t.Fatalf("NewFileTokenStore: %v", err)
	}
	if got := permOf(t, dir); got != 0o700 {
		t.Errorf("0500 became %o, want 0700", got)
	}
	requireLoads(t, store, llmprovider.ProviderOpenAI, want)
	if err := store.Save(context.Background(), llmprovider.ProviderOpenAI, want); err != nil {
		t.Errorf("Save in the restored directory: %v", err)
	}
}

// TestFileTokenStore_LooseFilesUnix (0103-MADR T5): session, client and
// .oslock files at 0o644 load as they are; each is 0o600 after its save, and
// the .oslock after LockRefresh.
func TestFileTokenStore_LooseFilesUnix(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	store, err := NewFileTokenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	want := savedIn(t, dir, llmprovider.ProviderOpenAI)
	client := ClientRecord{ClientID: "oaiapp_loose", HostID: "urn:uuid:loose"}
	if err := store.SaveClient(ctx, llmprovider.ProviderOpenAI, client); err != nil {
		t.Fatal(err)
	}
	session, clientFile, lock := sessionPath(dir, llmprovider.ProviderOpenAI), filepath.Join(dir, "openai.client"),
		filepath.Join(dir, "openai.oslock")
	if err := os.WriteFile(lock, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{session, clientFile, lock} {
		chmodAt(t, p, 0o644)
	}
	requireLoads(t, store, llmprovider.ProviderOpenAI, want)
	if got, err := store.LoadClient(ctx, llmprovider.ProviderOpenAI); err != nil || got != client {
		t.Errorf("LoadClient of a 0644 file = %+v, %v; want %+v", got, err, client)
	}
	if err := store.Save(ctx, llmprovider.ProviderOpenAI, want); err != nil {
		t.Fatal(err)
	}
	if err := store.SaveClient(ctx, llmprovider.ProviderOpenAI, client); err != nil {
		t.Fatal(err)
	}
	unlock, err := store.LockRefresh(ctx, llmprovider.ProviderOpenAI)
	if err != nil {
		t.Fatal(err)
	}
	unlock()
	for _, p := range []string{session, clientFile, lock} {
		if got := permOf(t, p); got != 0o600 {
			t.Errorf("%s: mode %o after its save or LockRefresh, want 0600", filepath.Base(p), got)
		}
	}
}

// osErrorKindCases are T6's links and T7's foreign owner (0103-MADR): a
// symbolic link to a directory, a dangling one and one to a file are
// ownerperm.ErrLink, the target unchanged; a directory another uid owns,
// the root directory, is a *ownerperm.ForeignOwnerError with that uid, its
// mode unchanged. (A directory with no readable owner cannot be made from
// here; ownerperm's U3 test reaches it through its seam.)
func osErrorKindCases(t *testing.T, base string) []errorKindCase {
	target := filepath.Join(base, "target")
	if err := os.Mkdir(target, 0o700); err != nil {
		t.Fatal(err)
	}
	chmodAt(t, target, 0o755)
	file := filepath.Join(base, "target-file")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	var cases []errorKindCase
	for name, to := range map[string]string{"a link to a directory": target, "a dangling link": filepath.Join(base, "gone"),
		"a link to a file": file} {
		link := filepath.Join(base, "link-"+filepath.Base(to))
		if err := os.Symlink(to, link); err != nil {
			t.Fatal(err)
		}
		cases = append(cases, errorKindCase{name, link, func(t *testing.T, err error) {
			requireMkdirKind(t, err, link, ownerperm.ErrLink)
			if got := permOf(t, target); got != 0o755 {
				t.Errorf("the link's target became %o, want 0755 unchanged", got)
			}
		}})
	}
	root := string(filepath.Separator)
	fi, err := os.Lstat(root)
	if err != nil {
		t.Fatal(err)
	}
	rootUID := int(fi.Sys().(*syscall.Stat_t).Uid)
	if rootUID != os.Getuid() {
		cases = append(cases, errorKindCase{"another uid's directory", root, func(t *testing.T, err error) {
			var pe *fs.PathError
			var fe *ownerperm.ForeignOwnerError
			if !errors.As(err, &pe) || pe.Path != root || !errors.As(err, &fe) || fe.Owner.UID != rootUID {
				t.Errorf("err = %v, want a *fs.PathError for %s with a *ownerperm.ForeignOwnerError of uid %d", err, root, rootUID)
			}
			if after, err := os.Lstat(root); err != nil || after.Mode() != fi.Mode() {
				t.Errorf("%s's mode %v became %v (%v)", root, fi.Mode(), after.Mode(), err)
			}
		}})
	}
	return cases
}
