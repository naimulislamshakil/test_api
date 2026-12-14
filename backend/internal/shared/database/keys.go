// Package database contains shared database safety boundaries.
package database

import (
	"context"
	"crypto/subtle"
	"errors"
)

var (
	ErrKeyUnavailable = errors.New("database encryption key unavailable")
	ErrKeyInvalid     = errors.New("database encryption key invalid")
)

type KeyProvider interface {
	Key(context.Context) ([]byte, error)
}

type StaticTestKey []byte

func (k StaticTestKey) Key(context.Context) ([]byte, error) {
	if len(k) != 32 {
		return nil, ErrKeyInvalid
	}
	out := append([]byte(nil), k...)
	return out, nil
}

func ConstantTimeEqual(a, b []byte) bool {
	return len(a) == len(b) && subtle.ConstantTimeCompare(a, b) == 1
}
