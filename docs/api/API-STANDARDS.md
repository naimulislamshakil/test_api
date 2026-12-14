# API Standards

Approved API style is versioned REST under `/api/v1` with explicit request/response contracts, idempotency where applicable, structured errors, authorization, tenant scoping, validation, redaction, and bounded resource use. Phase 1.2 implements only health and readiness. SSE is reserved for live execution updates. Exact pagination remains pending.
