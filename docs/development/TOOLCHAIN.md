# Toolchain

Phase 1.1 targets Go 1.27.5, recorded as `go 1.27` in `backend/go.mod`; CI accepts the supported `1.27.x` line. Go 1.27.5 was downloaded from the official Go distribution and verified against SHA-256 `d32fac0b088b92c35df5c230fd5e8a71f3b68c5196c5c53dd349cbcb989e1847`. GNU Make 4.4.1 was configured from the Chocolatey community package archive in a user-local toolchain directory. Both tools are available on the current Windows PATH and the Makefile remains POSIX-compatible for Linux.
