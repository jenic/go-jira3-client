package testutil

import (
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jenic/go-jira3-client/internal/testhttp"
)

// NewServer creates an httptest.Server bound to IPv4 localhost.
func NewServer(t testing.TB, h http.Handler) *httptest.Server {
	t.Helper()
	if preferRealSockets() {
		if ts, err := newTCPServer(h); err == nil {
			return ts
		} else {
			t.Logf("testutil: tcp listen failed, using in-memory server: %v", err)
		}
	}
	host := fmt.Sprintf("testutil-%d", atomic.AddUint64(&testServerID, 1))
	testhttp.Register(host, h)
	return &httptest.Server{
		URL:      "http://" + host,
		Listener: &memListener{host: host},
		Config:   &http.Server{Handler: h, ReadHeaderTimeout: 5 * time.Second},
	}
}

var testServerID uint64

type memListener struct {
	host   string
	closed uint32
}

func (l *memListener) Accept() (net.Conn, error) {
	return nil, net.ErrClosed
}

func (l *memListener) Close() error {
	if atomic.CompareAndSwapUint32(&l.closed, 0, 1) {
		testhttp.Unregister(l.host)
	}
	return nil
}

func (l *memListener) Addr() net.Addr {
	return memAddr{host: l.host}
}

type memAddr struct {
	host string
}

func (a memAddr) Network() string {
	return "mem"
}

func (a memAddr) String() string {
	return a.host
}

func newTCPServer(h http.Handler) (*httptest.Server, error) {
	ln, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	srv := &httptest.Server{
		Listener: ln,
		Config:   &http.Server{Handler: h, ReadHeaderTimeout: 5 * time.Second},
	}
	srv.Start()
	return srv, nil
}

func preferRealSockets() bool {
	return os.Getenv("JIRA_TESTUTIL_PREFER_SOCKETS") == "1"
}
