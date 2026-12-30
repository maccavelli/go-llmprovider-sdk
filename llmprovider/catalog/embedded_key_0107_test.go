package catalog_test

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/maccavelli/go-llmprovider-sdk/llmprovider"
	"github.com/maccavelli/go-llmprovider-sdk/llmprovider/catalog"
)

type count0107 struct{ n atomic.Int32 }

func (c *count0107) RoundTrip(r *http.Request) (*http.Response, error) {
	c.n.Add(1)
	return &http.Response{StatusCode: http.StatusOK, Header: http.Header{"Content-Type": {"application/json"}},
		Body: io.NopCloser(strings.NewReader(`{"data":[]}`)), Request: r}, nil
}

// TestKiloListing_UnreadableEmbeddedURL_0107 (0107-MADR VB47): each listing
// function refuses such a key before any request. List keeps its contract: the
// static catalog with the failure in Catalog.Err.
func TestKiloListing_UnreadableEmbeddedURL_0107(t *testing.T) {
	const secret = "fake-secret-0107"
	for name, key := range map[string]string{
		"a bad escape":        "https://kilo.example.test/%zz:" + secret,
		"a space in the host": "https://kilo example.test:" + secret,
		"an empty host":       "https://:" + secret,
		"a scheme not HTTP":   "ftp://kilo.example.test:" + secret,
		"a leading space":     "  https://kilo.example.test:" + secret,
		"a percent sign":      "https://kilo.example.test/%25zz:" + secret,
		"a user name":         "https://u@kilo.example.test:" + secret,
		"a user and password": "https://u:pw@kilo.example.test:" + secret,
		"an empty user name":  "https://@kilo.example.test:" + secret,
		"an escaped at":       "https://u%40x@kilo.example.test:" + secret,
		"a slash in it":       "https://u:p/w@kilo.example.test:" + secret,
		"digits and a slash":  "https://u:12/w@kilo.example.test:" + secret,
		"an at in the secret": "https://kilo.example.test:" + secret + "@x",
		"a port and an at":    "https://kilo.example.test:443/a@b:" + secret,
	} {
		t.Run(name, func(t *testing.T) {
			tr := new(count0107)
			src := llmprovider.NewStaticToken(key)
			for org, extra := range map[string][]llmprovider.Option{"": nil, "org": {catalog.WithKiloOrganization("org-0107")}} {
				opts := append([]llmprovider.Option{llmprovider.WithHTTPClient(&http.Client{Transport: tr}),
					catalog.WithCache(new(catalog.Cache))}, extra...)
				cat, err := catalog.List(context.Background(), llmprovider.ProviderKilo, src, opts...)
				if err != nil {
					t.Fatalf("%s List = %v; want the failure in Catalog.Err", org, err)
				}
				_, rawErr := catalog.ListRaw(context.Background(), llmprovider.ProviderKilo, src, opts...)
				_, capErr := catalog.KiloModelCapabilities(context.Background(), key, "m", opts...)
				for call, err := range map[string]error{"List": cat.Err, "ListRaw": rawErr, "KiloModelCapabilities": capErr} {
					if !errors.Is(err, llmprovider.ErrInvalidRequest) {
						t.Errorf("%s %s = %v; want an error matching ErrInvalidRequest", org, call, err)
					} else if strings.Contains(err.Error(), secret) {
						t.Errorf("%s %s: the error holds the key's secret", org, call)
					}
				}
				if cat.Live {
					t.Errorf("%s List: a live catalog", org)
				}
			}
			if got := tr.n.Load(); got != 0 {
				t.Errorf("%d requests; want none", got)
			}
		})
	}
}
