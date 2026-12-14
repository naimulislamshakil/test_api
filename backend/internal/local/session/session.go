package session

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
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
func WriteBootstrap(w io.Writer, b Bootstrap) error { enc := json.NewEncoder(w); return enc.Encode(b) }
