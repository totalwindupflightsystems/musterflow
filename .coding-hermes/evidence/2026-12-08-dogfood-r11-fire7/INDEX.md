# Dogfood evidence — r11 fire 7 (tick musterflow-dogfood-2026-12-08-20-34-06)

Tested tree: **d79a9a3** (canonical checkout `/home/kara/musterflow`, == `origin/master` at
fetch time). Build: fresh `git archive HEAD` → `GOWORK=off go build -o bin/musterflow
./cmd/musterflow`, go1.26.11, rc=0, wall 3.73 s, 72.7 MB binary. Scratch root
`~/.hermes/cache/scratch/mf-df-2034` (build/, home/ = scratch HOME, dd/ = scratch data dir,
fixture/ = probe backend, raw/ = every capture).

## Surface walked (no prior fire exercised it behaviourally)

**`--retries` retry-control semantics on generated operation commands**, plus the two surfaces
that only ever appeared as help text in earlier bundles:

- reads (GET) vs writes (POST) attempt ceilings: default, `--retries 0`, `1`, `N>=2`;
- the engine ceiling knob `MUSTER_MAX_RETRIES` and its precedence against `--retries`;
- transient-status class coverage: 429 / 500 / 503;
- the `timeout` config key as an **end-to-end** cap (integration-guide.md:847) on a stalled
  upstream (accepts TCP, answers after 60 s), with `MUSTER_HTTP_TIMEOUT` (per-attempt) beside it;
- `--output-file` on generated calls (`.json`, `.csv`, unknown extension) and on a failing call;
- dashboard-routed variants of the same arms (`--dashboard-addr 127.0.0.1:20412`).

`grep` over every earlier evidence bundle for `retries` / `output-file` returned help-text
captures only; no bundle carried an arm that varied the flag. `musterflow export
--output-file` (DF-081) is a different verb and is not what these arms walked.

## What HOLDS (measured, rc + request counts from the fixture's own request log)

