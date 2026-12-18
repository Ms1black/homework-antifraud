#!/bin/sh
set -eu
if [ -s /backup/original.dump ]; then
  pg_restore -U postgres -d antifraud_test -e --no-owner --no-acl /backup/original.dump
else
  for f in /base/00000[1-5]*.sql; do
    psql -U postgres -d antifraud_test -v ON_ERROR_STOP=1 -f "$f"
  done
fi
psql -U postgres -d antifraud_test -v ON_ERROR_STOP=1 -f /base/000006_permissions.sql
