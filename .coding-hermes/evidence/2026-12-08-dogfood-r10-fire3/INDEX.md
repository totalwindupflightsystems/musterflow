# Dogfood round 10 fire 3 — MCP surface walk (index)

- Tick: `musterflow-dogfood-2026-12-08-01-06-48` (5th delivery of the lane tonight; first fire of THIS tick id)
- Tested tree: HEAD `e3b4c27` (product delta vs round 9/10's 8fa8f4d/b2f7b04/fa8e521 is records-only — board/log/evidence paths only, verified with `git diff --stat fa8e521..HEAD`)
- Build: fresh `git archive HEAD` → scratch `go build -o musterflow ./cmd/musterflow/` (go1.26.5), BUILD_OK
- Scratch root: `~/.hermes/cache/scratch/mf-df-20261208-fire3/` (rigs `mcp_walk.py`, `mcp_walk2.py` copied here byte-for-byte; backend = the committed round-9 rig `probe_api.py` on :20081, dashboard :19971, pristine HOMEs + data dirs)
- Rigs committed in `raw/` for reuse; outputs committed; no credentials anywhere in the bundle (all local loopback, tokenless scratch dashboards).

## Arms

Walk script 1 (mcp_walk.py) — 16/19 PASS, 3 FAILs all attributed (see rig disclosures):

| step | result | evidence |
|---|---|---|
| backend_up | PASS | probe rc=200 title=probe-pets |
| connect_cold | PASS rc=0 37ms (pristine dd1) | connect_cold.txt |
| connect_warm | PASS rc=0 26ms (same dd1) | connect_warm.txt |
| connect_cold2 | PASS rc=0 71ms (pristine dd2) | connect_cold2.txt |
| config_port | PASS rc=0 | config set port (valid keys: port, default_format, auto_completion, data_dir) |
| dashboard_boot | PASS 52ms health={"connected_apis":1,"status":"ok"} | boot.txt |
| mcp_initialize | PASS http=200 protocolVersion=2024-11-05 | mcp_initialize.json |
| tools_list | PASS http=200 <1ms, 12 tools: 6 namespaced `probe-pets__*` + 6 bare | tools_list_1.json |
| naming_v2 | PASS namespaced AND bare present (DF-039 contract shape) | naming_1.txt |
| tools_call_array | PASS http=200 <1ms content[0].type=text, parsed=list of 2 (DF-016 fix live) | mcp_call_array.json |
| tools_call_object | PASS get-pet id=1 → {"id":1,"name":"probe-cat","status":"available"} | mcp_call_object.json |
| tools_call_unknown | FAIL rig artifact → see arm 2 below | mcp_call_unknown_full.json |
| tools_call_missing_arg | PASS step, but see finding DF-064: no inputSchema validation; call forwarded with empty path param → backend 404 surfaced as isError "HTTP error: 404 Not Found" (structuredContent code "unclassified") | mcp_call_missing_arg.json |
| mcp_info | PASS tool_count=12 parity with tools/list | mcp_info_1.json |
| dynamic_add_connect | PASS rc=0 45ms — NOTE: reconnecting the SAME spec is idempotent (same connection ID bf5fd5cd82d5d445), so no second API was created | dynamic_add.txt |
| dynamic_add_tools | FAIL rig premise (asserted 2 namespaced sets; idempotent connect meant 1) | tools_list_2.json |
| removal_updates | FAIL rig premise (same cause; tools went 12 → 0 correctly when the ONE real connection was disconnected — immediate, no restart: DF-029 fix behavior observed) | tools_list_3.json |
| full_disconnect_zero | PASS tools_after=[] | tools_list_4.json |
| ports_quiet_after_teardown | PASS ss -tln clean | harness |

Walk script 2 (mcp_walk2.py) — 6/8 PASS, 2 FAILs are wrong expectations (disclosed):

| step | result | evidence |
|---|---|---|
| reconnect_probe_pets | PASS rc=0 id bf5fd5cd82d5d445 again (idempotency holds in a fresh data-dir too) | harness |
| unknown_tool_body | CAPTURED: http=200, NOT a JSON-RPC error; `result.isError=true`, content text `Error: tool "no-such-tool" not found`, structuredContent {class: tool_error, code: unclassified} → finding **DF-063** | mcp_call_unknown_full.json |
| connect_second | PASS probe-pets-two (local spec file, 1 endpoint, operationId find-pets, same backend URL) | spec2.json |
| collision_bare_withdrawn | OBSERVED (my assertion wrong): bare `find-pets` WITHDRAWN exactly per integration-guide.md:417 (per-operationId withdrawal); the five unique-to-probe-pets bare names correctly remain; 6+1 namespaced + 5 bare = 12 | tools_list_collision.json |
| collision_call | PASS probe-pets-two__find-pets returns the backend pets array | harness |
| disconnect_second | PASS rc=0 "✓ Disconnected: probe-pets-two" | harness |
| removal_precise | OBSERVED (my assertion wrong): after removing the second connection, first API's 6 namespaced tools remain and bare `find-pets` RETURNS (bare-while-unique) — 12 tools, exactly the documented "bare is ALSO published while it identifies exactly one connected API" contract; second API's tools vanished immediately, no restart (DF-029 fix live) | tools_list_after_disconnect2.json |
| ports_quiet | PASS | harness |

## Closed-row fix verifications (all four verified live at e3b4c27)

- **DF-015** dynamic ADD: second connect while dashboard running → tools appear without restart. PASS.
- **DF-016** array responses via tools/call: stringified JSON array in content[0].text. PASS.
- **DF-029** removal: tools update immediately on disconnect (both directions incl. bare-name restoration). PASS.
- **DF-039** collision/naming: namespaced always; bare per-operationId while unique; withdrawn on collision; restored on uniqueness. PASS.

## New findings filed

- **DF-062** (P2 docs): skills/musterflow-usage/SKILL.md v3.2.0 carries stale current-tense MCP claims contradicting guide+source+verified behavior: line ~75-76 "removal still broken, pitfall 1" + "Tool names are bare operationIds"; pitfall 1 (stale-on-disconnect guidance) and pitfall 11 ("Until fixed, never connect two APIs sharing operationIds") describe closed rows DF-029/DF-039 as live.
- **DF-063** (P2): MCP tools/call on unknown tool returns HTTP 200 with result.isError=true instead of a JSON-RPC error envelope — strict MCP SDK clients keyed on the error path cannot distinguish a routing miss from a success-shaped result (structured error IS present).
- **DF-064** (P2): tools/call performs no inputSchema required-argument validation — a missing required path param is forwarded with the empty value and the backend's 404 is surfaced as isError "HTTP error: 404 Not Found" (code unclassified), masking the caller's own malformed call.

## Performance (Step 2b — cold/warm protocol, same command)

- connect: COLD 37ms / WARM 26ms / COLD2(pristine) 71ms, all rc=0 (pristine data dirs, shared scratch HOME)
- dashboard boot: 52ms to healthy /api/health
- tools/list, tools/call: <1ms per verb (steady 3-sample set all 0ms)
- Verdict: nothing probed is slow enough for a user to feel; consistent with rounds 9-10 (r9's unexplained 1.64s first connect remains bounded as an environment artifact — this fire's controlled 37ms cold re-confirms). No PERF row; no profiling justified.

## Install leg — SKIPPED (attempted, not silent)

`bunker-qa.sh` refused pre-execution again by the gateway lifecycle scan-budget guard (the documented install path cannot run from this environment). The refusal was captured as this fire's audit receipt on the pending owner row **DF-055** (its acceptance criteria name the obligation for each fire: attempt, preserve the exact refusal, stay pending). No sibling skip row minted (dedupe rule; DF-060/DF-056 already folded into DF-055 by PM tick edd28ac). Fresh-install remains UNVERIFIED since d49da36 (2026-11-23).
