#!/usr/bin/env bash
set -euo pipefail

# Горячий безопасный бэкап SQLite с ротацией на 14 дней.
# Добавьте в crontab: 30 3 * * * /opt/mineindex/deploy/backup.sh

DB_PATH="${DB_PATH:-/opt/mineindex/data/mcmon.db}"
BACKUP_DIR="${BACKUP_DIR:-/opt/mineindex/backups}"
STAMP="$(date -u +%Y%m%d_%H%M%S)"
TMP_DB="${BACKUP_DIR}/mcmon_${STAMP}.db"

mkdir -p "${BACKUP_DIR}"
sqlite3 "${DB_PATH}" ".backup '${TMP_DB}'"
gzip -f "${TMP_DB}"
find "${BACKUP_DIR}" -name 'mcmon_*.db.gz' -mtime +14 -delete

echo "Backup saved: ${TMP_DB}.gz"
