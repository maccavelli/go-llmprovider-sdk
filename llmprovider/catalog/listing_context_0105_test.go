package catalog

import (
	"context"
	"errors"
	"fmt"
	"go/ast"
	"go/doc"
	"go/parser"
	"go/token"
	"io"
	"net/http"
	"os"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/maccavelli/go-llmprovider-sdk/llmprovider"
	"github.com/maccavelli/go-llmprovider-sdk/llmprovider/auth"
)

// The listing bound's tests (0105-MADR D1, rows LB1 to LB8, LB11 to LB18,
// LB20, LB27 and LB28). Every one waits on events only: a channel the code
// under test closes or sends on, never a fixed duration (LB20). A hang is
// reported by go test -timeout. The tests that read a deadline, or check that
// a goroutine has not returned, run in synctest bubbles; the ones whose bound
// is an hour long run outside one, so that the bubble's clock cannot spend
// the hour.

// eventBound is a context derived from its parent that the test ends at an
// event, and whose Err is then context.DeadlineExceeded, as an expired
// bound's is (0105-PLAN, "Test helpers"). context.WithCancelCause cannot
// stand in: its Err is context.Canceled whatever the cause. The parent's end
// still ends it, with the parent's error. Its cancel is the CancelFunc a
// test's function returns: it ends the bound if it is still live and closes
// ended, the signal that the code under test has let the bound go.
type eventBound struct {
	context.Context
	done    chan struct{}
	ended   chan struct{}
	once    sync.Once
	endOnce sync.Once
	mu      sync.Mutex
	err     error
	stop    func() bool
}

// newEventBound returns a bound derived from parent and the function that
// ends it with context.DeadlineExceeded.
func newEventBound(parent context.Context) (*eventBound, func()) {
	b := &eventBound{Context: parent, done: make(chan struct{}), ended: make(chan struct{})}
	b.stop = context.AfterFunc(parent, func() { b.finish(parent.Err()) })
	return b, func() { b.finish(context.DeadlineExceeded) }
}

func (b *eventBound) Done() <-chan struct{} { return b.done }

func (b *eventBound) Err() error {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.err
}

func (b *eventBound) finish(err error) {
	b.once.Do(func() {
		b.mu.Lock()
		b.err = err
		b.mu.Unlock()
		close(b.done)
	})
}

func (b *eventBound) cancel() {
	b.endOnce.Do(func() {
		b.stop()
		b.finish(context.Canceled)
		close(b.ended)
	})
}

// markerKey0105 carries a test marker; TestEventBound_0105 reads it.
type markerKey0105 struct{}

// marked0105 is the marker ctx carries, or "".
func marked0105(ctx context.Context) string {
	m, _ := ctx.Value(markerKey0105{}).(string)
	return m
}

// chainKey0105 carries the markers of the bound calls a context derives
// from, the outermost first.
type chainKey0105 struct{}

// chain0105 is the markers ctx carries, joined, or "" for none.
func chain0105(ctx context.Context) string {
	c, _ := ctx.Value(chainKey0105{}).([]string)
	return strings.Join(c, " ")
}

// boundCall0105 is one call of a recorder's function: its marker, and the
// markers its parent carried.
type boundCall0105 struct{ marker, parent string }

func (c boundCall0105) String() string { return c.marker + "<" + c.parent + ">" }

// recorder0105 is a WithListingContext function that marks each context it
// makes "<name>#<call>", on top of the markers its parent carries, and
// records each call in order. Unless make says otherwise, a call returns
// context.WithCancel of the marked parent, with no deadline, and keeps its
// cancel, which cancelCall ends.
type recorder0105 struct {
	name    string
	make    func(n int, parent context.Context) (context.Context, context.CancelFunc)
	mu      sync.Mutex
	calls   []boundCall0105
	cancels map[int]context.CancelFunc
}

func (r *recorder0105) fn(parent context.Context) (context.Context, context.CancelFunc) {
	r.mu.Lock()
	n := len(r.calls) + 1
	m := fmt.Sprintf("%s#%d", r.name, n)
	pc, _ := parent.Value(chainKey0105{}).([]string)
	r.calls = append(r.calls, boundCall0105{marker: m, parent: strings.Join(pc, " ")})
	mk := r.make
	r.mu.Unlock()
	marked := context.WithValue(parent, chainKey0105{}, append(slices.Clone(pc), m))
	if mk != nil {
		return mk(n, marked)
	}
	ctx, cancel := context.WithCancel(marked)
	r.mu.Lock()
	if r.cancels == nil {
		r.cancels = map[int]context.CancelFunc{}
	}
	r.cancels[n] = cancel
	r.mu.Unlock()
	return ctx, cancel
}

func (r *recorder0105) option() llmprovider.Option { return WithListingContext(r.fn) }

func (r *recorder0105) recorded() []boundCall0105 {
	r.mu.Lock()
	defer r.mu.Unlock()
	return slices.Clone(r.calls)
}

// cancelCall ends the context of call n, made by the default. When there is
// no call n, it releases h, the request the test holds, with together0105,
// and fails the test.
func (r *recorder0105) cancelCall(t *testing.T, n int, h *held0105) {
	t.Helper()
	r.mu.Lock()
	cancel := r.cancels[n]
	r.mu.Unlock()
	if cancel == nil {
		h.release(together0105)
		t.Fatalf("%s: no call %d to end", r.name, n)
	}
	cancel()
}

// held0105 is a request the transport holds until the test answers it.
type held0105 struct {
	req    *http.Request
	answer chan func() (*http.Response, error)
}

// release answers h with reply.
func (h *held0105) release(reply func(*http.Request) (*http.Response, error)) {
	h.answer <- func() (*http.Response, error) { return reply(h.req) }
}

// transport0105 is an in-memory transport: no socket is opened. With held
// set, it reports each request hold selects (every request when hold is
// nil) on held and answers it when the test releases it; any other request
// reply answers at once. A request whose context has ended, before or while
// it is held, gets the context's error, as a real transport gives it: net/http
// does not check a done context before a custom RoundTripper runs. A held
// request so ended is sent on ended, when it is set.
type transport0105 struct {
	held  chan *held0105
	hold  func(*http.Request) bool
	reply func(*http.Request) (*http.Response, error)
	ended chan *http.Request
	mu    sync.Mutex
	reqs  []*http.Request
}

func (tr *transport0105) RoundTrip(r *http.Request) (*http.Response, error) {
	if r.Body != nil {
		_, _ = io.Copy(io.Discard, r.Body)
		_ = r.Body.Close()
	}
	tr.mu.Lock()
	tr.reqs = append(tr.reqs, r)
	tr.mu.Unlock()
	ctx := r.Context()
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if tr.held == nil || (tr.hold != nil && !tr.hold(r)) {
		return tr.reply(r)
	}
	h := &held0105{req: r, answer: make(chan func() (*http.Response, error), 1)}
	select {
	case tr.held <- h:
	case <-ctx.Done():
		return nil, tr.endedBy(r)
	}
	select {
	case answer := <-h.answer:
		return answer()
	case <-ctx.Done():
		return nil, tr.endedBy(r)
	}
}

