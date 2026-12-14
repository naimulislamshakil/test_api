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
  local evidence project secret_dir volume port mapped_port status=0 module_path coverpkg inventory profile metadata gate_status test_status
  evidence=$(mktemp -d "${TMPDIR:-/tmp}/phase13-r2-evidence.XXXXXX")
  secret_dir=$(mktemp -d "${TMPDIR:-/tmp}/phase13-r2-secrets.XXXXXX")
  project="phase13r2_$(date +%s)_$$"
  local tls_dir="$secret_dir/tls"
  # The Compose file declares this key and the project name namespaces the
  # resulting Docker volume, keeping each run isolated without inventing an
  # undeclared service volume key.
  volume="api_testing_platform_postgres_data"
  port="${POSTGRES_PORT:-0}"
  export POSTGRES_TLS_DIR="$tls_dir" POSTGRES_DATA_VOLUME="$volume" POSTGRES_PORT="$port" COMPOSE_PROJECT_NAME="$project"
  mkdir -p "$tls_dir"
  cleanup() {
    local exit_status=$?
    local cleanup_status=0
    docker compose -p "$project" -f "$repo_root/infrastructure/docker/compose.yaml" -f "$repo_root/infrastructure/docker/compose.tls.yaml" down -v --remove-orphans || cleanup_status=$?
    if [[ ! -f "$evidence/verification-summary.txt" ]]; then
      {
        printf 'repository_sha=%s\n' "$(git -C "$repo_root" rev-parse HEAD)"
        printf 'project=%s\nport=%s\n' "$project" "$port"
        printf 'native_execution_status=%s\n' "$([ "$exit_status" -eq 0 ] && echo passed || echo failed)"
        printf 'cleanup_status=%s\n' "$cleanup_status"
      } > "$evidence/verification-summary.txt"
    fi
    rm -rf -- "$secret_dir"
    if (( cleanup_status != 0 && exit_status == 0 )); then exit_status=$cleanup_status; fi
    return "$exit_status"
  }
  trap cleanup EXIT
  trap 'exit 130' INT
  trap 'exit 143' TERM
  preflight
  bash "$repo_root/scripts/postgres-tls-fixture.sh" "$tls_dir"
  module_path=$(go -C "$repo_root/backend" list -m -f '{{.Path}}')
  coverpkg="$module_path/database/postgres,$module_path/internal/cloud/database"
  docker compose -p "$project" -f "$repo_root/infrastructure/docker/compose.yaml" -f "$repo_root/infrastructure/docker/compose.tls.yaml" config --quiet
  docker compose -p "$project" -f "$repo_root/infrastructure/docker/compose.yaml" -f "$repo_root/infrastructure/docker/compose.tls.yaml" up -d --wait
  mapped_port=$(docker compose -p "$project" -f "$repo_root/infrastructure/docker/compose.yaml" -f "$repo_root/infrastructure/docker/compose.tls.yaml" port postgres 5432)
  port="${mapped_port##*:}"
  export POSTGRES_PORT="$port"
  export TEST_DATABASE_URL="postgres://api_runtime:change-me-runtime-local-only@127.0.0.1:${port}/api_dev?sslmode=disable&options=-csearch_path%3Dapp"
  export TEST_MIGRATION_DATABASE_URL="postgres://api_migrator:change-me-migration-local-only@127.0.0.1:${port}/api_dev?sslmode=disable&options=-csearch_path%3Dapp"
  export TEST_DATABASE_TLS_URL="postgres://api_runtime:change-me-runtime-local-only@127.0.0.1:${port}/api_dev?sslmode=verify-full&sslrootcert=${tls_dir}/ca.crt&options=-csearch_path%3Dapp"
  export TEST_DATABASE_TLS_UNTRUSTED_URL="postgres://api_runtime:change-me-runtime-local-only@127.0.0.1:${port}/api_dev?sslmode=verify-full&sslrootcert=${tls_dir}/wrong-ca.crt&options=-csearch_path%3Dapp"
  export TEST_DATABASE_TLS_BAD_HOST_URL="postgres://api_runtime:change-me-runtime-local-only@localhost:${port}/api_dev?sslmode=verify-full&sslrootcert=${tls_dir}/ca.crt&hostaddr=127.0.0.1&options=-csearch_path%3Dapp"
  inventory="$evidence/postgres-inventory.out"
  profile="$evidence/postgres-coverage.out"
  metadata="$evidence/postgres-coverage.json"
  test_status=0
  go -C "$repo_root/backend" test -run '^$' -tags integration -covermode=atomic -coverpkg="$coverpkg" -coverprofile="$inventory" ./internal/cloud/database || test_status=$?
  if (( test_status == 0 )); then
    go -C "$repo_root/backend" test -tags integration -count=1 -covermode=atomic -coverpkg="$coverpkg" -coverprofile="$profile" ./internal/cloud/database || test_status=$?
  fi
  gate_status=0
  if (( test_status == 0 )); then
    bash "$repo_root/scripts/coverage-gate.sh" "$profile" "$inventory" "$metadata" integration "$coverpkg" \
      "$module_path/database/postgres=database/postgres" "$module_path/internal/cloud/database=internal/cloud/database" || gate_status=$?
  fi
  status=$(( test_status != 0 ? test_status : gate_status ))
  {
    printf 'repository_sha=%s\n' "$(git -C "$repo_root" rev-parse HEAD)"
    printf 'module=%s\ncoverpkg=%s\nport=%s\n' "$module_path" "$coverpkg" "$port"
    printf 'test_status=%s\ncoverage_gate_status=%s\n' "$test_status" "$gate_status"
    printf 'native_execution_status=%s\n' "$([ "$status" -eq 0 ] && echo passed || echo failed)"
  } > "$evidence/verification-summary.txt"
  echo "native verification evidence: $evidence"
  return "$status"
}

case "$mode" in
  --help|-h) usage ;;
  --preflight) preflight ;;
  --run) run_native ;;
  *) echo "invalid option: $mode" >&2; usage >&2; exit 2 ;;
esac
