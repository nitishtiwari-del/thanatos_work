"""Behaviour score (Go profile): verifier-owned `go test` suite run against the submitted repository.

RewardKit imports this file and registers one equally weighted criterion per behaviour group in
config.json. All groups share one run: the submission is copied to a scratch tree, every `*_test.go`
file and `testdata` directory is removed and replaced by the hidden suite from config.json, and
`go test -json` runs once, offline, against the submission's own `go.mod` (the module cache in the
image is a superset of both the base and target dependency sets). A group passes only when every
test in it passes.

An absent migration (config.json `absent_when`: go.mod still on Echo or without Gin, or a non-test Go
file still importing the Echo stack) scores 0 for every group. A submission that fails to
build, or whose module graph still needs a removed dependency, fails the affected groups. Verifier
problems (toolchain missing, no test report, timeout) raise, so the trial is reported as a verifier
error rather than as a score.
"""
import json
import os
from pathlib import Path
import re
import shutil
import subprocess
import tempfile
import threading
import time

import rewardkit as rk
from rewardkit import criterion

HERE = Path(__file__).resolve().parent
CONFIG = json.loads((HERE / 'config.json').read_text())
LOGS = Path(os.environ.get('REWARDKIT_LOG_DIR', '/logs/verifier'))
IGNORED = ('.git', '.venv', 'venv', '__pycache__', '.pytest_cache', 'node_modules', '._*')

_lock = threading.Lock()
_outcomes: dict | None = None
_failure: Exception | None = None


def _command(argv, cwd, name, timeout, env=None):
    started = time.monotonic()
    try:
        result = subprocess.run(argv, cwd=cwd, text=True, stdout=subprocess.PIPE,
                                stderr=subprocess.STDOUT, timeout=timeout, env=env)
    except subprocess.TimeoutExpired as exc:
        output = exc.stdout or b''
        if isinstance(output, bytes):
            output = output.decode(errors='replace')
        (LOGS / name).write_text(output)
        raise RuntimeError(f'Measurement unavailable: {name} exceeded {timeout}s') from exc
    (LOGS / name).write_text(result.stdout)
    return result.returncode, result.stdout, time.monotonic() - started


def _write_summary(summary):
    (LOGS / 'native-summary.json').write_text(json.dumps(summary, indent=2) + '\n')


def _all_failed(classification, reason):
    _write_summary({'classification': classification, 'reason': reason, 'tests_executed': 0})
    return {key: False for key in CONFIG['groups']}


def absent_reason(workspace: Path) -> str | None:
    """Same rules as the gate in test.sh: the starting code (or nothing) was delivered, or application
    code still imports the source stack."""
    for rule in CONFIG.get('absent_when', []):
        if 'glob' in rule:
            if not any(workspace.glob(rule['glob'])):
                return rule['reason']
            continue
        if 'any_file' in rule:
            for hit in workspace.glob(rule['any_file']):
                if hit.is_symlink() or not hit.is_file() or (rule.get('except') and hit.match(rule['except'])) \
                        or hit.stat().st_size > rule.get('max_bytes', 8_000_000):
                    continue
                if re.search(rule['regex'], hit.read_text(errors='replace'), re.MULTILINE):
                    return f"{rule['reason']}: {hit.relative_to(workspace)}"
            continue
        target = workspace / rule['path']
        if not target.is_file():
            if rule.get('missing_is_absent', False):
                return rule['reason']
            continue
        if re.search(rule['regex'], target.read_text(errors='replace'), re.MULTILINE):
            return rule['reason']
    return None


def _base_id(package: str, test: str) -> str:
    return f'{package}::{test.split("/", 1)[0]}'


def _parse_go_json(text: str):
    """Return (outcomes per base id, build_failed packages, raw counts).

    A test passes unless some assertion fails: a `fail` on the test or any of its subtests marks it
    failed; a pure `skip` (no pass, no fail) does not fail the test.
    """
    seen: set[str] = set()
    failed: set[str] = set()
    build_failed: set[str] = set()
    counts = {'pass': 0, 'fail': 0, 'skip': 0}
    for line in text.splitlines():
        line = line.strip()
        if not line.startswith('{'):
            continue
        try:
            ev = json.loads(line)
        except json.JSONDecodeError:
            continue
        action = ev.get('Action')
        pkg = (ev.get('Package') or '').strip()
        test = ev.get('Test')
        if action == 'build-fail' or (action == 'fail' and not test and pkg and ev.get('FailedBuild')):
            build_failed.add(pkg)
            continue
        if test and action in ('pass', 'fail', 'skip'):
            key = _base_id(pkg, test)
            counts[action] = counts.get(action, 0) + 1
            seen.add(key)
            if action == 'fail':
                failed.add(key)
    results = {key: ('fail' if key in failed else 'pass') for key in seen}
    return results, build_failed, counts


