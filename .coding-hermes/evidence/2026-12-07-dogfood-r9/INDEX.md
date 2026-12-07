# MusterFlow dogfood round 9 — evidence index (2026-12-07, HEAD 8fa8f4d)

Tick: musterflow-dogfood-2026-12-07-23-00-11 (first fire). Build: git clone of
/home/kara/musterflow @ 8fa8f4d, `make build` (version-stamped binary). Scratch
run root: /home/kara/.hermes/cache/scratch/mf-dog-r9 (pruned by the scratch
timer; raw/ here is the durable copy). Isolation: scratch HOME + --data-dir;
real ~/.musterflow untouched. Dashboard 127.0.0.1:20991, probe backend
127.0.0.1:20081. The dashboard token in this round was a scratch-only
throwaway and is REDACTED from raw/results_r9.json
(`REDACTED-SCRATCH-TOKEN` placeholder; redaction verified 0 occurrences).

raw/probe_api_r9.py — probe backend, scratch extension of the committed round-8
raw/probe_api.py (never edited in place). Added failure modes: /flaky (N-1
failures then success, ?reset=1 zeroes the counter), /commitfail (commits the
write THEN answers 503 — the DF-044 shape), /blackhole (sleeps past any
timeout), /attempts (per-endpoint request counters), and /flaky /blackhole
/commitfail added to the served OpenAPI spec so the generated CLI can call
them. One harness bug found and fixed in flight BEFORE any product arm ran:
the initial spec omitted the three new paths, which would have made the
flaky/blackhole arms call the wrong endpoints; no product number below
predates the fix.

raw/results_r9.json — all arm records: cmd arrays, rc, duration_s,
stdout/stderr, dashboard HTTP bodies, counters, perf samples.

## Fix verification (all five previously-filed defects re-walked at HEAD)

- PERF-001 (complete): no-timeout call interrupted with SIGINT aborts in
  3.00s with "musterflow: canceled: interrupted by SIGINT before the upstream
  answered" (round 7: 90.4s uninterruptible). `config set timeout 5` -> a
  black-hole call aborts at 5.03s naming the key and the remedy. Env
  precedence counter-proven: config timeout=5 + exported
  MUSTER_HTTP_TIMEOUT=3 -> 2 attempts (3s per-attempt, second truncated),
  total 5.04s — operator env keeps per-attempt precedence, config timeout
  caps the whole call, exactly as docs/integration-guide.md states. Env-only
  (no config key) -> 3 attempts x ~3s = 9.21s. Control (config only) -> 1
  attempt, 5.03s.
- DF-044 (complete): default POST to /commitfail = exactly 1 upstream
  request, 1 commit (pets 2->3), rc=1 clean 503 error — no duplicate.
  --retries 0 GET = 1 attempt (counter). Default GET on flaky = 3 attempts,
  recovers, rc=0.
- DF-052 (complete): tokened dashboard (token via env, served config carries
  no token key) + CLI with NO token anywhere -> `list`, the generated
  `probe-pets` subcommand, and `connect` all exit 1 with
  "Error: dashboard authentication failed (HTTP 401): the CLI must present
  the dashboard token..." — the old `unknown command` mask is gone. Contrast:
  token exported -> exit 0. (Adjacent observation, NOT a defect: with
  --data-dir pointing OUTSIDE the served dir the CLI disables dashboard
  routing and says so; "unknown command" there is honest local-mode
  behavior against an empty local registry.)
- API-CATCHALL (complete): GET /api/nope -> 404 {"error":"not found"} both
  tokened and untokened; no HTML shell.
- FLOWERR-PATHLEAK (complete): POST /hooks/nope -> 404
  {"error":"flow \"nope\" not found"}; no filesystem path echo.
- MCP spot check: initialize -> 200, serverInfo musterflow-mcp version
  8fa8f4d (real version stamp now flows into serverInfo; round 8 showed
  0.1.0).

## New surfaces walked

- Catalog backend is LIVE (README claim): `catalog search github` rc=0,
  0.21s, 1 real entry (github, openapi, downloads column).
- `--retries` behavior: --retries 2 GET used two attempts, but --retries 2 POST
  used three and caused three commits. DF-053 reports this asymmetry. Important
  qualification: the guide explicitly says N is the READ attempt ceiling; it
  does not explicitly promise the write ceiling is N. The row's claim that the
  table directly promises a two-attempt write ceiling is not established; a
  maintainer should adjudicate the user-facing flag semantics before fixing it.
- Flow regression: `flow create --name r9flow --source 'print(6 * 7)'` +
  `flow run` -> "42", rc=0.
- Config hardening noticed (good): `config set timeout` rewrote the
  0664 config to 0600 with a warning naming the file.

## Perf (no PERF row filed; controlled cold/warm pair unverified)

- connect in fresh data dirs, with an already exercised binary and caches:
  0.037s / 0.037s / 0.050s, rc=0 x3. First recorded connect was 1.64s;
  its cause was not profiled. These are not a controlled cold-cache/warm-cache
  pair for the same operation, so cold/warm performance remains unverified.
- list warm: 0.06s. Generated call warm: 0.018-0.020s x3.
- Timeout arms waited about 5s by design. The first 1.64s connect sample
  needs controlled investigation before attributing or dismissing it.

## Findings filed this round

- DF-053 (P2): --retries 2 selects three write attempts, versus two read
  attempts. This is a user-facing semantics concern; the row overstates what
  the guide explicitly promises about the write ceiling.
- DF-054 (P2): --version unknown flag in non-git builds (Makefile empty -X
  stamp zeroes main.Version; cobra drops the flag; git-clone vs git-archive
  two-arm repro).
