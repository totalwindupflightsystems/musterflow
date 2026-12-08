# Dogfood round 10 fire 2 — 2026-12-08 (tick musterflow-dogfood-2026-12-08-00-41-39)

Tested tree: HEAD fa8e521 at build time (product source identical to b2f7b04 and round 9's
8fa8f4d — `git diff b2f7b04..fa8e521 --name-only` outside `.coding-hermes/` is empty; the
records commits edd28ac/PM-fold landed during the walk and touch only board/log paths).
Binary built from `git archive HEAD` into scratch
`~/.hermes/cache/scratch/mf-df-20261208/src` (plain `go build`); scratch HOME
`~/.hermes/cache/scratch/mf-df-20261208/home` + `--data-dir` dd1/dd2. Real `~/.musterflow`
untouched (help output reads it read-only once before the scratch HOME was applied — noted).

Sibling deliveries this window (different tick labels, not duplicates): dogfood
2026-12-08-00-03-06 / 00-15-16 / 00-25-58 (round 10 proper — walked webhooks, filed
DF-059/DF-060). This fire walked ONE fresh documented surface none of them touched: the
flows REST API (GET /api/flows, POST /api/flows, POST /api/flows/<name>/run + error
contract). PM tick musterflow-pm-2026-12-08-00-22-03 (edd28ac) folded DF-056/DF-060 into
DF-055 mid-walk; DF-055 is the single pending owner of the install-skip class.

## Arms driven

### 1. Step 2b timed connect pair (re-derived for this tree)

`/usr/bin/time -v env HOME=$H mf connect dogfood-pets.json --data-dir <dd> --no-dashboard`
(raw/connect.times; loadavg sampled before/after each arm):

- COLD (pristine dd1) rc=0 wall=0.04s maxrss=43600KB
- WARM (dd1 again)   rc=0 wall=0.03s maxrss=43236KB
- COLD2 (pristine dd2) rc=0 wall=0.03s maxrss=44000KB

connect.times also carries the first triple: rc=1 arms pointing at the round-10 spec path
`specs/petstore.json`, which no longer exists in the archive (specs/ now holds generated
cli.md/dashboard.md). Those are VOID setup-misfire arms (the fixture path error), kept as
evidence; the valid triple above is the measurement. Round 9's 1.64 s first-connect still
does not reproduce; nothing probed is user-noticeably slow → no PERF row, no profiling.

### 2. Generated CLI calls (probe backend on 127.0.0.1:19981, scratch)

- list-pets rc=0 wall=0.025s (table output, raw/gcall_summary.json)
- get-pet 1 rc=0 wall=0.020s
- create-pet: first attempt with `-d` failed (`unknown shorthand flag`), corrected from
  live help to the documented `-b/--body`; then rc=0 wall=0.025s, backend 201 echoed.
- probe_backend.py hangs at interpreter exit AFTER writing its results (rig teardown bug —
  setsid+start_new_session double-session made the killpg miss the dummy sleeper; the
  180s tool timeout killed the wrapper, not the product). Evidence files intact; two
  orphaned `sleep(600)` pids reaped manually. Rig disclosure, not a product finding.

### 3. Flows REST API walk (fresh surface; dashboard :19961, boot 0.142s)

All verbs < 2 ms wall (raw/flows_api_summary.json). Documented contract HOLDS:
- GET /api/flows → 200 {"flows":[...]} (shape per integration-guide.md:323)
- POST /api/flows → 201 with flow echo (request {name,source,description} accepted)
- POST /api/flows/hello/run → 200 {"result":"42"} (docs:344 exact)
- unknown → 404 {"error":"flow \"nope\" not found"}; malformed JSON → 400
  {"error":"invalid JSON body"}; GET on run path → 405 (workflows.md:155 contract exact)
- compile-broken flow run → 404 {"error":"compile flow ..."} — the documented REST
  conflation (workflows.md:155 documents it as intended; DF-059's defect scope is /hooks
  + create-time validation, not this documented REST contract)

NEW DEFECT (filed DF-061): duplicate POST /api/flows {name: restflow, source: print(1)}
over an existing restflow returned **201 Created and silently replaced flows/restflow.star**
(raw/restflow.star.after-duplicate-post holds `print(1)`; the create had written
print(41+1)). specs/dashboard.md:81 says "create a NEW flow → 201"; overwrite semantics are
documented ONLY for the CLI verb (workflows.md:84 "flow create overwrites ... it is the
update" — CLI arm re-verified as documented design, rc=0 overwrite, not re-filed). No 409,
no replaced marker. Compounds with DF-053 (retries>=2 replays POST on transient failure →
a replayed create silently replaces a flow). REST create also accepts non-compiling source
(restbad → 201) — same mechanism DF-059 already owns; corroborated, not re-filed.

### 4. Install leg — SKIPPED (deterministic guard refusal, receipt material for DF-055)

`bash /home/kara/.hermes/scripts/bunker-qa.sh resolve /home/kara/musterflow` → pre-execution
refusal, byte-identical to sibling fires (raw/install_resolve.refusal):
"Blocked: the lifecycle guard could not scan this command or referenced script: the scan
budget was exhausted (remote reads at depth 1). ..." — command never ran. Host reachability
NOT the cause: `bunker status --all` (raw/bunker_status_all.txt) shows bunker-mvp ONLINE
(uptime 5d18h, 2/50 agents), 8 of 18 servers ONLINE; rc=2 aggregate is a malformed record
elsewhere in the census, stdout rows parsed regardless. Disposition: no new skip row —
DF-055 is the pending owner (PM tick edd28ac folded DF-056/DF-060 into it) and its ACs say
"if still blocked preserve the exact refusal and leave this task pending". Fresh-install
remains UNVERIFIED since d49da36 (2026-11-23).

## Pending-row pin decay check

- DF-053 (retry pin): anchor is the docs retry table + generated POST replay — product
  unchanged since measurement; pins hold by the empty product diff. Not re-run this fire.
- DF-054 (--version): round 10 re-derived at b2f7b04; product unchanged → pins hold.
- DF-057/DF-058 (MCP protocol): anchors are go-test assertions; product unchanged → hold.
- DF-059 (hooks 404 + create validation): round 10 measured the anchors at b2f7b04;
  product unchanged → hold. This fire ADDS the REST corroboration (create-compiles-nothing
  on POST /api/flows; documented REST run conflation is NOT part of the defect).

## Rows filed this fire

DF-061 (P2, bug): REST POST /api/flows silent overwrite with 201 — task_created event
1796690578773324382. Verified on disk before commit (exact-id jq count = 1; diff = +1 row,
+1 event, nothing else).
