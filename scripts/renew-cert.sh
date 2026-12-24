#!/usr/bin/env bash
# Stores a Tailscale certificate for this machine in the cluster. Run it on the k3s node as
# root, weekly from cron; certificates last 90 days. The first time, then deploy with:
#   scripts/deploy.sh user@node --set tls.existingSecret=budget-tailscale-tls
set -euo pipefail
kubectl() { /usr/local/bin/k3s kubectl -n budget-manager "$@"; }
host=$(tailscale status --json --peers=false | sed -n 's/^ *"DNSName": "\(.*\)\.",*$/\1/p' | head -1)
[ -n "$host" ] || { echo "Tailscale is not connected on this machine" >&2; exit 1; }
dir=$(mktemp -d)
trap 'rm -rf "$dir"' EXIT
tailscale cert --cert-file "$dir/tls.crt" --key-file "$dir/tls.key" "$host"
kubectl create secret tls budget-tailscale-tls --cert="$dir/tls.crt" --key="$dir/tls.key" \
  --dry-run=client -o yaml | kubectl apply -f -
kubectl rollout restart deployment/envoy
echo "Certificate stored for https://$host:8443"
