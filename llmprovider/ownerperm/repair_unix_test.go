//go:build unix

package ownerperm

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sync"
	"syscall"
	"testing"
)

// Phase 2's Unix rows of 0103-MADR: Inspect (U7), Repair (U8, U8b to U8f)
// and two processes on one path (U11).

// requireRepairErr checks err is a *fs.PathError with Op Repair, path, and
// target inside.
func requireRepairErr(t *testing.T, err error, path string, target error) {
	t.Helper()
	var pe *fs.PathError
	if !errors.As(err, &pe) || pe.Op != "Repair" || pe.Path != path || !errors.Is(err, target) {
		t.Errorf("err = %v, want a *fs.PathError{Op: Repair, Path: %s} over %v", err, path, target)
	}
}

// fileAt makes a regular file at p with perm, whatever the umask.
func fileAt(t *testing.T, p string, perm fs.FileMode) {
	t.Helper()
	if err := os.WriteFile(p, []byte("x\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(p, perm); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(p, 0o600) })
}

// TestInspect_Unix (U7): Inspect reports the Lstat's uid, mode, kind and
// link, never following a link, and the private form; it changes nothing.
func TestInspect_Unix(t *testing.T) {
	base := t.TempDir()
	priv := filepath.Join(base, "priv")
	dirAt(t, priv, 0o700)
	loose := filepath.Join(base, "loose")
	dirAt(t, loose, 0o755)
	file := filepath.Join(base, "f")
	fileAt(t, file, 0o600)
	wide := filepath.Join(base, "wide")
	fileAt(t, wide, 0o644)
	link := filepath.Join(base, "link")
	if err := os.Symlink(priv, link); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		path         string
		isDir, isLnk bool
		perm         fs.FileMode
		form         Form
	}{
		{priv, true, false, 0o700, FormDir},
		{loose, true, false, 0o755, FormNone},
		{file, false, false, 0o600, FormFile},
		{wide, false, false, 0o644, FormNone},
		{link, false, true, 0o755, FormNone},
	} {
		info, err := Inspect(c.path)
		if err != nil {
			t.Errorf("%s: %v", c.path, err)
			continue
		}
		if info.UID != os.Getuid() || info.IsDir != c.isDir || info.Link != c.isLnk || info.Private != c.form ||
			info.OwnerSID != "" || info.OwnerName != "" || info.Unreadable {
			t.Errorf("%s: Inspect = %+v; want UID %d, IsDir %v, Link %v, Private %d", c.path, info, os.Getuid(), c.isDir,
				c.isLnk, c.form)
		}
		if !c.isLnk && info.Mode.Perm() != c.perm {
			t.Errorf("%s: Mode %v, want %v", c.path, info.Mode, c.perm)
		}
	}
	if m := mode(t, loose); m != 0o755 {
		t.Errorf("Inspect changed a mode: %v", m)
	}
	t.Cleanup(func() { ownerOf = statOwner })
	ownerOf = func(fs.FileInfo) (int, bool) { return os.Getuid() + 1, true }
	info, err := Inspect(priv)
	ownerOf = func(fs.FileInfo) (int, bool) { return 0, false }
	unread, uerr := Inspect(priv)
	ownerOf = statOwner
	if err != nil || info.UID != os.Getuid()+1 || info.Private != FormNone {
		t.Errorf("another uid's 0o700 directory: %+v, %v; want its uid and FormNone", info, err)
	}
	if uerr != nil || unread.UID != -1 || unread.Private != FormNone {
		t.Errorf("an unreadable owner: %+v, %v; want UID -1 and FormNone", unread, uerr)
	}
}

// TestRepair_Unix (U8): FormDir sets 0o700, FormFile 0o600, FormNone
// nothing, on every call; another uid, a link, an absent path and a kind
// the form is not for are refused, with nothing changed; nothing is
// chowned.
func TestRepair_Unix(t *testing.T) {
	base := t.TempDir()
	dir := filepath.Join(base, "d")
	dirAt(t, dir, 0o755)
	file := filepath.Join(base, "f")
	fileAt(t, file, 0o644)
	n := countChmods(t)
	for _, c := range []struct {
		path string
		form Form
		want fs.FileMode
	}{{dir, FormNone, 0o755}, {file, FormNone, 0o644}, {dir, FormDir, 0o700}, {dir, FormDir, 0o700},
		{file, FormFile, 0o600}, {file, FormFile, 0o600}} {
		if err := Repair(c.path, c.form); err != nil {
			t.Errorf("Repair(%s, %d): %v", c.path, c.form, err)
		}
		if m := mode(t, c.path); m != c.want {
			t.Errorf("Repair(%s, %d): mode %v, want %v", c.path, c.form, m, c.want)
		}
	}
	if *n != 2 {
		t.Errorf("directory chmods = %d over two FormDir calls, the second on a converged directory, want 2 (D2)", *n)
	}
	link := filepath.Join(base, "l")
	if err := os.Symlink(dir, link); err != nil {
		t.Fatal(err)
	}
	for _, f := range []Form{FormNone, FormDir, FormFile} {
		requireRepairErr(t, Repair(link, f), link, ErrLink)
	}
	requireRepairErr(t, Repair(file, FormDir), file, ErrWrongKind)
	requireRepairErr(t, Repair(dir, FormFile), dir, ErrWrongKind)
	requireRepairErr(t, Repair(filepath.Join(base, "gone"), FormFile), filepath.Join(base, "gone"), fs.ErrNotExist)
	if err := os.Chmod(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(file, 0o644); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ownerOf = statOwner })
	ownerOf = func(fs.FileInfo) (int, bool) { return os.Getuid() + 1, true }
	for _, c := range []struct {
		path string
		form Form
	}{{dir, FormDir}, {file, FormFile}, {dir, FormNone}} {
		err := Repair(c.path, c.form)
		var fe *ForeignOwnerError
		if !errors.As(err, &fe) || fe.Owner.UID != os.Getuid()+1 {
			t.Errorf("Repair(%s, %d) of another uid's entry: %v, want a *ForeignOwnerError", c.path, c.form, err)
		}
		requireRepairErr(t, err, c.path, err)
	}
	ownerOf = statOwner
	if d, f := mode(t, dir), mode(t, file); d != 0o755 || f != 0o644 {
		t.Errorf("refused entries changed: %v, %v", d, f)
	}
}

