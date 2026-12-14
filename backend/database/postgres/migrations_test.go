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

func TestExpectedMigrationVersionComesFromEmbeddedSource(t *testing.T) {
	version, err := ExpectedMigrationVersion()
	if err != nil || version != 1 {
		t.Fatalf("version=%d err=%v", version, err)
	}
}
