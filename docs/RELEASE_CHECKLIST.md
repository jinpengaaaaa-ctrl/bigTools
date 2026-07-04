# Release Checklist

Before publishing:

- `.env.example` exists and contains placeholders only.
- Real `.env` is ignored.
- Runtime directories are ignored.
- Database files are ignored.
- Uploaded files are ignored.
- Docs use `example.com` only.
- `docker compose config` passes with example configuration.
- Sensitive keyword scan has been reviewed.
- Public release archive contains no private backup package.
- Private backup package is outside the Git repository.
