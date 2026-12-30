package auth

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"go/ast"
	"go/build/constraint"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// The guard of 0103-PLAN, the deviation of 2026-12-30 and its pass 2. An
// address held as a uintptr is not updated when the runtime moves a stack, so
// every conversion from a pointer must be made where the compiler keeps the
// memory in place. Its cases, decided:
//
//   - allowed: a conversion written as an argument of syscall.Syscall* or of
//     the Call method of a Proc or LazyProc (syscall or x/sys/windows), from
//     unsafe.Pointer(x) or from a variable of type unsafe.Pointer;
//   - allowed: a conversion passed to LocalFree, directly or through
//     syscall.Handle, over memory the system allocated;
//   - flagged: a conversion anywhere else (stored, returned, computed with,
//     put in a slice, or passed to any other function or a method value), to
//     uintptr or to a type such as syscall.Handle;
//   - flagged: a function with a ...uintptr parameter that calls
//     syscall.Syscall*, or Call with a spread argument;
//   - allowed: uintptr of a value that is not a pointer;
//   - flagged: a conversion from unsafe.Pointer to any type that is not a
//     pointer, a type parameter included; to a pointer or unsafe.Pointer type
//     it is allowed;
//   - a source is from unsafe.Pointer if its type is or underlies it, or is a
//     type parameter whose constraint names such a type at any depth. A mixed
//     constraint (~unsafe.Pointer | ~uintptr) counts: it can be an address;
//   - flagged: a uintptr held across calls with runtime.KeepAlive, heap or
//     not, because the scan cannot prove where the memory is and KeepAlive
//     does not stop a move. The one exception is listed in pointerExceptions.
//
// Not covered: an address read without a conversion (reflect's Pointer and
// UnsafeAddr, or a pointer's bytes read as a uintptr), assembly, and files a
// windows build leaves out other than those named or constrained for windows,
// which must all be checked. Every file a windows build of the module's
// packages includes is scanned, whatever its name or build line.

// pointerException is one flagged conversion that is left in place, by file,
// enclosing function and expression.
type pointerException struct{ file, fn, expr string }

// pointerExceptions holds 0087's probe: its attribute list is on the heap only
// if Windows reports a size over 32 bytes, which is unverified. A follow-up
// for 0087's owner (0103-PLAN, pass 2). An entry that matches nothing fails.
var pointerExceptions = []pointerException{{
	file: "llmprovider/live_raw_enter_0087_windows_test.go",
	fn:   "rawEnterPtyCase0087",
	expr: "uintptr(unsafe.Pointer(&list[0]))",
}}

// liveTags are the tag sets the module's files are built under.
var liveTags = []string{"", "live_gateways"}

var syscallForms = []string{
	"syscall.Syscall", "syscall.Syscall6", "syscall.Syscall9", "syscall.Syscall12",
	"syscall.Syscall15", "syscall.Syscall18", "syscall.SyscallN",
}

var procCalls = []string{
	"(*syscall.Proc).Call", "(*syscall.LazyProc).Call",
	"(*golang.org/x/sys/windows.Proc).Call", "(*golang.org/x/sys/windows.LazyProc).Call",
}

var localFrees = []string{"syscall.LocalFree", "golang.org/x/sys/windows.LocalFree"}

// TestSyscallPointerArgs_0103 type-checks, for windows, every package of the
// module, test files included, and fails on each finding of the cases above.
func TestSyscallPointerArgs_0103(t *testing.T) {
	// Resolved, so the walk and go list name files the same way when the
	// checkout is reached through a symlink.
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	root, err = filepath.EvalSymlinks(root)
	if err != nil {
		t.Fatal(err)
	}
	windowsFiles, err := findWindowsFiles(root)
	if err != nil {
		t.Fatal(err)
	}
	scan := newPointerScan(root)
	for _, tags := range liveTags {
		list, err := listForWindows(t.Context(), root, tags, []string{"./..."})
		if err != nil {
			t.Fatal(err)
		}
		if err := list.check(scan); err != nil {
			t.Fatalf("tags %q: %v", tags, err)
		}
	}
	for _, f := range windowsFiles {
		if !scan.checked[f] {
			t.Errorf("%s: a windows file that no windows build checked", scan.rel(f))
		}
	}
	if scan.seen == 0 {
		t.Error("no conversion from a pointer found; the scan read the wrong files")
	}
	for _, e := range pointerExceptions {
		if _, used := scan.excepted[e]; !used {
			t.Errorf("%s: the exception for %s in %s matches nothing", e.file, e.expr, e.fn)
		}
	}
	findings := make([]string, 0, len(scan.findings))
	for f := range scan.findings {
		findings = append(findings, f)
	}
	slices.Sort(findings)
	for _, f := range findings {
		t.Errorf("%s", f)
	}
}

