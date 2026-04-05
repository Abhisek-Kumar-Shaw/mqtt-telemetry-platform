#!/bin/sh
set -eu

case "${1:-}" in
  ./ingestion|ingestion)
    if [ "${RUN_DB_MIGRATIONS:-true}" = "true" ]; then
      /root/run-migrations.sh
    fi
    ;;
esac

exec "$@"
