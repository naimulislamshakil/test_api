#!/usr/bin/env bash
set -euo pipefail

profile=${1:?coverage profile is required}
inventory=${2:?coverage inventory is required}
shift 2
if (($# == 0)); then
  echo "at least one package specification is required" >&2
  exit 2
fi

args=(run ./internal/coveragegate -profile "$profile" -inventory "$inventory" -threshold 85)
for spec in "$@"; do
  args+=( -package "$spec" )
done
go -C backend "${args[@]}"
