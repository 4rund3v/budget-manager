#!/usr/bin/env bash
# Applies the migrations to TEST_DATABASE_URL and regenerates internal/postgres/models.
set -euo pipefail
cd "$(dirname "$0")/.."
export PATH="$PWD/bin:$PATH"
address=${TEST_DATABASE_URL#*@}
port=${address#*:}
export PSQL_HOST=127.0.0.1 PSQL_PORT=${port%%/*} PSQL_USER=postgres PSQL_PASS=test \
  PSQL_DBNAME=postgres PSQL_SSLMODE=disable
container=$(docker ps -q --filter "publish=$PSQL_PORT")
for file in internal/postgres/migrations/*.sql; do
  sed '/-- +goose Down/,$d' "$file" |
    docker exec -i "$container" psql -h 127.0.0.1 -U postgres -v ON_ERROR_STOP=1 -q --single-transaction
done
sqlboiler psql
