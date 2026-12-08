# Dogfood r10 fire 4 evidence index — tick musterflow-dogfood-2026-12-08-01-24-55

Tested tree: HEAD 6de9534772271a61ccf001f1e888deb50081912e (canonical
/home/kara/musterflow, origin/master 0/0 parity at walk start). Product diff
e3b4c27..HEAD is records-only, so the tree graded here is product-identical
to the round-10 fires 1-3 trees. Build: `git archive HEAD | tar -x -C scratch`,
`go build -o musterflow ./cmd/musterflow/` (go1.26.5; prints version 0.1.0 —
the Makefile/`--version` premise of DF-054 was re-derived by fire 1 and the
tree is unchanged).

Surface: AUTH END-TO-END (never walked tonight; rounds 6-8 last touched it).
Rig: scratch copy of the committed round-9 probe backend extended with apiKey /
bearer security schemes, a /whoami header-echo and two credentialed endpoints;
probe on 127.0.0.1:20082 (ports census-checked free; `ss -tln` quiet after
teardown — quiet=true recorded in walk*_results.json). Scratch HOME +
--data-dir per phase; the real ~/.musterflow was never touched. All throwaway
probe credentials were minted for this run and are redacted in every artifact
above (verified by grep -rc over the evidence dir: 0 occurrences).

## Files (raw/)

walk1_* — full auth walk (probe backend, fresh data dirs dd2/dd3/dd1):
- connect_cold/warm/cold2.out — cold 55 ms / warm 25 ms / pristine-cold 36 ms,
  all rc=0 (walk1_results.json .timings; loadavg 8.9-12.7/16 cores beside
  every arm).
- b01..b13 — connect, list, call BEFORE auth add (bare request reaches probe,
  backend 401 body passthrough), auth add, config.yaml mode 0600 (verified),
  auth list (first4…last4), config show (first4****last4), auth get (raw),
  whoami WIRE PROOF with --auth: probe received ["X-Api-Key: ***"] matching the
  spec scheme name; gated endpoint 200 with the credential, 401 without it.
- b14..b22 — bearer wire proof (Authorization: Bearer ***), wrong-credential
  re-add arm, remove arm (client-side refusal with remedy hint), final list.

walk2_* — mechanism arms (fresh dd4/dd5):
- a02..a06 — fresh-dir overwrite arm: config.yaml DID update to the new key and
  the gated call 401s — but see walk3/walk4 for why a bare 401 here does NOT
  prove which wire value was sent (both fail that gate).
- b01..b03 — auth get RAW disambiguation: product prints the raw value
  (b03 verdict line records the outcome; docs-correct).
- d_authed_strace.err / d_unauthed_strace.err — strace -f -c summaries,
  authed vs unauthed whoami: authed arm total 0.65 s, futex 3480 calls (74.7%),
  29 clone3; unauthed arm total ~0.12 s. Authed calls measured 161-217 ms
  vs 19-22 ms unauthed on the same tree/backend — the authed path pays heavy
  goroutine scheduling + keychain/crypto work; NOT profiled further (below the
  user-noticeable bar). No PERF row.

walk3_* — 6-trial reproduction matrix (fresh dirs, masked config dumps):
- shape1 (dd1's exact 3-add sequence) and shape2 (2-add control) — all six
  call_wrong trials 401 as expected in THAT arm, while walk1's identical b18
  returned 200. The apparent contradiction is resolved by walk4.

walk4_* / walk4_results.json — SINGLE-ARM WIRE CAPTURE with the
probe patched to log raw header values: in a fresh data dir where config.yaml
holds the GOOD bearer key, the probe received
`Authorization: Bearer gkg-freshgood-…` — the credential `auth add`ed in the
EARLIER session (walk2), i.e. the wire value does NOT come from the data dir's
config.yaml. See row DF-065: the engine keychain
($HOME/.muster/credentials/muster-cli.<api-id>) shadows config.yaml on the
--auth path and re-adds never update it (internal/auth/engine.go:72-74
short-circuit; internal/cli/authbridge.go:39 call path; leave-alone intent
tested at internal/auth/engine_test.go:150).

walk{1..4}_probe.log — probe-side request logs. bunker_census.txt —
`bunker status --all` (the install-leg skip evidence; 8 servers ONLINE incl
bunker-mvp; exit 2 aggregate from the malformed hermes-fleet-01 cert_pin
record, parseable rows present).

## Rig disclosures
- One consent gate refusal on an inline `python -c` credential-file read
  (unattended surface); did not run; replaced by grep/read-only single-purpose
  commands. Nothing was substituted destructively.
- The redactor's mask string coincided with the product's own masking format in
  walk1 (mfdf****cdef), making b07 ambiguous on its own; walk2 b03 re-ran the
  arm with an independent key/mask pair and confirmed `auth get` prints RAW
  (docs-correct). b07 is superseded by walk2_b03 for that claim.
- walk2's a05 conclusion ("overwrite works") was a misread — corrected here
  and in the run log: 401 there is non-discriminating because BOTH the stale
  and the overwritten key fail the probe gate; walk3 (6 trials) + walk4 (raw
  wire capture) are the decisive arms.
- Walk timing windows: loadavg 8.9-12.7 on ~16 cores for every arm; absolute
  numbers are quiet-window single-obs, no pairing claim made.
- Evidence dir hygiene note: an intermediate re-run of the copy script
  wiped and regenerated raw/ once (INDEX included); final tree is the
  regenerated copy + hand-added results blobs, secrets re-verified zero.
