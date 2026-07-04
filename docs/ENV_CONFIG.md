# Environment Configuration

Copy `.env.example` to `.env` and replace placeholders.

| Variable | Purpose |
| --- | --- |
| `COMPOSE_PROJECT_NAME` | Docker Compose project name. |
| `APP_URL` | Public storefront URL. |
| `API_URL` | Public API URL. |
| `ADMIN_URL` | Public admin URL. |
| `SUPPLIER_URL` | Public supplier portal URL. |
| `SHOP_DOMAIN` | Customer storefront domain, e.g. `shop.example.com`. |
| `ADMIN_DOMAIN` | Admin entry domain, e.g. `admin.example.com`. |
| `API_DOMAIN` | API domain, e.g. `api.example.com`. |
| `SUPPLIER_DOMAIN` | Supplier portal domain, e.g. `supplier.example.com`. |
| `ADMIN_PATH` | Admin path if admin is routed through the shop domain. |
| `DB_DRIVER` | Database type. Default public example is `sqlite`. |
| `DB_PATH` | SQLite path inside the app container. |
| `DB_HOST` | PostgreSQL/MySQL host if an external database is used. |
| `DB_PORT` | PostgreSQL/MySQL port. |
| `DB_NAME` | Database name. |
| `DB_USER` | Database user. |
| `DB_PASSWORD` | Database password placeholder. |
| `REDIS_PASSWORD` | Redis password. Use a long random value. |
| `JWT_SECRET` | JWT signing secret. Use a long random value. |
| `ADMIN_BOOTSTRAP_USERNAME` | Initial admin username for your own deployment flow. |
| `ADMIN_BOOTSTRAP_PASSWORD` | Initial admin password placeholder. Change immediately. |
| `SMTP_HOST` | SMTP server host. |
| `SMTP_PORT` | SMTP server port. |
| `SMTP_USERNAME` | SMTP username. |
| `SMTP_PASSWORD` | SMTP password or app password. |
| `SMTP_FROM` | Sender address. |
| `TELEGRAM_BOT_TOKEN` | Telegram bot token placeholder. |
| `TELEGRAM_WEBHOOK_SECRET` | Telegram webhook secret placeholder. |
| `PAYMENT_SECRET` | Generic payment callback secret placeholder. |
| `ALIPAY_SECRET` | Alipay secret placeholder. |
| `WECHAT_PAY_SECRET` | WeChat Pay secret placeholder. |
| `STRIPE_SECRET_KEY` | Stripe secret key placeholder. |
| `PAYPAL_CLIENT_SECRET` | PayPal client secret placeholder. |
| `STAGING_REDIS_PASSWORD` | Optional staging Redis password. |

Application-level secrets may also be configured in `runtime/config.yml`.
Never commit the real `.env` or real runtime config files.