func (tr *transport0105) endedBy(r *http.Request) error {
	if tr.ended != nil {
		tr.ended <- r
	}
	return r.Context().Err()
}

func (tr *transport0105) requests() []*http.Request {
	tr.mu.Lock()
	defer tr.mu.Unlock()
	return slices.Clone(tr.reqs)
}

func newHeld0105(reply func(*http.Request) (*http.Response, error)) *transport0105 {
	return &transport0105{held: make(chan *held0105), reply: reply, ended: make(chan *http.Request, 16)}
}

func reply0105(r *http.Request, code int, body string) (*http.Response, error) {
	return &http.Response{StatusCode: code, Status: fmt.Sprintf("%d %s", code, http.StatusText(code)),
		Header: http.Header{"Content-Type": {"application/json"}}, Body: io.NopCloser(strings.NewReader(body)), Request: r}, nil
}

// together0105 answers a Together listing with four chat models.
func together0105(r *http.Request) (*http.Response, error) {
	return reply0105(r, http.StatusOK, togetherItem10Listing)
}

// ollama0105 answers an Ollama listing: one model, a chat model with tools.
func ollama0105(r *http.Request) (*http.Response, error) {
	switch {
	case strings.HasSuffix(r.URL.Path, "/api/tags"):
		return reply0105(r, http.StatusOK, `{"models":[{"name":"m0105:1b"}]}`)
	case strings.HasSuffix(r.URL.Path, "/api/show"):
		return reply0105(r, http.StatusOK, `{"model_info":{},"capabilities":["completion","tools"]}`)
	}
	return reply0105(r, http.StatusNotFound, `{}`)
}

// refusing0105 is a credential the listing refuses: reply refuses a request
// whose credential ends in it, and answers any other as together0105.
type refusing0105 string

func (bad refusing0105) reply(r *http.Request) (*http.Response, error) {
	if strings.HasSuffix(r.Header.Get("Authorization"), string(bad)) {
		return reply0105(r, http.StatusUnauthorized, `{"error":{"message":"invalid key"}}`)
	}
	return together0105(r)
}

// tokens0105 is a key source that records the context of each token read.
// Invalidate renews it: the next token is its value with "-renewed".
type tokens0105 struct {
	value   string
	mu      sync.Mutex
	renewed bool
	ctxs    []context.Context
}

func (s *tokens0105) Token(ctx context.Context) (llmprovider.Token, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.ctxs = append(s.ctxs, ctx)
	v := s.value
	if s.renewed {
		v += "-renewed"
	}
	return llmprovider.Token{Value: v}, nil
}

func (s *tokens0105) Invalidate() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.renewed = true
}

func (s *tokens0105) reads() []context.Context {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.ctxs)
}

// opts0105 sends through tr, caches in c (none when c is nil), and adds more.
func opts0105(tr http.RoundTripper, c *Cache, more ...llmprovider.Option) []llmprovider.Option {
	opts := []llmprovider.Option{llmprovider.WithHTTPClient(&http.Client{Transport: tr})}
	if c != nil {
		opts = append(opts, WithCache(c))
	}
	return append(opts, more...)
}

// close0105 closes c, failing the test if it does not close.
func close0105(t *testing.T, c *Cache) {
	t.Helper()
	if err := c.Close(context.Background()); err != nil {
		t.Errorf("Cache.Close = %v", err)
	}
}

// entry0105 is one catalog entry point that applies the listing bound.
type entry0105 struct {
	name string
	// call lists through the entry point and returns its failure: its error,
	// or a Catalog's Err.
	call func(ctx context.Context, src llmprovider.TokenSource, opts []llmprovider.Option) error
	// outside is how many leading token reads are the entry point's own,
	// under the caller's context and outside every bound: CachedModel's
	// (lookup.go, before it starts its refresh).
	outside int
}

const model0105 = "t/covered-a"

var entries0105 = []entry0105{
	{name: "list", call: func(ctx context.Context, src llmprovider.TokenSource, opts []llmprovider.Option) error {
		cat, err := List(ctx, llmprovider.ProviderTogether, src, opts...)
		return errors.Join(err, cat.Err)
	}},
	{name: "list_raw", call: func(ctx context.Context, src llmprovider.TokenSource, opts []llmprovider.Option) error {
		_, err := ListRaw(ctx, llmprovider.ProviderTogether, src, opts...)
		return err
	}},
	{name: "lookup_model", call: func(ctx context.Context, src llmprovider.TokenSource, opts []llmprovider.Option) error {
		_, err := LookupModel(ctx, llmprovider.ProviderTogether, src, model0105, opts...)
		return err
	}},
	{name: "lookup_limits", call: func(ctx context.Context, src llmprovider.TokenSource, opts []llmprovider.Option) error {
		_, err := LookupLimits(ctx, llmprovider.ProviderTogether, src, model0105, opts...)
		return err
	}},
	{name: "cached_model", outside: 1, call: func(ctx context.Context, src llmprovider.TokenSource, opts []llmprovider.Option) error {
		CachedModel(ctx, llmprovider.ProviderTogether, src, model0105, opts...)
		return nil
	}},
}

// TestEventBound_0105: the helper's own test. After end, Done is closed and
// Err is context.DeadlineExceeded, and a standard child mirrors it; after the
// parent is cancelled first, Err is context.Canceled; Value passes through;
// cancel closes ended and keeps the first error.
func TestEventBound_0105(t *testing.T) {
	t.Run("end", func(t *testing.T) {
		b, end := newEventBound(context.WithValue(context.Background(), markerKey0105{}, "v"))
		child, stopChild := context.WithCancel(b)
		defer stopChild()
		if b.Err() != nil {
			t.Fatalf("Err before end = %v, want nil", b.Err())
		}
		end()
		select {
		case <-b.Done():
		default:
			t.Fatal("Done is not closed after end")
		}
		if !errors.Is(b.Err(), context.DeadlineExceeded) {
			t.Fatalf("Err after end = %v, want context.DeadlineExceeded", b.Err())
		}
		<-child.Done()
		if !errors.Is(child.Err(), context.DeadlineExceeded) {
			t.Errorf("a standard child's Err = %v, want context.DeadlineExceeded", child.Err())
		}
		if got := marked0105(b); got != "v" {
			t.Errorf("Value = %q, want the parent's %q", got, "v")
		}
		b.cancel()
		select {
		case <-b.ended:
		default:
			t.Fatal("ended is not closed after cancel")
		}
		if !errors.Is(b.Err(), context.DeadlineExceeded) {
			t.Errorf("Err after cancel = %v, want the first error, context.DeadlineExceeded", b.Err())
		}
	})
	t.Run("parent_first", func(t *testing.T) {
		parent, cancelParent := context.WithCancel(context.Background())
		b, end := newEventBound(parent)
		cancelParent()
		<-b.Done()
		end()
		if !errors.Is(b.Err(), context.Canceled) {
			t.Errorf("Err after the parent's cancel = %v, want context.Canceled", b.Err())
		}
	})
}

