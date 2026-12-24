#!/usr/bin/env bash
# Runs a command with TEST_DATABASE_URL pointing at a throwaway PostgreSQL.
# Data lives in memory and fsync is off, which is safe only because nothing is kept.
set -euo pipefail
id=$(docker run -d --rm -e POSTGRES_PASSWORD=test --tmpfs /var/lib/postgresql \
  -p 127.0.0.1::5432 postgres:18-alpine -c fsync=off -c max_connections=300)
trap 'docker stop -t 1 "$id" >/dev/null' EXIT
for _ in $(seq 100); do
  docker exec "$id" pg_isready -q -h 127.0.0.1 && break
  sleep 0.2
done
port=$(docker port "$id" 5432/tcp | head -1 | sed 's/.*://')
export TEST_DATABASE_URL="postgres://postgres:test@127.0.0.1:$port/postgres?sslmode=disable"
"$@"
