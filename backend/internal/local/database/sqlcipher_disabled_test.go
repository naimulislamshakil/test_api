//go:build !sqlcipher

package database

import (
	"context"
	"testing"
)

func TestDisabledSQLCipherBuildFailsClosedWhenEnabled(t *testing.T) {
	if _, err := Open(context.Background(), Config{Enabled: true}, nil); err != ErrSQLCipherUnavailable {
		t.Fatalf("err=%v", err)
	}
	if db, err := Open(context.Background(), Config{}, nil); err != nil || db != nil {
		t.Fatalf("disabled open db=%v err=%v", db, err)
	}
}
