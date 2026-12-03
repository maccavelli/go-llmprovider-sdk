package auth

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/maccavelli/go-llmprovider-sdk/llmprovider"
)

// revokeMarker is a revocation reply's body, which no returned error may hold
// (0100-MADR PB3).
const revokeMarker = "revoke-reply-marker-0100"

// revocations records the revocation requests a plan login's issuer receives.
// It answers each with status and revokeMarker as the body; with hijack set it
// closes the connection unanswered, and with block set it waits for the
// request's end.
type revocations struct {
	mu     sync.Mutex
	forms  []url.Values
	status int
	hijack bool
	block  bool
}

func (r *revocations) count() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.forms)
}

// watchRevocations serves pl's revocation endpoint, answering with status.
func watchRevocations(t *testing.T, pl *planLogin, status int) *revocations {
	t.Helper()
	r := &revocations{status: status}
	pl.srv.Config.Handler.(*http.ServeMux).HandleFunc("/api/accounts/oauth/revoke", func(w http.ResponseWriter, req *http.Request) {
		if err := req.ParseForm(); err != nil {
			t.Errorf("parse revocation form: %v", err)
		}
		r.mu.Lock()
		r.forms = append(r.forms, req.PostForm)
		status, hijack, block := r.status, r.hijack, r.block
		r.mu.Unlock()
		switch {
		case hijack:
			conn, _, err := http.NewResponseController(w).Hijack()
			if err == nil {
				_ = conn.Close()
			}
			return
		case block:
			<-req.Context().Done()
			return
		}
		w.WriteHeader(status)
		_, _ = io.WriteString(w, revokeMarker)
	})
	return r
}

// revokedGrant fails t unless r holds exactly one revocation of the grant the
// fake issued, with its refresh token and the issued client.
func revokedGrant(t *testing.T, r *revocations) {
	t.Helper()
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.forms) != 1 || r.forms[0].Get("token") != "plan-refresh" || r.forms[0].Get("token_type_hint") != "refresh_token" ||
		r.forms[0].Get("client_id") != "oaiapp_issued0043" {
		t.Errorf("revocations %v; want one of the refresh token, by the issued client", r.forms)
	}
}

// noRevokeText fails t when err's text holds what the revocation's own error
// could carry: its reply's body, its status, the issuer's address, or a token.
func noRevokeText(t *testing.T, err error, pl *planLogin) {
	t.Helper()
	for _, s := range []string{revokeMarker, "500", pl.srv.URL, "plan-refresh", "plan-access"} {
		if strings.Contains(err.Error(), s) {
			t.Errorf("err %q holds %q, which only the revocation's error carries", err, s)
		}
	}
}

