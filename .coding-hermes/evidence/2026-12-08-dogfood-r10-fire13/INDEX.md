# Dogfood round 10 fire 13 — tick musterflow-dogfood-2026-12-08-06-49-20

Fresh surface walked: **restart persistence** (the Step-3 trust question no prior
fire tonight touched — fire 12 explicitly stayed "without restart"). Tested tree
2c22d71 (build/, at walk start) + re-derivation at HEAD eec10e3 (build2/, after
the foreman wave landed mid-walk); both == origin/master.

## What holds (all verified pre- AND post-restart, byte-identical arms)

- Full workspace built through the dashboard-routed CLI (HUD home1, dd1 data,
  dashboard :20153, port+data-dir set via `config set`): 2 connections
  (persist-pets :20151 / persist-widgets :20152 from the committed r9 probe
  backend), flow `hello` (+description), flow `trig` (--webhook +description),
  apikey credential for persist-pets, default_format=json.
- Graceful SIGTERM → clean exit, port free (no orphan listener).
- Dashboard down, DuckDB direct read (`--data-dir dd1 list`) → both connections
  intact. **Restart → every surface byte-identical**: list, flow list
  (descriptions + webhook URL), flow run hello, webhook `{"result":"42.0"}`,
  generated call `persist-pets pets find-pets --status sold` (probe-dog row),
  /api/mcp/info (2 APIs / 12 tools), auth list (masked, identical).
- Boot-to-first-200: first start 0.129 s, RESTART 0.130 s — restarting is free;
  no cold penalty for reopening the DuckDB store.
