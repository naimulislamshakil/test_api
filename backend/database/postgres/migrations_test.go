package postgres

import (
	"context"
	"testing"
)

func TestMigrationFunctionsRequirePool(t *testing.T) {
	if err := RunMigrations(context.Background(), nil, true); err == nil {
		t.Fatal("expected nil pool error")
	}
	if _, _, err := MigrationVersion(context.Background(), nil); err == nil {
		t.Fatal("expected nil pool error")
	}
}
