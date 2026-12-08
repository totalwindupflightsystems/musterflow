# 2026-12-08 dogfood r11 fire 8 — install leg run (tick musterflow-dogfood-2026-12-08-22-34-56)

## What this fire did

Prior fire (fire 7, tick 20-34-06) left exactly one open clause: the fresh-install
bunker leg, skipped on DF-092 (bunker-mvp disk 94%, 2.8G avail < 8G preflight floor).
This fire re-probed the host, found the blocker cleared, and ran the leg:

- Host probe: `bunker status` — bunker-mvp ONLINE, disk 74% (110.5/149.9 GB, ~39G free).
- `bunker-qa.sh resolve /home/kara/musterflow` → /home/kara/musterflow (primary checkout, .git).
- `bunker-qa.sh __target-bind /home/kara/musterflow` → verdict=bound, repo-identity=musterflow
  (origin-remote), evidence-project=musterflow.
- `BUNKER_QA_PROJECT_IDENTITY=musterflow bunker-qa.sh launch /home/kara/musterflow --server bunker-mvp`
  → agent=ca6e9265, ttl 4h, launched detached 22:49:45Z, launch preflight avail_bytes=35459600384.
- `bunker-qa.sh collect --evidence /tmp/bunker-qa-evidence-20261208T224912Z-982831.jsonl`
  (run twice: first returned RUNNING rc=0; second pulled+persisted+destroyed).
  Durable harness copy: ~/.hermes/qa/evidence/musterflow/qa-20261208T225942Z/.

## Battery verdict (tested_sha 1aad30c = HEAD)

30 evidence rows. Tally: OK=17, FAIL=5, UNVERIFIED=2, SKIPPED=2, INFO=2, WARN=1, N/A=1.

- **fresh-install: OK** — repo sync + toolchain bootstrap (go 1.27.5 discovered,
  gcc wrappers, make 4.3, jq 1.8.2) + `go build ./...` rc=0 on a clean machine.
  Cell scope is compile/dependency-install (harness notes: "no artifact expected for
  [go build ./...]"). Binary-run smoke: the ui-probe cell's native invocation executed
  the built binary (it printed root help — see QA-MUSTERFLOW-011). lint OK (go vet rc=0),
  tests OK (go test ./... -count=1, 13/13 packages). Documented-workflow smoke carried
  from fires 4-7 loopback walks on product-identical trees (d79a9a3..HEAD is records-only,
  verified: no product path in the diff). **The leg fire 7 carried on DF-092 is closed at
  1aad30c; the closing audit event is on DF-092 (event 1796690578773324439).**
- **docker_build: FAIL + ci-pass: FAIL + ci-act: UNVERIFIED — ONE host mechanism, not
  product.** docker-build.log Step 3/15 (apt-get step container): "failed to create task
  for container: OCI runtime create failed: runc create failed: unable to apply cgroup
  configuration: unable to start unit docker-*.scope (...Delegate=true...): Interactive
  authentication required." Identical shape in the act container. Fire 4's battery graded
  docker_build OK at 4b48d09 (product-identical content) at 11:50Z same day → environmental
  regression between 11:50Z and 22:51Z. Filed **QA-MUSTERFLOW-010** (owns the mechanism).
- **compose_config: FAIL** — MUSTERFLOW_DASHBOARD_TOKEN required-variable interpolation error,
  cell ran BEFORE the compose plugin bootstrap row → reproduces **QA-MUSTERFLOW-009**
  (bootstrap order); audit event 1796690578773324440 left on that row.
- **ui-probe: FAIL** — recurring false FAIL (fire 4 identical): candidate ports
  [3000 5173 8000 8080 8081 8766 8767 9000 9090] exclude the documented :9876 dashboard,
  and the generic go-native start invocation exits printing root help. Filed
  **QA-MUSTERFLOW-011**. Per QA-MUSTERFLOW-007 doctrine a cell whose app never started
  must grade UNVERIFIED, not FAIL.
- **upgrade N/A** (no release tags); **docker-deploy + chaos-shutdown SKIPPED** (safety gate:
  controller is the live Hermes host); **chaos-disconnect INFO** (passes with network cut);
  **chaos-corruption OK**; **chaos-resource UNVERIFIED** (documented ulimit-cap artifact —
  the 8 named tests were LOST under the 3G cap, not regressions); **chaos-errorpath INFO**
  (app exits cleanly rc=0 on missing config — recurring since fire 4, observation, unowned).
- **destroy-verify: FAIL** — agent ca6e9265 destroy-refused:live_processes after 3 attempts
  (7.2G), joining 20a61ccc (7.3G, 19:43Z) and 0c2cf6cc (7.6G, 19:19Z): ~22G of residue
  accumulating toward the disk-full state DF-092 filed. Re-read via
  `bunker list --server bunker-mvp --status all --page-size 100` post-collect (7 agents,
  printed total = parsed total). Left for TTL reaping / manual destroy once host cgroups
  recover — a 4th destroy attempt into the degraded cgroup layer was not spent.
- evidence-outside-repo WARN: the /tmp collect ledger is deletable; this evidence dir +
  the harness durable copy are the citations.

## Perf (Step 2b)

Install leg wall time: launch 22:49:45Z → collect complete 23:01:23Z ≈ **11.5 min** for a
full fresh battery on a clean agent (toolchain bootstrap + module downloads included;
fresh-install cell itself ~35s). CLI-path numbers carry unchanged from fire 7 (tree
identical): warm generated call ~0.023-0.028 s ×5, retry ladder 0.24-0.31 s (3 attempts),
0.99 s (5). Nothing user-noticeable beyond the PERF-001-owned stalled-upstream wait →
**no PERF row, no profiling** (a win nobody can feel is not a finding).

## Files

- raw/evidence.jsonl — merged 30-row battery ledger (sha256
  c5f1289ae9c7379a1b32d3cca2051b403cc6b476be73a615e1d5ce4f0b8af968; verified via
  `bunker-qa.sh verify-evidence ... --expect ...` → EVIDENCE-VERIFY=MATCH)
- raw/manifest.json — harness manifest (stage_accounting=complete, stages_missing=none)
- raw/docker-build.log — the decisive cgroup attribution log

## Board writes this fire

- QA-MUSTERFLOW-010 (P2) — bunker-mvp docker cgroup degradation + residue mechanism
- QA-MUSTERFLOW-011 (P3) — ui-probe false FAIL (port list + invocation mismatch)
- audit event 1796690578773324439 on DF-092 — install leg closed at 1aad30c + residue census
- audit event 1796690578773324440 on QA-MUSTERFLOW-009 — compose_config reproduced

Sibling batteries in flight on bunker-mvp during this fire (not graded here): 9c64f89c
(4.7G, running), 7a4418ff, 2a47e54f, long-lived ci-e2e-01. Harness residue note: launch
printed `with:: command not found` twice (line 2160) — non-fatal, launch completed.
