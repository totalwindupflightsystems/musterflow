#!/usr/bin/env bash
# musterflow-readme-2026-12-07-23-20-53 producer — frozen transcript generator
# Usage: bash producer.sh ; rc=$?
set -u
REPO=/home/kara/musterflow
STANDIN=/home/kara/.hermes/stand-in/readme/musterflow
SKILLDIR=/home/kara/.hermes/skills/coding-hermes/coding-hermes-readme
mkdir -p "$STANDIN/probe-home" "$STANDIN/clone"
run() {
  echo "### CMD: $*"
  "$@" 2>&1
  echo "### RC=$?"
  echo
}
echo "=== identity ==="
run git -C "$REPO" rev-parse HEAD
run git -C "$REPO" rev-parse origin/master
run git ls-remote --symref origin HEAD
run sha256sum "$REPO/README.md"
echo "### CMD: git cat-file -p origin/master:README.md | sha256sum"
git -C "$REPO" cat-file -p origin/master:README.md | sha256sum
echo "### RC=$?"
echo
echo "=== freshness ==="
run git -C "$REPO" log -1 --format='%h %cI %s' origin/master -- README.md
run git -C "$REPO" log -1 --format='%h %cI %s' origin/master
run git -C "$REPO" tag --sort=-creatordate
echo "### CMD: grep '^go ' go.mod"
grep '^go ' "$REPO/go.mod"
echo "### RC=$?"
echo "### CMD: README badge line"
grep -n 'img.shields.io/badge/Go' "$REPO/README.md"
echo "### RC=$?"
echo
echo "=== stranger install: fresh clone ==="
if [ ! -d "$STANDIN/clone/musterflow/.git" ]; then
  echo "### CMD: git clone https://github.com/totalwindupflightsystems/musterflow.git $STANDIN/clone/musterflow"
  git clone -q https://github.com/totalwindupflightsystems/musterflow.git "$STANDIN/clone/musterflow" 2>&1
  echo "### RC=$?"
else
  echo "### CLONE EXISTS (prior attempt) — fetching"
  git -C "$STANDIN/clone/musterflow" fetch -q origin 2>&1; echo "### RC=$?"
fi
run git -C "$STANDIN/clone/musterflow" rev-parse HEAD
run git -C "$STANDIN/clone/musterflow" rev-parse origin/master
echo "=== build (documented: make build) ==="
run make -C "$STANDIN/clone/musterflow" build
echo "=== --version (documented) ==="
run env HOME="$STANDIN/probe-home" "$STANDIN/clone/musterflow/bin/musterflow" --version
echo "=== direct go build path (README L45-47) ==="
cd "$STANDIN/clone/musterflow" && go build -o "$STANDIN/direct-build" ./cmd/musterflow/ 2>&1
echo "### RC=$?"
run env HOME="$STANDIN/probe-home" "$STANDIN/direct-build" --version
echo "=== help / safe read commands (isolated HOME) ==="
run env HOME="$STANDIN/probe-home" "$STANDIN/clone/musterflow/bin/musterflow" --help
run env HOME="$STANDIN/probe-home" "$STANDIN/clone/musterflow/bin/musterflow" config show
run env HOME="$STANDIN/probe-home" "$STANDIN/clone/musterflow/bin/musterflow" auth list
run env HOME="$STANDIN/probe-home" "$STANDIN/clone/musterflow/bin/musterflow" catalog search github
run env HOME="$STANDIN/probe-home" "$STANDIN/clone/musterflow/bin/musterflow" flow list
run env HOME="$STANDIN/probe-home" "$STANDIN/clone/musterflow/bin/musterflow" transform list
echo "=== first-run config written? ==="
run ls -la "$STANDIN/probe-home/.musterflow"
echo "### CMD: cat probe-home/.musterflow/config.yaml"
cat "$STANDIN/probe-home/.musterflow/config.yaml" 2>&1
echo "### RC=$?"
echo "=== link check (repo root as subject arg) ==="
run python3 "$SKILLDIR/scripts/readme-link-check.py" "$REPO" README.md
echo "=== anchor check (document as subject) ==="
run python3 "$SKILLDIR/scripts/check-md-anchors.py" "$REPO/README.md"
echo "=== structure census ==="
run python3 "$SKILLDIR/scripts/readme-structure-census.py" --repo "$REPO" --cli-name musterflow
echo "=== doc severity census ==="
run python3 "$SKILLDIR/scripts/readme-doc-severity-census.py" --repo "$REPO" --ref origin/master
echo "=== boardctl validate baseline ==="
run boardctl -C "$REPO" validate
echo "=== DONE ==="
