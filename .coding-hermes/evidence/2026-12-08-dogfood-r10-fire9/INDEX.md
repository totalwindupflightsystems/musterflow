# Dogfood evidence — r10 fire 9 (tick musterflow-dogfood-2026-12-08-05-33-41)

Tested tree: HEAD 51bf9cc9 == origin/master at fetch time (canonical checkout /home/kara/musterflow).
Product diff fe8c604..51bf9cc9 over cmd/internal/web/catalog/flows/go.mod/Makefile: EMPTY
(records-only span continuing 8774776..fe8c604, also 0 lines) — product-identical to every tree
graded tonight (fires r10 1-8). Build: fresh `git archive HEAD`, go1.26.11, `go build ./cmd/musterflow`
3.42s; binary answers the README connect/list/flow tree.

## Surface walked (fresh tonight — fires 1-8 walked webhooks, flows REST, MCP, --auth,
## dashboard UI, WASM transforms, OAuth2 login, remote-spec lifecycle)

**The workflow engine at documented depth** — docs/workflows.md sections: Create/list/run +
exit table, Execution model, Builtin reference (http_get/http_post/http_request/sleep/json,
response dict), all three Worked examples, Rules and gotchas.

## What HOLDS (verbatim unless noted)

- create/list/run transcript (workflows.md:69-74): byte-exact (✓ Created flow, Description,
  Edit path); `flow run hello` prints `hello from musterflow` rc=0.
- Exit table: unknown flow rc=1; compile errors rc=1; `--payload '[1,2,3]'` rc=1 with the exact
  `Error: parse --payload: json: cannot unmarshal array into Go value of type map[string]interface {}`;
  `--payload '{"k":..}'` delivers the trigger dict (`event: push / repo: musterflow`).
- Conflicting names: `Error: conflicting flow names: positional "hello" vs --name "other"` rc=1.
- barepath --source stored verbatim → parse error on run (rc=1); starter template prints
  `Hello from flow` rc=0.
- Execution model: top-level `for`/`if` → `for loop not within a function` /
  `if statement not within a function` (both exactly as quoted at workflows.md:170-172);
  unknown global → `undefined: fetch`; `http_get("")` / whitespace url →
  `http_get: url must be a non-empty string`; method TRACE → the exact valid-methods sentence;
  headers list → `headers must be a dict of str to str, got list`; headers int-key →
  `headers keys must be strings, got int`; GET body → `GET requests must not include a body`;
  POST int body → `http_post: body must be a string or bytes, got int`.
- Response dict: exactly {status, body, headers}; headers canonical first-value
  (Content-Type/Content-Length/Date/Last-Modified/Server observed).
- Body cap: 2,250,033-byte fixture GET → `len(body) == 1048576`, no flag, no warning, rc=0
  (silent truncation exactly as documented).
- sleep: -1 / 31 / "5" / True all raise the exact documented sentences; sleep(0.5) succeeds.
- json: encode({"b":2,"a":[1,2]}) → `{"a":[1,2],"b":2}` (sorted keys, exactly as doc's
  inline comment); indent tab form; decode("not json", default) → default object;
  decode without default → `json.decode: at offset 0, unexpected character 'n'`.
- Worked example a: output byte-exact (service: catalog-api / version: 3 / items: 3 alpha,beta,gamma).
- Worked example c: byte-exact (get status: 404 / head-of-body 40-char slice / post status: 501), rc=0.
- Transport failure: `http_get: Get "http://127.0.0.1:1/": dial ... connection refused`, rc=1,
  **stdout 0 bytes** (partial-output-discard claim verified by separate stdout/stderr capture).
- Webhook-flag-cosmetic gotcha: `flow list` advertises `webhook_url` ONLY for the --webhook flow;
  `POST /hooks/plain` (unflagged flow) still ran → `{"result":"plain flow ran"}` (claim verified both
  directions). Empty body → `no trigger payload; nothing to do`.
- Overwrite-as-update: create hello2 vA (rc=0) → re-create vB → run prints `version-B`.
  (Rig note: first overwrite attempt used bash-literal `\n` — `stray backslash in program`; redone
  with printf sources. The vA run's stdout line was losted to the appender truncating one file per
  arm — only rc=0 in rc_census2 + version-B retained; decisive claim is the post-overwrite version-B.)
