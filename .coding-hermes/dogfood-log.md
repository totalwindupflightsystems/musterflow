# MusterFlow Dogfood Log

## 2026-08-10 — Verdict: 🟡 PROMISING-BUT-ROUGH

- **Promise:** Connect an OpenAPI spec URL → get a CLI with subcommands for every endpoint, an HTTP MCP server for AI agents, and a Starlark workflow engine.
- **Reality:** The happy path genuinely works (connect 0.46s, real API calls, MCP tools/call, flows, webhooks, persistence). But the documented combined workflow breaks: starting the dashboard removes every generated API subcommand from the CLI (DF-001, P0), nested-object request bodies are sent as strings (DF-002, P1), and `--data-dir` is ignored by config/auth — a scratch-dir test run wrote a credential into the real `~/.musterflow/config.yaml` (DF-003, P1). The flagship integration guide has 5 wrong examples (DF-004).
- **Time-to-first-success:** ~1 min (build 40s + `connect petstore` 0.46s + first API call).
- **Top 3 findings:**
  1. DF-001 (P0): API subcommands vanish while dashboard runs.
  2. DF-002 (P1): nested object body fields serialized as JSON strings.
  3. DF-003 (P1): `--data-dir` not honored for config/auth → real config pollution.
- **Tasks written:** DF-001..DF-009 (9 tasks) in `.coding-hermes/board/tasks.jsonl`.
- **Artifacts:** `docs/dogfood/2026-08-10-integration.md`, `docs/dogfood/diagnostics.md`, `skills/musterflow-usage/SKILL.md`.
- **Foreman:** cooldown 7200s — no wake needed; will pick up DF-001..009 on next ticks.
- **Environment notes:** full `go test -short` currently fails 1 test (TestLoadSpecData_HTTPError) because port 19999 is occupied by `memoryd-test` (another project's leftover daemon) — see DF-009. Scratch run used `/tmp/dogfood-musterflow` (binary, data dirs, echo API). The real `~/.musterflow/config.yaml` was touched by the DF-003 bug during the run; the dogfood credential was removed afterwards (pre-existing `api/sk-test` entry left untouched).

## 2026-08-20 — Verdict: 🟡 PROMISING-BUT-ROUGH

- **Promise:** Connect an OpenAPI spec URL → get a CLI with subcommands for every endpoint, an HTTP MCP server for AI agents, and a Starlark workflow engine.
- **Reality:** The core promise now genuinely holds end-to-end — all round-1 P0/P1 fixes verified live (DF-001 CLI+dashboard coexistence, DF-002 nested bodies, DF-003 data-dir isolation, DF-006 export, DF-007 exit codes, GAP-004 payload, GAP-011/012 help+path params, GAP-014 newline). But the AI-agent surface (the second headline feature) has two P1 breaks: MCP tools are frozen at server start ("dynamic" claim false, DF-015) and tools/call fails on every array-returning endpoint (DF-016). Query array params are broken (DF-017), and the community catalog is a dead feature pointing at a 404 repo (DF-018).
- **Time-to-first-success:** ~2 min (build 40s + connect 88ms + first API call).
- **Top 3 findings:**
  1. DF-015 (P1): MCP "dynamic" registration false — tools/list frozen at start; new API needs dashboard restart (7 tools → 26 after restart).
  2. DF-016 (P1): MCP tools/call fails on array responses — README's own petstore example errors; CLI handles it fine.
  3. DF-017 (P1): query array params serialize as `[a b]` → HTTP 400.
- **Tasks written:** DF-015..DF-024 (10 tasks) in `.coding-hermes/board/tasks.jsonl` + event 228.
- **Artifacts:** `docs/dogfood/2026-08-20-integration.md`, `docs/dogfood/diagnostics.md` (round-2 section), `skills/musterflow-usage/SKILL.md` (v2.0, refreshed).
- **Foreman:** cooldown 21600s ≥ 14400s → woken via scheduler PUT CooldownS=900 (Enabled=true, not touched otherwise).
- **Environment notes:** scratch run in `/tmp/dogfood-mf-2026-08-20` (binary, data dirs, echo API on :18082). No pollution of `~/.musterflow` (DF-003 fix verified). Dashboard was stopped/restarted several times during the run; final state: stopped.
2026-09-01 | PROMISING-BUT-ROUGH | 12s t2fs | friction 7 | 5 findings
2026-09-04 | PROMISING-BUT-ROUGH | 21s t2fs | friction 8 | 5 findings

2026-09-07 | PROMISING-BUT-ROUGH | 6s t2fs | friction 10 | 5 findings

## 2026-09-10 — Verdict: 🟡 PROMISING-BUT-ROUGH (round 4)

- **Promise:** Connect an OpenAPI spec → instant CLI + MCP tool server + Starlark workflow engine.
- **Reality:** Core product genuinely works now — flagship petstore path verified end-to-end (create→read→find via CLI; tools/call incl. arrays via MCP; webhook→flow→JSON result), all six output formats, export/import, auth masking. Five round-2/3 P1s verified FIXED (DF-015/016/017/020/024). What remains: MCP removal still stale-until-restart (3rd run), workflows still cannot call any API (architectural — interpreter has zero builtins), and the fresh-machine install dead-ends at the private engine with a resolver that exits 0 on failure (first bunker-verified install leg).
- **Time-to-first-success:** ~3 min on a dev box (build 45s + connect 1.4s); BLOCKED from a truly fresh machine (DF-031).
- **Top 3 findings:** DF-029 (P1, 3rd run) MCP stale on disconnect; DF-030 (P1) no API-call builtins in flows; DF-031/032 (P1) install wall + exit-0 resolver.
- **Tasks written:** DF-029..DF-036 (8) in `.coding-hermes/board/tasks.jsonl` + events 375-382.
- **Artifacts:** `docs/dogfood/2026-09-10-integration.md`, `docs/dogfood/diagnostics.md` (round-4 section), `skills/musterflow-usage/SKILL.md` (v3.0).
- **Foreman:** cooldown 43200s → woken via scheduler PUT CooldownS=900 (Enabled untouched).
- **Environment notes:** scratch run in /tmp/dogfood-mf (data, data2, data3 dirs); one accidental connect wrote the real ~/.musterflow registry — reverted same-session (disconnect 715e581e0d464caa), real config/auth untouched (DF-003 fix verified again on the way out). Bunker leg: las-bunker-03 agent c90960ec, cloned from GitHub OK, install blocked at private engine, agent destroyed (no smoke possible — no documented smoke for a non-building install, itself part of DF-031). Test pet 90210 (DogfoodDog) left in the public petstore3 sandbox DB — harmless, upstream demo data.

2026-10-01 | PROMISING-BUT-ROUGH | t2fs ~2min dev-box | friction 6 | 5 new rows (DF-039..043) + 3 cross-evidence notes

## 2026-10-01 — Verdict: 🟡 PROMISING-BUT-ROUGH (round 6, lane musterflow-docs)

- **Promise:** Connect an OpenAPI spec → instant CLI + MCP tool server + Starlark workflow engine.
- **Reality (HEAD 5a842da, no code commits since 09-10):** CLI product solid — quickstart works live (petstore upstream recovered), all six formats incl. TYPED parquet, full MCP initialize→tools/call handshake, dynamic ADD + dynamic completion hold, and four reopened/fixed rows verified at HEAD (DF-022 dead flags gone, DF-024 name-or-id, DF-028 flow template file exists, DF-032 resolver exits 1 honestly). The agent-facing surface leaked the round's value: MCP tools collide across APIs (bare operationIds, last-connect-wins dispatch — new P1 DF-039) and auth is split-brained (auth add→config.yaml vs --auth→system keychain; wire-proven zero credentials ever sent — new P1 DF-040).
- **Time-to-first-success:** ~2 min on a dev box (build 40s warm + connect 0.6s); fresh machine still BLOCKED at the private engine (DF-031), though the failure is now loud (DF-032 fixed).
- **Top 3 findings:** DF-039 (P1) MCP tool-name collisions silently reroute tool calls; DF-040 (P1) split-brain auth — musterflow-stored credentials never reach the wire (header-echo proof; engine-store bridge works); DF-029 (P1, 4th run) stale tools after disconnect, now compounded by DF-039's shadowing.
- **Tasks written:** DF-039..DF-043 (5 rows) + cross-evidence notes on DF-029/030/036 in `.coding-hermes/board/tasks.jsonl`.
- **Artifacts:** `docs/dogfood/2026-10-01-integration.md`, `docs/dogfood/diagnostics.md` (round-6 section), `skills/musterflow-usage/SKILL.md` (v3.1.0).
- **Perf:** connect 26ms cold-fresh-HOME / ~10ms warm; generated call 19ms local / 12ms dashboard-routed — nothing slow enough to file.
- **Foreman:** NOT woken per 2026-09-09 fleet law (21600s pin floor); rows picked up at normal cadence.
- **Environment notes:** fully isolated scratch HOMEs (/tmp/dogfood-mf-r6/home{,2,3}); real ~/.musterflow untouched. Bunker leg SKIPPED with explicit row (DF-043): all bunker hosts refuse ssh keys, no bunkerd credential obtainable, CLI has zero registered servers. Petstore3 usage read-only. All scratch servers destroyed at run end.

2026-11-16 | PROMISING-BUT-ROUGH | t2fs 146ms (5-run median, local spec) | friction 5 | 3 rows (DF-044, DF-045, PERF-001) + 2 notes | run musterflow-dogfood-2026-11-16-18-27-37

## 2026-11-16 — Verdict: 🟡 PROMISING-BUT-ROUGH (round 7, HEAD 80119d1)

- **Promise:** Connect an OpenAPI spec → instant CLI + MCP tool server + Starlark workflow engine.
- **Reality:** Happy paths hold and are fast (connect 93ms, first call 53ms, 40 extra APIs cost +4.6ms startup, MCP array responses now correct, /metrics honest, export/import round-trip 42→42 idempotent, flows + webhook exactly as documented). All the discomfort is in the failure paths: non-idempotent POST retried on 5xx (3 duplicate rows from one command), a stalled peer freezing a call for 90s with SIGINT ignored and no timeout knob, and a lock-conflicted CLI fallback reporting "No APIs connected." with rc=0.
- **Time-to-first-success:** 146ms median (5/5 rc=0) from a pristine data dir with a local spec; 0.56s against the remote petstore URL.
- **Top 3 findings:** PERF-001 (P1) 90.4s uninterruptible stall, 3×30s attempts, `config set timeout` does not exist; DF-044 (P1) POST replayed on 5xx → duplicate writes; DF-045 (P1) empty-registry lie + `unknown command` masking a DuckDB lock held by a dashboard on a non-default port.
- **Tasks written:** DF-044, DF-045, PERF-001 + evidence notes on DF-040 (wire-proof re-verified; `--auth` advises flags that don't exist) and DF-043 (bunker still unrunnable: "no active server", no credential).
- **Artifacts:** `docs/dogfood/2026-11-16-integration.md`, `docs/dogfood/diagnostics.md` (round-7 section), `skills/musterflow-usage/SKILL.md` (v3.2.0, pitfalls 15-17).
- **Environment notes:** isolated `--data-dir` + `HOME` in `~/.hermes/cache/scratch/mf-1816`; probe backends = own OpenAPI CRUD API (ThreadingHTTPServer), TCP black hole for stall probes; dashboard on :19876, scratch only. Real `~/.musterflow` untouched. Two harness bugs found and fixed in-flight (single-threaded HTTP probe server; secret redaction on the terminal misread as product masking — resolved by sha256 comparison).

## 2026-11-23 — Verdict: 🟡 PROMISING-BUT-ROUGH (round 8, HEAD d49da36)

- Tick: musterflow-dogfood-2026-11-23-14-15-27 (first fire, delivery 1)
- **Promise:** Connect an OpenAPI spec → instant CLI + MCP tool server + Starlark workflow engine.
- **Reality:** First round to drive the post-3cf99b4 bearer-auth contract, the MCP surface end to end, and all three flow-invocation paths (CLI / dashboard API / webhook) in one session — all held, and every documented error message matched the product verbatim. New friction is auth-shaped: the CLI has no documented way to present the dashboard token and degrades a tokened-dashboard 401 into `unknown command "<api>"` (DF-052, P2). Still live at HEAD: API-CATCHALL (unknown `/api/*` → 200 HTML, tokened and token-free), FLOWERR-PATHLEAK (relative path echo `data/flows/nope.star`), PERF-001 (no timeout key). Verified fixed at HEAD: DF-045 lock hint (actionable, names PID + remedy), DF-051 output formats, catalog backend (d496d8d).
- **Time-to-first-success:** connect cold local spec 0.22s rc=0 (pristine data dir); remote petstore v2 0.57s rc=0; CLI call 0.05–0.08s; flow run 1.03s including a sleep(1) (~30ms engine). Nothing user-noticeably slow — no perf row this fire.
- **Top findings:** DF-052 (P2, new) CLI vs tokened dashboard; 3 pending rows re-verified live with evidence notes.
- **Install leg:** bunker-qa.sh launched detached battery on bunker-mvp agent c686f0f2 (first run since round 7 — the "no active server" state ended); collect at tick close rounds this entry.
- **Artifacts:** `docs/dogfood/2026-11-23-integration.md`, `docs/dogfood/diagnostics.md` (round-8 section), `.coding-hermes/evidence/2026-11-23-dogfood-r8/` (raw HTTP/MCP captures + probe backend script).
- **Environment notes:** scratch HOME + `--data-dir` in `~/.hermes/cache/scratch/mf-dog-20261123`; dashboard :20981 bearer token (scratch-only throwaway). Real `~/.musterflow` untouched. One harness bug fixed in-flight (probe query parser crashed on empty query → product's 3× retry read as EOF before any product arm ran); disclosed in evidence INDEX.

## 2026-11-23 — install-leg round-out (same tick, battery collected)

- Tick: musterflow-dogfood-2026-11-23-14-15-27 (collector leg of the round-8 fire)
- **Install verdict: RAN, not SKIPPED** — the round-6/7-era "no active server" state ended. bunker-qa.sh launch on bunker-mvp → agent c686f0f2, full battery completed and collected the same tick. Clean-machine grades: fresh-install OK (go build ./... after go 1.27.4 bootstrap), lint/go vet OK, tests OK, docker_build OK, chaos-corruption OK — at HEAD d49da36 (the parked tree the launcher synced, same commit the round-8 use-run drove).
- **Not clean, attributed:** ci-pass FAIL = act dies pre-job on this host (preflight `act=no`; known bunker-mvp limitation, harness leg not product); compose_config FAIL = the repo's own fail-closed `${MUSTERFLOW_DASHBOARD_TOKEN:?}` meeting a token-less cell env (correct strictness, cell-env gap); docker-deploy + chaos-shutdown SKIPPED by the harness safety gate (controller is the live Hermes host); ui-probe + chaos-errorpath INFO = harness expectation artifacts (start ran under the battery's invocation shape); chaos-resource UNVERIFIED = ulimit cap killed the suite (cap artifact, not a repo verdict).
- **DF-043:** blocker resolved by infra, evidence note added; boardctl refuses terminal status without a gitreins evidence-run-id (TR-251) and this battery is not a gitreins run — status left to the foreman deliberately.
- **Evidence:** `.coding-hermes/evidence/qa-20261123T151132Z/` (28 persisted rows, EVIDENCE-SHA256=3c7db51cbb42dc1881e821ede22d70d4b3913de2aa0108491b50fbc267d04a54).

## 2026-12-07 — Verdict: PROMISING-BUT-ROUGH (round 9)

- Tick: musterflow-dogfood-2026-12-07-23-00-11
- Tested product commit 8fa8f4d in scratch: connected an OpenAPI service, performed a generated GET, created and ran a flow yielding 42, initialized MCP, and searched the catalog. The generated GET and flow worked; this run did not fully re-walk all MCP and webhook behaviors.
- Previously closed DF-044 default write retry, PERF-001 timeout and interrupt, DF-052 auth refusal, API-CATCHALL and FLOWERR-PATHLEAK were checked on the probed paths. An explicit write replay option caused three commits for `--retries 2`; DF-053 asks for review. The guide explicitly specifies N as the read ceiling, so a direct documented write-ceiling contradiction is not established. DF-054 records a non-git archive build whose `--version` flag disappears.
- Fresh-install bunker leg SKIPPED: the lifecycle guard blocked scanning `bunker-qa.sh` (scan budget exhausted); the command did not run. Bunker-mvp reported online, so no host-offline conclusion is justified. DF-055 records the exact blocker. The older d49da36 install does not cover subsequent product changes.
- Performance: first connect 1.64s, subsequent fresh-directory connects 0.037/0.037/0.050s; cause of the first result is unknown, and a controlled cold/warm pair for the same operation was not established. No PERF row. Scratch evidence: `.coding-hermes/evidence/2026-12-07-dogfood-r9/`.
- DuckBrain correction record: `/dogfood/musterflow-dogfood-2026-12-07-23-00-11-correction`, ID 26de558b-c08c-4637-a5f6-fd785b447e5b; it corrects the earlier unsupported shippable, performance-cause, and retry-table claims.
## 2026-12-08 — Verdict: PROMISING-BUT-ROUGH (round 10, HEAD b2f7b04)

- Tick: musterflow-dogfood-2026-12-08-00-25-58 (siblings this window: dogfood 23-00-11 / 23-37-51 / 23-48-42, QA 23-48-54 — different labels, no reuse this fire)
- **Promise:** Connect an OpenAPI spec → instant CLI + MCP tool server + Starlark workflow engine.
- **Reality:** Tested tree HEAD b2f7b04 is product-identical to round 9's 8fa8f4d (diff is records-only), so this fire walked ONE fresh surface: webhooks. Happy path works: `POST /hooks/whok` with a text payload → 200 `{"result":"42"}`; `flow run` 42 in 0.01s; generated CLI call returns the backend JSON in 0.02s. The webhook failure contract is the finding (DF-059): compile error, runtime exec error and unknown flow all return HTTP 404 with only `{"error": "..."}` — indistinguishable by status — and `flow create` compiles nothing, so bad source succeeds at create and every trigger then 404s. Error-position messages otherwise match the integration guide verbatim (top-level `if trigger != None:` refusal reproduced exactly; GET → 405 as documented; JSON payload arrives as a typed dict — `"trigger=" + trigger` exec-errors).
- **Performance (Step 2b):** Controlled cold/warm connect pair in pristine data-dirs: COLD 0.04s / WARM 0.02s / pristine-2 0.03s, maxrss ~43 MB. Round 9's unexplained 1.64s first connect does NOT reproduce in a controlled environment — bounded as an environment artifact, not a product cold path. Nothing probed is slow enough for a user to feel → no PERF row; no profiling justified. Bounding pair recorded in the evidence INDEX.
- **Install leg: SKIPPED** (never a silent pass): `bunker-qa.sh resolve` refused again by the lifecycle scan-budget guard, byte-identical across this fire's retry — deterministic, script is a 465 KB/7261-line text file under the guard's 1 MiB ceiling, so it never becomes scannable. Host reachability is NOT the cause: `bunker list --server bunker-mvp` shows the server online with running agents. Filed DF-060 citing owners DF-055 (mechanism) and DF-056 (prior tick skip). Fresh-install remains UNVERIFIED since d49da36 (2026-11-23).
- **DF-054 re-derived at HEAD:** archive + `make build` → `fatal: not a git repository` → Version stamped empty → `--version` = "Error: unknown flag: --version" rc=1; plain `go build` counter-arm prints 0.1.0 rc=0. Row premise holds; stays pending for the Makefile fix.
- **Top findings:** DF-059 (P2, new, webhook 404 conflation + no create-time compile validation), DF-060 (P2, skip record). Rows+events verified on disk (events 1795261490827358475/476).
- **DuckBrain:** `/dogfood/musterflow-dogfood-2026-12-08-00-25-58` (ID 1f6265fc-1b6c-4e1f-8135-30841b96cf63), namespace musterflow, readback verified on event/2026-12/current.jsonl.
- **Time-to-first-success:** connect 0.04s → first webhook 200 within ~2 min of dashboard start (one compile-lazy detour, self-corrected per docs).
- **Artifacts:** `.coding-hermes/evidence/2026-12-08-dogfood-r10/` (INDEX.md + raw/). No docs/dogfood integration doc this fire: product unchanged and the webhook surface was already documented in earlier rounds' guides; INDEX carries the round's evidence. Foreman: cooldown 7200s (< 14400) — not woken.
## 2026-12-08 — Verdict: PROMISING-BUT-ROUGH (round 10 fire 2)

- Tick: musterflow-dogfood-2026-12-08-00-41-39 (siblings 00-03-06 / 00-15-16 / 00-25-58 each recorded; this is the fourth delivery of the lane tonight)
- **Promise:** Connect an OpenAPI spec → instant CLI + MCP tool server + Starlark workflow engine.
- **Reality:** Tested tree fa8e521 is product-identical to round 9/10's 8fa8f4d/b2f7b04 (records-only diff), so this fire walked ONE fresh documented surface none of tonight's deliveries touched: the flows REST API (GET/POST /api/flows, POST /api/flows/<name>/run + error contract). The documented contract holds end to end — list/create/run shapes match integration-guide.md verbatim; 400 invalid-JSON, 404 unknown, 405 non-POST, and the run-path 404 conflation match workflows.md:155 exactly (documented design — NOT part of DF-059's defect scope). New finding DF-061 (P2): duplicate POST /api/flows silently OVERWRITES an existing flow and returns 201 Created (byte-verified: restflow.star flipped print(41+1) → print(1) after a duplicate create); specs/dashboard.md:81 says "create a NEW flow", overwrite is documented only for the CLI verb (workflows.md:84, CLI arm re-verified as documented design, not re-filed); compounds with DF-053 write-replay retries. DF-059's create-compiles-nothing corroborated on the REST arm (non-compiling source → 201, run → 404).
- **Performance (Step 2b):** connect COLD 0.04s / WARM 0.03s / COLD2 0.03s rc=0 (pristine data-dirs, loadavg sampled per arm); generated calls 0.020–0.025s; dashboard boot 0.142s; REST verbs < 2ms. Round 9's 1.64s first-connect still does not reproduce. Nothing user-noticeable → no PERF row, no profiling. connect.times also carries three VOID rc=1 arms from the round-10 spec path (specs/petstore.json no longer ships in the archive) — setup misfire, disclosed.
- **Install leg: SKIPPED** (never a silent pass) — bunker-qa.sh resolve refused pre-execution, byte-identical lifecycle scan-budget refusal (command never ran; bunker status --all shows bunker-mvp ONLINE, 8/18 servers online — reachability not the cause). NO new skip row: DF-055 is the pending owner and the PM tick (edd28ac) folded DF-056/DF-060 into it mid-walk; this fire's refusal is receipt material for DF-055 per its own acceptance criteria. Fresh-install remains UNVERIFIED since d49da36 (2026-11-23).
- **Pending-row pin decay:** DF-053/054/057/058/059 anchors hold by the empty product diff (no re-run needed); DF-059 additionally gains the REST corroboration noted above.
- **Top findings:** DF-061 (P2, new, REST duplicate-create silent overwrite + undocumented REST body schema).
- **DuckBrain:** `/dogfood/musterflow-dogfood-2026-12-08-00-41-39` (ID 5ce4d29b-6fad-433a-b840-ca3dc15bd099), namespace musterflow, verified on event/2026-12/current.jsonl (id+key grep).
- **Time-to-first-success:** connect 0.04s → REST flow create+run within ~1 min of dashboard start; one argv correction on the way (`-d` → documented `-b/--body`).
- **Artifacts:** `.coding-hermes/evidence/2026-12-08-dogfood-r10-fire2/` (INDEX.md + raw: connect times, flows_api_summary.json, gcall outputs, bunker census, guard refusal, restflow.star post-state). No docs/dogfood update: product unchanged; the flows REST surface was already documented by the repo's own guides and the only gap found (REST body schema) is pinned inside DF-061's acceptance criteria.
- **Foreman:** cooldown 7200s (< 14400) — not woken; DF-061 joins the pending queue DF-053/054/055/057/058/059.
- **Environment notes:** scratch root ~/.hermes/cache/scratch/mf-df-20261208 (archive build, HOME + dd1/dd2, backend :19981, dashboard :19961). Real ~/.musterflow untouched (one read-only `--help` before the scratch HOME was applied). Rig disclosure: probe_backend.py hangs at interpreter exit AFTER writing results (setsid+start_new_session double-session makes its killpg miss the sleeper dummy; 180s tool timeout killed the wrapper, evidence intact, orphan pids reaped). Sibling PM tick edd28ac (fold DF-056/060→DF-055) landed mid-walk; board re-censused before minting DF-061.
