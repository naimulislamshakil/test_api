# Local API Overview

The local REST API binds only to `127.0.0.1`; port `0` uses an OS-assigned port. Every `/api/v1` route requires an in-memory 256-bit process-session bearer token. Browser-origin requests and unexpected Host headers are rejected. `LOCAL_BOOTSTRAP=true` emits protocol version, actual port, and token as one JSON line on stdout; application logs remain on stderr. Implemented endpoints are `GET /api/v1/health` and `GET /api/v1/ready`. Electron mediation remains deferred.
