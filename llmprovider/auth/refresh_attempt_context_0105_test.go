package auth

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/maccavelli/go-llmprovider-sdk/llmprovider"
)

// The session seam's tests (0105-MADR D4, rows LB30 to LB40). Every one waits
// on events only: a channel the code under test closes or sends on, never a
// fixed duration (LB20). The in-memory ones run in synctest bubbles, so the
// refresh's back-offs pass on the bubble's clock.

const tokenURL0105 = "https://issuer.invalid/token"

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

// markerKey0105 carries a test function's marker in the contexts it makes.
type markerKey0105 struct{}

// marked0105 is the marker ctx carries, or "".
func marked0105(ctx context.Context) string {
	m, _ := ctx.Value(markerKey0105{}).(string)
	return m
}

// attemptRecorder0105 is a seam function that counts its calls and marks
// each context it makes "<marker>#<call>". Its contexts have no deadline.
type attemptRecorder0105 struct {
	marker string
	calls  atomic.Int32
}

func (r *attemptRecorder0105) fn(parent context.Context) (context.Context, context.CancelFunc) {
	n := r.calls.Add(1)
	return context.WithCancel(context.WithValue(parent, markerKey0105{}, fmt.Sprintf("%s#%d", r.marker, n)))
}

// heldRequest0105 is a refresh request the held issuer holds until the test
// answers it.
type heldRequest0105 struct {
	req    *http.Request
	answer chan func() (*http.Response, error)
}

// issuer0105 is an in-memory token endpoint: no socket is opened. With held
// set, it reports each request on held and answers when the test sends on its
// answer channel; otherwise reply answers at once. A request whose context has
// ended, before or while it is held, gets the context's error, as a real
// transport gives it: net/http does not check a done context before a custom
// RoundTripper runs.
type issuer0105 struct {
	held   chan *heldRequest0105
	reply  func(n int, r *http.Request) (*http.Response, error)
	mu     sync.Mutex
	reqs   []*http.Request
	bodies []string
}

