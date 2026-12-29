package signin_test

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

	"github.com/maccavelli/go-llmprovider-sdk/authcontract"
	"github.com/maccavelli/go-llmprovider-sdk/llmprovider"
	"github.com/maccavelli/go-llmprovider-sdk/llmprovider/auth"
	"github.com/maccavelli/go-llmprovider-sdk/llmprovider/catalog"
	"github.com/maccavelli/go-llmprovider-sdk/llmprovider/providers/kilo"
	"github.com/maccavelli/go-llmprovider-sdk/llmprovider/x/signin"
)

// The tests of signin.WithVerifyContext and its pairing with
// auth.WithRequestContext (0107-MADR, rows VB1 to VB22, VB34 and VB35). Every
// one waits on events only: a channel the code under test closes or sends on,
// never a fixed duration (VB21). A test that waits on an event runs in a
// synctest bubble, so a wait nothing can end fails at once as a deadlock. A test
// that expects no request uses an answering transport, so a regression that sends
// one fails on the count at once, on no clock. In a
// deadline test the bubble's clock reaches a bound that nothing else ends.

// markerKey0107 carries a test marker on a context.
type markerKey0107 struct{}

// marked0107 is the marker ctx carries, or "".
func marked0107(ctx context.Context) string {
	m, _ := ctx.Value(markerKey0107{}).(string)
	return m
}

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

// isEnded reports, without blocking, whether the bound's CancelFunc was called.
func (b *eventBound) isEnded() bool {
	select {
	case <-b.ended:
		return true
	default:
		return false
	}
}

// TestEventBound_0107 pins the helper (plant PL-EB): ending it gives
// context.DeadlineExceeded, the parent's end gives the parent's error, and
// its cancel closes ended.
func TestEventBound_0107(t *testing.T) {
	t.Run("event", func(t *testing.T) {
		b, end := newEventBound(context.Background())
		defer b.cancel()
		call0107(t, end)
		<-b.Done()
		if !errors.Is(b.Err(), context.DeadlineExceeded) {
			t.Errorf("Err after the event = %v; want context.DeadlineExceeded", b.Err())
		}
		if b.isEnded() {
			t.Error("ended is closed before the cancel was called")
		}
		b.cancel()
		if !b.isEnded() {
			t.Error("ended is open after the cancel was called")
		}
		if !errors.Is(b.Err(), context.DeadlineExceeded) {
			t.Errorf("Err after the cancel = %v; want it unchanged, context.DeadlineExceeded", b.Err())
		}
	})
	t.Run("parent", func(t *testing.T) {
		parent, cancelParent := context.WithCancel(context.Background())
		b, _ := newEventBound(parent)
		defer b.cancel()
		cancelParent()
		<-b.Done()
		if !errors.Is(b.Err(), context.Canceled) {
			t.Errorf("Err after the parent's end = %v; want context.Canceled", b.Err())
		}
	})
}

// seen0107 is one request the transport saw.
type seen0107 struct {
	deadline time.Time
	has      bool
	marker   string
	release  chan struct{}
	// ctx is the request's context. A context a test's function made from a
	// custom parent ends a goroutine hop after the parent does, so a test that
	// ends a bound and then releases the request waits on ctx.Done first.
	ctx  context.Context
	host string
}

// tr0107 is an in-memory transport. In "stall" mode a request answers
// nothing and returns its context's error when that ends, as a profile that
// does not answer does; in "hold" mode it waits for the test to close
// seen.release, then returns its context's error if that has ended, else the
// answer; in "answer" mode it answers at once. No socket is opened.
type tr0107 struct {
	n      atomic.Int32
	seen   chan *seen0107
	mode   string
	status int
}

func newTr0107(mode string, status int) *tr0107 {
	return &tr0107{seen: make(chan *seen0107, 64), mode: mode, status: status}
}

func (tr *tr0107) RoundTrip(r *http.Request) (*http.Response, error) {
	tr.n.Add(1)
	dl, has := r.Context().Deadline()
	s := &seen0107{deadline: dl, has: has, marker: marked0107(r.Context()), release: make(chan struct{}), ctx: r.Context(), host: r.URL.Host}
	tr.seen <- s
	switch tr.mode {
	case "hold":
		<-s.release
	case "stall":
		<-r.Context().Done()
	}
	if err := r.Context().Err(); err != nil {
		return nil, err
	}
	status := tr.status
	body := `{"user":{"email":"u@example.test"},"organizations":[]}`
	if status == 0 {
		status = http.StatusOK
	}
	if status == http.StatusUnauthorized {
		body = `{"error":"Invalid token"}`
	}
	return &http.Response{StatusCode: status, Status: fmt.Sprintf("%d %s", status, http.StatusText(status)),
		Header: http.Header{}, Body: io.NopCloser(strings.NewReader(body)), Request: r}, nil
}

func (tr *tr0107) client() llmprovider.Option {
	return llmprovider.WithHTTPClient(&http.Client{Transport: tr})
}

// rec0107 is a function option's function that marks each context it makes
// "<name>#<call>", records each call, and counts the CancelFuncs it returned
// that were called. Unless mk says otherwise, a call returns
// context.WithCancel of the marked parent, with no deadline.
type rec0107 struct {
	name    string
	mk      func(n int, parent context.Context) (context.Context, context.CancelFunc)
	calls   atomic.Int32
	cancels atomic.Int32
	mu      sync.Mutex
	parents []string
	ended   []bool
}

