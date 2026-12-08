#!/usr/bin/env bash
# fire12 probe3: tokenized dashboard C (:20215, dd3) — auth contract on export/import
set -u
R=/home/kara/.hermes/cache/scratch/mf-df-0623
BIN=$R/bin/musterflow
EV=$R/evidence
mkdir -p "$EV/raw" "$R/home4"

nohup env HOME="$R/home4" MUSTERFLOW_DASHBOARD_TOKEN=REDACTED-SCRATCH-DASHBOARD-TOKEN \
  "$BIN" start --data-dir "$R/dd3" --dashboard-addr 127.0.0.1:20215 > "$R/log_dash_c.txt" 2>&1 &
echo $! > "$R/pid_dash_c"

for i in $(seq 1 30); do
  h=$(curl -s -o /dev/null -w '%{http_code}' http://127.0.0.1:20215/api/health)
  [ "$h" = "200" ] && break
  sleep 0.5
done

DC=http://127.0.0.1:20215
# health is deliberately unauthenticated (docs + server.go comment)
curl -s -o "$EV/raw/tok_health.json" -w '%{http_code}' "$DC/api/health" > "$EV/raw/tok_health.code"
# export without token -> expect 401
curl -s -o "$EV/raw/tok_export_noauth.json" -w '%{http_code}' "$DC/api/export" > "$EV/raw/tok_export_noauth.code"
# export with bearer -> expect 200 + JSONL lines
curl -s -D "$EV/raw/tok_export_auth.headers" -o "$EV/raw/tok_export_auth.jsonl" -w '%{http_code}' \
  -H 'Authorization: Bearer REDACTED-SCRATCH-DASHBOARD-TOKEN' "$DC/api/export" > "$EV/raw/tok_export_auth.code"
# import without token -> expect 401
curl -s -o "$EV/raw/tok_import_noauth.json" -w '%{http_code}' -X POST "$DC/api/import" > "$EV/raw/tok_import_noauth.code"
# import with bearer -> expect {"imported":1}
curl -s -o "$EV/raw/tok_import_auth.json" -w '%{http_code}' \
  -X POST -H 'Authorization: Bearer REDACTED-SCRATCH-DASHBOARD-TOKEN' \
  -H 'Content-Type: application/x-ndjson' --data-binary @"$EV/raw/export_a.jsonl" \
  "$DC/api/import" > "$EV/raw/tok_import_auth.code"
echo PROBE3_DONE
