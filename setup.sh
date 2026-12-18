#!/bin/sh
set -eu
cd "$(dirname "$0")"
if [ -e .env ]; then echo '.env СѓР¶Рµ СЃСѓС‰РµСЃС‚РІСѓРµС‚'; exit 0; fi
umask 077
while IFS='=' read -r name value || [ -n "$name" ]; do
  if [ "$name" = GEO_MODE ]; then echo "GEO_MODE=$value"; continue; fi
  [ "$value" = replace_me ] || continue
  printf '%s=%s\n' "$name" "$(openssl rand -hex 16)"
done < .env.example > .env
