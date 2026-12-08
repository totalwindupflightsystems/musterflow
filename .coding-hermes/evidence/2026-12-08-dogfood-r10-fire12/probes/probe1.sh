#!/usr/bin/env bash
# fire12 probe 1: connect alpha+beta to dashboard A (cold/warm), then export/import arms
set -u
R=/home/kara/.hermes/cache/scratch/mf-df-0623
BIN=$R/bin/musterflow
EV=$R/evidence
mkdir -p "$EV/raw"
mf() { env HOME="$R/home1" "$BIN" "$@"; }
DA=http://127.0.0.1:20211
DB=http://127.0.0.1:20214

# --- connect alpha (COLD first connect into pristine dd1) ---
/usr/bin/time -v env HOME="$R/home1" "$BIN" connect http://127.0.0.1:20212/openapi.json \
  --data-dir "$R/dd1" --dashboard-addr "$DA" -n alpha \
  > "$EV/raw/connect_alpha.out" 2> "$EV/raw/connect_alpha.time"
echo $? > "$EV/raw/connect_alpha.rc"
/usr/bin/time -v env HOME="$R/home1" "$BIN" connect http://127.0.0.1:20213/openapi.json \
  --data-dir "$R/dd1" --dashboard-addr "$DA" -n beta \
  > "$EV/raw/connect_beta.out" 2> "$EV/raw/connect_beta.time"
echo $? > "$EV/raw/connect_beta.rc"

# --- A: list + export happy path ---
curl -s -o "$EV/raw/apis_a.json" -w '%{http_code}' "$DA/api/apis" > "$EV/raw/apis_a.code"
curl -s -D "$EV/raw/export_a.headers" -o "$EV/raw/export_a.jsonl" -w '%{http_code}' "$DA/api/export" > "$EV/raw/export_a.code"
wc -l < "$EV/raw/export_a.jsonl" > "$EV/raw/export_a.lines"
curl -s -o "$EV/raw/mcpinfo_a.json" -w '%{http_code}' "$DA/api/mcp/info" > "$EV/raw/mcpinfo_a.code"

# --- B: import the exported registry (fresh dashboard, restore story) ---
curl -s -o "$EV/raw/import_b.json" -w '%{http_code}' \
  -X POST -H 'Content-Type: application/x-ndjson' --data-binary @"$EV/raw/export_a.jsonl" \
  "$DB/api/import" > "$EV/raw/import_b.code"
curl -s -o "$EV/raw/apis_b.json" -w '%{http_code}' "$DB/api/apis" > "$EV/raw/apis_b.code"
curl -s -o "$EV/raw/mcpinfo_b.json" -w '%{http_code}' "$DB/api/mcp/info" > "$EV/raw/mcpinfo_b.code"
# real use on B: exported CLI group must work through B's dashboard too
mf exp-imp-alpha find-pets --data-dir "$R/dd2" --dashboard-addr "$DB" \
  > "$EV/raw/call_on_b.out" 2> "$EV/raw/call_on_b.err"
echo $? > "$EV/raw/call_on_b.rc"

# --- replace semantics: re-import same stream (idempotent restore) ---
curl -s -o "$EV/raw/import_b2.json" -w '%{http_code}' \
  -X POST -H 'Content-Type: application/x-ndjson' --data-binary @"$EV/raw/export_a.jsonl" \
  "$DB/api/import" > "$EV/raw/import_b2.code"
curl -s -o "$EV/raw/apis_b2.json" -w '%{http_code}' "$DB/api/apis" > "$EV/raw/apis_b2.code"

# --- replace-with-change: mutate one exported line (title), re-import, verify update not dupe ---
head -1 "$EV/raw/export_a.jsonl" | python3 -c "import sys,json; d=json.loads(sys.stdin.readline()); d['name']='alpha-RENAMED'; print(json.dumps(d))" > "$EV/raw/export_mut.jsonl" 2>> "$R/log_rig.txt"
tail -n +2 "$EV/raw/export_a.jsonl" >> "$EV/raw/export_mut.jsonl"
curl -s -o "$EV/raw/import_b3.json" -w '%{http_code}' \
  -X POST -H 'Content-Type: application/x-ndjson' --data-binary @"$EV/raw/export_mut.jsonl" \
  "$DB/api/import" > "$EV/raw/import_b3.code"
curl -s -o "$EV/raw/apis_b3.json" -w '%{http_code}' "$DB/api/apis" > "$EV/raw/apis_b3.code"

# --- error contract ---
curl -s -o "$EV/raw/exp_post.json" -w '%{http_code}' -X POST "$DA/api/export" > "$EV/raw/exp_post.code"
curl -s -o "$EV/raw/imp_get.json" -w '%{http_code}' "$DB/api/import" > "$EV/raw/imp_get.code"
curl -s -o "$EV/raw/imp_del.json" -w '%{http_code}' -X DELETE "$DB/api/import" > "$EV/raw/imp_del.code"
curl -s -o "$EV/raw/imp_empty.json" -w '%{http_code}' -X POST "$DB/api/import" > "$EV/raw/imp_empty.code"
printf 'not json at all\n' | curl -s -o "$EV/raw/imp_badjson.json" -w '%{http_code}' -X POST -H 'Content-Type: application/x-ndjson' --data-binary @- "$DB/api/import" > "$EV/raw/imp_badjson.code"
# mixed: one valid line + one malformed line — what lands?
head -1 "$EV/raw/export_a.jsonl" > "$EV/raw/mixed.jsonl"
printf 'GARBAGE-LINE\n' >> "$EV/raw/mixed.jsonl"
curl -s -o "$EV/raw/imp_mixed.json" -w '%{http_code}' \
  -X POST -H 'Content-Type: application/x-ndjson' --data-binary @"$EV/raw/mixed.jsonl" \
  "$DB/api/import" > "$EV/raw/imp_mixed.code"
curl -s -o "$EV/raw/apis_b4.json" -w '%{http_code}' "$DB/api/apis" > "$EV/raw/apis_b4.code"
# unknown /api path -> JSON 404 not HTML (catchall contract)
curl -s -o "$EV/raw/api_unknown.json" -w '%{http_code}' "$DA/api/nope" > "$EV/raw/api_unknown.code"

echo PROBE1_DONE
