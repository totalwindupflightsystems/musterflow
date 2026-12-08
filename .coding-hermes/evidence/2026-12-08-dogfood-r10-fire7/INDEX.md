# Dogfood round 10 fire 7 — OAuth2 `auth login` surface (tested tree 8774776)

Tick: `musterflow-dogfood-2026-12-08-04-15-56` (12th lane delivery tonight; first delivery of this tick)
Tested tree: `87747769c3cf10637624bc07bbff258413e67b4b` — product diff `bd25b6a..HEAD` over
`cmd internal web catalog flows bin scripts Makefile go.mod` is **empty** (records-only commit), so the
tree is product-identical to fire 6 and to every tree graded tonight.
Built from `git archive HEAD` (go1.26.11, 3.75 s, 72.7 MB) into a scratch root; `--version` prints
`0.1.0` rc=0 (plain-build arm, DF-054 shape re-observed).

Scratch root: `~/.hermes/cache/scratch/mf-df7` (src, scratch HOME, data dirs dd1/dd2).
Real `~/.musterflow` untouched; every product probe ran with a scratch HOME and `--data-dir`.

Surface walked (never walked by any prior fire): **`musterflow auth login` — the OAuth2
authorization-code flow**. Driven against an independent OAuth2 authorization server written for
this fire (`raw/oauth_peer.py`, stdlib, 4 endpoints: /authorize, /token, /whoami, /gated) whose
JSONL log (`raw/peer.log`, `peer2.log`, `peer3.log`) is the post-state authority. The product's own
spec is `raw/oauth_spec.json` (oauth2 authorizationCode scheme, two operations).

## What holds at HEAD

- All four required flags are enforced with the documented text, before a browser opens:
  `--client-id`, `--client-secret`, `--auth-url`, `--token-url` (raw/neg_*.out, each rc=1).
- Happy path end-to-end rc=0: authorize → 302 to `http://localhost:<port>/callback` → code exchanged
  at `/token` (form: `client_id`, `client_secret`, `code`, `grant_type=authorization_code`,
  `redirect_uri`; no `scope`) → `✓ OAuth2 login complete`, token type, refresh stored, expiry shown.
- Credential stored as `type=oauth2` in the config `auth:` map; `auth list` masks it; the raw token
  cache lands at `$HOME/.musterflow/tokens/<client-id>.yaml` mode **0600** and does **not** follow
  `--data-dir` (exactly as guide:138 documents).
- The bridge works: `musterflow oauth-probe gated gated --auth oauth-probe` sends
  `Authorization: Bearer good-token` and the peer answers 200 (raw/peer.log).
- Provider denial is handled: `error=access_denied` → browser 400 "Authorization failed", CLI
  `Error: callback server: authorization error: access_denied ()` rc=1.
- Automated end-to-end login (no human) is fast: 67 ms total (40 ms to first auth URL, 21 ms
  authorize+callback+exchange).

## Findings (rows filed)

- **DF-074 (P2)** — callback server binds `*:<port>` (all interfaces) and never validates `state`.
  A callback from the LAN address with `state=WRONG-STATE-ATTACKER` returned **200 "Authorization
  successful!"** and the flow completed rc=0, credential stored (raw/cross_iface.response,
  raw/login_state.out, `ss` census shows `*:19878`). Source: `internal/cli/oauth.go:20-36` (no state
  read), `:38` (`addr = ":%d"`).
- **DF-075 (P2)** — the callback server's bind error is swallowed (`_ = srv.ListenAndServe()`;
  `internal/cli/oauth.go:46-49`). With the port occupied (19879) or invalid (99999) the command
  prints "Waiting for authorization (listening on port N)..." and hangs until killed (rc=124), never
  reporting the bind failure (raw/login_portconflict.out, raw/neg_badport.out).
- **DF-076 (P3)** — `auth login` never checks the api-id against the registry: a typo
  (`typo-not-an-api`) completes the whole browser flow, prints `✓ OAuth2 login complete for
  typo-not-an-api` rc=0, and writes an orphan credential (`auth list` and config.yaml both show it).
  Contrast: `auth remove does-not-exist` refuses rc=1 (raw/login_unknownapi.out,
  raw/auth_remove_unknown.out).
- **DF-077 (P3)** — OAuth2 token lifecycle is unmanaged: `expiresat` is recorded and only ever
  formatted (`internal/auth/oauth2.go:71`, `internal/cli/root.go:986`); `refresh_token` is stored
  and never used (no `grant_type=refresh_token` anywhere). With the cached expiry rewritten into the
  past the call still sent the stale token, and a peer that rejects it surfaced the bare
  `Error: HTTP error: 401 Unauthorized` with no re-login hint (raw/expired_token.out,
  raw/stale_token_401.out, raw/cache_before_expiry_test.yaml).
