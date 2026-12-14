// Package buildinfo exposes immutable build metadata shared by all binaries.
package buildinfo

import "fmt"

// Values may be overridden by linker flags in a release build.
var (
	Version = "0.1.0-dev"
	Commit  = "unknown"
	Date    = "unknown"
)

// String returns a deterministic, human-readable version value.
func String() string {
	return fmt.Sprintf("version=%s commit=%s date=%s", Version, Commit, Date)
}