func (r *rec0107) fn(parent context.Context) (context.Context, context.CancelFunc) {
	n := int(r.calls.Add(1))
	r.mu.Lock()
	r.parents = append(r.parents, marked0107(parent))
	r.ended = append(r.ended, parent.Err() != nil)
	r.mu.Unlock()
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

func (r *rec0107) verify() llmprovider.Option  { return signin.WithVerifyContext(r.fn) }
func (r *rec0107) request() llmprovider.Option { return auth.WithRequestContext(r.fn) }

// verifyAsync0107 runs VerifyKilo on its own goroutine.
func verifyAsync0107(ctx context.Context, org string, opts ...llmprovider.Option) <-chan error {
	done := make(chan error, 1)
	go func() { done <- signin.VerifyKilo(ctx, kiloGood0080, org, opts...) }()
	return done
}

// call0107 runs end, the function that ends a bound the test made, or stops
// the test when the code under test never called the option's function (so
// end was never set), as a failure and not a panic.
func call0107(t *testing.T, end func()) {
	t.Helper()
	if end == nil {
		t.Fatal("the option's function was never called, so there is no bound to end")
	}
	end()
}

// notYet0107 fails the test if done has already delivered, without waiting.
func notYet0107(t *testing.T, done <-chan error) {
	t.Helper()
	select {
	case err := <-done:
		t.Errorf("VerifyKilo returned %v while its request was held; want it to wait", err)
	default:
	}
}

// both0107 is the option list gobble passes: both options, each returning
// context.WithCancel of its parent, so that no bound but the caller's cancel
// is in the SDK's part of the path.
func both0107(tr *tr0107, v, a *rec0107) []llmprovider.Option {
	return []llmprovider.Option{tr.client(), v.verify(), a.request()}
}

// wantCancels0107 checks how many CancelFuncs of r were called.
func wantCancels0107(t *testing.T, r *rec0107, want int32) {
	t.Helper()
	if got := r.cancels.Load(); got != want {
		t.Errorf("%s: %d CancelFunc calls; want %d", r.name, got, want)
	}
}

// TestVerifyContext_DefaultIsTenSeconds_0107 (VB1): with neither option the
// check runs under a timeout of verifyLimit, 10 s; a profile
// that never answers ends at the bound and VerifyKilo returns nil.
// SetVerifyLimit still sets the default, and with the limit lifted to an hour
// and no option the request's own bound, the 30 s of doBounded, is its
// deadline.
func TestVerifyContext_DefaultIsTenSeconds_0107(t *testing.T) {
	t.Run("default", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			start := time.Now()
			tr := newTr0107("stall", 0)
			err := signin.VerifyKilo(context.Background(), kiloGood0080, "", tr.client())
			s := <-tr.seen
			if err != nil || tr.n.Load() != 1 {
				t.Errorf("VerifyKilo = %v after %d requests; want nil after one", err, tr.n.Load())
			}
			if got := s.deadline.Sub(start); !s.has || got != 10*time.Second {
				t.Errorf("request deadline start+%v (set %t); want start+10s", got, s.has)
			}
		})
	})
	t.Run("hour_default", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			defer signin.SetVerifyLimit(time.Hour)()
			start := time.Now()
			tr := newTr0107("stall", 0)
			err := signin.VerifyKilo(context.Background(), kiloGood0080, "", tr.client())
			s := <-tr.seen
			if err != nil {
				t.Errorf("VerifyKilo = %v; want nil", err)
			}
			if got := s.deadline.Sub(start); !s.has || got != 30*time.Second {
				t.Errorf("request deadline start+%v (set %t); want start+30s, the request's own bound", got, s.has)
			}
		})
	})
}

// TestVerifyContext_NilIsTheDefault_0107 (VB2): WithVerifyContext(nil) is
// the default, as absent.
func TestVerifyContext_NilIsTheDefault_0107(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		start := time.Now()
		tr := newTr0107("stall", 0)
		err := signin.VerifyKilo(context.Background(), kiloGood0080, "", tr.client(), signin.WithVerifyContext(nil))
		s := <-tr.seen
		if err != nil {
			t.Errorf("VerifyKilo = %v; want nil", err)
		}
		if got := s.deadline.Sub(start); got != 10*time.Second {
			t.Errorf("request deadline start+%v; want start+10s", got)
		}
	})
}

// TestVerifyContext_AlreadyOver_0107 (VB3): a bound that is over before the
// read sends no request; the result is nil, "cannot say", and the CancelFunc
// is called.
func TestVerifyContext_AlreadyOver_0107(t *testing.T) {
	for name, d := range map[string]time.Duration{"zero": 0, "negative": -time.Second} {
		t.Run(name, func(t *testing.T) {
			r := &rec0107{name: "v", mk: func(_ int, p context.Context) (context.Context, context.CancelFunc) {
				return context.WithTimeout(p, d)
			}}
			tr := newTr0107("answer", 0)
			err := signin.VerifyKilo(context.Background(), kiloGood0080, "", tr.client(), r.verify())
			if err != nil || tr.n.Load() != 0 {
				t.Errorf("VerifyKilo = %v after %d requests; want nil and none", err, tr.n.Load())
			}
			wantCancels0107(t, r, 1)
		})
	}
}

