#!/bin/bash
# Routed walk: all CLI calls through the running dashboard
set -u
S=/home/kara/.hermes/cache/scratch/mf-df-1951
B=$S/build
OUT=$S/raw
M() { env HOME="$S/home" "$B/bin/musterflow" --data-dir "$S/dd" --dashboard-addr 127.0.0.1:20513 "$@"; }

/usr/bin/time -f "%e" sh -c "env HOME=$S/home $B/bin/musterflow --data-dir $S/dd --dashboard-addr 127.0.0.1:20513 connect http://127.0.0.1:18099/openapi.json" > "$OUT/connect_cold_r.out" 2> "$OUT/connect_cold_r.err"
echo "cold_r rc=$? time=$(tail -1 "$OUT/connect_cold_r.err")"
for i in 1 2 3; do
  /usr/bin/time -f "%e" sh -c "env HOME=$S/home $B/bin/musterflow --data-dir $S/dd --dashboard-addr 127.0.0.1:20513 connect http://127.0.0.1:18099/openapi.json --tolerate" > "$OUT/connect_warm${i}r.out" 2> "$OUT/connect_warm${i}r.err"
  echo "warm${i}r rc=$? time=$(tail -1 "$OUT/connect_warm${i}r.err")"
done
head -3 "$OUT/connect_cold_r.out"
echo "--- list ---"
M list > "$OUT/list_r.out" 2> "$OUT/list_r.err"; echo "list rc=$?"; cat "$OUT/list_r.out"
echo "--- generated call x3 ---"
for i in 1 2 3; do
  /usr/bin/time -f "%e" sh -c "env HOME=$S/home $B/bin/musterflow --data-dir $S/dd --dashboard-addr 127.0.0.1:20513 dogfood-items items list-items" > "$OUT/call_${i}.out" 2> "$OUT/call_${i}.err"
  echo "call$i rc=$? time=$(tail -1 "$OUT/call_${i}.err")"
done
cat "$OUT/call_1.out"
