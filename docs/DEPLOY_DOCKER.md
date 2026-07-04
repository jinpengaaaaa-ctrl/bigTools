# Docker Deployment

Docker Compose is the recommended deployment method.

## Prepare Configuration

```bash
cp .env.example .env
mkdir -p runtime/api/db runtime/api/uploads runtime/api/logs runtime/redis runtime/caddy/data runtime/caddy/config
cp deploy/examples/config.example.yml runtime/config.yml
cp deploy/examples/Caddyfile.example runtime/Caddyfile
```

Edit `.env`:

```text
SHOP_DOMAIN=shop.example.com
ADMIN_DOMAIN=admin.example.com
API_DOMAIN=api.example.com
SUPPLIER_DOMAIN=supplier.example.com
REDIS_PASSWORD=change-me
```

## Start

```bash
docker compose -f deploy/compose.yaml --env-file .env up -d --build
```

## Check

```bash
docker compose -f deploy/compose.yaml ps
curl -fsS https://api.example.com/health
```

## Stop

```bash
docker compose -f deploy/compose.yaml down
```
