package session

import (
	"bytes"
	"encoding/json"
	"testing"
)

func TestTokenEntropyAndBootstrap(t *testing.T) {
	one, err := NewToken()
	if err != nil {
		t.Fatal(err)
	}
	two, err := NewToken()
	if err != nil {
		t.Fatal(err)
	}
	if len(one) < 43 || one == two {
		t.Fatalf("tokens are not independent enough: %d", len(one))
	}
	var b bytes.Buffer
	if err := WriteBootstrap(&b, Bootstrap{ProtocolVersion: "1", Port: 1234, Token: one}); err != nil {
		t.Fatal(err)
	}
	var got Bootstrap
	if err := json.Unmarshal(b.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.Token != one || got.Port != 1234 {
		t.Fatalf("unexpected bootstrap: %+v", got)
	}
}
