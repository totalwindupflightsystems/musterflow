# Dogfood round 10 fire 12 — tick musterflow-dogfood-2026-12-08-06-23-03

Tested tree: `624c313` (== origin/master at fetch time). Runtime diff `fe8c604..624c313`
over non-test product .go is **0 lines** (only README.md + internal/cli/cli_test.go changed,
both graded by fires 10/11) — runtime-identical to every tree graded tonight.
Build: `go build ./cmd/musterflow` from `git archive HEAD`, go1.26.11, rc=0, 7.38 s wall,
543 MB maxrss (contended window).

Fresh surface (none of tonight's 19 prior deliveries walked it): **the dashboard HTTP
export/import pair** — the documented backup/restore contract (specs/dashboard.md §2.3
rows 8-9, integration-guide.md:221-222 + :270) driven end to end as a user: two probe
backends (exp-imp-alpha :20212, exp-imp-beta :20213), dashboard A (:20211, dd1, 2
connections), fresh dashboard B (:20214, dd2), tokenized dashboard C (:20215, dd3).

## What HOLDS (documented contract reproduced live)

- `GET /api/export` on A: 200, `Content-Type: application/x-ndjson`, exactly 2 JSONL
  connection records (full shape: id/name/spec_url/base_url/version/auth_type/timestamps).
- Restore story: `POST /api/import` on fresh B with the exported stream →
  `{"imported": 2}`; B's `/api/apis` lists both; **MCP parity without restart**
  (DF-029's `refreshMCPTools` on import: `/api/mcp/info` tool_count 12 == A's 12).
- Real use on the restored dashboard: generated call `alpha pets find-pets` routed through
  B (`note: ... routing this command through it`) → rc=0, live backend table
  (probe-cat/probe-dog). The imported registry is immediately usable.
- Idempotent re-import → `{"imported": 2}` again, no duplicates. Replace semantics: a
  mutated export (name → `alpha-RENAMED`) re-imported replaces the same id
  (`5e9e2de7b813b6c3`) and leaves beta untouched — 2 rows, no dupe (apis_b3).
- Error contract exactly as documented: POST /api/export → 405
  `{"error":"method not allowed"}`; GET/DELETE /api/import → 405; empty POST → 400
  `{"error":"missing request body"}`; unknown /api path → JSON 404 `{"error":"not found"}`
  (the REVIEW-20261121 catchall contract).
- Token hardening (dashboard C, token via `MUSTERFLOW_DASHBOARD_TOKEN`):
  `/api/health` 200 unauthenticated (deliberate, server.go comment); `/api/export` and
  `/api/import` without bearer → 401 `{"error":"unauthorized"}`; with bearer → 200 ndjson
  / `{"imported": 2}`. Matches specs/dashboard.md §4.6 exactly.

## What BREAKS (row-ready text — write boundary: zero board rows this fire)

1. **Row-ready P4 (docs quote-drift, DF-068/DF-073 class):** specs/dashboard.md:67 says
   "Registers exactly 13 route patterns on s.mux (internal/dashboard/server.go:101-127)".
   The function registers **15** patterns (12 in the table + the two
   `/api` and `/api/` JSON-404 catch-alls added by REVIEW-MUSTERFLOW-20261121-API-CATCHALL
   + `/`), and the actual registration span is server.go:114-135. The route table itself
   omits both catch-alls. File: specs/dashboard.md:67 + route table (13 rows vs 15
   registered). Evidence: raw/router_census (this INDEX) + server.go:114-135.
2. **Row-ready P4 (flag-form trap, UX):** `--dashboard-addr` accepts
   `http://127.0.0.1:20211` (no argv error) but the DuckDB lock-bypass router only
   recognizes the bare `host:port` form; with the URL form the command dead-ends in the
   single-writer-lock error whose own remedy text repeats `--dashboard-addr
   127.0.0.1:20211` — reading as if the user's (accepted) value was never tried. Hit on
   both `connect` and a generated call (raw/connect_alpha.time, raw/call_on_b.err vs
   raw/call_on_b3.out rc=0 with the bare form). Same misleading-remedy class as DF-079.
3. **DF-079 corroboration (no sibling minted):** the lock error's
   "(config currently says 9876)" claim printed under HOME=<scratch>/home1 — the routed
   config is the HOME one, so the message-scoping defect DF-079 owns re-produced on this
   fire's population.
4. **DOC-1 premise adjudication — ALREADY SATISFIED IN-TREE (stale-task record for the
   owning foreman, row untouched):** DOC-1 (pending, P4) says the /api/export + /api/import
   endpoints and their guide/spec rows were never added. Both are now documented
   (specs/dashboard.md:85-86, integration-guide.md:221-222 and :270) — the REVIEW wave
   landed the docs while the row stayed pending. Only the count/line drift in (1) remains
   of DOC-1's substance.

## Performance (Step 2b) — nothing user-noticeable, no PERF row

CONTENDED window throughout (loadavg 10.8–16.3 on 16 cores, raw/loadavg_probe2.txt) —
absolutes are upper bounds, not quiet-window comparables.
- connect COLD 0.05 s / WARM 0.04 s (pristine dd3, local mode, rc=0 both, ~42 MB maxrss).
- GET /api/export (2-conn registry): 1.5–2.5 ms ×3.
- POST /api/import (same-ID replace incl. MCP re-derivation): 18–25 ms ×3.
- HTTP API arms are 3-4 orders below any felt threshold; no profiling justified
  (perf_event_paranoid=4 hostside anyway). PERF-003 (authed-call tax) untouched — this
  surface's happy path attaches no credentials.

## Install leg: COVERED (not skipped, not silent)

Battery `qa-20261208T050155Z` (fire 10, bunker-mvp, tested_sha fe8c604, 29 rows / 21
cells → 18 OK / 3 FAIL / 2 UNVERIFIED / 2 SKIPPED / 2 INFO / 1 WARN / 1 N/A) still grades
this tree: runtime diff fe8c604..624c313 over non-test product .go is 0 lines. No battery
relaunched, no SKIPPED row owed. Carried caveat unchanged: the fresh-install cell is
`go build ./...`, not the documented `make build` + `--version` smoke (DF-054).

## Pending-row pin decay

Runtime .go diff fe8c604..624c313 (excluding *_test.go) = 0 lines → every pending DF
anchor from tonight (DF-053/054/055/057-059/061-068/072-078/079-081) holds without a
re-run; DF-079 corroborated (above); DF-054's shape untouched this fire (archive build
stamps version only via git describe, plain build reports 0.1.0 — not re-proven here,
no claim made).

