// Package testhttp provides an in-memory HTTP handler registry for tests.
package testhttp

import (
	"net/http"
	"sync"
)

var registry struct {
	mu       sync.RWMutex
	handlers map[string]http.Handler
}

// Register stores a handler keyed by host for in-memory HTTP tests.
func Register(host string, h http.Handler) {
	if host == "" || h == nil {
		return
	}
	registry.mu.Lock()
	if registry.handlers == nil {
		registry.handlers = make(map[string]http.Handler)
	}
	registry.handlers[host] = h
	registry.mu.Unlock()
}

// Unregister removes a handler by host for in-memory HTTP tests.
func Unregister(host string) {
	if host == "" {
		return
	}
	registry.mu.Lock()
	if registry.handlers != nil {
		delete(registry.handlers, host)
	}
	registry.mu.Unlock()
}

// Lookup returns a registered handler and whether it exists.
func Lookup(host string) (http.Handler, bool) {
	if host == "" {
		return nil, false
	}
	registry.mu.RLock()
	h := registry.handlers[host]
	registry.mu.RUnlock()
	return h, h != nil
}
