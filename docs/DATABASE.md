# Database

The default deployment can use SQLite mounted under `runtime/api/db`.

For SQLite:

```bash
mkdir -p runtime/api/db
```

Back up with:

```bash
sqlite3 runtime/api/db/app.db ".backup 'backup.db'"
```

If you use PostgreSQL or MySQL, configure the application accordingly and use
`pg_dump` or `mysqldump` for backups.

Never commit real database files or dumps.