// TestVerifyContext_LongBound_0107 (VB4): an hour long verify bound, with
// the auth option lifting the request's own 30 s, is the request's deadline,
// not 10 s or 30 s; held, the check has not returned; released with 200 it
// returns nil, with 401 an error matching ErrAuthFailure. With the verify
// option alone the request's nearer bound, 30 s, is its deadline.
func TestVerifyContext_LongBound_0107(t *testing.T) {
	for name, status := range map[string]int{"accepted": 200, "refused": 401} {
		t.Run(name, inBubble0107(func(t *testing.T) {
			var hourEnds time.Time
			v := &rec0107{name: "v", mk: func(_ int, p context.Context) (context.Context, context.CancelFunc) {
				c, cancel := context.WithTimeout(p, time.Hour)
				hourEnds, _ = c.Deadline()
				return c, cancel
			}}
			a := &rec0107{name: "a"}
			tr := newTr0107("hold", status)
			done := verifyAsync0107(context.Background(), "", both0107(tr, v, a)...)
			s := <-tr.seen
			if !s.has || !s.deadline.Equal(hourEnds) {
				t.Errorf("request deadline %v (set %t); want the verify function's, %v", s.deadline, s.has, hourEnds)
			}
			notYet0107(t, done)
			close(s.release)
			err := <-done
			if status == 200 && err != nil {
				t.Errorf("VerifyKilo = %v; want nil", err)
			}
			if status == 401 && !errors.Is(err, llmprovider.ErrAuthFailure) {
				t.Errorf("VerifyKilo = %v; want an error matching ErrAuthFailure", err)
			}
		}))
	}
	t.Run("verify_only", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			start := time.Now()
			v := &rec0107{name: "v", mk: func(_ int, p context.Context) (context.Context, context.CancelFunc) {
				return context.WithTimeout(p, time.Hour)
			}}
			tr := newTr0107("stall", 0)
			err := signin.VerifyKilo(context.Background(), kiloGood0080, "", tr.client(), v.verify())
			s := <-tr.seen
			if err != nil {
				t.Errorf("VerifyKilo = %v; want nil", err)
			}
			if got := s.deadline.Sub(start); got != 30*time.Second {
				t.Errorf("request deadline start+%v; want start+30s, the request's own bound", got)
			}
		})
	})
}

// TestVerifyContext_NoDeadline_0107 (VB5): with both options returning
// context.WithCancel, the request carries no deadline and ends at the
// profile's answer.
func TestVerifyContext_NoDeadline_0107(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		v, a := &rec0107{name: "v"}, &rec0107{name: "a"}
		tr := newTr0107("hold", 0)
		done := verifyAsync0107(context.Background(), "", both0107(tr, v, a)...)
		s := <-tr.seen
		if s.has {
			t.Errorf("request has a deadline, %v; want none", s.deadline)
		}
		notYet0107(t, done)
		close(s.release)
		if err := <-done; err != nil {
			t.Errorf("VerifyKilo = %v; want nil", err)
		}
		wantCancels0107(t, v, 1)
		wantCancels0107(t, a, 1)
	})
}

// TestVerifyContext_EndsOnTheTestsEvent_0107 (VB6, VB7): the bound ended at
// the test's event, with Err DeadlineExceeded or Canceled, ends the read;
// VerifyKilo returns nil, "cannot say", and its CancelFunc was called by then.
func TestVerifyContext_EndsOnTheTestsEvent_0107(t *testing.T) {
	t.Run("deadline", inBubble0107(func(t *testing.T) {
		var own *eventBound
		var end func()
		v := &rec0107{name: "v", mk: func(_ int, p context.Context) (context.Context, context.CancelFunc) {
			own, end = newEventBound(p)
			return own, own.cancel
		}}
		a := &rec0107{name: "a"}
		tr := newTr0107("stall", 0)
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		done := verifyAsync0107(ctx, "", both0107(tr, v, a)...)
		<-tr.seen
		notYet0107(t, done)
		call0107(t, end)
		if err := <-done; err != nil {
			t.Errorf("VerifyKilo = %v; want nil, the bound's end is cannot say", err)
		}
		if !own.isEnded() {
			t.Error("the bound's CancelFunc was not called when VerifyKilo returned")
		}
	}))
	t.Run("canceled", inBubble0107(func(t *testing.T) {
		var end context.CancelFunc
		v := &rec0107{name: "v", mk: func(_ int, p context.Context) (context.Context, context.CancelFunc) {
			c, cancel := context.WithCancel(p)
			end = cancel
			return c, cancel
		}}
		a := &rec0107{name: "a"}
		tr := newTr0107("stall", 0)
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		done := verifyAsync0107(ctx, "", both0107(tr, v, a)...)
		<-tr.seen
		call0107(t, end)
		err := <-done
		if err != nil || errors.Is(err, context.Canceled) {
			t.Errorf("VerifyKilo = %v; want nil, not an error matching context.Canceled", err)
		}
	}))
}

// TestVerifyContext_CallerCancel_0107 (VB8): the caller cancels while the
// read is held, the bound live: an error matching context.Canceled, wrapped,
// not ErrAuthFailure; the kind is canceled; the CancelFunc was called.
func TestVerifyContext_CallerCancel_0107(t *testing.T) {
	for name, withAuth := range map[string]bool{"default_bound": false, "no_deadline": true} {
		t.Run(name, inBubble0107(func(t *testing.T) {
			v := &rec0107{name: "v", mk: func(_ int, p context.Context) (context.Context, context.CancelFunc) {
				if withAuth {
					return context.WithCancel(p)
				}
				return context.WithTimeout(p, time.Hour)
			}}
			a := &rec0107{name: "a"}
			tr := newTr0107("stall", 0)
			opts := []llmprovider.Option{tr.client(), v.verify()}
			if withAuth {
				opts = append(opts, a.request())
			}
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			done := verifyAsync0107(ctx, "", opts...)
			<-tr.seen
			cancel()
			err := <-done
			if !errors.Is(err, context.Canceled) || errors.Is(err, llmprovider.ErrAuthFailure) {
				t.Errorf("VerifyKilo = %v; want an error matching context.Canceled, not nil", err)
			}
			if k := signin.ErrorKindOf(err); k != authcontract.FailureCanceled {
				t.Errorf("kind %q; want canceled", k)
			}
			wantCancels0107(t, v, 1)
		}))
	}
}

