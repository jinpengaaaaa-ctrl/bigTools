# bigTools supplier portal

The supplier portal will be a separate frontend served from:

`https://supplier.example.com`

Phase 1 intentionally contains no runnable supplier UI. The backend hard gate
`features.supplier_portal_enabled` remains disabled, and the production reverse
proxy may only serve a disabled placeholder response for this domain until
authentication, authorization, and isolation tests pass.

Required DNS record:

`supplier A <your-server-ip>`

The portal implementation will be added in the supplier frontend phase and
built from this directory.

## Local development

This frontend is intentionally independent from the user storefront and admin
console. It uses supplier-scoped API calls and stores supplier authentication in
`supplier_token`, never in `user_token` or `admin_token`.

```bash
corepack pnpm install --frozen-lockfile
corepack pnpm build
```
