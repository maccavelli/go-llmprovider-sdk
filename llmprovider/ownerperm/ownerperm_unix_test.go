//go:build unix

package ownerperm

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

// The Unix rows of 0103-MADR, and the internal package's tests ported
// (0103-MADR D5).

// mode is path's permission bits, or a fatal error.
func mode(t *testing.T, path string) fs.FileMode {
	t.Helper()
	fi, err := os.Lstat(path)
	if err != nil {
		t.Fatal(err)
	}
	return fi.Mode().Perm()
}

// dirAt makes dir with perm, whatever the umask.
func dirAt(t *testing.T, dir string, perm fs.FileMode) {
	t.Helper()
	if err := os.Mkdir(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(dir, perm); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(dir, 0o700) })
}

// requireKind checks err is a *fs.PathError with Op EnsureDir, path, and
// target inside.
func requireKind(t *testing.T, err error, path string, target error) {
	t.Helper()
	var pe *fs.PathError
	if !errors.As(err, &pe) || pe.Op != "EnsureDir" || pe.Path != path || !errors.Is(err, target) {
		t.Errorf("err = %v, want a *fs.PathError{Op: EnsureDir, Path: %s} over %v", err, path, target)
	}
}

// TestEnsureDirAndSecureFile_Modes (U2, U12; ported
// TestMkdirAllAndFile_Modes): the directory is created 0o700 and SecureFile
// sets 0o600.
func TestEnsureDirAndSecureFile_Modes(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "tokens")
	if err := EnsureDir(dir); err != nil {
		t.Fatalf("EnsureDir: %v", err)
	}
	if m := mode(t, dir); m != 0o700 {
		t.Fatalf("dir mode = %v, want 0700", m)
	}
	f, err := os.OpenFile(filepath.Join(dir, "s.json"), os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := SecureFile(f); err != nil {
		t.Fatalf("SecureFile: %v", err)
	}
	if fi, err := f.Stat(); err != nil || fi.Mode().Perm() != 0o600 {
		t.Fatalf("file mode = %v (%v), want 0600", fi.Mode().Perm(), err)
	}
}

// TestEnsureDir_FreshUnix (U2): a new directory is 0o700 under any umask,
// one that leaves the owner without write included, owned by the uid.
func TestEnsureDir_FreshUnix(t *testing.T) {
	for _, umask := range []int{0o022, 0o077, 0o277} {
		dir := filepath.Join(t.TempDir(), "tokens")
		old := syscall.Umask(umask)
		err := EnsureDir(dir)
		syscall.Umask(old)
		if err != nil {
			t.Fatalf("umask %o: EnsureDir: %v", umask, err)
		}
		if m := mode(t, dir); m != 0o700 {
			t.Errorf("umask %o: mode = %v, want 0700", umask, m)
		}
		fi, err := os.Lstat(dir)
		if err != nil {
			t.Fatal(err)
		}
		if uid, ok := statOwner(fi); !ok || uid != os.Getuid() {
			t.Errorf("umask %o: owner %d, %t, want %d", umask, uid, ok, os.Getuid())
		}
	}
}

// TestEnsureDir_ForeignOwnerUnix (U3; ported
// TestMkdirAll_RefusesForeignOwner): a directory another uid owns, or whose
// owner cannot be read, is refused with a *ForeignOwnerError holding the
// uid, -1 when unreadable, and left as it is.
func TestEnsureDir_ForeignOwnerUnix(t *testing.T) {
	t.Cleanup(func() { ownerOf = statOwner })
	for name, c := range map[string]struct {
		owner func(fs.FileInfo) (int, bool)
		uid   int
	}{
		"another user": {func(fs.FileInfo) (int, bool) { return os.Getuid() + 1, true }, os.Getuid() + 1},
		"unreadable":   {func(fs.FileInfo) (int, bool) { return 0, false }, -1},
	} {
		t.Run(name, func(t *testing.T) {
			dir := filepath.Join(t.TempDir(), "tokens")
			dirAt(t, dir, 0o777)
			ownerOf = c.owner
			err := EnsureDir(dir)
			ownerOf = statOwner
			var fe *ForeignOwnerError
			if !errors.As(err, &fe) || fe.Owner.UID != c.uid {
				t.Fatalf("err = %v, want a *ForeignOwnerError with uid %d", err, c.uid)
			}
			requireKind(t, err, dir, err)
			if m := mode(t, dir); m != 0o777 {
				t.Errorf("dir mode = %v; a refused directory must not be changed", m)
			}
		})
	}
}

