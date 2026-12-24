#!/usr/bin/env bash
# Proves that a dump can be restored, using a throwaway database.
# Usage: scripts/test-db.sh scripts/test-restore.sh budget-2027-01-03.dump
set -euo pipefail
dump=${1:?usage: scripts/test-db.sh scripts/test-restore.sh FILE}
address=${TEST_DATABASE_URL#*@}
port=${address#*:}
container=$(docker ps -q --filter "publish=${port%%/*}")
run() { docker exec -i "$container" "$@"; }
run createdb -h 127.0.0.1 -U postgres restored
run pg_restore -h 127.0.0.1 -U postgres --no-owner --exit-on-error -d restored < "$dump"
run psql -h 127.0.0.1 -U postgres -d restored -c "
  SELECT count(*) AS entries, max(occurred_on) AS latest_entry, (SELECT count(*) FROM accounts) AS accounts FROM entries"
