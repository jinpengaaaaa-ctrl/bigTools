# Domain and Caddy

Use your own DNS records:

```text
shop.example.com     A  your-server-ip
admin.example.com    A  your-server-ip
api.example.com      A  your-server-ip
supplier.example.com A  your-server-ip
```

Use `deploy/examples/Caddyfile.example` as a starting point. Do not commit your
production Caddyfile if it contains real domains or operational details.

After changing Caddy config:

```bash
docker compose exec -T caddy caddy validate --config /etc/caddy/Caddyfile
docker compose up -d --no-deps --force-recreate caddy
```
