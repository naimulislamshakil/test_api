package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

const metadataPackage = "example.invalid/api-testing-platform/backend/internal/coveragegate"

func TestMetadataBindsInventoryAndBuildConfiguration(t *testing.T) {
	profile := writeProfile(t, "set", metadataPackage+"/main.go:1.1,1.2 1 0\n")
	metadata := filepath.Join(t.TempDir(), "coverage.json")
	specs := []packageSpec{{name: metadataPackage, dir: "internal/coveragegate"}}
	if err := writeMetadata(metadata, profile, "", "", specs); err != nil {
		t.Fatal(err)
	}
	if err := validateMetadata(metadata, profile, "", "", specs); err != nil {
		t.Fatal(err)
	}

	data, err := os.ReadFile(metadata)
	if err != nil {
		t.Fatal(err)
	}
	var document coverageMetadata
	if err := json.Unmarshal(data, &document); err != nil {
		t.Fatal(err)
	}
	document.InventoryDigest = "stale"
	stale, err := json.Marshal(document)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(metadata, stale, 0600); err != nil {
		t.Fatal(err)
	}
	if err := validateMetadata(metadata, profile, "", "", specs); err == nil {
		t.Fatal("stale inventory metadata unexpectedly passed")
	}
}

func TestMetadataRejectsBuildConfigurationMismatch(t *testing.T) {
	profile := writeProfile(t, "set", metadataPackage+"/main.go:1.1,1.2 1 0\n")
	metadata := filepath.Join(t.TempDir(), "coverage.json")
	specs := []packageSpec{{name: metadataPackage, dir: "internal/coveragegate"}}
	if err := writeMetadata(metadata, profile, "", "", specs); err != nil {
		t.Fatal(err)
	}
	if err := validateMetadata(metadata, profile, "sqlcipher", "", specs); err == nil {
		t.Fatal("build-tag mismatch unexpectedly passed")
	}
	if err := validateMetadata(metadata, profile, "", "example.invalid/other", specs); err == nil {
		t.Fatal("coverpkg mismatch unexpectedly passed")
	}
}
