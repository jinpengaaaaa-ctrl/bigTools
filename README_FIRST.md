# README_FIRST

This package is the public sanitized bigTools release. It is intended for people
who want to deploy their own instance.

## What You Must Configure

Before running the project, create your own `.env`:

```bash
cp .env.example .env
```

Then replace all placeholder values. At minimum, configure:

- `SHOP_DOMAIN=shop.example.com`
- `ADMIN_DOMAIN=admin.example.com`
- `API_DOMAIN=api.example.com`
- `SUPPLIER_DOMAIN=supplier.example.com`
- `REDIS_PASSWORD=change-me`
- application secrets in `runtime/config.yml`

## Recommended Deployment Path

1. Install Docker and Docker Compose.
2. Copy `.env.example` to `.env`.
3. Copy example runtime configuration files from `deploy/examples/`.
4. Point DNS records to your server.
5. Start with Docker Compose.
6. Run health checks.
7. Create your first admin account by following your deployment script or admin
   command documentation.

Read `docs/DEPLOY_DOCKER.md` first.