// repairModeClasses repairs a fresh entry per class with form and checks
// that each class in ok becomes want, and each in refused is EACCES and
// unchanged.
func repairModeClasses(t *testing.T, form Form, want fs.FileMode, ok, refused []fs.FileMode) {
	t.Helper()
	if os.Getuid() == 0 {
		t.Skip("run as root, which opens every mode for reading, so neither the fallback nor the refusal is reached")
	}
	mk := func(p string, m fs.FileMode) {
		if form == FormDir {
			dirAt(t, p, m)
		} else {
			fileAt(t, p, m)
		}
	}
	for _, m := range ok {
		p := filepath.Join(t.TempDir(), "e")
		mk(p, m)
		if err := Repair(p, form); err != nil {
			t.Errorf("%v: Repair: %v", m, err)
			continue
		}
		if got := mode(t, p); got != want {
			t.Errorf("%v became %v, want %v", m, got, want)
		}
	}
	for _, m := range refused {
		p := filepath.Join(t.TempDir(), "e")
		mk(p, m)
		err := Repair(p, form)
		requireRepairErr(t, err, p, syscall.EACCES)
		if !os.IsPermission(err) {
			t.Errorf("%v: os.IsPermission(%v) = false", m, err)
		}
		if got := mode(t, p); got != m {
			t.Errorf("a refused %v entry became %v", m, got)
		}
	}
}

// TestRepair_LinkSwappedBeforeChmodUnix (U8f): an entry replaced between
// the Lstat and the change, with a symbolic link (to a directory, to a
// file) or, for FormFile, with another file, is refused, and the link's
// target or the other file keeps its mode.
func TestRepair_LinkSwappedBeforeChmodUnix(t *testing.T) {
	t.Cleanup(func() { beforeChmod = nil })
	for _, c := range []struct {
		name string
		form Form
		swap string // "link" or "file"
		want error
	}{{"dir-link", FormDir, "link", ErrLink}, {"file-link", FormFile, "link", ErrLink},
		{"file-other", FormFile, "file", ErrWrongKind}} {
		t.Run(c.name, func(t *testing.T) {
			base := t.TempDir()
			target, p := filepath.Join(base, "elsewhere"), filepath.Join(base, "entry")
			if c.form == FormDir {
				dirAt(t, target, 0o755)
				dirAt(t, p, 0o755)
			} else {
				fileAt(t, target, 0o644)
				fileAt(t, p, 0o644)
			}
			ran := false
			beforeChmod = func(q string) {
				ran = true
				if err := os.Rename(q, q+".old"); err != nil {
					t.Errorf("swap: rename: %v", err)
					return
				}
				var err error
				if c.swap == "link" {
					err = os.Symlink(target, q)
				} else {
					err = os.Rename(target, q)
					target = q
				}
				if err != nil {
					t.Errorf("swap: %v", err)
				}
			}
			err := Repair(p, c.form)
			beforeChmod = nil
			if !ran {
				t.Fatal("the swap did not run")
			}
			requireRepairErr(t, err, p, c.want)
			want := fs.FileMode(0o755)
			if c.form == FormFile {
				want = 0o644
			}
			if m := mode(t, target); m != want {
				t.Errorf("the swapped-in entry's mode = %v, want %v unchanged", m, want)
			}
		})
	}
}

