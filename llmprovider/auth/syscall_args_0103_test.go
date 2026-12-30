package auth

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// syscallForms are the syscall package's calls the compiler keeps a
// converted pointer argument in place for: each is marked nosplit and
// uintptrkeepalive, so the stack cannot move between the conversion and the
// system call.
var syscallForms = map[string]bool{
	"SyscallN": true, "Syscall": true, "Syscall6": true, "Syscall9": true,
	"Syscall12": true, "Syscall15": true, "Syscall18": true,
}

// TestSyscallPointerArgs_0103 (0103-PLAN, the deviation of 2026-12-30): in
// the Go files of the two 0103 packages, auth and ownerperm, every
// uintptr(unsafe.Pointer(x)) is written as an argument directly in a call the
// compiler protects: a syscall.Syscall form, the Call method of a procedure
// the package loads with NewProc (marked uintptrescapes, so x is moved to the
// heap), or syscall.LocalFree(syscall.Handle(...)) over memory the system
// allocated. A conversion made anywhere else, an argument passed on through a
// variadic wrapper among them, leaves an address the runtime may move before
// the system writes through it: the unsafe.Pointer rules' fourth case, and
// the cause of the Windows laptop's 0xc0000005 in opApplySDDL.
func TestSyscallPointerArgs_0103(t *testing.T) {
	for _, dir := range []string{".", filepath.Join("..", "ownerperm")} {
		findings, seen, err := syscallPointerFindings(dir)
		if err != nil {
			t.Fatalf("%s: %v", dir, err)
		}
		if seen == 0 {
			t.Errorf("%s: no uintptr(unsafe.Pointer(...)) found; the scan read the wrong files", dir)
		}
		for _, f := range findings {
			t.Errorf("%s", f)
		}
	}
}

// syscallPointerFindings parses every Go file in dir, whatever its build
// constraint, and returns each conversion outside a protected call, with the
// number of conversions it saw.
func syscallPointerFindings(dir string) (findings []string, seen int, err error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, 0, err
	}
	fset := token.NewFileSet()
	var files []*ast.File
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".go") {
			continue
		}
		f, err := parser.ParseFile(fset, filepath.Join(dir, e.Name()), nil, parser.SkipObjectResolution)
		if err != nil {
			return nil, 0, err
		}
		files = append(files, f)
	}
	procs := newProcVars(files)
	if len(procs) == 0 {
		return nil, 0, fmt.Errorf("no package-level NewProc variable found")
	}
	for _, f := range files {
		var stack []ast.Node
		ast.Inspect(f, func(n ast.Node) bool {
			if n == nil {
				stack = stack[:len(stack)-1]
				return true
			}
			if isPointerToUintptr(n) {
				seen++
				if !protectedArg(n, stack, procs) {
					findings = append(findings, fmt.Sprintf("%s: uintptr(unsafe.Pointer(...)) is not an argument written in a "+
						"syscall.SyscallN, NewProc Call or LocalFree call", fset.Position(n.Pos())))
				}
			}
			stack = append(stack, n)
			return true
		})
	}
	sort.Strings(findings)
	return findings, seen, nil
}

// newProcVars names the package-level variables set from a NewProc call.
func newProcVars(files []*ast.File) map[string]bool {
	procs := map[string]bool{}
	for _, f := range files {
		for _, d := range f.Decls {
			g, ok := d.(*ast.GenDecl)
			if !ok || g.Tok != token.VAR {
				continue
			}
			for _, s := range g.Specs {
				v := s.(*ast.ValueSpec)
				for i, val := range v.Values {
					if c, ok := val.(*ast.CallExpr); ok && selectorName(c.Fun) == "NewProc" && i < len(v.Names) {
						procs[v.Names[i].Name] = true
					}
				}
			}
		}
	}
	return procs
}

// selectorName is the selected name of x.Name, or "".
func selectorName(e ast.Expr) string {
	if s, ok := e.(*ast.SelectorExpr); ok {
		return s.Sel.Name
	}
	return ""
}

// isQualified reports whether e is pkg.name.
func isQualified(e ast.Expr, pkg, name string) bool {
	s, ok := e.(*ast.SelectorExpr)
	if !ok || s.Sel.Name != name {
		return false
	}
	id, ok := s.X.(*ast.Ident)
	return ok && id.Name == pkg
}

// isPointerToUintptr reports whether n is uintptr(unsafe.Pointer(x)).
func isPointerToUintptr(n ast.Node) bool {
	c, ok := n.(*ast.CallExpr)
	if !ok || len(c.Args) != 1 {
		return false
	}
	if id, ok := c.Fun.(*ast.Ident); !ok || id.Name != "uintptr" {
		return false
	}
	inner, ok := c.Args[0].(*ast.CallExpr)
	return ok && isQualified(inner.Fun, "unsafe", "Pointer")
}

// isArgOf reports whether parent is a call holding n as one of its arguments.
func isArgOf(n, parent ast.Node) (*ast.CallExpr, bool) {
	c, ok := parent.(*ast.CallExpr)
	if !ok {
		return nil, false
	}
	for _, a := range c.Args {
		if a == n {
			return c, true
		}
	}
	return nil, false
}

// protectedArg reports whether the conversion n, under stack, is an argument
// of a protected call.
func protectedArg(n ast.Node, stack []ast.Node, procs map[string]bool) bool {
	if len(stack) == 0 {
		return false
	}
	call, ok := isArgOf(n, stack[len(stack)-1])
	if !ok {
		return false
	}
	if s, ok := call.Fun.(*ast.SelectorExpr); ok {
		if id, ok := s.X.(*ast.Ident); ok {
			if id.Name == "syscall" && syscallForms[s.Sel.Name] {
				return true
			}
			if s.Sel.Name == "Call" && procs[id.Name] {
				return true
			}
		}
	}
	if isQualified(call.Fun, "syscall", "Handle") && len(stack) >= 2 {
		if free, ok := isArgOf(call, stack[len(stack)-2]); ok && isQualified(free.Fun, "syscall", "LocalFree") {
			return true
		}
	}
	return false
}
