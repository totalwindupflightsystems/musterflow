#!/usr/bin/env bash
# Dogfood r11 fire7 probe — --retries retry-control semantics + --output-file on generated calls.
# One arm per section; per-arm rc, stdout, stderr, wall time and fixture request delta.
set -u
S=/home/kara/.hermes/cache/scratch/mf-df-2034
export HOME=$S/home
MF="$S/build/bin/musterflow --no-dashboard --data-dir $S/dd"
REQ=$S/raw/reqlog.tsv
R=$S/raw

arm () { # arm <name> <cmd...>
  local name=$1; shift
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

: > "$S/raw/arms.census"
: > "$S/raw/arms.requests"

# A1 default retries on a GET that fails once then recovers
arm a1_flaky_default $MF retry-fixture-api flaky get-flaky

# A2 --retries 0 on the same endpoint (now fluent: attempt 1 of this arm is a fresh counter? no - counter is cumulative per path)
arm a2_flaky_retries0 $MF --retries 0 retry-fixture-api flaky get-flaky

# A3 --retries 1
arm a3_flaky_retries1 $MF --retries 1 retry-fixture-api flaky get-flaky

# A4 --retries 3 against an endpoint that always 503s (measures attempt count + backoff cost)
arm a4_always503_retries3 $MF --retries 3 retry-fixture-api always503 get-always503

# A5 default retries on a POST (documented: POST sends exactly one request)
arm a5_post_default $MF retry-fixture-api items create-item --name alpha

# A6 --retries 2 on the same POST (documented: replay allowed, may duplicate a write)
arm a6_post_retries2 $MF --retries 2 retry-fixture-api items create-item --name beta

# A7 --retries 0 on a POST
arm a7_post_retries0 $MF --retries 0 retry-fixture-api items create-item --name gamma

# A8 --output-file .json on a successful GET
arm a8_outfile_json $MF --output-file $S/raw/out_a8.json retry-fixture-api ok get-ok
ls -la $S/raw/out_a8.json >> "$S/raw/a8_filecheck" 2>&1

# A9 --output-file .csv on a successful GET
arm a9_outfile_csv $MF --output-file $S/raw/out_a9.csv retry-fixture-api ok get-ok
ls -la $S/raw/out_a9.csv >> "$S/raw/a9_filecheck" 2>&1

# A10 unknown extension (no format) on a successful GET
arm a10_outfile_unknown $MF --output-file $S/raw/out_a10.weird retry-fixture-api ok get-ok
ls -la $S/raw/out_a10.weird >> "$S/raw/a10_filecheck" 2>&1

# A11 invalid --retries value
arm a11_retries_invalid $MF --retries notanint retry-fixture-api ok get-ok

# A12 perf warm: 5 successive successful GETs, wall per call
for i in 1 2 3 4 5; do
  t0=$(date +%s.%N)
  $MF --output-file "" retry-fixture-api ok get-ok > "$R/p_$i.out" 2> "$R/p_$i.err"
  rc=$?
  t1=$(date +%s.%N)
  awk -v a=$t0 -v b=$t1 -v i=$i -v rc=$rc 'BEGIN{printf "perf_warm_%s\t%.4f\trc=%s\n", i, b-a, rc}' | tee -a "$R/perf.warm"
done

# loadavg context
cat /proc/loadavg > "$R/loadavg"
echo DONE >> "$S/raw/arms.census"
