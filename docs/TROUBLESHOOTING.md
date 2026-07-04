# Troubleshooting

## Admin login shows network connection failed

Check the admin frontend API base URL, CORS, and API health endpoint.

## API health is unavailable

Run:

```bash
docker compose ps
docker compose logs app --tail=100
```

## Storefront does not open

Check DNS, Caddy routes, TLS certificates, and frontend build output.

## Supplier registration says rate limit service unavailable

Check Redis health, Redis password, and application Redis configuration.

## Redis connection failed

Verify `REDIS_PASSWORD`, Redis container status, and Docker network.

## Database connection failed

Check database path, permissions, migrations, and volume mounts.

## CORS error

Allow the shop, admin, and supplier domains in API configuration.

## Port already in use

Check what is listening on ports `80` and `443`.

## Docker Compose start failed

Run `docker compose config` and inspect service logs.

## 502 Bad Gateway

Caddy cannot reach the upstream service. Check container health and network.

## HTTPS certificate failed

Check DNS records and public access to ports `80` and `443`.

## Blank page

Open browser devtools and verify frontend assets and API base URL.

## Frontend requests wrong API address

Rebuild frontend with the correct API base URL.

## `.env` changes did not apply

Recreate affected containers after changing environment variables.

## Permission denied

Check file ownership for runtime directories.

## Linux firewall blocked

Open `80/tcp` and `443/tcp`.

## Windows Docker Desktop issue

Restart Docker Desktop, verify WSL2 integration, and check available memory.