// wantDeadlines0105 fails unless every request tr saw, and every token read
// of src past the entry point's own, has a deadline exactly 10 s after start.
func wantDeadlines0105(t *testing.T, label string, start time.Time, tr *transport0105, src *tokens0105, outside int) {
	t.Helper()
	reqs := tr.requests()
	if len(reqs) == 0 {
		t.Fatalf("%s: the listing made no request", label)
	}
	for i, r := range reqs {
		if d, ok := r.Context().Deadline(); !ok || d.Sub(start) != 10*time.Second {
			t.Errorf("%s: request %d deadline = start + %v (set %t); want exactly 10s", label, i+1, d.Sub(start), ok)
		}
	}
	reads := src.reads()
	if len(reads) <= outside {
		t.Fatalf("%s: %d token reads, want more than %d", label, len(reads), outside)
	}
	for i, ctx := range reads[outside:] {
		if d, ok := ctx.Deadline(); !ok || d.Sub(start) != 10*time.Second {
			t.Errorf("%s: token read %d deadline = start + %v (set %t); want exactly 10s", label, i+1+outside, d.Sub(start), ok)
		}
	}
}

// TestListingContext_DefaultIsTenSeconds_0105 (LB1): with no option, each
// request and each token read of every catalog entry point runs under a
// deadline exactly 10 s after the bubble's start.
func TestListingContext_DefaultIsTenSeconds_0105(t *testing.T) {
	for _, e := range entries0105 {
		t.Run(e.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				start := time.Now()
				tr := &transport0105{reply: together0105}
				src := &tokens0105{value: "k-lb1-" + e.name}
				c := &Cache{}
				if err := e.call(context.Background(), src, opts0105(tr, c)); err != nil {
					t.Fatalf("%s: %v", e.name, err)
				}
				synctest.Wait()
				wantDeadlines0105(t, e.name, start, tr, src, e.outside)
				close0105(t, c)
			})
		})
	}
}

// TestListingContext_NilIsTheDefault_0105 (LB2): WithListingContext(nil) is
// the default bound, exactly 10 s.
func TestListingContext_NilIsTheDefault_0105(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		start := time.Now()
		tr := &transport0105{reply: together0105}
		src := &tokens0105{value: "k-lb2"}
		c := &Cache{}
		cat, err := List(context.Background(), llmprovider.ProviderTogether, src, opts0105(tr, c, WithListingContext(nil))...)
		if err != nil || !cat.Live {
			t.Fatalf("List = live %t, %v (Err %v); want a live listing", cat.Live, err, cat.Err)
		}
		wantDeadlines0105(t, "WithListingContext(nil)", start, tr, src, 0)
		close0105(t, c)
	})
}

// TestListingContext_AlreadyOver_0105 (LB3): a function whose bound is
// already over, at zero or a negative duration: a key listing degrades to the
// static catalog with Err matching context.DeadlineExceeded and Live false;
// Ollama's List and LookupModel return an error matching it.
func TestListingContext_AlreadyOver_0105(t *testing.T) {
	for name, d := range map[string]time.Duration{"zero": 0, "negative": -time.Second} {
		over := WithListingContext(func(p context.Context) (context.Context, context.CancelFunc) { return context.WithTimeout(p, d) })
		t.Run(name+"/together", func(t *testing.T) {
			c := &Cache{}
			defer close0105(t, c)
			tr := &transport0105{reply: together0105}
			cat, err := List(context.Background(), llmprovider.ProviderTogether, &tokens0105{value: "k-lb3-" + name},
				opts0105(tr, c, over)...)
			if err != nil {
				t.Fatalf("List: %v", err)
			}
			if cat.Live || cat.Source != ListStatic || !errors.Is(cat.Err, context.DeadlineExceeded) {
				t.Errorf("List = live %t, source %q, Err %v; want the static catalog, Err matching context.DeadlineExceeded",
					cat.Live, cat.Source, cat.Err)
			}
		})
		t.Run(name+"/ollama", func(t *testing.T) {
			c := &Cache{}
			defer close0105(t, c)
			tr := &transport0105{reply: ollama0105}
			src := &tokens0105{}
			if _, err := List(context.Background(), llmprovider.ProviderOllama, src, opts0105(tr, c, over)...); !errors.Is(err, context.DeadlineExceeded) {
				t.Errorf("Ollama List error = %v; want one matching context.DeadlineExceeded", err)
			}
			if _, err := LookupModel(context.Background(), llmprovider.ProviderOllama, src, "m0105:1b", opts0105(tr, c, over)...); !errors.Is(err, context.DeadlineExceeded) {
				t.Errorf("Ollama LookupModel error = %v; want one matching context.DeadlineExceeded", err)
			}
		})
	}
}

// listAsync0105 runs List on a goroutine and delivers its result.
type listResult0105 struct {
	cat Catalog
	err error
}

func listAsync0105(ctx context.Context, src llmprovider.TokenSource, opts []llmprovider.Option) <-chan listResult0105 {
	out := make(chan listResult0105, 1)
	go func() {
		cat, err := List(ctx, llmprovider.ProviderTogether, src, opts...)
		out <- listResult0105{cat, err}
	}()
	return out
}

// mustEnd0105 ends a bound through end, or, when the listing never called
// the function that makes it, releases h with reply and fails the test.
func mustEnd0105(t *testing.T, end func(), h *held0105, reply func(*http.Request) (*http.Response, error)) {
	t.Helper()
	if end == nil {
		h.release(reply)
		t.Fatal("the listing never called the function for the bound the test ends")
	}
	end()
}

// notYet0105 fails if done has delivered.
func notYet0105[T any](t *testing.T, what string, done <-chan T) {
	t.Helper()
	select {
	case <-done:
		t.Fatalf("%s has returned; want it still waiting", what)
	default:
	}
}

