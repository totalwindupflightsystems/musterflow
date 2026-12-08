#!/bin/bash
# Corrected generated-call arms + fresh surfaces: transform family + refresh
set -u
S=/home/kara/.hermes/cache/scratch/mf-df-1951
B=$S/build
OUT=$S/raw
M() { env HOME="$S/home" "$B/bin/musterflow" --data-dir "$S/dd" --dashboard-addr 127.0.0.1:20513 "$@"; }

for i in 1 2 3; do
  /usr/bin/time -f "%e" sh -c "env HOME=$S/home $B/bin/musterflow --data-dir $S/dd --dashboard-addr 127.0.0.1:20513 dogfood-items-api items list-items" > "$OUT/callc_${i}.out" 2> "$OUT/callc_${i}.err"
  echo "call$i rc=$? time=$(tail -1 "$OUT/callc_${i}.err")"
done
cat "$OUT/callc_1.out"

echo "=== FRESH ARM: transform family ==="
M transform --help > "$OUT/transform_help.txt" 2>&1; echo "transform --help rc=$?"
M transform list > "$OUT/transform_list.out" 2> "$OUT/transform_list.err"; echo "transform list rc=$?"; cat "$OUT/transform_list.out" "$OUT/transform_list.err"

echo "=== FRESH ARM: refresh (routed, no spec change) ==="
/usr/bin/time -f "%e" sh -c "env HOME=$S/home $B/bin/musterflow --data-dir $S/dd --dashboard-addr 127.0.0.1:20513 refresh dogfood-items-api" > "$OUT/refresh_plain.out" 2> "$OUT/refresh_plain.err"
echo "refresh rc=$? time=$(tail -1 "$OUT/refresh_plain.err")"; cat "$OUT/refresh_plain.out" "$OUT/refresh_plain.err" | head -6

echo "=== FRESH ARM: refresh --strict (flag DOC-034) ==="
M refresh dogfood-items-api --strict > "$OUT/refresh_strict.out" 2> "$OUT/refresh_strict.err"; echo "strict rc=$?"; head -4 "$OUT/refresh_strict.out" "$OUT/refresh_strict.err"

echo "=== FRESH ARM: refresh --tolerate routed (expected refusal per DOC-034?) ==="
M refresh dogfood-items-api --tolerate > "$OUT/refresh_tol.out" 2> "$OUT/refresh_tol.err"; echo "tolerate rc=$?"; head -4 "$OUT/refresh_tol.out" "$OUT/refresh_tol.err"

echo "=== help surfaces ==="
M refresh --help > "$OUT/refresh_help.txt" 2>&1; grep -E "tolerate|strict" "$OUT/refresh_help.txt"
cat /proc/loadavg > "$OUT/loadavg_walk.txt"