func (is *issuer0105) RoundTrip(r *http.Request) (*http.Response, error) {
	var body []byte
	if r.Body != nil {
		body, _ = io.ReadAll(r.Body)
		_ = r.Body.Close()
	}
	is.mu.Lock()
	is.reqs = append(is.reqs, r)
	is.bodies = append(is.bodies, string(body))
	n := len(is.reqs)
	is.mu.Unlock()
	ctx := r.Context()
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if is.held == nil {
		return is.reply(n, r)
	}
	h := &heldRequest0105{req: r, answer: make(chan func() (*http.Response, error), 1)}
	select {
	case is.held <- h:
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	select {
	case answer := <-h.answer:
		return answer()
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func (is *issuer0105) requests() ([]*http.Request, []string) {
	is.mu.Lock()
	defer is.mu.Unlock()
	return append([]*http.Request(nil), is.reqs...), append([]string(nil), is.bodies...)
}

func refreshed0105(r *http.Request, access, refresh string) (*http.Response, error) {
	body := fmt.Sprintf(`{"access_token":%q,"refresh_token":%q,"expires_in":3600}`, access, refresh)
	return &http.Response{StatusCode: http.StatusOK, Status: "200 OK", Header: http.Header{"Content-Type": {"application/json"}},
		Body: io.NopCloser(strings.NewReader(body)), Request: r}, nil
}

func status0105(r *http.Request, code int, body string) (*http.Response, error) {
	return &http.Response{StatusCode: code, Status: fmt.Sprintf("%d %s", code, http.StatusText(code)),
		Header: http.Header{"Content-Type": {"application/json"}}, Body: io.NopCloser(strings.NewReader(body)), Request: r}, nil
}

// answerOK0105 answers every request with a rotation numbered by the request.
func answerOK0105(n int, r *http.Request) (*http.Response, error) {
	return refreshed0105(r, fmt.Sprintf("a-new-%d", n), fmt.Sprintf("rt-new-%d", n))
}

// expired0105 is an expired ChatGPT session refreshing through rt.
func expired0105(rt http.RoundTripper) *OAuthSession {
	return &OAuthSession{Provider: llmprovider.ProviderOpenAI, Access: "a-old", Refresh: "rt-old", Expiry: time.Now().Add(-time.Minute),
		ClientID: "client-test", TokenURL: tokenURL0105, HTTPClient: &http.Client{Transport: rt}}
}

type result0105 struct {
	tok llmprovider.Token
	err error
}

// tokenAsync0105 runs s.Token(ctx) on a goroutine and delivers its result.
func tokenAsync0105(ctx context.Context, s *OAuthSession) <-chan result0105 {
	out := make(chan result0105, 1)
	go func() {
		tok, err := s.Token(ctx)
		out <- result0105{tok, err}
	}()
	return out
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

// TestRefreshAttemptContext_DefaultIsFifteenSeconds_0105 (LB30): with no seam,
// the refresh request's deadline is the bubble's start plus exactly 15 s.
func TestRefreshAttemptContext_DefaultIsFifteenSeconds_0105(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		start := time.Now()
		is := &issuer0105{reply: answerOK0105}
		s := expired0105(is)
		if tok, err := s.Token(context.Background()); err != nil || tok.Value != "a-new-1" {
			t.Fatalf("Token = %q, %v; want a-new-1", tok.Value, err)
		}
		reqs, _ := is.requests()
		if len(reqs) != 1 {
			t.Fatalf("requests = %d, want 1", len(reqs))
		}
		d, ok := reqs[0].Context().Deadline()
		if !ok || d.Sub(start) != 15*time.Second {
			t.Fatalf("deadline = start + %v (set %t); want exactly 15s", d.Sub(start), ok)
		}
	})
}

// TestRefreshAttemptContext_NilChangesNothing_0105 (LB31): a nil function
// changes nothing: a session given a function keeps it, and one never given
// one keeps the 15 s default.
func TestRefreshAttemptContext_NilChangesNothing_0105(t *testing.T) {
	t.Run("kept", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			is := &issuer0105{reply: answerOK0105}
			s := expired0105(is)
			rec := &attemptRecorder0105{marker: "m"}
			s.UseRefreshAttemptContext(rec.fn)
			s.UseRefreshAttemptContext(nil)
			if _, err := s.Token(context.Background()); err != nil {
				t.Fatal(err)
			}
			reqs, _ := is.requests()
			if len(reqs) != 1 || marked0105(reqs[0].Context()) != "m#1" {
				t.Fatalf("requests = %d, first marked %q; want one, marked m#1", len(reqs), marked0105(reqs[0].Context()))
			}
		})
	})
	t.Run("never_given", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			start := time.Now()
			is := &issuer0105{reply: answerOK0105}
			s := expired0105(is)
			s.UseRefreshAttemptContext(nil)
			if _, err := s.Token(context.Background()); err != nil {
				t.Fatal(err)
			}
			reqs, _ := is.requests()
			d, ok := reqs[0].Context().Deadline()
			if !ok || d.Sub(start) != 15*time.Second {
				t.Fatalf("deadline = start + %v (set %t); want exactly 15s", d.Sub(start), ok)
			}
		})
	})
}

