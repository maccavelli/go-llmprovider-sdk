package ownerperm

import (
	"errors"
	"go/ast"
	"go/doc"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestEmptyArguments (X2): an empty path and a nil file are fs.ErrInvalid,
// before any call.
func TestEmptyArguments(t *testing.T) {
	_, inspectErr := Inspect("")
	for name, err := range map[string]error{
		"EnsureDir":  EnsureDir(""),
		"SecureFile": SecureFile(nil),
		"Inspect":    inspectErr,
		"Repair":     Repair("", FormDir),
	} {
		var pe *fs.PathError
		if !errors.As(err, &pe) || pe.Op != name || !errors.Is(err, fs.ErrInvalid) {
			t.Errorf("%s: err = %v, want a *fs.PathError with Op %q over fs.ErrInvalid", name, err, name)
		}
	}
}

// TestRepair_UnknownForm (X2, widened 2026-12-22): a form other than the
// three is fs.ErrInvalid before any call, and the path is unchanged.
func TestRepair_UnknownForm(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "d")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	before, err := os.Lstat(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range []Form{Form(9), Form(-1), FormFile + 1} {
		err := Repair(dir, f)
		var pe *fs.PathError
		if !errors.As(err, &pe) || pe.Op != "Repair" || pe.Path != dir || !errors.Is(err, fs.ErrInvalid) {
			t.Errorf("Repair(%s, Form(%d)): err = %v, want a *fs.PathError{Op: Repair} over fs.ErrInvalid", dir, f, err)
		}
	}
	after, err := os.Lstat(dir)
	if err != nil {
		t.Fatal(err)
	}
	if after.Mode() != before.Mode() {
		t.Errorf("mode %v became %v", before.Mode(), after.Mode())
	}
}

// TestInspect_Absent (W7c, U7): an absent path is a *fs.PathError with Op
// Inspect matching fs.ErrNotExist.
func TestInspect_Absent(t *testing.T) {
	p := filepath.Join(t.TempDir(), "absent")
	_, err := Inspect(p)
	var pe *fs.PathError
	if !errors.As(err, &pe) || pe.Op != "Inspect" || pe.Path != p || !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("err = %v, want a *fs.PathError{Op: Inspect, Path: %s} matching fs.ErrNotExist", err, p)
	}
	if err := Repair(p, FormDir); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("Repair of an absent path: %v, want fs.ErrNotExist", err)
	}
}

// repairDocOrder is the order sentence of Repair's doc comment: the one
// that says which call comes first, read with go/doc from ownerperm.go.
func repairDocOrder(t testing.TB) string {
	t.Helper()
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "ownerperm.go", nil, parser.ParseComments)
	if err != nil {
		t.Fatal(err)
	}
	p, err := doc.NewFromFiles(fset, []*ast.File{f}, "github.com/maccavelli/go-llmprovider-sdk/llmprovider/ownerperm")
	if err != nil {
		t.Fatal(err)
	}
	for _, fn := range p.Funcs {
		if fn.Name != "Repair" {
			continue
		}
		for s := range strings.SplitSeq(strings.Join(strings.Fields(fn.Doc), " "), ". ") {
			if strings.Contains(s, " first") && strings.Contains(s, "FormDir") {
				return s
			}
		}
		t.Fatalf("Repair's doc has no sentence saying what comes first:\n%s", fn.Doc)
	}
	t.Fatal("ownerperm.go has no Repair")
	return ""
}

// docSaysDirFirst reports whether the order sentence names FormDir before
// FormNone and FormFile.
func docSaysDirFirst(sentence string) bool {
	dir := strings.Index(sentence, "FormDir")
	none, file := strings.Index(sentence, "FormNone"), strings.Index(sentence, "FormFile")
	return dir >= 0 && none > dir && file > dir
}

// TestRepairDocOrder (W8j): Repair's doc tells a caller to repair the
// directory with FormDir first, then the entries below it with FormNone or
// FormFile (gobble-cli 0092-MADR DR21 as amended).
func TestRepairDocOrder(t *testing.T) {
	if s := repairDocOrder(t); !docSaysDirFirst(s) {
		t.Errorf("Repair's order sentence does not name FormDir before FormNone and FormFile: %q", s)
	}
}

// TestPackageDocRenameRetry (W7e): the package comment states that a
// classic rename can be refused while a call holds its handle, and gives
// the bounded retry.
func TestPackageDocRenameRetry(t *testing.T) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "doc.go", nil, parser.ParseComments|parser.PackageClauseOnly)
	if err != nil {
		t.Fatal(err)
	}
	p, err := doc.NewFromFiles(fset, []*ast.File{f}, "github.com/maccavelli/go-llmprovider-sdk/llmprovider/ownerperm")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"os.Rename", "fs.ErrPermission", "ERROR_ACCESS_DENIED", "ReplaceFileW", "POSIX",
		"5 attempts", "10, 20, 40 and 80 ms"} {
		if !strings.Contains(p.Doc, want) {
			t.Errorf("the package comment does not name %q", want)
		}
	}
}

// TestOSErr (X1): the operating system's error is what a *fs.PathError or
// an *os.SyscallError carries; any other error is itself.
func TestOSErr(t *testing.T) {
	base := errors.New("os error")
	other := errors.New("other")
	for name, c := range map[string]struct{ in, want error }{
		"path error":    {&fs.PathError{Op: "stat", Path: "p", Err: base}, base},
		"syscall error": {os.NewSyscallError("open", base), base},
		"other":         {other, other},
	} {
		if got := osErr(c.in); got != c.want { //nolint:errorlint // X1: the very error, not one that wraps it
			t.Errorf("%s: osErr(%v) = %v, want %v", name, c.in, got, c.want)
		}
	}
}

// TestUserString: a User prints its name, else its SID, else its uid.
func TestUserString(t *testing.T) {
	for want, u := range map[string]User{
		`HOST\u`:     {SID: "S-1-5-21-1", Name: `HOST\u`, UID: -1},
		"S-1-5-21-1": {SID: "S-1-5-21-1", UID: -1},
		"uid 501":    {UID: 501},
	} {
		if got := u.String(); got != want {
			t.Errorf("%+v.String() = %q, want %q", u, got, want)
		}
	}
	if got := (&ForeignOwnerError{Owner: User{UID: -1}}).Error(); !strings.Contains(got, "cannot be read") {
		t.Errorf("unreadable owner: %q", got)
	}
	if got := (&ForeignOwnerError{Owner: User{UID: 0}}).Error(); !strings.Contains(got, "uid 0") {
		t.Errorf("foreign uid: %q", got)
	}
}
