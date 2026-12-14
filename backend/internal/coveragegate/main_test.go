package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const testPackage = "example.invalid/backend/internal/cloud/database"

type testWriter interface {
	Helper()
	TempDir() string
	Fatal(...any)
}

func writeProfile(t testWriter, mode, body string) string {
	t.Helper()
	profile := filepath.Join(t.TempDir(), "coverage.out")
	if err := os.WriteFile(profile, []byte("mode: "+mode+"\n"+body), 0600); err != nil {
		t.Fatal(err)
	}
	return profile
}

func spec() []packageSpec { return []packageSpec{{name: testPackage, dir: "internal/cloud/database"}} }

func TestMeasureValidModes(t *testing.T) {
	for _, mode := range []string{"set", "count", "atomic"} {
		t.Run(mode, func(t *testing.T) {
			profile := writeProfile(t, mode, testPackage+"/config.go:1.1,1.2 10 1\n")
			got, err := measure(profile, profile, spec())
			if err != nil {
				t.Fatal(err)
			}
			if got[testPackage].statements != 10 || got[testPackage].covered != 10 {
				t.Fatalf("unexpected coverage: %+v", got[testPackage])
			}
		})
	}
}

func TestMeasureRejectsInvalidProfiles(t *testing.T) {
	cases := map[string]string{
		"missing header":      "example.go:1.1,1.2 1 1\n",
		"unsupported mode":    "mode: bogus\nexample.go:1.1,1.2 1 1\n",
		"duplicate header":    "mode: set\nmode: set\nexample.go:1.1,1.2 1 1\n",
		"malformed location":  "example.go:1.1 1 1\n",
		"reversed range":      testPackage + "/config.go:2.2,1.1 1 1\n",
		"zero line":           testPackage + "/config.go:0.1,1.1 1 1\n",
		"negative statements": testPackage + "/config.go:1.1,1.2 -1 1\n",
		"negative executions": testPackage + "/config.go:1.1,1.2 1 -1\n",
		"set count":           testPackage + "/config.go:1.1,1.2 1 2\n",
		"overflow statements": testPackage + "/config.go:1.1,1.2 18446744073709551616 1\n",
		"empty profile":       "",
	}
	for name, content := range cases {
		t.Run(name, func(t *testing.T) {
			profile := filepath.Join(t.TempDir(), "coverage.out")
			if strings.HasPrefix(content, "mode:") || content == "" {
				if err := os.WriteFile(profile, []byte(content), 0600); err != nil {
					t.Fatal(err)
				}
			} else {
				if err := os.WriteFile(profile, []byte("mode: set\n"+content), 0600); err != nil {
					t.Fatal(err)
				}
			}
			if _, err := measure(profile, profile, spec()); err == nil {
				t.Fatal("expected invalid profile error")
			}
		})
	}
}

func TestMeasureExactPackageAttribution(t *testing.T) {
	body := strings.Join([]string{
		testPackage + "/config.go:1.1,1.2 2 1",
		testPackage + "/generated/db.go:1.1,1.2 100 1",
		"example.invalid/backend/internal/cloud/database-extra/file.go:1.1,1.2 50 1",
		"example.invalid/backend/internal/other/file.go:1.1,1.2 25 1",
	}, "\n") + "\n"
	profile := writeProfile(t, "set", body)
	got, err := measure(profile, profile, spec())
	if err != nil {
		t.Fatal(err)
	}
	if got[testPackage].statements != 2 || got[testPackage].covered != 2 {
		t.Fatalf("nested or similar package was attributed: %+v", got[testPackage])
	}
}

func TestMeasureSupportsAbsoluteAndWindowsStylePaths(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "internal", "cloud", "database")
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	body := filepath.ToSlash(filepath.Join(dir, "config.go")) + ":1.1,1.2 4 1\n"
	profile := writeProfile(t, "set", body)
	got, err := measure(profile, profile, []packageSpec{{name: "other/package", dir: dir}})
	if err != nil {
		t.Fatal(err)
	}
	if got["other/package"].statements != 4 {
		t.Fatalf("absolute path was not attributed: %+v", got)
	}
	windowsBody := `C:\work\internal\cloud\database\config.go:1.1,1.2 3 1` + "\n"
	profile = writeProfile(t, "set", windowsBody)
	got, err = measure(profile, profile, []packageSpec{{name: "C:/work/internal/cloud/database", dir: "C:/work/internal/cloud/database"}})
	if err != nil {
		t.Fatal(err)
	}
	if got["C:/work/internal/cloud/database"].statements != 3 {
		t.Fatalf("Windows path was not attributed: %+v", got)
	}
}