// TestVerifyContext_CallerAfterBound_0107 (VB9, VB10): both ended before
// VerifyKilo returns, the bound first, then the caller: the caller's error
// wins. The caller's cancel after the return changes nothing.
func TestVerifyContext_CallerAfterBound_0107(t *testing.T) {
	t.Run("before_return", inBubble0107(func(t *testing.T) {
		var own *eventBound
		var end func()
		v := &rec0107{name: "v", mk: func(_ int, p context.Context) (context.Context, context.CancelFunc) {
			own, end = newEventBound(p)
			return own, own.cancel
		}}
		a := &rec0107{name: "a"}
		tr := newTr0107("hold", 0)
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		done := verifyAsync0107(ctx, "", both0107(tr, v, a)...)
		s := <-tr.seen
		call0107(t, end)
		cancel()
		<-s.ctx.Done()
		close(s.release)
		if err := <-done; !errors.Is(err, context.Canceled) {
			t.Errorf("VerifyKilo = %v; want the caller's error, matching context.Canceled", err)
		}
	}))
	t.Run("after_return", inBubble0107(func(t *testing.T) {
		var own *eventBound
		var end func()
		v := &rec0107{name: "v", mk: func(_ int, p context.Context) (context.Context, context.CancelFunc) {
			own, end = newEventBound(p)
			return own, own.cancel
		}}
		a := &rec0107{name: "a"}
		tr := newTr0107("hold", 0)
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		done := verifyAsync0107(ctx, "", both0107(tr, v, a)...)
		s := <-tr.seen
		call0107(t, end)
		<-s.ctx.Done()
		close(s.release)
		if err := <-done; err != nil {
			t.Errorf("VerifyKilo = %v; want nil, the bound's end is cannot say", err)
		}
		if !own.isEnded() {
			t.Error("the CancelFunc was not called before the caller's cancel")
		}
		cancel()
		if tr.n.Load() != 1 {
			t.Errorf("%d requests; want one, none after the return", tr.n.Load())
		}
	}))
}

// TestVerifyContext_CallerDoneAtEntry_0107 (VB11): the caller's context
// already done: fn is called once with it as parent, no request is sent, the
// error matches the caller's, the CancelFunc is called.
func TestVerifyContext_CallerDoneAtEntry_0107(t *testing.T) {
	v := &rec0107{name: "v"}
	tr := newTr0107("answer", 0)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	err := signin.VerifyKilo(ctx, kiloGood0080, "", tr.client(), v.verify())
	if !errors.Is(err, context.Canceled) || tr.n.Load() != 0 {
		t.Errorf("VerifyKilo = %v after %d requests; want an error matching context.Canceled and no request", err, tr.n.Load())
	}
	if v.calls.Load() != 1 {
		t.Errorf("fn called %d times; want once", v.calls.Load())
	}
	if len(v.ended) != 1 || !v.ended[0] {
		t.Errorf("fn's parent had ended: %v; want the caller's ended context", v.ended)
	}
	wantCancels0107(t, v, 1)
}

// TestVerifyContext_StalledProfileCancel_0107 (VB12): gobble's case in
// memory: the profile stalls, both options return context.WithCancel, and the
// caller's cancel at the held request is the only end of the read; the
// request carries no deadline.
func TestVerifyContext_StalledProfileCancel_0107(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		v, a := &rec0107{name: "v"}, &rec0107{name: "a"}
		tr := newTr0107("stall", 0)
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		done := verifyAsync0107(ctx, "", both0107(tr, v, a)...)
		s := <-tr.seen
		if s.has {
			t.Errorf("request has a deadline, %v; want none", s.deadline)
		}
		notYet0107(t, done)
		cancel()
		if err := <-done; !errors.Is(err, context.Canceled) {
			t.Errorf("VerifyKilo = %v; want an error matching context.Canceled", err)
		}
	})
}

// TestVerifyContext_NilContext_0107 (VB13): a nil context from fn is an
// error matching ErrInvalidRequest naming the option, before any request; a
// CancelFunc returned with it is called.
func TestVerifyContext_NilContext_0107(t *testing.T) {
	v := &rec0107{name: "v", mk: func(_ int, p context.Context) (context.Context, context.CancelFunc) {
		_, cancel := context.WithCancel(p)
		return nil, cancel
	}}
	tr := newTr0107("answer", 0)
	err := signin.VerifyKilo(context.Background(), kiloGood0080, "", tr.client(), v.verify())
	if !errors.Is(err, llmprovider.ErrInvalidRequest) || !strings.Contains(err.Error(), "signin.WithVerifyContext") {
		t.Errorf("VerifyKilo = %v; want an error matching ErrInvalidRequest that names signin.WithVerifyContext", err)
	}
	if k := signin.ErrorKindOf(err); k != authcontract.FailureInvalidRequest {
		t.Errorf("kind %q; want invalid_request", k)
	}
	if tr.n.Load() != 0 {
		t.Errorf("%d requests; want none", tr.n.Load())
	}
	wantCancels0107(t, v, 1)
}

// TestVerifyContext_NilCancel_0107 (VB14): a nil CancelFunc is skipped.
func TestVerifyContext_NilCancel_0107(t *testing.T) {
	v := &rec0107{name: "v", mk: func(_ int, p context.Context) (context.Context, context.CancelFunc) {
		return p, nil
	}}
	tr := newTr0107("answer", 0)
	if err := signin.VerifyKilo(context.Background(), kiloGood0080, "", tr.client(), v.verify()); err != nil {
		t.Errorf("VerifyKilo = %v; want nil", err)
	}
	if tr.n.Load() != 1 || v.calls.Load() != 1 {
		t.Errorf("%d requests, fn called %d times; want one and once", tr.n.Load(), v.calls.Load())
	}
}

