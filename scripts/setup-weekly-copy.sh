#!/usr/bin/env bash
# Makes the k3s machine copy a backup to this computer every week, and makes the first copy.
# Run it on the computer that receives the copies. It needs an SSH server and rsync. Running
# it again is safe, and is how to change the directory or this computer's address.
# Usage: scripts/setup-weekly-copy.sh user@node DIRECTORY
set -euo pipefail
cd "$(dirname "$0")"
node=${1:?usage: scripts/setup-weekly-copy.sh user@node DIRECTORY}
directory=$(realpath "${2:?usage: scripts/setup-weekly-copy.sh user@node DIRECTORY}")
[[ $directory != *[[:space:]\"]* ]] || { echo "the directory's path cannot have spaces or quotes" >&2; exit 1; }
address=$(getent ahostsv4 "${node#*@}" | awk 'NR == 1 { print $1 }')
here=$(ip -4 route get "$address" | sed -n 's/.* src \([0-9.]*\).*/\1/p')
receiver=$(command -v rrsync)
mkdir -p "$directory"
chmod 700 "$directory"

local=$(mktemp -d)
ssh() { command ssh -o ControlMaster=auto -o ControlPath="$local/ssh" -o ControlPersist=5m "$@"; }
trap 'ssh -O exit "$node" 2> /dev/null || true; rm -rf "$local"' EXIT

ssh "$node" 'umask 077; mkdir -p budget-backup; cat > budget-backup/push-backup.sh; chmod 700 budget-backup/push-backup.sh' < push-backup.sh
ssh "$node" 'umask 077; cat > budget-backup/backup.sh' < ../chart/files/backup.sh
echo "$here $(cut -d ' ' -f 1,2 /etc/ssh/ssh_host_ed25519_key.pub)" | ssh "$node" 'umask 077; cat > budget-backup/known_hosts'
key=$(ssh -n "$node" 'cd budget-backup; [ -f key ] || ssh-keygen -q -t ed25519 -N "" -C budget-backup -f key; cat key.pub')

# This key can only add files to that directory: no shell, no reading, no other place.
keys=~/.ssh/authorized_keys
mkdir -p ~/.ssh
touch "$keys"
grep -vF "$(cut -d ' ' -f 2 <<< "$key")" "$keys" > "$local/keys" || true
echo "from=\"$address\",restrict,command=\"$receiver -wo $directory\" $key" >> "$local/keys"
cat "$local/keys" > "$keys"
chmod 600 "$keys"

ssh -n "$node" "~/budget-backup/push-backup.sh $USER@$here --now
  (crontab -l 2> /dev/null | grep -v budget-backup/ || true
   echo '17 * * * * \$HOME/budget-backup/push-backup.sh $USER@$here >> \$HOME/budget-backup/log 2>&1') | crontab -"
ls -l "$directory"