// TestListingContext_LongBoundWaitsForTheEvent_0105 (LB4, LB18): with an
// hour-long bound, or one with no deadline, the listing waits for its event:
// held, it has not returned; released, it is live. A detached fetch on the
// process's cache with no deadline outlives its caller's cancel, and ends
// when the function's context ends.
func TestListingContext_LongBoundWaitsForTheEvent_0105(t *testing.T) {
	t.Run("hour", func(t *testing.T) {
		// Outside a bubble: a bubble's clock would spend the hour.
		r := &recorder0105{name: "h", make: func(_ int, p context.Context) (context.Context, context.CancelFunc) {
			return context.WithTimeout(p, time.Hour)
		}}
		c := &Cache{}
		defer close0105(t, c)
		tr := newHeld0105(together0105)
		done := listAsync0105(context.Background(), &tokens0105{value: "k-lb4-hour"}, opts0105(tr, c, r.option()))
		h := <-tr.held
		notYet0105(t, "List", done)
		if got := chain0105(h.req.Context()); got != "h#1 h#2" {
			t.Errorf("the held request carries the bounds %q; want the shared fetch's, h#1 h#2", got)
		}
		h.release(together0105)
		if res := <-done; res.err != nil || !res.cat.Live {
			t.Errorf("List = live %t, %v (Err %v); want live once released", res.cat.Live, res.err, res.cat.Err)
		}
	})
	t.Run("no_deadline", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			r := &recorder0105{name: "n"}
			c := &Cache{}
			tr := newHeld0105(together0105)
			done := listAsync0105(context.Background(), &tokens0105{value: "k-lb18"}, opts0105(tr, c, r.option()))
			h := <-tr.held
			synctest.Wait()
			notYet0105(t, "List", done)
			if d, ok := h.req.Context().Deadline(); ok {
				t.Errorf("the held request has a deadline %v; want none, the function's", d)
			}
			if got := chain0105(h.req.Context()); got != "n#1 n#2" {
				t.Errorf("the held request carries the bounds %q; want n#1 n#2", got)
			}
			h.release(together0105)
			if res := <-done; res.err != nil || !res.cat.Live {
				t.Errorf("List = live %t, %v (Err %v); want live once released", res.cat.Live, res.err, res.cat.Err)
			}
			close0105(t, c)
		})
	})
	t.Run("no_deadline_process_store", func(t *testing.T) {
		// The process's cache has no Close: only the function's context ends
		// the fetch. The key is this subtest's alone.
		r := &recorder0105{name: "p"}
		tr := newHeld0105(together0105)
		ctx, cancelCaller := context.WithCancel(context.Background())
		done := listAsync0105(ctx, &tokens0105{value: "k-lb18-process-store"}, opts0105(tr, nil, r.option()))
		h := <-tr.held
		cancelCaller()
		res := <-done
		if !errors.Is(res.cat.Err, context.Canceled) {
			t.Errorf("the caller's List Err = %v, %v; want context.Canceled", res.cat.Err, res.err)
		}
		if err := h.req.Context().Err(); err != nil {
			t.Fatalf("the held fetch's request ended with its caller: %v; want it detached", err)
		}
		if d, ok := h.req.Context().Deadline(); ok {
			t.Errorf("the held fetch's request has a deadline %v; want none", d)
		}
		r.cancelCall(t, 2, h)
		if got := <-tr.ended; got != h.req {
			t.Errorf("another request ended: %v", got.URL)
		}
	})
}

// TestListingContext_EndsOnTheTestsEvent_0105 (LB5): the test ends the
// call's own bound at its event, with Err context.DeadlineExceeded; List
// returns as at an expired bound, and the bound's CancelFunc has been called.
func TestListingContext_EndsOnTheTestsEvent_0105(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var own *eventBound
		var end func()
		r := &recorder0105{name: "e", make: func(n int, p context.Context) (context.Context, context.CancelFunc) {
			if n == 1 {
				own, end = newEventBound(p)
				return own, own.cancel
			}
			return context.WithCancel(p)
		}}
		c := &Cache{}
		tr := newHeld0105(together0105)
		done := listAsync0105(context.Background(), &tokens0105{value: "k-lb5"}, opts0105(tr, c, r.option()))
		h := <-tr.held
		synctest.Wait()
		notYet0105(t, "List", done)
		mustEnd0105(t, end, h, together0105)
		res := <-done
		if res.err != nil || res.cat.Live || !errors.Is(res.cat.Err, context.DeadlineExceeded) {
			t.Errorf("List = live %t, %v (Err %v); want the expired bound's outcome, Err matching context.DeadlineExceeded",
				res.cat.Live, res.err, res.cat.Err)
		}
		select {
		case <-own.ended:
		default:
			t.Error("the own bound's CancelFunc was not called when List returned")
		}
		h.release(together0105)
		close0105(t, c)
	})
}

const issuerHost0105 = "issuer.invalid"

// TestListingContext_RenewalOutlivesTheListing_0105 (LB6): the S9 case. A
// Grok session's first access is refused, its renewal is held, and the test
// ends the listing's own bound: List returns with the deadline error while
// the renewal is held, and the bound's CancelFunc has been called. Released,
// the renewal is the session's: rotated, Token returns the new pair; refused
// with invalid_grant, an error matching ErrAuthFailure. The session's attempt
// bound is context.WithCancel, so no 15 s bound decides the test either.
func TestListingContext_RenewalOutlivesTheListing_0105(t *testing.T) {
	for _, tc := range []struct {
		name  string
		reply func(*http.Request) (*http.Response, error)
		want  func(t *testing.T, tok llmprovider.Token, err error)
	}{
		{"rotated", func(r *http.Request) (*http.Response, error) {
			return reply0105(r, http.StatusOK, `{"access_token":"a-new","refresh_token":"rt-new","expires_in":3600}`)
		}, func(t *testing.T, tok llmprovider.Token, err error) {
			if err != nil || tok.Value != "a-new" {
				t.Errorf("session Token = %q, %v; want the rotated a-new", tok.Value, err)
			}
		}},
		{"refused", func(r *http.Request) (*http.Response, error) {
			return reply0105(r, http.StatusBadRequest, `{"error":"invalid_grant","error_description":"revoked"}`)
		}, func(t *testing.T, _ llmprovider.Token, err error) {
			if !errors.Is(err, llmprovider.ErrAuthFailure) {
				t.Errorf("session Token error = %v; want one matching ErrAuthFailure", err)
			}
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var issued atomic.Int32
			tr := newHeld0105(func(r *http.Request) (*http.Response, error) {
				if r.URL.Host == issuerHost0105 {
					return tc.reply(r)
				}
				if strings.HasSuffix(r.Header.Get("Authorization"), "a-old") {
					return reply0105(r, http.StatusUnauthorized, `{"error":"invalid access token"}`)
				}
				return reply0105(r, http.StatusOK, grokListing0033)
			})
			// The first refresh is held; any later one is answered at once.
			tr.hold = func(r *http.Request) bool { return r.URL.Host == issuerHost0105 && issued.Add(1) == 1 }
			session := &auth.OAuthSession{Provider: llmprovider.ProviderGrok, Issuer: auth.DefaultGrokOAuthIssuer,
				ClientID: auth.DefaultGrokOAuthClientID, Access: "a-old", Refresh: "rt-old", Expiry: time.Now().Add(time.Hour),
				TokenURL: "https://" + issuerHost0105 + "/oauth/token", HTTPClient: &http.Client{Transport: tr}}
			session.UseRefreshAttemptContext(func(p context.Context) (context.Context, context.CancelFunc) { return context.WithCancel(p) })
			var own *eventBound
			var end func()
			r := &recorder0105{name: "s", make: func(n int, p context.Context) (context.Context, context.CancelFunc) {
				if n == 1 {
					own, end = newEventBound(p)
					return own, own.cancel
				}
				return context.WithCancel(p)
			}}
			c := &Cache{}
			defer close0105(t, c)
			done := make(chan error, 1)
			go func() {
				_, err := List(context.Background(), llmprovider.ProviderGrok, session, opts0105(tr, c, r.option())...)
				done <- err
			}()
			h := <-tr.held
			if d, ok := h.req.Context().Deadline(); ok {
				t.Errorf("the held renewal's request has a deadline %v; want none", d)
			}
			mustEnd0105(t, end, h, tc.reply)
			if err := <-done; !errors.Is(err, context.DeadlineExceeded) {
				t.Errorf("List error = %v; want one matching context.DeadlineExceeded", err)
			}
			select {
			case <-own.ended:
			default:
				t.Error("the own bound's CancelFunc was not called when List returned")
			}
			if err := h.req.Context().Err(); err != nil {
				t.Fatalf("the renewal ended with the listing: %v; want it still held", err)
			}
			h.release(tc.reply)
			if err := session.Wait(context.Background()); err != nil {
				t.Fatalf("session Wait: %v", err)
			}
			tok, err := session.Token(context.Background())
			tc.want(t, tok, err)
		})
	}
}