// TestVerifyContext_LastWinsAndScoped_0107 (VB15): the last option given
// wins; inside For(Kilo, ...) it applies, and options outside For apply
// first; inside For of another provider it is skipped and the default
// applies.
func TestVerifyContext_LastWinsAndScoped_0107(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		marker := func(opts ...llmprovider.Option) (string, bool) {
			tr := newTr0107("answer", 0)
			if err := signin.VerifyKilo(context.Background(), kiloGood0080, "", append([]llmprovider.Option{tr.client()}, opts...)...); err != nil {
				t.Errorf("VerifyKilo = %v; want nil", err)
			}
			s := <-tr.seen
			return s.marker, s.has
		}
		a, b, c, d := &rec0107{name: "a"}, &rec0107{name: "b"}, &rec0107{name: "c"}, &rec0107{name: "d"}
		if m, _ := marker(a.verify(), b.verify()); m != "b#1" || a.calls.Load() != 0 {
			t.Errorf("two options: marker %q, first called %d times; want b#1 and the first never", m, a.calls.Load())
		}
		if m, _ := marker(llmprovider.For(llmprovider.ProviderKilo, c.verify())); m != "c#1" {
			t.Errorf("scoped to Kilo: marker %q; want c#1", m)
		}
		if m, has := marker(llmprovider.For(llmprovider.ProviderOpenAI, d.verify())); m != "" || !has || d.calls.Load() != 0 {
			t.Errorf("scoped to another provider: marker %q (deadline %t), called %d times; want the default and no call", m, has, d.calls.Load())
		}
	})
}

// TestVerifyContext_RefusedOptions_0107 (VB16): options CheckKiloOptions
// refuses stay refused, send no request, and fn is not called.
func TestVerifyContext_RefusedOptions_0107(t *testing.T) {
	for name, mistake := range map[string]llmprovider.Option{
		"an option scoped to another provider": catalog.WithClaudeWorkspace("ws-0107"),
		"a base URL that does not parse":       llmprovider.WithBaseURL("http://[::1"),
	} {
		t.Run(name, func(t *testing.T) {
			v := &rec0107{name: "v"}
			tr := newTr0107("answer", 0)
			err := signin.VerifyKilo(context.Background(), kiloGood0080, "", tr.client(), mistake, v.verify())
			if !errors.Is(err, llmprovider.ErrInvalidRequest) || tr.n.Load() != 0 {
				t.Errorf("VerifyKilo = %v after %d requests; want an error matching ErrInvalidRequest and none", err, tr.n.Load())
			}
			if v.calls.Load() != 0 {
				t.Errorf("fn called %d times; want none", v.calls.Load())
			}
		})
	}
}

// TestVerifyContext_Organization_0107 (VB17): a credential with an
// organization sends no request and gives nil; fn is called once and its
// CancelFunc called.
func TestVerifyContext_Organization_0107(t *testing.T) {
	v := &rec0107{name: "v"}
	tr := newTr0107("answer", 0)
	if err := signin.VerifyKilo(context.Background(), kiloGood0080, "org-0107", tr.client(), v.verify()); err != nil {
		t.Errorf("VerifyKilo = %v; want nil", err)
	}
	if tr.n.Load() != 0 || v.calls.Load() != 1 {
		t.Errorf("%d requests, fn called %d times; want none and once", tr.n.Load(), v.calls.Load())
	}
	wantCancels0107(t, v, 1)
}

// TestVerifyContext_Concurrent_0107 (VB18): one pair of functions shared by
// 16 concurrent VerifyKilo calls: no data race, and each request carries its
// own call's marker. Run under -race.
func TestVerifyContext_Concurrent_0107(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		const n = 16
		v, a := &rec0107{name: "v"}, &rec0107{name: "a"}
		tr := newTr0107("answer", 0)
		var wg sync.WaitGroup
		for range n {
			wg.Add(1)
			go func() {
				defer wg.Done()
				if err := signin.VerifyKilo(context.Background(), kiloGood0080, "", both0107(tr, v, a)...); err != nil {
					t.Errorf("VerifyKilo = %v; want nil", err)
				}
			}()
		}
		wg.Wait()
		var markers []string
		for range n {
			markers = append(markers, (<-tr.seen).marker)
		}
		slices.Sort(markers)
		want := make([]string, 0, n)
		for i := 1; i <= n; i++ {
			want = append(want, fmt.Sprintf("a#%d", i))
		}
		slices.Sort(want)
		if !slices.Equal(markers, want) {
			t.Errorf("request markers %v; want each call's own, %v", markers, want)
		}
		wantCancels0107(t, v, n)
		wantCancels0107(t, a, n)
	})
}

// TestVerifyContext_IgnoredElsewhere_0107 (VB19): where the option's reader
// is not the reader it is ignored: Kilo's New and a catalog listing take it
// without error, and auth.KiloProfile called directly with it alone still
// applies its 30 s.
func TestVerifyContext_IgnoredElsewhere_0107(t *testing.T) {
	v := &rec0107{name: "v"}
	if _, err := kilo.New(llmprovider.WithAPIKey("k-0107"), v.verify()); err != nil {
		t.Errorf("kilo.New with the option = %v; want it ignored", err)
	}
	tr := newTr0107("answer", 0)
	if _, err := catalog.List(context.Background(), llmprovider.ProviderKilo, llmprovider.NewStaticToken("k-0107"), tr.client(), v.verify()); err != nil {
		t.Errorf("catalog.List with the option = %v; want it ignored", err)
	}
	if v.calls.Load() != 0 {
		t.Errorf("fn called %d times by New and List; want none", v.calls.Load())
	}
	synctest.Test(t, func(t *testing.T) {
		start := time.Now()
		tr := newTr0107("stall", 0)
		_, err := auth.KiloProfile(context.Background(), kiloGood0080, tr.client(), v.verify())
		s := <-tr.seen
		if err == nil {
			t.Error("KiloProfile = nil; want its 30 s bound to end the stalled request")
		}
		if got := s.deadline.Sub(start); got != 30*time.Second {
			t.Errorf("request deadline start+%v; want start+30s", got)
		}
	})
	if v.calls.Load() != 0 {
		t.Errorf("fn called %d times; want none", v.calls.Load())
	}
}

