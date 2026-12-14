package lifecycle

import (
	"context"
	"net/http"
	"net/http/httptest"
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
	started := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		close(started)
		<-release
	}))
	done := make(chan error, 1)
	go func() {
		resp, err := http.Get(srv.URL + "/")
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
	err := Shutdown(context.Background(), srv.Config, 10*time.Millisecond)
	if err == nil {
		t.Fatal("expected shutdown deadline error")
	}
	close(release)
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("blocked request did not finish after forced close")
	}
}