func TestMeasureDeduplicatesAndRejectsConflicts(t *testing.T) {
	body := testPackage + "/config.go:1.1,1.2 4 1\n" + testPackage + "/config.go:1.1,1.2 4 1\n"
	profile := writeProfile(t, "set", body)
	got, err := measure(profile, profile, spec())
	if err != nil || got[testPackage].statements != 4 {
		t.Fatalf("duplicate set block handling failed: %+v %v", got, err)
	}
	conflict := testPackage + "/config.go:1.1,1.2 4 1\n" + testPackage + "/config.go:1.1,1.2 5 1\n"
	profile = writeProfile(t, "set", conflict)
	if _, err := measure(profile, profile, spec()); err == nil {
		t.Fatal("expected conflicting duplicate error")
	}
	overlap := testPackage + "/config.go:1.1,2.2 4 1\n" + testPackage + "/config.go:2.1,3.2 4 1\n"
	profile = writeProfile(t, "set", overlap)
	if _, err := measure(profile, profile, spec()); err == nil {
		t.Fatal("expected overlapping block error")
	}
}

func TestDuplicateAggregationIsOrderIndependentAcrossModes(t *testing.T) {
	for _, mode := range []string{"set", "count", "atomic"} {
		t.Run(mode, func(t *testing.T) {
			inventory := writeProfile(t, mode, testPackage+"/config.go:1.1,1.2 10 0\n")
			for name, body := range map[string]string{
				"uncovered-then-covered": testPackage + "/config.go:1.1,1.2 10 0\n" + testPackage + "/config.go:1.1,1.2 10 1\n",
				"covered-then-uncovered": testPackage + "/config.go:1.1,1.2 10 1\n" + testPackage + "/config.go:1.1,1.2 10 0\n",
				"multiple-covered":       testPackage + "/config.go:1.1,1.2 10 1\n" + testPackage + "/config.go:1.1,1.2 10 1\n",
				"multiple-uncovered":     testPackage + "/config.go:1.1,1.2 10 0\n" + testPackage + "/config.go:2.1,2.2 10 0\n",
			} {
				candidate := writeProfile(t, mode, body)
				if name == "multiple-uncovered" { // This case intentionally contains two unique uncovered blocks.
					caseInventory := writeProfile(t, mode, testPackage+"/config.go:1.1,1.2 10 0\n"+testPackage+"/config.go:2.1,2.2 10 0\n")
					got, err := measure(candidate, caseInventory, spec())
					if err != nil || got[testPackage].covered != 0 || got[testPackage].statements != 20 {
						t.Fatalf("got=%+v err=%v", got, err)
					}
					continue
				}
				got, err := measure(candidate, inventory, spec())
				if err != nil {
					t.Fatal(err)
				}
				if got[testPackage].statements != 10 || got[testPackage].covered != 10 {
					t.Fatalf("%s got=%+v", name, got[testPackage])
				}
			}
		})
	}
}

func TestMeasureRequiresCompleteIndependentInventory(t *testing.T) {
	inventory := writeProfile(t, "set", testPackage+"/config.go:1.1,1.2 2 0\n"+testPackage+"/config.go:2.1,2.2 2 0\n")
	partial := writeProfile(t, "set", testPackage+"/config.go:1.1,1.2 2 1\n")
	if _, err := measure(partial, inventory, spec()); err == nil {
		t.Fatal("truncated profile unexpectedly passed")
	}
	unexpected := writeProfile(t, "set", testPackage+"/config.go:1.1,1.2 2 1\n"+testPackage+"/config.go:2.1,2.2 2 0\n"+testPackage+"/config.go:3.1,3.2 2 1\n")
	if _, err := measure(unexpected, inventory, spec()); err == nil {
		t.Fatal("unexpected block unexpectedly passed")
	}
	mismatch := writeProfile(t, "set", testPackage+"/config.go:1.1,1.2 3 1\n"+testPackage+"/config.go:2.1,2.2 2 0\n")
	if _, err := measure(mismatch, inventory, spec()); err == nil {
		t.Fatal("statement mismatch unexpectedly passed")
	}
}

func TestNestedPackageOwnershipIsSpecificationOrderIndependent(t *testing.T) {
	parent := packageSpec{name: "example.invalid/backend/internal/cloud", dir: "internal/cloud"}
	nested := packageSpec{name: testPackage, dir: "internal/cloud/database"}
	body := "example.invalid/backend/internal/cloud/database/config.go:1.1,1.2 2 1\nexample.invalid/backend/internal/cloud/server.go:1.1,1.2 3 1\n"
	profile := writeProfile(t, "set", body)
	for _, specs := range [][]packageSpec{{parent, nested}, {nested, parent}} {
		got, err := measure(profile, profile, specs)
		if err != nil {
			t.Fatal(err)
		}
		if got[nested.name].statements != 2 || got[parent.name].statements != 3 {
			t.Fatalf("ownership depends on order: %+v", got)
		}
	}
}

