# Phase 1.2 Runtime Foundation

## Startup

The local and cloud binaries load environment variables deterministically, validate typed configuration, bind one listener, and run a Gin router on `net/http.Server`. `version` exits before configuration or listener startup. `.env.example` is documentation only; no `.env` file is loaded automatically.

Local defaults are `127.0.0.1:0`; the assigned port is obtained from the bound listener. Cloud development defaults are `127.0.0.1:8080`. Local wildcard and non-loopback hosts are rejected. Cloud trusted-proxy values are validated but not enabled in this phase; forwarded headers are not trusted.

## Middleware order

1. Request ID generation and response header.
2. Security headers and no-store policy.
3. Maximum request body wrapper.
4. Panic recovery.
5. Structured access logging after handlers complete.
6. Local Host validation.
7. Local Origin rejection.
8. Local bearer session authentication.
9. Versioned route handlers.

Framework-generated no-route and method-not-allowed responses use the same problem contract.

## Local session and bootstrap

Each local process generates 32 random bytes with `crypto/rand`, encoded using unpadded URL-safe base64. The token is memory-only and is accepted only as a single strict `Authorization: Bearer` value using constant-time comparison. `LOCAL_BOOTSTRAP=true` writes one JSON bootstrap record containing protocol version, actual port, and token to stdout; logs use stderr. Ordinary startup never prints the token. Electron integration and persistent credential storage are deferred.

## Responses and logging

Success responses use the documented envelope in `docs/api/RESPONSE-CONTRACT.md`. Errors use RFC 9457-compatible `application/problem+json`. Logs use `log/slog`, support JSON/text formats, and apply centralized case-insensitive redaction to sensitive field names. Request/response bodies, raw query strings, tokens, and full configuration are not logged.

## Lifecycle

Readiness is concurrency-safe and transitions false before graceful shutdown. Shutdown honors the configured deadline and uses `http.Server.Shutdown`; process exit decisions remain in command entry points. No database or outbound API calls occur at startup.

## Deferred

Databases, user authentication, JWTs, refresh sessions, SSE, rate limiting, Electron IPC, TLS termination, tenant isolation, and all testing-engine behavior remain deferred.
