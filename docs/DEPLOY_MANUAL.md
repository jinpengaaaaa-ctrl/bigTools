# Manual Deployment

Manual deployment is intended for advanced operators.

High-level steps:

1. Build the Go API.
2. Build the user, admin, and supplier frontends.
3. Prepare a runtime configuration file.
4. Prepare database and Redis services.
5. Serve frontends and API behind a reverse proxy.
6. Configure TLS.
7. Run health checks.

Docker deployment is safer for most users because it keeps runtime paths and
service dependencies consistent.