// TestSyscallPointerCases_0103 runs the scan over one source per case.
func TestSyscallPointerCases_0103(t *testing.T) {
	const header = `package p
import (
	"runtime"
	"syscall"
	"unsafe"
)
var proc = syscall.NewLazyDLL("x").NewProc("y")
var x, n = new(int), 7
func use(...any) { runtime.KeepAlive(x); _, _ = syscall.Handle(0), unsafe.Sizeof(n) }
`
	cases := []struct {
		name, body string
		want       int
	}{
		{"direct in Call", `func f() { proc.Call(uintptr(unsafe.Pointer(x))) }`, 0},
		{"direct in SyscallN", `func f() { syscall.SyscallN(proc.Addr(), (uintptr(unsafe.Pointer(x)))) }`, 0},
		{"split form in Call", `func f() { p := unsafe.Pointer(x); proc.Call(uintptr(p)) }`, 0},
		{"LocalFree through Handle", `func f() { syscall.LocalFree(syscall.Handle(uintptr(unsafe.Pointer(x)))) }`, 0},
		{"not a pointer", `func f() { use(uintptr(n)) }`, 0},
		{"stored", `func f() { a := uintptr(unsafe.Pointer(x)); proc.Call(a) }`, 1},
		{"split form stored", `func f() { p := unsafe.Pointer(x); a := uintptr(p); proc.Call(a) }`, 1},
		{"split form to a function", `func f() { p := unsafe.Pointer(x); use(uintptr(p)) }`, 1},
		{"computed in Call", `func f() { proc.Call(uintptr(unsafe.Pointer(x)) + 4) }`, 1},
		{"to Handle", `func f() { use(syscall.Handle(unsafe.Pointer(x))) }`, 1},
		{"through a method value", `func f() { c := proc.Call; c(uintptr(unsafe.Pointer(x))) }`, 1},
		{"in a slice", `func f() { proc.Call([]uintptr{uintptr(unsafe.Pointer(x))}...) }`, 1},
		{"kept alive", `func f() { a := uintptr(unsafe.Pointer(x)); proc.Call(a); runtime.KeepAlive(x) }`, 1},
		{"wrapper spreading into Call", `func f(a ...uintptr) { proc.Call(a...) }`, 1},
		{"wrapper into SyscallN", `var f = func(a ...uintptr) { syscall.SyscallN(proc.Addr(), a...) }`, 1},
		{"variadic without a syscall", `func f(a ...uintptr) { use(a) }`, 0},
		{"to a type parameter", `func f[T ~uintptr](p unsafe.Pointer) { a := T(p); use(a) }`, 1},
		{"returned as a type parameter", `func f[T ~uintptr](p unsafe.Pointer) T { return T(p) }`, 1},
		{"to a pointer", `func f() { use((*byte)(unsafe.Pointer(x))) }`, 0},
		{"to a named unsafe.Pointer", `type P unsafe.Pointer; func f() { use(P(unsafe.Pointer(x))) }`, 0},
		{"type parameter source", `func f[P ~unsafe.Pointer](p P) uintptr { return uintptr(p) }`, 1},
		{"mixed constraint source", `func f[P ~unsafe.Pointer | ~uintptr](p P) { a := uintptr(p); use(a) }`, 1},
		{"named constraint source", `type C interface{ ~unsafe.Pointer }; func f[P C](p P) { use(uintptr(p)) }`, 1},
		{"nested constraint source", `type C interface{ unsafe.Pointer }; func f[P C | ~uintptr](p P) { use(uintptr(p)) }`, 1},
		{"type parameter source to Handle", `func f[P ~unsafe.Pointer](p P) { use(syscall.Handle(p)) }`, 1},
		{"type parameter field", `type s[P ~unsafe.Pointer] struct{ p P }; func (v s[P]) f() uintptr { return uintptr(v.p) }`, 1},
		{"address of an any value", `func f[P any](v P) { a := uintptr(unsafe.Pointer(&v)); use(a) }`, 1},
		{"named unsafe.Pointer source", `type ptr unsafe.Pointer; func f(p ptr) { use(uintptr(p)) }`, 1},
		{"type parameter source in Call", `func f[P ~unsafe.Pointer](p P) { proc.Call(uintptr(p)) }`, 0},
		{"uintptr type parameter", `func f[P ~uintptr](p P) { use(uintptr(p)) }`, 0},
		{"type parameter to unsafe.Pointer", `func f[P ~unsafe.Pointer](p P) { use(unsafe.Pointer(p)) }`, 0},
	}
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	list, err := listForWindows(t.Context(), root, "", []string{"./llmprovider/ownerperm"})
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			scan := newPointerScan(root)
			file, err := parser.ParseFile(scan.fset, "case.go", header+c.body, parser.SkipObjectResolution)
			if err != nil {
				t.Fatal(err)
			}
			if err := scan.files(list, "p", nil, []*ast.File{file}); err != nil {
				t.Fatal(err)
			}
			if len(scan.findings) != c.want {
				t.Errorf("%d finding(s), want %d: %v", len(scan.findings), c.want, scan.findings)
			}
		})
	}
}

