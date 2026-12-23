package auth

import (
	"context"
	"errors"
	"fmt"
	"go/ast"
	"go/doc"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/maccavelli/go-llmprovider-sdk/llmprovider"
	"github.com/maccavelli/go-llmprovider-sdk/llmprovider/ownerperm"
)

// 0103-MADR's token-store rows that hold on every OS: T6's kinds, T19's
// two processes, T20's docs. Each OS's own rows are in
// tokenstore_0103_unix_test.go and tokenstore_0103_windows_test.go, with
// the per-OS helpers these call: inStep, scratchBase, startStoresChild,
// requirePrivateStore and osErrorKindCases.

// errorKindCase is one directory NewFileTokenStore refuses, and how.
type errorKindCase struct {
	name  string
	dir   string
	check func(t *testing.T, err error)
}

// requireMkdirKind checks err is NewFileTokenStore's "FileTokenStore
// mkdir:" error wrapping EnsureDir's *fs.PathError for dir, matching target
// by errors.Is (0103-MADR T6, X1).
func requireMkdirKind(t *testing.T, err error, dir string, target error) {
	t.Helper()
	if err == nil || !strings.HasPrefix(err.Error(), "FileTokenStore mkdir: ") {
		t.Fatalf("err = %v, want the FileTokenStore mkdir: error", err)
	}
	var pe *fs.PathError
	if !errors.As(err, &pe) || pe.Op != "EnsureDir" || pe.Path != dir {
		t.Fatalf("err = %v, want it to wrap a *fs.PathError{Op: EnsureDir, Path: %s}", err, dir)
	}
	if !errors.Is(err, target) {
		t.Errorf("err = %v, want errors.Is(err, %v)", err, target)
	}
}

// TestNewFileTokenStore_ErrorKinds (0103-MADR T6, T7, T20): a directory
// NewFileTokenStore refuses gives its "FileTokenStore mkdir:" error wrapping
// ownerperm's *fs.PathError, whose kind errors.Is and errors.As reach: a
// file is ownerperm.ErrWrongKind, a path under a file a *fs.PathError (the
// kept TestNewFileTokenStore_ErrorKinds_0048's case), and each OS's own
// cases (osErrorKindCases). No store is returned.
func TestNewFileTokenStore_ErrorKinds(t *testing.T) {
	base := scratchBase(t)
	file := filepath.Join(base, "a-file")
	if err := os.WriteFile(file, []byte("x\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	cases := []errorKindCase{
		{"a file", file, func(t *testing.T, err error) { requireMkdirKind(t, err, file, ownerperm.ErrWrongKind) }},
		{"a path under a file", filepath.Join(file, "tokens"), func(t *testing.T, err error) {
			var pe *fs.PathError
			if err == nil || !strings.HasPrefix(err.Error(), "FileTokenStore mkdir: ") || !errors.As(err, &pe) {
				t.Errorf("err = %v, want a *fs.PathError inside the FileTokenStore mkdir: error", err)
			}
		}},
	}
	for _, c := range append(cases, osErrorKindCases(t, base)...) {
		t.Run(c.name, func(t *testing.T) {
			var store *FileTokenStore
			var err error
			inStep(t, func() { store, err = NewFileTokenStore(c.dir) })
			if store != nil {
				t.Errorf("NewFileTokenStore(%s) returned a store", c.dir)
			}
			c.check(t, err)
		})
	}
}

// docOf is the doc comment of NewFileTokenStore (method "") or of
// FileTokenStore's method, read from tokenstore_file.go with go/doc.
func docOf(t *testing.T, method string) string {
	t.Helper()
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "tokenstore_file.go", nil, parser.ParseComments)
	if err != nil {
		t.Fatal(err)
	}
	pkg, err := doc.NewFromFiles(fset, []*ast.File{f}, "github.com/maccavelli/go-llmprovider-sdk/llmprovider/auth")
	if err != nil {
		t.Fatal(err)
	}
	for _, typ := range pkg.Types {
		if typ.Name != "FileTokenStore" {
			continue
		}
		if method == "" {
			for _, fn := range typ.Funcs {
				if fn.Name == "NewFileTokenStore" {
					return fn.Doc
				}
			}
		}
		for _, m := range typ.Methods {
			if m.Name == method {
				return m.Doc
			}
		}
	}
	t.Fatalf("no doc for FileTokenStore %q", method)
	return ""
}

// TestTokenStoreDocsNameKinds (0103-MADR T20, R52): NewFileTokenStore's doc
// names each error kind its ownerperm refusal can carry, and LockRefresh's
// names the ownerperm refusal of its .oslock inside ErrProviderUnavailable.
func TestTokenStoreDocsNameKinds(t *testing.T) {
	for method, kinds := range map[string][]string{
		"":            {"ownerperm.ErrLink", "ownerperm.ErrWrongKind", "ownerperm.ForeignOwnerError", "fs.ErrPermission", "errors.Is", "errors.As"},
		"LockRefresh": {"ErrProviderUnavailable", "ownerperm.ForeignOwnerError", "ownerperm.ErrLink"},
	} {
		text := docOf(t, method)
		for _, kind := range kinds {
			if !strings.Contains(text, kind) {
				t.Errorf("the doc of %q does not name %s:\n%s", method, kind, text)
			}
		}
	}
}

// storesChild is the "stores" role (0103-MADR T19): for each of args[1]
// directories below args[0], NewFileTokenStore and a Save.
func storesChild(t *testing.T, args []string) {
	n, err := strconv.Atoi(args[1])
	if err != nil {
		t.Fatal(err)
	}
	runStores(t, args[0], n, "child")
}

