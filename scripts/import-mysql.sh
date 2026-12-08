#!/usr/bin/env bash
set -euo pipefail

if (($# > 1)); then
  echo "Usage: $0 [dump.sql]" >&2
  echo "Pass a SQL dump, or set SOURCE_MYSQL_* to dump a running host MySQL server." >&2
  exit 2
fi

if (($# == 0)) && ! command -v mariadb-dump >/dev/null 2>&1; then
  echo "mariadb-dump is required to export a live source database (Debian: apt install mariadb-client)." >&2
  exit 1
fi

if ! command -v podman >/dev/null 2>&1; then
  echo "Podman is required." >&2
  exit 1
fi
if ! command -v podman-compose >/dev/null 2>&1; then
  echo "podman-compose is required." >&2
  exit 1
fi

db_service="${MYSQL_SERVICE:-db}"
podman-compose -f compose.yml up -d "$db_service"

ready=0
for _ in {1..60}; do
  if podman-compose -f compose.yml exec -T "$db_service" sh -c \
    'MYSQL_PWD="$MARIADB_ROOT_PASSWORD" mariadb-admin ping -h 127.0.0.1 -u root --silent' \
    >/dev/null 2>&1; then
    ready=1
    break
  fi
  sleep 2
done
if ((ready == 0)); then
  echo "Podman MariaDB did not become ready." >&2
  exit 1
fi

if (($# == 1)); then
  if [[ ! -r "$1" ]]; then
    echo "Cannot read SQL dump: $1" >&2
    exit 1
  fi
  cat -- "$1"
else
  source_host="${SOURCE_MYSQL_HOST:-127.0.0.1}"
  source_port="${SOURCE_MYSQL_PORT:-3306}"
  source_user="${SOURCE_MYSQL_USER:-root}"
  source_database="${SOURCE_MYSQL_DATABASE:-ImgSrvr}"
  MYSQL_PWD="${SOURCE_MYSQL_PASSWORD:-}" mariadb-dump \
    --host="$source_host" \
    --port="$source_port" \
    --user="$source_user" \
    --single-transaction \
    --routines \
    --triggers \
    --events \
    --no-create-db \
    "$source_database"
fi | podman-compose -f compose.yml exec -T "$db_service" sh -c \
  'MYSQL_PWD="$MARIADB_ROOT_PASSWORD" exec mariadb -u root "$MARIADB_DATABASE"'
