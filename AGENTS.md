# AGENTS.md

## Phase control

- Read the relevant approved documentation before implementing changes.
- Implement only the explicitly authorized phase; stop for user approval before the next phase.
- Never silently modify approved requirements or introduce unapproved functionality.
- Preserve existing user changes and report blockers or unresolved vulnerabilities.

## Architecture and security

- Preserve the modular-monolith boundaries and the single Go module under `backend/`.
- Use REST for APIs and SSE for live execution updates.
- Security is a mandatory acceptance gate. Verify authorization and tenant isolation where applicable.
- Never commit credentials, tokens, raw API responses, or sensitive test data.
- Never weaken tests to make CI pass, and never fabricate tests, coverage, or security findings.

## Engineering

- Write automated tests for implemented functionality.
- Update implementation status after each phase.
- Never claim a feature is implemented when it is only documented or scaffolded.
- Never push, deploy, or publish without authorization; implementation-phase approval authorizes commit and push only to the dedicated feature branch.
- Use a dedicated feature branch for every implementation phase or sub-phase.
- Run mandatory local verification before committing; do not rely on CI alone.
- Commit and push completed implementation work to its feature branch when authorized.
- GitHub Actions is manual-trigger only; never add automatic push or pull-request triggers.
- Never merge automatically into `develop`, `main`, or another protected branch.
- Never deploy automatically.
- Obtain explicit user approval before beginning the next phase.
- Every sub-phase uses its own dedicated feature branch; do not reuse a completed phase branch.
- GitHub Actions must remain `workflow_dispatch`-only and must be run manually only with explicit user approval.
- No automatic merge or deployment is permitted.

## Current phase

Phase 1.3 establishes database and migration foundations only. Stop and obtain explicit user approval before beginning Phase 1.4.
