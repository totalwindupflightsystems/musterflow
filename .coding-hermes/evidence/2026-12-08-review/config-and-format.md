# Config and output-format reproduction

Commit: 40429fc1b4f39fe49663b745c87d0e6107472826. Ports: dashboard 29876, fixture 29877.
Paths below are normalized for the public board; the raw local transcript retains the absolute scratch paths.

## data_dir relocation

```
$ HOME=$SCRATCH_HOME musterflow --no-dashboard config set data_dir $NEW_DATA
✓ Set data_dir = $NEW_DATA
[exit 0]

$ HOME=$SCRATCH_HOME musterflow --no-dashboard config show
Port:              9876
Data directory:    $SCRATCH_HOME/.musterflow
Default format:    table
Auto-completion:   true
Timeout:           (unset — engine default: 30s per attempt, up to 3 attempts)
Dashboard token:   (not set — dashboard routes are unauthenticated)
Config file:       $SCRATCH_HOME/.musterflow/config.yaml
```

The new directory contains config.yaml with data_dir set to $NEW_DATA. The default config path does not contain config.yaml. A subsequent invocation without --data-dir therefore reloads defaults and reports the old data directory. The set command reports success but does not relocate the active configuration.

## default_format is inert

```
$ HOME=$SCRATCH_HOME musterflow --no-dashboard config set default_format json
✓ Set default_format = json
$ HOME=$SCRATCH_HOME musterflow --no-dashboard config show
Default format:    json

$ HOME=$SCRATCH_HOME musterflow --no-dashboard --data-dir $DATA format-review echo get-echo
auth       -
message    hello
served_by  carter-review-fixture

$ HOME=$SCRATCH_HOME musterflow --no-dashboard --data-dir $DATA format-review echo get-echo -o json
{
  "auth": null,
  "message": "hello",
  "served_by": "carter-review-fixture"
}
```

The configured default is json, but the no-flag call renders a table. Explicit -o json works. The setting is persisted but has no runtime consumer in the generated-call path.
