package main

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const testPackage = "example.invalid/backend/internal/cloud/database"

func writeProfile(t *testing.T, mode, body string) string {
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
			got, err := measure(profile, spec())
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
			if _, err := measure(profile, spec()); err == nil {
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
	got, err := measure(writeProfile(t, "set", body), spec())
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
	got, err := measure(writeProfile(t, "set", body), []packageSpec{{name: "other/package", dir: dir}})
	if err != nil {
		t.Fatal(err)
	}
	if got["other/package"].statements != 4 {
		t.Fatalf("absolute path was not attributed: %+v", got)
	}
	windowsBody := `C:\work\internal\cloud\database\config.go:1.1,1.2 3 1` + "\n"
	got, err = measure(writeProfile(t, "set", windowsBody), []packageSpec{{name: "C:/work/internal/cloud/database", dir: "C:/work/internal/cloud/database"}})
	if err != nil {
		t.Fatal(err)
	}
	if got["C:/work/internal/cloud/database"].statements != 3 {
		t.Fatalf("Windows path was not attributed: %+v", got)
	}
}

func TestMeasureDeduplicatesAndRejectsConflicts(t *testing.T) {
	body := testPackage + "/config.go:1.1,1.2 4 1\n" + testPackage + "/config.go:1.1,1.2 4 1\n"
	got, err := measure(writeProfile(t, "set", body), spec())
	if err != nil || got[testPackage].statements != 4 {
		t.Fatalf("duplicate set block handling failed: %+v %v", got, err)
	}
	conflict := testPackage + "/config.go:1.1,1.2 4 1\n" + testPackage + "/config.go:1.1,1.2 5 1\n"
	if _, err := measure(writeProfile(t, "set", conflict), spec()); err == nil {
		t.Fatal("expected conflicting duplicate error")
	}
	overlap := testPackage + "/config.go:1.1,2.2 4 1\n" + testPackage + "/config.go:2.1,3.2 4 1\n"
	if _, err := measure(writeProfile(t, "set", overlap), spec()); err == nil {
		t.Fatal("expected overlapping block error")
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
