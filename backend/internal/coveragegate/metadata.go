package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
)

const metadataSchema = "coverage-inventory/v1"

type coverageMetadata struct {
	Schema          string   `json:"schema"`
	SourceRevision  string   `json:"source_revision"`
	SourceDigest    string   `json:"source_digest"`
	GoVersion       string   `json:"go_version"`
	GOOS            string   `json:"goos"`
	GOARCH          string   `json:"goarch"`
	CGOEnabled      string   `json:"cgo_enabled"`
	BuildTags       string   `json:"build_tags"`
	CoverageMode    string   `json:"coverage_mode"`
	Packages        []string `json:"packages"`
	CoverPkg        string   `json:"coverpkg"`
	Module          string   `json:"module"`
	InventoryDigest string   `json:"inventory_digest"`
}

type goPackageMetadata struct {
	ImportPath      string
	Dir             string
	CompiledGoFiles []string
}

type goEnvMetadata struct {
	GOVERSION   string `json:"GOVERSION"`
	GOOS        string `json:"GOOS"`
	GOARCH      string `json:"GOARCH"`
	CGO_ENABLED string `json:"CGO_ENABLED"`
}

func writeMetadata(filename, inventory, tags, coverpkg string, specs []packageSpec) error {
	if err := validateSpecs(specs); err != nil {
		return err
	}
	parsed, err := parseProfile(inventory, specs)
	if err != nil {
		return fmt.Errorf("inventory: %w", err)
	}
	env, err := goEnv()
	if err != nil {
		return err
	}
	packages, module, sourceDigest, err := sourceMetadata(tags, coverpkg, specs)
	if err != nil {
		return err
	}
	revision := gitRevision()
	inventoryDigest, err := fileDigest(inventory)
	if err != nil {
		return fmt.Errorf("inventory digest: %w", err)
	}
	metadata := coverageMetadata{
		Schema: metadataSchema, SourceRevision: revision, SourceDigest: sourceDigest,
		GoVersion: env.GOVERSION, GOOS: env.GOOS, GOARCH: env.GOARCH, CGOEnabled: env.CGO_ENABLED,
		BuildTags: tags, CoverageMode: parsed.mode, CoverPkg: coverpkg, Module: module,
		InventoryDigest: inventoryDigest,
	}
	for _, spec := range specs {
		metadata.Packages = append(metadata.Packages, spec.name)
	}
	data, err := json.MarshalIndent(metadata, "", "  ")
	if err != nil {
		return fmt.Errorf("encode coverage metadata: %w", err)
	}
	data = append(data, '\n')
	if err := os.WriteFile(filename, data, 0600); err != nil {
		return fmt.Errorf("write coverage metadata: %w", err)
	}
	_ = packages
	return nil
}

func validateMetadata(filename, inventory, tags, coverpkg string, specs []packageSpec) error {
	data, err := os.ReadFile(filename)
	if err != nil {
		return fmt.Errorf("read coverage metadata: %w", err)
	}
	var metadata coverageMetadata
	if err := json.Unmarshal(data, &metadata); err != nil {
		return fmt.Errorf("decode coverage metadata: %w", err)
	}
	if metadata.Schema != metadataSchema || metadata.SourceRevision == "" || metadata.SourceDigest == "" || metadata.GoVersion == "" || metadata.GOOS == "" || metadata.GOARCH == "" || metadata.CGOEnabled == "" || metadata.CoverageMode == "" || metadata.Module == "" || metadata.InventoryDigest == "" {
		return errors.New("coverage metadata is incomplete")
	}
	if len(metadata.Packages) != len(specs) {
		return errors.New("coverage metadata package inventory does not match requested packages")
	}
	for i, spec := range specs {
		if metadata.Packages[i] != spec.name {
			return errors.New("coverage metadata package inventory does not match requested packages")
		}
	}
	actualInventoryDigest, err := fileDigest(inventory)
	if err != nil {
		return fmt.Errorf("inventory digest: %w", err)
	}
	if metadata.InventoryDigest != actualInventoryDigest {
		return errors.New("coverage inventory digest does not match metadata")
	}
	env, err := goEnv()
	if err != nil {
		return err
	}
	if metadata.GoVersion != env.GOVERSION || metadata.GOOS != env.GOOS || metadata.GOARCH != env.GOARCH || metadata.CGOEnabled != env.CGO_ENABLED {
		return errors.New("coverage metadata toolchain or platform does not match")
	}
	if metadata.BuildTags != tags || metadata.CoverPkg != coverpkg {
		return errors.New("coverage metadata build configuration does not match")
	}
	packages, module, sourceDigest, err := sourceMetadata(tags, coverpkg, specs)
	if err != nil {
		return err
	}
	_ = packages
	if metadata.Module != module || metadata.SourceDigest != sourceDigest {
		return errors.New("coverage metadata source inventory does not match")
	}
	if revision := gitRevision(); revision != "" && metadata.SourceRevision != revision {
		return errors.New("coverage metadata source revision does not match")
	}
	parsed, err := parseProfile(inventory, specs)
	if err != nil {
		return fmt.Errorf("inventory: %w", err)
	}
	if metadata.CoverageMode != parsed.mode {
		return errors.New("coverage metadata mode does not match inventory")
	}
	return nil
}

