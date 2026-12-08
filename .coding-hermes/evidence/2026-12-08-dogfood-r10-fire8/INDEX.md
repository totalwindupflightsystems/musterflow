# Dogfood evidence — musterflow — round 10 fire 8 (tick musterflow-dogfood-2026-12-08-05-09-13)

Tested tree: `fe8c604` (== origin/master at fire time; product diff `8774776..fe8c604`
over `cmd internal web catalog flows` is **0 lines**, records-only).
Build: `git archive HEAD` into scratch, `make build` (go1.26.11), binary `bin/musterflow`.
Every product probe ran with a scratch `HOME` and `--data-dir` under
`~/.hermes/cache/scratch/mf-df-0509`. Real `~/.musterflow` untouched except one
read-only `--help` (disclosed below).

## Surface walked (never walked by tonight's earlier fires)

**The remote-spec lifecycle**: the README headline `connect https://…`, then
`refresh` — version/endpoint delta, command-tree regeneration, endpoint
addition AND removal, `info.title` rename, fetch failures, and the documented
dashboard route `POST /api/apis/<id>/refresh` (integration-guide.md:213).
Secondary arms that fell out of it: the documented `--retries` contract, the
undocumented `--tolerate/--strict` repair surface (DF-048's fix), and
`export`/`import` round-trip.

## What held (all re-derived at this tree, not inherited)

| Arm | Evidence | Result |
|---|---|---|
| README headline connect (remote petstore3) | `connect_cold.out` | ✓ exact README shape: ID `715e581e0d464caa`, v1.0.27, 19 endpoints |
| README headline call (live remote data) | `../mf-df8/ev/c_call.out` (copied: `c_call_ref.out`) | ✓ real petstore rows rendered, rc=0 |
| refresh, no change | `refresh_nochange.out` | ✓ `1.0.27 → 1.0.27`, `19 → 19`, rc=0 |
| refresh, version+endpoint ADD | `r2_refresh.out` | ✓ `1.0.0 → 1.1.0 (changed)`, `2 → 3`; new group `gadgets` and new `--color` flag appear in the command tree on the next invocation |
| refresh, endpoint REMOVAL | `d3_refresh_route.out`, `d5_mcp_tools_after_removal.json` | ✓ `4 → 2`; the `gadgets` group disappears; MCP drops that connection's namespaced tools (`probe-widget-service__getWidgetHistory` gone) while the bare `listGadgets` survives (correct — `probe-widget-service-two` still owns it) |
| refresh, fetch 404 | `r3_refresh_404.err` | ✓ rc=1 `Error: fetch spec: http status 404`; stored connection intact (still v1.1.0, 3 endpoints) |
| refresh, source returns an HTML login page with 200 | `r4_refresh_html.err` | ✓ rc=1 `parse spec: failed to unmarshal … cannot construct !!str <!DOCTY…`; state intact |
| refresh, source file moved | (log) `Error: fetch spec: open …: no such file or directory` rc=1 | ✓ |
| refresh recovery after failures | `r5_refresh_recover.out` | ✓ `1.1.0 → 1.1.0`, rc=0 |
| refresh by NAME and by ID | `d3_refresh_route.out` (/refresh by name), CLI by name | ✓ both accepted |
| dashboard route `POST /api/apis/<id>/refresh` | `d3_refresh_route.out` | ✓ HTTP 200, exact documented diff shape `{name,new_endpoints,new_version,old_endpoints,old_version,repaired,tolerated,version_changed}` |
| MCP parity through refresh | `d2_*`/`d4_*`/`d5_*` | ✓ tool_count 6 → 8 on add, → 6 on removal, no restart |
| CLI routes through running dashboard | `h3_remedy2.out` + note line | ✓ including the explicit `note: --data-dir … is served by the running dashboard at …` |
| `info.title` rename on refresh | (log) name stays `probe-widget-service`, `RefreshResult` carries only version/endpoint counts | ✓ documented `RefreshResult` shape (specs/cli.md:262) matches; name stability is a stable-identity choice, undocumented either way |
| `--retries` contract (README/help text) | `f1_get_default.err`, `f2_get_r0.err`, `f2_get_r1.err`, `f3_post_default.err`, `f3_post_3.err`, `flaky_always.jsonl`, `f4_get_recover.*` | ✓ exact: GET default = 3 attempts with `attempt N of 3` progress on stderr; `--retries 0|1` = exactly 1; POST default = exactly 1 (no replay); POST `--retries 3` = 3; success-after-2-failures renders the table (0.22s) |
| `--tolerate` repair surface (DF-048) | `t1_strict.err`, `t2_tolerate.out`, `t3_refresh.out`, `t4_tolerate_dash.err` | ✓ strict refusal names the exact JSON path, the defect class and the `--tolerate` remedy; tolerate reports 4 defects by class+path with a "degraded state" warning; the opt-in PERSISTS through refresh (same summary, "refreshed in a degraded state"); the repaired API is callable; `--tolerate` under dashboard routing refuses with the documented "stop the dashboard" hint |
| `export`/`import` round-trip | `export2.jsonl`, `e2_import.out`, `e3_export3.jsonl` | ✓ 2 APIs exported, imported into a fresh data dir, IDs preserved, re-export byte-identical modulo timestamps (`PARITY_OK`), imported connection callable |

## Findings filed this fire

- **DF-079 (P2)** — the DF-045 lock-conflict error prescribes `musterflow config set port N`
  WITHOUT the `--data-dir` that the failing command used; config is data-dir scoped
  (`<data-dir>/config.yaml`), so the prescribed command writes a different file and the
  failure persists identically while the message keeps claiming "config currently says 9876".
  Evidence: `h1_config_set.out` (✓ Set port = 19992 in the default config), `h2_remedy.err`
  (same failure, same stale 9876 claim), `h3_remedy2.out` (the corrected
  `musterflow --data-dir <dir> config set port 19992` DOES route). Source:
  `internal/cli/storeerr.go:64` (and the generic branch at :70).
- **DF-080 (P3, docs)** — `--tolerate/--strict` has no presence in README,
  `docs/integration-guide.md`, `docs/workflows.md` or `specs/*.md`; it exists only in CLI
  help and source. The strict refusal does name the remedy, which bounds the severity.
- **DF-081 (P4)** — `export` silently ignores the global `--output-file` flag (which is
  described as "Output file path (format auto-detected from extension)") and writes the
  default `<data-dir>/registry.jsonl`, while the per-command `-o/--output` works. Evidence:
  `e1_export.out` + `e2_import.out`.

## Performance (Step 2b) — measured, nothing filed

Host was CONTENDED throughout: loadavg 16.9–19.8 on 16 cores (sampled per arm,
`loadavg_cold.txt`). Identical commands varied 0.22s–5.14s (`p.6/.7/.8`, `e.1/.2/.3`),
so no absolute connect number from this window is comparable to the quiet-window
25–71ms pairs reported by fires 4–7; magnitudes are consistent and nothing here is a
user-noticeable wait.

- connect, pristine data dir, remote 17KB spec: 2.84s cold / 2.02s warm (`connect_cold.time`, `connect_warm.time`)
- connect, pristine data dir, LOCAL file (no network): 2.30s; with `--base-url`: 1.07s — the ~1–2s is local init/parse, not the fetch
- connect, 14.5MB GitHub spec (1288 endpoints): 1.28s wall, **714MB peak RSS** (`r7_gh_connect.time`)
- refresh that same 1288-endpoint connection: 1.22s, 737MB peak RSS (`r9_gh_refresh.time`)
- `--help` on the 1288-endpoint command tree: 0.07s, 58MB (`r8_gh_help.time`)
- `list`: 0.02s; generated call to the live petstore: 0.46s (network RTT)
- retry ladder: default 3-attempt GET failure path 0.28s, success-after-retry 0.22s

The 714–737MB peak on the flagship "connect any OpenAPI spec" is recorded as a capacity
observation, not a row: no failure was observed and `ulimit -v` is not a valid RSS cap for
Go binaries (it limits address space), so a capped-vs-uncapped pair would not measure what
it claims. PERF-003 (authed-call tax) remains the only open perf owner; nothing here is new
mechanism.

## Install leg — COVERED by a prior green battery on a product-identical tree (not a silent pass)

`install` requirement for this tick is satisfied by fire 7's battery at
`/home/kara/.hermes/qa/evidence/musterflow/qa-20261208T043823Z`
(evidence sha256 `a949cba6…d0a4`, re-derived from `manifest.json` this fire; `stage_accounting=complete`;
`fresh-install` cell `status=OK` at tested_sha `87747769`). Product diff
`8774776..fe8c604` is 0 lines, so the graded tree is byte-identical to this tick's tree and
the leg is not due again (dogfood skill, install-leg coverage rule). No battery relaunched,
no skip row minted. Carried caveat unchanged: that cell is literally `go build ./...`, not
the documented `make build` + `--version` smoke.

## Rig disclosures

- Root `mf-df8` (the first three arms `a_*`, `b_*`, `c_*`) was NOT pristine: its `dd1` already
  held a GitHub connection from an earlier fire (dir mtime 2026-12-07 23:48). The cold/warm
  protocol therefore rests on the `mf-df-0509` root only; the `a_connect_cold` 0.45s figure is
  discarded as a cold sample (it is a warm-dir sample).
- Apparent "double fetch" of the spec (pairs of `GET /openapi.json` in the probe server log)
  was MY OWN `curl` verification beside each product call, not a product behaviour: one
  product connect/refresh = exactly one fetch (`r6` arm counted 1 for 1).
- `musterflow export --output-file …` (the global flag) was MY wrong flag; `export` takes a
  positional path or `-o`. That mis-use is what surfaced DF-081.
- One read-only `musterflow --help` ran with the REAL `HOME` before the scratch HOME was
  applied (it listed the real registry's dynamic API commands). No write, no product probe.
- Tracing: `strace -f -c` only (`connect_strace_c.txt`); `perf` is blocked on this host
  (perf_event_paranoid=4) — no flamegraph was taken because no wait justified profiling.
- Teardown: probe servers on :19991/:19993/:19994 and the dashboard on :19992 were killed by
  tracked process handles; `ss -tln` census quiet afterwards.
