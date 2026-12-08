# Dogfood r10 fire 10 — tick musterflow-dogfood-2026-12-08-05-50-43

Tested tree: `eca259c` (HEAD). Product diff `51bf9cc..HEAD` = `README.md` (catalog
claims per REVIEW-MUSTERFLOW-20261111) + `internal/cli/cli_test.go` (+5, CI-005 retry) —
**zero runtime `.go` changed**; runtime-identical to every tree graded tonight
(fe8c604 / 51bf9cc / 8774776 / bd25b6a). Fresh surface: **MCP base-protocol
conformance + credential path over MCP + catalog offline fallback at HEAD**
(none of tonight's fires walked these). 18th lane delivery by DuckBrain key
(independent recount; fire 9's "14th" omitted 03-29-25/03-53-21/04-44-31).

## Build / install leg

- `make build` (documented install path) at HEAD: **4.04 s wall, 555 MB maxrss, rc=0**
  (raw/build.log, raw/build_time.err). `--version` flag → `Error: unknown flag`
  rc=1 (DF-054 shape re-observed; `version`/`--version` subcommand also absent
  from this build's help — see disclosures).
- **Ephemeral bunker install leg: COVERED, not skipped, not silent.**
  qa-20261208T050155Z (bunker-qa.sh, 29 rows: 18 OK / 3 FAIL / 2 UNVERIFIED /
  2 SKIPPED / 2 INFO / 1 WARN / 1 N/A, manifest `stage_accounting=complete`,
  evidence_sha256 286c91e7…) graded tested_sha **fe8c604**; runtime diff
  fe8c604..HEAD = 0 non-test product lines, so it still grades this tree.
  Bunker host `bunker-mvp` proven reachable read-only this fire
  (`bunker list --server bunker-mvp` answered the Agents table).
  Carried caveat unchanged: the fresh-install cell is `go build ./...`, not the
  documented `make build` + version smoke (DF-054).

## MCP battery (raw JSON-RPC, POST /mcp on scratch dashboard :20100)

records: raw/results.jsonl (per-call capture as it completed) + raw/summary.json;
probe: probes/mcp_battery.py.

| arm | result |
|---|---|
| initialize | 200, `protocolVersion 2024-11-05` (downgraded from request 2025-03-26), `serverInfo.version` EMPTY |
| notifications/initialized | **200 + reply body `{"jsonrpc":"2.0"}`** — notification answered (DF-057 corroborated; also cancelled arm, see below) |
| notifications/cancelled | **200 + error envelope -32000 "Method not found: notifications/cancelled", no `id`** — response to a notification again (DF-057 population extension: not only `notifications/initialized`) |
| tools/list | 200, 4 tools, namespaced `df-probe-a__*` + `df-probe-a-2__*` (DF-039 fix verified live: zero duplicate names with 2 same-titled APIs) |
| tools/call getEcho | 200, isError=false, `served_by=beta` — read calls work |
| tools/call unknown tool | **200 + `isError:true` tool-result** instead of JSON-RPC error envelope (DF-063 corroborated) |
| tools/call no params | 200, `-32602 Invalid params` — correct |
| ping | **-32000 "Method not found: ping"** — MUST-miss (DF-058 corroborated) |
| resources/list (unknown method) | -32000 clean |
| batch array | -32700 Parse error (acceptable at negotiated 2024-11-05; raw-error UX only) |
| malformed json | -32700 (no engine type leak) |
| Origin evil on /mcp | **200, full tools/list served — no Origin validation** (MUST-miss, see findings) |
| Origin evil on REST twin /api/apis | **200** |
| tools/call getSecure {auth:"df-probe-a"} | **200 isError=true "HTTP error: 404 Not Found"** — see DF-083-READY |

## The auth-over-MCP defect (DF-083-READY, P2)

Fixture B (:20102) request log (process buffer, quoted below): the MCP tool call
lands as **`GET /secure?auth=df-probe-a`** — an argument not present in the tool's
`inputSchema` (`{properties:{}, type:"object"}`) is forwarded and serialized as a
URL **query parameter** by the engine (`ExecuteHTTPWithContentType`, must-engine
`pkg/mcp/openapi_integration.go:297` — every non-path GET arg becomes a query
param), the fixture's exact-path match answers 404, and the user sees a
misleading 404 for an endpoint that exists. The stored bearer credential
(`auth get df-probe-a` → the value; CLI `--auth` attached it and the fixture
logged `Authorization: Bearer ***` → 200) is **never attached anywhere in the MCP
path**: `internal/mcp/retrypin.go:20` → `musterMcp.ExecuteHTTP(base, method, path, args)`
passes no credential; no auth hook exists in `internal/mcp/tools.go Execute`.
Consequence: **a bearer-gated endpoint is unreachable over MCP**, and the
credential's name (not value) leaks into the target URL where it can land in
access logs. SDK reproduces it (`sdk_leg.jsonl`: `call_tool.secure is_error=true
404`). CLI control arm: same endpoint, `--auth df-probe-a --base-url …:20102` →
200 + `auth Bearer ***` (raw/call_secure2.out, WALL 0.17 s). Negative control:
bogus key → 401 refused (raw/call_secure_bogus.out). Dedupe: DF-064 owns
missing-required-arg emptiness (same non-validation root, distinct population +
distinct consequence); DF-067 owns bare-call-no-hint (CLI).

## Catalog offline fallback (CATALOG-006 verified live at HEAD)

- `catalog list` (backend blocked via `MUSTERFLOW_CATALOG_REPO_URL=http://127.0.0.1:1`,
  pristine dd2): rc=0, **10 bundled seed entries on stdout** + required visible
  stderr notice: `notice: community index unavailable — serving bundled seed
  entries (built-in catalog/seed.json): fetch catalog index: …` (raw/catlist.*).
- `catalog search github`: rc=0, single github row — **the README's freshly
  corrected example (REVIEW-MUSTERFLOW-20261111) reproduces byte-exact** at HEAD
  (raw/catsearch.out vs README.md:25-28).
- `catalog pull github`: rc=0, connected 1288 endpoints / 14,548,958-byte spec,
  **1.63 s wall**, notice line on stderr (raw/catpull.*). Pulled API is callable:
  `GitHub meta meta/get-zen` → live remote row `Anything added dilutes everything
  else.` in 0.27 s (raw/gh_zen3.*).
- Catalog UX friction (row-ready, see report): the generated command group is
  named by the entry's **display name** (`GitHub`), not the id you pulled
  (`github` → rc=1 "unknown command … Did you mean GitHub"), and GitHub-spec leaf
  names carry slashes (`meta/get`) so the only working invocation is
  `<display-name> meta meta/get-zen` — 3 failed argv attempts documented
  (raw/gh_help.out rc=1, raw/gh_zen.out, raw/gh_meta_get.out rc=1). DF-039's fix
  covers MCP namespacing; the CLI one-group-for-two-same-named-APIs shadowing is
  unowned (see report).

## Shadowing arms (completing tonight's DF-039 fix story)

- Two fixtures, identical operationIds (:20101 alpha, :20102 beta), same title.
  CLI: `df-probe-a echo get-echo` with both live → **served_by=alpha, silently**
  — no warning, no disambiguation; MCP handles the identical case with `df-probe-a-2__*`
  namespacing. Disconnect+reconnect: name re-resolves correctly after the
  survivor remains (raw/call_shadow.out, call_name_1/2.out, conn_A2.out).
- `echo echo` (unknown group subcommand) → group help rc=0 — DF-072 third
  corroboration tonight (raw/call_echo.out).
- `auth add df-probe-a-2` (id that exists nowhere) accepted rc=0 — DF-076 class
  corroboration on the `auth add` population (raw/authadd.out).

## Performance (Step 2b)

| op | result |
|---|---|
| make build (install) | 4.04 s / 555 MB maxrss |
| connect cold (pristine dd, local 2-op spec) | 0.46 s wall |
| connect warm (2nd connect, same dd) | 0.03 s |
| MCP initialize | 3.61 ms |
| MCP tools/list / tools/call / ping | 0.36–0.93 ms |
| dashboard boot → first 200 | < 1 s (first poll) |
| catalog list (blocked backend, pristine) | 0.02 s / 42.7 MB RSS |
| catalog pull (14.5 MB spec / 1288 endpoints) | 1.63 s |
| live GitHub GET (public) | 0.27 s (network RTT) |
| CLI generated calls (local fixture) | 0.01–0.17 s |

loadavg sampled per arm: 9.3–10.5 on 16 cores (contended window — the foreman
wave musterflow-foreman-2026-12-08-05-22-56 was live throughout). **Verdict:
nothing user-noticeable at the MCP/catalog/CLI protocol layer → no PERF row, no
profiling.** The only four-digit number is the 1.63 s pull of a 14.5 MB spec
(fetch+parse of 1288 endpoints, one-off connect cost) — not a felt wait worth a
row.

## Disclosures / rig notes

- Real `~/.musterflow`: **three read-only bare invocations before the scratch
  HOME was applied** (`version`, `--help` ×2 — command listing only, no writes;
  same disclosure shape as fire 8). Additionally `~/.musterflow/config.yaml`
  **mtime moved to 01:10 EST during the walk** — content is pre-existing shape
  (port 9876 + an `sk-test` apikey never minted or used by this fire); every
  product probe this fire carried `HOME=<scratch>` + explicit `--data-dir`
  and wrote only into dd1/dd2 (verified: dd1/config.yaml holds my registry +
  credential). The foreman's live DF-074/075/076 auth-test workers were running
  host-side during the walk and are the plausible writer; the real config was
  NOT modified by this fire's probes to the extent verifiable.
- Credential material: one synthetic bearer (`df-synth-tok-20261208` shape)
  minted for the fixture; stored only in scratch dd1; the committed raw/ files
  mask it (`Bearer ***`). No real credential read or written.
- `mcp` SDK 2.3.0 (official client) ran the grading leg; raw loop ran first
  (recipe order honored). Both transcripts committed.
- Write boundary: this fire filed **zero board rows / events** (dispatch rule
  "never modify code or board state" applied per the stricter reading; findings
  carry row-ready text in the tick report). Log entry + evidence dir + memory
  key only.
- Ports census: 20100/20101/20102 all `ss`-quiet after teardown. Dashboard shut
  down gracefully ("Goodbye.").
