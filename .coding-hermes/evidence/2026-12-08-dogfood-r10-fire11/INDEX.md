# Evidence Index — musterflow-dogfood-2026-12-08-06-15-00 (round 10 fire 11)

- **Lane delivery count:** 19th musterflow-dogfood lane delivery tonight (fire 10's recount of 18 + this one; DuckBrain key `/dogfood/musterflow-dogfood-2026-12-08-06-15-00`).
- **Tested tree:** commit-time HEAD `9736c97` + the records-only board harvest `ee347af`. Product diff `9736c97..HEAD` = `.coding-hermes/board/tasks.jsonl` ONLY (8 lines, SCHED-GAP-17041 stranded-row harvest) — runtime-identical to the tree fire 10 graded (`eca259c`).
- **Build:** git-archive HEAD extract at `~/.hermes/cache/scratch/mf-df-0615/tree` (OUTSIDE git — version stamp absent, plain-build shape; disclosed as part of DF-054). `make build` COLD **4.26 s** rc=0 (555 MB maxrss), WARM **0.18 s** rc=0 (`raw/build-cold.log`, `raw/build-warm.log`).

## Fresh surface (none of today's 18 prior deliveries walked it): the README headline spec→CLI workflow end-to-end

What HOLDS (all rc from shell after full capture; outputs in raw/):
- `connect https://petstore3.swagger.io/api/v3/openapi.json` COLD rc=0 **0.59 s** → "✓ Connected: swagger-petstore-openapi-3-0, ID 715e581e0d464caa, Version 1.0.27" (`raw/connect-cold.log`). WARM rc=0 **0.42 s** (`raw/connect-warm.log`).
- README's generated call, cold: `swagger-petstore-openapi-3-0 pet find-pets-by-status --status available` rc=0 **0.26 s** → correct typed table of LIVE petstore rows (`raw/call-cold.log`); warm 0.32 s (`raw/call-warm.log`). Wall time is dominated by the remote HTTP round trip.
- stdout/stderr separation correct: INF access log ("01:17:55 INF HTTP response received status=200 OK") goes to **stderr only**; stdout carries the clean typed table a script can parse (`raw/call-stderr-split.{stdout,stderr}`) — probed because the combined log initially made it look like a leak.
- `catalog search github` rc=0 **0.15 s**, reproduces the corrected README example (`raw/catalog-search.stdout`).
- `--help` complete and accurate for the walked verbs.

What BREAKS / corroborates (row-ready, NOT filed — write boundary):
- **DF-054 re-proven live (carry unchanged):** `--version` → rc=1 "Error: unknown flag: --version" in the plain (archive) build, 0.02 s — the documented `make build` + version smoke cannot complete end-to-end in a fresh non-git build (`raw/cli-version.log`).
- **DF-080/DF-081 corroboration (DF-081's export arm):** `export --output-file <scratch>/export-test.jsonl` → rc=0, the flag path is **NOT created** (`ls` verified), stdout prints "✓ Exported 1 APIs to <HOME>/.musterflow/registry.jsonl" — the output-file flag is silently ignored and the success text names a path the user never asked for (`raw/export-test.{stdout,stderr}`). Population re-hit today: any export user passing the documented flag.

## Performance (Step 2b) — verdict: NO new PERF row, no profiling

Headline op (connect → first generated call) cold AND warm: connect 0.59 s cold / 0.42 s warm; generated call 0.26 s cold / 0.32 s warm (remote RTT); `make build` 4.26 s cold / 0.18 s warm; catalog search 0.15 s. All sub-second except the standard cold Go build; nothing a user would feel. The one four-digit floor on the board, PERF-003 (authed call ~150 ms overhead), already owns the only felt mechanism; unverified here because the walked happy path does not attach credentials.

## Install leg: COVERED

Product surface byte-identical since the leg ran fresh (`make build` 4.04 s rc=0 at fire 10's tree, battery qa-20261208T050155Z graded fe8c604): diff `9736c97..HEAD` names only the board harvest. A covered leg earns neither a battery nor a SKIPPED row. Carried caveat unchanged (fresh-install cell is `go build ./...`, not `make build` + version smoke — DF-054). bunker-qa.sh was NOT launched this fire; no explicit SKIPPED-install-bunker row minted per the coverage rule.

## Pending-row pin decay

Tonight's pending DF-053/054/055/057-059/061-065/067/068/072-078 anchors hold: the runtime product diff since fire 10's graded tree is empty (board-only), no re-run owed; DF-081's export anchor re-proven live above (fresh corroboration on its population).

## Rig notes

- First fire-census jq ran slurped (`-s`); a sibling census in the same call ran NON-slurped and died `Cannot index string with string "status"` per row — the exact documented census-rig error, self-inflicted; re-run slurped (76 pending confirmed). Disclosed for the record.
- Foreman tick 2026-12-08-05-22-56 was LIVE hostside during this fire (untracked `waves/` + `.gitreins/` residue observed in the shared checkout); this fire stayed read-only outside its record paths and built from `git archive HEAD` per the shared-checkout doctrine.
- Real `~/.musterflow` untouched: every product probe ran under scratch HOME `home1` with the product's own data dir inside it.
- Scratch root `~/.hermes/cache/scratch/mf-df-0615` (24 h prune — raw copies committed here).
