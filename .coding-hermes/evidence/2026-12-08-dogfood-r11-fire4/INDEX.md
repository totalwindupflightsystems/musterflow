# Dogfood r11 fire 4 evidence — tick musterflow-dogfood-2026-12-08-15-32-33

Tested tree: **d3d610b** (product-identical to fire 3's 4b48d09: `git diff --stat
4b48d09..HEAD -- '*.go' go.mod Makefile Dockerfile web/ flows/ catalog/ scripts/`
= empty; 103 changed files are board/log/evidence only). Fresh `make build`
rc=0, `musterflow version d3d610b`. Scratch fixtures :20341 alpha / :20342 beta
(same title `wf4-probe`, bearer-gated /secure with wire logging), scratch HOME,
dashboard :20401 (env token). All probe arms loopback + throwaway token
(masked `***MASKED***` in raw copies; audit: zero raw-token hits).

## Arms (raw/ files)

- connect cold 0.02 s / warm 0.03 s rc=0 (connect_alpha/beta); list shows both
  same-titled rows with ids; `--help` lists the group TWICE, no id hint (DF-085
  pin 1).
- CLI bare-name call `wf4-probe echo get-echo` ×3 0.02 s each → served_by alpha
  every time, silently (fire 3 saw beta — silent single-backend pick either way;
  DF-085 pin 2). Wire alpha: 3 × /echo; beta: 0.
- auth add wf4-probe --type bearer rc=0; `/api/apis` shows auth_type "none" on
  BOTH rows (DF-085 pin 3). auth get prints the raw key (DF-040 landed design).
- MCP: initialize (protocolVersion 2024-11-05), tools/list → 4 tools,
  `wf4-probe__get-echo/get-secure` + `-2` twins (namespacing live). Tool names
  follow operationId VERBATIM (dash-case ids in this fixture vs fire 3's
  camelCase — consistency note, no behavior broken).
- DF-083 wire-proven: tools/call get-secure bare → 200 envelope isError=true
  "HTTP error: 401 Unauthorized" (cred stored, never attached); with
  out-of-schema `{"auth":"wf4-probe"}` → wire shows `GET /secure?auth=wf4-probe`,
  authorization null (arg serialized as URL query). unknown tool → JSON-RPC
  -32602 envelope (DF-063 fix live). get-echo bare → 200 served_by alpha;
  `-2__get-echo` → served_by beta (MCP disambiguates by id; CLI does not).
- DF-084: POST /mcp with `Origin: https://evil.example` → 200 tools/list served;
  GET /api/apis evil Origin → 200. Source grep: zero Origin-validation code in
  internal/dashboard + internal/mcp.
- DF-087: `--dashboard-addr http://127.0.0.1:20401` (URL form) silently ignored
  → falls to local registry → DuckDB lock error; host:port form routes (then
  401 without token — remedy message names MUSTERFLOW_DASHBOARD_TOKEN /
  dashboard_token, actionable). Lock remedy recommends the ACCEPTED host:port
  form (consistent). DF-087 row premise fresh at d3d610b.
- DF-082: plain `Error: flow "no-such-flow" not found` (rc=1); routed `Error:
  run flow via dashboard: flow "no-such-flow" not found` — docs/workflows.md:98
  exit-table claims `Error: read flow <name>: open ...` → mismatch stands.
- DF-086: `__complete "wf4" ""` → `[Debug] [Error] unable to find a command for
  arguments: [wf4]`, ShellCompDirectiveDefault, no completions (pin holds).
- DF-088: config set default_format json rc=0; config show "Default format:
  json"; routed generated call WITH token still renders the TABLE → key inert;
  internal/app/connect.go:267 `DefaultFormat: DefaultOutputFormat` constant.
- DF-070 fix live: untokened root 200, 13,549-byte SPA shell, 16 auth-marker
  hits (root_untokened.html). DF-072 fix live routed: unknown subcommand →
  `Error: unknown command "no-such-op" for "musterflow wf4-probe"` rc=1;
  unknown static group same shape.
- Perf 2b: first and second connects took 0.02 s and 0.03 s, respectively, but used different URLs and state; these are not controlled cold/warm measurements. Generated CLI call 0.02 s ×3; routed call 0.01 s ×3 (token). No noticeable wait in these small local samples; other workloads and controlled cold performance are unverified. No PERF row.

## Install leg (adopted fire-3 battery, collect landed post-entry)

Fire 3 (tick 11-22-42) launched `BUNKER_QA_PROJECT_IDENTITY=musterflow
bunker-qa.sh launch /home/kara/musterflow --server bunker-mvp --evidence
<scratch>/qa-evidence-launch --keep` → agent e4affb39, launched 11:45:13Z,
EVIDENCE_SHA256 31f36aae (launch record in r11-fire3 INDEX). Its phase-B
collect LANDED at 12:06:40Z via tick-death-orphan adoption
(raw/battery_collect2.log): persisted at
~/.hermes/qa/evidence/musterflow/qa-20261208T120624Z, manifest evidence_sha256
ffa7572f232d200a…, 29 rows, stage_accounting complete, harness bunker-qa.sh,
**tested_sha 4b48d091…**, an earlier tree with no observed product changes under the specified path filter (target-binding OK). This is prior evidence, not this tick's fresh install.
Tally (each token separate): **18 OK / 3 FAIL / 2 UNVERIFIED / 2 SKIPPED /
2 INFO / 1 WARN / 1 N/A** — fresh-install OK, tests OK (13/13 packages rc=0),
lint OK, docker_build OK, chaos-corruption OK, collect OK, launch OK. The 3
FAILs are the known non-product classes (compose_config `${VAR:?}` fail-fast
guard; ci-pass act sandbox; ui-probe battery start-probe argv mismatch);
ci-act + chaos-resource UNVERIFIED are env/cap-blocked, not product verdicts.
Agent e4affb39 absent from `bunker list --status all`; other teardown effects remain unproven.

This tick's fresh battery was attempted with `BUNKER_QA_PROJECT_IDENTITY=musterflow /home/kara/.hermes/scripts/bunker-qa.sh launch /home/kara/musterflow --server bunker-mvp --evidence /home/kara/.hermes/cache/scratch/mf-df-20261208-153233/fresh-install --keep`; it exited 2 before launch: `PREFLIGHT FAIL: target host bunker-mvp avail 3.8G below BUNKER_QA_MIN_DISK_AVAIL_GB=8G threshold`. SKIPPED-install-bunker is required but unfiled because this dispatch prohibits board writes. Fresh installation and its smoke remain unverified.

## Rig disclosures

- Arm-1 tools/call used fire 3's camelCase names → -32602; re-ran with
  dash-case (raw/mcp_arms.log vs mcp_arms2.log) — the -32602s double as the
  DF-063 negative control.
- `auth list wf4-probe` positional misuse (auth list takes none); `flow create
  --steps-file/--payload` guesses wrong (real flag: `--source` Starlark); both
  re-run corrected.
- Unrouted probes hit the registry-lock storeerr (actionable remedy naming
  `--dashboard-addr 127.0.0.1:20401`) — reclassified as rig, not product; the
  storeerr UX is good.
- Launcher script stray `STARTED` line (rc=127 on a bare word) — cosmetic.
- `config show` prints "Dashboard token: (not set — dashboard routes are
  unauthenticated)" while the env-token dashboard enforces bearer —
  config-plane/served-plane divergence extends to the TOKEN plane (extends the
  REVIEW-MUSTERFLOW-20261208-1 population: port AND token). Owner handoff.
- `INF HTTP response received` stderr noise on every CLI call — minor, unfiled.

## Teardown

Fixture servers + dashboards killed by pid/pkill; port census ALL_PORTS_QUIET
(20341/20342/20401). Repo tree byte-identical around the walk (git status
unchanged: the 4 pre-existing sibling untracked paths only).