// TestRefreshAttemptContext_AlreadyDone_0105 (LB32): an attempt context that is
// already done fails each attempt as an expired one does: retried, three calls,
// an error matching ErrProviderUnavailable and the context's sentinel, nothing
// adopted; a held token with a minute left is returned instead, and the
// failure logged.
func TestRefreshAttemptContext_AlreadyDone_0105(t *testing.T) {
	for _, tc := range []struct {
		name      string
		make      func(context.Context) (context.Context, context.CancelFunc)
		want, not error
	}{
		{"deadline", func(p context.Context) (context.Context, context.CancelFunc) { return context.WithTimeout(p, 0) },
			context.DeadlineExceeded, context.Canceled},
		{"canceled", func(p context.Context) (context.Context, context.CancelFunc) {
			ctx, cancel := context.WithCancel(p)
			cancel()
			return ctx, cancel
		}, context.Canceled, context.DeadlineExceeded},
	} {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				is := &issuer0105{reply: answerOK0105}
				s := expired0105(is)
				var calls atomic.Int32
				s.UseRefreshAttemptContext(func(p context.Context) (context.Context, context.CancelFunc) {
					calls.Add(1)
					return tc.make(p)
				})
				tok, err := s.Token(context.Background())
				if !errors.Is(err, llmprovider.ErrProviderUnavailable) || !errors.Is(err, tc.want) || errors.Is(err, tc.not) {
					t.Fatalf("Token = %q, %v; want ErrProviderUnavailable and %v, not %v", tok.Value, err, tc.want, tc.not)
				}
				if n := calls.Load(); n != 3 {
					t.Errorf("fn called %d times, want 3: one per attempt", n)
				}
				if s.Refresh != "rt-old" || s.Access != "a-old" {
					t.Errorf("session holds %q/%q; want nothing adopted", s.Access, s.Refresh)
				}
			})
		})
	}
	t.Run("held_token", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			is := &issuer0105{reply: answerOK0105}
			s := expired0105(is)
			s.Expiry = time.Now().Add(time.Minute)
			var logged bytes.Buffer
			s.Logger = slog.New(slog.NewTextHandler(&logged, nil))
			var calls atomic.Int32
			s.UseRefreshAttemptContext(func(p context.Context) (context.Context, context.CancelFunc) {
				calls.Add(1)
				return context.WithTimeout(p, 0)
			})
			if tok, err := s.Token(context.Background()); err != nil || tok.Value != "a-old" {
				t.Fatalf("Token = %q, %v; want the held a-old", tok.Value, err)
			}
			if n := calls.Load(); n != 3 {
				t.Errorf("fn called %d times, want 3", n)
			}
			if !strings.Contains(logged.String(), "level=WARN") {
				t.Errorf("log = %q, want the failed early refresh at Warn", logged.String())
			}
		})
	})
}

// TestRefreshAttemptContext_NoDeadline_0105 (LB33): a function returning
// context.WithCancel(parent) leaves the attempt with no deadline; released,
// the refresh returns the rotated pair.
func TestRefreshAttemptContext_NoDeadline_0105(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		is := &issuer0105{held: make(chan *heldRequest0105)}
		s := expired0105(is)
		rec := &attemptRecorder0105{marker: "m"}
		s.UseRefreshAttemptContext(rec.fn)
		got := tokenAsync0105(context.Background(), s)
		h := <-is.held
		if d, ok := h.req.Context().Deadline(); ok {
			t.Errorf("the held refresh request has a deadline, %v; want none", d)
		}
		if m := marked0105(h.req.Context()); m != "m#1" {
			t.Errorf("the held refresh request is marked %q, want m#1", m)
		}
		h.answer <- func() (*http.Response, error) { return refreshed0105(h.req, "a-new", "rt-new") }
		r := <-got
		if r.err != nil || r.tok.Value != "a-new" {
			t.Fatalf("Token = %q, %v; want a-new", r.tok.Value, r.err)
		}
		if err := s.Wait(context.Background()); err != nil {
			t.Fatal(err)
		}
		if s.Refresh != "rt-new" {
			t.Errorf("refresh token = %q, want the rotated rt-new", s.Refresh)
		}
	})
}