// TestLoginChatGPTPlan_GrantWithoutPlanUsage_Revokes_0100 (0100-MADR PB1, PB3,
// PB4, PB5): a grant without plan usage, refused after the exchange, is
// revoked before the error returns; the error is still ErrNotPermitted. A
// revocation that fails, by an HTTP error, a transport error, no endpoint or
// the time bound, leaves the check's error in charge and says so in its text,
// with a word and never the revocation's error. A sign-in that succeeds
// revokes nothing.
func TestLoginChatGPTPlan_GrantWithoutPlanUsage_Revokes_0100(t *testing.T) {
	refuse := func(t *testing.T) *planLogin {
		pl := newPlanLogin(t)
		pl.scope = "openid profile email offline_access"
		return pl
	}
	pl := refuse(t)
	r := watchRevocations(t, pl, http.StatusOK)
	session, err := LoginChatGPTPlan(context.Background(), pl.options())
	if !errors.Is(err, llmprovider.ErrNotPermitted) || session != nil || strings.Contains(err.Error(), "could not be revoked") {
		t.Errorf("session %v, err %v; want ErrNotPermitted alone", session, err)
	}
	revokedGrant(t, r)

	for _, c := range []struct {
		name, word string
		setup      func(*planLogin, *revocations)
		revoking   bool
	}{
		{"revoke-fails", "failed", func(*planLogin, *revocations) {}, true},
		{"transport-error", "failed", func(_ *planLogin, r *revocations) { r.hijack = true }, true},
		{"no-endpoint", "no revocation endpoint", func(pl *planLogin, _ *revocations) {
			pl.discovery = map[string]string{"revocation_endpoint": ""}
		}, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			pl := refuse(t)
			r := watchRevocations(t, pl, http.StatusInternalServerError)
			c.setup(pl, r)
			session, err := LoginChatGPTPlan(context.Background(), pl.options())
			want := "the grant it issued could not be revoked (" + c.word + "), and lasts until it expires"
			if !errors.Is(err, llmprovider.ErrNotPermitted) || errors.Is(err, llmprovider.ErrUnsupported) || session != nil ||
				!strings.Contains(err.Error(), want) {
				t.Fatalf("session %v, err %v; want ErrNotPermitted alone, saying %q", session, err, want)
			}
			noRevokeText(t, err, pl)
			if c.revoking {
				revokedGrant(t, r)
			} else if r.count() != 0 {
				t.Errorf("%d revocations; want none sent with no endpoint", r.count())
			}
		})
	}
	t.Run("timed-out", func(t *testing.T) {
		saved := revokeUnreturnedLimit
		revokeUnreturnedLimit = 200 * time.Millisecond
		t.Cleanup(func() { revokeUnreturnedLimit = saved })
		pl := refuse(t)
		r := watchRevocations(t, pl, http.StatusOK)
		r.block = true
		start := time.Now()
		session, err := LoginChatGPTPlan(context.Background(), pl.options())
		if !errors.Is(err, llmprovider.ErrNotPermitted) || session != nil ||
			!strings.Contains(err.Error(), "could not be revoked (timed out)") {
			t.Errorf("session %v, err %v; want ErrNotPermitted, saying the revocation timed out", session, err)
		}
		if took := time.Since(start); took > 5*time.Second {
			t.Errorf("the sign-in took %v; want it bounded by the revocation's limit", took)
		}
	})
	t.Run("success", func(t *testing.T) {
		pl := newPlanLogin(t)
		r := watchRevocations(t, pl, http.StatusOK)
		session, err := LoginChatGPTPlan(context.Background(), pl.options())
		if err != nil || session == nil || r.count() != 0 {
			t.Errorf("session %v, err %v, %d revocations; want a session and no revocation", session, err, r.count())
		}
	})
}

// TestLoginChatGPTPlan_IDTokenRefused_Revokes_0100 (0100-MADR PB2): a grant
// whose ID token is refused after the exchange is revoked; the error is still
// the ID token's.
func TestLoginChatGPTPlan_IDTokenRefused_Revokes_0100(t *testing.T) {
	pl := newPlanLogin(t)
	pl.tokenClient = "oaiapp_someone_else"
	r := watchRevocations(t, pl, http.StatusOK)
	if session, err := LoginChatGPTPlan(context.Background(), pl.options()); !errors.Is(err, errIDToken) || session != nil {
		t.Errorf("session %v, err %v; want the ID token refused", session, err)
	}
	revokedGrant(t, r)
}

// TestRevokeUnreturned_Detached_0100 (0100-MADR PB4): the revocation runs on a
// context of its own, so a sign-in cancelled just after the exchange still
// revokes the grant.
func TestRevokeUnreturned_Detached_0100(t *testing.T) {
	pl := newPlanLogin(t)
	r := watchRevocations(t, pl, http.StatusOK)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	config := oauthFlowConfig{provider: llmprovider.ProviderOpenAI, issuer: pl.srv.URL, clientID: "oaiapp_issued0043",
		httpClient: pl.srv.Client()}
	cause := errors.New("the check failed")
	if err := revokeUnreturned(ctx, config, oauthTokenResponse{AccessToken: "plan-access", RefreshToken: "plan-refresh"}, cause); !errors.Is(err, cause) ||
		strings.Contains(err.Error(), "could not be revoked") {
		t.Errorf("revokeUnreturned = %v; want the cause alone", err)
	}
	revokedGrant(t, r)
}
