package ownerperm

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// The child processes of 0103-MADR's multi-process rows (U11, W11, W7d,
// W17, W21): the test binary run again, told by childEnv, which names a
// work file in the parent's temporary directory holding the child's role
// and arguments, one per line. The child acts only when the parent marked
// that directory, so a value left set in a shell is ignored (0090-MADR
// T13).
const childEnv = "OWNERPERM_TEST_CHILD_0103"

// childMark is what a parent writes to the marker beside childEnv's file.
const childMark = "launched by an ownerperm parent test (0103-MADR)"

// childMarker is the marker file beside work, childEnv's file.
func childMarker(work string) string {
	return filepath.Join(filepath.Dir(filepath.Clean(work)), "parent-0103")
}

// childRole is the role and arguments a marked parent gave this process,
// or nil when no parent launched it.
func childRole() []string {
	work := os.Getenv(childEnv)
	if work == "" {
		return nil
	}
	if raw, err := os.ReadFile(childMarker(work)); err != nil || string(raw) != childMark {
		return nil
	}
	raw, err := os.ReadFile(filepath.Clean(work))
	if err != nil {
		return nil
	}
	return strings.Split(strings.TrimRight(string(raw), "\n"), "\n")
}

// childCommand is the test binary run as a child with role and args, the
// test pattern run, its work file and marker written in a new temporary
// directory of the parent's.
func childCommand(t testing.TB, run string, role ...string) *exec.Cmd {
	t.Helper()
	dir := t.TempDir()
	work := filepath.Join(dir, "work")
	if err := os.WriteFile(work, []byte(strings.Join(role, "\n")+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(childMarker(work), []byte(childMark), 0o600); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(os.Args[0], "-test.run="+run, "-test.count=1", "-test.v")
	cmd.Env = append(os.Environ(), childEnv+"="+work)
	return cmd
}

// helperCommand is the test binary run as TestHelperOwnerpermChild with
// role and args.
func helperCommand(t testing.TB, role ...string) *exec.Cmd {
	t.Helper()
	return childCommand(t, "^TestHelperOwnerpermChild$", role...)
}

// TestHelperOwnerpermChild is not a test: run as a child by a parent that
// marked it, it plays the role the parent wrote (childRoles, per OS).
func TestHelperOwnerpermChild(t *testing.T) {
	role := childRole()
	if role == nil {
		t.Skip("helper process only")
	}
	play, ok := childRoles[role[0]]
	if !ok {
		t.Fatalf("unknown child role %q", role[0])
	}
	play(t, role[1:])
}

// TestHelperOwnerpermChild_StrayValue (0090-MADR T13): childEnv left set
// to a file no parent marked does not make the binary act as a child.
func TestHelperOwnerpermChild_StrayValue(t *testing.T) {
	stray := filepath.Join(t.TempDir(), "work")
	if err := os.WriteFile(stray, []byte("ensuredir\n"+filepath.Join(filepath.Dir(stray), "made")+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(os.Args[0], "-test.run=^TestHelperOwnerpermChild$", "-test.count=1", "-test.v")
	cmd.Env = append(os.Environ(), childEnv+"="+stray)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("the test binary: %v\n%s", err, out)
	}
	if !strings.Contains(string(out), "--- SKIP: TestHelperOwnerpermChild") {
		t.Errorf("a stray value was acted on; output:\n%s", out)
	}
	if _, err := os.Lstat(filepath.Join(filepath.Dir(stray), "made")); err == nil {
		t.Error("a stray value made the directory")
	}
}