- **DF-078 (P2)** — generated CLI for a single-segment path requires the doubled form
  `musterflow <api> <op> <op>`; the natural `musterflow <api> <op>` prints group help and exits
  **0** without sending a request (raw/whoami2.out vs the no-request state of peer.log before it).
  Scripts silently no-op. Same silent-success class as DF-072, different population (valid group,
  missing subcommand; the guide never states the nesting rule).
- **PERF-003 (P3)** — an authed generated call costs 150-160 ms vs 10 ms unauthed on the same local
  backend (3+3 samples, 0.15/0.15/0.16 vs 0.01/0.01/0.01). The ~140 ms delta is in the engine-auth
  credential bridge (`internal/auth/engine.go:67` `newEngineKeychain()`, `:71`
  `ResolveCredentialHeaderFrom`, factory at `:26` → module `github.com/wojons/muster`
  `pkg/auth/keychain.go:844` NewLinuxKeychain). strace: futex 3372 calls (70.9 %, 543 errors),
  epoll_pwait 205, tgkill 482, sched_yield 460, nanosleep 357, and D-Bus traffic on
  `/run/user/1000/bus`; unauthed run: futex 421, epoll_pwait 9. Unsetting
  `DBUS_SESSION_BUS_ADDRESS` does **not** move the number (0.16 vs 0.17 s), so the inner wait is
  **not attributed** — the row carries the machine and the measured tax, not a claimed line.

## Corroborations (no new row — existing owner)

- Bare generated call (no `--auth`) against a credential-required spec sends **no** Authorization
  header and surfaces the raw backend 401 with no hint — DF-067 already owns this class
  (raw/gated2.out, raw/peer.log `"authorization": ""`).
- PKCE is absent by design and the README's PKCE claim is DOC-18's (pending).
- Denial message's empty `()` (missing error_description) is cosmetic; noted for whoever takes DF-075.

## Performance (Step 2b)

| Operation | Cold | Warm | Notes |
|---|---|---|---|
| `connect <spec>` | 0.06 s (maxrss 44 MB) | 0.02 s | rc=0 both; loadavg 9.13/8.72/7.25 |
| `auth login` (automated e2e) | 67 ms | — | 40 ms to URL, 21 ms authorize+callback+exchange |
| token exchange (`/token`) | 12.6 ms | — | peer timestamps |
| callback response | 0.4 ms | — | |
| authed call (`--auth`) | 0.15-0.16 s | — | 3 samples; loadavg 11.35/11.54/8.71 |
| unauthed call | 0.01 s | — | 3 samples |

Nothing in the login path itself is slow; the only user-feelable number is the ~140 ms per-call
auth-bridge tax for scripted loops (PERF-003). No other profiling was justified.

## Rig disclosures

- The SigTERM message seen in the hung arms reads `musterflow: canceled: interrupted by SIGTERM
  before the upstream answered` — the callback wait calls itself "upstream"; cosmetic, no row.
- Cross-interface arm B (`100.97.236.14:19878/not-callback`) returned `http=000`: the flow had
  already completed on arm A and the listener was gone. Rig VOID, no claim made from it (the
  path-restriction fix belongs inside DF-074's AC list).
- `perf record` is unavailable on this host (`perf_event_paranoid=4`) — the profile evidence is
  `strace -c` / `strace -tt` (raw/strace_authed.txt, raw/strace_unauthed.txt,
  raw/strace_authed_tt.txt), which is why PERF-003 ships syscall-class numbers instead of a flame
  graph, and why its inner attribution is left open.
- All tokens/secrets in this bundle are synthetic values minted by the peer for this fire
  (`good-token`, `fresh-token`, `probe-secret`); no real credential was read, written or logged.
- The tracked log carried an **uncommitted** correction to fire 6's evidence tally (17 OK -> 18 OK)
  written 19 s after fire 6's commit. Re-derived here from the adopted battery's own
  `evidence.jsonl` (29 rows: 18 OK / 3 FAIL / 2 UNVERIFIED / 2 SKIPPED / 2 INFO / 1 WARN / 1 N/A =
  29) — it is correct, and this fire's log commit carries it (disclosed in the entry).
- Bundle inventory: this directory holds `INDEX.md` plus **46 files in `raw/`**. Two of them
  (`raw/config_show_after.out`, `raw/config_yaml_auth_map_after.out`) were captured after the
  first copy and are the post-state proof for DF-076 (the auth map now lists `oauth-probe`,
  `typo-not-an-api`, `bogus-type-test`; the masked key renders `good****oken`).
