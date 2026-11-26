#!/usr/bin/env bash
# Run the Docker-dependent QC lanes (2 container, 2.5 oracle, 3 dynamic) for one bundle.
#
#   ./run-docker-lanes.sh <uuid> [lanes]
#
# lanes: comma list of 2,2.5,3   (default "2,2.5,3")
#
# Writes runs/<uuid>/{container,oracle,dynamic}.json and logs/<uuid>-docker.log.
# Pulls the digest-pinned environment image, runs the lanes, then removes the
# image again so 18 bundles never need to coexist on disk.
#
# Resumable: a lane whose JSON already exists is skipped.

set -uo pipefail

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
TOOLS=/Users/user/Desktop/qc_task/ThanatosCurrentQC/thanatos-qc/tools
export PATH="$HOME/.local/bin:$PATH"

UUID="${1:?usage: run-docker-lanes.sh <uuid> [lanes]}"
LANES="${2:-2,2.5,3}"

# Tunables (seconds). Defaults are the tools' own.
ORACLE_TIMEOUT="${ORACLE_TIMEOUT:-3600}"
TRIAL_TIMEOUT="${TRIAL_TIMEOUT:-5400}"
# Abort before starting a lane if free disk (GiB) is under this.
MIN_FREE_GIB="${MIN_FREE_GIB:-12}"
# Remove the pulled image when done (0 keeps it).
PRUNE="${PRUNE:-1}"

BUNDLE="$HERE/$UUID"
[ -d "$BUNDLE" ] || { echo "no such bundle: $BUNDLE" >&2; exit 2; }

mkdir -p "$HERE/runs/$UUID" "$HERE/logs"
LOG="$HERE/logs/$UUID-docker.log"

log() { printf '[%s] %s\n' "$(date -u +%H:%M:%S)" "$*" | tee -a "$LOG"; }

free_gib() { df -g "$HERE" | awk 'NR==2 {print $4}'; }

have_lane() { case ",$LANES," in *",$1,"*) return 0;; *) return 1;; esac; }

disk_guard() {
  local free; free="$(free_gib)"
  if [ "$free" -lt "$MIN_FREE_GIB" ]; then
    log "ABORT: only ${free} GiB free, need ${MIN_FREE_GIB} GiB"
    return 1
  fi
  log "disk ok: ${free} GiB free"
  return 0
}

IMAGE="$(grep -oE 'docker_image[[:space:]]*=[[:space:]]*"[^"]*@sha256:[0-9a-f]{64}"' "$BUNDLE/task.toml" \
         | head -1 | sed -E 's/.*"(.*)"/\1/')"
[ -n "$IMAGE" ] || { echo "no digest-pinned [environment].docker_image in $UUID" >&2; exit 2; }

log "=== $UUID | lanes $LANES ==="
log "image $IMAGE"

pending=0
have_lane 2   && [ ! -s "$HERE/runs/$UUID/container.json" ] && pending=1
have_lane 2.5 && [ ! -s "$HERE/runs/$UUID/oracle.json" ]    && pending=1
have_lane 3   && [ ! -s "$HERE/runs/$UUID/dynamic.json" ]   && pending=1
if [ "$pending" = "0" ]; then
  log "all requested lanes already have JSON; skipping pull"
  exit 0
fi

disk_guard || exit 3

# --- pull (idempotent) ---------------------------------------------------
if docker image inspect "$IMAGE" >/dev/null 2>&1; then
  log "image already local"
  PULLED=0
else
  log "pulling..."
  t0=$SECONDS
  if ! docker pull --quiet "$IMAGE" >>"$LOG" 2>&1; then
    log "PULL FAILED"
    exit 4
  fi
  log "pulled in $((SECONDS-t0))s"
  PULLED=1
fi

rc_all=0

run_lane() {
  local name="$1" out="$2"; shift 2
  if [ -s "$out" ]; then
    log "lane $name: already have $(basename "$out"), skipping"
    return 0
  fi
  disk_guard || { rc_all=3; return 3; }
  log "lane $name: start"
  local t0=$SECONDS
  "$@" >>"$LOG" 2>&1
  local rc=$?
  log "lane $name: exit $rc in $((SECONDS-t0))s"
  [ "$rc" -ne 0 ] && [ "$rc" -ne 3 ] && rc_all=$rc
  return $rc
}

if have_lane 2; then
  run_lane "2-container" "$HERE/runs/$UUID/container.json" \
    uv run --quiet --with harbor==0.24.0 "$TOOLS/qc_container.py" "$BUNDLE" \
      --image "$IMAGE" --json "$HERE/runs/$UUID/container.json"
fi

if have_lane 2.5; then
  run_lane "2.5-oracle" "$HERE/runs/$UUID/oracle.json" \
    uv run --quiet --with harbor==0.24.0 "$TOOLS/qc_oracle.py" "$BUNDLE" \
      --image "$IMAGE" --timeout "$ORACLE_TIMEOUT" --json "$HERE/runs/$UUID/oracle.json"
fi

if have_lane 3; then
  run_lane "3-dynamic" "$HERE/runs/$UUID/dynamic.json" \
    uv run --quiet --with harbor==0.24.0 "$TOOLS/qc_dynamic.py" "$BUNDLE" \
      --trial-timeout "$TRIAL_TIMEOUT" --json "$HERE/runs/$UUID/dynamic.json"
fi

# --- cleanup -------------------------------------------------------------
if [ "$PRUNE" = "1" ] && [ "${PULLED:-0}" = "1" ]; then
  log "removing image"
  docker image rm -f "$IMAGE" >>"$LOG" 2>&1 || log "image rm failed (in use?)"
fi
# Shared docker daemon: buildkit, a local registry and other thanatos uuids run
# here. Blanket prunes would destroy them, so only the pulled image is removed.

# macOS Docker.raw is sparse and only grows: deleting the image frees blocks
# inside the VM but not on the host, so ~3 GiB/bundle leaks until trimmed.
if [ "$PRUNE" = "1" ] && [ "${PULLED:-0}" = "1" ]; then
  docker run --rm --privileged --pid=host alpine:latest \
    nsenter -t 1 -m -u -n -i fstrim /var/lib/docker >>"$LOG" 2>&1 \
    || log "fstrim unavailable"
fi

log "=== $UUID done (rc $rc_all), $(free_gib) GiB free ==="
exit $rc_all
