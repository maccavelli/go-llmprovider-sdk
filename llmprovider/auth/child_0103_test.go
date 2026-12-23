package auth

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// The child processes of 0103-MADR's multi-process token-store rows (T18,
// T19, T25): the test binary run again, told by authChildEnv, which names a
// work file in the parent's temporary directory holding the child's role
// and arguments, one per line. The child acts only when the parent marked
// that directory, so a value left set in a shell is ignored (0090-MADR
// T13).
const authChildEnv = "AUTH_TEST_CHILD_0103"

// authChildMark is what a parent writes to the marker beside authChildEnv's
// file.
const authChildMark = "launched by an auth parent test (0103-MADR)"

// authChildRoles are the roles a child plays: the ones every OS has here,
// and each OS's own, added by its test files' init.
var authChildRoles = map[string]func(*testing.T, []string){
	"stores": storesChild,
}

// authChildMarker is the marker file beside work, authChildEnv's file.
func authChildMarker(work string) string {
	return filepath.Join(filepath.Dir(filepath.Clean(work)), "parent-0103")
}

// authChildRole is the role and arguments a marked parent gave this
// process, or nil when no parent launched it.
func authChildRole() []string {
	work := os.Getenv(authChildEnv)
	if work == "" {
		return nil
	}
	if raw, err := os.ReadFile(authChildMarker(work)); err != nil || string(raw) != authChildMark {
		return nil
	}
	raw, err := os.ReadFile(filepath.Clean(work))
	if err != nil {
		return nil
	}
	return strings.Split(strings.TrimRight(string(raw), "\n"), "\n")
}

// authChildCommand is the test binary run as a child with role and args,
// the tests run matched by run, its work file and marker written in a new
// temporary directory of the parent's.
func authChildCommand(t testing.TB, run string, role ...string) *exec.Cmd {
	t.Helper()
	dir := t.TempDir()
	work := filepath.Join(dir, "work")
	if err := os.WriteFile(work, []byte(strings.Join(role, "\n")+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(authChildMarker(work), []byte(authChildMark), 0o600); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(os.Args[0], "-test.run="+run, "-test.count=1", "-test.v")
	cmd.Env = append(os.Environ(), authChildEnv+"="+work)
	return cmd
}

// TestHelperAuthChild is not a test: run as a child by a parent that marked
// it, it plays the role the parent wrote.
func TestHelperAuthChild(t *testing.T) {
	role := authChildRole()
	if role == nil {
		t.Skip("helper process only")
	}
	play, ok := authChildRoles[role[0]]
	if !ok {
		t.Fatalf("unknown child role %q", role[0])
	}
	play(t, role[1:])
}

// TestHelperAuthChild_StrayValue (0090-MADR T13): authChildEnv left set to
// a file no parent marked does not make the binary act as a child.
func TestHelperAuthChild_StrayValue(t *testing.T) {
	base := t.TempDir()
	stray := filepath.Join(base, "work")
	made := filepath.Join(base, "made")
	if err := os.WriteFile(stray, []byte("stores\n"+made+"\n1\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(os.Args[0], "-test.run=^TestHelperAuthChild$", "-test.count=1", "-test.v")
	cmd.Env = append(os.Environ(), authChildEnv+"="+stray)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("the test binary: %v\n%s", err, out)
	}
	if !strings.Contains(string(out), "--- SKIP: TestHelperAuthChild") {
		t.Errorf("a stray value was acted on; output:\n%s", out)
	}
	if _, err := os.Lstat(made); err == nil {
		t.Error("a stray value made a token directory")
	}
}
