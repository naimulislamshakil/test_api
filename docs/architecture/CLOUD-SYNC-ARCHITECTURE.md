# Cloud Sync Architecture

Sync uses explicit versioned projections and schema allowlists. It permits projects, collections, sanitized endpoint definitions, rules, test cases, and approved non-sensitive configuration only. Local credentials, tokens, AI keys, raw responses, sensitive results, queue, and vault contents never sync. Embedded secrets are rejected. Conflicts are surfaced with versions and explicit resolution; silent overwrite is forbidden. Protocol details remain pending.
