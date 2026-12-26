# Dumps the database to FILE, then proves the copy is complete: it is restored into a
# temporary database, where every table must hold exactly the same records. FILE appears only
# if that succeeds. Used by the nightly job and by scripts/push-backup.sh.
# Usage: sh backup.sh FILE, with PGUSER and PGDATABASE set
set -eu
file=$1
check=${PGDATABASE}_backup_check
trap 'rm -f "$file.partial" "$file.live" "$file.copy"; dropdb --if-exists --force "$check" 2> /dev/null || true' EXIT

# One line for each table: its name, its number of records and a checksum of all of them.
tables="SELECT format('SELECT %L, count(*), md5(string_agg(md5(t::text), '''' ORDER BY t::text COLLATE \"C\")) FROM %s t', c.oid::regclass, c.oid::regclass)
  FROM pg_class c JOIN pg_namespace n ON n.oid = c.relnamespace
  WHERE c.relkind = 'r' AND n.nspname <> 'information_schema' AND n.nspname NOT LIKE 'pg\\_%'
  ORDER BY c.oid::regclass::text \\gexec"

# The dump and the checksums share one snapshot, so an entry saved meanwhile cannot differ.
FILE=$file.partial psql -X -q -At -v ON_ERROR_STOP=1 > "$file.live" << SQL
BEGIN ISOLATION LEVEL REPEATABLE READ READ ONLY;
SELECT pg_export_snapshot() AS snapshot \gset
\setenv SNAPSHOT :snapshot
\! pg_dump --format=custom --compress=9 --snapshot="\$SNAPSHOT" --file="\$FILE"
$tables
SQL

dropdb --if-exists --force "$check" 2> /dev/null
createdb "$check"
pg_restore --no-owner --exit-on-error --dbname="$check" "$file.partial"
echo "$tables" | psql -X -q -At -v ON_ERROR_STOP=1 -d "$check" > "$file.copy"

[ -s "$file.live" ] || { echo "no tables were found to back up" >&2; exit 1; }
if ! diff "$file.live" "$file.copy" >&2; then
  echo "the backup differs from the database, so it was not kept" >&2
  exit 1
fi
mv "$file.partial" "$file"
awk -F '|' '{ records += $2 } END { print "complete: " NR " tables, " records " records" }' "$file.live"
