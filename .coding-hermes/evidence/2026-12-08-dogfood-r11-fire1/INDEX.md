# Dogfood round 11 fire 1 — tick musterflow-dogfood-2026-12-08-08-50-07 (2026-12-08)

Tested tree: musterflow HEAD **40429fc** (git archive build, scratch HOME + scratch
--data-dir; loopback fixtures only). Product delta since the last graded tree
(eec10e3, fire 13's battery): 73 files, +1735/-38 — the foreman landed DF-061,
DF-063, DF-070, DOC-034 fixes. This fire is the post-delta verification walk.

## Arms

### A. DF-061 REST flow-conflict — VERIFIED GREEN
POST /api/flows create → **201**; same name again → **409**
`{"error":"flow \"dogfood-hello\" already exists; send {\"replace\": true} to overwrite it"}`
→ replace:true → **201**. Matches docs/integration-guide.md line 216 exactly.
(raw: rest_flow1.json, rest_flow2.json, rest_flow3.json)

### B. DF-063 MCP unknown-tool envelope — VERIFIED GREEN
POST /mcp tools/call name="no-such-tool" → **HTTP 200**
`{"jsonrpc":"2.0","id":2,"error":{"code":-32602,"message":"tool \"no-such-tool\" not found"}}`
Content-Type application/json — a real JSON-RPC error envelope, not the old
200+result.isError=true. initialize + tools/list also clean.
(raw: mcp_init.json, mcp_tools.json, mcp_unknown.json, mcp_unknown.headers)
Note: MCP tool naming uses operationId (`dogfood-local-api__getPing`, plus a bare
duplicate `getPing` entry in tools/list); CLI verbs use path segments (`ping.json`).
Observed, not filed — minor consistency note for the owning lanes.

### C. DF-070 tokened dashboard 401 state — SERVER SIDE GREEN, RENDERED-UX ARM UNVERIFIED
Tokened boot: "Auth: bearer token required (dashboard_token)". Unauth
/api/apis → **401 {"error":"unauthorized"}**; unauth /mcp → **401**; Bearer →
**200** full registry. Served SPA contains the labeled fix
(dash_root2.html:68 `/* DF-070: auth-required error state (401) */`,
:119-171 token transport + loadJSON 401→Bearer-retry→authRequired,
:183 "🔒 Authentication required" card — never a false "No APIs connected").
Browser-render leg: browser daemon down twice (Page.navigate IPC timeout) —
**UNVERIFIED**, disclosed; server + served-static evidence stands.
(raw: server2.log, dash_apis_unauth.json, dash_apis_auth.json, mcp_unauth.json, dash_root2.html)

### D. DOC-034 shipped flags documented — VERIFIED GREEN
--no-dashboard in root help; --tolerate in connect help; --tolerate/--strict in
refresh help; README:104-118 + docs/integration-guide.md:52,60 document behavior
including the dashboard-running refusal for --tolerate/--strict.
(raw: help_no_dash.txt, help_tolerate.txt, help_strict.txt)

### E. Promise headline (connect → generated CLI → live call) — GREEN
connect cold 0.04s rc=0 (fresh HOME+data-dir), warm dashboard-routed connect
0.03/0.03/0.03/0.04/0.05s rc=0 ×5; generated `dogfood-local-api ping.json
get-ping` 0.02s rc=0 ×3 through the running dashboard (200 OK, formatted table).
(raw: connect_cold.*, connectf_1-5, getpingok_1-3)
Perf verdict: **nothing user-noticeable — no PERF row** (boot ~0.13s per fire 13;
every headline op ≤0.05s; loadavg 3.5-5.4 on 16 cores).

### F. Version stamp (corroborates DF-054, no new row) — RED/GREEN AT CURRENT TIP
- archive make build (no .git): `--version` → **rc=1 Error: unknown flag: --version**
- direct `go build` (no ldflags): `musterflow version 0.1.0` rc=0
- same archive + git init + make build: `musterflow version 821a235` rc=0 (describe stamp works)
DF-054 (pending) owns the mechanism; its pins hold at 40429fc: Makefile:10
`-ldflags "-X main.Version=$$(git describe --always --dirty)"` (no fallback),
cmd/musterflow/main.go:36 `Version = "0.1.0"`, :199 `rootCmd.Version = Version`
(cobra drops the flag when Version==""). Fresh 3-population measurement attached
to DF-054 by this record; row untouched (write boundary).
(raw: version.out, direct_version.out, gitinit_version.out, walk1/walk5/walk6 logs)

### G. UX positives observed (not filed)
- DuckDB single-writer lock refusal names the holding PID + binary + two fixes
  (config set port / --dashboard-addr) and promises "will not report the registry
  as empty" (DF-070-class honesty at CLI level).
- Dashboard-routed calls print a routing note on stderr; 401 refusal names
  MUSTERFLOW_DASHBOARD_TOKEN and config alternatives.
- Product 404 surfacing on a dead endpoint shows status + body snippet.

## Install leg (bunker-qa) — RAN, at 40429fc
`BUNKER_QA_PROJECT_IDENTITY=musterflow bunker-qa.sh launch` 03:58 local, agent
8316bd75 @ bunker-mvp, collected 04:07 (COLLECT-ADOPT tick-death-orphan).
29 rows / 25 collected → **18 OK / 3 FAIL / 2 UNVERIFIED / 2 SKIPPED / 2 INFO /
1 WARN / 1 N/A**. fresh-install OK, tests OK, lint OK, docker_build OK,
chaos-corruption OK. The 3 FAILs are the same known non-product classes as every
battery tonight: compose_config (documented `${VAR:?}` fail-fast guard),
ci-pass (act sandbox), ui-probe (battery start-probe argv mismatch; this fire
booted the dashboard live in arms A-C instead). EVIDENCE_SHA256 (launch)
ade4e4a71d64ceb034dcc3e25033f50cada9cc9bff6256a222f384a4689bb96b, (collect)
a11c41cc42f8bd6f7a3f1974202b630acbe841fe81c6ee10fec51d6fd869d50b.
Launch stderr carried two `with:: command not found` lines (bunker-qa.sh:2160) —
harness cosmetic, noted for the battery owner, not product.

## Evidence-handling disclosures
- walk2 output was piped through `head -120` → SIGPIPE killed the script
  mid-run; flow CLI create + flowlist re-ran in walk3 (disclosed, complete).
- walk4's builds + routed CLI arms ran under the exported scratch HOME (go SDK
  starved at scratch/sdk) and without --data-dir (token not found) — both arms
  VOID as timings, re-run clean in walk5 (per-command HOME, full flags).
- The first get-ping x3 hit 404 from the fixture (spec declared /ping.json but
  the fixture file was missing — rig gap, not product); re-run green in walk7.

## Rows filed this fire: ZERO
No new product defects: four fix verifications green, one finding corroborates
pending DF-054 (row untouched), no SKIPPED-install-bunker row (battery ran and
graded the tip). Trace = this evidence dir + dogfood-log entry + DuckBrain key
/dogfood/musterflow-dogfood-2026-12-08-08-50-07.
