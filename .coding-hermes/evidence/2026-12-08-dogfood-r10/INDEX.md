# Dogfood round 10 — 2026-12-08 (tick musterflow-dogfood-2026-12-08-00-25-58)

Tested tree: HEAD b2f7b04 (product source identical to 8fa8f4d tested in round 9 —
`git diff --name-only 8fa8f4d..HEAD` is empty outside `.coding-hermes/`, `docs/dogfood/`,
`skills/`, `.gitreins/`). Binary built from `git archive HEAD` into scratch
`~/.hermes/cache/scratch/mf-dog-20261208/src` (plain `go build`); scratch
HOME + `--data-dir`. Real `~/.musterflow` untouched.

Sibling lanes this window (sibling ticks, not duplicates): dogfood 2026-12-07-23-00-11
(round 9), dogfood 2026-12-07-23-48-42 (DF-056..058: install skip + MCP protocol),
QA 2026-12-07-23-48-54 (DF-055-class skip). Dogfood 2026-12-08-00-25-58 (this fire)
walked the webhook arm — no overlap with the MCP surface the 23:48 sibling drove.

## Arms driven

### 1. Controlled cold/warm connect pair (closes round 9's open question)

Commands (scratch pristine data-dirs, one scratch HOME):
- `mf connect specs/petstore.json --data-dir <pristine-1> --no-dashboard  # COLD first connect`
- same again into `<pristine-1>`                                          # WARM
- same into `<pristine-2>`                                                # COLD2

Numbers (raw/cold.time, raw/warm.time, raw/cold2.time):
- COLD wall=0.04s maxrss=43596KB rc=0
- WARM wall=0.02s maxrss=43300KB rc=0
- COLD2 wall=0.03s maxrss=43680KB rc=0

Verdict: no cold-start cliff exists for connect in a controlled pristine
environment (30-40 ms). Round 9's 1.64 s first-connect does not reproduce; it was
an uncontrolled-environment artifact, not a product cold path. No PERF row filed
(no user-noticeable wait on any probed operation); this entry records the bounding
pair instead.

### 2. Generated CLI call

Backend: python http.server on 127.0.0.1:19877 serving GET /pets (scratch).
`mf connect ... --base-url http://127.0.0.1:19877`; then
`mf --data-dir <dd> toy-pets pets list-pets` -> rc 0, pet JSON, wall=0.02s
(raw/call.time, raw/call.out).

### 3. Flow run

`flow create calc 'x=6; print(x*7)'`, `flow run calc` -> 42, rc 0, wall=0.01s
(raw/f1.out, raw/f1.time).

### 4. Webhook arm (fresh surface for this fire)

`flow create --webhook webhookflow` with a TOP-LEVEL `if trigger != None:`:
- create SUCCEEDS (no compile validation at create).
- `curl -X POST http://127.0.0.1:9876/hooks/webhookflow --data '{"pet":"rex"}'`
  -> HTTP 404 `{"error":"compile flow webhookflow: webhookflow.star:2:1: if statement not within a function"}`
  (raw/wh1.out). Matches docs/integration-guide.md:88's current-tense claim
  verbatim, including the error position — doc claim VERIFIED.
- Unknown hook: POST /hooks/nope -> HTTP 404 `{"error":"flow \"nope\" not found"}`
  (raw/wh404.out).
- GET /hooks/webhookflow -> HTTP 405 (docs: "POST only; other methods -> 405" — VERIFIED).

Corrected flow (trigger used inside a function body, per docs):
- `curl -X POST /hooks/whok --data '{"pet":"rex"}'` -> HTTP 404
  `{"error":"exec flow whok: unknown binary op: string + dict"}` (raw/wh3.out) —
  JSON payload arrives as a TYPED DICT, not a string; the flow runtime-errored on
  `trigger + str`. Status 404 again.
- `curl -X POST /hooks/whok --data 'plain text payload'` -> HTTP 200
  `{"result":"42"}` (raw/wh4.out) — happy path works; text payloads make trigger a
  string. Only the first print is returned in `result`.

Filing (DF-059): the /hooks/<name> handler maps EVERY flow-level failure — compile
error, runtime exec error, unknown flow — to HTTP 404 with an `{"error": ...}` body
and no distinguishing status/field; and flow create compiles nothing, so bad source
is accepted at create time and every subsequent trigger 404s. A REST client cannot
distinguish "hook does not exist" from "hook exists but its flow is broken".

### 5. DF-054 premise re-derived at HEAD (corroboration, no new row)

`git archive HEAD | tar -x` + `make build` (real HOME for toolchain):
- Makefile:10 runs `-ldflags "-X main.Version=$(git describe --always --dirty)"`
  -> `fatal: not a git repository` -> Version stamped empty.
- `./bin/musterflow --version` -> `Error: unknown flag: --version`, rc=1.
DF-054 (pending, P2) reproduces exactly at b2f7b04 via the same two-arm method.
Counter-arm: plain `go build` (no -X stamp) keeps main.Version=0.1.0 and
`--version` prints `musterflow version 0.1.0` rc=0 — consistent with DF-054's
mechanism (the Makefile stamp, not the archive).

### 6. Install leg — SKIPPED (deterministic guard refusal)

Attempt (this fire, per dispatch requirement):
- `bash /home/kara/.hermes/scripts/bunker-qa.sh resolve /home/kara/musterflow`
  -> pre-execution refusal, retry included:
  "Blocked: the lifecycle guard could not scan this command or referenced script:
  the scan budget was exhausted (remote reads at depth 1)."
- Same refusal as sibling fires 2026-12-07-23-48-42 (DF-056) and 23-48-54 QA
  (DF-055 owner). bunker-qa.sh is 465 KB text (< 1 MiB scan ceiling), 7261 lines;
  the refusal is deterministic across fires, not a transient timeout.
- Host reachability: `bunker list --server bunker-mvp` -> ONLINE with running
  agents (ci-e2e-01, cf-node). The default server bunker-las-03 answers
  "No agents found" (stale default, QA-MUSTERFLOW-2-R14 owns the line).
- One retry was performed by this fire before classifying skipped (skill rule);
  refusal reproduced byte-identically.

Disposition: SKIPPED-install-bunker filed as DF-060 citing owners DF-055 and
DF-056; fresh-install remains UNVERIFIED since the d49da36 battery (2026-11-23).

## Row census at filing time

Rows filed this fire: DF-059 (webhook 404 contract, P2), DF-060 (skip, P2).
