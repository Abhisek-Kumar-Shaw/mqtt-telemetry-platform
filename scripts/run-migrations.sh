#!/bin/sh
set -eu

DB_HOST="${DB_HOST:-localhost}"
DB_PORT="${DB_PORT:-5432}"
DB_USER="${DB_USER:-iot_user}"
DB_NAME="${DB_NAME:-iot_platform}"
DB_SSLMODE="${DB_SSLMODE:-disable}"
DB_CONNECT_RETRIES="${DB_CONNECT_RETRIES:-30}"
DB_CONNECT_SLEEP_SECONDS="${DB_CONNECT_SLEEP_SECONDS:-2}"

export PGPASSWORD="${DB_PASSWORD:-}"
export PGSSLMODE="${DB_SSLMODE}"

psql_cmd() {
  psql -v ON_ERROR_STOP=1 -h "${DB_HOST}" -p "${DB_PORT}" -U "${DB_USER}" -d "${DB_NAME}" "$@"
}

echo "Waiting for PostgreSQL at ${DB_HOST}:${DB_PORT}/${DB_NAME}..."

attempt=1
until pg_isready -h "${DB_HOST}" -p "${DB_PORT}" -U "${DB_USER}" -d "${DB_NAME}" >/dev/null 2>&1; do
  if [ "${attempt}" -ge "${DB_CONNECT_RETRIES}" ]; then
    echo "PostgreSQL is still not ready after ${DB_CONNECT_RETRIES} attempts." >&2
    exit 1
  fi

  echo "Database not ready yet (${attempt}/${DB_CONNECT_RETRIES}); retrying in ${DB_CONNECT_SLEEP_SECONDS}s..."
  attempt=$((attempt + 1))
  sleep "${DB_CONNECT_SLEEP_SECONDS}"
done

bootstrap_needed="$(psql_cmd -tAc "SELECT CASE WHEN to_regclass('public.organizations') IS NULL THEN 'yes' ELSE 'no' END;")"

if [ "${bootstrap_needed}" = "yes" ]; then
  echo "Empty database detected. Bootstrapping schema from schema.sql..."
  psql_cmd -f /root/schema.sql

  if [ "${LOAD_SAMPLE_DATA:-false}" = "true" ]; then
    echo "Loading optional sample data from seed.sql..."
    psql_cmd -f /root/seed.sql
  fi
fi

psql_cmd <<'SQL'
CREATE TABLE IF NOT EXISTS schema_migrations (
    version TEXT PRIMARY KEY,
    applied_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
SQL

applied_count=0

for file in /root/migrations/*.sql; do
  [ -e "${file}" ] || continue

  version="$(basename "${file}")"
  already_applied="$(psql_cmd -tAc "SELECT 1 FROM schema_migrations WHERE version = '${version}';")"

  if [ "${already_applied}" = "1" ]; then
    echo "Skipping already applied migration: ${version}"
    continue
  fi

  echo "Applying migration: ${version}"
  psql_cmd -f "${file}"
  psql_cmd -c "INSERT INTO schema_migrations (version) VALUES ('${version}');"
  applied_count=$((applied_count + 1))
done

echo "Migration check complete. Applied ${applied_count} new migration(s)."
