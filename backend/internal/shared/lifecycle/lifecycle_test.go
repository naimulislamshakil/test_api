package lifecycle

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"
)

func TestReadinessAndShutdown(t *testing.T) {
	var r Readiness
	if r.Ready() {
		t.Fatal("zero readiness should be false")
	}
	r.SetReady(true)
	if !r.Ready() {
		t.Fatal("readiness did not set")
	}
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	defer srv.Close()
	if err := Shutdown(context.Background(), srv.Config, time.Second); err != nil {
		t.Fatal(err)
	}
	r.SetReady(false)
	if r.Ready() {
		t.Fatal("readiness did not clear")
	}
}

func TestShutdownForcesCloseAfterDeadline(t *testing.T) {
	release := make(chan struct{})
	var releaseOnce sync.Once
	closeRelease := func() { releaseOnce.Do(func() { close(release) }) }
	started := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		close(started)
		<-release
	}))
	t.Cleanup(func() {
		closeRelease()
		srv.Close()
	})
	done := make(chan error, 1)
	requestCtx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	request, err := http.NewRequestWithContext(requestCtx, http.MethodGet, srv.URL+"/", nil)
	if err != nil {
		t.Fatal(err)
	}
	go func() {
		resp, err := http.DefaultClient.Do(request)
		if resp != nil {
			resp.Body.Close()
		}
		done <- err
	}()
	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("request did not reach the blocking handler")
	}
	shutdownErr := Shutdown(context.Background(), srv.Config, 10*time.Millisecond)
	if shutdownErr == nil || !errors.Is(shutdownErr, context.DeadlineExceeded) {
		t.Fatal("expected shutdown deadline error")
	}
	closeRelease()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("blocked request did not finish after forced close")
	}
}
