# Moving connections between machines: the export/import round trip (2026-12-09)

Verified live at 4cf9ed7 (dogfood r11 fire9). This is the copy-me recipe for the
documented portability workflow, plus the two traps a real user hits.

## The recipe

Machine A:
```bash
musterflow --data-dir ~/mfdata connect https://spec-host/my-api.yaml
musterflow --data-dir ~/mfdata my-api <op> ...        # use the API
musterflow --data-dir ~/mfdata export -o registry.jsonl
```
Machine B:
```bash
musterflow --data-dir ~/mfdata import registry.jsonl   # -> ✓ Imported N APIs
musterflow --data-dir ~/mfdata list
musterflow --data-dir ~/mfdata my-api <op> ...         # works, no spec file needed
```

The imported connection is self-contained: import materializes the spec into the data
dir (`<data-dir>/specs/<api-id>/index.json` + `ops-<hash>.ndjson`), so the original
spec URL/path never has to be reachable again. The `spec_url` in an exported row is
provenance metadata, not a runtime dependency (proven: spec file hidden after import,
calls still 200).

The dashboard twins do the same over HTTP, for scripts:
`GET /api/export` streams the same JSONL (`application/x-ndjson`, ~1 ms),
`POST /api/import` consumes it (`{"imported":N}`, an id that already exists is
replaced), wrong method → 405. JSONL rows: `{id, name, spec_url, base_url, version,
description, auth_type, added_at, updated_at, endpoint_count}`.

## Trap 1: the doubled command form (DF-078, still open)

For a single-segment path like `/ok`, the leaf command is `<api> ok get-ok`, not
`<api> get-ok`. The bare form errors `unknown command "get-ok"` (rc=1, 0.02 s).
`musterflow <api> --help` lists the path segment as the middle command — read it
there first.

## Trap 2: export ignores the global --output-file (DF-081, still open)

`musterflow --output-file somewhere.jsonl export` silently exits 0 and writes the
default location (`<data-dir>/registry.jsonl`) instead. Only export's own
`-o/--output` flag works. Check the success line's path.

## Numbers (loopback, 16-core dev box, loadavg ~5)

connect 0.04 s, generated call 0.01-0.02 s (direct) / 0.03 s (dashboard-routed),
list 0.02 s, export 0.01-0.02 s, import 0.04 s, GET /api/export 1.3 ms.
Evidence: `.coding-hermes/evidence/2026-12-09-dogfood-r11-fire9/`.
