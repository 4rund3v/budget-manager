#!/usr/bin/env bash
# Replaces the app's database with a backup. The current database is kept under another name,
# and is only set aside once the backup has been restored completely.
# Usage: scripts/restore.sh user@node budget-2027-01-03.dump
set -euo pipefail
node=${1:?usage: scripts/restore.sh user@node FILE}
dump=${2:?usage: scripts/restore.sh user@node FILE}
namespace=${NAMESPACE:-budget-manager}
[ -s "$dump" ] || { echo "$dump is missing or empty" >&2; exit 1; }

local=$(mktemp -d)
ssh() { command ssh -o ControlMaster=auto -o ControlPath="$local/ssh" -o ControlPersist=10m "$@"; }
trap 'ssh -O exit "$node" 2> /dev/null || true; rm -rf "$local"' EXIT
kube() { ssh "$node" "KUBECONFIG=\${KUBECONFIG:-\$HOME/.kube/config} kubectl -n $namespace $*"; }
in_db() { kube "exec -i postgres-0 -- $*"; }
count='SELECT count(*) || $$ entries, the latest on $$ || coalesce(max(occurred_on)::text, $$no date$$) FROM entries'
entries() { echo "$count" | in_db psql -U budget -d "$1" -At; }

in_db dropdb -U budget --if-exists budget_restoring < /dev/null
in_db createdb -U budget budget_restoring < /dev/null
in_db pg_restore -U budget --no-owner --exit-on-error -d budget_restoring < "$dump"
echo "In use now: $(entries budget)"
echo "The backup: $(entries budget_restoring)"
read -rp "Type 'restore' to use the backup: " answer
[ "$answer" = restore ] || { in_db dropdb -U budget budget_restoring < /dev/null; echo "Nothing was changed."; exit 1; }

old=budget_before_$(date +%Y%m%d_%H%M%S)
kube "scale deployment/budget --replicas=0" < /dev/null
kube "wait --for=delete pod -l app=budget --timeout=60s" < /dev/null
in_db psql -U budget -d postgres --single-transaction -v ON_ERROR_STOP=1 << SQL
SELECT pg_terminate_backend(pid) FROM pg_stat_activity WHERE datname IN ('budget', 'budget_restoring');
ALTER DATABASE budget RENAME TO $old;
ALTER DATABASE budget_restoring RENAME TO budget;
SQL
# Starting the app also brings an older backup up to the current version.
kube "scale deployment/budget --replicas=1" < /dev/null
kube "rollout status deployment/budget --timeout=120s" < /dev/null
echo "Restored: $(entries budget). The earlier database is kept as $old."