// TestEnsureDir_RefusesLinkUnix (U4; ported TestMkdirAll_RefusesSymlink): a
// symlink to a directory, to a file, or dangling, is ErrLink at the Lstat,
// before any chmod is tried, and the target is not changed.
func TestEnsureDir_RefusesLinkUnix(t *testing.T) {
	n := countChmods(t)
	base := t.TempDir()
	target := filepath.Join(base, "elsewhere")
	dirAt(t, target, 0o755)
	file := filepath.Join(base, "file")
	if err := os.WriteFile(file, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	for name, to := range map[string]string{"to a directory": target, "to a file": file,
		"dangling": filepath.Join(base, "gone")} {
		t.Run(name, func(t *testing.T) {
			link := filepath.Join(t.TempDir(), "tokens")
			if err := os.Symlink(to, link); err != nil {
				t.Fatal(err)
			}
			requireKind(t, EnsureDir(link), link, ErrLink)
		})
	}
	if *n != 0 {
		t.Errorf("%d chmod(s) tried on a link, want 0: the Lstat refuses it first", *n)
	}
	if m := mode(t, target); m != 0o755 {
		t.Errorf("the link's target mode = %v, want 0755 unchanged", m)
	}
	if _, err := os.Lstat(filepath.Join(base, "gone")); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("a dangling link's target was made: %v", err)
	}
}

// TestEnsureDir_LeafIsFileUnix (U4): a file is ErrWrongKind and unchanged.
func TestEnsureDir_LeafIsFileUnix(t *testing.T) {
	file := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(file, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	requireKind(t, EnsureDir(file), file, ErrWrongKind)
	if m := mode(t, file); m != 0o644 {
		t.Errorf("file mode = %v, want 0644 unchanged", m)
	}
}

// TestEnsureDir_UnderAFile (ported TestMkdirAll_UnderAFile): a path under a
// regular file is a *fs.PathError and is not made.
func TestEnsureDir_UnderAFile(t *testing.T) {
	file := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	err := EnsureDir(filepath.Join(file, "tokens"))
	var pe *fs.PathError
	if !errors.As(err, &pe) {
		t.Fatalf("err = %v, want a *fs.PathError", err)
	}
}

// countChmods counts the package's directory chmod calls, EnsureDir's and
// Repair's, until the test ends.
func countChmods(t *testing.T) *int {
	t.Helper()
	n := new(int)
	orig, origDir := chmod, chmodDir
	chmod = func(name string, m fs.FileMode) error { *n++; return orig(name, m) }
	chmodDir = func(name string, want fs.FileInfo, m fs.FileMode) error { *n++; return origDir(name, want, m) }
	t.Cleanup(func() { chmod, chmodDir = orig, origDir })
	return n
}

// TestEnsureDir_ConvergedNoChmodUnix (U5): a 0o700 directory the uid owns
// is not changed; a 0o755 one is changed once.
func TestEnsureDir_ConvergedNoChmodUnix(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "tokens")
	dirAt(t, dir, 0o755)
	n := countChmods(t)
	for range 2 {
		if err := EnsureDir(dir); err != nil {
			t.Fatal(err)
		}
	}
	if *n != 1 {
		t.Errorf("chmods = %d over two calls, want 1", *n)
	}
}

// TestEnsureDir_RemovesGroupOtherUnix (U10): every group and other bit is
// removed.
func TestEnsureDir_RemovesGroupOtherUnix(t *testing.T) {
	for _, m := range []fs.FileMode{0o755, 0o750, 0o777} {
		dir := filepath.Join(t.TempDir(), "tokens")
		dirAt(t, dir, m)
		if err := EnsureDir(dir); err != nil {
			t.Fatal(err)
		}
		if got := mode(t, dir); got != 0o700 {
			t.Errorf("%v became %v, want 0700", m, got)
		}
	}
}

