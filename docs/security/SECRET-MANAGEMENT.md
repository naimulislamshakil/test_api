# Secret Management

Credentials use AES-256-GCM in a separate local vault, with keys in secure OS credential storage and no plaintext fallback. Phase 1.2 local process-session tokens are separate ephemeral 256-bit values held only in memory; they are never persisted, logged, placed in environment variables, or returned in ordinary API responses. Tokens and AI keys are local-only. Sync projections reject secrets and sensitive fields. Rotation, revocation, redaction, access audit, and recovery behavior are pending implementation and design.