// findWindowsFiles walks the module at root and returns its windows files.
func findWindowsFiles(root string) (files []string, err error) {
	err = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		name := d.Name()
		if d.IsDir() {
			if path == root {
				return nil
			}
			_, statErr := os.Stat(filepath.Join(path, "go.mod"))
			if statErr == nil || name == "testdata" || strings.HasPrefix(name, ".") || strings.HasPrefix(name, "_") {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(name, ".go") {
			return nil
		}
		windows, err := isWindowsFile(path)
		if err != nil || !windows {
			return err
		}
		files = append(files, path)
		return nil
	})
	if err == nil && len(files) == 0 {
		err = errors.New("no windows file found")
	}
	return files, err
}

// isWindowsFile reports whether path is named for windows or its build line
// asks for windows.
func isWindowsFile(path string) (bool, error) {
	stem := strings.TrimSuffix(strings.TrimSuffix(filepath.Base(path), ".go"), "_test")
	for _, arch := range []string{"_386", "_amd64", "_arm", "_arm64"} {
		stem = strings.TrimSuffix(stem, arch)
	}
	if strings.HasSuffix(stem, "_windows") {
		return true, nil
	}
	src, err := os.ReadFile(path)
	if err != nil {
		return false, err
	}
	for line := range strings.Lines(string(src)) {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "package ") {
			break
		}
		if !constraint.IsGoBuild(line) {
			continue
		}
		expr, err := constraint.Parse(line)
		if err != nil {
			return false, fmt.Errorf("%s: %w", path, err)
		}
		return asksWindows(expr), nil
	}
	return false, nil
}

func asksWindows(e constraint.Expr) bool {
	switch e := e.(type) {
	case *constraint.TagExpr:
		return e.Tag == "windows"
	case *constraint.AndExpr:
		return asksWindows(e.X) || asksWindows(e.Y)
	case *constraint.OrExpr:
		return asksWindows(e.X) || asksWindows(e.Y)
	}
	return false
}

// listedPackage is what go list says of one package or test variant.
type listedPackage struct {
	ImportPath, Dir, Export, ForTest string
	DepOnly                          bool
	GoFiles                          []string
	ImportMap                        map[string]string
	Error                            *struct{ Err string }
}

type windowsList map[string]*listedPackage

// listForWindows builds, for windows, the export data of the patterns' packages,
// their tests and everything they import.
func listForWindows(ctx context.Context, root, tags string, patterns []string) (windowsList, error) {
	args := append([]string{"list", "-e", "-export", "-deps", "-test", "-tags=" + tags,
		"-json=ImportPath,Dir,Export,ForTest,DepOnly,GoFiles,ImportMap,Error"}, patterns...)
	cmd := exec.CommandContext(ctx, "go", args...)
	cmd.Dir = root
	cmd.Env = append(os.Environ(), "PWD="+root, "GOOS=windows", "GOARCH=amd64", "CGO_ENABLED=0", "GOWORK=off")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("go list: %w: %s", err, stderr.String())
	}
	list := windowsList{}
	for dec := json.NewDecoder(bytes.NewReader(out)); ; {
		p := &listedPackage{}
		if err := dec.Decode(p); errors.Is(err, io.EOF) {
			return list, nil
		} else if err != nil {
			return nil, err
		}
		if p.Error != nil {
			return nil, fmt.Errorf("go list: %s: %s", p.ImportPath, p.Error.Err)
		}
		list[p.ImportPath] = p
	}
}