// TestEnsureDir_RestoresOwnerBitsUnix (U10b): an owner missing a bit gets
// 0o700. 0o300, which the owner cannot read, needs the OS's fallback, so it
// is held only where one is probed (Linux, macOS); another Unix refuses it
// (U16f, TestEnsureDir_ModeClassesOtherUnix).
func TestEnsureDir_RestoresOwnerBitsUnix(t *testing.T) {
	classes := []fs.FileMode{0o500}
	if fallbackProbed {
		classes = append(classes, 0o300)
	}
	for _, m := range classes {
		dir := filepath.Join(t.TempDir(), "tokens")
		dirAt(t, dir, m)
		if err := EnsureDir(dir); err != nil {
			t.Fatal(err)
		}
		if got := mode(t, dir); got != 0o700 {
			t.Errorf("%v became %v, want 0700", m, got)
		}
	}
}

// TestSecureFile_Unix (U12): a held file becomes 0o600 through its handle.
func TestSecureFile_Unix(t *testing.T) {
	name := filepath.Join(t.TempDir(), "s.json")
	f, err := os.OpenFile(name, os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := os.Chmod(name, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := SecureFile(f); err != nil {
		t.Fatal(err)
	}
	if m := mode(t, name); m != 0o600 {
		t.Errorf("mode = %v, want 0600", m)
	}
}

// TestCurrentUser_Unix (U13): the uid, with no SID and no name.
func TestCurrentUser_Unix(t *testing.T) {
	if os.Getuid() == 0 {
		t.Skip("run as root, where a plant returning uid 0 could not fail")
	}
	u, err := CurrentUser()
	if err != nil || u.UID != os.Getuid() || u.SID != "" || u.Name != "" {
		t.Errorf("CurrentUser = %+v, %v; want UID %d only", u, err, os.Getuid())
	}
}

// TestWithSystem_Unix (U15): WithSystem changes nothing.
func TestWithSystem_Unix(t *testing.T) {
	for _, opts := range [][]Option{nil, {WithSystem()}, {nil, WithSystem()}} {
		dir := filepath.Join(t.TempDir(), "tokens")
		dirAt(t, dir, 0o755)
		if err := EnsureDir(dir, opts...); err != nil {
			t.Fatal(err)
		}
		f, err := os.OpenFile(filepath.Join(dir, "s.json"), os.O_CREATE|os.O_RDWR, 0o644)
		if err != nil {
			t.Fatal(err)
		}
		err = SecureFile(f, opts...)
		f.Close()
		if err != nil {
			t.Fatal(err)
		}
		if d, fm := mode(t, dir), mode(t, f.Name()); d != 0o700 || fm != 0o600 {
			t.Errorf("options %d: modes %v, %v, want 0700, 0600", len(opts), d, fm)
		}
		di, derr := Inspect(dir, opts...)
		fi, ferr := Inspect(f.Name(), opts...)
		if derr != nil || ferr != nil || di.Private != FormDir || fi.Private != FormFile {
			t.Errorf("options %d: Inspect %+v (%v), %+v (%v); want FormDir, FormFile", len(opts), di, derr, fi, ferr)
		}
		if err := Repair(dir, FormDir, opts...); err != nil {
			t.Errorf("options %d: Repair: %v", len(opts), err)
		}
	}
}

// TestErrors_WrapAndName (X1, Unix): each error is a *fs.PathError with the
// function as Op, the path, and the kind reachable by errors.Is.
func TestErrors_WrapAndName(t *testing.T) {
	base := t.TempDir()
	file := filepath.Join(base, "file")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(base, "link")
	if err := os.Symlink(base, link); err != nil {
		t.Fatal(err)
	}
	requireKind(t, EnsureDir(file), file, ErrWrongKind)
	requireKind(t, EnsureDir(link), link, ErrLink)
	if os.Getuid() != 0 {
		locked := filepath.Join(base, "locked")
		dirAt(t, locked, 0o000)
		inside := filepath.Join(locked, "tokens")
		err := EnsureDir(inside)
		requireKind(t, err, inside, fs.ErrPermission)
		var errno syscall.Errno
		if !errors.As(err, &errno) || errno != syscall.EACCES {
			t.Errorf("err = %v, want EACCES by errors.As", err)
		}
	}
	f, err := os.Open(file)
	if err != nil {
		t.Fatal(err)
	}
	f.Close()
	err = SecureFile(f)
	var pe *fs.PathError
	if !errors.As(err, &pe) || pe.Op != "SecureFile" || pe.Path != file || !errors.Is(err, fs.ErrClosed) {
		t.Errorf("SecureFile on a closed file: %v, want a *fs.PathError{Op: SecureFile} over fs.ErrClosed", err)
	}
	orig := chmod
	chmod = func(string, fs.FileMode) error { return &fs.PathError{Op: "chmod", Path: "x", Err: syscall.EROFS} }
	t.Cleanup(func() { chmod = orig })
	ro := filepath.Join(base, "ro")
	dirAt(t, ro, 0o755)
	requireKind(t, EnsureDir(ro), ro, syscall.EROFS)
}

// requireDirectPathErr checks that err is itself a *fs.PathError with Op
// EnsureDir and path, over target (0103-MADR X1b).
func requireDirectPathErr(t *testing.T, err error, path string, target error) {
	t.Helper()
	pe, ok := err.(*fs.PathError) //nolint:errorlint // X1b, X1c: the error itself, not one it wraps
	if !ok || pe.Op != "EnsureDir" || pe.Path != path || !errors.Is(err, target) {
		t.Errorf("err = %v (%T), want a *fs.PathError{Op: EnsureDir, Path: %s} itself over %v", err, err, path, target)
	}
}

// TestEnsureDir_LeafCreateFailedOp (X1b, Unix): creating the leaf itself
// failing, its parent present, is EnsureDir's *fs.PathError, not
// os.MkdirAll's mkdir one, and os.IsPermission holds.
func TestEnsureDir_LeafCreateFailedOp(t *testing.T) {
	if os.Getuid() == 0 {
		t.Skip("run as root, which creates the leaf in a 0o500 parent, so the case cannot be made")
	}
	parent := filepath.Join(t.TempDir(), "parent")
	dirAt(t, parent, 0o500)
	leaf := filepath.Join(parent, "tokens")
	err := EnsureDir(leaf)
	requireDirectPathErr(t, err, leaf, syscall.EACCES)
	if !os.IsPermission(err) {
		t.Errorf("os.IsPermission(%v) = false", err)
	}
	if _, serr := os.Lstat(leaf); !errors.Is(serr, fs.ErrNotExist) {
		t.Errorf("the leaf exists: %v", serr)
	}
}

// TestEnsureDir_LinkSwappedBeforeChmodUnix (U16e): a leaf replaced with a
// symbolic link to a directory between the Lstat and the chmod is ErrLink,
// and the link's target keeps its mode.
func TestEnsureDir_LinkSwappedBeforeChmodUnix(t *testing.T) {
	base := t.TempDir()
	target := filepath.Join(base, "elsewhere")
	dirAt(t, target, 0o755)
	dir := filepath.Join(base, "tokens")
	dirAt(t, dir, 0o755)
	beforeChmod = func(p string) {
		if err := os.Rename(p, p+".old"); err != nil {
			t.Errorf("swap: rename: %v", err)
			return
		}
		if err := os.Symlink(target, p); err != nil {
			t.Errorf("swap: symlink: %v", err)
		}
	}
	t.Cleanup(func() { beforeChmod = nil })
	requireKind(t, EnsureDir(dir), dir, ErrLink)
	if m := mode(t, target); m != 0o755 {
		t.Errorf("the link's target mode = %v, want 0755 unchanged", m)
	}
}

// noSys is a FileInfo with no system data.
type noSys struct{}

func (noSys) Name() string       { return "x" }
func (noSys) Size() int64        { return 0 }
func (noSys) Mode() fs.FileMode  { return fs.ModeDir }
func (noSys) ModTime() time.Time { return time.Time{} }
func (noSys) IsDir() bool        { return true }
func (noSys) Sys() any           { return nil }

// TestStatOwner (ported): the owner of a directory the test made is the
// current user; a FileInfo with no system data has no owner.
func TestStatOwner(t *testing.T) {
	fi, err := os.Lstat(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if uid, ok := statOwner(fi); !ok || uid != os.Getuid() {
		t.Errorf("statOwner = %d, %t; want %d, true", uid, ok, os.Getuid())
	}
	if _, ok := statOwner(noSys{}); ok {
		t.Error("statOwner read an owner from no system data")
	}
}