// TestVerifyContext_BothOptions_0107 (VB34): both options, in either order:
// the auth function's parent is the verify context; ending the verify
// context ends the request, ending the auth context ends the read; each
// leaves VerifyKilo nil with both CancelFuncs called.
func TestVerifyContext_BothOptions_0107(t *testing.T) {
	for _, order := range []string{"verify_first", "auth_first"} {
		t.Run(order, inBubble0107(func(t *testing.T) {
			v, a := &rec0107{name: "v"}, &rec0107{name: "a"}
			tr := newTr0107("answer", 0)
			opts := []llmprovider.Option{tr.client(), v.verify(), a.request()}
			if order == "auth_first" {
				opts = []llmprovider.Option{tr.client(), a.request(), v.verify()}
			}
			if err := signin.VerifyKilo(context.Background(), kiloGood0080, "", opts...); err != nil {
				t.Errorf("VerifyKilo = %v; want nil", err)
			}
			if len(a.parents) != 1 || a.parents[0] != "v#1" {
				t.Errorf("the auth function's parent markers %v; want [v#1], the verify context", a.parents)
			}
			if s := <-tr.seen; s.marker != "a#1" {
				t.Errorf("request marker %q; want a#1", s.marker)
			}
			wantCancels0107(t, v, 1)
			wantCancels0107(t, a, 1)
		}))
	}
	for _, which := range []string{"verify_ends", "auth_ends"} {
		t.Run(which, inBubble0107(func(t *testing.T) {
			var own *eventBound
			var end func()
			mk := func(_ int, p context.Context) (context.Context, context.CancelFunc) {
				own, end = newEventBound(p)
				return own, own.cancel
			}
			v, a := &rec0107{name: "v"}, &rec0107{name: "a"}
			if which == "verify_ends" {
				v.mk = mk
			} else {
				a.mk = mk
			}
			tr := newTr0107("stall", 0)
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			done := verifyAsync0107(ctx, "", both0107(tr, v, a)...)
			<-tr.seen
			call0107(t, end)
			if err := <-done; err != nil {
				t.Errorf("VerifyKilo = %v; want nil, either bound's end is cannot say", err)
			}
			if !own.isEnded() {
				t.Error("the ended bound's CancelFunc was not called")
			}
			wantCancels0107(t, v, 1)
			wantCancels0107(t, a, 1)
		}))
	}
}

// TestVerifyContext_OneOfTwo_0107 (VB35): one option alone leaves the other
// bound: the auth option alone, the 10 s default ends the request; the verify
// option alone with a deadline-free function, the request's own 30 s does.
// VerifyKilo never adds the auth option itself.
func TestVerifyContext_OneOfTwo_0107(t *testing.T) {
	t.Run("auth_only", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			start := time.Now()
			a := &rec0107{name: "a"}
			tr := newTr0107("stall", 0)
			err := signin.VerifyKilo(context.Background(), kiloGood0080, "", tr.client(), a.request())
			s := <-tr.seen
			if err != nil {
				t.Errorf("VerifyKilo = %v; want nil", err)
			}
			if got := s.deadline.Sub(start); !s.has || got != 10*time.Second {
				t.Errorf("request deadline start+%v (set %t); want start+10s", got, s.has)
			}
		})
	})
	t.Run("verify_only", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			start := time.Now()
			v := &rec0107{name: "v"}
			tr := newTr0107("stall", 0)
			err := signin.VerifyKilo(context.Background(), kiloGood0080, "", tr.client(), v.verify())
			s := <-tr.seen
			if err != nil {
				t.Errorf("VerifyKilo = %v; want nil", err)
			}
			if got := s.deadline.Sub(start); !s.has || got != 30*time.Second {
				t.Errorf("request deadline start+%v (set %t); want start+30s", got, s.has)
			}
		})
	})
}

// funcDoc0107 is the doc text of the function or method name in file.
func funcDoc0107(t *testing.T, file, name string) string {
	t.Helper()
	f, err := parser.ParseFile(token.NewFileSet(), file, nil, parser.ParseComments)
	if err != nil {
		t.Fatalf("parse %s: %v", file, err)
	}
	for _, d := range f.Decls {
		if fd, ok := d.(*ast.FuncDecl); ok && fd.Name.Name == name && fd.Doc != nil {
			return fd.Doc.Text()
		}
	}
	t.Fatalf("%s: no documented func %s", file, name)
	return ""
}

// TestVerifyContext_DocRule_0107 (VB22): VerifyKilo's doc names both
// options where it states the 10 s and the request's bound; WithVerifyContext
// states every bullet of the contract (0107-MADR D1) and R51's concurrency
// sentence.
func TestVerifyContext_DocRule_0107(t *testing.T) {
	doc := funcDoc0107(t, "verify.go", "VerifyKilo")
	for _, want := range []string{"WithVerifyContext", "auth.WithRequestContext"} {
		if !strings.Contains(doc, want) {
			t.Errorf("VerifyKilo's doc does not name %s", want)
		}
	}
	// The names alone are not enough: the list of errors names them too.
	for _, want := range []string{
		"passes WithVerifyContext for the check's context and auth.WithRequestContext for the request's own 30 s bound; one alone leaves the other bound in place",
		"auth.WithRequestContext function that returns a nil context",
	} {
		if !strings.Contains(strings.Join(strings.Fields(doc), " "), want) {
			t.Errorf("VerifyKilo's doc lacks %q", want)
		}
	}
	doc = funcDoc0107(t, "verify_context.go", "WithVerifyContext")
	for _, want := range []string{"10*time.Second", "derive from parent", "CancelFunc", "llmprovider.ErrInvalidRequest",
		"once per", "cannot say", "safe for concurrent use", "last WithVerifyContext", "llmprovider.For", "auth.WithRequestContext", "experimental"} {
		if !strings.Contains(strings.Join(strings.Fields(doc), " "), want) {
			t.Errorf("WithVerifyContext's doc lacks %q", want)
		}
	}
}

