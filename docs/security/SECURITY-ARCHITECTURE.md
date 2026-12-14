# Security Architecture

Implemented in Phase 1.2: loopback-only local binding, OS-assigned local ports, per-process crypto/rand session tokens, strict bearer parsing, Host/Origin rejection, security headers, bounded request bodies, panic recovery, request IDs, structured redacted logs, safe error mapping, and graceful shutdown. Future controls include Electron isolation/sandbox/CSP/IPC, TLS 1.3/1.2, Argon2id, AES-256-GCM vault, SQLCipher, PostgreSQL isolation/RLS, signed tools/artifacts, and OWASP ASVS Level 2 verification. Database and cloud authentication controls are not operational.
