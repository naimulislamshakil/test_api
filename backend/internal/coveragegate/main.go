// Command coveragegate validates per-package statement coverage from a Go
// coverage profile. It deliberately does not accept combined averages.
package main

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"io"
	"math/big"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"
)

const maxCoverageLine = 1024 * 1024

type packageSpec struct{ name, dir string }
type packageCoverage struct{ statements, covered uint64 }
type coverageBlock struct {
	file                   string
	startLine, startColumn int
	endLine, endColumn     int
	statements, executions uint64
}
type multiSpec []packageSpec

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

func (m *multiSpec) String() string { return "" }
func (m *multiSpec) Set(value string) error {
	name, dir, ok := strings.Cut(value, "=")
	if !ok || !validPackageName(name) || strings.TrimSpace(dir) == "" {
		return fmt.Errorf("invalid package specification %q", value)
	}
	for _, existing := range *m {
		if existing.name == name {
			return fmt.Errorf("duplicate package specification %q", name)
		}
	}
	*m = append(*m, packageSpec{name: name, dir: filepath.Clean(dir)})
	return nil
}

func validPackageName(name string) bool {
	return name != "" && name == path.Clean(name) && !strings.HasPrefix(name, "/") && !strings.Contains(name, "\\") && !strings.Contains(name, "//") && name != "." && name != ".." && !strings.HasPrefix(name, "../")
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
		fmt.Fprintf(out, "%s: %.1f%% (%d/%d statements; required %d%%)\n", spec.name, float64(coverage.covered)*100/float64(coverage.statements), coverage.covered, coverage.statements, threshold)
		actual := new(big.Rat).SetFrac(new(big.Int).SetUint64(coverage.covered), new(big.Int).SetUint64(coverage.statements))
		if actual.Cmp(new(big.Rat).SetFrac64(int64(threshold), 100)) < 0 {
			failed = true
		}
	}
	if failed {
		return errors.New("coverage threshold not met")
	}
	return nil
}

func measure(profile string, specs []packageSpec) (map[string]packageCoverage, error) {
	if err := validateSpecs(specs); err != nil {
		return nil, err
	}
	file, err := os.Open(profile)
	if err != nil {
		return nil, fmt.Errorf("open coverage profile: %w", err)
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 4096), maxCoverageLine)
	mode, err := readMode(scanner)
	if err != nil {
		return nil, err
	}
	result := make(map[string]packageCoverage, len(specs))
	for _, spec := range specs {
		result[spec.name] = packageCoverage{}
	}
	blocks := make(map[string]coverageBlock)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		if strings.HasPrefix(line, "mode:") {
			return nil, errors.New("coverage header must appear exactly once at the beginning")
		}
		block, err := parseBlock(line, mode)
		if err != nil {
			return nil, err
		}
		owner, err := owningPackage(block.file, specs)
		if err != nil {
			return nil, err
		}
		if owner == "" {
			continue
		}
		key := blockKey(block)
		if previous, exists := blocks[key]; exists {
			if previous.statements != block.statements {
				return nil, fmt.Errorf("conflicting duplicate coverage block %q", key)
			}
			if mode == "set" {
				if block.executions > previous.executions {
					previous.executions = block.executions
				}
			} else if ^uint64(0)-previous.executions < block.executions {
				return nil, fmt.Errorf("coverage execution count overflow for %q", key)
			} else {
				previous.executions += block.executions
			}
			blocks[key] = previous
			continue
		}
		for existingKey, existing := range blocks {
			if existing.file == block.file && rangesOverlap(existing, block) {
				return nil, fmt.Errorf("overlapping coverage blocks %q and %q", existingKey, key)
			}
		}
		blocks[key] = block
		coverage := result[owner]
		if ^uint64(0)-coverage.statements < block.statements {
			return nil, fmt.Errorf("coverage statement count overflow for %q", owner)
		}
		coverage.statements += block.statements
		if block.executions > 0 {
			if ^uint64(0)-coverage.covered < block.statements {
				return nil, fmt.Errorf("covered statement count overflow for %q", owner)
			}
			coverage.covered += block.statements
		}
		result[owner] = coverage
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read coverage profile: %w", err)
	}
	if len(blocks) == 0 {
		return result, errors.New("coverage profile contains no coverage blocks")
	}
	return result, nil
}

func validateSpecs(specs []packageSpec) error {
	seen := make(map[string]struct{}, len(specs))
	for _, spec := range specs {
		if !validPackageName(spec.name) || strings.TrimSpace(spec.dir) == "" {
			return fmt.Errorf("invalid package specification %q", spec.name)
		}
		if _, exists := seen[spec.name]; exists {
			return fmt.Errorf("duplicate package specification %q", spec.name)
		}
		seen[spec.name] = struct{}{}
	}
	return nil
}

