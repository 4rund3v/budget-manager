#!/usr/bin/env bash
# Creates a login with its own ledger. Asks for the password.
# Usage: scripts/add-user.sh user@node NAME "Display name"
set -euo pipefail
node=${1:?usage: scripts/add-user.sh user@node NAME DISPLAY_NAME}
name=${2:?missing NAME, in lowercase}
display=${3:?missing DISPLAY_NAME}
read -rsp "New password for $name (10 characters or more): " password
echo
printf '%s\n' "$password" | ssh "$node" "export KUBECONFIG=\${KUBECONFIG:-\$HOME/.kube/config}
  kubectl -n budget-manager exec -i deploy/budget -- /server adduser $(printf '%q %q' "$name" "$display")"
echo "Created $name"
