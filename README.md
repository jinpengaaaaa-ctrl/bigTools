# bigTools

bigTools is a sanitized, self-hostable virtual goods storefront based on the
dujiao-next project. It contains a Go API, customer storefront, admin console,
supplier portal, Docker deployment files, and operational documentation.

This public repository is safe to share. It must not contain real production
domains, real `.env` files, databases, card secrets, orders, user data, payment
keys, SMTP credentials, Telegram tokens, or server private data.

## Modules

- `src/api`: Go API server, migrations, services, admin/user/supplier routes.
- `src/user`: Vue customer storefront.
- `src/admin`: Vue admin console.
- `src/supplier`: Vue supplier portal.
- `deploy`: Docker, Caddy, install, backup, and deployment templates.
- `docs`: public installation and operation guides.
- `scripts`: public helper scripts for checks, deployment, backup, and restore.

## Quick Start

1. Copy the environment template:

   ```bash
   cp .env.example .env
   ```

2. Edit `.env` and replace every placeholder with your own values.

3. Use example domains while reading the docs:

   ```text
   shop.example.com
   admin.example.com
   api.example.com
   supplier.example.com
   ```

4. Start with Docker:

   ```bash
   cp deploy/examples/config.example.yml runtime/config.yml
   cp deploy/examples/Caddyfile.example runtime/Caddyfile
   docker compose -f deploy/compose.yaml --env-file .env up -d --build
   ```

5. Check health:

   ```bash
   curl -fsS https://api.example.com/health
   ```

## Documentation

- [Start Here](README_FIRST.md)
- [Docker Deployment](docs/DEPLOY_DOCKER.md)
- [Environment Configuration](docs/ENV_CONFIG.md)
- [Domain and Caddy](docs/DOMAIN_AND_CADDY.md)
- [Database](docs/DATABASE.md)
- [Backup and Restore](docs/BACKUP_AND_RESTORE.md)
- [Troubleshooting](docs/TROUBLESHOOTING.md)
- [Security Checklist](docs/SECURITY_CHECKLIST.md)
- [Release Checklist](docs/RELEASE_CHECKLIST.md)

## Security Notes

Never commit these files or data:

- real `.env` or `.env.*`
- SQLite/PostgreSQL/MySQL dumps
- runtime databases
- card secrets, orders, users, uploaded files
- payment, SMTP, Telegram, JWT, or private keys
- production Caddyfile containing real domains
- private full backup archives

Use `.env.example` and files under `deploy/examples/` as templates only.
