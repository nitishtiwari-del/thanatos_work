#!/usr/bin/env bash
# Re-run Lane 2.5 for the bundles whose QC-O1/QC-O2 WARNs were caused by my own
# invocation omitting --build-cmd / --legacy-pattern.
# Output goes to /tmp/oracle-rerun-<uuid>.json so qc_report.py cannot see it until
# I have inspected the result and decided to promote it over qc_runs/<uuid>/oracle.json.
set -u
CORPUS=/home/ec2-user/nitish_trj/qcinprogress
TOOLS=/home/ec2-user/nitish_trj/ThanatosCurrentQC/thanatos-qc/tools
export CI=true DEBIAN_FRONTEND=noninteractive GIT_TERMINAL_PROMPT=0 GIT_PAGER=cat PAGER=cat GIT_EDITOR=: EDITOR=: PIP_NO_INPUT=1

run() {
  local uuid="$1"; shift
  local out="/tmp/oracle-rerun-${uuid}.json"
  local log="/home/ec2-user/nitish_trj/qc_runs/${uuid}/lane25-rerun.log"
  echo "[$(date -u +%H:%M:%SZ)] START $uuid  extra-args: $*"
  uv run --quiet "$TOOLS/qc_oracle.py" "$CORPUS/$uuid" "$@" --json "$out" >"$log" 2>&1
  local rc=$?
  local v
  v=$(python3 -c "import json;d=json.load(open('$out'));c=d['counts'];print(d['verdict'],'F%s/W%s/P%s'%(c.get('FAIL',0),c.get('WARN',0),c.get('PASS',0)))" 2>/dev/null || echo "no-json")
  echo "[$(date -u +%H:%M:%SZ)] EXIT $uuid rc=$rc  $v"
}

# Spring Boot -> Micronaut (Gradle). Build command copied verbatim from the bundle's
# own grader: tests/test_outputs.py:587 runs ./gradlew --offline --no-daemon installDist.
run 31962208-e598-597f-b626-afe2bba525d8 \
  --build-cmd 'sh ./gradlew --offline --no-daemon --console=plain installDist'

# Python -> Go ports: the retired stack is Python, so assert no Python source or
# packaging manifest survives the migration.
for u in 32128ff8-cdc3-552c-854d-ad6c11c70bcb \
         80b9b7b5-10be-550b-92b9-ec363e8618a4 \
         ee82699a-2cb9-528c-8e8f-97e1cededfc9; do
  run "$u" --legacy-pattern '*.py' --legacy-pattern 'requirements*.txt' --legacy-pattern 'pyproject.toml' --legacy-pattern 'setup.cfg'
done

echo "[$(date -u +%H:%M:%SZ)] lane25 rerun ALL DONE"
