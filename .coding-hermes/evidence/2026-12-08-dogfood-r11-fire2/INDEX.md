# Dogfood round 11 fire 2 — tick musterflow-dogfood-2026-12-08-10-38-09 (2026-12-08)

Tested tree: musterflow HEAD **47c19c3** (git archive build, scratch HOME + scratch
--data-dir; loopback fixtures on 127.0.0.1:18099, untokened dashboard on
127.0.0.1:20221). Product delta since the tree fire 1 graded (40429fc):
**records-only** — `git diff --stat 40429fc..HEAD` touches board/log/evidence paths
only, zero product source. First delivery of this tick label (agent.log census: 1
turn_context hit; dogfood-log grep 0; DuckBrain namespace grep 0). This is a
records-only fresh-surface fire on an unchanged tree.

## Arms

### A. Promise headline (re-measured at the current tree) — GREEN, nothing user-noticeable
- connect COLD 0.05s rc=0 (fresh scratch HOME+data-dir, no dashboard)
- connect WARM routed ×5 = 0.04s each rc=0
- generated CLI `dogfood-local-api ping.json get-ping` ×3 = 0.03s each rc=0 (formatted table from fixture)
- dashboard boot spawn→ready wall 0.525s (loop-probed at 0.5s granularity; fire 13's
  finer 0.129s "boot" number stands for the mechanism)
- loadavg 8.3-8.7 on 16 cores across all arms; every number behind an rc=0 success output
(raw: connect_cold.out/.time, connect_warm_1..5.time, gencall_1..3.time, gencall_1.out, boot.out, walk_a.log)

**Perf verdict (Step 2b): nothing user-noticeable — no PERF row filed.** Every
headline operation is ≤0.05s; consistent with fire 1's measurements on the same
tree content.

### B. Rendered-browser arm (fresh surface; fire 1 disclosed UNVERIFIED) — STILL UNVERIFIED, now attributable
Four attempts documented, two distinct clients, same daemon:
1. `Target.createTarget` → new tab OK; `Target.getTargets` OK; browser tab parked at
   about:blank evaluates OK (`Runtime.evaluate` 1+1=2 on an existing about:blank
   target). Then `Page.navigate` to the dashboard → **30s CDP timeout**.
2. `location.assign` into the same tab → later `Runtime.evaluate` → **30s timeout**.
3. An existing ATTACHED tab already parked at http://127.0.0.1:20221/ (prior-fire
   residue) → `Runtime.evaluate` → **30s timeout**.
4. `browser_exec` (Browser Use CLI, separate harness, same daemon) →
   `Page.navigate` daemon IPC timeout after 5s (full traceback in the session log).
Pattern: **page-level CDP against LOADED pages hangs; target-level CDP (getTargets /
createTarget / closeTarget) stays live; about:blank targets evaluate.** This is the
same failure shape fire 1 hit twice this morning ("browser daemon down"). It affects
every project's rendered page in this browser, not musterflow's — the served SPA it
wants to render is fine (arm C). Classification: **fleet browser-daemon page-level
IPC wedge** — a row-ready infra finding for the daemon owner, NOT a musterflow
product defect. No token or key material from sibling tabs is quoted in this
evidence. My created tab was closed (`Target.closeTarget` rc=0).
(raw: browser-daemon-probe.md)

### C. Served SPA, untokened — GREEN
GET / → 200, 6496-byte static shell: title "MusterFlow", quick-start block, DF-070
auth-required CSS present (`.auth-required` block). The tokened-registry state arm
was server-side verified green at the same tree by fire 1's arms (cited there,
raw dash_apis_auth.json / dash_root2.html); this fire adds no tokened re-boot on an
unchanged tree.
(raw: spa_root.html, walk_a.log)

### D. Workflow arms — GREEN, one rig disclosure
- REST `POST /api/flows` → **201** `{name:"walk-a-flow"...}`; `GET /api/flows` → 200 (2 flows)
- CLI `flow create --name walk-a-cli-flow` → rc=0 with the routed note: "--data-dir
  .../data is served by the running dashboard at http://127.0.0.1:20221; routing
  this command through it"
- `catalog search pets` offline → rc=0 "No catalog entries found." — docs say the
  catalog is the *remote* community catalog; no offline-data promise exists, so an
  offline empty result is leg behavior, **not filed**.