// inBubble0107 runs a subtest in a synctest bubble, so that a wait nothing can
// end fails the test at once as a deadlock, not at go test -timeout.
func inBubble0107(f func(*testing.T)) func(*testing.T) {
	return func(t *testing.T) { synctest.Test(t, f) }
}

// TestVerifyContext_RequestNilContext_0107 (VB41, and VB31's kind): a nil
// context from auth.WithRequestContext's function is the caller's mistake, so
// VerifyKilo returns it, as KiloProfile does, and does not read it as a
// profile that cannot say: an error matching ErrInvalidRequest that names the
// option, of kind invalid_request, with no request and the CancelFunc called.
func TestVerifyContext_RequestNilContext_0107(t *testing.T) {
	nilContext := func(_ int, p context.Context) (context.Context, context.CancelFunc) {
		_, cancel := context.WithCancel(p)
		return nil, cancel
	}
	for name, call := range map[string]func(...llmprovider.Option) error{
		"verify": func(opts ...llmprovider.Option) error {
			return signin.VerifyKilo(context.Background(), kiloGood0080, "", opts...)
		},
		"verify_with_both_options": func(opts ...llmprovider.Option) error {
			return signin.VerifyKilo(context.Background(), kiloGood0080, "", append(opts, (&rec0107{name: "v"}).verify())...)
		},
		"profile": func(opts ...llmprovider.Option) error {
			_, err := auth.KiloProfile(context.Background(), kiloGood0080, opts...)
			return err
		},
	} {
		t.Run(name, func(t *testing.T) {
			a := &rec0107{name: "a", mk: nilContext}
			tr := newTr0107("answer", 0)
			err := call(tr.client(), a.request())
			if !errors.Is(err, llmprovider.ErrInvalidRequest) || !strings.Contains(err.Error(), "auth.WithRequestContext") {
				t.Errorf("error %v; want one matching ErrInvalidRequest that names auth.WithRequestContext", err)
			}
			if k := signin.ErrorKindOf(err); k != authcontract.FailureInvalidRequest {
				t.Errorf("kind %q; want invalid_request", k)
			}
			if tr.n.Load() != 0 {
				t.Errorf("%d requests; want none", tr.n.Load())
			}
			wantCancels0107(t, a, 1)
		})
	}
}

// TestVerifyContext_ServiceBadRequest_0107 (VB42): a 400 from the profile also
// matches ErrInvalidRequest, but it is the service's answer and not a mistake
// in the options: it stays "cannot say".
func TestVerifyContext_ServiceBadRequest_0107(t *testing.T) {
	tr := newTr0107("answer", http.StatusBadRequest)
	_, err := auth.KiloProfile(context.Background(), kiloGood0080, tr.client())
	if !errors.Is(err, llmprovider.ErrInvalidRequest) {
		t.Fatalf("KiloProfile = %v; want the 400 to match ErrInvalidRequest, the case under test", err)
	}
	if err := signin.VerifyKilo(context.Background(), kiloGood0080, "", tr.client()); err != nil {
		t.Errorf("VerifyKilo = %v; want nil, the profile cannot say", err)
	}
}

// TestVerifyContext_UnbuildableProfileURL_0107 (VB43): a base URL that passes
// the options' check, but from which no profile URL can be built, makes the
// profile unreadable whatever the key: the caller's mistake, not "cannot say".
func TestVerifyContext_UnbuildableProfileURL_0107(t *testing.T) {
	for name, base := range map[string]string{
		"a percent sign":      "http://kilo.example.test/%25zz/api/gateway",
		"a control character": "http://kilo.example.test/%0A/api/gateway",
	} {
		t.Run(name, func(t *testing.T) {
			tr := newTr0107("answer", 0)
			opts := []llmprovider.Option{tr.client(), llmprovider.WithBaseURL(base)}
			err := signin.VerifyKilo(context.Background(), kiloGood0080, "", opts...)
			if !errors.Is(err, llmprovider.ErrInvalidRequest) || signin.ErrorKindOf(err) != authcontract.FailureInvalidRequest {
				t.Errorf("VerifyKilo = %v; want an error matching ErrInvalidRequest", err)
			}
			if _, err := auth.KiloProfile(context.Background(), kiloGood0080, opts...); !errors.Is(err, llmprovider.ErrInvalidRequest) {
				t.Errorf("KiloProfile = %v; want an error matching ErrInvalidRequest", err)
			}
			if tr.n.Load() != 0 {
				t.Errorf("%d requests; want none", tr.n.Load())
			}
		})
	}
}

