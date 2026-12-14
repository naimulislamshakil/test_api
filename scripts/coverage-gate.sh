#!/usr/bin/env bash
set -euo pipefail

profile=${1:?coverage profile is required}
inventory=${2:?coverage inventory is required}
metadata=${3:?coverage metadata is required}
tags=${4-}
coverpkg=${5-}
shift 5
if (($# == 0)); then
  echo "at least one package specification is required" >&2
  exit 2
fi

packages=()
for spec in "$@"; do
	packages+=( -package "$spec" )
done
go -C backend run ./internal/coveragegate -write-metadata "$metadata" -inventory "$inventory" -tags "$tags" -coverpkg "$coverpkg" "${packages[@]}"
go -C backend run ./internal/coveragegate -profile "$profile" -inventory "$inventory" -metadata "$metadata" -tags "$tags" -coverpkg "$coverpkg" -threshold 85 "${packages[@]}"
