# Backup and Restore

Public deployments should back up:

- `.env`
- runtime config
- database
- uploaded files
- Caddy config
- Docker Compose file

Keep backups outside the Git repository.

Example backup flow:

```bash
scripts/backup.sh
```

Example restore flow:

```bash
scripts/restore.sh /path/to/backup.tar.gz
```

Always test restore in a staging environment before relying on it for
production.
