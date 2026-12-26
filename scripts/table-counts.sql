-- Lists every table with its number of records.
\pset tuples_only on
\pset format unaligned
\pset fieldsep ' '
SELECT format('SELECT %L, count(*) FROM %s', c.oid::regclass, c.oid::regclass)
FROM pg_class c JOIN pg_namespace n ON n.oid = c.relnamespace
WHERE c.relkind = 'r' AND n.nspname = 'public'
ORDER BY c.oid::regclass::text COLLATE "C" \gexec
