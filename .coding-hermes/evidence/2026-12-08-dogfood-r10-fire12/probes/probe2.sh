#!/usr/bin/env bash
# fire12 probe2: timed connect pair (pristine dd3, local mode) + timed export/import + loadavg
set -u
R=/home/kara/.hermes/cache/scratch/mf-df-0623
BIN=$R/bin/musterflow
EV=$R/evidence
mkdir -p "$EV/raw" "$R/dd3"
DA=http://127.0.0.1:20211
DB=http://127.0.0.1:20214

# timed COLD connect into pristine dd3 (local mode, fresh HOME3)
mkdir -p "$R/home3"
/usr/bin/time -v env HOME="$R/home3" "$BIN" connect http://127.0.0.1:20212/openapi.json \
  --data-dir "$R/dd3" --no-dashboard -n alpha \
  > "$EV/raw/connect_dd3_cold.out" 2> "$EV/raw/connect_dd3_cold.time"
echo $? > "$EV/raw/connect_dd3_cold.rc"
# timed WARM reconnect (idempotent same-spec)
/usr/bin/time -v env HOME="$R/home3" "$BIN" connect http://127.0.0.1:20212/openapi.json \
  --data-dir "$R/dd3" --no-dashboard -n alpha \
  > "$EV/raw/connect_dd3_warm.out" 2> "$EV/raw/connect_dd3_warm.time"
echo $? > "$EV/raw/connect_dd3_warm.rc"

# timed export samples on A (steady state, 2-conn registry)
for i in 1 2 3; do
  curl -s -o /dev/null -w '%{time_total} %{http_code}\n' "$DA/api/export" >> "$EV/raw/export_times.txt"
done
# timed import samples on B (same-ID replace each time)
for i in 1 2 3; do
  curl -s -o /dev/null -w '%{time_total} %{http_code}\n' \
    -X POST -H 'Content-Type: application/x-ndjson' --data-binary @"$EV/raw/export_a.jsonl" \
    "$DB/api/import" >> "$EV/raw/import_times.txt"
done
uptime > "$EV/raw/loadavg_probe2.txt"
echo PROBE2_DONE
