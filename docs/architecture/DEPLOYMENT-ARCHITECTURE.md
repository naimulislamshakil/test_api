# Deployment Architecture

Linux-first desktop distribution packages Electron, the frontend, and a local Go service bound only to loopback. Cloud deployment is a Go/Gin control plane backed by PostgreSQL. TLS 1.3 is preferred and TLS 1.2 is minimum for remote communication. Container and production infrastructure are deferred.
