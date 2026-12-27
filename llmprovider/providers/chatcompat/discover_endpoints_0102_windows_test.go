//go:build windows

package chatcompat

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"sync"
	"syscall"
	"testing"

	"github.com/maccavelli/go-llmprovider-sdk/internal/nettest"
	"github.com/maccavelli/go-llmprovider-sdk/internal/probebound"
	"github.com/maccavelli/go-llmprovider-sdk/llmprovider"
)

// wsaeconnrefused is Windows' WSAECONNREFUSED, the error a connect to a
// closed port ends with; the syscall package names no constant for it.
const wsaeconnrefused = syscall.Errno(10061)

// TestDiscoverEndpoints_ClosedPortWindows_0102 (0102-MADR DE58): on Windows,
// which retries a refused connect for about two seconds, a closed loopback
// port is no server and no error. The bound is lengthened with the hook, so
// the ask ends on the refusal, which the test sees at the dial, never on a
// deadline. The port is internal/nettest's RefusedURL's, port 1, which
// nothing listens on.
func TestDiscoverEndpoints_ClosedPortWindows_0102(t *testing.T) {
	t.Cleanup(probebound.Lengthen())
	u, err := url.Parse(nettest.RefusedURL)
	if err != nil {
		t.Fatal(err)
	}
	port, err := strconv.Atoi(u.Port())
	if err != nil {
		t.Fatal(err)
	}
	var mu sync.Mutex
	dials := map[string]error{}
	var d net.Dialer
	client := &http.Client{Transport: &http.Transport{DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
		c, err := d.DialContext(ctx, network, addr)
		mu.Lock()
		dials[addr] = err
		mu.Unlock()
		return c, err
	}}}
	got, err := Discover(context.Background(), llmprovider.WithHTTPClient(client), WithDiscoveryEndpoints(strconv.Itoa(port)))
	if err != nil || len(got) != 0 {
		t.Errorf("Discover = %+v, %v; want no server and no error", got, err)
	}
	mu.Lock()
	defer mu.Unlock()
	addr := net.JoinHostPort("127.0.0.1", strconv.Itoa(port))
	dialErr, dialled := dials[addr]
	if !dialled || len(dials) != 1 {
		t.Fatalf("dials %v; want %s alone", dials, addr)
	}
	var ne net.Error
	if !errors.Is(dialErr, wsaeconnrefused) || errors.Is(dialErr, context.DeadlineExceeded) ||
		errors.As(dialErr, &ne) && ne.Timeout() {
		t.Errorf("the dial ended with %v; want the refusal (WSAECONNREFUSED), not a deadline", dialErr)
	}
}
