package kilo

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/maccavelli/go-llmprovider-sdk/internal/wiretest"
	"github.com/maccavelli/go-llmprovider-sdk/llmprovider"
	"github.com/maccavelli/go-llmprovider-sdk/llmprovider/auth"
)

// TestKilo_UnreadableEmbeddedURL_0107 (0107-MADR VB47): a key that begins as
// a URL and embeds none a request can go to is refused by chat and streaming,
// with and without an organization, before any request; a listing sends none.
func TestKilo_UnreadableEmbeddedURL_0107(t *testing.T) {
	const secret = "fake-secret-0107"
	for name, key := range map[string]string{
		"a bad escape":          "https://kilo.example.test/%zz:" + secret,
		"a space in the host":   "https://kilo example.test:" + secret,
		"an empty host":         "https://:" + secret,
		"a scheme not HTTP":     "ftp://kilo.example.test:" + secret,
		"a scheme in capitals":  "HTTPS://kilo.example.test:" + secret,
		"a leading space":       "  https://kilo.example.test:" + secret,
		"a percent sign":        "https://kilo.example.test/%25zz:" + secret,
		"an organization's URL": "https://kilo.example.test/%zz/api/organizations/org-0107:" + secret,
		"a user name":           "https://u@kilo.example.test:" + secret,
		"a user and password":   "https://u:pw@kilo.example.test:" + secret,
		"an empty user name":    "https://@kilo.example.test:" + secret,
		"an escaped at":         "https://u%40x@kilo.example.test:" + secret,
		"a slash in it":         "https://u:p/w@kilo.example.test:" + secret,
		"digits and a slash":    "https://u:12/w@kilo.example.test:" + secret,
		"an at in the secret":   "https://kilo.example.test:" + secret + "@x",
		"a port and an at":      "https://kilo.example.test:443/a@b:" + secret,
	} {
		t.Run(name, func(t *testing.T) {
			var n atomic.Int32
			client := &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
				n.Add(1)
				body := `{"choices":[{"message":{"role":"assistant","content":"ok"}}]}`
				if r.Method == http.MethodPost {
					body = wiretest.StreamBody(r, body)
				}
				return &http.Response{StatusCode: http.StatusOK, Header: http.Header{"Content-Type": {"application/json"}},
					Body: io.NopCloser(strings.NewReader(body)), Request: r}, nil
			})}
			session := &auth.OAuthSession{Provider: llmprovider.ProviderKilo, Access: key, Kind: auth.SessionKiloDevice}
			for cred, opt := range map[string]llmprovider.Option{
				"key": llmprovider.WithAPIKey(key), "session": llmprovider.WithTokenSource(session),
			} {
				for org, extra := range map[string][]llmprovider.Option{"": nil, "org": {WithOrganization("org-0107")}} {
					label := cred + "/" + org
					p := build(t, append([]llmprovider.Option{opt, llmprovider.WithModel("deepseek/deepseek-v4.1-flash"),
						llmprovider.WithHTTPClient(client)}, extra...)...)
					whole := text("hi")
					whole.MaxOutputTokens = 64
					for call, req := range map[string]*llmprovider.Request{"Generate": text("hi"), "Generate whole": whole} {
						_, err := p.Generate(context.Background(), req)
						check0107(t, label+" "+call, err, secret)
					}
					var streamErr error
					for _, err := range p.(llmprovider.Streamer).Stream(context.Background(), text("hi")) {
						streamErr = err
					}
					check0107(t, label+" Stream", streamErr, secret)
					if _, err := p.(*provider).ListModels(context.Background()); err != nil {
						t.Errorf("%s ListModels = %v; want the static catalog", label, err)
					}
				}
			}
			if got := n.Load(); got != 0 {
				t.Errorf("%d requests; want none", got)
			}
		})
	}
}

func check0107(t *testing.T, call string, err error, secret string) {
	t.Helper()
	if !errors.Is(err, llmprovider.ErrInvalidRequest) {
		t.Errorf("%s = %v; want an error matching ErrInvalidRequest", call, err)
	} else if strings.Contains(err.Error(), secret) {
		t.Errorf("%s: the error holds the key's secret", call)
	}
}
