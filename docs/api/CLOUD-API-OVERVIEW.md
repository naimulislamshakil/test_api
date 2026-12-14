# Cloud API Overview

The cloud REST runtime binds to configured host/port, defaults to `127.0.0.1:8080` for development, disables Gin trusted proxies, and exposes only `GET /api/v1/health` and `GET /api/v1/ready` in Phase 1.2. Production remote communication requires TLS termination at an approved reverse proxy or another explicitly configured TLS boundary; no deployment infrastructure is implemented here. Central authentication, tenant-scoped projects, synchronization, JWTs, and refresh sessions remain deferred.