// TestRepair_DirSwappedBeforeChmodUnix (U8g): a directory replaced between
// the Lstat and the change by another directory of the uid is refused with
// ErrWrongKind, and the other directory keeps its mode: one the owner can
// read (the O_RDONLY handle), and, where a fallback is probed, one it
// cannot (0o300, the Linux O_PATH or macOS O_SEARCH handle).
func TestRepair_DirSwappedBeforeChmodUnix(t *testing.T) {
	t.Cleanup(func() { beforeChmod = nil })
	for _, c := range []struct {
		name string
		perm fs.FileMode
	}{{"readable", 0o755}, {"unreadable", 0o300}} {
		t.Run(c.name, func(t *testing.T) {
			if c.perm&0o400 == 0 {
				if !fallbackProbed {
					t.Skip("no fallback on this Unix: a directory the owner cannot read is refused with EACCES (U16f)")
				}
				if os.Getuid() == 0 {
					t.Skip("run as root, which opens every mode for reading, so the fallback is not reached")
				}
			}
			base := t.TempDir()
			other, p := filepath.Join(base, "other"), filepath.Join(base, "entry")
			dirAt(t, other, c.perm)
			dirAt(t, p, 0o755)
			ran := false
			beforeChmod = func(q string) {
				ran = true
				if err := os.Rename(q, q+".old"); err != nil {
					t.Errorf("swap: rename away: %v", err)
					return
				}
				if err := os.Rename(other, q); err != nil {
					t.Errorf("swap: rename in: %v", err)
				}
			}
			err := Repair(p, FormDir)
			beforeChmod = nil
			if !ran {
				t.Fatal("the swap did not run")
			}
			t.Cleanup(func() { _ = os.Chmod(p, 0o700) })
			requireRepairErr(t, err, p, ErrWrongKind)
			if m := mode(t, p); m != c.perm {
				t.Errorf("the swapped-in directory's mode = %v, want %v unchanged", m, c.perm)
			}
			if m := mode(t, p+".old"); m != 0o755 {
				t.Errorf("the swapped-out directory's mode = %v, want %v unchanged", m, fs.FileMode(0o755))
			}
		})
	}
}

// ensureDirChild is the "ensuredir" role: EnsureDir on the path given,
// the error printed for the parent.
func ensureDirChild(t *testing.T, args []string) {
	if err := EnsureDir(args[0]); err != nil {
		fmt.Println("child EnsureDir:", err)
		t.Fail()
	}
}

// childRoles are the Unix roles of TestHelperOwnerpermChild.
var childRoles = map[string]func(*testing.T, []string){
	"ensuredir": ensureDirChild,
}

// TestEnsureDir_ConcurrentUnix (U11): two processes on one new path at
// once both succeed, the end mode is 0o700, and a reader never sees a
// group or other bit. The parent's umask makes it create the directory
// without an owner bit, so it changes the mode; at the seam between its
// create and its change the reader reads before the child, the second
// process, is started, so a group or other bit set there is seen every
// time; then both processes run on the path while the reader reads.
func TestEnsureDir_ConcurrentUnix(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "tokens")
	cmd := helperCommand(t, "ensuredir", dir)
	old := syscall.Umask(0o277)
	t.Cleanup(func() { syscall.Umask(old) })
	var mu sync.Mutex
	var seen []fs.FileMode
	read := func() {
		if fi, err := os.Lstat(dir); err == nil && fi.Mode().Perm()&0o077 != 0 {
			mu.Lock()
			seen = append(seen, fi.Mode().Perm())
			mu.Unlock()
		}
	}
	done := make(chan struct{})
	var childOut []byte
	var childErr error
	started := false
	beforeChmod = func(string) {
		read()
		if started {
			return
		}
		started = true
		// The parent has made its directory; the child runs under the
		// usual umask, so what it writes (a coverage file) is writable.
		syscall.Umask(old)
		go func() {
			childOut, childErr = cmd.CombinedOutput()
			close(done)
		}()
	}
	t.Cleanup(func() { beforeChmod = nil })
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
				read()
			}
		}
	}()
	err := EnsureDir(dir)
	beforeChmod = nil
	if !started {
		close(stop)
		wg.Wait()
		t.Fatalf("the parent did not reach its chmod (err %v): the case was not made", err)
	}
	<-done
	close(stop)
	wg.Wait()
	if err != nil {
		t.Errorf("parent EnsureDir: %v", err)
	}
	if childErr != nil {
		t.Errorf("child: %v\n%s", childErr, childOut)
	}
	if m := mode(t, dir); m != 0o700 {
		t.Errorf("end mode %v, want 0700", m)
	}
	if len(seen) > 0 {
		t.Errorf("a reader saw group or other bits: %v", seen)
	}
}
