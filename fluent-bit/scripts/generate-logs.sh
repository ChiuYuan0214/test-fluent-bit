#!/usr/bin/env sh
set -eu
mkdir -p logs
touch logs/records.log
while :; do
  printf '{"time":"%s","level":"info","message":"hello from local generator","seq":%s}\n' "$(date -Iseconds)" "$(date +%s%N)" >> logs/records.log
  sleep "${INTERVAL:-1}"
done