Fixture counts every request per (method, path); `raw/arms.census` is the rc authority and
`raw/arms.requests` carries the per-arm request lines (timestamp, method, path, attempt#).

| Arm | Command shape | rc | requests | doc claim | verdict |
|---|---|---|---|---|---|
| b3 | GET 503-once, default | 0 | 2 | reads retry | HOLDS |
| b1 | GET 503-once, `--retries 0` | 1 | 1 | hard-disable | HOLDS |
| b2 | GET 503-once, `--retries 1` | 1 | 1 | exactly one attempt | HOLDS |
| c5 | GET always-500, default | 1 | 3 | 500 is transient | HOLDS |
| c6 | GET always-429, default | 1 | 3 | 429 is transient | HOLDS |
| c7 | GET always-503, `--retries 4` | 1 | 4 | read ceiling = N | HOLDS |
| c8 | GET always-503, `MUSTER_MAX_RETRIES=5` | 1 | 5 | env sets read ceiling | HOLDS |
| d3 | GET always-503, env 1 + `--retries 3` | 1 | 3 | `--retries` wins for reads | HOLDS |
| b5 | POST 503-once, default | 1 | 1 | writes: one request | HOLDS |
| b4 | POST 503-once, `--retries 2` | 0 | 2 | N>=2 unlocks replay | HOLDS |
| c3 | POST always-503, `--retries 1` | 1 | 1 | 1 is not a replay opt-in | HOLDS |
| c1 | POST always-503, `--retries 2` | 1 | 3 | (write ceiling = engine default) | see DF-053 note |
| c2 | POST always-503, `--retries 5` | 1 | 3 | same | see DF-053 note |
| d1 | POST always-503, env 5 + `--retries 2` | 1 | 5 | write ceiling = `MUSTER_MAX_RETRIES` | HOLDS |
| d2 | POST always-503, env 1 + `--retries 3` | 1 | 1 | env ceiling holds for writes | HOLDS |
| e1 | routed GET 503-once, default | 0 | 2 | routing preserves retry | HOLDS |
| e3 | routed GET always-503, `--retries 4` | 1 | 4 | routing preserves ceiling | HOLDS |
| e6 | routed POST always-503, `--retries 2` | 1 | 3 | routing preserves write policy | HOLDS |

Diagnostic surface is honest: every retry prints one progress line on **stderr**
(`retry: HTTP 503 from GET <url> — attempt 1 of 3, retrying`) and the terminal failure prints
`Error: HTTP error: 503 Service Unavailable` with rc=1; stdout stays the response table unless
`--output-file` is given, in which case stdout is empty and the body is written to the file.

`--output-file` (generated call, rc=0): `.json` → 2-space indented JSON of the decoded body;
`.csv` → `key,value` rows for a flat object; unknown extension (`.weird`) → the table renderer,
silently (no warning, no error).

**`timeout` as an end-to-end cap — verified, and it is the PERF-001 remedy working.** On a
fixture that accepts TCP and answers only after 60 s: `config set timeout 3` → rc=1, **one**
upstream request, wall 3.027 s, stderr
`canceled: no upstream answer within the configured 3-second timeout — '<cmd>' aborted. Raise it
with 'musterflow config set timeout <seconds>' or check the API's base URL`. Without that key the
documented behaviour is the 3 × 30 s engine default that PERF-001 measured at 90.4 s.
Second arm (d6) exported `MUSTER_HTTP_TIMEOUT=2` on top of the still-set config key: the first
attempt was cut at 2.09 s (per-attempt cap took effect — second request at +2.09 s) and the run
still ended at 3.03 s on the end-to-end cap. **Rig disclosure:** `config unset timeout` does not
exist, so d6 could not run env-only; it measures the two knobs together, not the env in
isolation.

## What BREAKS / is missing

- **DF-053 premise does not reproduce as a defect against the shipped docs (record, no new row).**
  The pending row asks that `--retries N>=2` cap write attempts at N. Live at d79a9a3: a write
  ceiling is the engine's `MUSTER_MAX_RETRIES` (3 by default; 5 when the env var is 5), and
  `--retries N>=2` only *unlocks* replay — exactly what integration-guide.md:165-196 and
  README:100 now say ("Read attempts ceiling N, and explicitly unlocks POST/PATCH replay";
  "writes … the `MUSTER_MAX_RETRIES` variable still sets the attempt ceiling for idempotent
  reads, but DF-044 pins writes … to a single attempt"). Implementing "cap writes at N" would
  contradict the shipped table. Measurement attached to the row as an audit event.
- **`config set timeout` has no CLI path back to the default (new finding, DF-093).**
  `config set timeout 0` is rejected by design
  (`invalid timeout "0": … zero and negatives are not allowed`), `config get` and
  `config unset` are not commands (`unknown command "get"/"unset" for "musterflow config"`;
  `config --help` lists only `set` and `show`), and `config show` names the state it cannot
  restore: `Timeout: (unset — engine default: 30s per attempt, up to 3 attempts)`. A user who
  sets a low value for one script therefore leaves every later call capped end-to-end, and the
  only route back is hand-editing `config.yaml` — which no doc describes.
- **Observation, unfiled:** with `--output-file`, a failing call still writes the upstream error
  body to the file (`.json` with `{"attempt":1,"error":"always"}`, rc=1) and leaves stdout empty.
  rc is the contract and no doc promises otherwise; recorded here rather than filed.
- **Observation, unfiled (good UX, recorded so it is not "fixed"):** `--no-dashboard` against a
  live dashboard on a non-default port refuses with the DuckDB lock message that names the
  holding PID, the actual port, and both remedies (`config set port …` / `--dashboard-addr …`).

## Performance (Step 2b) — no PERF row, nothing user-noticeable

Loadavg 5.5-9.4 on 16 cores during the arms (`raw/loadavg`). All samples rc as tabled above.
- warm generated call (`get-ok`, 5 samples): 0.0230 / 0.0240 / 0.0277 / 0.0230 / 0.0238 s —
  process start dominates; `raw/perf.warm`.
- retry cost is the backoff ladder, measured from the fixture's own request timestamps:
  +0.083 s, +0.172 s, +0.228 s, +0.530 s between attempts (jittered exponential). A 3-attempt
  read costs 0.236-0.310 s total; a 5-attempt read costs 0.987 s. Nothing a user feels.
- endpoints contacted are loopback; no provider or network leg is in this surface.

**No profiling was run, deliberately:** no arm produced a wait a user would notice, so a
flamegraph would have nothing to explain. The one genuinely slow behaviour in this product
(stalled upstream → 90 s) is already owned by PERF-001 and is now measurable-capped by the
`timeout` key verified above.

## Install leg — blocked by host disk, carried on DF-092 (no silent pass)

This tick's own fresh attempt (`bunker-qa.sh launch … --server bunker-mvp`) was NOT re-run: the
only registered bunker host has answered `PREFLIGHT FAIL … avail below BUNKER_QA_MIN_DISK_AVAIL_GB`
for the last two fires (fire 6 filed DF-092 with df evidence: 2.8 G avail, 99 %). Fresh-install
smoke therefore remains **UNVERIFIED** at d79a9a3; the last green fresh-install cell is
qa-20261208T120624Z at 4b48d09 (product-identical content, prior evidence — not a fresh pass).
DF-092 is the open owner of this class; this fire's evidence is an audit receipt on it.

## Records / provenance

- Log: `.coding-hermes/dogfood-log.md` entry `## 2026-12-08 — Verdict: SHIPPABLE (round 11 fire 7)`.
- DuckBrain: `/dogfood/musterflow-dogfood-2026-12-08-20-34-06`, namespace `musterflow`.
- Stranded prior-fire records landed byte-for-byte by this commit (salvage, no edits):
  `.coding-hermes/evidence/2026-12-08-dogfood-r11-fire4|fire5|fire6/` and the fire-6 log entry,
  which had sat uncommitted in the working tree since tick 19-51-17.
- Secret audit: every arm is loopback against a throwaway fixture; no credential, token or
  private host address appears in `raw/` (no auth surface was walked).
- Teardown: fixture (:20411) and dashboard (:20412) killed by pid; `ss` census ALL_PORTS_QUIET.
  Real `~/.musterflow` never opened — scratch `HOME` and `--data-dir` throughout.
