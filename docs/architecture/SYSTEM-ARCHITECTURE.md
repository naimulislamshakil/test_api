# System Architecture

The approved system is a modular monolith split into local execution and cloud control-plane executables, sharing contracts and engine libraries without circular dependencies. Phase 1.2 implements the Gin/net/http runtime boundary, typed configuration, health/readiness, response contracts, middleware, and local session security. Electron mediates privileged local access to a loopback-only Go service in a future phase; the frontend is untrusted renderer code. Cloud services use Gin and PostgreSQL in future phases; local services use Gin, SQLite/SQLCipher, and a persistent queue in future phases.

```mermaid
flowchart LR
 UI[Electron + Next.js] --> L[Local Go backend]
 L --> Q[SQLite queue]
 L --> E[Shared testing engine]
 L --> V[Encrypted vault]
 UI --> C[Cloud Go backend]
 C --> P[(PostgreSQL)]
 E --> T[Go / k6 / ZAP workers]
```

Only approved modules may be added in later phases. No Redis, GraphQL, Kubernetes, microservices, or Wails.

Phase 1.3 database boundaries: cloud PostgreSQL uses the embedded migration source and a separate runtime/migrator role model; local persistence is SQLCipher-only behind the `sqlcipher` build tag and an explicit application-owned root. Database startup readiness is schema-aware and does not mutate migration state.
