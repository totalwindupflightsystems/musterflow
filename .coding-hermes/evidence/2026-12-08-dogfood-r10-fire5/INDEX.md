# Dogfood r10 fire 5 evidence index — tick musterflow-dogfood-2026-12-08-01-53-04

Tested tree: HEAD dc81782a (canonical /home/kara/musterflow). Product diff
8fa8f4d..HEAD over cmd internal go.mod go.sum Makefile web flows specs docs
scripts is EMPTY (records-only), so the tree graded here is product-identical
to rounds 9/10 fires 1-4 (8fa8f4d/b2f7b04/fa8e521/e3b4c27). Build:
`git archive HEAD | tar -x -C build`, `go build -o musterflow ./cmd/musterflow/`
(go1.26.5, prints 0.1.0). Surface: THE DASHBOARD WEB UI — never walked tonight
(rounds 6-8 last touched it); walked in a real browser (harness Chrome) plus
curl/DOM extraction.

## Rig

- Probe backends: scratch copies of the committed round-9 probe backend
  (probe_api_r9.py, never edited in place). Copy 1 on :20083 with the XSS
  payload carried in the OpenAPI info TITLE (expected to be sanitized);
  copy 2 on :20084 with the payload in info.DESCRIPTION (the hit).
  Payload: <img src=x onerror="window.__xssFired=(window.__xssFired||0)+1">.
- Dashboards: dd1/homeA scratch HOME; dash A tokenless :19972 (cwd=scratch →
  serves EMBEDDED UI), dash B tokened :19973 (separate registry dd3), dash C
  tokenless :19974 (cwd=build → serves REPO web/index.html). Ports
  census-checked before binding; `ss -tln` quiet after final teardown.
- Throwaway dashboard token redacted to REDACTED-SCRATCH-DASHBOARD-TOKEN in
  every artifact (grep audit over the evidence dir: 0 raw occurrences;
  token.txt itself stays in scratch only).

## Files (raw/)

- driver1_results.json — connect COLD/WARM/COLD2 timings + dash A boot +
  arm A curl statuses. connect 0.109s / 0.118s / 0.117s, all rc=0; dash boot
  0.112s. CAVEAT: loadavg_connect.txt shows 49.20/27.27/17.57 on 16 cores —
  the window was CONTENDED, so these absolutes are NOT comparable to fires
  1-4's quiet-window 25-71ms pairs; magnitude is consistent and nothing was
  user-noticeable. Round 9's unexplained 1.64s first connect still does not
  reproduce even under load.
- driver2_results.json / driver2_connects.json — tokened-dashboard arm
  (dash_b_apis_noauth 401/25B; dash_b_apis_bearer 200/434B token redacted;
  dash_b_health_noauth 200/35B) + dashboard-routed connect (rc=0, same API id
  — idempotency holds through the HTTP routing path).
- driver3_results.json — repo-UI arm: dash_c_root 9244B vs dash_a_root 2705B
  (embed drift live-confirmed, cwd-gated), catalog search 200/25B, endpoint
  timings 0.1-1.3ms (not user-noticeable).
- dash_*.http — captured HTTP bodies (arm evidence quoted in the rows).
- connect_*.out/.err — CLI captures; connect_cold.out shows title-payload
  slugification (sanitized) vs dash_a_apis_again.http raw description (NOT
  sanitized).
- ui_walk_results.json — the three browser walks: XSS execution proof
  (window.__xssFired==1 on BOTH UIs), tokened-dashboard false-empty readback,
  API-detail expansion + catalog-search UX.
- ui_shot_1.png — screenshot of the repo-UI walk (:19974).
- install_resolve5*.out/.err, install_launch.out/.err, bunker_census.txt —
  the install leg: resolve + launch dispatch outputs, bunker census
  (8 servers ONLINE incl bunker-mvp reachable). NOTE this tick the launch
  DISPATCH SUCCEEDED (no scan-budget refusal) — battery runs detached on
  bunker-mvp agent 165d574f (fresh-install cell, ttl 4h). Phase B collection
  is the collecting tick's work; the dispatch receipt here does not yet grade
  the install itself. Two `with:: command not found` lines from the script
  (line 2160) are script-side noise during preflight, launch completed rc=0.

## Rig disclosures

- driver2.py v1 generated the :20084 probe with broken quote nesting (syntax
  error) and a dd1 connect hit the DuckDB single-writer lock (helpful error,
  PID + remedy named); fixed by pre-building the probe and routing the dd1
  connect through the running dashboard — the lock error's own remedy.
- An orphan probe2 listener from the second failed driver2 run survived the
  first teardown (pids.txt carried a stale pid); killed by its ss-reported
  pid (3610611); final `ss -tln` census quiet for 19972/19973/19974/20083/20084.
- Only the last browser screenshot is preserved (the harness overwrites the
  shot path per capture); DOM extraction JSONs carry the other walks' state.
