package auth

import (
	"context"
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io"
	"net/http"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/maccavelli/go-llmprovider-sdk/llmprovider"
)

// The tests of WithRequestContext (0107-MADR D1b, rows VB28 to VB33 and VB36
// to VB40). Every one waits on events only: a channel the code under test
// closes or sends on, never a fixed duration (VB21). A test that waits on an
// event runs in a synctest bubble, so a wait nothing can end fails at once as a
// deadlock; the deadline tests are in kilo_profile_bound_0107_test.go. The
// error kind of VB31 is pinned by TestVerifyContext_RequestNilContext_0107 in
// x/signin, where signin.ErrorKindOf is importable: internal/signinflow imports
// this package.

// markerKey0107 carries a test marker on a context.
type markerKey0107 struct{}

// marked0107 is the marker ctx carries, or "".
func marked0107(ctx context.Context) string {
	m, _ := ctx.Value(markerKey0107{}).(string)
	return m
}

// seen0107 is one request the transport saw.
type seen0107 struct {
	deadline time.Time
	has      bool
	marker   string
}

// tr0107 is an in-memory transport. In "stall" mode a request answers
// nothing and returns its context's error when that ends, as a profile that
// does not answer does; in "answer" mode it answers at once, with answer's
// reply when set, else 200 and a profile, else status. No socket is opened.
type tr0107 struct {
	n      atomic.Int32
	seen   chan *seen0107
	mode   string
	status int
	answer func(r *http.Request) (*http.Response, error)
}

func newTr0107(mode string, status int) *tr0107 {
	return &tr0107{seen: make(chan *seen0107, 64), mode: mode, status: status}
}

func (tr *tr0107) RoundTrip(r *http.Request) (*http.Response, error) {
	tr.n.Add(1)
	dl, has := r.Context().Deadline()
	tr.seen <- &seen0107{deadline: dl, has: has, marker: marked0107(r.Context())}
	if tr.mode == "stall" {
		<-r.Context().Done()
		return nil, r.Context().Err()
	}
	if tr.answer != nil {
		return tr.answer(r)
	}
	status := tr.status
	body := `{"user":{"email":"u@example.test"},"organizations":[]}`
	if status == 0 {
		status = http.StatusOK
	}
	if status == http.StatusUnauthorized {
		body = `{"error":"Invalid token"}`
	}
	return reply0107(r, status, body), nil
}

func reply0107(r *http.Request, status int, body string) *http.Response {
	return &http.Response{StatusCode: status, Status: fmt.Sprintf("%d %s", status, http.StatusText(status)),
		Header: http.Header{}, Body: io.NopCloser(strings.NewReader(body)), Request: r}
}

func (tr *tr0107) client() llmprovider.Option {
	return llmprovider.WithHTTPClient(&http.Client{Transport: tr})
}

// rec0107 is a WithRequestContext function that marks each context it makes
// "<name>#<call>", records each call, and counts the CancelFuncs it returned
// that were called. Unless mk says otherwise, a call returns
// context.WithCancel of the marked parent, with no deadline.
type rec0107 struct {
	name    string
	mk      func(n int, parent context.Context) (context.Context, context.CancelFunc)
	calls   atomic.Int32
	cancels atomic.Int32
}

func (r *rec0107) fn(parent context.Context) (context.Context, context.CancelFunc) {
	n := int(r.calls.Add(1))
	marked := context.WithValue(parent, markerKey0107{}, fmt.Sprintf("%s#%d", r.name, n))
	var (
		ctx    context.Context
		cancel context.CancelFunc
	)
	if r.mk != nil {
		ctx, cancel = r.mk(n, marked)
	} else {
		ctx, cancel = context.WithCancel(marked)
	}
	if cancel == nil {
		return ctx, nil
	}
	return ctx, func() { r.cancels.Add(1); cancel() }
}

func (r *rec0107) option() llmprovider.Option { return WithRequestContext(r.fn) }

