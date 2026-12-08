# 2026-12-08 dogfood r10 fire 6 — WASM transform surface

Tick: musterflow-dogfood-2026-12-08-02-22-10. Tested tree: bd25b6ad242e3043ef4a106398bfaa561712c360 (bd25b6a).
Product diff dc81782..bd25b6a over cmd/internal/web/catalog/flows is EMPTY (records-only commits; verified with git diff --stat) — product-identical to every tree graded tonight (fires 1–5: 8fa8f4d / b2f7b04 / fa8e521 / e3b4c27 / dc81782).

## Arms walked (one fresh documented surface: WASM transforms, integration-guide.md:578–720)

All product probes ran from a fresh `git archive HEAD` build (go1.26.11, 3.24s, version "0.1.0" — DF-054 non-git-stamp shape re-observed incidentally) with scratch HOME + data-dir. Backend: committed r9 probe_api_r9.py scratch copy on :20088 (spec2.json rewritten for the port by sed, title probe-pets-tf); dashboard :19981. Real ~/.musterflow never touched by any product probe.

| Arm | Result | Evidence |
|---|---|---|
| A1 transform list, empty HOME | rc=0, exact documented hint ("No transforms installed.\nPlace .wasm files in …"), dir auto-created | tl1.out/tl1.time |
| A2 --help contracts | transform/--help list/install --help rc=0; Global Flags block per guide (see DF-073: five flags incl. --retries, guide names four) | t_help/tl_help/ti_help.txt |
| A3 transform install <entry> | rc=1, exact documented catalogue-placeholder error string | rc_census.json tf_install_placeholder |
| A3b transform install (no args) | rc=1 "accepts 1 arg(s), received 0" — arg validation fires first, as documented | rc_census.json |
| A4 manual install (guide verbatim example: wasip1 build of pii-redact, magic bytes 0061736d) | list prints "Installed transforms:\n  pii-redact.wasm (<abspath>)" exactly | pii-src/, tl output in raw |
| A5 extension filtering | readme.txt ignored; sub/broken.wasm (subdir) ignored; corrupt.wasm (garbage bytes) LISTED — extension-only validation per guide note (~:600) holds | tl output |
| A6 --data-dir does not relocate transform dir | list with --data-dir dd1 still resolves $HOME/.musterflow/transforms | A6 run in raw |
| A7 no execution surface — CLI | no run/exec verb under transform (group help only); note: help-for-unknown-subcommand exits rc=0 → DF-072 | full_help.txt, rc_census.json |
| A8 no execution surface — dashboard routes | /api/transforms, /api/transform → 404; /transforms → SPA HTML fallback (not a transform route) | curl census in INDEX (this file) |
| A9 no execution surface — MCP | tools/list after connect: 6 namespaced (probe-pets-tf__*) + 6 bare tools, ZERO transform tools | mcp_tools_tf.json, mcp_tool_names.txt |
| A10 no execution surface — flow builtin | flow source calling tf_transform(...) → `flow run` → rc=1 "Error: compile flow tfbuiltin: tfbuiltin.star:3:15: undefined: tf_transform" (compile error, so no builtin; also corroborates DF-059: flow create compiled a bogus source rc=0, run compiled and errored cleanly on the CLI path) | flow_run.out, flow_tf.star |

Every current-tense shipped-scope claim in the guide's transform section reproduced at HEAD.

## Findings filed

- DF-072 (P2): unknown subcommand under any built-in group (auth/flow/transform) prints group help and exits rc=0 — silent success for scripts. Population contrast: top-level unknown verb rc=1, unknown flag rc=1 (DF-007 fix held there; built-in groups were never covered). `transform list extraneous-arg` also silently ignores the extra positional (same row).
- DF-073 (P4): integration-guide.md:591 enumerates 4 global flags for transform --help; live help shows 5 (--retries missing). One-line doc fix; same class as DF-068/README-8.

## Performance (Step 2b)

connect COLD 0.09s / WARM 0.03s rc=0 (pristine dd2, idempotent by spec identity: same ID 42a5d7de4eb39695; earlier arm rc=1 pair from `file://` prefix misusage disclosed — plain path is the working form). `transform list` COLD 0.05s (first run, creates dir) / WARM 0.02s. Dashboard boot <1s, all endpoints sub-ms. Loadavg sampled per arm (cat /proc/loadavg in logs; window ~7.4–8.7 on 16 cores — mild contention, consistent magnitude with fires 1–5). Nothing a user would notice → no PERF row, profiling not justified.

## Install leg (attempted this fire, never silent)

resolve rc=0 (repository-identity musterflow bound, no scan-budget refusal this fire — with the repo-dir argument the guard has not reproduced since fire 5). launch rc=0 → agent 0c8000cd @ bunker-mvp, tested_sha=bd25b6ad (THIS tick's HEAD, bound), battery detached ttl 4h; evidence /tmp/bunker-qa-evidence-20261208T023143Z-23479.jsonl (launch cell OK at 02:32:30Z; dirty=7 disclosed — the untracked evidence dir + gitreins byproducts this fire carries, no product dirt). Result recorded in the dogfood log entry / qa-20261208T023143Z collection.

## Environment / rig disclosures

- One `connect file://<path>` arm failed rc=1 ("open file:///… no such file") before the corrected plain-path arms: my argv misusage, not a product defect — file:// is a URL fetch. Disclosed, not filed.
- `echo rc=$?`-style inline captures printed masked garbage twice under the sandbox (auth_bogus/auth_flag displays); re-captured ALL rc values into raw/rc_census.json via python subprocess — that file is the authority.
- Scratch root: ~/.hermes/cache/scratch/mf-df-20261208-0222 (archive build, scratchhome + home2, dd1/dd2, backend :20088, dashboard :19981). Ports census-checked free; `ss` census quiet after teardown (see INDEX check at close).
- go build wrote only into scratch. Repo tree untouched until records closeout (evidence dir + board rows + log entry, path-limited commit).
