#!/usr/bin/env bash
# Builds the image, loads it into k3s on NODE over SSH (no registry needed) and installs or
# upgrades the Helm release there. Needs Docker here, and Helm on NODE.
# Usage: scripts/deploy.sh user@node [extra helm arguments]
set -euo pipefail
cd "$(dirname "$0")/.."
node=${1:?usage: scripts/deploy.sh user@node}
shift
# One shared connection, so SSH asks for a password at most once.
local=$(mktemp -d)
ssh() { command ssh -o ControlMaster=auto -o ControlPath="$local/ssh" -o ControlPersist=10m "$@"; }
remote=
cleanup() {
  [ -z "$remote" ] || ssh -n "$node" rm -rf "$remote"
  ssh -O exit "$node" 2> /dev/null || true
  rm -rf "$local"
}
trap cleanup EXIT

case $(ssh -n "$node" uname -m) in
  x86_64) platform=linux/amd64 ;;
  aarch64 | arm64) platform=linux/arm64 ;;
  *) echo "unsupported processor on $node" >&2; exit 1 ;;
esac
# Loading an image into k3s needs root. The password goes through standard input only.
password=
ssh -n "$node" sudo -n true 2> /dev/null || { read -rsp "sudo password on $node: " password; echo; }

tag=$(date +%Y%m%d-%H%M%S)
docker build --quiet --platform "$platform" -t "budget-manager:$tag" .
remote=$(ssh -n "$node" mktemp -d)
docker save "budget-manager:$tag" | gzip -1 | ssh "$node" "cat > $remote/image.tar.gz"
ssh -n "$node" "gunzip $remote/image.tar.gz"
printf '%s\n' "$password" | ssh "$node" "sudo -S -p '' k3s ctr images import $remote/image.tar"

tar -c chart | ssh "$node" "tar -x -C $remote"
address=$(ssh -n "$node" ip -4 route get 1.1.1.1 | sed -n 's/.* src \([0-9.]*\).*/\1/p')
extra=
[ $# -eq 0 ] || extra=$(printf '%q ' "$@")
ssh -n "$node" "set -e; export KUBECONFIG=\${KUBECONFIG:-\$HOME/.kube/config}
  helm upgrade --install budget-manager $remote/chart --namespace budget-manager --create-namespace \
    --set image.tag=$tag --set tls.ips={$address} $extra
  # Not helm --wait, which would hang on the backup volume until the first nightly backup.
  for name in statefulset/postgres deployment/budget deployment/envoy; do
    kubectl -n budget-manager rollout status \$name --timeout=180s
  done"
echo "Ready at https://$address:8443"