// check scans each listed package of the patterns: its test variant where it
// has one, and its external test package.
func (l windowsList) check(scan *pointerScan) error {
	for path, p := range l {
		base, variant, isVariant := strings.Cut(path, " [")
		switch {
		case strings.HasSuffix(base, ".test"):
			continue
		case isVariant:
			own := strings.TrimSuffix(variant, ".test]")
			if base != own && base != own+"_test" {
				continue
			}
			if tested := l[own]; tested == nil || tested.DepOnly {
				continue
			}
		case p.DepOnly || p.ForTest != "" || l[path+" ["+path+".test]"] != nil:
			continue
		}
		files := make([]*ast.File, 0, len(p.GoFiles))
		for _, name := range p.GoFiles {
			if !filepath.IsAbs(name) {
				name = filepath.Join(p.Dir, name)
			}
			f, err := parser.ParseFile(scan.fset, name, nil, parser.SkipObjectResolution)
			if err != nil {
				return err
			}
			scan.checked[name] = true
			files = append(files, f)
		}
		if err := scan.files(l, base, p.ImportMap, files); err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
	}
	return nil
}

type pointerScan struct {
	root     string
	fset     *token.FileSet
	info     *types.Info
	checked  map[string]bool
	findings map[string]bool
	excepted map[pointerException]string // where each was used
	seen     int
}

func newPointerScan(root string) *pointerScan {
	return &pointerScan{root: root, fset: token.NewFileSet(), checked: map[string]bool{},
		findings: map[string]bool{}, excepted: map[pointerException]string{}}
}

func (s *pointerScan) rel(path string) string {
	if rel, err := filepath.Rel(s.root, path); err == nil {
		return filepath.ToSlash(rel)
	}
	return path
}

// files type-checks one package's files against list's export data and
// records its findings.
func (s *pointerScan) files(list windowsList, path string, importMap map[string]string, files []*ast.File) error {
	lookup := func(p string) (io.ReadCloser, error) {
		if mapped, ok := importMap[p]; ok {
			p = mapped
		}
		dep := list[p]
		if dep == nil || dep.Export == "" {
			return nil, fmt.Errorf("no export data for %s", p)
		}
		return os.Open(dep.Export)
	}
	s.info = &types.Info{Types: map[ast.Expr]types.TypeAndValue{}, Uses: map[*ast.Ident]types.Object{},
		Defs: map[*ast.Ident]types.Object{}}
	conf := types.Config{Importer: importer.ForCompiler(s.fset, "gc", lookup), Sizes: types.SizesFor("gc", "amd64")}
	if _, err := conf.Check(path, s.fset, files, s.info); err != nil {
		return err
	}
	for _, f := range files {
		var stack []ast.Node
		ast.Inspect(f, func(n ast.Node) bool {
			if n == nil {
				stack = stack[:len(stack)-1]
				return true
			}
			switch n := n.(type) {
			case *ast.CallExpr:
				s.conversion(n, stack)
			case *ast.FuncDecl:
				s.wrapper(n, s.info.Defs[n.Name].Type(), n.Body)
			case *ast.FuncLit:
				s.wrapper(n, s.info.Types[n].Type, n.Body)
			}
			stack = append(stack, n)
			return true
		})
	}
	return nil
}

func basicKind(t types.Type) types.BasicKind {
	if b, ok := t.Underlying().(*types.Basic); ok {
		return b.Kind()
	}
	return types.Invalid
}

// pointerType reports whether a value of type t is still a pointer.
func pointerType(t types.Type) bool {
	_, ok := t.Underlying().(*types.Pointer)
	return ok || basicKind(t) == types.UnsafePointer
}