// TestRefreshAttemptContext_EventEnded_0105 (LB34): an attempt context ended at
// an event takes one path either way: a transport error, retried, and the
// refresh's error matches the ending context's sentinel and not the other.
func TestRefreshAttemptContext_EventEnded_0105(t *testing.T) {
	type bound struct {
		ctx    context.Context
		cancel context.CancelFunc
		end    func()
	}
	for _, tc := range []struct {
		name      string
		make      func(context.Context) bound
		want, not error
	}{
		{"deadline", func(p context.Context) bound {
			b, end := newEventBound(p)
			return bound{b, b.cancel, end}
		}, context.DeadlineExceeded, context.Canceled},
		{"canceled", func(p context.Context) bound {
			ctx, cancel := context.WithCancel(p)
			return bound{ctx, cancel, cancel}
		}, context.Canceled, context.DeadlineExceeded},
	} {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				is := &issuer0105{held: make(chan *heldRequest0105)}
				s := expired0105(is)
				var calls atomic.Int32
				first := make(chan func(), 1)
				s.UseRefreshAttemptContext(func(p context.Context) (context.Context, context.CancelFunc) {
					b := tc.make(p)
					if calls.Add(1) == 1 {
						first <- b.end
					} else {
						b.end() // later attempts start already ended, the same way
					}
					return b.ctx, b.cancel
				})
				got := tokenAsync0105(context.Background(), s)
				<-is.held
				var r result0105
				select {
				case end := <-first:
					end()
					r = <-got
				case r = <-got:
					t.Fatalf("Token = %q, %v before the attempt was ended; want fn to make the attempt's context", r.tok.Value, r.err)
				}
				if !errors.Is(r.err, llmprovider.ErrProviderUnavailable) || !errors.Is(r.err, tc.want) || errors.Is(r.err, tc.not) {
					t.Fatalf("Token = %q, %v; want ErrProviderUnavailable and %v, not %v", r.tok.Value, r.err, tc.want, tc.not)
				}
				if n := calls.Load(); n != 3 {
					t.Errorf("fn called %d times, want 3", n)
				}
			})
		})
	}
}

// TestRefreshAttemptContext_WaitToken_0105 (LB35): the seam bounds the
// attempt, never a caller's wait. A caller that leaves gets its own error
// while the attempt goes on and is adopted; an attempt ended under the seam
// gives every waiting caller the refresh's error.
func TestRefreshAttemptContext_WaitToken_0105(t *testing.T) {
	t.Run("caller_ends", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			is := &issuer0105{held: make(chan *heldRequest0105)}
			s := expired0105(is)
			var cancelled atomic.Bool
			s.UseRefreshAttemptContext(func(p context.Context) (context.Context, context.CancelFunc) {
				ctx, cancel := context.WithCancel(context.WithValue(p, markerKey0105{}, "m"))
				return ctx, func() { cancelled.Store(true); cancel() }
			})
			caller, leave := context.WithCancel(context.Background())
			got := tokenAsync0105(caller, s)
			h := <-is.held
			leave()
			if r := <-got; !errors.Is(r.err, context.Canceled) {
				t.Fatalf("Token = %q, %v; want the caller's context.Canceled", r.tok.Value, r.err)
			}
			synctest.Wait()
			select {
			case <-h.req.Context().Done():
				t.Fatal("the attempt's context ended with the caller's")
			default:
			}
			if cancelled.Load() {
				t.Fatal("the attempt's CancelFunc was called while the attempt is held")
			}
			h.answer <- func() (*http.Response, error) { return refreshed0105(h.req, "a-new", "rt-new") }
			if err := s.Wait(context.Background()); err != nil {
				t.Fatalf("Wait = %v, want nil", err)
			}
			if !cancelled.Load() {
				t.Error("the attempt's CancelFunc was not called once the attempt returned")
			}
			if s.Access != "a-new" || s.Refresh != "rt-new" {
				t.Errorf("session holds %q/%q; want the rotated pair adopted", s.Access, s.Refresh)
			}
		})
	})
	t.Run("attempt_ends", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			is := &issuer0105{held: make(chan *heldRequest0105)}
			s := expired0105(is)
			var calls atomic.Int32
			first := make(chan context.CancelFunc, 1)
			s.UseRefreshAttemptContext(func(p context.Context) (context.Context, context.CancelFunc) {
				ctx, cancel := context.WithCancel(p)
				if calls.Add(1) == 1 {
					first <- cancel
				} else {
					cancel()
				}
				return ctx, cancel
			})
			got := tokenAsync0105(context.Background(), s)
			<-is.held
			var r result0105
			select {
			case end := <-first:
				end()
				r = <-got
			case r = <-got:
				t.Fatalf("Token = %q, %v before the attempt was ended; want fn to make the attempt's context", r.tok.Value, r.err)
			}
			if !errors.Is(r.err, llmprovider.ErrProviderUnavailable) || !errors.Is(r.err, context.Canceled) {
				t.Fatalf("Token = %q, %v; want the refresh's error: ErrProviderUnavailable and context.Canceled", r.tok.Value, r.err)
			}
			if err := s.Wait(context.Background()); err != nil {
				t.Fatalf("Wait = %v, want nil", err)
			}
		})
	})
}

