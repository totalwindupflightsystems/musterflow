#!/bin/bash
# Dogfood walk: launch probe backend + musterflow dashboard, connect, generated call, fresh arms
set -u
S=/home/kara/.hermes/cache/scratch/mf-df-1951
B=$S/build
OUT=$S/raw
mkdir -p "$OUT" "$S/home" "$S/dd"
cd "$B"

python3 /home/kara/musterflow/.hermes-nonexist 2>/dev/null # noop
nohup python3 /home/kara/musterflow/.coding-hermes/evidence/2026-11-16-dogfood-r7/echo_api.py 18099 > "$S/backend.log" 2>&1 &
echo $! > "$S/backend.pid"
sleep 0.7
curl -s -o /dev/null -w "openapi.json %{http_code}\n" http://127.0.0.1:18099/openapi.json

nohup env HOME="$S/home" ./bin/musterflow start --data-dir "$S/dd" --dashboard-addr 127.0.0.1:20513 > "$S/dash.log" 2>&1 &
echo $! > "$S/dash.pid"
sleep 2
curl -s -o /dev/null -w "dashboard_root %{http_code}\n" http://127.0.0.1:20513/ | tee "$OUT/dash_root.txt"
head -6 "$S/dash.log" > "$OUT/dash_boot.txt"

M="env HOME=$S/home $B/bin/musterflow --data-dir $S/dd"

# connect cold (pristine dd, first connect)
/usr/bin/time -f "%e" sh -c "env HOME=$S/home $B/bin/musterflow --data-dir $S/dd connect http://127.0.0.1:18099/openapi.json" > "$OUT/connect_cold.out" 2> "$OUT/connect_cold.err"
echo "connect_cold_rc=$?" >> "$OUT/connect_cold.err"
echo "connect_cold_time=$(cat "$OUT/connect_cold.err" | tail -1)"
# warm x3
for i in 1 2 3; do
  /usr/bin/time -f "%e" sh -c "env HOME=$S/home $B/bin/musterflow --data-dir $S/dd connect http://127.0.0.1:18099/openapi.json --tolerate" > "$OUT/connect_warm$i.out" 2> "$OUT/connect_warm$i.err"
  echo "warm$i rc=$? time=$(tail -1 "$OUT/connect_warm$i.err")"
done
cat "$OUT/connect_cold.out"
echo "--- list ---"
env HOME="$S/home" $B/bin/musterflow --data-dir "$S/dd" list 2>"$OUT/list.err" | tee "$OUT/list.out"
echo "list_rc=$?"