- Rig disclosure: an out-of-box `swagger-petstore-openapi-3-0` attempt routed
  through the scratch dashboard failed rc=1 "unknown command" — generated command
  groups exist only for CONNECTED apis, and my earlier bare `--help` probe had read
  the controller's real registry (default HOME). Rig gap, not a product arm; the
  registry's `list` arm itself verified the scratch registry correctly (1 API, the
  content-based id 9e147e1a050203c8 identical to fire 1's — deterministic).
(raw: flow1.json, flowlist.json, catalog_pets.out, petstore_obo.out, list1.out)

### E. Install leg (bunker-qa) — RAN at the current tip
- Launch attempt 1 on bunker-mvp: spawn timeout ×3 (45s each; host at CPU 146%, 8/50
  agents, five sibling agents spawned earlier today). Guarded retry on the same
  host SUCCEEDED (BUNKER_QA_PROJECT_IDENTITY=musterflow, BUNKER_QA_EVIDENCE under
  the tick scratch). Launch stderr again showed the two `with:: command not found`
  lines at bunker-qa.sh:2160 (known harness cosmetic).
- agent **a9f7d745** @ bunker-mvp, ttl 4h, launch ~10:53Z, `qa-run.finished` present
  by 11:03Z with 20 ledger rows; collect 11:06Z (COLLECT-ADOPT tick-death-orphan,
  new_tick_pid 88572).
- **tested_sha 47c19c3** = live HEAD (target-binding OK, launch OK).
- Ledger tally (30 rows incl. collect metadata): **16 OK / 3 FAIL / 6 UNVERIFIED /
  1 SKIPPED / 1 N/A / 1 INFO / 1 WARN / 1 PARTIAL** (each token counted separately).
- Install-carrying cells: **fresh-install OK** (`go build ./...`), **lint OK**
  (go vet rc=0), **tests OK** (`go test ./... -count=1`, 13/13 packages), **docker_build OK**.
- The 3 FAILs are the documented non-product classes carried by every battery today:
  compose_config (documented `${VAR:?}` fail-fast on MUSTERFLOW_DASHBOARD_TOKEN),
  ci-pass / ui-probe (act sandbox + battery start-probe argv mismatch).
- The 5 chaos cells + ci-act UNVERIFIED: `tmpdir-preflight` INFO says ENV-BLOCKED
  (insufficient temp space before chaos on the agent TPMFS) — battery environment
  limit, not product verdicts. collect PARTIAL = 10/15 stages for the same reason.
  evidence-outside-repo WARN: evidence intentionally passed into the tick scratch
  during collect; the persisted copy lives at
  `/home/kara/.hermes/qa/evidence/musterflow/qa-20261208T110405Z`
  (EVIDENCE_SHA256 ee9374c038ef8dbac8f1e94cb00279709378f867cfae2bedde7a220580671b19).
- **Teardown: a9f7d745 absent from `bunker list --server bunker-mvp --status all`.**
- **No SKIPPED-install-bunker row owed: the leg ran and graded the tip.**
(raw: battery-cells.jsonl)

### F. Records handoff (this lane files zero rows; read-only)
1. **Stale-pending board rows whose fixes are merged at HEAD and verified green twice:**
   DF-061 (REST 409), DF-063 (MCP -32602), DF-070 (SPA auth-required), DOC-034
   (shipped flags), DF-072 (unknown group subcommand nonzero exit). All five carry
   `status:"pending"`, a `worktree` + `branch` (`wt/…`), and no `foreman_note`,
   while their fix commits (8a35471, 5aa58e2, 4111d63, dd18262, 0e89871) are merged
   at 40429fc..HEAD. Fire 1 verified DF-061/063/070/DOC-034 live green; DF-072's
   fix commit is at HEAD; the sibling wave already closed the analogous DF-058/069/074.
   Row-ready close list for the foreman.
2. **Browser-daemon infra defect (arm B):** page-level CDP wedge on loaded pages;
   blocks the rendered-browser dogfood surface for fire 1 (×2) and this fire (×3).
   Row-ready for the daemon owner, not musterflow.

## Rows filed this fire: ZERO
Trace = this evidence dir + dogfood-log entry (same fire) + DuckBrain key
`/dogfood/musterflow-dogfood-2026-12-08-10-38-09` (namespace musterflow).
Deliveries: 26th lane delivery by recount (fire 1 recorded 25 by its own recount;
this is the next label). Foreman: musterflow-foreman enabled, admission_mode=tasks,
cooldown 7200s (< 14400) — not woken. Family census 11/11 lanes enabled, none
disabled_at (pages: 500+243=743=total).
