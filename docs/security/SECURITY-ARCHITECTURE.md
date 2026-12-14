# Security Architecture

Implemented in Phase 1.2: loopback-only local binding, OS-assigned local ports, per-process crypto/rand session tokens, strict bearer parsing, Host/Origin rejection, security headers, bounded request bodies, panic recovery, request IDs, structured redacted logs, safe error mapping, and graceful shutdown. Phase 1.3 adds the database boundary described below. Future controls include Electron isolation/sandbox/CSP/IPC, TLS 1.3/1.2, Argon2id, AES-256-GCM vault, PostgreSQL isolation/RLS, signed tools/artifacts, and OWASP ASVS Level 2 verification.

The database foundation enforces SQLCipher-only local storage, rejects symlink/non-regular database paths, limits parent directory permissions, and requires TLS certificate verification for production PostgreSQL. Plaintext SQLite fallback and automatic schema mutation are prohibited.
