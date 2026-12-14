# Phase 1.2 Runtime Foundation

## Startup

The local and cloud binaries load environment variables deterministically, validate typed configuration, bind one listener, and run a Gin router on `net/http.Server`. `version` exits before configuration or listener startup. `.env.example` is documentation only; no `.env` file is loaded automatically.

Local defaults are `127.0.0.1:0`; the assigned port is obtained from the bound listener. Cloud development defaults are `127.0.0.1:8080`. Local wildcard and non-loopback hosts are rejected. Cloud trusted-proxy values are validated and passed explicitly to Gin; the local runtime never trusts proxies or forwarded headers, and catch-all proxy ranges are rejected.

## Middleware order

1. Request ID generation and response header.
2. Security headers and no-store policy.
3. Structured access logging around the complete request chain.
4. Panic recovery.
5. Maximum request body wrapper.
6. Context-error response contract.
7. Local Host validation.
8. Local Origin rejection.
9. Local bearer session authentication.
10. Versioned route handlers.

Framework-generated no-route and method-not-allowed responses use the same problem contract.

## Local session and bootstrap

Each local process generates 32 random bytes with `crypto/rand`, encoded using unpadded URL-safe base64. The token is memory-only and is accepted only as a single strict `Authorization: Bearer` value using constant-time comparison. `LOCAL_BOOTSTRAP=true` requires a non-interactive named-pipe-like stdout transport, validates protocol/port/token framing, writes one bounded JSON line within a timeout, and keeps logs on stderr. The same-user parent-process trust boundary cannot be proven by pipe detection alone; OS-specific Electron integration remains deferred. Ordinary startup never prints the token.

## Responses and logging

Success responses use the documented envelope in `docs/api/RESPONSE-CONTRACT.md`. Errors use RFC 9457-compatible `application/problem+json`. Logs use `log/slog`, support JSON/text formats, and apply centralized case-insensitive redaction to sensitive field names. Request/response bodies, raw query strings, tokens, and full configuration are not logged.

## Lifecycle

Readiness is concurrency-safe and transitions false before graceful shutdown or unexpected serve failure. Shutdown honors the configured deadline, then calls `http.Server.Close` as a forced-close fallback; process exit decisions remain in command entry points. Unexpected serve errors propagate promptly. No database or outbound API calls occur at startup.

## Deferred

Databases, user authentication, JWTs, refresh sessions, SSE, rate limiting, Electron IPC, TLS termination, tenant isolation, and all testing-engine behavior remain deferred.
