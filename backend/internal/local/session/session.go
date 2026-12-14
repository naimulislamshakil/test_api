package session

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"time"
)

const EntropyBytes = 32

type Bootstrap struct {
	ProtocolVersion string `json:"protocol_version"`
	Port            int    `json:"port"`
	Token           string `json:"token"`
}

func NewToken() (string, error) {
	b := make([]byte, EntropyBytes)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("generate session token: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}
func ValidateBootstrap(b Bootstrap) error {
	if b.ProtocolVersion != "1" {
		return fmt.Errorf("unsupported bootstrap protocol")
	}
	if b.Port < 1 || b.Port > 65535 {
		return fmt.Errorf("invalid bootstrap port")
	}
	raw, err := base64.RawURLEncoding.DecodeString(b.Token)
	if err != nil || len(raw) != EntropyBytes || base64.RawURLEncoding.EncodeToString(raw) != b.Token {
		return fmt.Errorf("invalid bootstrap token")
	}
	return nil
}
func ValidateBootstrapTransport(w io.Writer) error {
	if file, ok := w.(*os.File); ok {
		info, err := file.Stat()
		if err != nil {
			return fmt.Errorf("inspect bootstrap transport: %w", err)
		}
		if info.Mode()&os.ModeCharDevice != 0 || info.Mode()&os.ModeNamedPipe == 0 {
			return fmt.Errorf("bootstrap transport must be a pipe, not an interactive terminal")
		}
	}
	return nil
}
func WriteBootstrap(w io.Writer, b Bootstrap) error {
	return WriteBootstrapWithTimeout(w, b, 2*time.Second)
}
func WriteBootstrapWithTimeout(w io.Writer, b Bootstrap, timeout time.Duration) error {
	if err := ValidateBootstrap(b); err != nil {
		return err
	}
	if err := ValidateBootstrapTransport(w); err != nil {
		return err
	}
	if timeout <= 0 {
		return fmt.Errorf("bootstrap timeout must be positive")
	}
	message, err := json.Marshal(b)
	if err != nil {
		return fmt.Errorf("encode bootstrap: %w", err)
	}
	message = append(message, '\n')
	if len(message) > 512 {
		return fmt.Errorf("bootstrap message exceeds limit")
	}
	result := make(chan error, 1)
	go func() {
		n, err := w.Write(message)
		if err == nil && n != len(message) {
			err = io.ErrShortWrite
		}
		result <- err
	}()
	select {
	case err := <-result:
		if err != nil {
			return fmt.Errorf("write bootstrap: %w", err)
		}
		return nil
	case <-time.After(timeout):
		return fmt.Errorf("bootstrap transport timed out")
	}
}
func IsInteractive(w io.Writer) bool {
	file, ok := w.(*os.File)
	if !ok {
		return false
	}
	info, err := file.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}
