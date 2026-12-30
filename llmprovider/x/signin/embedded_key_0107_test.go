package signin_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/maccavelli/go-llmprovider-sdk/llmprovider"
	"github.com/maccavelli/go-llmprovider-sdk/llmprovider/auth"
	"github.com/maccavelli/go-llmprovider-sdk/llmprovider/x/signin"
)

const secret0107 = "fake-secret-0107"

// refusedKeys0107 begin as a URL and embed none a request can go to (VB47).
var refusedKeys0107 = map[string]string{
	"a bad escape":              "https://kilo.example.test/%zz:" + secret0107,
	"a space in the host":       "https://kilo example.test:" + secret0107,
	"a control byte in host":    "https://kilo\x01.example.test:" + secret0107,
	"an empty host":             "https://:" + secret0107,
	"an empty host and a path":  "https:///p:" + secret0107,
	"a port and no host":        "https://:443/p:" + secret0107,
	"userinfo and no host":      "https://u@:" + secret0107,
	"an IPv6 host":              "https://[::1]:" + secret0107,
	"no colon after the URL":    "https://kilo.example.test/p/" + secret0107,
	"a scheme not HTTP":         "ftp://kilo.example.test:" + secret0107,
	"a scheme in capitals":      "HTTPS://kilo.example.test:" + secret0107,
	"a leading space":           "  https://kilo.example.test:" + secret0107,
	"a leading no-break space":  "\u00a0https://kilo.example.test:" + secret0107,
	"a leading byte-order mark": "\ufeffhttps://kilo.example.test:" + secret0107,
	"a percent sign, the path":  "https://kilo.example.test/%25zz:" + secret0107,
	"a percent sign, the host":  "https://%25zz:" + secret0107,
	"a line feed, the path":     "https://kilo.example.test/%0A:" + secret0107,
	"an organization":           "https://kilo.example.test/%zz/api/organizations/org-0107:" + secret0107,
	// VB48: userinfo, or an "@" after the first colon that follows "://".
	"a user name":                    "https://u@kilo.example.test:" + secret0107,
	"a user and password":            "https://u:pw@kilo.example.test:" + secret0107,
	"an empty user name":             "https://@kilo.example.test:" + secret0107,
	"an escaped at in the user":      "https://u%40x@kilo.example.test:" + secret0107,
	"a slash in the password":        "https://u:p/w@kilo.example.test:" + secret0107,
	"digits and a slash in it":       "https://u:12/w@kilo.example.test:" + secret0107,
	"an at in the secret":            "https://kilo.example.test:" + secret0107 + "@x",
	"a port and an at in the path":   "https://kilo.example.test:443/a@b:" + secret0107,
	"a user behind a space":          " https://u@kilo.example.test:" + secret0107,
	"an at behind a byte-order mark": "\ufeffhttps://kilo.example.test:" + secret0107 + "@x",
}

// TestVerifyContext_UnreadableEmbeddedURL_0107 (VB47): such a key is refused
// before any request, whatever else the call gives.
func TestVerifyContext_UnreadableEmbeddedURL_0107(t *testing.T) {
	ended, cancel := context.WithCancel(context.Background())
	cancel()
	base := llmprovider.WithBaseURL("https://base.example.test/api/gateway")
	for name, key := range refusedKeys0107 {
		t.Run(name, func(t *testing.T) {
			for variant, call := range map[string]func(opts ...llmprovider.Option) error{
				"VerifyKilo": func(o ...llmprovider.Option) error {
					return signin.VerifyKilo(context.Background(), key, "", o...)
				},
				"VerifyKilo, an organization": func(o ...llmprovider.Option) error {
					return signin.VerifyKilo(context.Background(), key, "org-0107", o...)
				},
				"VerifyKilo, the bound over": func(o ...llmprovider.Option) error {
					return signin.VerifyKilo(context.Background(), key, "",
						append(o, signin.WithVerifyContext(func(context.Context) (context.Context, context.CancelFunc) {
							return ended, func() {}
						}))...)
				},
				"KiloProfile": func(o ...llmprovider.Option) error {
					_, err := auth.KiloProfile(context.Background(), key, o...)
					return err
				},
			} {
				for _, opts := range [][]llmprovider.Option{nil, {base}} {
					tr := newTr0107("answer", 0)
					err := call(append(opts, tr.client())...)
					if !errors.Is(err, llmprovider.ErrInvalidRequest) {
						t.Errorf("%s = %v; want an error matching ErrInvalidRequest", variant, err)
					} else if strings.Contains(err.Error(), secret0107) {
						t.Errorf("%s: the error holds the key's secret", variant)
					}
					if n := tr.n.Load(); n != 0 {
						t.Errorf("%s: %d requests; want none", variant, n)
					}
				}
			}
		})
	}
}

// TestVerifyContext_PlainKeys_0107 (VB47): a key that does not begin as a URL
// stays a plain key, "://" in it or not, and goes to the configured origin.
func TestVerifyContext_PlainKeys_0107(t *testing.T) {
	base := llmprovider.WithBaseURL("https://base.example.test/api/gateway")
	for name, key := range map[string]string{
		"a plain key":                "sk-plain-0107",
		"an underscore before":       "sk_live://" + secret0107,
		"a colon before":             "abc:def://" + secret0107,
		"a slash before":             "tok.en/https://kilo.example.test:" + secret0107,
		"no scheme before":           "://kilo.example.test:" + secret0107,
		"a digit first":              "1https://kilo.example.test:" + secret0107,
		"a space inside, not before": "k https://kilo.example.test:" + secret0107,
		"one slash":                  "https:/kilo.example.test:" + secret0107,
	} {
		t.Run(name, func(t *testing.T) {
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
}

// TestVerifyContext_AtBeforeAnyColon_0107 (VB48): a URL whose "@" comes before
// any colon past "://", or is escaped, names no user and is still sent to its
// host.
func TestVerifyContext_AtBeforeAnyColon_0107(t *testing.T) {
	for name, key := range map[string]string{
		"an at in the path":   "https://kilo.example.test/a@b:" + secret0107,
		"an organization":     "https://kilo.example.test/api/organizations/org-0107:" + secret0107,
		"an escaped at after": "https://kilo.example.test:" + secret0107 + "%40x",
	} {
		t.Run(name, func(t *testing.T) {
			tr := newTr0107("answer", 0)
			if _, err := auth.KiloProfile(context.Background(), key, tr.client()); err != nil {
				t.Errorf("KiloProfile = %v; want nil", err)
			}
			if tr.n.Load() != 1 {
				t.Fatalf("%d requests; want 1", tr.n.Load())
			}
			if got := (<-tr.seen).host; got != "kilo.example.test" {
				t.Errorf("the profile was read at %q; want kilo.example.test", got)
			}
		})
	}
}
