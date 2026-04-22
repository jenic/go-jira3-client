package jira

import (
	"context"
	"net"
	"net/http"
	"sync"
	"time"

	"github.com/jenic/go-jira3-client/internal/testhttp"
)

// Test transport helpers in this file route package tests through an in-memory HTTP registry.

var defaultTestDialer = &net.Dialer{Timeout: 30 * time.Second, KeepAlive: 30 * time.Second}

// applyTestDialer installs the in-memory test dialer wrapper on tr.
func applyTestDialer(tr *http.Transport) {
	if tr == nil {
		return
	}
	base := tr.DialContext
	if base == nil {
		base = defaultTestDialer.DialContext
	}
	tr.DialContext = testDialContext(base)
}

// testDialContext intercepts registered in-memory test hosts before delegating to base.
func testDialContext(base func(ctx context.Context, network, addr string) (net.Conn, error)) func(ctx context.Context, network, addr string) (net.Conn, error) {
	return func(ctx context.Context, network, addr string) (net.Conn, error) {
		host := addr
		if h, _, err := net.SplitHostPort(addr); err == nil {
			host = h
		}
		if handler, ok := testhttp.Lookup(host); ok {
			return inMemoryConn(handler)
		}
		return base(ctx, network, addr)
	}
}

// inMemoryConn creates a client/server connection pair backed by handler.
func inMemoryConn(handler http.Handler) (net.Conn, error) {
	clientConn, serverConn := net.Pipe()
	srv := &http.Server{Handler: handler, ReadHeaderTimeout: 5 * time.Second}
	ln := &singleConnListener{closed: make(chan struct{})}
	ln.conn = &closeNotifyConn{Conn: serverConn, onClose: ln.signalClose}
	go func() {
		_ = srv.Serve(ln)
	}()
	return clientConn, nil
}

type singleConnListener struct {
	conn   net.Conn
	mu     sync.Mutex
	used   bool
	once   sync.Once
	closed chan struct{}
}

// Accept returns the registered connection once and then behaves like a closed listener.
func (l *singleConnListener) Accept() (net.Conn, error) {
	l.mu.Lock()
	if !l.used && l.conn != nil {
		l.used = true
		c := l.conn
		l.mu.Unlock()
		return c, nil
	}
	l.mu.Unlock()
	<-l.closed
	return nil, net.ErrClosed
}

// Close closes the listener and any pending in-memory connection.
func (l *singleConnListener) Close() error {
	l.mu.Lock()
	c := l.conn
	l.conn = nil
	l.mu.Unlock()
	l.signalClose()
	if c != nil {
		return c.Close()
	}
	return nil
}

// Addr returns a synthetic in-memory listener address.
func (l *singleConnListener) Addr() net.Addr {
	return memAddr{}
}

type memAddr struct{}

// Network reports the synthetic network type used by the in-memory listener.
func (memAddr) Network() string {
	return "mem"
}

// String returns the printable form of the in-memory listener address.
func (memAddr) String() string {
	return "mem"
}

// signalClose marks the listener as closed exactly once.
func (l *singleConnListener) signalClose() {
	l.once.Do(func() {
		if l.closed != nil {
			close(l.closed)
		}
	})
}

type closeNotifyConn struct {
	net.Conn
	once    sync.Once
	onClose func()
}

// Close closes the wrapped connection and invokes the close notification callback once.
func (c *closeNotifyConn) Close() error {
	err := c.Conn.Close()
	if c.onClose != nil {
		c.once.Do(c.onClose)
	}
	return err
}
