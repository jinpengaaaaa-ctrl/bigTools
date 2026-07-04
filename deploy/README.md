# Dujiao-Next deployment bundle

Target server: `ubuntu@203.0.113.10`

## Initial HTTPS deployment

```bash
sudo mkdir -p /opt/bigtools
sudo chown "$USER":"$USER" /opt/bigtools
cd /opt/bigtools
sudo SHOP_DOMAIN=shop.example.com \
  API_DOMAIN=api.example.com \
  ADMIN_DOMAIN=admin.example.com \
  SUPPLIER_DOMAIN=supplier.example.com \
  bash install.sh domain
```

Endpoints:

- Storefront: `https://shop.example.com/`
- API health: `https://api.example.com/health`
- Admin: `https://admin.example.com/`
- Supplier: `https://supplier.example.com/` (reserved until enabled)

The generated administrator credentials are stored at
`/opt/bigtools/runtime/bootstrap-credentials.txt`.

## Switch to domains and HTTPS

Point these DNS records to your server IP, then run:

- `shop`
- `api`
- `admin`
- `supplier`

```bash
sudo SHOP_DOMAIN=shop.example.com \
  API_DOMAIN=api.example.com \
  ADMIN_DOMAIN=admin.example.com \
  SUPPLIER_DOMAIN=supplier.example.com \
  bash install.sh domain
```

Keep only `22`, `80`, and `443` open in the Tencent Cloud firewall.

## Operations

```bash
docker compose ps
docker compose logs -f --tail=100
sudo bash backup.sh
sudo bash update.sh
```

Backups are retained for 14 days in `backups/`.
The `dujiao-next-backup.timer` systemd timer runs a daily backup around 03:20.
