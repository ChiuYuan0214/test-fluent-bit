#!/usr/bin/env sh
set -eu
mkdir -p logs
: "${LOG_FILE:=logs/records.log}"
ts="$(date +%Y%m%d-%H%M%S)"
cp "$LOG_FILE" "${LOG_FILE}.${ts}"
: > "$LOG_FILE"
echo "copytruncate rotated to ${LOG_FILE}.${ts}"