func goEnv() (goEnvMetadata, error) {
	command := exec.Command("go", "env", "-json", "GOVERSION", "GOOS", "GOARCH", "CGO_ENABLED")
	if root, err := findModuleRoot(); err == nil {
		command.Dir = root
	}
	output, err := command.Output()
	if err != nil {
		return goEnvMetadata{}, fmt.Errorf("read Go environment: %w", err)
	}
	var env goEnvMetadata
	if err := json.Unmarshal(output, &env); err != nil {
		return goEnvMetadata{}, fmt.Errorf("decode Go environment: %w", err)
	}
	return env, nil
}

func sourceMetadata(tags, coverpkg string, specs []packageSpec) ([]goPackageMetadata, string, string, error) {
	root, err := findModuleRoot()
	if err != nil {
		return nil, "", "", err
	}
	args := []string{"list", "-compiled", "-json"}
	if tags != "" {
		args = append(args, "-tags", tags)
	}
	if coverpkg != "" {
		for _, packagePath := range strings.Split(coverpkg, ",") {
			if strings.TrimSpace(packagePath) == "" {
				return nil, "", "", errors.New("coverpkg contains an empty package")
			}
			args = append(args, strings.TrimSpace(packagePath))
		}
	} else {
		for _, spec := range specs {
			args = append(args, "./"+filepath.ToSlash(spec.dir))
		}
	}
	command := exec.Command("go", args...)
	command.Dir = root
	output, err := command.Output()
	if err != nil {
		return nil, "", "", fmt.Errorf("inspect Go package metadata: %w", err)
	}
	decoder := json.NewDecoder(strings.NewReader(string(output)))
	var packages []goPackageMetadata
	for decoder.More() {
		var pkg goPackageMetadata
		if err := decoder.Decode(&pkg); err != nil {
			return nil, "", "", fmt.Errorf("decode Go package metadata: %w", err)
		}
		packages = append(packages, pkg)
	}
	moduleCommand := exec.Command("go", "list", "-m", "-f", "{{.Path}}")
	moduleCommand.Dir = root
	moduleOutput, err := moduleCommand.Output()
	if err != nil {
		return nil, "", "", fmt.Errorf("inspect Go module metadata: %w", err)
	}
	module := strings.TrimSpace(string(moduleOutput))
	if module == "" {
		return nil, "", "", errors.New("Go module identity is empty")
	}
	entries := make([]string, 0)
	for _, pkg := range packages {
		if pkg.ImportPath == "" || pkg.Dir == "" || len(pkg.CompiledGoFiles) == 0 {
			return nil, "", "", fmt.Errorf("package %q has incomplete source metadata", pkg.ImportPath)
		}
		files := append([]string(nil), pkg.CompiledGoFiles...)
		sort.Strings(files)
		for _, source := range files {
			if !filepath.IsAbs(source) {
				source = filepath.Join(pkg.Dir, source)
			}
			data, err := os.ReadFile(source)
			if err != nil {
				return nil, "", "", fmt.Errorf("read instrumented source %q: %w", source, err)
			}
			hash := sha256.Sum256(data)
			entries = append(entries, pkg.ImportPath+"\x00"+canonicalPath(source)+"\x00"+hex.EncodeToString(hash[:]))
		}
	}
	sort.Strings(entries)
	hash := sha256.Sum256([]byte(strings.Join(entries, "\n")))
	return packages, module, hex.EncodeToString(hash[:]), nil
}

func fileDigest(filename string) (string, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return "", err
	}
	hash := sha256.Sum256(data)
	return hex.EncodeToString(hash[:]), nil
}

func gitRevision() string {
	command := exec.Command("git", "rev-parse", "HEAD")
	if root, err := findModuleRoot(); err == nil {
		command.Dir = root
	}
	output, err := command.Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(output))
}

func findModuleRoot() (string, error) {
	directory, err := os.Getwd()
	if err != nil {
		return "", fmt.Errorf("find module root: %w", err)
	}
	for {
		if _, err := os.Stat(filepath.Join(directory, "go.mod")); err == nil {
			return directory, nil
		}
		parent := filepath.Dir(directory)
		if parent == directory {
			return "", errors.New("Go module root not found")
		}
		directory = parent
	}
}
