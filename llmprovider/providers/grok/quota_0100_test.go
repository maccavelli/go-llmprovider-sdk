package grok

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/maccavelli/go-llmprovider-sdk/internal/wiretest"
	"github.com/maccavelli/go-llmprovider-sdk/llmprovider"
)

// grokReply serves one HTTP error reply: status, an xAI-shaped body and the
// headers given. xAI documents no error body (0100-MADR, "More
// Information"); {code, error} is the flat form the module's envelope reads
// as xAI's.
func grokReply(t *testing.T, status int, body string, headers map[string]string) string {
	t.Helper()
	srv := httptest.NewServer(wiretest.StreamReplies(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		for k, v := range headers {
			w.Header().Set(k, v)
		}
		w.WriteHeader(status)
		_, _ = io.WriteString(w, body)
	})))
	t.Cleanup(srv.Close)
	return srv.URL
}

// TestGrok_Quota402_0100 (0100-MADR D8, GQ1): an HTTP 402 from xAI is
// terminal ErrQuotaExhausted carrying xAI's message, by the module's status
// rule. Not live-verified for a Grok session.
func TestGrok_Quota402_0100(t *testing.T) {
	url := grokReply(t, http.StatusPaymentRequired, `{"code":"Payment required","error":"Your team has run out of credits."}`, nil)
	_, err := build(t, apiKey(url, "grok-4")...).Generate(context.Background(), text("hi"))
	e, ok := errors.AsType[*llmprovider.APIError](err)
	if !ok || !errors.Is(err, llmprovider.ErrQuotaExhausted) || e.Retryable() || !strings.Contains(e.Message, "run out of credits") {
		t.Errorf("Generate = %v; want terminal ErrQuotaExhausted with xAI's message", err)
	}
}

// TestGrok_RateLimit429_0100 (0100-MADR D8, GQ3, GQ4 as amendment 8 states
// it): a 429 that names no quota is xAI's documented rate limit, a retryable
// ErrRateLimited. A Retry-After in seconds sets RetryAfter alone; one that is
// an HTTP date sets RetryAfter and ResetAt, as on every service.
func TestGrok_RateLimit429_0100(t *testing.T) {
	url := grokReply(t, http.StatusTooManyRequests, `{"code":"Too many requests","error":"Rate limit exceeded"}`, nil)
	_, err := build(t, apiKey(url, "grok-4")...).Generate(context.Background(), text("hi"))
	e, ok := errors.AsType[*llmprovider.APIError](err)
	if !ok || !errors.Is(err, llmprovider.ErrRateLimited) || errors.Is(err, llmprovider.ErrQuotaExhausted) || !e.Retryable() {
		t.Errorf("Generate = %v; want a retryable ErrRateLimited", err)
	}
	t.Run("retry-after", func(t *testing.T) {
		url := grokReply(t, http.StatusTooManyRequests, `{"code":"Too many requests","error":"Rate limit exceeded"}`,
			map[string]string{"Retry-After": "7"})
		_, err := build(t, apiKey(url, "grok-4")...).Generate(context.Background(), text("hi"))
		e, ok := errors.AsType[*llmprovider.APIError](err)
		if !ok || e.RetryAfter != 7*time.Second || !e.ResetAt.IsZero() {
			t.Errorf("Generate = %v; want RetryAfter 7s and no ResetAt", err)
		}
	})
	t.Run("retry-after-date", func(t *testing.T) {
		at := time.Now().Add(time.Hour).UTC().Truncate(time.Second)
		url := grokReply(t, http.StatusTooManyRequests, `{"code":"Too many requests","error":"Rate limit exceeded"}`,
			map[string]string{"Retry-After": at.Format(http.TimeFormat)})
		_, err := build(t, apiKey(url, "grok-4")...).Generate(context.Background(), text("hi"))
		e, ok := errors.AsType[*llmprovider.APIError](err)
		if !ok {
			t.Fatalf("Generate = %v; want an *APIError", err)
		}
		if !e.ResetAt.Equal(at) || e.RetryAfter <= 0 || e.RetryAfter > time.Hour {
			t.Errorf("Generate = %v (reset %v); want ResetAt %v and a positive RetryAfter", err, e.ResetAt, at)
		}
	})
}

// TestGrok_QuotaCapture_0100 (0100-MADR amendment 13; GQ1, GQ3, GQ4 as the
// capture decided them): the spent-subscription reply xAI actually sent on
// 2026-12-07, cut from the owner's probe run into
// testdata/quota-402-0100.json. A 402 whose flat body carries the code
// "personal-team-blocked:spending-limit" and the message as a bare string,
// with no Retry-After, no x-ratelimit-* values and no reset time in the
// body. The status rule makes it terminal ErrQuotaExhausted carrying xAI's
// code and message, and nothing sets ResetAt or RetryAfter.
func TestGrok_QuotaCapture_0100(t *testing.T) {
	body, err := os.ReadFile("testdata/quota-402-0100.json")
	if err != nil {
		t.Fatal(err)
	}
	url := grokReply(t, http.StatusPaymentRequired, string(body), nil)
	_, err = build(t, apiKey(url, "grok-4")...).Generate(context.Background(), text("hi"))
	e, ok := errors.AsType[*llmprovider.APIError](err)
	if !ok || !errors.Is(err, llmprovider.ErrQuotaExhausted) || e.Retryable() {
		t.Fatalf("Generate = %v; want terminal ErrQuotaExhausted", err)
	}
	if e.Code != "personal-team-blocked:spending-limit" {
		t.Errorf("Code = %q; want %q", e.Code, "personal-team-blocked:spending-limit")
	}
	if !strings.Contains(e.Message, "run out of credits") {
		t.Errorf("Message = %q; want xAI's spent-quota text", e.Message)
	}
	if !e.ResetAt.IsZero() || e.RetryAfter != 0 {
		t.Errorf("ResetAt = %v, RetryAfter = %v; want neither: xAI gives no reset time", e.ResetAt, e.RetryAfter)
	}
}
