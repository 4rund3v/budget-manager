#!/usr/bin/env bash
# Takes a fresh database dump, checks it, and copies it to another machine. Copy this file
# to the k3s node, set up an SSH key for the other machine, and add it to your crontab:
#   0 4 * * 0  $HOME/push-backup.sh user@machine:/backups/
set -euo pipefail
target=${1:?usage: push-backup.sh user@machine:/directory/}
export KUBECONFIG=${KUBECONFIG:-$HOME/.kube/config} PATH=$PATH:/usr/local/bin
umask 077
dir=$(mktemp -d)
trap 'rm -rf "$dir"' EXIT
file=$dir/budget-$(date +%F).dump
kubectl -n budget-manager exec postgres-0 -- pg_dump --username=budget --format=custom budget > "$file"
kubectl -n budget-manager exec -i postgres-0 -- pg_restore --list < "$file" > /dev/null
scp -p "$file" "$target"
echo "Copied $(basename "$file") to $target"