// TestRefreshAttemptContext_Concurrent_0105 (LB36): callers that join a
// refresh do not call fn; a function set during a refresh changes neither its
// held attempt nor its retries, only the next refresh.
func TestRefreshAttemptContext_Concurrent_0105(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		is := &issuer0105{held: make(chan *heldRequest0105)}
		s := expired0105(is)
		first := &attemptRecorder0105{marker: "first"}
		second := &attemptRecorder0105{marker: "second"}
		third := &attemptRecorder0105{marker: "third"}
		s.UseRefreshAttemptContext(first.fn)

		const callers = 16
		results := make([]<-chan result0105, callers)
		for i := range callers {
			results[i] = tokenAsync0105(context.Background(), s)
		}
		h := <-is.held
		synctest.Wait() // every caller has started the refresh or joined it
		s.UseRefreshAttemptContext(second.fn)
		if m := marked0105(h.req.Context()); m != "first#1" {
			t.Errorf("the held attempt is marked %q, want first#1", m)
		}
		h.answer <- func() (*http.Response, error) { return refreshed0105(h.req, "a-new", "rt-new") }
		for i, got := range results {
			if r := <-got; r.err != nil || r.tok.Value != "a-new" {
				t.Errorf("caller %d: Token = %q, %v; want a-new", i, r.tok.Value, r.err)
			}
		}
		if n := first.calls.Load(); n != 1 {
			t.Errorf("first fn called %d times for %d callers, want 1", n, callers)
		}

		s.Invalidate()
		got := tokenAsync0105(context.Background(), s)
		h = <-is.held
		s.UseRefreshAttemptContext(third.fn)
		if m := marked0105(h.req.Context()); m != "second#1" {
			t.Errorf("the next refresh is marked %q, want second#1", m)
		}
		h.answer <- func() (*http.Response, error) { return status0105(h.req, http.StatusServiceUnavailable, "") }
		h = <-is.held
		if m := marked0105(h.req.Context()); m != "second#2" {
			t.Errorf("the retried attempt is marked %q, want second#2: a refresh keeps the function it started with", m)
		}
		h.answer <- func() (*http.Response, error) { return refreshed0105(h.req, "a-newer", "rt-newer") }
		if r := <-got; r.err != nil || r.tok.Value != "a-newer" {
			t.Fatalf("Token = %q, %v; want a-newer", r.tok.Value, r.err)
		}

		s.Invalidate()
		got = tokenAsync0105(context.Background(), s)
		h = <-is.held
		if m := marked0105(h.req.Context()); m != "third#1" {
			t.Errorf("the refresh after that is marked %q, want third#1", m)
		}
		h.answer <- func() (*http.Response, error) { return refreshed0105(h.req, "a-newest", "rt-newest") }
		if r := <-got; r.err != nil {
			t.Fatal(r.err)
		}
	})
}

// storeCall0105 is one call a fake store saw, with its context.
type storeCall0105 struct {
	op  string
	ctx context.Context
}

// lockStore0105 is a RefreshLocker store that holds nothing and records the
// context of each call.
type lockStore0105 struct {
	mu    sync.Mutex
	calls []storeCall0105
}

func (st *lockStore0105) record(op string, ctx context.Context) {
	st.mu.Lock()
	defer st.mu.Unlock()
	st.calls = append(st.calls, storeCall0105{op, ctx})
}

func (st *lockStore0105) Load(ctx context.Context, _ llmprovider.ProviderID) (*OAuthSession, error) {
	st.record("Load", ctx)
	return nil, nil
}

func (st *lockStore0105) Save(ctx context.Context, _ llmprovider.ProviderID, _ *OAuthSession) error {
	st.record("Save", ctx)
	return nil
}

func (st *lockStore0105) Delete(ctx context.Context, _ llmprovider.ProviderID) error {
	st.record("Delete", ctx)
	return nil
}

func (st *lockStore0105) LockRefresh(ctx context.Context, _ llmprovider.ProviderID) (func(), error) {
	st.record("LockRefresh", ctx)
	return func() {}, nil
}

