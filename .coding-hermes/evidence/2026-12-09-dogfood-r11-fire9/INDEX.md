# Dogfood r11 fire9 — export/import portability walk (2026-12-09)

Tick: musterflow-dogfood-2026-12-09-01-42-36. Tested tree **4cf9ed7** (= origin/master at
fetch; product-identical to fire 8's graded 1aad30c — `git diff --stat 1aad30c 4cf9ed7 --
'*.go' go.mod go.sum` empty). Build: fresh `git archive HEAD` extraction, `GOWORK=off go
build ./cmd/musterflow`, rc=0, 5.55 s wall, 547 MB maxrss, loadavg 4.85 (16 cores).

## Arm: the documented export/import pair (integration-guide.md:116, :222-223, :271)

Real-user story: "I connected an API on machine A; move it to machine B." Fixture:
r11-fire7's committed echo backend (retry_fixture.py :20411, FAILS_FLUENT=0) + its
openapi.json, copied byte-for-byte from committed evidence. Scratch HOMEs + --data-dir
throughout; real ~/.musterflow untouched.

## What reproduced (all rc from the command, not from output filters)

1. `connect` local spec file — rc=0, 0.04 s, registry id 14db14123d52bb19 (deterministic
   content id, same as earlier fires), 8 endpoints (raw/walk.log, raw/setup.log).
2. Generated group help lists path-segment subcommands (`ok  Manage ok`).
3. Doubled-form call `retry-fixture-api ok get-ok` — rc=0, real 200s on the backend
   (raw/requests.log attempts 2-11): warm ×5 0.01-0.02 s; cold fresh-HOME+data 0.02 s
   after a 0.04 s connect; dashboard-routed 0.03 s with the routing note.
4. CLI `export -o` — rc=0, 0.02 s, 1 row, 352 bytes (raw/registry_a.jsonl).
5. CLI `import` into a fresh HOME_B+data_b ("machine B") — rc=0, 0.04 s, "✓ Imported 1
   APIs"; `list` on B shows the connection.
6. **Portability holds**: the import MATERIALIZED the spec into machine B's own data dir
   (data_b/specs/14db14123d52bb19/index.json + ops-315d4828.ndjson). With the original
   spec path hidden (mv), B's doubled-form call still returned rc=0 with a real 200 —
   the row's `spec_url` is provenance metadata only, the generated commands serve from
   the local cache. Boundary: loopback base_url reachable from both "machines" (same
   host); network portability not tested.
7. Dashboard HTTP twins: GET /api/export 200, 352 bytes, 1.3 ms, byte-identical JSONL;
   POST /api/import 200 {"imported":1} (id-exists → replaced); PUT /api/export → 405
   {"error":"method not allowed"} (raw/http_get_export.out, raw/http_post_import.out,
   raw/twins.log).

## Pins re-graded at 4cf9ed7

- **DF-081 REPRODUCED** (raw/walk.log lines 35-40): `musterflow --output-file
  raw/global_out.jsonl export` exited 0, ignored the flag, wrote the data-dir default
  (data_a/registry.jsonl, "✓ Exported 1 APIs to …/data_a/registry.jsonl");
  raw/global_out.jsonl does not exist. Fresh audit event on the row.
- **DF-078 pin held**: bare `retry-fixture-api get-ok` → "unknown command" rc=1 ×5
  (0.02 s each — VOID as timings); the doubled form works; group help shows the shape.
- **DF-091 population extended** (raw/stream.log, raw/split_stderr.txt): direct-mode
  (--no-dashboard) calls ALSO emit the INF "HTTP response received" line — on stderr
  (stdout stays clean/pipeable). Row said "dashboard-routed"; audit event notes the
  broader population.

## Perf (Step 2b): nothing user-noticeable — no PERF row

connect 0.04 s cold / call 0.01-0.02 s warm ×5 (real 200s) / list 0.02 s / export
0.01-0.02 s / import 0.04 s / routed call 0.03 s / twins 1.3-10 ms. Loadavg 4.9-6.0 on
16 cores. Consistent with every r11 fire (0.02-0.05 s class). No profiling justified.

## Install leg: prior evidence, not re-run — no silent pass

Fire 8's battery qa-20261208T225942Z (agent ca6e9265, bunker-mvp) passed fresh-install +
13/13 packages at tested_sha 1aad30c ~3 h before this tick; 1aad30c→4cf9ed7 is
records-only (empty product diff verified above). Host carries QA-MUSTERFLOW-010's
docker-cgroup degradation and destroy-refused residue — a fresh battery would re-grade
environmental FAILs, not product. No new skip row: DF-092's clause was closed by fire 8
(audit 1796690578773324439); QA-MUSTERFLOW-010 owns the host class.

## Teardown

Dashboard (:20521, pid 3010216) and fixture backend (:20411, pid 2961141) killed by pid;
`ss -ltn` census: both ports quiet. Secret audit over this dir: CLEAN. Real
~/.musterflow never opened (scratch HOME + --data-dir on every command).
