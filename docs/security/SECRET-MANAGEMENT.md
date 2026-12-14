# Secret Management

Credentials use AES-256-GCM in a separate local vault, with keys in secure OS credential storage and no plaintext fallback. Tokens and AI keys are local-only. Sync projections reject secrets and sensitive fields. Rotation, revocation, redaction, access audit, and recovery behavior are pending implementation and design.
