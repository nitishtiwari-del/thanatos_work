#!/usr/bin/env bash
# Harbor wrapper for QC Lane 3: points the verifier's rubric judge at the local
# Codex bridge instead of api.openai.com.
#
# qc_dynamic.py builds [*harbor_cmd, "run", "-p", DIR, "-a", AGENT, "--yes"], so
# anything baked into --harbor-cmd lands BEFORE "run" and is parsed as a global
# option. These are "run" options, so they must be appended after "$@".
#
# The bridge holds the ChatGPT OAuth credential and ignores request auth, so the
# key value is a placeholder that exists only to satisfy [verifier.env].
set -uo pipefail

BRIDGE_HOST="${QC_BRIDGE_HOST:-host.docker.internal}"
BRIDGE_PORT="${QC_BRIDGE_PORT:-8767}"
BRIDGE_URL="http://${BRIDGE_HOST}:${BRIDGE_PORT}"

exec uvx harbor==0.24.0 "$@" \
  --verifier-env "OPENAI_BASE_URL=${BRIDGE_URL}/v1" \
  --verifier-env "OPENAI_API_BASE=${BRIDGE_URL}/v1" \
  --verifier-env "LITELLM_BASE_URL=${BRIDGE_URL}" \
  --verifier-env "OPENAI_API_KEY=${OPENAI_API_KEY:-codex-bridge}" \
  --verifier-env "RUBRIC_JUDGE_API_KEY=${OPENAI_API_KEY:-codex-bridge}" \
  --verifier-env "REWARDKIT_DISABLE_JUDGE=${QC_DISABLE_JUDGE:-0}" \
  --allow-environment-host "${BRIDGE_HOST}"