def _measure(workspace: Path) -> dict:
    LOGS.mkdir(parents=True, exist_ok=True)
    go = CONFIG.get('go_bin', 'go')
    if not shutil.which(go) and not Path('/usr/local/go/bin/go').is_file():
        raise RuntimeError('Measurement unavailable: the Go toolchain is absent')
    if not workspace.is_dir() or not any(workspace.iterdir()):
        return _all_failed('migration_absent', 'Empty submission')
    reason = absent_reason(workspace)
    if reason:
        return _all_failed('migration_absent', reason)

    with tempfile.TemporaryDirectory(prefix='migration-verifier-') as scratch_name:
        tree = Path(scratch_name) / 'tree'
        shutil.copytree(workspace, tree, symlinks=True, ignore=shutil.ignore_patterns(*IGNORED))
        # Drop every agent-authored test file and fixture dir, then write the verifier-owned copies,
        # so edits to tests or testdata in the submission can never change the grade.
        for pattern in CONFIG.get('replace_globs', ['**/*_test.go', '**/testdata']):
            for hit in sorted(tree.glob(pattern), key=lambda p: -len(p.parts)):
                if hit.is_dir():
                    shutil.rmtree(hit, ignore_errors=True)
                elif hit.is_file():
                    hit.unlink()
        for relative, source in CONFIG['source_files'].items():
            target = tree / relative
            target.parent.mkdir(parents=True, exist_ok=True)
            target.write_text(source)
        # An agent-planted go.work could swap modules for local copies; remove it and run with GOWORK=off.
        (tree / 'go.work').unlink(missing_ok=True)
        (tree / 'go.work.sum').unlink(missing_ok=True)

        env = {k: v for k, v in os.environ.items() if not k.startswith('GO')}
        env.update({
            'PATH': '/usr/local/go/bin:' + env.get('PATH', '/usr/bin:/bin'),
            'GOWORK': 'off',
            'GOFLAGS': '-mod=readonly', 'GOPROXY': 'off', 'GOSUMDB': 'off', 'GOTOOLCHAIN': 'local',
            'CGO_ENABLED': '0', 'GOMODCACHE': CONFIG.get('gomodcache', '/home/go/pkg/mod'),
            'GOCACHE': str(Path(scratch_name) / 'gocache'), 'GOPATH': str(Path(scratch_name) / 'gopath'),
            'HOME': scratch_name, 'LANG': 'C.UTF-8', 'TZ': 'UTC',
        })
        env.update(CONFIG.get('test_env', {}))
        packages = CONFIG.get('test_packages', ['./...'])
        # go test -timeout bounds each package's test binary: a hanging test fails its own package only,
        # and the other packages still report within the suite timeout.
        package_timeout = f"-timeout={CONFIG.get('package_timeout_seconds', 300)}s"
        argv = [go, 'test', '-json', '-count=1', package_timeout, *CONFIG.get('test_args', []), *packages]
        rc, stdout, seconds = _command(argv, tree, 'gotest.log', CONFIG.get('timeout_seconds', 1200), env)

    if not stdout.strip():
        raise RuntimeError(f'Measurement unavailable: go test produced no report (exit {rc}); see gotest.log')
    outcomes, build_failed, counts = _parse_go_json(stdout)
    if not outcomes and not build_failed and rc != 0:
        raise RuntimeError(f'Measurement unavailable: go test emitted no test events (exit {rc}); see gotest.log')

    groups, failed_by_group = {}, {}
    for key, group in CONFIG['groups'].items():
        failed = [t for t in group['tests']
                  if t.split('::', 1)[0] in build_failed or outcomes.get(t, 'missing') != 'pass']
        groups[key] = not failed
        failed_by_group[key] = failed
    _write_summary({'classification': 'native_behavior',
                    'tests_executed': sum(counts.values()), 'counts': counts,
                    'build_failed_packages': sorted(build_failed),
                    'missing_tests': sorted(set(CONFIG['test_ids']) - set(outcomes)),
                    'go_test_exit_code': rc, 'test_seconds': seconds,
                    'groups_passed': sum(groups.values()), 'groups_total': len(groups),
                    'failed_tests': failed_by_group})
    return groups


def _group_outcomes(workspace: Path) -> dict:
    """Run the suite once per grade. A measurement failure is stored and re-raised for every later
    group, so a verifier problem never re-runs the suite once per group."""
    global _outcomes, _failure
    with _lock:
        if _failure is not None:
            raise _failure
        try:
            if _outcomes is None:
                _outcomes = _measure(Path(workspace))
        except Exception as exc:
            _failure = exc
            raise
        return _outcomes


@criterion(description='{summary}')
def behavior_group(workspace: Path, group: str, summary: str) -> bool:
    return _group_outcomes(workspace)[group]


for _key, _group in CONFIG['groups'].items():
    rk.behavior_group(_key, _group['description'], name=_key)
