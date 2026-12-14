# Data Flow

Import -> sanitize/classify -> project-local definition -> deterministic rules/generation -> approved session -> queued execution -> bounded/isolated workers -> redacted results/evidence -> latest-result store -> report and explicit cleanup. Sync is a schema allowlist projection, never a raw database copy. Secrets and sensitive results terminate in the local vault/database.
