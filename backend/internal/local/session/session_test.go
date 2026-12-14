package session

import (
	"bufio"
	"bytes"
	"encoding/json"
	"os"
	"testing"
	"time"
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
func TestBootstrapValidationRejectsUnsafeValues(t *testing.T) {
	token, err := NewToken()
	if err != nil {
		t.Fatal(err)
	}
	if err := ValidateBootstrap(Bootstrap{ProtocolVersion: "2", Port: 1, Token: token}); err == nil {
		t.Fatal("expected protocol rejection")
	}
	if err := ValidateBootstrap(Bootstrap{ProtocolVersion: "1", Port: 0, Token: token}); err == nil {
		t.Fatal("expected port rejection")
	}
	if err := ValidateBootstrap(Bootstrap{ProtocolVersion: "1", Port: 1, Token: "not-a-token"}); err == nil {
		t.Fatal("expected token rejection")
	}
}

type blockingWriter struct{ release chan struct{} }

func (w *blockingWriter) Write([]byte) (int, error) { <-w.release; return 0, nil }
func TestBootstrapTimeoutFailsBoundedly(t *testing.T) {
	token, err := NewToken()
	if err != nil {
		t.Fatal(err)
	}
	w := &blockingWriter{release: make(chan struct{})}
	if err := WriteBootstrapWithTimeout(w, Bootstrap{ProtocolVersion: "1", Port: 1, Token: token}, 5*time.Millisecond); err == nil {
		t.Fatal("expected timeout")
	}
	close(w.release)
}

func TestBootstrapWritesOneBoundedPipeMessage(t *testing.T) {
	token, err := NewToken()
	if err != nil {
		t.Fatal(err)
	}
	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	defer writer.Close()
	done := make(chan error, 1)
	go func() {
		done <- WriteBootstrapWithTimeout(writer, Bootstrap{ProtocolVersion: "1", Port: 49152, Token: token}, time.Second)
	}()
	data, err := bufio.NewReader(reader).ReadBytes('\n')
	if err != nil {
		t.Fatal(err)
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if len(data) > 512 || data[len(data)-1] != '\n' {
		t.Fatalf("invalid bootstrap framing: %q", data)
	}
}
