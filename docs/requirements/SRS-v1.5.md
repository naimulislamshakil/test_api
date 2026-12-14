# Software Requirements Specification v1.5

## Status

Approved product vision and constraints are recorded here; implementation is Phase 1.1 foundation only. Missing details are pending design decisions.

## Product

The Linux-first, desktop-first platform imports OpenAPI/Swagger JSON/YAML and Postman collections, supports manual API definitions and structured JSON/YAML business rules, provides bidirectional visual rule editing, deterministic test generation, schema-based valid/invalid/missing/boundary data, functional/regression testing, applicable OWASP API Security Top 10 testing, load/stress/spike/soak/concurrency testing, auth profiles with configured login/token extraction/refresh, role and tenant accounts, real-time progress, evidence, probable root cause and remediation guidance, PDF/JSON reports, explicit cleanup, encrypted local credentials, selective cloud synchronization, optional BYOK AI, and CLI/CI integration.

## Constraints

One target endpoint per execution session; collections may contain hundreds of endpoints. Auth helper requests are allowed in an approved session. Multi-API workflows, dependency discovery, cross-API business logic, visual workflow execution, workflow load testing, and autonomous testing are deferred.

Sessions are sequential. Lightweight tests use bounded Go workers; heavy tests use isolated worker processes. Pending sessions persist in SQLite; interrupted sessions require explicit restart approval. REST controls execution, SSE streams progress, and emergency stop is mandatory.

Testing requires authorization. Risky production, heavy load, and destructive existing-resource testing require separate approval. Cleanup offers Keep All, Delete All Test Data, and Select Data; closing preserves resources. Reversal is not guaranteed.

Cloud sync is allowlisted to projects, collections, sanitized endpoint definitions, business rules, test cases, and approved non-sensitive configuration. Credentials, passwords, tokens, AI keys, raw responses, sensitive results, queue, and vault remain local. Secrets in syncable fields must be blocked. Conflicts require detection, versioning, and explicit resolution. Only the latest result per endpoint/environment is retained; active execution and unresolved cleanup remain until safe. PDF/JSON export is required.

Internet connectivity and periodic online verification are required; offline testing is unsupported. Connectivity loss blocks new execution and ongoing execution stops safely. Refresh sessions rotate and revoke. Sensitive tokens use secure OS storage.

AI is optional and cannot execute requests, bypass approval, alter deterministic results, receive credentials/tokens, or run arbitrary generated code. Structured output is validated. Severity and confidence are separate; verification states are Confirmed, Likely, Suspected, Not Verified. Unsupported and manual checks must be explicit; complete detection/compliance must never be claimed.

Deployment is Linux-first with central cloud auth/sync and local execution against authorized localhost/deployed APIs. No mandatory deployment gate, billing, payment, or commercial licensing in MVP.

## Approved technology

Single monorepo; Go shared module and separate executables; Gin local/cloud backend; Electron desktop; Next.js/TypeScript frontend; modular monolith; SQLite+SQLCipher local; PostgreSQL cloud; sqlc; golang-migrate; REST; SSE; SQLite persistent queue; short-lived JWT plus managed refresh sessions; AES-256-GCM; OS secure storage; native Go plus k6 and OWASP ZAP; on-demand verified tools; optional BYOK; GitHub Actions and future GitLab CI.

## Pending

Final brand, API versioning details, schema identifiers, sync protocol, cloud tenancy/RLS rollout, supported OS keyrings, tool versions, and detailed UX are pending design approval.
