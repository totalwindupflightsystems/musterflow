#!/usr/bin/env bash
# Arms F — contradict the usage skill's stale claims with a live flow run.
set -u
S=/home/kara/.hermes/cache/scratch/mf-df-2034
export HOME=$S/home
MF="$S/build/bin/musterflow --no-dashboard --data-dir $S/dd"
R=$S/raw

# skill claim #3: "the Starlark env has exactly two globals: trigger and print; http_get is undefined"
cat > "$R/f1_flow.star" <<'STAR'
def main():
    resp = http_get("http://127.0.0.1:20411/ok")
    print("status:", resp["status"])
    data = json.decode(resp["body"])
    print("decoded ok:", data["ok"])
    sleep(0.05)
    print("sleep returned")

main()
STAR

$MF flow create skillclaim --source "$(cat "$R/f1_flow.star")" > "$R/f1_create.out" 2> "$R/f1_create.err"
echo "create_rc=$?" | tee -a "$S/raw/arms.census"
t0=$(date +%s.%N)
$MF flow run skillclaim > "$R/f1_run.out" 2> "$R/f1_run.err"
rc=$?
t1=$(date +%s.%N)
awk -v a=$t0 -v b=$t1 -v rc=$rc 'BEGIN{printf "f1_flow_http_globals\trc=%s\twall=%.3fs\n", rc, b-a}' | tee -a "$S/raw/arms.census"
cat "$R/f1_run.out" >> "$S/raw/arms.requests"
cat "$R/f1_run.err" >> "$S/raw/arms.requests"
echo DONE >> "$S/raw/arms.census"
