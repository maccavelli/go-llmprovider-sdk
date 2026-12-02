package responses

import (
	"errors"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/maccavelli/go-llmprovider-sdk/llmprovider"
)

// planLimitMessage is the message of the stream issue #14 captured live from a
// ChatGPT plan session whose Subscription Sharing limit was spent.
const planLimitMessage = "The ChatGPT user has reached their Subscription Sharing usage limit. " +
	"Ask the user to try again after their usage limit resets or use an API key instead."

// apiError is err's *APIError, or a test failure.
func apiError(t *testing.T, name string, err error) *llmprovider.APIError {
	t.Helper()
	e, ok := errors.AsType[*llmprovider.APIError](err)
	if !ok {
		t.Fatalf("%s: %v (%T); want an *APIError", name, err, err)
	}
	return e
}

// TestReadStream_NestedErrorEvent_0100 (0100-MADR D1, NE1): the stream a plan
// session sends once its limit is spent, as captured live (issue #14): an
// error event whose error is nested, then response.failed. The error event
// ends the stream as terminal quota with OpenAI's code and message, and no
// response.
func TestReadStream_NestedErrorEvent_0100(t *testing.T) {
	raw, err := os.ReadFile("testdata/nested-error-0100/plan-usage-limit.sse")
	if err != nil {
		t.Fatal(err)
	}
	res, err := ReadStream("openai", strings.NewReader(string(raw)))
	e := apiError(t, "ReadStream", err)
	if res != nil || !errors.Is(err, llmprovider.ErrQuotaExhausted) || e.Retryable() ||
		e.Code != "subscription_sharing_usage_limit_exceeded" || e.Message != planLimitMessage {
		t.Errorf("ReadStream = %+v, %v (code %q, message %q, retryable %v); want no response and "+
			"ErrQuotaExhausted, not retryable, with the nested code and message", res, err, e.Code, e.Message, e.Retryable())
	}
	// The error event ends the stream: a response.completed after it is
	// never read, so the stream is the quota error, not an answer.
	errorEvent, _, _ := strings.Cut(string(raw), "\n\n")
	completed := "event: response.completed\ndata: " +
		`{"type":"response.completed","response":{"id":"r","status":"completed","output":[{"type":"message","content":[{"type":"output_text","text":"hi"}]}]}}` +
		"\n\n"
	res, err = ReadStream("openai", strings.NewReader(errorEvent+"\n\n"+completed))
	if res != nil || !errors.Is(err, llmprovider.ErrQuotaExhausted) {
		t.Errorf("error event, then response.completed: ReadStream = %+v, %v; want no response and ErrQuotaExhausted", res, err)
	}
}

// TestEvents_NestedErrorEvent_0100 (0100-MADR D1, NE10): Events ends on the
// same error as ReadStream, and yields no EventDone.
func TestEvents_NestedErrorEvent_0100(t *testing.T) {
	raw, err := os.ReadFile("testdata/nested-error-0100/plan-usage-limit.sse")
	if err != nil {
		t.Fatal(err)
	}
	done := false
	err = Events("openai", strings.NewReader(string(raw)), func(ev llmprovider.Event) bool {
		done = done || ev.Type == llmprovider.EventDone
		return true
	})
	e := apiError(t, "Events", err)
	if done || !errors.Is(err, llmprovider.ErrQuotaExhausted) || e.Code != "subscription_sharing_usage_limit_exceeded" ||
		e.Message != planLimitMessage {
		t.Errorf("Events = %v (code %q, message %q, done %v); want ErrQuotaExhausted with the nested code and "+
			"message, and no EventDone", err, e.Code, e.Message, done)
	}
}

