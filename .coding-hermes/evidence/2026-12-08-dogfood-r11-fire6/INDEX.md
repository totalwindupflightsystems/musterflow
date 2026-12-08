# Dogfood r11 fire 6 evidence — tick musterflow-dogfood-2026-12-08-19-51-17

Tested tree: **3b07b3b** (== origin/master; `git diff --stat 4b48d09..HEAD -- '*.go'
go.mod Makefile Dockerfile web/ flows/ catalog/ scripts/` = EMPTY — the product is
byte-identical to fire 3's graded tree 4b48d09; the 4 commits since are board/evidence
harvests only). Fresh `make build` from `git archive HEAD` into scratch:
cold 3.83 s @ 549 MB rc=0, warm 0.14 s.

## Walk (raw/ files, all routed through dashboard :20513, scratch HOME + dd, fixture = committed r11-fire1 openapi.yaml shape served by the committed r7 echo_api.py on :18099 from its own /openapi.json)

- connect routed COLD 0.15 s rc=0 (`connect_cold_r.*`); plain warm connects ×2
  0.08/0.10 s rc=0 (`warmc_*`). `--tolerate` warm connects ×3 rc=1 0.03 s — DOCUMENTED
  refusal ("--tolerate requires a direct connection: stop the dashboard… and retry",
  DOC-034 class, actionable).
- `list` rc=0, 1 API (dogfood-items-api, 8d2401d11720f650, 5 endpoints).
- generated CLI call `dogfood-items-api items list-items` ×3 0.03 s rc=0
  (`callc_*`; first renders "(empty)" for [], correct for a fresh store). NOTE: group
  name is the FULL title slug `dogfood-items-api` (not `dogfood-items`) — rig argv
  error disclosed, cobra's "Did you mean" named the fix in one line.
- generated POST `create-item --name "probe item" --status active` rc=0 → table render;
  follow-up list renders the real row (`create2.out`, `call_data2.out`).
- **FRESH SURFACE 1 — refresh family**: routed refresh rc=0 0.08 s ("1.0.0 → 1.0.0,
  Endpoints 5 → 5", `refresh_plain.*`); routed `--strict` / `--tolerate` rc=1 0.03 s
  with actionable direct-mode remedy (`refresh_strict.*`, `refresh_tol.*` — same
  documented refusal class as connect, help text documents both flags); DIRECT-mode
  `refresh --strict` after stopping the dashboard rc=0 0.23 s (`refresh_strict_direct.*`).
  `refresh --help` carries both flags verbatim as DOC-034 landed them.
- **FRESH SURFACE 2 — transform family (DOC-15's undocumented shipped surface)**:
  `transform --help` rc=0, `transform list` rc=0 → "No transforms installed." +
  self-describing install path `<HOME>/.musterflow/transforms/` (`transform_help.txt`,
  `transform_list.*`). The surface WORKS and self-describes; DOC-15 remains the owning
  docs row (corroboration, no new row). Note: transforms live under HOME, not
  --data-dir — observation only, unfiled.
- restart persistence re-check: after dashboard stop/restart, `list` still shows the
  connection (`list_after_restart.*`) — fire 13's restart-persistence result stands.
- DF-054 pins reproduced in the archive build: `version` = unknown command,
  `--version` = unknown flag (`version.out`) — pending DF-054 unchanged.

## Perf (Step 2b)

build cold 3.83 s @ 549 MB / warm 0.14 s; connect cold routed 0.15 s / warm 0.08-0.10 s;
generated call 0.03 s ×3; refresh 0.08 s routed / 0.23 s direct; every refusal ≤ 0.03 s.
Loadavg ~10-11 on 16 cores (`loadavg_walk.txt`). Nothing a user would notice → **no
PERF row** (consistent with every fire tonight; a win nobody can feel is not a finding).

## Install leg — SKIPPED-install-bunker, LIVE REPRO this tick

- This tick's own attempt (tick 19-51-17): `BUNKER_QA_PROJECT_IDENTITY=musterflow
  bunker-qa.sh launch /home/kara/musterflow --server bunker-mvp --evidence
  …/qa-evidence-launch --keep` → exit 2 PRE-LAUNCH: `PREFLIGHT FAIL: target host
  bunker-mvp avail 2.7G below BUNKER_QA_MIN_DISK_AVAIL_GB=8G threshold`
  (`launch_attempt.txt`).
- Independent host probe: `df -h /` on bunker-mvp → `/dev/sda1 150G 142G 2.8G avail
  99%`; `bunker status` → Disk ⚠ 94.1%, 8/50 agents, 34 containers. The host disk is
  genuinely full; the guard is correct, not a rig failure. bunker-mvp is the ONLY
  registered bunker server (bunker status census: 1 Hostname block), so no sibling-host
  substitution exists.
- Carried: fire 4 (tick 15-32-33, evidence r11-fire4/INDEX.md — salvaged this fire)
  attempted the same leg at d3d610b → exit 2 at 3.8G avail, UNFILED because that
  dispatch prohibited board writes. This dispatch files it: **DF-092**.
- Fresh installation + `--version`/real-task smoke remain UNVERIFIED at 3b07b3b.
  Last green fresh-install cell: qa-20261208T120624Z battery, tested_sha 4b48d09
  (product-identical tree content — disclosed as prior evidence, not a fresh pass).

## Salvage of crashed prior fires (uncommitted evidence now committed)

- `../2026-12-08-dogfood-r11-fire4/` — complete INDEX + raw (tick 15-32-33): full
  re-proof of DF-082..088 pins at d3d610b + the first disk-preflight refusal. Kept
  byte-for-byte, no edits.
- `../2026-12-08-dogfood-r11-fire5/` — raw/ ONLY, no INDEX (tick ~12-55 class walk
  crashed mid-run; version.out shows a rig-stage failure, ./musterflow not yet built).
  Kept as crash evidence under this fire's INDEX; no claims are graded from it.

## Delivery-map corrections carried into the log entry

- dogfood-log.md has NO entries after round 11 fire 3 (tick 11-22-42), but 18 later
  ticks (12-23-40 … 19-33-11) each carry a DuckBrain key in namespace musterflow —
  the log lagged 18 deliveries; the memory keys are the surviving record.
- Board writes this fire: DF-092 (SKIPPED-install-bunker) only. No product findings
  filed: every pin re-checked by fire 4 at a product-identical tree, and this fire's
  two fresh surfaces came back green.

Secret audit of raw/: zero hits (API-key / private-key / ed25519 / sk- patterns).
Teardown: dashboard + backend killed by pid; ss census ALL_PORTS_QUIET (18099/20513);
repo tracked tree clean before staging.