func wantCancels0107(t *testing.T, r *rec0107, want int32) {
	t.Helper()
	if got := r.cancels.Load(); got != want {
		t.Errorf("%s: %d CancelFunc calls; want %d", r.name, got, want)
	}
}

// profileAsync0107 runs KiloProfile on its own goroutine.
func profileAsync0107(ctx context.Context, opts ...llmprovider.Option) <-chan error {
	done := make(chan error, 1)
	go func() {
		_, err := KiloProfile(ctx, kiloTestToken, opts...)
		done <- err
	}()
	return done
}

// TestRequestContext_NilIsTheDefault_0107 (VB29) is in
// kilo_profile_bound_0107_test.go, with the deadline tests.

// TestRequestContext_AlreadyOver_0107 (VB30): a context that has already
// ended is checked before sending: no request, an error matching that
// context's error, wrapped, and the CancelFunc called once.
func TestRequestContext_AlreadyOver_0107(t *testing.T) {
	t.Run("zero", func(t *testing.T) {
		r := &rec0107{name: "a", mk: func(_ int, p context.Context) (context.Context, context.CancelFunc) {
			return context.WithTimeout(p, 0)
		}}
		tr := newTr0107("answer", 0)
		_, err := KiloProfile(context.Background(), kiloTestToken, tr.client(), r.option())
		if !errors.Is(err, context.DeadlineExceeded) || !strings.Contains(err.Error(), "kilo: profile") || tr.n.Load() != 0 {
			t.Errorf("KiloProfile = %v after %d requests; want a wrapped context.DeadlineExceeded and no request", err, tr.n.Load())
		}
		wantCancels0107(t, r, 1)
	})
	t.Run("canceled", func(t *testing.T) {
		r := &rec0107{name: "a", mk: func(_ int, p context.Context) (context.Context, context.CancelFunc) {
			c, cancel := context.WithCancel(p)
			cancel()
			return c, cancel
		}}
		tr := newTr0107("answer", 0)
		_, err := KiloProfile(context.Background(), kiloTestToken, tr.client(), r.option())
		if !errors.Is(err, context.Canceled) || !strings.Contains(err.Error(), "kilo: profile") || tr.n.Load() != 0 {
			t.Errorf("KiloProfile = %v after %d requests; want a wrapped context.Canceled and no request", err, tr.n.Load())
		}
		wantCancels0107(t, r, 1)
	})
}

// TestRequestContext_NilContext_0107 (VB31): a nil context is an error
// matching ErrInvalidRequest that names the option, before any request; a
// CancelFunc returned with it is called once.
func TestRequestContext_NilContext_0107(t *testing.T) {
	r := &rec0107{name: "a", mk: func(_ int, p context.Context) (context.Context, context.CancelFunc) {
		_, cancel := context.WithCancel(p)
		return nil, cancel
	}}
	tr := newTr0107("answer", 0)
	_, err := KiloProfile(context.Background(), kiloTestToken, tr.client(), r.option())
	if !errors.Is(err, llmprovider.ErrInvalidRequest) || !strings.Contains(err.Error(), "auth.WithRequestContext") {
		t.Errorf("KiloProfile = %v; want an error matching ErrInvalidRequest that names auth.WithRequestContext", err)
	}
	if tr.n.Load() != 0 {
		t.Errorf("%d requests; want none", tr.n.Load())
	}
	wantCancels0107(t, r, 1)
}

// TestRequestContext_NilCancel_0107 (VB32): a nil CancelFunc is skipped.
func TestRequestContext_NilCancel_0107(t *testing.T) {
	r := &rec0107{name: "a", mk: func(_ int, p context.Context) (context.Context, context.CancelFunc) { return p, nil }}
	tr := newTr0107("answer", 0)
	acct, err := KiloProfile(context.Background(), kiloTestToken, tr.client(), r.option())
	if err != nil || acct.Email != "u@example.test" {
		t.Errorf("KiloProfile = %+v, %v; want the account", acct, err)
	}
	if r.calls.Load() != 1 {
		t.Errorf("fn called %d times; want once", r.calls.Load())
	}
}

