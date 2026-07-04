#!/usr/bin/env sh
set -eu

OUT_DIR="${OUT_DIR:-../bigtools-backups}"
TS="$(date +%Y%m%d-%H%M%S)"
mkdir -p "$OUT_DIR"

tar --exclude='.git' \
  --exclude='node_modules' \
  --exclude='dist' \
  --exclude='coverage' \
  -czf "$OUT_DIR/bigtools-backup-$TS.tar.gz" .

echo "$OUT_DIR/bigtools-backup-$TS.tar.gz"
