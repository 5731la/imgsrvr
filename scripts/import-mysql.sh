#!/usr/bin/env bash
set -euo pipefail

if (($# > 1)); then
  echo "Usage: $0 [dump.sql]" >&2
  echo "Pass a SQL dump, or set SOURCE_MYSQL_* to dump a running host MySQL server." >&2
  exit 2
fi

if docker compose version >/dev/null 2>&1; then
  compose=(docker compose)
elif command -v docker-compose >/dev/null 2>&1; then
  compose=(docker-compose)
else
  echo "Docker Compose is required (docker compose or docker-compose)." >&2
  exit 1
fi

db_service="${MYSQL_SERVICE:-db}"
"${compose[@]}" up -d "$db_service"

ready=0
for _ in {1..60}; do
  if "${compose[@]}" exec -T "$db_service" sh -c \
    'MYSQL_PWD="$MYSQL_ROOT_PASSWORD" mysqladmin ping -h 127.0.0.1 -u root --silent' \
    >/dev/null 2>&1; then
    ready=1
    break
  fi
  sleep 2
done
if ((ready == 0)); then
  echo "Docker MySQL did not become ready." >&2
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
  MYSQL_PWD="${SOURCE_MYSQL_PASSWORD:-}" mysqldump \
    --host="$source_host" \
    --port="$source_port" \
    --user="$source_user" \
    --single-transaction \
    --routines \
    --triggers \
    --events \
    --no-create-db \
    "$source_database"
fi | "${compose[@]}" exec -T "$db_service" sh -c \
  'MYSQL_PWD="$MYSQL_ROOT_PASSWORD" exec mysql -u root "$MYSQL_DATABASE"'