// expectedChains0105 is, for one entry point, the bounds each listing token
// read and each request carries, in order.
type expectedChains0105 struct {
	reads, reqs []string
}

// TestListingContext_UsedAtEverySite_0105 (LB7): every request and listing
// token read of every entry point carries the markers the test's function
// put in its context, from the bound that applies at its site.
func TestListingContext_UsedAtEverySite_0105(t *testing.T) {
	want := map[string]expectedChains0105{
		"list":          {reads: []string{"u#1"}, reqs: []string{"u#1 u#2"}},
		"list_raw":      {reads: []string{"u#1"}, reqs: []string{"u#1"}},
		"lookup_model":  {reads: []string{"u#1", "u#1 u#2"}, reqs: []string{"u#1 u#2 u#3"}},
		"lookup_limits": {reads: []string{"u#1", "u#1", "u#1 u#2"}, reqs: []string{"u#1 u#2 u#3"}},
		"cached_model":  {reads: []string{"u#1 u#2"}, reqs: []string{"u#1 u#2 u#3"}},
	}
	check := func(t *testing.T, name string, tr *transport0105, src *tokens0105, outside int, w expectedChains0105) {
		t.Helper()
		var reads, reqs []string
		for _, ctx := range src.reads()[outside:] {
			reads = append(reads, chain0105(ctx))
		}
		for _, r := range tr.requests() {
			reqs = append(reqs, chain0105(r.Context()))
		}
		if !slices.Equal(reads, w.reads) || !slices.Equal(reqs, w.reqs) {
			t.Errorf("%s: token reads carry %q and requests %q; want %q and %q", name, reads, reqs, w.reads, w.reqs)
		}
	}
	for _, e := range entries0105 {
		t.Run(e.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				r := &recorder0105{name: "u"}
				tr := &transport0105{reply: together0105}
				src := &tokens0105{value: "k-lb7-" + e.name}
				c := &Cache{}
				if err := e.call(context.Background(), src, opts0105(tr, c, r.option())); err != nil {
					t.Fatalf("%s: %v", e.name, err)
				}
				synctest.Wait()
				check(t, e.name, tr, src, e.outside, want[e.name])
				close0105(t, c)
			})
		})
	}
	t.Run("ollama", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			r := &recorder0105{name: "u"}
			tr := &transport0105{reply: ollama0105}
			src := &tokens0105{}
			c := &Cache{}
			if _, err := List(context.Background(), llmprovider.ProviderOllama, src, opts0105(tr, c, r.option())...); err != nil {
				t.Fatalf("Ollama List: %v", err)
			}
			check(t, "ollama", tr, src, 0, expectedChains0105{reads: []string{"u#1"}, reqs: []string{"u#1", "u#1"}})
			close0105(t, c)
		})
	})
}

// TestListingContext_OwnBoundFirst_0105 (LB8): the calls nest, the outer
// first, each inner call's parent carrying the markers of the calls before
// it, and their count is 0105-MADR D1's, for a fresh cache and for a renewed
// credential.
func TestListingContext_OwnBoundFirst_0105(t *testing.T) {
	byName := map[string]entry0105{}
	for _, e := range entries0105 {
		byName[e.name] = e
	}
	for _, tc := range []struct {
		name, entry    string
		fresh, renewed []string
	}{
		{"list", "list", []string{"o#1<>", "o#2<o#1>"}, []string{"o#1<>", "o#2<o#1>", "o#3<o#1>"}},
		{"cached_model_chain", "cached_model", []string{"o#1<>", "o#2<o#1>", "o#3<o#1 o#2>"},
			[]string{"o#1<>", "o#2<o#1>", "o#3<o#1 o#2>", "o#4<o#1 o#2>"}},
		{"lookup_model_chain", "lookup_model", []string{"o#1<>", "o#2<o#1>", "o#3<o#1 o#2>"},
			[]string{"o#1<>", "o#2<o#1>", "o#3<o#1 o#2>", "o#4<o#1 o#2>"}},
		{"lookup_limits_chain", "lookup_limits", []string{"o#1<>", "o#2<o#1>", "o#3<o#1 o#2>"},
			[]string{"o#1<>", "o#2<o#1>", "o#3<o#1 o#2>", "o#4<o#1 o#2>"}},
	} {
		for _, renewed := range []bool{false, true} {
			name, want, reply := tc.name+"/fresh", tc.fresh, together0105
			value := "k-lb8-" + tc.name
			if renewed {
				name, want, reply = tc.name+"/renewed", tc.renewed, refusing0105(value).reply
			}
			t.Run(name, func(t *testing.T) {
				synctest.Test(t, func(t *testing.T) {
					r := &recorder0105{name: "o"}
					tr := &transport0105{reply: reply}
					c := &Cache{}
					if err := byName[tc.entry].call(context.Background(), &tokens0105{value: value}, opts0105(tr, c, r.option())); err != nil {
						t.Fatalf("%s: %v", tc.entry, err)
					}
					synctest.Wait()
					var got []string
					for _, call := range r.recorded() {
						got = append(got, call.String())
					}
					if !slices.Equal(got, want) {
						t.Errorf("%s: the calls, in order, are %q; want %q", name, got, want)
					}
					close0105(t, c)
				})
			})
		}
	}
}