func TestEquivalentSourceAliasesDeduplicate(t *testing.T) {
	inventory := writeProfile(t, "set", testPackage+"/config.go:1.1,1.2 4 0\n")
	candidate := writeProfile(t, "set", testPackage+"/config.go:1.1,1.2 4 0\ninternal/cloud/database/config.go:1.1,1.2 4 1\n")
	got, err := measure(candidate, inventory, spec())
	if err != nil {
		t.Fatal(err)
	}
	if got[testPackage].statements != 4 || got[testPackage].covered != 4 {
		t.Fatalf("aliases were counted incorrectly: %+v", got[testPackage])
	}
}

func TestMeasureRejectsExecutionAndStatementOverflow(t *testing.T) {
	overflowExecution := testPackage + "/config.go:1.1,1.2 1 18446744073709551615\n" + testPackage + "/config.go:1.1,1.2 1 1\n"
	profile := writeProfile(t, "count", overflowExecution)
	if _, err := measure(profile, profile, spec()); err == nil {
		t.Fatal("expected execution overflow")
	}
	overflowStatements := testPackage + "/config.go:1.1,1.2 18446744073709551615 0\n" + testPackage + "/config.go:2.1,2.2 1 0\n"
	profile = writeProfile(t, "count", overflowStatements)
	if _, err := measure(profile, profile, spec()); err == nil {
		t.Fatal("expected statement overflow")
	}
}

func TestMeasurePreservesLegitimateZeroStatementBlocks(t *testing.T) {
	body := testPackage + "/config.go:1.1,1.2 0 0\n" + testPackage + "/config.go:2.1,2.2 2 1\n"
	profile := writeProfile(t, "set", body)
	got, err := measure(profile, profile, spec())
	if err != nil {
		t.Fatal(err)
	}
	if got[testPackage].statements != 2 || got[testPackage].covered != 2 {
		t.Fatalf("zero-statement block changed totals: %+v", got[testPackage])
	}
}

func BenchmarkMeasureCoverage(b *testing.B) {
	for _, size := range []int{1000, 10000, 100000} {
		b.Run(fmt.Sprintf("blocks-%d", size), func(b *testing.B) { benchmarkProfile(b, size, false, false) })
	}
	b.Run("duplicate-heavy-10000", func(b *testing.B) { benchmarkProfile(b, 10000, true, false) })
	b.Run("multiple-packages-10000", func(b *testing.B) { benchmarkProfile(b, 10000, false, true) })
}

func benchmarkProfile(b *testing.B, size int, duplicates, multiplePackages bool) {
	b.Helper()
	var body, inventoryBody strings.Builder
	for i := 1; i <= size; i++ {
		pkg := testPackage
		if multiplePackages && i%2 == 0 {
			pkg = "example.invalid/backend/internal/cloud/config"
		}
		line := fmt.Sprintf("%s/config.go:%d.1,%d.2 1 1\n", pkg, i, i)
		body.WriteString(line)
		inventoryBody.WriteString(strings.Replace(line, " 1\n", " 0\n", 1))
		if duplicates {
			body.WriteString(line)
		}
	}
	profile := writeProfile(b, "count", body.String())
	inventory := writeProfile(b, "count", inventoryBody.String())
	specs := spec()
	if multiplePackages {
		specs = append(specs, packageSpec{name: "example.invalid/backend/internal/cloud/config", dir: "internal/cloud/config"})
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := measure(profile, inventory, specs); err != nil {
			b.Fatal(err)
		}
	}
}

func TestValidateThresholdUsesExactRatio(t *testing.T) {
	specs := spec()
	cases := map[string]struct {
		coverage packageCoverage
		wantErr  bool
	}{
		"below": {packageCoverage{10000, 8499}, true},
		"exact": {packageCoverage{100, 85}, false},
		"above": {packageCoverage{100, 86}, false},
		"zero":  {packageCoverage{100, 0}, true},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			err := validate(map[string]packageCoverage{testPackage: tc.coverage}, specs, 85, io.Discard, io.Discard)
			if (err != nil) != tc.wantErr {
				t.Fatalf("err=%v wantErr=%v", err, tc.wantErr)
			}
		})
	}
	if err := validate(map[string]packageCoverage{}, specs, 85, io.Discard, io.Discard); err == nil {
		t.Fatal("missing package evidence unexpectedly passed")
	}
	if err := validate(map[string]packageCoverage{testPackage: {100, 100}}, append(specs, packageSpec{name: "missing/package", dir: "missing"}), 85, io.Discard, io.Discard); err == nil {
		t.Fatal("one missing package unexpectedly passed")
	}
}

func TestPackageSpecificationValidation(t *testing.T) {
	var specs multiSpec
	for _, value := range []string{"missing-separator", "../escape=dir", "name=", "name=dir", "name=other"} {
		if value == "name=dir" {
			if err := specs.Set(value); err != nil {
				t.Fatal(err)
			}
			continue
		}
		if value == "name=other" {
			if err := specs.Set(value); err == nil {
				t.Fatal("expected duplicate package rejection")
			}
			continue
		}
		if err := specs.Set(value); err == nil {
			t.Fatalf("expected invalid specification for %q", value)
		}
	}
}