## Rig disclosures

- Rig error ×2 (mine): `/usr/bin/time -v mf ...` cannot exec a shell function → rc=127
  on the first two probe1 runs (connects never ran; the error-contract arms that ran in
  those passes were re-captured in the final pass). Then `--dashboard-addr http://…`
  (URL form) → lock error, which is finding (2), not a rig fault. Final pass all rc=0.
- Fixture backend = committed round-9 probe (`evidence/2026-12-07-dogfood-r9/raw/
  probe_api_r9.py`), sed'd per instance (port/title) into scratch copies — never edited
  in place. The probe spec's `servers.url` is part of the sed.
- The import timing samples replace the same 2 ids each time (state-dependent read);
  cold-import semantics equal warm here (same stream), disclosed.
- Scratch token `df12-scratch-token-*` minted for the token arms only; redacted to
  REDACTED-SCRATCH-DASHBOARD-TOKEN in probes/probe3.sh; grep-audited zero occurrences in
  the committed evidence.
- Teardown: all 5 services killed by recorded pid; `ss -tln` census ALL_PORTS_QUIET for
  20211-20215 after teardown. Scratch root `~/.hermes/cache/scratch/mf-df-0623`.
- Real `~/.musterflow` untouched; every product probe ran with scratch HOME + explicit
  --data-dir. Only loopback + the two local fixture backends were contacted (no remote
  calls this fire — petstore not needed for this surface).
