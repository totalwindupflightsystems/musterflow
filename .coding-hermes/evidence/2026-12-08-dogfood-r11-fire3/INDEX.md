# Dogfood r11 fire 3 — tick musterflow-dogfood-2026-12-08-11-22-42

Tested tree: `4b48d09` (HEAD). Product diff `40429fc..HEAD` = 93 record-only files
(board, dogfood-log, prior evidence dirs), **zero `.go` product lines** — runtime-
identical to every tree graded tonight (40429fc / 47c19c3). Fix verifications that
fire 1 green-verified at 40429fc (DF-061, DF-063, DF-070, DOC-034 arms) therefore
stand unchanged; this fire re-derived them at the tree, not re-ran them.

Fresh surface: **(1) closing fire 2's open clause — rendered-browser arm re-attempt;
(2) carried-findings filing pass** — re-proof by fresh reproduction (not inheritance)
of the round-10 row-ready findings that earlier write boundaries left unfiled, at the
current tree, with fresh scratch fixtures, then filed as rows (this dispatch's write
boundary permits filing findings rows; it prohibits modifying code and editing/closing
existing rows).

## Arms

### A. Same-titled API pair (fresh scratch fixtures :20311 alpha / :20312 beta,
same spec title `df-probe-shdw`, identical operationIds getEcho/getSecure)

- connect cold 0.04 s rc=0 (alpha), warm 0.03 s rc=0 (beta); re-connect ×3 0.04 s each.
- `list` shows BOTH APIs (ids 507b704d…/376c0879…, same displayed name).
- `--help` lists the group name **twice** (two identical lines, no id hint).
- CLI call `df-probe-shdw echo get-echo` ×4 → `served_by beta` every time, silently
  (no warning, no disambiguation) — raw/call_*.time, call outputs.
- MCP tools/list → 4 tools, correct `-2` namespacing (DF-039 fix live at HEAD);
  `df-probe-shdw__getEcho` → `served_by alpha` — **MCP and CLI resolve the same
  conceptual call to DIFFERENT backends**.
- Name-keyed auth: `auth add df-probe-shdw --key/--type bearer` rc=0; `auth get`
  echoes the plaintext token (DF-040 landed design: plaintext in config.yaml);
  both `/api/apis` entries still show auth_type "none" — cred binds to the name,
  not the API row.

### B. MCP credential gap (re-proof; filed as DF-083)

- tools/list → getSecure inputSchema `{"properties":{},"type":"object"}` (raw/mcp…).
- tools/call getSecure `{auth:"df-probe-shdw"}` → HTTP 200 isError=true
  `Error: HTTP error: 404 Not Found`; alpha wire log: `GET /secure?auth=df-probe-shdw`,
  no Authorization header (raw/wire_alpha.json).
- Bare call (credential NOW stored) → 401 Unauthorized — credential still not attached.
  Source at HEAD: `internal/mcp/retrypin.go:20` → `musterMcp.ExecuteHTTP(base, method,
  path, args)` — no credential parameter; no hook in `internal/mcp/tools.go Execute`.
- `{auth:"no-such-cred"}` → 404; wire: `GET /secure?auth=no-such-cred` — a non-
  existent credential name is forwarded as a query param with no validation.
- CLI twin (fresh proof): `df-probe-shdw secure get-secure --auth df-probe-shdw`
  → 200, `secret ok, served_by beta`; beta wire: `GET /secure`, `auth Bearer ***`
  (raw/wire_beta.json). CLI path fine; MCP path missing.
- Dedupe: DF-064 owns the missing-required-arg population; DF-067 owns the CLI
  bare-call shape — distinct populations, same non-validation root.

### C. Origin validation (re-proof; filed as DF-084)

