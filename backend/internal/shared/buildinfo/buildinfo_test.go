package buildinfo

import "testing"

func TestStringIsDeterministic(t *testing.T) {
	got := String()
	want := "version=0.1.0-dev commit=unknown date=unknown"
	if got != want {
		t.Fatalf("String() = %q, want %q", got, want)
	}
}
