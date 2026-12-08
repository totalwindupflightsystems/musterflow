#!/bin/bash
# automated end-to-end oauth login: start login, parse URL, drive authorize+callback
ROOT=/home/kara/.hermes/cache/scratch/mf-df7
export HOME=$ROOT/home
OUT=$ROOT/ev/login_e2e.out
rm -f $OUT
T0=$(date +%s%N)
$ROOT/bin/mf --data-dir $ROOT/dd1 auth login oauth-probe --client-id probe-client --client-secret probe-secret \
  --auth-url http://127.0.0.1:19901/authorize --token-url http://127.0.0.1:19901/token --redirect-port 19881 > $OUT 2>&1 &
PID=$!
URL=""
for i in $(seq 1 300); do
  URL=$(grep -o 'http://127.0.0.1:19901/authorize?[^ ]*' $OUT 2>/dev/null | head -1)
  [ -n "$URL" ] && break
  sleep 0.02
done
T1=$(date +%s%N)
LOC=$(curl -s -i "$URL" | grep -i '^location:' | sed 's/^[Ll]ocation: //' | tr -d '\r')
curl -s -o /dev/null "$LOC"
T2=$(date +%s%N)
wait $PID; RC=$?
T3=$(date +%s%N)
echo "url_ready_ms=$(( (T1-T0)/1000000 )) authorize_callback_ms=$(( (T2-T1)/1000000 )) total_ms=$(( (T3-T0)/1000000 )) rc=$RC" | tee $ROOT/ev/login_e2e.timing
tail -3 $OUT