- Dashboard routing: with dashboard :19983 up, `MF flow run hello` routes (no note line) and output
  identical ("hello from musterflow"), rc=0; `flow --help` shows --no-dashboard exists.
- No delete verb: `flow delete <name>` prints group help and exits rc=0 (DF-072 class,
  corroboration on the flow group — already filed, not re-filed); after `rm flows/hello2.star*`
  the flow leaves `flow list` and `flow run hello2` → `Error: flow "hello2" not found` rc=1.

## What BREAKS

- **DF-082-READY (P4, docs quote-drift)**: workflows.md:98 exit table pins the CLI unknown-flow
  stderr as `Error: read flow <name>: open ...: no such file or directory`. Live plain CLI prints
  `Error: flow "<name>" not found` (two independent arms: pre-created nope, post-rm hello2).
  The `read flow ...: open ...` message belongs to the webhook/dashboard path (fire r10-1 verified
  it verbatim on /hooks) — the doc table conflates the two paths' messages. Third+ instance of the
  DF-068/README-8/DF-073 quote-drift class. Fix direction: re-quote the table row from the CLI path
  (or name both messages per path).

## Performance (Step 2b, coding-hermes-perf)

All sample sets rc=0, loadavg sampled per arm (7.39/8.50/10.81 on 16 cores — mild contention,
magnitudes consistent with tonight's quiet-window pairs):
- `flow run fetch-json` (http_get local fixture + json.decode): 20 samples, min 17.5 /
  mean 19.6 / max 27.8 ms; on a pristine dd after first-run: mean 18.6 ms (16.8-19.9);
  COLD first run in pristine dd: 18.1 ms — cold ≈ warm, no cold penalty.
- Compute flow (20,000-iteration Starlark loop + str): 18.2-19.8 ms — engine throughput fine.
- Dashboard boot to first 200 /api/flows: 0.054 s (fresh dd).
- connect cold/warm/warm2 (two-op local spec, pristine dd): 34.8 / 23.5 / 28.4 ms — within
  tonight's 25-71 ms quiet-window pair band.
Nothing in the workflow-engine path is user-noticeable → no PERF row, no profiling
(perf_event_paranoid=4 unchanged; strace unnecessary at this magnitude).

## Install leg: COVERED (not skipped, not silent)

fire r10-7's battery /home/kara/.hermes/qa/evidence/musterflow/qa-20261208T043823Z
(manifest re-read this fire: project=musterflow, harness=bunker-qa.sh, 29 rows,
evidence_sha256=a949cba6…d0a4) still grades HEAD: product diff 8774776..51bf9cc9 over
cmd/internal/web/catalog/flows/go.mod/Makefile is 0 lines. No battery relaunched, no skip row
owed. Carried caveat unchanged: the battery's fresh-install cell is `go build ./...`, not the
documented `make build` + `--version` smoke (DF-054 arm).

## Rig disclosures

- run_arm appender truncates one file per arm where arms shared an outfile (01a/01b-style);
  rc_census*.jsonl is the authority for rc values; the two shared-file content losses are named above.
- arm 13 (headers list) message was lost to the 13b truncation — re-captured in battery2
  (exact doc sentence confirmed).
- No credential material anywhere in this bundle: everything is loopback + throwaway fixture data.
- Ports :19983/:19984/:20095 census-checked free before binding, `ss`-asserted 0 listeners after
  each teardown (raw/ports_after.txt, ports2.txt).

## File map

raw/rc_census.jsonl, rc_census2.jsonl — rc authority per arm (every rc=0/1 as expected)
raw/01..26*.txt/json — one file per documented arm (see census for the shared-file caveat)
raw/dashboard.log, dashboard_up.txt, boot.log — dashboard boots (all < 0.15 s)
raw/24_dash_flows.json, 24_hook_*.json, 24_route_*.txt — webhook/routing arms
raw/perf.json — timing driver output (samples, rcs, loadavg pairs)
sources/*.star — every flow source used (verbatim docs examples + probe flows)
spec2op.yaml, fixture/ — connect perf spec + fixture docs (big.json excluded from this copy;
  regenerable via gen_big.py)
