package ownerperm

import (
	"errors"
	"go/ast"
	"go/doc"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"strings"
	"testing"
)

// TestEmptyArguments (X2): an empty path and a nil file are fs.ErrInvalid,
// before any call.
func TestEmptyArguments(t *testing.T) {
	for name, err := range map[string]error{
		"EnsureDir":  EnsureDir(""),
		"SecureFile": SecureFile(nil),
	} {
		var pe *fs.PathError
		if !errors.As(err, &pe) || pe.Op != name || !errors.Is(err, fs.ErrInvalid) {
			t.Errorf("%s: err = %v, want a *fs.PathError with Op %q over fs.ErrInvalid", name, err, name)
		}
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