// TestVerifyContext_ControlCharKey_0107 (VB44): a key holding an ASCII control
// character, one below 0x20 or 0x7f, which llmprovider refuses in a static
// key, is the caller's mistake: an error matching ErrInvalidRequest, of kind
// invalid_request, with no request, with or without an organization, and the
// verify CancelFunc called. The error does not carry the key. A space, or a
// character from 0x80 up, is not one: the check is made.
func TestVerifyContext_ControlCharKey_0107(t *testing.T) {
	for name, c := range map[string]string{
		"newline": "\n", "carriage return": "\r", "tab": "\t", "nul": "\x00", "unit separator": "\x1f", "delete": "\x7f",
	} {
		for _, org := range []string{"", "org-1"} {
			t.Run(name+" organization="+org, func(t *testing.T) {
				v := &rec0107{name: "v"}
				tr := newTr0107("answer", 0)
				err := signin.VerifyKilo(context.Background(), kiloGood0080+c+"tail", org, tr.client(), v.verify())
				if !errors.Is(err, llmprovider.ErrInvalidRequest) || signin.ErrorKindOf(err) != authcontract.FailureInvalidRequest {
					t.Fatalf("VerifyKilo = %v; want an error matching ErrInvalidRequest", err)
				}
				if strings.Contains(err.Error(), kiloGood0080) {
					t.Error("the error holds the key")
				}
				if tr.n.Load() != 0 {
					t.Errorf("%d requests; want none", tr.n.Load())
				}
				wantCancels0107(t, v, 1)
			})
		}
	}
	for name, c := range map[string]string{"space": " ", "next line": "\u0085", "a letter beyond ASCII": "\u00e9"} {
		t.Run("allowed "+name, func(t *testing.T) {
			tr := newTr0107("answer", 0)
			if err := signin.VerifyKilo(context.Background(), kiloGood0080+c+"tail", "", tr.client()); err != nil {
				t.Errorf("VerifyKilo = %v; want nil", err)
			}
			if tr.n.Load() != 1 {
				t.Errorf("%d requests; want 1", tr.n.Load())
			}
		})
	}
}

// TestVerifyContext_OtherScheme_0107 (VB45): a base URL whose scheme is not
// HTTP is allowed, since a custom transport may serve it. The default client
// cannot, so the profile cannot say and VerifyKilo returns nil, unverified;
// a transport that serves it gets the request, and its answer counts.
func TestVerifyContext_OtherScheme_0107(t *testing.T) {
	base := llmprovider.WithBaseURL("ftp://kilo.example.test/api/gateway")
	t.Run("default client", func(t *testing.T) {
		if err := signin.VerifyKilo(context.Background(), kiloGood0080, "", base); err != nil {
			t.Errorf("VerifyKilo = %v; want nil, the profile cannot say", err)
		}
	})
	t.Run("custom transport", func(t *testing.T) {
		tr := newTr0107("answer", http.StatusUnauthorized)
		err := signin.VerifyKilo(context.Background(), kiloGood0080, "", base, tr.client())
		if !errors.Is(err, llmprovider.ErrAuthFailure) {
			t.Errorf("VerifyKilo = %v; want the transport's 401, ErrAuthFailure", err)
		}
		if tr.n.Load() != 1 {
			t.Errorf("%d requests; want 1", tr.n.Load())
		}
	})
}

// TestVerifyContext_EmbeddedProfileURL_0107 (VB46): a key that embeds its own
// URL, from which no profile URL can be built, is the caller's mistake as such
// a base URL is (VB43): an error matching ErrInvalidRequest, of kind
// invalid_request, with no request and without the key's secret, whatever base
// URL the options give. A key that embeds no URL by Kilo's rule (an http or
// https scheme in lower case, a host, then a colon) goes whole to the
// configured origin, and one whose URL names an organization is not read
// (VB17).
func TestVerifyContext_EmbeddedProfileURL_0107(t *testing.T) {
	const secret = "fake-secret-0107"
	base := llmprovider.WithBaseURL("https://base.example.test/api/gateway")
	for name, embedded := range map[string]string{
		"https, a percent sign":      "https://kilo.example.test/%25zz",
		"http, a percent sign":       "http://kilo.example.test/%25zz",
		"a port, a percent sign":     "https://kilo.example.test:8443/%25zz",
		"a control character":        "https://kilo.example.test/%0A",
		"a percent sign in the host": "https://%25zz",
	} {
		t.Run(name, func(t *testing.T) {
			for _, opts := range [][]llmprovider.Option{nil, {base}} {
				tr := newTr0107("answer", 0)
				opts = append(opts, tr.client())
				err := signin.VerifyKilo(context.Background(), embedded+":"+secret, "", opts...)
				_, profileErr := auth.KiloProfile(context.Background(), embedded+":"+secret, opts...)
				for call, err := range map[string]error{"VerifyKilo": err, "KiloProfile": profileErr} {
					if !errors.Is(err, llmprovider.ErrInvalidRequest) || signin.ErrorKindOf(err) != authcontract.FailureInvalidRequest {
						t.Errorf("%s = %v; want an error matching ErrInvalidRequest", call, err)
					} else if strings.Contains(err.Error(), secret) {
						t.Errorf("%s: the error holds the key's secret", call)
					}
				}
				if tr.n.Load() != 0 {
					t.Errorf("%d requests; want none", tr.n.Load())
				}
			}
		})
	}
	for name, key := range map[string]string{
		"an empty host":         "https:///%25zz:" + secret,
		"a port and no host":    "https://:443/%25zz:" + secret,
		"a scheme not HTTP":     "ftp://kilo.example.test/%25zz:" + secret,
		"a scheme in capitals":  "HTTPS://kilo.example.test/%25zz:" + secret,
		"no colon after a path": "https://kilo.example.test/%25zz",
	} {
		t.Run("not embedded, "+name, func(t *testing.T) {
			tr := newTr0107("answer", 0)
			if err := signin.VerifyKilo(context.Background(), key, "", base, tr.client()); err != nil {
				t.Errorf("VerifyKilo = %v; want nil", err)
			}
			if tr.n.Load() != 1 {
				t.Fatalf("%d requests; want 1", tr.n.Load())
			}
			if got := (<-tr.seen).host; got != "base.example.test" {
				t.Errorf("the profile was read at %q; want the configured base.example.test", got)
			}
		})
	}
	t.Run("an organization", func(t *testing.T) {
		tr := newTr0107("answer", 0)
		key := "https://kilo.example.test/%25zz/api/organizations/org-0107:" + secret
		if err := signin.VerifyKilo(context.Background(), key, "", tr.client()); err != nil {
			t.Errorf("VerifyKilo = %v; want nil", err)
		}
		if tr.n.Load() != 0 {
			t.Errorf("%d requests; want none", tr.n.Load())
		}
	})
}
