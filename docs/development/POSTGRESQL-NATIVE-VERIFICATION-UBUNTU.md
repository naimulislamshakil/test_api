# PostgreSQL Native Verification on Ubuntu

This procedure verifies the Phase 1.3 R2 PostgreSQL foundation on an isolated Ubuntu 24.04 host. It does not deploy the application and does not modify `main` or `develop`.

## Requirements

Use a supported x86_64 or arm64 Ubuntu 24.04 LTS machine with at least 4 CPUs, 8 GB RAM, and 20 GB free disk. Install Go 1.27.5 from the official Go distribution, Docker Engine and Compose V2 from Docker's official Ubuntu instructions, GCC, OpenSSL, GNU Make, Git, and Bash. The script does not install packages or request interactive sudo.

The repository must be authenticated using the normal Git credential mechanism. Do not place passwords, private keys, or full database URLs in command-line history.

## Execution

```bash
git clone https://github.com/naimulislamshakil/test_api.git
cd test_api
git checkout feature/phase-1.3-database-foundation
git pull --ff-only

export GOTOOLCHAIN=local
export CGO_ENABLED=1

bash scripts/verify-postgres-native.sh --preflight
bash scripts/verify-postgres-native.sh --run
```

Verify the printed `git rev-parse HEAD` against the approved revision before treating evidence as applicable. `--preflight` requires Ubuntu 24.04, Go 1.27.5, Docker daemon connectivity, Compose V2, GCC, OpenSSL, and the repository files. `--run` derives the actual module path with `go list -m`, creates a unique temporary TLS fixture, Compose project, PostgreSQL volume, dynamically allocated loopback port, and fresh coverage/inventory/metadata files. It runs the tagged native cloud-database integration package and the mandatory 85% package gate.

Sanitized evidence is retained in the printed temporary evidence directory, including coverage profiles, metadata, and `verification-summary.txt`. Private keys and connection-bearing temporary secrets are stored in a separate temporary directory and removed by the cleanup trap. Do not retain that secrets directory.

## Troubleshooting

- If Docker is unavailable, start the Docker daemon and rerun `--preflight`; do not substitute a mock for native evidence.
- If the pinned PostgreSQL image cannot be pulled, verify Docker registry access and retry only after user authorization.
- If the host port is busy, set `POSTGRES_PORT` to an unused loopback port.
- If a run is interrupted, the trap removes its named Compose volume, network, containers, and temporary TLS files. It does not run global prune commands.

Native execution must be reported separately from compilation and Windows unit-test evidence. SQLCipher native verification remains a separate requirement.
