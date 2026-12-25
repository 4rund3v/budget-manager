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

echo "$(date '+%F %T') copying to $target"
dir=$(mktemp -d)
trap 'rm -rf "$dir"' EXIT
file=$dir/budget-$(date +%F).dump
kubectl -n budget-manager exec postgres-0 -- pg_dump --username=budget --format=custom --compress=9 budget > "$file"
kubectl -n budget-manager exec -i postgres-0 -- pg_restore --list < "$file" > /dev/null
# rsync checks the copy and gives it its final name only once it is complete.
rsync --perms --times --timeout=60 \
  -e "ssh -i $PWD/key -o IdentitiesOnly=yes -o BatchMode=yes -o ConnectTimeout=10 -o StrictHostKeyChecking=yes -o UserKnownHostsFile=$PWD/known_hosts" \
  "$file" "$target:"
echo "$week" > sent
echo "$(date '+%F %T') copied $(basename "$file"), $(stat --format=%s "$file") bytes"
