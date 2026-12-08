#!/usr/bin/env bash
# Arms D — knob precedence (MUSTER_MAX_RETRIES vs --retries) and the `timeout` config
# claim: "caps ONE generated CLI API call end to end" vs a per-attempt cap.
set -u
S=/home/kara/.hermes/cache/scratch/mf-df-2034
export HOME=$S/home
MF="$S/build/bin/musterflow --no-dashboard --data-dir $S/dd"
REQ=$S/raw/reqlog.tsv
R=$S/raw

arm () {
  local name=$1; shift
  curl -s -o /dev/null http://127.0.0.1:20411/__reset
  local before after
  before=$(wc -l < "$REQ")
  local t0=$(date +%s.%N)
  "$@" > "$R/${name}.out" 2> "$R/${name}.err"
  local rc=$?
  local t1=$(date +%s.%N)
  after=$(wc -l < "$REQ")
  local wall=$(awk -v a=$t0 -v b=$t1 'BEGIN{printf "%.3f", b-a}')
  printf '%s\trc=%s\twall=%ss\tfixture_reqs=%s\n' "$name" "$rc" "$wall" "$((after-before))" | tee -a "$S/raw/arms.census"
  sed -n "$((before+1)),$((after))p" "$REQ" | sed "s/^/    req: /" >> "$S/raw/arms.requests"
}

# D1 write ceiling under MUSTER_MAX_RETRIES=5 + --retries 2 (which knob wins?)
arm d1_post_retries2_envmax5 env MUSTER_MAX_RETRIES=5 $MF --retries 2 retry-fixture-api itemsfail create-item-fail --name e1
# D2 write ceiling under MUSTER_MAX_RETRIES=1 + --retries 3 (does N extend past env?)
arm d2_post_retries3_envmax1 env MUSTER_MAX_RETRIES=1 $MF --retries 3 retry-fixture-api itemsfail create-item-fail --name e2
# D3 read ceiling under MUSTER_MAX_RETRIES=1 + --retries 3
arm d3_get_retries3_envmax1 env MUSTER_MAX_RETRIES=1 $MF --retries 3 retry-fixture-api always503 get-always503

# --- timeout claim: config `timeout 3` on a stalled upstream (accepts TCP, answers after 60s)
$MF config set timeout 3 > "$R/d4_config_set.out" 2> "$R/d4_config_set.err"
echo "config_set rc=$?" | tee -a "$S/raw/arms.census"
$MF config get timeout >> "$R/d4_config_get.out" 2>&1
arm d4_slow_timeout3 $MF retry-fixture-api slow get-slow
$MF config unset timeout > "$R/d5_config_unset.out" 2> "$R/d5_config_unset.err"
echo "config_unset rc=$?" | tee -a "$S/raw/arms.census"

# D6 stalled upstream with no config timeout but MUSTER_HTTP_TIMEOUT=2 (per-attempt env)
arm d6_slow_env_timeout2 env MUSTER_HTTP_TIMEOUT=2 $MF retry-fixture-api slow get-slow

# D7 dashboard-routing sanity: --retries survives routing (dashboard on :20412)
echo DONE >> "$S/raw/arms.census"