// TestRequestContext_CancelOnce_0107 (VB33): the CancelFunc is called once,
// when the reply's body is closed or the send fails, and never before the
// body is read.
func TestRequestContext_CancelOnce_0107(t *testing.T) {
	for _, name := range []string{"ok", "unauthorized", "send_error", "bad_body"} {
		t.Run(name, func(t *testing.T) {
			r := &rec0107{name: "a"}
			tr := newTr0107("answer", 0)
			switch name {
			case "ok":
				tr.answer = func(req *http.Request) (*http.Response, error) {
					resp := reply0107(req, 200, "")
					resp.Body = &guardedBody0107{r: strings.NewReader(`{"user":{"email":"u@example.test"}}`), req: req, cancels: &r.cancels}
					return resp, nil
				}
			case "unauthorized":
				tr.status = http.StatusUnauthorized
			case "send_error":
				tr.answer = func(*http.Request) (*http.Response, error) { return nil, errors.New("the send failed") }
			case "bad_body":
				tr.answer = func(req *http.Request) (*http.Response, error) { return reply0107(req, 200, "not json"), nil }
			}
			acct, err := KiloProfile(context.Background(), kiloTestToken, tr.client(), r.option())
			switch name {
			case "ok":
				if err != nil || acct.Email != "u@example.test" {
					t.Errorf("KiloProfile = %+v, %v; want the account", acct, err)
				}
			case "unauthorized":
				if !errors.Is(err, llmprovider.ErrAuthFailure) {
					t.Errorf("KiloProfile = %v; want an error matching ErrAuthFailure", err)
				}
			default:
				if err == nil {
					t.Error("KiloProfile = nil; want an error")
				}
			}
			wantCancels0107(t, r, 1)
		})
	}
}

// guardedBody0107 is a reply body that fails a read once its request's
// context has ended or the CancelFunc has been called: the body is read under
// the live bound.
type guardedBody0107 struct {
	r       io.Reader
	req     *http.Request
	cancels *atomic.Int32
}

func (b *guardedBody0107) Read(p []byte) (int, error) {
	if err := b.req.Context().Err(); err != nil {
		return 0, err
	}
	if b.cancels.Load() != 0 {
		return 0, errors.New("the CancelFunc was called before the body was read")
	}
	return b.r.Read(p)
}

func (b *guardedBody0107) Close() error { return nil }

// TestRequestContext_CallerCancel_0107 (VB36): the caller cancels while the
// request is held under a deadline-free function: an error matching
// context.Canceled, wrapped, not ErrOffline; the CancelFunc was called.
func TestRequestContext_CallerCancel_0107(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		r := &rec0107{name: "a"}
		tr := newTr0107("stall", 0)
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		done := profileAsync0107(ctx, tr.client(), r.option())
		s := <-tr.seen
		if s.has {
			t.Errorf("request has a deadline, %v; want none", s.deadline)
		}
		cancel()
		err := <-done
		if !errors.Is(err, context.Canceled) || errors.Is(err, llmprovider.ErrOffline) || !strings.Contains(err.Error(), "kilo: profile") {
			t.Errorf("KiloProfile = %v; want a wrapped error matching context.Canceled, not ErrOffline", err)
		}
		wantCancels0107(t, r, 1)
	})
}

