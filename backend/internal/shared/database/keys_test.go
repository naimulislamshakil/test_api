package database

import (
	"context"
	"testing"
)

func TestStaticTestKeyValidationAndCopy(t *testing.T) {
	if _, err := StaticTestKey([]byte("short")).Key(context.Background()); err != ErrKeyInvalid {
		t.Fatal("expected invalid key error")
	}
	key := StaticTestKey(make([]byte, 32))
	got, err := key.Key(context.Background())
	if err != nil || len(got) != 32 {
		t.Fatalf("got=%d err=%v", len(got), err)
	}
	got[0] = 1
	if key[0] != 0 || !ConstantTimeEqual(key, append([]byte(nil), key...)) || ConstantTimeEqual(key, []byte("x")) {
		t.Fatal("key copy or constant-time equality failed")
	}
}