// TestRefreshAttemptContext_PerAttempt_0105 (LB37): fn is called once per
// attempt, each request carrying its own call's marker; the refresh lock, the
// store reads and the save run outside every attempt's context.
func TestRefreshAttemptContext_PerAttempt_0105(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		is := &issuer0105{reply: func(n int, r *http.Request) (*http.Response, error) {
			if n < 3 {
				return status0105(r, http.StatusServiceUnavailable, "")
			}
			return answerOK0105(n, r)
		}}
		s := expired0105(is)
		store := &lockStore0105{}
		s.Store = store
		rec := &attemptRecorder0105{marker: "attempt"}
		s.UseRefreshAttemptContext(rec.fn)
		if tok, err := s.Token(context.Background()); err != nil || tok.Value != "a-new-3" {
			t.Fatalf("Token = %q, %v; want a-new-3", tok.Value, err)
		}
		if n := rec.calls.Load(); n != 3 {
			t.Errorf("fn called %d times, want 3", n)
		}
		reqs, _ := is.requests()
		for i, r := range reqs {
			if want, got := fmt.Sprintf("attempt#%d", i+1), marked0105(r.Context()); got != want {
				t.Errorf("request %d is marked %q, want %q", i+1, got, want)
			}
		}
		store.mu.Lock()
		defer store.mu.Unlock()
		locked := false
		for _, c := range store.calls {
			locked = locked || c.op == "LockRefresh"
			if m := marked0105(c.ctx); m != "" {
				t.Errorf("%s ran under attempt %q; want outside every attempt", c.op, m)
			}
		}
		if !locked {
			t.Error("the refresh lock was not taken")
		}
	})
}

// TestRefreshAttemptContext_NilContext_0105 (LB38): a nil context fails the
// attempt before any request, with ErrInvalidRequest naming the method; it is
// not retried, and the CancelFunc returned with it is called.
func TestRefreshAttemptContext_NilContext_0105(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		is := &issuer0105{reply: answerOK0105}
		s := expired0105(is)
		var calls, cancels atomic.Int32
		s.UseRefreshAttemptContext(func(context.Context) (context.Context, context.CancelFunc) {
			calls.Add(1)
			return nil, func() { cancels.Add(1) }
		})
		_, err := s.Token(context.Background())
		if !errors.Is(err, llmprovider.ErrInvalidRequest) || !strings.Contains(err.Error(), "UseRefreshAttemptContext") {
			t.Fatalf("Token = %v; want ErrInvalidRequest naming UseRefreshAttemptContext", err)
		}
		if reqs, _ := is.requests(); len(reqs) != 0 {
			t.Errorf("requests = %d, want none", len(reqs))
		}
		if n := calls.Load(); n != 1 {
			t.Errorf("fn called %d times, want 1: not retried", n)
		}
		if n := cancels.Load(); n != 1 {
			t.Errorf("the CancelFunc was called %d times, want 1", n)
		}
	})
}

// TestRefreshAttemptContext_NilCancel_0105 (LB38): a nil CancelFunc is skipped
// and the refresh completes.
func TestRefreshAttemptContext_NilCancel_0105(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		is := &issuer0105{reply: answerOK0105}
		s := expired0105(is)
		s.UseRefreshAttemptContext(func(p context.Context) (context.Context, context.CancelFunc) {
			return context.WithValue(p, markerKey0105{}, "m"), nil
		})
		if tok, err := s.Token(context.Background()); err != nil || tok.Value != "a-new-1" {
			t.Fatalf("Token = %q, %v; want a-new-1", tok.Value, err)
		}
		if reqs, _ := is.requests(); len(reqs) != 1 || marked0105(reqs[0].Context()) != "m" {
			t.Errorf("requests = %d; want one, marked m", len(reqs))
		}
	})
}

// seqStore0105 returns loads[i] at the i-th Load, then the last for every
// later one, each time a fresh copy; it keeps what is saved.
type seqStore0105 struct {
	mu    sync.Mutex
	loads []*OAuthSession
	n     int
}

