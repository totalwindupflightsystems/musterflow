#!/bin/bash
# POST an item via generated CLI, then direct-mode refresh --strict (dashboard down per remedy)
set -u
S=/home/kara/.hermes/cache/scratch/mf-df-1951
B=$S/build
OUT=$S/raw
M() { env HOME="$S/home" "$B/bin/musterflow" --data-dir "$S/dd" --dashboard-addr 127.0.0.1:20513 "$@"; }

echo "=== generated create ==="
M dogfood-items-api items create-item --data '{"name":"probe item","status":"active"}' > "$OUT/create.out" 2> "$OUT/create.err"; echo "create rc=$?"; head -5 "$OUT/create.out" "$OUT/create.err"
echo "=== generated list (real data) ==="
M dogfood-items-api items list-items > "$OUT/call_data.out" 2>&1; echo "rc=$?"; cat "$OUT/call_data.out"
echo "=== backend saw it ==="
curl -s http://127.0.0.1:18099/_log | python3 -c "import json,sys; l=json.load(sys.stdin); print(json.dumps(l[-2:]))" > "$OUT/backend_log_tail.json"; cat "$OUT/backend_log_tail.json"

echo "=== direct-mode refresh --strict (documented flow: stop dashboard) ==="
kill "$(cat "$S/dash.pid")" 2>/dev/null; sleep 1
M2() { env HOME="$S/home" "$B/bin/musterflow" --data-dir "$S/dd" "$@"; }
/usr/bin/time -f "%e" sh -c "env HOME=$S/home $B/bin/musterflow --data-dir $S/dd refresh dogfood-items-api --strict" > "$OUT/refresh_strict_direct.out" 2> "$OUT/refresh_strict_direct.err"
echo "strict_direct rc=$? time=$(tail -1 "$OUT/refresh_strict_direct.err")"; head -5 "$OUT/refresh_strict_direct.out" "$OUT/refresh_strict_direct.err"
echo "=== config show after strict (opt-in persisted?) ==="
M2 config show > "$OUT/config_show_strict.txt" 2>&1; grep -iE "tolerate|strict" "$OUT/config_show_strict.txt" || echo "(no tolerate/strict key shown)"
echo "=== restart dashboard (persistence re-check) ==="
nohup env HOME="$S/home" "$B/bin/musterflow" start --data-dir "$S/dd" --dashboard-addr 127.0.0.1:20513 > "$S/dash2.log" 2>&1 &
echo $! > "$S/dash.pid"
sleep 2
M list > "$OUT/list_after_restart.out" 2> "$OUT/list_after_restart.err"; echo "list-after-restart rc=$?"; grep -E "dogfood-items-api|Endpoints" "$OUT/list_after_restart.out"
