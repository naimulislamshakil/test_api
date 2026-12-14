# Toolchain

Phase 1.1 targets Go 1.23.x, recorded in `backend/go.mod` and CI. The module requires a Go toolchain compatible with the `go 1.23` directive. The current workstation has no `go` or `make` executable, so compatibility and command execution remain unverified locally. CI uses the pinned `actions/setup-go` v5.6.0 release commit.
