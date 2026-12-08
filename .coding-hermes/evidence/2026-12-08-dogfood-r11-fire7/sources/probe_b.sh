#!/usr/bin/env bash
# Arms B — failure paths with PRISTINE per-path counters (reset before each arm).
set -u
S=/home/kara/.hermes/cache/scratch/mf-df-2034
export HOME=$S/home
MF="$S/build/bin/musterflow --no-dashboard --data-dir $S/dd"
REQ=$S/raw/reqlog.tsv
R=$S/raw

arm () { # arm <name> <cmd...>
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

# B1 --retries 0 on a GET whose first attempt 503s: must not retry, must fail
arm b1_flaky_retries0 $MF --retries 0 retry-fixture-api flaky get-flaky
# B2 --retries 1 on the same: exactly one attempt, fail
arm b2_flaky_retries1 $MF --retries 1 retry-fixture-api flaky get-flaky
# B3 default on the same: retries, recovers, rc=0
arm b3_flaky_default $MF retry-fixture-api flaky get-flaky
# B4 --retries 2 on a POST whose first attempt 503s: documented replay (2 requests)
arm b4_post_retries2 $MF --retries 2 retry-fixture-api items create-item --name beta
# B5 default on the same POST: exactly one request, fail
arm b5_post_default $MF retry-fixture-api items create-item --name delta
# B6 --retries 0 on the same POST: one request, fail
arm b6_post_retries0 $MF --retries 0 retry-fixture-api items create-item --name eps
# B7 POST without a body (required requestBody) at default retries
arm b7_post_nobody $MF retry-fixture-api items create-item
echo DONE >> "$S/raw/arms.census"
