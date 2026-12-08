#!/usr/bin/env bash
# Arms E — dashboard-routed retry control + --output-file behaviour (routed and failing).
set -u
S=/home/kara/.hermes/cache/scratch/mf-df-2034
export HOME=$S/home
MF="$S/build/bin/musterflow --no-dashboard --data-dir $S/dd"
MFR="$S/build/bin/musterflow --data-dir $S/dd --dashboard-addr 127.0.0.1:20412"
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

# E1 routed read with default retries (recovers)
arm e1_routed_default $MFR retry-fixture-api flaky get-flaky
# E2 routed read with --retries 0 (one attempt, fails)
arm e2_routed_retries0 $MFR --retries 0 retry-fixture-api flaky get-flaky
# E3 routed read, --retries 4 against always-503
arm e3_routed_retries4 $MFR --retries 4 retry-fixture-api always503 get-always503
# E4 routed call with --output-file json
arm e4_routed_outfile $MFR --output-file $S/raw/out_e4.json retry-fixture-api ok get-ok
ls -la $S/raw/out_e4.json >> "$S/raw/e4_filecheck" 2>&1
# E5 failing call with --output-file (is a file produced on failure?)
arm e5_fail_outfile $MF --retries 0 --output-file $S/raw/out_e5.json retry-fixture-api always503 get-always503
ls -la $S/raw/out_e5.json >> "$S/raw/e5_filecheck" 2>&1
# E6 routed write with --retries 2 against always-failing POST (replay under routing?)
arm e6_routed_post_retries2 $MFR --retries 2 retry-fixture-api itemsfail create-item-fail --name routed
echo DONE >> "$S/raw/arms.census"