- Sidecar-missing fallback (README:266): rm trig.star.json → `flow list` shows
  `trig` bare (no description, non-webhook), not an error; POST /hooks/trig
  still runs it (200 {"result":"10.0"} — fire 9's webhook-flag-cosmetic shape).
- /api/mcp/info tool ORDER is map-nondeterministic across restart (same 12-tool
  set; diff shows reorder only, no documented order — not a defect).

## What breaks (row-ready, unfiled — write boundary, stricter reading)

1. **P1 — `config set data_dir <X>` can never take effect for default
   invocations.** The setter (internal/cli/root.go:766-767) assigns cfg.DataDir
   = X, then config.Save (internal/config/config.go:145-152) writes the config
   FILE INTO <X>/config.yaml, while the default-location config keeps the stale
   path. Next default invocation loads the OLD file → old dir. Verified two
   ways at 2c22d71 AND re-verified at eec10e3 (fresh home2/dd2):
   (a) `config show` immediately contradicts the ✓ success line (prints the
   default + a config-file path that does not exist on a fresh HOME);
   (b) dashboard down + no --data-dir → `list` answers "No APIs connected."
   although the user "set" the data dir that holds 2 APIs. README:253 documents
   `config set data_dir` as the relocation mechanism. Related but distinct from
   DF-079 (that row: the lock-remedy message omitting --data-dir) and from
   DF-003 (complete — flag threading, not this key). Fix direction: write the
   new data_dir into the CURRENT config file (the location the user is
   necessarily reading), or resolve the written path on load.
2. **P2 — `default_format` is an inert config key.** `config set default_format
   json` persists and `config show` displays it, but generated API calls still
   render table (probe: `persist-pets pets find-pets --status sold` → table;
   `-o json` → JSON). No runtime consumer of cfg.DefaultFormat exists (grep
   authority: only setter root.go:763, config show root.go:726, tests);
   internal/app/connect.go:267 hardcodes DefaultOutputFormat for the generated
   command tree. specs/cli.md:371 promises "default output format for API
   calls". Fix direction: read cfg.DefaultFormat in the generated-call output
   selection (and `list`) or document the key as table-only.
3. **DF-072 population extension (corroboration, no new row)** — `config get`
   is not a command; the config GROUP joins auth/flow/transform in the
   unknown-subcommand-prints-group-help-rc=0 class (verbatim help + rc=0 on
   stderr/stdout split captured).

## Performance (Step 2b)

connect cold 0.06 s / warm 0.05 s (pristine dd1, rc=0); make build cold 3.94-4.12 s
@ 551 MB / warm 0.14 s (DF-054 archive shape re-observed: fatal: not a git
repository → empty version stamp); dashboard first boot 0.129 s / restart 0.130 s;
flow run hello + generated call sub-50 ms (fire-9 band); loadavg 7.9-12.7 on 16
cores, quiet window. Restart persistence is FREE — nothing user-noticeable in
this surface → no PERF row, profiling not justified (perf_event_paranoid=4
unchanged). The only four-digit figure is the one-off cold build.

## Install leg (the move that makes it non-covered)

Mid-walk the foreman wave landed: HEAD 2c22d71 → eec10e3 with PRODUCT diffs
(internal/cli/oauth.go ~+67 DF-074 state fix + oauth_state_test.go +62;
internal/mcp/server.go +22 + server_test.go +99; web/index.html +62 +
internal/dashboard/index.html +22 DF-069 sanitization; cli_test.go +44 DF-058;
root.go line 954 only — the caller of startCallbackServer). Runtime diff
fe8c604..eec10e3 over product paths is NON-empty → the qa-20261208T050155Z
battery tested at fe8c604 no longer covers the tip. This fire launched a FRESH
battery: `BUNKER_QA_PROJECT_IDENTITY=musterflow bunker-qa.sh launch
/home/kara/musterflow` rc=0 (resolve verdict=bound), agent 46737dc4 @ bunker-mvp,
evidence /tmp/bunker-qa-evidence-20261208T070853Z-1019822.jsonl,
EVIDENCE_SHA256 ed5f9404444dc307ca6bc21b6a5bed76a47ec08f57adea71757ef658b4f66de8,
tested tree = live HEAD eec10e3 (== origin/master). Collect (BUNKER_QA_TICK=qa-20261208T070853Z,
COLLECT-ADOPT reason=recent tick-death-orphan): 29 rows / 22 cells → **18 OK / 3 FAIL /
2 UNVERIFIED / 2 SKIPPED / 2 INFO / 1 WARN / 1 N/A** (each token tallied separately from
evidence.jsonl). Per-cell: lint OK, tests OK, docker_build OK, **fresh-install OK at
eec10e3** (go build ./...), chaos-disconnect/errorpath INFO, chaos-corruption OK,
chaos-shutdown SKIPPED (downstream), chaos-resource UNVERIFIED, ci-act UNVERIFIED
(sandbox no GITHUB_TOKEN), docker-deploy SKIPPED, compose_config FAIL (docker-compose.yml:15
`${VAR:?}` — documented fail-fast guard), ci-pass FAIL (act sandbox), ui-probe FAIL
(battery start-probe argv mismatch; boots HTML via `musterflow start` 0.130 s live this
fire), evidence-outside-repo WARN (out-of-tree persist, by design since LORE-HYGIENE).
The 3 FAILs are the known non-product classes, same shape as every battery tonight.
EVIDENCE_SHA256 (collected) 885bebe3dbea83984739cdc11b50cf9fe46501150880f135dd823d519d41dc52;
agent 46737dc4 destroyed post-collect (`bunker run` → not_found). Carried caveat unchanged:
fresh-install cell is `go build ./...`, not the `make build` + `--version` smoke (DF-054);
this fire's own `make build` at both tips ran 3.94-4.12 s rc=0 (archive shape: empty
version stamp, DF-054 unchanged).
Collect + tally in collect_qa.txt.

## Timing notes

- Scratch root: ~/.hermes/cache/scratch/mf-df-0649 (build/ + build2/ = git
  archive of 2c22d71 / eec10e3; home1/home2 + dd1/dd2 scratch data; raw/).
- Real ~/.musterflow untouched; every product probe ran with scratch HOME +
  explicit --data-dir; loopback only (:20151/:20152 backends, :20153 dashboard).
- Teardown: dashboard + 2 backends killed by pid; ss census :20151-20153 quiet.
- argv corrections (rig side, disclosed): flow create needs INLINE source
  (`--source "$(cat f)"`, workflows.md:56) — passing a path stores the path
  string as the program; webhook result = captured print output (workflows.md:114),
  not a `result` variable; generated calls are group > resource > op
  (`persist-pets pets find-pets`).
- Config findings proven at BOTH the walked tree and the current tip
  (root.go delta 2c22d71..eec10e3 does not touch the config path).

## Raw files

connect_a_cold.time / connect_b_warm.time / boot1.json / boot2.json / build
times in qa_launch.time + this INDEX; pre_* / post_* / down_* / sidecar_* arms;
config_get.{out,err} (rc=0 group help); grouphelp.out; dd_set2/dd_set3/tip_dd_set;
dashboard1/2.log; qa_launch.time.
