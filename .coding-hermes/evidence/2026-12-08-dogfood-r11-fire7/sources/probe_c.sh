#!/usr/bin/env bash
# Arms C — attempt-ceiling verification (DF-053 premise) + transient-status class coverage.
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

# C1 the decisive DF-053 arm: --retries 2 on a POST that ALWAYS fails -> attempt count
arm c1_post_retries2_alwaysfail $MF --retries 2 retry-fixture-api itemsfail create-item-fail --name one
# C2 --retries 5 on the same POST (does an explicit N above the engine default extend the ceiling?)
arm c2_post_retries5_alwaysfail $MF --retries 5 retry-fixture-api itemsfail create-item-fail --name two
# C3 --retries 1 on the same POST
arm c3_post_retries1_alwaysfail $MF --retries 1 retry-fixture-api itemsfail create-item-fail --name three
# C4 default on the same POST (documented: exactly one request)
arm c4_post_default_alwaysfail $MF retry-fixture-api itemsfail create-item-fail --name four
# C5 GET that always 500s, default retries: is 500 transient?
arm c5_get500_default $MF retry-fixture-api always500 get-always500
# C6 GET that always 429s, default retries
arm c6_get429_default $MF retry-fixture-api ratelimited get-ratelimited
# C7 GET always 503 with --retries 4
arm c7_get503_retries4 $MF --retries 4 retry-fixture-api always503 get-always503
# C8 GET always 503 default with MUSTER_MAX_RETRIES=5 (documented env override)
arm c8_get503_envmax5 env MUSTER_MAX_RETRIES=5 $MF retry-fixture-api always503 get-always503
echo DONE >> "$S/raw/arms.census"
