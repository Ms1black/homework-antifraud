#!/bin/sh
set -eu
export PGUSER=postgres PGHOST=db PGDATABASE=antifraud_test
psql -v ON_ERROR_STOP=1 -c 'CREATE TABLE IF NOT EXISTS applied_migrations (filename text primary key)'
for file in /migrations/*.sql; do
  name=$(basename "$file")
  if [ "$(psql -Atc "select count(*) from applied_migrations where filename='$name'")" = 0 ]; then
    psql -v ON_ERROR_STOP=1 -f "$file"
    psql -v ON_ERROR_STOP=1 -c "insert into applied_migrations values('$name')"
  fi
done
psql -v ON_ERROR_STOP=1 -c "UPDATE thresholds SET blocked=$BLOCK_THRESHOLD, normal=$NORMAL_THRESHOLD, trusted=$TRUSTED_THRESHOLD"
