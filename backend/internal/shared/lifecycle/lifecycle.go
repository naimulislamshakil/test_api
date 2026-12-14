// Package lifecycle contains concurrency-safe readiness and shutdown helpers.
package lifecycle

import (
	"context"
	"net/http"
	"sync/atomic"
	"time"
)

type Readiness struct{ ready atomic.Bool }

func (r *Readiness) SetReady(v bool) { r.ready.Store(v) }
func (r *Readiness) Ready() bool     { return r.ready.Load() }

func Shutdown(ctx context.Context, server *http.Server, deadline time.Duration) error {
	r, cancel := context.WithTimeout(ctx, deadline)
	defer cancel()
	return server.Shutdown(r)
}
