#!/usr/bin/env sh
set -eu

ARCHIVE="${1:-}"
if [ -z "$ARCHIVE" ] || [ ! -f "$ARCHIVE" ]; then
  echo "Usage: scripts/restore.sh /path/to/backup.tar.gz"
  exit 1
fi

echo "This will extract files into the current directory."
printf "Type RESTORE to continue: "
read -r confirm
[ "$confirm" = "RESTORE" ] || exit 1

tar -xzf "$ARCHIVE"
echo "Restore extraction complete. Review .env and runtime config before starting services."
