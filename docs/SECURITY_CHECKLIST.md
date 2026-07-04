# Security Checklist

- Do not commit real `.env` files.
- Do not commit database files or dumps.
- Do not commit card secrets, orders, users, or uploads.
- Rotate secrets before public release if they were ever exposed.
- Use strong random Redis, JWT, payment, SMTP, and API secrets.
- Keep private backups encrypted when possible.
- Store private backups outside Git repositories.
- Review `git status` and `git diff --cached` before pushing.
- Scan for real domains, IPs, tokens, keys, and passwords.