- `Origin: https://evil.example` on POST /mcp → 200 (full tools/list).
- Same Origin on GET /api/apis → 200. No DNS-rebinding defense on either surface
  (reproduces fire 10's finding at 4b48d09, arm captured this fire).

### D. Dynamic completion (fresh this fire; filed as DF-085)

- Bash completion script generates fine: `completion bash` → 426 lines rc=0.
- `__complete "df-probe" ""` in the exact user shell shape (no flags, dashboard on
  config port) → `[Debug] [Error] unable to find a command for arguments: [df-probe]`,
  zero completions — for the very group `list` prints and the dispatcher resolves.
- Also fails with flags present (`--data-dir …`, routed) and under `--no-dashboard`
  (local mode, registry present): dynamic groups never complete; STATIC groups
  (`flow` → create/list/run) complete fine in both modes. Round 9 recorded
  "dynamic completion hold" (5a842da, September) — regression candidate; no bisect
  run this fire.

### E. --dashboard-addr URL form (re-proof; filed as DF-086)

- `--dashboard-addr http://127.0.0.1:20310 list` rc=1 → the DuckDB lock error whose
  remedy says `pass --dashboard-addr 127.0.0.1:20310 to this command` — the command
  JUST passed that value in URL form; the router only recognizes bare host:port
  (raw/urlform.*). Distinct mechanism from DF-079 (remedy text omits --data-dir);
  sibling noted in row. Corroboration: with config port set to 20310, the bare form
  works (raw/barecall).

### F. default_format inert (source-level re-proof; filed as DF-087)

- Grep at HEAD (no consumer of the setting in the output path):
  internal/config/config.go:20 (field), :86 (default "table"),
  internal/cli/root.go:754 (config show prints), root.go:791 (config set writes),
  internal/app/connect.go:267 (hardcodes `DefaultOutputFormat` constant, ignores cfg).
- Docs claim behavior: specs/cli.md:374 "default output format for API calls",
  README.md:263. config set auto_completion default_format → rc=0 ✓ (no effect).

### G. Config dual-plane (observation; handoff, no new row)

- Routed `config set port 20310` → ✓ Set port = 20310 (rc=0); `config show` →
  Port: 20310; **local file `$DATA/config.yaml` still says `port: 9876`**; and a
  local-mode lock error afterwards printed `config currently says 9876`
  (internal/cli/storeerr.go:66 reads the file plane). Same mechanism family as
  REVIEW-MUSTERFLOW-20261208-1 (P1 pending: data_dir not relocated); population
  extension for that owner + DF-079 owner (remedy chain: `config set port N` as
  printed routes through the dashboard and updates the SERVED plane, not the local
  file the lock error reads).

### H. Rendered-browser arm (fire 1+2 open clause — still CLOSED by fleet infra)

- Target-level CDP verbs answer (getTargets listed 19 targets; createTarget ok;
  closeTarget ok).
- NEW tab: Page.navigate → **30 s timeout** (wait 20 s), second failure; my new
  tab's Runtime.evaluate → 10 s timeout (TWO attempts).
- Control: an EXISTING about:blank tab evaluates fine (`1+1` → 2).
- Contrast vs fire 2 today: fire 2's controls evaluated on about:blank NEW tabs —
  **the wedge WIDENED** (new targets unevaluable, pre-existing blank tab fine).
  Not a musterflow defect (server + SPA serve correctly per fire 1/2 and this
  fire's served-HTML check earlier in the walk). Fleet browser-daemon page-level
  CDP wedge: block count now fire 1 ×2, fire 2 ×3, fire 3 ×3 with a changed
  trigger boundary. Row-ready infra finding for the daemon owner, recorded in
  the entry + DuckBrain, no musterflow-board row (misdirected).

### I. Route table recount (DOC-22 owner handoff)

- specs/dashboard.md:67 (HEAD) claims "exactly 13 route patterns (server.go:101-127)".
- Fresh census: `mux.Handle|mux.HandleFunc` occurrences inside the registerRoutes
  body = 15; distinct path strings = 15 (per raw/routecount.txt) — the two numbers
  disagree at the margin (" and /api patterns carry two handlers each), so the
  exact distinct-pattern count is left to the owner; fire 12's 13-claimed-vs-15
  drift reproduces. DOC-22's own anchor (":60 says exactly 8") no longer matches
  HEAD text — stale-pin risk recorded, row untouched.

## Perf (Step 2b) — nothing user-noticeable, no PERF row

- connect cold 0.04 s / warm 0.03-0.04 s ×4; generated call 0.02-0.03 s ×4 (rc=0);
  build 4.66 s; all consistent with every prior fire tonight (loadwindow ~3.5-8.7
  on 16 cores). No headline operation exceeds 50 ms; a win nobody can feel.

## Install leg

- Attempt 1+2: pre-execution guard refused (scan budget, depth 1) — command never
  ran; script is a 470,605-byte regular text (under the 1 MiB ceiling).
- Attempt 3 (same shell invocation minus the leading-env difference): ran but
  exited 1 after 93 s — MY rig gap, not the harness: `bunker-qa.sh launch` needs a
  positional repo-dir (`launch "$2"` under set -u, bunker-qa.sh:7302); corrected
  from the references and reclassified.
- Attempt 4: **`BUNKER_QA_PROJECT_IDENTITY=musterflow bunker-qa.sh launch
  /home/kara/musterflow --server bunker-mvp --evidence <scratch>/qa-evidence-launch
  --keep`** → LAUNCHED agent **e4affb39**, EVIDENCE_SHA256 31f36aae…, phase B
  (collect) async. Host reachability proven read-only meanwhile
  (`bunker list --server bunker-mvp --status all` answers; a9f7d745 absent —
  fire 2's teardown re-verified as a side effect).
- Phase-B collect + cell tally recorded in the log entry; if collect cannot run
  before closeout the leg is reported honestly as launch-OK/collect-pending.

## Records

- raw/ files: arm outputs, wire logs (both fixtures), timing files, config-plane
  outputs, apis.json, completion outputs, routecount. All loopback + throwaway
  scratch fixtures; the throwaway scratch token is masked to `***MASKED***` in
  raw/config_head_redacted.txt; no real credentials anywhere (fixtures accept only
  `Bearer <masked>`); git grep secret-audit run before staging.
- DuckBrain: /dogfood/musterflow-dogfood-2026-12-08-11-22-42 (namespace musterflow).