// runStores makes n stores below base and saves a session in each.
func runStores(t *testing.T, base string, n int, who string) {
	t.Helper()
	for i := range n {
		store, err := NewFileTokenStore(filepath.Join(base, strconv.Itoa(i)))
		if err != nil {
			t.Errorf("%s: NewFileTokenStore %d: %v", who, i, err)
			continue
		}
		s := testSession(who+"-at", who+"-rt", time.Now().Add(time.Hour))
		if err := store.Save(context.Background(), llmprovider.ProviderOpenAI, s); err != nil {
			t.Errorf("%s: Save %d: %v", who, i, err)
		}
	}
}

// TestFileTokenStore_ConcurrentProcesses (0103-MADR T19): this process and
// a child process (on Windows the harness token's, so a normal process and
// an elevated one) make the same token directories and save in each at
// once: both succeed, and each directory and its session file end private.
func TestFileTokenStore_ConcurrentProcesses(t *testing.T) {
	const n = 8
	base := scratchBase(t)
	cmd := authChildCommand(t, "^TestHelperAuthChild$", "stores", base, strconv.Itoa(n))
	var out strings.Builder
	cmd.Stdout, cmd.Stderr = &out, &out
	startStoresChild(t, cmd)
	inStep(t, func() { runStores(t, base, n, "parent") })
	if err := cmd.Wait(); err != nil || !strings.Contains(out.String(), "--- PASS: TestHelperAuthChild") {
		t.Fatalf("the child: %v\n%s", err, out.String())
	}
	for i := range n {
		requirePrivateStore(t, filepath.Join(base, strconv.Itoa(i)))
	}
}

// sessionPath is the session file of provider in dir.
func sessionPath(dir string, provider llmprovider.ProviderID) string {
	return filepath.Join(dir, fmt.Sprintf("%s.json", provider))
}

// roundTrip is T1's round trip in a store at dir, run by the caller's step:
// NewFileTokenStore, Save, SaveClient and LockRefresh, then Load and
// LoadClient give back what was saved. It returns the store and the files
// it wrote: the session, the client record and the .oslock.
func roundTrip(t *testing.T, dir string) (*FileTokenStore, []string) {
	t.Helper()
	ctx := context.Background()
	store, err := NewFileTokenStore(dir)
	if err != nil {
		t.Fatalf("NewFileTokenStore(%s): %v", dir, err)
	}
	want := testSession("at-0103", "rt-0103", time.Now().Add(time.Hour).Truncate(time.Second))
	if err := store.Save(ctx, llmprovider.ProviderOpenAI, want); err != nil {
		t.Fatalf("Save: %v", err)
	}
	client := ClientRecord{ClientID: "oaiapp_0103", HostID: "urn:uuid:host-0103"}
	if err := store.SaveClient(ctx, llmprovider.ProviderOpenAI, client); err != nil {
		t.Fatalf("SaveClient: %v", err)
	}
	unlock, err := store.LockRefresh(ctx, llmprovider.ProviderOpenAI)
	if err != nil {
		t.Fatalf("LockRefresh: %v", err)
	}
	unlock()
	got, err := store.Load(ctx, llmprovider.ProviderOpenAI)
	if err != nil || got == nil || got.Access != want.Access || got.Refresh != want.Refresh || !got.Expiry.Equal(want.Expiry) {
		t.Fatalf("Load = %+v, %v; want %+v", got, err, want)
	}
	if gotClient, err := store.LoadClient(ctx, llmprovider.ProviderOpenAI); err != nil || gotClient != client {
		t.Fatalf("LoadClient = %+v, %v; want %+v", gotClient, err, client)
	}
	return store, []string{sessionPath(dir, llmprovider.ProviderOpenAI), filepath.Join(dir, "openai.client"),
		filepath.Join(dir, "openai.oslock")}
}

// requireInspectForm checks, with ownerperm.Inspect run in a step, that
// path holds form (0103-MADR T1).
func requireInspectForm(t *testing.T, path string, form ownerperm.Form) {
	t.Helper()
	var info ownerperm.Info
	var err error
	inStep(t, func() { info, err = ownerperm.Inspect(path) })
	if err != nil || info.Private != form {
		t.Errorf("Inspect(%s) = %+v, %v; want Private %d", path, info, err, form)
	}
}

// savedIn writes provider's session into dir with a store made without
// NewFileTokenStore, so dir is left as the test made it (T21).
func savedIn(t *testing.T, dir string, provider llmprovider.ProviderID) *OAuthSession {
	t.Helper()
	s := testSession("at-"+string(provider), "rt-"+string(provider), time.Now().Add(time.Hour).Truncate(time.Second))
	if err := (&FileTokenStore{Dir: dir}).Save(context.Background(), provider, s); err != nil {
		t.Fatal(err)
	}
	return s
}

// requireLoads checks store loads provider's session want.
func requireLoads(t *testing.T, store *FileTokenStore, provider llmprovider.ProviderID, want *OAuthSession) {
	t.Helper()
	got, err := store.Load(context.Background(), provider)
	if err != nil || got == nil || got.Access != want.Access {
		t.Errorf("Load(%s) = %+v, %v; want the session saved before", provider, got, err)
	}
}

// requireDeleted deletes the session, and Load then finds none.
func requireDeleted(t *testing.T, store *FileTokenStore) {
	t.Helper()
	ctx := context.Background()
	if err := store.Delete(ctx, llmprovider.ProviderOpenAI); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if got, err := store.Load(ctx, llmprovider.ProviderOpenAI); err != nil || got != nil {
		t.Fatalf("Load after Delete = %+v, %v; want none", got, err)
	}
}
