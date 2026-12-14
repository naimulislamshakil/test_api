# Local SQLite Schema

Planned tables: projects, endpoint_definitions, business_rules, test_cases, environments, execution_sessions, execution_events, latest_results, cleanup_records, sync_versions, and vault_metadata. Credentials/tokens are encrypted and separately governed. Queue and unresolved cleanup records persist. Exact columns and migration IDs are pending design.
Phase 1.3 defines the SQLCipher boundary and migration directory only. There are no business tables yet. Local database opening is disabled unless `LOCAL_DATABASE_ENABLED=true`, an application-owned root and path are configured, a 32-byte key provider is available, and the binary is built with the `sqlcipher` tag.
