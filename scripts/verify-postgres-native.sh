#!/usr/bin/env bash
set -Eeuo pipefail

usage() {
  cat <<'EOF'
Usage: scripts/verify-postgres-native.sh [--help|--preflight|--run]

  --preflight  verify the supported Ubuntu/Docker/toolchain prerequisites
  --run        start isolated PostgreSQL/TLS resources, run native tests, and clean up
EOF
}

repo_root=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
mode=${1:---help}

require_command() {
  command -v "$1" >/dev/null 2>&1 || { echo "missing required command: $1" >&2; return 1; }
}

preflight() {
  [[ -f /etc/os-release ]] || { echo "cannot identify operating system" >&2; return 1; }
  # shellcheck disable=SC1091
  . /etc/os-release
  [[ "${ID:-}" == ubuntu && "${VERSION_ID:-}" == 24.04 ]] || {
    echo "supported environment is Ubuntu 24.04; found ${PRETTY_NAME:-unknown}" >&2; return 1;
  }
  [[ "$(uname -m)" == x86_64 || "$(uname -m)" == aarch64 ]] || { echo "unsupported CPU architecture: $(uname -m)" >&2; return 1; }
  require_command go
  require_command docker
  require_command openssl
  require_command gcc
  require_command make
  [[ "$(go env GOVERSION)" == go1.27.5 ]] || { echo "Go 1.27.5 is required; found $(go env GOVERSION)" >&2; return 1; }
  [[ "${GOTOOLCHAIN:-}" == local ]] || { echo "GOTOOLCHAIN=local is required" >&2; return 1; }
  docker info >/dev/null || { echo "Docker daemon is unavailable" >&2; return 1; }
  docker compose version >/dev/null || { echo "Docker Compose V2 is unavailable" >&2; return 1; }
  [[ -f "$repo_root/infrastructure/docker/compose.yaml" && -f "$repo_root/infrastructure/docker/compose.tls.yaml" ]] || { echo "repository Docker configuration is incomplete" >&2; return 1; }
  [[ -x "$repo_root/scripts/postgres-tls-fixture.sh" || -f "$repo_root/scripts/postgres-tls-fixture.sh" ]] || { echo "TLS fixture script is missing" >&2; return 1; }
  echo "preflight passed: ${PRETTY_NAME}, $(go env GOVERSION), $(docker version --format '{{.Server.Version}}')"
  git -C "$repo_root" rev-parse HEAD
}

run_native() {
  preflight
  local artifact project tls_dir volume port status=0
  artifact=$(mktemp -d "${TMPDIR:-/tmp}/phase13-r2.XXXXXX")
  project="phase13r2_$(date +%s)_$$"
  tls_dir="$artifact/tls"
  volume="${project}_postgres_data"
  port="${POSTGRES_PORT:-55432}"
  cleanup() {
    local cleanup_status=0
    docker compose -p "$project" -f "$repo_root/infrastructure/docker/compose.yaml" -f "$repo_root/infrastructure/docker/compose.tls.yaml" down -v --remove-orphans || cleanup_status=$?
    rm -rf -- "$artifact"
    if (( cleanup_status != 0 && status == 0 )); then status=$cleanup_status; fi
    return "$status"
  }
  trap cleanup EXIT INT TERM
  mkdir -p "$tls_dir"
  bash "$repo_root/scripts/postgres-tls-fixture.sh" "$tls_dir"
  export POSTGRES_TLS_DIR="$tls_dir" POSTGRES_DATA_VOLUME="$volume" POSTGRES_PORT="$port"
  export TEST_DATABASE_URL="postgres://api_runtime:change-me-runtime-local-only@127.0.0.1:${port}/api_dev?sslmode=disable&options=-csearch_path%3Dapp"
  export TEST_MIGRATION_DATABASE_URL="postgres://api_migrator:change-me-migration-local-only@127.0.0.1:${port}/api_dev?sslmode=disable&options=-csearch_path%3Dapp"
  export TEST_DATABASE_TLS_URL="postgres://api_runtime:change-me-runtime-local-only@127.0.0.1:${port}/api_dev?sslmode=verify-full&sslrootcert=${tls_dir}/ca.crt&options=-csearch_path%3Dapp"
  export TEST_DATABASE_TLS_UNTRUSTED_URL="postgres://api_runtime:change-me-runtime-local-only@127.0.0.1:${port}/api_dev?sslmode=verify-full&sslrootcert=${tls_dir}/wrong-ca.crt&options=-csearch_path%3Dapp"
  export TEST_DATABASE_TLS_BAD_HOST_URL="postgres://api_runtime:change-me-runtime-local-only@localhost:${port}/api_dev?sslmode=verify-full&sslrootcert=${tls_dir}/ca.crt&hostaddr=127.0.0.1&options=-csearch_path%3Dapp"
  docker compose -p "$project" -f "$repo_root/infrastructure/docker/compose.yaml" -f "$repo_root/infrastructure/docker/compose.tls.yaml" up -d --wait
  (cd "$repo_root" && GOTOOLCHAIN=local CGO_ENABLED=1 go -C backend test -tags integration -count=1 -covermode=atomic -coverpkg=example.invalid/test_api/backend/database/postgres,example.invalid/test_api/backend/internal/cloud/database -coverprofile="$artifact/postgres-integration.out" ./internal/cloud/database)
  echo "native verification passed; evidence: $artifact"
}

case "$mode" in
  --help|-h) usage ;;
  --preflight) preflight ;;
  --run) run_native ;;
  *) echo "invalid option: $mode" >&2; usage >&2; exit 2 ;;
esac
