#!/usr/bin/env bash
# Copies a compressed database dump to another machine once a week. Cron runs it every hour
# on the k3s machine. It does nothing if this week's copy is done, or if the other machine is
# away. Weeks start on Monday. scripts/setup-weekly-copy.sh installs it.
# Usage: push-backup.sh user@machine [--now]
set -euo pipefail
target=${1:?usage: push-backup.sh user@machine [--now]}
export KUBECONFIG=${KUBECONFIG:-$HOME/.kube/config} PATH=$PATH:/usr/local/bin
umask 077
cd "$(dirname "$0")" # with the key, the other machine's identity and the record of the last copy
exec 9> lock
flock --nonblock 9 || exit 0

week=$(date +%G-W%V)
[ "${2:-}" = --now ] || [ "$(cat sent 2> /dev/null)" != "$week" ] || exit 0
if ! nc -z -w 5 "${target#*@}" 22 2> /dev/null; then
  [ "${2:-}" != --now ] || { echo "${target#*@} is not reachable" >&2; exit 1; }
  exit 0
fi

database() { kubectl -n budget-manager exec postgres-0 -- "$@"; }

echo "$(date '+%F %T') copying to $target"
dir=$(mktemp -d)
trap 'rm -rf "$dir"; database rm -f /tmp/weekly.dump || true' EXIT
file=$dir/budget-$(date +%F).dump
# backup.sh keeps the dump only if every table in it holds the same records as the database.
database env PGUSER=budget PGDATABASE=budget sh -c "$(cat backup.sh)" sh /tmp/weekly.dump
database cat /tmp/weekly.dump > "$file"
[ "$(database sha256sum < /dev/null /tmp/weekly.dump | cut -d ' ' -f 1)" = "$(sha256sum < "$file" | cut -d ' ' -f 1)" ]
# rsync checks the copy and gives it its final name only once it is complete.
rsync --perms --times --timeout=60 \
  -e "ssh -i $PWD/key -o IdentitiesOnly=yes -o BatchMode=yes -o ConnectTimeout=10 -o StrictHostKeyChecking=yes -o UserKnownHostsFile=$PWD/known_hosts" \
  "$file" "$target:"
echo "$week" > sent
echo "$(date '+%F %T') copied $(basename "$file"), $(stat --format=%s "$file") bytes"
