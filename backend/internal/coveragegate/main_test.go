package main

import (
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestMeasureGroupsStatementsByPackage(t *testing.T) {
	dir := t.TempDir()
	packageDir := filepath.Join(dir, "pkg")
	if err := os.Mkdir(packageDir, 0700); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(packageDir, "sample.go")
	profile := filepath.Join(dir, "coverage.out")
	if err := os.WriteFile(profile, []byte("mode: set\n"+file+":1.1,1.2 2 1\n"+file+":2.1,2.2 3 0\n"), 0600); err != nil {
		t.Fatal(err)
	}
	got, err := measure(profile, []packageSpec{{name: "example/pkg", dir: packageDir}})
	if err != nil {
		t.Fatal(err)
	}
	if got["example/pkg"].statements != 5 || got["example/pkg"].covered != 2 {
		t.Fatalf("unexpected coverage: %+v", got["example/pkg"])
	}
}

func TestMeasureRejectsMalformedProfile(t *testing.T) {
	profile := filepath.Join(t.TempDir(), "coverage.out")
	if err := os.WriteFile(profile, []byte("mode: set\nnot-a-profile\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := measure(profile, []packageSpec{{name: "example/pkg", dir: t.TempDir()}}); err == nil {
		t.Fatal("expected malformed profile error")
	}
}

func TestPackageSpecRejectsMalformedValue(t *testing.T) {
	var specs multiSpec
	if err := specs.Set("missing-separator"); err == nil {
		t.Fatal("expected malformed package specification error")
	}
}

func TestValidateCoverageThresholdBoundaries(t *testing.T) {
	spec := []packageSpec{{name: "example/pkg"}}
	for name, coverage := range map[string]packageCoverage{
		"below": {statements: 10, covered: 8},
		"exact": {statements: 10, covered: 9},
		"above": {statements: 10, covered: 10},
	} {
		t.Run(name, func(t *testing.T) {
			wantErr := name == "below"
			err := validate(map[string]packageCoverage{"example/pkg": coverage}, spec, 90, io.Discard, io.Discard)
			if (err != nil) != wantErr {
				t.Fatalf("err=%v wantErr=%v", err, wantErr)
			}
		})
	}
}

func TestValidateCoverageRequiresEveryPackage(t *testing.T) {
	err := validate(map[string]packageCoverage{}, []packageSpec{{name: "example/missing"}}, 85, io.Discard, io.Discard)
	if err == nil {
		t.Fatal("expected missing-package error")
	}
}
