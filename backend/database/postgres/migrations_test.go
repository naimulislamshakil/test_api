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

func TestInterpretMigrationMetadata(t *testing.T) {
	tests := map[string]struct {
		metadata []migrationMetadata
		version  int
		dirty    bool
		wantErr  bool
	}{
		"clean":     {metadata: []migrationMetadata{{version: 3}}, version: 3},
		"dirty":     {metadata: []migrationMetadata{{version: 3, dirty: true}}, version: 3, dirty: true},
		"empty":     {wantErr: true},
		"duplicate": {metadata: []migrationMetadata{{version: 1}, {version: 2}}, wantErr: true},
		"negative":  {metadata: []migrationMetadata{{version: -1}}, wantErr: true},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			version, dirty, err := interpretMigrationMetadata(test.metadata)
			if (err != nil) != test.wantErr {
				t.Fatalf("version=%d dirty=%v err=%v", version, dirty, err)
			}
			if !test.wantErr && (version != test.version || dirty != test.dirty) {
				t.Fatalf("version=%d dirty=%v", version, dirty)
			}
		})
	}
}