// TestRequestContext_LastWinsAndScoped_0107 (VB37): the last option given
// wins; inside For(Kilo, ...) it applies; inside For of another provider it
// is skipped and the 30 s applies.
func TestRequestContext_LastWinsAndScoped_0107(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		marker := func(opts ...llmprovider.Option) (string, bool) {
			tr := newTr0107("answer", 0)
			if _, err := KiloProfile(context.Background(), kiloTestToken, append([]llmprovider.Option{tr.client()}, opts...)...); err != nil {
				t.Errorf("KiloProfile = %v; want nil", err)
			}
			s := <-tr.seen
			return s.marker, s.has
		}
		a, b, c, d := &rec0107{name: "a"}, &rec0107{name: "b"}, &rec0107{name: "c"}, &rec0107{name: "d"}
		if m, _ := marker(a.option(), b.option()); m != "b#1" || a.calls.Load() != 0 {
			t.Errorf("two options: marker %q, first called %d times; want b#1 and the first never", m, a.calls.Load())
		}
		if m, _ := marker(llmprovider.For(llmprovider.ProviderKilo, c.option())); m != "c#1" {
			t.Errorf("scoped to Kilo: marker %q; want c#1", m)
		}
		if m, has := marker(llmprovider.For(llmprovider.ProviderOpenAI, d.option())); m != "" || !has || d.calls.Load() != 0 {
			t.Errorf("scoped to another provider: marker %q (deadline %t), called %d times; want the default and no call", m, has, d.calls.Load())
		}
	})
}

// TestRequestContext_Concurrent_0107 (VB39): one function shared by 16
// concurrent KiloProfile calls: no data race, and each request carries its
// own call's marker. Run under -race.
func TestRequestContext_Concurrent_0107(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		const n = 16
		r := &rec0107{name: "a"}
		tr := newTr0107("answer", 0)
		var wg sync.WaitGroup
		for range n {
			wg.Add(1)
			go func() {
				defer wg.Done()
				if _, err := KiloProfile(context.Background(), kiloTestToken, tr.client(), r.option()); err != nil {
					t.Errorf("KiloProfile = %v; want nil", err)
				}
			}()
		}
		wg.Wait()
		var markers []string
		for range n {
			markers = append(markers, (<-tr.seen).marker)
		}
		want := make([]string, 0, n)
		for i := 1; i <= n; i++ {
			want = append(want, fmt.Sprintf("a#%d", i))
		}
		slices.Sort(markers)
		slices.Sort(want)
		if !slices.Equal(markers, want) {
			t.Errorf("request markers %v; want each call's own, %v", markers, want)
		}
		wantCancels0107(t, r, n)
	})
}

// funcDoc0107 is the doc text of the function name in file.
func funcDoc0107(t *testing.T, file, name string) string {
	t.Helper()
	f, err := parser.ParseFile(token.NewFileSet(), file, nil, parser.ParseComments)
	if err != nil {
		t.Fatalf("parse %s: %v", file, err)
	}
	for _, d := range f.Decls {
		if fd, ok := d.(*ast.FuncDecl); ok && fd.Name.Name == name && fd.Doc != nil {
			return strings.Join(strings.Fields(fd.Doc.Text()), " ")
		}
	}
	t.Fatalf("%s: no documented func %s", file, name)
	return ""
}

// TestRequestContext_DocRule_0107 (VB40): WithRequestContext's doc states
// every bullet of 0107-MADR D1b and R51's concurrency sentence, and
// KiloProfile's doc names the option where it states the 30 s.
func TestRequestContext_DocRule_0107(t *testing.T) {
	doc := funcDoc0107(t, "request_context.go", "WithRequestContext")
	for _, want := range []string{"30 s", "derive from parent", "CancelFunc", "llmprovider.ErrInvalidRequest", "once per",
		"safe for concurrent use", "last WithRequestContext", "llmprovider.For", "Only KiloProfile reads it", "signin.WithVerifyContext"} {
		if !strings.Contains(doc, want) {
			t.Errorf("WithRequestContext's doc lacks %q", want)
		}
	}
	if doc := funcDoc0107(t, "kilo_device.go", "KiloProfile"); !strings.Contains(doc, "WithRequestContext") {
		t.Error("KiloProfile's doc does not name WithRequestContext")
	}
}