// TestListingContext_ParentCancelEnds_0105 (LB11): the caller's cancel ends
// the listing with an error matching context.Canceled, with a conforming
// function and without one: List's Catalog.Err, ListRaw's error.
func TestListingContext_ParentCancelEnds_0105(t *testing.T) {
	for _, withOption := range []bool{true, false} {
		label := map[bool]string{true: "option", false: "default"}[withOption]
		more := func() []llmprovider.Option {
			if withOption {
				return []llmprovider.Option{(&recorder0105{name: "c"}).option()}
			}
			return nil
		}
		t.Run("list_"+label, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				c := &Cache{}
				tr := newHeld0105(together0105)
				ctx, cancel := context.WithCancel(context.Background())
				done := listAsync0105(ctx, &tokens0105{value: "k-lb11-list-" + label}, opts0105(tr, c, more()...))
				h := <-tr.held
				cancel()
				if res := <-done; res.err != nil || !errors.Is(res.cat.Err, context.Canceled) {
					t.Errorf("List = %v (Err %v); want Catalog.Err matching context.Canceled", res.err, res.cat.Err)
				}
				h.release(together0105)
				close0105(t, c)
			})
		})
		t.Run("list_raw_"+label, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				tr := newHeld0105(together0105)
				ctx, cancel := context.WithCancel(context.Background())
				done := make(chan error, 1)
				go func() {
					_, err := ListRaw(ctx, llmprovider.ProviderTogether, &tokens0105{value: "k-lb11-raw"}, opts0105(tr, nil, more()...)...)
					done <- err
				}()
				<-tr.held
				cancel()
				if err := <-done; !errors.Is(err, context.Canceled) {
					t.Errorf("ListRaw error = %v; want one matching context.Canceled", err)
				}
			})
		})
	}
}

// TestListingContext_JoinerBoundsOnlyItsWait_0105 (LB12): two callers share
// one fetch through one Cache, each with its own function. The fetch runs
// under the first's; the second's bounds only its own wait: ended, the
// second returns with the deadline error while the first still waits, and
// the second's function made no fetch bound. Released, the first is live.
func TestListingContext_JoinerBoundsOnlyItsWait_0105(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		first := &recorder0105{name: "a"}
		var own *eventBound
		var end func()
		second := &recorder0105{name: "b", make: func(n int, p context.Context) (context.Context, context.CancelFunc) {
			if n == 1 {
				own, end = newEventBound(p)
				return own, own.cancel
			}
			return context.WithCancel(p)
		}}
		c := &Cache{}
		tr := newHeld0105(together0105)
		doneA := listAsync0105(context.Background(), &tokens0105{value: "k-lb12"}, opts0105(tr, c, first.option()))
		h := <-tr.held
		doneB := listAsync0105(context.Background(), &tokens0105{value: "k-lb12"}, opts0105(tr, c, second.option()))
		synctest.Wait()
		notYet0105(t, "the second List", doneB)
		mustEnd0105(t, end, h, together0105)
		resB := <-doneB
		if resB.err != nil || !errors.Is(resB.cat.Err, context.DeadlineExceeded) {
			t.Errorf("the second List = %v (Err %v); want Err matching context.DeadlineExceeded", resB.err, resB.cat.Err)
		}
		synctest.Wait()
		notYet0105(t, "the first List", doneA)
		if calls := second.recorded(); len(calls) != 1 {
			t.Errorf("the second caller's function was called %v; want once, for its own bound", calls)
		}
		if reqs := tr.requests(); len(reqs) != 1 || chain0105(reqs[0].Context()) != "a#1 a#2" {
			t.Errorf("%d requests, the first carrying %q; want one, under the first caller's fetch bound a#1 a#2",
				len(reqs), chain0105(h.req.Context()))
		}
		h.release(together0105)
		if resA := <-doneA; resA.err != nil || !resA.cat.Live {
			t.Errorf("the first List = live %t, %v (Err %v); want live", resA.cat.Live, resA.err, resA.cat.Err)
		}
		close0105(t, c)
	})
}

// TestListingContext_ConcurrentCalls_0105 (LB13): one function called from
// 16 listings of different keys at once: no data race under -race, and each
// call's context is its own.
func TestListingContext_ConcurrentCalls_0105(t *testing.T) {
	const n = 16
	r := &recorder0105{name: "x"}
	tr := &transport0105{reply: together0105}
	c := &Cache{}
	defer close0105(t, c)
	var wg sync.WaitGroup
	results := make([]listResult0105, n)
	for i := range n {
		wg.Go(func() {
			cat, err := List(context.Background(), llmprovider.ProviderTogether, &tokens0105{value: fmt.Sprintf("k-lb13-%d", i)},
				opts0105(tr, c, r.option())...)
			results[i] = listResult0105{cat, err}
		})
	}
	wg.Wait()
	for i, res := range results {
		if res.err != nil || !res.cat.Live {
			t.Errorf("listing %d = live %t, %v (Err %v); want live", i, res.cat.Live, res.err, res.cat.Err)
		}
	}
	calls := r.recorded()
	if len(calls) != 2*n {
		t.Fatalf("the function was called %d times, want %d", len(calls), 2*n)
	}
	parentOf := map[string]string{}
	for _, call := range calls {
		parentOf[call.marker] = call.parent
	}
	seen := map[string]bool{}
	for _, req := range tr.requests() {
		got := chain0105(req.Context())
		own, fetch, ok := strings.Cut(got, " ")
		if !ok || parentOf[fetch] != own || parentOf[own] != "" || seen[got] {
			t.Errorf("a request carries %q; want its own listing's two bounds, the fetch's under its own", got)
		}
		seen[got] = true
	}
	if len(seen) != n {
		t.Errorf("%d distinct requests, want %d", len(seen), n)
	}
}

// TestListingContext_NilContext_0105 (LB14): a function that returns a nil
// context fails the listing with an error matching ErrInvalidRequest that
// names catalog.WithListingContext, before any request; a CancelFunc
// returned with it is called.
func TestListingContext_NilContext_0105(t *testing.T) {
	nilAt := func(at int, called *atomic.Int32) llmprovider.Option {
		r := &recorder0105{name: "z", make: func(n int, p context.Context) (context.Context, context.CancelFunc) {
			if n == at {
				return nil, func() { called.Add(1) }
			}
			return context.WithCancel(p)
		}}
		return r.option()
	}
	named := func(err error) bool {
		return errors.Is(err, llmprovider.ErrInvalidRequest) && err != nil && strings.Contains(err.Error(), "catalog.WithListingContext")
	}
	t.Run("list", func(t *testing.T) {
		var called atomic.Int32
		tr := &transport0105{reply: together0105}
		c := &Cache{}
		defer close0105(t, c)
		_, err := List(context.Background(), llmprovider.ProviderTogether, &tokens0105{value: "k-lb14"}, opts0105(tr, c, nilAt(1, &called))...)
		if !named(err) || len(tr.requests()) != 0 || called.Load() != 1 {
			t.Errorf("List = %v, %d requests, cancel called %d times; want ErrInvalidRequest naming catalog.WithListingContext, none, once",
				err, len(tr.requests()), called.Load())
		}
	})
	t.Run("shared_fetch", func(t *testing.T) {
		var called atomic.Int32
		tr := &transport0105{reply: together0105}
		c := &Cache{}
		defer close0105(t, c)
		cat, err := List(context.Background(), llmprovider.ProviderTogether, &tokens0105{value: "k-lb14-fetch"},
			opts0105(tr, c, nilAt(2, &called))...)
		if err != nil || !named(cat.Err) || len(tr.requests()) != 0 || called.Load() != 1 {
			t.Errorf("List = %v (Err %v), %d requests, cancel called %d times; want Err matching ErrInvalidRequest naming "+
				"catalog.WithListingContext, none, once", err, cat.Err, len(tr.requests()), called.Load())
		}
	})
	t.Run("list_raw", func(t *testing.T) {
		var called atomic.Int32
		tr := &transport0105{reply: together0105}
		_, err := ListRaw(context.Background(), llmprovider.ProviderTogether, &tokens0105{value: "k-lb14-raw"}, opts0105(tr, nil, nilAt(1, &called))...)
		if !named(err) || len(tr.requests()) != 0 || called.Load() != 1 {
			t.Errorf("ListRaw = %v, %d requests, cancel called %d times; want ErrInvalidRequest naming catalog.WithListingContext, none, once",
				err, len(tr.requests()), called.Load())
		}
	})
}