func readMode(scanner *bufio.Scanner) (string, error) {
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		if !strings.HasPrefix(line, "mode:") || strings.TrimSpace(strings.TrimPrefix(line, "mode:")) == "" {
			return "", errors.New("coverage profile is missing a valid header")
		}
		mode := strings.TrimSpace(strings.TrimPrefix(line, "mode:"))
		if mode != "set" && mode != "count" && mode != "atomic" {
			return "", fmt.Errorf("unsupported coverage mode %q", mode)
		}
		return mode, nil
	}
	if err := scanner.Err(); err != nil {
		return "", fmt.Errorf("read coverage header: %w", err)
	}
	return "", errors.New("coverage profile is empty")
}

func parseBlock(line, mode string) (coverageBlock, error) {
	fields := strings.Fields(line)
	if len(fields) != 3 {
		return coverageBlock{}, fmt.Errorf("malformed coverage profile line %q", line)
	}
	location := strings.LastIndex(fields[0], ":")
	if location <= 0 {
		return coverageBlock{}, fmt.Errorf("malformed coverage profile location %q", fields[0])
	}
	fileName := canonicalPath(fields[0][:location])
	start, end, err := parseRange(fields[0][location+1:])
	if err != nil {
		return coverageBlock{}, err
	}
	statements, err := strconv.ParseUint(fields[1], 10, 64)
	if err != nil {
		return coverageBlock{}, fmt.Errorf("invalid statement count %q", fields[1])
	}
	executions, err := strconv.ParseUint(fields[2], 10, 64)
	if err != nil {
		return coverageBlock{}, fmt.Errorf("invalid execution count %q", fields[2])
	}
	if mode == "set" && executions > 1 {
		return coverageBlock{}, fmt.Errorf("set coverage execution count must be 0 or 1, got %d", executions)
	}
	return coverageBlock{file: fileName, startLine: start.line, startColumn: start.column, endLine: end.line, endColumn: end.column, statements: statements, executions: executions}, nil
}

type sourcePosition struct{ line, column int }

func parseRange(value string) (sourcePosition, sourcePosition, error) {
	parts := strings.Split(value, ",")
	if len(parts) != 2 {
		return sourcePosition{}, sourcePosition{}, fmt.Errorf("invalid coverage block range %q", value)
	}
	start, err := parsePosition(parts[0])
	if err != nil {
		return sourcePosition{}, sourcePosition{}, err
	}
	end, err := parsePosition(parts[1])
	if err != nil {
		return sourcePosition{}, sourcePosition{}, err
	}
	if end.line < start.line || end.line == start.line && end.column < start.column {
		return sourcePosition{}, sourcePosition{}, fmt.Errorf("coverage block range is reversed %q", value)
	}
	return start, end, nil
}

func parsePosition(value string) (sourcePosition, error) {
	parts := strings.Split(value, ".")
	if len(parts) != 2 {
		return sourcePosition{}, fmt.Errorf("invalid coverage position %q", value)
	}
	line, err := strconv.Atoi(parts[0])
	if err != nil || line < 1 {
		return sourcePosition{}, fmt.Errorf("invalid coverage line %q", value)
	}
	column, err := strconv.Atoi(parts[1])
	if err != nil || column < 1 {
		return sourcePosition{}, fmt.Errorf("invalid coverage column %q", value)
	}
	return sourcePosition{line: line, column: column}, nil
}

func canonicalPath(value string) string {
	return strings.TrimPrefix(path.Clean(strings.ReplaceAll(value, "\\", "/")), "./")
}

func owningPackage(file string, specs []packageSpec) (string, error) {
	matches := make([]string, 0, 1)
	for _, spec := range specs {
		if sourceBelongsToPackage(file, spec) {
			matches = append(matches, spec.name)
		}
	}
	if len(matches) > 1 {
		return "", fmt.Errorf("ambiguous package ownership for source %q", file)
	}
	if len(matches) == 1 {
		return matches[0], nil
	}
	return "", nil
}

func sourceBelongsToPackage(file string, spec packageSpec) bool {
	file = canonicalPath(file)
	for _, dir := range []string{spec.name, spec.dir} {
		dir = canonicalPath(dir)
		if strings.HasPrefix(file, dir+"/") && !strings.Contains(strings.TrimPrefix(file, dir+"/"), "/") {
			return true
		}
	}
	return false
}

func blockKey(block coverageBlock) string {
	return fmt.Sprintf("%s:%d.%d,%d.%d", block.file, block.startLine, block.startColumn, block.endLine, block.endColumn)
}
func rangesOverlap(a, b coverageBlock) bool {
	if a.file != b.file || blockKey(a) == blockKey(b) {
		return false
	}
	return positionLess(a.startLine, a.startColumn, b.endLine, b.endColumn) && positionLess(b.startLine, b.startColumn, a.endLine, a.endColumn)
}
func positionLess(aLine, aColumn, bLine, bColumn int) bool {
	return aLine < bLine || aLine == bLine && aColumn < bColumn
}