// TestReadStream_NestedErrorMatchesFailed_0100 (0100-MADR D1, NE2, NE9): a
// nested error event classifies as the same object under response.failed, on
// every Responses provider: kind, code, message, retryability and reset time
// alike. RetryAfter is computed from the clock as each is read: for an
// object that states a delay, a rate limit's "try again in" or a resets_at,
// both are positive and within a second of each other; for one that states
// none, both are zero (0100-MADR amendment 3).
func TestReadStream_NestedErrorMatchesFailed_0100(t *testing.T) {
	reset := time.Now().Add(time.Hour).Unix()
	objects := map[string]struct {
		body      string
		wantDelay bool
	}{
		"server_error":   {`{"code":"server_error","message":"boom"}`, false},
		"rate_limit":     {`{"code":"rate_limit_exceeded","message":"Rate limit reached. Please try again in 11.054s."}`, true},
		"not_eligible":   {`{"code":"subscription_sharing_user_not_eligible","message":"not eligible"}`, false},
		"quota_reset_at": {`{"type":"usage_limit_reached","message":"The usage limit has been reached","resets_at":` + strconv.FormatInt(reset, 10) + `}`, true},
	}
	for _, provider := range []string{"openai", "grok", "opencode-zen", "acme-compat"} {
		for name, tc := range objects {
			object := tc.body
			t.Run(provider+"/"+name, func(t *testing.T) {
				_, nestedErr := ReadStream(provider, strings.NewReader(sse(`{"type":"error","error":`+object+`}`)))
				_, failedErr := ReadStream(provider, strings.NewReader(sse(`{"type":"response.failed","response":{"error":`+object+`}}`)))
				nested, failed := apiError(t, "nested", nestedErr), apiError(t, "failed", failedErr)
				if nested.Kind != failed.Kind || nested.Code != failed.Code || nested.Message != failed.Message || //nolint:errorlint // the kinds themselves
					nested.Retryable() != failed.Retryable() || !nested.ResetAt.Equal(failed.ResetAt) {
					t.Errorf("nested %v (code %q, message %q, retryable %v, reset %v); want response.failed's %v "+
						"(code %q, message %q, retryable %v, reset %v)", nestedErr, nested.Code, nested.Message,
						nested.Retryable(), nested.ResetAt, failedErr, failed.Code, failed.Message, failed.Retryable(), failed.ResetAt)
				}
				gap := nested.RetryAfter - failed.RetryAfter
				switch {
				case tc.wantDelay && (nested.RetryAfter <= 0 || failed.RetryAfter <= 0 || gap > time.Second || gap < -time.Second):
					t.Errorf("RetryAfter %v, response.failed's %v; want both positive, within 1s", nested.RetryAfter, failed.RetryAfter)
				case !tc.wantDelay && (nested.RetryAfter != 0 || failed.RetryAfter != 0):
					t.Errorf("RetryAfter %v, response.failed's %v; want both zero", nested.RetryAfter, failed.RetryAfter)
				}
			})
		}
	}
}

// TestReadStream_FlatErrorEventUnchanged_0100 (0100-MADR D1, NE3): the flat
// error event of 0020-MADR F39 classifies as before, from its own code and
// message, and its reset time is still read from the event itself.
func TestReadStream_FlatErrorEventUnchanged_0100(t *testing.T) {
	_, err := ReadStream("openai", strings.NewReader(sse(`{"type":"error","code":"insufficient_quota","message":"quota"}`)))
	e := apiError(t, "probe line", err)
	if !errors.Is(err, llmprovider.ErrQuotaExhausted) || e.Retryable() || e.Code != "insufficient_quota" || e.Message != "quota" {
		t.Errorf("probe line: %v (code %q, message %q); want ErrQuotaExhausted, not retryable, insufficient_quota, quota",
			err, e.Code, e.Message)
	}
	reset := time.Now().Add(time.Hour).Unix()
	_, err = ReadStream("openai", strings.NewReader(sse(`{"type":"error","code":"usage_limit_reached","message":"limit","resets_at":`+
		strconv.FormatInt(reset, 10)+`}`)))
	e = apiError(t, "resets_at", err)
	if !errors.Is(err, llmprovider.ErrQuotaExhausted) || !e.ResetAt.Equal(time.Unix(reset, 0)) {
		t.Errorf("resets_at: %v (reset %v); want ErrQuotaExhausted resetting at %v", err, e.ResetAt, time.Unix(reset, 0))
	}
}

// TestReadStream_ErrorEventShapes_0100 (0100-MADR D1, NE4 to NE8, NE11): which
// of an error event's errors classifies it. A nested member that is null, not
// an object, empty, or does not decode, such as one with a numeric code,
// leaves the top-level fields to classify it, and never fails the stream's
// decoding. A nested object that does decode wins over the top-level fields.
func TestReadStream_ErrorEventShapes_0100(t *testing.T) {
	const flat = `"code":"insufficient_quota","message":"quota"`
	for _, tc := range []struct {
		name, event, code, message string
		kind                       error
		retryable                  bool
	}{
		{"null", `{"type":"error","error":null,` + flat + `}`, "insufficient_quota", "quota", llmprovider.ErrQuotaExhausted, false},
		{"string", `{"type":"error","error":"text",` + flat + `}`, "insufficient_quota", "quota", llmprovider.ErrQuotaExhausted, false},
		{"empty-object", `{"type":"error","error":{},` + flat + `}`, "insufficient_quota", "quota", llmprovider.ErrQuotaExhausted, false},
		{"both", `{"type":"error","code":"server_error","message":"flat","error":{"code":"insufficient_quota","message":"nested"}}`,
			"insufficient_quota", "nested", llmprovider.ErrQuotaExhausted, false},
		{"neither", `{"type":"error"}`, "", "", llmprovider.ErrProviderUnavailable, true},
		{"numeric-code", `{"type":"error","error":{"code":429,"message":"nested"},` + flat + `}`,
			"insufficient_quota", "quota", llmprovider.ErrQuotaExhausted, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := ReadStream("openai", strings.NewReader(sse(tc.event)))
			e := apiError(t, tc.name, err)
			if !errors.Is(err, tc.kind) || e.Retryable() != tc.retryable || e.Code != tc.code || e.Message != tc.message {
				t.Errorf("%v (code %q, message %q, retryable %v); want %v, code %q, message %q, retryable %v",
					err, e.Code, e.Message, e.Retryable(), tc.kind, tc.code, tc.message, tc.retryable)
			}
		})
	}
}
