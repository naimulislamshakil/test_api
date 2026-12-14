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
