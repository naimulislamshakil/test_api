#!/usr/bin/env bash
set -euo pipefail

fixture_dir=${1:?fixture directory is required}
postgres_image=${POSTGRES_IMAGE:-postgres:16.4@sha256:e62fbf9d3e2b49816a32c400ed2dba83e3b361e6833e624024309c35d334b412}
umask 077
mkdir -p "$fixture_dir"
openssl genrsa -out "$fixture_dir/ca.key" 2048 >/dev/null 2>&1
openssl req -x509 -new -nodes -key "$fixture_dir/ca.key" -sha256 -days 1 \
  -subj '/CN=phase13-r2-test-ca' -out "$fixture_dir/ca.crt" >/dev/null 2>&1
openssl genrsa -out "$fixture_dir/server.key" 2048 >/dev/null 2>&1
openssl req -new -key "$fixture_dir/server.key" -subj '/CN=127.0.0.1' \
  -out "$fixture_dir/server.csr" >/dev/null 2>&1
cat > "$fixture_dir/server.ext" <<'EOF'
authorityKeyIdentifier=keyid,issuer
basicConstraints=CA:FALSE
keyUsage=digitalSignature,keyEncipherment
subjectAltName=IP:127.0.0.1
EOF
openssl x509 -req -in "$fixture_dir/server.csr" -CA "$fixture_dir/ca.crt" -CAkey "$fixture_dir/ca.key" \
  -CAcreateserial -out "$fixture_dir/server.crt" -days 1 -sha256 -extfile "$fixture_dir/server.ext" >/dev/null 2>&1
openssl req -x509 -newkey rsa:2048 -nodes -keyout "$fixture_dir/wrong-ca.key" \
  -out "$fixture_dir/wrong-ca.crt" -days 1 -subj '/CN=wrong-phase13-r2-ca' >/dev/null 2>&1
rm -f "$fixture_dir/ca.key" "$fixture_dir/server.csr" "$fixture_dir/server.ext" "$fixture_dir/ca.srl" "$fixture_dir/wrong-ca.key"
chmod 0755 "$fixture_dir"
chmod 0644 "$fixture_dir/ca.crt" "$fixture_dir/server.crt" "$fixture_dir/wrong-ca.crt"
chmod 0600 "$fixture_dir/server.key"
if command -v docker >/dev/null 2>&1 && docker info >/dev/null 2>&1; then
  postgres_uid=$(docker run --rm --entrypoint id "$postgres_image" -u postgres)
  postgres_gid=$(docker run --rm --entrypoint id "$postgres_image" -g postgres)
  chown "$postgres_uid:$postgres_gid" "$fixture_dir/server.key" "$fixture_dir/server.crt" "$fixture_dir/ca.crt"
else
  echo "warning: pinned PostgreSQL image is unavailable; container UID/GID verification is pending" >&2
fi
