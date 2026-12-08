# Retry control and the timeout cap, as actually shipped (2026-12-08)

A short integration note from dogfood round 11 (tested tree `d79a9a3`, go1.26.11). It exists
because the retry/timeout machinery is only described in `--help` and one section of
`integration-guide.md:165-196`; if you are scripting musterflow against a flaky or stalled
upstream, these are the numbers and the traps.

## What the knobs are

| Knob | Scope | Measured behaviour at `d79a9a3` |
|---|---|---|
| *(absent)* | reads (GET/HEAD/…) | up to 3 attempts on 429/500/502/503/504 |
| *(absent)* | writes (POST/PATCH) | **exactly one request**, no replay |
| `--retries 0` | every method | exactly one attempt, no retry |
| `--retries 1` | every method | exactly one attempt (not a replay opt-in) |
| `--retries N>=2` | reads | attempt ceiling **N** (even above the engine default) |
| `--retries N>=2` | writes | unlocks replay; the ceiling stays the engine's `MUSTER_MAX_RETRIES` (default 3) |
| `MUSTER_MAX_RETRIES` | reads | ceiling when `--retries` is absent |
| `MUSTER_MAX_RETRIES` | writes | ceiling once replay is unlocked (5 → 5 requests) |
| `config set timeout <s>` | one generated call | **end-to-end** cap: the call aborts inside the window |

Verified request counts (fixture that logs every request): reads `--retries 4` → 4 requests;
reads env `MUSTER_MAX_RETRIES=5` → 5; writes default → 1; writes `--retries 2` → 3 requests at
the default engine ceiling; writes env 5 + `--retries 2` → 5; writes env 1 + `--retries 3` → 1.

Backoff between attempts is jittered and grows: ≈83 ms, ≈170 ms, ≈230 ms, ≈530 ms. A 3-attempt
read costs 0.24-0.31 s end to end; a 5-attempt read ≈0.99 s.

## What the user sees

Every retry prints one line on **stderr**, so it never pollutes a piped result:

```
retry: HTTP 503 from GET http://127.0.0.1:20411/flaky — attempt 1 of 3, retrying
```

A terminal failure keeps the same shape: rc=1, `Error: HTTP error: 503 Service Unavailable` on
stderr, the response body still rendered on stdout. With `--output-file out.json` the body goes
to the file instead (indented JSON), stdout stays empty — **including on failure**, where the
file holds the upstream error body with rc=1. Treat rc, not the file's existence, as the verdict.

## The stalled-upstream trap, and the cap

Without the `timeout` key a peer that accepts TCP and never answers costs 3 × 30 s (PERF-001
measured 90.4 s). Set the key before scripting against an API you do not trust:

```bash
musterflow config set timeout 5      # caps ONE generated call end to end
musterflow retry-fixture-api slow get-slow
# canceled: no upstream answer within the configured 5-second timeout — '<cmd>' aborted …
```

Measured: `timeout 3` on a 60 s-stall fixture → 1 upstream request, 3.027 s wall, rc=1. Adding
`MUSTER_HTTP_TIMEOUT=2` caps each attempt at 2 s instead, but the `timeout` key still ends the
whole call.

**Trap:** there is no `config unset`/`config get` and `config set timeout 0` is rejected, so
there is no CLI route back to `Timeout: (unset — engine default: 30s per attempt, up to 3
attempts)`. Once set, every later call stays capped until you hand-edit `config.yaml` (DF-093).

## Quick verification recipe

```bash
# a fixture that 503s once then recovers, logs every request
python3 retry_fixture.py 20411 /tmp/reqlog.tsv 1 &
musterflow --data-dir /tmp/dd --no-dashboard connect ./openapi.json

musterflow --data-dir /tmp/dd --no-dashboard retry-fixture-api flaky get-flaky   # 2 requests, rc=0
musterflow --data-dir /tmp/dd --no-dashboard --retries 0 retry-fixture-api flaky get-flaky  # 1 request, rc=1
wc -l /tmp/reqlog.tsv   # the count is the assertion, not the exit code alone
```

Evidence for every number above:
`.coding-hermes/evidence/2026-12-08-dogfood-r11-fire7/` (`raw/arms.census`, `raw/arms.requests`,
`sources/retry_fixture.py`).
