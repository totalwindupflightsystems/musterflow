#!/usr/bin/env python3
"""Generate the >1MiB fixture body for the body-cap arm."""
import json
base = {"service": "big-api", "items": ["item-%06d" % i for i in range(150000)]}
with open("/home/kara/.hermes/cache/scratch/mf-df-0533/fixture/big.json", "w") as f:
    json.dump(base, f)
print("big.json bytes:", len(json.dumps(base)))
