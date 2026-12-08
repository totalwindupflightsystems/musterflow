#!/usr/bin/env bash
set -euo pipefail
export CODING_HERMES_PROJECT=musterflow-qa
export CODING_HERMES_QA_TARGET=musterflow
export CODING_HERMES_TICK=musterflow-qa-2026-12-08-12-34-46
export BUNKER_QA_SERVER=bunker-drs-01
export BUNKER_QA_SSH_PORT=22
exec bash /home/kara/.hermes/scripts/bunker-qa.sh launch /home/kara/musterflow