func (st *seqStore0105) Load(context.Context, llmprovider.ProviderID) (*OAuthSession, error) {
	st.mu.Lock()
	defer st.mu.Unlock()
	next := st.loads[min(st.n, len(st.loads)-1)]
	st.n++
	if next == nil {
		return nil, nil
	}
	return &OAuthSession{Provider: next.Provider, Access: next.Access, Refresh: next.Refresh, Expiry: next.Expiry,
		ClientID: next.ClientID, TokenURL: next.TokenURL}, nil
}

func (st *seqStore0105) Save(context.Context, llmprovider.ProviderID, *OAuthSession) error {
	return nil
}

func (st *seqStore0105) Delete(context.Context, llmprovider.ProviderID) error { return nil }

// sibling0105 is a sibling process's expired rotation of expired0105's
// sign-in.
func sibling0105() *OAuthSession {
	return &OAuthSession{Provider: llmprovider.ProviderOpenAI, Access: "a-sibling", Refresh: "rt-sibling",
		Expiry: time.Now().Add(-time.Minute), ClientID: "client-test", TokenURL: tokenURL0105}
}

// TestRefreshAttemptContext_StoreReload_0105 (LB39): a refresh rebuilt from a
// sibling's stored rotation, before the first request or after an auth
// failure, keeps the session's function.
func TestRefreshAttemptContext_StoreReload_0105(t *testing.T) {
	t.Run("sibling_rotation", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			is := &issuer0105{reply: answerOK0105}
			s := expired0105(is)
			s.Store = &seqStore0105{loads: []*OAuthSession{sibling0105()}}
			rec := &attemptRecorder0105{marker: "m"}
			s.UseRefreshAttemptContext(rec.fn)
			if _, err := s.Token(context.Background()); err != nil {
				t.Fatal(err)
			}
			reqs, bodies := is.requests()
			if len(reqs) != 1 || !strings.Contains(bodies[0], "rt-sibling") {
				t.Fatalf("requests = %d (%q); want one, refreshing the sibling's rt-sibling", len(reqs), bodies)
			}
			if m := marked0105(reqs[0].Context()); m != "m#1" {
				t.Errorf("the rebuilt refresh is marked %q, want m#1", m)
			}
		})
	})
	t.Run("after_auth_failure", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			is := &issuer0105{reply: func(n int, r *http.Request) (*http.Response, error) {
				if n == 1 {
					return status0105(r, http.StatusUnauthorized, `{"error":"invalid_grant"}`)
				}
				return answerOK0105(n, r)
			}}
			s := expired0105(is)
			s.Store = &seqStore0105{loads: []*OAuthSession{nil, sibling0105()}}
			rec := &attemptRecorder0105{marker: "m"}
			s.UseRefreshAttemptContext(rec.fn)
			if _, err := s.Token(context.Background()); err != nil {
				t.Fatal(err)
			}
			reqs, bodies := is.requests()
			if len(reqs) != 2 || !strings.Contains(bodies[1], "rt-sibling") {
				t.Fatalf("requests = %d (%q); want two, the second refreshing the sibling's rt-sibling", len(reqs), bodies)
			}
			if m := marked0105(reqs[1].Context()); m != "m#2" {
				t.Errorf("the rebuilt refresh is marked %q, want m#2", m)
			}
		})
	})
}

// The seam keeps OAuthSession comparable at compile time (LB40).
var _ = func(a, b *OAuthSession) bool { return *a == *b }

