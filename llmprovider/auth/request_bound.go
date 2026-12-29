package auth

import (
	"context"
	"io"
	"net/http"
	"time"

	"github.com/maccavelli/go-llmprovider-sdk/llmprovider"
	"github.com/maccavelli/go-llmprovider-sdk/llmprovider/internal/transport"
)

// authRequestTimeout bounds each auth request, from send until its body is
// closed. The default client has no total timeout, since a generation is
// bounded by its idle limit instead (0021-MADR D2), so an auth request carries
// its own bound. It is a variable so that tests can shorten it.
var authRequestTimeout = 30 * time.Second

// doBounded sends req under authRequestTimeout. The bound lasts until the
// reply's body is closed, so a caller may read the body after doBounded
// returns.
func doBounded(client *http.Client, req *http.Request) (*http.Response, error) {
	return doBoundedBy(client, req, nil)
}

// doBoundedBy is doBounded with the caller's own function for the request's
// context in place of the 30 s: bound makes it from the request's context,
// and nil is doBounded's default (0107-MADR D1b). A nil context from bound is
// an error matching ErrInvalidRequest, and a context that has already ended
// is its error, wrapped by the caller; neither sends a request, and the
// returned CancelFunc is called. The CancelFunc is called once, when the
// reply's body is closed or the send fails; a nil one is skipped.
func doBoundedBy(client *http.Client, req *http.Request, bound requestContextFunc) (*http.Response, error) {
	var (
		ctx    context.Context
		cancel context.CancelFunc
	)
	if bound == nil {
		ctx, cancel = context.WithTimeout(req.Context(), authRequestTimeout)
	} else {
		ctx, cancel = bound(req.Context())
		if cancel == nil {
			cancel = func() {}
		}
		if ctx == nil {
			cancel()
			return nil, errNilRequestContext
		}
		if err := ctx.Err(); err != nil {
			cancel()
			return nil, err
		}
	}
	resp, err := client.Do(req.WithContext(ctx))
	if err != nil {
		// Classified before cancel ends ctx (0061-MADR D2).
		err = transport.WrapOffline(ctx, err, llmprovider.ErrOffline)
		cancel()
		return nil, err
	}
	resp.Body = &cancelOnClose{ReadCloser: resp.Body, cancel: cancel}
	return resp, nil
}

// cancelOnClose ends a request's context when its body is closed.
type cancelOnClose struct {
	io.ReadCloser
	cancel context.CancelFunc
}

func (c *cancelOnClose) Close() error {
	err := c.ReadCloser.Close()
	c.cancel()
	return err
}
