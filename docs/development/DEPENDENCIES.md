# Phase 1.2 Dependencies

The only direct runtime dependency introduced in Phase 1.2 is `github.com/gin-gonic/gin v1.11.0`, selected as the approved Gin HTTP framework and compatible with the Go 1.27 toolchain. `go.sum` records module checksums; `go mod verify` is required before commits.

Gin brings transitive HTTP, validation, serialization, and protocol modules. The transitive `golang.org/x/net` and `github.com/quic-go/quic-go` versions were explicitly upgraded to `v0.64.0` and `v0.59.1` after vulnerability scanning identified fixed releases. The standard library supplies configuration parsing, `net/http`, `crypto/rand`, `crypto/subtle`, `log/slog`, JSON, lifecycle, and request protection.

The approved runtime does not add a dependency-injection framework, external configuration framework, external logger, database driver, migration tool, rate limiter, or CORS package. `govulncheck` is executed as a verification tool and is not a production dependency.