// pointerSource reports whether a value of type t may be an unsafe.Pointer: t
// underlies it, or t is a type parameter or constraint with a term that does.
func pointerSource(t types.Type) bool {
	switch u := t.Underlying().(type) {
	case *types.Interface: // a type parameter's underlying type is its constraint
		for i := range u.NumEmbeddeds() {
			if pointerSource(u.EmbeddedType(i)) {
				return true
			}
		}
	case *types.Union:
		for i := range u.Len() {
			if pointerSource(u.Term(i).Type()) {
				return true
			}
		}
	}
	return basicKind(t) == types.UnsafePointer
}

// conversion records c if it converts a pointer source to a type that is not a
// pointer, outside the allowed places.
func (s *pointerScan) conversion(c *ast.CallExpr, stack []ast.Node) {
	to := s.info.Types[c.Fun]
	if !to.IsType() || len(c.Args) != 1 || pointerType(to.Type) ||
		!pointerSource(s.info.TypeOf(c.Args[0])) {
		return
	}
	s.seen++
	if s.allowed(c, stack) {
		return
	}
	pos := s.fset.Position(c.Pos())
	found := pointerException{file: s.rel(pos.Filename), expr: types.ExprString(c)}
	for _, n := range stack {
		if d, ok := n.(*ast.FuncDecl); ok {
			found.fn = d.Name.Name
		}
	}
	// An exception covers one conversion: the same text twice is a finding.
	if slices.Contains(pointerExceptions, found) {
		if at, used := s.excepted[found]; !used || at == pos.String() {
			s.excepted[found] = pos.String()
			return
		}
	}
	s.findings[fmt.Sprintf("%s:%d:%d: %s is not an argument written in a syscall.Syscall*, Proc.Call or LocalFree call",
		found.file, pos.Line, pos.Column, found.expr)] = true
}

// allowed reports whether the conversion n, under stack, is an argument of a
// call that keeps its memory in place, or frees the system's memory.
func (s *pointerScan) allowed(n *ast.CallExpr, stack []ast.Node) bool {
	var arg ast.Expr = n
	for i := len(stack) - 1; i >= 0; i-- {
		switch parent := stack[i].(type) {
		case *ast.ParenExpr:
			arg = parent
		case *ast.CallExpr:
			if !slices.Contains(parent.Args, arg) {
				return false
			}
			if to := s.info.Types[parent.Fun]; to.IsType() {
				name := to.Type.String()
				if name != "syscall.Handle" && name != "golang.org/x/sys/windows.Handle" {
					return false
				}
				arg = parent
				for i > 0 {
					i--
					if free, ok := stack[i].(*ast.CallExpr); ok {
						return slices.Contains(free.Args, arg) && slices.Contains(localFrees, s.callee(free))
					}
				}
				return false
			}
			name := s.callee(parent)
			return slices.Contains(syscallForms, name) || slices.Contains(procCalls, name) ||
				slices.Contains(localFrees, name)
		default:
			return false
		}
	}
	return false
}

// callee is the full name of the function or method c calls, or "".
func (s *pointerScan) callee(c *ast.CallExpr) string {
	var id *ast.Ident
	switch fun := ast.Unparen(c.Fun).(type) {
	case *ast.Ident:
		id = fun
	case *ast.SelectorExpr:
		id = fun.Sel
	default:
		return ""
	}
	if f, ok := s.info.Uses[id].(*types.Func); ok {
		return f.FullName()
	}
	return ""
}

// wrapper records fn if it takes ...uintptr and hands them to a system call:
// an address its callers converted can move before the call is made.
func (s *pointerScan) wrapper(fn ast.Node, t types.Type, body *ast.BlockStmt) {
	sig, ok := t.(*types.Signature)
	if !ok || !sig.Variadic() || body == nil {
		return
	}
	last, ok := sig.Params().At(sig.Params().Len() - 1).Type().(*types.Slice)
	if !ok || basicKind(last.Elem()) != types.Uintptr {
		return
	}
	ast.Inspect(body, func(n ast.Node) bool {
		c, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		name := s.callee(c)
		if slices.Contains(syscallForms, name) || (c.Ellipsis.IsValid() && slices.Contains(procCalls, name)) {
			pos := s.fset.Position(fn.Pos())
			s.findings[fmt.Sprintf("%s:%d:%d: a function taking ...uintptr makes a system call",
				s.rel(pos.Filename), pos.Line, pos.Column)] = true
		}
		return true
	})
}