// TestListingContext_NilCancel_0105 (LB15): a nil CancelFunc is skipped, and
// the listing completes.
func TestListingContext_NilCancel_0105(t *testing.T) {
	var stops []context.CancelFunc
	var mu sync.Mutex
	defer func() {
		for _, stop := range stops {
			stop()
		}
	}()
	opt := WithListingContext(func(p context.Context) (context.Context, context.CancelFunc) {
		ctx, stop := context.WithCancel(p)
		mu.Lock()
		stops = append(stops, stop)
		mu.Unlock()
		return ctx, nil
	})
	tr := &transport0105{reply: together0105}
	c := &Cache{}
	defer close0105(t, c)
	cat, err := List(context.Background(), llmprovider.ProviderTogether, &tokens0105{value: "k-lb15"}, opts0105(tr, c, opt)...)
	if err != nil || !cat.Live {
		t.Errorf("List = live %t, %v (Err %v); want live", cat.Live, err, cat.Err)
	}
}

// TestListingContext_LastWinsAndScoped_0105 (LB16): of two options the last
// wins; one scoped with For(id, …) applies to its id only.
func TestListingContext_LastWinsAndScoped_0105(t *testing.T) {
	run := func(t *testing.T, value string, more ...llmprovider.Option) []string {
		t.Helper()
		tr := &transport0105{reply: together0105}
		c := &Cache{}
		defer close0105(t, c)
		if cat, err := List(context.Background(), llmprovider.ProviderTogether, &tokens0105{value: value}, opts0105(tr, c, more...)...); err != nil || !cat.Live {
			t.Fatalf("List = live %t, %v (Err %v)", cat.Live, err, cat.Err)
		}
		var chains []string
		for _, r := range tr.requests() {
			chains = append(chains, chain0105(r.Context()))
		}
		return chains
	}
	t.Run("last_wins", func(t *testing.T) {
		first, second := &recorder0105{name: "first"}, &recorder0105{name: "second"}
		got := run(t, "k-lb16-last", first.option(), second.option())
		if len(first.recorded()) != 0 || !slices.Equal(got, []string{"second#1 second#2"}) {
			t.Errorf("first called %v, requests carry %q; want the last option's alone, second#1 second#2", first.recorded(), got)
		}
	})
	t.Run("scoped_other", func(t *testing.T) {
		grok := &recorder0105{name: "grok"}
		got := run(t, "k-lb16-other", llmprovider.For(llmprovider.ProviderGrok, grok.option()))
		if len(grok.recorded()) != 0 || !slices.Equal(got, []string{""}) {
			t.Errorf("Grok's function called %v, requests carry %q; want it unused for Together", grok.recorded(), got)
		}
	})
	t.Run("scoped_own", func(t *testing.T) {
		together := &recorder0105{name: "tg"}
		got := run(t, "k-lb16-own", llmprovider.For(llmprovider.ProviderTogether, together.option()))
		if !slices.Equal(got, []string{"tg#1 tg#2"}) {
			t.Errorf("requests carry %q; want Together's scoped function's, tg#1 tg#2", got)
		}
	})
}

// TestListingContext_CacheCloseEndsTheFetch_0105 (LB17): with an hour-long
// bound, Cache.Close still ends the held fetch, and returns once it has
// ended.
func TestListingContext_CacheCloseEndsTheFetch_0105(t *testing.T) {
	// Outside a bubble: a bubble's clock would spend the hour.
	r := &recorder0105{name: "k", make: func(_ int, p context.Context) (context.Context, context.CancelFunc) {
		return context.WithTimeout(p, time.Hour)
	}}
	c := &Cache{}
	tr := newHeld0105(together0105)
	done := listAsync0105(context.Background(), &tokens0105{value: "k-lb17"}, opts0105(tr, c, r.option()))
	h := <-tr.held
	if err := c.Close(context.Background()); err != nil {
		t.Errorf("Cache.Close = %v, want nil", err)
	}
	if err := h.req.Context().Err(); err == nil {
		t.Error("Close returned while the fetch's request was still live")
	}
	<-done
}

// TestListingContext_DetachedFetchEnds_0105 (LB27): a shared fetch is
// detached from every caller: a caller's cancel ends only its own wait, a
// second caller joins the fetch with no second request, and the fetch ends
// when the function's context ends or the Cache closes.
func TestListingContext_DetachedFetchEnds_0105(t *testing.T) {
	t.Run("caller_cancel", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			r := &recorder0105{name: "d"}
			c := &Cache{}
			tr := newHeld0105(together0105)
			ctx, cancel := context.WithCancel(context.Background())
			done := listAsync0105(ctx, &tokens0105{value: "k-lb27-cancel"}, opts0105(tr, c, r.option()))
			h := <-tr.held
			cancel()
			if res := <-done; !errors.Is(res.cat.Err, context.Canceled) {
				t.Errorf("the caller's List Err = %v, %v; want context.Canceled", res.cat.Err, res.err)
			}
			if err := h.req.Context().Err(); err != nil {
				t.Errorf("the held fetch's request ended with its caller: %v; want it detached", err)
			}
			h.release(together0105)
			close0105(t, c)
		})
	})
	t.Run("joiner", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			r := &recorder0105{name: "d"}
			c := &Cache{}
			tr := newHeld0105(together0105)
			doneA := listAsync0105(context.Background(), &tokens0105{value: "k-lb27-join"}, opts0105(tr, c, r.option()))
			h := <-tr.held
			doneB := listAsync0105(context.Background(), &tokens0105{value: "k-lb27-join"}, opts0105(tr, c, r.option()))
			synctest.Wait()
			notYet0105(t, "the second List", doneB)
			if n := len(tr.requests()); n != 1 {
				t.Errorf("%d requests with a second caller waiting; want the one fetch", n)
			}
			h.release(together0105)
			for i, done := range []<-chan listResult0105{doneA, doneB} {
				if res := <-done; res.err != nil || !res.cat.Live {
					t.Errorf("caller %d = live %t, %v (Err %v); want live", i+1, res.cat.Live, res.err, res.cat.Err)
				}
			}
			if n := len(tr.requests()); n != 1 {
				t.Errorf("%d requests; want the one fetch", n)
			}
			close0105(t, c)
		})
	})
	t.Run("fn_context_ends", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			r := &recorder0105{name: "d"}
			c := &Cache{}
			tr := newHeld0105(together0105)
			done := listAsync0105(context.Background(), &tokens0105{value: "k-lb27-fn"}, opts0105(tr, c, r.option()))
			h := <-tr.held
			r.cancelCall(t, 2, h)
			if got := <-tr.ended; got != h.req {
				t.Errorf("another request ended: %v", got.URL)
			}
			if res := <-done; res.cat.Live {
				t.Errorf("List is live after its fetch's bound ended (Err %v)", res.cat.Err)
			}
			close0105(t, c)
		})
	})
	t.Run("cache_close", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			r := &recorder0105{name: "d"}
			c := &Cache{}
			tr := newHeld0105(together0105)
			done := listAsync0105(context.Background(), &tokens0105{value: "k-lb27-close"}, opts0105(tr, c, r.option()))
			h := <-tr.held
			close0105(t, c)
			if got := <-tr.ended; got != h.req {
				t.Errorf("another request ended: %v", got.URL)
			}
			<-done
		})
	})
}

