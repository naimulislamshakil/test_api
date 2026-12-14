// Command coveragegate validates per-package statement coverage from a Go
// coverage profile. It deliberately does not accept combined averages.
package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

type packageSpec struct {
	name string
	dir  string
}

type packageCoverage struct {
	statements int
	covered    int
}

func main() {
	profile := flag.String("profile", "", "coverage profile path")
	threshold := flag.Int("threshold", 85, "minimum statement coverage percentage")
	var specs multiSpec
	flag.Var(&specs, "package", "required package in the form import/path=directory")
	flag.Parse()
	if *profile == "" || len(specs) == 0 || *threshold < 0 || *threshold > 100 {
		fmt.Fprintln(os.Stderr, "usage: coveragegate -profile FILE -threshold PERCENT -package import/path=directory [...]")
		os.Exit(2)
	}
	result, err := measure(*profile, specs)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if err := validate(result, specs, *threshold, os.Stdout, os.Stderr); err != nil {
		os.Exit(1)
	}
}

func validate(result map[string]packageCoverage, specs []packageSpec, threshold int, out, errOut io.Writer) error {
	failed := false
	for _, spec := range specs {
		coverage, ok := result[spec.name]
		if !ok || coverage.statements == 0 {
			fmt.Fprintf(errOut, "%s: missing coverage evidence\n", spec.name)
			failed = true
			continue
		}
		percent := float64(coverage.covered) * 100 / float64(coverage.statements)
		fmt.Fprintf(out, "%s: %.1f%% (required %d%%)\n", spec.name, percent, threshold)
		if coverage.covered*100 < threshold*coverage.statements {
			failed = true
		}
	}
	if failed {
		return fmt.Errorf("coverage threshold not met")
	}
	return nil
}

type multiSpec []packageSpec

func (m *multiSpec) String() string { return "" }
func (m *multiSpec) Set(value string) error {
	name, dir, ok := strings.Cut(value, "=")
	if !ok || name == "" || dir == "" {
		return fmt.Errorf("invalid package specification %q", value)
	}
	*m = append(*m, packageSpec{name: name, dir: filepath.Clean(dir)})
	return nil
}

func measure(profile string, specs []packageSpec) (map[string]packageCoverage, error) {
	file, err := os.Open(profile)
	if err != nil {
		return nil, fmt.Errorf("open coverage profile: %w", err)
	}
	defer file.Close()
	result := make(map[string]packageCoverage, len(specs))
	for _, spec := range specs {
		result[spec.name] = packageCoverage{}
	}
	scanner := bufio.NewScanner(file)
	first := true
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || (first && strings.HasPrefix(line, "mode:")) {
			first = false
			continue
		}
		first = false
		fields := strings.Fields(line)
		if len(fields) != 3 {
			return nil, fmt.Errorf("malformed coverage profile line %q", line)
		}
		separator := strings.LastIndex(fields[0], ":")
		if separator <= 0 {
			return nil, fmt.Errorf("malformed coverage profile location %q", fields[0])
		}
		filePart := fields[0][:separator]
		statements, err := strconv.Atoi(fields[1])
		if err != nil || statements < 0 {
			return nil, fmt.Errorf("malformed coverage statement count %q", fields[1])
		}
		hits, err := strconv.Atoi(fields[2])
		if err != nil || hits < 0 {
			return nil, fmt.Errorf("malformed coverage hit count %q", fields[2])
		}
		if statements == 0 {
			continue
		}
		for _, spec := range specs {
			if strings.HasPrefix(filepath.ToSlash(filePart), strings.TrimSuffix(spec.name, "/")+"/") {
				coverage := result[spec.name]
				coverage.statements += statements
				if hits > 0 {
					coverage.covered += statements
				}
				result[spec.name] = coverage
				continue
			}
			dir, err := filepath.Abs(spec.dir)
			if err != nil {
				return nil, fmt.Errorf("resolve package directory: %w", err)
			}
			path, err := filepath.Abs(filepath.FromSlash(filePart))
			if err != nil {
				return nil, fmt.Errorf("resolve coverage file: %w", err)
			}
			rel, err := filepath.Rel(dir, path)
			if err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
				coverage := result[spec.name]
				coverage.statements += statements
				if hits > 0 {
					coverage.covered += statements
				}
				result[spec.name] = coverage
			}
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read coverage profile: %w", err)
	}
	return result, nil
}