// TestRefreshAttemptContext_MemoryOnly_0105 (LB40): no store keeps the
// function, the formatters do not show it, and a refresh leaves it in place.
func TestRefreshAttemptContext_MemoryOnly_0105(t *testing.T) {
	t.Run("file_store", func(t *testing.T) {
		// Outside a bubble: it asserts no deadline value, only that the loaded
		// session's refresh carries no marker.
		store, err := NewFileTokenStore(t.TempDir())
		if err != nil {
			t.Fatal(err)
		}
		is := &issuer0105{reply: answerOK0105}
		s := expired0105(is)
		s.Store = store
		rec := &attemptRecorder0105{marker: "m"}
		s.UseRefreshAttemptContext(rec.fn)
		if _, err := s.Token(context.Background()); err != nil {
			t.Fatal(err)
		}
		loaded, err := store.Load(context.Background(), llmprovider.ProviderOpenAI)
		if err != nil || loaded == nil {
			t.Fatalf("Load = %v, %v; want the saved session", loaded, err)
		}
		loaded.HTTPClient = &http.Client{Transport: is}
		loaded.Invalidate()
		if _, err := loaded.Token(context.Background()); err != nil {
			t.Fatal(err)
		}
		reqs, _ := is.requests()
		if len(reqs) != 2 || marked0105(reqs[0].Context()) != "m#1" {
			t.Fatalf("requests = %d; want two, the first marked m#1", len(reqs))
		}
		if m := marked0105(reqs[1].Context()); m != "" {
			t.Errorf("the loaded session's refresh is marked %q; want no marker: no store keeps the function", m)
		}
	})
	t.Run("formatters", func(t *testing.T) {
		build := func() *OAuthSession {
			return &OAuthSession{Provider: llmprovider.ProviderOpenAI, Access: "a", Refresh: "r",
				Expiry: time.Date(2026, 12, 27, 0, 0, 0, 0, time.UTC), ClientID: "client-test", TokenURL: tokenURL0105}
		}
		plain, seamed := build(), build()
		rec := &attemptRecorder0105{marker: "m"}
		seamed.UseRefreshAttemptContext(rec.fn)
		plainJSON, err1 := plain.MarshalJSON()
		seamedJSON, err2 := seamed.MarshalJSON()
		for _, c := range []struct{ name, a, b string }{
			{"String", plain.String(), seamed.String()},
			{"GoString", plain.GoString(), seamed.GoString()},
			{"MarshalJSON", fmt.Sprint(string(plainJSON), err1), fmt.Sprint(string(seamedJSON), err2)},
			{"LogValue", plain.LogValue().String(), seamed.LogValue().String()},
		} {
			if c.a != c.b {
				t.Errorf("%s differs with the function set:\n without: %s\n with:    %s", c.name, c.a, c.b)
			}
		}
	})
	t.Run("adopt_keeps_it", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			is := &issuer0105{reply: answerOK0105}
			s := expired0105(is)
			rec := &attemptRecorder0105{marker: "m"}
			s.UseRefreshAttemptContext(rec.fn)
			for range 2 {
				if _, err := s.Token(context.Background()); err != nil {
					t.Fatal(err)
				}
				s.Invalidate()
			}
			reqs, _ := is.requests()
			if len(reqs) != 2 {
				t.Fatalf("requests = %d, want 2", len(reqs))
			}
			for i, r := range reqs {
				if want, got := fmt.Sprintf("m#%d", i+1), marked0105(r.Context()); got != want {
					t.Errorf("refresh %d is marked %q, want %q", i+1, got, want)
				}
			}
		})
	})
}

// TestRefreshAttemptContext_Comparable_0105 (LB40): == on two sessions never
// panics, with the function set on both or on one only.
func TestRefreshAttemptContext_Comparable_0105(t *testing.T) {
	compare := func(a, b *OAuthSession) (equal bool, panicked any) {
		defer func() { panicked = recover() }()
		return *a == *b, nil
	}
	build := func() *OAuthSession {
		return &OAuthSession{Provider: llmprovider.ProviderOpenAI, Access: "a", Refresh: "r", ClientID: "client-test"}
	}
	rec := &attemptRecorder0105{marker: "m"}
	both1, both2, one1, one2 := build(), build(), build(), build()
	both1.UseRefreshAttemptContext(rec.fn)
	both2.UseRefreshAttemptContext(rec.fn)
	one1.UseRefreshAttemptContext(rec.fn)
	for _, c := range []struct {
		name string
		a, b *OAuthSession
	}{{"set_on_both", both1, both2}, {"set_on_one", one1, one2}} {
		equal, panicked := compare(c.a, c.b)
		if panicked != nil {
			t.Errorf("%s: == panicked: %v; want sessions comparable at run time", c.name, panicked)
			continue
		}
		if equal {
			t.Errorf("%s: == reported two sessions with different functions equal", c.name)
		}
	}
}