// TestListingContext_DocRule_0105 (LB27): WithListingContext's doc comment,
// read through go/doc, carries the rule that pairs a long or deadline-free
// bound with WithCache.
func TestListingContext_DocRule_0105(t *testing.T) {
	fset := token.NewFileSet()
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	var files []*ast.File
	for _, e := range entries {
		name := e.Name()
		if !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(fset, name, nil, parser.ParseComments)
		if err != nil {
			t.Fatal(err)
		}
		files = append(files, f)
	}
	pkg, err := doc.NewFromFiles(fset, files, "github.com/maccavelli/go-llmprovider-sdk/llmprovider/catalog")
	if err != nil {
		t.Fatal(err)
	}
	const rule = "A caller whose fn returns a long or deadline-free context also passes WithCache with a Cache it closes."
	for _, fn := range pkg.Funcs {
		if fn.Name == "WithListingContext" {
			if text := strings.Join(strings.Fields(fn.Doc), " "); !strings.Contains(text, rule) {
				t.Errorf("WithListingContext's doc lacks the rule %q", rule)
			}
			return
		}
	}
	t.Fatal("no WithListingContext in the package's doc")
}

// TestListingContext_CancelEndedBound_0105 (LB28): a bound ended by cancel,
// split by site. Each subtest ends exactly one named call. The listing's own
// bound, read bare, gives the static catalog and serves no last good
// listing; a bound a request carries comes back from the transport as a
// transient failure, so a key listing serves the last good listing, and a
// direct site returns an error matching context.Canceled; the event-ended
// helper on the own bound serves the last good listing with the deadline
// error.
func TestListingContext_CancelEndedBound_0105(t *testing.T) {
	seed := []string{"seed/kept-a", "seed/kept-b"}
	served := func(cat Catalog) bool { return slices.Equal(cat.Usable, seed) }
	t.Run("own_bound_canceled", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			r := &recorder0105{name: "q"}
			c := &Cache{}
			tr := newHeld0105(together0105)
			done := listAsync0105(context.Background(), &tokens0105{value: "k-lb28-own"},
				opts0105(tr, c, r.option(), WithLastGood(seed, time.Now())))
			h := <-tr.held
			r.cancelCall(t, 1, h)
			res := <-done
			if res.err != nil || res.cat.Source != ListStatic || res.cat.Live || !errors.Is(res.cat.Err, context.Canceled) ||
				errors.Is(res.cat.Err, context.DeadlineExceeded) || served(res.cat) {
				t.Errorf("List = %v, source %q, live %t, Err %v, usable %v; want the static catalog, Err matching "+
					"context.Canceled and not the deadline, the last good listing not served",
					res.err, res.cat.Source, res.cat.Live, res.cat.Err, res.cat.Usable)
			}
			h.release(together0105)
			close0105(t, c)
		})
	})
	t.Run("request_bound_canceled", func(t *testing.T) {
		// The call at n returns a context already cancelled; every other is
		// left live.
		cancelledAt := func(at int) *recorder0105 {
			return &recorder0105{name: "q", make: func(n int, p context.Context) (context.Context, context.CancelFunc) {
				ctx, cancel := context.WithCancel(p)
				if n == at {
					cancel()
				}
				return ctx, cancel
			}}
		}
		t.Run("list", func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				c := &Cache{}
				tr := &transport0105{reply: together0105}
				cat, err := List(context.Background(), llmprovider.ProviderTogether, &tokens0105{value: "k-lb28-request"},
					opts0105(tr, c, cancelledAt(2).option(), WithLastGood(seed, time.Now()))...)
				if err != nil || cat.Source != ListStale || !served(cat) || !transientListingFailure(cat.Err) {
					t.Errorf("List = %v, source %q, Err %v, usable %v; want the last good listing, stale, after a transient failure",
						err, cat.Source, cat.Err, cat.Usable)
				}
				close0105(t, c)
			})
		})
		t.Run("list_raw", func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				tr := &transport0105{reply: together0105}
				_, err := ListRaw(context.Background(), llmprovider.ProviderTogether, &tokens0105{value: "k-lb28-raw"},
					opts0105(tr, nil, cancelledAt(1).option())...)
				if !errors.Is(err, context.Canceled) {
					t.Errorf("ListRaw error = %v; want one matching context.Canceled", err)
				}
			})
		})
		for _, e := range []entry0105{entries0105[2], entries0105[3]} {
			t.Run(e.name, func(t *testing.T) {
				synctest.Test(t, func(t *testing.T) {
					c := &Cache{}
					tr := newHeld0105(together0105)
					done := make(chan error, 1)
					go func() {
						done <- e.call(context.Background(), &tokens0105{value: "k-lb28-" + e.name}, opts0105(tr, c, cancelledAt(1).option()))
					}()
					h := <-tr.held
					if err := <-done; !errors.Is(err, context.Canceled) {
						t.Errorf("%s error = %v; want one matching context.Canceled", e.name, err)
					}
					h.release(together0105)
					close0105(t, c)
				})
			})
		}
	})
	t.Run("deadline", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			var end func()
			r := &recorder0105{name: "q", make: func(n int, p context.Context) (context.Context, context.CancelFunc) {
				if n == 1 {
					var own *eventBound
					own, end = newEventBound(p)
					return own, own.cancel
				}
				return context.WithCancel(p)
			}}
			c := &Cache{}
			tr := newHeld0105(together0105)
			done := listAsync0105(context.Background(), &tokens0105{value: "k-lb28-deadline"},
				opts0105(tr, c, r.option(), WithLastGood(seed, time.Now())))
			h := <-tr.held
			mustEnd0105(t, end, h, together0105)
			res := <-done
			if res.err != nil || res.cat.Source != ListStale || !served(res.cat) || !errors.Is(res.cat.Err, context.DeadlineExceeded) {
				t.Errorf("List = %v, source %q, Err %v, usable %v; want the last good listing, stale, Err matching context.DeadlineExceeded",
					res.err, res.cat.Source, res.cat.Err, res.cat.Usable)
			}
			h.release(together0105)
			close0105(t, c)
		})
	})
}
